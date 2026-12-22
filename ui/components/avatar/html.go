package avatar

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (a *Avatar) WebNode() dom.Node {
	if a.img != nil {
		return dom.Image(a.img, a.name, a.st).With("class", "g-avatar")
	}
	return dom.Styled("span", a.st, Initials(a.name)).With("aria-label", a.name).With("class", "g-avatar")
}
