# Giode for Visual Studio Code

Support for [Giode](https://giode.dev)'s `.gox` view files: Go whose expressions can also be
elements, written like JSX.

```go
func view(count int) giode.Element {
	return <stack style={{Gap: 16, Align: "center"}}>
		<text style={{FontSize: 48}}>{count}</text>
		<visible if={count >= 10}>
			<text>That's a lot</text>
		</visible>
	</stack>
}
```

- **Highlighting** of the elements and the Go around them.
- **Styles.** Completion of `style={{...}}` fields and their values (`Align: "` offers `"start"`,
  `"center"` and the rest), with their docs on hover, from the style schema of the Giode version
  the project uses.
- **Mistakes** that `giode generate` would report, as you type: a misspelt field or value, an
  unknown tag, an unclosed element.
- **Go.** Completion, hover, go to definition, references and type errors for the Go in `.gox`
  files, from gopls.
- **Generate on save.** Saving `view.gox` writes `view_gox.go`, so the rest of the package and
  other tools see it.

## Requirements

- The [Giode CLI](https://giode.dev/docs/cli): the extension runs `giode lsp`. Set `giode.path`
  if it isn't on `PATH`.
- [gopls](https://go.dev/gopls), for the Go features. The Go extension installs it; the server
  looks on `PATH` and in `$(go env GOPATH)/bin`.

## Settings

| Setting | Default | |
| --- | --- | --- |
| `giode.path` | `giode` | The Giode CLI. |
| `giode.gopls` | (found) | The gopls to use; `off` for none. |
| `giode.generateOnSave` | `true` | Write `_gox.go` files on save. |
| `giode.trace.server` | `off` | Log the language server's messages. |

**Giode: Restart the language server** restarts it, after updating the CLI for example.
