package text

import (
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"github.com/xmhrnx/giode/v2/ui/elements/box"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// The Copy button sits just above the selected text, below a title bar
// and a header: a click there, in window coordinates, copies.
func TestSelectionArea_CopyAboveSelection(t *testing.T) {
	fonts.UseGofont()
	defer base.SetTouchInput(base.TouchInput())
	base.SetTouchInput(false)
	const titleH, headerH = 40, 80
	column := func(children ...base.Element) base.Element {
		return box.Box(styles.Styles{FlexDirection: properties.FlexDirectionColumn, Width: -1, Height: -1}, children...)
	}
	for _, selectable := range []bool{false, true} {
		key := "area"
		text := func() base.Element { return Text("hello world", styles.Styles{FontSize: 16}) }
		content := func() base.Element { return SelectionArea(key, text()) }
		if selectable {
			key = "msg"
			content = func() base.Element { return Text("hello world", styles.Styles{FontSize: 16}).Selectable(key) }
		}
		h := &textHarness{now: time.Unix(0, 0), view: func() base.Element {
			return column(
				box.Box(styles.Styles{Height: titleH, Width: -1}),
				column(box.Box(styles.Styles{Height: headerH, Width: -1}), content()),
			)
		}}
		h.frame()
		h.frame()
		y := float32(titleH + headerH + 8)
		want := "hello world"
		if !selectable {
			// Select "hello" by double-clicking it.
			for range 2 {
				h.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(10, y), Buttons: pointer.ButtonPrimary})
				h.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(10, y)})
			}
			h.frame()
			want = "hello"
		}
		h.press(10, y, pointer.Mouse, pointer.ButtonSecondary, 0)
		// Just above the text: the button is about 33px tall, 8px above.
		h.press(20, titleH+headerH-20, pointer.Mouse, pointer.ButtonPrimary, 0)
		if _, data, ok := h.r.WriteClipboard(); !ok || string(data) != want {
			t.Errorf("selectable %v: a click just above the selection didn't copy it (clipboard %q, %v)", selectable, data, ok)
		}
	}
}
