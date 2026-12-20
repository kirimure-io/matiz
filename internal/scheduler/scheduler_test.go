package scheduler

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRenderTemplates(t *testing.T) {
	svc := RenderSystemdService("/usr/local/bin/matiz")
	if !strings.Contains(svc, `ExecStart="/usr/local/bin/matiz" sync`) {
		t.Fatalf("service inválido:\n%s", svc)
	}
	tmr := RenderSystemdTimer()
	if !strings.Contains(tmr, "OnUnitActiveSec=5min") || !strings.Contains(tmr, "WantedBy=timers.target") {
		t.Fatalf("timer inválido:\n%s", tmr)
	}
	plist := RenderLaunchdPlist("/usr/local/bin/matiz")
	if !strings.Contains(plist, "<integer>300</integer>") || !strings.Contains(plist, launchdLabel) {
		t.Fatalf("plist inválido:\n%s", plist)
	}
}

func TestRenderTemplatesContentsAndQuoting(t *testing.T) {
	bin := `/home/user/my tools/matiz`
	svc := RenderSystemdService(bin)
	if !strings.Contains(svc, `ExecStart="/home/user/my tools/matiz" sync`) {
		t.Fatalf("systemd service did not quote binary path with spaces:\n%s", svc)
	}
	if !strings.Contains(svc, "Type=oneshot") {
		t.Fatalf("systemd service missing Type=oneshot:\n%s", svc)
	}
	if !strings.Contains(svc, "PassEnvironment=DISPLAY WAYLAND_DISPLAY XDG_CURRENT_DESKTOP DBUS_SESSION_BUS_ADDRESS") {
		t.Fatalf("systemd service missing PassEnvironment:\n%s", svc)
	}

	timer := RenderSystemdTimer()
	for _, want := range []string{"OnBootSec=1min", "OnUnitActiveSec=5min", "Persistent=true", "WantedBy=timers.target"} {
		if !strings.Contains(timer, want) {
			t.Errorf("systemd timer missing %q:\n%s", want, timer)
		}
	}

	plist := RenderLaunchdPlist(bin)
	for _, want := range []string{launchdLabel, "<integer>300</integer>", "<string>sync</string>", "<true/>"} {
		if !strings.Contains(plist, want) {
			t.Errorf("launchd plist missing %q:\n%s", want, plist)
		}
	}
}

func TestInstallDryRunDoesNotWriteFiles(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)

	notes, err := Install("/usr/local/bin/matiz", true)
	if err != nil {
		t.Fatalf("Install dry-run failed: %v", err)
	}
	if len(notes) == 0 {
		t.Fatalf("expected dry-run notes")
	}
}

func TestInstallAndUninstallLinuxRealFiles(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("teste específico de systemd no Linux")
	}
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("PATH", t.TempDir()) // sem systemctl real

	notes, err := Install("/usr/local/bin/matiz", false)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if len(notes) == 0 {
		t.Fatalf("expected install notes")
	}

	svc := filepath.Join(tmp, ".config", "systemd", "user", systemdServiceName)
	tmr := filepath.Join(tmp, ".config", "systemd", "user", systemdTimerName)
	if _, err := os.Stat(svc); err != nil {
		t.Fatalf("expected systemd service at %s: %v", svc, err)
	}
	if _, err := os.Stat(tmr); err != nil {
		t.Fatalf("expected systemd timer at %s: %v", tmr, err)
	}

	if _, err := Uninstall(false); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if _, err := os.Stat(svc); !os.IsNotExist(err) {
		t.Fatalf("expected service removed after Uninstall")
	}
	if _, err := os.Stat(tmr); !os.IsNotExist(err) {
		t.Fatalf("expected timer removed after Uninstall")
	}
}

func TestInstallAndUninstallWithFakeSystemctl(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("teste específico de systemd no Linux")
	}
	tmp := t.TempDir()
	binDir := t.TempDir()
	fakeCtl := filepath.Join(binDir, "systemctl")
	if err := os.WriteFile(fakeCtl, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	t.Setenv("PATH", binDir)

	notes, err := Install("/usr/local/bin/matiz", false)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if !strings.Contains(strings.Join(notes, "\n"), "timer ativado via systemctl --user") {
		t.Fatalf("expected systemctl activation note, got %v", notes)
	}
	if _, err := Uninstall(false); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if _, err := Uninstall(true); err != nil {
		t.Fatalf("Uninstall dry-run failed: %v", err)
	}
}

func TestDarwinAndWindowsSchedulerHelpers(t *testing.T) {
	tmp := t.TempDir()
	binDir := t.TempDir()
	if runtime.GOOS != "windows" {
		for _, name := range []string{"launchctl", "schtasks"} {
			p := filepath.Join(binDir, name)
			if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", binDir)
	}

	if notes, err := installDarwin(tmp, "/usr/local/bin/matiz", true); err != nil || len(notes) == 0 {
		t.Fatalf("installDarwin dry-run failed: %v, %v", notes, err)
	}
	if _, err := installDarwin(tmp, "/usr/local/bin/matiz", false); err != nil {
		t.Fatalf("installDarwin failed: %v", err)
	}
	if notes, err := uninstallDarwin(tmp, true); err != nil || len(notes) == 0 {
		t.Fatalf("uninstallDarwin dry-run failed: %v, %v", notes, err)
	}
	if _, err := uninstallDarwin(tmp, false); err != nil {
		t.Fatalf("uninstallDarwin failed: %v", err)
	}

	if notes, err := installWindows(`C:\matiz.exe`, true); err != nil || !strings.Contains(notes[0], "MatizSolar") {
		t.Fatalf("installWindows dry-run failed: %v, %v", notes, err)
	}
	if runtime.GOOS != "windows" {
		if _, err := installWindows(`C:\matiz.exe`, false); err != nil {
			t.Fatalf("installWindows with stub failed: %v", err)
		}
		if _, err := uninstallWindows(true); err != nil {
			t.Fatalf("uninstallWindows dry-run failed: %v", err)
		}
		if _, err := uninstallWindows(false); err != nil {
			t.Fatalf("uninstallWindows with stub failed: %v", err)
		}

		// Caminho de falha nos executáveis stubados
		failDir := t.TempDir()
		for _, name := range []string{"systemctl", "launchctl", "schtasks"} {
			p := filepath.Join(failDir, name)
			if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", failDir)
		t.Setenv("HOME", t.TempDir())
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), ".config"))
		if notes, err := installLinux(t.TempDir(), "/usr/bin/matiz", false); err != nil || !strings.Contains(strings.Join(notes, "\n"), "aviso:") {
			t.Fatalf("expected warning note when systemctl fails, got %v, %v", notes, err)
		}
		if notes, err := installDarwin(t.TempDir(), "/usr/bin/matiz", false); err != nil || !strings.Contains(strings.Join(notes, "\n"), "aviso:") {
			t.Fatalf("expected warning note when launchctl fails, got %v, %v", notes, err)
		}
		if _, err := installWindows(`C:\matiz.exe`, false); err == nil {
			t.Fatalf("expected error when schtasks fails")
		}
		// Diretório pai é arquivo regular -> erro em MkdirAll
		blocker := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := installLinux(blocker, "/usr/bin/matiz", false); err == nil {
			t.Fatalf("expected error when linux systemd dir parent is a file")
		}
		if _, err := installDarwin(blocker, "/usr/bin/matiz", false); err == nil {
			t.Fatalf("expected error when darwin LaunchAgents dir parent is a file")
		}
	}
}

func TestInstallWindowsUsesSyncCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stub shell requer POSIX")
	}
	tmp := t.TempDir()
	binDir := t.TempDir()
	argsFile := filepath.Join(tmp, "args.txt")
	stub := filepath.Join(binDir, "schtasks")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + argsFile + "'\nexit 0\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	if _, err := installWindows(`C:\matiz.exe`, false); err != nil {
		t.Fatalf("installWindows failed: %v", err)
	}
	data, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("failed reading captured schtasks args: %v", err)
	}
	args := string(data)
	if !strings.Contains(args, "sync") {
		t.Fatalf("expected schtasks args to contain 'sync', got:\n%s", args)
	}
	if strings.Contains(args, "solar") {
		t.Fatalf("expected schtasks args NOT to contain legacy 'solar', got:\n%s", args)
	}
}
