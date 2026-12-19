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

func generateCLI(p *palette.Palette) []GeneratedFile {
	var files []GeneratedFile
	for _, v := range p.OrderedVariants() {
		files = append(files,
			makeFile("themes/cli/tmux/"+v.Slug()+".conf", tmux(v), false),
			makeFile("themes/cli/fzf/"+v.Slug()+".sh", fzf(v), false),
			makeFile("themes/cli/bat/Matiz"+v.PascalName()+".tmTheme", batTMTheme(v), false),
			makeFile("themes/cli/lazygit/"+v.Slug()+".yml", lazygit(v), false),
		)
	}
	files = append(files,
		makeFile("themes/cli/delta/matiz.gitconfig", deltaGitconfig(p), false),
		makeFile("themes/cli/starship/matiz.toml", starship(p), false),
	)
	return files
}
