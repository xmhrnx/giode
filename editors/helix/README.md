# Giode for Helix

Support for [Giode](https://giode.dev)'s `.gox` view files in [Helix](https://helix-editor.com):
highlighting, indentation and text objects from the gox tree-sitter grammar over Go's, and the
Giode CLI's language server (`giode lsp`) for style completion and checking and, through gopls,
Go completion, hover, definitions and errors.

It needs the [Giode CLI](https://giode.dev/docs/cli) on `PATH` and [gopls](https://go.dev/gopls).

## Installing

1. Add `languages.toml` to `~/.config/helix/languages.toml` (or a project's
   `.helix/languages.toml`).
2. Copy `runtime/queries/gox` to `~/.config/helix/runtime/queries/gox`.
3. Fetch and build the grammar:

   ```sh
   hx --grammar fetch && hx --grammar build
   ```

`hx --health gox` shows what Helix found. To give the server options, uncomment the `config`
line in `[language-server.giode]`: `gopls` names the gopls to use, or `"off"`, and
`generateOnSave = false` stops saving `view.gox` from writing `view_gox.go`.

`test.sh` does all of this in a temporary configuration and checks the result.
