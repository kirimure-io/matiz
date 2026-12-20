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

func TestNeovimLuaBlockInstallSwitchUninstall(t *testing.T) {
	p, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault erro: %v", err)
	}
	home := filepath.Join(t.TempDir(), "home")
	cfgDir := filepath.Join(home, ".config")
	nvim, ok := Find(All(home, cfgDir), "neovim")
	if !ok {
		t.Fatal("neovim não encontrado no registry")
	}
	if err := os.MkdirAll(filepath.Dir(nvim.ConfigFile), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "vim.opt.number = true\n"
	if err := os.WriteFile(nvim.ConfigFile, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(p, []Tool{nvim}, Options{
		Mode:        "copy",
		EditConfigs: true,
		Variant:     "dia",
	}); err != nil {
		t.Fatalf("Install neovim erro: %v", err)
	}
	got, err := os.ReadFile(nvim.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	wantSub := "-- >>> matiz >>>\nvim.cmd.colorscheme(\"matiz-dia\")\n-- <<< matiz <<<"
	if !strings.Contains(string(got), wantSub) {
		t.Fatalf("init.lua não contém bloco esperado:\n%s", string(got))
	}

	if _, err := SwitchVariant([]Tool{nvim}, "noite", false); err != nil {
		t.Fatalf("SwitchVariant neovim erro: %v", err)
	}
	got, _ = os.ReadFile(nvim.ConfigFile)
	if !strings.Contains(string(got), `vim.cmd.colorscheme("matiz-noite")`) {
		t.Fatalf("init.lua não atualizado para noite:\n%s", string(got))
	}

	if _, err := Uninstall([]Tool{nvim}, false); err != nil {
		t.Fatalf("Uninstall neovim erro: %v", err)
	}
	got, _ = os.ReadFile(nvim.ConfigFile)
	if strings.Contains(string(got), "matiz") || !strings.Contains(string(got), "vim.opt.number = true") {
		t.Fatalf("init.lua inesperado após Uninstall:\n%s", string(got))
	}
}

func TestInstallOverBrokenSymlink(t *testing.T) {
	p, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault erro: %v", err)
	}
	home := filepath.Join(t.TempDir(), "home")
	cfgDir := filepath.Join(home, ".config")
	ghostty, _ := Find(All(home, cfgDir), "ghostty")

	if err := os.MkdirAll(ghostty.ThemeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	brokenDst := filepath.Join(ghostty.ThemeDir, "matiz-alvorada")
	if err := os.Symlink("/caminho/inexistente/matiz-alvorada", brokenDst); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(p, []Tool{ghostty}, Options{
		Mode:    "copy",
		Variant: "dia",
	}); err != nil {
		t.Fatalf("Install deveria substituir symlink quebrado, mas falhou: %v", err)
	}
	fi, err := os.Lstat(brokenDst)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("esperado arquivo regular após cópia por cima de symlink quebrado")
	}
}

func TestSymlinkInstallDetectAndErrors(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfgDir := filepath.Join(home, ".config")
	themesDir := filepath.Join(tmp, "themes")

	for _, rel := range []string{
		"terminals/ghostty/matiz-alvorada",
		"terminals/ghostty/matiz-dia",
		"terminals/ghostty/matiz-entardecer",
		"terminals/ghostty/matiz-noite",
		"editors/vscode/package.json",
		"editors/neovim/lua/matiz/init.lua",
		"editors/neovim/colors/matiz-alvorada.lua",
		"editors/neovim/colors/matiz-dia.lua",
		"editors/neovim/colors/matiz-entardecer.lua",
		"editors/neovim/colors/matiz-noite.lua",
	} {
		p := filepath.Join(themesDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("ok"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	all := All(home, cfgDir)
	var subset []Tool
	for _, id := range []string{"ghostty", "neovim", "vscode"} {
		if tool, ok := Find(all, id); ok {
			subset = append(subset, tool)
		}
	}

	if _, err := Install(pal, subset, Options{Mode: "symlink", ThemesDir: themesDir, DryRun: true, Variant: "noite"}); err != nil {
		t.Fatalf("symlink dry-run failed: %v", err)
	}
	if _, err := Install(pal, subset, Options{Mode: "symlink", ThemesDir: themesDir, EditConfigs: true, Variant: "noite"}); err != nil {
		t.Fatalf("symlink install failed: %v", err)
	}
	if _, err := Install(pal, subset, Options{Mode: "symlink", ThemesDir: themesDir, EditConfigs: true, Variant: "dia"}); err != nil {
		t.Fatalf("symlink reinstall failed: %v", err)
	}
	if _, err := Uninstall(subset, false); err != nil {
		t.Fatalf("symlink uninstall failed: %v", err)
	}
	if _, err := SwitchVariant(subset, "invalida", false); err == nil {
		t.Fatalf("expected error for invalid variant")
	}
	rep := &Report{}
	if err := RemoveBlock(filepath.Join(tmp, "missing.conf"), "#", false, rep); err != nil {
		t.Fatalf("RemoveBlock missing file failed: %v", err)
	}
	if err := UpsertBlock(filepath.Join(tmp, "dry.conf"), "#", "theme = matiz-noite", true, rep); err != nil {
		t.Fatalf("UpsertBlock dry-run failed: %v", err)
	}

	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("PATH", t.TempDir())
	if err := os.MkdirAll(filepath.Join(cfgDir, "rofi", "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	detected := Detect(all)
	if !detected["rofi"] {
		t.Fatalf("expected rofi detected via dedicated ThemeDir")
	}
	if detected["tmux"] {
		t.Fatalf("did not expect tmux detected just because $HOME exists")
	}
	if err := os.WriteFile(filepath.Join(home, ".tmux.conf"), []byte("# ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Detect(all)["tmux"] {
		t.Fatalf("expected tmux detected when ~/.tmux.conf exists")
	}
	if _, err := Uninstall(subset, true); err != nil {
		t.Fatalf("Uninstall dry-run failed: %v", err)
	}
	if err := RemoveBlock(filepath.Join(tmp, "dry.conf"), "#", true, rep); err != nil {
		t.Fatalf("RemoveBlock dry-run failed: %v", err)
	}

	// Existência de ~/.config/matiz não deve gerar falso positivo para starship, delta ou fzf.
	matizCfgDir := filepath.Join(cfgDir, "matiz")
	if err := os.MkdirAll(matizCfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(matizCfgDir, "config.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	detectedAfterMatiz := Detect(all)
	for _, id := range []string{"starship", "delta", "fzf"} {
		if detectedAfterMatiz[id] {
			t.Errorf("did not expect %q to be detected just because ~/.config/matiz exists", id)
		}
	}
}
