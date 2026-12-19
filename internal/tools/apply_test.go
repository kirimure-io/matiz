package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/palette"
)

func TestInstallCopyBackupSwitchAndUninstall(t *testing.T) {
	p, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault erro: %v", err)
	}
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfgDir := filepath.Join(home, ".config")
	all := All(home, cfgDir)

	ghostty, _ := Find(all, "ghostty")
	if err := os.MkdirAll(filepath.Dir(ghostty.ConfigFile), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "font-size = 14\n"
	if err := os.WriteFile(ghostty.ConfigFile, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	// Dry-run não deve tocar no disco.
	if _, err := Install(p, []Tool{ghostty}, Options{
		Mode:        "copy",
		EditConfigs: true,
		DryRun:      true,
		Variant:     "alvorada",
	}); err != nil {
		t.Fatalf("dry-run erro: %v", err)
	}
	if _, err := os.Stat(ghostty.ConfigFile + ".bak"); !os.IsNotExist(err) {
		t.Fatal("dry-run não deveria criar backup .bak")
	}

	// Instalação real com edição de config.
	if _, err := Install(p, []Tool{ghostty}, Options{
		Mode:        "copy",
		EditConfigs: true,
		Variant:     "alvorada",
	}); err != nil {
		t.Fatalf("Install erro: %v", err)
	}
	for _, v := range palette.VariantOrder {
		if _, err := os.Stat(filepath.Join(ghostty.ThemeDir, "matiz-"+v)); err != nil {
			t.Fatalf("tema %s não copiado: %v", v, err)
		}
	}
	bakData, err := os.ReadFile(ghostty.ConfigFile + ".bak")
	if err != nil || string(bakData) != original {
		t.Fatalf("backup .bak inválido: %q (%v)", string(bakData), err)
	}

	// Troca idempotente de variante.
	if _, err := SwitchVariant([]Tool{ghostty}, "noite", false); err != nil {
		t.Fatalf("SwitchVariant erro: %v", err)
	}
	cfgBytes, err := os.ReadFile(ghostty.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	cfgStr := string(cfgBytes)
	if !strings.Contains(cfgStr, "theme = matiz-noite") || strings.Count(cfgStr, ">>> matiz >>>") != 1 {
		t.Fatalf("bloco demarcado inválido após SwitchVariant:\n%s", cfgStr)
	}

	// Desinstalação limpa (preservando .bak).
	if _, err := Uninstall([]Tool{ghostty}, false); err != nil {
		t.Fatalf("Uninstall erro: %v", err)
	}
	afterUninstall, err := os.ReadFile(ghostty.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(afterUninstall), "matiz") || !strings.Contains(string(afterUninstall), "font-size = 14") {
		t.Fatalf("config inesperada após Uninstall:\n%s", string(afterUninstall))
	}
	if _, err := os.Stat(ghostty.ConfigFile + ".bak"); err != nil {
		t.Fatal("Uninstall deve preservar o backup .bak")
	}
}
