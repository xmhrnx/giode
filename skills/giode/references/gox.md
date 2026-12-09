# Views in .gox files

A `.gox` file is a Go file in which an expression can also be an element, written like JSX:

```go
// view.gox
package main

import "github.com/xmhrnx/giode/v2"

func view(count int, add giode.Element) giode.Element {
	return <stack style={{Gap: 16, Align: giode.AlignCenter}}>
		<text style={{FontSize: 48}}>{count}</text>
		<text style={{Color: "theme.muted"}}>Pressed {count} times</text>
		{add}
	</stack>
}
```

It's an alternative way to write views. Nothing else changes: `.go` files, the API and
components work as they always have, and a package can mix `.gox` and `.go` files. The
elements in a `.gox` file are turned into ordinary calls to Giode when the code is
generated, so there's no runtime cost or runtime package.

## Generating the Go

`giode generate` turns each `view.gox` into `view_gox.go` next to it: the same code with the
elements replaced by calls. The `return` above becomes, in effect (the generated file keeps
each statement on its original lines):

```go
return gox_giode.Stack(gox_giode.Styles{Gap: 16, Align: giode.AlignCenter},
	gox_giode.Text(gox_fmt.Sprint(count), gox_giode.Styles{FontSize: 48}),
	gox_giode.Text(gox_fmt.Sprintf("Pressed %v times", count), gox_giode.Styles{Color: "theme.muted"}),
	add)
```

- **When it runs.** `giode build`, `giode run` and `giode release` generate before they
  build. Run `giode generate` yourself before using plain `go build`, `go test` or `go vet`,
  or add `//go:generate giode generate` to a `.go` file and use `go generate`.
- **Commit the generated files.** Then the module builds with plain Go tools, `go install`
  works for others, and gopls and `go vet` check the code.
- **What gets rewritten.** A generated file is only rewritten when it changes. One whose
  `.gox` file is gone is removed. A hand-written file of the same name is never overwritten.
- **Errors point at the `.gox` file.** The generated file carries line directives, so the
  compiler, `go vet` and stack traces name `view.gox` and its lines.
- **File names keep their meaning.** Build-constraint and test suffixes stay last:
  `view_windows.gox` gives `view_gox_windows.go`, and `view_test.gox` gives `view_gox_test.go`.
- **Imports.** The generated file imports Giode as `gox_giode` (and `fmt` as `gox_fmt` when
  text needs it), so your own imports and names don't clash with it.

## Elements

Lowercase tags are Giode's elements:

| Tag | Becomes | Children |
| --- | --- | --- |
| `<box>`, `<row>`, `<stack>`, `<grid>` | `giode.Box(style, children...)` and the like; no `style` gives `giode.Styles{}` | elements, `{expressions}`, text (each piece becomes a `giode.Text`) |
| `<text>` | `giode.Text(text, style)` | text and `{expressions}`, joined into one string (`fmt`'s `%v`); or `props={str}` |
| `<icon>` | `giode.Icon(name, style)` | the icon's name as text, or `props={name}` |
| `<divider/>` | `giode.Divider(style)` | none |
| `<image props={img}/>` | `giode.Image(img, style)` | none |
| `<canvas props={draw}/>` | `giode.Canvas(style, draw)` | none |

A capitalized or package-qualified tag is a Go function, your own component or any other:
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

Elements take two attributes, and only these:

- **`style={...}`** takes a `giode.Styles` value: `style={cardStyle}`. `style={{Gap: 8}}` is
  short for `style={giode.Styles{Gap: 8}}`.
- **`props={...}`** takes what the function needs before the style: one expression, or
  several separated by commas, which are passed as they are (`props={title, count}`).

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

Go has no `&&` or `?:` that yields an element, so choose before the markup or with a helper
function. Fragments (`<>...</>`) aren't supported: wrap the children in a `<stack>` or `<row>`.

## In the rest of the file

Everything outside the elements is ordinary Go, copied as it is. A `<` starts an element only
where an expression begins (after `return`, `=`, `(`, `,`, `{` and the like) and when it's
directly followed by a letter. So `a < b`, `x<y` and `<-ch` stay comparisons and channel
receives.

Editors don't know `.gox` files yet: associate the extension with Go or JSX for highlighting.
gopls works on the generated `_gox.go` files.
