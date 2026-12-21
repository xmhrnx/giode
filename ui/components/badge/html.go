package badge

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (b *Badge) WebNode() dom.Node {
	tag := dom.Styled("span", b.st, b.text).With("class", "g-pill")
	if b.target == nil {
		return tag
	}
	return dom.El("span", dom.Attrs{"class": "g-badge"}, b.target, tag)
}
