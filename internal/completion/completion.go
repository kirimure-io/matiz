// Package completion gera scripts de autocompletar para bash, zsh, fish e powershell
// cobrindo todos os subcomandos, flags, variantes e formatos do Matiz.
package completion

import (
	"fmt"
	"strings"
)

// Shells lista os shells suportados pelo gerador.
var Shells = []string{"bash", "zsh", "fish", "powershell"}

// Variants lista as 4 variantes circadianas.
var Variants = []string{"alvorada", "dia", "entardecer", "noite"}

// LogLevels lista os níveis de log aceitos por `matiz solar --log-level`.
var LogLevels = []string{"error", "warn", "info", "debug"}

// ExportFormats lista os principais formatos aceitos por `matiz export --format`.
var ExportFormats = []string{
	"agy", "alacritty", "bat", "btop", "chrome", "dbeaver", "delta", "discord",
	"dunst", "emacs", "firefox", "fish", "foot", "fuzzel", "fzf", "geany",
	"ghostty", "glow", "gnome-terminal", "gtk", "helix", "hyprland", "i3",
	"insomnia", "iterm2", "jetbrains", "kate", "kitty", "konsole", "lazygit",
	"mako", "neovim", "notepadpp", "obsidian", "oh-my-posh", "plasma6",
	"polybar", "rofi", "slack", "starship", "sublime-text", "sway",
	"telegram", "terminal-app", "terminator", "termux", "tmux", "typora",
	"vim", "vscode", "waybar", "wezterm", "windows-terminal", "wofi", "xcode",
	"yazi", "zed", "zellij", "zsh",
}

// Generate retorna o script de autocompletar para o shell informado.
func Generate(shell string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "bash":
		return bashScript(), nil
	case "zsh":
		return zshScript(), nil
	case "fish":
		return fishScript(), nil
	case "powershell", "pwsh":
		return powershellScript(), nil
	default:
		return "", fmt.Errorf("shell não suportado: %q (use bash, zsh, fish ou powershell)", shell)
	}
}

func bashScript() string {
	variants := strings.Join(Variants, " ")
	formats := strings.Join(ExportFormats, " ")
	shells := strings.Join(Shells, " ")
	logLevels := strings.Join(LogLevels, " ")
	return fmt.Sprintf(`# Autocomplete bash para matiz
# Uso: source <(matiz completion bash)

_matiz_completions() {
  local cur prev cmd
  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"
  cmd="${COMP_WORDS[1]:-}"

  if [[ ${COMP_CWORD} -eq 1 ]]; then
    COMPREPLY=( $(compgen -W "install solar audit doctor preview build export completion man version help" -- "${cur}") )
    return 0
  fi

  case "${prev}" in
    --apply|--variant)
      COMPREPLY=( $(compgen -W "%s" -- "${cur}") )
      return 0
      ;;
    --format)
      COMPREPLY=( $(compgen -W "%s" -- "${cur}") )
      return 0
      ;;
    --log-level)
      COMPREPLY=( $(compgen -W "%s" -- "${cur}") )
      return 0
      ;;
    completion)
      COMPREPLY=( $(compgen -W "%s" -- "${cur}") )
      return 0
      ;;
  esac

  case "${cmd}" in
    install)
      COMPREPLY=( $(compgen -W "--dry-run --uninstall --themes-dir" -- "${cur}") )
      ;;
    solar)
      COMPREPLY=( $(compgen -W "--status --json --apply --no-notify --log-level --dry-run" -- "${cur}") )
      ;;
    audit|doctor)
      COMPREPLY=( $(compgen -W "--json" -- "${cur}") )
      ;;
    build)
      COMPREPLY=( $(compgen -W "--out" -- "${cur}") )
      ;;
    export)
      COMPREPLY=( $(compgen -W "--format --variant" -- "${cur}") )
      ;;
    completion)
      COMPREPLY=( $(compgen -W "%s" -- "${cur}") )
      ;;
  esac
}

complete -F _matiz_completions matiz
`, variants, formats, logLevels, shells, shells)
}

func zshScript() string {
	variants := strings.Join(Variants, " ")
	formats := strings.Join(ExportFormats, " ")
	shells := strings.Join(Shells, " ")
	logLevels := strings.Join(LogLevels, " ")
	return fmt.Sprintf(`#compdef matiz
# Autocomplete zsh para matiz
# Uso: source <(matiz completion zsh)

_matiz() {
  local -a commands
  commands=(
    'install:Instalador interativo TUI'
    'solar:Ajusta as cores conforme o nascer e pôr do sol'
    'audit:Executa as verificações WCAG 2.1, OKLCH e OLED'
    'doctor:Diagnostica config, convergência, ferramentas e timer solar'
    'preview:Exibe prévia truecolor das 4 variantes circadianas'
    'build:Gera todos os arquivos em themes/ e docs/'
    'export:Exporta um formato e variante para stdout'
    'completion:Gera script de autocomplete para o shell'
    'man:Gera a página de manual matiz(1)'
    'version:Exibe a versão do binário'
    'help:Exibe a ajuda'
  )

  _arguments -C \
    '1:comando:->cmds' \
    '*::arg:->args'

  case "$state" in
    cmds)
      _describe 'comando' commands
      ;;
    args)
      case "$line[1]" in
        install)
          _arguments \
            '--dry-run[Simula tudo sem alterar arquivos]' \
            '--uninstall[Remove temas, blocos demarcados e timer]' \
            '--themes-dir[Pasta themes/ local para modo symlink]:diretório:_files -/'
          ;;
        solar)
          _arguments \
            '--status[Exibe horários solares e variante atual]' \
            '--json[Emite status em JSON]' \
            '--apply[Força aplicação de uma variante]:variante:(%s)' \
            '--no-notify[Não exibe notificação ao trocar]' \
            '--log-level[Nível de log do serviço]:nível:(%s)' \
            '--dry-run[Simula a troca sem alterar arquivos]'
          ;;
        audit|doctor)
          _arguments \
            '--json[Emite resultado em JSON]'
          ;;
        build)
          _arguments \
            '--out[Diretório raiz de saída]:diretório:_files -/'
          ;;
        export)
          _arguments \
            '--format[Formato ou ferramenta]:formato:(%s)' \
            '--variant[Variante circadiana]:variante:(%s)'
          ;;
        completion)
          _arguments '1:shell:(%s)'
          ;;
      esac
      ;;
  esac
}

if [ "$funcstack[1]" = "_matiz" ]; then
  _matiz "$@"
else
  compdef _matiz matiz
fi
`, variants, logLevels, formats, variants, shells)
}

func fishScript() string {
	var lines []string
	lines = append(lines,
		"# Autocomplete fish para matiz",
		"# Uso: matiz completion fish | source",
		"",
		"complete -c matiz -f",
		"complete -c matiz -n '__fish_use_subcommand' -a install -d 'Instalador interativo TUI'",
		"complete -c matiz -n '__fish_use_subcommand' -a solar -d 'Ajusta as cores conforme o horário solar'",
		"complete -c matiz -n '__fish_use_subcommand' -a audit -d 'Executa verificações WCAG 2.1, OKLCH e OLED'",
		"complete -c matiz -n '__fish_use_subcommand' -a doctor -d 'Diagnostica config, convergência e timer'",
		"complete -c matiz -n '__fish_use_subcommand' -a preview -d 'Mostra prévia truecolor das 4 variantes'",
		"complete -c matiz -n '__fish_use_subcommand' -a build -d 'Gera todos os arquivos em themes/ e docs/'",
		"complete -c matiz -n '__fish_use_subcommand' -a export -d 'Exporta um formato e variante para stdout'",
		"complete -c matiz -n '__fish_use_subcommand' -a completion -d 'Gera script de autocomplete para o shell'",
		"complete -c matiz -n '__fish_use_subcommand' -a man -d 'Gera a página de manual matiz(1)'",
		"complete -c matiz -n '__fish_use_subcommand' -a version -d 'Exibe a versão do binário'",
		"complete -c matiz -n '__fish_use_subcommand' -a help -d 'Exibe a ajuda'",
		"",
		"# install",
		"complete -c matiz -n '__fish_seen_subcommand_from install' -l dry-run -d 'Simula sem alterar arquivos'",
		"complete -c matiz -n '__fish_seen_subcommand_from install' -l uninstall -d 'Remove temas, blocos e timer'",
		"complete -c matiz -n '__fish_seen_subcommand_from install' -l themes-dir -r -d 'Pasta themes/ local'",
		"",
		"# solar",
		"complete -c matiz -n '__fish_seen_subcommand_from solar' -l status -d 'Exibe horários solares e variante atual'",
		"complete -c matiz -n '__fish_seen_subcommand_from solar' -l json -d 'Emite status em JSON'",
		fmt.Sprintf("complete -c matiz -n '__fish_seen_subcommand_from solar' -l apply -xa '%s' -d 'Força uma variante'", strings.Join(Variants, " ")),
		"complete -c matiz -n '__fish_seen_subcommand_from solar' -l no-notify -d 'Não exibe notificação'",
		fmt.Sprintf("complete -c matiz -n '__fish_seen_subcommand_from solar' -l log-level -xa '%s' -d 'Nível de log'", strings.Join(LogLevels, " ")),
		"complete -c matiz -n '__fish_seen_subcommand_from solar' -l dry-run -d 'Simula sem alterar arquivos'",
		"",
		"# audit / doctor",
		"complete -c matiz -n '__fish_seen_subcommand_from audit' -l json -d 'Emite resultado em JSON'",
		"complete -c matiz -n '__fish_seen_subcommand_from doctor' -l json -d 'Emite diagnóstico em JSON'",
		"",
		"# build",
		"complete -c matiz -n '__fish_seen_subcommand_from build' -l out -r -d 'Diretório raiz de saída'",
		"",
		"# export",
		fmt.Sprintf("complete -c matiz -n '__fish_seen_subcommand_from export' -l format -xa '%s' -d 'Formato/ferramenta'", strings.Join(ExportFormats, " ")),
		fmt.Sprintf("complete -c matiz -n '__fish_seen_subcommand_from export' -l variant -xa '%s' -d 'Variante circadiana'", strings.Join(Variants, " ")),
		"",
		"# completion",
		fmt.Sprintf("complete -c matiz -n '__fish_seen_subcommand_from completion' -xa '%s' -d 'Shell alvo'", strings.Join(Shells, " ")),
	)
	return strings.Join(lines, "\n") + "\n"
}

func powershellScript() string {
	quoteList := func(items []string) string {
		q := make([]string, len(items))
		for i, s := range items {
			q[i] = "'" + s + "'"
		}
		return strings.Join(q, ", ")
	}
	return fmt.Sprintf(`# Autocomplete PowerShell para matiz
# Uso: matiz completion powershell | Out-String | Invoke-Expression

Register-ArgumentCompleter -Native -CommandName matiz -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)

    $tokens = $commandAst.CommandElements | ForEach-Object { $_.Extent.Text }
    $subcommands = @('install', 'solar', 'audit', 'doctor', 'preview', 'build', 'export', 'completion', 'man', 'version', 'help')
    $variants = @(%s)
    $formats = @(%s)
    $shells = @(%s)
    $logLevels = @(%s)

    if ($tokens.Count -le 2 -and ($tokens.Count -eq 1 -or $wordToComplete -eq $tokens[1])) {
        $subcommands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }

    $prev = if ($tokens.Count -ge 2) { $tokens[-1] } else { '' }
    if ($prev -eq '--apply' -or $prev -eq '--variant') {
        $variants | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }
    if ($prev -eq '--format') {
        $formats | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }
    if ($prev -eq '--log-level') {
        $logLevels | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }

    $cmd = $tokens[1]
    $opts = switch ($cmd) {
        'install'    { @('--dry-run', '--uninstall', '--themes-dir') }
        'solar'      { @('--status', '--json', '--apply', '--no-notify', '--log-level', '--dry-run') }
        'audit'      { @('--json') }
        'doctor'     { @('--json') }
        'build'      { @('--out') }
        'export'     { @('--format', '--variant') }
        'completion' { $shells }
        default      { @() }
    }

    $opts | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`, quoteList(Variants), quoteList(ExportFormats), quoteList(Shells), quoteList(LogLevels))
}
