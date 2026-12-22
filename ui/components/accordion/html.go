package accordion

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (a *Accordion) WebNode() dom.Node {
	n := dom.Styled("div", a.st)
	group := dom.NewID()
	for i, it := range a.items {
		row := dom.El("details", dom.Attrs{"open": it.expanded, "ontoggle": dom.Bind(func(open bool) { a.SetExpanded(i, open) }, false)}, dom.El("summary", nil, it.label), it.content())
		if a.single {
			row = row.With("name", group)
		}
		n = n.Add(row)
	}
	return n
}
