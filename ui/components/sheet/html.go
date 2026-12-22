package sheet

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (s *Sheet) WebNode() dom.Node {
	return dom.Dialog(s.open, s.title, s.st, func() dom.Node {
		n := dom.El("section", nil, dom.El("h2", nil, s.title), s.content())
		if s.footer != nil {
			n = n.Add(dom.El("footer", nil, s.footer()))
		}
		return n
	}).With("class", "g-sheet")
}
