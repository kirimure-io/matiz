package main

import (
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
)

func cmdDoctor() error {
	issues := 0
	ok := func(label, detail string) {
		fmt.Printf("  [OK]    %-28s %s\n", label, detail)
	}
	warn := func(label, detail string) {
		fmt.Printf("  [AVISO] %-28s %s\n", label, detail)
	}
	fail := func(label, detail string) {
		issues++
		fmt.Printf("  [ERRO]  %-28s %s\n", label, detail)
	}

	fmt.Printf("Matiz Doctor — Diagnóstico do ambiente (v%s, %s/%s)\n\n", version, runtime.GOOS, runtime.GOARCH)

	if exe, err := os.Executable(); err == nil {
		ok("binário", exe)
	} else {
		warn("binário", fmt.Sprintf("não foi possível detectar: %v", err))
	}

	cfgPath, _ := config.ConfigPath()
	cfg, err := config.Load()
	if err != nil {
		fail("config.json", err.Error())
		return fmt.Errorf("diagnóstico encontrou %d erro(s)", issues)
	}
	if _, statErr := os.Stat(cfgPath); statErr == nil {
		ok("config.json", fmt.Sprintf("%s (tools=%d, log_level=%s)", cfgPath, len(cfg.Tools), config.NormalizeLogLevel(cfg.LogLevel)))
	} else {
		warn("config.json", "ausente (execute 'matiz install')")
	}

	st, _ := config.LoadState()
	current := config.ReadCurrent()
	info := solar.CurrentPeriod(time.Now(), cfg.Location.Latitude, cfg.Location.Longitude)
	cfgHash := config.ConfigHash(version, cfg)
	if st.ConfigHash == cfgHash && st.LastApplied == info.Variant && current == info.Variant {
		ok("convergência", fmt.Sprintf("convergido em '%s' (hash=%s)", info.Variant, cfgHash))
	} else {
		warn("convergência", fmt.Sprintf("pendente (recomendada=%s, current=%q, last_applied=%q, hash=%s/%s)",
			info.Variant, current, st.LastApplied, st.ConfigHash, cfgHash))
	}

	home, _ := os.UserHomeDir()
	cfgDir, _ := os.UserConfigDir()
	all := tools.All(home, cfgDir)
	for _, id := range cfg.Tools {
		t, found := tools.Find(all, id)
		if !found {
			warn("tool:"+id, "ID desconhecido no catálogo")
			continue
		}
		if t.Binary != "" {
			if _, err := exec.LookPath(t.Binary); err != nil {
				warn("tool:"+id, fmt.Sprintf("binário %q não encontrado no $PATH", t.Binary))
				continue
			}
		}
		ok("tool:"+id, t.Name)
	}

	if runtime.GOOS == "linux" {
		svcPath := filepath.Join(home, ".config", "systemd", "user", "matiz-solar.service")
		tmrPath := filepath.Join(home, ".config", "systemd", "user", "matiz-solar.timer")
		if data, err := os.ReadFile(svcPath); err == nil {
			if strings.Contains(string(data), "PassEnvironment=") {
				ok("systemd service", svcPath)
			} else {
				warn("systemd service", "sem PassEnvironment= (re-execute 'matiz install' para atualizar)")
			}
		} else {
			warn("systemd service", "não encontrado (execute 'matiz install')")
		}
		if _, err := os.Stat(tmrPath); err == nil {
			ok("systemd timer", tmrPath)
		} else {
			warn("systemd timer", "não encontrado (execute 'matiz install')")
		}

		display := os.Getenv("DISPLAY")
		wayland := os.Getenv("WAYLAND_DISPLAY")
		dbus := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
		if display != "" || wayland != "" {
			ok("sessão gráfica", fmt.Sprintf("WAYLAND_DISPLAY=%q DISPLAY=%q DBUS=%t", wayland, display, dbus != ""))
		} else {
			warn("sessão gráfica", "DISPLAY e WAYLAND_DISPLAY vazios neste ambiente")
		}
	}

	fmt.Println()
	if issues > 0 {
		return fmt.Errorf("diagnóstico encontrou %d erro(s)", issues)
	}
	fmt.Println("Diagnóstico concluído sem erros críticos.")
	return nil
}
