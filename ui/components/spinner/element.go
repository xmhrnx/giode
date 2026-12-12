package spinner

import (
	"image"
	"math"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// SpinnerElement renders the rotating arc.
type SpinnerElement struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	st styles.Styles

	kit.HoverTracker
	hoverSt *styles.Styles // set with OnHover
}

// OnHover sets styles applied while the pointer is over the spinner,
// merged on top of its base styles. Hover state lives in the element,
// so create it once and reuse it every frame; rebuilding it in the
// view function resets the hover on each frame.
func (s *SpinnerElement) OnHover(st styles.Styles) *SpinnerElement {
	s.Enable()
	s.hoverSt = &st
	return s
}

// Layout draws one frame of the animation and requests the next.
func (s *SpinnerElement) Layout(gtx layout.Context) layout.Dimensions {
	dims := s.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	s.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (s *SpinnerElement) layoutSelf(gtx layout.Context) layout.Dimensions {
	s.Update(gtx)
	st := s.st
	if s.Enabled() && s.Hovered() && s.hoverSt != nil {
		st = styles.Merge(s.st, *s.hoverSt)
	}

	st = st.Px(gtx.Metric)
	sizeX := int(st.Width)
	if sizeX <= 0 {
		sizeX = gtx.Dp(32)
	}
	sizeY := int(st.Height)
	if sizeY <= 0 {
		sizeY = sizeX
	}
	size := gtx.Constraints.Constrain(image.Pt(sizeX, sizeY))
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{}
	}
	radius := float32(size.X) / 2
	if float32(size.Y)/2 < radius {
		radius = float32(size.Y) / 2
	}
	if st.Color == "" {
		st.Color = "theme.primary"
	}
	c := properties.CalcColor(st.Color)

	off := op.Offset(image.Pt(size.X/2, size.Y/2)).Push(gtx.Ops)

	dt := float32((time.Duration(gtx.Now.UnixNano()) % time.Second).Seconds())
	startAngle := dt * math.Pi * 2
	endAngle := startAngle + math.Pi*1.5

	arcClip := clipArc(gtx.Ops, startAngle, endAngle, radius).Push(gtx.Ops)
	paintFill(gtx.Ops, c)
	arcClip.Pop()
	off.Pop()

	s.RegisterArea(gtx, image.Pt(0, 0), size, st.Cursor)

	// Keep animating while visible.
	kit.RequestFrame(gtx)
	// An indeterminate progress indicator to screen readers: busy.
	elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticProgress, Label: "Loading", Busy: true}, size)
	return layout.Dimensions{Size: size}
}
