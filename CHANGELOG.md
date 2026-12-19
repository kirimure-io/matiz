# Histórico de Alterações (Changelog)

Todas as mudanças relevantes do **Matiz** são documentadas neste arquivo.
O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/)
e este projeto segue [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] — 2026-12-19

### Adicionado
- Fonte única de verdade em [`palette/matiz.toml`](palette/matiz.toml) com **21 âncoras literais** preservadas de [`kirimure.io/style.css`](https://kirimure.io/style.css).
- Família circadiana com **4 variantes** otimizadas para monitores OLED:
  - **Alvorada** (`05:30–09:30`) — base *Areia Suave* quente (`#f7efe4`).
  - **Dia** (`09:30–16:30`) — base *Crista da Onda* nítida (`#f5f4f0`).
  - **Entardecer** (`16:30–20:00`) — ardósia crepuscular suave (`#202830`).
  - **Noite** (`20:00–05:30`) — oceano *Noite Profunda* (`#121e2a`) sem halation em OLED.
- Roda de 8 destaques tropicais harmonizados em OKLCH: `oceano`, `lagoa`, `coqueiro`, `farol`, `dende`, `pitanga`, `hibisco` e `jacaranda`.
- Pipeline Python 3.13 / `uv` **sem dependências externas** com:
  - Auditoria automática de WCAG 2.1, OKLCH e ergonomia OLED (`matiz.cli audit`).
  - Geradores determinísticos para **75 arquivos** em terminais, editores, CLI/TUI, web, Base16 e Base24.
  - Vitrine interativa em [`docs/index.html`](docs/index.html) publicada em [`matiz.kirimure.io`](https://matiz.kirimure.io).
- Suíte de testes automatizados em `tests/test_palette.py` validando âncoras, métricas de contraste e sintaxe de todos os arquivos estruturados (TOML, JSON, XML).
- Documentação completa em português brasileiro (`README.md`, `CONTRIBUTING.md`, `docs/CONCEITOS.md`, `docs/ACESSIBILIDADE.md`, `docs/INSTALACAO.md`, `docs/ADICIONAR-FERRAMENTA.md`).
