package divider

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (d *DividerElement) WebNode() webdom.Node {
	return webdom.Node{Tag: "hr", Attrs: map[string]any{"style": webdom.CSS(d.st, false)}}
}
