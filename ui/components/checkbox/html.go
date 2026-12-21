package checkbox

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (c *Checkbox) WebNode() webdom.Node {
	change := func(v bool) {
		c.SetChecked(v)
		if c.onChange != nil {
			c.onChange(v)
		}
	}
	input := webdom.Node{Tag: "input", Attrs: map[string]any{"type": "checkbox", "checked": c.Checked(), "onchange": webdom.Bind(change, c.onChange != nil)}}
	return webdom.Node{Tag: "label", Attrs: map[string]any{"style": webdom.CSS(c.st, false)}, Children: []any{input, c.label}}
}
