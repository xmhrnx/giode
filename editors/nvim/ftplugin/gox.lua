-- Giode's .gox files: Go with JSX-like elements.
if vim.b.did_ftplugin then
  return
end
vim.b.did_ftplugin = true

vim.bo.commentstring = '// %s'
vim.bo.comments = 's1:/*,mb:*,ex:*/,://'
vim.bo.expandtab = false
vim.bo.tabstop = 4
vim.bo.shiftwidth = 4
vim.b.undo_ftplugin = 'setl commentstring< comments< expandtab< tabstop< shiftwidth<'

-- Highlighting, once the gox parser is installed (:TSInstall gox).
if vim.g.giode_treesitter ~= false then
  pcall(vim.treesitter.start)
end

require('giode').attach(0)
