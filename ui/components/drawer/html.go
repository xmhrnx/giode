package drawer

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (d *Drawer) WebNode() dom.Node {
	n := dom.Dialog(d.open, d.label, d.st, func() dom.Node { return dom.El("div", nil, d.content()) })
	side := "left"
	if d.side != Left {
		side = "right"
	}
	return n.With("class", "g-drawer g-"+side)
}
