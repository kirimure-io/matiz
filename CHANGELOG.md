# Histórico de Alterações (Changelog)

Todas as mudanças relevantes do **Matiz** são documentadas neste arquivo.
O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/)
e este projeto segue [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] — 2026-12-19

### Adicionado
- **Binário único em Go (`100% stdlib`, zero dependências externas)** com `palette/matiz.toml` embutido via `//go:embed`.
- **`matiz install`**: instalador interativo TUI em 6 etapas com consentimento antes da detecção automática, seleção múltipla das 17 ferramentas, escolha entre cópia ou symlink das 4 variantes, edição segura opcional (backup `.bak` + blocos `# >>> matiz >>>`), escolha de localidade, `--dry-run` e `--uninstall`.
- **`matiz solar`**: ajuste circadiano 100% offline com equações astronômicas NOAA, agendamento nativo sem processo residente (`systemd --user`, `launchd`, `schtasks`), notificação gentil de hidratação com botões **OK** / **Pular**, arquivo `~/.config/matiz/current`, recarga *best-effort* de apps e hook opcional `on_switch`.
- **`matiz audit` e `matiz build`**: auditoria automática de WCAG 2.1 / OKLCH / OLED (`52/52`) e geração determinística dos **76 arquivos** em `themes/`, `docs/index.html` e `docs/ciencia.html`.
- Fonte única de verdade em [`palette/matiz.toml`](palette/matiz.toml) com **21 cores-mãe** trazidas da identidade visual da [`kirimure.io`](https://kirimure.io) e 4 variantes circadianas (**Alvorada**, **Dia**, **Entardecer**, **Noite**).
- Vitrine interativa em [`docs/index.html`](docs/index.html) e página de fundamentos técnicos em [`docs/ciencia.html`](docs/ciencia.html) (incluindo seção sobre telas não-OLED) em [`matiz.kirimure.io`](https://matiz.kirimure.io).
- Pipeline de CI em Go (`.github/workflows/ci.yml`) com `go vet`, `go test`, `audit`, `build` e compilação cruzada para Linux, macOS e Windows.
