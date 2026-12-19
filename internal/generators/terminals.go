package generators

import (
	"fmt"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

func ghostty(v *palette.Variant) string {
	lines := []string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Ajustado para OLED", v.TimeOfDay),
		fmt.Sprintf("background = %s", v.BG()),
		fmt.Sprintf("foreground = %s", v.FG()),
		fmt.Sprintf("cursor-color = %s", v.Cursor()),
		fmt.Sprintf("cursor-text = %s", v.CursorText()),
		fmt.Sprintf("selection-background = %s", v.BGVisual()),
		fmt.Sprintf("selection-foreground = %s", v.FGBright()),
		"",
	}
	for i, hx := range v.ANSIList() {
		lines = append(lines, fmt.Sprintf("palette = %d=%s", i, hx))
	}
	return strings.Join(lines, "\n")
}

func kitty(v *palette.Variant) string {
	lines := []string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Ajustado para OLED", v.TimeOfDay),
		fmt.Sprintf("foreground            %s", v.FG()),
		fmt.Sprintf("background            %s", v.BG()),
		fmt.Sprintf("selection_foreground  %s", v.FGBright()),
		fmt.Sprintf("selection_background  %s", v.BGVisual()),
		fmt.Sprintf("cursor                %s", v.Cursor()),
		fmt.Sprintf("cursor_text_color     %s", v.CursorText()),
		fmt.Sprintf("url_color             %s", v.Accents["oceano"]),
		"",
		fmt.Sprintf("active_border_color   %s", v.UI["accent"]),
		fmt.Sprintf("inactive_border_color %s", v.Border()),
		fmt.Sprintf("bell_border_color     %s", v.UI["accent_warm"]),
		"",
		fmt.Sprintf("active_tab_foreground   %s", v.CursorText()),
		fmt.Sprintf("active_tab_background   %s", v.UI["accent"]),
		fmt.Sprintf("inactive_tab_foreground %s", v.FGMuted()),
		fmt.Sprintf("inactive_tab_background %s", v.BGAlt()),
		fmt.Sprintf("tab_bar_background      %s", v.BGAlt()),
		"",
	}
	for i, hx := range v.ANSIList() {
		lines = append(lines, fmt.Sprintf("color%-2d %s", i, hx))
	}
	return strings.Join(lines, "\n")
}

func alacritty(v *palette.Variant) string {
	a := v.ANSI
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Horário: %s | Ajustado para OLED", v.TimeOfDay),
		"",
		"[colors.primary]",
		fmt.Sprintf(`background = "%s"`, v.BG()),
		fmt.Sprintf(`foreground = "%s"`, v.FG()),
		fmt.Sprintf(`dim_foreground = "%s"`, v.FGMuted()),
		fmt.Sprintf(`bright_foreground = "%s"`, v.FGBright()),
		"",
		"[colors.cursor]",
		fmt.Sprintf(`text = "%s"`, v.CursorText()),
		fmt.Sprintf(`cursor = "%s"`, v.Cursor()),
		"",
		"[colors.selection]",
		fmt.Sprintf(`text = "%s"`, v.FGBright()),
		fmt.Sprintf(`background = "%s"`, v.BGVisual()),
		"",
		"[colors.normal]",
		fmt.Sprintf(`black = "%s"`, a["black"]),
		fmt.Sprintf(`red = "%s"`, a["red"]),
		fmt.Sprintf(`green = "%s"`, a["green"]),
		fmt.Sprintf(`yellow = "%s"`, a["yellow"]),
		fmt.Sprintf(`blue = "%s"`, a["blue"]),
		fmt.Sprintf(`magenta = "%s"`, a["magenta"]),
		fmt.Sprintf(`cyan = "%s"`, a["cyan"]),
		fmt.Sprintf(`white = "%s"`, a["white"]),
		"",
		"[colors.bright]",
		fmt.Sprintf(`black = "%s"`, a["bright_black"]),
		fmt.Sprintf(`red = "%s"`, a["bright_red"]),
		fmt.Sprintf(`green = "%s"`, a["bright_green"]),
		fmt.Sprintf(`yellow = "%s"`, a["bright_yellow"]),
		fmt.Sprintf(`blue = "%s"`, a["bright_blue"]),
		fmt.Sprintf(`magenta = "%s"`, a["bright_magenta"]),
		fmt.Sprintf(`cyan = "%s"`, a["bright_cyan"]),
		fmt.Sprintf(`white = "%s"`, a["bright_white"]),
	}, "\n")
}

func quoteJoin(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = fmt.Sprintf(`"%s"`, s)
	}
	return strings.Join(q, ", ")
}

func wezterm(v *palette.Variant) string {
	list := v.ANSIList()
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		"[colors]",
		fmt.Sprintf(`foreground = "%s"`, v.FG()),
		fmt.Sprintf(`background = "%s"`, v.BG()),
		fmt.Sprintf(`cursor_bg = "%s"`, v.Cursor()),
		fmt.Sprintf(`cursor_fg = "%s"`, v.CursorText()),
		fmt.Sprintf(`cursor_border = "%s"`, v.Cursor()),
		fmt.Sprintf(`selection_fg = "%s"`, v.FGBright()),
		fmt.Sprintf(`selection_bg = "%s"`, v.BGVisual()),
		fmt.Sprintf(`scrollbar_thumb = "%s"`, v.Border()),
		fmt.Sprintf(`split = "%s"`, v.Border()),
		fmt.Sprintf("ansi = [%s]", quoteJoin(list[:8])),
		fmt.Sprintf("brights = [%s]", quoteJoin(list[8:])),
		"",
		"[metadata]",
		fmt.Sprintf(`name = "%s"`, v.DisplayName()),
		`author = "kirimure.io"`,
	}, "\n")
}

func foot(v *palette.Variant) string {
	a := v.ANSI
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		"[colors]",
		fmt.Sprintf("foreground=%s", color.HexNoHash(v.FG())),
		fmt.Sprintf("background=%s", color.HexNoHash(v.BG())),
		fmt.Sprintf("selection-foreground=%s", color.HexNoHash(v.FGBright())),
		fmt.Sprintf("selection-background=%s", color.HexNoHash(v.BGVisual())),
		fmt.Sprintf("urls=%s", color.HexNoHash(v.Accents["oceano"])),
		fmt.Sprintf("regular0=%s", color.HexNoHash(a["black"])),
		fmt.Sprintf("regular1=%s", color.HexNoHash(a["red"])),
		fmt.Sprintf("regular2=%s", color.HexNoHash(a["green"])),
		fmt.Sprintf("regular3=%s", color.HexNoHash(a["yellow"])),
		fmt.Sprintf("regular4=%s", color.HexNoHash(a["blue"])),
		fmt.Sprintf("regular5=%s", color.HexNoHash(a["magenta"])),
		fmt.Sprintf("regular6=%s", color.HexNoHash(a["cyan"])),
		fmt.Sprintf("regular7=%s", color.HexNoHash(a["white"])),
		fmt.Sprintf("bright0=%s", color.HexNoHash(a["bright_black"])),
		fmt.Sprintf("bright1=%s", color.HexNoHash(a["bright_red"])),
		fmt.Sprintf("bright2=%s", color.HexNoHash(a["bright_green"])),
		fmt.Sprintf("bright3=%s", color.HexNoHash(a["bright_yellow"])),
		fmt.Sprintf("bright4=%s", color.HexNoHash(a["bright_blue"])),
		fmt.Sprintf("bright5=%s", color.HexNoHash(a["bright_magenta"])),
		fmt.Sprintf("bright6=%s", color.HexNoHash(a["bright_cyan"])),
		fmt.Sprintf("bright7=%s", color.HexNoHash(a["bright_white"])),
	}, "\n")
}

func gnomeTerminal(v *palette.Variant) string {
	uuids := map[string]string{
		"alvorada":   "5a1a0001-0001-4000-8000-5a1f0a000001",
		"dia":        "5a1a0002-0002-4000-8000-5a1f0a000002",
		"entardecer": "5a1a0003-0003-4000-8000-5a1f0a000003",
		"noite":      "5a1a0004-0004-4000-8000-5a1f0a000004",
	}
	pal := make([]string, 16)
	for i, hx := range v.ANSIList() {
		pal[i] = fmt.Sprintf("'%s'", hx)
	}
	return strings.Join([]string{
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		fmt.Sprintf("# Instala o perfil %s no GNOME Terminal via dconf", v.DisplayName()),
		fmt.Sprintf(`PROFILE_ID="%s"`, uuids[v.Key]),
		`PROFILE_PATH="/org/gnome/terminal/legacy/profiles:/:${PROFILE_ID}"`,
		`LIST_KEY="/org/gnome/terminal/legacy/profiles:/list"`,
		"",
		`CURRENT_LIST="$(dconf read "${LIST_KEY}" || echo "[]")"`,
		`if [[ "${CURRENT_LIST}" != *"${PROFILE_ID}"* ]]; then`,
		`  if [[ "${CURRENT_LIST}" == "[]" || -z "${CURRENT_LIST}" ]]; then`,
		`    dconf write "${LIST_KEY}" "['${PROFILE_ID}']"`,
		"  else",
		`    UPDATED="${CURRENT_LIST%]}"`,
		`    dconf write "${LIST_KEY}" "${UPDATED}, '${PROFILE_ID}']"`,
		"  fi",
		"fi",
		"",
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/visible-name" "'%s'"`, v.DisplayName()),
		`dconf write "${PROFILE_PATH}/use-theme-colors" "false"`,
		`dconf write "${PROFILE_PATH}/use-theme-transparency" "false"`,
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/background-color" "'%s'"`, v.BG()),
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/foreground-color" "'%s'"`, v.FG()),
		`dconf write "${PROFILE_PATH}/cursor-colors-set" "true"`,
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/cursor-background-color" "'%s'"`, v.Cursor()),
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/cursor-foreground-color" "'%s'"`, v.CursorText()),
		`dconf write "${PROFILE_PATH}/highlight-colors-set" "true"`,
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/highlight-background-color" "'%s'"`, v.BGVisual()),
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/highlight-foreground-color" "'%s'"`, v.FGBright()),
		fmt.Sprintf(`dconf write "${PROFILE_PATH}/palette" "[%s]"`, strings.Join(pal, ", ")),
		fmt.Sprintf(`echo "Perfil %s instalado (id: ${PROFILE_ID})"`, v.DisplayName()),
	}, "\n")
}

func rgbCSV(hx string) string {
	r, g, b := color.HexToRGB(hx)
	return fmt.Sprintf("%d,%d,%d", r, g, b)
}

func konsole(v *palette.Variant) string {
	lines := []string{
		"[General]",
		fmt.Sprintf("Description=%s", v.DisplayName()),
		"Opacity=1",
		"Wallpaper=",
		"",
		"[Background]",
		fmt.Sprintf("Color=%s", rgbCSV(v.BG())),
		"",
		"[BackgroundIntense]",
		fmt.Sprintf("Color=%s", rgbCSV(v.BGAlt())),
		"",
		"[Foreground]",
		fmt.Sprintf("Color=%s", rgbCSV(v.FG())),
		"",
		"[ForegroundIntense]",
		fmt.Sprintf("Color=%s", rgbCSV(v.FGBright())),
	}
	list := v.ANSIList()
	for i := 0; i < 8; i++ {
		lines = append(lines,
			"",
			fmt.Sprintf("[Color%d]", i),
			fmt.Sprintf("Color=%s", rgbCSV(list[i])),
			"",
			fmt.Sprintf("[Color%dIntense]", i),
			fmt.Sprintf("Color=%s", rgbCSV(list[i+8])),
		)
	}
	return strings.Join(lines, "\n")
}

func generateTerminals(p *palette.Palette) []GeneratedFile {
	var files []GeneratedFile
	for _, v := range p.OrderedVariants() {
		files = append(files,
			makeFile("themes/terminals/ghostty/"+v.Slug(), ghostty(v), false),
			makeFile("themes/terminals/kitty/"+v.Slug()+".conf", kitty(v), false),
			makeFile("themes/terminals/alacritty/"+v.Slug()+".toml", alacritty(v), false),
			makeFile("themes/terminals/wezterm/"+v.Slug()+".toml", wezterm(v), false),
			makeFile("themes/terminals/foot/"+v.Slug()+".ini", foot(v), false),
			makeFile("themes/terminals/gnome-terminal/"+v.Slug()+".sh", gnomeTerminal(v), true),
			makeFile("themes/terminals/konsole/Matiz"+v.PascalName()+".colorscheme", konsole(v), false),
		)
	}
	return files
}
