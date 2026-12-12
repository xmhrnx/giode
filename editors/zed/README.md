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

## Prebuilt extension

Open [Build editor extension](https://github.com/xmhrnx/giode/actions/workflows/build-editor.yml)
and select **Run workflow → zed**. Download `giode-zed` from the run’s **Artifacts** section
and unzip it to get `giode-zed.tar.gz`. The archive includes the compiled Rust extension,
the GOX grammar, the manifest and the language files. No local Rust compiler is needed.

For a manual install, remove any existing Giode dev extension through Zed first so you
do not write into a symlink to your source checkout. Quit Zed, then extract the archive
into a new `giode` folder under Zed’s installed extensions directory.

| OS | Default destination |
| --- | --- |
| macOS | `~/Library/Application Support/Zed/extensions/installed/giode` |
| Linux | `~/.local/share/zed/extensions/installed/giode` |
| Windows | `%LOCALAPPDATA%\Zed\extensions\installed\giode` |

Check that `extension.toml`, `extension.wasm`, `grammars/` and `languages/` are directly
inside `giode`. Restart Zed and open a `.gox` file. **Install Dev Extension** builds
from source and is only needed for the development setup below.

## Building from source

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
