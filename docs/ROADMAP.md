# Roadmap do Matiz

Este roadmap organiza a expansão do **Matiz** em ondas, inspirado no alcance do [Dracula Theme](https://draculatheme.com/) — priorizando aplicativos populares, baixo esforço de manutenção e **zero dependências externas**.

---

## Já suportado (19 ferramentas + padrões)
- **Terminais**: Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME Terminal, Konsole
- **Editores**: Neovim, VS Code, Helix, Zed
- **CLI / TUI**: tmux, fzf, bat, git-delta, lazygit, Starship, btop, glow
- **Web e Padrões**: CSS (`[data-theme]`), Tailwind v4, W3C DTCG JSON, Base16, Base24

---

## Onda 1 — Terminais & Shells Multiplataforma
*Formatos texto/JSON/XML simples, impacto imediato em Linux, macOS, Windows e Android.*
- [ ] Windows Terminal (`settings.json` / esquema JSON)
- [ ] iTerm2 (`.itermcolors` XML plist)
- [ ] Terminal.app — macOS (`.terminal` XML plist)
- [ ] Termux (`colors.properties`)
- [ ] Terminator (trecho de `config`)
- [ ] Zellij (`.kdl`)
- [ ] Yazi (`theme.toml`)
- [ ] Fish (`.theme`)
- [ ] Zsh (`zsh-syntax-highlighting`)
- [ ] Oh My Posh (JSON)
- [ ] Vim clássico (`colors/matiz-*.vim`)

---

## Onda 2 — Grandes Editores & IDEs
- [ ] JetBrains IDEs — IntelliJ, PyCharm, WebStorm, GoLand (`.icls`)
- [ ] Sublime Text (`.sublime-color-scheme`)
- [ ] Emacs (`matiz-*-theme.el`)
- [ ] Notepad++ (`.xml`)
- [ ] Xcode (`.xccolortheme`)
- [ ] Kate / KDE (`.theme` JSON)
- [ ] Geany (`.conf`)

---

## Onda 3 — Produtividade, Notas, DevOps & Desktop Linux
- [ ] Obsidian (`theme.css` / CSS snippet)
- [ ] Typora (`.css`)
- [ ] Insomnia / DBeaver (JSON)
- [ ] Rofi / Fuzzel / Wofi (`.rasi` / `.ini` / `.css`)
- [ ] Waybar / Polybar (`.css` / `.ini`)
- [ ] i3 / Sway / Hyprland (bloco de cores)
- [ ] Dunst / Mako (notificações)
- [ ] GTK 3/4 (CSS override)
- [ ] Firefox / Chrome (`userChrome.css` / tema JSON)

---

## Onda 4 — Escala Comunitária
- [ ] Guia de integração com `tinted-theming` / `stylix` (NixOS) / `flavours` usando os arquivos Base16 e Base24 já gerados
- [ ] Discord (Vesktop / BetterDiscord CSS)
- [ ] Slack (paleta de 8 cores)
- [ ] Telegram Desktop (`.tdesktop-theme`)
- [ ] Subcomando genérico `matiz export --format ...` para facilitar contribuições externas
