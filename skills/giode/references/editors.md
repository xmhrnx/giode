# Editors

Giode has extensions for [`.gox` files](gox.md) in VS Code, the JetBrains IDEs, Zed, Neovim,
Helix, Sublime Text and Emacs. Each highlights elements in Go expressions and runs the
Giode CLI's language server, `giode lsp`, which gives every editor the same features:

- **Styles.** Completion of `style={{...}}` fields and their values: `Align: "` offers
  `"start"`, `"center"` and the rest, each with its doc. The values come from the style schema of
  the Giode version the project uses, so they match it after an upgrade.
- **Formatting.** Use your editor’s Format Document command with an updated `giode lsp`. The same formatter is available as `giode fmt` on the command line.
- **Tags and attributes.** Completion and docs for element names and their attributes. For custom components, the language server suggests named parameters and exported struct fields for functions, receiver methods and function fields in Go and GOX.
- **GOX diagnostics.** The editor flags misspelled style fields and values, mismatched
  closing tags and unclosed elements as you type. Go type errors, including undefined
  component functions, come from gopls.
- **Go.** Completion, hover, go to definition, references, signature help and type errors for
  the Go in `.gox` files, from gopls, which the server runs on the generated code and maps back
  to the `.gox` file.

All of them need the [Giode CLI](cli/index.md) and [gopls](https://go.dev/gopls)
(`go install golang.org/x/tools/gopls@latest`; the Go extensions of VS Code and GoLand's own
setup usually have it already). The server finds gopls on `PATH` or in `$(go env GOPATH)/bin`.

## Highlighting GOX expressions

Built-in tags such as `<Button>` and `<button>` share the same highlighting.
A selector such as `<giode.Input.Text/>` is highlighted as a Go component.
Event handlers are Go expressions inside attribute braces, so a function literal
can use the same completion and navigation as the surrounding Go code.

```gox tab="GOX"
actions := []giode.Element{
	<Button onClick={func() { save() }}>Save</Button>,
	<giode.Input.Text placeholder="Email" />,
}
```
```go tab="Go"
actions := []giode.Element{
	giode.Button("Save").OnClick(func() { save() }),
	giode.Input.Text("Email"),
}
```

Elements can also appear inside arguments and attributes, for example
`<v.Pane content={wrap(<Text>Ready</Text>)} />`. After updating the Neovim,
Helix or Emacs extension, rebuild its GOX parser with the command for your
editor below to pick up selector-chain highlighting.

## Installing

| Editor | |
| --- | --- |
| VS Code, Cursor, VSCodium | Install **Giode** from the Extensions view (Visual Studio Marketplace, or Open VSX). |
| GoLand, IntelliJ IDEA and the other JetBrains IDEs, 2025.2 or later | Install **Giode** from **Settings \| Plugins \| Marketplace**. |
| Zed | Use the [prebuilt extension](https://github.com/xmhrnx/giode/blob/main/editors/zed/README.md#prebuilt-extension), or clone Giode and choose **Extensions → Install Dev Extension** with [`editors/zed`](https://github.com/xmhrnx/giode/tree/main/editors/zed). |
| Neovim 0.9 or later | Add [`editors/nvim`](https://github.com/xmhrnx/giode/tree/main/editors/nvim) to the runtime path; with nvim-treesitter, `:TSInstall gox`. |
| Helix | Add [`editors/helix`](https://github.com/xmhrnx/giode/tree/main/editors/helix)'s `languages.toml` and queries to your configuration, then `hx --grammar fetch && hx --grammar build`. |
| Sublime Text 4 | Copy [`editors/sublime`](https://github.com/xmhrnx/giode/tree/main/editors/sublime) to `Packages/Gox`, and add its client to the LSP package's settings. |
| Emacs 29 or later | `(package-vc-install '(gox-mode :url "https://github.com/xmhrnx/giode" :lisp-dir "editors/emacs"))`, then `M-x gox-install-grammar` and `M-x eglot`. |

Each folder's README in [`editors/`](https://github.com/xmhrnx/giode/tree/main/editors) has the
details.

## Build an extension

In [Build editor extension](https://github.com/xmhrnx/giode/actions/workflows/build-editor.yml),
choose **Run workflow** and select one editor. This manual workflow builds a package
without publishing it. Download the artifact from the run summary within seven days
and unzip it once.

| Editor | Package | Install |
| --- | --- | --- |
| Zed | `giode-zed.tar.gz` | [Unpack the prebuilt extension](https://github.com/xmhrnx/giode/blob/main/editors/zed/README.md#prebuilt-extension) to use Zed without compiling Rust locally. |
| VS Code | `giode.vsix` | **Extensions → Install from VSIX** |
| JetBrains | `giode-jetbrains.zip` | **Settings → Plugins → Install Plugin from Disk** |

## Settings

Every extension has the same two settings, under its own names:

| | VS Code | Default |
| --- | --- | --- |
| The Giode CLI | `giode.path` | `giode` on `PATH` |
| The gopls to use; `off` runs none | `giode.gopls` | found |

Other editors can pass `{"gopls": ""}` as an initialization option. The CLI also accepts `--gopls path`. Its `--log file` option records every message between the
editor, the server and gopls, to see what goes wrong.

## Other editors

Any editor with a language server client can use `giode lsp`: start it on standard input and
output for files ending in `.gox`, with the language id `gox`. For highlighting, the
tree-sitter grammar is in
[`editors/tree-sitter-gox`](https://github.com/xmhrnx/giode/tree/main/editors/tree-sitter-gox)
and the TextMate grammar in
[`editors/vscode/syntaxes`](https://github.com/xmhrnx/giode/tree/main/editors/vscode/syntaxes).
