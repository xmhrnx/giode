package input

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (i *Input) WebNode() webdom.Node {
	attrs := map[string]any{"placeholder": i.placeholder, "required": i.required, "readonly": i.editor.ReadOnly, "style": webdom.CSS(i.st, false), "aria-invalid": i.invalid != ""}
	label := i.label
	if label == "" {
		label = i.placeholder
	}
	if label != "" {
		attrs["aria-label"] = label
	}
	if !i.editor.ReadOnly {
		attrs["oninput"] = i.ChangeText
		if i.validateOnBlur != nil || i.onBlur != nil {
			attrs["onblur"] = func() {
				if i.validateOnBlur != nil {
					i.validateOnBlur()
				}
				if i.onBlur != nil {
					i.onBlur()
				}
			}
		}
		if i.onFocus != nil {
			attrs["onfocus"] = i.onFocus
		}
		if i.onSubmit != nil {
			attrs["onkeydown"] = func(key string) {
				if key == "Enter" {
					i.SubmitText()
				}
			}
		}
	}
	if !i.editor.SingleLine {
		return webdom.Node{Tag: "textarea", Attrs: attrs, Children: []any{i.Text()}}
	}
	if i.editor.Mask != 0 {
		attrs["type"] = "password"
	} else {
		attrs["value"] = i.Text()
	}
	if i.editor.MaxLen > 0 {
		attrs["maxlength"] = i.editor.MaxLen
	}
	return webdom.Node{Tag: "input", Attrs: attrs}
}
