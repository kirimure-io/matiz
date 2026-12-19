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
- [x] Subcomando genérico `matiz export --format ...` para facilitar contribuições externas
