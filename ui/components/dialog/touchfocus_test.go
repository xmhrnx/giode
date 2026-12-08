package dialog_test

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	inputc "github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

type focusHarness struct {
	r       input.Router
	now     time.Time
	open    bool
	outside *inputc.Input
	field   *inputc.Input
	ok      *button.Button
	d       *dialog.Dialog
}

func newFocusHarness() *focusHarness {
	h := &focusHarness{now: time.Unix(0, 0), outside: inputc.New("Search"), field: inputc.New("Name"), ok: button.New("OK")}
	h.d = dialog.New(&h.open, func() elements.Element {
		return elements.Row(styles.Styles{}, h.field, h.ok)
	})
	return h
}

func (h *focusHarness) frame() {
	h.now = h.now.Add(16 * time.Millisecond)
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Now: h.now, Source: h.r.Source(), Constraints: layout.Exact(image.Pt(600, 400))}
	ui.Frame(gtx, elements.Stack(styles.Styles{}, h.outside, h.d))
	h.r.Frame(&ops)
}

func (h *focusHarness) frames(n int) {
	for range n {
		h.frame()
	}
}

// press presses and releases the pointer on an empty part of the
// window, as the tap or click that opens a modal.
func (h *focusHarness) press(src pointer.Source) {
	at := f32.Pt(590, 390)
	h.r.Queue(pointer.Event{Kind: pointer.Press, Source: src, Position: at, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Source: src, Position: at})
	h.frame()
}

func TestDialogOpenedByTapFocusesNothing(t *testing.T) {
	h := newFocusHarness()
	h.frames(2)
	h.press(pointer.Touch)
	h.open = true
	h.frames(4)
	if h.field.Focused() || h.ok.Focused() {
		t.Error("a dialog opened by a tap moved focus in, opening the keyboard for its field")
	}
	// The user taps the field: it keeps the focus.
	h.field.Focus()
	h.frames(3)
	if !h.field.Focused() {
		t.Error("the field lost the focus the user gave it")
	}
}

func TestDialogOpenedByClickFocusesFirst(t *testing.T) {
	h := newFocusHarness()
	h.frames(2)
	h.press(pointer.Mouse)
	h.open = true
	h.frames(4)
	if !h.field.Focused() {
		t.Error("a dialog opened by a mouse click didn't move focus to its first control")
	}
}

func TestDialogAutoFocusOff(t *testing.T) {
	h := newFocusHarness()
	h.d.AutoFocus(false)
	h.frames(2)
	h.press(pointer.Mouse)
	h.open = true
	h.frames(4)
	if h.field.Focused() || h.ok.Focused() {
		t.Error("AutoFocus(false) still moved focus in")
	}
}

func TestDialogClosedAfterTapDoesntRefocusField(t *testing.T) {
	h := newFocusHarness()
	h.frames(2)
	h.outside.Focus()
	h.frames(3)
	if !h.outside.Focused() {
		t.Fatal("setup: the outside field isn't focused")
	}
	h.press(pointer.Touch)
	h.open = true
	h.frames(4)
	if h.outside.Focused() {
		t.Error("the field behind a dialog opened by a tap kept the focus, and the keyboard open")
	}
	h.open = false
	h.frames(4)
	if h.outside.Focused() {
		t.Error("closing a dialog opened by a tap gave focus back to a text field, reopening the keyboard")
	}
}

func TestDialogClosedAfterClickRefocusesField(t *testing.T) {
	h := newFocusHarness()
	h.frames(2)
	h.outside.Focus()
	h.frames(3)
	h.press(pointer.Mouse)
	h.open = true
	h.frames(4)
	h.open = false
	h.frames(4)
	if !h.outside.Focused() {
		t.Error("closing a dialog opened by a click didn't give focus back to the field")
	}
}
