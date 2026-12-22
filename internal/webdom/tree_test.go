package webdom

import (
	"testing"

	"gioui.org/layout"
)

func TestLiveCustomLayout(t *testing.T) {
	custom := testLayout{}
	root := El("main", nil, El("button", nil, "Before"), custom, El("span", nil, "After"))
	doc, err := render("Drawing", root, map[any]bool{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Body != `<main><button>Before</button><canvas data-g-raw="0"></canvas><span>After</span></main>` || len(doc.drawings) != 1 {
		t.Fatalf("unexpected drawing slots: %s", doc.Body)
	}
	if _, err := Render("Drawing", root); err == nil {
		t.Fatal("static markup cannot draw a Gio layout")
	}
}

type testLayout struct{}

func (testLayout) Layout(layout.Context) layout.Dimensions { return layout.Dimensions{} }
