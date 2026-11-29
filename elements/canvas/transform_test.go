package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
)

func near(a, b f32.Point) bool {
	return math.Abs(float64(a.X-b.X)) < 0.01 && math.Abs(float64(a.Y-b.Y)) < 0.01
}

// A rectangle turned a quarter around its center keeps its corners,
// in a different order; moved, it stays a rectangle.
func TestTransformRect(t *testing.T) {
	p := painter(100, 100)
	p.Transform(Affine{}.Rotate(f32.Pt(50, 50), math.Pi/2), func(p *Painter) {
		p.Rect(30, 40, 40, 20, 0, "#ff0000")
	})
	c := p.root[0]
	if c.kind != cmdFill {
		t.Fatalf("a turned rectangle is a %v, want a filled path", c.kind)
	}
	// (30,40) turns to (60,30) around (50,50).
	if !near(c.segs[0].Pts[0], f32.Pt(60, 30)) {
		t.Errorf("first corner at %v, want (60,30)", c.segs[0].Pts[0])
	}
	p = painter(100, 100)
	p.Transform(Affine{}.Offset(f32.Pt(5, 7)), func(p *Painter) {
		p.Rect(10, 10, 20, 20, 2, "#ff0000")
	})
	if c := p.root[0]; c.kind != cmdRect || c.rect != image.Rect(15, 17, 35, 37) {
		t.Errorf("moved rectangle: %v %v", c.kind, c.rect)
	}
}

// Transforms nest, inner first; their offsets are in dp.
func TestTransformNestedDp(t *testing.T) {
	p := painter(100, 100)
	p.scale = 2
	p.Transform(Affine{}.Offset(f32.Pt(10, 0)), func(p *Painter) {
		p.Transform(Affine{}.Scale(f32.Point{}, f32.Pt(2, 2)), func(p *Painter) {
			path := p.Path()
			path.MoveTo(1, 1)
			path.LineTo(2, 1)
			path.Fill("#000")
		})
	})
	// (1,1)dp = (2,2)px, scaled to (4,4), moved 10dp = 20px.
	if got := p.root[0].segs[0].Pts[0]; !near(got, f32.Pt(24, 4)) {
		t.Errorf("point at %v, want (24,4)", got)
	}
}

// A stroke scaled 3x one way becomes an outline 3x as wide that way.
func TestTransformStrokeScales(t *testing.T) {
	p := painter(200, 200)
	p.Transform(Affine{}.Scale(f32.Point{}, f32.Pt(1, 3)), func(p *Painter) {
		p.Line(10, 20, 90, 20, 2, "#000")
	})
	c := p.root[0]
	if c.kind != cmdFill {
		t.Fatalf("scaled stroke is a %v, want its outline", c.kind)
	}
	lo, hi := float32(1e9), float32(-1e9)
	for _, s := range c.segs {
		if s.Op != 'Z' {
			lo, hi = min(lo, s.Pts[0].Y), max(hi, s.Pts[0].Y)
		}
	}
	if math.Abs(float64(hi-lo-6)) > 0.1 || math.Abs(float64(lo-57)) > 0.1 {
		t.Errorf("outline spans y %v..%v, want 57..63", lo, hi)
	}
}

func pixel(img *image.RGBA, x, y int) color.RGBA {
	o := img.PixOffset(x, y)
	return color.RGBA{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

func render(p *Painter) *image.RGBA {
	dst := image.NewRGBA(image.Rectangle{Max: p.size})
	p.renderSoft(dst, p.root)
	return dst
}

func TestGradientFill(t *testing.T) {
	p := painter(100, 20)
	path := p.Path()
	path.MoveTo(0, 0)
	path.LineTo(100, 0)
	path.LineTo(100, 20)
	path.LineTo(0, 20)
	path.Close()
	path.FillGradient(NewLinearGradient(0, 0, 100, 0, GradientStop{Offset: 0, Color: "#ff0000"}, GradientStop{Offset: 1, Color: "#0000ff"}))
	img := render(p)
	if c := pixel(img, 2, 10); c.R < 240 || c.B > 15 || c.A != 255 {
		t.Errorf("start of a red-to-blue gradient is %v", c)
	}
	if c := pixel(img, 50, 10); c.R < 115 || c.R > 140 || c.B < 115 || c.B > 140 {
		t.Errorf("middle is %v, want half red, half blue", c)
	}
	if c := pixel(img, 97, 10); c.B < 240 || c.R > 15 {
		t.Errorf("end is %v", c)
	}

	p = painter(100, 100)
	p.Circle(50, 50, 50, "#000")
	p.root[0].brush = &brush{grad: p.gradient(NewRadialGradient(50, 50, 50, GradientStop{Offset: 0, Color: "#ffffff"}, GradientStop{Offset: 1, Color: "#000000"}))}
	img = render(p)
	if c, e := pixel(img, 50, 50), pixel(img, 50, 95); c.R < 245 || e.R > 30 {
		t.Errorf("radial gradient: center %v, edge %v", c, e)
	}

	// On the GPU it's drawn as an image clipped by the path.
	p = painter(100, 20)
	path = p.Path()
	path.MoveTo(0, 0)
	path.LineTo(100, 20)
	path.LineTo(0, 20)
	path.Close()
	path.FillGradient(NewLinearGradient(0, 0, 100, 0, GradientStop{Offset: 0, Color: "#ff0000"}, GradientStop{Offset: 1, Color: "#0000ff"}))
	p.drawGPU(p.root)
}

// A turned gradient turns with its shape.
func TestGradientTransformed(t *testing.T) {
	p := painter(100, 100)
	p.Transform(Affine{}.Rotate(f32.Pt(50, 50), math.Pi/2), func(p *Painter) {
		path := p.Path()
		path.MoveTo(0, 0)
		path.LineTo(100, 0)
		path.LineTo(100, 100)
		path.LineTo(0, 100)
		path.Close()
		path.FillGradient(NewLinearGradient(0, 0, 100, 0, GradientStop{Offset: 0, Color: "#ff0000"}, GradientStop{Offset: 1, Color: "#0000ff"}))
	})
	img := render(p)
	// Left to right before, top to bottom after.
	if top, bottom := pixel(img, 50, 2), pixel(img, 50, 97); top.R < 240 || bottom.B < 240 {
		t.Errorf("turned gradient: top %v, bottom %v", top, bottom)
	}
}

func TestImageFill(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.Set(0, 0, color.RGBA{255, 0, 0, 255})
	src.Set(1, 0, color.RGBA{0, 255, 0, 255})
	src.Set(0, 1, color.RGBA{0, 0, 255, 255})
	src.Set(1, 1, color.RGBA{255, 255, 255, 255})
	p := painter(40, 40)
	p.Image(src, 0, 0, 40, 40)
	img := render(p)
	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{{3, 3, color.RGBA{255, 0, 0, 255}}, {36, 3, color.RGBA{0, 255, 0, 255}}, {3, 36, color.RGBA{0, 0, 255, 255}}, {36, 36, color.RGBA{255, 255, 255, 255}}} {
		if got := pixel(img, c.x, c.y); got != c.want {
			t.Errorf("pixel (%d,%d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
	// Flipped left to right.
	p = painter(40, 40)
	p.Transform(Affine{}.Scale(f32.Pt(20, 0), f32.Pt(-1, 1)), func(p *Painter) {
		p.Image(src, 0, 0, 40, 40)
	})
	if got := pixel(render(p), 3, 3); got != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("flipped image's top left is %v, want green", got)
	}
	// One upload per image.
	if imageFor(src) != imageFor(src) {
		t.Error("the same image got two entries")
	}
	p.drawGPU(p.root)
}

// A recording drawn moved draws what drawing it there directly does,
// and its GPU ops are built once.
func TestRecording(t *testing.T) {
	scene := func(p *Painter) {
		p.Rect(5, 5, 20, 10, 3, "#ff0000")
		p.Line(5, 30, 40, 30, 3, "#00ff00")
		path := p.Path()
		path.MoveTo(10, 40)
		path.LineTo(30, 40)
		path.LineTo(20, 55)
		path.Close()
		path.FillGradient(NewLinearGradient(10, 40, 30, 40, GradientStop{Offset: 0, Color: "#000"}, GradientStop{Offset: 1, Color: "#fff"}))
	}
	xf := Affine{}.Rotate(f32.Pt(30, 30), 0.3).Offset(f32.Pt(10, 5))

	direct := painter(80, 80)
	direct.Transform(xf, scene)
	want := render(direct)

	p := painter(80, 80)
	rec := p.Record(scene)
	if len(p.root) != 0 {
		t.Fatal("Record drew")
	}
	p.Transform(xf, func(p *Painter) { p.Draw(rec) })
	got := render(p)
	diff := 0
	for i := range want.Pix {
		if d := int(want.Pix[i]) - int(got.Pix[i]); d > 2 || d < -2 {
			diff++
		}
	}
	if diff > 0 {
		t.Errorf("%d bytes differ between a recording and drawing directly", diff)
	}

	p.drawGPU(p.root)
	ops := &rec.ops
	p.drawGPU(p.root)
	if !rec.built || &rec.ops != ops {
		t.Error("recording's ops weren't kept")
	}
	if blends(p.root) {
		t.Error("a plain recording blends")
	}
	r2 := p.Record(func(p *Painter) {
		p.Layer(LayerStyle{Blend: BlendMultiply}, func(p *Painter) { p.Circle(5, 5, 5, "#f00") })
	})
	p.Draw(r2)
	if !blends(p.root) {
		t.Error("a canvas drawing a blending recording doesn't blend")
	}
}

func TestRawPath(t *testing.T) {
	var rp RawPath
	rp.MoveTo(f32.Pt(10, 10))
	rp.LineTo(f32.Pt(50, 10))
	if lo, hi := extentX(rp.StrokeOutline(8, StrokeStyle{Cap: CapSquare}).segs); lo > 6.1 || hi < 53.9 {
		t.Errorf("square-capped outline spans %v..%v, want 6..54", lo, hi)
	}
	ops := new(op.Ops)
	rp.Stroke(ops, 4, StrokeStyle{Cap: CapRound}).Push(ops).Pop()
	rp.Close()
	rp.Fill(ops).Push(ops).Pop()

	a := image.NewRGBA(image.Rect(0, 0, 4, 4))
	b := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range a.Pix {
		a.Pix[i], b.Pix[i] = 255, 128
		if i%4 == 3 {
			b.Pix[i] = 255
		}
	}
	BlendImage(a, b, BlendMultiply, 1)
	if a.Pix[0] != 128 {
		t.Errorf("multiply white by half gray: %d, want 128", a.Pix[0])
	}
	BlurImage(a, 2)
}

// Text keeps whole-pixel placement when only moved, and turns with a
// rotation.
func TestTransformText(t *testing.T) {
	p := painter(200, 100)
	p.Transform(Affine{}.Offset(f32.Pt(10.4, 3)), func(p *Painter) {
		p.Text(5, 5, "Hi", TextAnchorTopLeft)
	})
	if tx := p.root[0].text; tx.xf != (Affine{}) || !near(tx.at, f32.Pt(15.4, 8)) {
		t.Errorf("moved text: at %v, xf %v", tx.at, tx.xf)
	}
	p = painter(200, 100)
	p.Transform(Affine{}.Rotate(f32.Point{}, math.Pi/2), func(p *Painter) {
		p.Text(5, 0, "Hi", TextAnchorTopLeft)
	})
	tx := p.root[0].text
	if got := textTransform(tx).Transform(f32.Point{}); !near(got, f32.Pt(0, 5)) {
		t.Errorf("turned text's origin at %v, want (0,5)", got)
	}
}
