package virtuallist

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (l *List) WebNode() dom.Node {
	count := l.count()
	start, end, nav := dom.Page(&l.webStart, count)
	css := dom.CSS(l.st, false) + ";overflow:auto"
	if l.minCellWidth > 0 {
		css += fmt.Sprintf(";display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%%,%gpx),1fr));gap:%dpx", l.minCellWidth, l.gap)
	}
	n := dom.El("div", dom.Attrs{"role": "list", "style": css})
	for i := start; i < end; i++ {
		row := dom.El("div", dom.Attrs{"role": "listitem", "aria-posinset": i + 1, "aria-setsize": count, "class": "g-row"}, l.item(i))
		if l.onActivate != nil {
			row = row.With("onclick", func() { l.onActivate(i) }).With("tabindex", 0).With("role", "button")
		}
		if l.onFocus != nil {
			row = row.With("tabindex", 0).With("onfocus", func() { l.onFocus(i) })
		}
		n = n.Add(row)
	}
	if nav == nil {
		return n
	}
	return dom.El("div", nil, n, nav)
}
