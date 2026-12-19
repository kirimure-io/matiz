package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBinPath string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "matiz-cli-test-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)

	testBinPath = filepath.Join(tmp, "matiz")
	cmd := exec.Command("go", "build", "-ldflags", "-X main.version=1.2.3-test", "-o", testBinPath, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("failed to build matiz binary for CLI tests: " + err.Error() + "\n" + string(out))
	}

	os.Exit(m.Run())
}

func runCLI(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(testBinPath, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestCLIVersionAndHelp(t *testing.T) {
	for _, arg := range []string{"version", "-v", "--version"} {
		out, err := runCLI(t, nil, arg)
		if err != nil {
			t.Fatalf("matiz %s failed: %v\n%s", arg, err, out)
		}
		if strings.TrimSpace(out) != "1.2.3-test" {
			t.Fatalf("matiz %s = %q, want strict semver %q", arg, strings.TrimSpace(out), "1.2.3-test")
		}
	}

	for _, arg := range []string{"help", "-h", "--help"} {
		out, err := runCLI(t, nil, arg)
		if err != nil {
			t.Fatalf("matiz %s failed: %v\n%s", arg, err, out)
		}
		if !strings.Contains(out, "Comandos:") {
			t.Fatalf("matiz %s missing help header:\n%s", arg, out)
		}
	}
}

func TestCLIAuditSolarExportCompletionAndBuild(t *testing.T) {
	tmp := t.TempDir()
	env := []string{
		"HOME=" + tmp,
		"XDG_CONFIG_HOME=" + filepath.Join(tmp, ".config"),
	}

	out, err := runCLI(t, env, "audit")
	if err != nil {
		t.Fatalf("matiz audit failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "52") {
		t.Fatalf("matiz audit output unexpected:\n%s", out)
	}

	out, err = runCLI(t, env, "solar", "--status")
	if err != nil {
		t.Fatalf("matiz solar --status failed: %v\n%s", err, out)
	}

	out, err = runCLI(t, env, "export", "--format", "alacritty", "--variant", "entardecer")
	if err != nil {
		t.Fatalf("matiz export failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Matiz") {
		t.Fatalf("matiz export unexpected output:\n%s", out)
	}

	for _, sh := range []string{"bash", "zsh", "fish", "powershell"} {
		out, err = runCLI(t, env, "completion", sh)
		if err != nil {
			t.Fatalf("matiz completion %s failed: %v\n%s", sh, err, out)
		}
		if strings.TrimSpace(out) == "" {
			t.Fatalf("matiz completion %s returned empty output", sh)
		}
	}

	buildDir := filepath.Join(tmp, "built")
	out, err = runCLI(t, env, "build", "--out", buildDir)
	if err != nil {
		t.Fatalf("matiz build failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(buildDir, "docs", "index.html")); err != nil {
		t.Fatalf("expected docs/index.html in build output: %v", err)
	}
}

func TestCLIErrorCases(t *testing.T) {
	badCases := [][]string{
		{"comando-desconhecido"},
		{"export"},
		{"export", "--format", "inexistente", "--variant", "noite"},
		{"export", "--format", "ghostty", "--variant", "invalida"},
		{"completion"},
		{"completion", "tcsh"},
	}

	for _, args := range badCases {
		if _, err := runCLI(t, nil, args...); err == nil {
			t.Errorf("expected non-zero exit for matiz %v", args)
		}
	}
}

func TestCLIInteractiveInstallerAllToolsAndConfigs(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfgDir := filepath.Join(home, ".config")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(),
		"HOME="+home,
		"XDG_CONFIG_HOME="+cfgDir,
	)

	// Etapa 1: n (pular detecção), Etapa 2: a + Enter (todas as ferramentas),
	// Etapa 3: 1 (copiar), Etapa 4: s (editar todas as configs),
	// Etapa 5: 1 (Salvador, BA), Timer: n, Etapa 6: s (confirmar).
	stdinPayload := "n\na\n\n1\ns\n1\nn\ns\n"

	cmd := exec.Command(testBinPath, "install")
	cmd.Env = env
	cmd.Stdin = strings.NewReader(stdinPayload)
	outBytes, err := cmd.CombinedOutput()
	out := string(outBytes)
	t.Logf("=== OUTPUT matiz install (todas as ferramentas + configs) ===\n%s", out)
	if err != nil {
		t.Fatalf("matiz install falhou: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Pronto!") {
		t.Fatalf("matiz install não concluiu com sucesso:\n%s", out)
	}

	// Verifica arquivos de configuração do próprio Matiz.
	for _, rel := range []string{"config.json", "state.json", "current"} {
		p := filepath.Join(cfgDir, "matiz", rel)
		if _, err := os.Stat(p); err != nil {
			t.Errorf("arquivo esperado ausente (%s): %v", p, err)
		}
	}

	// Executa matiz solar --apply noite para validar troca de variante nas configs criadas.
	solarCmd := exec.Command(testBinPath, "solar", "--apply", "noite", "--no-notify")
	solarCmd.Env = env
	solarOut, err := solarCmd.CombinedOutput()
	t.Logf("=== OUTPUT matiz solar --apply noite --no-notify ===\n%s", string(solarOut))
	if err != nil {
		t.Fatalf("matiz solar --apply noite falhou: %v\n%s", err, string(solarOut))
	}

	// Lista todos os arquivos criados no HOME simulado para inspeção.
	var created []string
	_ = filepath.WalkDir(home, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr == nil && !d.IsDir() {
			rel, _ := filepath.Rel(home, p)
			created = append(created, rel)
		}
		return nil
	})
	t.Logf("=== ARQUIVOS CRIADOS (%d) ===\n%s", len(created), strings.Join(created, "\n"))
	if len(created) < 50 {
		t.Fatalf("esperava dezenas de arquivos criados (temas + configs), obteve %d", len(created))
	}
}
