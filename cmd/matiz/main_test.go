package main

import (
	"path/filepath"
	"testing"

	"github.com/kirimure/matiz/internal/config"
)

func TestRunSolarReconcileAndConverge(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))

	cfg := config.DefaultConfig()
	cfg.NotifyHydration = false
	cfg.LogLevel = "info"
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save config failed: %v", err)
	}

	// 1. Primeira execução reconcilia e grava state.json com ConfigHash.
	if err := cmdSolar([]string{"--no-notify"}); err != nil {
		t.Fatalf("first cmdSolar failed: %v", err)
	}
	st, err := config.LoadState()
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if st.ConfigHash == "" || st.LastApplied == "" {
		t.Fatalf("expected populated state after reconcile, got %+v", st)
	}
	if cur := config.ReadCurrent(); cur != st.LastApplied {
		t.Fatalf("current=%q != state.LastApplied=%q", cur, st.LastApplied)
	}

	// 2. Segunda execução com mesma config e janela deve convergir sem erro.
	if err := cmdSolar([]string{"--no-notify", "--log-level", "debug"}); err != nil {
		t.Fatalf("converged cmdSolar failed: %v", err)
	}

	// 3. --status e --status --json não devem falhar.
	if err := cmdSolar([]string{"--status"}); err != nil {
		t.Fatalf("cmdSolar --status failed: %v", err)
	}
	if err := cmdSolar([]string{"--status", "--json"}); err != nil {
		t.Fatalf("cmdSolar --status --json failed: %v", err)
	}

	// 4. --apply deve forçar variante solicitada.
	if err := cmdSolar([]string{"--apply", "alvorada", "--no-notify"}); err != nil {
		t.Fatalf("cmdSolar --apply failed: %v", err)
	}
	if cur := config.ReadCurrent(); cur != "alvorada" {
		t.Fatalf("expected current=alvorada after --apply, got %q", cur)
	}
}

func TestOtherCommandsAndDoctor(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))

	printHelp()

	if err := cmdAudit([]string{"--json"}); err != nil {
		t.Fatalf("cmdAudit --json failed: %v", err)
	}
	if err := cmdExport([]string{"--format", "ghostty", "--variant", "noite"}); err != nil {
		t.Fatalf("cmdExport failed: %v", err)
	}
	if err := cmdCompletion([]string{"zsh"}); err != nil {
		t.Fatalf("cmdCompletion zsh failed: %v", err)
	}
	if err := cmdDoctor(nil); err != nil {
		t.Fatalf("cmdDoctor failed: %v", err)
	}
	if err := cmdDoctor([]string{"--json"}); err != nil {
		t.Fatalf("cmdDoctor --json failed: %v", err)
	}
	if err := cmdDoctor([]string{"--help"}); err != nil {
		t.Fatalf("cmdDoctor --help failed: %v", err)
	}
	if err := cmdPreview(); err != nil {
		t.Fatalf("cmdPreview failed: %v", err)
	}
	if got := suggestCommand("soral"); got != "solar" {
		t.Fatalf("suggestCommand(soral) = %q, want solar", got)
	}
	if got := suggestCommand("doctr"); got != "doctor" {
		t.Fatalf("suggestCommand(doctr) = %q, want doctor", got)
	}
	if got := suggestCommand("zzzzzzzz"); got != "" {
		t.Fatalf("suggestCommand(zzzzzzzz) = %q, want empty", got)
	}
}

func TestCmdBuildAndValidationErrors(t *testing.T) {
	outDir := t.TempDir()
	if err := cmdBuild([]string{"--out", outDir}); err != nil {
		t.Fatalf("cmdBuild failed: %v", err)
	}
	if err := cmdSolar([]string{"--apply", "invalida"}); err == nil {
		t.Fatalf("expected error for invalid solar variant")
	}
	if err := cmdExport([]string{"--format", "inexistente", "--variant", "noite"}); err == nil {
		t.Fatalf("expected error for invalid export format")
	}
	if err := cmdCompletion(nil); err == nil {
		t.Fatalf("expected error for missing completion shell")
	}
	if err := cmdCompletion([]string{"csh"}); err == nil {
		t.Fatalf("expected error for unsupported completion shell")
	}
}
