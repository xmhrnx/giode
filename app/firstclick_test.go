package app

import (
	"image"
	"testing"
)

// Clicks on a window that isn't in front act only in the areas its
// last frame registered (a custom title bar's).
func TestTakesFirstClick(t *testing.T) {
	a := New(Config{})
	if a.takesFirstClick(a.NativeHandle(), image.Pt(10, 10)) {
		t.Error("took a first click before any frame registered an area")
	}
	areas := []image.Rectangle{image.Rect(0, 0, 800, 36)}
	a.firstClick.Store(&areas)
	if !a.takesFirstClick(a.NativeHandle(), image.Pt(780, 18)) {
		t.Error("a click on the title bar's close button didn't go through")
	}
	if a.takesFirstClick(a.NativeHandle(), image.Pt(400, 300)) {
		t.Error("a click on the content went through: it should only bring the window forward")
	}
	if a.takesFirstClick(12345, image.Pt(780, 18)) {
		t.Error("an unknown window's view took the click")
	}
}
