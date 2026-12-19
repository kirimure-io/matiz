# Plano de Ação — Matiz 100% Go (Binário Único)

## 1. Visão Geral da Arquitetura

Um único binário estático **`matiz`** (100% Go, **zero dependências externas**, biblioteca padrão pura) reunirá tanto a autoria/manutenção quanto a experiência do usuário final — com **`palette/matiz.toml` embutido via `//go:embed`** para funcionar em qualquer lugar mesmo sem clonar o repositório.

| Subcomando | Público | O que faz |
| :--- | :--- | :--- |
| `matiz install` | Usuário | TUI interativa (consentimento → detecção → seleção de ferramentas → cópia ou symlink das 4 variantes → edição opcional com `.bak` e `# >>> matiz >>>` → escolha de localidade → instalação do timer do SO). Suporta `--dry-run` e `--uninstall`. |
| `matiz solar` | Timer / Usuário | Calcula o nascer/pôr do sol localmente (NOAA, 100% offline), exibe notificação gentil de hidratação (`OK` / `Pular`), atualiza configs + `~/.config/matiz/current`, recarrega apps e dispara `on_switch`. Suporta `--status`, `--apply <variante>`, `--no-notify`, `--dry-run`. |
| `matiz audit` | Mantenedor / CI | Executa as **52 verificações** de WCAG 2.1, harmonia OKLCH (`ΔL ≤ 0.11`, `C ≤ 0.14`) e ergonomia OLED. |
| `matiz build` | Mantenedor / CI | Gera todos os **76 arquivos** em `themes/` e `docs/` (`index.html` e `ciencia.html`). |
| `matiz version` | Todos | Exibe versão e informações de build. |

> **Por que manter `palette/matiz.toml` sem dependências externas?**  
> O arquivo usa um subconjunto limpo e previsível de TOML (seções `[a.b]` e pares `chave = "valor"`). Um parser enxuto (~70 linhas em Go puro + testes) preserva o `matiz.toml` intacto e mantém **zero dependências no `go.mod`**.

---

## 2. Estrutura de Diretórios

```text
go.mod                               # module github.com/kirimure/matiz | go 1.24 | 0 deps externas
palette/
  matiz.toml                         # Fonte única de verdade (inalterada!)
  embed.go                           # //go:embed matiz.toml (disponibiliza a paleta no binário)
cmd/matiz/
  main.go                            # CLI principal e roteamento de subcomandos
internal/
  color/
    color.go                         # Hex/RGB, mix, luminância/contraste WCAG 2.1, OKLCH
    color_test.go                    # Testes unitários de precisão matemática
  palette/
    toml.go                          # Parser TOML minimalista (stdlib pura)
    loader.go                        # Structs Palette/Variant, Base16/Base24, cores-mãe kirimure.io
    audit.go                         # As 52 verificações WCAG 2.1 + OKLCH + OLED
    palette_test.go                  # Paridade das 21 cores-mãe + 52/52 checks
  generators/
    terminals.go                     # Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME Terminal, Konsole
    editors.go                       # Neovim, VS Code, Helix, Zed
    cli.go                           # tmux, fzf, bat (.tmTheme), delta, lazygit, Starship
    web.go                           # CSS, Tailwind v4, tokens.json (DTCG), Base16/24, index.html, ciencia.html
    build.go                         # Orquestrador BuildAll(palette, outRoot)
    generators_test.go               # Valida os 76 arquivos (JSON, XML .tmTheme, HTML, âncoras)
  solar/
    solar.go                         # Cálculo astronômico NOAA 100% offline + 4 janelas circadianas
    solar_test.go                    # Testes para Salvador, SP, Lisboa e latitudes extremas
  config/
    config.go                        # ~/.config/matiz/{config.json,state.json,current} (escrita atômica)
    cities.go                        # Lista de cidades (capitais BR + globais) + lat/lon manual
  tools/
    registry.go                      # Catálogo das 17 ferramentas suportadas e seus caminhos por SO
    detect.go                        # Detecção no sistema (executada SOMENTE após consentimento!)
    apply.go                         # Cópia/symlink das 4 variantes, backup .bak, blocos # >>> matiz >>>, uninstall
    reload.go                        # Recarga segura de apps + execução do hook on_switch
    apply_test.go                    # Testes em t.TempDir() (cópia, symlink, .bak, idempotência, dry-run, uninstall)
  notify/
    notify.go                        # Notificação de hidratação (OK / Pular + timeout 45s) para Linux/macOS/Windows
  scheduler/
    scheduler.go                     # Linux (systemd --user), macOS (launchd), Windows (schtasks)
    scheduler_test.go                # Validação dos arquivos .service, .timer e .plist gerados
  tui/
    prompt.go                        # Interação por teclado/ANSI (com fallback numerado multiplataforma)
    tui.go                           # Fluxo completo em 6 etapas + resumo de confirmação
```

---

## 3. Contrato de Configuração do Usuário

Arquivo `~/.config/matiz/config.json`:

```json
{
  "location": {
    "name": "Salvador, BA",
    "latitude": -12.9714,
    "longitude": -38.5014
  },
  "install_mode": "copy",
  "themes_dir": "",
  "edit_configs": true,
  "tools": ["ghostty", "neovim", "tmux", "fzf", "bat", "delta"],
  "notify_hydration": true,
  "on_switch": ""
}
```

Arquivos auxiliares em `~/.config/matiz/`:
- `current` — texto simples contendo apenas a variante ativa (`alvorada`, `dia`, `entardecer` ou `noite`), fácil de consumir no shell (`.bashrc`/`.zshrc`).
- `state.json` — registra a última transição aplicada ou pulada (`skipped_period`) para evitar notificações repetidas dentro da mesma janela solar.

---

## 4. Fases de Execução

### Fase 1 — Núcleo de Cores, Paleta e Auditoria (`internal/color`, `internal/palette`)
- Criar `go.mod` (`go 1.24`, zero dependências externas) e `palette/embed.go`.
- Portar matemática de cores (sRGB, WCAG 2.1, OKLCH, `mix`) e parser TOML minimalista.
- Portar todas as **52 verificações** de `audit` garantindo o mesmo resultado `52/52`.
- Escrever testes unitários validando as 21 cores-mãe da `kirimure.io` e todos os invariantes.

### Fase 2 — Geradores dos 76 Arquivos (`internal/generators`)
- Portar os 4 geradores (`terminals`, `editors`, `cli`, `web`) mantendo **paridade total** com os arquivos atuais em `themes/`, `docs/index.html` e `docs/ciencia.html`.
- Escrever testes validando geração em `t.TempDir()`, parse de todos os JSONs e XMLs (`.tmTheme`) e links entre `index.html` e `ciencia.html`.

### Fase 3 — Motor Solar Offline e Configuração (`internal/solar`, `internal/config`)
- Implementar equações solares NOAA (100% offline) com as 4 janelas:
  - **Alvorada**: `nascer - 30min` → `nascer + 90min`
  - **Dia**: `nascer + 90min` → `pôr - 90min`
  - **Entardecer**: `pôr - 90min` → `pôr + 45min`
  - **Noite**: `pôr + 45min` → `nascer - 30min`
  - *(Fallback automático para horários fixos em latitudes polares extremas.)*
- Persistência atômica em `~/.config/matiz/config.json`, `state.json` e `current`.

### Fase 4 — Instalador de Ferramentas, Notificação e Agendador (`internal/tools`, `internal/notify`, `internal/scheduler`)
- **Catálogo unificado** para as 17 ferramentas (compartilhado entre `matiz install` e `matiz solar` — zero duplicação).
- **Edição segura**: backup `.bak` na primeira alteração + blocos demarcados `# >>> matiz >>>` / `# <<< matiz <<<` idempotentes + remoção limpa no `--uninstall`.
- **Notificação de hidratação**:
  - **Linux**: `notify-send` com ações `OK` / `Pular` + timeout de 45s.
  - **macOS**: `osascript` (`display dialog` com botões `Pular` / `OK` + `giving up after 45`).
  - **Windows**: popup nativo via PowerShell com timeout + fallback `--no-notify`.
- **Agendador nativo (sem processo residente ocioso)**:
  - **Linux**: `systemd --user` (`matiz-solar.service` + `matiz-solar.timer` a cada 5 min).
  - **macOS**: `launchd` LaunchAgent (`~/Library/LaunchAgents/io.kirimure.matiz-solar.plist`).
  - **Windows**: `schtasks` (`/SC MINUTE /MO 5`).

### Fase 5 — TUI Interativa e CLI Principal (`internal/tui`, `cmd/matiz`)
- Implementar `cmd/matiz/main.go` com todos os subcomandos e flags (`--dry-run`, `--uninstall`, `--status`, `--apply`, `--no-notify`).
- Implementar a TUI guiada em 6 passos:
  1. Consentimento explícito para detecção automática.
  2. Seleção múltipla das ferramentas (pré-marcando as detectadas).
  3. Escolha entre **cópia** (usando os temas embutidos no binário!) ou **symlink** (apontando para `themes/`).
  4. Confirmação explícita para edição automática de configs (com `.bak` + blocos demarcados) ou apenas cópia + instruções.
  5. Escolha da localidade (lista de cidades ou lat/lon manual).
  6. Confirmação do resumo completo + instalação do timer `matiz solar`.

### Fase 6 — Limpeza do Python, Documentação, CI e Validação Final
- Remover os arquivos Python antigos (`src/matiz/`, `tests/test_palette.py`, `pyproject.toml`, `.venv/`).
- Atualizar `README.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `docs/INSTALACAO.md`, `docs/ADICIONAR-FERRAMENTA.md`, `docs/ACESSIBILIDADE.md` e `.gitignore`.
- Atualizar `.github/workflows/ci.yml` para **100% Go**:
  - `go vet ./...`
  - `go test -v ./...`
  - `go run ./cmd/matiz audit`
  - `go run ./cmd/matiz build` + checagem de arquivos sincronizados
  - Compilação cruzada verificada (`linux/amd64`, `darwin/arm64`, `windows/amd64`).

---

## 5. Critérios de Verificação Final

1. `go vet ./...` — zero avisos.
2. `go test -v ./...` — todos os testes passando (cores, TOML, auditoria, geradores, solar NOAA, apply/backup/uninstall, scheduler).
3. `go build -o matiz ./cmd/matiz && ./matiz audit` — **52/52 verificações aprovadas**.
4. `./matiz build` — **76 arquivos** gerados limpos, preservando a vitrine (`index.html`, `ciencia.html`) e todas as ferramentas.
5. `GOOS=linux go build`, `GOOS=darwin go build`, `GOOS=windows go build` — compilação cruzada sem erros.
6. `./matiz solar --status` e `./matiz install --dry-run` validados no terminal.
