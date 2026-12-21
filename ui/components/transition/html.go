package transition

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (t *Transition) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"hidden": !t.visible, "class": "g-transition", "style": fmt.Sprintf("animation-duration:%dms", t.duration.Milliseconds())}, t.child)
	if t.onDone != nil {
		n = n.With("onanimationend", func() { t.onDone(t.visible) })
	}
	return n
}
