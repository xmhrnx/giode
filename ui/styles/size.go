package styles

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/internal/stylevalue"
)

// ZeroPercent distinguishes an explicit "0%" from an omitted percentage.
const ZeroPercent = stylevalue.ZeroPercent

// HasPercent reports whether the element sizes itself against its parent.
func (s Styles) HasPercent(axis layout.Axis) bool {
	if axis == layout.Horizontal {
		return s.WidthPct != 0
	}
	return s.HeightPct != 0
}

// PercentSize resolves a percentage in a bounded viewport. An unset
// percentage or an unconstrained scrolling axis keeps its intrinsic size.
func PercentSize(limit int, percent float64) (int, bool) {
	if percent == ZeroPercent {
		return 0, true
	}
	if !(percent > 0) || limit >= 500000 {
		return 0, false
	}
	return int(float64(limit) * min(100, percent) / 100), true
}

// ConstrainSize applies percentages, fixed sizes and fill to pixel
// constraints. Convert dp lengths with Px before calling it.
func (s Styles) ConstrainSize(c layout.Constraints) layout.Constraints {
	if w, ok := PercentSize(c.Max.X, float64(s.WidthPct)); ok {
		c.Min.X, c.Max.X = w, w
	} else {
		c.Min.X, c.Max.X = s.Width.Constrain(c.Min.X, c.Max.X)
	}
	if h, ok := PercentSize(c.Max.Y, float64(s.HeightPct)); ok {
		c.Min.Y, c.Max.Y = h, h
	} else {
		c.Min.Y, c.Max.Y = s.Height.Constrain(c.Min.Y, c.Max.Y)
	}
	return c
}
