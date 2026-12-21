package generators

import (
	"fmt"
	"html"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

func tmux(v *palette.Variant) string {
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Inclua no ~/.tmux.conf: source-file /caminho/para/%s.conf", v.Slug()),
		fmt.Sprintf(`set -g status-style "fg=%s,bg=%s"`, v.FGMuted(), v.BGAlt()),
		fmt.Sprintf(`set -g status-left "#[fg=%s,bg=%s,bold] #S #[fg=%s,bg=%s] "`, v.CursorText(), v.UI["accent"], v.UI["accent"], v.BGAlt()),
		fmt.Sprintf(`set -g status-right "#[fg=%s]%%H:%%M #[fg=%s,bg=%s,bold] #h "`, v.FGSubtle(), v.CursorText(), v.UI["accent_warm"]),
		fmt.Sprintf(`set -g window-status-style "fg=%s,bg=%s"`, v.FGSubtle(), v.BGAlt()),
		fmt.Sprintf(`set -g window-status-current-style "fg=%s,bg=%s,bold"`, v.FGBright(), v.BGVisual()),
		`set -g window-status-format " #I:#W "`,
		`set -g window-status-current-format " #I:#W "`,
		fmt.Sprintf(`set -g pane-border-style "fg=%s"`, v.Border()),
		fmt.Sprintf(`set -g pane-active-border-style "fg=%s"`, v.UI["accent"]),
		fmt.Sprintf(`set -g message-style "fg=%s,bg=%s"`, v.FGBright(), v.BGElevated()),
		fmt.Sprintf(`set -g message-command-style "fg=%s,bg=%s"`, v.CursorText(), v.UI["accent_warm"]),
		fmt.Sprintf(`set -g mode-style "fg=%s,bg=%s"`, v.FGBright(), v.BGVisual()),
		fmt.Sprintf(`set -g display-panes-active-colour "%s"`, v.UI["accent_warm"]),
		fmt.Sprintf(`set -g display-panes-colour "%s"`, v.UI["accent"]),
		fmt.Sprintf(`set -g clock-mode-colour "%s"`, v.UI["accent"]),
	}, "\n")
}

func fzf(v *palette.Variant) string {
	colors := strings.Join([]string{
		"fg:" + v.FG(),
		"bg:" + v.BG(),
		"hl:" + v.Accents["farol"],
		"fg+:" + v.FGBright(),
		"bg+:" + v.BGHL(),
		"hl+:" + v.AccentsBright["farol"],
		"info:" + v.Accents["oceano"],
		"prompt:" + v.Accents["lagoa"],
		"pointer:" + v.UI["accent_warm"],
		"marker:" + v.Accents["coqueiro"],
		"spinner:" + v.Accents["jacaranda"],
		"header:" + v.FGMuted(),
		"border:" + v.Border(),
		"label:" + v.FGMuted(),
	}, ",")
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Uso: source /caminho/para/%s.sh", v.Slug()),
		fmt.Sprintf(`export FZF_DEFAULT_OPTS="${FZF_DEFAULT_OPTS:-} --color=%s"`, colors),
	}, "\n")
}

func batTMTheme(v *palette.Variant) string {
	a := v.Accents
	rule := func(name, scope, fg, fontStyle string) string {
		styleXML := ""
		if fontStyle != "" {
			styleXML = fmt.Sprintf("\n        <key>fontStyle</key>\n        <string>%s</string>", html.EscapeString(fontStyle))
		}
		return fmt.Sprintf(`    <dict>
      <key>name</key>
      <string>%s</string>
      <key>scope</key>
      <string>%s</string>
      <key>settings</key>
      <dict>
        <key>foreground</key>
        <string>%s</string>%s
      </dict>
    </dict>`, html.EscapeString(name), html.EscapeString(scope), fg, styleXML)
	}
	rules := strings.Join([]string{
		rule("Comment", "comment, punctuation.definition.comment", v.FGSubtle(), "italic"),
		rule("String", "string, string.quoted", a["coqueiro"], ""),
		rule("Number & Constant", "constant.numeric, constant.language, constant.other", a["dende"], ""),
		rule("Keyword", "keyword, storage.type, storage.modifier", a["hibisco"], ""),
		rule("Operator", "keyword.operator", a["lagoa"], ""),
		rule("Function", "entity.name.function, support.function", a["oceano"], ""),
		rule("Type & Class", "entity.name.type, entity.name.class, support.type", a["farol"], ""),
		rule("Import & Macro", "keyword.control.import, meta.preprocessor, entity.name.namespace", a["jacaranda"], ""),
		rule("Tag", "entity.name.tag", a["oceano"], ""),
		rule("Attribute", "entity.other.attribute-name, variable.other.property", a["lagoa"], ""),
		rule("Builtin Variable", "variable.language", a["pitanga"], "italic"),
		rule("Heading", "markup.heading", a["oceano"], "bold"),
		rule("Invalid", "invalid", v.Semantic["error"], "underline"),
	}, "\n")

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>name</key>
  <string>%s</string>
  <key>author</key>
  <string>kirimure.io</string>
  <key>settings</key>
  <array>
    <dict>
      <key>settings</key>
      <dict>
        <key>background</key>
        <string>%s</string>
        <key>foreground</key>
        <string>%s</string>
        <key>caret</key>
        <string>%s</string>
        <key>selection</key>
        <string>%s</string>
        <key>lineHighlight</key>
        <string>%s</string>
        <key>gutterForeground</key>
        <string>%s</string>
      </dict>
    </dict>
%s
  </array>
</dict>
</plist>`, html.EscapeString(v.DisplayName()), v.BG(), v.FG(), v.Cursor(), v.BGVisual(), v.BGHL(), v.FGSubtle(), rules)
}

func deltaGitconfig(p *palette.Palette) string {
	lines := []string{
		"# Temas Matiz para git-delta",
		"# Inclua no ~/.gitconfig:",
		"#   [include]",
		"#     path = /caminho/para/matiz.gitconfig",
		"#   [delta]",
		"#     features = matiz-noite",
		"",
	}
	for _, v := range p.OrderedVariants() {
		dark, light := "false", "true"
		if v.IsDark() {
			dark, light = "true", "false"
		}
		lines = append(lines,
			fmt.Sprintf(`[delta "%s"]`, v.Slug()),
			fmt.Sprintf("  dark = %s", dark),
			fmt.Sprintf("  light = %s", light),
			fmt.Sprintf(`  syntax-theme = "%s"`, v.DisplayName()),
			fmt.Sprintf(`  file-style = bold "%s"`, v.Accents["oceano"]),
			fmt.Sprintf(`  file-decoration-style = "%s" ul`, v.Border()),
			fmt.Sprintf(`  hunk-header-style = file line-number syntax "%s"`, v.FGMuted()),
			fmt.Sprintf(`  hunk-header-decoration-style = "%s" box`, v.Border()),
			fmt.Sprintf(`  line-numbers-left-style = "%s"`, v.FGSubtle()),
			fmt.Sprintf(`  line-numbers-right-style = "%s"`, v.FGSubtle()),
			fmt.Sprintf(`  line-numbers-minus-style = "%s"`, v.Semantic["diff_delete"]),
			fmt.Sprintf(`  line-numbers-plus-style = "%s"`, v.Semantic["diff_add"]),
			fmt.Sprintf(`  line-numbers-zero-style = "%s"`, v.FGSubtle()),
			fmt.Sprintf(`  plus-style = syntax "%s"`, color.Mix(v.BG(), v.Semantic["diff_add"], 0.16)),
			fmt.Sprintf(`  plus-emph-style = syntax "%s"`, color.Mix(v.BG(), v.Semantic["diff_add"], 0.30)),
			fmt.Sprintf(`  minus-style = syntax "%s"`, color.Mix(v.BG(), v.Semantic["diff_delete"], 0.16)),
			fmt.Sprintf(`  minus-emph-style = syntax "%s"`, color.Mix(v.BG(), v.Semantic["diff_delete"], 0.30)),
			fmt.Sprintf(`  blame-palette = "%s" "%s" "%s" "%s"`, v.BG(), v.BGAlt(), v.BGHL(), v.BGElevated()),
			"",
		)
	}
	return strings.Join(lines, "\n")
}

func lazygit(v *palette.Variant) string {
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		"gui:",
		"  theme:",
		"    activeBorderColor:",
		fmt.Sprintf(`      - "%s"`, v.UI["accent"]),
		"      - bold",
		"    inactiveBorderColor:",
		fmt.Sprintf(`      - "%s"`, v.Border()),
		"    searchingActiveBorderColor:",
		fmt.Sprintf(`      - "%s"`, v.UI["accent_warm"]),
		"    optionsTextColor:",
		fmt.Sprintf(`      - "%s"`, v.Accents["oceano"]),
		"    selectedLineBgColor:",
		fmt.Sprintf(`      - "%s"`, v.BGVisual()),
		"    inactiveViewSelectedLineBgColor:",
		fmt.Sprintf(`      - "%s"`, v.BGHL()),
		"    cherryPickedCommitFgColor:",
		fmt.Sprintf(`      - "%s"`, v.CursorText()),
		"    cherryPickedCommitBgColor:",
		fmt.Sprintf(`      - "%s"`, v.Accents["jacaranda"]),
		"    markedBaseCommitFgColor:",
		fmt.Sprintf(`      - "%s"`, v.CursorText()),
		"    markedBaseCommitBgColor:",
		fmt.Sprintf(`      - "%s"`, v.Accents["farol"]),
		"    unstagedChangesColor:",
		fmt.Sprintf(`      - "%s"`, v.Semantic["error"]),
		"    defaultFgColor:",
		fmt.Sprintf(`      - "%s"`, v.FG()),
	}, "\n")
}

func starship(p *palette.Palette) string {
	lines := []string{
		"# Paletas Matiz para Starship",
		`# Defina: palette = "matiz_noite" (ou matiz_alvorada / matiz_dia / matiz_entardecer)`,
		"",
	}
	for _, v := range p.OrderedVariants() {
		lines = append(lines,
			fmt.Sprintf("[palettes.matiz_%s]", v.Key),
			fmt.Sprintf(`bg = "%s"`, v.BG()),
			fmt.Sprintf(`bg_alt = "%s"`, v.BGAlt()),
			fmt.Sprintf(`bg_elevated = "%s"`, v.BGElevated()),
			fmt.Sprintf(`fg = "%s"`, v.FG()),
			fmt.Sprintf(`fg_muted = "%s"`, v.FGMuted()),
			fmt.Sprintf(`fg_subtle = "%s"`, v.FGSubtle()),
			fmt.Sprintf(`oceano = "%s"`, v.Accents["oceano"]),
			fmt.Sprintf(`lagoa = "%s"`, v.Accents["lagoa"]),
			fmt.Sprintf(`coqueiro = "%s"`, v.Accents["coqueiro"]),
			fmt.Sprintf(`farol = "%s"`, v.Accents["farol"]),
			fmt.Sprintf(`dende = "%s"`, v.Accents["dende"]),
			fmt.Sprintf(`pitanga = "%s"`, v.Accents["pitanga"]),
			fmt.Sprintf(`hibisco = "%s"`, v.Accents["hibisco"]),
			fmt.Sprintf(`jacaranda = "%s"`, v.Accents["jacaranda"]),
			fmt.Sprintf(`accent_warm = "%s"`, v.UI["accent_warm"]),
			"",
		)
	}
	return strings.Join(lines, "\n")
}

func btop(v *palette.Variant) string {
	a := v.Accents
	ab := v.AccentsBright
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		"# Coloque em ~/.config/btop/themes/ e use color_theme no btop.conf",
		fmt.Sprintf(`theme[main_bg]="%s"`, v.BG()),
		fmt.Sprintf(`theme[main_fg]="%s"`, v.FG()),
		fmt.Sprintf(`theme[title]="%s"`, v.FGBright()),
		fmt.Sprintf(`theme[hi_fg]="%s"`, a["farol"]),
		fmt.Sprintf(`theme[selected_bg]="%s"`, v.BGVisual()),
		fmt.Sprintf(`theme[selected_fg]="%s"`, v.FGBright()),
		fmt.Sprintf(`theme[inactive_fg]="%s"`, v.FGSubtle()),
		fmt.Sprintf(`theme[graph_text]="%s"`, v.FGMuted()),
		fmt.Sprintf(`theme[meter_bg]="%s"`, v.BGAlt()),
		fmt.Sprintf(`theme[proc_misc]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[cpu_box]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[mem_box]="%s"`, a["coqueiro"]),
		fmt.Sprintf(`theme[net_box]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[proc_box]="%s"`, a["jacaranda"]),
		fmt.Sprintf(`theme[div_line]="%s"`, v.Border()),
		fmt.Sprintf(`theme[temp_start]="%s"`, a["coqueiro"]),
		fmt.Sprintf(`theme[temp_mid]="%s"`, a["farol"]),
		fmt.Sprintf(`theme[temp_end]="%s"`, a["pitanga"]),
		fmt.Sprintf(`theme[cpu_start]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[cpu_mid]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[cpu_end]="%s"`, a["hibisco"]),
		fmt.Sprintf(`theme[free_start]="%s"`, a["coqueiro"]),
		fmt.Sprintf(`theme[free_mid]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[free_end]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[cached_start]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[cached_mid]="%s"`, a["jacaranda"]),
		fmt.Sprintf(`theme[cached_end]="%s"`, a["hibisco"]),
		fmt.Sprintf(`theme[available_start]="%s"`, a["farol"]),
		fmt.Sprintf(`theme[available_mid]="%s"`, a["dende"]),
		fmt.Sprintf(`theme[available_end]="%s"`, a["pitanga"]),
		fmt.Sprintf(`theme[used_start]="%s"`, a["dende"]),
		fmt.Sprintf(`theme[used_mid]="%s"`, ab["pitanga"]),
		fmt.Sprintf(`theme[used_end]="%s"`, a["pitanga"]),
		fmt.Sprintf(`theme[download_start]="%s"`, a["coqueiro"]),
		fmt.Sprintf(`theme[download_mid]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[download_end]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[upload_start]="%s"`, a["farol"]),
		fmt.Sprintf(`theme[upload_mid]="%s"`, a["dende"]),
		fmt.Sprintf(`theme[upload_end]="%s"`, a["hibisco"]),
		fmt.Sprintf(`theme[process_start]="%s"`, a["lagoa"]),
		fmt.Sprintf(`theme[process_mid]="%s"`, a["oceano"]),
		fmt.Sprintf(`theme[process_end]="%s"`, a["jacaranda"]),
	}, "\n")
}

func glow(v *palette.Variant) (string, error) {
	a := v.Accents
	doc := map[string]any{
		"document": map[string]any{
			"block_prefix": "\n",
			"block_suffix": "\n",
			"color":        v.FG(),
			"margin":       2,
		},
		"block_quote": map[string]any{
			"indent":       1,
			"indent_token": "│ ",
			"color":        v.FGMuted(),
		},
		"paragraph": map[string]any{},
		"list": map[string]any{
			"level_indent": 2,
		},
		"heading": map[string]any{
			"block_suffix": "\n",
			"color":        a["oceano"],
			"bold":         true,
		},
		"h1": map[string]any{
			"prefix":           " ",
			"suffix":           " ",
			"color":            v.CursorText(),
			"background_color": a["oceano"],
			"bold":             true,
		},
		"h2": map[string]any{"prefix": "## ", "color": a["lagoa"]},
		"h3": map[string]any{"prefix": "### ", "color": a["farol"]},
		"h4": map[string]any{"prefix": "#### ", "color": a["coqueiro"]},
		"h5": map[string]any{"prefix": "##### ", "color": a["jacaranda"]},
		"h6": map[string]any{"prefix": "###### ", "color": v.FGMuted()},
		"text": map[string]any{},
		"strikethrough": map[string]any{
			"crossed_out": true,
			"color":       v.FGSubtle(),
		},
		"emph": map[string]any{
			"italic": true,
			"color":  a["farol"],
		},
		"strong": map[string]any{
			"bold":  true,
			"color": v.FGBright(),
		},
		"hr": map[string]any{
			"color":  v.Border(),
			"format": "\n--------\n",
		},
		"item": map[string]any{
			"block_prefix": "• ",
		},
		"enumeration": map[string]any{
			"block_prefix": ". ",
		},
		"task": map[string]any{
			"ticked":   "[✓] ",
			"unticked": "[ ] ",
		},
		"link": map[string]any{
			"color":     a["lagoa"],
			"underline": true,
		},
		"link_text": map[string]any{
			"color": a["oceano"],
			"bold":  true,
		},
		"image": map[string]any{
			"color":     a["hibisco"],
			"underline": true,
		},
		"image_text": map[string]any{
			"color":  v.FGMuted(),
			"format": "Image: {{.text}} →",
		},
		"code": map[string]any{
			"prefix":           " ",
			"suffix":           " ",
			"color":            a["dende"],
			"background_color": v.BGAlt(),
		},
		"code_block": map[string]any{
			"color":  v.FG(),
			"margin": 2,
			"chroma": map[string]any{
				"text":                map[string]any{"color": v.FG()},
				"error":               map[string]any{"color": v.Semantic["error"]},
				"comment":             map[string]any{"color": v.FGSubtle()},
				"comment_preproc":     map[string]any{"color": a["jacaranda"]},
				"keyword":             map[string]any{"color": a["hibisco"]},
				"keyword_reserved":    map[string]any{"color": a["hibisco"]},
				"keyword_namespace":   map[string]any{"color": a["jacaranda"]},
				"keyword_type":        map[string]any{"color": a["farol"]},
				"operator":            map[string]any{"color": a["lagoa"]},
				"punctuation":         map[string]any{"color": v.FGMuted()},
				"name":                map[string]any{"color": v.FG()},
				"name_builtin":        map[string]any{"color": a["pitanga"]},
				"name_tag":            map[string]any{"color": a["oceano"]},
				"name_attribute":      map[string]any{"color": a["lagoa"]},
				"name_class":          map[string]any{"color": a["farol"]},
				"name_constant":       map[string]any{"color": a["dende"]},
				"name_decorator":      map[string]any{"color": a["farol"]},
				"name_exception":      map[string]any{"color": a["pitanga"]},
				"name_function":       map[string]any{"color": a["oceano"]},
				"name_other":          map[string]any{"color": v.FG()},
				"literal":             map[string]any{"color": a["dende"]},
				"literal_number":      map[string]any{"color": a["dende"]},
				"literal_date":        map[string]any{"color": a["dende"]},
				"literal_string":      map[string]any{"color": a["coqueiro"]},
				"literal_string_escape": map[string]any{"color": a["dende"]},
				"generic_deleted":     map[string]any{"color": v.Semantic["diff_delete"]},
				"generic_emph":        map[string]any{"italic": true},
				"generic_inserted":    map[string]any{"color": v.Semantic["diff_add"]},
				"generic_strong":      map[string]any{"bold": true},
				"generic_subheading":  map[string]any{"color": a["lagoa"]},
				"background":          map[string]any{"background_color": v.BGAlt()},
			},
		},
		"table": map[string]any{
			"center_separator": "┼",
			"column_separator": "│",
			"row_separator":    "─",
		},
		"definition_list":        map[string]any{},
		"definition_term":        map[string]any{},
		"definition_description": map[string]any{"block_prefix": "\n🠶 "},
		"html_block":             map[string]any{},
		"html_span":              map[string]any{},
	}
	return marshalPretty(doc)
}

func agyTheme(v *palette.Variant) (string, error) {
	a := v.Accents
	base := "solarized dark"
	if !v.IsDark() {
		base = "solarized light"
	}
	doc := map[string]any{
		"name":        v.DisplayName(),
		"base":        base,
		"light":       !v.IsDark(),
		"paintScreen": false,
		"cursor":      v.Cursor(),
		"colors": map[string]string{
			"bg":           v.BG(),
			"fg":           v.FG(),
			"accent":       v.UI["accent"],
			"border":       v.Border(),
			"userFg":       a["oceano"],
			"agentFg":      v.Semantic["ok"],
			"addBg":        color.Mix(v.BG(), v.Semantic["diff_add"], 0.14),
			"addWordBg":    color.Mix(v.BG(), v.Semantic["diff_add"], 0.28),
			"addFg":        v.Semantic["diff_add"],
			"removeBg":     color.Mix(v.BG(), v.Semantic["diff_delete"], 0.14),
			"removeWordBg": color.Mix(v.BG(), v.Semantic["diff_delete"], 0.28),
			"removeFg":     v.Semantic["diff_delete"],
			"lineNumFg":    v.FGSubtle(),
			"toolFg":       a["lagoa"],
			"taskFg":       a["oceano"],
			"errorFg":      v.Semantic["error"],
			"warningFg":    v.Semantic["warn"],
			"linkFg":       a["lagoa"],
			"mutedFg":      v.FGMuted(),
			"dimFg":        v.FGSubtle(),
		},
		"code": map[string]string{
			"keyword":  a["hibisco"],
			"string":   a["coqueiro"],
			"comment":  v.FGSubtle(),
			"number":   a["dende"],
			"type":     a["farol"],
			"func":     a["oceano"],
			"atom":     a["pitanga"],
			"variable": v.FG(),
			"builtin":  a["pitanga"],
			"operator": a["lagoa"],
			"meta":     a["jacaranda"],
			"property": a["lagoa"],
			"tag":      a["oceano"],
		},
	}
	return marshalPretty(doc)
}

func eza(v *palette.Variant) string {
	a := v.Accents
	s := v.Semantic
	fg := func(c string) string {
		return fmt.Sprintf(`{foreground: "%s"}`, c)
	}
	return strings.Join([]string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		fmt.Sprintf("# Uso: ln -sf /caminho/para/%s.yml ~/.config/eza/theme.yml", v.Slug()),
		"colourful: false",
		"",
		"filekinds:",
		"  normal: " + fg(v.FG()),
		fmt.Sprintf(`  directory: {foreground: "%s", is_bold: true}`, a["oceano"]),
		"  symlink: " + fg(a["lagoa"]),
		"  pipe: " + fg(a["farol"]),
		"  block_device: " + fg(a["dende"]),
		"  char_device: " + fg(a["dende"]),
		"  socket: " + fg(a["hibisco"]),
		"  special: " + fg(a["jacaranda"]),
		"  executable: " + fg(a["coqueiro"]),
		"  mount_point: " + fg(a["oceano"]),
		"",
		"perms:",
		"  user_read: " + fg(a["farol"]),
		"  user_write: " + fg(a["pitanga"]),
		"  user_execute_file: " + fg(a["coqueiro"]),
		"  user_execute_other: " + fg(a["coqueiro"]),
		"  group_read: " + fg(v.FGMuted()),
		"  group_write: " + fg(a["dende"]),
		"  group_execute: " + fg(a["coqueiro"]),
		"  other_read: " + fg(v.FGSubtle()),
		"  other_write: " + fg(a["pitanga"]),
		"  other_execute: " + fg(a["lagoa"]),
		"  special_user_file: " + fg(a["hibisco"]),
		"  special_other: " + fg(a["hibisco"]),
		"  attribute: " + fg(v.FGSubtle()),
		"",
		"size:",
		"  major: " + fg(v.FGMuted()),
		"  minor: " + fg(v.FGMuted()),
		"  number_byte: " + fg(v.FG()),
		"  number_kilo: " + fg(v.FG()),
		"  number_mega: " + fg(a["farol"]),
		"  number_giga: " + fg(a["pitanga"]),
		"  number_huge: " + fg(a["pitanga"]),
		"  unit_byte: " + fg(v.FGMuted()),
		"  unit_kilo: " + fg(a["coqueiro"]),
		"  unit_mega: " + fg(a["farol"]),
		"  unit_giga: " + fg(a["dende"]),
		"  unit_huge: " + fg(a["pitanga"]),
		"",
		"users:",
		"  user_you: " + fg(v.FGBright()),
		"  user_root: " + fg(s["error"]),
		"  user_other: " + fg(v.FGMuted()),
		"  group_yours: " + fg(v.FG()),
		"  group_other: " + fg(v.FGSubtle()),
		"  group_root: " + fg(s["error"]),
		"",
		"links:",
		"  normal: " + fg(a["lagoa"]),
		"  multi_link_file: " + fg(a["farol"]),
		"",
		"git:",
		"  new: " + fg(s["diff_add"]),
		"  modified: " + fg(s["diff_change"]),
		"  deleted: " + fg(s["diff_delete"]),
		"  renamed: " + fg(a["lagoa"]),
		"  typechange: " + fg(a["jacaranda"]),
		"  ignored: " + fg(v.FGSubtle()),
		"  conflicted: " + fg(s["error"]),
		"",
		"git_repo:",
		"  branch_main: " + fg(a["oceano"]),
		"  branch_other: " + fg(a["jacaranda"]),
		"  git_clean: " + fg(s["ok"]),
		"  git_dirty: " + fg(s["warn"]),
		"",
		"security_context:",
		"  colon: " + fg(v.FGSubtle()),
		"  user: " + fg(v.FG()),
		"  role: " + fg(a["lagoa"]),
		"  typ: " + fg(a["oceano"]),
		"  range: " + fg(a["jacaranda"]),
		"",
		"file_type:",
		"  image: " + fg(a["hibisco"]),
		"  video: " + fg(a["jacaranda"]),
		"  music: " + fg(a["lagoa"]),
		"  lossless: " + fg(a["lagoa"]),
		"  crypto: " + fg(a["farol"]),
		"  document: " + fg(v.FG()),
		"  compressed: " + fg(a["pitanga"]),
		"  temp: " + fg(v.FGSubtle()),
		"  compiled: " + fg(a["dende"]),
		"  build: " + fg(a["farol"]),
		"  source: " + fg(a["coqueiro"]),
		"",
		"punctuation: " + fg(v.FGSubtle()),
		"date: " + fg(v.FGMuted()),
		"inode: " + fg(v.FGSubtle()),
		"blocks: " + fg(v.FGSubtle()),
		"header: " + fg(v.FGBright()),
		"octal: " + fg(a["lagoa"]),
		"flags: " + fg(v.FGMuted()),
		"",
		"symlink_path: " + fg(a["lagoa"]),
		"control_char: " + fg(s["error"]),
		"broken_symlink: " + fg(s["error"]),
		"broken_path_overlay: " + fg(s["error"]),
	}, "\n")
}

func generateCLI(p *palette.Palette) []GeneratedFile {
	var files []GeneratedFile
	for _, v := range p.OrderedVariants() {
		glowJSON, _ := glow(v)
		agyJSON, _ := agyTheme(v)
		files = append(files,
			makeFile("themes/cli/tmux/"+v.Slug()+".conf", tmux(v), false),
			makeFile("themes/cli/fzf/"+v.Slug()+".sh", fzf(v), false),
			makeFile("themes/cli/bat/Matiz"+v.PascalName()+".tmTheme", batTMTheme(v), false),
			makeFile("themes/cli/lazygit/"+v.Slug()+".yml", lazygit(v), false),
			makeFile("themes/cli/btop/"+v.Slug()+".theme", btop(v), false),
			makeFile("themes/cli/glow/"+v.Slug()+".json", glowJSON, false),
			makeFile("themes/cli/agy/"+v.Slug()+".json", agyJSON, false),
			makeFile("themes/cli/eza/"+v.Slug()+".yml", eza(v), false),
		)
	}
	files = append(files,
		makeFile("themes/cli/delta/matiz.gitconfig", deltaGitconfig(p), false),
		makeFile("themes/cli/starship/matiz.toml", starship(p), false),
	)
	return files
}
