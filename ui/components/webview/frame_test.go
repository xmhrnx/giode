package webview

import (
	"errors"
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/box"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

type testHost struct {
	platform.Host
	queue []func()
}

func (h *testHost) Post(f func()) { h.queue = append(h.queue, f) }
func (h *testHost) flush() {
	for _, fn := range h.queue {
		fn()
	}
	h.queue = nil
}

type testDriver struct {
	emit                func(event)
	rect                image.Rectangle
	sizeChanges, closed int
	actions             []action
	values              []string
}

func (d *testDriver) place(rect image.Rectangle, _ float32) { d.rect = rect; d.sizeChanges++ }
func (d *testDriver) command(op action, value string) error {
	d.actions = append(d.actions, op)
	d.values = append(d.values, value)
	return nil
}
func (d *testDriver) close() { d.closed++ }

func testFrame(r *renderer, h *testHost, view elements.Element) {
	area := image.Rect(8, 10, 408, 310)
	gtx := layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(area.Size()), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	commit := r.Begin(h, area)
	elements.BeginFrame()
	elements.SetWindowSize(area.Size())
	if view != nil {
		view.Layout(gtx)
	}
	elements.DrainPortals(gtx)
	elements.EndFrame()
	commit()
}

func TestBrowserLifecycle(t *testing.T) {
	h := new(testHost)
	d := new(testDriver)
	opens := 0
	r := &renderer{windows: make(map[platform.Host]map[identity]*slot), open: func(_ platform.Host, emit func(event)) (driver, error) {
		opens++
		d.emit = emit
		return d, nil
	}}
	var ctl Controller
	var loaded string
	var problem error
	var modal bool
	build := func(address string) elements.Element {
		v := New(styles.Styles{FlexGrow: 1, Width: -1}).Key("browser").URL(address).Controller(&ctl).
			OnLoad(func(s string) { loaded = s }).OnError(func(err error) { problem = err })
		return elements.Raw(func(gtx layout.Context) layout.Dimensions {
			elements.Measure(gtx, v)
			if modal {
				elements.RegisterOverlay(func() elements.Element { return box.Box(styles.Styles{Width: -1, Height: -1}) })
			}
			return box.Stack(styles.Styles{Width: -1, Height: -1}, box.Box(styles.Styles{Height: 30}), v).Layout(gtx)
		})
	}
	const url = "https://example.org"
	testFrame(r, h, build(url))
	testFrame(r, h, build(url))
	if opens != 1 || len(d.actions) != 1 || d.values[0] != url || d.sizeChanges != 1 || d.rect != image.Rect(8, 40, 408, 310) {
		t.Fatalf("opens=%d, driver=%+v", opens, d)
	}
	d.emit(event{url: url, loaded: true})
	if loaded != "" {
		t.Fatal("driver ran the callback outside the UI queue")
	}
	h.flush()
	if loaded != url {
		t.Fatal(loaded)
	}
	modal = true
	testFrame(r, h, build(url))
	if !d.rect.Empty() {
		t.Fatal("browser covered a modal")
	}
	modal = false
	testFrame(r, h, build(url))
	if d.rect.Empty() || len(d.actions) != 1 {
		t.Fatal("modal lost the page")
	}
	testFrame(r, h, build("file:///local"))
	h.flush()
	if problem == nil || len(d.actions) != 1 {
		t.Fatal("invalid URL reached browser")
	}
	testFrame(r, h, build(url+"/next"))
	if len(d.actions) != 2 || d.values[1] != url+"/next" {
		t.Fatal(d.values)
	}
	if err := ctl.Back(); err != nil || d.actions[2] != back {
		t.Fatal(err)
	}
	d.emit(event{url: "late", loaded: true})
	testFrame(r, h, nil)
	h.flush()
	if loaded != url || d.closed != 1 || !errors.Is(ctl.Reload(), ErrDetached) || len(r.windows) != 0 {
		t.Fatal("stale browser")
	}
}

func TestBrowserKeyedOrderAndClipping(t *testing.T) {
	h := new(testHost)
	var browsers []*testDriver
	r := &renderer{windows: make(map[platform.Host]map[identity]*slot), open: func(platform.Host, func(event)) (driver, error) {
		d := new(testDriver)
		browsers = append(browsers, d)
		return d, nil
	}}
	build := func(first, second string) elements.Element {
		card := func(key string) *View { return New(styles.Styles{Height: 100, Width: -1}).Key(key).HTML(key) }
		return elements.Raw(func(gtx layout.Context) layout.Dimensions {
			clip := elements.VisibleClip{Size: image.Pt(300, 150)}
			defer elements.PushVisibleClip(&clip)()
			return box.Stack(styles.Styles{}, card(first), card(second)).Layout(gtx)
		})
	}
	testFrame(r, h, build("a", "b"))
	testFrame(r, h, build("b", "a"))
	if len(browsers) != 2 || len(browsers[0].actions) != 1 || browsers[0].actions[0] != loadHTML ||
		browsers[0].rect != image.Rect(8, 110, 308, 160) || browsers[1].rect != image.Rect(8, 10, 308, 110) {
		t.Fatalf("wrong placements: %+v, %+v", browsers[0], browsers[1])
	}
	r.Detach(h)
	if browsers[0].closed != 1 || browsers[1].closed != 1 {
		t.Fatal("browser survived native view loss")
	}
}

func TestUnsupportedBrowserReportsOnce(t *testing.T) {
	h := new(testHost)
	r := &renderer{windows: make(map[platform.Host]map[identity]*slot), open: func(platform.Host, func(event)) (driver, error) {
		return nil, platform.ErrNotSupported
	}}
	failures := 0
	v := New().OnError(func(err error) {
		if errors.Is(err, platform.ErrNotSupported) {
			failures++
		}
	})
	testFrame(r, h, v)
	testFrame(r, h, v)
	h.flush()
	if failures != 1 {
		t.Fatalf("got %d errors", failures)
	}
	r.Detach(h)
}

func TestControllerReplacement(t *testing.T) {
	h := new(testHost)
	d := new(testDriver)
	r := &renderer{windows: make(map[platform.Host]map[identity]*slot), open: func(platform.Host, func(event)) (driver, error) {
		return d, nil
	}}
	var first, second Controller
	v := New().HTML("<p>Hello</p>").Controller(&first)
	testFrame(r, h, v)
	testFrame(r, h, v.Controller(&second))
	if !errors.Is(first.Back(), ErrDetached) || second.Back() != nil {
		t.Fatal("replaced controller still attached or replacement detached")
	}
	r.Detach(h)
	if !errors.Is(second.Back(), ErrDetached) || d.closed != 1 {
		t.Fatal("controller survived browser teardown")
	}
}
