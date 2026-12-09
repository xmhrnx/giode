# Giode for Zed

Support for [Giode](https://giode.dev)'s `.gox` view files in [Zed](https://zed.dev):
highlighting, outline and indentation from the gox tree-sitter grammar, and the Giode CLI's
language server (`giode lsp`) for document formatting, style completion and checking and, through gopls, Go
completion, hover, definitions and errors.

It needs the [Giode CLI](https://giode.dev/docs/cli) on `PATH` and [gopls](https://go.dev/gopls).

## Settings

In Zed's `settings.json`:

```json
{
  "lsp": {
    "giode": {
      "binary": { "path": "/path/to/giode", "arguments": ["lsp"] },
      "initialization_options": { "gopls": "" }
    }
  }
}
```

All optional: `binary.path` when `giode` isn't on `PATH`; `gopls` names the gopls to use, or
`"off"`.

## Trying it

Install Rust through rustup. In Zed, choose **Extensions → Install Dev Extension** and
select `editors/zed`. Current Zed builds the extension for `wasm32-wasip2` and fetches the
grammar. If Zed cannot install the Rust target, run `rustup target add wasm32-wasip2` and
try again.

## Publishing

Zed's extensions are listed in [zed-industries/extensions](https://github.com/zed-industries/extensions).
A pull request there adds Giode's repository as a submodule and, in `extensions.toml`:

```toml
[giode]
submodule = "extensions/giode"
path = "editors/zed"
version = "0.1.0"
```

Later versions: raise `version` here and in `extension.toml`, and send a pull request moving the
submodule to the new commit. `extension.toml` names the grammar's commit (`rev`), so a grammar
change needs that commit there too.
