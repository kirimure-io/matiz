package generators

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

func neovimPaletteLua(p *palette.Palette) string {
	lines := []string{
		"-- Gerado por Matiz — não edite manualmente.",
		"local M = {}",
		"",
	}
	for _, v := range p.OrderedVariants() {
		lines = append(lines,
			fmt.Sprintf("M.%s = {", v.Key),
			fmt.Sprintf(`  appearance = "%s",`, v.Appearance),
			fmt.Sprintf(`  bg = "%s",`, v.BG()),
			fmt.Sprintf(`  bg_alt = "%s",`, v.BGAlt()),
			fmt.Sprintf(`  bg_elevated = "%s",`, v.BGElevated()),
			fmt.Sprintf(`  bg_hl = "%s",`, v.BGHL()),
			fmt.Sprintf(`  bg_visual = "%s",`, v.BGVisual()),
			fmt.Sprintf(`  border = "%s",`, v.Border()),
			fmt.Sprintf(`  border_accent = "%s",`, v.BorderAccent()),
			fmt.Sprintf(`  fg = "%s",`, v.FG()),
			fmt.Sprintf(`  fg_muted = "%s",`, v.FGMuted()),
			fmt.Sprintf(`  fg_subtle = "%s",`, v.FGSubtle()),
			fmt.Sprintf(`  fg_bright = "%s",`, v.FGBright()),
			fmt.Sprintf(`  cursor = "%s",`, v.Cursor()),
			fmt.Sprintf(`  cursor_text = "%s",`, v.CursorText()),
			fmt.Sprintf(`  accent = "%s",`, v.UI["accent"]),
			fmt.Sprintf(`  accent_warm = "%s",`, v.UI["accent_warm"]),
			fmt.Sprintf(`  oceano = "%s",`, v.Accents["oceano"]),
			fmt.Sprintf(`  lagoa = "%s",`, v.Accents["lagoa"]),
			fmt.Sprintf(`  coqueiro = "%s",`, v.Accents["coqueiro"]),
			fmt.Sprintf(`  farol = "%s",`, v.Accents["farol"]),
			fmt.Sprintf(`  dende = "%s",`, v.Accents["dende"]),
			fmt.Sprintf(`  pitanga = "%s",`, v.Accents["pitanga"]),
			fmt.Sprintf(`  hibisco = "%s",`, v.Accents["hibisco"]),
			fmt.Sprintf(`  jacaranda = "%s",`, v.Accents["jacaranda"]),
			fmt.Sprintf(`  oceano_bright = "%s",`, v.AccentsBright["oceano"]),
			fmt.Sprintf(`  lagoa_bright = "%s",`, v.AccentsBright["lagoa"]),
			fmt.Sprintf(`  coqueiro_bright = "%s",`, v.AccentsBright["coqueiro"]),
			fmt.Sprintf(`  farol_bright = "%s",`, v.AccentsBright["farol"]),
			fmt.Sprintf(`  dende_bright = "%s",`, v.AccentsBright["dende"]),
			fmt.Sprintf(`  pitanga_bright = "%s",`, v.AccentsBright["pitanga"]),
			fmt.Sprintf(`  hibisco_bright = "%s",`, v.AccentsBright["hibisco"]),
			fmt.Sprintf(`  jacaranda_bright = "%s",`, v.AccentsBright["jacaranda"]),
			fmt.Sprintf(`  error = "%s",`, v.Semantic["error"]),
			fmt.Sprintf(`  warn = "%s",`, v.Semantic["warn"]),
			fmt.Sprintf(`  info = "%s",`, v.Semantic["info"]),
			fmt.Sprintf(`  hint = "%s",`, v.Semantic["hint"]),
			fmt.Sprintf(`  ok = "%s",`, v.Semantic["ok"]),
			fmt.Sprintf(`  diff_add_bg = "%s",`, color.Mix(v.BG(), v.Semantic["diff_add"], 0.14)),
			fmt.Sprintf(`  diff_chg_bg = "%s",`, color.Mix(v.BG(), v.Semantic["diff_change"], 0.14)),
			fmt.Sprintf(`  diff_del_bg = "%s",`, color.Mix(v.BG(), v.Semantic["diff_delete"], 0.14)),
			fmt.Sprintf(`  diag_err_bg = "%s",`, color.Mix(v.BG(), v.Semantic["error"], 0.12)),
			fmt.Sprintf(`  diag_warn_bg = "%s",`, color.Mix(v.BG(), v.Semantic["warn"], 0.12)),
			fmt.Sprintf(`  diag_info_bg = "%s",`, color.Mix(v.BG(), v.Semantic["info"], 0.12)),
			fmt.Sprintf(`  diag_hint_bg = "%s",`, color.Mix(v.BG(), v.Semantic["hint"], 0.12)),
			"}",
			"",
		)
	}
	lines = append(lines, "return M")
	return strings.Join(lines, "\n")
}

const neovimInitLua = `-- Carregador de esquema de cores Matiz para Neovim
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

return M`

const neovimHighlightsLua = `-- Grupos de destaque do Matiz (Vim, Treesitter, LSP, GitSigns, Telescope)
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

    -- Treesitter (distribuição rica das 8 cores tropicais + bright)
    ["@comment"] = { link = "Comment" },
    ["@comment.documentation"] = { fg = p.fg_subtle, italic = true },
    ["@comment.todo"] = { fg = p.cursor_text, bg = p.farol, bold = true },
    ["@comment.note"] = { fg = p.cursor_text, bg = p.lagoa, bold = true },
    ["@comment.warning"] = { fg = p.cursor_text, bg = p.dende, bold = true },
    ["@comment.error"] = { fg = p.cursor_text, bg = p.pitanga, bold = true },

    ["@keyword"] = { fg = p.hibisco },
    ["@keyword.function"] = { fg = p.hibisco, bold = true },
    ["@keyword.return"] = { fg = p.pitanga },
    ["@keyword.exception"] = { fg = p.pitanga, bold = true },
    ["@keyword.import"] = { fg = p.jacaranda },
    ["@keyword.conditional"] = { fg = p.hibisco_bright },
    ["@keyword.repeat"] = { fg = p.hibisco_bright },
    ["@keyword.operator"] = { fg = p.lagoa },
    ["@keyword.type"] = { fg = p.farol },

    ["@module"] = { fg = p.jacaranda },
    ["@namespace"] = { fg = p.jacaranda },
    ["@label"] = { fg = p.farol_bright },
    ["@attribute"] = { fg = p.jacaranda_bright },

    ["@function"] = { fg = p.oceano },
    ["@function.call"] = { fg = p.oceano_bright },
    ["@function.builtin"] = { fg = p.lagoa_bright },
    ["@function.macro"] = { fg = p.jacaranda_bright },
    ["@function.method"] = { fg = p.oceano },
    ["@function.method.call"] = { fg = p.oceano_bright },
    ["@method"] = { fg = p.oceano },
    ["@constructor"] = { fg = p.farol_bright },

    ["@variable"] = { fg = p.fg },
    ["@variable.builtin"] = { fg = p.pitanga, italic = true },
    ["@variable.parameter"] = { fg = p.fg_muted, italic = true },
    ["@variable.member"] = { fg = p.lagoa },
    ["@property"] = { fg = p.lagoa },
    ["@field"] = { fg = p.lagoa },

    ["@type"] = { fg = p.farol },
    ["@type.builtin"] = { fg = p.farol_bright },
    ["@type.qualifier"] = { fg = p.hibisco },

    ["@string"] = { fg = p.coqueiro },
    ["@string.documentation"] = { fg = p.coqueiro_bright, italic = true },
    ["@string.regexp"] = { fg = p.dende_bright },
    ["@string.escape"] = { fg = p.dende },
    ["@string.special.url"] = { fg = p.lagoa, underline = true },
    ["@character"] = { fg = p.coqueiro_bright },

    ["@number"] = { fg = p.dende },
    ["@number.float"] = { fg = p.dende_bright },
    ["@boolean"] = { fg = p.pitanga_bright, bold = true },
    ["@constant"] = { fg = p.dende },
    ["@constant.builtin"] = { fg = p.jacaranda, bold = true },

    ["@operator"] = { fg = p.lagoa },
    ["@punctuation.delimiter"] = { fg = p.fg_subtle },
    ["@punctuation.bracket"] = { fg = p.fg_muted },
    ["@punctuation.special"] = { fg = p.dende },

    ["@tag"] = { fg = p.oceano },
    ["@tag.attribute"] = { fg = p.farol },
    ["@tag.delimiter"] = { fg = p.fg_subtle },
    ["@markup.heading"] = { fg = p.oceano, bold = true },
    ["@markup.link.url"] = { fg = p.lagoa, underline = true },
    ["@markup.raw"] = { fg = p.coqueiro },

    -- LSP Semantic Tokens
    ["@lsp.type.class"] = { link = "@type" },
    ["@lsp.type.decorator"] = { link = "@attribute" },
    ["@lsp.type.enum"] = { fg = p.farol_bright },
    ["@lsp.type.enumMember"] = { fg = p.dende },
    ["@lsp.type.function"] = { link = "@function" },
    ["@lsp.type.interface"] = { fg = p.lagoa_bright },
    ["@lsp.type.macro"] = { link = "@function.macro" },
    ["@lsp.type.method"] = { link = "@function.method" },
    ["@lsp.type.namespace"] = { link = "@module" },
    ["@lsp.type.parameter"] = { link = "@variable.parameter" },
    ["@lsp.type.property"] = { link = "@property" },
    ["@lsp.type.struct"] = { link = "@type" },
    ["@lsp.type.type"] = { link = "@type" },
    ["@lsp.type.typeParameter"] = { fg = p.farol_bright, italic = true },
    ["@lsp.type.variable"] = { link = "@variable" },
    ["@lsp.mod.readonly"] = { fg = p.dende },
    ["@lsp.mod.deprecated"] = { strikethrough = true },

    -- Telescope
    TelescopeNormal = { fg = p.fg, bg = p.bg_alt },
    TelescopeBorder = { fg = p.border, bg = p.bg_alt },
    TelescopePromptBorder = { fg = p.accent, bg = p.bg_alt },
    TelescopeSelection = { fg = p.fg_bright, bg = p.bg_visual, bold = true },
    TelescopeMatching = { fg = p.farol, bold = true },
  }
end

return M`

func vscodeTheme(v *palette.Variant) map[string]any {
	a := v.Accents
	ab := v.AccentsBright
	return map[string]any{
		"name":                 v.DisplayName(),
		"type":                 v.Appearance,
		"semanticHighlighting": true,
		"colors": map[string]string{
			"focusBorder":                            v.UI["accent"],
			"foreground":                             v.FG(),
			"descriptionForeground":                  v.FGMuted(),
			"errorForeground":                        v.Semantic["error"],
			"selection.background":                   color.HexRGBA(v.BGVisual(), 0.90),
			"editor.background":                      v.BG(),
			"editor.foreground":                      v.FG(),
			"editor.lineHighlightBackground":         v.BGHL(),
			"editor.selectionBackground":             v.BGVisual(),
			"editor.inactiveSelectionBackground":     color.HexRGBA(v.BGVisual(), 0.60),
			"editor.findMatchBackground":             color.HexRGBA(v.UI["accent_warm"], 0.35),
			"editor.findMatchHighlightBackground":    color.HexRGBA(v.UI["accent_warm"], 0.20),
			"editorCursor.foreground":                v.Cursor(),
			"editorLineNumber.foreground":            v.FGSubtle(),
			"editorLineNumber.activeForeground":      a["farol"],
			"editorIndentGuide.background1":          v.Border(),
			"editorGroup.border":                     v.Border(),
			"editorWidget.background":                v.BGAlt(),
			"editorWidget.border":                    v.Border(),
			"editorGutter.addedBackground":           v.Semantic["diff_add"],
			"editorGutter.modifiedBackground":        v.Semantic["diff_change"],
			"editorGutter.deletedBackground":         v.Semantic["diff_delete"],
			"sideBar.background":                     v.BGAlt(),
			"sideBar.foreground":                     v.FGMuted(),
			"sideBar.border":                         v.Border(),
			"sideBarTitle.foreground":                v.FG(),
			"activityBar.background":                 v.BGAlt(),
			"activityBar.foreground":                 v.FG(),
			"activityBar.inactiveForeground":         v.FGSubtle(),
			"activityBar.border":                     v.Border(),
			"activityBarBadge.background":            v.UI["accent"],
			"activityBarBadge.foreground":            v.CursorText(),
			"statusBar.background":                   v.BGAlt(),
			"statusBar.foreground":                   v.FGMuted(),
			"statusBar.border":                       v.Border(),
			"statusBar.noFolderBackground":           v.BGAlt(),
			"titleBar.activeBackground":              v.BGAlt(),
			"titleBar.activeForeground":              v.FG(),
			"titleBar.border":                        v.Border(),
			"tab.activeBackground":                   v.BG(),
			"tab.activeForeground":                   v.FG(),
			"tab.inactiveBackground":                 v.BGAlt(),
			"tab.inactiveForeground":                 v.FGSubtle(),
			"tab.border":                             v.Border(),
			"tab.activeBorderTop":                    v.UI["accent_warm"],
			"editorGroupHeader.tabsBackground":       v.BGAlt(),
			"panel.background":                       v.BGAlt(),
			"panel.border":                           v.Border(),
			"list.activeSelectionBackground":         v.BGVisual(),
			"list.activeSelectionForeground":         v.FGBright(),
			"list.hoverBackground":                   v.BGHL(),
			"input.background":                       v.BGElevated(),
			"input.foreground":                       v.FG(),
			"input.border":                           v.Border(),
			"button.background":                      v.UI["accent"],
			"button.foreground":                      v.CursorText(),
			"terminal.background":                    v.BG(),
			"terminal.foreground":                    v.FG(),
			"terminalCursor.foreground":              v.Cursor(),
			"terminal.ansiBlack":                     v.ANSI["black"],
			"terminal.ansiRed":                       v.ANSI["red"],
			"terminal.ansiGreen":                     v.ANSI["green"],
			"terminal.ansiYellow":                    v.ANSI["yellow"],
			"terminal.ansiBlue":                      v.ANSI["blue"],
			"terminal.ansiMagenta":                   v.ANSI["magenta"],
			"terminal.ansiCyan":                      v.ANSI["cyan"],
			"terminal.ansiWhite":                     v.ANSI["white"],
			"terminal.ansiBrightBlack":               v.ANSI["bright_black"],
			"terminal.ansiBrightRed":                 v.ANSI["bright_red"],
			"terminal.ansiBrightGreen":               v.ANSI["bright_green"],
			"terminal.ansiBrightYellow":              v.ANSI["bright_yellow"],
			"terminal.ansiBrightBlue":                v.ANSI["bright_blue"],
			"terminal.ansiBrightMagenta":             v.ANSI["bright_magenta"],
			"terminal.ansiBrightCyan":                v.ANSI["bright_cyan"],
			"terminal.ansiBrightWhite":               v.ANSI["bright_white"],
			"gitDecoration.addedResourceForeground":  v.Semantic["diff_add"],
			"gitDecoration.modifiedResourceForeground": v.Semantic["diff_change"],
			"gitDecoration.deletedResourceForeground":  v.Semantic["diff_delete"],
			"gitDecoration.untrackedResourceForeground": a["lagoa"],
		},
		"semanticTokenColors": map[string]any{
			"variable":  v.FG(),
			"parameter": map[string]any{"foreground": v.FGMuted(), "italic": true},
			"property":  a["lagoa"],
			"function":  a["oceano"],
			"method":    a["oceano"],
			"type":      a["farol"],
			"class":     a["farol"],
			"interface": a["lagoa"],
			"enum":      a["farol"],
			"keyword":   a["hibisco"],
			"string":    a["coqueiro"],
			"number":    a["dende"],
			"comment":   map[string]any{"foreground": v.FGSubtle(), "italic": true},
			"macro":     a["jacaranda"],
		},
		"tokenColors": []map[string]any{
			{"name": "Comments", "scope": []string{"comment", "punctuation.definition.comment"}, "settings": map[string]string{"foreground": v.FGSubtle(), "fontStyle": "italic"}},
			{"name": "Strings", "scope": []string{"string", "string.quoted", "string.template"}, "settings": map[string]string{"foreground": a["coqueiro"]}},
			{"name": "Escape & Regex", "scope": []string{"constant.character.escape", "string.regexp"}, "settings": map[string]string{"foreground": a["dende"]}},
			{"name": "Numbers & Constants", "scope": []string{"constant.numeric", "constant.language", "constant.other"}, "settings": map[string]string{"foreground": a["dende"]}},
			{"name": "Keywords & Storage", "scope": []string{"keyword", "storage.type", "storage.modifier"}, "settings": map[string]string{"foreground": a["hibisco"]}},
			{"name": "Operators", "scope": []string{"keyword.operator"}, "settings": map[string]string{"foreground": a["lagoa"]}},
			{"name": "Functions & Methods", "scope": []string{"entity.name.function", "support.function"}, "settings": map[string]string{"foreground": a["oceano"]}},
			{"name": "Types & Classes", "scope": []string{"entity.name.type", "entity.name.class", "support.type", "support.class"}, "settings": map[string]string{"foreground": a["farol"]}},
			{"name": "Preprocessor & Imports", "scope": []string{"meta.preprocessor", "keyword.control.import", "entity.name.namespace"}, "settings": map[string]string{"foreground": a["jacaranda"]}},
			{"name": "HTML/XML Tags", "scope": []string{"entity.name.tag"}, "settings": map[string]string{"foreground": a["oceano"]}},
			{"name": "Attributes & Properties", "scope": []string{"entity.other.attribute-name", "variable.other.property"}, "settings": map[string]string{"foreground": a["lagoa"]}},
			{"name": "Variables (Builtin)", "scope": []string{"variable.language"}, "settings": map[string]string{"foreground": a["pitanga"], "fontStyle": "italic"}},
			{"name": "Markup Headings", "scope": []string{"markup.heading", "entity.name.section"}, "settings": map[string]string{"foreground": a["oceano"], "fontStyle": "bold"}},
			{"name": "Markup Links", "scope": []string{"markup.underline.link"}, "settings": map[string]string{"foreground": ab["lagoa"]}},
			{"name": "Invalid", "scope": []string{"invalid", "invalid.illegal"}, "settings": map[string]string{"foreground": v.Semantic["error"], "fontStyle": "underline"}},
		},
	}
}

func vscodePackageJSON(p *palette.Palette) map[string]any {
	themes := make([]map[string]string, 0, len(palette.VariantOrder))
	for _, v := range p.OrderedVariants() {
		uiTheme := "vs"
		if v.IsDark() {
			uiTheme = "vs-dark"
		}
		themes = append(themes, map[string]string{
			"label":   v.DisplayName(),
			"uiTheme": uiTheme,
			"path":    fmt.Sprintf("./themes/%s-color-theme.json", v.Slug()),
		})
	}
	return map[string]any{
		"name":        "matiz",
		"displayName": "Matiz",
		"description": p.Meta["description"],
		"version":     p.Meta["version"],
		"publisher":   "kirimure",
		"license":     p.Meta["license"],
		"engines":     map[string]string{"vscode": "^1.85.0"},
		"categories":  []string{"Themes"},
		"keywords":    []string{"salvador", "bahia", "solarized", "oled", "costeiro", "circadiano"},
		"contributes": map[string]any{"themes": themes},
	}
}

func helix(v *palette.Variant) string {
	a := v.Accents
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Ajustado para OLED", v.TimeOfDay),
		"",
		fmt.Sprintf(`"attribute" = "%s"`, a["lagoa"]),
		fmt.Sprintf(`"comment" = { fg = "%s", modifiers = ["italic"] }`, v.FGSubtle()),
		fmt.Sprintf(`"constant" = "%s"`, a["dende"]),
		fmt.Sprintf(`"constant.builtin" = "%s"`, a["jacaranda"]),
		fmt.Sprintf(`"constant.character.escape" = "%s"`, a["dende"]),
		fmt.Sprintf(`"constructor" = "%s"`, a["farol"]),
		fmt.Sprintf(`"function" = "%s"`, a["oceano"]),
		fmt.Sprintf(`"function.builtin" = "%s"`, a["lagoa"]),
		fmt.Sprintf(`"function.macro" = "%s"`, a["jacaranda"]),
		fmt.Sprintf(`"keyword" = "%s"`, a["hibisco"]),
		fmt.Sprintf(`"label" = "%s"`, a["farol"]),
		fmt.Sprintf(`"namespace" = "%s"`, a["jacaranda"]),
		fmt.Sprintf(`"operator" = "%s"`, a["lagoa"]),
		fmt.Sprintf(`"punctuation" = "%s"`, v.FGMuted()),
		fmt.Sprintf(`"special" = "%s"`, a["lagoa"]),
		fmt.Sprintf(`"string" = "%s"`, a["coqueiro"]),
		fmt.Sprintf(`"string.regexp" = "%s"`, a["dende"]),
		fmt.Sprintf(`"tag" = "%s"`, a["oceano"]),
		fmt.Sprintf(`"type" = "%s"`, a["farol"]),
		fmt.Sprintf(`"variable" = "%s"`, v.FG()),
		fmt.Sprintf(`"variable.builtin" = "%s"`, a["pitanga"]),
		fmt.Sprintf(`"variable.other.member" = "%s"`, a["lagoa"]),
		fmt.Sprintf(`"variable.parameter" = { fg = "%s", modifiers = ["italic"] }`, v.FGMuted()),
		"",
		fmt.Sprintf(`"markup.heading" = { fg = "%s", modifiers = ["bold"] }`, a["oceano"]),
		fmt.Sprintf(`"markup.link.url" = { fg = "%s", modifiers = ["underlined"] }`, a["lagoa"]),
		fmt.Sprintf(`"markup.raw" = "%s"`, a["coqueiro"]),
		fmt.Sprintf(`"diff.plus" = "%s"`, v.Semantic["diff_add"]),
		fmt.Sprintf(`"diff.delta" = "%s"`, v.Semantic["diff_change"]),
		fmt.Sprintf(`"diff.minus" = "%s"`, v.Semantic["diff_delete"]),
		"",
		fmt.Sprintf(`"ui.background" = { bg = "%s" }`, v.BG()),
		fmt.Sprintf(`"ui.cursor" = { fg = "%s", bg = "%s" }`, v.CursorText(), v.Cursor()),
		fmt.Sprintf(`"ui.cursorline.primary" = { bg = "%s" }`, v.BGHL()),
		fmt.Sprintf(`"ui.linenr" = "%s"`, v.FGSubtle()),
		fmt.Sprintf(`"ui.linenr.selected" = { fg = "%s", modifiers = ["bold"] }`, a["farol"]),
		fmt.Sprintf(`"ui.menu" = { fg = "%s", bg = "%s" }`, v.FG(), v.BGAlt()),
		fmt.Sprintf(`"ui.menu.selected" = { fg = "%s", bg = "%s", modifiers = ["bold"] }`, v.FGBright(), v.BGVisual()),
		fmt.Sprintf(`"ui.popup" = { fg = "%s", bg = "%s" }`, v.FG(), v.BGAlt()),
		fmt.Sprintf(`"ui.selection" = { bg = "%s" }`, v.BGVisual()),
		fmt.Sprintf(`"ui.statusline" = { fg = "%s", bg = "%s" }`, v.FG(), v.BGAlt()),
		fmt.Sprintf(`"ui.statusline.inactive" = { fg = "%s", bg = "%s" }`, v.FGSubtle(), v.BGAlt()),
		fmt.Sprintf(`"ui.text" = "%s"`, v.FG()),
		fmt.Sprintf(`"ui.text.focus" = "%s"`, v.FGBright()),
		fmt.Sprintf(`"ui.window" = "%s"`, v.Border()),
		fmt.Sprintf(`"error" = "%s"`, v.Semantic["error"]),
		fmt.Sprintf(`"warning" = "%s"`, v.Semantic["warn"]),
		fmt.Sprintf(`"info" = "%s"`, v.Semantic["info"]),
		fmt.Sprintf(`"hint" = "%s"`, v.Semantic["hint"]),
		fmt.Sprintf(`"diagnostic.error" = { underline = { color = "%s", style = "curl" } }`, v.Semantic["error"]),
		fmt.Sprintf(`"diagnostic.warning" = { underline = { color = "%s", style = "curl" } }`, v.Semantic["warn"]),
	}, "\n")
}

func zedFamily(p *palette.Palette) map[string]any {
	themes := make([]map[string]any, 0, len(palette.VariantOrder))
	for _, v := range p.OrderedVariants() {
		a := v.Accents
		themes = append(themes, map[string]any{
			"name":       v.DisplayName(),
			"appearance": v.Appearance,
			"style": map[string]any{
				"border":                               v.Border(),
				"border.variant":                       v.Border(),
				"border.focused":                       v.UI["accent"],
				"border.selected":                      v.UI["accent_warm"],
				"elevated_surface.background":          v.BGElevated(),
				"surface.background":                   v.BGAlt(),
				"background":                           v.BG(),
				"element.background":                   v.BGAlt(),
				"element.hover":                        v.BGHL(),
				"element.selected":                     v.BGVisual(),
				"text":                                 v.FG(),
				"text.muted":                           v.FGMuted(),
				"text.placeholder":                     v.FGSubtle(),
				"text.accent":                          v.UI["accent"],
				"editor.background":                    v.BG(),
				"editor.foreground":                    v.FG(),
				"editor.gutter.background":             v.BG(),
				"editor.line_number":                   v.FGSubtle(),
				"editor.active_line_number":            a["farol"],
				"editor.active_line.background":        v.BGHL(),
				"editor.highlighted_line.background":   v.BGHL(),
				"status_bar.background":                v.BGAlt(),
				"title_bar.background":                 v.BGAlt(),
				"tab_bar.background":                   v.BGAlt(),
				"tab.inactive_background":              v.BGAlt(),
				"tab.active_background":                v.BG(),
				"panel.background":                     v.BGAlt(),
				"terminal.background":                  v.BG(),
				"terminal.foreground":                  v.FG(),
				"terminal.ansi.black":                  v.ANSI["black"],
				"terminal.ansi.red":                    v.ANSI["red"],
				"terminal.ansi.green":                  v.ANSI["green"],
				"terminal.ansi.yellow":                 v.ANSI["yellow"],
				"terminal.ansi.blue":                   v.ANSI["blue"],
				"terminal.ansi.magenta":                v.ANSI["magenta"],
				"terminal.ansi.cyan":                   v.ANSI["cyan"],
				"terminal.ansi.white":                  v.ANSI["white"],
				"terminal.ansi.bright_black":           v.ANSI["bright_black"],
				"terminal.ansi.bright_red":             v.ANSI["bright_red"],
				"terminal.ansi.bright_green":           v.ANSI["bright_green"],
				"terminal.ansi.bright_yellow":          v.ANSI["bright_yellow"],
				"terminal.ansi.bright_blue":            v.ANSI["bright_blue"],
				"terminal.ansi.bright_magenta":         v.ANSI["bright_magenta"],
				"terminal.ansi.bright_cyan":            v.ANSI["bright_cyan"],
				"terminal.ansi.bright_white":           v.ANSI["bright_white"],
				"error":                                v.Semantic["error"],
				"warning":                              v.Semantic["warn"],
				"info":                                 v.Semantic["info"],
				"hint":                                 v.Semantic["hint"],
				"created":                              v.Semantic["diff_add"],
				"modified":                             v.Semantic["diff_change"],
				"deleted":                              v.Semantic["diff_delete"],
				"syntax": map[string]any{
					"attribute":        map[string]any{"color": a["lagoa"]},
					"boolean":          map[string]any{"color": a["dende"], "font_weight": 700},
					"comment":          map[string]any{"color": v.FGSubtle(), "font_style": "italic"},
					"constant":         map[string]any{"color": a["dende"]},
					"constructor":      map[string]any{"color": a["farol"]},
					"function":         map[string]any{"color": a["oceano"]},
					"keyword":          map[string]any{"color": a["hibisco"]},
					"number":           map[string]any{"color": a["dende"]},
					"operator":         map[string]any{"color": a["lagoa"]},
					"property":         map[string]any{"color": a["lagoa"]},
					"punctuation":      map[string]any{"color": v.FGMuted()},
					"string":           map[string]any{"color": a["coqueiro"]},
					"string.escape":    map[string]any{"color": a["dende"]},
					"tag":              map[string]any{"color": a["oceano"]},
					"type":             map[string]any{"color": a["farol"]},
					"variable":         map[string]any{"color": v.FG()},
					"variable.special": map[string]any{"color": a["pitanga"]},
				},
			},
		})
	}
	return map[string]any{
		"$schema": "https://zed.dev/schema/themes/v0.2.0.json",
		"name":    p.Meta["name"],
		"author":  p.Meta["author"],
		"themes":  themes,
	}
}

func marshalPretty(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func generateEditors(p *palette.Palette) ([]GeneratedFile, error) {
	var files []GeneratedFile
	files = append(files,
		makeFile("themes/editors/neovim/lua/matiz/palette.lua", neovimPaletteLua(p), false),
		makeFile("themes/editors/neovim/lua/matiz/init.lua", neovimInitLua, false),
		makeFile("themes/editors/neovim/lua/matiz/highlights.lua", neovimHighlightsLua, false),
	)
	for _, v := range p.OrderedVariants() {
		files = append(files,
			makeFile("themes/editors/neovim/colors/"+v.Slug()+".lua", fmt.Sprintf(`require("matiz").load("%s")`, v.Key), false),
		)
	}
	pkgJSON, err := marshalPretty(vscodePackageJSON(p))
	if err != nil {
		return nil, err
	}
	files = append(files, makeFile("themes/editors/vscode/package.json", pkgJSON, false))
	for _, v := range p.OrderedVariants() {
		thJSON, err := marshalPretty(vscodeTheme(v))
		if err != nil {
			return nil, err
		}
		files = append(files, makeFile("themes/editors/vscode/themes/"+v.Slug()+"-color-theme.json", thJSON, false))
		files = append(files, makeFile("themes/editors/helix/matiz_"+v.Key+".toml", helix(v), false))
	}
	zedJSON, err := marshalPretty(zedFamily(p))
	if err != nil {
		return nil, err
	}
	files = append(files, makeFile("themes/editors/zed/matiz.json", zedJSON, false))
	return files, nil
}
