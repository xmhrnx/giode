package button

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (b *Button) WebNode() webdom.Node {
	attrs := map[string]any{"type": "button", "disabled": b.inert(), "style": webdom.CSS(b.st, false)}
	if b.loading {
		attrs["aria-busy"] = true
	}
	if b.variant != "" {
		attrs["class"] = "g-" + string(b.variant)
	}
	if b.onClick != nil && !b.inert() {
		attrs["onclick"] = func() {
			if !b.inert() {
				b.activations++
				b.onClick()
			}
		}
	}
	return webdom.Node{Tag: "button", Attrs: attrs, Children: []any{b.icon, b.label, b.trailing}}
}
