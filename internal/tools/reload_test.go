package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReloadDryRunAndHook(t *testing.T) {
	selected := []Tool{
		{ID: "tmux", Name: "Tmux", ConfigFile: "/tmp/tmux.conf"},
		{ID: "kitty", Name: "Kitty"},
		{ID: "ghostty", Name: "Ghostty"},
		{ID: "plasma6", Name: "KDE Plasma 6"},
	}

	notes := Reload(selected, "noite", "echo switch-{variant}", true)
	joined := strings.Join(notes, "\n")
	for _, want := range []string{"tmux", "kitty", "ghostty", "plasma-apply-colorscheme MatizNoite", "switch-noite"} {
		if !strings.Contains(joined, want) {
			t.Errorf("dry-run Reload missing %q in:\n%s", want, joined)
		}
	}

	if runtime.GOOS != "windows" {
		okNotes := Reload(nil, "dia", "echo ok-{variant}", false)
		if len(okNotes) != 1 || okNotes[0] != "hook on_switch executado" {
			t.Fatalf("unexpected ok hook notes: %v", okNotes)
		}

		failNotes := Reload(nil, "dia", "echo boom >&2; exit 2", false)
		if len(failNotes) != 1 || !strings.HasPrefix(failNotes[0], "aviso: hook on_switch falhou:") || !strings.Contains(failNotes[0], "boom") {
			t.Fatalf("unexpected fail hook notes: %v", failNotes)
		}
	}
}

func TestRunReloadCmd(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script stubs require POSIX")
	}
	binDir := t.TempDir()
	okScript := filepath.Join(binDir, "stub-ok")
	failScript := filepath.Join(binDir, "stub-fail")
	noSrvScript := filepath.Join(binDir, "stub-nosrv")

	if err := os.WriteFile(okScript, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(failScript, []byte("#!/bin/sh\necho bad-config >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(noSrvScript, []byte("#!/bin/sh\necho 'no server running on /tmp/tmux' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	n := runReloadCmd(nil, "reloaded", "stub-ok", false, okScript)
	if len(n) != 1 || n[0] != "reloaded" {
		t.Fatalf("expected ok note, got %v", n)
	}

	n = runReloadCmd(nil, "reloaded", "stub-fail", false, failScript)
	if len(n) != 1 || !strings.Contains(n[0], "aviso: stub-fail falhou:") || !strings.Contains(n[0], "bad-config") {
		t.Fatalf("expected failure warning note, got %v", n)
	}

	n = runReloadCmd(nil, "reloaded", "stub-nosrv", true, noSrvScript)
	if len(n) != 0 {
		t.Fatalf("expected no note when ignoring no server running, got %v", n)
	}

	n = runReloadCmd(nil, "reloaded", "missing", false, filepath.Join(binDir, "does-not-exist"))
	if len(n) != 0 {
		t.Fatalf("expected no note for missing binary, got %v", n)
	}
}

func TestReloadPlasma6LogsFailureWarning(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("teste específico de plasma-apply-colorscheme no Linux")
	}
	binDir := t.TempDir()
	stub := filepath.Join(binDir, "plasma-apply-colorscheme")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho 'no display' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	notes := Reload([]Tool{{ID: "plasma6", Name: "KDE Plasma 6"}}, "noite", "", false)
	if len(notes) != 1 {
		t.Fatalf("expected 1 warning note, got %v", notes)
	}
	if !strings.Contains(notes[0], "aviso: plasma-apply-colorscheme MatizNoite falhou:") || !strings.Contains(notes[0], "no display") {
		t.Fatalf("unexpected plasma6 failure note: %q", notes[0])
	}
}
