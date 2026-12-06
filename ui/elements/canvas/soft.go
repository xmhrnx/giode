package canvas

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	giotext "gioui.org/text"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"

	"github.com/xmhrnx/giode/v2/internal/raster"
	"github.com/xmhrnx/giode/v2/internal/textrender"
	"github.com/xmhrnx/giode/v2/ui/elements/text"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

// drawSoftware rasterizes cmds on the CPU and draws them as an image,
// cached while they don't change.
func (p *Painter) drawSoftware(cmds []cmd) {
	img := raster.Image(softKey{hashCmds(cmds), p.size}, func() *image.RGBA {
		dst := image.NewRGBA(image.Rectangle{Max: p.size})
		p.renderSoft(dst, cmds)
		return dst
	})
	raster.Draw(p.gtx.Ops, img)
}

// renderSoft draws cmds into dst, premultiplied.
func (p *Painter) renderSoft(dst *image.RGBA, cmds []cmd) {
	b := dst.Bounds()
	scanner := rasterx.NewScannerGV(b.Dx(), b.Dy(), dst, b)
	scanner.SetWinding(true)
	pt := func(q f32.Point) fixed.Point26_6 {
		return fixed.Point26_6{X: fixed.Int26_6(q.X * 64), Y: fixed.Int26_6(q.Y * 64)}
	}
	fill := func(segs []raster.Segment, c color.NRGBA) {
		if c.A == 0 || len(segs) == 0 {
			return
		}
		f := rasterx.NewFiller(b.Dx(), b.Dy(), scanner)
		f.SetColor(c)
		raster.AddPath(f, segs, pt)
		f.Draw()
		scanner.Clear()
	}
	for _, c := range cmds {
		switch c.kind {
		case cmdFill:
			if c.brush != nil {
				if len(c.segs) == 0 {
					continue
				}
				at := c.brush.sampler()
				f := rasterx.NewFiller(b.Dx(), b.Dy(), scanner)
				f.SetColor(rasterx.ColorFunc(func(x, y int) color.Color { return at(x, y) }))
				raster.AddPath(f, c.segs, pt)
				f.Draw()
				scanner.Clear()
				continue
			}
			fill(c.segs, c.col)
		case cmdRect:
			fill(roundRect(c.rect, c.radius), c.col)
		case cmdStroke:
			if c.col.A == 0 {
				continue
			}
			d := rasterx.NewDasher(b.Dx(), b.Dy(), scanner)
			s := c.style
			if !c.styled {
				// As Gio strokes: butt caps, round joins.
				s = StrokeStyle{Cap: CapButt, Join: JoinRound}
			}
			setStroke(d, c.width, s)
			d.SetColor(c.col)
			raster.AddPath(d, c.segs, pt)
			d.Draw()
			scanner.Clear()
		case cmdText:
			segs, col := p.textOutline(c.text)
			fill(segs, col)
		case cmdLayer:
			layer := image.NewRGBA(b)
			p.renderSoft(layer, c.sub)
			if c.layer.Blur > 0 {
				blur(layer, c.layer.Blur)
			}
			composite(dst, layer, c.layer.Blend, c.layer.opacity())
		case cmdDraw:
			p.renderSoft(dst, transformCmds(c.rec.cmds, c.xf))
		}
	}
}

// textOutline returns a text's glyph outlines, placed as the text is
// drawn, and its color.
func (p *Painter) textOutline(t *textCmd) ([]raster.Segment, color.NRGBA) {
	laid, col := text.LaidOut(p.textContext(t.st), t.s, t.st)
	tr := textTransform(t)
	sh := fonts.Shaper()
	var out []raster.Segment
	laid.EachLine(func(glyphs []giotext.Glyph, dy int) {
		for _, g := range glyphs {
			segs, ok := textrender.GlyphOutline(sh, g.ID)
			if !ok {
				continue
			}
			origin := f32.Pt(float32(g.X)/64, float32(g.Y+int32(dy)))
			for _, s := range segs {
				seg := raster.Segment{Op: s.Op}
				for i := range s.Pts {
					seg.Pts[i] = tr.Transform(s.Pts[i].Add(origin))
				}
				out = append(out, seg)
			}
		}
	})
	return out, col
}

// roundRect is the path of r with corners rounded by radius.
func roundRect(r image.Rectangle, radius int) []raster.Segment {
	x0, y0, x1, y1 := float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X), float32(r.Max.Y)
	rad := min(float32(radius), (x1-x0)/2, (y1-y0)/2)
	seg := func(op byte, pts ...f32.Point) raster.Segment {
		s := raster.Segment{Op: op}
		copy(s.Pts[:], pts)
		return s
	}
	if rad <= 0 {
		return []raster.Segment{
			seg('M', f32.Pt(x0, y0)), seg('L', f32.Pt(x1, y0)), seg('L', f32.Pt(x1, y1)),
			seg('L', f32.Pt(x0, y1)), seg('Z'),
		}
	}
	k := rad * 0.5523 // cubic approximation of a quarter circle
	return []raster.Segment{
		seg('M', f32.Pt(x0+rad, y0)),
		seg('L', f32.Pt(x1-rad, y0)),
		seg('C', f32.Pt(x1-rad+k, y0), f32.Pt(x1, y0+rad-k), f32.Pt(x1, y0+rad)),
		seg('L', f32.Pt(x1, y1-rad)),
		seg('C', f32.Pt(x1, y1-rad+k), f32.Pt(x1-rad+k, y1), f32.Pt(x1-rad, y1)),
		seg('L', f32.Pt(x0+rad, y1)),
		seg('C', f32.Pt(x0+rad-k, y1), f32.Pt(x0, y1-rad+k), f32.Pt(x0, y1-rad)),
		seg('L', f32.Pt(x0, y0+rad)),
		seg('C', f32.Pt(x0, y0+rad-k), f32.Pt(x0+rad-k, y0), f32.Pt(x0+rad, y0)),
		seg('Z'),
	}
}

// blur blurs img (premultiplied) with a Gaussian of standard deviation
// sigma pixels, approximated by three box blurs each way.
func blur(img *image.RGBA, sigma float32) {
	for _, box := range boxesForGauss(float64(sigma), 3) {
		r := (box - 1) / 2
		if r <= 0 {
			continue
		}
		boxBlur(img, r, true)
		boxBlur(img, r, false)
	}
}

// boxesForGauss returns n box widths whose successive blurs approximate
// a Gaussian of standard deviation sigma.
func boxesForGauss(sigma float64, n int) []int {
	wIdeal := math.Sqrt(12*sigma*sigma/float64(n) + 1)
	wl := int(math.Floor(wIdeal))
	if wl%2 == 0 {
		wl--
	}
	wu := wl + 2
	mIdeal := (12*sigma*sigma - float64(n*wl*wl) - float64(4*n*wl) - float64(3*n)) / float64(-4*wl-4)
	m := int(math.Round(mIdeal))
	sizes := make([]int, n)
	for i := range sizes {
		if i < m {
			sizes[i] = wl
		} else {
			sizes[i] = wu
		}
	}
	return sizes
}

// boxBlur averages each pixel with r pixels on either side, along rows
// or columns; pixels past the edges count as transparent.
func boxBlur(img *image.RGBA, r int, horizontal bool) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	n, lines := w, h
	if !horizontal {
		n, lines = h, w
	}
	idx := func(line, i int) int {
		if horizontal {
			return line*img.Stride + i*4
		}
		return i*img.Stride + line*4
	}
	buf := make([]uint8, n*4)
	div := uint32(2*r + 1)
	for line := 0; line < lines; line++ {
		var sum [4]uint32
		get := func(i int) (p [4]uint32) {
			if i < 0 || i >= n {
				return
			}
			o := idx(line, i)
			return [4]uint32{uint32(img.Pix[o]), uint32(img.Pix[o+1]), uint32(img.Pix[o+2]), uint32(img.Pix[o+3])}
		}
		for i := -r; i <= r; i++ {
			v := get(i)
			for c := range 4 {
				sum[c] += v[c]
			}
		}
		for i := 0; i < n; i++ {
			for c := range 4 {
				buf[i*4+c] = uint8(sum[c] / div)
			}
			out, in := get(i-r), get(i+r+1)
			for c := range 4 {
				sum[c] += in[c] - out[c]
			}
		}
		for i := 0; i < n; i++ {
			o := idx(line, i)
			copy(img.Pix[o:o+4], buf[i*4:i*4+4])
		}
	}
}
