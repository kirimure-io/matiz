package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kirimure/matiz/internal/config"
	"github.com/kirimure/matiz/internal/solar"
)

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	return buf.String(), runErr
}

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

	// 3. status e status --json devem emitir campos corretos.
	if err := cmdStatus(nil); err != nil {
		t.Fatalf("cmdStatus failed: %v", err)
	}
	statusOut, err := captureStdout(t, func() error {
		return cmdStatus([]string{"--json"})
	})
	if err != nil {
		t.Fatalf("cmdStatus --json failed: %v", err)
	}
	var statusJSON struct {
		Location struct {
			Name string `json:"name"`
		} `json:"location"`
		Recommended string `json:"recommended"`
		Converged   bool   `json:"converged"`
		LogLevel    string `json:"log_level"`
	}
	if err := json.Unmarshal([]byte(statusOut), &statusJSON); err != nil {
		t.Fatalf("invalid status JSON: %v\n%s", err, statusOut)
	}
	if statusJSON.Location.Name != cfg.Location.Name {
		t.Errorf("status location.name = %q, want %q", statusJSON.Location.Name, cfg.Location.Name)
	}
	if statusJSON.Recommended == "" {
		t.Errorf("status recommended should not be empty")
	}
	if !statusJSON.Converged {
		t.Errorf("expected converged=true after sync, got false")
	}
	if statusJSON.LogLevel != "info" {
		t.Errorf("status log_level = %q, want %q", statusJSON.LogLevel, "info")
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

	auditOut, err := captureStdout(t, func() error {
		return cmdAudit([]string{"--json"})
	})
	if err != nil {
		t.Fatalf("cmdAudit --json failed: %v", err)
	}
	var auditJSON struct {
		OK     bool `json:"ok"`
		Passed int  `json:"passed"`
		Total  int  `json:"total"`
	}
	if err := json.Unmarshal([]byte(auditOut), &auditJSON); err != nil {
		t.Fatalf("invalid audit JSON: %v\n%s", err, auditOut)
	}
	if !auditJSON.OK || auditJSON.Passed != 64 || auditJSON.Total != 64 {
		t.Fatalf("unexpected audit JSON: %+v", auditJSON)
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
	previewOut, err := captureStdout(t, cmdPreview)
	if err != nil {
		t.Fatalf("cmdPreview failed: %v", err)
	}
	for _, want := range []string{"Alvorada", "Dia", "Entardecer", "Noite"} {
		if !strings.Contains(previewOut, want) {
			t.Errorf("cmdPreview output missing %q:\n%s", want, previewOut)
		}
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
		oldUnitOut, err := captureStdout(t, func() error {
			return cmdDoctor(nil)
		})
		if err != nil {
			t.Fatalf("cmdDoctor with old unit failed: %v", err)
		}
		if !strings.Contains(oldUnitOut, "ExecStart antigo") {
			t.Errorf("expected 'ExecStart antigo' warning in cmdDoctor output:\n%s", oldUnitOut)
		}
		// ExecStart novo (sync) com PassEnvironment
		if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.service"), []byte("PassEnvironment=DISPLAY\nExecStart=/usr/bin/matiz sync\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.timer"), []byte("[Timer]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		docOut, err := captureStdout(t, func() error {
			return cmdDoctor([]string{"--json"})
		})
		if err != nil {
			t.Fatalf("cmdDoctor with new unit failed: %v", err)
		}
		var docJSON struct {
			OK     bool `json:"ok"`
			Checks []struct {
				Status string `json:"status"`
				Label  string `json:"label"`
			} `json:"checks"`
		}
		if err := json.Unmarshal([]byte(docOut), &docJSON); err != nil {
			t.Fatalf("invalid doctor JSON: %v\n%s", err, docOut)
		}
		if !docJSON.OK {
			t.Errorf("expected doctor ok=true, got false:\n%s", docOut)
		}
		labels := make(map[string]bool)
		for _, c := range docJSON.Checks {
			labels[c.Label] = true
		}
		for _, want := range []string{"binário", "config.json", "systemd service", "systemd timer"} {
			if !labels[want] {
				t.Errorf("doctor JSON missing expected check %q (got %v)", want, labels)
			}
		}
	}

	for _, sh := range []string{"bash", "zsh", "fish"} {
		t.Setenv("SHELL", "/usr/bin/"+sh)
		found, hint := checkShellCompletion(tmp)
		if found == "" && !strings.Contains(hint, sh) {
			t.Errorf("checkShellCompletion(%s) missing shell name in hint %q", sh, hint)
		}
		if found != "" && hint != "" {
			t.Errorf("checkShellCompletion(%s) returned both found=%q and hint=%q", sh, found, hint)
		}
	}
	// Com arquivo de completion local do zsh, deve encontrar sem hint.
	zshComp := filepath.Join(tmp, ".zsh", "completions", "_matiz")
	if err := os.MkdirAll(filepath.Dir(zshComp), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zshComp, []byte("#compdef matiz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", "/usr/bin/zsh")
	found, hint := checkShellCompletion(tmp)
	if found == "" || hint != "" {
		t.Errorf("expected zsh completion to be found with empty hint, got found=%q hint=%q", found, hint)
	}
}

func TestInstallDryRunAndSyncWithTools(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("PATH", t.TempDir())
	t.Setenv("NO_COLOR", "1")

	// Testa cmdInstall --dry-run com stdin scriptado
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	if _, err := w.WriteString("n\nt\n\n1\nn\n1\nn\ns\n"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	err = cmdInstall([]string{"--dry-run"})
	os.Stdin = oldStdin
	if err != nil {
		t.Fatalf("cmdInstall --dry-run failed: %v", err)
	}

	// Testa cmdSync e applyTransition com ferramenta real configurada (ghostty)
	cfg := config.DefaultConfig()
	cfg.Tools = []string{"ghostty"}
	cfg.EditConfigs = true
	cfg.NotifyHydration = false
	cfg.LogLevel = "debug"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync with ghostty failed: %v", err)
	}
	// Testa branch SwitchVariant (config hash já salvo, variante diferente)
	if err := config.WriteCurrent("alvorada"); err != nil {
		t.Fatal(err)
	}
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync drift failed: %v", err)
	}
	if err := cmdSync([]string{"--dry-run", "--no-notify"}); err != nil {
		t.Fatalf("cmdSync dry-run failed: %v", err)
	}
	// Testa cmdUninstall real com config existente
	if err := cmdUninstall(nil); err != nil {
		t.Fatalf("cmdUninstall failed: %v", err)
	}

	// Testa cmdSync com SkippedPeriod e com notificação (skip)
	if err := config.SaveState(config.State{SkippedPeriod: "2099-01-01:noite"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdSync([]string{"--dry-run"}); err != nil {
		t.Fatalf("cmdSync dry-run with state failed: %v", err)
	}
	if runtime.GOOS == "linux" {
		binDir := t.TempDir()
		ns := filepath.Join(binDir, "notify-send")
		if err := os.WriteFile(ns, []byte("#!/bin/sh\necho skip\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir)
		cfg.Tools = []string{"neovim"} // NeedsRestart == true
		cfg.NotifyHydration = true
		cfg.EditConfigs = true
		if err := config.Save(cfg); err != nil {
			t.Fatal(err)
		}
		if err := config.SaveState(config.State{LastApplied: "dia", ConfigHash: config.ConfigHash(version, cfg)}); err != nil {
			t.Fatal(err)
		}
		if err := cmdSync(nil); err != nil {
			t.Fatalf("cmdSync with notify skip failed: %v", err)
		}
		// Segunda chamada com mesmo SkippedPeriod deve pular sem erro
		if err := cmdSync(nil); err != nil {
			t.Fatalf("cmdSync skipped period failed: %v", err)
		}
	}

	// Testa cmdAudit texto simples e cmdApply com ferramenta configurada
	if err := cmdAudit(nil); err != nil {
		t.Fatalf("cmdAudit failed: %v", err)
	}
	if err := cmdApply([]string{"dia", "--dry-run", "--log-level", "debug"}); err != nil {
		t.Fatalf("cmdApply dry-run with tool failed: %v", err)
	}

	// Testa caminhos de erro com config.json inválido
	cfgPath, _ := config.ConfigPath()
	if err := os.WriteFile(cfgPath, []byte("{bad-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdDoctor(nil); err == nil {
		t.Fatalf("expected error from cmdDoctor on invalid config")
	}
	if err := cmdStatus(nil); err == nil {
		t.Fatalf("expected error from cmdStatus on invalid config")
	}
	if err := cmdSync(nil); err == nil {
		t.Fatalf("expected error from cmdSync on invalid config")
	}
	if err := cmdApply([]string{"noite"}); err == nil {
		t.Fatalf("expected error from cmdApply on invalid config")
	}
	if err := cmdExport(nil); err == nil {
		t.Fatalf("expected error from cmdExport with no args")
	}
	if err := cmdBuild([]string{"--out", cfgPath}); err == nil {
		t.Fatalf("expected error from cmdBuild when --out is a regular file")
	}
}

func TestSyncReconcilesWhenConfigChangesOnSameVariant(t *testing.T) {
	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, ".config")
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("PATH", t.TempDir())

	cfg := config.DefaultConfig()
	cfg.Tools = []string{"ghostty"}
	cfg.EditConfigs = true
	cfg.NotifyHydration = false
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}

	variant := solar.CurrentPeriod(time.Now(), cfg.Location.Latitude, cfg.Location.Longitude).Variant
	if err := config.WriteCurrent(variant); err != nil {
		t.Fatal(err)
	}
	// Simula upgrade de versão antiga: mesma variante ativa, mas sem ConfigHash.
	if err := config.SaveState(config.State{LastApplied: variant, ConfigHash: ""}); err != nil {
		t.Fatal(err)
	}

	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync failed: %v", err)
	}

	themePath := filepath.Join(cfgDir, "ghostty", "themes", "matiz-noite")
	if _, err := os.Stat(themePath); err != nil {
		t.Fatalf("expected ghostty theme %s to be installed during reconcile: %v", themePath, err)
	}
	st, err := config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	wantHash := config.ConfigHash(version, cfg)
	if st.ConfigHash != wantHash {
		t.Fatalf("state.ConfigHash = %q, want %q", st.ConfigHash, wantHash)
	}
}
