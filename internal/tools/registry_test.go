package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/generators"
	"github.com/kirimure/matiz/internal/palette"
)

func TestRegistryCompletenessAndThemeMapping(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}
	genFiles, err := generators.GenerateAllFiles(pal)
	if err != nil {
		t.Fatalf("GenerateAllFiles failed: %v", err)
	}
	genSet := make(map[string]bool, len(genFiles))
	for _, f := range genFiles {
		genSet[f.RelPath] = true
	}

	tmp := t.TempDir()
	all := All(tmp, filepath.Join(tmp, ".config"))
	if len(all) < 17 {
		t.Fatalf("expected at least 17 tools, got %d", len(all))
	}

	seen := make(map[string]bool, len(all))
	for _, tool := range all {
		if tool.ID == "" || tool.Name == "" || tool.Category == "" || tool.ThemeDir == "" {
			t.Fatalf("tool with missing metadata: %+v", tool)
		}
		if seen[tool.ID] {
			t.Fatalf("duplicate tool ID: %q", tool.ID)
		}
		seen[tool.ID] = true

		if _, ok := Find(all, tool.ID); !ok {
			t.Fatalf("Find failed for %q", tool.ID)
		}

		if tool.ThemeFiles != nil {
			for _, v := range palette.VariantOrder {
				rel := tool.ThemeFiles(v)
				// ThemeFiles returns path relative to themes/
				fullRel := "themes/" + rel
				if !genSet[fullRel] {
					t.Errorf("tool %s variant %s maps to missing generated file %q", tool.ID, v, fullRel)
				}
			}
		}

		if tool.SupportsBlock && tool.BlockFn == nil {
			t.Errorf("tool %s has SupportsBlock=true but nil BlockFn", tool.ID)
		}
		if tool.BlockFn != nil {
			for _, v := range palette.VariantOrder {
				if strings.TrimSpace(tool.BlockFn(v, tool.ThemeDir)) == "" {
					t.Errorf("tool %s BlockFn(%s) returned empty string", tool.ID, v)
				}
			}
		}
	}

	if _, ok := Find(all, "nao-existe"); ok {
		t.Fatalf("Find should return false for unknown ID")
	}
}

func TestInstallAllToolsWithRestrictedConfigDir(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfgDir := filepath.Join(home, ".config")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(home, 0o750); err != nil {
		t.Fatal(err)
	}

	all := All(home, cfgDir)

	// Dry-run across all tools must succeed without creating theme files.
	if _, err := Install(pal, all, Options{
		Mode:        "copy",
		EditConfigs: false,
		DryRun:      true,
		Variant:     "alvorada",
	}); err != nil {
		t.Fatalf("Install dry-run across all tools failed: %v", err)
	}

	// Real copy install across all 17 tools.
	rep, err := Install(pal, all, Options{
		Mode:        "copy",
		EditConfigs: false,
		DryRun:      false,
		Variant:     "alvorada",
	})
	if err != nil {
		t.Fatalf("Install across all tools failed: %v", err)
	}
	if len(rep.Actions) == 0 {
		t.Fatalf("expected non-empty install actions")
	}

	for _, tool := range all {
		info, err := os.Stat(tool.ThemeDir)
		if err != nil {
			t.Errorf("expected ThemeDir %q to exist for %s: %v", tool.ThemeDir, tool.ID, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("expected ThemeDir %q to be a directory for %s", tool.ThemeDir, tool.ID)
		}
	}
}

func TestNeedsRestartAndReloadDryRun(t *testing.T) {
	tmp := t.TempDir()
	all := All(tmp, filepath.Join(tmp, ".config"))

	restart := NeedsRestart(all)
	for _, name := range restart {
		if name == "Tmux" || name == "Kitty" || name == "Ghostty" || name == "KDE Plasma 6" {
			t.Errorf("auto-reloadable tool %q should not be in NeedsRestart", name)
		}
	}

	notes := Reload(all, "noite", "echo hook", true)
	if len(notes) == 0 {
		t.Fatalf("expected dry-run reload notes")
	}
}

func TestUpsertBlockIdempotencyAndRemove(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "app.conf")
	if err := os.WriteFile(cfgPath, []byte("font = monospace\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := &Report{}

	if err := UpsertBlock(cfgPath, "#", "theme = matiz-dia", false, rep); err != nil {
		t.Fatalf("first UpsertBlock failed: %v", err)
	}
	if err := UpsertBlock(cfgPath, "#", "theme = matiz-noite", false, rep); err != nil {
		t.Fatalf("second UpsertBlock failed: %v", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if strings.Count(content, blockStartSuffix) != 1 {
		t.Fatalf("expected exactly 1 matiz block, got:\n%s", content)
	}
	if !strings.Contains(content, "theme = matiz-noite") || strings.Contains(content, "theme = matiz-dia") {
		t.Fatalf("expected block to be updated to noite, got:\n%s", content)
	}

	if err := RemoveBlock(cfgPath, "#", false, rep); err != nil {
		t.Fatalf("RemoveBlock failed: %v", err)
	}
	afterRemove, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(afterRemove), blockStartSuffix) {
		t.Fatalf("expected matiz block to be removed, got:\n%s", string(afterRemove))
	}
	if !strings.Contains(string(afterRemove), "font = monospace") {
		t.Fatalf("expected original config line preserved, got:\n%s", string(afterRemove))
	}
}

func TestInstallSymlinkModeDetectAndBackupPreservation(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}

	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfgDir := filepath.Join(home, ".config")
	themesDir := filepath.Join(tmp, "themes")
	binDir := filepath.Join(tmp, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "ghostty"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	all := All(home, cfgDir)
	detected := Detect(all)
	if !detected["ghostty"] {
		t.Fatalf("expected ghostty to be detected via fake binary in PATH")
	}

	// Prepara pasta themes/ real para modo symlink.
	if _, err := generators.BuildAll(pal, tmp); err != nil {
		t.Fatalf("BuildAll failed: %v", err)
	}

	ghostty, _ := Find(all, "ghostty")
	if err := os.MkdirAll(filepath.Dir(ghostty.ConfigFile), 0o755); err != nil {
		t.Fatal(err)
	}
	originalCfg := "font-size = 13\n"
	if err := os.WriteFile(ghostty.ConfigFile, []byte(originalCfg), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(pal, []Tool{ghostty}, Options{
		Mode:        "symlink",
		ThemesDir:   themesDir,
		EditConfigs: true,
		Variant:     "alvorada",
	}); err != nil {
		t.Fatalf("symlink Install failed: %v", err)
	}

	linkTarget := filepath.Join(ghostty.ThemeDir, "matiz-alvorada")
	fi, err := os.Lstat(linkTarget)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected symlink at %s, got err=%v mode=%v", linkTarget, err, fi)
	}

	// Segunda alteração não deve sobrescrever o .bak original.
	if _, err := Install(pal, []Tool{ghostty}, Options{
		Mode:        "symlink",
		ThemesDir:   themesDir,
		EditConfigs: true,
		Variant:     "noite",
	}); err != nil {
		t.Fatalf("second Install failed: %v", err)
	}
	bakData, err := os.ReadFile(ghostty.ConfigFile + ".bak")
	if err != nil || string(bakData) != originalCfg {
		t.Fatalf("expected original .bak preserved (%q), got %q (err=%v)", originalCfg, string(bakData), err)
	}
}

func TestDetectIgnoresSharedConfigFiles(t *testing.T) {
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{".bashrc", ".gitconfig"} {
		if err := os.WriteFile(filepath.Join(home, f), []byte("# shared\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("PATH", t.TempDir())

	detected := Detect(All(home, cfgDir))
	if detected["fzf"] {
		t.Errorf("fzf should not be detected solely from ~/.bashrc")
	}
	if detected["delta"] {
		t.Errorf("delta should not be detected solely from ~/.gitconfig")
	}
}
