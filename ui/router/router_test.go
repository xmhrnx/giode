package router

import (
	"testing"

	"github.com/xmhrnx/giode/v2/ui/elements"
)

func TestHistory(t *testing.T) {
	r := New(Route{Path: "/home"})
	r.Push("/channel")
	r.Navigate("/settings")
	if !r.Back() || r.Current() != "/home" || r.Back() {
		t.Fatal(r.Current())
	}
}
func TestNested(t *testing.T) {
	view := func() elements.Element { return nil }
	r := New(Route{Path: "/"}, Route{Path: "/team/:team", Children: []Route{{Path: "channel/{id}", View: view}, {Path: "*rest", View: view}}})
	r.Guard(func(_, to string) bool { return to != "/private" })
	r.Push("/team/go%20dev/channel/ab%2Fc?after=5")
	r.Push("/private")
	if r.Param("team") != "go dev" || r.Param("id") != "ab/c" || r.Query().Get("after") != "5" {
		t.Fatal(r.Current())
	}
	r.Navigate("/team/a/docs/b")
	if r.Param("rest") != "docs/b" {
		t.Fatal(r.Current())
	}
}
