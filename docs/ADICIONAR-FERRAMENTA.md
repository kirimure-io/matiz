# Como Adicionar uma Nova Ferramenta

Adicionar suporte a uma nova ferramenta (por exemplo: Obsidian, iTerm2, Zellij, Yazi) leva poucos minutos porque tanto os geradores quanto o instalador TUI e o `matiz solar` usam o mesmo modelo em Go puro (`100% stdlib`).

## 1. Adicione o gerador em `internal/generators/`

Escolha o arquivo apropriado por categoria (`terminals.go`, `terminals_shells.go`, `editors.go`, `ides.go`, `cli.go`, `desktop_apps.go`, `messaging.go` ou `web.go`) e crie uma função que recebe `*palette.Variant` (ou `*palette.Palette`) e devolve o texto do tema usando `makeFile(relPath, content, executable)`.

## 2. Registre no catálogo `internal/tools/registry.go`

Para que a nova ferramenta apareça automaticamente em `matiz install`, `matiz solar` e `matiz install --uninstall`, adicione uma entrada `Tool{...}` em `tools.All(...)` com `ID`, `Name`, `Category`, `Binary`, `ThemeDir`, `ThemeFiles` e, se suportar bloco demarcado `# >>> matiz >>>`, `SupportsBlock: true`, `ConfigFile` e `BlockFn`.

Se a ferramenta suportar recarga ao vivo (como `tmux`, `kitty`, `ghostty` ou `plasma6`), adicione o caso correspondente em `Reload(...)` e `NeedsRestart(...)` em `internal/tools/reload.go`.

## 3. Adicione ao autocomplete em `internal/completion/completion.go`

Inclua o `ID` da ferramenta na lista `ExportFormats` em `internal/completion/completion.go` para que `matiz export --format <Tab>` passe a sugeri-la em Bash, Zsh, Fish e PowerShell.

## 4. Regere e valide

```bash
go run ./cmd/matiz build
go run ./cmd/matiz audit
go test -race -v ./...
```

Por fim, adicione um exemplo curto de uso em [`docs/INSTALACAO.md`](INSTALACAO.md).
