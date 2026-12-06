package canvas

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"

	"gioui.org/f32"

	"github.com/xmhrnx/giode/v2/internal/raster"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// A Painter records what it's asked to draw, and draws it when the
// canvas is done (or when Context is called): on the GPU as paths, or,
// when a Layer blends with what's under it, rasterized on the CPU, where
// blending can read the pixels underneath.

type cmdKind uint8

const (
	cmdFill cmdKind = iota
	cmdStroke
	cmdRect
	cmdText
	cmdLayer
	cmdDraw
)

// cmd is a recorded drawing command, in pixels.
type cmd struct {
	kind cmdKind
	segs []raster.Segment
	col  color.NRGBA
	// width is a stroke's width; styled when it has a StrokeStyle (its
	// dashes in pixels), else it's drawn as Gio draws strokes.
	width  float32
	styled bool
	style  StrokeStyle
	rect   image.Rectangle
	radius int
	text   *textCmd
	layer  LayerStyle // Blur in pixels
	sub    []cmd
	// brush paints a fill instead of col: a gradient or an image.
	brush *brush
	// rec and xf are a Draw call's.
	rec *Recording
	xf  f32.Affine2D
}

// textCmd is a Text call.
type textCmd struct {
	at     f32.Point // pixels
	s      string
	anchor TextAnchor
	deg    float32
	st     styles.Styles
	size   image.Point // as measured
	// xf places the text, anchored at at, when it's transformed other
	// than moved.
	xf f32.Affine2D
}

// record adds c, in pixels before the transform, to what's being
// recorded: the canvas, the innermost Layer or a Recording.
func (p *Painter) record(c cmd) {
	*p.out = append(*p.out, applyXf(c, p.xf))
}

// Layer draws what draw paints as one layer: faded by Opacity, blurred
// by Blur and combined with what's under it by Blend, as a whole, the
// way a design tool's group or a PDF transparency group is. Layers
// nest.
//
//	p.Layer(giode.LayerStyle{Blend: giode.BlendMultiply}, func(p *giode.Painter) {
//		p.Circle(40, 40, 30, "#ff0000")
//		p.Circle(70, 40, 30, "#0000ff")
//	})
//
// Opacity and Blur are drawn on the GPU (a blurred layer is rasterized
// on the CPU and drawn as an image). Blend modes other than normal read
// the pixels under the layer, which the GPU renderer doesn't offer, so a
// canvas that uses one is rasterized on the CPU as a whole and drawn as
// an image, cached while what it draws doesn't change.
func (p *Painter) Layer(st LayerStyle, draw func(p *Painter)) {
	st.Blur *= p.scale * xfScale(p.xf)
	var sub []cmd
	outer := p.out
	p.out = &sub
	draw(p)
	p.out = outer
	// Its contents are transformed already.
	*p.out = append(*p.out, cmd{kind: cmdLayer, layer: st, sub: sub})
}

// flush draws what was recorded so far.
func (p *Painter) flush() {
	cmds := p.root
	p.root = nil
	p.out = &p.root
	if len(cmds) == 0 {
		return
	}
	if blends(cmds) {
		p.drawSoftware(cmds)
		return
	}
	p.drawGPU(cmds)
}

// blends reports whether a layer in cmds blends other than normally.
func blends(cmds []cmd) bool {
	for _, c := range cmds {
		if c.kind == cmdLayer && (c.layer.Blend != BlendNormal || blends(c.sub)) {
			return true
		}
		if c.kind == cmdDraw && c.rec.blends {
			return true
		}
	}
	return false
}

// hashCmds identifies what cmds draw, for caching their images.
func hashCmds(cmds []cmd) uint64 {
	h := fnv.New64a()
	var b [4]byte
	f := func(v float32) {
		u := math.Float32bits(v)
		b[0], b[1], b[2], b[3] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
		h.Write(b[:])
	}
	var walk func(cmds []cmd)
	walk = func(cmds []cmd) {
		for _, c := range cmds {
			h.Write([]byte{byte(c.kind), c.col.R, c.col.G, c.col.B, c.col.A})
			for _, s := range c.segs {
				h.Write([]byte{s.Op})
				for _, pt := range s.Pts {
					f(pt.X)
					f(pt.Y)
				}
			}
			f(c.width)
			if c.styled {
				fmt.Fprint(h, c.style)
			}
			fmt.Fprint(h, c.rect, c.radius)
			if t := c.text; t != nil {
				fmt.Fprint(h, t.at, t.s, t.anchor, t.deg, t.st)
			}
			if c.kind == cmdLayer {
				fmt.Fprint(h, c.layer)
				h.Write([]byte{'('})
				walk(c.sub)
				h.Write([]byte{')'})
			}
		}
	}
	walk(cmds)
	return h.Sum64()
}

// softKey caches a canvas's or a layer's image.
type softKey struct {
	hash uint64
	size image.Point
}
