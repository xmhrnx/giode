package titlebar

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (t *TitleBar) WebNode() dom.Node {
	return dom.Styled("header", t.st, t.leading, t.icon, t.title, t.trailing).With("class", "g-group")
}

func (f *flexElement) WebNode() dom.Node { return dom.El("div", dom.Attrs{"style": "flex:1"}, f.el) }
