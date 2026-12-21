package text

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (t *TextElement) WebNode() webdom.Node {
	n := webdom.Node{Tag: "span", Children: []any{t.str}}
	if t.st != nil {
		n.Attrs = map[string]any{"style": webdom.CSS(*t.st, false)}
	}
	return n
}
