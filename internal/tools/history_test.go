package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindHistoryFilesAndDetectFromHistory(t *testing.T) {
	tmp := t.TempDir()
	dataHome := filepath.Join(tmp, ".local", "share")
	fishDir := filepath.Join(dataHome, "fish")
	if err := os.MkdirAll(fishDir, 0o755); err != nil {
		t.Fatal(err)
	}

	bashHist := filepath.Join(tmp, ".bash_history")
	zshHist := filepath.Join(tmp, ".zsh_history")
	fishHist := filepath.Join(fishDir, "fish_history")

	if err := os.WriteFile(bashHist, []byte("sudo kitty\nFOO=1 nvim main.go\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zshHist, []byte(": 1700000000:0;btop\n: 1700000001:0;/usr/bin/batcat README.md\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fishHist, []byte("- cmd: yazi\n  when: 1700000002\n- cmd: echo hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HISTFILE", "")
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_DATA_HOME", dataHome)

	files := FindHistoryFiles(tmp, filepath.Join(tmp, ".config"))
	if len(files) != 3 {
		t.Fatalf("expected 3 history files, got %d: %+v", len(files), files)
	}

	all := All(tmp, filepath.Join(tmp, ".config"))
	matched := DetectFromHistory(all, files)
	for _, wantID := range []string{"kitty", "neovim", "btop", "bat", "yazi"} {
		if !matched[wantID] {
			t.Errorf("expected tool %q to be detected from history, got %+v", wantID, matched)
		}
	}
	if matched["emacs"] {
		t.Errorf("did not expect emacs to match history")
	}
}
