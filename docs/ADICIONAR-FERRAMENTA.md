# Como Adicionar uma Nova Ferramenta

Adicionar suporte a uma nova ferramenta (por exemplo: Obsidian, iTerm2, Zellij, Yazi) leva poucos minutos porque todos os geradores consomem o mesmo modelo `Palette` e `Variant` carregado de `palette/matiz.toml`.

---

## 1. Estrutura de um gerador

Cada categoria vive em `src/matiz/generators/`:
- `terminals.py` — emuladores de terminal
- `editors.py` — editores e IDEs
- `cli.py` — ferramentas de linha de comando / TUI
- `web.py` — CSS, Tailwind, DTCG JSON, Base16/Base24 e vitrine HTML

Você pode adicionar uma função dentro do módulo apropriado (ou criar um novo módulo) seguindo o contrato:

```python
from pathlib import Path
from ..loader import Palette, Variant

def _minha_ferramenta(v: Variant) -> str:
    return "\n".join([
        f"# {v.display_name} — {v.subtitle}",
        f"bg = {v.bg}",
        f"fg = {v.fg}",
        f"accent = {v.ui['accent']}",
    ])
```

## 2. Principais propriedades disponíveis em `Variant`

| Propriedade | Descrição |
| :--- | :--- |
| `v.key`, `v.label`, `v.slug`, `v.display_name` | Identificadores da variante (`noite`, `Noite`, `matiz-noite`, `Matiz Noite`) |
| `v.appearance`, `v.is_dark` | `"light"` / `"dark"` e booleano |
| `v.time_of_day`, `v.subtitle`, `v.description` | Metadados circadianos em português |
| `v.bg`, `v.bg_alt`, `v.bg_elevated`, `v.bg_hl`, `v.bg_visual` | Superfícies |
| `v.border`, `v.border_accent` | Bordas |
| `v.fg`, `v.fg_muted`, `v.fg_subtle`, `v.fg_bright` | Tintas de texto |
| `v.cursor`, `v.cursor_text` | Cursor |
| `v.accents` / `v.accents_bright` | Os 8 destaques (`oceano`, `lagoa`, `coqueiro`, `farol`, `dende`, `pitanga`, `hibisco`, `jacaranda`) |
| `v.semantic` | `error`, `warn`, `info`, `hint`, `ok`, `diff_add`, `diff_change`, `diff_delete` |
| `v.ansi` / `v.ansi_list` | Cores ANSI 0–15 |
| `v.base16_map` / `v.base24_map` | Mapeamentos prontos Base16 e Base24 |

## 3. Regerar e validar

Depois de registrar o arquivo de saída em `generate(...)` (e no `cli.py` se criar um novo módulo):

```bash
PYTHONPATH=src uv run --no-project python3 -m matiz.cli build
PYTHONPATH=src uv run --no-project python3 -m unittest discover -s tests -v
```

Se a nova ferramenta gerar `.json`, `.toml` ou `.tmTheme`, o teste em `tests/test_palette.py` validará a sintaxe automaticamente.

Por fim, adicione um exemplo curto de instalação em [`docs/INSTALACAO.md`](INSTALACAO.md).
