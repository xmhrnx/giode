package app

import (
	"slices"
	"testing"

	"gioui.org/app"
)

func TestLifecycle_MinimizeOnDesktop(t *testing.T) {
	var events []string
	a := &App{window: new(app.Window), cfg: Config{
		OnBackground: func() { events = append(events, "bg") },
		OnForeground: func() { events = append(events, "fg") },
	}}
	a.handleConfig(app.Config{Mode: app.Minimized})
	a.handleConfig(app.Config{Mode: app.Windowed})
	a.handleConfig(app.Config{Mode: app.Maximized})
	if want := []string{"bg", "fg"}; !slices.Equal(events, want) {
		t.Errorf("events = %v, want %v", events, want)
	}
}
