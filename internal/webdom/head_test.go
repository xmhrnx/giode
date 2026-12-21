package webdom

import (
	"strings"
	"testing"
)

func TestHead(t *testing.T) {
	doc, err := Render("Title", []any{
		El("head", nil, El("meta", Attrs{"name": "theme-color", "content": "<color>"}), El("link", Attrs{"rel": "icon", "href": "icon.svg"})),
		El("main", nil, "Hello"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Body != "<main>Hello</main>" || doc.Interactive || !strings.Contains(doc.Head, `content="&lt;color&gt;"`) || !strings.Contains(doc.Head, `rel="icon"`) {
		t.Fatalf("unexpected page %#v", doc)
	}
	for _, n := range []Node{
		El("meta", Attrs{"http-equiv": "refresh"}), El("link", Attrs{"href": "javascript:bad()"}),
		El("link", Attrs{"onload": func() {}}), El("script", nil), El("head", nil, HTML("raw")), El("meta", nil, "invalid"),
	} {
		if _, err := Render("", El("head", nil, n)); err == nil {
			t.Errorf("unexpectedly accepted %#v", n)
		}
	}
}
