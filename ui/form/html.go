package form

import (
	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

type fieldRow struct {
	elements.Element
	field   *Field
	control elements.Element
}

func (r fieldRow) WebNode() webdom.Node {
	fd := r.field
	fd.refresh()
	label := fd.Label
	if fd.required {
		label += " *"
	}
	children := []any{label, r.control}
	if fd.err != "" {
		children = append(children, webdom.Node{Tag: "span", Attrs: map[string]any{"aria-live": "polite"}, Children: []any{fd.err}})
	}
	tag := "label"
	if p, ok := r.control.(webdom.Provider); ok && p.WebNode().Tag == "label" {
		tag = "div"
	}
	return webdom.Node{Tag: tag, Attrs: map[string]any{"style": "display:flex;flex-direction:column;gap:4px"}, Children: children}
}

type summary struct {
	elements.Element
	form *Form
}

func (s summary) WebNode() webdom.Node {
	n := webdom.Node{Tag: "div", Attrs: map[string]any{"role": "alert"}}
	if s.form.attempted {
		for _, fd := range s.form.fields {
			fd.refresh()
			if fd.err != "" {
				n.Children = append(n.Children, webdom.Node{Tag: "div", Children: []any{fd.Label + ": " + fd.err}})
			}
		}
	}
	return n
}
