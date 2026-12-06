package canvas

import (
	"image"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"

	"github.com/xmhrnx/giode/v2/internal/raster"
)

// RawPath is a path in pixels for drawing with Gio ops directly, with
// the canvas's stroker: caps, joins, miter limits and dashes that
// clip.Stroke doesn't draw.
//
//	var rp giode.RawPath
//	rp.MoveTo(f32.Pt(10, 10))
//	rp.LineTo(f32.Pt(90, 40))
//	rp.LineTo(f32.Pt(10, 70))
//	st := rp.Stroke(gtx.Ops, 6, giode.StrokeStyle{Cap: giode.CapRound, Join: giode.JoinMiter}).Push(gtx.Ops)
//	paint.Fill(gtx.Ops, color.NRGBA{A: 255})
//	st.Pop()
//
// The clip ops it returns go under the transform in effect, as any
// clip does, so a stroke is scaled, turned and sheared with it.
type RawPath struct {
	segs []raster.Segment
	open bool
}

// MoveTo starts a new subpath at p.
func (r *RawPath) MoveTo(p f32.Point) {
	r.segs = append(r.segs, raster.Segment{Op: 'M', Pts: [3]f32.Point{p}})
	r.open = true
}

// LineTo adds a line to p.
func (r *RawPath) LineTo(p f32.Point) { r.add('L', p) }

// QuadTo adds a quadratic Bézier curve through ctrl to p.
func (r *RawPath) QuadTo(ctrl, p f32.Point) { r.add('Q', ctrl, p) }

// CubeTo adds a cubic Bézier curve through ctrl0 and ctrl1 to p.
func (r *RawPath) CubeTo(ctrl0, ctrl1, p f32.Point) { r.add('C', ctrl0, ctrl1, p) }

// Close closes the current subpath with a line to its start.
func (r *RawPath) Close() {
	r.segs = append(r.segs, raster.Segment{Op: 'Z'})
	r.open = false
}

// Reset empties the path, keeping its memory.
func (r *RawPath) Reset() {
	r.segs = r.segs[:0]
	r.open = false
}

func (r *RawPath) add(op byte, pts ...f32.Point) {
	if !r.open {
		r.MoveTo(pts[len(pts)-1])
		if op == 'L' {
			return
		}
	}
	s := raster.Segment{Op: op}
	copy(s.Pts[:], pts)
	r.segs = append(r.segs, s)
}

// Fill is the area the path encloses, by the nonzero rule, as a clip.
func (r *RawPath) Fill(ops *op.Ops) clip.Op {
	return clip.Outline{Path: pathSpec(ops, r.segs)}.Op()
}

// Stroke is the path's outline stroked width pixels wide in style s, as
// a clip. Its dashes are in pixels.
func (r *RawPath) Stroke(ops *op.Ops, width float32, s StrokeStyle) clip.Op {
	return clip.Outline{Path: pathSpec(ops, strokeOutline(r.segs, width, s))}.Op()
}

// StrokeOutline is the outline of the path stroked width pixels wide in
// style s, as a path to fill by the nonzero rule: to hit-test a stroke,
// or to keep its clip in a cached op list.
func (r *RawPath) StrokeOutline(width float32, s StrokeStyle) *RawPath {
	return &RawPath{segs: strokeOutline(r.segs, width, s)}
}

// BlurImage blurs img, premultiplied as image.RGBA is, in place, with a
// Gaussian of standard deviation sigma pixels: what a blurred Layer
// does, for raw drawing that renders a layer to an image.
func BlurImage(img *image.RGBA, sigma float32) {
	if sigma > 0 {
		blur(img, sigma)
	}
}

// BlendImage draws src over dst, faded by opacity (0 to 1) and blended
// by mode, as a Layer is combined with what's under it. Both are
// premultiplied, the same size, and start at the same point.
func BlendImage(dst, src *image.RGBA, mode BlendMode, opacity float32) {
	if dst.Rect.Size() != src.Rect.Size() || dst.Stride != src.Stride {
		return
	}
	composite(dst, src, mode, min(max(opacity, 0), 1))
}
