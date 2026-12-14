package titlebar

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/doctabs"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

type fakeWindow struct {
	minimized, closed int
	maximized         bool
	focused           bool
}

func (w *fakeWindow) Minimize()       { w.minimized++ }
func (w *fakeWindow) ToggleMaximize() { w.maximized = !w.maximized }
func (w *fakeWindow) Close()          { w.closed++ }
func (w *fakeWindow) Maximized() bool { return w.maximized }
func (w *fakeWindow) Focused() bool   { return w.focused }

func gtxFor(w, h int, scale float32) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
		Constraints: layout.Constraints{Max: image.Pt(w, h)},
	}
}

func TestPress(t *testing.T) {
	w := &fakeWindow{}
	bar := New(w, "App")
	bar.Press(ButtonMinimize)
	bar.Press(ButtonMaximize)
	bar.Press(ButtonClose)
	if w.minimized != 1 || !w.maximized || w.closed != 1 {
		t.Errorf("after pressing every button: %+v", w)
	}
	bar.Press(ButtonMaximize)
	if w.maximized {
		t.Error("second maximize press didn't restore")
	}
}

func TestOnCloseVeto(t *testing.T) {
	w := &fakeWindow{}
	allow := false
	bar := New(w, "App").OnClose(func() bool { return allow })
	bar.Press(ButtonClose)
	if w.closed != 0 {
		t.Fatal("OnClose returning false didn't keep the window open")
	}
	allow = true
	bar.Press(ButtonClose)
	if w.closed != 1 {
		t.Fatal("OnClose returning true didn't close")
	}
}

func TestLayoutSizeAndButtons(t *testing.T) {
	w := &fakeWindow{focused: true}
	elements.BeginSemantics()
	dims := New(w, "My app").Layout(gtxFor(800, 600, 2))
	nodes := elements.EndSemantics()
	if dims.Size != image.Pt(800, 72) {
		t.Errorf("size = %v, want full width x 36dp at 2x", dims.Size)
	}
	labels := map[string]image.Rectangle{}
	for _, n := range nodes {
		if n.Kind == elements.SemanticButton {
			labels[n.Label] = n.Bounds
		}
	}
	for _, l := range []string{"Minimize", "Maximize", "Close"} {
		if _, ok := labels[l]; !ok {
			t.Errorf("no %s button in %v", l, labels)
		}
	}
	if c := labels["Close"]; c.Max.X != 800 || c.Dx() != 92 {
		t.Errorf("close button at %v, want flush right, 46dp wide", c)
	}
}

func TestMaximizedShowsRestore(t *testing.T) {
	w := &fakeWindow{maximized: true}
	elements.BeginSemantics()
	New(w, "App").Layout(gtxFor(600, 400, 1))
	found := false
	for _, n := range elements.EndSemantics() {
		if n.Label == "Restore" {
			found = true
		}
	}
	if !found {
		t.Error("maximized window: no Restore button")
	}
}

func TestHideAndMacVariant(t *testing.T) {
	w := &fakeWindow{}
	elements.BeginSemantics()
	dims := New(w, "App", styles.Styles{Height: 40}).Variant(VariantMac).Hide(ButtonMaximize).Layout(gtxFor(600, 400, 1))
	nodes := elements.EndSemantics()
	if dims.Size.Y != 40 {
		t.Errorf("height = %d, want the 40dp override", dims.Size.Y)
	}
	var buttons []string
	for _, n := range nodes {
		if n.Kind == elements.SemanticButton {
			buttons = append(buttons, n.Label)
			if n.Bounds.Min.X > 100 {
				t.Errorf("mac button %s at %v, want on the left", n.Label, n.Bounds)
			}
		}
	}
	if len(buttons) != 2 {
		t.Errorf("buttons = %v, want close and minimize", buttons)
	}
}

func TestActorClicks(t *testing.T) {
	w := &fakeWindow{}
	bar := New(w, "App")
	buttonActor{bar, ButtonMinimize}.Click()
	if w.minimized != 1 {
		t.Error("actor didn't press the button")
	}
}

func TestDragAreaCoversBarButNotButtons(t *testing.T) {
	var r input.Router
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(800, 600)}, Source: r.Source()}
	menuBtn := elements.Box(styles.Styles{Width: 60, Height: 20})
	New(&fakeWindow{}, "App").Leading(menuBtn).Layout(gtx)
	r.Frame(&ops)

	isMove := func(x, y float32) bool {
		a, ok := r.ActionAt(f32.Pt(x, y))
		return ok && a == system.ActionMove
	}
	if !isMove(400, 18) {
		t.Error("empty bar space isn't a drag handle")
	}
	if isMove(800-20, 18) {
		t.Error("close button is draggable, so clicks would move the window")
	}
	if isMove(400, 100) {
		t.Error("area below the bar is draggable")
	}
}

func TestLongTitleLeavesRoomForMenus(t *testing.T) {
	fonts.UseGofont()
	long := strings.Repeat("A very long document title ", 20)
	for _, v := range []Variant{VariantWindows, VariantMac} {
		bar := New(&fakeWindow{focused: true}, long).Variant(v).
			Leading(elements.Text("FileMenu")).Trailing(elements.Text("Trailer"))
		elements.BeginSemantics()
		bar.Layout(gtxFor(600, 100, 1))
		nodes := elements.EndSemantics()
		bounds := map[string]image.Rectangle{}
		for _, n := range nodes {
			bounds[n.Label] = n.Bounds
		}
		limit := 600
		if v == VariantWindows {
			limit -= 3 * winButtonWidth
		}
		menu, trail := bounds["FileMenu"], bounds["Trailer"]
		if menu.Empty() || trail.Empty() || menu.Max.X > limit || trail.Max.X > limit || trail.Min.X < menu.Max.X {
			t.Errorf("%s: menu %v, trailing %v; both must fit before %d", v, menu, trail, limit)
		}
	}
}

func TestRTLButtonsOnTheLeft(t *testing.T) {
	fonts.UseGofont()
	bar := New(&fakeWindow{focused: true}, "عنوان").Leading(elements.Text("File"))
	gtx := gtxFor(600, 100, 1)
	gtx.Locale = system.Locale{Direction: system.RTL}
	elements.BeginSemantics()
	bar.Layout(gtx)
	b := map[string]image.Rectangle{}
	for _, n := range elements.EndSemantics() {
		b[n.Label] = n.Bounds
	}
	bw := 3 * winButtonWidth
	if c := b["Close"]; c.Min.X != 0 {
		t.Errorf("close at %v, want the left edge", c)
	}
	if m := b["Minimize"]; m.Max.X != bw {
		t.Errorf("minimize at %v, want ending at %d", m, bw)
	}
	if f := b["File"]; f.Min.X < bw || f.Max.X > 600 {
		t.Errorf("menu at %v, want right of the buttons", f)
	}
}

type trayWindow struct {
	closed, requested int
}

func (w *trayWindow) Minimize()       {}
func (w *trayWindow) ToggleMaximize() {}
func (w *trayWindow) Close()          { w.closed++ }
func (w *trayWindow) Maximized() bool { return false }
func (w *trayWindow) Focused() bool   { return true }
func (w *trayWindow) RequestClose()   { w.requested++ }

func TestCloseButtonClosesLikeTheSystem(t *testing.T) {
	w := &trayWindow{}
	New(w, "x").Press(ButtonClose)
	if w.requested != 1 || w.closed != 0 {
		t.Errorf("close button: RequestClose %d, Close %d; want the system close (RequestClose)", w.requested, w.closed)
	}
	New(w, "x").OnClose(func() bool { return false }).Press(ButtonClose)
	if w.requested != 1 {
		t.Error("closed although OnClose returned false")
	}
}

// TitleCenter centers the title in the space after the menus, capped by
// TitleMaxWidth, and that space - title included - still drags the
// window.
func TestTitleCenteredAfterMenus(t *testing.T) {
	fonts.UseGofont()
	for _, v := range []Variant{VariantWindows, VariantMac} {
		var r input.Router
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(1000, 600)}, Source: r.Source()}
		title := strings.Repeat("report-final-v2.pdf ", 10)
		bar := New(&fakeWindow{focused: true}, title).Variant(v).
			Leading(elements.Text("File"), elements.Text("Edit")).
			Trailing(elements.Text("Share")).
			TitlePlacement(TitleCenter).TitleMaxWidth(200)
		elements.BeginSemantics()
		bar.Layout(gtx)
		r.Frame(&ops)
		b := map[string]image.Rectangle{}
		var ti image.Rectangle
		for _, n := range elements.EndSemantics() {
			if n.Kind != elements.SemanticText {
				continue
			}
			if strings.HasPrefix(n.Label, "report-final") {
				if n.Bounds.Dx() < 1000 {
					ti = n.Bounds
				}
				continue
			}
			b[n.Label] = n.Bounds
		}
		edit, share := b["Edit"], b["Share"]
		if ti.Empty() {
			t.Fatalf("%s: no title in %v", v, b)
		}
		if ti.Dx() > 200 {
			t.Errorf("%s: title %d wide, want at most 200", v, ti.Dx())
		}
		if ti.Min.X < edit.Max.X || ti.Max.X > share.Min.X {
			t.Errorf("%s: title %v not between the menus %v and the trailing %v", v, ti, edit, share)
		}
		mid := (edit.Max.X + share.Min.X) / 2
		if c := (ti.Min.X + ti.Max.X) / 2; c < mid-12 || c > mid+12 {
			t.Errorf("%s: title centered at %d, want about %d", v, c, mid)
		}
		cy := float32(ti.Min.Y+ti.Max.Y) / 2
		if a, ok := r.ActionAt(f32.Pt(float32(ti.Min.X+ti.Max.X)/2, cy)); !ok || a != system.ActionMove {
			t.Errorf("%s: the title's middle doesn't drag the window", v)
		}
	}
}

// GNOME and KDE bars put round buttons at the right end of the row.
func TestLinuxVariants(t *testing.T) {
	fonts.UseGofont()
	for _, v := range []Variant{VariantGNOME, VariantKDE} {
		w := &fakeWindow{focused: true}
		elements.BeginSemantics()
		dims := New(w, "Files").Variant(v).Layout(gtxFor(600, 400, 1))
		nodes := elements.EndSemantics()
		want := map[Variant]int{VariantGNOME: 46, VariantKDE: 30}[v]
		if dims.Size.Y != want {
			t.Errorf("%s: height %d, want %d", v, dims.Size.Y, want)
		}
		var close image.Rectangle
		n := 0
		for _, nd := range nodes {
			if nd.Kind == elements.SemanticButton {
				n++
				if nd.Label == "Close" {
					close = nd.Bounds
				}
			}
		}
		if n != 3 || close.Max.X < 570 || close.Max.X > 600 || close.Dx() != close.Dy() {
			t.Errorf("%s: %d buttons, close at %v: want 3, a round close button at the right end", v, n, close)
		}
	}
}

// Leading and trailing elements that don't fit go into the overflow
// button's panel instead of being cut off.
func TestOverflowCollapses(t *testing.T) {
	fonts.UseGofont()
	box := func() elements.Element { return elements.Box(styles.Styles{Width: 80, Height: 20}) }
	bar := New(&fakeWindow{focused: true}, "Doc").Leading(box(), box()).Trailing(box(), box(), box())
	elements.BeginSemantics()
	bar.Layout(gtxFor(500, 400, 1))
	nodes := elements.EndSemantics()
	var more image.Rectangle
	for _, nd := range nodes {
		if nd.Kind == elements.SemanticButton && nd.Label == "More" {
			more = nd.Bounds
		}
	}
	if more.Empty() {
		t.Fatal("no More button with 400px of elements in a 500px bar")
	}
	lead, trail, hidden, _ := bar.fit(gtxFor(500, 400, 1), 500-24-138, nil, nil, func(elements.Element) int { return 80 })
	if len(hidden) == 0 || len(lead)+len(trail)+len(hidden) != 5 || len(lead) != 2 {
		t.Errorf("fit: %d leading, %d trailing, %d hidden: want the trailing ones to go first", len(lead), len(trail), len(hidden))
	}
	// Wide enough: nothing hidden, no button.
	elements.BeginSemantics()
	bar.Layout(gtxFor(1200, 400, 1))
	for _, nd := range elements.EndSemantics() {
		if nd.Label == "More" {
			t.Error("a More button in a bar wide enough for everything")
		}
	}
}

// The overflow panel stays inside the window, opening from the More
// button's end towards the middle.
func TestOverflowPanelInsideWindow(t *testing.T) {
	fonts.UseGofont()
	elements.SetWindowSize(image.Pt(1000, 600))
	defer elements.SetWindowSize(image.Point{})
	var trailing []elements.Element
	for i := range 12 {
		trailing = append(trailing, button.New(fmt.Sprint("A long action name ", i)))
	}
	bar := New(&fakeWindow{focused: true}, "Doc").Trailing(trailing...)
	bar.moreOpen = true
	var more image.Rectangle
	var panel []image.Rectangle
	for range 3 {
		gtx := gtxFor(1000, 600, 1)
		elements.BeginFrame()
		elements.BeginSemantics()
		bar.Layout(gtx)
		elements.DrainPortals(gtx)
		panel = panel[:0]
		for _, n := range elements.EndSemantics() {
			switch {
			case n.Label == "More":
				more = n.Bounds
			case strings.HasPrefix(n.Label, "A long action") && n.Bounds.Min.Y > 36:
				panel = append(panel, n.Bounds)
			}
		}
		elements.EndFrame()
	}
	if more.Empty() || len(panel) == 0 {
		t.Fatalf("More %v, %d items in the panel", more, len(panel))
	}
	for _, r := range panel {
		if r.Max.X > 1000-8 || r.Min.X < 0 {
			t.Errorf("panel item at %v, outside the 1000px window", r)
		}
		if r.Max.X > more.Max.X {
			t.Errorf("panel item at %v ends past the More button's end %d", r, more.Max.X)
		}
	}
}

type fullWindow struct {
	fakeWindow
	full bool
}

func (w *fullWindow) Fullscreen() bool      { return w.full }
func (w *fullWindow) SetFullscreen(on bool) { w.full = on }

func TestMacGreenButtonFullscreen(t *testing.T) {
	w := &fullWindow{}
	bar := New(w, "App").Variant(VariantMac)
	bar.Press(ButtonMaximize)
	if !w.full || w.maximized {
		t.Fatalf("green button: full=%v maximized=%v, want full screen", w.full, w.maximized)
	}
	bar.Press(ButtonMaximize)
	if w.full {
		t.Fatal("second press didn't leave full screen")
	}
	bar.press(ButtonMaximize, key.ModAlt)
	if w.full || !w.maximized {
		t.Fatalf("Option-click: full=%v maximized=%v, want zoomed", w.full, w.maximized)
	}
	// Other variants maximize.
	w2 := &fullWindow{}
	New(w2, "App").Variant(VariantWindows).Press(ButtonMaximize)
	if w2.full || !w2.maximized {
		t.Fatalf("Windows variant: full=%v maximized=%v, want maximized", w2.full, w2.maximized)
	}
}

// A flexible element - a tab strip - takes the room the others leave
// rather than going into the overflow panel; the others go there first.
func TestFlexTakesTheRoomLeft(t *testing.T) {
	fonts.UseGofont()
	given := 0
	tabs := elements.Raw(func(gtx layout.Context) layout.Dimensions {
		// As wide as its many tabs want, or as it's allowed.
		given = gtx.Constraints.Max.X
		return layout.Dimensions{Size: image.Pt(min(2000, gtx.Constraints.Max.X), 20)}
	})
	box := func() elements.Element { return elements.Box(styles.Styles{Width: 80, Height: 20}) }
	moreShown := func(nodes []elements.SemanticNode) bool {
		for _, nd := range nodes {
			if nd.Label == "More" {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		width    int
		wantMore bool
	}{
		{1000, false}, // the tabs shrink to fit
		{500, true},   // the trailing boxes go into the panel; the tabs stay
	} {
		bar := New(&fakeWindow{focused: true}, "Doc").Leading(box(), Flex(tabs, 0)).Trailing(box(), box())
		given = 0
		elements.BeginSemantics()
		bar.Layout(gtxFor(tc.width, 400, 1))
		nodes := elements.EndSemantics()
		if got := moreShown(nodes); got != tc.wantMore {
			t.Errorf("%dpx: More button shown %v, want %v", tc.width, got, tc.wantMore)
		}
		if given < 120 || given >= tc.width-80 {
			t.Errorf("%dpx: the tab strip was given %dpx, want the room left (at least 120)", tc.width, given)
		}
		if tc.wantMore {
			_, _, hidden, _ := bar.fit(gtxFor(tc.width, 400, 1), tc.width-24-138, nil, nil, func(el elements.Element) int {
				if _, ok := el.(*flexElement); ok {
					return 2000
				}
				return 80
			})
			for _, el := range hidden {
				if _, ok := el.(*flexElement); ok {
					t.Errorf("%dpx: the tab strip went into the panel", tc.width)
				}
			}
		}
	}
}

// Twenty document tabs in a flexible strip stay in the bar, narrowed
// to the room it has: they shrink, then scroll.
func TestFlexDocTabs(t *testing.T) {
	fonts.UseGofont()
	tabs := doctabs.New()
	for i := range 20 {
		tabs.Add(doctabs.Tab{ID: fmt.Sprint(i), Title: fmt.Sprint("Document ", i)})
	}
	var strip image.Point
	measured := elements.Raw(func(gtx layout.Context) layout.Dimensions {
		d := tabs.Layout(gtx)
		strip = d.Size
		return d
	})
	bar := New(&fakeWindow{focused: true}, "Doc").Leading(Flex(measured, 0))
	elements.BeginSemantics()
	bar.Layout(gtxFor(900, 400, 1))
	for _, nd := range elements.EndSemantics() {
		if nd.Label == "More" {
			t.Error("the tab strip went into the overflow panel")
		}
	}
	// The row is 900px less the window buttons (3 x 46) and the title's
	// room: the strip fits in it.
	if strip.X == 0 || strip.X > 900-3*46-48 {
		t.Errorf("tab strip is %dpx wide in a 900px bar", strip.X)
	}
}

// The bar takes clicks while its window isn't in front (macOS): it
// registers its whole area, where it ends up in the window.
func TestFirstClickArea(t *testing.T) {
	fonts.UseGofont()
	bar := New(&fakeWindow{}, "Doc")
	elements.BeginFrame()
	gtx := gtxFor(800, 600, 1)
	elements.Box(styles.Styles{FlexDirection: properties.FlexDirectionColumn, Width: -1, Height: -1},
		elements.Box(styles.Styles{Height: 30, Width: -1}), bar).Layout(gtx)
	areas := elements.FirstClickAreas()
	elements.EndFrame()
	if len(areas) != 1 || areas[0].Min != image.Pt(0, 30) || areas[0].Dx() != 800 || areas[0].Dy() != 36 {
		t.Errorf("first-click areas %v, want the bar at (0,30), 800x36", areas)
	}
}

// With NativeButtons the bar draws no window buttons, and on macOS
// keeps room for the native traffic lights.
func TestNativeButtons(t *testing.T) {
	fonts.UseGofont()
	defer func(v bool) { nativeLights = v }(nativeLights)
	for _, mac := range []bool{false, true} {
		nativeLights = mac
		for _, v := range []Variant{VariantWindows, VariantMac, VariantGNOME} {
			bar := New(&fakeWindow{focused: true}, "Doc").Variant(v).NativeButtons().
				Leading(elements.Text("File", styles.Styles{}))
			elements.BeginSemantics()
			bar.Layout(gtxFor(800, 400, 1))
			var file image.Rectangle
			for _, nd := range elements.EndSemantics() {
				if nd.Kind == elements.SemanticButton {
					t.Errorf("mac %v, %v: a %q button with NativeButtons", mac, v, nd.Label)
				}
				if nd.Label == "File" {
					file = nd.Bounds
				}
			}
			if mac && file.Min.X < 60 {
				t.Errorf("%v on macOS: the first element at x=%d, over the traffic lights", v, file.Min.X)
			}
		}
	}
}

// With the system's buttons over the view (Windows, content under the
// title bar), the bar leaves them their place, matches their height,
// and marks itself as the caption but for its elements.
func TestNativeButtonsSystemRoom(t *testing.T) {
	fonts.UseGofont()
	defer elements.SetCaptionButtons(image.Rectangle{})
	elements.SetCaptionButtons(image.Rect(662, 0, 800, 44))
	bar := New(&fakeWindow{focused: true}, "Doc").NativeButtons().
		Trailing(button.New("Share"))
	elements.BeginFrame()
	elements.BeginSemantics()
	dims := bar.Layout(gtxFor(800, 400, 1))
	nodes := elements.EndSemantics()
	areas := elements.CaptionAreas()
	elements.EndFrame()
	if dims.Size.Y < 44 {
		t.Errorf("bar is %dpx tall, under the system buttons' 44", dims.Size.Y)
	}
	var share image.Rectangle
	for _, nd := range nodes {
		if nd.Label == "Share" {
			share = nd.Bounds
		}
		if nd.Kind == elements.SemanticButton && (nd.Label == "Close" || nd.Label == "Minimize") {
			t.Errorf("drew its own %s button", nd.Label)
		}
	}
	if share.Empty() || share.Max.X > 662 {
		t.Errorf("Share at %v, over the system buttons", share)
	}
	mid := share.Min.Add(share.Size().Div(2))
	if elements.CaptionHit(areas, mid) {
		t.Error("the Share button is part of the caption: it would drag the window")
	}
	if !elements.CaptionHit(areas, image.Pt(300, 10)) {
		t.Error("the bar's empty middle isn't the caption")
	}
	if elements.CaptionHit(areas, image.Pt(300, 200)) {
		t.Error("below the bar is the caption")
	}
}

func TestNativeButtonsHeight(t *testing.T) {
	fonts.UseGofont()
	defer elements.SetCaptionButtons(image.Rectangle{})
	for _, tc := range []struct {
		name   string
		scale  float32
		height int
		style  styles.Styles
	}{
		{"normal", 1, 32, styles.Styles{}},
		{"fractional", 1.25, 39, styles.Styles{}},
		{"maximized", 2, 60, styles.Styles{}},
		{"taller style", 1.25, 39, styles.Styles{Height: 48}},
		{"shorter style", 2, 60, styles.Styles{Height: 24}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			elements.SetCaptionButtons(image.Rect(530, 0, 800, tc.height))
			bar := New(&fakeWindow{focused: true}, "Doc", tc.style).NativeButtons()
			elements.BeginFrame()
			defer elements.EndFrame()
			if got := bar.Layout(gtxFor(800, 400, tc.scale)).Size.Y; got != tc.height {
				t.Errorf("bar is %dpx tall, native buttons are %dpx", got, tc.height)
			}
		})
	}
}
