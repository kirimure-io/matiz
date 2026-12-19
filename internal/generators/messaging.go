package generators

import (
	"fmt"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

func discordThemeCSS(v *palette.Variant) string {
	themeClass := ".theme-light"
	if v.IsDark() {
		themeClass = ".theme-dark"
	}
	bgSecondaryAlt := color.Mix(v.BGAlt(), v.BG(), 0.35)
	bgTertiary := color.Mix(v.BGAlt(), v.BGElevated(), 0.25)
	brandHover := color.Mix(v.UI["accent"], v.BGElevated(), 0.15)
	brandActive := color.Mix(v.UI["accent"], v.BG(), 0.18)

	lines := []string{
		"/**",
		fmt.Sprintf(" * @name %s", v.DisplayName()),
		fmt.Sprintf(" * @description %s — %s", v.Subtitle, v.Description),
		" * @author kirimure.io",
		" * @version 1.0.0",
		" * @source https://github.com/kirimure/matiz",
		" */",
		"",
		fmt.Sprintf("/* Gerado por Matiz (%s) — compatível com Vesktop e BetterDiscord */", v.Slug()),
		fmt.Sprintf(":root,\n%s {", themeClass),
		"  /* Superfícies */",
		fmt.Sprintf("  --background-primary: %s;", v.BG()),
		fmt.Sprintf("  --background-secondary: %s;", v.BGAlt()),
		fmt.Sprintf("  --background-secondary-alt: %s;", bgSecondaryAlt),
		fmt.Sprintf("  --background-tertiary: %s;", bgTertiary),
		fmt.Sprintf("  --background-floating: %s;", v.BGElevated()),
		fmt.Sprintf("  --background-accent: %s;", v.BGVisual()),
		fmt.Sprintf("  --background-modifier-hover: %s;", color.HexRGBA(v.FG(), 0.06)),
		fmt.Sprintf("  --background-modifier-active: %s;", color.HexRGBA(v.FG(), 0.10)),
		fmt.Sprintf("  --background-modifier-selected: %s;", color.HexRGBA(v.UI["accent"], 0.16)),
		fmt.Sprintf("  --background-modifier-accent: %s;", v.Border()),
		fmt.Sprintf("  --background-mentioned: %s;", color.HexRGBA(v.UI["accent_warm"], 0.12)),
		fmt.Sprintf("  --background-mentioned-hover: %s;", color.HexRGBA(v.UI["accent_warm"], 0.18)),
		fmt.Sprintf("  --background-message-hover: %s;", color.HexRGBA(v.FG(), 0.04)),
		fmt.Sprintf("  --channeltextarea-background: %s;", v.BGHL()),
		fmt.Sprintf("  --input-background: %s;", v.BGHL()),
		fmt.Sprintf("  --modal-background: %s;", v.BGElevated()),
		fmt.Sprintf("  --modal-footer-background: %s;", v.BGAlt()),
		"",
		"  /* Texto */",
		fmt.Sprintf("  --header-primary: %s;", v.FGBright()),
		fmt.Sprintf("  --header-secondary: %s;", v.FGMuted()),
		fmt.Sprintf("  --text-normal: %s;", v.FG()),
		fmt.Sprintf("  --text-muted: %s;", v.FGMuted()),
		fmt.Sprintf("  --text-link: %s;", v.Accents["oceano"]),
		fmt.Sprintf("  --text-positive: %s;", v.Semantic["ok"]),
		fmt.Sprintf("  --text-warning: %s;", v.Semantic["warn"]),
		fmt.Sprintf("  --text-danger: %s;", v.Semantic["error"]),
		"",
		"  /* Interação e canais */",
		fmt.Sprintf("  --interactive-normal: %s;", v.FGMuted()),
		fmt.Sprintf("  --interactive-hover: %s;", v.FG()),
		fmt.Sprintf("  --interactive-active: %s;", v.FGBright()),
		fmt.Sprintf("  --interactive-muted: %s;", v.FGSubtle()),
		fmt.Sprintf("  --channels-default: %s;", v.FGMuted()),
		fmt.Sprintf("  --channel-icon: %s;", v.FGSubtle()),
		fmt.Sprintf("  --focus-primary: %s;", v.UI["accent"]),
		"",
		"  /* Marca e destaques Matiz */",
		fmt.Sprintf("  --brand-experiment: %s;", v.UI["accent"]),
		fmt.Sprintf("  --brand-500: %s;", v.UI["accent"]),
		fmt.Sprintf("  --brand-560: %s;", brandHover),
		fmt.Sprintf("  --brand-600: %s;", brandActive),
		fmt.Sprintf("  --matiz-accent-warm: %s;", v.UI["accent_warm"]),
		fmt.Sprintf("  --matiz-border: %s;", v.Border()),
		"",
		"  /* Barras de rolagem */",
		fmt.Sprintf("  --scrollbar-thin-thumb: %s;", v.BorderAccent()),
		"  --scrollbar-thin-track: transparent;",
		fmt.Sprintf("  --scrollbar-auto-thumb: %s;", v.BorderAccent()),
		fmt.Sprintf("  --scrollbar-auto-track: %s;", v.BGAlt()),
		"}",
	}
	return strings.Join(lines, "\n")
}

func slackThemeTXT(v *palette.Variant) string {
	slots := []string{
		v.BGAlt(),           // 1. Column BG
		v.BGHL(),            // 2. Menu BG Hover
		v.UI["accent"],      // 3. Active Item
		v.CursorText(),      // 4. Active Item Text
		v.BGVisual(),        // 5. Hover Item
		v.FG(),              // 6. Text Color
		v.Semantic["ok"],    // 7. Active Presence
		v.UI["accent_warm"], // 8. Mention Badge
	}
	lines := []string{
		fmt.Sprintf("# %s — %s", v.DisplayName(), v.Subtitle),
		"# Cole a linha abaixo em: Slack → Preferências → Temas → Criar um tema personalizado",
		"",
		strings.Join(slots, ","),
		"",
		"# Significado de cada slot (da esquerda para a direita):",
		fmt.Sprintf("# 1. Column BG (fundo da barra lateral):        %s", slots[0]),
		fmt.Sprintf("# 2. Menu BG Hover (fundo do menu ao passar):   %s", slots[1]),
		fmt.Sprintf("# 3. Active Item (canal/conversa ativa):        %s", slots[2]),
		fmt.Sprintf("# 4. Active Item Text (texto do item ativo):    %s", slots[3]),
		fmt.Sprintf("# 5. Hover Item (item sob o cursor):            %s", slots[4]),
		fmt.Sprintf("# 6. Text Color (texto padrão da barra):        %s", slots[5]),
		fmt.Sprintf("# 7. Active Presence (indicador online):        %s", slots[6]),
		fmt.Sprintf("# 8. Mention Badge (selo de menções/não lidas): %s", slots[7]),
	}
	return strings.Join(lines, "\n")
}

func telegramTheme(v *palette.Variant) string {
	shadow := fmt.Sprintf("#%s33", color.HexNoHash(v.BG()))
	msgInSel := color.Mix(v.BGAlt(), v.UI["accent"], 0.22)
	msgOutBG := color.Mix(v.BG(), v.UI["accent"], 0.16)
	msgOutSel := color.Mix(v.BG(), v.UI["accent"], 0.28)
	activeHover := color.Mix(v.UI["accent"], v.BGElevated(), 0.16)
	activeRipple := color.Mix(v.UI["accent"], v.BG(), 0.20)
	attentionBgOver := fmt.Sprintf("#%s1f", color.HexNoHash(v.Semantic["error"]))
	attentionRipple := fmt.Sprintf("#%s33", color.HexNoHash(v.Semantic["error"]))
	msgServiceBg := fmt.Sprintf("#%scc", color.HexNoHash(v.BGElevated()))
	slideFade := fmt.Sprintf("#%s3c", color.HexNoHash(v.BG()))
	scrollBar := fmt.Sprintf("#%s55", color.HexNoHash(v.BorderAccent()))
	scrollBarOver := fmt.Sprintf("#%s88", color.HexNoHash(v.BorderAccent()))

	lines := []string{
		fmt.Sprintf("// %s — %s", v.DisplayName(), v.Subtitle),
		"// Uso no Telegram Desktop: renomeie para colors.tdesktop-theme ou envie o arquivo em qualquer chat e clique para aplicar.",
		"",
		// Janela e superfícies gerais
		fmt.Sprintf("windowBg: %s;", v.BG()),
		fmt.Sprintf("windowFg: %s;", v.FG()),
		fmt.Sprintf("windowBgOver: %s;", v.BGHL()),
		fmt.Sprintf("windowBgRipple: %s;", v.BGVisual()),
		fmt.Sprintf("windowFgOver: %s;", v.FGBright()),
		fmt.Sprintf("windowSubTextFg: %s;", v.FGMuted()),
		fmt.Sprintf("windowSubTextFgOver: %s;", v.FG()),
		fmt.Sprintf("windowBoldFg: %s;", v.FGBright()),
		fmt.Sprintf("windowBoldFgOver: %s;", v.FGBright()),
		fmt.Sprintf("windowBgActive: %s;", v.UI["accent"]),
		fmt.Sprintf("windowFgActive: %s;", v.CursorText()),
		fmt.Sprintf("windowActiveTextFg: %s;", v.Accents["oceano"]),
		fmt.Sprintf("windowShadowFg: %s;", shadow),
		fmt.Sprintf("shadowFg: %s;", shadow),
		fmt.Sprintf("slideFadeOutBg: %s;", slideFade),
		fmt.Sprintf("slideFadeOutShadowFg: %s;", shadow),
		"",
		// Barras de rolagem
		fmt.Sprintf("scrollBarBg: %s;", scrollBar),
		fmt.Sprintf("scrollBarBgOver: %s;", scrollBarOver),
		fmt.Sprintf("scrollBg: %s;", v.BGAlt()),
		fmt.Sprintf("scrollBgOver: %s;", v.BGAlt()),
		"",
		// Botões
		fmt.Sprintf("activeButtonBg: %s;", v.UI["accent"]),
		fmt.Sprintf("activeButtonBgOver: %s;", activeHover),
		fmt.Sprintf("activeButtonBgRipple: %s;", activeRipple),
		fmt.Sprintf("activeButtonFg: %s;", v.CursorText()),
		fmt.Sprintf("activeButtonFgOver: %s;", v.CursorText()),
		fmt.Sprintf("lightButtonBg: %s;", v.BG()),
		fmt.Sprintf("lightButtonBgOver: %s;", v.BGHL()),
		fmt.Sprintf("lightButtonBgRipple: %s;", v.BGVisual()),
		fmt.Sprintf("lightButtonFg: %s;", v.UI["accent"]),
		fmt.Sprintf("lightButtonFgOver: %s;", v.AccentsBright["oceano"]),
		fmt.Sprintf("attentionButtonFg: %s;", v.Semantic["error"]),
		fmt.Sprintf("attentionButtonFgOver: %s;", v.Semantic["error"]),
		fmt.Sprintf("attentionButtonBgOver: %s;", attentionBgOver),
		fmt.Sprintf("attentionButtonBgRipple: %s;", attentionRipple),
		fmt.Sprintf("outlineButtonBg: %s;", v.BG()),
		fmt.Sprintf("outlineButtonBgOver: %s;", v.BGHL()),
		fmt.Sprintf("outlineButtonOutlineFg: %s;", v.BorderAccent()),
		fmt.Sprintf("outlineButtonBgRipple: %s;", v.BGVisual()),
		"",
		// Menus
		fmt.Sprintf("menuBg: %s;", v.BGElevated()),
		fmt.Sprintf("menuBgOver: %s;", v.BGHL()),
		fmt.Sprintf("menuBgRipple: %s;", v.BGVisual()),
		fmt.Sprintf("menuIconFg: %s;", v.FGMuted()),
		fmt.Sprintf("menuIconFgOver: %s;", v.FGBright()),
		fmt.Sprintf("menuSubmenuArrowFg: %s;", v.FGSubtle()),
		fmt.Sprintf("menuFgDisabled: %s;", v.FGSubtle()),
		fmt.Sprintf("menuSeparatorFg: %s;", v.Border()),
		"",
		// Lista de conversas
		fmt.Sprintf("dialogsBg: %s;", v.BGAlt()),
		fmt.Sprintf("dialogsNameFg: %s;", v.FGBright()),
		fmt.Sprintf("dialogsChatIconFg: %s;", v.FGMuted()),
		fmt.Sprintf("dialogsDateFg: %s;", v.FGSubtle()),
		fmt.Sprintf("dialogsTextFg: %s;", v.FGMuted()),
		fmt.Sprintf("dialogsTextFgService: %s;", v.Accents["oceano"]),
		fmt.Sprintf("dialogsUnreadBg: %s;", v.UI["accent_warm"]),
		fmt.Sprintf("dialogsUnreadBgMuted: %s;", v.BorderAccent()),
		fmt.Sprintf("dialogsUnreadFg: %s;", v.CursorText()),
		fmt.Sprintf("dialogsBgOver: %s;", v.BGHL()),
		fmt.Sprintf("dialogsNameFgOver: %s;", v.FGBright()),
		fmt.Sprintf("dialogsTextFgOver: %s;", v.FG()),
		fmt.Sprintf("dialogsBgActive: %s;", v.UI["accent"]),
		fmt.Sprintf("dialogsNameFgActive: %s;", v.CursorText()),
		fmt.Sprintf("dialogsChatIconFgActive: %s;", v.CursorText()),
		fmt.Sprintf("dialogsDateFgActive: %s;", v.CursorText()),
		fmt.Sprintf("dialogsTextFgActive: %s;", v.CursorText()),
		fmt.Sprintf("dialogsUnreadBgActive: %s;", v.CursorText()),
		fmt.Sprintf("dialogsUnreadFgActive: %s;", v.UI["accent"]),
		"",
		// Área de histórico e composição
		fmt.Sprintf("historyComposeAreaBg: %s;", v.BGAlt()),
		fmt.Sprintf("historyComposeAreaFg: %s;", v.FG()),
		fmt.Sprintf("historyComposeAreaFgService: %s;", v.FGMuted()),
		fmt.Sprintf("historyComposeIconFg: %s;", v.FGMuted()),
		fmt.Sprintf("historyComposeIconFgOver: %s;", v.FGBright()),
		fmt.Sprintf("historySendIconFg: %s;", v.UI["accent"]),
		fmt.Sprintf("historySendIconFgOver: %s;", activeHover),
		fmt.Sprintf("historyPinnedBg: %s;", v.BGAlt()),
		fmt.Sprintf("historyReplyBg: %s;", v.BGAlt()),
		"",
		// Balões de mensagem
		fmt.Sprintf("msgInBg: %s;", v.BGAlt()),
		fmt.Sprintf("msgInBgSelected: %s;", msgInSel),
		fmt.Sprintf("msgOutBg: %s;", msgOutBG),
		fmt.Sprintf("msgOutBgSelected: %s;", msgOutSel),
		fmt.Sprintf("msgInServiceFg: %s;", v.Accents["oceano"]),
		fmt.Sprintf("msgOutServiceFg: %s;", v.Accents["lagoa"]),
		fmt.Sprintf("msgInDateFg: %s;", v.FGSubtle()),
		fmt.Sprintf("msgOutDateFg: %s;", v.FGMuted()),
		fmt.Sprintf("msgInReplyBarColor: %s;", v.UI["accent"]),
		fmt.Sprintf("msgOutReplyBarColor: %s;", v.UI["accent_warm"]),
		fmt.Sprintf("msgServiceFg: %s;", v.FG()),
		fmt.Sprintf("msgServiceBg: %s;", msgServiceBg),
		fmt.Sprintf("historyTextInFg: %s;", v.FG()),
		fmt.Sprintf("historyTextOutFg: %s;", v.FG()),
		fmt.Sprintf("historyLinkInFg: %s;", v.Accents["oceano"]),
		fmt.Sprintf("historyLinkOutFg: %s;", v.AccentsBright["oceano"]),
		fmt.Sprintf("historyFileNameInFg: %s;", v.FGBright()),
		fmt.Sprintf("historyFileNameOutFg: %s;", v.FGBright()),
		"",
		// Perfil, barra superior e notificações
		fmt.Sprintf("profileVerifiedCheckBg: %s;", v.Semantic["ok"]),
		fmt.Sprintf("profileVerifiedCheckFg: %s;", v.CursorText()),
		fmt.Sprintf("mainMenuBg: %s;", v.BGAlt()),
		fmt.Sprintf("mainMenuCoverBg: %s;", v.UI["accent"]),
		fmt.Sprintf("mainMenuCoverFg: %s;", v.CursorText()),
		fmt.Sprintf("topBarBg: %s;", v.BGAlt()),
		fmt.Sprintf("titleBg: %s;", v.BGAlt()),
		fmt.Sprintf("titleBgActive: %s;", v.BGAlt()),
		fmt.Sprintf("titleButtonFg: %s;", v.FGMuted()),
		fmt.Sprintf("titleButtonFgOver: %s;", v.FGBright()),
		fmt.Sprintf("titleButtonCloseBgOver: %s;", v.Semantic["error"]),
		fmt.Sprintf("titleButtonCloseFgOver: %s;", v.CursorText()),
		fmt.Sprintf("notificationBg: %s;", v.BGElevated()),
		fmt.Sprintf("linkFg: %s;", v.Accents["oceano"]),
	}
	return strings.Join(lines, "\n")
}

// generateMessaging gera os temas de mensageria (Discord/Vesktop, Slack e Telegram Desktop)
// para todas as 4 variantes circadianas do Matiz.
func generateMessaging(p *palette.Palette) ([]GeneratedFile, error) {
	variants := p.OrderedVariants()
	files := make([]GeneratedFile, 0, len(variants)*3)
	for _, v := range variants {
		files = append(files,
			makeFile(fmt.Sprintf("themes/apps/discord/matiz-%s.theme.css", v.Key), discordThemeCSS(v), false),
			makeFile(fmt.Sprintf("themes/apps/slack/matiz-%s.txt", v.Key), slackThemeTXT(v), false),
			makeFile(fmt.Sprintf("themes/apps/telegram/matiz-%s.tdesktop-theme", v.Key), telegramTheme(v), false),
		)
	}
	return files, nil
}
