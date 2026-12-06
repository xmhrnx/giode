package canvas

import (
	"math"

	"gioui.org/f32"

	"github.com/xmhrnx/giode/v2/internal/raster"
)

// Affine is a 2D affine transform: moves, turns, scales, flips and
// shears, as Painter.Transform takes it. The zero value changes
// nothing. Build one with its methods, each applied after the ones
// before:
//
//	giode.Affine{}.Rotate(f32.Pt(50, 50), math.Pi/4).Offset(f32.Pt(10, 0))
type Affine = f32.Affine2D

// Transform draws what draw paints transformed by t, in dp: offsets in
// t are in dp, as everything the Painter draws is. Transforms nest:
// inside, t applies first, then the outer one. A design canvas's pan
// and zoom, a layer's rotation and a flip compose this way:
//
//	p.Transform(giode.Affine{}.Scale(f32.Point{}, f32.Pt(zoom, zoom)).Offset(pan), func(p *giode.Painter) {
//		p.Transform(giode.Affine{}.Rotate(f32.Pt(cx, cy), angle), func(p *giode.Painter) {
//			p.Rect(x, y, w, h, 4, "#4a90e2")
//		})
//	})
//
// Strokes, text, gradients, images and blurs are transformed with what
// they draw: a stroke scaled by 2 is twice as wide, and a squashed one
// is thinner one way than the other.
func (p *Painter) Transform(t Affine, draw func(p *Painter)) {
	outer := p.xf
	p.xf = outer.Mul(p.pxAffine(t))
	draw(p)
	p.xf = outer
}

// pxAffine is t, in dp, in pixels.
func (p *Painter) pxAffine(t f32.Affine2D) f32.Affine2D {
	sx, hx, ox, hy, sy, oy := t.Elems()
	return f32.NewAffine2D(sx, hx, ox*p.scale, hy, sy, oy*p.scale)
}

// moveOnly reports whether xf only moves things, so a rectangle stays a
// rectangle and a stroke keeps its width.
func moveOnly(xf f32.Affine2D) bool {
	sx, hx, _, hy, sy, _ := xf.Elems()
	return sx == 1 && hx == 0 && hy == 0 && sy == 1
}

// xfScale is how much xf scales lengths, on average: the square root of
// how much it scales areas.
func xfScale(xf f32.Affine2D) float32 {
	sx, hx, _, hy, sy, _ := xf.Elems()
	return float32(math.Sqrt(math.Abs(float64(sx*sy - hx*hy))))
}

// xformSegs returns segs mapped by xf.
func xformSegs(segs []raster.Segment, xf f32.Affine2D) []raster.Segment {
	out := make([]raster.Segment, len(segs))
	for i, s := range segs {
		out[i].Op = s.Op
		for j := range s.Pts {
			out[i].Pts[j] = xf.Transform(s.Pts[j])
		}
	}
	return out
}

// applyXf returns c, in pixels before xf, mapped by xf. A stroke or a
// rounded rectangle that xf does more than move turns into its outline,
// transformed and filled, so it turns, scales and shears as a shape.
func applyXf(c cmd, xf f32.Affine2D) cmd {
	if xf == (f32.Affine2D{}) {
		return c
	}
	move := moveOnly(xf)
	switch c.kind {
	case cmdFill:
		c.segs = xformSegs(c.segs, xf)
		if c.brush != nil {
			b := *c.brush
			b.xf = xf.Mul(b.xf)
			c.brush = &b
		}
	case cmdStroke:
		if move {
			c.segs = xformSegs(c.segs, xf)
			return c
		}
		s := c.style
		if !c.styled {
			s = StrokeStyle{Cap: CapButt, Join: JoinRound}
		}
		return cmd{kind: cmdFill, segs: xformSegs(strokeOutline(c.segs, c.width, s), xf), col: c.col}
	case cmdRect:
		if move {
			c.rect = c.rect.Add(xf.Transform(f32.Point{}).Round())
			return c
		}
		return cmd{kind: cmdFill, segs: xformSegs(roundRect(c.rect, c.radius), xf), col: c.col}
	case cmdText:
		t := *c.text
		if move && t.xf == (f32.Affine2D{}) {
			t.at = xf.Transform(t.at)
		} else {
			t.xf = xf.Mul(t.xf)
		}
		c.text = &t
	case cmdLayer:
		c.layer.Blur *= xfScale(xf)
		c.sub = transformCmds(c.sub, xf)
	case cmdDraw:
		c.xf = xf.Mul(c.xf)
	}
	return c
}

// transformCmds returns cmds mapped by xf.
func transformCmds(cmds []cmd, xf f32.Affine2D) []cmd {
	if xf == (f32.Affine2D{}) {
		return cmds
	}
	out := make([]cmd, len(cmds))
	for i, c := range cmds {
		out[i] = applyXf(c, xf)
	}
	return out
}
