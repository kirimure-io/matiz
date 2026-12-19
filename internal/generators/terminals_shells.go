package generators

import (
	"fmt"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

// windowsTerminal gera o esquema JSON para o Windows Terminal.
func windowsTerminal(v *palette.Variant) map[string]any {
	a := v.ANSI
	return map[string]any{
		"name":                v.DisplayName(),
		"background":          v.BG(),
		"foreground":          v.FG(),
		"cursorColor":         v.Cursor(),
		"selectionBackground": v.BGVisual(),
		"black":               a["black"],
		"red":                 a["red"],
		"green":               a["green"],
		"yellow":              a["yellow"],
		"blue":                a["blue"],
		"purple":              a["magenta"],
		"cyan":                a["cyan"],
		"white":               a["white"],
		"brightBlack":         a["bright_black"],
		"brightRed":           a["bright_red"],
		"brightGreen":         a["bright_green"],
		"brightYellow":        a["bright_yellow"],
		"brightBlue":          a["bright_blue"],
		"brightPurple":        a["bright_magenta"],
		"brightCyan":          a["bright_cyan"],
		"brightWhite":         a["bright_white"],
	}
}

// itermColorDict formata uma cor hexadecimal como dicionário RGB sRGB (0..1) em XML plist.
func itermColorDict(key, hx string) string {
	r, g, b := color.HexToRGBNorm(hx)
	return strings.Join([]string{
		fmt.Sprintf("\t<key>%s</key>", key),
		"\t<dict>",
		"\t\t<key>Alpha Component</key>",
		"\t\t<real>1</real>",
		"\t\t<key>Blue Component</key>",
		fmt.Sprintf("\t\t<real>%.6f</real>", b),
		"\t\t<key>Color Space</key>",
		"\t\t<string>sRGB</string>",
		"\t\t<key>Green Component</key>",
		fmt.Sprintf("\t\t<real>%.6f</real>", g),
		"\t\t<key>Red Component</key>",
		fmt.Sprintf("\t\t<real>%.6f</real>", r),
		"\t</dict>",
	}, "\n")
}

// iterm2 gera o arquivo XML plist .itermcolors para o iTerm2.
func iterm2(v *palette.Variant) string {
	lines := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`,
		fmt.Sprintf("<!-- %s — %s -->", v.DisplayName(), v.Subtitle),
		`<plist version="1.0">`,
		`<dict>`,
	}
	for i, hx := range v.ANSIList() {
		lines = append(lines, itermColorDict(fmt.Sprintf("Ansi %d Color", i), hx))
	}
	lines = append(lines,
		itermColorDict("Background Color", v.BG()),
		itermColorDict("Bold Color", v.FGBright()),
		itermColorDict("Cursor Color", v.Cursor()),
		itermColorDict("Cursor Text Color", v.CursorText()),
		itermColorDict("Foreground Color", v.FG()),
		itermColorDict("Link Color", v.Accents["oceano"]),
		itermColorDict("Selected Text Color", v.FGBright()),
		itermColorDict("Selection Color", v.BGVisual()),
		`</dict>`,
		`</plist>`,
	)
	return strings.Join(lines, "\n")
}

// terminalAppColorDict formata uma cor como dicionário string RGB em XML plist para o Terminal.app.
func terminalAppColorDict(key, hx string) string {
	r, g, b := color.HexToRGB(hx)
	return strings.Join([]string{
		fmt.Sprintf("\t<key>%s</key>", key),
		"\t<dict>",
		"\t\t<key>Color Space</key>",
		"\t\t<string>sRGB</string>",
		"\t\t<key>Hex</key>",
		fmt.Sprintf("\t\t<string>%s</string>", hx),
		"\t\t<key>Red</key>",
		fmt.Sprintf("\t\t<string>%d</string>", r),
		"\t\t<key>Green</key>",
		fmt.Sprintf("\t\t<string>%d</string>", g),
		"\t\t<key>Blue</key>",
		fmt.Sprintf("\t\t<string>%d</string>", b),
		"\t</dict>",
	}, "\n")
}

// terminalApp gera o perfil XML plist .terminal para o Terminal.app (macOS).
func terminalApp(v *palette.Variant) string {
	lines := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`,
		fmt.Sprintf("<!-- %s — %s -->", v.DisplayName(), v.Subtitle),
		`<plist version="1.0">`,
		`<dict>`,
		"\t<key>name</key>",
		fmt.Sprintf("\t<string>%s</string>", v.DisplayName()),
		"\t<key>ProfileCurrentVersion</key>",
		"\t<real>2.07</real>",
		"\t<key>type</key>",
		"\t<string>Window Settings</string>",
		terminalAppColorDict("BackgroundColor", v.BG()),
		terminalAppColorDict("TextColor", v.FG()),
		terminalAppColorDict("TextBoldColor", v.FGBright()),
		terminalAppColorDict("CursorColor", v.Cursor()),
		terminalAppColorDict("SelectionColor", v.BGVisual()),
	}
	ansiKeys := []string{
		"ANSIBlackColor", "ANSIRedColor", "ANSIGreenColor", "ANSIYellowColor",
		"ANSIBlueColor", "ANSIMagentaColor", "ANSICyanColor", "ANSIWhiteColor",
		"ANSIBrightBlackColor", "ANSIBrightRedColor", "ANSIBrightGreenColor", "ANSIBrightYellowColor",
		"ANSIBrightBlueColor", "ANSIBrightMagentaColor", "ANSIBrightCyanColor", "ANSIBrightWhiteColor",
	}
	for i, hx := range v.ANSIList() {
		lines = append(lines, terminalAppColorDict(ansiKeys[i], hx))
	}
	lines = append(lines,
		`</dict>`,
		`</plist>`,
	)
	return strings.Join(lines, "\n")
}

// termux gera o arquivo colors.properties para o Termux.
func termux(v *palette.Variant) string {
	lines := []string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Ajustado para OLED", v.TimeOfDay),
		fmt.Sprintf("background=%s", v.BG()),
		fmt.Sprintf("foreground=%s", v.FG()),
		fmt.Sprintf("cursor=%s", v.Cursor()),
		"",
	}
	for i, hx := range v.ANSIList() {
		lines = append(lines, fmt.Sprintf("color%d=%s", i, hx))
	}
	return strings.Join(lines, "\n")
}

// terminator gera o trecho de configuração para o emulador Terminator.
func terminator(v *palette.Variant) string {
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Cole em [[profiles]] -> [[default]] no config do Terminator", v.TimeOfDay),
		fmt.Sprintf("background_color = \"%s\"", v.BG()),
		fmt.Sprintf("foreground_color = \"%s\"", v.FG()),
		fmt.Sprintf("cursor_color = \"%s\"", v.Cursor()),
		fmt.Sprintf("palette = \"%s\"", strings.Join(v.ANSIList(), ":")),
	}, "\n")
}

// zellij gera o tema KDL para o multiplexador Zellij.
func zellij(v *palette.Variant) string {
	a := v.ANSI
	return strings.Join([]string{
		fmt.Sprintf("// %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("// Horário: %s | Tema costeiro para Zellij", v.TimeOfDay),
		"themes {",
		fmt.Sprintf("    %s {", v.Slug()),
		fmt.Sprintf("        fg \"%s\"", v.FG()),
		fmt.Sprintf("        bg \"%s\"", v.BG()),
		fmt.Sprintf("        black \"%s\"", a["black"]),
		fmt.Sprintf("        red \"%s\"", a["red"]),
		fmt.Sprintf("        green \"%s\"", a["green"]),
		fmt.Sprintf("        yellow \"%s\"", a["yellow"]),
		fmt.Sprintf("        blue \"%s\"", a["blue"]),
		fmt.Sprintf("        magenta \"%s\"", a["magenta"]),
		fmt.Sprintf("        cyan \"%s\"", a["cyan"]),
		fmt.Sprintf("        white \"%s\"", a["white"]),
		fmt.Sprintf("        orange \"%s\"", v.Accents["dende"]),
		"    }",
		"}",
	}, "\n")
}

// yazi gera o tema TOML para o gerenciador de arquivos Yazi.
func yazi(v *palette.Variant) string {
	a := v.Accents
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Tema para Yazi", v.TimeOfDay),
		"",
		"[manager]",
		fmt.Sprintf(`cwd = { fg = "%s" }`, a["lagoa"]),
		fmt.Sprintf(`hovered = { fg = "%s", bg = "%s", bold = true }`, v.FGBright(), v.BGVisual()),
		fmt.Sprintf(`preview_hovered = { underline = true, bg = "%s" }`, v.BGHL()),
		fmt.Sprintf(`find_keyword = { fg = "%s", bold = true, italic = true }`, a["farol"]),
		fmt.Sprintf(`find_position = { fg = "%s", bg = "reset", bold = true }`, a["dende"]),
		fmt.Sprintf(`marker_copied = { fg = "%s", bg = "%s" }`, a["coqueiro"], a["coqueiro"]),
		fmt.Sprintf(`marker_cut = { fg = "%s", bg = "%s" }`, a["pitanga"], a["pitanga"]),
		fmt.Sprintf(`marker_selected = { fg = "%s", bg = "%s" }`, a["farol"], a["farol"]),
		fmt.Sprintf(`tab_active = { fg = "%s", bg = "%s", bold = true }`, v.CursorText(), v.UI["accent"]),
		fmt.Sprintf(`tab_inactive = { fg = "%s", bg = "%s" }`, v.FGMuted(), v.BGAlt()),
		fmt.Sprintf(`border_style = { fg = "%s" }`, v.Border()),
		"",
		"[status]",
		fmt.Sprintf(`separator_style = { fg = "%s", bg = "%s" }`, v.Border(), v.BGAlt()),
		fmt.Sprintf(`mode_normal = { fg = "%s", bg = "%s", bold = true }`, v.CursorText(), a["oceano"]),
		fmt.Sprintf(`mode_select = { fg = "%s", bg = "%s", bold = true }`, v.CursorText(), a["coqueiro"]),
		fmt.Sprintf(`mode_unset = { fg = "%s", bg = "%s", bold = true }`, v.CursorText(), a["dende"]),
		fmt.Sprintf(`progress_label = { fg = "%s", bold = true }`, v.FG()),
		fmt.Sprintf(`progress_normal = { fg = "%s", bg = "%s" }`, a["oceano"], v.BGAlt()),
		fmt.Sprintf(`progress_error = { fg = "%s", bg = "%s" }`, v.Semantic["error"], v.BGAlt()),
		fmt.Sprintf(`permissions_t = { fg = "%s" }`, a["oceano"]),
		fmt.Sprintf(`permissions_r = { fg = "%s" }`, a["farol"]),
		fmt.Sprintf(`permissions_w = { fg = "%s" }`, a["pitanga"]),
		fmt.Sprintf(`permissions_x = { fg = "%s" }`, a["coqueiro"]),
		fmt.Sprintf(`permissions_s = { fg = "%s" }`, v.FGSubtle()),
		"",
		"[select]",
		fmt.Sprintf(`border = { fg = "%s" }`, v.UI["accent"]),
		fmt.Sprintf(`active = { fg = "%s", bg = "%s", bold = true }`, v.FGBright(), v.BGVisual()),
		fmt.Sprintf(`inactive = { fg = "%s" }`, v.FG()),
		"",
		"[input]",
		fmt.Sprintf(`border = { fg = "%s" }`, v.UI["accent"]),
		fmt.Sprintf(`title = { fg = "%s", bold = true }`, a["oceano"]),
		fmt.Sprintf(`value = { fg = "%s" }`, v.FG()),
		fmt.Sprintf(`selected = { bg = "%s" }`, v.BGVisual()),
		"",
		"[completion]",
		fmt.Sprintf(`border = { fg = "%s" }`, v.Border()),
		fmt.Sprintf(`active = { fg = "%s", bg = "%s", bold = true }`, v.FGBright(), v.BGVisual()),
		fmt.Sprintf(`inactive = { fg = "%s" }`, v.FGMuted()),
		"",
		"[help]",
		fmt.Sprintf(`on = { fg = "%s" }`, a["lagoa"]),
		fmt.Sprintf(`run = { fg = "%s" }`, a["hibisco"]),
		fmt.Sprintf(`desc = { fg = "%s" }`, v.FGMuted()),
		fmt.Sprintf(`hovered = { bg = "%s", bold = true }`, v.BGVisual()),
		fmt.Sprintf(`footer = { fg = "%s", bg = "%s" }`, v.FGSubtle(), v.BGAlt()),
	}, "\n")
}

// fish gera o arquivo de tema para o shell Fish (hex sem '#').
func fish(v *palette.Variant) string {
	a := v.Accents
	h := color.HexNoHash
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Tema de sintaxe para Fish shell", v.TimeOfDay),
		fmt.Sprintf("fish_color_normal %s", h(v.FG())),
		fmt.Sprintf("fish_color_command %s", h(a["oceano"])),
		fmt.Sprintf("fish_color_keyword %s", h(a["hibisco"])),
		fmt.Sprintf("fish_color_quote %s", h(a["coqueiro"])),
		fmt.Sprintf("fish_color_redirection %s", h(a["lagoa"])),
		fmt.Sprintf("fish_color_end %s", h(a["farol"])),
		fmt.Sprintf("fish_color_error %s", h(v.Semantic["error"])),
		fmt.Sprintf("fish_color_param %s", h(v.FG())),
		fmt.Sprintf("fish_color_option %s", h(a["lagoa"])),
		fmt.Sprintf("fish_color_comment %s", h(v.FGSubtle())),
		fmt.Sprintf("fish_color_selection --background=%s", h(v.BGVisual())),
		fmt.Sprintf("fish_color_operator %s", h(a["lagoa"])),
		fmt.Sprintf("fish_color_escape %s", h(a["dende"])),
		fmt.Sprintf("fish_color_autosuggestion %s", h(v.FGSubtle())),
		fmt.Sprintf("fish_color_cancel %s --reverse", h(a["pitanga"])),
		fmt.Sprintf("fish_color_search_match --background=%s", h(v.BGHL())),
		fmt.Sprintf("fish_color_valid_path --underline"),
		fmt.Sprintf("fish_color_cwd %s", h(a["oceano"])),
		fmt.Sprintf("fish_color_cwd_root %s", h(a["pitanga"])),
		fmt.Sprintf("fish_color_user %s", h(a["coqueiro"])),
		fmt.Sprintf("fish_color_host %s", h(a["farol"])),
		fmt.Sprintf("fish_color_host_remote %s", h(a["dende"])),
		fmt.Sprintf("fish_color_status %s", h(v.Semantic["error"])),
		fmt.Sprintf("fish_pager_color_progress %s --background=%s", h(v.FGMuted()), h(v.BGAlt())),
		fmt.Sprintf("fish_pager_color_prefix %s --bold --underline", h(a["lagoa"])),
		fmt.Sprintf("fish_pager_color_completion %s", h(v.FG())),
		fmt.Sprintf("fish_pager_color_description %s", h(v.FGSubtle())),
		fmt.Sprintf("fish_pager_color_selected_background --background=%s", h(v.BGVisual())),
	}, "\n")
}

// zshHighlight gera o tema para o plugin zsh-syntax-highlighting.
func zshHighlight(v *palette.Variant) string {
	a := v.Accents
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Estilos para zsh-syntax-highlighting", v.TimeOfDay),
		"typeset -gA ZSH_HIGHLIGHT_STYLES",
		"",
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[default]='fg=%s'", v.FG()),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[unknown-token]='fg=%s,bold'", v.Semantic["error"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[reserved-word]='fg=%s'", a["hibisco"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[suffix-alias]='fg=%s,underline'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[global-alias]='fg=%s'", a["lagoa"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[precommand]='fg=%s,underline'", a["jacaranda"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[commandseparator]='fg=%s'", a["farol"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[autodirectory]='fg=%s,underline'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[path]='fg=%s'", v.FG()),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[path_pathseparator]='fg=%s'", v.FGMuted()),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[globbing]='fg=%s'", a["dende"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[history-expansion]='fg=%s'", a["jacaranda"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[single-hyphen-option]='fg=%s'", a["lagoa"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[double-hyphen-option]='fg=%s'", a["lagoa"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[back-quoted-argument]='fg=%s'", a["dende"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[single-quoted-argument]='fg=%s'", a["coqueiro"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[double-quoted-argument]='fg=%s'", a["coqueiro"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[dollar-quoted-argument]='fg=%s'", a["coqueiro"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[redirection]='fg=%s'", a["lagoa"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[comment]='fg=%s,italic'", v.FGSubtle()),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[arg0]='fg=%s'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[alias]='fg=%s'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[builtin]='fg=%s'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[function]='fg=%s'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[command]='fg=%s'", a["oceano"]),
		fmt.Sprintf("ZSH_HIGHLIGHT_STYLES[assign]='fg=%s'", a["farol"]),
	}, "\n")
}

// ohMyPosh gera uma configuração JSON (v3) simples para o Oh My Posh.
func ohMyPosh(v *palette.Variant) map[string]any {
	a := v.Accents
	return map[string]any{
		"$schema":       "https://raw.githubusercontent.com/JanDeDobbeleer/oh-my-posh/main/themes/schema.json",
		"version":       3,
		"final_space":   true,
		"console_title_template": "{{ .Folder }}",
		"palette": map[string]string{
			"bg":          v.BG(),
			"bg_alt":      v.BGAlt(),
			"bg_visual":   v.BGVisual(),
			"fg":          v.FG(),
			"fg_muted":    v.FGMuted(),
			"fg_subtle":   v.FGSubtle(),
			"cursor_text": v.CursorText(),
			"oceano":      a["oceano"],
			"lagoa":       a["lagoa"],
			"coqueiro":    a["coqueiro"],
			"farol":       a["farol"],
			"dende":       a["dende"],
			"pitanga":     a["pitanga"],
			"hibisco":     a["hibisco"],
			"jacaranda":   a["jacaranda"],
		},
		"blocks": []map[string]any{
			{
				"type":      "prompt",
				"alignment": "left",
				"segments": []map[string]any{
					{
						"type":       "path",
						"style":      "plain",
						"foreground": "p:oceano",
						"template":   "{{ .Path }} ",
						"properties": map[string]any{
							"style": "folder",
						},
					},
					{
						"type":       "git",
						"style":      "plain",
						"foreground": "p:lagoa",
						"template":   "({{ .HEAD }}{{ if .Working.Changed }} *{{ end }}) ",
						"properties": map[string]any{
							"fetch_status": true,
						},
					},
					{
						"type":                  "text",
						"style":                 "plain",
						"foreground":            "p:farol",
						"foreground_templates":  []string{"{{ if gt .Code 0 }}p:pitanga{{ end }}"},
						"template":              "❯",
					},
				},
			},
		},
	}
}

// vimClassic gera um colorscheme Vimscript clássico sem dependências de Lua.
func vimClassic(v *palette.Variant) string {
	a := v.Accents
	hi := func(group, fg, bg, gui string) string {
		if fg == "" {
			fg = "NONE"
		}
		if bg == "" {
			bg = "NONE"
		}
		if gui == "" {
			gui = "NONE"
		}
		return fmt.Sprintf("hi %-20s guifg=%-7s guibg=%-7s gui=%s", group, fg, bg, gui)
	}
	diffAddBG := color.Mix(v.BG(), v.Semantic["diff_add"], 0.14)
	diffChgBG := color.Mix(v.BG(), v.Semantic["diff_change"], 0.14)
	diffDelBG := color.Mix(v.BG(), v.Semantic["diff_delete"], 0.14)

	return strings.Join([]string{
		fmt.Sprintf(`" %s — %s`, v.DisplayName(), v.Subtitle),
		fmt.Sprintf(`" Horário: %s | Colorscheme Vim clássico (sem Lua)`, v.TimeOfDay),
		"",
		"hi clear",
		`if exists("syntax_on")`,
		"  syntax reset",
		"endif",
		"",
		fmt.Sprintf("set background=%s", v.Appearance),
		fmt.Sprintf(`let g:colors_name = "%s"`, v.Slug()),
		"",
		`" Interface principal`,
		hi("Normal", v.FG(), v.BG(), ""),
		hi("NormalNC", v.FGMuted(), v.BG(), ""),
		hi("Cursor", v.CursorText(), v.Cursor(), ""),
		hi("CursorLine", "", v.BGHL(), ""),
		hi("CursorColumn", "", v.BGHL(), ""),
		hi("ColorColumn", "", v.BGAlt(), ""),
		hi("LineNr", v.FGSubtle(), v.BG(), ""),
		hi("CursorLineNr", a["farol"], v.BGHL(), "bold"),
		hi("SignColumn", v.FGSubtle(), v.BG(), ""),
		hi("Folded", v.FGMuted(), v.BGAlt(), "italic"),
		hi("FoldColumn", v.FGSubtle(), v.BG(), ""),
		hi("VertSplit", v.Border(), v.BG(), ""),
		hi("StatusLine", v.FG(), v.BGAlt(), ""),
		hi("StatusLineNC", v.FGSubtle(), v.BGAlt(), ""),
		hi("TabLine", v.FGMuted(), v.BGAlt(), ""),
		hi("TabLineFill", "", v.BGAlt(), ""),
		hi("TabLineSel", v.CursorText(), v.UI["accent"], "bold"),
		hi("Pmenu", v.FG(), v.BGAlt(), ""),
		hi("PmenuSel", v.FGBright(), v.BGVisual(), "bold"),
		hi("PmenuSbar", "", v.BGAlt(), ""),
		hi("PmenuThumb", "", v.Border(), ""),
		hi("Visual", "", v.BGVisual(), ""),
		hi("Search", v.CursorText(), v.UI["accent_warm"], ""),
		hi("IncSearch", v.CursorText(), a["dende"], "bold"),
		hi("MatchParen", a["farol"], v.BGVisual(), "bold"),
		hi("Directory", a["oceano"], "", "bold"),
		hi("Title", a["oceano"], "", "bold"),
		hi("ErrorMsg", v.Semantic["error"], "", "bold"),
		hi("WarningMsg", v.Semantic["warn"], "", "bold"),
		hi("MoreMsg", a["coqueiro"], "", ""),
		hi("NonText", v.FGSubtle(), "", ""),
		"",
		`" Sintaxe`,
		hi("Comment", v.FGSubtle(), "", "italic"),
		hi("Constant", a["dende"], "", ""),
		hi("String", a["coqueiro"], "", ""),
		hi("Character", a["coqueiro"], "", ""),
		hi("Number", a["dende"], "", ""),
		hi("Boolean", a["dende"], "", "bold"),
		hi("Float", a["dende"], "", ""),
		hi("Identifier", v.FG(), "", ""),
		hi("Function", a["oceano"], "", ""),
		hi("Statement", a["hibisco"], "", ""),
		hi("Conditional", a["hibisco"], "", ""),
		hi("Repeat", a["hibisco"], "", ""),
		hi("Label", a["farol"], "", ""),
		hi("Operator", a["lagoa"], "", ""),
		hi("Keyword", a["hibisco"], "", ""),
		hi("Exception", a["pitanga"], "", ""),
		hi("PreProc", a["jacaranda"], "", ""),
		hi("Include", a["jacaranda"], "", ""),
		hi("Define", a["jacaranda"], "", ""),
		hi("Macro", a["jacaranda"], "", ""),
		hi("Type", a["farol"], "", ""),
		hi("StorageClass", a["hibisco"], "", ""),
		hi("Structure", a["farol"], "", ""),
		hi("Typedef", a["farol"], "", ""),
		hi("Special", a["lagoa"], "", ""),
		hi("SpecialChar", a["dende"], "", ""),
		hi("Delimiter", v.FGMuted(), "", ""),
		hi("Underlined", a["oceano"], "", "underline"),
		hi("Todo", v.CursorText(), a["farol"], "bold"),
		hi("Error", v.Semantic["error"], "", "bold"),
		"",
		`" Diff`,
		hi("DiffAdd", "", diffAddBG, ""),
		hi("DiffChange", "", diffChgBG, ""),
		hi("DiffDelete", a["pitanga"], diffDelBG, ""),
		hi("DiffText", "", v.BGVisual(), "bold"),
	}, "\n")
}

// generateTerminalsAndShells gera os 44 arquivos de terminais e shells (11 ferramentas x 4 variantes).
func generateTerminalsAndShells(p *palette.Palette) ([]GeneratedFile, error) {
	variants := p.OrderedVariants()
	files := make([]GeneratedFile, 0, len(variants)*11)
	for _, v := range variants {
		wtJSON, err := marshalPretty(windowsTerminal(v))
		if err != nil {
			return nil, fmt.Errorf("windows-terminal %s: %w", v.Key, err)
		}
		ompJSON, err := marshalPretty(ohMyPosh(v))
		if err != nil {
			return nil, fmt.Errorf("oh-my-posh %s: %w", v.Key, err)
		}
		files = append(files,
			makeFile("themes/terminals/windows-terminal/"+v.Slug()+".json", wtJSON, false),
			makeFile("themes/terminals/iterm2/Matiz"+v.PascalName()+".itermcolors", iterm2(v), false),
			makeFile("themes/terminals/terminal-app/Matiz"+v.PascalName()+".terminal", terminalApp(v), false),
			makeFile("themes/terminals/termux/"+v.Slug()+".properties", termux(v), false),
			makeFile("themes/terminals/terminator/"+v.Slug()+".conf", terminator(v), false),
			makeFile("themes/cli/zellij/"+v.Slug()+".kdl", zellij(v), false),
			makeFile("themes/cli/yazi/"+v.Slug()+".toml", yazi(v), false),
			makeFile("themes/shells/fish/"+v.Slug()+".theme", fish(v), false),
			makeFile("themes/shells/zsh/"+v.Slug()+".zsh", zshHighlight(v), false),
			makeFile("themes/shells/oh-my-posh/"+v.Slug()+".omp.json", ompJSON, false),
			makeFile("themes/editors/vim/colors/"+v.Slug()+".vim", vimClassic(v), false),
		)
	}
	return files, nil
}
