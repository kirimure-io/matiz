package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/kirimure/matiz/internal/config"
	"github.com/kirimure/matiz/internal/solar"
	"github.com/kirimure/matiz/internal/tools"
	"github.com/kirimure/matiz/internal/tui"
)

type doctorCheck struct {
	Status string `json:"status"` // "ok", "warn", "error"
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "emite o diagnóstico em JSON")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	var checks []doctorCheck
	issues := 0
	record := func(status, label, detail string) {
		if status == "error" {
			issues++
		}
		checks = append(checks, doctorCheck{Status: status, Label: label, Detail: detail})
	}

	exe, exeErr := os.Executable()
	if exeErr == nil {
		record("ok", "binário", exe)
	} else {
		record("warn", "binário", fmt.Sprintf("não foi possível detectar: %v", exeErr))
	}

	cfgPath, _ := config.ConfigPath()
	cfg, err := config.Load()
	if err != nil {
		record("error", "config.json", err.Error())
	} else {
		if _, statErr := os.Stat(cfgPath); statErr == nil {
			record("ok", "config.json", fmt.Sprintf("%s (tools=%d, log_level=%s)", cfgPath, len(cfg.Tools), config.NormalizeLogLevel(cfg.LogLevel)))
		} else {
			record("warn", "config.json", "ausente (execute 'matiz install')")
		}

		st, _ := config.LoadState()
		current := config.ReadCurrent()
		now := time.Now()
		info := solar.CurrentPeriod(now, cfg.Location.Latitude, cfg.Location.Longitude)
		cfgHash := config.ConfigHash(version, cfg)
		if st.ConfigHash == cfgHash && st.LastApplied == info.Variant && current == info.Variant {
			record("ok", "convergência", fmt.Sprintf("convergido em '%s' (hash=%s)", info.Variant, cfgHash))
		} else {
			record("warn", "convergência", fmt.Sprintf("pendente (recomendada=%s, current=%q, last_applied=%q, hash=%s/%s)",
				info.Variant, current, st.LastApplied, st.ConfigHash, cfgHash))
		}
		if st.IsSyncPaused(now) {
			if st.SyncPausedIndefinitely {
				record("warn", "sync automático", "pausado indefinidamente (use 'matiz sync --force' para retomar)")
			} else if until, ok := st.SyncPauseUntilTime(); ok {
				record("warn", "sync automático", fmt.Sprintf("pausado até %s (use 'matiz sync --force' para retomar)", until.Local().Format("2006-01-02 15:04")))
			}
		}

		home, _ := os.UserHomeDir()
		cfgDir, _ := os.UserConfigDir()
		all := tools.All(home, cfgDir)
		for _, id := range cfg.Tools {
			t, found := tools.Find(all, id)
			if !found {
				record("warn", "tool:"+id, "ID desconhecido no catálogo")
				continue
			}
			if t.Binary != "" {
				if _, err := exec.LookPath(t.Binary); err != nil {
					record("warn", "tool:"+id, fmt.Sprintf("binário %q não encontrado no $PATH", t.Binary))
					continue
				}
			}
			record("ok", "tool:"+id, t.Name)
		}

		if runtime.GOOS == "linux" {
			svcPath := filepath.Join(home, ".config", "systemd", "user", "matiz-solar.service")
			tmrPath := filepath.Join(home, ".config", "systemd", "user", "matiz-solar.timer")
			if data, err := os.ReadFile(svcPath); err == nil {
				content := string(data)
				execBin := extractExecStartBin(content)
				switch {
				case !strings.Contains(content, " sync"):
					record("warn", "systemd service", "ExecStart antigo (re-execute 'matiz install' para usar 'matiz sync')")
				case !strings.Contains(content, "PassEnvironment="):
					record("warn", "systemd service", "sem PassEnvironment= (re-execute 'matiz install' para atualizar)")
				case exe != "" && execBin != "" && !sameExecutable(execBin, exe):
					record("warn", "systemd service", fmt.Sprintf("ExecStart aponta para %s, mas o binário atual é %s (re-execute 'matiz install')", execBin, exe))
				default:
					record("ok", "systemd service", svcPath)
				}
			} else {
				record("warn", "systemd service", "não encontrado (execute 'matiz install')")
			}
			if _, err := os.Stat(tmrPath); err == nil {
				record("ok", "systemd timer", tmrPath)
			} else {
				record("warn", "systemd timer", "não encontrado (execute 'matiz install')")
			}

			display := os.Getenv("DISPLAY")
			wayland := os.Getenv("WAYLAND_DISPLAY")
			dbus := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
			if display != "" || wayland != "" {
				record("ok", "sessão gráfica", fmt.Sprintf("WAYLAND_DISPLAY=%q DISPLAY=%q DBUS=%t", wayland, display, dbus != ""))
			} else {
				record("warn", "sessão gráfica", "DISPLAY e WAYLAND_DISPLAY vazios neste ambiente")
			}
		}

		if path, hint := checkShellCompletion(home); path != "" {
			record("ok", "autocomplete", path)
		} else if hint != "" {
			record("warn", "autocomplete", hint)
		}
	}

	if *asJSON {
		payload := struct {
			Version string        `json:"version"`
			OS      string        `json:"os"`
			Arch    string        `json:"arch"`
			OK      bool          `json:"ok"`
			Issues  int           `json:"issues"`
			Checks  []doctorCheck `json:"checks"`
		}{
			Version: version,
			OS:      runtime.GOOS,
			Arch:    runtime.GOARCH,
			OK:      issues == 0,
			Issues:  issues,
			Checks:  checks,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(payload); err != nil {
			return err
		}
	} else {
		useColor := tui.SupportsTruecolor()
		fmt.Printf("Matiz Doctor — Diagnóstico do ambiente (v%s, %s/%s)\n\n", version, runtime.GOOS, runtime.GOARCH)
		for _, c := range checks {
			var tag string
			switch c.Status {
			case "ok":
				tag = tui.Colorize("#74b886", "[OK]   ", useColor)
			case "warn":
				tag = tui.Colorize("#d3a859", "[AVISO]", useColor)
			default:
				tag = tui.Colorize("#e57c84", "[ERRO] ", useColor)
			}
			fmt.Printf("  %s %-28s %s\n", tag, c.Label, c.Detail)
		}
		fmt.Println()
		if issues == 0 {
			fmt.Println("Diagnóstico concluído sem erros críticos.")
		}
	}

	if issues > 0 {
		return fmt.Errorf("diagnóstico encontrou %d erro(s)", issues)
	}
	return nil
}

func extractExecStartBin(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "ExecStart=") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(line, "ExecStart="))
		if strings.HasPrefix(val, "\"") {
			rest := val[1:]
			if end := strings.Index(rest, "\""); end >= 0 {
				return rest[:end]
			}
			return rest
		}
		fields := strings.Fields(val)
		if len(fields) > 0 {
			return fields[0]
		}
	}
	return ""
}

func sameExecutable(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if ra, err := filepath.EvalSymlinks(ca); err == nil {
		ca = ra
	}
	if rb, err := filepath.EvalSymlinks(cb); err == nil {
		cb = rb
	}
	return ca == cb
}

func checkShellCompletion(home string) (foundPath string, hint string) {
	shell := filepath.Base(os.Getenv("SHELL"))
	var candidates []string
	switch shell {
	case "bash":
		candidates = []string{
			filepath.Join(home, ".local/share/bash-completion/completions/matiz"),
			"/usr/share/bash-completion/completions/matiz",
			"/etc/bash_completion.d/matiz",
		}
		hint = "não encontrado para bash — instale com: matiz completion bash | sudo tee /etc/bash_completion.d/matiz > /dev/null"
	case "zsh":
		candidates = []string{
			filepath.Join(home, ".zsh/completions/_matiz"),
			"/usr/local/share/zsh/site-functions/_matiz",
			"/usr/share/zsh/vendor-completions/_matiz",
			"/usr/share/zsh/site-functions/_matiz",
		}
		hint = "não encontrado para zsh — instale com: sudo mkdir -p /usr/local/share/zsh/site-functions && matiz completion zsh | sudo tee /usr/local/share/zsh/site-functions/_matiz > /dev/null"
	case "fish":
		candidates = []string{
			filepath.Join(home, ".config/fish/completions/matiz.fish"),
			"/usr/share/fish/vendor_completions.d/matiz.fish",
		}
		hint = "não encontrado para fish — instale com: mkdir -p ~/.config/fish/completions && matiz completion fish > ~/.config/fish/completions/matiz.fish"
	default:
		return "", ""
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, ""
		}
	}
	return "", hint
}
