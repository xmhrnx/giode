package kit

import (
	"gioui.org/io/key"
	"gioui.org/layout"
)

// Focus scopes: a modal dialog keeps keyboard focus inside it while it's
// open (a focus trap), moves it in when it opens and gives it back when
// it closes.

// FocusScope collects the focusable controls laid out inside it, in
// order. Focusable components report themselves (NoteFocusable;
// FocusVisible does it).
type FocusScope struct {
	tags []any
	// cur is the index of the control focused last frame, -1 for none.
	cur int
	// opened is set once focus has been moved in; restore is the tag
	// focused before.
	opened  bool
	restore any
	// touch is set when the modal opened from a touch; noAuto when the
	// app turned moving focus in off (SetAutoFocus).
	touch, noAuto bool
	// id identifies the scope among the frame's traps.
	id uint64
}

var (
	scopeStack []*FocusScope
	// lastFocused is the tag last seen focused (FocusVisible), for a
	// dialog to give focus back to.
	lastFocused any
	// The topmost trap: the last to call Trap, in this frame and the
	// last. Only it moves focus.
	trapThis, trapLast uint64
	trapFrame          int64
	scopeSeq           uint64
)

// PushFocusScope collects the focusable controls laid out until pop into
// s.
func PushFocusScope(s *FocusScope) (pop func()) {
	s.tags = s.tags[:0]
	if s.id == 0 {
		scopeSeq++
		s.id = scopeSeq
	}
	scopeStack = append(scopeStack, s)
	n := len(scopeStack)
	return func() { scopeStack = scopeStack[:n-1] }
}

// NoteFocusable reports a focusable control (its focus tag) to the
// enclosing focus scopes, and to caches recording it.
func NoteFocusable(tag any) {
	for _, s := range scopeStack {
		s.tags = append(s.tags, tag)
	}
	for _, r := range focusRecords {
		*r = append(*r, tag)
	}
}

// focusRecords are the caches recording a subtree's focusable controls.
var focusRecords []*[]any

// PushFocusRecord collects into dst the focusable controls reported
// until pop. A cache (elements.Memo) records them so it can report them
// again when it replays the subtree without laying it out.
func PushFocusRecord(dst *[]any) (pop func()) {
	*dst = (*dst)[:0]
	focusRecords = append(focusRecords, dst)
	n := len(focusRecords)
	return func() { focusRecords = focusRecords[:n-1] }
}

// LastFocused returns the tag last seen with keyboard focus.
func LastFocused() any { return lastFocused }

// SetAutoFocus sets whether Trap moves focus to the first control when
// the modal opens (on by default). Off, nothing inside has focus until
// the user taps a control or reaches one with the keyboard.
func (s *FocusScope) SetAutoFocus(on bool) { s.noAuto = !on }

// Trap keeps the focus inside s while it's the topmost trap: call it
// after laying out the scope's content, every frame the modal is open.
// The first time, it moves focus to the first control inside - unless
// the modal opened from a tap, as on phones, where a bottom sheet
// doesn't open the keyboard by itself, or SetAutoFocus turned it off;
// then nothing inside has focus until the user taps a control or uses
// the keyboard. When focus leaves - Tab past the last control,
// Shift+Tab before the first, or a click outside - it goes back to the
// first or the last; not while the user works by touch, where a tap
// that takes a field's focus closes the keyboard.
func (s *FocusScope) Trap(gtx layout.Context) {
	if f := frameCount.Load(); f != trapFrame {
		trapFrame, trapLast, trapThis = f, trapThis, 0
	}
	trapThis = s.id
	if trapLast != 0 && trapLast != s.id {
		// Another modal is on top.
		return
	}
	if len(s.tags) == 0 {
		return
	}
	if !s.opened {
		s.opened = true
		s.restore = lastFocused
		s.touch = touchInput()
		s.cur = -1
		if s.noAuto || s.touch {
			// Nothing inside takes focus, and the control behind the
			// modal gives it up: a text field there would keep the
			// keyboard open over the modal. Closing gives it back,
			// unless it's a text field opened by touch (Release).
			if f := lastFocused; f != nil && gtx.Focused(f) {
				gtx.Execute(key.FocusCmd{})
				if IsTextField(f) {
					gtx.Execute(key.SoftKeyboardCmd{Show: false})
				}
			}
			return
		}
		s.cur = 0
		gtx.Execute(key.FocusCmd{Tag: s.tags[0]})
		return
	}
	for i, t := range s.tags {
		if gtx.Focused(t) {
			s.cur = i
			return
		}
	}
	if touchInput() || s.cur < 0 && !keyboardNav.Load() {
		// No focus inside - opened without it, or a tap took it from a
		// field (closing the keyboard): it stays so until the user taps
		// a control or moves focus with the keyboard. The scrim keeps
		// taps from reaching what's behind.
		s.cur = -1
		return
	}
	// Focus left the scope: wrap around from the end it left by.
	next := 0
	if s.cur == 0 && len(s.tags) > 1 {
		next = len(s.tags) - 1
	}
	s.cur = next
	gtx.Execute(key.FocusCmd{Tag: s.tags[next]})
}

// Release gives focus back to what had it before the modal opened: call
// it when the modal closes. After a touch it doesn't give it back to a
// text field, which would open the keyboard again; focus inside the
// modal is cleared instead, closing the keyboard a field inside opened.
func (s *FocusScope) Release(gtx layout.Context) {
	if !s.opened {
		return
	}
	s.opened = false
	restore := s.restore
	s.restore = nil
	if restore != nil && IsTextField(restore) && (s.touch || touchInput()) {
		restore = nil
	}
	if restore != nil {
		gtx.Execute(key.FocusCmd{Tag: restore})
		return
	}
	for _, t := range s.tags {
		if gtx.Focused(t) {
			gtx.Execute(key.FocusCmd{})
			if IsTextField(t) {
				gtx.Execute(key.SoftKeyboardCmd{Show: false})
			}
			return
		}
	}
}

// First returns the focus tag of the first control laid out in s, or nil
// when it has none.
func (s *FocusScope) First() any {
	if len(s.tags) == 0 {
		return nil
	}
	return s.tags[0]
}
