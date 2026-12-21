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
		for _, must := range []string{"install", "status", "sync", "audit", "build", "export", "completion", "alvorada", "noite", "delay", "force"} {
			if !strings.Contains(out, must) {
				t.Fatalf("script %s não contém %q", sh, must)
			}
		}
	}
	if _, err := Generate("csh"); err == nil {
		t.Fatal("esperado erro para shell não suportado")
	}
}

func TestGenerateShellsAndErrors(t *testing.T) {
	shells := []struct {
		name     string
		contains []string
	}{
		{"bash", []string{"_matiz_completions", "complete -F", "install", "status", "sync", "audit", "build", "export", "completion", "version", "help", "alvorada", "dia", "entardecer", "noite"}},
		{"zsh", []string{"#compdef matiz", "_matiz", "install", "status", "sync", "audit", "build", "export", "completion", "version", "help", "alvorada", "dia", "entardecer", "noite"}},
		{"fish", []string{"complete -c matiz", "install", "status", "sync", "audit", "build", "export", "completion", "version", "help"}},
		{"powershell", []string{"Register-ArgumentCompleter", "matiz", "install", "status", "sync", "audit", "build", "export", "completion", "version", "help"}},
	}

	for _, tc := range shells {
		out, err := Generate(tc.name)
		if err != nil {
			t.Fatalf("Generate(%q) unexpected error: %v", tc.name, err)
		}
		for _, sub := range tc.contains {
			if !strings.Contains(out, sub) {
				t.Errorf("Generate(%q) missing expected token %q", tc.name, sub)
			}
		}
	}

	for _, bad := range []string{"", "tcsh", "ksh", "invalid"} {
		if _, err := Generate(bad); err == nil {
			t.Errorf("Generate(%q) expected error, got nil", bad)
		}
	}
}
