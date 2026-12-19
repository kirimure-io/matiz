package completion

import (
	"strings"
	"testing"
)

func TestGenerateAllShells(t *testing.T) {
	for _, sh := range Shells {
		out, err := Generate(sh)
		if err != nil {
			t.Fatalf("Generate(%q) erro: %v", sh, err)
		}
		for _, must := range []string{"install", "solar", "audit", "build", "export", "completion", "alvorada", "noite"} {
			if !strings.Contains(out, must) {
				t.Fatalf("script %s não contém %q", sh, must)
			}
		}
	}
	if _, err := Generate("csh"); err == nil {
		t.Fatal("esperado erro para shell não suportado")
	}
}
