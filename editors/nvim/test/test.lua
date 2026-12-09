local function fail(msg) io.stderr:write('FAIL: ' .. msg .. '\n'); vim.cmd('cquit 1') end
local buf = vim.api.nvim_get_current_buf()
if vim.bo.filetype ~= 'gox' then fail('filetype ' .. vim.bo.filetype) end
-- Tree-sitter highlighting.
local hl = vim.treesitter.highlighter.active[buf]
if not hl then fail('no tree-sitter highlighter') end
local function caps(row, col)
  local out = {}
  for _, c in ipairs(vim.treesitter.get_captures_at_pos(buf, row, col)) do table.insert(out, c.capture) end
  return table.concat(out, ' ')
end
local line = vim.api.nvim_buf_get_lines(buf, 7, 8, false)[1]
local function check(row, text, want)
  local l = vim.api.nvim_buf_get_lines(buf, row, row + 1, false)[1]
  local col = l:find(text, 1, true) - 1
  local c = caps(row, col)
  if not c:find(want, 1, true) then fail(('%q on line %d: %s lacks %s'):format(text, row + 1, c, want)) end
end
check(7, 'stack', 'tag')
check(7, 'style', 'tag.attribute')
check(7, 'Gap', 'property')
check(8, 'count', 'property')
print('treesitter: ok')
-- The language server.
local ok = vim.wait(30000, function() return #vim.lsp.get_active_clients({ bufnr = buf }) > 0 end, 100)
if not ok then fail('no client') end
local function request(method, row, text, delta)
  local l = vim.api.nvim_buf_get_lines(buf, row, row + 1, false)[1]
  local col = l:find(text, 1, true) - 1 + delta
  local params = { textDocument = vim.lsp.util.make_text_document_params(buf), position = { line = row, character = col } }
  local res
  vim.wait(60000, function()
    local r = vim.lsp.buf_request_sync(buf, method, params, 10000)
    for _, v in pairs(r or {}) do if v.result then res = v.result; return true end end
    return false
  end, 500)
  return res
end
local h = request('textDocument/hover', 8, 'c.count', 3)
if not h or not vim.inspect(h.contents):find('count int', 1, true) then fail('hover: ' .. vim.inspect(h)) end
print('hover: ok')
local list = request('textDocument/completion', 7, 'Align: "', 8)
local labels = {}
for _, it in ipairs(list and list.items or {}) do labels[it.label] = true end
if not labels['center'] then fail('completion: ' .. vim.inspect(list)) end
print('completion: ok')
vim.cmd('qall!')
