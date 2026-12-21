package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigAndCities(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Location.Name != "Salvador, BA" {
		t.Fatalf("expected Salvador, BA, got %q", cfg.Location.Name)
	}
	if cfg.InstallMode != "copy" {
		t.Fatalf("expected copy install mode, got %q", cfg.InstallMode)
	}
	if cfg.EditConfigs {
		t.Fatalf("expected EditConfigs=false by default")
	}
	if !cfg.NotifyHydration {
		t.Fatalf("expected NotifyHydration=true by default")
	}

	if len(Cities) < 20 {
		t.Fatalf("expected at least 20 curated cities, got %d", len(Cities))
	}
	seen := make(map[string]bool, len(Cities))
	for _, c := range Cities {
		if strings.TrimSpace(c.Name) == "" {
			t.Fatalf("city with empty name: %+v", c)
		}
		if seen[c.Name] {
			t.Fatalf("duplicate city name: %q", c.Name)
		}
		seen[c.Name] = true
		if c.Latitude < -90 || c.Latitude > 90 {
			t.Fatalf("invalid latitude for %s: %f", c.Name, c.Latitude)
		}
		if c.Longitude < -180 || c.Longitude > 180 {
			t.Fatalf("invalid longitude for %s: %f", c.Name, c.Longitude)
		}
	}
}

func TestLoadFromMissingInvalidAndRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	missing := filepath.Join(tmp, "does-not-exist.json")

	cfg, err := LoadFrom(missing)
	if err != nil {
		t.Fatalf("expected nil error for missing file, got %v", err)
	}
	if cfg.Location.Name != "Salvador, BA" {
		t.Fatalf("expected default config for missing file, got %+v", cfg)
	}

	invalid := filepath.Join(tmp, "bad.json")
	if err := os.WriteFile(invalid, []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(invalid); err == nil {
		t.Fatalf("expected error on invalid JSON")
	}

	target := filepath.Join(tmp, "nested", "config.json")
	want := Config{
		Location:        Location{Name: "Lisboa, PT", Latitude: 38.7223, Longitude: -9.1393},
		InstallMode:     "symlink",
		ThemesDir:       "/tmp/matiz/themes",
		EditConfigs:     true,
		Tools:           []string{"ghostty", "neovim", "plasma6"},
		NotifyHydration: false,
		OnSwitch:        "echo switched",
	}
	if err := SaveTo(target, want); err != nil {
		t.Fatalf("SaveTo failed: %v", err)
	}
	if _, err := os.Stat(target + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("expected no leftover .tmp file after atomic write")
	}

	got, err := LoadFrom(target)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}
	if got.Location != want.Location ||
		got.InstallMode != want.InstallMode ||
		got.ThemesDir != want.ThemesDir ||
		got.EditConfigs != want.EditConfigs ||
		got.NotifyHydration != want.NotifyHydration ||
		got.OnSwitch != want.OnSwitch ||
		len(got.Tools) != len(want.Tools) {
		t.Fatalf("roundtrip mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestEnvConfigStateAndCurrentRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir failed: %v", err)
	}
	if !strings.HasSuffix(dir, filepath.Join("matiz")) {
		t.Fatalf("unexpected Dir: %q", dir)
	}

	cfg := DefaultConfig()
	cfg.Tools = []string{"alacritty", "kitty"}
	if err := Save(cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(loaded.Tools) != 2 || loaded.Tools[0] != "alacritty" {
		t.Fatalf("unexpected loaded tools: %+v", loaded.Tools)
	}

	st := State{LastApplied: "noite", LastPeriodID: "2026-12-19:noite", SkippedPeriod: "2026-12-19:entardecer"}
	if err := SaveState(st); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	gotSt, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if gotSt != st {
		t.Fatalf("state mismatch: got %+v, want %+v", gotSt, st)
	}

	if err := WriteCurrent("  entardecer \n"); err != nil {
		t.Fatalf("WriteCurrent failed: %v", err)
	}
	if cur := ReadCurrent(); cur != "entardecer" {
		t.Fatalf("ReadCurrent got %q, want %q", cur, "entardecer")
	}
}

func TestConfigHashDetectsChanges(t *testing.T) {
	c1 := Config{InstallMode: "copy", EditConfigs: true, Tools: []string{"kitty", "plasma6"}}
	c2 := Config{InstallMode: "copy", EditConfigs: true, Tools: []string{"plasma6", "kitty"}}
	if ConfigHash("v0.6.0", c1) != ConfigHash("v0.6.0", c2) {
		t.Fatalf("ConfigHash should be order-independent for tools")
	}
	if ConfigHash("v0.6.0", c1) == ConfigHash("v0.7.0", c1) {
		t.Fatalf("ConfigHash should change when binary version changes")
	}
	c3 := Config{InstallMode: "copy", EditConfigs: true, Tools: []string{"kitty", "plasma6", "neovim"}}
	if ConfigHash("v0.6.0", c1) == ConfigHash("v0.6.0", c3) {
		t.Fatalf("ConfigHash should change when tools list changes")
	}
}

func TestLogLevelHelpers(t *testing.T) {
	if got := NormalizeLogLevel(" DEBUG "); got != "debug" {
		t.Fatalf("NormalizeLogLevel got %q, want debug", got)
	}
	if got := NormalizeLogLevel("unknown"); got != "info" {
		t.Fatalf("NormalizeLogLevel fallback got %q, want info", got)
	}
	if !LogLevelAllows("info", "warn") || !LogLevelAllows("info", "info") {
		t.Fatalf("info should allow warn and info")
	}
	if LogLevelAllows("info", "debug") {
		t.Fatalf("info should not allow debug")
	}
	if !LogLevelAllows("debug", "debug") {
		t.Fatalf("debug should allow debug")
	}
	if LogLevelAllows("error", "info") {
		t.Fatalf("error should not allow info")
	}
}

func TestLoadFromInvalidAndLegacyJSON(t *testing.T) {
	tmp := t.TempDir()
	bad := filepath.Join(tmp, "bad.json")
	if err := os.WriteFile(bad, []byte("{not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(bad); err == nil {
		t.Fatalf("expected error for invalid JSON")
	}

	legacy := filepath.Join(tmp, "legacy.json")
	if err := os.WriteFile(legacy, []byte(`{"tools":["kitty"],"edit_configs":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFrom(legacy)
	if err != nil {
		t.Fatalf("unexpected error loading legacy config: %v", err)
	}
	if NormalizeLogLevel(cfg.LogLevel) != "info" {
		t.Fatalf("expected default log level info, got %q", cfg.LogLevel)
	}
	if len(cfg.Tools) != 1 || cfg.Tools[0] != "kitty" {
		t.Fatalf("unexpected tools from legacy config: %+v", cfg.Tools)
	}
}

func TestStateAndCurrentEdgeCases(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))

	if st, err := LoadState(); err != nil || st.LastApplied != "" {
		t.Fatalf("expected empty state when missing, got %+v, %v", st, err)
	}
	if cur := ReadCurrent(); cur != "" {
		t.Fatalf("expected empty current when missing, got %q", cur)
	}

	stPath, err := StatePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(stPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stPath, []byte("{bad-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(); err == nil {
		t.Fatalf("expected error for invalid state.json")
	}

	// writeAtomic deve falhar quando o diretório pai é um arquivo regular.
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SaveTo(filepath.Join(blocker, "config.json"), DefaultConfig()); err == nil {
		t.Fatalf("expected error writing under regular file")
	}

	// Paths com HOME válido devem sempre funcionar.
	if _, err := Dir(); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigPath(); err != nil {
		t.Fatal(err)
	}
	if _, err := CurrentPath(); err != nil {
		t.Fatal(err)
	}
}

func TestStateSyncPauseHelpersAndRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)

	empty := State{}
	if empty.IsSyncPaused(now) {
		t.Fatalf("empty state should not be paused")
	}
	if _, ok := empty.SyncPauseUntilTime(); ok {
		t.Fatalf("empty state should not return a pause timestamp")
	}

	indef := State{SyncPausedIndefinitely: true}
	if !indef.IsSyncPaused(now) {
		t.Fatalf("indefinite state should be paused")
	}

	futureStr := now.Add(2 * time.Hour).Format(time.RFC3339)
	future := State{SyncPausedUntil: futureStr}
	if !future.IsSyncPaused(now) {
		t.Fatalf("future pause should be active")
	}
	if got, ok := future.SyncPauseUntilTime(); !ok || !got.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("SyncPauseUntilTime() = (%v, %t), want (%v, true)", got, ok, now.Add(2*time.Hour))
	}

	expired := State{SyncPausedUntil: now.Add(-1 * time.Minute).Format(time.RFC3339)}
	if expired.IsSyncPaused(now) {
		t.Fatalf("expired pause should not be active")
	}

	invalid := State{SyncPausedUntil: "not-a-timestamp"}
	if invalid.IsSyncPaused(now) {
		t.Fatalf("invalid pause timestamp should not be active")
	}
	if _, ok := invalid.SyncPauseUntilTime(); ok {
		t.Fatalf("invalid pause timestamp should return ok=false")
	}

	// JSON roundtrip via SaveState/LoadState
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	want := State{
		LastApplied:            "noite",
		LastPeriodID:           "2026-12-21:noite",
		SyncPausedIndefinitely: true,
		SyncPausedUntil:        futureStr,
	}
	if err := SaveState(want); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	got, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if got != want {
		t.Fatalf("state roundtrip mismatch: got %+v, want %+v", got, want)
	}
}
