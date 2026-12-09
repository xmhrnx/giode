# Giode for Sublime Text

Support for [Giode](https://giode.dev)'s `.gox` view files in Sublime Text 4: a syntax that adds
elements to Sublime's Go syntax, and, with the [LSP](https://packagecontrol.io/packages/LSP)
package, the Giode CLI's language server (`giode lsp`) for style completion and checking and,
through gopls, Go completion, hover, definitions and errors.

The language server needs the [Giode CLI](https://giode.dev/docs/cli) on `PATH` and
[gopls](https://go.dev/gopls).

## Installing

1. Copy this folder to Sublime's `Packages` folder (**Preferences | Browse Packages**) as `Gox`.
2. Install the LSP package, then add the `giode` client from `LSP-giode.sublime-settings` to
   **Preferences | Package Settings | LSP | Settings**.

In `initializationOptions`, `gopls` names the gopls to use, or `"off"`, and
`"generateOnSave": false` stops saving `view.gox` from writing `view_gox.go`.

## Testing

`syntax_test_gox.gox` is a syntax test: with the folder installed, open it and run **Tools |
Build**. `test.sh` runs it on Linux with Sublime's command-line test runner.
