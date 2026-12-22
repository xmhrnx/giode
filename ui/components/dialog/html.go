package dialog

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (d *Dialog) WebNode() dom.Node {
	return dom.Dialog(d.open, d.label, d.st, func() dom.Node { return dom.El("div", nil, d.content()) })
}
