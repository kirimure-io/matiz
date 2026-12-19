package palette

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/kirimure/matiz/internal/color"
)

const (
	FGCRMin          = 9.5
	FGCRMax          = 13.6
	FGMutedCRMin     = 4.5
	FGSubtleCRMin    = 4.0
	AccentCRBGMin    = 4.5
	AccentCRAltMin   = 4.2
	AccentCRElevMin  = 4.0
	AccentCRVisMin   = 3.6
	AccentMinHueGap  = 28.0
	AccentMaxChroma  = 0.14
	AccentMaxLSpread = 0.11
)

// CheckResult representa uma única verificação WCAG/OKLCH/OLED.
type CheckResult struct {
	Variant string
	Item    string
	Detail  string
	Passed  bool
}

// AuditVariant executa as 13 verificações de uma variante.
func AuditVariant(v *Variant) []CheckResult {
	var results []CheckResult
	bg := v.BG()
	bgAlt := v.BGAlt()

	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "oled:canvas",
		Detail:  fmt.Sprintf("bg=%s (sem #000000/#ffffff puro)", bg),
		Passed:  bg != "#000000" && bg != "#ffffff",
	})

	fgCR := color.ContrastRatio(v.FG(), bg)
	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "text:fg",
		Detail:  fmt.Sprintf("%s em %s CR=%.2f:1 (alvo %.1f..%.1f)", v.FG(), bg, fgCR, FGCRMin, FGCRMax),
		Passed:  fgCR >= FGCRMin && fgCR <= FGCRMax,
	})

	mutedCR := color.ContrastRatio(v.FGMuted(), bg)
	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "text:fg_muted",
		Detail:  fmt.Sprintf("%s em %s CR=%.2f:1 (>= %.1f)", v.FGMuted(), bg, mutedCR, FGMutedCRMin),
		Passed:  mutedCR >= FGMutedCRMin,
	})

	subtleCR := color.ContrastRatio(v.FGSubtle(), bg)
	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "text:fg_subtle",
		Detail:  fmt.Sprintf("%s em %s CR=%.2f:1 (>= %.1f)", v.FGSubtle(), bg, subtleCR, FGSubtleCRMin),
		Passed:  subtleCR >= FGSubtleCRMin,
	})

	minL, maxL := 1.0, 0.0
	var hues []float64
	bgElev := v.BGElevated()
	bgVis := v.BGVisual()
	for _, name := range AccentOrder {
		hx := v.Accents[name]
		crBG := color.ContrastRatio(hx, bg)
		crAlt := color.ContrastRatio(hx, bgAlt)
		crElev := color.ContrastRatio(hx, bgElev)
		crVis := color.ContrastRatio(hx, bgVis)
		l, c, h := color.HexToOKLCH(hx)
		hues = append(hues, h)
		if l < minL {
			minL = l
		}
		if l > maxL {
			maxL = l
		}
		ok := crBG >= AccentCRBGMin && crAlt >= AccentCRAltMin && crElev >= AccentCRElevMin && crVis >= AccentCRVisMin && c <= AccentMaxChroma
		results = append(results, CheckResult{
			Variant: v.Key,
			Item:    "accent:" + name,
			Detail:  fmt.Sprintf("%s CR(bg)=%.2f CR(alt)=%.2f CR(el)=%.2f CR(vis)=%.2f OKLCH=(%.3f, %.3f, %5.1f°)", hx, crBG, crAlt, crElev, crVis, l, c, h),
			Passed:  ok,
		})
	}

	sort.Float64s(hues)
	minGap := 360.0
	for i := range hues {
		next := hues[(i+1)%len(hues)]
		gap := math.Mod(next-hues[i]+360.0, 360.0)
		if gap < minGap {
			minGap = gap
		}
	}
	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "harmony:min_dH",
		Detail:  fmt.Sprintf("min ΔH=%.1f° (>= %.1f°)", minGap, AccentMinHueGap),
		Passed:  minGap >= AccentMinHueGap,
	})

	lSpread := maxL - minL
	results = append(results, CheckResult{
		Variant: v.Key,
		Item:    "harmony:L_spread",
		Detail:  fmt.Sprintf("ΔL=%.3f (<= %.3f)", lSpread, AccentMaxLSpread),
		Passed:  lSpread <= AccentMaxLSpread,
	})

	// Garante leitura de ANSI white e bright_white contra bg (evita claro-sobre-claro em temas claros).
	for _, slot := range []string{"white", "bright_white"} {
		hx := v.ANSI[slot]
		cr := color.ContrastRatio(hx, bg)
		results = append(results, CheckResult{
			Variant: v.Key,
			Item:    "ansi:" + slot,
			Detail:  fmt.Sprintf("%s em %s CR=%.2f:1 (>= %.1f)", hx, bg, cr, AccentCRBGMin),
			Passed:  cr >= AccentCRBGMin,
		})
	}

	return results
}

// AuditPalette verifica todas as 4 variantes e retorna true se todas passaram.
func AuditPalette(p *Palette) (bool, []CheckResult) {
	var all []CheckResult
	ok := true
	for _, v := range p.OrderedVariants() {
		res := AuditVariant(v)
		for _, r := range res {
			if !r.Passed {
				ok = false
			}
		}
		all = append(all, res...)
	}
	return ok, all
}

// FormatReport formata o relatório de auditoria em português brasileiro.
func FormatReport(results []CheckResult) string {
	var lines []string
	current := ""
	passed := 0
	for _, r := range results {
		if r.Variant != current {
			current = r.Variant
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, fmt.Sprintf("=== %s ===", strings.ToUpper(current)))
		}
		status := "FALHA"
		if r.Passed {
			status = "OK"
			passed++
		}
		lines = append(lines, fmt.Sprintf("  [%s] %-18s %s", status, r.Item, r.Detail))
	}
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("Resumo: %d/%d verificações aprovadas.", passed, len(results)))
	return strings.Join(lines, "\n")
}
