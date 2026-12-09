# Views in .gox files

A `.gox` file is a Go file in which an expression can also be an element, written like JSX:

```go
// view.gox
package main

import "github.com/xmhrnx/giode/v2"

func view(count int, add giode.Element) giode.Element {
	return <stack style={{Gap: 16, Align: "center", Padding: "8 16"}}>
		<text style={{FontSize: 48}}>{count}</text>
		<text style={{Color: "theme.muted"}}>Pressed {count} times</text>
		<visible if={count >= 10}>
			<text>That's a lot</text>
		</visible>
		{add}
	</stack>
}
```

It's an alternative way to write views. Nothing else changes: `.go` files, the API and
components work as they always have, and a package can mix `.gox` and `.go` files. The
elements in a `.gox` file are turned into ordinary calls to Giode when the code is
generated, so there's no runtime cost or runtime package.

Try the [GOX counter example](https://github.com/xmhrnx/giode/tree/main/examples/gox)
to see the startup code and view in separate files.

## Run or build a GOX app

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
rendered text are preserved. Formatting works without a running project or gopls.
With no paths, it reads GOX from standard input. Editors connected to `giode lsp` can use their
normal Format Document command.

### What the compiler sees

The CLI translates views into ordinary Go calls in a temporary build directory. For example, the return statement above compiles to:

```go
return gox_giode.Stack(gox_giode.Styles{Gap: 16, Align: "center",
	Padding: gox_props.Inset{Top: 8, Right: 16, Bottom: 8, Left: 16}},
	gox_giode.Text(gox_fmt.Sprint(count), gox_giode.Styles{FontSize: 48}),
	gox_giode.Text(gox_fmt.Sprintf("Pressed %v times", count), gox_giode.Styles{Color: "theme.muted"}),
	func() []gox_giode.Element {
		if count >= 10 {
			return []gox_giode.Element{gox_giode.Text("That's a lot")}
		}
		return nil
	}()...,
	add)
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
| `<icon>` | `giode.Icon(name, style)` | the icon's name as text, or `props={name}` |
| `<divider/>` | `giode.Divider(style)` | none |
| `<image props={img}/>` | `giode.Image(img, style)` | none |
| `<canvas props={draw}/>` | `giode.Canvas(style, draw)` | none |
| `<visible if={cond}>` | its children when `cond` is true, nothing otherwise | see below |

`<visible>` shows or hides its children. Inside another element it takes any number of
children, and they're built only when `cond` is true. On its own, as in
`return <visible if={ok}>...</visible>`, it takes exactly one element and gives
`giode.Box(giode.Styles{Display: "none"})` when hidden, since a view must return an element.

A custom tag refers to a Go function in the current package or an imported package. Tag names match without case. If two declarations differ only in case, use the exact Go spelling:
`<Card>`, `<ui.Panel>`. It's called with, in this order, `props`, `style` and the children,
each only when given:

```go
<Card props={"Totals"} style={{Gap: 8}}>
	<text>12 tasks</text>
	{...rows}
</Card>
```

becomes `Card("Totals", giode.Styles{Gap: 8}, giode.Text("12 tasks"), rows...)`, which fits

```go
func Card(title string, st giode.Styles, children ...giode.Element) giode.Element
```

## Attributes

Elements take two attributes, and only these (`<visible>` takes only `if={...}`):

- **`style={...}`** takes a `giode.Styles` value: `style={cardStyle}`. `style={{Gap: 8}}` is
  short for `style={giode.Styles{Gap: 8}}`, with the values below.
- **`props={...}`** takes what the function needs before the style: one expression, or
  several separated by commas, which are passed as they are (`props={title, count}`).

## Style values

In `style={{...}}`, every field takes a string or a number, written as in CSS:

```go
<box style={{
	Align: "center", Justify: "space-between", Position: "absolute", Overflow: "hidden",
	Padding: 16, Margin: "8 16", BorderRadii: "8 8 0 0",
	Width: "50%", Height: "fill",
	BoxShadow: "0 8 24 #0000002a", Transition: "200ms ease-out",
	Transform: "rotate(45) scale(1.2)", GridColumn: "2 / span 3",
}}/>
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

Event handlers and other settings aren't attributes. Make stateful components (a `Button`
with its `OnClick`, an `Input`) once, outside the view, as anywhere in Giode, and place
them with `{add}`. Chained methods go in an expression: `{giode.Box(st).OnHover(hover)}`.

## Children

- **Text** is trimmed as JSX trims it: each line loses its leading and trailing whitespace,
  blank lines go, and lines join with a space; spaces inside a line stay. A string literal
  in braces is text as written: `{"{"}` and `{"}"}` for braces, `{" "}` for a space the
  trimming would drop.
- **`{expr}`** is any Go expression; it can hold elements too, as in
  `{pick(ok, <text>Yes</text>, <text>No</text>)}`. Inside a container it must be a
  `giode.Element`; inside `<text>` and `<icon>`, any value.
- **`{...slice}`** spreads a `[]giode.Element`, as from a loop that built the rows.
- **`{/* comments */}`** are dropped.

To show something only when a condition holds, use `<visible>`. To choose between two
elements, choose before the markup or with a helper function. Fragments (`<>...</>`) aren't
supported: wrap the children in a `<stack>` or `<row>`.

## In the rest of the file

Everything outside the elements is ordinary Go, copied as it is. A `<` starts an element only
where an expression begins (after `return`, `=`, `(`, `,`, `{` and the like) and when it's
directly followed by a letter. So `a < b`, `x<y` and `<-ch` stay comparisons and channel
receives.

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
