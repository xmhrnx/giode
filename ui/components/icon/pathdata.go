package icon

import (
	"sync"

	"gioui.org/f32"
	"github.com/xmhrnx/giode/v2/internal/raster"
)

// segment is one command of a compiled path, in absolute coordinates.
// Arcs and the shorthand curves are resolved at compile time, leaving
// only the primitives clip.Path understands.
type segment struct {
	op  byte // 'M', 'L', 'Q', 'C' or 'Z'
	pts [3]f32.Point
}

// compiled is a parsed, ready-to-replay path.
type compiled []segment

// segments returns c for internal/raster.
func (c compiled) segments() []raster.Segment {
	out := make([]raster.Segment, len(c))
	for i, s := range c {
		out[i] = raster.Segment{Op: s.op, Pts: s.pts}
	}
	return out
}

// transform returns c with every point mapped through t.
func (c compiled) transform(t f32.Affine2D) compiled {
	if t == (f32.Affine2D{}) || t == f32.AffineId() {
		return c
	}
	out := make(compiled, len(c))
	for i, s := range c {
		for j := range s.pts {
			s.pts[j] = t.Transform(s.pts[j])
		}
		out[i] = s
	}
	return out
}

// pathCache memoizes compiled path data, so path strings passed to SVG
// every frame are parsed once. It is bounded; past the limit it is
// dropped and refilled.
var (
	pathCacheMu sync.Mutex
	pathCache   = map[string]compiled{}
)

const maxCachedPaths = 2048

// compileCached compiles d, reusing an earlier compilation.
func compileCached(d string) compiled {
	pathCacheMu.Lock()
	c, ok := pathCache[d]
	pathCacheMu.Unlock()
	if ok {
		return c
	}
	c = compilePath(d)
	pathCacheMu.Lock()
	if len(pathCache) >= maxCachedPaths {
		pathCache = map[string]compiled{}
	}
	pathCache[d] = c
	pathCacheMu.Unlock()
	return c
}
