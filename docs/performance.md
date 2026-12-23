# Rendering performance

Giode is immediate mode: the view function describes the whole UI every frame. That keeps
the API simple, and Gio only produces a frame when something happens — input, a resize, a
`State` change, an animation. Within a frame, Giode avoids redoing work for the parts of the
UI that didn't change.

## Measure function calls

Run `giode dev`, open **Profiler** in the second window, and record the interaction
you want to investigate. Start with **Functions** to find expensive or frequently
called code. Use **Calls** to see individual durations and **Frames** to compare
build and render times. These are inclusive wall-clock measurements.
See [desktop development](cli/commands.md#desktop-development) for coverage and limits.

## Trace memory in an optimized app

From the project directory, run the app and use the screen or action you
suspect is keeping memory alive.

```sh
giode memory -app -sort growth -o latest.pprof -html memory.html
```

The terminal shows a new snapshot every five seconds. The first snapshot
is the baseline. Open `memory.html` in a browser, filter by a file, method
or variable, then expand a row to see its largest sampled allocation stack.
Refresh the file for the next snapshot. Both output files are optional and
replaced on each capture. The report works offline.

For example, open a gallery, close it and repeat a few times. If the live
size at `gallery.gox:48` grows after each close, inspect that line and the
callers shown in the stack. A high **Allocated** count with flat **Live**
usually indicates short-lived allocations. Compare runs with the same
workload, build and sample rate before drawing conclusions.

| Reading | Meaning |
| --- | --- |
| Process RAM | Resident memory or Windows working set when available. Includes shared pages and native allocations. |
| Go memory | Runtime-managed memory excluding pages released to the OS. Includes stacks, runtime metadata and unused heap capacity. |
| Go heap | Bytes in Go heap objects at capture time, including objects still awaiting collection. |
| Live and Objects | Estimated bytes and object count still live at each allocation site in the Go heap profile. |
| Growth | Change in sampled live bytes since the first snapshot or a saved baseline. Freed sites can have negative growth. |
| Allocated | Estimated cumulative bytes allocated since startup, including freed objects. |

The totals overlap. Do not add them. If process RAM grows while the Go heap
stays flat, investigate native libraries, mapped files and graphics resources.
Go heap stacks cannot identify native or GPU allocations.

### Which variable is it?

Each sample is charged once to the nearest function in your module, including
inlined calls. When the stack contains no project code, the report uses the
allocator. Omit `-app` to include those sites. Totals always cover the process.

For a statement such as `g.images = bytes.Repeat(pixel, count)`, the report
can show `Gallery.Load → g.images` with the Go or GOX file and line. The
assignment is a source hint. The heap profile records where the allocation
happened. It cannot identify every reference keeping that allocation alive.
Several assignments on one line can make the target ambiguous.

For a specific buffer or cache, import
`github.com/xmhrnx/giode/v2/devtools/memory` and update a stable name
whenever its size changes. This works in ordinary functions and GOX handlers.

```gox
var pixels []byte
load := <button onClick={func() {
    pixels = make([]byte, 8<<20)
    memory.TrackSlice("preview.pixels", pixels)
}}>Load preview</button>
clear := <button onClick={func() {
    pixels = nil
    memory.TrackBytes("preview.pixels", 0)
}}>Clear preview</button>
```

**Named sizes** shows the last reported byte count, change and update site.
`TrackSlice` multiplies capacity by element size. It excludes referenced
objects and allocation padding. Shared backing arrays may overlap. Use
`memory.TrackBytes("gallery.cache", cacheBytes)` for an existing byte count.
Zero removes the entry. No buffer or object reference is retained.

Use at most 1,024 distinct active names of up to 256 bytes each. Names are
included in exports. Keep private data out of labels. Ordinary builds disable
these calls. Guard expensive size calculations with `if memory.Enabled`
because Go still evaluates function arguments.

### Compare saved profiles

```sh
giode memory -base before.pprof -sort growth -html comparison.html after.pprof
go tool pprof -top -inuse_space after.pprof
```

You can also open a standard Go heap profile saved by an existing release
with `devtools/profile.WriteHeap(w)`. Run the command against the matching
source checkout. Standard profiles lack Giode's extra process metrics and
named measurements. Profile files and reports can contain source paths,
function names and labels. Keep them private.

## Stateful components cache themselves

Components you keep and lay out every frame - `Button`, `Checkbox`, `Switch`, `Slider`, and a
`Box` with `OnHover` or `OnClick` - cache their own output: a frame where nothing about them
changed replays what they drew last time instead of laying them out again. They lay out again
when something they draw changes:

- their own fields, including through setters (`Label`, `SetChecked`, `SetValue`, ...);
- their hover, press or drag state, and animations in progress;
- States they read, the constraints they're given, the theme, display density, touch input,
  the locale or the active breakpoint.

Build a [form](forms.md) once and keep the returned element. Giode reuses its rows
until a label or validation message changes. Editors still process input, update their
carets and resolve theme colors each frame.

A `Box` caches only when everything inside it is safe to cache: text, rich text, glyphs,
dividers, other boxes and the components above. A `Raw` drawing function, a `Canvas` or
any element built by a function you pass may read any variable, so a box holding one lays
its content out every frame as before. Inside a `SelectionArea` these boxes and components
don't cache themselves and are laid out every frame; `Memo` regions and `LazyList` rows
there still replay their recorded output, and are rebuilt when the selection changes (see
[SelectionArea](elements.md#selectionarea)).

Elements made fresh in the view function each frame aren't cached by themselves; wrap a
large, mostly static region of them in `Memo` (below) to skip building them too.

### A component of your own

A component built from elements can cache itself the same way, with a `MemoCache` and a
`Watch` over the fields it draws from, gathered in a comparable struct:

```go
type Rating struct {
	stars, of int
	st        giode.Styles
	cache     *giode.MemoCache
	build     func() giode.Element
	watched   giode.Watch[ratingDrawn]
}

type ratingDrawn struct {
	stars, of int
	st        giode.Styles
}

func (r *Rating) Layout(gtx giode.Context) giode.Dimensions {
	if r.cache == nil {
		r.cache = giode.NewMemoCache()
		r.build = func() giode.Element { return r.view() } // made once, not every frame
		r.watched.Snap = func() ratingDrawn { return ratingDrawn{r.stars, r.of, r.st} }
	}
	return r.cache.LayoutOwn(gtx, r.build, &r.watched)
}
```

`LayoutOwn` replays the last drawing until the snapshot differs from the one it was drawn
from, or anything a `Memo` watches changes. Comparing the snapshot allocates nothing, so a
screen of such components costs little more than replaying their drawings.

## Memo: only rebuild what changed

Wrap a part of the UI in `Memo` and it's rebuilt only when something it depends on changed;
every other frame replays the drawing recorded last time, at almost no cost regardless of
its size:

```go
giode.Memo("sidebar", func() giode.Element {
	return sidebar(user.Name)
}, user.Name) // deps: plain values the subtree reads
```

A memo rebuilds when:

- one of its **deps** changed (compared with `==`, or `reflect.DeepEqual` for slices, maps
  and other uncomparable values);
- a **State** read inside it changed — tracked automatically, no deps needed;
- its **constraints** (available size) or the display density changed;
- the **theme** changed (`SetTheme`, `SetMode`, `SetPalette`);
- a widget inside is **live**: animating (a spinner, a hover transition), focused (a text
  field), being dragged;
- a widget inside **changed its look in response to input**: the pointer entered a button,
  a press started, a checkbox toggled;
- `InvalidateCaches()` was called.

Input alone doesn't rebuild a memo. Every interactive component registers an *input pass*
while it's laid out; on a frame the memo replays, it runs the passes of the widgets inside,
which handle their events, and rebuilds only if one reports a visible change. Moving the
mouse over a cached list, or scrolling past it, replays it; entering a button rebuilds it
once, for the hover color.

The key identifies the cache across frames and must be unique among the memos laid out in
a frame. A memo not laid out in a frame is released. Inside a stateful component, keep a
`*MemoCache` (from `NewMemoCache`) instead of using a key.

Memos nest: a list memo can contain one memo per row, so changing one row rebuilds only
that row.

### Rules for widgets inside a memo

Built-in components handle this themselves. A custom component that handles input inside a
memo registers an input pass (see [extending.md](extending.md#input-inside-a-memo)), or
calls `kit.OpaqueInput()`, which makes enclosing memos lay it out live while the pointer is
over them. A custom component that changes without input — an animation, a timer — must
say so:

```go
kit.RequestFrame(gtx)       // animate: next frame ASAP, and keep enclosing memos live
kit.RequestFrameAt(gtx, t)  // timed change
kit.MarkLive()              // changed for another reason
```

Use `kit.RequestFrame` instead of `gtx.Execute(op.InvalidateCmd{})`, which enclosing memos
can't see. Values read from plain variables must be passed as deps. Driving a component
programmatically from outside a frame (`Button.Click()`) inside a cached subtree needs
`InvalidateCaches()`; `App.RunOnUI` does that for you.

## Measuring frame times

To find what makes scrolling or a streaming reply stutter, measure on the device:

```go
app := giode.New(giode.Config{ShowFrameTimes: true})
```

draws a counter in the top right corner with the average build time, render time and
frame rate over the last frames. The same numbers, with 95th percentiles and maximums,
come from `app.FrameStats()` and the MCP server's `frame_stats` tool; `app.ResetFrameStats()`
(or `frame_stats` with `reset`) starts a fresh measurement, so you can time one
interaction on its own.

- **Build** is the view function and layout, on the UI goroutine. When it's high, memo
  the parts that didn't change (above).
- **Render** is handing the frame to the GPU and presenting it. Presenting waits when the
  GPU is behind, so a GPU-bound UI shows up here: many large rounded or clipped shapes,
  big blurred shadows, large images. It can also include waiting for the display's refresh,
  so on a vsynced display it can approach the refresh interval while the app is otherwise
  idle; compare it against `1000 / fps`.
- **Frame rate** counts only frames that follow each other closely, so an idle app
  doesn't drag it down.

Recording the semantic tree for the MCP server adds to the build time, so measure without
the MCP server for the final numbers.

## Capping the frame rate

`Config.MaxFPS` draws at most that many frames a second; by default (0) the app draws at the
display's refresh rate. A cap saves CPU, GPU and battery while something animates, scrolls
or plays, at the cost of smoothness; an idle app draws no frames either way. `SetMaxFPS`
changes it while the app runs, for a battery saver setting, say:

```go
app := giode.New(giode.Config{MaxFPS: 30})
app.SetMaxFPS(0) // back to the refresh rate
```

A frame that comes sooner than 1/MaxFPS after the last waits out the difference before
it's laid out, and is then shown at the next refresh: on a 60 Hz display 30 gives 30 fps,
but 50 gives 30 too.

## Large galleries

[LazyGrid](components/lazygrid.md) calculates the column count from the available
width and builds only the visible cells by default. A resize can change which
items share a row, so cache each thumbnail by its stable ID.

## Long lists: LazyList

[LazyList](components/lazylist.md) builds and lays out only the rows near the viewport,
whatever their heights. Give it `Version` and each visible row is a memo: scrolling replays
rows instead of rebuilding them, and offscreen rows keep their measured heights until their
version changes. Rows are identified by key, so the list keeps its place when rows above
are added or resize, and `AnchorBottom` keeps a chat pinned to its newest message.

A row out of view for a second drops its recorded drawing (and the line images it holds),
keeping only its measured height, so memory follows what's on screen rather than what was
scrolled past. The scrollbar's estimate of the content height, which asks every row for its
key and version, is worked out again only when a row's height, the row count or the scroll
position changes (or every half second, for edits offscreen), so an idle list of thousands
of rows costs about as much as one of ten.

## Text

Text is drawn from images, not paths. Each line is rasterized once on the CPU (glyphs at
four subpixel positions, composed into one image per line and color) and drawn as a
textured quad afterwards, so a screen of text costs the GPU about as much as a few images.
Lines are cached by content, so the same line anywhere reuses its image. Glyphs the
rasterizer can't handle (color emoji, bitmap fonts) fall back to Gio's vector path.

Layouts are cached too: the same text, style and width isn't shaped again. Long text is
laid out a paragraph at a time, so a streaming reply that appends to its last paragraph
reshapes only that paragraph, and only the lines inside the clip are drawn. (Paragraphs are
split for start-aligned, left-to-right text; other text is laid out whole, still cached.)

Rich text (`RichText`, and so `Markdown`) shapes each run of text once however many lines it
wraps to. A long run that grows - a reply streaming in - keeps the lines it wrapped to before
and shapes only the text from its last lines on, so a frame of a streaming reply costs about
the same at its 5,000th character as at its 50th. (Text with right-to-left letters is
shaped whole, still once.) A line that wraps or ends with a newline ends at its last
visible glyph: the spaces before the break don't count toward its width, so centered lines
are centered on their text.

Giode checks the text caches every 60 frames. It drops layouts after more than
60 unused frames. A line image drawn in just one frame expires after more than 120
unused frames. A line reused across frames gets 300. The line image cache also has
a 32 MiB budget. Returning to older text redraws it from cached glyphs.

Gio's text shaper keeps its own cache of the last thousand paragraphs it laid out, however
long they are: in a long chat, a hundred megabytes and more, kept after the chat is closed.
Giode keeps its own layouts, so it replaces the shaper with a fresh one, over the same
fonts, once a quarter of a megabyte of text has been shaped with it - which caps Gio's copy
at about 25 MB. A new shaper takes well under a millisecond.

Once a window has drawn nothing for ten seconds, Giode drops text images and layouts
unused by the last frame. It refreshes the shaper if it has processed enough text
and clears offscreen `LazyList` drawings. One more frame lets Gio release unused
GPU resources. Custom hosts calling `giode.Frame` get the text cleanup only.

`RegisterFont` registers each file under its own family name and maps the name you give to
it, so text in those fonts is drawn from the registered faces as bitmaps. A face renamed
in Gio itself would be found again as a copy, drawn as shapes.

Icons (SVG, path data, IconVG and the built-in glyphs) are rasterized the same way, once
per size and color.

## Shadows

A blurred shadow is computed once per size, radius, blur and color: a Gaussian-blurred
rounded rectangle, drawn as nine slices of one small image. The edges and the middle
stretch, so a large card's shadow costs no more than a small one's, and the GPU never
blurs anything.

## Android refresh rate

Gio as released renders Android apps at most at 60fps on 120Hz displays: it asks for the
next frame only after presenting the current one, which misses the next vsync. Apps built
with the [giode CLI](https://github.com/xmhrnx/giode/tree/main/cli) (`giode build android`)
are built against a copy of Gio with that fixed and run at the display's full rate. The
CLI's README describes how, and how to turn it off.

## Built-in savings

Without any memo, Giode still avoids repeated work every frame:

- colors are parsed once and cached;
- SVG documents and path data are parsed once; IconVG is decoded once;
- images keep their GPU upload instead of being uploaded every frame;
- boxes without absolutely positioned or z-indexed children don't allocate to sort them;
- rounded backgrounds, borders and shadows are drawn as plain rectangles with small
  paths only at the corners, so their GPU cost doesn't grow with the box's size, and a
  hidden-overflow box clips with a plain rectangle when its content stays clear of the
  rounded corners;
- `State.SetIfChanged` skips redraws when a value didn't actually change;
- an element carries hover styles only when `OnHover` was called, so the many that don't
  are half the size;
- a stateful component checks whether its own fields changed by comparing them with what it
  last drew, without allocating; components of your own can do the same (see
  [A component of your own](#a-component-of-your-own)).

## Benchmarks

`internal/perf` measures CPU work per frame with a real input router. It covers
200 rows of controls, a text page, a 1,000-message chat, a table and a 12-field form
at rest, showing validation errors and while editing. The headless benchmarks
exclude GPU presentation and window system overhead.

```sh
go test ./internal/perf -run '^$' -bench . -benchmem -benchtime=200ms -count=6
go test ./ui/components/input -run '^$' -bench HistoryTyping -benchmem
go test ./internal/perf -run TestRetainedMemory -v -count=1
```

Use `benchstat` to compare several runs on the same machine. The following medians
come from six runs on Linux/amd64 with Go 1.26.6 and an AMD EPYC 9V74. The baseline
used the same benchmark code before the font, label and form optimizations.

| Workload | Time per frame before → after | Allocated per frame before → after |
| --- | --- | --- |
| 12-field form at rest | 285 → 223 µs | 155 → 41 KiB |
| 12-field form during edits | 435 → 354 µs | 257 → 81 KiB |
| Text page | 362 → 266 µs | 238 → 150 KiB |
| 40-row table | 882 → 517 µs | 524 → 137 KiB |

`B/op` counts bytes allocated during one frame. To measure how much stays in memory,
the retention tests force garbage collection twice before reading the Go heap. In
the same test sequence, 2,000 incoming chat messages left 22.6 MB on the heap, down
from 31.8 MB. The next 1,500 frames of long messages left 46.8 MB, down from 63.1 MB.
The idle test settled at about 20 MB in both runs. Process memory also includes the
Go runtime, native libraries and other memory outside the live Go heap.

## DOM and memory budgets

Keep expensive construction inside Memo. State reads in the builder are tracked
on the GPU and DOM backends. Supply other changing inputs as explicit deps.
The browser still walks retained elements to refresh handlers and controls.

```gox
<Memo key="summary" build={func() giode.Element {
    return <text>{summary.Get()}</text>
}} />
```

In giode dev, select Profiler, Record and Memory. Compare live bytes after GC
with current heap, object count and cumulative allocations. Samples cover up
to 240 renders at least 250 ms apart. For allocation sites, write a profile
with `profile.WriteHeap(w)` and inspect it with `go tool pprof`.
Import `github.com/xmhrnx/giode/v2/devtools/profile` in test or diagnostic code.
Use `profile.Budget{Frame: 16*time.Millisecond, BinaryBytes: 8<<20}` and call
`limit.Check(measured)` with the same struct populated from measurements.
Zero limits are disabled. Startup, HeapBytes and Allocations are also available.
Browser performance marks include `giode:instantiated` and `giode:first-frame`.
HTML text uses browser fonts. Raw drawing in HTML builds includes Go Regular
by default. Register any additional faces needed for custom drawing.

## Image cache

Import `github.com/xmhrnx/giode/v2/media/images` only where needed.
Share one cache per account. Set Dir to a private native cache folder to
enable disk reuse. Use a separate directory per account and clear it on logout.
Load in a worker and publish the result to a State.

```go
cache := images.New(images.Options{MemoryBytes: 32 << 20, Dir: cacheDir})
thumb, err := cache.Load(ctx, url, image.Pt(320, 240))
```

The cache deduplicates concurrent requests of the same size, limits parallel
decodes to two and rejects oversized downloads and source dimensions.
Thumbnail preserves aspect ratio. MemoryBytes bounds retained pixels, not
temporary decode buffers. Web builds can leave Dir empty for in-memory reuse.

## Conversation workload

From the checkout, run `giode dev -C examples/conversations` or
`giode run web -C examples/conversations`. The same GOX application builds
100,000 synthetic history entries on demand and stores sent messages and
attachments locally. Resize while following the last message, scroll back,
send a message and restart. Check the Memory and Frames panels during repeated
scrolls. Start the local audio test with headphones. It connects two WebRTC
peers on this device and requires microphone permission. No server is needed.

Run the opt-in regression checks on an idle machine from the repository root.

```sh
GIODE_PERF_BUDGET=1 go test -count=1 -v ./internal/perf ./cli/internal/webbuild -run '^(TestChatBudget|TestBuildOnlyCompiles)$'
```

The synthetic chat test allows 500 ms for initialization and the first layout,
16.7 ms per warm layout on average, 1,000 allocations per frame and 128 MiB of
live heap after GC. These measurements exclude display and GPU latency.
The web check caps a stripped, gzip-compressed minimal app module at 8 MiB.
Measure production apps separately with their real assets and workloads.
