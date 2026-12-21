# Elements

Elements are the stateless building blocks. They are cheap to create inside the view
function every frame.

## Box

The flex container. Children are laid along `FlexDirection` (row by default) with
`Align`, `Justify`, `Gap` and `Wrap`:

```go
giode.Box(giode.Styles{
	FlexDirection: "column",
	Align:         "center",
	Gap:           12,
	Padding:       giode.UniformInset(16),
}, child1, child2)
```

Box also paints the background stack (color, image, border, shadow) and acts as the
containing block for absolutely positioned children.

## Row and Stack

Shorthand containers with the flex direction preset:

```go
giode.Row(giode.Styles{Gap: 8}, a, b, c) // horizontal
giode.Stack(giode.Styles{Gap: 8}, a, b, c)                        // vertical
```

`Row` centers its children vertically by default. Set `Align: "start"` to align
their top edges. `Stack` lays children out vertically. Both leave the gap up to you.

## Grid

Lays children out on columns and rows, after CSS grid. It's a Box with `Display` set to
`"grid"`, so padding, background, borders and z-index work as on any Box.

```go
// Cards: as many columns of at least 220 dp as fit, the first card two columns wide.
giode.Grid(giode.Styles{GridColumns: "repeat(auto-fill, minmax(220, 1fr))", Gap: 12},
	giode.Box(giode.Styles{GridColumn: giode.GridSpan(2)}, revenue),
	pipeline, forecast, activity,
)

// A form: labels as wide as the widest, fields filling the rest.
giode.Grid(giode.Styles{GridColumns: "auto 1fr", Gap: 12, RowGap: 8, Align: "center"},
	giode.Text("Name"), nameInput,
	giode.Text("Email address"), emailInput,
)
```

- **Column sizes.** `GridColumns` sizes the columns as CSS's `grid-template-columns`
  does, in dp:
  - a number is fixed: `200`;
  - `1fr` takes a share of the space the others leave;
  - `auto` is as wide as the widest child in that column;
  - `minmax(160, 1fr)` is a share of at least 160 dp;
  - `repeat(3, 1fr)` repeats tracks;
  - `repeat(auto-fill, minmax(220, 1fr))` makes as many columns as fit.

  With no `GridColumns` there's one column.
- **Rows.** Rows are as tall as their tallest child; `GridRows` can fix some (`"40 auto"`),
  and `fr` rows share the leftover of a grid with a fixed height.
- **Placement.** Children fill the cells in reading order. A child's `GridColumn` and
  `GridRow` move it: `giode.GridSpan(2)` spans two tracks wherever there's room, and
  `giode.GridCell(3, 1)` puts it in the third track. Children with both set are placed
  first, and the rest flow around them.
- **Gaps.** `Gap` spaces the columns; `RowGap` spaces the rows, `Gap` when unset.
- **Alignment.** Children fill their cells. With `Align` set to `"start"`,
  `"center"` or `"end"` they keep their own height and sit at the top, middle or
  bottom of their row.
- **Right to left.** In right-to-left locales the first column is on the right.

## Hover

Every stateless element with something to paint supports `OnHover`: `Box` (and `Row`/
`Stack`), `Text`, `Divider`, `Image`, `Progress` and `Spinner`. Chain it to apply styles
while the pointer is over the element:

```go
card := giode.Box(base, children...).OnHover(giode.Styles{
	Background:   "#1e40af",
	BorderColor:  "#3b82f6",
	BorderWidth:  1,
	BoxShadow:    giode.BoxShadow{Y: 4, Blur: 12, Color: "#00000060"},
	Cursor:       "pointer",
})

label := giode.Text("Docs", giode.Styles{Color: "#94a3b8"}).OnHover(giode.Styles{
	Color:          "#f8fafc",
	TextDecoration: "underline",
	Cursor:         "pointer",
})
```

Hover styles merge on top of the base styles for both layout and painting, and can set
anything the element's own `Styles` support — colors, borders, shadows, padding,
cursor, and so on (see each element's own page for which properties it actually
paints). The hover state lives in the element, so **create it once and reuse it** like
a stateful component; rebuilding it inside the view function resets the hover each
frame. `Hovered()` reports the state observed on the last frame.

`Responsive` and `Raw` don't support `OnHover` - they're structural (they just delegate
to another element or to raw Gio), not something that paints its own styles to merge
into. The stateful components (`Button`, `Input.*`, `Tabs`, ...) already shade
themselves on hover internally instead of going through `OnHover`.

Component authors: `OnHover` is built on `kit.HoverTracker`, an embeddable building
block for adding the same capability to a custom stateless element - see
[Extending the library](extending.md).

## Wrap

By default a `Row` wraps children onto new lines when they overflow (`"wrap"`), while
a `Stack` keeps them on a single line (`"nowrap"`). Override with the `Wrap` property:

```go
giode.Row(giode.Styles{Wrap: "nowrap", Gap: 8}, chips...)
giode.Stack(giode.Styles{Wrap: "wrap", Gap: 8}, chips...)
```

Wrapped lines are stacked on the cross axis and separated by `Gap`.

## Text

```go
giode.Text("Hello", giode.Styles{Color: "#fff", FontSize: 18})
```

The styles argument is optional. Supports text alignment, weight, style, family,
line-height, max-lines, tab width and decoration.

### Selectable text

```go
giode.Text(reply, styles).Selectable(msg.ID)
```

`Selectable(key)` lets the user select and copy the text. With a mouse: drag to select,
double-click for a word, Ctrl+C (Cmd+C) to copy, or right-click to select it all and get a
Copy button. On a touch screen: long-press to select it all and get a Copy button; dragging
over the text still scrolls whatever it's in. `key` identifies the text across frames (a
message ID), since `Text` is rebuilt every frame and the selection has to live somewhere.

### SelectionArea

```go
giode.SelectionArea("chat", giode.Box(giode.Styles{FlexDirection: "column"},
	giode.Text(title, titleStyles),
	giode.Markdown(reply, opts),
	giode.Text(footer, footerStyles),
))
```

`SelectionArea(key, child)` makes all the `Text`, `RichText` and `Markdown` inside `child`
selectable as one, the way text on a web page is: a selection can start in one paragraph and
end in another, and copies as their text joined by newlines. With a mouse: drag to select,
double-click for a word, triple-click for a whole paragraph, Shift+click to extend,
Ctrl+C (Cmd+C) to copy, Ctrl+A (Cmd+A) for everything, Escape to clear, right-click for a
Copy button. On a touch screen: long-press selects a word and dragging the held finger
extends it; letting go shows a Copy button. A finger that moves before the long-press
scrolls as usual.

Each element draws its part of the selection in its own text color at 30% opacity. The text
of buttons, menus, tabs, inputs and other interactive components is left out (custom
components can do the same with `kit.Unselectable`), as are elements that are
`Selectable` themselves. Text inside a `Memo` or a `LazyList` row takes part too: the cached
output is replayed until the selection changes, then rebuilt once. The boxes and components
that cache their own output (see [performance.md](performance.md)) don't inside an area:
they're laid out every frame.

## RichText

One wrapping paragraph of differently styled runs:

```go
giode.RichText(giode.Styles{FontSize: 15, LineHeight: 22},
	giode.Span("Run "),
	giode.Span("go test", giode.Styles{FontFamily: "JetBrains Mono", Background: "theme.surface"}),
	giode.Span(" or read the "),
	giode.Link("docs", "https://gioui.org"),
).OnLink(openURL)
```

The paragraph's styles (`Color`, `FontSize`, `FontWeight`, `FontStyle`, `FontFamily`) are
the defaults each span inherits; `TextAlign`, `LineHeight` and `TabWidth` apply to the
paragraph. A span can also set `TextDecoration` (underline, line-through) and
`Background`, a rounded highlight behind it as for inline code. `Link` is underlined in
`theme.primary`; tapping it calls `OnLink`, or opens the URL in the browser when no
handler is set.

`Selectable(key)` works as for `Text`, except that the whole paragraph is selected and
copied at once. To select part of a paragraph, or across paragraphs, put it in a
`SelectionArea` instead.

`SpanElement(el, text)` sets an element in the paragraph's line, such as an inline formula:

```gox tab="GOX"
<richText fontSize="15">
	<span>The series </span>
	<spanElement text={"$"+src+"$"}><formula.Inline props={src} /></spanElement>
	<span> converges.</span>
</richText>
```
```go tab="Go"
giode.RichText(giode.Styles{FontSize: 15},
	giode.Span("The series "),
	giode.SpanElement(formula.Inline(src), "$"+src+"$"),
	giode.Span(" converges."),
)
```

The element sits on the text's baseline (from its `Dimensions.Baseline`) and wraps to the
next line as a word does. A line grows when the element reaches past the text and its line
spacing. `text` is what the element stands for when the paragraph is selected and copied,
and in its accessible label.

## Markdown

```go
giode.Markdown(reply, giode.MarkdownOptions{
	Styles:     giode.Styles{FontSize: 15, LineHeight: 22},
	CodeFont:   "JetBrains Mono",
	OnLink:     openURL,
	Selectable: msg.ID,
})
```

Renders CommonMark with the GitHub extensions: headings, paragraphs with bold, italic,
strikethrough, inline code and links, bulleted, numbered and task lists, block quotes,
fenced code blocks (with the language and a copy button), tables and rules. Parsing is
cached per source, so a document laid out every frame is parsed once, and a streaming
reply only when it changes. Raw HTML is dropped.

Images show their alt text unless `LoadImage` loads them. `giode.MarkdownFetchImage` reads
http and https URLs, base64 `data:` URIs and local files (PNG, JPEG, GIF, WebP); wrap it to
resolve relative paths or allow only some hosts:

```go
giode.Markdown(lesson, giode.MarkdownOptions{
	LoadImage: func(src string) (image.Image, error) {
		if !strings.Contains(src, "://") {
			src = filepath.Join(lessonDir, src)
		}
		return giode.MarkdownFetchImage(src)
	},
})
```

Each image is loaded once, off the UI goroutine, and kept for the next documents that show
it; its alt text shows while it loads and if it fails. Images in paragraphs, headings, table
cells and links show at their pixel size in dp, narrowed to the width there is, between the
text before and after them; images next to each other sit side by side and wrap. Loading the
images of a document the app doesn't control (a model's reply, someone's message) tells
their servers it was opened: allow only hosts you trust there.

With `Math: true`, formulas are set, as in GitHub's Markdown, once package `formula` is
imported (which adds its 0.8 MB math font):

```go
import _ "github.com/xmhrnx/giode/v2/ui/formula"

giode.Markdown(reply, giode.MarkdownOptions{Math: true})
```

- **Display formulas.** `$$…$$` and `\[…\]` starting a line, on one line or several, are
  display formulas (`formula.New`). They are centered, and scroll sideways when wider than
  the text.
- **Inline formulas.** `$…$` and `\(…\)` in a paragraph, heading or table cell are inline
  formulas (`formula.Inline`). They sit on the text's baseline and wrap with the words.
  `$$…$$` with text around it is set in display style within the line.
- **Dollar signs.** A `$` opens a formula only when no space follows it. It closes one only
  when no space comes before it and no digit after it. "$5 and $10" stays text, and `\$` is
  always a dollar sign. Code spans and blocks keep their dollars.
- **Copying.** A selection copies a formula as its source, with its dollars.
- **Errors.** A formula that doesn't read (see `formula.Check`) shows its source as code.
  So does every formula when package `formula` isn't imported, and a `$$` block still
  waiting for its closing `$$` (while a reply streams in).

`Selectable` puts the document in its own `SelectionArea`, keyed by its value: a drag
selects across paragraphs, headings, lists, tables and code, and copies their text joined
by newlines. A document already inside a `SelectionArea` is part of that area's selection,
with or without `Selectable`.

## Divider

A thin horizontal line. Color defaults to `theme.border`, height to 1dp:

```go
giode.Divider(giode.Styles{Color: "#334155"})
```

## Table

Rows of cells with column widths aligned across all of them - see
[table.md](components/table.md):

```go
giode.Table(giode.Styles{},
	giode.TableHeader(giode.Styles{}, giode.TableCell(giode.Styles{}, giode.Text("Name"))),
	giode.TableRow(giode.Styles{}, giode.TableCell(giode.Styles{}, giode.Text("Ada"))),
)
```

## Raw

Drops down to plain Gio at any point of the tree:

```go
giode.Raw(func(gtx giode.Context) giode.Dimensions {
	return giode.Dimensions{Size: image.Pt(10, 10)}
})
```

## Canvas

Custom drawing - progress rings, gauges, charts, maps - without raw Gio ops. The canvas
is sized like a Box (`Width`/`Height`, -1 to fill; without a size it takes what its parent
offers) and its function runs every frame with a `*giode.Painter`:

```go
giode.Canvas(giode.Styles{Width: 96, Height: 96}, func(p *giode.Painter) {
	c := p.Width() / 2
	p.Arc(c, c, c-6, 8, 0, 360, "theme.border")              // track
	p.Arc(c, c, c-6, 8, 0, 360*progress, "theme.primary")    // progress, round ends
	p.Sector(c, c, 20, 30, 90, 45, "#e5484d")                 // a donut segment
})
```

Coordinates and lengths are in dp from the top-left corner; angles are degrees clockwise
from 12 o'clock. Colors are any `Color`, theme tokens included (`""` is the inherited text
color), so a canvas follows light/dark switches.

Labels go on the drawing itself:

```go
giode.Canvas(giode.Styles{Width: 240, Height: 160}, func(p *giode.Painter) {
	p.Line(20, 140, 220, 140, 1, "theme.border") // x axis
	p.Circle(120, 60, 4, "theme.primary")
	p.Text(128, 60, "M", giode.TextAnchorLeft, giode.Styles{FontWeight: "bold"})
	p.Text(120, 150, "r (km)", giode.TextAnchorTop, giode.Styles{FontSize: 12, Color: "theme.muted"})
	p.TextRotated(8, 80, "v (km/s)", giode.TextAnchorCenter, -90, giode.Styles{FontSize: 12})
})
```

| Painter method | Draws |
| --- | --- |
| `Rect(x, y, w, h, radius, fill)` | a rectangle, rounded |
| `Circle(cx, cy, r, fill)` | a filled circle |
| `Line(x1, y1, x2, y2, width, color)` | a straight line |
| `Arc(cx, cy, r, width, start, sweep, color)` | a stroked arc with round ends; a sweep of 360 is a ring |
| `Sector(cx, cy, inner, outer, start, sweep, fill)` | a pie slice (inner 0) or donut segment |
| `Text(x, y, s, anchor, styles)` | text with its anchor point at (x, y): `TextAnchorCenter`, `TextAnchorLeft`, `TextAnchorBottom`, … Styled like a `Text` element (`Color`, `FontSize`, `FontWeight`, `FontFamily`, `LetterSpacing`, `LineHeight`, `TextAlign`; `MaxWidth` wraps it). Returns its size in dp. |
| `TextRotated(x, y, s, anchor, deg, styles)` | the same, turned `deg` degrees clockwise around the anchor: `-90` for a y axis label |
| `MeasureText(s, styles)` | the size `Text` would draw `s` at, in dp |
| `Path()` | a `*giode.CanvasPath`: `MoveTo`, `LineTo`, `QuadTo`, `CubeTo`, `ArcAround`, `Close`, then `Fill(color)`, `FillGradient(g)`, `FillImage(img, x, y, w, h)`, `Stroke(width, color)` (butt caps, round joins), `StrokeWith(width, color, giode.StrokeStyle{...})` or `StrokeGradient(width, g, giode.StrokeStyle{...})` |
| `Layer(giode.LayerStyle{...}, func(p))` | what the function paints, as one layer: faded, blurred and blended with what's under it as a whole |
| `Transform(giode.Affine, func(p))` | what the function paints, moved, turned, scaled, flipped or sheared |
| `Image(img, x, y, w, h)` | an `image.Image` stretched over a rectangle |
| `Record(func(p)) *giode.Recording`, `Draw(rec)` | drawing kept to draw again, transformed each time |
| `Width()`, `Height()` | the canvas size in dp |
| `Context()` | the Gio context, for raw drawing in pixels, on top of what was painted before |

**Strokes.** `StrokeWith` takes a `StrokeStyle`, as SVG and PDF strokes do: `Cap`
(`CapButt`, `CapRound`, `CapSquare`), `Join` (`JoinMiter`, `JoinRound`, `JoinBevel`),
`MiterLimit` (in stroke widths, 4 by default) and `Dashes` (on and off lengths in dp,
`{6, 3}`) with a `DashOffset`.

```go
path := p.Path()
path.MoveTo(10, 40)
path.LineTo(60, 10)
path.LineTo(110, 40)
path.StrokeWith(8, "theme.primary", giode.StrokeStyle{Cap: giode.CapRound, Join: giode.JoinRound})
```

**Layers.** `Layer` draws its contents as a group, the way a design tool's group or a PDF
transparency group is drawn. `LayerStyle` has these fields:
- `Opacity` (0 to 1) fades the whole layer, so its overlapping shapes don't show through
  each other.
- `Blur` blurs it by a Gaussian with that standard deviation in dp, as CSS `blur()` does.
- `Blend` combines it with what's under it, as CSS `mix-blend-mode` and PDF do.
  `BlendMultiply`, `BlendScreen`, `BlendOverlay`, `BlendDarken`, `BlendLighten`,
  `BlendColorDodge`, `BlendColorBurn`, `BlendHardLight`, `BlendSoftLight`,
  `BlendDifference`, `BlendExclusion`, `BlendHue`, `BlendSaturation`, `BlendColor` and
  `BlendLuminosity` follow the W3C compositing formulas.

```go
p.Layer(giode.LayerStyle{Blend: giode.BlendMultiply, Opacity: 0.8}, func(p *giode.Painter) {
	p.Circle(60, 60, 40, "#3b82f6")
	p.Circle(100, 60, 40, "#facc15")
})
```

**Transforms.** `Transform` takes a `giode.Affine` (Gio's `f32.Affine2D`; its offsets in
dp) and nests, the inner one applying first. Everything is transformed with what it draws:
a scaled stroke is wider, a rotated text turns, a squashed gradient squashes.

```go
p.Transform(giode.Affine{}.Scale(f32.Point{}, f32.Pt(zoom, zoom)).Offset(pan), func(p *giode.Painter) {
	p.Transform(giode.Affine{}.Rotate(f32.Pt(cx, cy), angle), func(p *giode.Painter) {
		p.Rect(x, y, w, h, 6, "#4a90e2")
	})
	p.Transform(giode.Affine{}.Scale(f32.Pt(cx, 0), f32.Pt(-1, 1)), func(p *giode.Painter) {
		p.Image(photo, x, y, w, h) // flipped left to right
	})
})
```

**Gradients and images.** `giode.NewLinearGradient(x1, y1, x2, y2, stops...)` runs from
one point to another; `giode.NewRadialGradient(cx, cy, r, stops...)` out from a center.
Stops are `giode.ColorStop{Offset, Color}`, as CSS gradients take, and colors past the
first and last stops stay theirs. `FillImage` paints a path with an image stretched over
a rectangle, clear outside it; `Image` draws one as a rectangle. An image is uploaded to
the GPU once, the first time it's drawn: draw a new image to change it, rather than
changing its pixels.

```go
card := p.Path()
card.ArcAround(60, 60, 50, 0, 360)
card.FillGradient(giode.NewRadialGradient(45, 45, 70,
	giode.ColorStop{Offset: 0, Color: "#ffffff"},
	giode.ColorStop{Offset: 1, Color: "theme.primary"}))
```

**Recordings.** `Record` keeps what a function paints, untransformed, and `Draw` draws it
under the current transform, as often as needed. A design canvas records each layer when
it changes and draws the recordings every frame as the view pans and zooms: on the GPU a
recording is drawn from ops built the first time, and a blending canvas's image is cached
by what its recordings hold. A recording's colors are fixed when it's recorded; record it
again when the theme changes. Layers, blur and blend modes, gradients and images can all
be recorded.

```go
if doc.dirty {
	doc.rec = p.Record(doc.paint)
}
p.Transform(view, func(p *giode.Painter) { p.Draw(doc.rec) })
```

**Raw Gio drawing.** `giode.RawPath` is a path in pixels whose `Stroke(ops, width,
giode.StrokeStyle{...})` returns a `clip.Op` stroked with caps, joins, miter limits and
dashes, and whose `Fill(ops)` returns its nonzero fill; `StrokeOutline` returns the
stroke's outline as a path, for hit testing. They go under the transform in effect, as
any clip does. Blending and blurring read pixels the GPU renderer doesn't hand back, so
they can't apply to arbitrary Gio ops; draw such content with the Painter (recordings
keep it cached), or render it to an `*image.RGBA` and use `giode.BlurImage(img, sigma)`
and `giode.BlendImage(dst, src, mode, opacity)`, which do what a blurred or blended
`Layer` does, on premultiplied images.

A canvas is drawn on the GPU, faded layers included. A blurred layer is rasterized on
the CPU and drawn as an image. Blend modes need the pixels under the layer, which the GPU
renderer doesn't give, so a canvas that uses one is rasterized on the CPU as a whole: its
shapes, strokes and text (as glyph outlines, so letter spacing and rotation apply) are
drawn into an image, cached while what it draws doesn't change. Raw drawing through
`Context()` doesn't take part in blending or transforms. Color emoji and characters from the system's
fallback fonts have no outlines to draw there and are left out.

## Formulas

Package `formula` typesets mathematics written in LaTeX notation, for apps built on
equations and derivations:

```gox tab="GOX"
import "github.com/xmhrnx/giode/v2/ui/formula"

<formula.New props={`v = \sqrt{\frac{2GM}{r}}`} style={{FontSize: 20}} />
<formula.New props={`\oint \vec{E}\cdot d\vec{A} = \frac{Q}{\varepsilon_0}`} />
<formula.New props={`i\hbar\frac{\partial}{\partial t}\Psi = -\frac{\hbar^2}{2m}\nabla^2\Psi + V\Psi`} />

// A derivation: lines broken with \\, aligned at &.
<formula.New props={`E &= \tfrac{1}{2}mv^2 \\ &= \frac{p^2}{2m}`} />

// Within a line of text: smaller fractions, limits beside the sum.
<row align="baseline">
	<text>The series </text>
	<formula.Inline props={`\sum_{n=1}^\infty \frac{1}{n^2} = \frac{\pi^2}{6}`} />
	<text> converges.</text>
</row>
```
```go tab="Go"
import "github.com/xmhrnx/giode/v2/ui/formula"

formula.New(`v = \sqrt{\frac{2GM}{r}}`, giode.Styles{FontSize: 20})
formula.New(`\oint \vec{E}\cdot d\vec{A} = \frac{Q}{\varepsilon_0}`)
formula.New(`i\hbar\frac{\partial}{\partial t}\Psi = -\frac{\hbar^2}{2m}\nabla^2\Psi + V\Psi`)

// A derivation: lines broken with \\, aligned at &.
formula.New(`E &= \tfrac{1}{2}mv^2 \\ &= \frac{p^2}{2m}`)

// Within a line of text: smaller fractions, limits beside the sum.
giode.Row(giode.Styles{Align: "baseline"},
	giode.Text("The series "),
	formula.Inline(`\sum_{n=1}^\infty \frac{1}{n^2} = \frac{\pi^2}{6}`),
	giode.Text(" converges."),
)
```

It sets fractions (`\frac`, `\dfrac`, `\tfrac`, `\binom`), roots (`\sqrt`, `\sqrt[3]`),
superscripts and subscripts, large operators with limits (`\sum`, `\prod`, `\int`, `\iint`,
`\oint`, with `\limits`/`\nolimits`), `\lim`, `\max` and the named functions (`\sin`,
`\ln`, `\operatorname{…}`), delimiters sized to what they enclose (`\left( … \right)`,
with `[`, `\{`, `|`, `\|`, `\langle`, and `.` for none) or by hand (`\big`, `\Big`,
`\bigg`, `\Bigg`), accents (`\vec`, `\hat`, `\bar`, `\overline`, `\dot`, `\ddot`,
`\tilde`, `\underline`), `\text`, `\mathrm`, `\mathbf`, Greek letters, primes, spaces
(`\,`, `\;`, `\quad`), and the usual operators, relations and arrows (`\nabla`,
`\partial`, `\hbar`, `\propto`, `\Rightarrow`, `\approx`, `\leq`, `\pm`, `\times`,
`\cdot`, `\infty`, `\in`, `\to` …), spaced as TeX spaces them.

Also: letter styles `\mathcal` and `\mathscr` (ℰ, ℒ), `\mathbb` (ℝ, ℤ), `\mathfrak` (𝔤),
`\mathsf`, `\mathtt`, `\mathbf` and `\boldsymbol` (bold italic, Greek too); matrices
(`\begin{pmatrix}`, `bmatrix`, `Bmatrix`, `vmatrix`, `Vmatrix`, `matrix`, `smallmatrix`) and
`cases`, with `&` between cells and `\\` between rows; `aligned` inside other math;
`\overset`, `\underset` and `\stackrel` (`\stackrel{\text{def}}{=}`); `\underbrace{…}_{label}`
and `\overbrace{…}^{label}` (and `\underbracket`, `\overbracket`), arrows over or under
(`\overleftrightarrow`, `\underrightarrow`); `\boxed`; `\textcolor{c}{…}`
and `\color{c}` with any color `Styles` take, theme tokens included; `\phantom`, `\hphantom` and
`\vphantom`; and a long list of symbols past the usual - `\odot` (so `M_\odot` is M☉),
`\astrosun` ☉, `\therefore`, `\leqslant`, `\prec`, `\hookrightarrow`, `\Longrightarrow`,
`\nexists`, `\wp`, `\aleph`, the negated relations (`\nleq`, `\nsim`), harpoons and more.
Any symbol can also be typed as itself: `ℰ`, `☉` and `∯` set like their commands.

- Letters are variables, set in italic; write `\mathrm{d}x` for an upright d and `\text{km/s}`
  for units.
- `New` sets a formula in display style, as on a line of its own; `Inline` in text style.
- Styles: `FontSize` and `Color` (theme tokens follow the theme), and the box styles
  (`Padding`, `Margin`, `Background`). Without box styles a formula keeps its baseline, so
  `AlignBaseline` lines it up with text.
- A command it doesn't know is shown as written, so a typo is visible rather than lost.
  `formula.Check(src)` reports such mistakes (an unknown command, a missing `}` or
  argument, `\left` without `\right`, `\begin` without `\end`), for showing the source
  instead.
- `MarkdownOptions.Math` sets the formulas in Markdown; see [Markdown](#markdown).
- Formulas are set in STIX Two Math (SIL Open Font License), which importing the package
  adds to the app's fonts: about 0.8 MB, only in apps that import it. Its symbols then also
  show in ordinary text, so `giode.Text("∇ ℏ ⇒ ∝")` works with any font.

## Responsive

Simplified media queries: renders different views depending on the available width.

```gox tab="GOX"
<responsive>
	<breakpoint maxWidth={600} name="compact">{phoneView}</breakpoint>
	<breakpoint maxWidth={1024} name="medium">{tabletView}</breakpoint>
	<breakpoint>{desktopView}</breakpoint>
</responsive>
```
```go tab="Go"
giode.Responsive(
	giode.Breakpoint{MaxWidth: 600, Name: "compact", View: func() giode.Element { return phoneView }},
	giode.Breakpoint{MaxWidth: 1024, Name: "medium", View: func() giode.Element { return tabletView }},
	giode.Breakpoint{View: func() giode.Element { return desktopView }}, // fallback
)
```

Breakpoints are evaluated in order; the first whose `MaxWidth` is at least the available
width matches, so list the narrowest first. A breakpoint without `MaxWidth` always matches.
Only the matching view is built each frame.

`MaxWidth` is in dp, like every length in `Styles`, so a layout switches at the same
physical size on a desktop and on a 3x phone. It's compared with the width the parent
container makes available, not the window's. The older `Width` field is in physical
pixels and is deprecated; it applies only when `MaxWidth` is 0.

Content inside the chosen view can ask which breakpoint matched, without a flag passed
through every page:

```go
if giode.ActiveBreakpoint() == "medium" { ... }
if giode.Compact() { ... } // the innermost Responsive matched a breakpoint named "compact"
```

Both answer for the innermost enclosing `Responsive`. Outside one, `ActiveBreakpoint`
returns `""` and `Compact` reports whether the window is narrower than
`giode.CompactWidth` (600 dp).
Like `AbsolutePosition`, they're only meaningful while the view is being laid out. A
`Memo` inside the view rebuilds when the active breakpoint changes.

## Per platform

`OnlyOn` shows an element on some platforms and nothing elsewhere: no size, nothing drawn,
and its builder isn't called.

```go
// frame/windows.go
func Windows() giode.Element {
	return giode.OnlyOn(giode.PlatformWindows, func() giode.Element {
		return windowsTitleBar() // caption buttons on the right
	})
}

// frame/mac.go
func Mac() giode.Element {
	return giode.OnlyOn(giode.PlatformMacOS, func() giode.Element {
		return macTitleBar() // traffic lights on the left
	})
}

```

Only the current platform’s frame appears in the view.

```gox tab="GOX"
<stack>
	<frame.Windows />
	<frame.Mac />
	<frame.Linux />
	{content}
</stack>
```
```go tab="Go"
giode.Stack(giode.Styles{}, frame.Windows(), frame.Mac(), frame.Linux(), content)
```

Combine platforms with `|` (`giode.PlatformWindows | giode.PlatformLinux`), or use the
groups: `PlatformDesktop` (Windows, macOS, Linux) and `PlatformMobile` (Android, iOS).
The rest are `PlatformAndroid`, `PlatformIOS` and `PlatformWeb`. `PlatformLinux` also
covers other Unix desktops (FreeBSD, OpenBSD), and never Android.

`ByPlatform` picks one element from a set. A platform's own entry wins over `Desktop` or
`Mobile`, and those over `Default`:

```go
giode.ByPlatform(giode.PlatformViews{
	MacOS:   macTitleBar,
	Desktop: windowsTitleBar, // Windows and Linux
	Mobile:  mobileHeader,
})
```

`giode.IsPlatform(p)` answers the same question for code that isn't a view, and
`giode.CurrentPlatform` is the platform itself. It's a constant fixed when the app is
built, so these checks cost nothing.

All the platforms' builders are compiled into every build. Code that only compiles on
one platform (Windows system calls, a cgo library) goes in files Go builds only there,
named after the platform: `x_windows.go`, `x_darwin.go`, `x_linux.go`. Note that Go
builds `_linux.go` files for Android too, and `_darwin.go` files for iOS too. Use a
`//go:build linux && !android` or `//go:build darwin && !ios` line to keep them off phones.

## Responsive styles and motion

On a box, row, stack or grid, `at` maps minimum **window** widths in dp to
style overrides. The largest matching width wins. Use Responsive when the
available width of the parent should choose a different view.

```gox
<stack key="details" style={{Gap: 8, Padding: 12}}
    at={map[int]giode.Styles{720: {Gap: 16, Padding: giode.UniformInset(24)}}}>
    <box shared="cover" animate="cover-size" style={{
        Width: coverWidth, Height: 128,
        Transition: giode.StyleTransition{Duration: 300*time.Millisecond, Easing: giode.EaseSpring},
    }}>
        {cover}
    </box>
</stack>
```

Keep one shared ID per rendered element across routes. It animates a change
of screen bounds. Animate interpolates style changes from the value currently
shown, including a change of direction in flight. EaseSpring produces a
damped spring curve over the transition duration. Use animation={timeline}
for a reusable Keyframes sequence. Pausing, resuming and restarting work with
the animation object. Respect the user's reduced-motion preference.

A retained Zoomable supports two-finger pinch. Set onRotate to receive
clockwise angles in radians. Nested controls can take a gesture first.
In the browser a pinch belongs to the innermost zoomable, and moving more
than eight CSS pixels cancels a pending Pressable long press.

```gox
photo := <zoomable onRotate={func(angle float32) { rotation.Set(angle) }}>
    {content}
</zoomable>
```

## Text around an element

FloatStart reserves space beside the leading edge of a RichText paragraph
until the floating element ends. The edge follows the reading direction.
A spanElement can contain a button or another interactive element. Its text
is the copy and accessibility alternative.

```gox
<richText floatStart={portrait} style={{Gap: 8}}>
    <span>Read the latest update and </span>
    <spanElement text="Reply"><button onClick={reply}>Reply</button></spanElement>
</richText>
```

## Docked workspaces and maps

Import `github.com/xmhrnx/giode/v2/ui/workspace` for resizable tab groups.
Create the workspace once. A panel's View builds its content on demand.
Dock(id, group) moves it to group 0 or 1. Detach(id) opens a portal and
closing it returns the panel to the dock. Save and Restore use a settings
store to preserve group membership, order, selection and split ratio.

```gox
desk := workspace.New(app,
    workspace.Panel{ID: "inbox", Title: "Inbox", View: inbox},
    workspace.Panel{ID: "files", Title: "Files", View: attachments},
)
desk.Restore(settings.Default, "desktop")
<desk.View />
```

The optional `github.com/xmhrnx/giode/v2/ui/maps` package projects points
and paths in Web Mercator. Supply your own tile provider and its attribution.
The Tiles callback returns a cached image or nil. Load missing tiles outside
the render loop, then request a redraw. Pan uses projected pixel deltas.
ClusterRadius groups markers in screen cells. Track(point, true) moves the
position marker and recenters. Use Overlay for custom geographic drawings.

```gox
model := &maps.Map{
    Center: maps.Point{Latitude: 51.5, Longitude: -0.12},
    Zoom: 12, Tiles: cachedTile, ClusterRadius: 40,
}
<model.View />
```
