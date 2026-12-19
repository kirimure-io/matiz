package color

import (
	"math"
	"testing"
)

func TestNormalizeAndRGB(t *testing.T) {
	got, err := NormalizeHex("#ABC")
	if err != nil || got != "#aabbcc" {
		t.Fatalf("NormalizeHex(#ABC) = %q, %v; esperado #aabbcc", got, err)
	}
	if _, err := NormalizeHex("#xyz123"); err == nil {
		t.Fatal("esperado erro para hex inválido")
	}
	r, g, b := HexToRGB("#121e2a")
	if r != 18 || g != 30 || b != 42 {
		t.Fatalf("HexToRGB(#121e2a) = %d,%d,%d", r, g, b)
	}
	if got := HexNoHash("#D3A859"); got != "d3a859" {
		t.Fatalf("HexNoHash = %q; esperado d3a859", got)
	}
	if got := HexRGBA("#202830", 0.9); got != "rgba(32, 40, 48, 0.90)" {
		t.Fatalf("HexRGBA = %q", got)
	}
	if got := Mix("#000000", "#ffffff", 0.5); got != "#808080" {
		t.Fatalf("Mix = %q; esperado #808080", got)
	}
}

func TestContrastAndOKLCH(t *testing.T) {
	cr := ContrastRatio("#d2dde5", "#121e2a")
	if math.Abs(cr-12.22) > 0.05 {
		t.Fatalf("ContrastRatio(#d2dde5, #121e2a) = %.2f; esperado ~12.22", cr)
	}
	l, c, h := HexToOKLCH("#d3a859")
	if math.Abs(l-0.755) > 0.005 || math.Abs(c-0.110) > 0.005 || math.Abs(h-81.0) > 0.5 {
		t.Fatalf("HexToOKLCH(#d3a859) = (%.3f, %.3f, %.1f)", l, c, h)
	}
}
