package uitest

import (
	"image"
	"testing"

	"github.com/xmhrnx/giode/v2/ui"
)

func TestButton(t *testing.T) {
	clicks := 0
	b := ui.Button("Go").OnClick(func() { clicks++ })
	h := New(image.Pt(320, 200), func() ui.Element { return b })
	defer h.Close()
	if err := h.Click("Go"); err != nil || clicks != 1 {
		t.Fatalf("clicks=%d err=%v nodes=%v", clicks, err, h.Nodes)
	}
	h.Resize(image.Pt(640, 480))
	if _, err := h.Find(ui.SemanticButton, "Go"); err != nil {
		t.Fatal(err)
	}
}
