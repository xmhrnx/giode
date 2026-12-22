package ui

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"github.com/skip2/go-qrcode"
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func unitValue(v float32) float32 {
	if !(v > 0) {
		return 0
	}
	return min(v, 1)
}

// RingProgress draws a complete circular track. Values are fractions.
func RingProgress(value float32, st ...Styles) Element { return arcMeter(value, false, st) }

// SemiCircleProgress draws the upper half of a circular track.
func SemiCircleProgress(value float32, st ...Styles) Element { return arcMeter(value, true, st) }

func arcMeter(value float32, semi bool, st []Styles) Element {
	s := styles.Merge(Styles{Width: 112, Height: 112, Color: "theme.primary", Background: "theme.border"}, st...)
	if semi && (len(st) == 0 || st[0].Height == 0) {
		s.Height = s.Height/2 + 6
	}
	track := s.Background
	s.Background = ""
	value = unitValue(value)
	label := fmt.Sprintf("%.0f%%", value*100)
	return AccessibleGroup(SemanticNode{Kind: SemanticProgress, Value: label}, Canvas(s, func(p *Painter) {
		x, y := p.Width()/2, p.Height()/2
		start, sweep := float32(0), float32(360)
		if semi {
			start, sweep, y = -90, 180, p.Height()-5
		}
		r := min(x, y) - 5
		if r <= 0 {
			return
		}
		width := min(float32(9), r/3)
		p.Arc(x, y, r, width, start, sweep, track)
		if value > 0 {
			p.Arc(x, y, r, width, start, sweep*value, s.Color)
		}
		if semi {
			y -= r / 3
		}
		if r >= 24 {
			p.Text(x, y, label, TextAnchorCenter, Styles{FontSize: 14, FontWeight: "semibold"})
		}
	}))
}

// Skeleton reserves a loading placeholder. Motion follows reduced-motion settings.
func Skeleton(st ...Styles) Element {
	return dom.Alternative(nativeSkeleton(st...), func() dom.Node {
		return dom.Styled("span", styles.Merge(Styles{}, st...)).With("class", "g-skeleton").With("aria-hidden", true)
	})
}

func nativeSkeleton(st ...Styles) Element {
	s := styles.Merge(Styles{Width: -1, Height: 16, BorderRadius: 6, Background: "theme.border"}, st...)
	return Raw(func(gtx Context) Dimensions {
		draw := s
		if !kit.ReducedMotion() && !elements.Measuring() {
			draw.Opacity = properties.Opacity(.65 + .25*math.Sin(float64(gtx.Now.UnixMilli())/260))
			kit.RequestFrameAt(gtx, gtx.Now.Add(time.Second/30))
		}
		return Box(draw).Layout(gtx)
	})
}

// QRCode encodes the text with a four-module quiet zone. Oversized payloads
// render an error instead of producing a truncated code.
func QRCode(text string, st ...Styles) Element {
	qr, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return Text(err.Error(), Styles{Color: "theme.danger"})
	}
	bits := qr.Bitmap()
	s := styles.Merge(Styles{Width: 180, Height: 180, Color: "#000000", Background: "#ffffff"}, st...)
	return Canvas(s, func(p *Painter) {
		n := float32(len(bits))
		step := min(p.Width(), p.Height()) / n
		dx, dy := (p.Width()-step*n)/2, (p.Height()-step*n)/2
		p.Rect(0, 0, p.Width(), p.Height(), 0, s.Background)
		for j, row := range bits {
			for start := 0; start < len(row); {
				if !row[start] {
					start++
					continue
				}
				end := start + 1
				for end < len(row) && row[end] {
					end++
				}
				p.Rect(dx+float32(start)*step, dy+float32(j)*step, step*float32(end-start), step, 0, s.Color)
				start = end
			}
		}
	})
}

// NumberFormatter groups thousands and keeps the requested fractional digits.
func NumberFormatter(value float64, decimals int, st ...Styles) *TextElement {
	return Text(formattedNumber(value, decimals), st...)
}
func formattedNumber(value float64, decimals int) string {
	s := strconv.FormatFloat(value, 'f', max(0, min(decimals, 15)), 64)
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return s
	}
	integer, frac, ok := strings.Cut(s, ".")
	sign := ""
	if strings.HasPrefix(integer, "-") {
		sign = "-"
		integer = integer[1:]
	}
	var b strings.Builder
	b.WriteString(sign)
	for i, c := range integer {
		if i > 0 && (len(integer)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if ok {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	return b.String()
}

// RollingNumberElement animates a change in the displayed number.
type RollingNumberElement struct {
	from, current, target float64
	start                 time.Time
	duration              time.Duration
	decimals              int
	st                    []Styles
}

// RollingNumber animates a change with SetValue. Set Duration or Decimals on the returned element.
func RollingNumber(value float64, st ...Styles) *RollingNumberElement {
	return &RollingNumberElement{from: value, target: value, current: value, duration: 320 * time.Millisecond, st: st}
}
func (r *RollingNumberElement) SetValue(v float64) {
	if math.IsInf(v, 0) || math.IsNaN(v) || math.IsInf(r.current, 0) || math.IsNaN(r.current) {
		r.current, r.target, r.from = v, v, v
		return
	}
	if v != r.target {
		r.from, r.target, r.start = r.current, v, time.Time{}
	}
}
func (r *RollingNumberElement) Duration(d time.Duration) *RollingNumberElement {
	r.duration = d
	return r
}
func (r *RollingNumberElement) Decimals(n int) *RollingNumberElement { r.decimals = n; return r }
func (r *RollingNumberElement) Layout(gtx Context) Dimensions {
	if !elements.Measuring() && r.current != r.target && !math.IsNaN(r.target) {
		if r.start.IsZero() {
			r.start = gtx.Now
		}
		if r.duration <= 0 || kit.ReducedMotion() || gtx.Now.Sub(r.start) >= r.duration {
			r.current = r.target
		} else {
			k := float64(gtx.Now.Sub(r.start)) / float64(r.duration)
			r.current = r.target + (r.from-r.target)*math.Pow(1-k, 3)
			kit.RequestFrame(gtx)
		}
	}
	return NumberFormatter(r.current, r.decimals, r.st...).Layout(gtx)
}

// TrackElement supplies a single normalized value or two ordered endpoints.
type TrackElement struct {
	webBefore, webAfter  image.Image
	webHue               bool
	hit                  *PressableElement
	st                   Styles
	low, high            float32
	two, upper, circular bool
	size                 image.Point
	changed              func(float32)
	ranged               func(float32, float32)
	draw                 func(*Painter)
}

func newTrack(base Styles, st []Styles) *TrackElement {
	t := &TrackElement{st: styles.Merge(base, st...), high: 1}
	t.hit = Pressable(func(PressState) Element { return Canvas(t.st, t.draw) }).
		DragThreshold(0).
		OnPress(func(e ClickEvent) { t.pick(e.Position, true) }).
		OnDragMove(func(e DragEvent) { t.pick(e.Position, false) }).
		Semantics(func(n *SemanticNode) {
			n.Kind = SemanticSlider
			n.Value = fmt.Sprintf("%.2f", t.Value())
			if t.two {
				n.Value = fmt.Sprintf("%.2f – %.2f", t.low, t.high)
			}
		})
	return t
}
func (t *TrackElement) Layout(gtx Context) Dimensions {
	if !elements.Measuring() && gtx.Focused(t.hit) {
		kit.MarkLive()
		t.keys(gtx)
	}
	dims := t.hit.Layout(gtx)
	if !elements.Measuring() {
		t.size = dims.Size
	}
	return dims
}

// Arrow keys adjust the active thumb. Space switches endpoints on a range.
func (t *TrackElement) keys(gtx Context) {
	for {
		ev, ok := gtx.Event(
			key.Filter{Focus: t.hit, Name: key.NameLeftArrow}, key.Filter{Focus: t.hit, Name: key.NameRightArrow},
			key.Filter{Focus: t.hit, Name: key.NameUpArrow}, key.Filter{Focus: t.hit, Name: key.NameDownArrow},
			key.Filter{Focus: t.hit, Name: key.NameHome}, key.Filter{Focus: t.hit, Name: key.NameEnd},
			key.Filter{Focus: t.hit, Name: key.NameSpace})
		if !ok {
			return
		}
		e, ok := ev.(key.Event)
		if !ok || e.State != key.Press {
			continue
		}
		v, step := t.low, float32(.01)
		if t.upper {
			v = t.high
		}
		if t.circular {
			step = 1.0 / 360
		}
		switch e.Name {
		case key.NameSpace:
			if t.two {
				t.upper = !t.upper
			}
			kit.RequestFrame(gtx)
			continue
		case key.NameRightArrow, key.NameUpArrow:
			v += step
		case key.NameLeftArrow, key.NameDownArrow:
			v -= step
		case key.NameHome:
			v = 0
		case key.NameEnd:
			v = 1
		}
		t.changeThumb(v)
		kit.RequestFrame(gtx)
	}
}

func (t *TrackElement) pick(pt image.Point, first bool) {
	if t.size.X < 1 || t.size.Y < 1 {
		return
	}
	v := float32(pt.X) / float32(t.size.X)
	if t.circular {
		x, y := float64(pt.X-t.size.X/2), float64(pt.Y-t.size.Y/2)
		v = float32(math.Mod(math.Atan2(x, -y)/(2*math.Pi)+1, 1))
	} else if t.two {
		v = (v - .04) / .92
	}
	if first {
		t.upper = t.two && (v > (t.low+t.high)/2 || t.high == 0)
	}
	t.changeThumb(v)
}
func (t *TrackElement) changeThumb(v float32) {
	if t.upper {
		t.ChangeRange(t.low, max(v, t.low))
	} else if t.two {
		t.ChangeRange(min(v, t.high), t.high)
	} else {
		if t.circular {
			v *= 360
		}
		t.Change(v)
	}
}
func (t *TrackElement) Value() float32 {
	dom.Observe(t)
	if t.circular {
		return t.low * 360
	}
	return t.low
}
func (t *TrackElement) SetValue(v float32) {
	if t.circular {
		v /= 360
	}
	t.low = min(unitValue(v), t.high)
}
func (t *TrackElement) Change(v float32) {
	old := t.low
	t.SetValue(v)
	if old != t.low && t.changed != nil {
		t.changed(t.Value())
	}
}
func (t *TrackElement) OnChange(fn func(float32)) *TrackElement { t.changed = fn; return t }
func (t *TrackElement) Range() (float32, float32) {
	dom.Observe(t)
	return t.low, t.high
}
func (t *TrackElement) SetRange(low, high float32) {
	low, high = unitValue(low), unitValue(high)
	t.low, t.high = min(low, high), max(low, high)
}
func (t *TrackElement) ChangeRange(low, high float32) {
	a, b := t.Range()
	t.SetRange(low, high)
	if (t.low != a || t.high != b) && t.ranged != nil {
		t.ranged(t.low, t.high)
	}
}

// RangeSliderElement reports both endpoints together.
type RangeSliderElement struct{ *TrackElement }

func (r *RangeSliderElement) OnChange(fn func(float32, float32)) *RangeSliderElement {
	r.ranged = fn
	return r
}

// RangeSlider edits two endpoints from zero to one.
func RangeSlider(low, high float32, st ...Styles) *RangeSliderElement {
	t := newTrack(Styles{Width: -1, Height: 32, Color: "theme.primary"}, st)
	t.two = true
	t.SetRange(low, high)
	t.hit.Label("Range")
	t.draw = func(p *Painter) {
		l, r, y := p.Width()*.04, p.Width()*.96, p.Height()/2
		a, b := l+t.low*(r-l), l+t.high*(r-l)
		p.Line(l, y, r, y, 5, "theme.border")
		p.Line(a, y, b, y, 5, t.st.Color)
		for i, x := range []float32{a, b} {
			if t.hit.Focused() && (i == 1) == t.upper {
				p.Circle(x, y, 12, Alpha(t.st.Color, .26))
			}
			p.Circle(x, y, 8, t.st.Color)
			p.Circle(x, y, 5, "theme.surface")
		}
	}
	return &RangeSliderElement{t}
}

func hueColor(v float32) string { return fmt.Sprintf("hsl(%g 100%% 50%%)", v*360) }

// HueSlider selects a hue as a fraction of a turn.
func HueSlider(st ...Styles) *TrackElement { return gradientTrack("", st) }

// AlphaSlider selects opacity for the given color.
func AlphaSlider(color string, st ...Styles) *TrackElement { return gradientTrack(color, st) }
func gradientTrack(color string, st []Styles) *TrackElement {
	t := newTrack(Styles{Width: -1, Height: 26}, st)
	t.hit.Label("Hue")
	t.webHue = color == ""
	if color != "" {
		t.hit.Label("Opacity")
	}
	t.draw = func(p *Painter) {
		w, h := p.Width(), p.Height()
		for i := range 120 {
			v := float32(i) / 119
			c := hueColor(v)
			if color != "" {
				c = Mix(color, "theme.surface", float64(v))
			}
			p.Rect(w*float32(i)/120, 4, w/120+0.5, h-8, 0, c)
		}
		x := min(w-6, max(6, w*t.low))
		p.Circle(x, h/2, 8, "#ffffff")
		p.Circle(x, h/2, 5, "#1e293b")
	}
	return t
}

// AngleSlider selects a clockwise angle in degrees starting at twelve o'clock.
func AngleSlider(st ...Styles) *TrackElement { return dial(false, st) }

// ColorWheel selects a hue in degrees on a circular spectrum.
func ColorWheel(st ...Styles) *TrackElement { return dial(true, st) }
func dial(wheel bool, st []Styles) *TrackElement {
	t := newTrack(Styles{Width: 144, Height: 144, Color: "theme.primary"}, st)
	t.circular = true
	t.hit.Label("Angle")
	if wheel {
		t.hit.Label("Hue")
	}
	t.draw = func(p *Painter) {
		x, y := p.Width()/2, p.Height()/2
		r := min(x, y) - 9
		if r <= 0 {
			return
		}
		if wheel {
			for i := range 120 {
				p.Sector(x, y, r*.74, r, float32(i*3), 3.3, hueColor(float32(i)/120))
			}
		} else {
			p.Arc(x, y, r, 5, 0, 360, "theme.border")
			p.Arc(x, y, r, 5, 0, t.Value(), t.st.Color)
		}
		rad := float64(t.low) * 2 * math.Pi
		if wheel {
			r *= .87
		}
		dx, dy := x+float32(math.Sin(rad))*r, y-float32(math.Cos(rad))*r
		p.Circle(dx, dy, 8, "theme.surface")
		p.Circle(dx, dy, 5, t.st.Color)
		p.Text(x, y, fmt.Sprintf("%.0f°", t.Value()), TextAnchorCenter)
	}
	return t
}

// CompareSlider reveals the first image over the second with a draggable divider.
func CompareSlider(before, after image.Image, st ...Styles) *TrackElement {
	t := newTrack(Styles{Width: -1, Height: 240, Color: "#ffffff"}, st)
	t.low = .5
	t.hit.Label("Compare")
	t.webBefore, t.webAfter = before, after
	t.draw = func(p *Painter) {
		w, h := p.Width(), p.Height()
		x := t.low * w
		if after != nil {
			p.Image(after, 0, 0, w, h)
		}
		gtx := p.Context()
		cut := clip.Rect{Max: image.Pt(gtx.Dp(unit.Dp(x)), gtx.Dp(unit.Dp(h)))}.Push(gtx.Ops)
		if before != nil {
			p.Image(before, 0, 0, w, h)
		}
		p.Context()
		cut.Pop()
		p.Line(x, 0, x, h, 2, t.st.Color)
		p.Circle(x, h/2, 9, t.st.Color)
	}
	return t
}

// Marquee scrolls one child across a clipped viewport at speed dp per second.
func Marquee(speed float32, content Element, st ...Styles) Element {
	return dom.Alternative(nativeMarquee(speed, content, st...), func() dom.Node {
		return dom.Styled("div", styles.Merge(Styles{}, st...), dom.El("div", dom.Attrs{"style": fmt.Sprintf("animation-duration:%gs", 800/max(1, speed))}, content)).With("class", "g-marquee")
	})
}

func nativeMarquee(speed float32, content Element, st ...Styles) Element {
	return Box(styles.Merge(Styles{Width: -1, Overflow: OverflowHidden}, st...), Raw(func(gtx Context) Dimensions {
		w := gtx.Constraints.Max.X
		if elements.IsUnbounded(w) {
			return content.Layout(gtx)
		}
		child := gtx
		child.Constraints.Min = image.Point{}
		child.Constraints.Max.X = 1000000
		dims := elements.Measure(child, content)
		x := 0
		if speed != 0 && !kit.ReducedMotion() && !elements.Measuring() {
			period := float64(max(1, w+dims.Size.X))
			x = -int(math.Mod(float64(gtx.Now.UnixMilli())/1000*math.Abs(float64(speed)), period))
			if x < -dims.Size.X {
				x += int(period)
			}
			if speed < 0 {
				x = w - dims.Size.X - x
			}
			kit.RequestFrame(gtx)
		}
		pos := image.Pt(x, 0)
		defer op.Offset(pos).Push(gtx.Ops).Pop()
		defer elements.PushOffset(pos)()
		content.Layout(child)
		return Dimensions{Size: gtx.Constraints.Constrain(image.Pt(w, dims.Size.Y))}
	}))
}

// Tilt tilts content in response to pointer movement.
func Tilt(content Element, st ...Styles) Element {
	return dom.Alternative(nativeTilt(content, st...), func() dom.Node {
		return dom.Styled("div", styles.Merge(Styles{}, st...), content).With("class", "g-tilt")
	})
}

func nativeTilt(content Element, st ...Styles) Element {
	var tag int
	var angle float32
	var size image.Point
	return Raw(func(gtx Context) Dimensions {
		if !elements.Measuring() {
			for {
				ev, ok := gtx.Event(pointer.Filter{Target: &tag, Kinds: pointer.Move | pointer.Leave | pointer.Cancel})
				if !ok {
					break
				}
				e := ev.(pointer.Event)
				angle = 0
				if e.Kind == pointer.Move && size.X > 0 && !kit.ReducedMotion() {
					angle = 8 * (e.Position.X/float32(size.X) - .5)
				}
			}
		}
		s := styles.Merge(Styles{}, st...)
		s.Transform.Rotate += angle
		dims := Box(s, content).Layout(gtx)
		if !elements.Measuring() {
			size = dims.Size
			defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
			defer pointer.PassOp{}.Push(gtx.Ops).Pop()
			event.Op(gtx.Ops, &tag)
		}
		return dims
	})
}

// Range returns the low and high ends of the selected interval.
func (r *RangeSliderElement) Range() (float32, float32) {
	dom.Observe(r)
	return r.TrackElement.Range()
}
