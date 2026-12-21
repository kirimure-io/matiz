package manpage

import (
	"strings"
	"testing"
)

func TestGenerateContainsRequiredSections(t *testing.T) {
	out := Generate("0.6.0")
	for _, want := range []string{
		".TH MATIZ 1",
		"Matiz 0.6.0",
		".SH NOME",
		".SH SINOPSE",
		".SH COMANDOS",
		".SH CONFIGURAÇÃO",
		".SH ARQUIVOS",
		".SH AMBIENTE",
		".SH EXEMPLOS",
		"install",
		"uninstall",
		"apply",
		"status",
		"sync",
		"audit",
		"build",
		"export",
		"completion",
		"--log-level",
		"--delay",
		"--force",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("man page missing %q", want)
		}
	}
}

func TestGenerateDefaultsEmptyVersion(t *testing.T) {
	out := Generate("   ")
	if !strings.Contains(out, "Matiz dev") {
		t.Fatalf("expected default version 'dev', got header:\n%s", out[:80])
	}
}
