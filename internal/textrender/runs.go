package textrender

import (
	"hash/maphash"
	"image"
	"image/color"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"golang.org/x/image/math/fixed"

	"github.com/xmhrnx/giode/v2/internal/linear"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

// frame counts frames, to tell which cached entries are in use.
var frame atomic.Uint64

// Tick advances the frame counter and drops cache entries no frame has
// used for a while. The app calls it once per frame, before laying it
// out, and FrameDone after.
func Tick() {
	startIdleSweep.Do(func() { go idleSweeper() })
	between.Lock()
	inFrame.Store(true)
	between.Unlock()
	f := frame.Add(1)
	// Text laid out this frame uses a fresh shaper once Gio's cache of
	// laid out paragraphs has grown; see fonts.Refresh.
	refreshShaper(shapeBudget)
	if f%60 == 0 {
		sweepLayouts(f)
	}
}

// refreshShaper replaces the shaper once limit bytes were shaped with
// it, and then forgets every layout made with the old one: their glyphs
// name faces by the old shaper's numbering - Gio numbers fallback and
// renamed faces as it first uses them - which the new shaper may not
// know yet, so it would draw them as nothing.
func refreshShaper(limit int) {
	if fonts.Refresh(limit) {
		clearLayouts()
	}
}

// FrameDone marks the end of a frame's layout: until the next Tick, the
// idle sweeper may clear the caches.
func FrameDone() {
	inFrame.Store(false)
}

// shapeBudget is how much text, in bytes, is shaped with one shaper
// before it's replaced: Gio keeps about a hundred times that in laid
// out glyphs, some 25 MB. An idle window replaces it past
// idleShapeBudget: replacing it clears the layouts of the text on
// screen too, which the next frame shapes again.
const (
	shapeBudget     = 256 << 10
	idleShapeBudget = 32 << 10
)

var (
	startIdleSweep sync.Once
	// inFrame is set from Tick to FrameDone; between is held while the
	// idle sweeper clears the caches, so a frame waits for it.
	inFrame atomic.Bool
	between sync.Mutex
)

// idleSweep is how long a window draws no frame before the caches let
// go of what the last frame didn't draw (a variable for tests).
var idleSweep atomic.Int64

func init() { idleSweep.Store(int64(10 * time.Second)) }

// idleSweeper clears the caches of a window that has stopped drawing:
// the caches are otherwise swept only as frames are drawn, so an idle
// window kept everything it had shown - a closed chat, a long-gone
// page - until the next input. Once no frame has been drawn for
// idleSweep, it drops what the last frame didn't use, and lets Gio's
// shaper cache go if much text went through it.
func idleSweeper() {
	var last, swept uint64
	since := time.Now()
	for {
		idle := time.Duration(idleSweep.Load())
		time.Sleep(min(idle/4, 500*time.Millisecond))
		f := frame.Load()
		if f != last {
			last, since = f, time.Now()
			continue
		}
		if swept == f || time.Since(since) < idle {
			continue
		}
		if run := uiRunner.Load(); run != nil {
			// On the UI goroutine, before one more frame: the lists and
			// other components sweep their own state there, and the
			// frame lets Gio's GPU caches drop what nothing draws now.
			// That frame is this sweep's own, not a reason for another.
			(*run)(func() { sweepIdle(f) })
			swept = f + 1
			continue
		}
		between.Lock()
		if !inFrame.Load() {
			sweepIdle(f)
			swept = f
		}
		between.Unlock()
	}
}

// sweepIdle sweeps an idle window's caches, f its last frame: the text
// caches, the shaper, and what components registered with OnNextIdle.
func sweepIdle(f uint64) {
	sweepUnused(f)
	refreshShaper(idleShapeBudget)
	idleFns.Lock()
	fns := idleFns.m
	idleFns.m = nil
	idleFns.Unlock()
	for _, fn := range fns {
		fn()
	}
}

var (
	// uiRunner runs a function on the UI goroutine; see SetUIRunner.
	uiRunner atomic.Pointer[func(func())]
	idleFns  struct {
		sync.Mutex
		m map[any]func()
	}
)

// SetUIRunner gives the idle sweep a way to run on the UI goroutine
// before a frame (App.Post), so components can sweep their own state
// (OnNextIdle). Without one - a custom host - the idle sweep clears only
// the text caches, from its own goroutine, between frames.
func SetUIRunner(run func(func())) {
	if run == nil {
		uiRunner.Store(nil)
		return
	}
	uiRunner.Store(&run)
}

// SetIdleSweep sets how long a window draws nothing before the idle
// sweep, for tests; it returns the previous delay.
func SetIdleSweep(d time.Duration) time.Duration {
	return time.Duration(idleSweep.Swap(int64(d)))
}

// OnNextIdle has fn run, on the UI goroutine, at the next idle sweep - a
// component's way to let go of state it keeps only for frames it draws
// (a list's off-screen rows). Call it every frame the component is
// laid out, with the same key: the sweep forgets it after running it,
// so a component no longer laid out isn't kept.
func OnNextIdle(key any, fn func()) {
	idleFns.Lock()
	if idleFns.m == nil {
		idleFns.m = make(map[any]func())
	}
	idleFns.m[key] = fn
	idleFns.Unlock()
}

// runKey identifies a line image: its glyphs, their positions relative
// to the run's origin, and the color.
type runKey struct {
	hash uint64
	n    int
	col  color.NRGBA
	bg   color.NRGBA
}

// runImage is a line of glyphs drawn into an image, placed off from the
// run's origin. vector marks a run that has to be drawn as paths; rest
// are the glyphs the image lacks (color emoji and other glyphs of
// fonts the rasterizer doesn't know), drawn by Gio over it.
type runImage struct {
	op     paint.ImageOp
	off    image.Point
	empty  bool
	vector bool
	reused bool
	rest   []int
	bytes  int
	used   uint64
}

var runCache struct {
	sync.Mutex
	m     map[runKey]*runImage
	bytes int
}

// maxRunBytes bounds the memory of cached line images; least recently
// used lines go first.
const maxRunBytes = 32 << 20

var seed = maphash.MakeSeed()

// DrawRun draws a line of glyphs in col. The glyphs are positioned as
// Gio's shaper placed them, in the coordinates of the current
// transform.
func DrawRun(ops *op.Ops, sh *text.Shaper, glyphs []text.Glyph, col color.NRGBA) {
	if len(glyphs) == 0 || col.A == 0 {
		return
	}
	drawRunKeyed(ops, sh, glyphs, col, runHash(glyphs))
}

// drawRunKeyed is DrawRun with the glyphs' runHash.
func drawRunKeyed(ops *op.Ops, sh *text.Shaper, glyphs []text.Glyph, col color.NRGBA, hash uint64) {
	if len(glyphs) == 0 || col.A == 0 {
		return
	}
	g0 := glyphs[0]
	ox := (g0.X - g0.Offset.X).Floor()
	oy := int(g0.Y)
	img := runImageFor(sh, glyphs, col, ox, oy, hash)
	if img.vector {
		drawVector(ops, sh, glyphs, col)
		return
	}
	if !img.empty {
		t := op.Offset(image.Pt(ox+img.off.X, oy+img.off.Y)).Push(ops)
		img.op.Add(ops)
		paint.PaintOp{}.Add(ops)
		t.Pop()
	}
	if len(img.rest) > 0 {
		// Only the glyphs the image lacks go the slow way: an emoji
		// doesn't turn its whole line into paths.
		rest := make([]text.Glyph, len(img.rest))
		for i, gi := range img.rest {
			rest[i] = glyphs[gi]
		}
		drawVector(ops, sh, rest, col)
	}
}

// drawVector draws the glyphs as Gio's widgets do.
func drawVector(ops *op.Ops, sh *text.Shaper, glyphs []text.Glyph, col color.NRGBA) {
	g0 := glyphs[0]
	t := op.Affine(f32.AffineId().Offset(f32.Pt(float32(g0.X)/64, float32(g0.Y)))).Push(ops)
	outline := clip.Outline{Path: sh.Shape(glyphs)}.Op().Push(ops)
	paint.ColorOp{Color: col}.Add(ops)
	paint.PaintOp{}.Add(ops)
	outline.Pop()
	if call := sh.Bitmaps(glyphs); call != (op.CallOp{}) {
		call.Add(ops)
	}
	t.Pop()
}

// runHash identifies a run's glyphs and their positions relative to its
// origin: the same line anywhere hashes the same.
func runHash(glyphs []text.Glyph) uint64 {
	if len(glyphs) == 0 {
		return 0
	}
	g0 := glyphs[0]
	base := fixed.I((g0.X - g0.Offset.X).Floor())
	oy := int(g0.Y)
	var h maphash.Hash
	h.SetSeed(seed)
	var buf [24]byte
	for _, g := range glyphs {
		putU64(buf[0:], uint64(g.ID))
		putU64(buf[8:], uint64(int64(g.X-g.Offset.X-base)))
		putU64(buf[16:], uint64(int64(int(g.Y)-oy)<<32|int64(uint32(g.Offset.Y))))
		h.Write(buf[:])
	}
	return h.Sum64()
}

func runImageFor(sh *text.Shaper, glyphs []text.Glyph, col color.NRGBA, ox, oy int, hash uint64) *runImage {
	bg := Background()
	key := runKey{hash: hash, n: len(glyphs), col: col, bg: bg}
	now := frame.Load()
	runCache.Lock()
	if img, ok := runCache.m[key]; ok {
		if img.used != now {
			img.reused = true
		}
		img.used = now
		runCache.Unlock()
		return img
	}
	runCache.Unlock()

	img := composeRun(sh, glyphs, col, bg, ox, oy)
	img.used = now

	runCache.Lock()
	defer runCache.Unlock()
	if runCache.m == nil {
		runCache.m = make(map[runKey]*runImage)
	}
	runCache.m[key] = img
	runCache.bytes += img.bytes
	if runCache.bytes > maxRunBytes {
		evictRuns()
	}
	return img
}

// A line drawn in only one frame is often an intermediate version
// of streaming text. Keep frequently drawn lines longer for scrolling.
const (
	transientRunFrames = 120
	runIdleFrames      = 300
)

func sweepRuns(now uint64) {
	runCache.Lock()
	defer runCache.Unlock()
	for k, v := range runCache.m {
		age := now - v.used
		if age > runIdleFrames || (!v.reused && age > transientRunFrames) {
			runCache.bytes -= v.bytes
			delete(runCache.m, k)
		}
	}
}

// evictRuns drops the least recently used line images until the cache
// is down to three quarters of its budget.
func evictRuns() {
	type entry struct {
		k    runKey
		used uint64
	}
	entries := make([]entry, 0, len(runCache.m))
	for k, v := range runCache.m {
		entries = append(entries, entry{k, v.used})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].used < entries[j].used })
	for _, e := range entries {
		if runCache.bytes <= maxRunBytes*3/4 {
			break
		}
		runCache.bytes -= runCache.m[e.k].bytes
		delete(runCache.m, e.k)
	}
}

// composeRun rasterizes a run's glyphs into one image.
func composeRun(sh *text.Shaper, glyphs []text.Glyph, col, bg color.NRGBA, ox, oy int) *runImage {
	if vectorOnly.Load() {
		return &runImage{vector: true}
	}
	fs := faces(sh)
	type placed struct {
		b  *glyphBitmap
		at image.Point
	}
	ps := make([]placed, 0, len(glyphs))
	var bounds image.Rectangle
	var rest []int
	for gi, g := range glyphs {
		ax := g.X - g.Offset.X
		ix := ax.Floor()
		sub := uint8((ax - fixed.I(ix) + 64/subpixels/2) / (64 / subpixels))
		if sub == subpixels {
			ix, sub = ix+1, 0
		}
		b, ok := rasterGlyph(fs, g.ID, sub)
		if !ok {
			rest = append(rest, gi)
			continue
		}
		if b.img == nil {
			continue
		}
		at := image.Pt(ix-ox+b.off.X, int(g.Y)-oy-g.Offset.Y.Round()+b.off.Y)
		ps = append(ps, placed{b, at})
		bounds = bounds.Union(image.Rectangle{Min: at, Max: at.Add(b.img.Rect.Size())})
	}
	if len(rest) == len(glyphs) {
		return &runImage{vector: true}
	}
	if bounds.Empty() {
		return &runImage{empty: true, rest: rest}
	}
	// Accumulate coverage directly in the output alpha channel. Overlap
	// saturates at 255, so no separate per-pixel scratch buffer is needed.
	w := bounds.Dx()
	out := image.NewRGBA(image.Rect(0, 0, w, bounds.Dy()))
	for _, p := range ps {
		src := p.b.img
		sw := src.Rect.Dx()
		for y := 0; y < src.Rect.Dy(); y++ {
			row := (p.at.Y-bounds.Min.Y+y)*w + p.at.X - bounds.Min.X
			for x, a := range src.Pix[y*src.Stride : y*src.Stride+sw] {
				if a != 0 {
					i := (row+x)*4 + 3
					out.Pix[i] = uint8(min(255, int(out.Pix[i])+int(a)))
				}
			}
		}
	}
	// The image is premultiplied as the GPU blends: in linear light,
	// then encoded in sRGB as Gio's textures are. A straight-alpha
	// image would be premultiplied in sRGB by Gio's upload, darkening
	// every partly covered pixel - a dark fringe that thinned light
	// text and smudged gray.
	ca := uint32(col.A)
	lut := coverageLUT(col, bg)
	for i := 0; i < len(out.Pix); i += 4 {
		px := out.Pix[i : i+4 : i+4]
		c := px[3]
		if c == 0 {
			continue
		}
		a := uint8((uint32(lut[c])*ca + 127) / 255)
		px[0], px[1], px[2], px[3] = linear.Premul(col.R, a), linear.Premul(col.G, a), linear.Premul(col.B, a), a
	}
	imgOp := paint.NewImageOp(out)
	imgOp.Filter = paint.FilterNearest
	return &runImage{op: imgOp, off: bounds.Min, bytes: len(out.Pix), rest: rest}
}

func putU64(b []byte, v uint64) {
	for i := range 8 {
		b[i] = byte(v >> (8 * i))
	}
}

// CacheStats reports the size of the text caches: line images (count
// and bytes) and laid out plain and rich texts.
func CacheStats() (runs, runBytes, plain, rich int) {
	runCache.Lock()
	runs, runBytes = len(runCache.m), runCache.bytes
	runCache.Unlock()
	layouts.Lock()
	plain = len(layouts.m)
	layouts.Unlock()
	richLayouts.Lock()
	rich = len(richLayouts.m)
	richLayouts.Unlock()
	return
}
