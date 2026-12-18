# Layout and display

Use a `Card` for related content and `Group` for actions that can wrap. `SimpleGrid` fits as many 180 dp tracks as space allows when you omit `columns` in GOX or pass zero in Go. Set `GridColumns` to change that minimum. For thousands of items, use [LazyGrid](lazygrid.md).

## A project summary

```gox tab="GOX"
summary := <card>
	<title level={3}>Release checklist</title>
	<group>
		<ringProgress value={0.75} />
		<stat label="Tasks completed" value="9 of 12" />
	</group>
	<dataList>
		<item label="Owner">Sam</item>
		<item label="Status">In review</item>
	</dataList>
</card>
```
```go tab="Go"
summary := giode.Card(giode.Styles{},
	giode.Title(3, "Release checklist"),
	giode.Group(giode.Styles{},
		giode.RingProgress(0.75),
		giode.Stat("Tasks completed", "9 of 12", giode.Styles{})),
	giode.DataList(giode.Styles{},
		giode.Text("Owner"), giode.Text("Sam"),
		giode.Text("Status"), giode.Text("In review")))
```

Progress values run from zero to one. Each `DataList` row takes a label and a value. `List` and `Timeline` also accept `<item>` children. `<backgroundImage>` calls `giode.BackdropImage` because `BackgroundImage` names a style type.

Keep `RollingNumber` and `JsonViewer` mounted to preserve animation and expansion. `CodeHighlight` handles Go source. `Diff` uses a line comparison with a bounded table for large changes. `QRCode` includes its own quiet zone. Keep the background opaque and the foreground high contrast.

## Constructor reference

Use the names below after `giode.` in Go or as case-insensitive GOX tags. The arguments follow Go order. In GOX use named properties, put content between the tags and supply `style` only when needed.

### Surfaces and spacing

| Constructor | Purpose |
| --- | --- |
| `Paper(st Styles, children ...Element)` | Groups children on a themed surface. |
| `Card(st Styles, children ...Element)` | Groups related content inside a bordered panel. |
| `Group(st Styles, children ...Element)` | Wraps a row of controls when the available width runs out. |
| `Flex(st Styles, children ...Element)` | Arranges children along the chosen axis. |
| `Center(st Styles, children ...Element)` | Centers content along both axes. |
| `Container(st Styles, children ...Element)` | Centers a width-limited column. MaxWidth sets the column limit. |
| `Space(st ...Styles)` | Reserves space in a layout. |
| `SimpleGrid(columns int, st Styles, children ...Element)` | Lays out equal columns. With zero columns it fits as many tracks of 180 dp as possible. GridColumns can override either choice. |
| `AspectRatio(ratio float32, content Element, st ...Styles)` | Sizes a box by its width divided by height. |
| `BackdropImage(img image.Image, st Styles, children ...Element)` | Paints an image underneath the children. |
| `Fieldset(legend string, st Styles, children ...Element)` | Groups fields with an accessible legend. |

### Typography and lists

| Constructor | Purpose |
| --- | --- |
| `Typography(st Styles, children ...Element)` | Lays out prose and headings with consistent spacing. |
| `Title(level int, text string, st ...Styles)` | Creates a heading. Level is clamped to 1 through 6. |
| `Anchor(url string, text string, st ...Styles)` | Opens a link with the app's normal rich-text link handler. |
| `Blockquote(st Styles, children ...Element)` | Presents a quotation with an accent rule. |
| `Code(text string, st ...Styles)` | Displays literal, monospaced content. |
| `Kbd(text string, st ...Styles)` | Renders the name of a key as a keycap. |
| `Mark(text string, st ...Styles)` | Emphasizes a short phrase. |
| `Highlight(query string, text string, st ...Styles)` | Emphasizes every case-insensitive occurrence of query. |
| `List(st Styles, children ...Element)` | Presents bulleted items with list semantics. |
| `DataList(st Styles, children ...Element)` | Displays alternating label and value children in two columns. |
| `Breadcrumbs(st Styles, children ...Element)` | Separates the links in a navigation path. |
| `Timeline(st Styles, children ...Element)` | Shows each child alongside a point on a vertical line. |
| `VisuallyHidden(text string)` | Exposes a description to accessibility without occupying space. |

### Status and identity

| Constructor | Purpose |
| --- | --- |
| `Stat(label string, value string, st Styles, children ...Element)` | Displays a metric with its label and optional supporting content. |
| `EmptyState(st Styles, children ...Element)` | Centers explanatory content and optional actions. |
| `Alert(st Styles, children ...Element)` | Announces a message and groups related actions. |
| `Notification(st Styles, children ...Element)` | Displays an inline status message. Use Toaster for timed messages. |
| `Persona(name string, detail string, presence string, st ...Styles)` | Combines an avatar, presence dot, name and supporting text. |
| `ThemeIcon(content Element, st ...Styles)` | Places an icon on a tinted background. |
| `Indicator(label string, content Element, st ...Styles)` | Pins a dot or label to a child. |
| `ColorSwatch(color string, st ...Styles)` | Show a sample of a theme token or color string. |
| `RingProgress(value float32, st ...Styles)` | Draws a complete circular track. Values are fractions. |
| `SemiCircleProgress(value float32, st ...Styles)` | Draws the upper half of a circular track. |
| `Loader(st ...Styles)` | Shows indeterminate activity. |
| `Skeleton(st ...Styles)` | Reserves a loading placeholder. Motion follows reduced-motion settings. |
| `NavigationProgress(value float32, st ...Styles)` | Draws a slim progress bar from zero to one. |

### Numbers, code and media

| Constructor | Purpose |
| --- | --- |
| `NumberFormatter(value float64, decimals int, st ...Styles)` | Groups thousands and keeps the requested fractional digits. |
| `RollingNumber(value float64, st ...Styles)` | Animate a change with SetValue. Set Duration or Decimals on the returned element. |
| `QRCode(text string, st ...Styles)` | Encodes the text with a four-module quiet zone. Oversized payloads render an error instead of producing a truncated code. |
| `Marquee(speed float32, content Element, st ...Styles)` | Scrolls one child across a clipped viewport at speed dp per second. |
| `Tilt(content Element, st ...Styles)` | Tilts content in response to pointer movement. |
| `CodeHighlight(source string, st ...Styles)` | Tokenizes Go source while preserving whitespace and comments. |
| `JsonViewer(source string, st ...Styles)` | Presents expandable objects and arrays, preserving numeric precision. |
| `Diff(before string, after string, st ...Styles)` | Compares two documents by line. Large replacements use a bounded prefix and suffix comparison to avoid allocating a quadratic table. |
