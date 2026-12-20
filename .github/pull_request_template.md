## Resumo

Descreva de forma objetiva o que este Pull Request altera e qual problema resolve.

## Ferramentas / áreas afetadas

- [ ] CLI (`cmd/matiz`)
- [ ] Daemon solar / reconciliação (`internal/config`, `internal/scheduler`, `internal/solar`)
- [ ] Geradores de tema (`internal/generators`, `themes/`)
- [ ] Catálogo / instalação / reload (`internal/tools`, `internal/tui`)
- [ ] Autocomplete (`internal/completion`)
- [ ] Documentação / vitrine (`README.md`, `docs/`)

## Checklist

- [ ] `go vet ./...`
- [ ] `go test -race ./...`
- [ ] `go run ./cmd/matiz audit` (64/64)
- [ ] `go run ./cmd/matiz build` (se geradores ou paleta foram alterados)
- [ ] Documentação e autocomplete atualizados (quando aplicável)
