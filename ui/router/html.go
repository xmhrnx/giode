package router

import (
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func (r *Router) WebNode() dom.Node {
	r.syncBrowser()
	n := dom.El("div", nil)
	if view := r.view(r.Current()); view != nil {
		n = n.Add(view())
	}
	return n
}

func (r *Router) Link(path, text string, st ...styles.Styles) elements.Element {
	return dom.Alternative(r.nativeLink(path, text, st...), func() dom.Node {
		return dom.Styled("a", styles.Merge(styles.Styles{}, st...), text).With("href", "#"+path).With("onclick", func() { r.Push(path) })
	})
}
