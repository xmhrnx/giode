package webview

import (
	"image"

	"github.com/xmhrnx/giode/v2/internal/nativeview"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

type action int

const (
	navigate action = iota
	loadHTML
	back
	forward
	reload
	stop
)

type driver interface {
	place(image.Rectangle, float32)
	command(action, string) error
	close()
}

type event struct {
	url    string
	loaded bool
	err    error
}

type placement struct {
	view         *View
	origin, size image.Point
	scale        float32
	clip         *elements.VisibleClip
	covered      bool
}

type identity struct {
	key   string
	index int
}

type slot struct {
	host       platform.Host
	driver     driver
	controller *Controller
	view       *View
	source     document
	bounds     image.Rectangle
	scale      float32
}

type frame struct {
	host    platform.Host
	area    image.Rectangle
	pending []*placement
}

type renderer struct {
	windows map[platform.Host]map[identity]*slot
	open    func(platform.Host, func(event)) (driver, error)
}

// Like Giode's layout stacks, current is used only during the synchronous
// traversal. Native callbacks post events and never touch the layout.
var current *frame

func init() {
	platform.NativeViews = &renderer{windows: make(map[platform.Host]map[identity]*slot), open: newDriver}
}

func (r *renderer) Begin(host platform.Host, area image.Rectangle) func() {
	f := &frame{host: host, area: area}
	current = f
	nativeview.BeforePortal = f.beforePortal
	return func() {
		nativeview.BeforePortal = nil
		current = nil
		r.commit(f)
	}
}

// Native children sit above the GPU. Hide one while a dialog or popup
// overlaps it, keeping the page mounted and its history intact.
func (f *frame) beforePortal() func(image.Rectangle) {
	below := f.pending
	if len(below) == 0 {
		return nil
	}
	return func(bounds image.Rectangle) {
		for _, p := range below {
			if p.visible().Overlaps(bounds) {
				p.covered = true
			}
		}
	}
}

func (p *placement) visible() image.Rectangle {
	if p.covered {
		return image.Rectangle{}
	}
	bounds := image.Rectangle{Max: p.size}.Add(p.origin)
	if p.clip != nil {
		bounds = bounds.Intersect(p.clip.Rect())
	}
	return bounds
}

func (r *renderer) Detach(host platform.Host) {
	for _, s := range r.windows[host] {
		s.close()
	}
	delete(r.windows, host)
}

func (r *renderer) commit(f *frame) {
	old := r.windows[f.host]
	if len(f.pending) == 0 {
		r.Detach(f.host)
		return
	}
	next := make(map[identity]*slot, len(f.pending))
	for i, p := range f.pending {
		id := identity{key: p.view.key}
		if id.key == "" {
			id.index = i
		}
		if next[id] != nil {
			f.host.Logf(platform.Error, "webview: duplicate key %q", id.key)
			continue
		}
		s := old[id]
		if s == nil {
			s = &slot{host: f.host, view: p.view}
			var err error
			s.driver, err = r.open(f.host, s.emit)
			if err != nil {
				s.emit(event{err: err})
			}
		}
		delete(old, id)
		next[id] = s
		s.update(p, f.area)
	}
	for _, s := range old {
		s.close()
	}
	r.windows[f.host] = next
}

func (s *slot) close() {
	if c := s.controller; c != nil && c.slot == s {
		c.slot = nil
	}
	s.view = nil
	if s.driver != nil {
		s.driver.close()
		s.driver = nil
	}
}

func (s *slot) update(p *placement, area image.Rectangle) {
	if c := s.controller; c != nil && c != p.view.controller && c.slot == s {
		c.slot = nil
	}
	s.view = p.view
	if s.driver == nil {
		return
	}
	s.controller = p.view.controller
	if s.controller != nil {
		s.controller.slot = s
	}
	bounds := p.visible().Add(area.Min).Intersect(area)
	if s.bounds != bounds || s.scale != p.scale {
		s.bounds, s.scale = bounds, p.scale
		s.driver.place(bounds, p.scale)
	}
	if s.source == s.view.source {
		return
	}
	s.source = s.view.source
	if err := s.source.validate(); err != nil {
		s.emit(event{err: err})
		return
	}
	op := navigate
	if s.source.html || s.source.value == "" {
		op = loadHTML
	}
	if err := s.driver.command(op, s.source.value); err != nil {
		s.emit(event{err: err})
	}
}

func (s *slot) emit(e event) {
	s.host.Post(func() {
		v := s.view
		if v == nil {
			return
		}
		switch {
		case e.err != nil:
			if v.onError != nil {
				v.onError(e.err)
			} else {
				s.host.Logf(platform.Error, "webview: %v", e.err)
			}
		case e.loaded:
			if v.onLoad != nil {
				v.onLoad(e.url)
			}
		case v.onNavigate != nil:
			v.onNavigate(e.url)
		}
	})
}
