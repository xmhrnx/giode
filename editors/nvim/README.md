# Giode for Neovim

Support for [Giode](https://giode.dev)'s `.gox` view files in Neovim 0.9 or later: the `gox`
filetype, tree-sitter highlighting, indentation and folds over Go's, and the Giode CLI's
language server (`giode lsp`) for style completion and checking and, through gopls, Go
completion, hover, definitions and errors.

It needs the [Giode CLI](https://giode.dev/docs/cli) on `PATH` and [gopls](https://go.dev/gopls).

## Installing

The plugin is this folder. Put it on the runtime path, for example from a clone of Giode's
repository, in `init.lua`:

```lua
vim.opt.rtp:append(vim.fn.expand('~/src/giode/editors/nvim'))
```

or with lazy.nvim, `{ dir = '~/src/giode/editors/nvim' }`.

With [nvim-treesitter](https://github.com/nvim-treesitter/nvim-treesitter), install the parser
with `:TSInstall gox` (the plugin registers it, on nvim-treesitter's `master` and `main`
branches). Its queries inherit Go's, so install `go` too.

## Settings

All optional, before the first `.gox` file opens:

```lua
vim.g.giode = {
  path = 'giode',          -- the Giode CLI
  gopls = '',              -- the gopls to use; 'off' for none
  generateOnSave = true,   -- write view_gox.go when view.gox is saved
}
```

`vim.g.giode_lsp = false` stops the plugin starting the server, for nvim-lspconfig or your own
`vim.lsp.start` (`require('giode').config(buf)` returns the configuration).

## Testing

`../test/run.sh nvim` opens a small project and checks highlighting, hover and completion.
