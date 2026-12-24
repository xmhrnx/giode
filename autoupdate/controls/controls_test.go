package controls

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/settings"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func TestSettingsActions(t *testing.T) {
	giode.UseGofont()
	old := settings.Default
	t.Cleanup(func() { settings.Default = old })
	file := filepath.Join(t.TempDir(), "settings.json")
	settings.Default = settings.Open(file)
	c := New(autoupdate.Config{Repo: "demo", Name: "Demo", Version: "dev"}, "Demo")
	actions := c.buttons()
	for _, prompt := range []bool{false, true} {
		for _, a := range []autoupdate.Action{autoupdate.Check, autoupdate.Download, autoupdate.Install, autoupdate.Done} {
			elements.BeginFrame()
			elements.BeginSemantics()
			c.render(layout.Context{Ops: new(op.Ops), Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(300, 400)}}, autoupdate.Status{Action: a, Message: "Release v1.2.3"}, prompt, actions)
			labels := map[string]bool{}
			for _, n := range elements.EndSemantics() {
				if !n.Bounds.Empty() {
					labels[n.Label] = true
				}
			}
			elements.EndFrame()
			for action := range actions {
				want := action == a && !(prompt && a == autoupdate.Check)
				if labels[action.Label()] != want {
					t.Errorf("prompt=%v action=%v labels=%v", prompt, a, labels)
				}
			}
			if labels["Check for updates automatically"] == prompt {
				t.Fatalf("preference visibility: %v", labels)
			}
		}
	}
	sw := c.pref.(interface {
		Checked() bool
		Toggle()
	})
	if !sw.Checked() {
		t.Fatal("checks should default on")
	}
	sw.Toggle()
	settings.Default = settings.Open(file)
	if settings.Value(c.key, true) {
		t.Fatal("opt-out lost")
	}
}

func TestWrap(t *testing.T) {
	giode.UseGofont()
	c := New(autoupdate.Config{Repo: "demo", Name: "Demo", Version: "dev"}, "Demo")
	view := c.Wrap(new(giode.App), func() giode.Element { return giode.Text("App content") })
	labels := func() map[string]bool {
		elements.BeginFrame()
		defer elements.EndFrame()
		elements.BeginSemantics()
		gtx := layout.Context{Ops: new(op.Ops), Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(600, 400))}
		view().Layout(gtx)
		elements.DrainPortals(gtx)
		found := map[string]bool{}
		for _, n := range elements.EndSemantics() {
			found[n.Label] = true
		}
		return found
	}
	if got := labels(); !got["App content"] || got["OK"] {
		t.Fatalf("closed prompt: %v", got)
	}
	c.open = true
	if got := labels(); !got["App content"] || !got["OK"] {
		t.Fatalf("open prompt: %v", got)
	}
	c.Cancel()
	if c.open {
		t.Fatal("prompt survived Cancel")
	}
	c.Stop()
	if c.window.Load() != nil {
		t.Fatal("window retained after Stop")
	}
}
