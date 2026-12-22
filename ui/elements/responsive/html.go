package responsive

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (r *responsiveEl) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"data-g-responsive": true, "style": "width:100%;min-width:0"})
	for i, b := range r.bps {
		w := b.MaxWidth
		if w == 0 {
			w = b.Width
		}
		if b.View != nil {
			n = n.Add(dom.El("div", dom.Attrs{"data-width": w, "hidden": i != len(r.bps)-1}, b.View()))
		}
	}
	return n
}
