package virtuallist

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (l *List) WebNode() dom.Node {
	count := max(0, l.count())
	v := &l.web
	l.n = count
	l.viewportH = v.HeightOrDefault()
	width := max(1, v.Width)
	if v.Width == 0 {
		width = max(1, int(l.minCellWidth))
	}
	cols, height := 1, max(1, int(l.itemH))
	if l.minCellWidth > 0 {
		l.gap = max(0, int(l.st.Gap))
		l.rowGap = l.gap
		if l.st.RowGap > 0 {
			l.rowGap = int(l.st.RowGap)
		}
		cols = max(1, (width+l.gap)/(int(l.minCellWidth)+l.gap))
		if l.itemH == 0 {
			height = max(1, (width+l.gap)/cols-l.gap)
		}
		if l.columns > 0 && (cols != l.columns || height != l.itemPx) {
			l.offset = float32(l.first / cols * (height + l.rowGap))
		}
	}
	l.columns, l.itemPx, l.stride = cols, height, height+l.rowGap
	if v.Height > 0 {
		l.resolveScroll()
	}
	l.offset = l.clamp(l.offset)
	v.Top = int(l.offset)
	l.first, l.last = l.visibleItems(width)
	start := max(0, v.Top/l.stride-l.overscan) * cols
	end := min(count, ((v.Top+l.viewportH-1)/l.stride+1+l.overscan)*cols)
	css := dom.CSS(l.st, false) + dom.ViewportCSS
	n := v.Observe(dom.El("div", dom.Attrs{"role": "list", "style": css}), func() {
		l.offset = float32(v.Top)
		reached := v.Top >= v.Max-1
		if reached && !l.wasAtEnd && l.onReachEnd != nil {
			l.onReachEnd()
		}
		l.wasAtEnd = reached
	})
	inner := dom.El("div", dom.Attrs{"style": fmt.Sprintf("display:grid;grid-template-columns:repeat(%d,minmax(0,1fr));column-gap:%dpx;row-gap:%dpx;grid-auto-rows:%dpx", cols, l.gap, l.rowGap, height)})
	n = n.Add(dom.Spacer(start/cols*l.stride, false))
	for i := start; i < end; i++ {
		row := dom.El("div", dom.Attrs{"role": "listitem", "aria-posinset": i + 1, "aria-setsize": count, "class": "g-row", "data-g-key": i, "style": "overflow:hidden"}, l.item(i))
		if l.onActivate != nil {
			row = row.With("onclick", func() { l.onActivate(i) }).With("tabindex", 0).With("role", "button")
		}
		if l.onFocus != nil {
			row = row.With("tabindex", 0).With("onfocus", func() { l.onFocus(i) })
		}
		inner = inner.Add(row)
	}
	return n.Add(inner, dom.Spacer(((count+cols-1)/cols-(end+cols-1)/cols)*l.stride, false))
}
