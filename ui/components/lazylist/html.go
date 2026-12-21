package lazylist

import (
	"fmt"
	"sort"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

// Use a sparse prefix sum of deviations from the estimated row height.
// The list never walks unmounted rows to measure a scrollbar.
func (l *List) WebNode() dom.Node {
	v := &l.web
	old := l.n
	l.n = max(0, l.count())
	gap := int(l.gap)
	height := v.HeightOrDefault()
	if !l.started {
		l.following = l.following || l.anchor == AnchorBottom && !l.hasPending
		l.started = true
	}
	if l.anchorKey != nil && !l.following {
		if i := l.indexOf(l.anchorKey, min(l.anchorIdx, max(0, l.n-1))); i >= 0 && i != l.anchorIdx {
			shifted := make(map[int]int)
			for j, h := range v.Sizes {
				if k := j + i - l.anchorIdx; k >= 0 && k < l.n {
					shifted[k] = h
				}
			}
			v.Sizes = shifted
			l.anchorIdx = i
		}
	}
	if old > l.n {
		for i := range v.Sizes {
			if i >= l.n {
				delete(v.Sizes, i)
			}
		}
	}
	const estimate = 44
	indices := make([]int, 0, len(v.Sizes))
	for i := range v.Sizes {
		indices = append(indices, i)
	}
	sort.Ints(indices)
	diff := make([]int, len(indices)+1)
	for j, i := range indices {
		diff[j+1] = diff[j] + v.Sizes[i] - estimate
	}
	y := func(i int) int { return i*(estimate+gap) + diff[sort.SearchInts(indices, i)] }
	total := max(0, y(l.n)-gap)
	if l.anchorKey != nil {
		v.Top = y(l.anchorIdx) - l.anchorOff
	}
	if l.following {
		v.Top = total - height
	}
	if l.hasPending && v.Height > 0 {
		if i := l.indexOf(l.pendingKey, 0); i >= 0 {
			v.Top = y(i)
			free := height - (y(i+1) - y(i) - gap)
			switch l.pendingAlign {
			case AlignCenter:
				v.Top -= free / 2
			case AlignEnd:
				v.Top -= free
			}
		}
		l.hasPending = false
	}
	v.Top = max(0, min(total-height, v.Top+l.movedBy))
	l.movedBy = 0
	l.barOffset = float32(v.Top)
	index := func(pos int) int { return sort.Search(l.n, func(i int) bool { return y(i+1) > pos }) }
	l.first, l.last = index(v.Top), min(l.n-1, index(v.Top+height-1))
	l.anchorKey = nil
	if l.first < l.n {
		l.anchorIdx, l.anchorKey, l.anchorOff = l.first, l.key(l.first), y(l.first)-v.Top
	}
	start, end := index(v.Top-overscanDp), min(l.n, index(v.Top+height+overscanDp)+1)
	n := v.Observe(dom.El("div", dom.Attrs{"role": "list", "style": dom.CSS(l.st, false) + dom.ViewportCSS}), func() {
		if v.Top != int(l.barOffset) {
			l.anchorKey = nil
		}
		top, bottom := v.Top <= 0, v.Top >= v.Max-1
		l.following = l.anchor == AnchorBottom && bottom
		if top && !l.wasAtTop && l.onReachTop != nil {
			l.onReachTop()
		}
		if bottom && !l.wasAtEnd && l.onReachEnd != nil {
			l.onReachEnd()
		}
		l.wasAtTop, l.wasAtEnd = top, bottom
		if len(v.Sizes) > 2048 {
			for i := range v.Sizes {
				if i < start || i >= end {
					delete(v.Sizes, i)
				}
			}
		}
	})
	n = n.Add(dom.Spacer(y(start), false))
	for i := start; i < end; i++ {
		css := "display:flow-root"
		if i+1 < l.n {
			css += fmt.Sprintf(";margin-bottom:%dpx", gap)
		}
		if l.isHeader != nil && l.isHeader(i) {
			css += ";position:sticky;top:0"
		}
		n = n.Add(dom.El("div", dom.Attrs{"role": "listitem", "aria-posinset": i + 1, "aria-setsize": l.n, "data-g-key": fmt.Sprint(l.key(i)), "data-g-measure": i, "style": css}, l.item(i)))
	}
	return n.Add(dom.Spacer(total-y(end), false))
}
