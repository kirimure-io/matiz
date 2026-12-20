package main

import (
	"os"
	"path/filepath"
	"runtime"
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
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("first cmdSync failed: %v", err)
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
	if err := cmdSync([]string{"--no-notify", "--log-level", "debug"}); err != nil {
		t.Fatalf("converged cmdSync failed: %v", err)
	}

	// 3. status e status --json não devem falhar.
	if err := cmdStatus(nil); err != nil {
		t.Fatalf("cmdStatus failed: %v", err)
	}
	if err := cmdStatus([]string{"--json"}); err != nil {
		t.Fatalf("cmdStatus --json failed: %v", err)
	}

	// 4. apply deve forçar variante solicitada.
	if err := cmdApply([]string{"alvorada", "--no-notify"}); err != nil {
		t.Fatalf("cmdApply failed: %v", err)
	}
	if cur := config.ReadCurrent(); cur != "alvorada" {
		t.Fatalf("expected current=alvorada after apply, got %q", cur)
	}
	if err := cmdUninstall([]string{"--dry-run"}); err != nil {
		t.Fatalf("cmdUninstall --dry-run failed: %v", err)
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
	if got := suggestCommand("sats"); got != "status" {
		t.Fatalf("suggestCommand(sats) = %q, want status", got)
	}
	if got := suggestCommand("snyc"); got != "sync" {
		t.Fatalf("suggestCommand(snyc) = %q, want sync", got)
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
	if err := cmdApply([]string{"invalida"}); err == nil {
		t.Fatalf("expected error for invalid apply variant")
	}
	if err := cmdApply(nil); err == nil {
		t.Fatalf("expected error for missing apply variant")
	}
	if err := cmdExport([]string{"ghostty", "--variant", "noite"}); err != nil {
		t.Fatalf("cmdExport positional failed: %v", err)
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

func TestDoctorChecksAndCompletionHelper(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))

	cfg := config.DefaultConfig()
	cfg.Tools = []string{"kitty", "nao-existe"}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS == "linux" {
		unitDir := filepath.Join(tmp, ".config", "systemd", "user")
		if err := os.MkdirAll(unitDir, 0o755); err != nil {
			t.Fatal(err)
		}
		// ExecStart antigo (solar)
		if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.service"), []byte("ExecStart=/usr/bin/matiz solar\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := cmdDoctor(nil); err != nil {
			t.Fatalf("cmdDoctor with old unit failed: %v", err)
		}
		// ExecStart novo (sync) com PassEnvironment
		if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.service"), []byte("PassEnvironment=DISPLAY\nExecStart=/usr/bin/matiz sync\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.timer"), []byte("[Timer]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := cmdDoctor([]string{"--json"}); err != nil {
			t.Fatalf("cmdDoctor with new unit failed: %v", err)
		}
	}

	for _, sh := range []string{"/bin/bash", "/usr/bin/zsh", "/usr/bin/fish", "/bin/sh"} {
		t.Setenv("SHELL", sh)
		_, _ = checkShellCompletion(tmp)
	}
}
