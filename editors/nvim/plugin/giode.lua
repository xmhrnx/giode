if vim.g.loaded_giode then
  return
end
vim.g.loaded_giode = true

local giode = require('giode')
giode.register_parser()
-- nvim-treesitter's main branch reads parser registrations on this event.
vim.api.nvim_create_autocmd('User', { pattern = 'TSUpdate', callback = giode.register_parser })
