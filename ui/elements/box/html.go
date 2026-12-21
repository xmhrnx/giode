package box

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (b *BoxElement) WebNode() webdom.Node {
	attrs := map[string]any{"style": webdom.CSS(b.st, true)}
	tag := "div"
	if b.press != nil {
		tag = "button"
		attrs["type"] = "button"
		attrs["onclick"] = b.press.Click
	}
	return webdom.Node{Tag: tag, Attrs: attrs, Children: []any{b.children}}
}
