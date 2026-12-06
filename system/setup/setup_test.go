package setup

import (
	"encoding/json"
	"errors"
	"image"
	"strings"
	"testing"
	"testing/fstest"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

func payload(t *testing.T, info Info) fstest.MapFS {
	t.Helper()
	b, err := json.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{"payload/setup.json": {Data: b}}
}

func TestOpenAndArgs(t *testing.T) {
	info := Info{Name: "My: Notes", Version: "2.0.0", StartMenu: true, Options: []Option{{ID: "telemetry"}, {ID: "login", Default: true}}}
	sub, _ := payload(t, info).Sub("payload")
	i, err := Open(sub)
	if err != nil {
		t.Fatal(err)
	}
	c := i.DefaultChoices()
	if !strings.HasSuffix(c.Dir, "My- Notes") || !c.StartMenu || c.Desktop || !c.Options["login"] {
		t.Errorf("default choices: %+v", c)
	}
	c.Dir = `C:\Program Files\My Notes`
	c.Options["telemetry"] = true
	got := strings.Join(i.args(c), " ")
	if want := `/S /STARTMENU=1 /DESKTOP=0 /CHOICE0=1 /CHOICE1=1 /D=C:\Program Files\My Notes`; got != want {
		t.Errorf("args:\n%s\nwant\n%s", got, want)
	}
	if err := i.Install(Choices{}, nil); !errors.Is(err, ErrNoDir) {
		t.Errorf("no folder: %v", err)
	}
}

// layout lays the wizard's window out and returns its buttons' labels.
func layout1(w *wizard) []string {
	elements.BeginFrame()
	elements.BeginSemantics()
	gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(640, 420))}
	w.view().Layout(gtx)
	nodes := elements.EndSemantics()
	elements.EndFrame()
	var labels []string
	for _, n := range nodes {
		if n.Kind == giode.SemanticButton {
			labels = append(labels, n.Label)
		}
	}
	return labels
}

func TestWizard(t *testing.T) {
	fonts.UseGofont()
	info := Info{Name: "Notes", Version: "2.0.0", License: "Be nice.", StartMenu: true, RunAfterInstall: true,
		Options: []Option{{ID: "login", Label: "Start at login", Default: true}},
		Pages:   []Page{{ID: "news", Title: "What's new", Text: "Tags."}},
		Order:   []string{"welcome", "news", "license", "directory", "options", "install", "finish"},
		Style:   Style{Accent: "#7c3aed", Button: ButtonStyle{Gradient: []string{"#7c3aed", "#db2777"}, Radius: 20}}}
	sub, _ := payload(t, info).Sub("payload")
	i, _ := Open(sub)
	var installed Choices
	i.install = func(dir string, c Choices, progress func(float64)) error {
		installed = c
		progress(0.5)
		progress(1)
		return nil
	}
	w := newWizard(i)
	w.post, w.background = func(f func()) { f() }, func(f func()) { f() }
	closed := false
	w.quit = func() { closed = true }

	has := func(labels []string, want string) bool {
		for _, l := range labels {
			if strings.Contains(l, want) {
				return true
			}
		}
		return false
	}
	want := []struct{ page, button string }{
		{"welcome", "Next"}, {"news", "Next"}, {"license", "Next"}, {"directory", "Next"}, {"options", "Install"},
	}
	for _, s := range want {
		if w.page() != s.page {
			t.Fatalf("on %q, want %q", w.page(), s.page)
		}
		if labels := layout1(w); !has(labels, s.button) {
			t.Errorf("%s: buttons %v, want %q", s.page, labels, s.button)
		}
		if s.page == "license" {
			w.forward()
			if w.page() != "license" {
				t.Fatal("moved past the license without accepting it")
			}
			w.accept.SetChecked(true)
		}
		if s.page == "options" {
			w.options[0].SetChecked(false)
		}
		w.forward()
	}
	if w.page() != "finish" || !w.installed || w.progress != 1 {
		t.Fatalf("after installing: page %q, installed %v, progress %v", w.page(), w.installed, w.progress)
	}
	if installed.Options["login"] || !installed.StartMenu || installed.Dir == "" {
		t.Errorf("installed with %+v", installed)
	}
	if labels := layout1(w); !has(labels, "Launch") {
		t.Errorf("finish: buttons %v, want Launch", labels)
	}
	w.forward()
	if !closed {
		t.Error("Finish didn't close the window")
	}

	// A failed installation offers to try again.
	i.install = func(string, Choices, func(float64)) error { return errors.New("disk full") }
	w = newWizard(i)
	w.post, w.background, w.quit = func(f func()) { f() }, func(f func()) { f() }, func() {}
	w.at = len(w.pages) - 2 // install
	w.start()
	if w.err == nil || !has(layout1(w), "Try again") {
		t.Errorf("after a failure: err %v", w.err)
	}
}
