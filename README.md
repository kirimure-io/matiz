# Matiz

Uma **família de esquemas de cores costeira e circadiana, inspirada no Solarized e otimizada para monitores OLED**, enraizada no litoral tropical de Salvador, Bahia e ancorada diretamente em [`kirimure.io/style.css`](https://kirimure.io/style.css).

Vitrine interativa: **[matiz.kirimure.io](https://matiz.kirimure.io)**

Projetada a partir de uma única fonte de verdade em TOML (`palette/matiz.toml`) e gerada com um **pipeline Python 3.13 (`uv`) sem dependências externas**, com verificação automática de contraste WCAG 2.1, harmonia OKLCH e ergonomia OLED.

---

## As 4 Variantes Circadianas

| Variante | Horário | Base (`bg` / `bg_alt`) | Tinta Principal (`fg`) | Contraste | Personalidade |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Alvorada** | 05:30–09:30 | `#f7efe4` / `#efe4d4` | `#233340` | 11.4:1 | Névoa matinal *Areia Suave* quente — suave para olhos que acabaram de acordar |
| **Dia** | 09:30–16:30 | `#f5f4f0` / `#edf3f5` | `#1a2a3a` | 13.3:1 | Luz costeira nítida *Crista da Onda* (modo claro de `kirimure.io`) |
| **Entardecer** | 16:30–20:00 | `#202830` / `#28323c` | `#e0d6c6` | 10.4:1 | Crepúsculo suave com tinta creme-areia para aliviar o cansaço no fim da tarde |
| **Noite** | 20:00–05:30 | `#121e2a` / `#1a2a3a` | `#d2dde5` | 12.2:1 | Oceano *Noite Profunda* (modo escuro de `kirimure.io`), sem halation em OLED |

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

## Gerar, Auditar e Testar

```bash
# Verificar contraste WCAG 2.1, harmonia OKLCH e ergonomia OLED (sem dependências, funciona offline)
PYTHONPATH=src uv run --no-project python3 -m matiz.cli audit

# Regerar todos os temas e a página interativa em HTML
PYTHONPATH=src uv run --no-project python3 -m matiz.cli build

# Executar testes unitários e validação dos arquivos gerados
PYTHONPATH=src uv run --no-project python3 -m unittest discover -s tests -v
```

Abra [`docs/index.html`](docs/index.html) no navegador para alternar entre as 4 variantes, conferir os índices de contraste e clicar em qualquer cor para copiar o código hexadecimal.

---

## Ferramentas Suportadas

Todas as 4 variantes (`alvorada`, `dia`, `entardecer`, `noite`) são geradas em `themes/`:

- **Terminais** (`themes/terminals/`): Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME Terminal (scripts `dconf`), Konsole
- **Editores** (`themes/editors/`): Neovim (`colors/matiz-*.lua`), extensão VS Code, Helix, Zed
- **CLI / TUI** (`themes/cli/`): tmux, fzf, bat (`.tmTheme`), delta (`.gitconfig`), lazygit, Starship
- **Web e Padrões** (`themes/web/`, `themes/base16/`, `themes/base24/`): variáveis CSS (`[data-theme]`), Tailwind CSS v4 (`@theme`), W3C DTCG `tokens.json`, Base16, Base24 e `docs/index.html`

---

## Exemplos Rápidos de Instalação

### Ghostty
```ini
theme = /caminho/para/themes/terminals/ghostty/matiz-noite
```

### Kitty
```ini
include /caminho/para/themes/terminals/kitty/matiz-noite.conf
```

### Alacritty
```toml
[general]
import = ["/caminho/para/themes/terminals/alacritty/matiz-noite.toml"]
```

### Neovim
Adicione `themes/editors/neovim` ao seu `runtimepath` e depois use:
```lua
vim.cmd.colorscheme("matiz-noite") -- ou matiz-alvorada / matiz-dia / matiz-entardecer
```

### tmux
```tmux
source-file /caminho/para/themes/cli/tmux/matiz-noite.conf
```

### fzf
```bash
source /caminho/para/themes/cli/fzf/matiz-noite.sh
```

### git-delta
```ini
[include]
  path = /caminho/para/themes/cli/delta/matiz.gitconfig
[delta]
  features = matiz-noite
```

### Web (CSS)
```html
<link rel="stylesheet" href="themes/web/matiz.css" />
<html data-theme="alvorada"> <!-- ou dia / entardecer / noite -->
```

---

## Documentação

- [Conceitos, Filosofia e Ciência das Cores](docs/CONCEITOS.md) — curva circadiana, ergonomia OLED, OKLCH e identidade baiana
- [Acessibilidade e Auditoria](docs/ACESSIBILIDADE.md) — critérios WCAG 2.1, limites OLED e tabela de contrastes
- [Guia Completo de Instalação](docs/INSTALACAO.md) — todas as ferramentas suportadas e troca automática por horário
- [Como Adicionar uma Nova Ferramenta](docs/ADICIONAR-FERRAMENTA.md) — guia rápido para novos geradores
- [Contribuindo](CONTRIBUTING.md) · [Histórico de Alterações](CHANGELOG.md)

## Licença

Licenciado sob a [Licença MIT](LICENSE) © 2026 **kirimure.io**.
