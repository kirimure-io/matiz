-- Carregador de esquema de cores Matiz para Neovim
local M = {}

function M.load(variant)
  local palettes = require("matiz.palette")
  local highlights = require("matiz.highlights")
  local key = variant or "noite"
  local p = palettes[key] or palettes.noite

  if vim.g.colors_name then
    vim.cmd("hi clear")
  end
  if vim.fn.exists("syntax_on") == 1 then
    vim.cmd("syntax reset")
  end

  vim.o.termguicolors = true
  vim.o.background = p.appearance
  vim.g.colors_name = "matiz-" .. key

  for group, spec in pairs(highlights.build(p)) do
    vim.api.nvim_set_hl(0, group, spec)
  end
end

return M
