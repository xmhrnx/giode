package richedit

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (e *RichEditor) WebNode() dom.Node {
	n := dom.Styled("div", e.style).With("class", "g-editor")
	if e.readOnly {
		return n.Add(dom.HTML(e.HTML()))
	}
	field := dom.El("div", dom.Attrs{"contenteditable": "true", "role": "textbox", "aria-multiline": true, "aria-label": e.placeholder, "oninput": dom.Bind(func(s string) { e.SelectAll(); e.InsertHTML(s) }, e.onChange != nil || e.onOps != nil)}, dom.HTML(e.HTML()))
	if e.onSubmit != nil {
		field = field.With("onkeydown", func(k string) {
			if k == "Enter" {
				e.onSubmit()
			}
		})
	}
	return n.Add(field)
}
