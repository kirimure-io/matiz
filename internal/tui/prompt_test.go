package tui

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/config"
	"github.com/kirimure/matiz/internal/palette"
)

func TestPrompterConfirm(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		defaultYes bool
		want       bool
	}{
		{"empty_default_yes", "\n", true, true},
		{"empty_default_no", "\n", false, false},
		{"yes_sim", "sim\n", false, true},
		{"no_nao", "não\n", true, false},
		{"retry_then_yes", "talvez\ns\n", false, true},
	}

	for _, tc := range tests {
		var out bytes.Buffer
		p := NewPrompter(strings.NewReader(tc.input), &out)
		got, err := p.Confirm("Confirma?", tc.defaultYes)
		if err != nil {
			t.Fatalf("%s: unexpected err: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestPrompterFloatAndText(t *testing.T) {
	var out bytes.Buffer
	p := NewPrompter(strings.NewReader("\nabc\n-12,9714\n\nSalvador\n"), &out)

	defF, err := p.Float("Lat", -10.5)
	if err != nil || math.Abs(defF-(-10.5)) > 1e-6 {
		t.Fatalf("default Float failed: %v, %v", defF, err)
	}

	commaF, err := p.Float("Lat", 0)
	if err != nil || math.Abs(commaF-(-12.9714)) > 1e-6 {
		t.Fatalf("comma Float failed: %v, %v", commaF, err)
	}

	defT, err := p.Text("Cidade", "Recife")
	if err != nil || defT != "Recife" {
		t.Fatalf("default Text failed: %q, %v", defT, err)
	}

	valT, err := p.Text("Cidade", "Recife")
	if err != nil || valT != "Salvador" {
		t.Fatalf("custom Text failed: %q, %v", valT, err)
	}
}

func TestPrompterChooseOneAndMultiSelect(t *testing.T) {
	var out bytes.Buffer
	p := NewPrompter(strings.NewReader("\n99\n2\n"), &out)
	opts := []string{"A", "B", "C"}

	idx1, err := p.ChooseOne("Escolha", opts, 0)
	if err != nil || idx1 != 0 {
		t.Fatalf("ChooseOne default failed: %d, %v", idx1, err)
	}

	idx2, err := p.ChooseOne("Escolha", opts, 0)
	if err != nil || idx2 != 1 {
		t.Fatalf("ChooseOne retry failed: %d, %v", idx2, err)
	}

	var out2 bytes.Buffer
	p2 := NewPrompter(strings.NewReader("t\nn\n1,3\n\n"), &out2)
	sel, err := p2.MultiSelect("Itens", opts, []bool{false, false, false})
	if err != nil {
		t.Fatalf("MultiSelect failed: %v", err)
	}
	if !sel[0] || sel[1] || !sel[2] {
		t.Fatalf("unexpected MultiSelect state: %v, want [true false true]", sel)
	}

	var out3 bytes.Buffer
	items := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta"}
	p3 := NewPrompter(strings.NewReader("2 5\n\n"), &out3)
	sel3, err := p3.MultiSelectColumns("Catálogo", items, make([]bool, len(items)), 2)
	if err != nil {
		t.Fatalf("MultiSelectColumns failed: %v", err)
	}
	if !sel3[1] || !sel3[4] || sel3[0] {
		t.Fatalf("unexpected MultiSelectColumns state: %v", sel3)
	}
	if !strings.Contains(out3.String(), "Alpha") || !strings.Contains(out3.String(), "Epsilon") {
		t.Fatalf("MultiSelectColumns output missing items:\n%s", out3.String())
	}
}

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

func TestRunInstallDryRunWithScriptedStdin(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("PATH", t.TempDir())
	t.Setenv("NO_COLOR", "1")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()

	// pular detecção (n) -> selecionar todos (t) -> Enter -> cópia (1) -> editar config (n) -> cidade (1) -> timer (n) -> confirmar (s)
	if _, err := w.WriteString("n\nt\n\n1\nn\n1\nn\ns\n"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatal(err)
	}
	out, err := captureStdout(t, func() error {
		return RunInstall(pal, InstallParams{DryRun: true, Version: "test"})
	})
	if err != nil {
		t.Fatalf("RunInstall dry-run failed: %v\noutput:\n%s", err, out)
	}
	if strings.Contains(out, "Nenhuma ferramenta selecionada") {
		t.Fatalf("RunInstall exited early with no tools selected:\n%s", out)
	}
	for _, want := range []string{"Etapa 1/6", "Etapa 2/6", "Etapa 3/6", "Etapa 4/6", "Etapa 5/6", "Etapa 6/6", "[dry-run]"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunInstall output missing %q:\n%s", want, out)
		}
	}
}

func TestRunInstallWithDetectionHistoryAndCustomCity(t *testing.T) {
	tmp := t.TempDir()
	binDir := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("PATH", binDir)
	t.Setenv("HISTFILE", "")
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, ".local", "share"))
	t.Setenv("NO_COLOR", "1")

	// Cria um binário falso (kitty) e um histórico bash com kitty e btop.
	if err := os.WriteFile(filepath.Join(binDir, "kitty"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, ".bash_history"), []byte("kitty\nbtop\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = oldStdin }()

	// detectar (s) -> ler histórico (s) -> confirmar detectadas (Enter) -> abrir catálogo completo (s) -> Enter ->
	// modo symlink (2) -> pasta themes (Enter) -> editar configs (s) -> cidade custom (11) -> nome -> lat -> lon ->
	// timer (s) -> confirmar instalação (s)
	cityChoice := len(config.Cities) + 1
	input := fmt.Sprintf("s\ns\n\ns\n\n2\n\ns\n%d\nMinhaCidade\n-12,97\n-38,50\ns\ns\n", cityChoice)
	if _, err := w.WriteString(input); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatal(err)
	}
	out, err := captureStdout(t, func() error {
		return RunInstall(pal, InstallParams{DryRun: true, Version: "test"})
	})
	if err != nil {
		t.Fatalf("RunInstall detection/history dry-run failed: %v\noutput:\n%s", err, out)
	}
	if strings.Contains(out, "Nenhuma ferramenta selecionada") {
		t.Fatalf("RunInstall exited early with no tools selected:\n%s", out)
	}
	for _, want := range []string{"Histórico verificado", "1 ratificada(s), 1 ignorada(s) por não estarem instaladas", "✓", "Catálogo completo por categoria:", "MinhaCidade", "Etapa 6/6"} {
		if !strings.Contains(out, want) {
			t.Errorf("RunInstall output missing %q:\n%s", want, out)
		}
	}
}
