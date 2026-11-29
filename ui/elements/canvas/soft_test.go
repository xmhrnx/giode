package canvas

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/xmhrnx/giode/internal/raster"
	"github.com/xmhrnx/giode/ui/fonts"
	"github.com/xmhrnx/giode/ui/styles"
)

func line(x0, y0, x1, y1 float32) []raster.Segment {
	return []raster.Segment{{Op: 'M', Pts: [3]f32.Point{{X: x0, Y: y0}}}, {Op: 'L', Pts: [3]f32.Point{{X: x1, Y: y1}}}}
}

func extentX(segs []raster.Segment) (lo, hi float32) {
	lo, hi = 1e9, -1e9
	for _, s := range segs {
		if s.Op == 'Z' {
			continue
		}
		for _, p := range s.Pts[:1] {
			lo, hi = min(lo, p.X), max(hi, p.X)
		}
	}
	return lo, hi
}

// Square caps reach half the width past the ends; butt caps stop there.
func TestStrokeCaps(t *testing.T) {
	butt := strokeOutline(line(10, 10, 50, 10), 8, StrokeStyle{Cap: CapButt})
	square := strokeOutline(line(10, 10, 50, 10), 8, StrokeStyle{Cap: CapSquare})
	if lo, hi := extentX(butt); lo < 9.9 || hi > 50.1 {
		t.Errorf("butt cap outline spans %v..%v, want 10..50", lo, hi)
	}
	if lo, hi := extentX(square); lo > 6.1 || hi < 53.9 {
		t.Errorf("square cap outline spans %v..%v, want 6..54", lo, hi)
	}
	dashed := strokeOutline(line(0, 10, 100, 10), 2, StrokeStyle{Dashes: []float32{10, 10}})
	starts := 0
	for _, s := range dashed {
		if s.Op == 'M' {
			starts++
		}
	}
	if starts < 5 {
		t.Errorf("a 10/10 dash over 100px made %d pieces, want 5", starts)
	}
}

func painter(w, h int) *Painter {
	p := &Painter{gtx: layout.Context{Ops: new(op.Ops), Constraints: layout.Exact(image.Pt(w, h))}, size: image.Pt(w, h), scale: 1}
	p.out = &p.root
	return p
}

func at(img *image.RGBA, x, y int) color.RGBA { return img.RGBAAt(x, y) }

// A multiply layer darkens what's under it; normal covers it.
func TestBlendModes(t *testing.T) {
	for _, tc := range []struct {
		mode BlendMode
		want color.RGBA
	}{
		{BlendNormal, color.RGBA{0, 0, 255, 255}},
		{BlendMultiply, color.RGBA{0, 0, 0, 255}},
		{BlendScreen, color.RGBA{255, 0, 255, 255}},
		{BlendLighten, color.RGBA{255, 0, 255, 255}},
	} {
		p := painter(20, 20)
		p.Rect(0, 0, 20, 20, 0, "#ff0000")
		p.Layer(LayerStyle{Blend: tc.mode}, func(p *Painter) { p.Rect(0, 0, 20, 20, 0, "#0000ff") })
		img := image.NewRGBA(image.Rect(0, 0, 20, 20))
		p.renderSoft(img, p.root)
		if got := at(img, 10, 10); got != tc.want {
			t.Errorf("blend %d: %v, want %v", tc.mode, got, tc.want)
		}
		if !blends(p.root) && tc.mode != BlendNormal {
			t.Errorf("blend %d not detected", tc.mode)
		}
	}
}

// A blurred layer spreads past its edges; opacity fades it.
func TestBlurAndOpacity(t *testing.T) {
	p := painter(40, 40)
	p.Layer(LayerStyle{Blur: 3, Opacity: 0.5}, func(p *Painter) { p.Rect(15, 15, 10, 10, 0, "#000000") })
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	p.renderSoft(img, p.root)
	if a := at(img, 20, 20).A; a < 100 || a > 135 {
		t.Errorf("center alpha %d, want about half", a)
	}
	if a := at(img, 13, 20).A; a == 0 {
		t.Error("the blur didn't spread past the edge")
	}
	if a := at(img, 2, 2).A; a != 0 {
		t.Errorf("the blur reached far away: alpha %d", a)
	}
}

// Text rasterized on the CPU draws its glyphs, letter spacing included.
func TestSoftwareText(t *testing.T) {
	fonts.UseGofont()
	p := painter(120, 40)
	w0, _ := p.Text(4, 4, "Hi", TextAnchorTopLeft, styles.Styles{FontSize: 16, Color: "#000000"})
	w1, _ := p.Text(4, 4, "Hi", TextAnchorTopLeft, styles.Styles{FontSize: 16, Color: "#000000", LetterSpacing: 6})
	if w1 < w0+5 {
		t.Errorf("letter spacing: %v wide, plain %v", w1, w0)
	}
	img := image.NewRGBA(image.Rect(0, 0, 120, 40))
	p.renderSoft(img, p.root[:1])
	dark := 0
	for y := 0; y < 40; y++ {
		for x := 0; x < 120; x++ {
			if at(img, x, y).A > 128 {
				dark++
			}
		}
	}
	if dark < 20 {
		t.Errorf("software text drew %d pixels", dark)
	}
}
