package tools

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// NeedsRestart retorna os nomes das ferramentas selecionadas que não suportam
// recarga automática silenciosa e precisam ser reiniciadas/recarregadas pelo usuário.
func NeedsRestart(selected []Tool) []string {
	var names []string
	for _, t := range selected {
		switch t.ID {
		case "tmux", "kitty", "ghostty", "plasma6":
			// Suportam recarga automática silenciosa.
			continue
		default:
			// Apenas ferramentas cujas configs são alteradas (SupportsBlock)
			// ou que o usuário configurou para seguir a variante atual.
			if t.SupportsBlock {
				names = append(names, t.Name)
			}
		}
	}
	return names
}

// Reload executa recargas leves e best-effort nos aplicativos configurados
// e dispara o hook opcional on_switch do usuário.
func Reload(selected []Tool, variant, onSwitch string, dryRun bool) []string {
	var notes []string
	for _, t := range selected {
		switch t.ID {
		case "tmux":
			if dryRun {
				notes = append(notes, "[dry-run] recarregaria tmux (source-file ~/.tmux.conf)")
				continue
			}
			if _, err := exec.LookPath("tmux"); err == nil && t.ConfigFile != "" {
				if err := exec.Command("tmux", "source-file", t.ConfigFile).Run(); err == nil {
					notes = append(notes, "tmux recarregado")
				}
			}
		case "kitty":
			if runtime.GOOS == "windows" {
				continue
			}
			if dryRun {
				notes = append(notes, "[dry-run] enviaria SIGUSR1 para kitty")
				continue
			}
			if _, err := exec.LookPath("pkill"); err == nil {
				if err := exec.Command("pkill", "-USR1", "-x", "kitty").Run(); err == nil {
					notes = append(notes, "kitty recarregado")
				}
			}
		case "ghostty":
			if runtime.GOOS == "windows" {
				continue
			}
			if dryRun {
				notes = append(notes, "[dry-run] enviaria SIGUSR2 para ghostty")
				continue
			}
			if _, err := exec.LookPath("pkill"); err == nil {
				if err := exec.Command("pkill", "-USR2", "-x", "ghostty").Run(); err == nil {
					notes = append(notes, "ghostty recarregado")
				}
			}
		case "plasma6":
			if runtime.GOOS != "linux" {
				continue
			}
			scheme := "Matiz" + pascal(variant)
			if dryRun {
				notes = append(notes, fmt.Sprintf("[dry-run] executaria plasma-apply-colorscheme %s", scheme))
				continue
			}
			if _, err := exec.LookPath("plasma-apply-colorscheme"); err == nil {
				if out, err := exec.Command("plasma-apply-colorscheme", scheme).CombinedOutput(); err == nil {
					notes = append(notes, "KDE Plasma 6 atualizado para "+scheme)
				} else {
					msg := strings.TrimSpace(string(out))
					if msg != "" {
						notes = append(notes, fmt.Sprintf("aviso: plasma-apply-colorscheme %s falhou: %v (%s)", scheme, err, msg))
					} else {
						notes = append(notes, fmt.Sprintf("aviso: plasma-apply-colorscheme %s falhou: %v", scheme, err))
					}
				}
			}
		}
	}

	hook := strings.TrimSpace(onSwitch)
	if hook != "" {
		cmdStr := strings.ReplaceAll(hook, "{variant}", variant)
		if dryRun {
			notes = append(notes, fmt.Sprintf("[dry-run] executaria on_switch: %s", cmdStr))
			return notes
		}
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd", "/C", cmdStr)
		} else {
			cmd = exec.Command("sh", "-c", cmdStr)
		}
		if err := cmd.Run(); err != nil {
			notes = append(notes, fmt.Sprintf("erro no hook on_switch: %v", err))
		} else {
			notes = append(notes, "hook on_switch executado")
		}
	}
	return notes
}
