package progress

import (
	"image"
	"math"
	"strconv"

	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// ProgressElement is the bar: a rounded track box holding a row of the
// fill and the rest, sized by flex growth in proportion to the value.
type ProgressElement struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	value float32
	st    styles.Styles
	// label names the bar for screen readers (Label).
	label string

	kit.HoverTracker
	hoverSt *styles.Styles // set with OnHover
}

// OnHover sets styles applied while the pointer is over the bar,
// merged on top of its base styles. Hover state lives in the element,
// so create it once and reuse it every frame; rebuilding it in the
// view function resets the hover on each frame.
func (p *ProgressElement) OnHover(st styles.Styles) *ProgressElement {
	p.Enable()
	p.hoverSt = &st
	return p
}

// Label names the bar for screen readers ("Uploading report.pdf"),
// which read its value as a percentage. It returns p for chaining.
func (p *ProgressElement) Label(s string) *ProgressElement {
	p.label = s
	return p
}

// growScale is the flex growth the fill and the rest share: the value
// in thousandths.
const growScale = 1000

// Layout lays the bar out.
func (p *ProgressElement) Layout(gtx layout.Context) layout.Dimensions {
	dims := p.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	p.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (p *ProgressElement) layoutSelf(gtx layout.Context) layout.Dimensions {
	p.Update(gtx)
	st := p.st
	if p.Enabled() && p.Hovered() && p.hoverSt != nil {
		st = styles.Merge(p.st, *p.hoverSt)
	}
	dims := p.bar(st).Layout(gtx)
	p.RegisterArea(gtx, image.Point{}, dims.Size, st.Cursor)
	v := float64(min(max(p.value, 0), 1))
	elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticProgress, Label: p.label,
		Value: strconv.Itoa(int(v*100+0.5)) + "%", Min: 0, Max: 1, Now: v}, dims.Size)
	return dims
}

// bar builds the elements for st: the track, and the fill at the start
// of a row, so right to left it fills from the right.
func (p *ProgressElement) bar(st styles.Styles) elements.Element {
	height := st.Height
	if height <= 0 {
		height = 8
	}
	track := st.Background
	if track == "" {
		track = "theme.border"
	}
	fill := st.Color
	if fill == "" {
		fill = "theme.primary"
	}
	v := float64(min(max(p.value, 0), 1))
	grow := int(math.Round(v * growScale))
	radius := properties.BorderRadius(height / 2)
	width := st.Width
	if width == 0 {
		width = -1
	}
	return elements.Box(styles.Styles{
		Width: width, WidthPct: st.WidthPct, Height: height, HeightPct: st.HeightPct,
		MinWidth: st.MinWidth, MaxWidth: st.MaxWidth, MinHeight: st.MinHeight, MaxHeight: st.MaxHeight,
		Background:   track,
		BorderRadius: radius,
		Overflow:     properties.OverflowHidden,
	},
		elements.Row(styles.Styles{Width: -1, Height: -1, Wrap: properties.WrapNoWrap},
			elements.Box(styles.Styles{
				Height: -1, FlexGrow: properties.FlexGrow(grow),
				Background: fill, BackgroundGradient: st.BackgroundGradient,
				BorderRadius: radius,
			}),
			elements.Box(styles.Styles{Height: -1, FlexGrow: properties.FlexGrow(growScale - grow)}),
		),
	)
}

// HasPercent reports whether the element needs its parent's full size.
func (p *ProgressElement) HasPercent(axis layout.Axis) bool { return p.st.HasPercent(axis) }
