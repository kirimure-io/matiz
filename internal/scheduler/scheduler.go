// Package scheduler gera, instala e remove o agendamento nativo do `matiz solar`
// (systemd --user no Linux, launchd no macOS, schtasks no Windows) — sem processo residente.
package scheduler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	systemdServiceName = "matiz-solar.service"
	systemdTimerName   = "matiz-solar.timer"
	launchdLabel       = "io.kirimure.matiz-solar"
	windowsTaskName    = "MatizSolar"
)

// RenderSystemdService retorna o conteúdo de matiz-solar.service.
func RenderSystemdService(binPath string) string {
	return strings.Join([]string{
		"[Unit]",
		"Description=Matiz — Ajuste circadiano de cores por horário solar",
		"",
		"[Service]",
		"Type=oneshot",
		"PassEnvironment=DISPLAY WAYLAND_DISPLAY XDG_CURRENT_DESKTOP DBUS_SESSION_BUS_ADDRESS",
		fmt.Sprintf("ExecStart=%q solar", binPath),
		"",
	}, "\n")
}

// RenderSystemdTimer retorna o conteúdo de matiz-solar.timer (a cada 5 min).
func RenderSystemdTimer() string {
	return strings.Join([]string{
		"[Unit]",
		"Description=Executa o Matiz Solar a cada 5 minutos",
		"",
		"[Timer]",
		"OnBootSec=1min",
		"OnUnitActiveSec=5min",
		"Persistent=true",
		"",
		"[Install]",
		"WantedBy=timers.target",
		"",
	}, "\n")
}

// RenderLaunchdPlist retorna o LaunchAgent para macOS (StartInterval 300s).
func RenderLaunchdPlist(binPath string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
    <string>solar</string>
  </array>
  <key>StartInterval</key>
  <integer>300</integer>
  <key>RunAtLoad</key>
  <true/>
</dict>
</plist>
`, launchdLabel, binPath)
}

// Install instala e ativa o agendamento nativo do SO para executar `binPath solar`.
func Install(binPath string, dryRun bool) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	switch runtime.GOOS {
	case "linux":
		return installLinux(home, binPath, dryRun)
	case "darwin":
		return installDarwin(home, binPath, dryRun)
	case "windows":
		return installWindows(binPath, dryRun)
	default:
		return []string{fmt.Sprintf("SO %s sem agendador automático; execute '%s solar' via cron.", runtime.GOOS, binPath)}, nil
	}
}

// Uninstall desativa e remove o agendamento nativo do SO.
func Uninstall(dryRun bool) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	switch runtime.GOOS {
	case "linux":
		return uninstallLinux(home, dryRun)
	case "darwin":
		return uninstallDarwin(home, dryRun)
	case "windows":
		return uninstallWindows(dryRun)
	default:
		return nil, nil
	}
}

func installLinux(home, binPath string, dryRun bool) ([]string, error) {
	dir := filepath.Join(home, ".config", "systemd", "user")
	svc := filepath.Join(dir, systemdServiceName)
	tmr := filepath.Join(dir, systemdTimerName)
	if dryRun {
		return []string{
			fmt.Sprintf("[dry-run] criaria %s", svc),
			fmt.Sprintf("[dry-run] criaria %s", tmr),
			"[dry-run] executaria systemctl --user daemon-reload && systemctl --user enable --now matiz-solar.timer",
		}, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(svc, []byte(RenderSystemdService(binPath)), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(tmr, []byte(RenderSystemdTimer()), 0o644); err != nil {
		return nil, err
	}
	notes := []string{"criado: " + svc, "criado: " + tmr}
	if _, err := exec.LookPath("systemctl"); err == nil {
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
		if err := exec.Command("systemctl", "--user", "enable", "--now", systemdTimerName).Run(); err != nil {
			notes = append(notes, "aviso: ative manualmente com: systemctl --user enable --now matiz-solar.timer")
		} else {
			notes = append(notes, "timer ativado via systemctl --user")
		}
	} else {
		notes = append(notes, "systemctl não encontrado; execute 'matiz solar' via cron a cada 5 min")
	}
	return notes, nil
}

func uninstallLinux(home string, dryRun bool) ([]string, error) {
	dir := filepath.Join(home, ".config", "systemd", "user")
	svc := filepath.Join(dir, systemdServiceName)
	tmr := filepath.Join(dir, systemdTimerName)
	if dryRun {
		return []string{
			"[dry-run] executaria systemctl --user disable --now matiz-solar.timer",
			"[dry-run] removeria " + svc,
			"[dry-run] removeria " + tmr,
		}, nil
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		_ = exec.Command("systemctl", "--user", "disable", "--now", systemdTimerName).Run()
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	}
	_ = os.Remove(svc)
	_ = os.Remove(tmr)
	return []string{"timer systemd --user removido"}, nil
}

func installDarwin(home, binPath string, dryRun bool) ([]string, error) {
	plist := filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist")
	if dryRun {
		return []string{
			fmt.Sprintf("[dry-run] criaria %s", plist),
			fmt.Sprintf("[dry-run] executaria launchctl load -w %s", plist),
		}, nil
	}
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(plist, []byte(RenderLaunchdPlist(binPath)), 0o644); err != nil {
		return nil, err
	}
	notes := []string{"criado: " + plist}
	if err := exec.Command("launchctl", "load", "-w", plist).Run(); err != nil {
		notes = append(notes, "aviso: carregue manualmente com: launchctl load -w "+plist)
	} else {
		notes = append(notes, "LaunchAgent ativado via launchctl")
	}
	return notes, nil
}

func uninstallDarwin(home string, dryRun bool) ([]string, error) {
	plist := filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist")
	if dryRun {
		return []string{"[dry-run] removeria LaunchAgent " + plist}, nil
	}
	_ = exec.Command("launchctl", "unload", "-w", plist).Run()
	_ = os.Remove(plist)
	return []string{"LaunchAgent removido: " + plist}, nil
}

func installWindows(binPath string, dryRun bool) ([]string, error) {
	tr := fmt.Sprintf(`"%s" solar`, binPath)
	if dryRun {
		return []string{fmt.Sprintf("[dry-run] criaria tarefa agendada %s (/SC MINUTE /MO 5)", windowsTaskName)}, nil
	}
	if err := exec.Command("schtasks", "/Create", "/F", "/SC", "MINUTE", "/MO", "5", "/TN", windowsTaskName, "/TR", tr).Run(); err != nil {
		return nil, fmt.Errorf("schtasks: %w", err)
	}
	return []string{"tarefa agendada criada: " + windowsTaskName}, nil
}

func uninstallWindows(dryRun bool) ([]string, error) {
	if dryRun {
		return []string{"[dry-run] removeria tarefa agendada " + windowsTaskName}, nil
	}
	_ = exec.Command("schtasks", "/Delete", "/F", "/TN", windowsTaskName).Run()
	return []string{"tarefa agendada removida: " + windowsTaskName}, nil
}
