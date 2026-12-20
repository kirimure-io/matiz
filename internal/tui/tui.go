// Package tui conduz a instalação interativa guiada em 6 etapas.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kirimure/matiz/internal/config"
	"github.com/kirimure/matiz/internal/palette"
	"github.com/kirimure/matiz/internal/scheduler"
	"github.com/kirimure/matiz/internal/solar"
	"github.com/kirimure/matiz/internal/tools"
)

// InstallParams configura a execução da TUI de instalação.
type InstallParams struct {
	DryRun    bool
	ThemesDir string
	Version   string
}

// RunInstall executa o fluxo guiado em 6 etapas.
func RunInstall(pal *palette.Palette, params InstallParams) error {
	pr := NewPrompter(os.Stdin, os.Stdout)
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	allTools := tools.All(home, cfgDir)

	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║  Matiz — Instalador Interativo (4 Variantes Circadianas)   ║")
	fmt.Println("║  Alvorada · Dia · Entardecer · Noite                       ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Print(RenderPalettePreview(pal, SupportsTruecolor()))
	if params.DryRun {
		fmt.Println("  [modo simulação --dry-run: nenhum arquivo será alterado]")
	}
	fmt.Println()

	// Etapa 1: Consentimento explícito para detecção automática.
	fmt.Println("── Etapa 1/6: Detecção de ferramentas ──")
	allowDetect, err := pr.Confirm("Autoriza verificar seu PATH e pastas de config para detectar ferramentas instaladas?", true)
	if err != nil {
		return err
	}
	detected := map[string]bool{}
	fromHistory := map[string]bool{}
	if allowDetect {
		detected = tools.Detect(allTools)
		fmt.Printf("  %d ferramenta(s) detectada(s).\n", len(detected))

		histFiles := tools.FindHistoryFiles(home, cfgDir)
		if len(histFiles) > 0 {
			shells := make([]string, len(histFiles))
			for i, hf := range histFiles {
				shells[i] = hf.Shell
			}
			allowHist, err := pr.Confirm(fmt.Sprintf("Encontrados históricos de [%s]. Autoriza lê-los localmente para ratificar a detecção?", strings.Join(shells, ", ")), false)
			if err != nil {
				return err
			}
			if allowHist {
				fromHistory = tools.DetectFromHistory(allTools, histFiles)
				ratified, ignored := 0, 0
				for id := range fromHistory {
					if detected[id] {
						ratified++
					} else {
						ignored++
					}
				}
				fmt.Printf("  Histórico verificado (%d arquivo(s)): %d ratificada(s)", len(histFiles), ratified)
				if ignored > 0 {
					fmt.Printf(", %d ignorada(s) por não estarem instaladas", ignored)
				}
				fmt.Println(".")
			}
		}
		fmt.Println()
	} else {
		fmt.Println("  Detecção automática pulada — escolha manualmente abaixo.")
		fmt.Println()
	}

	// Etapa 2: Seleção múltipla das ferramentas.
	fmt.Println("── Etapa 2/6: Selecione onde instalar as 4 variantes ──")
	selectedMap := make(map[string]bool)
	var detectedList []tools.Tool
	for _, t := range allTools {
		if detected[t.ID] {
			detectedList = append(detectedList, t)
		}
	}

	showFullList := len(detectedList) == 0
	if len(detectedList) > 0 {
		maxName := 0
		for _, t := range detectedList {
			if n := len([]rune(t.Name)); n > maxName {
				maxName = n
			}
		}
		labels := make([]string, len(detectedList))
		pre := make([]bool, len(detectedList))
		for i, t := range detectedList {
			origin := ""
			if fromHistory[t.ID] {
				origin = " ✓"
			}
			labels[i] = fmt.Sprintf("%-*s [%-9s]%s", maxName, t.Name, t.Category, origin)
			pre[i] = true
		}
		chosenDetected, err := pr.MultiSelectColumns("Ferramentas detectadas no seu sistema:", labels, pre, 2)
		if err != nil {
			return err
		}
		for i, ok := range chosenDetected {
			if ok {
				selectedMap[detectedList[i].ID] = true
			}
		}
		fmt.Println()
		more, err := pr.Confirm("Deseja incluir outras ferramentas não detectadas?", false)
		if err != nil {
			return err
		}
		showFullList = more
		fmt.Println()
	}

	if showFullList {
		catOrder := []string{"Terminal", "Shell", "Editor", "CLI / TUI", "Desktop", "Apps"}
		ordered := make([]tools.Tool, 0, len(allTools))
		byCat := make(map[string][]tools.Tool)
		for _, t := range allTools {
			byCat[t.Category] = append(byCat[t.Category], t)
		}
		for _, cat := range catOrder {
			ordered = append(ordered, byCat[cat]...)
		}
		labels := make([]string, len(ordered))
		pre := make([]bool, len(ordered))
		for i, t := range ordered {
			tag := ""
			if detected[t.ID] {
				tag = " (detectado)"
			}
			labels[i] = fmt.Sprintf("[%-9s] %-21s%s", t.Category, t.Name, tag)
			pre[i] = selectedMap[t.ID] || detected[t.ID]
		}
		chosen, err := pr.MultiSelectColumns("Catálogo completo por categoria:", labels, pre, 2)
		if err != nil {
			return err
		}
		for i, ok := range chosen {
			selectedMap[ordered[i].ID] = ok
		}
		fmt.Println()
	}

	var selected []tools.Tool
	var selectedIDs []string
	for _, t := range allTools {
		if selectedMap[t.ID] {
			selected = append(selected, t)
			selectedIDs = append(selectedIDs, t.ID)
		}
	}
	if len(selected) == 0 {
		fmt.Println("\nNenhuma ferramenta selecionada. Nada a fazer.")
		return nil
	}
	fmt.Println()

	// Etapa 3: Cópia vs Symlink.
	fmt.Println("── Etapa 3/6: Método de instalação ──")
	modeIdx, err := pr.ChooseOne("Como deseja instalar os arquivos de tema?", []string{
		"Copiar (usa os temas embutidos no binário)",
		"Link simbólico / symlink (aponta para uma pasta themes/ local)",
	}, 0)
	if err != nil {
		return err
	}
	mode := "copy"
	themesDir := params.ThemesDir
	if modeIdx == 1 {
		mode = "symlink"
		if themesDir == "" {
			cwd, _ := os.Getwd()
			defaultDir := filepath.Join(cwd, "themes")
			themesDir, err = pr.Text("Caminho absoluto da pasta themes/", defaultDir)
			if err != nil {
				return err
			}
		}
	}
	fmt.Println()

	// Etapa 4: Edição segura de configs pessoais.
	fmt.Println("── Etapa 4/6: Edição automática de configurações ──")
	fmt.Println("  Quando ativada, o Matiz cria backup (.bak) antes da primeira edição")
	fmt.Println("  e usa blocos demarcados (# >>> matiz >>>) fáceis de remover.")
	editConfigs, err := pr.Confirm("Autoriza editar automaticamente configs simples suportadas (Ghostty, Kitty, Alacritty, Foot, Neovim, Helix, tmux, fzf, delta, btop, glow)?", false)
	if err != nil {
		return err
	}
	fmt.Println()

	// Etapa 5: Localidade para o ajuste solar offline.
	fmt.Println("── Etapa 5/6: Localidade para o ajuste solar (100% offline) ──")
	cityOptions := make([]string, len(config.Cities)+1)
	for i, c := range config.Cities {
		cityOptions[i] = fmt.Sprintf("%s (%.2f, %.2f)", c.Name, c.Latitude, c.Longitude)
	}
	cityOptions[len(config.Cities)] = "Informar latitude e longitude manualmente"
	cityIdx, err := pr.ChooseOne("Escolha sua cidade mais próxima:", cityOptions, 0)
	if err != nil {
		return err
	}
	var loc config.Location
	if cityIdx < len(config.Cities) {
		loc = config.Cities[cityIdx]
	} else {
		name, _ := pr.Text("Nome da localidade", "Minha cidade")
		lat, _ := pr.Float("Latitude (graus, sul negativo)", -12.9714)
		lon, _ := pr.Float("Longitude (graus, oeste negativo)", -38.5014)
		loc = config.Location{Name: name, Latitude: lat, Longitude: lon}
	}
	fmt.Println()

	// Agendamento e notificação de hidratação.
	installTimer, err := pr.Confirm("Instalar timer nativo do SO (matiz sync a cada 5 min)?", true)
	if err != nil {
		return err
	}
	notifyHydration := true
	if installTimer {
		notifyHydration, err = pr.Confirm("Notificar ao trocar de período quando algum app precisar ser reiniciado (OK / Pular)?", true)
		if err != nil {
			return err
		}
	}

	nowInfo := solar.CurrentPeriod(time.Now(), loc.Latitude, loc.Longitude)

	// Etapa 6: Resumo e confirmação.
	fmt.Println()
	fmt.Println("── Etapa 6/6: Resumo ──")
	fmt.Printf("  Ferramentas : %d selecionada(s)\n", len(selected))
	fmt.Printf("  Método      : %s\n", mode)
	fmt.Printf("  Editar cfg  : %v\n", editConfigs)
	fmt.Printf("  Localidade  : %s (%.4f, %.4f)\n", loc.Name, loc.Latitude, loc.Longitude)
	fmt.Printf("  Variante    : %s (calculada para agora)\n", nowInfo.Variant)
	fmt.Printf("  Timer solar : %v (notificar reinício: %v)\n", installTimer, notifyHydration)
	fmt.Println()

	goAhead, err := pr.Confirm("Confirmar e aplicar?", true)
	if err != nil || !goAhead {
		fmt.Println("Instalação cancelada.")
		return nil
	}

	rep, err := tools.Install(pal, selected, tools.Options{
		Mode:        mode,
		ThemesDir:   themesDir,
		EditConfigs: editConfigs,
		DryRun:      params.DryRun,
		Variant:     nowInfo.Variant,
	})
	if err != nil {
		return err
	}
	for _, a := range rep.Actions {
		fmt.Println("  •", a)
	}

	cfg := config.Config{
		Location:        loc,
		InstallMode:     mode,
		ThemesDir:       themesDir,
		EditConfigs:     editConfigs,
		Tools:           selectedIDs,
		NotifyHydration: notifyHydration,
	}
	if params.DryRun {
		fmt.Println("  • [dry-run] salvaria ~/.config/matiz/config.json e ~/.config/matiz/current")
	} else {
		if err := config.Save(cfg); err != nil {
			return err
		}
		if err := config.WriteCurrent(nowInfo.Variant); err != nil {
			return err
		}
		_ = config.SaveState(config.State{
			LastApplied:  nowInfo.Variant,
			LastPeriodID: nowInfo.PeriodID,
			ConfigHash:   config.ConfigHash(params.Version, cfg),
		})
		fmt.Println("  • configuração salva em ~/.config/matiz/config.json")
	}

	if installTimer {
		binPath, _ := os.Executable()
		notes, err := scheduler.Install(binPath, params.DryRun)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  aviso ao instalar timer: %v\n", err)
		}
		for _, n := range notes {
			fmt.Println("  •", n)
		}
	}

	if len(rep.Hints) > 0 {
		fmt.Println("\nPassos manuais opcionais:")
		for _, h := range rep.Hints {
			fmt.Println(h)
			fmt.Println()
		}
	}

	fmt.Println("Pronto! Que o Matiz cuide bem dos seus olhos ao longo do dia. 🌊")
	return nil
}
