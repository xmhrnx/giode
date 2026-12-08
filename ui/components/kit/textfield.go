package kit

import (
	"sync"

	"gioui.org/layout"
)

// Text fields: controls that open the on-screen keyboard when focused.
// Modals opened by a tap don't move focus into them (FocusScope.Trap),
// or give it back to them when they close, so the keyboard only opens
// when the user taps a field.

var (
	textMu sync.Mutex
	// textFields holds the text fields' focus tags, with the frame each
	// was last laid out in.
	textFields = map[any]int64{}
)

// NoteTextField reports a text field (its focus tag) as focusable, like
// NoteFocusable, and as one that opens the on-screen keyboard. Call it
// every frame the field is laid out.
func NoteTextField(gtx layout.Context, tag any) {
	NoteFocusable(tag)
	if gtx.Focused(tag) {
		lastFocused = tag
	}
	frame := frameCount.Load()
	textMu.Lock()
	textFields[tag] = frame
	if len(textFields) > 1024 {
		// Fields gone for a while (a minute at 60 fps): their tags may
		// be garbage otherwise.
		for k, f := range textFields {
			if frame-f > 3600 {
				delete(textFields, k)
			}
		}
	}
	textMu.Unlock()
}

// IsTextField reports whether tag is a text field's, as NoteTextField
// reported it.
func IsTextField(tag any) bool {
	if tag == nil {
		return false
	}
	textMu.Lock()
	_, ok := textFields[tag]
	textMu.Unlock()
	return ok
}
