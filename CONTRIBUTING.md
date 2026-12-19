# Contribuindo com o Matiz

Obrigado pelo interesse em contribuir! Toda a família **Matiz** é gerada de forma determinística a partir de uma única fonte de verdade (`palette/matiz.toml`), usando apenas a biblioteca padrão do Python 3.13.

## Regras Gerais
- **Nunca edite manualmente** os arquivos dentro de `themes/` ou `docs/index.html`: eles são gerados automaticamente.
- **Mantenha zero dependências externas** no runtime e no build do Python.
- **Preserve as âncoras de `kirimure.io`** listadas em `[anchors]` no `palette/matiz.toml`.
- **Qualquer ajuste de cor precisa passar na auditoria** (WCAG 2.1, harmonia OKLCH e limites OLED).

## Fluxo de Desenvolvimento

1. **Edite** a fonte de verdade (`palette/matiz.toml`) ou adicione/ajuste um gerador em `src/matiz/generators/`.
2. **Execute a auditoria** de contraste, OKLCH e ergonomia OLED:
   ```bash
   PYTHONPATH=src uv run --no-project python3 -m matiz.cli audit
   ```
3. **Regere todos os temas** e a vitrine HTML:
   ```bash
   PYTHONPATH=src uv run --no-project python3 -m matiz.cli build
   ```
4. **Execute a suíte de testes**:
   ```bash
   PYTHONPATH=src uv run --no-project python3 -m unittest discover -s tests -v
   ```
5. **Abra `docs/index.html`** no navegador para inspecionar visualmente as 4 variantes (*Alvorada*, *Dia*, *Entardecer*, *Noite*).

## Quer adicionar uma nova ferramenta?
Consulte o guia passo a passo em [`docs/ADICIONAR-FERRAMENTA.md`](docs/ADICIONAR-FERRAMENTA.md).

## Licença
Ao enviar uma contribuição, você concorda que ela será licenciada sob a mesma licença [MIT](LICENSE) do projeto.
