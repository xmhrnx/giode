package app

import "testing"

// SetSecureWindow before the window exists only records the setting,
// for the view event to apply.
func TestSetSecureWindow(t *testing.T) {
	a := &App{}
	if a.SecureWindow() {
		t.Fatal("SecureWindow is on by default")
	}
	a.SetSecureWindow(true)
	if !a.SecureWindow() {
		t.Error("SecureWindow is off after SetSecureWindow(true)")
	}
	a.SetSecureWindow(true)
	a.SetSecureWindow(false)
	if a.SecureWindow() {
		t.Error("SecureWindow is on after SetSecureWindow(false)")
	}
	if a.ScreenCaptured() {
		t.Error("ScreenCaptured reports capture with nothing watching it")
	}
}
