package tui

import (
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/palette"
)

func TestRenderPalettePreviewPlainAndColor(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}

	plain := RenderPalettePreview(pal, false)
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("plain preview must not contain ANSI escapes:\n%s", plain)
	}
	for _, name := range []string{"Alvorada", "Dia", "Entardecer", "Noite"} {
		if !strings.Contains(plain, name) {
			t.Errorf("plain preview missing variant %q", name)
		}
	}

	colored := RenderPalettePreview(pal, true)
	if !strings.Contains(colored, "\x1b[48;2;") || !strings.Contains(colored, "\x1b[38;2;") {
		t.Fatalf("color preview missing truecolor ANSI escapes:\n%s", colored)
	}
}

func TestSupportsTruecolorRespectsEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "xterm-256color")
	if SupportsTruecolor() {
		t.Fatalf("expected false when NO_COLOR is set")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if SupportsTruecolor() {
		t.Fatalf("expected false when TERM=dumb")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if !SupportsTruecolor() {
		t.Fatalf("expected true for standard terminal without NO_COLOR")
	}

	if got := Colorize("#74b886", "OK", false); got != "OK" {
		t.Fatalf("expected plain text when useColor=false, got %q", got)
	}
	if got := Colorize("#74b886", "OK", true); !strings.Contains(got, "\x1b[38;2;") {
		t.Fatalf("expected ANSI escape when useColor=true, got %q", got)
	}
}

func TestRenderPalettePreviewColumnsAligned(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}
	out := RenderPalettePreview(pal, false)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 variant lines, got %d:\n%s", len(lines), out)
	}
	wantCol := strings.Index(lines[0], "bg=#")
	if wantCol < 0 {
		t.Fatalf("expected 'bg=#' in line %q", lines[0])
	}
	for i, line := range lines[1:] {
		if col := strings.Index(line, "bg=#"); col != wantCol {
			t.Errorf("line %d (%q) has 'bg=#' at col %d, want %d", i+1, line, col, wantCol)
		}
	}
}
