package native

import (
	"fmt"
	"image"
	"math"
	"net/url"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/nativeview"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

type driver interface {
	apply(propertiesState, bool) error
	place(Bounds)
	handle(func(uintptr)) error
	focus() error
	close()
}

type custom struct {
	Widget
	shown bool
}

func (c *custom) apply(propertiesState, bool) error { return nil }
func (c *custom) place(b Bounds) {
	c.Update(b)
	visible := !b.Clip.Empty()
	if visible != c.shown {
		c.SetVisible(visible)
		c.shown = visible
	}
}
func (c *custom) close() { c.Unmount() }
func (c *custom) handle(f func(uintptr)) error {
	if w, ok := c.Widget.(interface{ WithHandle(func(uintptr)) error }); ok {
		return w.WithHandle(f)
	}
	return platform.ErrNotSupported
}
func (c *custom) focus() error {
	if w, ok := c.Widget.(interface{ Focus() error }); ok {
		return w.Focus()
	}
	return platform.ErrNotSupported
}

type identity struct {
	key   string
	index int
}
type pending struct {
	id           identity
	n            *node
	origin, size image.Point
	scale        float32
	clip         *elements.VisibleClip
	covered      bool
}

func (p *pending) visible() image.Rectangle {
	if p.covered || p.n.hidden {
		return image.Rectangle{}
	}
	r := image.Rectangle{Max: p.size}.Add(p.origin)
	if p.clip != nil {
		r = r.Intersect(p.clip.Rect())
	}
	return r
}

type frame struct {
	host     platform.Host
	area     image.Rectangle
	previous map[identity]*slot
	pending  []*pending
}

type renderer struct {
	windows map[platform.Host]map[identity]*slot
	open    func(platform.Host, string, uint64) (driver, error)
}

// All window layouts run under the app frame lock. Foreign callbacks only
// submit messages to Host.Post and never read layout state directly.
var current *frame

func init() {
	platform.RegisterNativeViews(&renderer{windows: make(map[platform.Host]map[identity]*slot), open: openDriver})
}

func (r *renderer) Begin(h platform.Host, area image.Rectangle) func() {
	f := &frame{host: h, area: area, previous: r.windows[h]}
	current = f
	pop := nativeview.Observe(func() func(image.Rectangle) {
		below := f.pending
		if len(below) == 0 {
			return nil
		}
		return func(rect image.Rectangle) {
			for _, p := range below {
				if p.visible().Overlaps(rect) {
					p.covered = true
				}
			}
		}
	})
	return func() {
		pop()
		current = nil
		r.commit(f)
	}
}

func (r *renderer) Detach(h platform.Host) {
	for _, s := range r.windows[h] {
		s.close()
	}
	delete(r.windows, h)
}

func (n *node) layout(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if elements.IsUnbounded(size.X) {
		size.X = gtx.Dp(180)
	}
	if elements.IsUnbounded(size.Y) {
		size.Y = gtx.Dp(36)
	}
	size = gtx.Constraints.Constrain(size)
	dims := layout.Dimensions{Size: size}
	if elements.Measuring() {
		return dims
	}
	kit.MarkLive()
	f := current
	var replacement ui.Element
	if f == nil {
		replacement = n.fallback
	} else {
		id := identity{key: n.key}
		if n.key == "" {
			id.index = len(f.pending)
		}
		p := &pending{id: id, n: n, size: size, scale: gtx.Metric.PxPerDp, clip: elements.CurrentVisibleClip()}
		elements.TrackPosition(&p.origin)
		f.pending = append(f.pending, p)
		if old := f.previous[id]; old != nil && old.driver == nil && old.matches(n) {
			replacement = n.fallback
			if replacement == nil {
				replacement = old.fallback
			}
		}
	}
	if replacement != nil && !n.hidden {
		gtx.Constraints = layout.Exact(size)
		if n.props.Disabled {
			gtx = gtx.Disabled()
		}
		replacement.Layout(gtx)
	}
	return dims
}

func (r *renderer) commit(f *frame) {
	next := make(map[identity]*slot, len(f.pending))
	for _, p := range f.pending {
		if next[p.id] != nil {
			f.host.Logf(platform.Error, "native: duplicate key %q", p.id.key)
			continue
		}
		s := f.previous[p.id]
		delete(f.previous, p.id)
		if s != nil && (!s.matches(p.n) || s.parent != f.host.NativeHandle() || s.retry(p.n)) {
			s.close()
			s = nil
		}
		if s == nil {
			s = &slot{host: f.host, parent: f.host.NativeHandle(), n: p.n, target: p.n.target}
			s.mount(r)
		}
		next[p.id] = s
		s.update(p, f.area)
	}
	for _, s := range f.previous {
		s.close()
	}
	if len(next) == 0 {
		delete(r.windows, f.host)
	} else {
		r.windows[f.host] = next
	}
}

type slot struct {
	host                 platform.Host
	parent               uintptr
	id                   uint64
	n                    *node
	driver               driver
	last                 propertiesState
	liveValue            string
	target               string
	bounds               Bounds
	initialized, focused bool
	fallback             ui.Element
	policy               app.NativeFallback
}

// A different media source can recover from a failed load without a new key.
func (s *slot) retry(n *node) bool {
	if s.driver != nil || s.last.Value == n.props.Value {
		return false
	}
	switch n.props.Kind {
	case "pdf", "video", "map":
		return true
	}
	return false
}

func (s *slot) matches(n *node) bool {
	if s.n.props.Kind != n.props.Kind || s.target != n.target {
		return false
	}
	if n.widget == nil {
		return s.n.widget == nil
	}
	return reflect.TypeOf(n.widget).Comparable() && n.widget == s.n.widget
}

var ids atomic.Uint64
var listeners sync.Map

func (p propertiesState) validate() error {
	switch p.Kind {
	case "pdf", "video":
		u, err := url.Parse(p.Value)
		if err == nil {
			switch u.Scheme {
			case "https", "http", "content":
				if u.Host != "" {
					return nil
				}
			case "file":
				if u.Host == "" && strings.HasPrefix(u.Path, "/") {
					return nil
				}
			case "blob":
				if runtime.GOOS == "js" && u.Opaque != "" {
					return nil
				}
			}
		}
		return fmt.Errorf("native %s: expected an absolute media URL", p.Kind)
	case "map":
		lat, lon, ok := strings.Cut(p.Value, ",")
		x, errX := strconv.ParseFloat(lat, 64)
		y, errY := strconv.ParseFloat(lon, 64)
		if !ok || errX != nil || errY != nil || !(math.Abs(x) <= 90 && math.Abs(y) <= 180) {
			return fmt.Errorf("native map: invalid latitude or longitude")
		}
	}
	return nil
}

func (s *slot) mount(r *renderer) {
	var err error
	n := s.n
	switch {
	case n.target != "" && n.target != runtime.GOOS && !(runtime.GOOS == "js" && n.target == "web"):
		err = platform.ErrNotSupported
	case n.props.Kind == "custom":
		if n.widget == nil || reflect.ValueOf(n.widget).Kind() != reflect.Pointer || reflect.ValueOf(n.widget).IsNil() {
			err = fmt.Errorf("native: custom widget must be a non-nil pointer")
		} else if err = n.widget.Mount(Host{s.host}); err == nil {
			n.widget.SetVisible(false)
			s.driver = &custom{Widget: n.widget}
		}
	default:
		s.id = ids.Add(1)
		listeners.Store(s.id, s)
		s.driver, err = r.open(s.host, n.props.Kind, s.id)
	}
	if err != nil {
		s.fail(err)
	}
}

func (s *slot) fail(err error) {
	listeners.Delete(s.id)
	if s.driver != nil {
		s.driver.close()
		s.driver = nil
		if s.initialized && s.n.unmounted != nil {
			s.n.unmounted()
		}
	}
	if h, ok := s.host.(interface{ NativeFallback() app.NativeFallback }); ok {
		s.policy = h.NativeFallback()
	}
	s.host.Post(func() {
		if s.n == nil {
			return
		}
		if s.n.failed != nil {
			s.n.failed(err)
		} else if s.policy == FallbackError || (s.policy == FallbackGiode && s.fallback == nil && s.n.fallback == nil) {
			s.host.Logf(platform.Error, "native %s: %v", s.n.props.Kind, err)
		}
	})
}

func (s *slot) update(p *pending, area image.Rectangle) {
	s.n = p.n
	props := p.n.props
	props.Dark = properties.CurrentMode() == properties.ModeDark
	if props.Accent != "" {
		props.Accent = properties.CalcColorReverse(properties.ResolveColor(props.Accent))
	}
	if p.scale <= 0 {
		p.scale = 1
	}
	needsFallback := s.driver == nil && s.policy == FallbackGiode && s.n.fallback == nil && s.fallback == nil
	if !s.initialized || !sameProps(props, s.last) || needsFallback {
		// Preserve user edits (including the caret) when only the theme or
		// another unrelated prop changed. Reconcile controlled edits just once.
		requested := props
		write := !s.initialized || (props.Value != s.last.Value && props.Value != s.liveValue)
		if !s.initialized || props.Value != s.last.Value {
			s.liveValue = props.Value
		}
		props.Value = s.liveValue
		if s.driver != nil {
			err := props.validate()
			if err == nil {
				err = s.driver.apply(props, write)
			}
			if err != nil {
				s.fail(err)
			}
		}
		if s.driver == nil && s.policy == FallbackGiode && s.n.fallback == nil {
			s.fallback = s.replacement(props)
		}
		s.last = requested
	}
	if s.driver == nil {
		s.initialized = true
		return
	}
	b := Bounds{
		Frame: image.Rectangle{Max: p.size}.Add(p.origin).Add(area.Min),
		Clip:  p.visible().Add(area.Min).Intersect(area), Scale: p.scale,
	}
	if b != s.bounds || !s.initialized {
		s.driver.place(b)
		s.bounds = b
	}
	if !s.initialized && s.n.mounted != nil {
		s.host.Post(func() {
			if s.driver != nil && s.n.mounted != nil {
				s.n.mounted(View{s})
			}
		})
	}
	if s.n.focus && !s.focused && !b.Clip.Empty() {
		if err := s.driver.focus(); err != nil {
			s.report(err)
		}
		s.focused = true
	}
	s.initialized = true
}

func sameProps(a, b propertiesState) bool {
	return a.Kind == b.Kind && a.Label == b.Label && a.Placeholder == b.Placeholder && a.Value == b.Value &&
		a.AccessibilityLabel == b.AccessibilityLabel && a.Accent == b.Accent && a.Disabled == b.Disabled &&
		a.Dark == b.Dark && a.FontSize == b.FontSize && slices.Equal(a.Options, b.Options)
}

func (s *slot) close() {
	listeners.Delete(s.id)
	if s.driver != nil {
		s.driver.close()
		s.driver = nil
		if f := s.n.unmounted; f != nil {
			f()
		}
	}
	s.n = nil
}

func (s *slot) report(err error) {
	if s.n.failed != nil {
		s.n.failed(err)
	} else {
		s.host.Logf(platform.Error, "native: %v", err)
	}
}

// Native code retains only an integer token. Both lookup and delivery
// check lifetime, including when a queued event outlives its window.
func notify(id uint64, value string) {
	if v, ok := listeners.Load(id); ok {
		s := v.(*slot)
		s.host.Post(func() {
			if s.driver != nil {
				s.deliver(value)
			}
		})
	}
}

func (s *slot) deliver(value string) {
	n := s.n
	if n == nil || n.props.Disabled || n.hidden || (s.driver != nil && s.bounds.Clip.Empty()) {
		return
	}
	switch n.props.Kind {
	case "button", "floating":
		if n.click != nil {
			n.click()
		}
	default:
		s.liveValue = value
		if n.change != nil {
			if err := n.change(value); err != nil {
				s.report(err)
			}
		}
	}
}
