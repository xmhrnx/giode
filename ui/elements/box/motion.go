package box

import (
	"image"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/state"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

type styleBreakpoints struct {
	original styles.Styles
	at       map[int]styles.Styles
}

// At merges the style at the largest minimum window width reached, in dp.
func (b *BoxElement) At(overrides map[int]styles.Styles) *BoxElement {
	b.breakpoints = &styleBreakpoints{b.st, overrides}
	return b
}
func (b *BoxElement) resolveWidth(width int) styles.Styles {
	if b.breakpoints == nil {
		return b.st
	}
	bp := b.breakpoints
	minWidth := -1
	for w := range bp.at {
		if w <= width && w > minWidth {
			minWidth = w
		}
	}
	if minWidth < 0 {
		return bp.original
	}
	return styles.Merge(bp.original, bp.at[minWidth])
}

// Shared animates changes of the box's screen rectangle between layouts,
// including moves between different views with the same ID.
func (b *BoxElement) Shared(id string) *BoxElement { b.shared = id; return b }

type placement struct {
	pos                 image.Point
	target, from, shown image.Rectangle
	start               time.Time
}

var sharedScope int

func (b *BoxElement) layoutShared(gtx layout.Context) layout.Dimensions {
	p := base.Keyed(&sharedScope, b.shared, func() *placement { return &placement{} })
	base.TrackPosition(&p.pos)
	m := op.Record(gtx.Ops)
	dims := b.layoutSelf(gtx)
	call := m.Stop()
	tr := b.st.Transition
	if tr.Duration <= 0 {
		tr.Duration = 240 * time.Millisecond
	}
	base.OnPlaced(func() {
		target := image.Rectangle{Min: p.pos, Max: p.pos.Add(dims.Size)}
		if target == p.target {
			return
		}
		if p.target.Empty() || kit.ReducedMotion() {
			p.shown = target
		}
		p.from, p.target, p.start = p.shown, target, gtx.Now
		if p.from != target {
			state.RequestRedraw()
		}
	})
	if p.target.Empty() || p.from == p.target || kit.ReducedMotion() {
		call.Add(gtx.Ops)
		return dims
	}
	t := float32(gtx.Now.Sub(p.start)) / float32(tr.Duration)
	if t >= 1 {
		p.from, p.shown = p.target, p.target
		call.Add(gtx.Ops)
		return dims
	}
	f := float64(tr.Easing.Apply(t))
	lerp := func(a, b int) int { return a + int(math.Round(float64(b-a)*f)) }
	at := func(a, b image.Point) image.Point { return image.Pt(lerp(a.X, b.X), lerp(a.Y, b.Y)) }
	p.shown = image.Rectangle{Min: at(p.from.Min, p.target.Min), Max: at(p.from.Max, p.target.Max)}
	offset := p.shown.Min.Sub(p.target.Min)
	size := p.shown.Size()
	transform := f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(size.X)/float32(max(1, dims.Size.X)), float32(size.Y)/float32(max(1, dims.Size.Y)))).Offset(f32.Pt(float32(offset.X), float32(offset.Y)))
	push := op.Affine(transform).Push(gtx.Ops)
	call.Add(gtx.Ops)
	push.Pop()
	kit.RequestFrame(gtx)
	return dims
}
