package canvas

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"

	"github.com/xmhrnx/giode/v2/internal/raster"
)

// drawGPU draws cmds as Gio paths.
func (p *Painter) drawGPU(cmds []cmd) {
	ops := p.gtx.Ops
	for _, c := range cmds {
		switch c.kind {
		case cmdFill:
			if c.brush != nil {
				p.fillBrushGPU(c)
				continue
			}
			st := clip.Outline{Path: pathSpec(ops, c.segs)}.Op().Push(ops)
			paint.Fill(ops, c.col)
			st.Pop()
		case cmdRect:
			st := clip.UniformRRect(c.rect, c.radius).Push(ops)
			paint.Fill(ops, c.col)
			st.Pop()
		case cmdStroke:
			if !c.styled {
				st := clip.Stroke{Path: pathSpec(ops, c.segs), Width: c.width}.Op().Push(ops)
				paint.Fill(ops, c.col)
				st.Pop()
				continue
			}
			outline := strokeOutline(c.segs, c.width, c.style)
			if len(outline) == 0 {
				continue
			}
			st := clip.Outline{Path: pathSpec(ops, outline)}.Op().Push(ops)
			paint.Fill(ops, c.col)
			st.Pop()
		case cmdText:
			p.drawTextGPU(c.text)
		case cmdLayer:
			p.drawLayerGPU(c)
		case cmdDraw:
			p.drawRecordingGPU(c)
		}
	}
}

// drawLayerGPU draws a normally blended layer: faded with Gio's opacity
// layer, or, blurred, rasterized on the CPU.
func (p *Painter) drawLayerGPU(c cmd) {
	ops := p.gtx.Ops
	if c.layer.Blur > 0 {
		if p.inRecording {
			// Drawn where the recording is drawn: see drawRecordingGPU.
			return
		}
		img := raster.Image(softKey{hashCmds([]cmd{c}), p.size}, func() *image.RGBA {
			dst := image.NewRGBA(image.Rectangle{Max: p.size})
			p.renderSoft(dst, []cmd{c})
			return dst
		})
		raster.Draw(ops, img)
		return
	}
	o := c.layer.opacity()
	if o < 1 {
		st := paint.PushOpacity(ops, o)
		p.drawGPU(c.sub)
		st.Pop()
		return
	}
	p.drawGPU(c.sub)
}

// pathSpec builds a Gio path from segs.
func pathSpec(ops *op.Ops, segs []raster.Segment) clip.PathSpec {
	var path clip.Path
	path.Begin(ops)
	for _, s := range segs {
		switch s.Op {
		case 'M':
			path.MoveTo(s.Pts[0])
		case 'L':
			path.LineTo(s.Pts[0])
		case 'Q':
			path.QuadTo(s.Pts[0], s.Pts[1])
		case 'C':
			path.CubeTo(s.Pts[0], s.Pts[1], s.Pts[2])
		case 'Z':
			path.Close()
		}
	}
	return path.End()
}

// outlineRecorder is a rasterx scanner that keeps the edges a stroker
// makes instead of filling them: a stroke's outline, with its caps,
// joins and dashes, to fill as a path.
type outlineRecorder struct {
	pen   fixed.Point26_6
	edges [][2]fixed.Point26_6
}

func pt26(p fixed.Point26_6) f32.Point { return f32.Pt(float32(p.X)/64, float32(p.Y)/64) }

func (r *outlineRecorder) Start(a fixed.Point26_6) { r.pen = a }
func (r *outlineRecorder) Line(b fixed.Point26_6) {
	if b != r.pen {
		r.edges = append(r.edges, [2]fixed.Point26_6{r.pen, b})
	}
	r.pen = b
}
func (r *outlineRecorder) Draw()                              {}
func (r *outlineRecorder) GetPathExtent() fixed.Rectangle26_6 { return fixed.Rectangle26_6{} }
func (r *outlineRecorder) SetBounds(w, h int)                 {}
func (r *outlineRecorder) SetColor(color any)                 {}
func (r *outlineRecorder) SetWinding(useNonZeroWinding bool)  {}
func (r *outlineRecorder) Clear()                             {}
func (r *outlineRecorder) SetClip(rect image.Rectangle)       {}

// loops chains the recorded edges, which come in no particular order,
// into closed polygons with the same winding numbers: a path closes
// each of its figures, so loose edges would each close on themselves.
func (r *outlineRecorder) loops() []raster.Segment {
	from := make(map[fixed.Point26_6][]int, len(r.edges))
	for i, e := range r.edges {
		from[e[0]] = append(from[e[0]], i)
	}
	used := make([]bool, len(r.edges))
	var out []raster.Segment
	for i := range r.edges {
		if used[i] {
			continue
		}
		start := r.edges[i][0]
		out = append(out, raster.Segment{Op: 'M', Pts: [3]f32.Point{pt26(start)}})
		cur := i
		for {
			used[cur] = true
			end := r.edges[cur][1]
			out = append(out, raster.Segment{Op: 'L', Pts: [3]f32.Point{pt26(end)}})
			if end == start {
				break
			}
			next := -1
			for _, j := range from[end] {
				if !used[j] {
					next = j
					break
				}
			}
			if next < 0 {
				break
			}
			cur = next
		}
		out = append(out, raster.Segment{Op: 'Z'})
	}
	return out
}

// strokeOutline returns the outline of segs stroked width wide in
// style s, all in pixels, to fill with the nonzero rule.
func strokeOutline(segs []raster.Segment, width float32, s StrokeStyle) []raster.Segment {
	rec := &outlineRecorder{}
	d := rasterx.NewDasher(1<<20, 1<<20, rec)
	setStroke(d, width, s)
	raster.AddPath(d, segs, func(p f32.Point) fixed.Point26_6 {
		return fixed.Point26_6{X: fixed.Int26_6(p.X * 64), Y: fixed.Int26_6(p.Y * 64)}
	})
	return rec.loops()
}

// setStroke configures d for a stroke width pixels wide in style s.
func setStroke(d *rasterx.Dasher, width float32, s StrokeStyle) {
	limit := s.MiterLimit
	if limit <= 0 {
		limit = 4
	}
	capF := rasterx.ButtCap
	switch s.Cap {
	case CapRound:
		capF = rasterx.RoundCap
	case CapSquare:
		capF = rasterx.SquareCap
	}
	join, gap := rasterx.Miter, rasterx.FlatGap
	switch s.Join {
	case JoinRound:
		join, gap = rasterx.Round, rasterx.RoundGap
	case JoinBevel:
		join, gap = rasterx.Bevel, rasterx.FlatGap
	}
	var dashes []float64
	for _, v := range s.Dashes {
		dashes = append(dashes, float64(v))
	}
	d.SetStroke(fixed.Int26_6(width*64), fixed.Int26_6(limit*64), capF, nil, gap, join, dashes, float64(s.DashOffset))
}

// fillBrushGPU fills a path with a gradient or an image.
func (p *Painter) fillBrushGPU(c cmd) {
	ops := p.gtx.Ops
	b := c.brush
	defer clip.Outline{Path: pathSpec(ops, c.segs)}.Op().Push(ops).Pop()
	if b.img != nil {
		sz := b.img.rgba.Bounds().Size()
		if sz.X == 0 || sz.Y == 0 {
			return
		}
		place := f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(b.rect.Dx()/float32(sz.X), b.rect.Dy()/float32(sz.Y))).Offset(b.rect.Min)
		defer op.Affine(b.xf.Mul(place)).Push(ops).Pop()
		defer clip.Rect{Max: sz}.Push(ops).Pop()
		b.img.op.Add(ops)
		paint.PaintOp{}.Add(ops)
		return
	}
	// A gradient is drawn as an image of the colors over the path's
	// bounds, clipped by the path; on the canvas it covers no more than
	// the canvas, and in a recording, at most maxGradientPx a side,
	// stretched past that.
	bounds := segBounds(c.segs)
	if !p.inRecording {
		bounds = bounds.Intersect(image.Rectangle{Max: p.size})
	}
	if bounds.Empty() {
		return
	}
	k := min(1, float32(maxGradientPx)/float32(max(bounds.Dx(), bounds.Dy())))
	isz := image.Pt(max(1, int(float32(bounds.Dx())*k+0.5)), max(1, int(float32(bounds.Dy())*k+0.5)))
	img := raster.Image(gradKey{hashCmds([]cmd{c}), bounds, isz}, func() *image.RGBA {
		dst := image.NewRGBA(image.Rectangle{Max: isz})
		kx, ky := float32(bounds.Dx())/float32(isz.X), float32(bounds.Dy())/float32(isz.Y)
		inv := b.xf.Invert()
		g := b.grad
		for y := range isz.Y {
			for x := range isz.X {
				q := f32.Pt(float32(bounds.Min.X)+(float32(x)+0.5)*kx, float32(bounds.Min.Y)+(float32(y)+0.5)*ky)
				col := g.at(g.offset(inv.Transform(q)))
				o := y*dst.Stride + x*4
				dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = col.R, col.G, col.B, col.A
			}
		}
		return dst
	})
	img.Filter = paint.FilterLinear
	tr := f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(bounds.Dx())/float32(isz.X), float32(bounds.Dy())/float32(isz.Y))).Offset(f32.Pt(float32(bounds.Min.X), float32(bounds.Min.Y)))
	defer op.Affine(tr).Push(ops).Pop()
	raster.Draw(ops, img)
}

// maxGradientPx caps the side of a gradient's image in a recording.
const maxGradientPx = 1024

type gradKey struct {
	hash   uint64
	bounds image.Rectangle
	size   image.Point
}

// segBounds is the smallest whole-pixel rectangle holding segs and
// their control points.
func segBounds(segs []raster.Segment) image.Rectangle {
	lo, hi := f32.Pt(1e30, 1e30), f32.Pt(-1e30, -1e30)
	n := map[byte]int{'M': 1, 'L': 1, 'Q': 2, 'C': 3}
	for _, s := range segs {
		for _, q := range s.Pts[:n[s.Op]] {
			lo = f32.Pt(min(lo.X, q.X), min(lo.Y, q.Y))
			hi = f32.Pt(max(hi.X, q.X), max(hi.Y, q.Y))
		}
	}
	if lo.X > hi.X {
		return image.Rectangle{}
	}
	return image.Rect(int(math.Floor(float64(lo.X))), int(math.Floor(float64(lo.Y))), int(math.Ceil(float64(hi.X))), int(math.Ceil(float64(hi.Y))))
}
