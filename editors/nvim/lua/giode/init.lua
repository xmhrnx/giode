-- Giode for Neovim: the language server for .gox files (giode lsp) and
-- the tree-sitter parser's registration with nvim-treesitter.
--
-- Settings, all optional, in vim.g.giode:
--   path            the Giode CLI (default "giode")
--   gopls           the gopls to use; "off" for none (default: found)
--   generateOnSave  write view_gox.go when view.gox is saved (default true)
-- Set vim.g.giode_lsp = false to leave starting the server to you.
local M = {}

local function settings()
  return vim.tbl_extend('keep', vim.g.giode or {}, { path = 'giode', generateOnSave = true })
end

local function root(buf)
  local name = vim.api.nvim_buf_get_name(buf)
  local found = vim.fs.find({ 'go.work', 'go.mod', '.git' }, { path = vim.fs.dirname(name), upward = true })[1]
  return found and vim.fs.dirname(found) or vim.fs.dirname(name)
end

-- config returns the client configuration for buf, for vim.lsp.start.
function M.config(buf)
  local s = settings()
  return {
    name = 'giode',
    cmd = { s.path, 'lsp' },
    root_dir = root(buf),
    init_options = { gopls = s.gopls or '', generateOnSave = s.generateOnSave },
  }
end

-- attach starts the server for buf, or attaches buf to the one running.
function M.attach(buf)
  if vim.g.giode_lsp == false then
    return
  end
  buf = buf == 0 and vim.api.nvim_get_current_buf() or buf
  local cfg = M.config(buf)
  if vim.fn.executable(cfg.cmd[1]) ~= 1 then
    vim.notify_once(
      'giode: ' .. cfg.cmd[1] .. " isn't on PATH; install the Giode CLI (https://giode.dev/docs/cli) or set vim.g.giode.path",
      vim.log.levels.WARN
    )
    return
  end
  vim.lsp.start(cfg, { bufnr = buf })
end

-- The parser lives in Giode's repository, in editors/tree-sitter-gox.
M.parser = {
  url = 'https://github.com/xmhrnx/giode',
  location = 'editors/tree-sitter-gox',
  branch = 'main',
}

-- register tells nvim-treesitter about the gox parser, on its master or
-- main branch, so :TSInstall gox works.
function M.register_parser()
  local ok, parsers = pcall(require, 'nvim-treesitter.parsers')
  if not ok then
    return
  end
  if type(parsers.get_parser_configs) == 'function' then
    -- master
    parsers.get_parser_configs().gox = {
      install_info = {
        url = M.parser.url,
        location = M.parser.location,
        branch = M.parser.branch,
        files = { 'src/parser.c' },
      },
      filetype = 'gox',
    }
  else
    -- main
    parsers.gox = {
      install_info = {
        url = M.parser.url,
        location = M.parser.location,
        branch = M.parser.branch,
      },
    }
  end
end

return M
