# Como Adicionar uma Nova Ferramenta

Adicionar suporte a uma nova ferramenta (por exemplo: Obsidian, iTerm2, Zellij, Yazi) leva poucos minutos porque tanto os geradores quanto o instalador TUI e o `matiz solar` usam o mesmo modelo em Go puro (`100% stdlib`).

## 1. Adicione o gerador em `internal/generators/`

Escolha o arquivo apropriado (`terminals.go`, `editors.go`, `cli.go` ou `web.go`) e crie uma função que recebe `*palette.Variant` (ou `*palette.Palette`) e devolve o texto do tema usando `makeFile(relPath, content, executable)`.

## 2. Registre no catálogo `internal/tools/registry.go`

Para que a nova ferramenta apareça automaticamente em `matiz install`, `matiz solar` e `matiz install --uninstall`, adicione uma entrada `Tool{...}` em `tools.All(...)` com `ID`, `Name`, `Category`, `Binary`, `ThemeDir`, `ThemeFiles` e, se suportar bloco demarcado `# >>> matiz >>>`, `SupportsBlock: true`, `ConfigFile` e `BlockFn`.

## 3. Regere e valide

```bash
go run ./cmd/matiz build
go test -v ./...
```

Por fim, adicione um exemplo curto de uso em [`docs/INSTALACAO.md`](INSTALACAO.md).
