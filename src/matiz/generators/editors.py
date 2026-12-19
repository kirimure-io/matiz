"""Editor theme generators (Neovim, VS Code, Helix, Zed)."""

from __future__ import annotations

import json
from pathlib import Path

from ..color import hex_rgba, mix
from ..loader import Palette, Variant


def _write(path: Path, content: str) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content.rstrip() + "\n", encoding="utf-8")
    return path


def _neovim_palette_lua(palette: Palette) -> str:
    lines = [
        "-- Gerado por Matiz — não edite manualmente.",
        "local M = {}",
        "",
    ]
    for v in palette.ordered_variants:
        diff_add_bg = mix(v.bg, v.semantic["diff_add"], 0.14)
        diff_chg_bg = mix(v.bg, v.semantic["diff_change"], 0.14)
        diff_del_bg = mix(v.bg, v.semantic["diff_delete"], 0.14)
        diag_err_bg = mix(v.bg, v.semantic["error"], 0.12)
        diag_warn_bg = mix(v.bg, v.semantic["warn"], 0.12)
        diag_info_bg = mix(v.bg, v.semantic["info"], 0.12)
        diag_hint_bg = mix(v.bg, v.semantic["hint"], 0.12)
        lines.extend(
            [
                f"M.{v.key} = {{",
                f'  appearance = "{v.appearance}",',
                f'  bg = "{v.bg}",',
                f'  bg_alt = "{v.bg_alt}",',
                f'  bg_elevated = "{v.bg_elevated}",',
                f'  bg_hl = "{v.bg_hl}",',
                f'  bg_visual = "{v.bg_visual}",',
                f'  border = "{v.border}",',
                f'  border_accent = "{v.border_accent}",',
                f'  fg = "{v.fg}",',
                f'  fg_muted = "{v.fg_muted}",',
                f'  fg_subtle = "{v.fg_subtle}",',
                f'  fg_bright = "{v.fg_bright}",',
                f'  cursor = "{v.cursor}",',
                f'  cursor_text = "{v.cursor_text}",',
                f'  accent = "{v.ui["accent"]}",',
                f'  accent_warm = "{v.ui["accent_warm"]}",',
                f'  oceano = "{v.accents["oceano"]}",',
                f'  lagoa = "{v.accents["lagoa"]}",',
                f'  coqueiro = "{v.accents["coqueiro"]}",',
                f'  farol = "{v.accents["farol"]}",',
                f'  dende = "{v.accents["dende"]}",',
                f'  pitanga = "{v.accents["pitanga"]}",',
                f'  hibisco = "{v.accents["hibisco"]}",',
                f'  jacaranda = "{v.accents["jacaranda"]}",',
                f'  oceano_bright = "{v.accents_bright["oceano"]}",',
                f'  lagoa_bright = "{v.accents_bright["lagoa"]}",',
                f'  coqueiro_bright = "{v.accents_bright["coqueiro"]}",',
                f'  farol_bright = "{v.accents_bright["farol"]}",',
                f'  dende_bright = "{v.accents_bright["dende"]}",',
                f'  pitanga_bright = "{v.accents_bright["pitanga"]}",',
                f'  hibisco_bright = "{v.accents_bright["hibisco"]}",',
                f'  jacaranda_bright = "{v.accents_bright["jacaranda"]}",',
                f'  error = "{v.semantic["error"]}",',
                f'  warn = "{v.semantic["warn"]}",',
                f'  info = "{v.semantic["info"]}",',
                f'  hint = "{v.semantic["hint"]}",',
                f'  ok = "{v.semantic["ok"]}",',
                f'  diff_add_bg = "{diff_add_bg}",',
                f'  diff_chg_bg = "{diff_chg_bg}",',
                f'  diff_del_bg = "{diff_del_bg}",',
                f'  diag_err_bg = "{diag_err_bg}",',
                f'  diag_warn_bg = "{diag_warn_bg}",',
                f'  diag_info_bg = "{diag_info_bg}",',
                f'  diag_hint_bg = "{diag_hint_bg}",',
                "}",
                "",
            ]
        )
    lines.append("return M")
    return "\n".join(lines)


NEOVIM_INIT_LUA = """-- Carregador de esquema de cores Matiz para Neovim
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
"""

NEOVIM_HIGHLIGHTS_LUA = """-- Grupos de destaque do Matiz (Vim, Treesitter, LSP, GitSigns, Telescope)
local M = {}

function M.build(p)
  return {
    -- Core UI
    Normal = { fg = p.fg, bg = p.bg },
    NormalNC = { fg = p.fg_muted, bg = p.bg },
    NormalFloat = { fg = p.fg, bg = p.bg_alt },
    FloatBorder = { fg = p.border, bg = p.bg_alt },
    FloatTitle = { fg = p.oceano, bg = p.bg_alt, bold = true },
    Cursor = { fg = p.cursor_text, bg = p.cursor },
    CursorLine = { bg = p.bg_hl },
    CursorColumn = { bg = p.bg_hl },
    ColorColumn = { bg = p.bg_alt },
    LineNr = { fg = p.fg_subtle },
    CursorLineNr = { fg = p.farol, bold = true },
    SignColumn = { bg = p.bg },
    FoldColumn = { fg = p.fg_subtle, bg = p.bg },
    Folded = { fg = p.fg_muted, bg = p.bg_alt, italic = true },
    VertSplit = { fg = p.border },
    WinSeparator = { fg = p.border },
    StatusLine = { fg = p.fg, bg = p.bg_alt },
    StatusLineNC = { fg = p.fg_subtle, bg = p.bg_alt },
    TabLine = { fg = p.fg_muted, bg = p.bg_alt },
    TabLineFill = { bg = p.bg_alt },
    TabLineSel = { fg = p.cursor_text, bg = p.accent, bold = true },
    Pmenu = { fg = p.fg, bg = p.bg_alt },
    PmenuSel = { fg = p.fg_bright, bg = p.bg_visual, bold = true },
    PmenuSbar = { bg = p.bg_alt },
    PmenuThumb = { bg = p.border },
    Visual = { bg = p.bg_visual },
    Search = { fg = p.cursor_text, bg = p.accent_warm },
    IncSearch = { fg = p.cursor_text, bg = p.dende, bold = true },
    MatchParen = { fg = p.farol, bg = p.bg_visual, bold = true },
    Directory = { fg = p.oceano, bold = true },
    Title = { fg = p.oceano, bold = true },
    ErrorMsg = { fg = p.error, bold = true },
    WarningMsg = { fg = p.warn, bold = true },
    MoreMsg = { fg = p.coqueiro },
    NonText = { fg = p.fg_subtle },
    Whitespace = { fg = p.border },

    -- Syntax
    Comment = { fg = p.fg_subtle, italic = true },
    Constant = { fg = p.dende },
    String = { fg = p.coqueiro },
    Character = { fg = p.coqueiro },
    Number = { fg = p.dende },
    Boolean = { fg = p.dende, bold = true },
    Float = { fg = p.dende },
    Identifier = { fg = p.fg },
    Function = { fg = p.oceano },
    Statement = { fg = p.hibisco },
    Conditional = { fg = p.hibisco },
    Repeat = { fg = p.hibisco },
    Label = { fg = p.farol },
    Operator = { fg = p.lagoa },
    Keyword = { fg = p.hibisco },
    Exception = { fg = p.pitanga },
    PreProc = { fg = p.jacaranda },
    Include = { fg = p.jacaranda },
    Define = { fg = p.jacaranda },
    Macro = { fg = p.jacaranda },
    Type = { fg = p.farol },
    StorageClass = { fg = p.hibisco },
    Structure = { fg = p.farol },
    Typedef = { fg = p.farol },
    Special = { fg = p.lagoa },
    SpecialChar = { fg = p.dende },
    Delimiter = { fg = p.fg_muted },
    Underlined = { fg = p.oceano, underline = true },
    Todo = { fg = p.cursor_text, bg = p.farol, bold = true },
    Error = { fg = p.error, bold = true },

    -- Diff & GitSigns
    DiffAdd = { bg = p.diff_add_bg },
    DiffChange = { bg = p.diff_chg_bg },
    DiffDelete = { fg = p.pitanga, bg = p.diff_del_bg },
    DiffText = { bg = p.bg_visual, bold = true },
    GitSignsAdd = { fg = p.ok },
    GitSignsChange = { fg = p.warn },
    GitSignsDelete = { fg = p.error },

    -- LSP Diagnostics
    DiagnosticError = { fg = p.error },
    DiagnosticWarn = { fg = p.warn },
    DiagnosticInfo = { fg = p.info },
    DiagnosticHint = { fg = p.hint },
    DiagnosticOk = { fg = p.ok },
    DiagnosticVirtualTextError = { fg = p.error, bg = p.diag_err_bg },
    DiagnosticVirtualTextWarn = { fg = p.warn, bg = p.diag_warn_bg },
    DiagnosticVirtualTextInfo = { fg = p.info, bg = p.diag_info_bg },
    DiagnosticVirtualTextHint = { fg = p.hint, bg = p.diag_hint_bg },
    DiagnosticUnderlineError = { sp = p.error, undercurl = true },
    DiagnosticUnderlineWarn = { sp = p.warn, undercurl = true },
    DiagnosticUnderlineInfo = { sp = p.info, undercurl = true },
    DiagnosticUnderlineHint = { sp = p.hint, undercurl = true },

    -- Treesitter
    ["@comment"] = { link = "Comment" },
    ["@keyword"] = { fg = p.hibisco },
    ["@keyword.function"] = { fg = p.hibisco },
    ["@keyword.return"] = { fg = p.hibisco },
    ["@function"] = { fg = p.oceano },
    ["@function.builtin"] = { fg = p.lagoa },
    ["@method"] = { fg = p.oceano },
    ["@variable"] = { fg = p.fg },
    ["@variable.builtin"] = { fg = p.pitanga },
    ["@variable.parameter"] = { fg = p.fg_muted, italic = true },
    ["@property"] = { fg = p.lagoa },
    ["@field"] = { fg = p.lagoa },
    ["@type"] = { fg = p.farol },
    ["@type.builtin"] = { fg = p.farol },
    ["@string"] = { fg = p.coqueiro },
    ["@string.escape"] = { fg = p.dende },
    ["@number"] = { fg = p.dende },
    ["@boolean"] = { fg = p.dende, bold = true },
    ["@constant"] = { fg = p.dende },
    ["@constant.builtin"] = { fg = p.jacaranda },
    ["@operator"] = { fg = p.lagoa },
    ["@punctuation.delimiter"] = { fg = p.fg_muted },
    ["@punctuation.bracket"] = { fg = p.fg_muted },
    ["@tag"] = { fg = p.oceano },
    ["@tag.attribute"] = { fg = p.farol },
    ["@tag.delimiter"] = { fg = p.fg_subtle },
    ["@markup.heading"] = { fg = p.oceano, bold = true },
    ["@markup.link.url"] = { fg = p.lagoa, underline = true },
    ["@markup.raw"] = { fg = p.coqueiro },

    -- Telescope
    TelescopeNormal = { fg = p.fg, bg = p.bg_alt },
    TelescopeBorder = { fg = p.border, bg = p.bg_alt },
    TelescopePromptBorder = { fg = p.accent, bg = p.bg_alt },
    TelescopeSelection = { fg = p.fg_bright, bg = p.bg_visual, bold = true },
    TelescopeMatching = { fg = p.farol, bold = true },
  }
end

return M
"""


def _vscode_theme(v: Variant) -> dict:
    a = v.accents
    ab = v.accents_bright
    return {
        "name": v.display_name,
        "type": v.appearance,
        "semanticHighlighting": True,
        "colors": {
            "focusBorder": v.ui["accent"],
            "foreground": v.fg,
            "descriptionForeground": v.fg_muted,
            "errorForeground": v.semantic["error"],
            "selection.background": hex_rgba(v.bg_visual, 0.90),
            "editor.background": v.bg,
            "editor.foreground": v.fg,
            "editor.lineHighlightBackground": v.bg_hl,
            "editor.selectionBackground": v.bg_visual,
            "editor.inactiveSelectionBackground": hex_rgba(v.bg_visual, 0.60),
            "editor.findMatchBackground": hex_rgba(v.ui["accent_warm"], 0.35),
            "editor.findMatchHighlightBackground": hex_rgba(v.ui["accent_warm"], 0.20),
            "editorCursor.foreground": v.cursor,
            "editorLineNumber.foreground": v.fg_subtle,
            "editorLineNumber.activeForeground": a["farol"],
            "editorIndentGuide.background1": v.border,
            "editorGroup.border": v.border,
            "editorWidget.background": v.bg_alt,
            "editorWidget.border": v.border,
            "editorGutter.addedBackground": v.semantic["diff_add"],
            "editorGutter.modifiedBackground": v.semantic["diff_change"],
            "editorGutter.deletedBackground": v.semantic["diff_delete"],
            "sideBar.background": v.bg_alt,
            "sideBar.foreground": v.fg_muted,
            "sideBar.border": v.border,
            "sideBarTitle.foreground": v.fg,
            "activityBar.background": v.bg_alt,
            "activityBar.foreground": v.fg,
            "activityBar.inactiveForeground": v.fg_subtle,
            "activityBar.border": v.border,
            "activityBarBadge.background": v.ui["accent"],
            "activityBarBadge.foreground": v.cursor_text,
            "statusBar.background": v.bg_alt,
            "statusBar.foreground": v.fg_muted,
            "statusBar.border": v.border,
            "statusBar.noFolderBackground": v.bg_alt,
            "titleBar.activeBackground": v.bg_alt,
            "titleBar.activeForeground": v.fg,
            "titleBar.border": v.border,
            "tab.activeBackground": v.bg,
            "tab.activeForeground": v.fg,
            "tab.inactiveBackground": v.bg_alt,
            "tab.inactiveForeground": v.fg_subtle,
            "tab.border": v.border,
            "tab.activeBorderTop": v.ui["accent_warm"],
            "editorGroupHeader.tabsBackground": v.bg_alt,
            "panel.background": v.bg_alt,
            "panel.border": v.border,
            "list.activeSelectionBackground": v.bg_visual,
            "list.activeSelectionForeground": v.fg_bright,
            "list.hoverBackground": v.bg_hl,
            "input.background": v.bg_elevated,
            "input.foreground": v.fg,
            "input.border": v.border,
            "button.background": v.ui["accent"],
            "button.foreground": v.cursor_text,
            "terminal.background": v.bg,
            "terminal.foreground": v.fg,
            "terminalCursor.foreground": v.cursor,
            "terminal.ansiBlack": v.ansi["black"],
            "terminal.ansiRed": v.ansi["red"],
            "terminal.ansiGreen": v.ansi["green"],
            "terminal.ansiYellow": v.ansi["yellow"],
            "terminal.ansiBlue": v.ansi["blue"],
            "terminal.ansiMagenta": v.ansi["magenta"],
            "terminal.ansiCyan": v.ansi["cyan"],
            "terminal.ansiWhite": v.ansi["white"],
            "terminal.ansiBrightBlack": v.ansi["bright_black"],
            "terminal.ansiBrightRed": v.ansi["bright_red"],
            "terminal.ansiBrightGreen": v.ansi["bright_green"],
            "terminal.ansiBrightYellow": v.ansi["bright_yellow"],
            "terminal.ansiBrightBlue": v.ansi["bright_blue"],
            "terminal.ansiBrightMagenta": v.ansi["bright_magenta"],
            "terminal.ansiBrightCyan": v.ansi["bright_cyan"],
            "terminal.ansiBrightWhite": v.ansi["bright_white"],
            "gitDecoration.addedResourceForeground": v.semantic["diff_add"],
            "gitDecoration.modifiedResourceForeground": v.semantic["diff_change"],
            "gitDecoration.deletedResourceForeground": v.semantic["diff_delete"],
            "gitDecoration.untrackedResourceForeground": a["lagoa"],
        },
        "semanticTokenColors": {
            "variable": v.fg,
            "parameter": {"foreground": v.fg_muted, "italic": True},
            "property": a["lagoa"],
            "function": a["oceano"],
            "method": a["oceano"],
            "type": a["farol"],
            "class": a["farol"],
            "interface": a["lagoa"],
            "enum": a["farol"],
            "keyword": a["hibisco"],
            "string": a["coqueiro"],
            "number": a["dende"],
            "comment": {"foreground": v.fg_subtle, "italic": True},
            "macro": a["jacaranda"],
        },
        "tokenColors": [
            {
                "name": "Comments",
                "scope": ["comment", "punctuation.definition.comment"],
                "settings": {"foreground": v.fg_subtle, "fontStyle": "italic"},
            },
            {
                "name": "Strings",
                "scope": ["string", "string.quoted", "string.template"],
                "settings": {"foreground": a["coqueiro"]},
            },
            {
                "name": "Escape & Regex",
                "scope": ["constant.character.escape", "string.regexp"],
                "settings": {"foreground": a["dende"]},
            },
            {
                "name": "Numbers & Constants",
                "scope": ["constant.numeric", "constant.language", "constant.other"],
                "settings": {"foreground": a["dende"]},
            },
            {
                "name": "Keywords & Storage",
                "scope": ["keyword", "storage.type", "storage.modifier"],
                "settings": {"foreground": a["hibisco"]},
            },
            {
                "name": "Operators",
                "scope": ["keyword.operator"],
                "settings": {"foreground": a["lagoa"]},
            },
            {
                "name": "Functions & Methods",
                "scope": ["entity.name.function", "support.function"],
                "settings": {"foreground": a["oceano"]},
            },
            {
                "name": "Types & Classes",
                "scope": ["entity.name.type", "entity.name.class", "support.type", "support.class"],
                "settings": {"foreground": a["farol"]},
            },
            {
                "name": "Preprocessor & Imports",
                "scope": ["meta.preprocessor", "keyword.control.import", "entity.name.namespace"],
                "settings": {"foreground": a["jacaranda"]},
            },
            {
                "name": "HTML/XML Tags",
                "scope": ["entity.name.tag"],
                "settings": {"foreground": a["oceano"]},
            },
            {
                "name": "Attributes & Properties",
                "scope": ["entity.other.attribute-name", "variable.other.property"],
                "settings": {"foreground": a["lagoa"]},
            },
            {
                "name": "Variables (Builtin)",
                "scope": ["variable.language"],
                "settings": {"foreground": a["pitanga"], "fontStyle": "italic"},
            },
            {
                "name": "Markup Headings",
                "scope": ["markup.heading", "entity.name.section"],
                "settings": {"foreground": a["oceano"], "fontStyle": "bold"},
            },
            {
                "name": "Markup Links",
                "scope": ["markup.underline.link"],
                "settings": {"foreground": ab["lagoa"]},
            },
            {
                "name": "Invalid",
                "scope": ["invalid", "invalid.illegal"],
                "settings": {"foreground": v.semantic["error"], "fontStyle": "underline"},
            },
        ],
    }


def _vscode_package_json(palette: Palette) -> dict:
    return {
        "name": "matiz",
        "displayName": "Matiz",
        "description": palette.meta["description"],
        "version": palette.meta["version"],
        "publisher": "kirimure",
        "license": palette.meta["license"],
        "engines": {"vscode": "^1.85.0"},
        "categories": ["Themes"],
        "keywords": ["salvador", "bahia", "solarized", "oled", "costeiro", "circadiano"],
        "contributes": {
            "themes": [
                {
                    "label": v.display_name,
                    "uiTheme": "vs-dark" if v.is_dark else "vs",
                    "path": f"./themes/{v.slug}-color-theme.json",
                }
                for v in palette.ordered_variants
            ]
        },
    }


def _helix(v: Variant) -> str:
    a = v.accents
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            f"# Horário: {v.time_of_day} | Ajustado para OLED",
            "",
            f'"attribute" = "{a["lagoa"]}"',
            f'"comment" = {{ fg = "{v.fg_subtle}", modifiers = ["italic"] }}',
            f'"constant" = "{a["dende"]}"',
            f'"constant.builtin" = "{a["jacaranda"]}"',
            f'"constant.character.escape" = "{a["dende"]}"',
            f'"constructor" = "{a["farol"]}"',
            f'"function" = "{a["oceano"]}"',
            f'"function.builtin" = "{a["lagoa"]}"',
            f'"function.macro" = "{a["jacaranda"]}"',
            f'"keyword" = "{a["hibisco"]}"',
            f'"label" = "{a["farol"]}"',
            f'"namespace" = "{a["jacaranda"]}"',
            f'"operator" = "{a["lagoa"]}"',
            f'"punctuation" = "{v.fg_muted}"',
            f'"special" = "{a["lagoa"]}"',
            f'"string" = "{a["coqueiro"]}"',
            f'"string.regexp" = "{a["dende"]}"',
            f'"tag" = "{a["oceano"]}"',
            f'"type" = "{a["farol"]}"',
            f'"variable" = "{v.fg}"',
            f'"variable.builtin" = "{a["pitanga"]}"',
            f'"variable.other.member" = "{a["lagoa"]}"',
            f'"variable.parameter" = {{ fg = "{v.fg_muted}", modifiers = ["italic"] }}',
            "",
            f'"markup.heading" = {{ fg = "{a["oceano"]}", modifiers = ["bold"] }}',
            f'"markup.link.url" = {{ fg = "{a["lagoa"]}", modifiers = ["underlined"] }}',
            f'"markup.raw" = "{a["coqueiro"]}"',
            f'"diff.plus" = "{v.semantic["diff_add"]}"',
            f'"diff.delta" = "{v.semantic["diff_change"]}"',
            f'"diff.minus" = "{v.semantic["diff_delete"]}"',
            "",
            f'"ui.background" = {{ bg = "{v.bg}" }}',
            f'"ui.cursor" = {{ fg = "{v.cursor_text}", bg = "{v.cursor}" }}',
            f'"ui.cursorline.primary" = {{ bg = "{v.bg_hl}" }}',
            f'"ui.linenr" = "{v.fg_subtle}"',
            f'"ui.linenr.selected" = {{ fg = "{a["farol"]}", modifiers = ["bold"] }}',
            f'"ui.menu" = {{ fg = "{v.fg}", bg = "{v.bg_alt}" }}',
            f'"ui.menu.selected" = {{ fg = "{v.fg_bright}", bg = "{v.bg_visual}", modifiers = ["bold"] }}',
            f'"ui.popup" = {{ fg = "{v.fg}", bg = "{v.bg_alt}" }}',
            f'"ui.selection" = {{ bg = "{v.bg_visual}" }}',
            f'"ui.statusline" = {{ fg = "{v.fg}", bg = "{v.bg_alt}" }}',
            f'"ui.statusline.inactive" = {{ fg = "{v.fg_subtle}", bg = "{v.bg_alt}" }}',
            f'"ui.text" = "{v.fg}"',
            f'"ui.text.focus" = "{v.fg_bright}"',
            f'"ui.window" = "{v.border}"',
            f'"error" = "{v.semantic["error"]}"',
            f'"warning" = "{v.semantic["warn"]}"',
            f'"info" = "{v.semantic["info"]}"',
            f'"hint" = "{v.semantic["hint"]}"',
            f'"diagnostic.error" = {{ underline = {{ color = "{v.semantic["error"]}", style = "curl" }} }}',
            f'"diagnostic.warning" = {{ underline = {{ color = "{v.semantic["warn"]}", style = "curl" }} }}',
        ]
    )


def _zed_family(palette: Palette) -> dict:
    themes = []
    for v in palette.ordered_variants:
        a = v.accents
        themes.append(
            {
                "name": v.display_name,
                "appearance": v.appearance,
                "style": {
                    "border": v.border,
                    "border.variant": v.border,
                    "border.focused": v.ui["accent"],
                    "border.selected": v.ui["accent_warm"],
                    "elevated_surface.background": v.bg_elevated,
                    "surface.background": v.bg_alt,
                    "background": v.bg,
                    "element.background": v.bg_alt,
                    "element.hover": v.bg_hl,
                    "element.selected": v.bg_visual,
                    "text": v.fg,
                    "text.muted": v.fg_muted,
                    "text.placeholder": v.fg_subtle,
                    "text.accent": v.ui["accent"],
                    "editor.background": v.bg,
                    "editor.foreground": v.fg,
                    "editor.gutter.background": v.bg,
                    "editor.line_number": v.fg_subtle,
                    "editor.active_line_number": a["farol"],
                    "editor.active_line.background": v.bg_hl,
                    "editor.highlighted_line.background": v.bg_hl,
                    "status_bar.background": v.bg_alt,
                    "title_bar.background": v.bg_alt,
                    "tab_bar.background": v.bg_alt,
                    "tab.inactive_background": v.bg_alt,
                    "tab.active_background": v.bg,
                    "panel.background": v.bg_alt,
                    "terminal.background": v.bg,
                    "terminal.foreground": v.fg,
                    "terminal.ansi.black": v.ansi["black"],
                    "terminal.ansi.red": v.ansi["red"],
                    "terminal.ansi.green": v.ansi["green"],
                    "terminal.ansi.yellow": v.ansi["yellow"],
                    "terminal.ansi.blue": v.ansi["blue"],
                    "terminal.ansi.magenta": v.ansi["magenta"],
                    "terminal.ansi.cyan": v.ansi["cyan"],
                    "terminal.ansi.white": v.ansi["white"],
                    "terminal.ansi.bright_black": v.ansi["bright_black"],
                    "terminal.ansi.bright_red": v.ansi["bright_red"],
                    "terminal.ansi.bright_green": v.ansi["bright_green"],
                    "terminal.ansi.bright_yellow": v.ansi["bright_yellow"],
                    "terminal.ansi.bright_blue": v.ansi["bright_blue"],
                    "terminal.ansi.bright_magenta": v.ansi["bright_magenta"],
                    "terminal.ansi.bright_cyan": v.ansi["bright_cyan"],
                    "terminal.ansi.bright_white": v.ansi["bright_white"],
                    "error": v.semantic["error"],
                    "warning": v.semantic["warn"],
                    "info": v.semantic["info"],
                    "hint": v.semantic["hint"],
                    "created": v.semantic["diff_add"],
                    "modified": v.semantic["diff_change"],
                    "deleted": v.semantic["diff_delete"],
                    "syntax": {
                        "attribute": {"color": a["lagoa"]},
                        "boolean": {"color": a["dende"], "font_weight": 700},
                        "comment": {"color": v.fg_subtle, "font_style": "italic"},
                        "constant": {"color": a["dende"]},
                        "constructor": {"color": a["farol"]},
                        "function": {"color": a["oceano"]},
                        "keyword": {"color": a["hibisco"]},
                        "number": {"color": a["dende"]},
                        "operator": {"color": a["lagoa"]},
                        "property": {"color": a["lagoa"]},
                        "punctuation": {"color": v.fg_muted},
                        "string": {"color": a["coqueiro"]},
                        "string.escape": {"color": a["dende"]},
                        "tag": {"color": a["oceano"]},
                        "type": {"color": a["farol"]},
                        "variable": {"color": v.fg},
                        "variable.special": {"color": a["pitanga"]},
                    },
                },
            }
        )
    return {
        "$schema": "https://zed.dev/schema/themes/v0.2.0.json",
        "name": palette.meta["name"],
        "author": palette.meta["author"],
        "themes": themes,
    }


def generate(palette: Palette, out_dir: Path) -> list[Path]:
    written: list[Path] = []

    # Neovim plugin
    nvim = out_dir / "neovim"
    written.append(_write(nvim / "lua" / "matiz" / "palette.lua", _neovim_palette_lua(palette)))
    written.append(_write(nvim / "lua" / "matiz" / "init.lua", NEOVIM_INIT_LUA))
    written.append(_write(nvim / "lua" / "matiz" / "highlights.lua", NEOVIM_HIGHLIGHTS_LUA))
    for v in palette.ordered_variants:
        written.append(
            _write(
                nvim / "colors" / f"matiz-{v.key}.lua",
                f'require("matiz").load("{v.key}")',
            )
        )

    # VS Code extension
    vsc = out_dir / "vscode"
    written.append(
        _write(vsc / "package.json", json.dumps(_vscode_package_json(palette), indent=2))
    )
    for v in palette.ordered_variants:
        written.append(
            _write(
                vsc / "themes" / f"{v.slug}-color-theme.json",
                json.dumps(_vscode_theme(v), indent=2),
            )
        )

    # Helix
    for v in palette.ordered_variants:
        written.append(
            _write(out_dir / "helix" / f"matiz_{v.key}.toml", _helix(v))
        )

    # Zed (single family file)
    written.append(
        _write(out_dir / "zed" / "matiz.json", json.dumps(_zed_family(palette), indent=2))
    )

    return written
