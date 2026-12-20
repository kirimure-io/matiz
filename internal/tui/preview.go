package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

// SupportsTruecolor verifica se deve emitir sequências ANSI coloridas.
func SupportsTruecolor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	return true
}

// Colorize aplica cor truecolor ANSI usando um hex da paleta Matiz quando suportado.
func Colorize(hex, text string, useColor bool) string {
	if !useColor {
		return text
	}
	r, g, b := color.HexToRGB(hex)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}

// RenderPalettePreview gera uma prévia compacta das 4 variantes circadianas
// em truecolor ANSI (ou texto simples quando useColor é false / NO_COLOR está ativo).
func RenderPalettePreview(pal *palette.Palette, useColor bool) string {
	maxName := 0
	for _, key := range palette.VariantOrder {
		if v := pal.Variants[key]; v != nil {
			if n := len([]rune(v.DisplayName())); n > maxName {
				maxName = n
			}
		}
	}

	var b strings.Builder
	for _, key := range palette.VariantOrder {
		v := pal.Variants[key]
		if v == nil {
			continue
		}
		bg := v.Surfaces["bg"]
		fg := v.Text["fg"]
		if !useColor {
			fmt.Fprintf(&b, "  %-*s bg=%s fg=%s\n", maxName, v.DisplayName(), bg, fg)
			continue
		}
		br, bgc, bb := color.HexToRGB(bg)
		fr, fgC, fb := color.HexToRGB(fg)
		fmt.Fprintf(&b, "  \x1b[48;2;%d;%d;%dm\x1b[38;2;%d;%d;%dm %-*s  %s \x1b[0m ", br, bgc, bb, fr, fgC, fb, maxName, v.DisplayName(), bg)
		for _, acc := range palette.AccentOrder {
			hx := v.Accents[acc]
			ar, ag, ab := color.HexToRGB(hx)
			fmt.Fprintf(&b, "\x1b[48;2;%d;%d;%dm  \x1b[0m", ar, ag, ab)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
