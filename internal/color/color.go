// Package color implementa cálculos de cor em biblioteca padrão pura
// (sRGB, WCAG 2.1, mistura e conversão para OKLCH).
package color

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// NormalizeHex valida e retorna uma cor no formato canônico "#rrggbb".
func NormalizeHex(raw string) (string, error) {
	h := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "#"))
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return "", fmt.Errorf("cor hexadecimal inválida: %q", raw)
	}
	for i := 0; i < 6; i++ {
		c := h[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return "", fmt.Errorf("cor hexadecimal inválida: %q", raw)
		}
	}
	return "#" + h, nil
}

// MustNormalizeHex normaliza ou entra em pânico se a cor for inválida.
func MustNormalizeHex(raw string) string {
	h, err := NormalizeHex(raw)
	if err != nil {
		panic(err)
	}
	return h
}

// HexToRGB converte "#rrggbb" em inteiros R, G, B (0..255).
func HexToRGB(hex string) (int, int, int) {
	h := MustNormalizeHex(hex)[1:]
	r, _ := strconv.ParseInt(h[0:2], 16, 32)
	g, _ := strconv.ParseInt(h[2:4], 16, 32)
	b, _ := strconv.ParseInt(h[4:6], 16, 32)
	return int(r), int(g), int(b)
}

// HexToRGBNorm converte "#rrggbb" em floats r, g, b (0.0..1.0).
func HexToRGBNorm(hex string) (float64, float64, float64) {
	r, g, b := HexToRGB(hex)
	return float64(r) / 255.0, float64(g) / 255.0, float64(b) / 255.0
}

// RGBToHex converte R, G, B (0..255) em "#rrggbb".
func RGBToHex(r, g, b int) string {
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return v
	}
	return fmt.Sprintf("#%02x%02x%02x", clamp(r), clamp(g), clamp(b))
}

// HexNoHash retorna "rrggbb" sem o prefixo '#'.
func HexNoHash(hex string) string {
	return MustNormalizeHex(hex)[1:]
}

// HexRGBA retorna uma string CSS rgba(r, g, b, a).
func HexRGBA(hex string, alpha float64) string {
	r, g, b := HexToRGB(hex)
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", r, g, b, alpha)
}

// Mix mistura colorA na direção de colorB usando weight em [0, 1] (sRGB).
func Mix(colorA, colorB string, weight float64) string {
	ra, ga, ba := HexToRGB(colorA)
	rb, gb, bb := HexToRGB(colorB)
	w := math.Max(0.0, math.Min(1.0, weight))
	return RGBToHex(
		int(math.Round(float64(ra)*(1.0-w)+float64(rb)*w)),
		int(math.Round(float64(ga)*(1.0-w)+float64(gb)*w)),
		int(math.Round(float64(ba)*(1.0-w)+float64(bb)*w)),
	)
}

func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// RelativeLuminance calcula a luminância relativa WCAG 2.1.
func RelativeLuminance(hex string) float64 {
	r, g, b := HexToRGBNorm(hex)
	return 0.2126*srgbToLinear(r) + 0.7152*srgbToLinear(g) + 0.0722*srgbToLinear(b)
}

// ContrastRatio calcula a razão de contraste WCAG 2.1 entre duas cores.
func ContrastRatio(fg, bg string) float64 {
	l1 := RelativeLuminance(fg)
	l2 := RelativeLuminance(bg)
	hi, lo := l1, l2
	if l2 > l1 {
		hi, lo = l2, l1
	}
	return (hi + 0.05) / (lo + 0.05)
}

// HexToOKLCH converte sRGB "#rrggbb" em OKLCH (L em 0..1, C >= 0, H em 0..360).
func HexToOKLCH(hex string) (float64, float64, float64) {
	r, g, b := HexToRGBNorm(hex)
	rl, gl, bl := srgbToLinear(r), srgbToLinear(g), srgbToLinear(b)
	l := 0.4122214708*rl + 0.5363325363*gl + 0.0514459929*bl
	m := 0.2119034982*rl + 0.6806995451*gl + 0.1073969566*bl
	s := 0.0883024619*rl + 0.2817188376*gl + 0.6299787005*bl

	l_ := math.Cbrt(l)
	m_ := math.Cbrt(m)
	s_ := math.Cbrt(s)

	lightness := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	a := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	b_ := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_

	chroma := math.Hypot(a, b_)
	hue := math.Mod(math.Atan2(b_, a)*180.0/math.Pi+360.0, 360.0)
	return lightness, chroma, hue
}
