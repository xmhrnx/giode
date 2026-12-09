# Editors

Giode has extensions for [`.gox` files](gox.md) in VS Code, the JetBrains IDEs, Zed, Neovim,
Helix, Sublime Text and Emacs. Each highlights the elements and the Go around them and runs the
Giode CLI's language server, `giode lsp`, which gives every editor the same features:

- **Styles.** Completion of `style={{...}}` fields and their values: `Align: "` offers
  `"start"`, `"center"` and the rest, each with its doc. The values come from the style schema of
  the Giode version the project uses, so they match it after an upgrade.
- **Tags and attributes.** Completion and docs for element names and their attributes.
- **Mistakes** that `giode generate` would report, as you type: a misspelt field or value, an
  unknown tag, an unclosed element.
- **Go.** Completion, hover, go to definition, references, signature help and type errors for
  the Go in `.gox` files, from gopls, which the server runs on the generated code and maps back
  to the `.gox` file.
- **Generate on save.** Saving `view.gox` writes `view_gox.go`, so the rest of the package,
  `go build` and other tools see the change.

All of them need the [Giode CLI](cli/index.md) and [gopls](https://go.dev/gopls)
(`go install golang.org/x/tools/gopls@latest`; the Go extensions of VS Code and GoLand's own
setup usually have it already). The server finds gopls on `PATH` or in `$(go env GOPATH)/bin`.

## Installing

| Editor | |
| --- | --- |
| VS Code, Cursor, VSCodium | Install **Giode** from the Extensions view (Visual Studio Marketplace, or Open VSX). |
| GoLand, IntelliJ IDEA and the other JetBrains IDEs, 2025.2 or later | Install **Giode** from **Settings \| Plugins \| Marketplace**. |
| Zed | Install **Giode** from **Extensions**. |
| Neovim 0.9 or later | Add [`editors/nvim`](https://github.com/xmhrnx/giode/tree/main/editors/nvim) to the runtime path; with nvim-treesitter, `:TSInstall gox`. |
| Helix | Add [`editors/helix`](https://github.com/xmhrnx/giode/tree/main/editors/helix)'s `languages.toml` and queries to your configuration, then `hx --grammar fetch && hx --grammar build`. |
| Sublime Text 4 | Copy [`editors/sublime`](https://github.com/xmhrnx/giode/tree/main/editors/sublime) to `Packages/Gox`, and add its client to the LSP package's settings. |
| Emacs 29 or later | `(package-vc-install '(gox-mode :url "https://github.com/xmhrnx/giode" :lisp-dir "editors/emacs"))`, then `M-x gox-install-grammar` and `M-x eglot`. |

Each folder's README in [`editors/`](https://github.com/xmhrnx/giode/tree/main/editors) has the
details.

## Settings

Every extension has the same three settings, under its own names:

| | VS Code | Default |
| --- | --- | --- |
| The Giode CLI | `giode.path` | `giode` on `PATH` |
| The gopls to use; `off` runs none | `giode.gopls` | found |
| Write `_gox.go` files on save | `giode.generateOnSave` | on |

Other editors pass the last two to the server as initialization options,
`{"gopls": "", "generateOnSave": true}`, and `giode lsp` takes them as flags too:
`--gopls path` and `--no-generate-on-save`. `--log file` records every message between the
editor, the server and gopls, to see what goes wrong.

## Other editors

Any editor with a language server client can use `giode lsp`: start it on standard input and
output for files ending in `.gox`, with the language id `gox`. For highlighting, the
tree-sitter grammar is in
[`editors/tree-sitter-gox`](https://github.com/xmhrnx/giode/tree/main/editors/tree-sitter-gox)
and the TextMate grammar in
[`editors/vscode/syntaxes`](https://github.com/xmhrnx/giode/tree/main/editors/vscode/syntaxes).
