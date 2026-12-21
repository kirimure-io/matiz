// Binário único do Matiz — família de esquemas de cores costeira e circadiana
// ancorada na identidade visual da kirimure.io e otimizada para telas OLED.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/kirimure/matiz/internal/completion"
	"github.com/kirimure/matiz/internal/config"
	"github.com/kirimure/matiz/internal/generators"
	"github.com/kirimure/matiz/internal/manpage"
	"github.com/kirimure/matiz/internal/notify"
	"github.com/kirimure/matiz/internal/palette"
	"github.com/kirimure/matiz/internal/scheduler"
	"github.com/kirimure/matiz/internal/solar"
	"github.com/kirimure/matiz/internal/tools"
	"github.com/kirimure/matiz/internal/tui"
)

// version é injetada via -ldflags "-X main.version=..." durante builds de release.
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	var err error
	switch os.Args[1] {
	case "audit":
		err = cmdAudit(os.Args[2:])
	case "build":
		err = cmdBuild(os.Args[2:])
	case "export":
		err = cmdExport(os.Args[2:])
	case "completion":
		err = cmdCompletion(os.Args[2:])
	case "doctor":
		err = cmdDoctor(os.Args[2:])
	case "preview":
		err = cmdPreview()
	case "man":
		fmt.Print(manpage.Generate(version))
	case "install":
		err = cmdInstall(os.Args[2:])
	case "uninstall":
		err = cmdUninstall(os.Args[2:])
	case "apply":
		err = cmdApply(os.Args[2:])
	case "status":
		err = cmdStatus(os.Args[2:])
	case "sync":
		err = cmdSync(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "Subcomando desconhecido: %q\n", os.Args[1])
		if hint := suggestCommand(os.Args[1]); hint != "" {
			fmt.Fprintf(os.Stderr, "Você quis dizer: matiz %s?\n", hint)
		}
		fmt.Fprintln(os.Stderr)
		printHelp()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("Matiz — Cores da Baía de Todos-os-Santos para o seu dia inteiro.")
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  matiz <comando> [opções]")
	fmt.Println()
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Principais:")
	fmt.Fprintln(w, "  install\tInstalador interativo TUI (4 variantes + localidade + timer solar)")
	fmt.Fprintln(w, "  \tOpções: --dry-run, --themes-dir <caminho>")
	fmt.Fprintln(w, "  uninstall\tRemove temas, blocos demarcados e timer (preserva backups .bak)")
	fmt.Fprintln(w, "  \tOpções: --dry-run")
	fmt.Fprintln(w, "  apply <variante>\tAplica uma variante imediatamente (alvorada|dia|entardecer|noite)")
	fmt.Fprintln(w, "  \tOpções: --dry-run, --no-notify, --log-level <nível>, --delay <horas|indefinite|0>")
	fmt.Fprintln(w, "  status\tExibe variante ativa, horários do sol, convergência e log_level")
	fmt.Fprintln(w, "  \tOpções: --json")
	fmt.Fprintln(w, "  sync\tReconcilia as ferramentas com config.json e o horário solar (100% offline)")
	fmt.Fprintln(w, "  \tOpções: --dry-run, --no-notify, --log-level <nível>, --force")
	fmt.Fprintln(w, "  preview\tMostra uma prévia truecolor das 4 variantes no terminal")
	fmt.Fprintln(w, "  export <ferramenta>\tExporta um tema para stdout (aceita --variant <variante>)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Diagnóstico:")
	fmt.Fprintln(w, "  doctor\tDiagnostica config, convergência, ferramentas, timer e autocomplete")
	fmt.Fprintln(w, "  \tOpções: --json")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Shell e Manual:")
	fmt.Fprintln(w, "  completion <shell>\tGera autocomplete (bash|zsh|fish|powershell)")
	fmt.Fprintln(w, "  man\tGera a página de manual matiz(1) em formato roff")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Desenvolvimento:")
	fmt.Fprintln(w, "  audit\tExecuta as 64 verificações de WCAG 2.1, OKLCH e ergonomia OLED")
	fmt.Fprintln(w, "  \tOpções: --json")
	fmt.Fprintln(w, "  build\tGera os 250 arquivos em themes/ e docs/")
	fmt.Fprintln(w, "  \tOpções: --out <diretório> (padrão: .)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Outros:")
	fmt.Fprintln(w, "  version\tExibe a versão do binário")
	fmt.Fprintln(w, "  help\tExibe esta ajuda")
	_ = w.Flush()
}

func cmdPreview() error {
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	fmt.Println("Matiz — Prévia das 4 variantes circadianas")
	fmt.Println()
	fmt.Print(tui.RenderPalettePreview(pal, tui.SupportsTruecolor()))
	return nil
}

func suggestCommand(input string) string {
	candidates := []string{"install", "uninstall", "apply", "status", "sync", "preview", "export", "doctor", "completion", "man", "audit", "build", "version", "help"}
	s := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(input, "--"), "-"))
	best, bestDist := "", 3
	for _, c := range candidates {
		d := editDistance(s, c)
		if d < bestDist {
			best = c
			bestDist = d
		}
	}
	return best
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	dp := make([]int, len(rb)+1)
	for j := range dp {
		dp[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		prev := dp[0]
		dp[0] = i
		for j := 1; j <= len(rb); j++ {
			cur := dp[j]
			cost := 0
			if ra[i-1] != rb[j-1] {
				cost = 1
			}
			m := dp[j] + 1
			if dp[j-1]+1 < m {
				m = dp[j-1] + 1
			}
			if prev+cost < m {
				m = prev + cost
			}
			dp[j] = m
			prev = cur
		}
	}
	return dp[len(rb)]
}

func cmdAudit(args []string) error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "emite o resultado em JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	ok, results := palette.AuditPalette(pal)
	if *asJSON {
		passed := 0
		for _, r := range results {
			if r.Passed {
				passed++
			}
		}
		payload := struct {
			OK      bool                   `json:"ok"`
			Passed  int                    `json:"passed"`
			Total   int                    `json:"total"`
			Results []palette.CheckResult  `json:"results"`
		}{
			OK:      ok,
			Passed:  passed,
			Total:   len(results),
			Results: results,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(payload); err != nil {
			return err
		}
	} else {
		fmt.Println(palette.FormatReport(results))
	}
	if !ok {
		os.Exit(1)
	}
	return nil
}

func cmdBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	outDir := fs.String("out", ".", "diretório raiz de saída")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	written, err := generators.BuildAll(pal, *outDir)
	if err != nil {
		return err
	}
	fmt.Printf("Gerados %d arquivos do Matiz:\n", len(written))
	for _, path := range written {
		fmt.Println("  -", path)
	}
	return nil
}

func cmdExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	format := fs.String("format", "", "formato/ferramenta (ex.: ghostty, btop, glow, zellij, fish, obsidian)")
	variant := fs.String("variant", "noite", "variante (alvorada|dia|entardecer|noite)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target := *format
	if target == "" && fs.NArg() > 0 {
		target = fs.Arg(0)
	}
	if target == "" {
		return fmt.Errorf("uso: matiz export <ferramenta> [--variant <variante>]")
	}
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	out, err := generators.Export(pal, target, *variant)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func cmdCompletion(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("informe o shell: matiz completion <bash|zsh|fish|powershell>")
	}
	script, err := completion.Generate(args[0])
	if err != nil {
		return err
	}
	fmt.Print(script)
	return nil
}

func cmdInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "simula tudo sem alterar arquivos")
	themesDir := fs.String("themes-dir", "", "pasta themes/ local (para modo symlink)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	return tui.RunInstall(pal, tui.InstallParams{
		DryRun:    *dryRun,
		ThemesDir: *themesDir,
		Version:   version,
	})
}

func cmdUninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "simula tudo sem alterar arquivos")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runUninstall(*dryRun)
}

type syncDelay struct {
	indefinite bool
	duration   time.Duration
}

var isInteractiveInput = func(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		return false
	}
	if devNull, err := os.Stat(os.DevNull); err == nil && os.SameFile(fi, devNull) {
		return false
	}
	return true
}

func parseSyncDelay(raw string) (syncDelay, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "0", "0h", "0m", "0s", "none", "off", "nao", "não", "no":
		return syncDelay{}, nil
	case "indefinite", "indefinitely", "indefinido", "indefinidamente", "forever", "inf":
		return syncDelay{indefinite: true}, nil
	}
	if d, err := time.ParseDuration(s); err == nil {
		if d < 0 {
			return syncDelay{}, fmt.Errorf("valor inválido para --delay: %q (não pode ser negativo)", raw)
		}
		return syncDelay{duration: d}, nil
	}
	if h, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64); err == nil && !math.IsNaN(h) && !math.IsInf(h, 0) && h >= 0 {
		return syncDelay{duration: time.Duration(h * float64(time.Hour))}, nil
	}
	return syncDelay{}, fmt.Errorf("valor inválido para --delay: %q (use horas ex.: 2 ou 2h, 'indefinite' ou '0')", raw)
}

func promptSyncDelay(pr *tui.Prompter) (syncDelay, error) {
	choice, err := pr.ChooseOne("Adiar a sincronização automática (matiz sync)?", []string{
		"Não adiar (retoma no próximo matiz sync)",
		"Adiar por X horas",
		"Adiar indefinidamente (até 'matiz sync --force' ou 'matiz apply')",
	}, 0)
	if err != nil {
		return syncDelay{}, err
	}
	switch choice {
	case 0:
		return syncDelay{}, nil
	case 2:
		return syncDelay{indefinite: true}, nil
	default:
		for {
			hours, err := pr.Float("Quantas horas adiar?", 2)
			if err != nil {
				return syncDelay{}, err
			}
			if hours <= 0 || math.IsNaN(hours) || math.IsInf(hours, 0) {
				fmt.Fprintln(pr.Out, "  Informe um número maior que zero.")
				continue
			}
			return syncDelay{duration: time.Duration(hours * float64(time.Hour))}, nil
		}
	}
}

func cmdApply(args []string) error {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "simula a troca sem alterar arquivos")
	noNotify := fs.Bool("no-notify", false, "não exibe notificação de hidratação")
	logLevelFlag := fs.String("log-level", "", "nível de log (error|warn|info|debug); sobrescreve config.json")
	delayFlag := fs.String("delay", "", "adia a sincronização automática (ex.: 2, 2h, indefinite, 0)")

	var variant string
	var parseArgs []string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		variant = args[0]
		parseArgs = args[1:]
	} else {
		parseArgs = args
	}
	if err := fs.Parse(parseArgs); err != nil {
		return err
	}
	if variant == "" {
		if fs.NArg() == 0 {
			return fmt.Errorf("uso: matiz apply <alvorada|dia|entardecer|noite> [--dry-run] [--delay <horas|indefinite|0>]")
		}
		variant = fs.Arg(0)
	}
	delaySet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "delay" {
			delaySet = true
		}
	})
	return applyVariantNow(variant, *logLevelFlag, *noNotify, *dryRun, *delayFlag, delaySet)
}

func applyVariantNow(variant, logLevelFlag string, _ bool, dryRun bool, delayFlag string, delaySet bool) error {
	if !tools.ValidVariant(variant) {
		return fmt.Errorf("variante inválida: %q (use alvorada, dia, entardecer ou noite)", variant)
	}
	var delay syncDelay
	var err error
	if delaySet {
		delay, err = parseSyncDelay(delayFlag)
		if err != nil {
			return err
		}
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logLevel := config.NormalizeLogLevel(cfg.LogLevel)
	if logLevelFlag != "" {
		logLevel = config.NormalizeLogLevel(logLevelFlag)
	}
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	info := solar.CurrentPeriod(time.Now(), cfg.Location.Latitude, cfg.Location.Longitude)
	cfgHash := config.ConfigHash(version, cfg)
	solarLog(logLevel, "info", "aplicando variante %s manualmente", variant)
	if len(cfg.Tools) == 0 {
		solarLog(logLevel, "warn", "nenhuma ferramenta configurada em config.json — execute 'matiz install' para aplicar nos seus apps")
	}
	if err := applyTransition(cfg, pal, variant, info.PeriodID, cfgHash, true, logLevel, dryRun); err != nil {
		return err
	}
	if !delaySet && isInteractiveInput(os.Stdin) {
		delay, err = promptSyncDelay(tui.NewPrompter(os.Stdin, os.Stdout))
		if err != nil {
			return err
		}
	}
	if delay.indefinite || delay.duration > 0 {
		if dryRun {
			if delay.indefinite {
				solarLog(logLevel, "info", "  [dry-run] pausaria sincronização automática indefinidamente")
			} else {
				until := time.Now().Add(delay.duration)
				solarLog(logLevel, "info", "  [dry-run] pausaria sincronização automática até %s", until.Local().Format("2006-01-02 15:04"))
			}
			return nil
		}
		st, loadErr := config.LoadState()
		if loadErr != nil {
			st = config.State{
				LastApplied:  variant,
				LastPeriodID: info.PeriodID,
				ConfigHash:   cfgHash,
			}
		}
		st.SyncPausedIndefinitely = delay.indefinite
		if delay.indefinite {
			st.SyncPausedUntil = ""
		} else {
			until := time.Now().Add(delay.duration)
			st.SyncPausedUntil = until.Format(time.RFC3339)
		}
		if err := config.SaveState(st); err != nil {
			solarLog(logLevel, "warn", "falha ao gravar pausa em state.json: %v", err)
			return err
		}
		if delay.indefinite {
			solarLog(logLevel, "info", "sincronização automática pausada indefinidamente (use 'matiz sync --force' para retomar)")
		} else if until, ok := st.SyncPauseUntilTime(); ok {
			solarLog(logLevel, "info", "sincronização automática pausada até %s (use 'matiz sync --force' para retomar)", until.Local().Format("2006-01-02 15:04"))
		}
	}
	return nil
}

func runUninstall(dryRun bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	all := tools.All(home, cfgDir)
	cfg, _ := config.Load()

	var target []tools.Tool
	if len(cfg.Tools) > 0 {
		for _, id := range cfg.Tools {
			if t, ok := tools.Find(all, id); ok {
				target = append(target, t)
			}
		}
	} else {
		target = all
	}

	rep, err := tools.Uninstall(target, dryRun)
	if err != nil {
		return err
	}
	for _, a := range rep.Actions {
		fmt.Println("  •", a)
	}
	notes, err := scheduler.Uninstall(dryRun)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  aviso ao remover timer: %v\n", err)
	}
	for _, n := range notes {
		fmt.Println("  •", n)
	}
	fmt.Println("Desinstalação concluída (backups .bak foram preservados).")
	return nil
}

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "emite o status em JSON")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logLevel := config.NormalizeLogLevel(cfg.LogLevel)
	now := time.Now()
	info := solar.CurrentPeriod(now, cfg.Location.Latitude, cfg.Location.Longitude)
	current := config.ReadCurrent()
	cfgHash := config.ConfigHash(version, cfg)
	s := info.Schedule
	st, _ := config.LoadState()
	converged := st.ConfigHash == cfgHash && st.LastApplied == info.Variant && current == info.Variant
	paused := st.IsSyncPaused(now)
	pausedIndef := st.SyncPausedIndefinitely
	pausedUntil := ""
	if paused && !pausedIndef {
		pausedUntil = st.SyncPausedUntil
	}

	if *asJSON {
		payload := map[string]any{
			"location":                 cfg.Location,
			"timestamp":                now.Format(time.RFC3339),
			"sunrise":                  s.Sunrise.Format("15:04"),
			"sunset":                   s.Sunset.Format("15:04"),
			"recommended":              info.Variant,
			"current":                  current,
			"last_applied":             st.LastApplied,
			"config_hash":              cfgHash,
			"converged":                converged,
			"log_level":                logLevel,
			"polar_fallback":           s.PolarFallback,
			"sync_paused":              paused,
			"sync_paused_indefinitely": pausedIndef,
			"sync_paused_until":        pausedUntil,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}

	fmt.Printf("Matiz Status — %s (%.4f, %.4f)\n", cfg.Location.Name, cfg.Location.Latitude, cfg.Location.Longitude)
	fmt.Printf("  Agora            : %s\n", now.Format("2006-01-02 15:04"))
	fmt.Printf("  Nascer do sol    : %s\n", s.Sunrise.Format("15:04"))
	fmt.Printf("  Pôr do sol       : %s\n", s.Sunset.Format("15:04"))
	fmt.Printf("  Alvorada         : %s – %s\n", s.AlvoradaStart.Format("15:04"), s.DiaStart.Format("15:04"))
	fmt.Printf("  Dia              : %s – %s\n", s.DiaStart.Format("15:04"), s.EntardecerStart.Format("15:04"))
	fmt.Printf("  Entardecer       : %s – %s\n", s.EntardecerStart.Format("15:04"), s.NoiteStart.Format("15:04"))
	fmt.Printf("  Noite            : %s – %s\n", s.NoiteStart.Format("15:04"), s.AlvoradaStart.Format("15:04"))
	fmt.Printf("  Recomendada      : %s\n", info.Variant)
	if current != "" {
		fmt.Printf("  Ativa (current)  : %s\n", current)
	}
	if st.LastApplied != "" {
		fmt.Printf("  Estado (state)   : %s (convergido: %t)\n", st.LastApplied, converged)
	} else {
		fmt.Printf("  Estado (state)   : não reconciliado\n")
	}
	if paused {
		if pausedIndef {
			fmt.Println("  Sync automático  : pausado indefinidamente (use 'matiz sync --force' para retomar)")
		} else if until, ok := st.SyncPauseUntilTime(); ok {
			fmt.Printf("  Sync automático  : pausado até %s (use 'matiz sync --force' para retomar)\n", until.Local().Format("2006-01-02 15:04"))
		}
	}
	fmt.Printf("  Log level        : %s\n", logLevel)
	if s.PolarFallback {
		fmt.Println("  Nota             : latitude polar extrema (fallback 06:00/18:00)")
	}
	return nil
}

func cmdSync(args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	noNotify := fs.Bool("no-notify", false, "não exibe notificação de hidratação")
	logLevelFlag := fs.String("log-level", "", "nível de log (error|warn|info|debug); sobrescreve config.json")
	dryRun := fs.Bool("dry-run", false, "simula a troca sem alterar arquivos")
	force := fs.Bool("force", false, "ignora pausa de sincronização automática e reconcilia imediatamente")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logLevel := config.NormalizeLogLevel(cfg.LogLevel)
	if *logLevelFlag != "" {
		logLevel = config.NormalizeLogLevel(*logLevelFlag)
	}
	pal, err := palette.LoadDefault()
	if err != nil {
		return err
	}
	now := time.Now()
	info := solar.CurrentPeriod(now, cfg.Location.Latitude, cfg.Location.Longitude)
	current := config.ReadCurrent()
	cfgHash := config.ConfigHash(version, cfg)

	solarLog(logLevel, "debug", "local=%q (%.4f, %.4f) nascer=%s por=%s periodo=%s",
		cfg.Location.Name, cfg.Location.Latitude, cfg.Location.Longitude,
		info.Schedule.Sunrise.Format("15:04"), info.Schedule.Sunset.Format("15:04"), info.PeriodID)
	solarLog(logLevel, "debug", "config tools=%v edit_configs=%t install_mode=%s config_hash=%s",
		cfg.Tools, cfg.EditConfigs, cfg.InstallMode, cfgHash)
	solarLog(logLevel, "debug", "env DISPLAY=%q WAYLAND_DISPLAY=%q DBUS_SESSION_BUS_ADDRESS=%t",
		os.Getenv("DISPLAY"), os.Getenv("WAYLAND_DISPLAY"), os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "")

	st, _ := config.LoadState()
	solarLog(logLevel, "debug", "state last_applied=%q last_period=%q skipped_period=%q config_hash=%q sync_paused_indefinitely=%t sync_paused_until=%q current=%q",
		st.LastApplied, st.LastPeriodID, st.SkippedPeriod, st.ConfigHash, st.SyncPausedIndefinitely, st.SyncPausedUntil, current)

	if !*force && st.IsSyncPaused(now) {
		if st.SyncPausedIndefinitely {
			solarLog(logLevel, "info", "sincronização automática pausada indefinidamente (use 'matiz sync --force' para retomar)")
		} else if until, ok := st.SyncPauseUntilTime(); ok {
			solarLog(logLevel, "info", "sincronização automática pausada até %s (use 'matiz sync --force' para retomar)", until.Local().Format("2006-01-02 15:04"))
		}
		return nil
	}

	configChanged := st.ConfigHash != cfgHash
	if !configChanged && st.LastApplied == info.Variant && current == info.Variant {
		if (st.SyncPausedIndefinitely || st.SyncPausedUntil != "") && !*dryRun {
			st.SyncPausedIndefinitely = false
			st.SyncPausedUntil = ""
			_ = config.SaveState(st)
			if *force {
				solarLog(logLevel, "info", "sincronização automática retomada (estado já convergido em %s)", info.Variant)
				return nil
			}
		}
		solarLog(logLevel, "info", "estado já convergido (variante=%s, janela=%s)", info.Variant, info.PeriodID)
		return nil
	}
	if !configChanged && st.SkippedPeriod == info.PeriodID {
		solarLog(logLevel, "info", "transição pulada pelo usuário (variante=%s, janela=%s)", info.Variant, info.PeriodID)
		return nil
	}

	reason := "transição solar"
	if configChanged {
		reason = "mudança de config/versão"
	} else if current != info.Variant {
		reason = "divergência em current"
	}
	solarLog(logLevel, "info", "reconciliando estado (motivo=%q, variante=%s, anterior=%q)", reason, info.Variant, st.LastApplied)

	if cfg.NotifyHydration && cfg.EditConfigs && !*noNotify && !*dryRun && st.LastApplied != info.Variant {
		home, _ := os.UserHomeDir()
		cfgDir, _ := os.UserConfigDir()
		all := tools.All(home, cfgDir)
		var selected []tools.Tool
		for _, id := range cfg.Tools {
			if t, ok := tools.Find(all, id); ok {
				selected = append(selected, t)
			}
		}
		restartApps := tools.NeedsRestart(selected)
		if len(restartApps) > 0 {
			label := pal.Variants[info.Variant].DisplayName()
			if notify.PromptReload(label, restartApps) == notify.Skip {
				st.SkippedPeriod = info.PeriodID
				_ = config.SaveState(st)
				solarLog(logLevel, "info", "transição para %s pulada para esta janela", label)
				return nil
			}
		}
	}

	return applyTransition(cfg, pal, info.Variant, info.PeriodID, cfgHash, configChanged, logLevel, *dryRun)
}

func solarLog(configuredLevel, msgLevel, format string, args ...any) {
	if !config.LogLevelAllows(configuredLevel, msgLevel) {
		return
	}
	prefix := strings.ToUpper(msgLevel)
	fmt.Printf("[%s] solar: "+format+"\n", append([]any{prefix}, args...)...)
}

func applyTransition(cfg config.Config, pal *palette.Palette, variant, periodID, cfgHash string, reconcileInstall bool, logLevel string, dryRun bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	all := tools.All(home, cfgDir)
	var selected []tools.Tool
	for _, id := range cfg.Tools {
		if t, ok := tools.Find(all, id); ok {
			selected = append(selected, t)
		}
	}

	if reconcileInstall && len(selected) > 0 {
		rep, err := tools.Install(pal, selected, tools.Options{
			Mode:        cfg.InstallMode,
			ThemesDir:   cfg.ThemesDir,
			EditConfigs: cfg.EditConfigs,
			DryRun:      dryRun,
			Variant:     variant,
		})
		if err != nil {
			return err
		}
		for _, a := range rep.Actions {
			solarLog(logLevel, "info", "  %s", a)
		}
	} else if cfg.EditConfigs && len(selected) > 0 {
		rep, err := tools.SwitchVariant(selected, variant, dryRun)
		if err != nil {
			return err
		}
		for _, a := range rep.Actions {
			solarLog(logLevel, "info", "  %s", a)
		}
	}

	if dryRun {
		solarLog(logLevel, "info", "  [dry-run] gravaria '%s' em ~/.config/matiz/current", variant)
	} else {
		if err := config.WriteCurrent(variant); err != nil {
			return err
		}
		if err := config.SaveState(config.State{
			LastApplied:  variant,
			LastPeriodID: periodID,
			ConfigHash:   cfgHash,
		}); err != nil {
			solarLog(logLevel, "warn", "falha ao gravar state.json: %v", err)
		}
	}

	for _, note := range tools.Reload(selected, variant, cfg.OnSwitch, dryRun) {
		if strings.HasPrefix(note, "aviso:") {
			solarLog(logLevel, "warn", "  %s", note)
		} else {
			solarLog(logLevel, "info", "  %s", note)
		}
	}
	solarLog(logLevel, "info", "reconciliação concluída (variante=%s)", variant)
	return nil
}
