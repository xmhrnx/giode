package canvas

import (
	"gioui.org/f32"
	"gioui.org/op"
)

// A Recording is drawing kept to draw again, as often as needed and
// transformed each time: a design canvas's layer, recorded when it
// changes and drawn every frame as the view pans and zooms. On the GPU
// it's drawn from ops built the first time it's drawn; on the CPU
// (when the canvas blends) its image is cached as the canvas's is.
//
// What it draws is fixed when it's recorded, theme colors included:
// record it again when what it shows changes. It belongs to the window
// it's drawn in.
type Recording struct {
	cmds  []cmd
	scale float32
	hash  uint64
	// blends is set when a layer in it blends; direct when it has a
	// blurred layer, which is rasterized where it's drawn.
	blends, direct bool

	built bool
	ops   op.Ops
	call  op.CallOp
}

// Record records what draw paints, untransformed, to draw with Draw:
//
//	if layer.rec == nil || layer.changed {
//		layer.rec = p.Record(func(p *giode.Painter) { layer.paint(p) })
//	}
//	p.Transform(view, func(p *giode.Painter) { p.Draw(layer.rec) })
//
// It draws nothing itself.
func (p *Painter) Record(draw func(p *Painter)) *Recording {
	var sub []cmd
	outer, xf := p.out, p.xf
	p.out, p.xf = &sub, f32.Affine2D{}
	draw(p)
	p.out, p.xf = outer, xf
	r := &Recording{cmds: sub, scale: p.scale, hash: hashCmds(sub), blends: blends(sub), direct: blurs(sub)}
	return r
}

// Draw draws r, transformed by the current transform.
func (p *Painter) Draw(r *Recording) {
	if r == nil || len(r.cmds) == 0 {
		return
	}
	var xf f32.Affine2D
	if r.scale != p.scale && r.scale > 0 {
		k := p.scale / r.scale
		xf = xf.Scale(f32.Point{}, f32.Pt(k, k))
	}
	p.record(cmd{kind: cmdDraw, rec: r, xf: xf})
}

// drawRecordingGPU draws a Draw call.
func (p *Painter) drawRecordingGPU(c cmd) {
	r := c.rec
	if r.direct {
		p.drawGPU(transformCmds(r.cmds, c.xf))
		return
	}
	if !r.built {
		q := *p
		q.gtx.Ops = &r.ops
		q.inRecording = true
		m := op.Record(&r.ops)
		q.drawGPU(r.cmds)
		r.call = m.Stop()
		r.built = true
	}
	defer op.Affine(c.xf).Push(p.gtx.Ops).Pop()
	r.call.Add(p.gtx.Ops)
}

// blurs reports whether a layer in cmds is blurred.
func blurs(cmds []cmd) bool {
	for _, c := range cmds {
		switch {
		case c.kind == cmdLayer && (c.layer.Blur > 0 || blurs(c.sub)):
			return true
		case c.kind == cmdDraw && c.rec.direct:
			return true
		}
	}
	return false
}
