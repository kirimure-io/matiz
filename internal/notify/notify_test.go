package notify

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPromptReloadWithFakeNotifySend(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("teste específico de notify-send no Linux")
	}

	tests := []struct {
		name   string
		script string
		want   Decision
	}{
		{
			name:   "user_clicks_ok",
			script: "#!/bin/sh\necho ok\n",
			want:   Apply,
		},
		{
			name:   "user_clicks_skip",
			script: "#!/bin/sh\necho skip\n",
			want:   Skip,
		},
		{
			name:   "fallback_on_wait_failure",
			script: "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = \"--wait\" ] && exit 1; done\nexit 0\n",
			want:   Apply,
		},
		{
			name:   "unknown_output_defaults_to_apply",
			script: "#!/bin/sh\necho maybe\n",
			want:   Apply,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			binDir := t.TempDir()
			fake := filepath.Join(binDir, "notify-send")
			if err := os.WriteFile(fake, []byte(tc.script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", binDir)

			got := PromptReload("Noite", []string{"Neovim", "VS Code"})
			if got != tc.want {
				t.Fatalf("PromptReload() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPromptReloadWithoutBinaryDefaultsToApply(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("teste específico de notify-send no Linux")
	}
	t.Setenv("PATH", t.TempDir())
	if got := PromptReload("Dia", []string{"Zed"}); got != Apply {
		t.Fatalf("expected Apply when notify-send is absent, got %v", got)
	}
}

func TestNotifyDarwinAndWindowsWithStubs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stubs require POSIX")
	}
	ctx := context.Background()

	// Darwin: osascript
	binDir := t.TempDir()
	osa := filepath.Join(binDir, "osascript")
	t.Setenv("PATH", binDir)
	if err := os.WriteFile(osa, []byte("#!/bin/sh\necho 'button returned:Pular'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyDarwin(ctx, "T", "B"); got != Skip {
		t.Fatalf("notifyDarwin skip got %v, want Skip", got)
	}
	if err := os.WriteFile(osa, []byte("#!/bin/sh\necho 'button returned:OK'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyDarwin(ctx, "T", "B"); got != Apply {
		t.Fatalf("notifyDarwin ok got %v, want Apply", got)
	}
	if err := os.WriteFile(osa, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyDarwin(ctx, "T", "B"); got != Apply {
		t.Fatalf("notifyDarwin error got %v, want Apply", got)
	}

	// Windows: powershell
	ps := filepath.Join(binDir, "powershell")
	if err := os.WriteFile(ps, []byte("#!/bin/sh\necho 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyWindows(ctx, "T", "B"); got != Skip {
		t.Fatalf("notifyWindows cancel got %v, want Skip", got)
	}
	if err := os.WriteFile(ps, []byte("#!/bin/sh\necho 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyWindows(ctx, "T", "B"); got != Apply {
		t.Fatalf("notifyWindows ok got %v, want Apply", got)
	}
	if err := os.WriteFile(ps, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := notifyWindows(ctx, "T", "B"); got != Apply {
		t.Fatalf("notifyWindows error got %v, want Apply", got)
	}
}
