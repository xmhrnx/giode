package workspace

import (
	"path/filepath"
	"testing"

	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui"
)

func TestRestore(t *testing.T) {
	view := func() ui.Element { return ui.Text("hello") }
	panels := []Panel{{"a", "A", view}, {"b", "B", view}}
	s := settings.Open(filepath.Join(t.TempDir(), "settings.json"))
	w := New(nil, panels...)
	if err := w.Dock("b", 1); err != nil {
		t.Fatal(err)
	}
	if err := w.Save(s, "layout"); err != nil {
		t.Fatal(err)
	}
	next := New(nil, panels...)
	if !next.Restore(s, "layout") || next.tabs[1].Selected() != "b" || next.View() != next.split {
		t.Fatal(next.layout)
	}
}
