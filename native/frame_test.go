package native

import (
	"errors"
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

type testHost struct {
	platform.Host
	parent uintptr
	queue  []func()
	policy app.NativeFallback
	logged int
}

func (h *testHost) NativeHandle() uintptr               { return h.parent }
func (h *testHost) NativeFallback() app.NativeFallback  { return h.policy }
func (h *testHost) Post(f func())                       { h.queue = append(h.queue, f) }
func (h *testHost) RunOnWindow(f func())                { f() }
func (h *testHost) Logf(platform.Level, string, ...any) { h.logged++ }
func (h *testHost) flush() {
	q := h.queue
	h.queue = nil
	for _, f := range q {
		f()
	}
}

type fakeDriver struct {
	id                               uint64
	applied, placed, focused, closed int
	props                            propertiesState
	write                            bool
	b                                Bounds
}

func (d *fakeDriver) apply(p propertiesState, write bool) error {
	d.applied++
	d.props = p
	d.write = write
	return nil
}
func (d *fakeDriver) place(b Bounds)               { d.b = b; d.placed++ }
func (d *fakeDriver) focus() error                 { d.focused++; return nil }
func (d *fakeDriver) handle(f func(uintptr)) error { f(42); return nil }
func (d *fakeDriver) close()                       { d.closed++ }

func harness(t *testing.T) (*renderer, *testHost) {
	t.Helper()
	r := &renderer{windows: make(map[platform.Host]map[identity]*slot), open: func(_ platform.Host, _ string, id uint64) (driver, error) {
		return &fakeDriver{id: id}, nil
	}}
	h := &testHost{parent: 7}
	t.Cleanup(func() { r.Detach(h) })
	return r, h
}
func draw(r *renderer, h *testHost, children ...ui.Element) {
	area := image.Rect(8, 10, 408, 310)
	gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(area.Size()), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	commit := r.Begin(h, area)
	elements.BeginFrame()
	elements.SetWindowSize(area.Size())
	ui.Stack(ui.Styles{Width: -1, Height: -1}, children...).Layout(gtx)
	elements.DrainPortals(gtx)
	elements.EndFrame()
	commit()
}
func TestKeyedLifecycle(t *testing.T) {
	r, h := harness(t)
	var view View
	var text string
	var mounts, removals int
	field := func() *Control[string] {
		return TextInput("Name").Key("name").AutoFocus(true).
			OnChange(func(s string) { text = s }).OnMount(func(v View) { mounts++; view = v }).OnUnmount(func() { removals++ })
	}
	draw(r, h, field(), Button("OK").Key("ok"))
	h.flush()
	d := view.slot.driver.(*fakeDriver)
	var handle uintptr
	if err := view.WithHandle(func(p uintptr) { handle = p }); err != nil || handle != 42 {
		t.Fatalf("handle=%v err=%v", handle, err)
	}
	draw(r, h, field(), Button("OK").Key("ok"))
	if d.placed != 1 || d.applied != 1 || d.focused != 1 || d.b.Clip.Min != image.Pt(8, 10) {
		t.Fatalf("unexpected frame: %+v", d)
	}
	notify(d.id, "edited")
	if text != "" {
		t.Fatal("event bypassed UI queue")
	}
	h.flush()
	draw(r, h, Button("OK").Key("ok"), field().AccessibilityLabel("Name"))
	h.flush()
	if mounts != 1 || text != "edited" || d.props.Value != "edited" || d.write || d.placed != 2 || d.closed != 0 {
		t.Fatalf("lost edit or remounted on reorder: %+v", d)
	}
	draw(r, h, field().Value("edited"))
	if d.write {
		t.Fatal("echoed input would reset caret")
	}
	draw(r, h, field().Value("new"))
	if !d.write || d.props.Value != "new" {
		t.Fatal("ignored new value")
	}
	draw(r, h, field().Hidden(true))
	if !d.b.Clip.Empty() {
		t.Fatal("still visible")
	}
	notify(d.id, "hidden")
	h.flush()
	draw(r, h, field())
	notify(d.id, "late")
	draw(r, h, Button("Other").Key("name"))
	h.flush()
	notify(d.id, "stale")
	if removals != 1 || d.closed != 1 || text != "edited" || len(h.queue) != 0 || !errors.Is(view.Focus(), ErrDetached) {
		t.Fatalf("stale event or handle: %q %+v", text, d)
	}
}
func TestWindowIsolationAndOverlay(t *testing.T) {
	r, h := harness(t)
	other := &testHost{parent: 10}
	defer r.Detach(other)
	draw(r, h, Button("Save"))
	draw(r, other, Button("Save"))
	d := r.windows[h][identity{}].driver.(*fakeDriver)
	draw(r, h, Button("Save"), elements.Raw(func(layout.Context) layout.Dimensions {
		elements.RegisterOverlay(func() ui.Element { return ui.Box(ui.Styles{Width: -1, Height: -1}) })
		return layout.Dimensions{}
	}))
	if !d.b.Clip.Empty() {
		t.Fatal("button covers overlay")
	}
	r.Detach(other)
	draw(r, h, Button("Save"))
	if d.closed != 0 || d.b.Clip.Empty() {
		t.Fatal("closing sibling window affected control")
	}
	h.parent++
	draw(r, h, Button("Save"))
	if d.closed != 1 {
		t.Fatal("old parent retained control")
	}
}

func TestFallback(t *testing.T) {
	for _, policy := range []app.NativeFallback{FallbackGiode, FallbackError, FallbackHidden} {
		r, h := harness(t)
		h.policy = policy
		draw(r, h, Button("OK").OnPlatform("unavailable"))
		h.flush()
		s := r.windows[h][identity{}]
		if (s.fallback != nil) != (policy == FallbackGiode) || (h.logged != 0) != (policy == FallbackError) {
			t.Fatalf("policy %v: fallback=%T logged=%v", policy, s.fallback, h.logged)
		}
		calls, layouts := 0, 0
		v := Camera().OnPlatform("unavailable").OnError(func(err error) { calls++ }).Fallback(elements.Raw(func(gtx layout.Context) layout.Dimensions {
			if !elements.Measuring() {
				layouts++
			}
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}))
		draw(r, h, v)
		h.flush()
		draw(r, h, v)
		h.flush()
		if calls != 1 || layouts != 1 {
			t.Fatalf("policy %v: errors=%d layouts=%d", policy, calls, layouts)
		}
	}
}

type testWidget struct {
	parent           uintptr
	bounds           Bounds
	visible          bool
	mounts, unmounts int
}

func (w *testWidget) Mount(h Host) error {
	h.Run(func(parent uintptr) { w.parent = parent })
	w.mounts++
	return nil
}
func (w *testWidget) Update(b Bounds)   { w.bounds = b }
func (w *testWidget) SetVisible(v bool) { w.visible = v }
func (w *testWidget) Unmount()          { w.unmounts++ }

func TestWidget(t *testing.T) {
	r, h := harness(t)
	w := new(testWidget)
	draw(r, h, New(w))
	draw(r, h, New(w))
	if w.parent != 7 || w.mounts != 1 || !w.visible || w.bounds.Frame != image.Rect(8, 10, 328, 250) {
		t.Fatalf("%+v", w)
	}
	draw(r, h, New(w).Hidden(true))
	if w.visible {
		t.Fatal("widget stayed visible")
	}
	draw(r, h, New(new(testWidget)))
	if w.unmounts != 1 {
		t.Fatalf("unmounts=%d", w.unmounts)
	}
}
func TestValues(t *testing.T) {
	var day time.Time
	var clock ui.TimeOfDay
	var checked bool
	var number float32
	var index int
	controls := []struct {
		n     *node
		value string
	}{
		{DatePicker().OnChange(func(v time.Time) { day = v }).n, "2026-01-02"},
		{TimePicker().OnChange(func(v ui.TimeOfDay) { clock = v }).n, "11:45"},
		{Switch().OnChange(func(v bool) { checked = v }).n, "true"},
		{Slider().OnChange(func(v float32) { number = v }).n, "0.5"},
		{Select([]string{"A", "B"}).OnChange(func(v int) { index = v }).n, "1"},
	}
	for _, c := range controls {
		if err := c.n.change(c.value); err != nil {
			t.Fatal(err)
		}
	}
	if day.Format(time.DateOnly) != "2026-01-02" || clock.Hour != 11 || clock.Minute != 45 || !checked || number != .5 || index != 1 {
		t.Fatal(day, clock, checked, number, index)
	}
	if Slider().Value(2).n.props.Value != "1" || Progress(-1).n.props.Value != "0" {
		t.Fatal("unbounded fraction")
	}
}

func TestMediaSource(t *testing.T) {
	r, h := harness(t)
	for _, c := range []*Control[string]{PDF("javascript:alert(1)"), Video("data:text/html,1"), Map(91, 30)} {
		draw(r, h, c)
		if r.windows[h][identity{}].driver != nil {
			t.Fatal("accepted", c.n.props.Value)
		}
	}
	draw(r, h, Map(53, 10))
	if r.windows[h][identity{}].driver == nil {
		t.Fatal("failed to recover after correcting coordinates")
	}
}
