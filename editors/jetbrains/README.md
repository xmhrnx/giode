# Giode for JetBrains IDEs

Support for [Giode](https://giode.dev)'s `.gox` view files in GoLand, IntelliJ IDEA and the
other JetBrains IDEs, 2025.2 or later.

- **Highlighting** of elements, tags and attributes, and the Go around them.
- **Styles.** Completion of `style={{...}}` fields and their values, with their docs, from the
  style schema of the Giode version the project uses.
- **Mistakes** that `giode generate` would report, as you type.
- **Go.** Completion, documentation, go to definition, references and errors for the Go in
  `.gox` files, from gopls.
- **Generate on save.** Saving `view.gox` writes `view_gox.go`.

It needs the [Giode CLI](https://giode.dev/docs/cli), whose `giode lsp` is the language server,
and [gopls](https://go.dev/gopls) for the Go features. Settings are in **Settings | Languages &
Frameworks | Giode**: where the CLI and gopls are, and whether to generate on save. The
language server's widget in the status bar shows it running and restarts it.

## Building

```sh
./gradlew buildPlugin      # build/distributions/giode-jetbrains-<version>.zip
./gradlew test             # highlighting and the server's command line, in GoLand
./gradlew verifyPlugin     # JetBrains' Plugin Verifier against recent GoLand versions
./gradlew runIde           # GoLand with the plugin, to try it
```

Install the zip with **Settings | Plugins | ⚙ | Install Plugin from Disk**.

The highlighting is a TextMate grammar, in `bundles/gox`. `grammar.js` writes it from VS Code's
gox grammar (`../vscode/syntaxes`) and Go's, so run `node grammar.js` (after `npm ci` in
`../vscode`) when the gox grammar changes. JetBrains IDEs before 2026 don't apply one grammar's
injections inside another's rules, so this grammar carries Go's rules itself.

Publishing to JetBrains Marketplace is the editors workflow's job: it runs
`./gradlew publishPlugin` with `JETBRAINS_MARKETPLACE_TOKEN` and, when set, signs with
`JETBRAINS_CERTIFICATE_CHAIN`, `JETBRAINS_PRIVATE_KEY` and `JETBRAINS_PRIVATE_KEY_PASSWORD`.
The first version has to be uploaded by hand on [plugins.jetbrains.com](https://plugins.jetbrains.com).
