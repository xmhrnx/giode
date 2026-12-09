package button

import (
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

func cacheFrame(r *input.Router, el elements.Element) layout.Dimensions {
	elements.BeginFrame()
	defer elements.EndFrame()
	var ops op.Ops
	dims := el.Layout(layout.Context{Ops: &ops, Source: r.Source(), Constraints: layout.Constraints{Max: image.Pt(800, 200)}})
	r.Frame(&ops)
	return dims
}

// A label changed through the setter shows even while an enclosing
// Memo replays the button without laying it out: the button's own
// cache reports the change to the Memo.
func TestLabelSetterReachesThroughMemo(t *testing.T) {
	fonts.UseGofont()
	b := New("OK")
	var r input.Router
	memo := elements.Memo("toolbar", func() elements.Element { return b })
	short := cacheFrame(&r, memo).Size.X
	cacheFrame(&r, memo)
	b.Label("A much longer label")
	cacheFrame(&r, memo) // the Memo's pass notices the change
	long := cacheFrame(&r, memo).Size.X
	if long <= short {
		t.Fatalf("width %d after the label grew, was %d: the change didn't show", long, short)
	}
	_, misses := b.cache.Stats()
	for range 3 {
		cacheFrame(&r, memo)
	}
	if _, m := b.cache.Stats(); m != misses {
		t.Errorf("unchanged button rebuilt %d times in 3 frames", m-misses)
	}
}

// A screen reader can attach after the toolbar has been drawn. Its cached
// button must appear immediately and report focus entering and leaving it.
func TestMemoButtonSemanticsAfterScreenReaderStarts(t *testing.T) {
	fonts.UseGofont()
	var router input.Router
	button := New("Edit")
	memo := elements.Memo("cached-edit", func() elements.Element { return button })
	cacheFrame(&router, memo)

	check := func(wantFocus bool) {
		t.Helper()
		elements.BeginSemantics()
		cacheFrame(&router, memo)
		for _, n := range elements.EndSemantics() {
			if n.Target == button {
				if n.Focused != wantFocus {
					t.Fatalf("cached Edit button focused = %v, want %v", n.Focused, wantFocus)
				}
				return
			}
		}
		t.Fatal("missing cached Edit button")
	}

	check(false)
	button.Focus()
	cacheFrame(&router, memo)
	check(true)
	router.Source().Execute(key.FocusCmd{})
	check(false)
}
