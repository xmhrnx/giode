package scroll

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (s *Scroll) WebNode() dom.Node {
	overflow := "overflow:auto"
	if s.axis == Vertical {
		overflow = "overflow-y:auto;overflow-x:hidden"
	} else if s.axis == Horizontal {
		overflow = "overflow-x:auto;overflow-y:hidden"
	}
	n := dom.El("div", dom.Attrs{"tabindex": 0, "style": dom.CSS(s.st, false) + ";" + overflow}, s.content())
	n = n.With("data-g-top", int(s.offset)).With("data-g-left", int(s.offsetX))
	if s.anchor == AnchorBottom && (!s.measured || s.following) || s.offset == unbounded {
		n = n.With("data-g-bottom", "")
	}
	{
		n = n.With("onscroll", func(value string) {
			var y, x, h, w float32
			if _, err := fmt.Sscan(value, &y, &x, &h, &w); err != nil {
				return
			}
			s.offset = y
			s.offsetX = x
			s.pxPerDp = 1
			if s.onScroll != nil {
				s.onScroll(y, h)
			}
			bottom := y >= h-1
			if bottom && !s.wasAtBottom && s.onReachBottom != nil {
				s.onReachBottom()
			}
			s.wasAtBottom = bottom
			s.measured = true
			s.following = bottom && s.anchor == AnchorBottom
		})
	}
	return n
}
