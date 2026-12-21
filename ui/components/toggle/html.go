package toggle

import "github.com/xmhrnx/giode/v2/internal/webdom"

func (s *Switch) WebNode() webdom.Node {
	input := webdom.Node{Tag: "input", Attrs: map[string]any{"type": "checkbox", "role": "switch", "checked": s.on, "disabled": s.disabled, "onchange": s.Toggle}}
	return webdom.Node{Tag: "label", Attrs: map[string]any{"style": webdom.CSS(s.st, false)}, Children: []any{input, s.label}}
}
