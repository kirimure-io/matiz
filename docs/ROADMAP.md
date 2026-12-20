# Roadmap do Matiz

Este roadmap organiza a expansão do **Matiz** em ondas, inspirado no alcance do [Dracula Theme](https://draculatheme.com/) — priorizando aplicativos populares, baixo esforço de manutenção e **zero dependências externas**.

---

## Núcleo inicial (19 ferramentas + padrões)
- **Terminais**: Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME Terminal, Konsole
- **Editores**: Neovim, VS Code, Helix, Zed
- **CLI / TUI**: tmux, fzf, bat, git-delta, lazygit, Starship, btop, glow
- **Web e Padrões**: CSS (`[data-theme]`), Tailwind v4, W3C DTCG JSON, Base16, Base24

---

## Onda 1 — Terminais & Shells Multiplataforma ✅
*Formatos texto/JSON/XML simples, impacto imediato em Linux, macOS, Windows e Android.*
- [x] Windows Terminal (`settings.json` / esquema JSON)
- [x] iTerm2 (`.itermcolors` XML plist)
- [x] Terminal.app — macOS (`.terminal` XML plist)
- [x] Termux (`colors.properties`)
- [x] Terminator (trecho de `config`)
- [x] Zellij (`.kdl`)
- [x] Yazi (`theme.toml`)
- [x] Fish (`.theme`)
- [x] Zsh (`zsh-syntax-highlighting`)
- [x] Oh My Posh (JSON)
- [x] Vim clássico (`colors/matiz-*.vim`)

---

## Onda 2 — Grandes Editores & IDEs ✅
- [x] JetBrains IDEs — IntelliJ, PyCharm, WebStorm, GoLand (`.icls`)
- [x] Sublime Text (`.sublime-color-scheme`)
- [x] Emacs (`matiz-*-theme.el`)
- [x] Notepad++ (`.xml`)
- [x] Xcode (`.xccolortheme`)
- [x] Kate / KDE (`.theme` JSON)
- [x] Geany (`.conf`)

---

## Onda 3 — Produtividade, Notas, DevOps & Desktop Linux ✅
- [x] Obsidian (`theme.css` / CSS snippet)
- [x] Typora (`.css`)
- [x] Insomnia / DBeaver (JSON)
- [x] Rofi / Fuzzel / Wofi (`.rasi` / `.ini` / `.css`)
- [x] Waybar / Polybar (`.css` / `.ini`)
- [x] i3 / Sway / Hyprland (bloco de cores)
- [x] Dunst / Mako (notificações)
- [x] GTK 3/4 (CSS override)
- [x] Firefox / Chrome (`userChrome.css` / tema JSON)

---

## Onda 4 — Escala Comunitária ✅
- [x] Guia de integração com `tinted-theming` / `stylix` (NixOS) / `flavours` usando os arquivos Base16 e Base24 já gerados (`docs/COMUNIDADE.md`)
- [x] Discord (Vesktop / BetterDiscord CSS)
- [x] Slack (paleta de 8 cores)
- [x] Telegram Desktop (`.tdesktop-theme`)
- [x] Subcomando genérico `matiz export <ferramenta> --variant <variante>` para facilitar contribuições externas

---

## Próximos Marcos

### `v0.7.0` — Distribuição, Diagnóstico e Governança ✅
- [x] `man` page (`matiz.1.gz`) e completions (Bash/Zsh/Fish) embutidos nos pacotes `.deb` e `.rpm`
- [x] Subcomando `matiz doctor` para diagnóstico em 1 comando
- [x] Saída estruturada `--json` em `matiz status`, `matiz doctor` e `matiz audit`
- [x] Governança OSS completa (`CODE_OF_CONDUCT.md`, `SECURITY.md`, templates de bug/PR, Dependabot)
- [x] Banner SVG (`docs/assets/banner.svg`) e roteiro VHS (`docs/assets/demo.tape`)
- [x] `flake.nix` com completions e man page automáticos

### `v0.8.0` — Nova CLI e Polimento de UX
- [x] Reorganização da CLI: `uninstall`, `apply <variante>`, `status`, `sync`, `preview` e `export <ferramenta>`
- [x] `matiz doctor --json`, saída colorida com a paleta Matiz (`NO_COLOR`) e checagem de autocomplete
- [x] Sugestão *"Você quis dizer...?"* para subcomandos digitados errado
- [ ] Completions e man page no `.pkg`/`.dmg` de macOS e na fórmula Homebrew `matiz.rb`
- [ ] Homebrew Tap (`kirimure/homebrew-tap`), Scoop Bucket (`kirimure/scoop-bucket`), AUR (`matiz-bin`) e Winget
- [ ] GIF `docs/assets/demo.gif`, screenshots reais e `README.md` em inglês (`README.pt-BR.md`)

### `v1.0.0` — Estabilidade
- [ ] Contrato estável de CLI, `config.json` e `state.json`
- [ ] TUI interativa navegável com preview ANSI truecolor (mantendo `100% stdlib` e fallback não-TTY)
- [ ] Cobertura de testes ≥70% em todos os pacotes
