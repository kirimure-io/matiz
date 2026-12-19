# Contribuindo com o Matiz

Obrigado pelo interesse em contribuir! Toda a família **Matiz** é construída em **Go puro (`100% stdlib`, zero dependências externas)** a partir de uma única fonte de verdade (`palette/matiz.toml`).

## Regras Gerais
- **Nunca edite manualmente** os arquivos dentro de `themes/`, `docs/index.html` ou `docs/ciencia.html`: eles são gerados automaticamente.
- **Mantenha zero dependências externas** no `go.mod`.
- **Preserve as 21 cores-mãe de `kirimure.io`** listadas em `[anchors]` no `palette/matiz.toml`.
- **Qualquer ajuste de cor precisa passar na auditoria** (WCAG 2.1, harmonia OKLCH e limites OLED).

## Fluxo de Desenvolvimento

1. **Edite** `palette/matiz.toml` ou os pacotes em `internal/`.
2. **Execute `go vet` e os testes**:
   ```bash
   go vet ./...
   go test -v ./...
   ```
3. **Execute a auditoria** de contraste, OKLCH e ergonomia OLED:
   ```bash
   go run ./cmd/matiz audit
   ```
4. **Regere todos os temas** e as páginas HTML:
   ```bash
   go run ./cmd/matiz build
   ```
5. **Abra `docs/index.html` e `docs/ciencia.html`** no navegador para inspecionar visualmente as 4 variantes.

## Quer adicionar uma nova ferramenta?
Consulte o guia passo a passo em [`docs/ADICIONAR-FERRAMENTA.md`](docs/ADICIONAR-FERRAMENTA.md).

## Licença
Ao enviar uma contribuição, você concorda que ela será licenciada sob a mesma licença [MIT](LICENSE) do projeto.
