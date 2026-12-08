package box

import (
	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
)

// stretchedElement lays an element out with stretchChild.
type stretchedElement struct {
	child base.Element
	box   base.Element
	axis  layout.Axis
}

// stretchCross raises the cross-axis minimum to the largest child's
// cross size, for AlignStretch: Gio's flex passes that minimum to every
// child, so all of them grow to the largest. The children are measured
// through the same flex, each at the main-axis size it will get - a
// growing child its share of what's left, not the whole axis: text and
// grids are taller when narrower, and a child measured wider than it
// ends up comes out too short for the rest.
func stretchCross(gtx layout.Context, flex layout.Flex, children []base.Element, mainMax int) layout.Constraints {
	cs := gtx.Constraints
	axis := flex.Axis
	mgtx := gtx
	if axis == layout.Horizontal {
		mgtx.Constraints.Min.Y = 0
	} else {
		mgtx.Constraints.Min.X = 0
	}
	kids := make([]layout.FlexChild, len(children))
	for i, c := range children {
		kids[i] = flexChild(c, axis, mainMax, mainWidget(c, axis, mainMax), false)
	}
	d := base.Measure(mgtx, flexMeasure{flex: flex, kids: kids})
	if axis == layout.Horizontal {
		cs.Min.Y = max(cs.Min.Y, min(d.Size.Y, cs.Max.Y))
	} else {
		cs.Min.X = max(cs.Min.X, min(d.Size.X, cs.Max.X))
	}
	return cs
}

// flexMeasure lays children out with a Gio flex, for Measure.
type flexMeasure struct {
	flex layout.Flex
	kids []layout.FlexChild
}

func (m flexMeasure) Layout(gtx layout.Context) layout.Dimensions {
	return m.flex.Layout(gtx, m.kids...)
}

// stretchChild lays a child of an AlignStretch container out at exactly
// the cross size stretchCross settled on: a Box without its own cross
// size fills it, as an element sized by its content wouldn't.
func stretchChild(child base.Element, w layout.Widget, axis layout.Axis) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		box, _ := child.(*BoxElement)
		if axis == layout.Horizontal {
			if gtx.Constraints.Min.Y > 0 {
				gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
				if box != nil {
					box.stretchY = true
					defer func() { box.stretchY = false }()
				}
			}
		} else if gtx.Constraints.Min.X > 0 {
			gtx.Constraints.Max.X = gtx.Constraints.Min.X
			if box != nil {
				box.stretchX = true
				defer func() { box.stretchX = false }()
			}
		}
		return w(gtx)
	}
}

func (s stretchedElement) Layout(gtx layout.Context) layout.Dimensions {
	return stretchChild(s.box, s.child.Layout, s.axis)(gtx)
}
