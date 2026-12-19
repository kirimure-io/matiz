package color

import (
	"math"
	"testing"
)

func TestNormalizeHexTable(t *testing.T) {
	tests := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"#000", "#000000", false},
		{"fff", "#ffffff", false},
		{"  #AbC  ", "#aabbcc", false},
		{"#123456", "#123456", false},
		{"123456", "#123456", false},
		{"#ABCDEF", "#abcdef", false},
		{"", "", true},
		{"#", "", true},
		{"#12", "", true},
		{"#12345", "", true},
		{"#1234567", "", true},
		{"#gggggg", "", true},
		{"#12345z", "", true},
	}

	for _, tc := range tests {
		got, err := NormalizeHex(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Errorf("NormalizeHex(%q) err=%v, wantErr=%v", tc.raw, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("NormalizeHex(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestHexConversionsAndMix(t *testing.T) {
	if got := HexNoHash("#A1B2C3"); got != "a1b2c3" {
		t.Fatalf("HexNoHash = %q, want a1b2c3", got)
	}
	if got := HexRGBA("#ff8000", 0.5); got != "rgba(255, 128, 0, 0.50)" {
		t.Fatalf("HexRGBA = %q", got)
	}
	if got := RGBToHex(-10, 300, 128); got != "#00ff80" {
		t.Fatalf("RGBToHex clamping failed: %q", got)
	}

	r, g, b := HexToRGBNorm("#ffffff")
	if r != 1.0 || g != 1.0 || b != 1.0 {
		t.Fatalf("HexToRGBNorm white = (%f, %f, %f)", r, g, b)
	}

	// Mix endpoints and midpoint
	if got := Mix("#000000", "#ffffff", -1); got != "#000000" {
		t.Fatalf("Mix(-1) = %q", got)
	}
	if got := Mix("#000000", "#ffffff", 2); got != "#ffffff" {
		t.Fatalf("Mix(2) = %q", got)
	}
	if got := Mix("#000000", "#ffffff", 0.5); got != "#808080" {
		t.Fatalf("Mix(0.5) = %q, want #808080", got)
	}
}

func TestContrastSymmetryAndBounds(t *testing.T) {
	bw := ContrastRatio("#000000", "#ffffff")
	wb := ContrastRatio("#ffffff", "#000000")
	if math.Abs(bw-21.0) > 0.01 {
		t.Fatalf("black/white contrast = %f, want 21", bw)
	}
	if math.Abs(bw-wb) > 1e-9 {
		t.Fatalf("contrast should be symmetric: %f vs %f", bw, wb)
	}
	same := ContrastRatio("#3a7bd5", "#3a7bd5")
	if math.Abs(same-1.0) > 1e-9 {
		t.Fatalf("same color contrast = %f, want 1.0", same)
	}
}
