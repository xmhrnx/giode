# Editors

Support for Giode's `.gox` view files ([gox](../docs/gox.md)) in editors. Every editor gets the
same features from the Giode CLI's language server, `giode lsp`: completion and docs for tags,
attributes and `style={{...}}` values from the project's style schema, GOX diagnostics as you type,
Go completion, hover, definitions, references and errors through
gopls. Highlighting comes from each editor's own grammar
format.

| Editor | Folder | Highlighting | Installed from |
| --- | --- | --- | --- |
| Visual Studio Code, Cursor, VSCodium | [vscode](vscode) | TextMate | Visual Studio Marketplace, Open VSX |
| GoLand, IntelliJ IDEA and other JetBrains IDEs | [jetbrains](jetbrains) | TextMate | JetBrains Marketplace |
| Zed | [zed](zed) | tree-sitter | Install Dev Extension |
| Neovim | [nvim](nvim) | tree-sitter | this folder |
| Helix | [helix](helix) | tree-sitter | this folder |
| Sublime Text | [sublime](sublime) | sublime-syntax | this folder |
| Emacs | [emacs](emacs) | tree-sitter | `package-vc-install` |

Each folder's README says how to install and set it up. They all need the
[Giode CLI](https://giode.dev/docs/cli) and [gopls](https://go.dev/gopls).

[tree-sitter-gox](tree-sitter-gox) is the tree-sitter grammar Zed, Neovim, Helix and Emacs use:
tree-sitter-go's, with elements where an expression can be.

## Build one extension

Open [Build editor extension](https://github.com/xmhrnx/giode/actions/workflows/build-editor.yml)
and select **Run workflow**. Choose `zed` (default), `vscode` or `jetbrains`.
The workflow builds only that package. It runs on demand, requires no marketplace tokens
and keeps the downloadable artifact for seven days.

| Target | Package in the artifact | Install |
| --- | --- | --- |
| `zed` | `giode-zed.tar.gz` | [Prebuilt extension and GOX grammar](zed/README.md#prebuilt-extension) |
| `vscode` | `giode.vsix` | **Extensions → Install from VSIX** |
| `jetbrains` | `giode-jetbrains.zip` | **Settings → Plugins → Install Plugin from Disk** |

## Tests and releases

The Editors workflow (`.github/workflows/editors.yml`) runs by hand, from **Actions | Editors |
Run workflow**. It runs the editor tests and packages Zed, VS Code and JetBrains as artifacts.
The **publish** and **version** inputs apply to VS Code and JetBrains only. Zed's extension is published with a pull request to
zed-industries/extensions (see [zed](zed)); the rest are installed from this repository.

To run the tests here:

| | |
| --- | --- |
| tree-sitter-gox | `npm ci && npx tree-sitter test` |
| VS Code | `npm ci && npm test && npm run test:e2e` (the last under `xvfb-run` on Linux) |
| JetBrains | `./gradlew test verifyPlugin` |
| Zed | `cargo build --target wasm32-wasip2` |
| Neovim, Emacs | `test/run.sh nvim`, `test/run.sh emacs` |
| Helix, Sublime Text | `helix/test.sh`, `sublime/test.sh` |
