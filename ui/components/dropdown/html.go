package dropdown

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (s *Select) WebNode() webdom.Node {
	change := func(value string) {
		for i, v := range s.options {
			if value == v {
				s.SetSelected(i)
				if s.onChange != nil {
					s.onChange(i)
				}
				return
			}
		}
	}
	n := webdom.Node{Tag: "select", Attrs: map[string]any{"style": webdom.CSS(s.st, false), "onchange": webdom.Bind(change, s.onChange != nil)}}
	for i, v := range s.options {
		n.Children = append(n.Children, webdom.Node{Tag: "option", Attrs: map[string]any{"selected": i == s.selected}, Children: []any{v}})
	}
	return n
}
