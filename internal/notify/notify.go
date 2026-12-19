// Package notify exibe uma notificação gentil de hidratação na troca circadiana,
// com botões OK (aplicar) e Pular (adiar a transição atual) e timeout seguro.
package notify

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Decision indica a resposta do usuário à notificação de hidratação.
type Decision int

const (
	Apply Decision = iota
	Skip
)

// PromptHydration exibe a notificação com timeout de 45s.
// Retorna Apply em caso de confirmação ou ausência de suporte gráfico a ações;
// retorna Skip apenas se o usuário clicar explicitamente em "Pular".
func PromptHydration(variantLabel string) Decision {
	title := "Matiz — Hora de ajustar as cores"
	body := fmt.Sprintf("Transição para %s. Que tal uma pausa rápida para beber água enquanto recarregamos suas aplicações?", variantLabel)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "linux":
		return notifyLinux(ctx, title, body)
	case "darwin":
		return notifyDarwin(ctx, title, body)
	case "windows":
		return notifyWindows(ctx, title, body)
	default:
		return Apply
	}
}

func notifyLinux(ctx context.Context, title, body string) Decision {
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return Apply
	}
	cmd := exec.CommandContext(ctx, bin,
		"--app-name=Matiz",
		"--expire-time=45000",
		"--wait",
		"--action=ok=OK",
		"--action=skip=Pular",
		title,
		body,
	)
	out, err := cmd.Output()
	if err == nil {
		ans := strings.TrimSpace(string(out))
		if ans == "skip" {
			return Skip
		}
		return Apply
	}
	// Fallback para libnotify antigo sem suporte a --action/--wait.
	_ = exec.CommandContext(ctx, bin, "--app-name=Matiz", title, body).Run()
	return Apply
}

func notifyDarwin(ctx context.Context, title, body string) Decision {
	script := fmt.Sprintf(
		`display dialog %q with title %q buttons {"Pular", "OK"} default button "OK" giving up after 45`,
		body, title,
	)
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).Output()
	if err != nil {
		return Apply
	}
	if strings.Contains(string(out), "button returned:Pular") {
		return Skip
	}
	return Apply
}

func notifyWindows(ctx context.Context, title, body string) Decision {
	ps := fmt.Sprintf(
		`$w = New-Object -ComObject WScript.Shell; $r = $w.Popup(%q, 45, %q, 1 + 64); Write-Output $r`,
		body, title,
	)
	out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", ps).Output()
	if err != nil {
		return Apply
	}
	// WScript.Shell.Popup retorna 2 quando o usuário clica em Cancelar.
	if strings.TrimSpace(string(out)) == "2" {
		return Skip
	}
	return Apply
}
