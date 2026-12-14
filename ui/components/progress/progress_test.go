package progress

import (
	"image"
	"os"
	"runtime"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func screenshot(t *testing.T, bar *ProgressElement, rtl bool) *image.RGBA {
	t.Helper()
	if runtime.GOOS == "linux" && os.Getenv("EGL_PLATFORM") == "" {
		t.Setenv("EGL_PLATFORM", "surfaceless")
	}
	win, err := headless.NewWindow(200, 8)
	if err != nil {
		t.Skipf("no offscreen renderer: %v", err)
	}
	defer win.Release()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(200, 8)}}
	if rtl {
		gtx.Locale = system.Locale{Direction: system.RTL}
	}
	bar.Layout(gtx)
	if err := win.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 8))
	if err := win.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	return img
}

// render draws a 200x8 bar at value v and returns the fill's extent
// along its middle row: the pixels in the fill colour.
func render(t *testing.T, v float32, rtl bool) (first, last int) {
	img := screenshot(t, Progress(v, styles.Styles{Color: "#ff0000", Background: "#0000ff"}), rtl)
	first, last = -1, -1
	for x := range 200 {
		c := img.RGBAAt(x, 4)
		if c.R > 200 && c.B < 50 {
			if first < 0 {
				first = x
			}
			last = x
		}
	}
	return first, last
}

func TestProgressFill(t *testing.T) {
	if f, l := render(t, 0.5, false); f > 1 || l < 97 || l > 102 {
		t.Errorf("half: fill %d..%d, want 0..~99", f, l)
	}
	if f, l := render(t, 0.5, true); f < 97 || f > 102 || l < 198 {
		t.Errorf("half, right to left: fill %d..%d, want ~100..199", f, l)
	}
	if f, _ := render(t, 0, false); f >= 0 {
		t.Errorf("empty: fill from %d", f)
	}
	if f, l := render(t, 1, false); f > 1 || l < 198 {
		t.Errorf("full: fill %d..%d", f, l)
	}
}

func TestGradientFill(t *testing.T) {
	st := styles.Styles{
		Color: "#ffffff", Background: "#0000ff",
		BackgroundGradient: properties.Linear(90, "#ff0000", "#00ff00"),
	}
	for _, rtl := range []bool{false, true} {
		img := screenshot(t, Progress(0.5, st), rtl)
		start, track := 0, 150
		if rtl {
			start, track = 100, 50
		}
		left, right := img.RGBAAt(start+5, 4), img.RGBAAt(start+94, 4)
		if left.R < 200 || left.G >= left.R || right.G < 200 || right.R >= right.G {
			t.Errorf("rtl=%t: gradient endpoints %v, %v", rtl, left, right)
		}
		if c := img.RGBAAt(track, 4); c.B < 240 || c.R > 10 || c.G > 10 {
			t.Errorf("rtl=%t: gradient leaked onto track: %v", rtl, c)
		}
	}
}
