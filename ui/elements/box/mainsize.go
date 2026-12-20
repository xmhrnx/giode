package box

import (
	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
)

// Percentage-aware children resolve their own size, including fractional
// values and min/max constraints. Older custom FlexHints elements expect
// an exact constraint computed by the parent.
type percentChild interface{ HasPercent(layout.Axis) bool }

func legacyPercent(child base.Element, axis layout.Axis, mainMax int) base.Element {
	if _, ok := child.(percentChild); !ok {
		if pct := base.FlexPercentOf(child, axis); pct > 0 {
			return &mainSized{el: child, axis: axis, size: mainMax * min(pct, 100) / 100}
		}
	}
	return child
}

// mainSized wraps an element to force its size on the flex main axis,
// used for percentage-sized flex children.
type mainSized struct {
	el   base.Element
	axis layout.Axis
	size int
}

func (s *mainSized) Layout(gtx layout.Context) layout.Dimensions {
	if s.axis == layout.Horizontal {
		gtx.Constraints.Min.X = s.size
		gtx.Constraints.Max.X = s.size
	} else {
		gtx.Constraints.Min.Y = s.size
		gtx.Constraints.Max.Y = s.size
	}
	return s.el.Layout(gtx)
}
