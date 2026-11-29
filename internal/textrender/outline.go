package textrender

import (
	"gioui.org/f32"
	"gioui.org/text"
	gotext "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
)

// OutlineSegment is a glyph outline command: 'M', 'L', 'Q' or 'C' with
// its points, or 'Z'.
type OutlineSegment struct {
	Op  byte
	Pts [3]f32.Point
}

// GlyphOutline returns the outline of glyph id, shaped by sh, in pixels
// from the glyph's origin on the baseline, y down: for drawing text as
// paths (rotated, spaced out, or rasterized on the CPU). It returns
// false for a glyph it can't read: one of a fallback system font, or a
// bitmap or color glyph.
func GlyphOutline(sh *text.Shaper, id text.GlyphID) ([]OutlineSegment, bool) {
	fs := faces(sh)
	ppem, faceIdx, gid := splitGlyphID(id)
	if faceIdx >= len(fs) || fs[faceIdx] == nil {
		return nil, false
	}
	face := fs[faceIdx]
	var outline gotext.GlyphOutline
	switch d := face.GlyphData(gid).(type) {
	case gotext.GlyphOutline:
		outline = d
	case gotext.GlyphSVG:
		outline = d.Outline
	default:
		return nil, false
	}
	scale := float32(ppem) / 64 / float32(face.Upem())
	pt := func(p opentype.SegmentPoint) f32.Point { return f32.Pt(p.X*scale, -p.Y*scale) }
	out := make([]OutlineSegment, 0, len(outline.Segments)+4)
	open := false
	for _, s := range outline.Segments {
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			if open {
				out = append(out, OutlineSegment{Op: 'Z'})
			}
			out = append(out, OutlineSegment{Op: 'M', Pts: [3]f32.Point{pt(s.Args[0])}})
			open = true
		case opentype.SegmentOpLineTo:
			out = append(out, OutlineSegment{Op: 'L', Pts: [3]f32.Point{pt(s.Args[0])}})
		case opentype.SegmentOpQuadTo:
			out = append(out, OutlineSegment{Op: 'Q', Pts: [3]f32.Point{pt(s.Args[0]), pt(s.Args[1])}})
		case opentype.SegmentOpCubeTo:
			out = append(out, OutlineSegment{Op: 'C', Pts: [3]f32.Point{pt(s.Args[0]), pt(s.Args[1]), pt(s.Args[2])}})
		}
	}
	if open {
		out = append(out, OutlineSegment{Op: 'Z'})
	}
	return out, true
}
