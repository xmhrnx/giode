package input

import (
	"gioui.org/io/key"
	"github.com/xmhrnx/giode/v2/internal/webdom"
)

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
		attrs["oninput"] = webdom.Bind(i.ChangeText, i.onChange != nil)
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
	if !i.editor.SingleLine && i.editor.Mask == 0 {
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

func (k *KeyboardInput) WebNode() webdom.Node {
	n := webdom.El("div", webdom.Attrs{"tabindex": 0, "aria-label": k.label, "onfocus": k.onFocus, "onblur": k.onBlur}, k.content)
	if k.onText != nil || k.onKey != nil {
		n = n.With("onkeydown", func(s string) {
			if k.onKey != nil && k.onKey(key.Event{Name: key.Name(s), State: key.Press}) {
				return
			}
			if k.onText != nil && len([]rune(s)) == 1 {
				k.onText(s)
			}
		})
	}
	return n
}
