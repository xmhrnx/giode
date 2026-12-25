# Style properties

Every element accepts a `giode.Styles{...}` struct. Zero values mean "unset": the element
falls back to its default. Each property is defined in its own file under
`ui/styles/properties/`.

```go
card := giode.Styles{
	FlexDirection: "column",
	Gap:           12,
	Padding:       giode.UniformInset(16),
	Background:    "theme.surface",
	BorderRadius:  12,
	BoxShadow:     giode.BoxShadow{Y: 4, Blur: 12, Color: "#00000060"},
}
```

## String values

In GOX, use `<box width="50%" />` or `<box style={{Width: "50%"}} />`.
Percentages use the parent's available space after its padding. Each child
uses that same basis, including in a non-wrapping row. Two 50% siblings
fill a row before any gap or margins. Use flex growth to share space left
after gaps. A percentage on an unbounded scrolling axis has no finite size
to resolve against.

A 50% child in a 400dp row gets 200dp. A 50% box inside it gets 100dp.
Minimum and maximum sizes clamp the result. `"0%"` requests zero space,
while numeric zero on a typed size field means the default.

```gox tab="GOX"
width := "50%"
panel := <box width={width} padding="8 12" borderRadius="6" />
```
```go tab="Go"
width := "50%"
st, err := giode.ParseStyles(map[string]string{
	"width": width, "padding": "8 12", "borderRadius": "6",
})
if err != nil {
	panic(err)
}
panel := giode.Box(st)
```

In plain Go, `giode.Styles` keeps its typed fields. Use `WidthPct: 50`
for a fixed percentage or `ParseStyles` for a string map. To change one
property and check the result, use `err := st.SetValue("width", width)`.
The [GOX style table](gox.md#style-values) lists string forms for every
property. A background image name refers to an image you registered once
with `giode.RegisterStyleImage("logo", img)`. Pass nil to remove it.

## Units

Lengths — sizes, paddings, margins, gaps, radii, border widths, offsets, shadows — are in
**dp** (device-independent pixels): they're scaled by the display density, so a layout
keeps its physical size on HiDPI screens, in step with font sizes (sp). On a standard
display 1dp is 1px. In string lengths, `px` is a logical pixel and scales like `dp`. Custom elements resolve a `Styles` value to pixels with
`st.Px(gtx.Metric)`.

## Themes

Giode starts with **Slate** in light mode. A new CLI project sets
`FollowSystemTheme: true` so the app also follows the device's light or dark setting.
[Try all eight themes](https://giode.dev/next/#/gallery/themes) with a live checklist.

| Preset | Colors |
| --- | --- |
| `giode.ThemeSlate` | Blue on white or navy |
| `giode.ThemeOcean` | Deep teal or cyan on cool blue |
| `giode.ThemeForest` | Evergreen or mint on soft greens |
| `giode.ThemeEmber` | Burnt orange or peach on warm neutrals |
| `giode.ThemeRose` | Raspberry or pink on blush or plum |
| `giode.ThemeIris` | Violet or lavender on purple grays |
| `giode.ThemeSand` | Ochre or gold on cream or brown |
| `giode.ThemeGraphite` | Charcoal or silver on neutral grays |

```go
app := giode.New(giode.Config{
	Title:             "Notes",
	Theme:             giode.ThemeForest,
	FollowSystemTheme: true,
})
```

To control the mode yourself, leave `FollowSystemTheme` off and call
`giode.SetMode(giode.ModeDark)` or `giode.ToggleMode()`. The theme is shared by the
app and its windows. `giode.Themes()` lists the presets in display order.
`giode.SetTheme(giode.ThemeIris)` replaces both palettes in one update and keeps
the current mode. An empty `Config.Theme` preserves palettes set before `New`.

### Styling defaults

The window uses `theme.background`. Text, glyphs and icons inherit their parent's
color and fall back to `theme.text`. Rows center different heights vertically.
Set `Align: "start"` for top alignment. Choose your own gaps, margins and page
padding. Buttons center their label and icons, with padding and rounded corners.
Fields, checkboxes, tabs, progress indicators, overlays and scrollbars follow
the palette. Explicit styles override the defaults.

```gox tab="GOX"
save := <button onClick={saveNote}>Save</button>
cancel := <button variant={giode.VariantOutlined} onClick={cancelEdit}>Cancel</button>

// In the view
<row style={{Gap: 8}}>{save}{cancel}</row>
```
```go tab="Go"
save := giode.Button("Save").OnClick(saveNote)
cancel := giode.Button("Cancel").Variant(giode.VariantOutlined).OnClick(cancelEdit)

// In the view
giode.Row(giode.Styles{Gap: 8}, save, cancel)
```

### Customize a preset

Install a preset first, then edit a copy for either mode. `SetPalette` replaces
one palette, including its custom colors. The other mode stays intact.
Use plain colors in palette fields. A later `SetTheme` resets both palettes.

```go
giode.SetTheme(giode.ThemeForest)
dark := giode.ThemeForest.Palette(giode.ModeDark)
dark.Primary = "#83e4b2"
dark.OnPrimary = "#08271b"
dark.TitleBar = "#122d24"
dark.TitleText = "#effff5"
dark.FrameBorder = "#386652"
giode.SetPalette(giode.ModeDark, dark)
```

The [native frame](window.md#native-frame) uses `theme.titlebar`, `theme.titletext`
and `theme.frameborder`. Left empty, these follow `Surface`, `Text` and `Border`
respectively. The OS owns the title bar and buttons. Platform support varies.
High contrast takes precedence over the standard palette.

## Colors

Colors are strings in any CSS syntax: hex (`"#fff"`, `"#1e293b"`, `"#00000060"`),
functional (`"rgb(59 130 246)"`, `"rgba(59, 130, 246, 0.5)"`, `"hsl(217 91% 60%)"`), any of
the 148 CSS named colors (`"rebeccapurple"`) or `"transparent"`. Theme tokens
(`"theme.primary"`, `"theme.surface"`, `"theme.text"`, `"theme.border"`, `"theme.muted"`,
`"theme.accent"`, `"theme.onprimary"`, `"theme.success"`, `"theme.warning"`,
`"theme.danger"`, `"theme.info"`, …) follow `SetTheme`, `SetMode` and `SetPalette`, and take an alpha:
`"theme.primary/0.5"` or `"theme.primary/50%"`. Apps name their own colors too, per mode,
through `Palette.Custom` or `giode.SetThemeColor(giode.ModeDark, "editorGutter", "#313335")`:
`"theme.editorGutter"` then follows the mode like the built-in tokens (names compare
case-insensitively; a name set in one mode only keeps that color in the other). An empty string means unset; an
unparseable value renders white so a typo is visible — validate input with `ParseColor`.
Parsed colors are cached.

**Translucent colors.** Gio composites translucent colors in linear light, which is
physically correct but differs from browsers and design tools, which blend in sRGB. A
faint overlay comes out much brighter than in CSS: `"#ffffff0d"` (5% white) over
`"#101115"` renders close to `"#434344"`, where a browser shows about `"#1c1d21"`. For
tints, hover and pressed shades, use an opaque color mixed in sRGB space instead:
`giode.Mix("#ffffff", "#101115", 0.05)` returns `"#1C1D21FF"`. With a theme token on
either side, `Mix` returns a CSS `color-mix()` value instead
(`giode.Mix("theme.text", "theme.background", 0.08)` is
`"color-mix(in srgb, theme.text 8%, theme.background)"`), which resolves against the
palette whenever it's painted, so a mixed color made once, at construction, follows
light/dark switches. `color-mix(in srgb, …)` can also be written by hand.

**Inheritance.** Like CSS, a Box's `Color` is inherited: Text, icons and glyphs inside it
that set no `Color` of their own use it, and the value `"currentColor"` refers to it
explicitly. A button's icon therefore follows the label color.

Styles compose with `Merge(base, overrides...)` or the method form
`base.With(override)`.

## Layout

| Property | Type | Values | Notes |
| --- | --- | --- | --- |
| `FlexDirection` | string | `"row"` (default), `"column"` | Main axis (CSS flex-direction). |
| `Align` | string | `"start"`, `"center"`, `"end"`, `"stretch"`, `"baseline"` | Cross-axis alignment (align-items). `"stretch"` makes every child as tall as the tallest in its row (as wide as the widest in a column), so cards side by side share a bottom edge. `"baseline"` lines a row's children up on their baselines: text in different sizes, or a formula beside text. |
| `Justify` | string | `"start"` (default), `"center"`, `"end"`, `"space-between"`, `"space-around"`, `"space-evenly"` | Main-axis distribution. |
| `Wrap` | string | `"wrap"`, `"nowrap"` | Whether children continue onto new lines. Unset: Row wraps, Stack does not. |
| `Gap` | int | dp | Space between children and between wrapped lines; between a grid's columns. |
| `RowGap` | int | dp | Space between a grid's rows; `Gap` when 0. |
| `GridColumns` / `GridRows` | string | `"200 1fr 2fr"`, `"auto 1fr"`, `"repeat(3, 1fr)"`, `"repeat(auto-fill, minmax(220, 1fr))"` | A grid's tracks (`Display: "grid"`, or `giode.Grid`); see [elements.md](elements.md#grid). |
| `GridColumn` / `GridRow` | GridSpan | `GridSpan(n)`, `GridCell(start, span)` | Where a grid's child goes: n tracks wide, or from a 1-based track. Unset: the next free cell. |
| `FlexGrow` | int | ≥0 | Share of spare main-axis space. |
| `Width` / `Height` | int | `0` hug, `-1` expand, `>0` fixed dp | |
| `WidthPct` / `HeightPct` | float64 | 0–100 | Fractional percentages are supported. A nonzero percentage takes precedence over the fixed size. |
| `MinWidth` / `MaxWidth` / `MinHeight` / `MaxHeight` | int | dp | Clamp the resolved size, including for expanding boxes (`Width: -1`, `FlexGrow`): `Width: -1, MaxWidth: 760` is a column at most 760dp wide, placed by the parent's `Justify`/`Align`. A minimum beats a maximum. `Text` and `RichText` take `MinWidth` and `MaxWidth` too: they wrap, or end in an ellipsis, at `MaxWidth`. |
| `AspectRatio` | float | w/h | Derives the hugging axis from the resized axis. |
| `Padding` / `Margin` | Inset | dp per side | `UniformInset(v)`, `SymmetricInset(h, v)` or `giode.Inset{Top, Right, Bottom, Left}`; `Start`/`End` follow the reading direction. An all-zero inset means unset (`Merge` keeps the base's, components use their default); `giode.NoInset` is an explicit zero. |
| `Position` | string | `"static"` (default), `"relative"`, `"absolute"`, `"sticky"`, `"sticky-start"`, `"sticky-top-start"` | Absolute removes the element from the flow; see below. Sticky boxes stay at a `Scroll`'s edge once scrolled past it; see [Sticky positioning](#sticky-positioning). |
| `Top` / `Right` / `Bottom` / `Left` | int | dp | Offsets of absolute children. |
| `ZIndex` | int | any | Stacking order of siblings, flow and positioned alike. |
| `Overflow` | string | `"visible"` (default), `"hidden"` | Hidden clips content to the padding box, following rounded corners. |
| `ScrollBar` | struct | — | Customizes the scrollbar a `Scroll` draws: `Width`, `TrackColor` (zero alpha: no track), `ThumbColor`, `Radius`, `MinThumbLength`, `Inset`, `AutoHide` (fades out when idle); `Hidden`, `HiddenMaxWidth` (dp, window width) and `HiddenOn` (breakpoint names) hide it, see [scroll.md](components/scroll.md#hiding-the-scrollbar). |

## Paint

| Property | Type | Values | Notes |
| --- | --- | --- | --- |
| `Background` | string | any color | Fill color. |
| `BackgroundImage` | `image.Image` | — | Image behind the content. |
| `BackgroundFit` | string | `"contain"` (default), `"cover"`, `"stretch"`, `"none"` | Scaling of the background image. |
| `BorderWidth` / `BorderColor` | int / string | — | Border around the box. |
| `BorderRadius` | int | dp | Rounds the box corners. |
| `BorderRadii` | `Corners` | dp per corner | `UniformCorners(r)`, `TopCorners(r)`, `BottomCorners(r)` or `giode.Corners{TopLeft, …}`; overrides `BorderRadius`. |
| `BackgroundGradient` | `*LinearGradient` | — | `giode.Linear(angle, colors...)` or explicit `Stops`; CSS angles (90 = left to right, 180 = top to bottom). Any number of stops. |
| `BoxShadow` | struct | `{X, Y, Blur, Spread int; Color string}` | Drop shadow behind the box. |
| `Opacity` | float | 0–1 | Transparency of the element and its children; 0 means unset. |
| `Transform` | struct | `{Rotate, Scale, ScaleX, ScaleY float32; TranslateX, TranslateY int; OriginX, OriginY float32}` | Paint-only transform around the center, like CSS: layout is unaffected. |
| `Display` | string | `"none"`, `"grid"` | `"none"` removes the element: no space, no paint. `"grid"` lays a Box's children out on a grid. |
| `Visibility` | string | `"hidden"` | Keeps the space, paints nothing, takes no input. |
| `Transition` | `StyleTransition` | `{Duration time.Duration; Easing}` | Animates a Box between its base and `OnHover` styles, and, with `Animate(key)`, between any styles it's built with from frame to frame (see [Animation](#animation)). `"ease-in-out"` (default), `"linear"`, `"ease-in"`, `"ease-out"`, the back and bounce easings, or `cubic-bezier(...)`. |

## Text

| Property | Type | Values | Notes |
| --- | --- | --- | --- |
| `Color` | string | any color | Text color. An unset color inherits and falls back to `theme.text`. |
| `FontSize` | sp | — | Default 14sp. |
| `FontWeight` | string | `"thin"`, `"extralight"`, `"light"`, `"normal"`, `"medium"`, `"semibold"`, `"bold"`, `"extrabold"`, `"black"`, or the CSS numbers `"100"`…`"900"` | Default normal. Register each weight's file with `RegisterFont` (below). |
| `FontStyle` | string | `"normal"`, `"italic"` | |
| `FontFamily` | string | — | Typeface must exist in the registered fonts. Unset: the default font (`Config.Font`, `SetDefaultFont`), else the Go fonts. |
| `TextAlign` | string | `"start"` (default), `"center"`, `"end"` | |
| `LineHeight` | sp | — | Distance between baselines. |
| `MaxLines` | int | — | Limits the number of lines. |
| `TabWidth` | int | columns | Distance between tab stops (default 4). Tabs are expanded to spaces, since fonts rarely have a tab glyph; in a monospaced font code lines up exactly. |
| `LetterSpacing` | float | sp | Extra space after each character; negative tightens. `Text` and `Painter.Text` take it. Lines are broken before it's added, so wrapped spaced-out text can run a little past its width; selectable text ignores it. |
| `TextOverflow` | string | `"clip"` (default), `"ellipsis"` | Ends cut-off text with "…"; implies one line without `MaxLines`. |
| `TextTransform` | string | `"uppercase"`, `"lowercase"`, `"capitalize"` | |
| `TextDecoration` | string | `"none"` (default), `"underline"`, `"line-through"` | |

### Custom fonts

`RegisterFont` adds TTF, OTF, TTC or WOFF (not WOFF2) files under the family, weight and style `Styles`
select them by - no Gio font types needed:

```go
//go:embed fonts/Inter-Regular.ttf
var interRegular []byte
//go:embed fonts/Inter-SemiBold.ttf
var interSemiBold []byte

err := giode.RegisterFont(
	giode.FontFile{Family: "Inter", Data: interRegular},
	giode.FontFile{Family: "Inter", Weight: "semibold", Data: interSemiBold},
	// Italic: true for an italic file
)
```

Text styled `FontFamily: "Inter"` then uses them, picking the closest registered weight and
style. The family and weight given replace what the file itself says, so they always match
what you style with. `RegisterFonts` still takes Gio font faces, for code that has them.

To make a registered family the font of everything, set it as the default: text without a
`FontFamily` then uses it, Giode's own components included (title bar, buttons, text fields,
menus, toasts, dialogs). Either set `Config.Font`, or call `SetDefaultFont` before the window
opens:

```go
giode.RegisterFont(interFiles...) // first, so the family exists
app := giode.New(giode.Config{Title: "Studio", Font: "Inter"})
// or: giode.SetDefaultFont("Inter")
```

`FontWeight` still picks among the family's registered weights, and an explicit
`FontFamily` (a monospaced code font, say) still wins. `SetDefaultFont("")` goes back to the
Go fonts.

`[fonts]` in giode.toml shrinks the font files an app embeds, and can leave the Go fonts out;
see [giode.toml](cli/config.md#fonts).

## Interaction

| Property | Type | Values | Notes |
| --- | --- | --- | --- |
| `Cursor` | string | `"default"`, `"pointer"`, `"text"`, `"grab"`, … | Cursor while hovering interactive components. |
| `Fit` | string | `"contain"`, `"cover"`, `"stretch"`, `"none"` | Scaling of `Image` elements. |

## Absolute positioning

Children of a `Box` with `Position: "absolute"` are removed from the flow and placed
at `Top`/`Left` (or anchored from `Right`/`Bottom`) of the parent's content box, painting
above the flow content. They do not affect the parent's size.

```go
giode.Box(giode.Styles{}, content,
	giode.Box(giode.Styles{
		Position: "absolute",
		Top: 8, Right: 8, ZIndex: 10,
		Background: "#ef4444", BorderRadius: 99,
	}, giode.Text("3")),
)
```

Offsets are in dp, and **0 means "not set"**. To pin a box flush to an edge, use
`giode.Flush`, an explicit zero:

```go
// A composer pinned to the bottom, spanning the full width.
giode.Box(giode.Styles{
	Position: "absolute",
	Left: giode.Flush, Right: giode.Flush, Bottom: giode.Flush,
}, composer)
```

`Left` wins over `Right` and `Top` over `Bottom`. With both of a pair set, a box without its
own `Width` (or `Height`) stretches between them, as in CSS. Negative offsets move a box
past the edge.

Notes:

- `ZIndex` orders siblings: higher values paint above and receive input first. It applies to
  flow and positioned children alike, so a normal-flow child with `ZIndex: 2` paints above a
  positioned one with `ZIndex: 1`. At equal z-index, positioned children paint above flow
  children; otherwise children paint in document order. It doesn't change where children
  are laid out.
- Absolute positioning applies to `Box` children; wrap other elements in a `Box`.

## Sticky positioning

A Box with a sticky `Position` keeps its place in the flow, but once the enclosing `Scroll`
scrolls it past an edge, it stays at that edge:

```go
giode.Box(giode.Styles{Position: "sticky", Background: "theme.surface"}, sectionTitle)
```

- `PositionSticky` holds the box at the top, `Top` dp below it. It stays there until the
  next sticky box below pushes it up, as section headers do. Boxes on the same line, like a
  header row's cells, don't push each other.
- `PositionStickyStart` holds the box at the start edge (`Left` dp in) of a Scroll that
  scrolls sideways: a table's frozen first column. Right to left, the start edge is the
  right.
- `PositionStickyTopStart` holds the box at both: the table's corner cell, painted over
  the other sticky boxes.

Outside a `Scroll` a sticky box is an ordinary one. In a `LazyList`, whose rows exist only
near the screen, use `StickyHeaders` instead (see
[lazylist.md](components/lazylist.md#methods)).

## Not supported (by design)

Complex or platform-specific CSS: box-sizing, named grid areas and lines, float, `white-space: nowrap` without
truncation, pseudo elements, media-query orientation. Raise an issue if one of these
matters to you.

These are supported, though they're sometimes taken to be missing:

- **Transforms:** `Transform` translates, scales and rotates what a Box paints, without
  changing the layout.
- **Transitions and keyframes:** see [Animation](#animation).
- **Truncation:** `MaxLines: 1` with `TextOverflow: TextOverflowEllipsis` keeps text on one
  line ending in "…"; a larger `MaxLines` clamps it to that many lines.
- **Line breaks:** `Text`, `RichText` and multi-line `Input` fields break lines between
  words, never inside one: a word too long for the line runs past its end (clip it with
  the parent's `Overflow`, or give it room) instead of continuing on the next line letter by
  letter. Breaks follow the Unicode line breaking rules: at spaces, and also after a
  hyphen and between Chinese or Japanese characters, which have no spaces. A single line
  cut with `TextOverflowEllipsis` still cuts a long word, to show as much of it as fits.

## Animation

**Transitions.** A Box's `Transition` animates the change to and from its `OnHover`
styles. `Animate(key)` animates every other change too: the view builds the box with
the styles it should have now, and when they differ from the last frame's, the box moves
to them over the `Transition`, from wherever it was, even mid-way through another change.
A box is rebuilt every frame, so `key` (any comparable value, unique among animated boxes)
keeps its animation between frames.

```go
giode.Box(giode.Styles{
	Height:     ifThen(open, 240, 48),
	Background: ifThen(selected, "theme.primary/0.1", "theme.surface"),
	Transform:  giode.Transform{Rotate: ifThen(open, 180, 0)},
	Transition: giode.StyleTransition{Duration: 200 * time.Millisecond},
}, children...).Animate("panel-" + id)
```

Colors, `Opacity`, `Transform`, `BorderRadius`, `BorderWidth`, the shadow, `Padding`,
`Gap`, and `Width` and `Height` fixed at both ends interpolate; other properties change at
once.

**Keyframes.** `giode.Keyframes(duration, frames...)` plays styles through keyframes,
like CSS `@keyframes`: a pulse, a shake, an entrance. Each `Keyframe` has a place `At` from
0 to 1 and the `Styles` it sets, merged over the box's own. It keeps its own clock, so
create it once:

```go
pulse := giode.Keyframes(1200*time.Millisecond,
	giode.Keyframe{At: 0, Styles: giode.Styles{Opacity: 1}},
	giode.Keyframe{At: 0.5, Styles: giode.Styles{Opacity: 0.4}},
	giode.Keyframe{At: 1, Styles: giode.Styles{Opacity: 1}},
).Repeat(0) // forever

// in the view
giode.Box(dotStyles).Animation(pulse)
```

`Repeat(n)` (0 for forever), `Alternate(true)` (every other run backwards), `Easing`,
`Delay`, `KeepEnd(false)` (back to the box's own styles when done, instead of keeping the
last frame), `OnDone`, `Restart`, `Pause` and `Resume`, and `Done` control it.

**Reduced motion.** When the user asks the system for less motion (Reduce Motion on macOS
and iOS, "Show animations" off on Windows, "Remove animations" on Android, animations off
on GNOME and KDE, `prefers-reduced-motion` on the web), Giode's animations finish at once:
transitions, keyframes (a repeating one doesn't play; a finite one shows its end), and the
slides of drawers, sheets, toasts, switches and segmented controls. The setting is checked
as the app runs and when its window regains focus. `Config.Motion` overrides it
(`MotionReduced`, `MotionFull`), as does `App.SetMotion`; `giode.ReducedMotion()` tells
custom animations whether to play.

