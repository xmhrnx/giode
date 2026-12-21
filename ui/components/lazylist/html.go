package lazylist

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (l *List) WebNode() dom.Node {
	count := l.count()
	start, end, nav := dom.Page(&l.webStart, count)
	css := dom.CSS(l.st, false) + ";overflow:auto"
	css += fmt.Sprintf(";display:grid;gap:%gpx", l.gap)
	n := dom.El("div", dom.Attrs{"role": "list", "style": css})
	for i := start; i < end; i++ {
		row := dom.El("div", dom.Attrs{"role": "listitem", "aria-posinset": i + 1, "aria-setsize": count, "class": "g-row"}, l.item(i))

		n = n.Add(row)
	}
	if nav == nil {
		return n
	}
	return dom.El("div", nil, n, nav)
}
