# Views in .gox files

GOX adds JSX-like elements to Go. In a `.gox` file you can assign an element to a
variable, pass it to a function, put it in a slice or struct, or return it from a view.

```gox tab="GOX"
package main

import "github.com/xmhrnx/giode/v2"

func counter() func() giode.Element {
	count := 0
	button := <button onClick={func() { count++ }}>Click</button>
	return func() giode.Element {
		status := <text>Clicks: {count}</text>
		return <stack style={{Gap: 16, Align: "center"}}>
			{status}
			{button}
		</stack>
	}
}
```
```go tab="Go"
package main

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

func counter() func() giode.Element {
	count := 0
	button := giode.Button("Click").OnClick(func() { count++ })
	return func() giode.Element {
		status := giode.Text(fmt.Sprintf("Clicks: %d", count))
		return giode.Stack(giode.Styles{Gap: 16, Align: giode.AlignCenter}, status, button)
	}
}
```

A package can mix `.gox` and `.go` files. Tags compile to ordinary calls to Giode.

For [forms](forms.md), build a single `<form onSubmit={save}>` with named inputs,
such as `<input name="email" label="Email" required email />`, and a
`<button submit>Save</button>`. Reuse the form across frames.

## Run or build a GOX app

Use the development CLI to try the JSX syntax shown on the Next site.

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main
```

Keep `view.gox` alongside the other source files in its Go package. From the project directory run:

```sh
giode dev                 # launch with watch mode and DevTools
giode run                 # build and launch the app on this computer
giode test -race ./...    # test Go and GOX, with the race detector
giode build               # build the desktop package
```

Commit the `.gox` file. The CLI translates it for the compiler in a temporary directory,
and the editor works with the translation in memory. Both leave the source directory alone.
Plain `go build` and `go test` ignore `.gox` files. Pass ordinary Go test flags and package patterns to `giode test`, for example `giode test -run TestCounterView ./...`.

### Format GOX

```sh
giode fmt view.gox         # print the formatted view
giode fmt -w .             # format .gox files in the project
giode fmt -check .         # list unformatted files and exit unsuccessfully if any need changes
```

The formatter uses Go formatting for code and aligns closing tags beneath their opening tags,
including when an opening tag follows `return` or an assignment. A compact tag such as
`<stack>{...children}</stack>` stays on one line. Tag spelling, comments, and spaces that affect
rendered text are preserved. When you break an opening tag across lines, each property gets its own aligned line. Formatting works without a running project or gopls.
With no paths, it reads GOX from standard input. Editors connected to `giode lsp` can use their
normal Format Document command.

### What the compiler sees

The CLI translates views into ordinary Go calls in a temporary build directory.
The button above compiles to a constructor and its click handler.

```gox tab="GOX"
button := <button onClick={func() { count++ }}>Click</button>
```
```go tab="Go"
button := giode.Button("Click").OnClick(func() { count++ })
```

- **Release builds.** `giode release` uses the same temporary compiler overlay as `giode build`.
- **Check views.** Run `giode test ./...` to check GOX syntax and styles, compile the packages and run their tests.
- **Errors point at the `.gox` file.** The generated file carries line directives, so the
  compiler, `go vet` and stack traces name `view.gox` and its lines.
- **File names keep their meaning.** The build overlay respects platform and test suffixes.
  For example, `view_windows.gox` targets Windows and `view_test.gox` runs with `giode test`.
  The CLI also selects [platform files](web.md#platform-files) such as `dock/ios.gox`,
  `dock/android.go` and `dock/web.gox`. Use the [web package](web.md) for HTML tags and browser APIs.
- **Imports.** The generated file imports Giode as `gox_giode`, and when needed `fmt` as
  `gox_fmt` and Giode's `ui/styles/properties` as `gox_props`, so your own imports and names
  don't clash with them.

## Elements

Built-in tags accept any capitalization. For example, `<Stack><TEXT>Hello</text></STACK>` builds the same view as the lowercase spelling.

| Tag | Becomes | Children |
| --- | --- | --- |
| `<box>`, `<row>`, `<stack>`, `<grid>` | `giode.Box(style, children...)` and the like; no `style` gives `giode.Styles{}` | elements, `{expressions}`, text (each piece becomes a `giode.Text`) |
| `<text>` | `giode.Text(text, style)` | text and `{expressions}`, joined into one string (`fmt`'s `%v`); or `props={str}` |
| `<button>` | `giode.Button(label, style)` | text and `{expressions}` for the label, or `props={label}` |
| `<icon>` | `giode.Icon(name, style)` | the icon's name as text, or `props={name}` |
| `<divider/>` | `giode.Divider(style)` | none |
| `<image image={img}/>` | `giode.Image(img, style)` | none |
| `<native.Button onClick={save}>Save</native.Button>` | [Native widgets](components/native.md) via `native.Button("Save").OnClick(save)`. The package is imported on demand. | label |
| `<native.Select onChange={pick}><option>Day</option></native.Select>` | `native.Select([]string{"Day"}).OnChange(pick)` | option labels |
| `<native.View widget={panel}/>` | Mount a custom `native.Widget` via `native.New(panel)`. | none |
| `<webview url={address}/>` | [Optional WebView](components/webview.md) via `webview.New().URL(address)`. GOX imports the package automatically. | none |
| `<canvas draw={draw}/>` | `giode.Canvas(style, draw)` | none |
| `<visible if={cond}>` | its children when `cond` is true, nothing otherwise | see below |

`<visible>` shows or hides its children. Inside another element it takes any number of
children, and they're built only when `cond` is true. On its own, as in
`return <visible if={ok}>...</visible>`, it takes exactly one element and gives
`giode.Box(giode.Styles{Display: "none"})` when hidden, since a view must return an element.

## Component tags

The [component guides](components/README.md) include named properties and Go equivalents for [surfaces](components/surfaces.md), [fields](components/fields.md), [panels](components/panels.md), [dates](components/periods.md) and [charts](components/plots.md).

Use `<slide>` under `<carousel>` or `<lightbox>`, `<step>` under `<stepper>` or `<tour>`, and `<item>` under `<list>`, `<timeline>` or `<dataList>`. Each groups its children into one slot. A data list item needs a label. A `<menuBar>` accepts `<menu label="File">` with nested items. Multiple children for a single content slot are grouped in a stack. `<popover>` and `<hoverCard>` take a trigger and panel in that order. `<splitter>` takes two panes.

Omit `count` on `<rating>` for five stars, `length` on `<pinInput>` for six digits and `columns` on `<simpleGrid>` for automatic tracks. `<rangeSlider>` defaults to the whole range from zero to one.

## Custom components

A tag can call a Go function, a method, a function stored in a field or a
function passed into the view. GOX looks up the callable in the scope of the
tag. It matches attributes to parameter names and passes values in declaration
order. For example, given
`func Chip(label, theme string) giode.Element` in package `design`, the body
supplies the label and the `theme` prop supplies the color.

```gox tab="GOX"
chip := <design.Chip theme="theme.success">{design.Tr("End-to-end encrypted")}</design.Chip>
```
```go tab="Go"
chip := design.Chip(design.Tr("End-to-end encrypted"), "theme.success")
```

For a component in the current package, write `<Chip>` directly. To use that
spelling for an imported function, bind it in the current scope. This also
distinguishes your component from Giode's built-in `Chip`.

```gox tab="GOX"
Chip := design.Chip
chip := <Chip theme="theme.success">End-to-end encrypted</Chip>
```
```go tab="Go"
Chip := design.Chip
chip := Chip("End-to-end encrypted", "theme.success")
```

The same rules apply to method tags and nested fields. For example, a
`Section` method can take a title and a function that builds its content.
GOX wraps the child in a function so the method decides when to build it.

```gox tab="GOX"
section := <palette.Section title="Access">
	           <widgets.Caption theme="theme.success">Encrypted</widgets.Caption>
           </palette.Section>
```
```go tab="Go"
section := palette.Section("Access", func() giode.Element {
	return widgets.Caption("Encrypted", "theme.success")
})
```

The body and the `children` prop supply the same input. Choose one.
For example, `<Chip theme="theme.success" children={label} />` and
`<Chip theme="theme.success">{label}</Chip>` both pass `label`.
An empty label is an empty string. Include the translation expression to
display translated text.

- A parameter named `children` or `child` takes the body. Otherwise GOX looks for
  a single remaining element or view parameter, then a single remaining string.
  In a props struct, an unambiguous `Label` or `Text` string takes the body even
  when other strings such as `Tone` have been left at their defaults.
  A Go expression can also fill the only remaining parameter of another type.
  For two or more element parameters, pass one child per parameter in
  declaration order. Name the props explicitly to resolve other ambiguities.
- A string receives literal text, a Go string expression or text with interpolated
  expressions. A `giode.Element` receives one element. Use `[]giode.Element` or
  `...giode.Element` for multiple children, including `{...rows}`. A
  `func() giode.Element` receives a function that builds the child on demand.
- Built-in containers accept a nested tag or a slice through `children`, for
  example `<stack children={<text>Ready</text>} />` or `<table children={rows} />`.
- Named parameters take precedence over methods. For example, `onClick={save}`
  supplies an `onClick func()` parameter if present. Otherwise GOX calls
  `OnClick(save)` on the result.

For optional props, take a single struct or pointer to a struct. The type and
parameter can have any name. GOX fills exported fields and leaves omitted
fields at their Go zero values. To pass an existing struct to `Card(p Options)`,
write `<Card p={options} />` or `<Card props={options} />`.

```gox tab="GOX"
type CardProps struct {
	Title    string
	Children []giode.Element
}

func Card(p CardProps) giode.Element {
	return <stack>
		       <text>{p.Title}</text>
		       {...p.Children}
	       </stack>
}

var card = <Card title="Totals">
	           <text>12 tasks</text>
	           <button>Open</button>
           </Card>
```
```go tab="Go"
type CardProps struct {
	Title    string
	Children []giode.Element
}

func Card(p CardProps) giode.Element {
	children := append([]giode.Element{giode.Text(p.Title)}, p.Children...)
	return giode.Stack(giode.Styles{}, children...)
}

var card = Card(CardProps{
	Title: "Totals",
	Children: []giode.Element{
		giode.Text("12 tasks"),
		giode.Button("Open"),
	},
})
```

Tag names, including selectors and closing tags, are case-insensitive. Use the
Go spelling to distinguish declarations that differ only in case. A custom
`Button` can be used alongside `<giode.Button>` for the framework control.

Named props need a Go signature with parameter names or exported struct fields.
When the declaration is unavailable or its arguments are unnamed, use
positional `props={...}`, followed by `style` and children.

## Attributes

Giode components accept their constructor arguments by name, in any order. For example,
`<pagination total={20}/>` calls `giode.Pagination(20)`. A quoted attribute such
as `placeholder="Name"` supplies a Go string. Use braces for variables, numbers,
callbacks, nested elements and other Go expressions. Choose named arguments or
positional `props` for a constructor call. Both forms accept method attributes.

Put settings and handlers on the opening tag, as in
`<button label={label} onClick={onClick} />`. GOX rejects a dot after a
self-closing tag or a closing tag, even if you put parentheses around the
element. To chain methods, write the whole expression in Go, for example
`giode.Button(label).OnClick(onClick)`.

| Syntax | Meaning |
| --- | --- |
| `style={cardStyle}` or `style={{Gap: 8}}` | A `giode.Styles` value or inline style fields. Style-valued methods also accept this syntax, for example `onHover={{Color: "blue"}}`. |
| `props={title, count}` | Positional constructor arguments in Go order. |
| `onClick={save}` | Passes a matching prop or calls `OnClick(save)` on the constructed component. `OnClick={save}` also works. |
| `disabled` or `disabled={true}` | Calls `Disabled(true)`. The bare spelling supplies a single boolean argument. |
| `lines={2, 4}` | Calls `Lines(2, 4)` on a text input. Commas separate method arguments. |
| `noTabMenu={}` | Calls `NoTabMenu()` on document tabs. Empty braces supply zero arguments. |
| `setCurrent={2}` | Calls the built-in pagination control’s void setter and keeps the control as the result. |
| `if={cond}` | The condition on `<visible>`. This tag takes only `if`. |

GOX constructs the component and its declared children, then applies method attributes in opening-tag order. For example, `setExpanded={0, true}` can open the first declared accordion item. Use the exported Go method
name or its lower-camel spelling. Component-specific methods, including handlers,
take the same argument types as the corresponding Go API. When an embedded
control handles an attribute, the tag still returns the outer component. For
example, `<toggle disabled={busy} onChange={changed}>Alerts</toggle>` retains
its checked state and toggle methods.

Create buttons and inputs once outside the view function so they keep their state
across frames. Put the existing elements in the view with `{button}` or `{input}`.

```gox tab="GOX"
button := <button disabled={busy} onClick={save}>Save</button>
input := <Input.Text placeholder="Name" lines={1, 3} onChange={updateName} />
```
```go tab="Go"
button := giode.Button("Save").Disabled(busy).OnClick(save)
input := giode.Input.Text("Name").Lines(1, 3).OnChange(updateName)
```

### Components with item builders

Some components configure their contents through child tags. An accordion's
`<item>` calls `Item` and wraps its child in the content function, so the body
is built when that section opens.

```gox tab="GOX"
faq := <Accordion singleOpen>
	<item title="Delivery"><text>Ships on Monday</text></item>
</Accordion>
```
```go tab="Go"
faq := giode.Accordion().
	Item("Delivery", func() giode.Element { return giode.Text("Ships on Monday") }).
	SingleOpen(true)
```

| Parent | Child tags | What they describe |
| --- | --- | --- |
| [Accordion](components/accordion.md) | `item` | An expandable section and its lazy content. |
| [Tabs](components/tabs.md), [DocTabs](components/doctabs.md) | `tab` | A tab’s label and view, or a document tab’s ID and title. |
| [Menu](components/menu.md) | `item`, `iconItem`, `checkItem`, `radioItem`, `disabledItem`, `separator`, `subMenu`, `iconSubMenu` | Menu rows in display order. |
| [TitleBar](components/titlebar.md) | `leading`, `trailing` | Controls on each side of the title. |
| [AppShell](components/appshell.md) | `header`, `navbar`, `main`, `footer`, `aside` | The shell's layout regions. |
| [DataGrid](components/datagrid.md) | `column` | A grid column. |
| [CommandPalette](components/palette.md) | `command` | A searchable command. |
| `Responsive` | `breakpoint` | A view for a width range. |
| [NewRouter](routing.md) | `route` | A route and its view. |
| [RichEditor](components/richeditor.md) | `suggest` | A trigger character and its suggestion source. |
| [Input.Select, Input.Segmented, Input.AutoComplete](components/input.md) | `option` | A choice in the control. |

The parent determines each child's attributes. For example, a menu's `item` can
take `onClick`, while an accordion's `item` takes a title and content.

## Style values

Every style property accepts a string. Use a direct attribute on a built-in
tag, or group the properties in `style={{...}}`. Both accept lower camel case
and Go field names. GOX supplies the imports, so the view can use ordinary
strings without Giode constants or conversion functions.

```gox tab="GOX"
width := "37.5%"
card := <stack width={width} padding="8 16" gap="12" background="theme.surface">
	<text fontSize="18sp" fontWeight="bold">Summary</text>
	<box style={{width: "50%", height: "4dp", background: "theme.primary"}} />
</stack>
```
```go tab="Go"
card := giode.Stack(giode.Styles{
	WidthPct: 37.5, Padding: giode.SymmetricInset(16, 8),
	Gap: 12, Background: "theme.surface",
},
	giode.Text("Summary", giode.Styles{FontSize: 18, FontWeight: "bold"}),
	giode.Box(giode.Styles{WidthPct: 50, Height: 4, Background: "theme.primary"}),
)
```

Use `style={{...}}` when a component has a prop or method with the same name.
For example, a chart's `height` prop still calls its height method. Custom
components keep their own props. Direct style attributes can also extend
a shared style, as in `<box style={cardStyle} width="50%" />`.

| Fields | Examples |
| --- | --- |
| `Width`, `Height` | `"240"`, `"240dp"`, `"fill"`, `"50%"`, `"33.5%"`, `"0%"` |
| `WidthPct`, `HeightPct` | `"50"` or `"50%"` |
| `Gap`, `RowGap`, offsets, border widths and radii, minimum and maximum sizes | Whole lengths such as `"8"` or `"8dp"` |
| `ZIndex`, `FlexGrow`, `MaxLines`, `TabWidth` | Whole numbers such as `"2"` |
| `FontSize`, `LetterSpacing`, `LineHeight` | `"14"`, `"14.5sp"` |
| `Opacity` | `"0.6"` or `"60%"` |
| Choices including `Align`, `Justify`, `Position`, `Overflow`, `Wrap`, `Display` and `FontWeight` | `"center"`, `"space-between"`, `"absolute"`, `"hidden"`, `"wrap"`, `"grid"`, `"bold"` |
| `Padding`, `Margin` | `"8"`, `"8 16"`, `"8 16 4"`, `"8 16 4 0"` in CSS order |
| `BorderRadii` | One to four lengths clockwise from top left |
| `Background`, `Color`, `BorderColor` | `"#1e88e5"` or `"theme.surface"` |
| `FontFamily`, `GridColumns`, `GridRows` | A font family or grid tracks such as `"auto 1fr"` |
| `BoxShadow` | `"0 4 12 #00000060"` or `"0 4 12 2 #00000060"` with spread |
| `Transition` | `"200ms"` or `"200ms ease-out"` |
| `Transform` | `"rotate(45deg) scale(1.2) translate(4, 8)"`. Also supports `scaleX`, `scaleY`, `translateX` and `translateY`. |
| `GridColumn`, `GridRow` | `"2"`, `"span 2"` or `"2 / span 3"` |
| `AspectRatio` | `"1.5"` or `"16/9"` |
| `BackgroundGradient` | `"90deg, theme.primary, #00000000"` or `"linear-gradient(90deg, #fff, #000)"` |
| `BackgroundImage` | A name registered with `RegisterStyleImage`, or `"none"`. The name never triggers a file or network request. |
| `ScrollBar` | `"hidden"`, `"auto"` or `"8 auto-hide thumbColor=theme.primary trackColor=transparent radius=4"` |

For `ScrollBar` you can also specify `width`, `minThumbLength`, `inset`,
`hiddenMaxWidth`, `hiddenOn`, `autoHide` and `hidden` as space-separated
`name=value` pairs. Separate breakpoint names with commas.

GOX checks literal values during compilation and reports the source location
for mistakes. A string expression is resolved when the view runs. If a dynamic
value is invalid, that property keeps its previous or default value. For
validation of external data, use [ParseStyles](styles.md#string-values).
Typed Go values and number literals still work. Use the current CLI and
framework together for string expressions and fractional percentages.

## Children

- **Text** is trimmed as JSX trims it: each line loses its leading and trailing whitespace,
  blank lines go, and lines join with a space; spaces inside a line stay. A string literal
  in braces is text as written: `{"{"}` and `{"}"}` for braces, `{" "}` for a space the
  trimming would drop.
- **`{expr}`** is any Go expression; it can hold elements too, as in
  `{pick(ok, <text>Yes</text>, <text>No</text>)}`. Inside a container it must be a
  `giode.Element`; inside `<text>`, `<button>` and `<icon>`, any value.
- **`{...slice}`** spreads a `[]giode.Element`, as from a loop that built the rows.
- **`{/* comments */}`** are dropped.

To show something only when a condition holds, use `<visible>`. To choose between two
elements, choose before the markup or with a helper function. Fragments (`<>...</>`) aren't
supported: wrap the children in a `<stack>` or `<row>`.

## In the rest of the file

Qualified tag names like `<design.Chip>` and Go expressions like `{view.Title}`
can contain dots. Markup works in short
declarations, package variables, composite literals, function arguments, callbacks
and return expressions. Comparisons such as `n<4`, shifts such as `1<<n`, and
channel operations such as `<-ch` keep their Go meaning.

```gox tab="GOX"
button := <button>Click</button>
controls := []giode.Element{button, <text>Status</text>}
panel := makePanel(<button>OK</button>)
```
```go tab="Go"
button := giode.Button("Click")
controls := []giode.Element{button, giode.Text("Status")}
panel := makePanel(giode.Button("OK"))
```

Giode's [editor extensions](editors.md) highlight `.gox` files and run the CLI's language
server, `giode lsp`, for style completion and checking, and Go completion, hover and errors
through gopls.

## For editor extensions

Each version of Giode ships `ui/styles/schema.json`, generated from the `Styles` source: every
field with its doc comment, the Go type in `ui/styles/properties`, the kind of value it takes,
and for choices each value with its doc. The CLI checks styles against the copy in
the project's Giode module (`go list -m -f '{{.Dir}}' github.com/xmhrnx/giode/v2`). An editor
extension should read that same file instead of carrying its own list, so its suggestions
match the Giode version the project uses. `giode lsp` reads it this way, so an extension that runs
the language server gets this for free.
