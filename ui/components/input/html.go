package input

import (
	"encoding/json"
	"strings"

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
	attrs["onselect"] = webdom.Bind(func(raw string) {
		var selection [2]int
		if json.Unmarshal([]byte(raw), &selection) == nil {
			i.SetSelection(selection[0], selection[1])
		}
	}, false)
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
		if i.onSubmit != nil && i.submitOn != SubmitNever && (i.submitOn != SubmitDefault || i.editor.SingleLine) {
			attrs["data-g-submit-input"] = int(i.submitOn)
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
		if k.onText != nil {
			n = n.With("oninput", k.onText)
		}
		n = n.With("data-g-keyboard", "").With("onkeydown", func(raw string) {
			var s string
			var ctrl, shift, alt, meta bool
			if json.Unmarshal([]byte(raw), &[]any{&s, &ctrl, &shift, &alt, &meta}) != nil {
				return
			}
			var mods key.Modifiers
			if ctrl {
				mods |= key.ModCtrl
			}
			if shift {
				mods |= key.ModShift
			}
			if alt {
				mods |= key.ModAlt
			}
			if meta {
				mods |= key.ModCommand
			}
			name := key.Name(s)
			if len([]rune(s)) == 1 {
				name = key.Name(strings.ToUpper(s))
			}
			if special, ok := browserKeys[s]; ok {
				name = special
			}
			if k.onKey != nil && k.onKey(key.Event{Name: name, Modifiers: mods, State: key.Press}) {
				return
			}
			if k.onText != nil && !ctrl && !meta && len([]rune(s)) == 1 {
				k.onText(s)
			}
		})
	}
	return n
}

var browserKeys = map[string]key.Name{"Enter": key.NameReturn, "Backspace": key.NameDeleteBackward, "Delete": key.NameDeleteForward, "ArrowLeft": key.NameLeftArrow, "ArrowRight": key.NameRightArrow, "ArrowUp": key.NameUpArrow, "ArrowDown": key.NameDownArrow, "Escape": key.NameEscape, "Tab": key.NameTab, " ": key.NameSpace}
