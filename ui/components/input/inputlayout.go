package input

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Layout lays out and updates the field.
func (i *Input) Layout(gtx layout.Context) layout.Dimensions {
	dims := i.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	i.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (i *Input) layoutSelf(gtx layout.Context) layout.Dimensions {
	i.update(gtx)
	if i.pass == nil {
		i.pass = i.update
	}
	kit.HandleInput(i.pass)
	if i.focused {
		// A focused field receives key events and blinks its caret, so
		// cached ancestors must keep laying it out.
		kit.MarkLive()
		// A single-line field's return key reads Done (it submits and
		// closes the keyboard); a multi-line one's makes a new line.
		if kit.SetReturnKeyDone != nil {
			kit.SetReturnKeyDone(i.editor.SingleLine && i.editor.Submit)
		}
		if kit.SetAutofill != nil {
			kit.SetAutofill(int(i.autofillKind()))
		}
	}
	// Where the field is, for a tap outside it to dismiss the keyboard.
	elements.TrackPosition(&i.fieldOrigin)

	if i.field == nil {
		i.field = i.fieldBox()
	}
	dims := i.field.Layout(gtx)
	i.fieldSize = dims.Size
	if i.focused && gtx.Source.Enabled() {
		elements.SetKeyboardOwner(i)
		if !i.editor.ReadOnly {
			// Keys that type into it aren't app shortcuts.
			elements.MarkTyping()
		}
	}
	// A press anywhere on the field focuses it, not only on the text:
	// an empty or multiline field is mostly padding and blank space,
	// which on a touch screen otherwise makes it feel unresponsive.
	// The area passes presses through so the editor beneath still
	// places the caret and starts selections.
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &i.tap)
	area.Pop()
	pass.Pop()
	if i.editor.ReadOnly {
		kit.NoteFocusable(&i.editor)
	} else {
		kit.NoteTextField(gtx, &i.editor)
	}
	if !elements.SemanticsEnabled() {
		return dims
	}
	label := i.label
	if label == "" {
		label = i.placeholder
	}
	desc := ""
	if i.label != "" && i.placeholder != "" {
		desc = i.placeholder
	}
	if i.invalid != "" {
		desc = i.invalid
	}
	n := elements.SemanticNode{Kind: elements.SemanticInput, Label: label, Description: desc,
		Required: i.required, Invalid: i.invalid != "", Focused: i.focused, Target: i}
	if i.editor.Mask == 0 {
		// A password's caret would give its length away.
		n.Value = i.editor.Text()
		n.HasCaret = true
		n.Caret, n.Anchor = i.editor.Selection()
	}
	elements.RecordSemantic(gtx, n, dims.Size)
	return dims
}

// KeepsKeyboard reports whether a tap at p, in window coordinates,
// lands on the field, or anywhere while its edit menu shows (its menu
// and handles sit outside it; a tap elsewhere closes the menu first).
func (i *Input) KeepsKeyboard(p image.Point) bool {
	if i.menu.open {
		return true
	}
	return p.In(image.Rectangle{Min: i.fieldOrigin, Max: i.fieldOrigin.Add(i.fieldSize)})
}

// Styles and Invalid invalidate the wrapper when its border or sizing changes.
// The editor underneath still processes events and resolves colors every frame.
func (i *Input) fieldBox() elements.Element {
	st := styles.Merge(styles.Styles{
		Padding:      properties.SymmetricInset(12, 8),
		BorderWidth:  1,
		BorderRadius: 6,
		BorderColor:  "theme.border",
		Color:        "theme.text",
	}, i.st)
	if st.Width == 0 {
		st.Width = -1
	}
	if i.invalid != "" {
		st.BorderColor = "theme.danger"
	}

	return elements.Box(st, &editorEl{input: i})
}
