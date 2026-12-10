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

## Run or build a GOX app

Use the development CLI to try the JSX syntax shown on the Next site.

```sh
go install github.com/xmhrnx/giode-cli/cmd/giode@main
```

Keep `view.gox` alongside the other source files in its Go package. From the project directory run:

```sh
giode dev                 # launch with watch mode and DevTools
giode run                 # build and launch the app on this computer
giode test -race ./...    # test Go and GOX, with the race detector
giode build               # build the desktop package
giode generate view.gox   # optional: print the Go translation to stdout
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
- **Check views.** Run `giode generate` to check GOX syntax and styles throughout the module. Use `giode build` for Go type checking and compilation.
- **Errors point at the `.gox` file.** The generated file carries line directives, so the
  compiler, `go vet` and stack traces name `view.gox` and its lines.
- **File names keep their meaning.** Build-constraint and test suffixes stay last:
  `view_windows.gox` gives `view_gox_windows.go`, and `view_test.gox` gives `view_gox_test.go`.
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
| `<canvas draw={draw}/>` | `giode.Canvas(style, draw)` | none |
| `<visible if={cond}>` | its children when `cond` is true, nothing otherwise | see below |

`<visible>` shows or hides its children. Inside another element it takes any number of
children, and they're built only when `cond` is true. On its own, as in
`return <visible if={ok}>...</visible>`, it takes exactly one element and gives
`giode.Box(giode.Styles{Display: "none"})` when hidden, since a view must return an element.

A custom tag can call a Go constructor or a method. For example, `<Card>` calls a
function in the current package and `<giode.Input.Text>` calls the text field constructor.
The compiler matches built-in names and Go declarations without case. Use the Go spelling
for nested field or method selectors and to disambiguate names that differ only in case.
Closing tags can use any capitalization. For a custom constructor, positional `props`
come first, followed by `style` and children when supplied.

```gox tab="GOX"
card := <Card props={"Totals"} style={{Gap: 8}}>
	<text>12 tasks</text>
	{...rows}
</Card>
```
```go tab="Go"
children := append([]giode.Element{giode.Text("12 tasks")}, rows...)
card := Card("Totals", giode.Styles{Gap: 8}, children...)
```

## Attributes

Giode components accept their constructor arguments by name, in any order. For example,
`<pagination total={20}/>` calls `giode.Pagination(20)`. A quoted attribute such
as `placeholder="Name"` supplies a Go string. Use braces for variables, numbers,
callbacks, nested elements and other Go expressions. Choose named arguments or
positional `props` for a constructor call. You can use methods with either form.

| Syntax | Meaning |
| --- | --- |
| `style={cardStyle}` or `style={{Gap: 8}}` | A `giode.Styles` value or inline style fields. Style-valued methods also accept this syntax, for example `onHover={{Color: "blue"}}`. |
| `props={title, count}` | Positional constructor arguments. Useful for custom Go constructors. |
| `onClick={save}` | Calls `OnClick(save)` on the constructed component. `OnClick={save}` also works. |
| `disabled` or `disabled={true}` | Calls `Disabled(true)`. The bare spelling supplies a single boolean argument. |
| `lines={2, 4}` | Calls `Lines(2, 4)` on a text input. Commas separate method arguments. |
| `noTabMenu={}` | Calls `NoTabMenu()` on document tabs. Empty braces supply zero arguments. |
| `setCurrent={2}` | Calls the built-in pagination control’s void setter and keeps the control as the result. |
| `if={cond}` | The condition on `<visible>`. This tag takes only `if`. |

GOX constructs the component and its declared children, then applies method attributes in opening-tag order. For example, `setExpanded={0, true}` can open the first declared accordion item. Use the exported Go method
name or its lower-camel spelling. Component-specific methods, including handlers,
take the same argument types as the corresponding Go API.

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

In `style={{...}}`, every field takes a string or a number, written as in CSS:

```gox tab="GOX"
<box style={{
	Align: "center",
	Padding: "8 16",
	Width: "50%",
	BorderRadius: 8,
	Background: "theme.surface",
}} />
```
```go tab="Go"
giode.Box(giode.Styles{
	Align: giode.AlignCenter,
	Padding: giode.Inset{Top: 8, Right: 16, Bottom: 8, Left: 16},
	WidthPct: 50,
	BorderRadius: 8,
	Background: "theme.surface",
})
```

| Fields | Take |
| --- | --- |
| choices: `Align`, `Justify`, `Position`, `Overflow`, `Wrap`, `Display`, `FontWeight`, ... | one of the field's values, plain: `"start"`, `"center"`, `"absolute"`, `"hidden"`, `"wrap"` |
| `Gap`, `BorderWidth`, `MinWidth`, `ZIndex`, `FontSize`, `Opacity`, ... | a number |
| `Width`, `Height` | a number, `"fill"` to take the space there is, or a percentage of it: `"50%"` |
| `Padding`, `Margin` | a number for every side, or 2 to 4 numbers as in CSS: `"8 16"`, `"8 16 4"`, `"8 16 4 0"` |
| `BorderRadii` | the same for the corners, top-left first |
| `Background`, `Color`, `BorderColor` | a color: `"#1e88e5"`, `"theme.surface"` |
| `FontFamily`, `GridColumns`, `GridRows` | a string |
| `BoxShadow` | `"x y blur [spread] color"` |
| `Transition` | `"200ms"`, with an easing: `"200ms ease-out"` |
| `Transform` | `"rotate(45) scale(1.2) translate(4, 8)"`; also `scaleX`, `scaleY`, `translateX`, `translateY` |
| `GridColumn`, `GridRow` | a line, `"span 2"`, or `"2 / span 3"` |
| `AspectRatio` | a number or `"16/9"` |
| `BackgroundGradient` | `"angle, color, color..."` |
| `BackgroundImage`, `ScrollBar` | a Go value only |

The values are checked when the code is generated: a misspelt field or value is an error
that names the `.gox` line and lists what the field takes. A value that isn't a literal is a
Go expression and passes through, converted to the field's type for the plain kinds above,
so an `int` variable can set `Gap`.

Choices are strings in Go too, so `giode.Styles{Align: "center"}` works in `.go` files; the
constants such as `giode.AlignCenter` name the same values.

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

Everything outside an element follows ordinary Go syntax. Markup works in short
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
and for choices each value with its doc. `giode generate` checks styles against the copy in
the project's Giode module (`go list -m -f '{{.Dir}}' github.com/xmhrnx/giode/v2`). An editor
extension should read that same file instead of carrying its own list, so its suggestions
match the Giode version the project uses. `giode lsp` reads it this way, so an extension that runs
the language server gets this for free.
