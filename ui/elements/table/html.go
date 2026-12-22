package table

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (t *tableElement) WebNode() dom.Node {
	return dom.Styled("table", t.st, dom.El("tbody", nil, t.rows))
}

func (r *tableRowElement) WebNode() dom.Node {
	n := dom.Styled("tr", r.st)
	for _, cell := range r.cells {
		n = n.Add(dom.El("td", nil, cell))
	}
	return n
}
