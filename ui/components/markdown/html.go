package markdown

import (
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func (s selectableDoc) WebNode() dom.Node { return dom.El("article", nil, s.doc) }
func (m mdImage) WebNode() dom.Node {
	return dom.El("img", dom.Attrs{"src": m.src, "alt": m.alt, "loading": "lazy"})
}

func (m displayMath) WebNode() dom.Node {
	return dom.Styled("div", m.st, m.el).With("aria-label", m.copyText)
}

func quote(el elements.Element) elements.Element {
	return dom.Alternative(nativeQuote(el), func() dom.Node { return dom.El("blockquote", nil, el) })
}
