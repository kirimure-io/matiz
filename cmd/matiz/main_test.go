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
	"github.com/kirimure/matiz/internal/tui"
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

func TestParseSyncDelay(t *testing.T) {
	valid := []struct {
		raw        string
		indefinite bool
		duration   time.Duration
	}{
		{"0", false, 0},
		{"0h", false, 0},
		{"none", false, 0},
		{"não", false, 0},
		{"2", false, 2 * time.Hour},
		{"1.5", false, 90 * time.Minute},
		{"2,5", false, 150 * time.Minute},
		{"2h", false, 2 * time.Hour},
		{"30m", false, 30 * time.Minute},
		{"indefinite", true, 0},
		{"indefinidamente", true, 0},
		{"forever", true, 0},
	}
	for _, tc := range valid {
		got, err := parseSyncDelay(tc.raw)
		if err != nil {
			t.Errorf("parseSyncDelay(%q) unexpected error: %v", tc.raw, err)
			continue
		}
		if got.indefinite != tc.indefinite || got.duration != tc.duration {
			t.Errorf("parseSyncDelay(%q) = %+v, want {indefinite:%t duration:%v}", tc.raw, got, tc.indefinite, tc.duration)
		}
	}

	for _, bad := range []string{"-1", "-2h", "abc", ""} {
		if _, err := parseSyncDelay(bad); err == nil {
			t.Errorf("parseSyncDelay(%q) expected error, got nil", bad)
		}
	}
}

func TestPromptSyncDelay(t *testing.T) {
	cases := []struct {
		name       string
		input      string
		indefinite bool
		duration   time.Duration
	}{
		{"default_enter", "\n", false, 0},
		{"explicit_no", "1\n", false, 0},
		{"hours_retry_then_valid", "2\n0\n-1\n3\n", false, 3 * time.Hour},
		{"indefinite", "3\n", true, 0},
	}
	for _, tc := range cases {
		var out bytes.Buffer
		pr := tui.NewPrompter(strings.NewReader(tc.input), &out)
		got, err := promptSyncDelay(pr)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if got.indefinite != tc.indefinite || got.duration != tc.duration {
			t.Errorf("%s: got %+v, want {indefinite:%t duration:%v}", tc.name, got, tc.indefinite, tc.duration)
		}
	}
}

func TestApplyDelaySyncForceStatusAndDoctor(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))

	cfg := config.DefaultConfig()
	cfg.NotifyHydration = false
	cfg.LogLevel = "info"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	recommended := solar.CurrentPeriod(time.Now(), cfg.Location.Latitude, cfg.Location.Longitude).Variant
	manual := "alvorada"
	if recommended == "alvorada" {
		manual = "noite"
	}

	// 1. Invalid --delay fails fast without changing current.
	if err := config.WriteCurrent(recommended); err != nil {
		t.Fatal(err)
	}
	if err := cmdApply([]string{manual, "--delay", "xyz", "--no-notify"}); err == nil {
		t.Fatalf("expected error for invalid --delay")
	}
	if cur := config.ReadCurrent(); cur != recommended {
		t.Fatalf("expected current to remain %q on invalid --delay, got %q", recommended, cur)
	}

	// 2. Timed delay (--delay 2h) persists SyncPausedUntil and pauses sync.
	if err := cmdApply([]string{manual, "--delay", "2h", "--no-notify"}); err != nil {
		t.Fatalf("cmdApply --delay 2h failed: %v", err)
	}
	st, err := config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if st.SyncPausedIndefinitely || st.SyncPausedUntil == "" {
		t.Fatalf("expected timed pause in state, got %+v", st)
	}
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync while paused failed: %v", err)
	}
	if cur := config.ReadCurrent(); cur != manual {
		t.Fatalf("expected sync to keep manual variant %q while paused, got %q", manual, cur)
	}

	// status --json reports sync_paused: true
	statusOut, err := captureStdout(t, func() error {
		return cmdStatus([]string{"--json"})
	})
	if err != nil {
		t.Fatalf("cmdStatus --json failed: %v", err)
	}
	var stJSON struct {
		SyncPaused             bool   `json:"sync_paused"`
		SyncPausedIndefinitely bool   `json:"sync_paused_indefinitely"`
		SyncPausedUntil        string `json:"sync_paused_until"`
	}
	if err := json.Unmarshal([]byte(statusOut), &stJSON); err != nil {
		t.Fatalf("invalid status JSON: %v\n%s", err, statusOut)
	}
	if !stJSON.SyncPaused || stJSON.SyncPausedIndefinitely || stJSON.SyncPausedUntil == "" {
		t.Fatalf("unexpected status JSON for timed pause: %+v", stJSON)
	}

	// doctor reports sync automático warning
	docOut, err := captureStdout(t, func() error {
		return cmdDoctor(nil)
	})
	if err != nil {
		t.Fatalf("cmdDoctor failed: %v", err)
	}
	if !strings.Contains(docOut, "sync automático") {
		t.Errorf("expected doctor output to include 'sync automático':\n%s", docOut)
	}

	// 3. Indefinite delay (--delay indefinite) pauses sync until --force.
	if err := cmdApply([]string{manual, "--delay", "indefinite", "--no-notify"}); err != nil {
		t.Fatalf("cmdApply --delay indefinite failed: %v", err)
	}
	st, err = config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if !st.SyncPausedIndefinitely {
		t.Fatalf("expected SyncPausedIndefinitely=true, got %+v", st)
	}
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync while indefinitely paused failed: %v", err)
	}
	if cur := config.ReadCurrent(); cur != manual {
		t.Fatalf("expected sync to keep manual variant %q, got %q", manual, cur)
	}
	if err := cmdSync([]string{"--force", "--no-notify"}); err != nil {
		t.Fatalf("cmdSync --force failed: %v", err)
	}
	if cur := config.ReadCurrent(); cur != recommended {
		t.Fatalf("expected sync --force to restore %q, got %q", recommended, cur)
	}
	st, err = config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if st.SyncPausedIndefinitely || st.SyncPausedUntil != "" {
		t.Fatalf("expected pause cleared after sync --force, got %+v", st)
	}

	// 4. Expired SyncPausedUntil reconciles normally and clears the expired field.
	expired := st
	expired.LastApplied = recommended
	expired.SyncPausedUntil = time.Now().Add(-5 * time.Minute).Format(time.RFC3339)
	if err := config.SaveState(expired); err != nil {
		t.Fatal(err)
	}
	if err := cmdSync([]string{"--no-notify"}); err != nil {
		t.Fatalf("cmdSync with expired pause failed: %v", err)
	}
	st, err = config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if st.SyncPausedUntil != "" {
		t.Fatalf("expected expired SyncPausedUntil to be cleared, got %+v", st)
	}

	// 5. --delay 0 clears any previous pause.
	if err := cmdApply([]string{manual, "--delay", "2h", "--no-notify"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdApply([]string{manual, "--delay", "0", "--no-notify"}); err != nil {
		t.Fatal(err)
	}
	st, err = config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if st.SyncPausedIndefinitely || st.SyncPausedUntil != "" {
		t.Fatalf("expected --delay 0 to clear pause, got %+v", st)
	}

	// 6. Interactive prompt via stdin when --delay is omitted.
	origInteractive := isInteractiveInput
	isInteractiveInput = func(_ *os.File) bool { return true }
	defer func() { isInteractiveInput = origInteractive }()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()
	if _, err := w.WriteString("3\n"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	if err := cmdApply([]string{"noite"}); err != nil {
		t.Fatalf("interactive cmdApply failed: %v", err)
	}
	st, err = config.LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if !st.SyncPausedIndefinitely {
		t.Fatalf("expected interactive choice 3 to set SyncPausedIndefinitely=true, got %+v", st)
	}
}

func TestIsInteractiveInputExcludesNonTTYAndDevNull(t *testing.T) {
	if isInteractiveInput(nil) {
		t.Fatalf("expected isInteractiveInput(nil) to be false")
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devNull.Close() }()
	if isInteractiveInput(devNull) {
		t.Fatalf("expected isInteractiveInput(%s) to be false", os.DevNull)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = r.Close()
		_ = w.Close()
	}()
	if isInteractiveInput(r) {
		t.Fatalf("expected isInteractiveInput(pipe) to be false")
	}
}

func TestExtractExecStartBinAndDoctorMismatchWarning(t *testing.T) {
	if got := extractExecStartBin("ExecStart=\"/usr/bin/matiz\" sync\n"); got != "/usr/bin/matiz" {
		t.Fatalf("quoted ExecStart got %q, want /usr/bin/matiz", got)
	}
	if got := extractExecStartBin("ExecStart=/usr/bin/matiz sync\n"); got != "/usr/bin/matiz" {
		t.Fatalf("unquoted ExecStart got %q, want /usr/bin/matiz", got)
	}
	if runtime.GOOS != "linux" {
		return
	}
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	if err := config.Save(config.DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	unitDir := filepath.Join(tmp, ".config", "systemd", "user")
	if err := os.MkdirAll(unitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	unit := "PassEnvironment=DISPLAY\nExecStart=\"/nonexistent/old/matiz\" sync\n"
	if err := os.WriteFile(filepath.Join(unitDir, "matiz-solar.service"), []byte(unit), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := captureStdout(t, func() error {
		return cmdDoctor(nil)
	})
	if err != nil {
		t.Fatalf("cmdDoctor failed: %v", err)
	}
	if !strings.Contains(out, "ExecStart aponta para") {
		t.Errorf("expected doctor warning about ExecStart binary mismatch:\n%s", out)
	}
}
