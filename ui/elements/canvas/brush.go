package canvas

import (
	"fmt"
	"hash"
	"image"
	"image/color"
	"image/draw"
	"math"
	"reflect"
	"slices"
	"sort"
	"sync"

	"gioui.org/f32"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/ui/elements/internal/base"
	"github.com/xmhrnx/giode/ui/styles/properties"
)

// GradientKind is a Gradient's shape.
type GradientKind uint8

const (
	// GradientLinear changes color along a line.
	GradientLinear GradientKind = iota
	// GradientRadial changes color outwards from a center.
	GradientRadial
)

// GradientStop is a Gradient's color at Offset, 0 to 1 along it: the
// ColorStop CSS gradients take.
type GradientStop = properties.ColorStop

// Gradient is a smooth change of color that Path.FillGradient and
// Path.StrokeGradient paint with, in dp. Past its first and last stops
// it keeps their colors. Colors mix as CSS gradients mix them, with
// transparency premultiplied.
type Gradient struct {
	Kind GradientKind
	// X1, Y1 is a linear gradient's start (offset 0) and X2, Y2 its end
	// (offset 1); a radial one's center.
	X1, Y1, X2, Y2 float32
	// R is a radial gradient's radius, where offset 1 is.
	R     float32
	Stops []GradientStop
}

// NewLinearGradient is a gradient from (x1, y1) to (x2, y2).
//
//	path.FillGradient(giode.NewLinearGradient(0, 0, 0, 40,
//		giode.ColorStop{Offset: 0, Color: "#ffffff"},
//		giode.ColorStop{Offset: 1, Color: "theme.primary"}))
func NewLinearGradient(x1, y1, x2, y2 float32, stops ...GradientStop) Gradient {
	return Gradient{Kind: GradientLinear, X1: x1, Y1: y1, X2: x2, Y2: y2, Stops: stops}
}

// NewRadialGradient is a gradient out from (cx, cy) to radius r.
func NewRadialGradient(cx, cy, r float32, stops ...GradientStop) Gradient {
	return Gradient{Kind: GradientRadial, X1: cx, Y1: cy, R: r, Stops: stops}
}

// brush paints a fill with a gradient or an image, in pixels; xf maps
// its space onto the canvas.
type brush struct {
	grad *gradient
	img  *imageEntry
	// rect is where the image goes.
	rect frect
	xf   f32.Affine2D
}

// frect is a rectangle in fractional pixels.
type frect struct{ Min, Max f32.Point }

func (r frect) Dx() float32 { return r.Max.X - r.Min.X }
func (r frect) Dy() float32 { return r.Max.Y - r.Min.Y }

// gradient is a Gradient in pixels, with its colors resolved.
type gradient struct {
	kind   GradientKind
	p1, p2 f32.Point
	r      float32
	stops  []stop
	lut    *[256]color.RGBA // premultiplied, built on first use
	once   sync.Once
}

type stop struct {
	off float32
	col color.NRGBA
}

func (p *Painter) gradient(g Gradient) *gradient {
	gr := &gradient{kind: g.Kind, p1: p.pt(g.X1, g.Y1), p2: p.pt(g.X2, g.Y2), r: g.R * p.scale}
	for _, s := range g.Stops {
		gr.stops = append(gr.stops, stop{off: min(max(s.Offset, 0), 1), col: base.ResolveColor(s.Color)})
	}
	sort.SliceStable(gr.stops, func(i, j int) bool { return gr.stops[i].off < gr.stops[j].off })
	return gr
}

// at is the gradient's color at t, premultiplied.
func (g *gradient) at(t float32) color.RGBA {
	g.once.Do(func() {
		g.lut = new([256]color.RGBA)
		for i := range g.lut {
			g.lut[i] = g.mix(float32(i) / 255)
		}
	})
	if t != t { // NaN
		t = 0
	}
	return g.lut[int(min(max(t, 0), 1)*255+0.5)]
}

func (g *gradient) mix(t float32) color.RGBA {
	n := len(g.stops)
	switch {
	case n == 0:
		return color.RGBA{}
	case t <= g.stops[0].off:
		return premul(g.stops[0].col)
	case t >= g.stops[n-1].off:
		return premul(g.stops[n-1].col)
	}
	i := 1
	for g.stops[i].off < t {
		i++
	}
	a, b := g.stops[i-1], g.stops[i]
	f := float32(0)
	if b.off > a.off {
		f = (t - a.off) / (b.off - a.off)
	}
	ca, cb := premul(a.col), premul(b.col)
	l := func(x, y uint8) uint8 { return uint8(float32(x)*(1-f) + float32(y)*f + 0.5) }
	return color.RGBA{l(ca.R, cb.R), l(ca.G, cb.G), l(ca.B, cb.B), l(ca.A, cb.A)}
}

func premul(c color.NRGBA) color.RGBA {
	a := uint32(c.A)
	return color.RGBA{uint8(uint32(c.R) * a / 255), uint8(uint32(c.G) * a / 255), uint8(uint32(c.B) * a / 255), c.A}
}

// offset is where q, in the gradient's space, is along it.
func (g *gradient) offset(q f32.Point) float32 {
	if g.kind == GradientRadial {
		if g.r <= 0 {
			return 1
		}
		d := q.Sub(g.p1)
		return float32(math.Hypot(float64(d.X), float64(d.Y))) / g.r
	}
	d := g.p2.Sub(g.p1)
	l2 := d.X*d.X + d.Y*d.Y
	if l2 == 0 {
		return 0
	}
	v := q.Sub(g.p1)
	return (v.X*d.X + v.Y*d.Y) / l2
}

// sampler returns the brush's color at a canvas pixel, premultiplied.
func (b *brush) sampler() func(x, y int) color.RGBA {
	inv := b.xf.Invert()
	if g := b.grad; g != nil {
		return func(x, y int) color.RGBA {
			return g.at(g.offset(inv.Transform(f32.Pt(float32(x)+0.5, float32(y)+0.5))))
		}
	}
	img := b.img.rgba
	sz := img.Bounds().Size()
	w, h := b.rect.Dx(), b.rect.Dy()
	if w == 0 || h == 0 || sz.X == 0 || sz.Y == 0 {
		return func(x, y int) color.RGBA { return color.RGBA{} }
	}
	kx, ky := float32(sz.X)/w, float32(sz.Y)/h
	return func(x, y int) color.RGBA {
		q := inv.Transform(f32.Pt(float32(x)+0.5, float32(y)+0.5)).Sub(b.rect.Min)
		u, v := q.X*kx, q.Y*ky
		if u < 0 || v < 0 || u >= float32(sz.X) || v >= float32(sz.Y) {
			return color.RGBA{}
		}
		return bilinear(img, u-0.5, v-0.5)
	}
}

// bilinear samples img (premultiplied) between pixel centers, clamped
// to its edges.
func bilinear(img *image.RGBA, u, v float32) color.RGBA {
	sz := img.Bounds().Size()
	x0, y0 := int(math.Floor(float64(u))), int(math.Floor(float64(v)))
	fx, fy := u-float32(x0), v-float32(y0)
	px := func(x, y int) [4]float32 {
		x, y = min(max(x, 0), sz.X-1), min(max(y, 0), sz.Y-1)
		o := y*img.Stride + x*4
		return [4]float32{float32(img.Pix[o]), float32(img.Pix[o+1]), float32(img.Pix[o+2]), float32(img.Pix[o+3])}
	}
	a, b, c, d := px(x0, y0), px(x0+1, y0), px(x0, y0+1), px(x0+1, y0+1)
	var out [4]uint8
	for i := range 4 {
		top := a[i]*(1-fx) + b[i]*fx
		bot := c[i]*(1-fx) + d[i]*fx
		out[i] = uint8(top*(1-fy) + bot*fy + 0.5)
	}
	return color.RGBA{out[0], out[1], out[2], out[3]}
}

func (b *brush) hash(h hash.Hash64) {
	if g := b.grad; g != nil {
		fmt.Fprint(h, "g", g.kind, g.p1, g.p2, g.r, g.stops, b.xf)
		return
	}
	fmt.Fprintf(h, "i%p%v%v", b.img, b.rect, b.xf)
}

// FillGradient fills the area the path encloses (nonzero winding) with
// g.
func (pa *Path) FillGradient(g Gradient) {
	if len(pa.segs) == 0 {
		return
	}
	pa.p.record(cmd{kind: cmdFill, segs: slices.Clone(pa.segs), brush: &brush{grad: pa.p.gradient(g)}})
}

// StrokeGradient draws the path's outline width dp wide, painted with
// g, with the caps, joins and dashes of s.
func (pa *Path) StrokeGradient(width float32, g Gradient, s StrokeStyle) {
	if len(pa.segs) == 0 || width <= 0 {
		return
	}
	outline := strokeOutline(pa.segs, width*pa.p.scale, pa.p.pxStyle(s))
	pa.p.record(cmd{kind: cmdFill, segs: outline, brush: &brush{grad: pa.p.gradient(g)}})
}

// FillImage fills the area the path encloses with img, stretched over
// the rectangle at (x, y), w by h dp; outside that rectangle the area
// is left clear. img is uploaded to the GPU once and kept while it's
// drawn: draw a new image, not the same one changed, to change it.
func (pa *Path) FillImage(img image.Image, x, y, w, h float32) {
	if len(pa.segs) == 0 || img == nil {
		return
	}
	r := frect{Min: pa.p.pt(x, y), Max: pa.p.pt(x+w, y+h)}
	pa.p.record(cmd{kind: cmdFill, segs: slices.Clone(pa.segs), brush: &brush{img: imageFor(img), rect: r}})
}

// Image draws img stretched over the rectangle at (x, y), w by h dp,
// transformed as everything else is. img is uploaded to the GPU once
// and kept while it's drawn: draw a new image, not the same one
// changed, to change it.
func (p *Painter) Image(img image.Image, x, y, w, h float32) {
	pa := p.Path()
	pa.MoveTo(x, y)
	pa.LineTo(x+w, y)
	pa.LineTo(x+w, y+h)
	pa.LineTo(x, y+h)
	pa.Close()
	pa.FillImage(img, x, y, w, h)
}

// pxStyle is s with its dashes in pixels.
func (p *Painter) pxStyle(s StrokeStyle) StrokeStyle {
	if len(s.Dashes) > 0 {
		d := make([]float32, len(s.Dashes))
		for i, v := range s.Dashes {
			d[i] = v * p.scale
		}
		s.Dashes = d
	}
	s.DashOffset *= p.scale
	return s
}

// imageEntry is an image as the canvas draws it: premultiplied RGBA for
// the CPU, and its GPU image.
type imageEntry struct {
	rgba *image.RGBA
	op   paint.ImageOp
	used uint64
}

var images struct {
	sync.Mutex
	m     map[image.Image]*imageEntry
	bytes int
	tick  uint64
}

// maxImageBytes bounds the images kept; least recently drawn go first.
const maxImageBytes = 64 << 20

// imageFor returns img's entry, made the first time it's drawn.
func imageFor(img image.Image) *imageEntry {
	cacheable := reflect.TypeOf(img).Comparable()
	images.Lock()
	defer images.Unlock()
	images.tick++
	if cacheable {
		if e, ok := images.m[img]; ok {
			e.used = images.tick
			return e
		}
	}
	rgba, ok := img.(*image.RGBA)
	if !ok || rgba.Rect.Min != (image.Point{}) {
		rgba = image.NewRGBA(image.Rectangle{Max: img.Bounds().Size()})
		draw.Draw(rgba, rgba.Rect, img, img.Bounds().Min, draw.Src)
	}
	e := &imageEntry{rgba: rgba, op: paint.NewImageOp(rgba), used: images.tick}
	if !cacheable {
		return e
	}
	if images.m == nil {
		images.m = make(map[image.Image]*imageEntry)
	}
	images.m[img] = e
	images.bytes += len(rgba.Pix)
	if images.bytes > maxImageBytes {
		type kv struct {
			k    image.Image
			used uint64
		}
		all := make([]kv, 0, len(images.m))
		for k, v := range images.m {
			all = append(all, kv{k, v.used})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].used < all[j].used })
		for _, kv := range all {
			if images.bytes <= maxImageBytes*3/4 || kv.k == img {
				break
			}
			images.bytes -= len(images.m[kv.k].rgba.Pix)
			delete(images.m, kv.k)
		}
	}
	return e
}
