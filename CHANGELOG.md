# Histórico de Alterações (Changelog)

Todas as mudanças relevantes do **Matiz** são documentadas neste arquivo.
O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/)
e este projeto segue [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Não lançado]

### Adicionado
- **Detecção ampliada para 48 ferramentas** (`internal/tools/registry.go`) com suporte a binários alternativos (`batcat`, `wezterm-gui`, `codium`, `git-delta`, `sublime_text`, `vesktop`, `Telegram`, etc.) e correção de falsos positivos em pastas compartilhadas (`$HOME`, `~/.config`).
- **Ratificação opt-in via histórico de comandos** (`internal/tools/history.go`): pergunta com padrão `não` se pode ler localmente os históricos de **Bash**, **Zsh**, **Fish** e **PowerShell** para confirmar ferramentas já detectadas (`✓`) e sugerir extras usados recentemente.
- **Fluxo de seleção aprimorado na TUI** (`matiz install`): exibe primeiro apenas as ferramentas detectadas, pergunta se deseja incluir outras e apresenta o catálogo completo por categoria em **2 colunas alinhadas**.

### Corrigido
- Alinhamento dinâmico de nomes, códigos hex e blocos de cor na prévia das 4 variantes (`matiz preview` e `matiz install`).
- Assets de empacotamento movidos de `dist/pkg-assets` para `.pkg-assets` para evitar erro `dist is not empty` no GoReleaser.

## [0.8.0] — 2026-12-19

### Alterado *(breaking changes — próxima minor `0.8.0`)*
- **`matiz install --uninstall`** substituído pelo subcomando dedicado **`matiz uninstall [--dry-run]`**.
- **`matiz solar --apply <variante>`** substituído por **`matiz apply <variante>`**.
- **`matiz solar`** dividido em **`matiz status [--json]`** e **`matiz sync [--dry-run] [--no-notify] [--log-level]`**.
- **`matiz export <ferramenta>`** agora aceita o formato como argumento posicional (mantendo `--format` opcional).
- Ajuda (`--help`) agrupada por categoria (*Principais*, *Diagnóstico*, *Shell e Manual*, *Desenvolvimento*, *Outros*).

### Adicionado
- Subcomando **`matiz preview`** com prévia truecolor das 4 variantes no terminal (respeita `NO_COLOR`).
- `matiz doctor --json`, saída colorida com a paleta do Matiz (*coqueiro*, *farol*, *pitanga*) e checagem de autocomplete para `$SHELL`.
- `matiz doctor` avisa caso `matiz-solar.service` ainda utilize `ExecStart` antigo (`solar`) em vez de `sync`.
- Sugestão *"Você quis dizer...?"* (distância de edição) para subcomandos desconhecidos.
- Dica contextual em `matiz apply` quando nenhuma ferramenta está configurada em `config.json`.

## [0.7.0] — 2026-12-19

### Adicionado
- Reconciliação declarativa (estilo Kubernetes) usando `config_hash` em `state.json`.
- Suporte a `log_level` (`error`, `warn`, `info`, `debug`) em `~/.config/matiz/config.json` e flag `--log-level`.
- Status de convergência e `log_level` ativo no status solar.
- `PassEnvironment=DISPLAY WAYLAND_DISPLAY XDG_CURRENT_DESKTOP DBUS_SESSION_BUS_ADDRESS` no `matiz-solar.service`.
- Avisos uniformes de falha em `tools.Reload` para `tmux`, `plasma6` e hook `on_switch`.
- Subcomando `matiz man` e script `packaging/scripts/build_assets.sh` embutindo completions e `matiz.1.gz` nos pacotes `.deb` e `.rpm`.
- Subcomando `matiz doctor` e saída `--json` em `audit` e `status`.
- `flake.nix` com completions e man page automáticos.
- Banner SVG (`docs/assets/banner.svg`) e roteiro VHS (`docs/assets/demo.tape`).
- Prévia ANSI truecolor das 4 variantes na TUI (`matiz install`) com suporte a `NO_COLOR`.
- Governança OSS completa: `CODE_OF_CONDUCT.md`, `SECURITY.md`, `.github/ISSUE_TEMPLATE/bug_report.yml`, `config.yml`, `.github/pull_request_template.md` e `.github/dependabot.yml`.
- Testes unitários ampliados em `cmd/matiz`, `internal/tools`, `internal/scheduler`, `internal/tui`, `internal/config`, `internal/notify` e `internal/manpage`.

### Documentação
- Instruções detalhadas e revisadas de autocomplete (Bash, Zsh, Fish e PowerShell) em `README.md` e `docs/INSTALACAO.md`.
- Documentação de `log_level`, reconciliação declarativa e fluxo de adição de novas ferramentas (`docs/ADICIONAR-FERRAMENTA.md`).
- Alinhamento de `README.md` (badges, `go install`, `246` arquivos, Plasma 6 e `agy`), `printHelp()` (`64` verificações) e `docs/ROADMAP.md`.

## [0.6.0] — 2026-12-19

### Alterado
- Geradores reorganizados por categoria de ferramentas (em substituição a `wave1..wave4`).
- Testes `*_extra_test.go` mesclados nos arquivos de teste principais.

### Adicionado
- Suíte de testes E2E multi-distro com Podman (`test/distros/`).
- Race detector (`-race`), validação de scripts e smoke E2E multi-distro no CI.

## [0.5.1] — 2026-12-19

### Adicionado
- Gerador `matiz completion` para `bash`, `zsh`, `fish` e `powershell`.

### Corrigido
- `matiz version` passa a exibir apenas a versão SemVer.
- Instalador substitui symlinks quebrados ao copiar temas.

## [0.5.0] — 2026-12-19

### Adicionado
- Suporte a **KDE Plasma 6** (`.colors` e troca automática via `plasma-apply-colorscheme`).
- Template de issue para solicitação de novas apps (`.github/ISSUE_TEMPLATE/solicitar-app.yml`).
- CTAs de instalação e download na vitrine HTML.

## [0.4.2] — 2026-12-19

### Adicionado
- Suporte a **Antigravity CLI (`agy`)** com temas JSON nativos.
- Ícone do Farol da Barra e lista filtrável de apps na vitrine.

### Corrigido
- Calibração de contraste em `elev`/`vis`, $\Delta H$ e oceano noturno (`64/64` verificações aprovadas).

## [0.4.1] — 2026-12-19

### Adicionado
- Gerenciamento automático de bloco demarcado no `init.lua` do Neovim.

### Corrigido
- Contraste ANSI aprimorado nos temas claros e sintaxe enriquecida no Neovim.

## [0.4.0] — 2026-12-19

### Adicionado
- Ondas 1–4 integradas: terminais, shells, editores/IDEs, produtividade, desktop Linux, navegadores, Discord, Slack e Telegram.
- Subcomando `matiz export --format <ferramenta> --variant <variante>`.
- Guia da comunidade (`docs/COMUNIDADE.md`) para `tinted-theming`, `stylix` e `flavours`.

## [0.1.0] — 2026-12-19

### Adicionado
- **Binário único em Go (`100% stdlib`, zero dependências externas)** com `palette/matiz.toml` embutido via `//go:embed`.
- **`matiz install`**: instalador interativo TUI em 6 etapas com consentimento antes da detecção automática, seleção múltipla das 17 ferramentas, escolha entre cópia ou symlink das 4 variantes, edição segura opcional (backup `.bak` + blocos `# >>> matiz >>>`), escolha de localidade, `--dry-run` e `--uninstall`.
- **`matiz solar`**: ajuste circadiano 100% offline com equações astronômicas NOAA, agendamento nativo sem processo residente (`systemd --user`, `launchd`, `schtasks`), notificação gentil de hidratação com botões **OK** / **Pular**, arquivo `~/.config/matiz/current`, recarga *best-effort* de apps e hook opcional `on_switch`.
- **`matiz audit` e `matiz build`**: auditoria automática de WCAG 2.1 / OKLCH / OLED (`52/52`) e geração determinística dos **76 arquivos** em `themes/`, `docs/index.html` e `docs/ciencia.html`.
- Fonte única de verdade em [`palette/matiz.toml`](palette/matiz.toml) com **21 cores-mãe** trazidas da identidade visual da [`kirimure.io`](https://kirimure.io) e 4 variantes circadianas (**Alvorada**, **Dia**, **Entardecer**, **Noite**).
- Vitrine interativa em [`docs/index.html`](docs/index.html) e página de fundamentos técnicos em [`docs/ciencia.html`](docs/ciencia.html) (incluindo seção sobre telas não-OLED) em [`matiz.kirimure.io`](https://matiz.kirimure.io).
- Pipeline de CI em Go (`.github/workflows/ci.yml`) com `go vet`, `go test`, `audit`, `build` e compilação cruzada para Linux, macOS e Windows.
