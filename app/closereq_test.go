package app

import "testing"

func TestMayClose(t *testing.T) {
	if a := New(Config{}); !a.mayClose() {
		t.Error("a plain window doesn't close")
	}
	a := New(Config{NoClose: true})
	if a.mayClose() {
		t.Error("NoClose: the window closes")
	}
	a.quitting.Store(true) // App.Close and App.Quit
	if !a.mayClose() {
		t.Error("NoClose: the app's own close is refused")
	}

	asked, answer := 0, false
	a = New(Config{OnCloseRequest: func() bool { asked++; return answer }})
	if a.mayClose() || a.mayClose() {
		t.Error("the window closes before OnCloseRequest answers")
	}
	a.runUICalls()
	if asked != 1 {
		t.Errorf("OnCloseRequest ran %d times for closes while asking, want once", asked)
	}
	if a.quitting.Load() {
		t.Error("the app closes though OnCloseRequest refused")
	}
	answer = true
	if a.mayClose() {
		t.Error("the window closes before OnCloseRequest answers")
	}
	a.runUICalls()
	if asked != 2 || !a.quitting.Load() {
		t.Errorf("OnCloseRequest allowed the close (asked %d times), but the app doesn't close", asked)
	}
}
