# Matiz

<p align="center">
  <img src="docs/assets/banner.svg" alt="Matiz — Paleta tropical baiana e circadiana" width="100%" />
</p>

[![Release](https://img.shields.io/github/v/release/kirimure/matiz?style=flat-square&color=d3a859)](https://github.com/kirimure/matiz/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/kirimure/matiz/ci.yml?style=flat-square&branch=main)](https://github.com/kirimure/matiz/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/kirimure/matiz?style=flat-square&color=56b6b2)](go.mod)
[![Licença MIT](https://img.shields.io/github/license/kirimure/matiz?style=flat-square&color=6496c2)](LICENSE)

Uma **família de esquemas de cores costeira e circadiana**, inspirada no equilíbrio do Solarized e nascida do mesmo horizonte de luz, areia e mar que dá vida à [`kirimure.io`](https://kirimure.io) — em Salvador, na Baía de Todos-os-Santos.

Vitrine interativa: **[matiz.kirimure.io](https://matiz.kirimure.io)**

Tudo vive em um **binário único em Go (`100% stdlib`, zero dependências externas)** com a fonte única da paleta (`palette/matiz.toml`) embutida: instalador interativo TUI, ajuste solar 100% offline com aviso de reinício quando necessário, auditoria WCAG 2.1 / OKLCH / OLED (**64/64 verificações**) e geração determinística de **246 arquivos** para terminais, shells, editores, IDEs, CLI, apps, desktop Linux, navegadores e web.

---

## As 4 Variantes Circadianas

| Variante | Janela solar | Base (`bg` / `bg_alt`) | Tinta Principal (`fg`) | Contraste | Personalidade |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Alvorada** | nascer −30m → +90m | `#f7efe4` / `#efe4d4` | `#233340` | 11.4:1 | Névoa matinal *Areia Suave* quente — suave para olhos que acabaram de acordar |
| **Dia** | nascer +90m → pôr −90m | `#f5f4f0` / `#edf3f5` | `#1a2a3a` | 13.3:1 | Luz costeira nítida *Crista da Onda* (modo claro de `kirimure.io`) |
| **Entardecer** | pôr −90m → +45m | `#202830` / `#28323c` | `#e0d6c6` | 10.4:1 | Crepúsculo suave com tinta creme-areia para aliviar o cansaço no fim da tarde |
| **Noite** | pôr +45m → nascer −30m | `#121e2a` / `#1a2a3a` | `#d2dde5` | 12.2:1 | Oceano *Noite Profunda* (modo escuro de `kirimure.io`), sem halation em OLED |

---

## Destaques Tropicais de Salvador (Harmonia OLED e OKLCH)

| Papel | Token | Claro (`alvorada` / `dia`) | Escuro (`entardecer` / `noite`) | Inspiração |
| :--- | :--- | :---: | :---: | :--- |
| Azul | `oceano` | `#2c4f6e` | `#72a2cc` / `#6496c2` | Baía de Todos-os-Santos |
| Ciano | `lagoa` | `#11696d` | `#56b6b2` | Mar de Itapuã / Piscinas Naturais |
| Verde | `coqueiro` | `#2e6945` | `#74b886` | Coqueiros da Orla e Mata Atlântica |
| Amarelo | `farol` | `#825b18` *(texto AA)* | `#d3a859` *(kirimure.io)* | Pôr do Sol no Farol da Barra |
| Laranja | `dende` | `#a34c24` | `#dc8a5b` | Azeite de Dendê / Caju |
| Vermelho | `pitanga` | `#a33e47` | `#df7c7e` | Pitanga / Recifes de Coral |
| Magenta | `hibisco` | `#913e68` | `#cf82ab` | Hibisco e Buganvília do Carmo |
| Violeta | `jacaranda` | `#5d4d91` | `#a395d6` | Flor de Jacarandá / Açaí |

---

## Início Rápido (Binário Único em Go)

Baixe o pacote para seu sistema na página de **Releases** (`.deb`, `.rpm`, `.AppImage`, `.flatpak`, `.dmg`/`.pkg` universal, `.zip`, `matiz.rb`, `matiz.json`, Winget e Chocolatey `.nupkg`), instale via Go ou compile direto:

```bash
# Instalar direto com Go (binário único, zero dependências externas)
go install github.com/kirimure/matiz/cmd/matiz@latest

# Ou executar via Nix (já inclui completions e man page)
nix run github:kirimure/matiz -- preview

# Ou compilar localmente a partir do repositório
go build -o matiz ./cmd/matiz

# Visualizar as 4 variantes circadianas em truecolor no terminal
./matiz preview

# Abrir o instalador interativo TUI (detecta até 48 apps, ratificação opt-in via histórico e catálogo em colunas)
./matiz install

# Simular a instalação sem alterar nenhum arquivo
./matiz install --dry-run

# Ver nascer/pôr do sol de hoje, variante ativa e convergência
./matiz status

# Reconciliar com config.json e horário solar (com log detalhado opcional)
./matiz sync --dry-run --log-level debug

# Aplicar uma variante imediatamente
./matiz apply noite

# Diagnosticar config, convergência, ferramentas, timer e autocomplete
./matiz doctor

# Desinstalar temas, blocos demarcados e timer (preservando backups .bak)
./matiz uninstall
```

### Autocomplete no Shell (`matiz completion`)

Suporte para **`bash`**, **`zsh`**, **`fish`** e **`powershell`** (`pwsh`), cobrindo subcomandos, flags, variantes circadianas e formatos de exportação:

```bash
# Bash (sessão atual) / permanente por usuário
source <(matiz completion bash)
mkdir -p ~/.local/share/bash-completion/completions && matiz completion bash > ~/.local/share/bash-completion/completions/matiz

# Zsh (sessão atual) / permanente no sistema (Debian/Linux/macOS)
autoload -Uz compinit && compinit && source <(matiz completion zsh)
sudo mkdir -p /usr/local/share/zsh/site-functions && matiz completion zsh | sudo tee /usr/local/share/zsh/site-functions/_matiz > /dev/null

# Fish (sessão atual) / permanente por usuário
matiz completion fish | source
mkdir -p ~/.config/fish/completions && matiz completion fish > ~/.config/fish/completions/matiz.fish
```

```powershell
# PowerShell (sessão atual)
matiz completion powershell | Out-String | Invoke-Expression
```

> **Dica:** quem instala via `.deb`, `.rpm` ou Nix já recebe os scripts de autocomplete e a página de manual (`man matiz`) configurados automaticamente. Para instalação manual ou outros shells (incluindo `~/.zsh/completions`, Oh My Zsh e `$PROFILE` do PowerShell), veja [docs/INSTALACAO.md](docs/INSTALACAO.md#autocomplete-no-shell-matiz-completion).

### Desenvolvimento, Auditoria e Testes

```bash
go vet ./...
go test -v ./...
./matiz audit
./matiz build
```

---

## Ecossistema Suportado (246 arquivos gerados)

- **Terminais** (`themes/terminals/`): Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME Terminal, Konsole, Windows Terminal, iTerm2, Terminal.app, Termux, Terminator
- **Shells** (`themes/shells/`): Fish, Zsh (`zsh-syntax-highlighting`), Oh My Posh
- **Editores e IDEs** (`themes/editors/`): Neovim, Vim clássico, VS Code, Helix, Zed, JetBrains IDEs, Sublime Text, Emacs, Notepad++, Xcode, Kate, Geany
- **CLI / TUI** (`themes/cli/`): tmux, fzf, bat (`.tmTheme`), git-delta, lazygit, Starship, btop, glow, Zellij, Yazi, Antigravity CLI (`agy`)
- **Apps e Comunicação** (`themes/apps/`): Obsidian, Typora, Insomnia, DBeaver, Discord, Slack, Telegram Desktop
- **Desktop Linux e Navegadores** (`themes/desktop/`, `themes/browsers/`): KDE Plasma 6, Rofi, Fuzzel, Wofi, Waybar, Polybar, i3, Sway, Hyprland, Dunst, Mako, GTK 3/4, Firefox, Chrome
- **Web e Padrões** (`themes/web/`, `themes/base16/`, `themes/base24/`): variáveis CSS (`[data-theme]`), Tailwind CSS v4 (`@theme`), W3C DTCG `tokens.json`, Base16, Base24, `docs/index.html`, `docs/ciencia.html` e `docs/favicon.svg`

> Veja também `matiz export <ferramenta> --variant <variante>` e o guia [docs/COMUNIDADE.md](docs/COMUNIDADE.md) para integrar com `tinted-theming`, `stylix` e `flavours`.

---

## Documentação

- [Conceitos, Filosofia e Ciência das Cores](docs/CONCEITOS.md) — curva circadiana, ergonomia OLED, OKLCH e identidade baiana
- [Acessibilidade e Auditoria](docs/ACESSIBILIDADE.md) — critérios WCAG 2.1, limites OLED e tabela de contrastes
- [Guia Completo de Instalação](docs/INSTALACAO.md) — instalador TUI, ajuste solar e instalação manual
- [Como Adicionar uma Nova Ferramenta](docs/ADICIONAR-FERRAMENTA.md) — guia rápido para novos geradores
- [Contribuindo](CONTRIBUTING.md) · [Código de Conduta](CODE_OF_CONDUCT.md) · [Segurança](SECURITY.md) · [Comunidade e Base16/24](docs/COMUNIDADE.md) · [Roadmap](docs/ROADMAP.md) · [Releases](https://github.com/kirimure/matiz/releases)

## Licença

Licenciado sob a [Licença MIT](LICENSE) © 2026 **kirimure.io**.
