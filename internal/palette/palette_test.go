package palette

import (
	"testing"
)

var expectedAnchors = map[string]string{
	"oceano-azul":       "#2c4f6e",
	"oceano-profundo":   "#1b354d",
	"oceano-claro":      "#3b668d",
	"oceano-brisa":      "#6496c2",
	"por-do-sol-farol":  "#d3a859",
	"por-do-sol-hover":  "#b88d42",
	"areia-fina":        "#e8d4b8",
	"areia-suave":       "#f7efe4",
	"espuma-da-onda":    "#dce5e8",
	"espuma-suave":      "#edf3f5",
	"crista-da-onda":    "#f5f4f0",
	"renda":             "#ffffff",
	"noite-salvador":    "#1a2a3a",
	"noite-profunda":    "#121e2a",
	"noite-elevada":     "#223446",
	"entardecer-ondina": "#4a5568",
	"chuva-em-salvador": "#718096",
	"luz-da-lua":        "#f5f8fa",
	"brisa-cinza":       "#cbd5e1",
	"nevoa-marinha":     "#8ea3b5",
	"areia-noite":       "#d5bfa1",
}

func TestAnchorsAndVariants(t *testing.T) {
	p, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault() erro: %v", err)
	}
	if len(p.Variants) != 4 {
		t.Fatalf("esperado 4 variantes, obtido %d", len(p.Variants))
	}
	for k, want := range expectedAnchors {
		if got := p.Anchors[k]; got != want {
			t.Fatalf("âncora %q = %q; esperado %q", k, got, want)
		}
	}
}

func TestAuditPasses52(t *testing.T) {
	p, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault() erro: %v", err)
	}
	ok, results := AuditPalette(p)
	if len(results) != 64 {
		t.Fatalf("esperado 64 verificações, obtido %d", len(results))
	}
	if !ok {
		t.Fatalf("auditoria falhou:\n%s", FormatReport(results))
	}
}

func TestAuditDetectsViolationsAndLoadErrors(t *testing.T) {
	if _, err := LoadFromBytes([]byte("[meta]\nname = \"x\"\n")); err == nil {
		t.Fatalf("expected error for incomplete TOML palette")
	}

	p, err := LoadDefault()
	if err != nil {
		t.Fatal(err)
	}
	noite := p.Variants["noite"]
	noite.Surfaces["bg"] = "#000000"
	noite.Text["fg"] = "#010101"
	ok, results := AuditPalette(p)
	if ok {
		t.Fatalf("expected audit failure for pure #000000 background and low contrast fg")
	}
	report := FormatReport(results)
	if len(report) == 0 {
		t.Fatalf("expected non-empty audit report")
	}
}

func TestVariantAccessorsAndLoadFromFile(t *testing.T) {
	p, err := LoadDefault()
	if err != nil {
		t.Fatal(err)
	}
	v := p.Variants["noite"]
	if !v.IsDark() || v.PascalName() != "Noite" || v.Slug() != "matiz-noite" || v.DisplayName() == "" {
		t.Fatalf("unexpected metadata for noite: dark=%v pascal=%q slug=%q display=%q", v.IsDark(), v.PascalName(), v.Slug(), v.DisplayName())
	}
	if v.BGHL() == "" || v.Border() == "" || v.BorderAccent() == "" || v.FGBright() == "" || v.Cursor() == "" || v.CursorText() == "" {
		t.Fatalf("expected non-empty color accessors on noite")
	}
	if ansi := v.ANSIList(); len(ansi) != 16 {
		t.Fatalf("expected 16 ANSI colors, got %d", len(ansi))
	}
	if b16 := v.Base16Slots(); len(b16) != 16 {
		t.Fatalf("expected 16 Base16 slots, got %d", len(b16))
	}
	if b24 := v.Base24Slots(); len(b24) != 24 {
		t.Fatalf("expected 24 Base24 slots, got %d", len(b24))
	}
	if p.Variants["dia"].IsDark() {
		t.Fatalf("expected dia to be light")
	}
	if _, err := LoadFromFile("/nonexistent/matiz.toml"); err == nil {
		t.Fatalf("expected error loading nonexistent file")
	}
}
