package generators

import (
	"fmt"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

// xmlEscape escapa caracteres especiais em valores de texto e atributos XML.
func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

// jetbrainsScheme gera o arquivo XML .icls para IDEs JetBrains (IntelliJ, GoLand, PyCharm, etc.).
func jetbrainsScheme(v *palette.Variant) string {
	parent := "Default"
	if v.IsDark() {
		parent = "Darcula"
	}
	hx := color.HexNoHash
	diffAddBG := hx(color.Mix(v.BG(), v.Semantic["diff_add"], 0.16))
	diffChgBG := hx(color.Mix(v.BG(), v.Semantic["diff_change"], 0.16))
	diffDelBG := hx(color.Mix(v.BG(), v.Semantic["diff_delete"], 0.16))
	searchBG := hx(color.Mix(v.BG(), v.Accents["farol"], 0.22))
	braceBG := hx(color.Mix(v.BG(), v.UI["accent"], 0.20))

	colorOpt := func(name, hexVal string) string {
		return fmt.Sprintf(`    <option name="%s" value="%s" />`, name, hx(hexVal))
	}

	attr := func(name, fg, bg, effectColor string, fontType, effectType int) string {
		var opts []string
		if fg != "" {
			opts = append(opts, fmt.Sprintf(`        <option name="FOREGROUND" value="%s" />`, fg))
		}
		if bg != "" {
			opts = append(opts, fmt.Sprintf(`        <option name="BACKGROUND" value="%s" />`, bg))
		}
		if fontType > 0 {
			opts = append(opts, fmt.Sprintf(`        <option name="FONT_TYPE" value="%d" />`, fontType))
		}
		if effectColor != "" {
			opts = append(opts, fmt.Sprintf(`        <option name="EFFECT_COLOR" value="%s" />`, effectColor))
		}
		if effectType > 0 {
			opts = append(opts, fmt.Sprintf(`        <option name="EFFECT_TYPE" value="%d" />`, effectType))
		}
		return fmt.Sprintf("    <option name=\"%s\">\n      <value>\n%s\n      </value>\n    </option>", name, strings.Join(opts, "\n"))
	}

	lines := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		fmt.Sprintf("<!-- Esquema de cores %s para IDEs JetBrains — gerado por Matiz, não edite manualmente. -->", xmlEscape(v.DisplayName())),
		fmt.Sprintf(`<scheme name="%s" version="142" parent_scheme="%s">`, xmlEscape(v.DisplayName()), parent),
		`  <metaInfo>`,
		`    <property name="ide">Idea</property>`,
		fmt.Sprintf(`    <property name="originalScheme">%s</property>`, xmlEscape(v.DisplayName())),
		`  </metaInfo>`,
		`  <colors>`,
		colorOpt("CARET_COLOR", v.Cursor()),
		colorOpt("CARET_ROW_COLOR", v.BGHL()),
		colorOpt("CONSOLE_BACKGROUND_KEY", v.BG()),
		colorOpt("GUTTER_BACKGROUND", v.BG()),
		colorOpt("INDENT_GUIDE", v.Border()),
		colorOpt("SELECTED_INDENT_GUIDE", v.BorderAccent()),
		colorOpt("LINE_NUMBERS_COLOR", v.FGSubtle()),
		colorOpt("LINE_NUMBER_ON_CARET_ROW_COLOR", v.FG()),
		colorOpt("METHOD_SEPARATORS_COLOR", v.Border()),
		colorOpt("RIGHT_MARGIN_COLOR", v.Border()),
		colorOpt("SELECTION_BACKGROUND", v.BGVisual()),
		colorOpt("SELECTION_FOREGROUND", v.FGBright()),
		colorOpt("TEARLINE_COLOR", v.Border()),
		colorOpt("VISUAL_INDENT_GUIDE", v.Border()),
		colorOpt("WHITESPACES", v.FGSubtle()),
		`  </colors>`,
		`  <attributes>`,
		attr("TEXT", hx(v.FG()), hx(v.BG()), "", 0, 0),
		// Comentários
		attr("DEFAULT_COMMENT", hx(v.FGSubtle()), "", "", 2, 0),
		attr("DEFAULT_LINE_COMMENT", hx(v.FGSubtle()), "", "", 2, 0),
		attr("DEFAULT_BLOCK_COMMENT", hx(v.FGSubtle()), "", "", 2, 0),
		attr("DEFAULT_DOC_COMMENT", hx(v.FGMuted()), "", "", 2, 0),
		attr("DEFAULT_DOC_COMMENT_TAG", hx(v.Accents["jacaranda"]), "", "", 1, 0),
		// Strings e caracteres
		attr("DEFAULT_STRING", hx(v.Accents["coqueiro"]), "", "", 0, 0),
		attr("DEFAULT_VALID_STRING_ESCAPE", hx(v.Accents["lagoa"]), "", "", 0, 0),
		attr("DEFAULT_INVALID_STRING_ESCAPE", hx(v.Semantic["error"]), "", hx(v.Semantic["error"]), 0, 2),
		// Números e constantes
		attr("DEFAULT_NUMBER", hx(v.Accents["dende"]), "", "", 0, 0),
		attr("DEFAULT_CONSTANT", hx(v.Accents["dende"]), "", "", 1, 0),
		// Palavras-chave e operadores
		attr("DEFAULT_KEYWORD", hx(v.Accents["jacaranda"]), "", "", 1, 0),
		attr("DEFAULT_OPERATION_SIGN", hx(v.Accents["lagoa"]), "", "", 0, 0),
		// Funções e métodos
		attr("DEFAULT_FUNCTION_DECLARATION", hx(v.Accents["oceano"]), "", "", 1, 0),
		attr("DEFAULT_FUNCTION_CALL", hx(v.Accents["oceano"]), "", "", 0, 0),
		attr("DEFAULT_STATIC_METHOD", hx(v.Accents["oceano"]), "", "", 2, 0),
		// Tipos e classes
		attr("DEFAULT_CLASS_NAME", hx(v.Accents["farol"]), "", "", 0, 0),
		attr("DEFAULT_INTERFACE_NAME", hx(v.Accents["lagoa"]), "", "", 0, 0),
		// Identificadores e variáveis
		attr("DEFAULT_IDENTIFIER", hx(v.FG()), "", "", 0, 0),
		attr("DEFAULT_LOCAL_VARIABLE", hx(v.FG()), "", "", 0, 0),
		attr("DEFAULT_PARAMETER", hx(v.Accents["pitanga"]), "", "", 0, 0),
		attr("DEFAULT_INSTANCE_FIELD", hx(v.Accents["hibisco"]), "", "", 0, 0),
		attr("DEFAULT_STATIC_FIELD", hx(v.Accents["hibisco"]), "", "", 2, 0),
		// Pontuação e marcação
		attr("DEFAULT_BRACES", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_BRACKETS", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_PARENTHS", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_COMMA", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_SEMICOLON", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_DOT", hx(v.FGMuted()), "", "", 0, 0),
		attr("DEFAULT_TAG", hx(v.Accents["pitanga"]), "", "", 0, 0),
		attr("DEFAULT_ATTRIBUTE", hx(v.Accents["farol"]), "", "", 0, 0),
		// Diagnósticos: erros, avisos e informações
		attr("ERRORS_ATTRIBUTES", "", "", hx(v.Semantic["error"]), 0, 2),
		attr("WARNING_ATTRIBUTES", "", "", hx(v.Semantic["warn"]), 0, 2),
		attr("INFO_ATTRIBUTES", "", "", hx(v.Semantic["info"]), 0, 2),
		attr("NOT_USED_ELEMENT_ATTRIBUTES", hx(v.FGSubtle()), "", "", 0, 0),
		attr("TODO_DEFAULT_ATTRIBUTES", hx(v.Accents["farol"]), "", "", 1, 0),
		// Diff e controle de versão
		attr("DIFF_INSERTED", "", diffAddBG, "", 0, 0),
		attr("DIFF_MODIFIED", "", diffChgBG, "", 0, 0),
		attr("DIFF_DELETED", "", diffDelBG, "", 0, 0),
		attr("DIFF_CONFLICT", "", hx(color.Mix(v.BG(), v.Semantic["error"], 0.22)), "", 0, 0),
		// Busca, correspondência de chaves e hiperlinks
		attr("SEARCH_RESULT_ATTRIBUTES", "", searchBG, "", 0, 0),
		attr("MATCHED_BRACE_ATTRIBUTES", hx(v.FGBright()), braceBG, "", 1, 0),
		attr("HYPERLINK_ATTRIBUTES", hx(v.Accents["oceano"]), "", hx(v.Accents["oceano"]), 0, 1),
		attr("FOLLOWED_HYPERLINK_ATTRIBUTES", hx(v.Accents["jacaranda"]), "", hx(v.Accents["jacaranda"]), 0, 1),
		`  </attributes>`,
		`</scheme>`,
	}
	return strings.Join(lines, "\n")
}

// sublimeColorScheme monta a estrutura JSON .sublime-color-scheme para o Sublime Text.
func sublimeColorScheme(v *palette.Variant) map[string]any {
	return map[string]any{
		"name":   v.DisplayName(),
		"author": "Matiz (kirimure.io)",
		"variables": map[string]string{
			"bg":          v.BG(),
			"bg_alt":      v.BGAlt(),
			"bg_elevated": v.BGElevated(),
			"bg_hl":       v.BGHL(),
			"bg_visual":   v.BGVisual(),
			"border":      v.Border(),
			"fg":          v.FG(),
			"fg_muted":    v.FGMuted(),
			"fg_subtle":   v.FGSubtle(),
			"fg_bright":   v.FGBright(),
			"cursor":      v.Cursor(),
			"accent":      v.UI["accent"],
			"oceano":      v.Accents["oceano"],
			"lagoa":       v.Accents["lagoa"],
			"coqueiro":    v.Accents["coqueiro"],
			"farol":       v.Accents["farol"],
			"dende":       v.Accents["dende"],
			"pitanga":     v.Accents["pitanga"],
			"hibisco":     v.Accents["hibisco"],
			"jacaranda":   v.Accents["jacaranda"],
			"error":       v.Semantic["error"],
			"warn":        v.Semantic["warn"],
			"info":        v.Semantic["info"],
			"ok":          v.Semantic["ok"],
			"diff_add":    v.Semantic["diff_add"],
			"diff_change": v.Semantic["diff_change"],
			"diff_delete": v.Semantic["diff_delete"],
			"diff_add_bg": color.Mix(v.BG(), v.Semantic["diff_add"], 0.16),
			"diff_chg_bg": color.Mix(v.BG(), v.Semantic["diff_change"], 0.16),
			"diff_del_bg": color.Mix(v.BG(), v.Semantic["diff_delete"], 0.16),
		},
		"globals": map[string]string{
			"background":                  "var(bg)",
			"foreground":                  "var(fg)",
			"caret":                       "var(cursor)",
			"block_caret":                 color.HexRGBA(v.Cursor(), 0.45),
			"line_highlight":              "var(bg_hl)",
			"selection":                   "var(bg_visual)",
			"selection_border":            "var(border)",
			"inactive_selection":          color.Mix(v.BG(), v.BGVisual(), 0.6),
			"find_highlight":              color.Mix(v.BG(), v.Accents["farol"], 0.35),
			"find_highlight_foreground":   "var(fg_bright)",
			"gutter":                      "var(bg)",
			"gutter_foreground":           "var(fg_subtle)",
			"gutter_foreground_highlight": "var(fg)",
			"guide":                       "var(border)",
			"active_guide":                v.BorderAccent(),
			"stack_guide":                 color.Mix(v.BG(), v.BorderAccent(), 0.5),
			"brackets_foreground":         "var(accent)",
			"brackets_options":            "underline",
			"bracket_contents_foreground": "var(farol)",
			"bracket_contents_options":    "underline",
			"misspelling":                 "var(error)",
			"accent":                      "var(accent)",
			"shadow":                      color.HexRGBA("#000000", 0.25),
		},
		"rules": []map[string]any{
			{
				"name":       "Comentários",
				"scope":      "comment, punctuation.definition.comment",
				"foreground": "var(fg_subtle)",
				"font_style": "italic",
			},
			{
				"name":       "Strings",
				"scope":      "string, string.quoted, string.template",
				"foreground": "var(coqueiro)",
			},
			{
				"name":       "Sequências de escape",
				"scope":      "constant.character.escape, string.regexp",
				"foreground": "var(lagoa)",
			},
			{
				"name":       "Números e constantes",
				"scope":      "constant.numeric, constant.language, constant.other",
				"foreground": "var(dende)",
			},
			{
				"name":       "Palavras-chave e armazenamento",
				"scope":      "keyword, storage.type, storage.modifier",
				"foreground": "var(jacaranda)",
				"font_style": "bold",
			},
			{
				"name":       "Operadores",
				"scope":      "keyword.operator",
				"foreground": "var(lagoa)",
			},
			{
				"name":       "Funções e métodos",
				"scope":      "entity.name.function, support.function, meta.function-call variable.function",
				"foreground": "var(oceano)",
			},
			{
				"name":       "Classes, tipos e interfaces",
				"scope":      "entity.name.class, entity.name.type, entity.name.struct, support.type, support.class",
				"foreground": "var(farol)",
			},
			{
				"name":       "Parâmetros",
				"scope":      "variable.parameter",
				"foreground": "var(pitanga)",
			},
			{
				"name":       "Propriedades e campos",
				"scope":      "variable.other.member, meta.object-literal.key, entity.other.attribute-name",
				"foreground": "var(hibisco)",
			},
			{
				"name":       "Tags HTML/XML",
				"scope":      "entity.name.tag",
				"foreground": "var(pitanga)",
			},
			{
				"name":       "Pontuação",
				"scope":      "punctuation",
				"foreground": "var(fg_muted)",
			},
			{
				"name":       "Markdown títulos",
				"scope":      "markup.heading",
				"foreground": "var(oceano)",
				"font_style": "bold",
			},
			{
				"name":       "Markdown ênfase",
				"scope":      "markup.italic",
				"foreground": "var(hibisco)",
				"font_style": "italic",
			},
			{
				"name":       "Markdown negrito",
				"scope":      "markup.bold",
				"foreground": "var(dende)",
				"font_style": "bold",
			},
			{
				"name":       "Markdown links",
				"scope":      "markup.underline.link",
				"foreground": "var(lagoa)",
			},
			{
				"name":       "Markdown código",
				"scope":      "markup.inline.raw, markup.raw",
				"foreground": "var(coqueiro)",
			},
			{
				"name":       "Diff adicionado",
				"scope":      "markup.inserted, diff.inserted",
				"foreground": "var(diff_add)",
				"background": "var(diff_add_bg)",
			},
			{
				"name":       "Diff alterado",
				"scope":      "markup.changed, diff.changed",
				"foreground": "var(diff_change)",
				"background": "var(diff_chg_bg)",
			},
			{
				"name":       "Diff removido",
				"scope":      "markup.deleted, diff.deleted",
				"foreground": "var(diff_delete)",
				"background": "var(diff_del_bg)",
			},
			{
				"name":       "Inválido / erro",
				"scope":      "invalid, invalid.illegal",
				"foreground": "var(error)",
			},
			{
				"name":       "Depreciado / aviso",
				"scope":      "invalid.deprecated",
				"foreground": "var(warn)",
			},
		},
	}
}

// emacsTheme gera o arquivo Elisp matiz-<key>-theme.el para o Emacs.
func emacsTheme(v *palette.Variant) string {
	slug := v.Slug()
	diffAddBG := color.Mix(v.BG(), v.Semantic["diff_add"], 0.16)
	diffChgBG := color.Mix(v.BG(), v.Semantic["diff_change"], 0.16)
	diffDelBG := color.Mix(v.BG(), v.Semantic["diff_delete"], 0.16)

	lines := []string{
		fmt.Sprintf(";;; %s-theme.el --- Tema %s para Emacs -*- lexical-binding: t; -*-", slug, v.DisplayName()),
		";; Gerado por Matiz — não edite manualmente.",
		"",
		";;; Commentary:",
		fmt.Sprintf(";; Variante circadiana %s (%s) da paleta Matiz (kirimure.io).", v.Label, v.TimeOfDay),
		"",
		";;; Code:",
		fmt.Sprintf("(deftheme %s", slug),
		fmt.Sprintf(`  "%s — %s (%s).")`, v.DisplayName(), v.Subtitle, v.TimeOfDay),
		"",
		"(let ((class '((class color) (min-colors 89))))",
		fmt.Sprintf("  (custom-theme-set-faces '%s", slug),
		// Faces principais de interface
		fmt.Sprintf(`   `+"`(default ((,class (:background %q :foreground %q))))", v.BG(), v.FG()),
		fmt.Sprintf(`   `+"`(cursor ((,class (:background %q :foreground %q))))", v.Cursor(), v.CursorText()),
		fmt.Sprintf(`   `+"`(region ((,class (:background %q :extend t))))", v.BGVisual()),
		fmt.Sprintf(`   `+"`(fringe ((,class (:background %q :foreground %q))))", v.BG(), v.FGSubtle()),
		fmt.Sprintf(`   `+"`(hl-line ((,class (:background %q :extend t))))", v.BGHL()),
		fmt.Sprintf(`   `+"`(line-number ((,class (:background %q :foreground %q))))", v.BG(), v.FGSubtle()),
		fmt.Sprintf(`   `+"`(line-number-current-line ((,class (:background %q :foreground %q :weight bold))))", v.BGHL(), v.FG()),
		fmt.Sprintf(`   `+"`(vertical-border ((,class (:foreground %q))))", v.Border()),
		fmt.Sprintf(`   `+"`(mode-line ((,class (:background %q :foreground %q :box (:line-width 1 :color %q)))))", v.BGAlt(), v.FG(), v.Border()),
		fmt.Sprintf(`   `+"`(mode-line-inactive ((,class (:background %q :foreground %q :box (:line-width 1 :color %q)))))", v.BG(), v.FGSubtle(), v.Border()),
		fmt.Sprintf(`   `+"`(minibuffer-prompt ((,class (:foreground %q :weight bold))))", v.UI["accent"]),
		fmt.Sprintf(`   `+"`(isearch ((,class (:background %q :foreground %q :weight bold))))", v.Accents["farol"], v.BG()),
		fmt.Sprintf(`   `+"`(lazy-highlight ((,class (:background %q :foreground %q))))", color.Mix(v.BG(), v.Accents["farol"], 0.28), v.FGBright()),
		fmt.Sprintf(`   `+"`(link ((,class (:foreground %q :underline t))))", v.Accents["oceano"]),
		fmt.Sprintf(`   `+"`(show-paren-match ((,class (:background %q :foreground %q :weight bold))))", color.Mix(v.BG(), v.UI["accent"], 0.24), v.FGBright()),
		fmt.Sprintf(`   `+"`(show-paren-mismatch ((,class (:background %q :foreground %q :weight bold))))", v.Semantic["error"], v.BG()),
		// Faces de diagnóstico
		fmt.Sprintf(`   `+"`(error ((,class (:foreground %q :weight bold))))", v.Semantic["error"]),
		fmt.Sprintf(`   `+"`(warning ((,class (:foreground %q :weight bold))))", v.Semantic["warn"]),
		fmt.Sprintf(`   `+"`(success ((,class (:foreground %q :weight bold))))", v.Semantic["ok"]),
		// Realce de sintaxe (font-lock)
		fmt.Sprintf(`   `+"`(font-lock-comment-face ((,class (:foreground %q :slant italic))))", v.FGSubtle()),
		fmt.Sprintf(`   `+"`(font-lock-comment-delimiter-face ((,class (:foreground %q :slant italic))))", v.FGSubtle()),
		fmt.Sprintf(`   `+"`(font-lock-doc-face ((,class (:foreground %q :slant italic))))", v.FGMuted()),
		fmt.Sprintf(`   `+"`(font-lock-string-face ((,class (:foreground %q))))", v.Accents["coqueiro"]),
		fmt.Sprintf(`   `+"`(font-lock-keyword-face ((,class (:foreground %q :weight bold))))", v.Accents["jacaranda"]),
		fmt.Sprintf(`   `+"`(font-lock-builtin-face ((,class (:foreground %q))))", v.Accents["lagoa"]),
		fmt.Sprintf(`   `+"`(font-lock-constant-face ((,class (:foreground %q))))", v.Accents["dende"]),
		fmt.Sprintf(`   `+"`(font-lock-function-name-face ((,class (:foreground %q :weight bold))))", v.Accents["oceano"]),
		fmt.Sprintf(`   `+"`(font-lock-variable-name-face ((,class (:foreground %q))))", v.Accents["pitanga"]),
		fmt.Sprintf(`   `+"`(font-lock-type-face ((,class (:foreground %q))))", v.Accents["farol"]),
		fmt.Sprintf(`   `+"`(font-lock-warning-face ((,class (:foreground %q :weight bold))))", v.Semantic["warn"]),
		// Diff e Org-mode
		fmt.Sprintf(`   `+"`(diff-added ((,class (:background %q :foreground %q))))", diffAddBG, v.Semantic["diff_add"]),
		fmt.Sprintf(`   `+"`(diff-changed ((,class (:background %q :foreground %q))))", diffChgBG, v.Semantic["diff_change"]),
		fmt.Sprintf(`   `+"`(diff-removed ((,class (:background %q :foreground %q))))", diffDelBG, v.Semantic["diff_delete"]),
		fmt.Sprintf(`   `+"`(org-level-1 ((,class (:foreground %q :weight bold))))", v.Accents["oceano"]),
		fmt.Sprintf(`   `+"`(org-level-2 ((,class (:foreground %q :weight bold))))", v.Accents["lagoa"]),
		fmt.Sprintf(`   `+"`(org-level-3 ((,class (:foreground %q :weight bold))))", v.Accents["jacaranda"]),
		fmt.Sprintf(`   `+"`(org-level-4 ((,class (:foreground %q :weight bold))))", v.Accents["farol"]),
		"   ))",
		"",
		fmt.Sprintf("(provide-theme '%s)", slug),
		fmt.Sprintf("(provide '%s-theme)", slug),
		fmt.Sprintf(";;; %s-theme.el ends here", slug),
	}
	return strings.Join(lines, "\n")
}

// notepadppXML gera o arquivo XML de estilo global para o Notepad++.
func notepadppXML(v *palette.Variant) string {
	hx := func(c string) string {
		return strings.ToUpper(color.HexNoHash(c))
	}
	ws := func(name string, styleID int, fg, bg string, fontStyle int) string {
		return fmt.Sprintf(
			`        <WidgetStyle name="%s" styleID="%d" fgColor="%s" bgColor="%s" fontName="" fontStyle="%d" fontSize="" />`,
			xmlEscape(name), styleID, hx(fg), hx(bg), fontStyle,
		)
	}
	lines := []string{
		`<?xml version="1.0" encoding="UTF-8" ?>`,
		fmt.Sprintf("<!-- Tema %s para Notepad++ — gerado por Matiz, não edite manualmente. -->", xmlEscape(v.DisplayName())),
		`<NotepadPlus>`,
		`    <GlobalStyles>`,
		ws("Global override", 0, v.FG(), v.BG(), 0),
		ws("Default Style", 32, v.FG(), v.BG(), 0),
		ws("Indent guideline style", 37, v.Border(), v.BG(), 0),
		ws("Brace highlight style", 34, v.FGBright(), color.Mix(v.BG(), v.UI["accent"], 0.24), 1),
		ws("Bad brace colour", 35, v.Semantic["error"], v.BG(), 1),
		ws("Current line background colour", 0, v.FG(), v.BGHL(), 0),
		ws("Selected text colour", 0, v.FGBright(), v.BGVisual(), 0),
		ws("Caret colour", 2069, v.Cursor(), v.BG(), 0),
		ws("Edge colour", 0, v.Border(), v.BG(), 0),
		ws("Line number margin", 33, v.FGSubtle(), v.BGAlt(), 0),
		ws("Bookmark margin", 0, v.Accents["oceano"], v.BGAlt(), 0),
		ws("Fold", 0, v.FGSubtle(), v.BGAlt(), 0),
		ws("Fold active", 0, v.UI["accent"], v.BGAlt(), 0),
		ws("Fold margin", 0, v.BGAlt(), v.BG(), 0),
		ws("Smart HighLighting", 29, v.FGBright(), color.Mix(v.BG(), v.Accents["oceano"], 0.25), 0),
		ws("Find Mark Style", 31, v.BG(), v.Accents["farol"], 0),
		ws("Mark Style 1", 25, v.BG(), v.Accents["oceano"], 0),
		ws("Mark Style 2", 24, v.BG(), v.Accents["coqueiro"], 0),
		ws("Mark Style 3", 23, v.BG(), v.Accents["farol"], 0),
		ws("Mark Style 4", 22, v.BG(), v.Accents["dende"], 0),
		ws("Mark Style 5", 21, v.BG(), v.Accents["jacaranda"], 0),
		ws("Incremental highlight all", 28, v.BG(), v.Accents["lagoa"], 0),
		ws("Tags match highlighting", 27, v.FGBright(), color.Mix(v.BG(), v.Accents["pitanga"], 0.22), 0),
		ws("Tags attribute", 26, v.BG(), v.Accents["farol"], 0),
		ws("Active tab focused indicator", 0, v.UI["accent"], v.BG(), 0),
		ws("Active tab unfocused indicator", 0, v.BorderAccent(), v.BG(), 0),
		ws("Active tab text", 0, v.FG(), v.BG(), 0),
		ws("Inactive tabs", 0, v.FGSubtle(), v.BGAlt(), 0),
		`    </GlobalStyles>`,
		`</NotepadPlus>`,
	}
	return strings.Join(lines, "\n")
}

// xcodeColorFloat converte um hex "#rrggbb" em string RGBA float para plist do Xcode.
func xcodeColorFloat(hex string, alpha float64) string {
	r, g, b := color.HexToRGBNorm(hex)
	return fmt.Sprintf("%.6f %.6f %.6f %.6f", r, g, b, alpha)
}

// xcodeColorTheme gera o arquivo XML plist .xccolortheme para o Xcode.
func xcodeColorTheme(v *palette.Variant) string {
	kv := func(indent, key, val string) string {
		return fmt.Sprintf("%s<key>%s</key>\n%s<string>%s</string>", indent, key, indent, val)
	}
	lines := []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`,
		fmt.Sprintf("<!-- Tema %s para Xcode — gerado por Matiz, não edite manualmente. -->", xmlEscape(v.DisplayName())),
		`<plist version="1.0">`,
		`<dict>`,
		kv("\t", "DVTConsoleDebuggerInputTextColor", xcodeColorFloat(v.FG(), 1.0)),
		kv("\t", "DVTConsoleDebuggerOutputTextColor", xcodeColorFloat(v.FGMuted(), 1.0)),
		kv("\t", "DVTConsoleDebuggerPromptTextColor", xcodeColorFloat(v.UI["accent"], 1.0)),
		kv("\t", "DVTConsoleExectuableInputTextColor", xcodeColorFloat(v.FG(), 1.0)),
		kv("\t", "DVTConsoleExectuableOutputTextColor", xcodeColorFloat(v.FGMuted(), 1.0)),
		"\t<key>DVTFontAndColorVersion</key>",
		"\t<integer>1</integer>",
		kv("\t", "DVTSourceTextBackground", xcodeColorFloat(v.BG(), 1.0)),
		kv("\t", "DVTSourceTextBlockDimBackgroundColor", xcodeColorFloat(v.BGAlt(), 1.0)),
		kv("\t", "DVTSourceTextCurrentLineHighlightColor", xcodeColorFloat(v.BGHL(), 1.0)),
		kv("\t", "DVTSourceTextInsertionPointColor", xcodeColorFloat(v.Cursor(), 1.0)),
		kv("\t", "DVTSourceTextInvisiblesColor", xcodeColorFloat(v.FGSubtle(), 1.0)),
		kv("\t", "DVTSourceTextSelectionColor", xcodeColorFloat(v.BGVisual(), 1.0)),
		"\t<key>DVTSourceTextSyntaxColors</key>",
		"\t<dict>",
		kv("\t\t", "xcode.syntax.attribute", xcodeColorFloat(v.Accents["farol"], 1.0)),
		kv("\t\t", "xcode.syntax.character", xcodeColorFloat(v.Accents["lagoa"], 1.0)),
		kv("\t\t", "xcode.syntax.comment", xcodeColorFloat(v.FGSubtle(), 1.0)),
		kv("\t\t", "xcode.syntax.comment.doc", xcodeColorFloat(v.FGMuted(), 1.0)),
		kv("\t\t", "xcode.syntax.comment.doc.keyword", xcodeColorFloat(v.Accents["jacaranda"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.class", xcodeColorFloat(v.Accents["farol"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.class.system", xcodeColorFloat(v.AccentsBright["farol"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.constant", xcodeColorFloat(v.Accents["dende"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.constant.system", xcodeColorFloat(v.AccentsBright["dende"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.function", xcodeColorFloat(v.Accents["oceano"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.function.system", xcodeColorFloat(v.AccentsBright["oceano"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.macro", xcodeColorFloat(v.Accents["hibisco"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.macro.system", xcodeColorFloat(v.AccentsBright["hibisco"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.type", xcodeColorFloat(v.Accents["farol"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.type.system", xcodeColorFloat(v.Accents["lagoa"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.variable", xcodeColorFloat(v.Accents["pitanga"], 1.0)),
		kv("\t\t", "xcode.syntax.identifier.variable.system", xcodeColorFloat(v.AccentsBright["pitanga"], 1.0)),
		kv("\t\t", "xcode.syntax.keyword", xcodeColorFloat(v.Accents["jacaranda"], 1.0)),
		kv("\t\t", "xcode.syntax.mark", xcodeColorFloat(v.Accents["farol"], 1.0)),
		kv("\t\t", "xcode.syntax.number", xcodeColorFloat(v.Accents["dende"], 1.0)),
		kv("\t\t", "xcode.syntax.plain", xcodeColorFloat(v.FG(), 1.0)),
		kv("\t\t", "xcode.syntax.preprocessor", xcodeColorFloat(v.Accents["hibisco"], 1.0)),
		kv("\t\t", "xcode.syntax.string", xcodeColorFloat(v.Accents["coqueiro"], 1.0)),
		kv("\t\t", "xcode.syntax.url", xcodeColorFloat(v.Accents["oceano"], 1.0)),
		"\t</dict>",
		`</dict>`,
		`</plist>`,
	}
	return strings.Join(lines, "\n")
}

// kateTheme monta a estrutura JSON KSyntaxHighlighting (.theme) para Kate / KDE.
func kateTheme(v *palette.Variant) map[string]any {
	style := func(textColor string, bold, italic bool) map[string]any {
		m := map[string]any{
			"text-color": textColor,
		}
		if bold {
			m["bold"] = true
		}
		if italic {
			m["italic"] = true
		}
		return m
	}
	return map[string]any{
		"metadata": map[string]any{
			"name":      v.DisplayName(),
			"revision":  1,
			"copyright": []string{"Matiz (kirimure.io)"},
			"license":   "MIT",
		},
		"editor-colors": map[string]string{
			"BackgroundColor":       v.BG(),
			"BracketMatching":       color.Mix(v.BG(), v.UI["accent"], 0.24),
			"CodeFolding":           v.BGAlt(),
			"CurrentLine":           v.BGHL(),
			"CurrentLineNumber":     v.FG(),
			"IconBorder":            v.BG(),
			"IndentationLine":       v.Border(),
			"LineNumbers":           v.FGSubtle(),
			"MarkBookmark":          v.Accents["oceano"],
			"MarkBreakpointActive":  v.Semantic["error"],
			"MarkError":             v.Semantic["error"],
			"MarkWarning":           v.Semantic["warn"],
			"ModifiedLines":         v.Semantic["diff_change"],
			"ReplaceHighlight":      color.Mix(v.BG(), v.Accents["coqueiro"], 0.28),
			"SavedLines":            v.Semantic["diff_add"],
			"SearchHighlight":       color.Mix(v.BG(), v.Accents["farol"], 0.28),
			"Separator":             v.Border(),
			"SpellChecking":         v.Semantic["error"],
			"TabMarker":             v.FGSubtle(),
			"TemplateBackground":    v.BGAlt(),
			"TextSelection":         v.BGVisual(),
			"WordWrapMarker":        v.Border(),
		},
		"text-styles": map[string]any{
			"Normal": map[string]any{
				"text-color":          v.FG(),
				"selected-text-color": v.FGBright(),
			},
			"Keyword":        style(v.Accents["jacaranda"], true, false),
			"Function":       style(v.Accents["oceano"], false, false),
			"Variable":       style(v.Accents["pitanga"], false, false),
			"ControlFlow":    style(v.Accents["jacaranda"], true, false),
			"Operator":       style(v.Accents["lagoa"], false, false),
			"BuiltIn":        style(v.Accents["lagoa"], false, false),
			"Extension":      style(v.Accents["oceano"], false, false),
			"Preprocessor":   style(v.Accents["hibisco"], false, false),
			"Attribute":      style(v.Accents["farol"], false, false),
			"Char":           style(v.Accents["lagoa"], false, false),
			"SpecialChar":    style(v.Accents["lagoa"], false, false),
			"String":         style(v.Accents["coqueiro"], false, false),
			"VerbatimString": style(v.Accents["coqueiro"], false, false),
			"SpecialString":  style(v.Accents["lagoa"], false, false),
			"Import":         style(v.Accents["jacaranda"], false, false),
			"DataType":       style(v.Accents["farol"], false, false),
			"DecVal":         style(v.Accents["dende"], false, false),
			"BaseN":          style(v.Accents["dende"], false, false),
			"Float":          style(v.Accents["dende"], false, false),
			"Constant":       style(v.Accents["dende"], true, false),
			"Comment":        style(v.FGSubtle(), false, true),
			"Documentation":  style(v.FGMuted(), false, true),
			"Annotation":     style(v.Accents["hibisco"], false, true),
			"CommentVar":     style(v.Accents["pitanga"], false, true),
			"RegionMarker":   style(v.Accents["farol"], true, false),
			"Information":    style(v.Semantic["info"], true, false),
			"Warning":        style(v.Semantic["warn"], true, false),
			"Alert":          style(v.Semantic["error"], true, false),
			"Error":          style(v.Semantic["error"], true, false),
			"Others":         style(v.FGMuted(), false, false),
		},
	}
}

// geanyConf gera o arquivo INI .conf para o editor Geany.
func geanyConf(v *palette.Variant) string {
	lines := []string{
		fmt.Sprintf("# Tema %s para Geany — gerado por Matiz, não edite manualmente.", v.DisplayName()),
		"",
		"[theme_info]",
		fmt.Sprintf("name=%s", v.DisplayName()),
		fmt.Sprintf("description=%s (%s) — paleta Matiz (kirimure.io)", v.Subtitle, v.TimeOfDay),
		"version=1.0",
		"author=Matiz (kirimure.io)",
		"url=https://kirimure.io",
		"",
		"[named_colors]",
		fmt.Sprintf("bg=%s", v.BG()),
		fmt.Sprintf("bg_alt=%s", v.BGAlt()),
		fmt.Sprintf("bg_elevated=%s", v.BGElevated()),
		fmt.Sprintf("bg_hl=%s", v.BGHL()),
		fmt.Sprintf("bg_visual=%s", v.BGVisual()),
		fmt.Sprintf("border=%s", v.Border()),
		fmt.Sprintf("fg=%s", v.FG()),
		fmt.Sprintf("fg_muted=%s", v.FGMuted()),
		fmt.Sprintf("fg_subtle=%s", v.FGSubtle()),
		fmt.Sprintf("fg_bright=%s", v.FGBright()),
		fmt.Sprintf("cursor=%s", v.Cursor()),
		fmt.Sprintf("accent=%s", v.UI["accent"]),
		fmt.Sprintf("oceano=%s", v.Accents["oceano"]),
		fmt.Sprintf("lagoa=%s", v.Accents["lagoa"]),
		fmt.Sprintf("coqueiro=%s", v.Accents["coqueiro"]),
		fmt.Sprintf("farol=%s", v.Accents["farol"]),
		fmt.Sprintf("dende=%s", v.Accents["dende"]),
		fmt.Sprintf("pitanga=%s", v.Accents["pitanga"]),
		fmt.Sprintf("hibisco=%s", v.Accents["hibisco"]),
		fmt.Sprintf("jacaranda=%s", v.Accents["jacaranda"]),
		fmt.Sprintf("error=%s", v.Semantic["error"]),
		fmt.Sprintf("warn=%s", v.Semantic["warn"]),
		fmt.Sprintf("info=%s", v.Semantic["info"]),
		fmt.Sprintf("ok=%s", v.Semantic["ok"]),
		fmt.Sprintf("diff_add=%s", v.Semantic["diff_add"]),
		fmt.Sprintf("diff_change=%s", v.Semantic["diff_change"]),
		fmt.Sprintf("diff_delete=%s", v.Semantic["diff_delete"]),
		"",
		"[named_styles]",
		"default=fg;bg;false;false",
		"error=error;bg;true;false",
		"selection=fg_bright;bg_visual;false;true",
		"current_line=fg;bg_hl;true",
		"brace_good=fg_bright;bg_visual;true;false",
		"brace_bad=error;bg;true;false",
		"margin_line_number=fg_subtle;bg_alt",
		"margin_folding=fg_subtle;bg_alt",
		"fold_symbol_highlight=bg_hl",
		"indent_guide=border",
		"caret=cursor;bg;false",
		"marker_line=fg;bg_hl",
		"marker_search=bg;farol",
		"marker_mark=bg;oceano",
		"call_tips=fg;bg_elevated",
		"white_space=fg_subtle;bg;true;false",
		"",
		"# Comentários",
		"comment=fg_subtle;bg;false;true",
		"comment_doc=fg_muted;bg;false;true",
		"comment_line=comment",
		"comment_line_doc=comment_doc",
		"comment_doc_keyword=jacaranda;bg;true;true",
		"comment_doc_keyword_error=error;bg;false;true",
		"",
		"# Literais e constantes",
		"number=dende",
		"number_1=number",
		"number_2=number_1",
		"string=coqueiro",
		"string_1=string",
		"string_2=lagoa",
		"string_eol=error;bg_alt",
		"character=lagoa",
		"backticks=coqueiro",
		"here_doc=string_2",
		"scalar=pitanga",
		"",
		"# Tipos, funções e palavras-chave",
		"type=farol",
		"class=type",
		"function=oceano",
		"parameter=pitanga",
		"keyword=jacaranda;bg;true;false",
		"keyword_1=keyword",
		"keyword_2=farol;bg;true;false",
		"keyword_3=lagoa",
		"keyword_4=keyword_1",
		"identifier=fg",
		"identifier_1=identifier",
		"identifier_2=identifier_1",
		"identifier_3=identifier_1",
		"identifier_4=identifier_1",
		"",
		"# Operadores, marcação e diff",
		"label=farol;bg;true;false",
		"preprocessor=hibisco",
		"regex=lagoa",
		"operator=lagoa",
		"decorator=hibisco",
		"other=fg_muted",
		"extra=warn",
		"tag=pitanga",
		"tag_unknown=error",
		"tag_end=pitanga",
		"attribute=farol",
		"attribute_unknown=error",
		"value=coqueiro",
		"entity=dende",
		"line_added=diff_add;bg",
		"line_removed=diff_delete;bg",
		"line_changed=diff_change;bg",
	}
	return strings.Join(lines, "\n")
}

// generateIDEs gera os 28 arquivos de tema de editores/IDEs (7 ferramentas × 4 variantes).
func generateIDEs(p *palette.Palette) ([]GeneratedFile, error) {
	variants := p.OrderedVariants()
	files := make([]GeneratedFile, 0, len(variants)*7)
	for _, v := range variants {
		pascal := v.PascalName()

		sublimeJSON, err := marshalPretty(sublimeColorScheme(v))
		if err != nil {
			return nil, fmt.Errorf("gerar Sublime Text (%s): %w", v.Key, err)
		}
		kateJSON, err := marshalPretty(kateTheme(v))
		if err != nil {
			return nil, fmt.Errorf("gerar Kate (%s): %w", v.Key, err)
		}

		files = append(files,
			makeFile("themes/editors/jetbrains/Matiz"+pascal+".icls", jetbrainsScheme(v), false),
			makeFile("themes/editors/sublime-text/Matiz"+pascal+".sublime-color-scheme", sublimeJSON, false),
			makeFile("themes/editors/emacs/matiz-"+v.Key+"-theme.el", emacsTheme(v), false),
			makeFile("themes/editors/notepadpp/Matiz"+pascal+".xml", notepadppXML(v), false),
			makeFile("themes/editors/xcode/Matiz"+pascal+".xccolortheme", xcodeColorTheme(v), false),
			makeFile("themes/editors/kate/matiz-"+v.Key+".theme", kateJSON, false),
			makeFile("themes/editors/geany/matiz-"+v.Key+".conf", geanyConf(v), false),
		)
	}
	return files, nil
}
