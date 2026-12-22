package splitpane

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (s *SplitPane) WebNode() dom.Node {
	axis, dim := "horizontal", "width"
	if s.axis != Horizontal {
		axis, dim = "vertical", "height"
	}
	size := fmt.Sprintf("%s:%g%%", dim, s.ratio*100)
	if s.fixed {
		size = fmt.Sprintf("%s:%gpx", dim, s.size)
	}
	first := dom.El("div", dom.Attrs{"style": size + fmt.Sprintf(";min-%s:%gpx", dim, s.minFirst)}, s.first())
	if s.onResize != nil {
		first = first.With("onresize", func(value string) {
			var ratio, dp float32
			if _, err := fmt.Sscan(value, &ratio, &dp); err == nil {
				s.ratio = ratio
				s.size = dp
				s.onResize(ratio, dp)
			}
		})
	}
	return dom.El("div", dom.Attrs{"class": "g-split g-" + axis}, first, dom.El("div", dom.Attrs{"style": fmt.Sprintf("min-%s:%gpx", dim, s.minSecond)}, s.second()))
}
