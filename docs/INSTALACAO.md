# Guia Completo de Instalação

## 1. Instalando o binário `matiz`

Baixe os pacotes da versão desejada na página de **Releases** do GitHub e depois execute `matiz install` para abrir o instalador interativo TUI.

O instalador:
- Exibe uma **prévia truecolor alinhada** das 4 variantes (*Alvorada*, *Dia*, *Entardecer*, *Noite*) — respeitando `NO_COLOR`.
- Mediante consentimento, detecta automaticamente até **48 ferramentas** (incluindo nomes alternativos como `batcat`, `wezterm-gui`, `codium` e `vesktop`, sem falsos positivos em `$HOME` ou `~/.config`).
- Opcionalmente (**padrão `não`**), pode ler localmente apenas o nome dos comandos nos históricos de **Bash**, **Zsh**, **Fish** e **PowerShell** para ratificar a detecção (`✓`).
- Mostra primeiro apenas as ferramentas encontradas e pergunta se você quer abrir o catálogo completo por categoria em **2 colunas**.

### Linux
- **Debian / Ubuntu (`.deb`)**: `sudo apt install ./matiz_<versao>_linux_amd64.deb`
- **Fedora / RHEL / openSUSE (`.rpm`)**: `sudo dnf install ./matiz_<versao>_linux_amd64.rpm`
- **AppImage**: `chmod +x matiz_<versao>_linux_amd64.AppImage && ./matiz_<versao>_linux_amd64.AppImage install`
- **Flatpak**: `flatpak install --user ./io.kirimure.Matiz_<versao>_x86_64.flatpak`

### macOS
- **Instalador tradicional (`.dmg` / `.pkg` universal)**: abra `Matiz_<versao>_macos_universal.dmg` e execute o `.pkg` (instala em `/usr/local/bin/matiz`).
- **Homebrew (manifest `matiz.rb` anexado na Release)**: `brew install --formula ./matiz.rb`

### Windows
- **Winget** (manifests `kirimure.Matiz*.yaml` anexados na Release): `winget install --manifest .`
- **Scoop** (`matiz.json` anexado na Release): `scoop install ./matiz.json`
- **Chocolatey** (`.nupkg` anexado na Release): `choco install matiz --source .`
- **ZIP portátil**: baixe `matiz_<versao>_windows_amd64.zip` e extraia `matiz.exe`.

---

## 2. Configuração manual por ferramenta

Substitua `noite` por `alvorada`, `dia` ou `entardecer` em qualquer exemplo abaixo para escolher sua variante.

---

## Terminais

### Ghostty
Copie os arquivos de `themes/terminals/ghostty/` para `~/.config/ghostty/themes/` e adicione ao `~/.config/ghostty/config`:
```ini
theme = matiz-noite
```

### Kitty
```ini
include /caminho/para/matiz/themes/terminals/kitty/matiz-noite.conf
```

### Alacritty
```toml
[general]
import = ["/caminho/para/matiz/themes/terminals/alacritty/matiz-noite.toml"]
```

### WezTerm
Copie os arquivos de `themes/terminals/wezterm/` para `~/.config/wezterm/colors/` e no `wezterm.lua`:
```lua
config.color_scheme = "Matiz Noite"
```

### Foot
```ini
include=/caminho/para/matiz/themes/terminals/foot/matiz-noite.ini
```

### GNOME Terminal
Os scripts já são executáveis e idempotentes (usam `dconf`):
```bash
./themes/terminals/gnome-terminal/matiz-noite.sh
```
Depois selecione o perfil **Matiz Noite** nas preferências do GNOME Terminal.

### Konsole
Copie `themes/terminals/konsole/*.colorscheme` para `~/.local/share/konsole/` e selecione o esquema em **Configurações → Editar Perfil Atual → Aparência**.

---

## Editores

### Neovim
Adicione `themes/editors/neovim` ao seu `runtimepath` (ou configure pelo seu gerenciador de plugins) e ative:
```lua
vim.cmd.colorscheme("matiz-noite")
-- outras opções: matiz-alvorada, matiz-dia, matiz-entardecer
```

### VS Code
Copie ou crie um link simbólico de `themes/editors/vscode/` para `~/.vscode/extensions/matiz-0.1.0/`:
```bash
ln -s /caminho/para/matiz/themes/editors/vscode ~/.vscode/extensions/matiz-0.1.0
```
Reinicie o VS Code e selecione **Matiz Noite** (ou outra variante) em *Color Theme*.

### Helix
Copie `themes/editors/helix/*.toml` para `~/.config/helix/themes/` e no `config.toml`:
```toml
theme = "matiz_noite"
```

### Zed
Copie `themes/editors/zed/matiz.json` para `~/.config/zed/themes/` e selecione uma das 4 variantes no seletor de temas do Zed.

---

## Ferramentas CLI / TUI

### tmux
```tmux
source-file /caminho/para/matiz/themes/cli/tmux/matiz-noite.conf
```

### fzf
No seu `~/.bashrc` ou `~/.zshrc`:
```bash
source /caminho/para/matiz/themes/cli/fzf/matiz-noite.sh
```

### bat
Copie os `.tmTheme` de `themes/cli/bat/` para o diretório de temas do `bat` e recompile o cache:
```bash
mkdir -p "$(bat --config-dir)/themes"
cp themes/cli/bat/*.tmTheme "$(bat --config-dir)/themes/"
bat cache --build
```
No `~/.config/bat/config`:
```text
--theme="Matiz Noite"
```

### git-delta
No `~/.gitconfig`:
```ini
[include]
  path = /caminho/para/matiz/themes/cli/delta/matiz.gitconfig
[delta]
  features = matiz-noite
```

### lazygit
Copie o conteúdo de `themes/cli/lazygit/matiz-noite.yml` para `~/.config/lazygit/config.yml`.

### Starship
Inclua o conteúdo de `themes/cli/starship/matiz.toml` no seu `~/.config/starship.toml` e defina:
```toml
palette = "matiz_noite"
# opções: matiz_alvorada, matiz_dia, matiz_entardecer, matiz_noite
```

### btop
Copie `themes/cli/btop/matiz-*.theme` para `~/.config/btop/themes/` e no `~/.config/btop/btop.conf`:
```ini
color_theme = "matiz-noite"
```

### glow
Copie `themes/cli/glow/matiz-*.json` para `~/.config/glow/themes/` e use via CLI ou `~/.config/glow/glow.yml`:
```bash
glow --style ~/.config/glow/themes/matiz-noite.json README.md
```
Ou no `~/.config/glow/glow.yml`:
```yaml
style: "~/.config/glow/themes/matiz-noite.json"
```

### Antigravity CLI (`agy`)
Copie `themes/cli/agy/matiz-*.json` para `~/.gemini/antigravity-cli/themes/` e, dentro do `agy`, use `/theme` para selecionar **Matiz Alvorada**, **Matiz Dia**, **Matiz Entardecer** ou **Matiz Noite** (suporta recarga ao vivo).

---

## Autocomplete no Shell (`matiz completion`)

O binário `matiz` gera scripts de autocompletar para subcomandos, flags, variantes circadianas (`alvorada`, `dia`, `entardecer`, `noite`) e formatos de exportação nos shells **`bash`**, **`zsh`**, **`fish`** e **`powershell`** (alias `pwsh`).

> **Pré-requisito:** o binário `matiz` precisa estar no seu `$PATH`.

### Bash
Para testar apenas na sessão atual:
```bash
source <(matiz completion bash)
```
Para instalar permanentemente por usuário (sem `sudo`):
```bash
mkdir -p ~/.local/share/bash-completion/completions
matiz completion bash > ~/.local/share/bash-completion/completions/matiz
```
Ou para todo o sistema (com `sudo`):
```bash
matiz completion bash | sudo tee /etc/bash_completion.d/matiz > /dev/null
```

### Zsh
Para testar apenas na sessão atual:
```zsh
autoload -Uz compinit && compinit
source <(matiz completion zsh)
```
Para instalar permanentemente para todo o sistema (recomendado no Debian/Linux e macOS, pois `/usr/local/share/zsh/site-functions` já faz parte do `$fpath` padrão):
```zsh
sudo mkdir -p /usr/local/share/zsh/site-functions
matiz completion zsh | sudo tee /usr/local/share/zsh/site-functions/_matiz > /dev/null
exec zsh
```
Para instalar permanentemente apenas para o seu usuário (sem `sudo`):
```zsh
mkdir -p ~/.zsh/completions
matiz completion zsh > ~/.zsh/completions/_matiz
```
E adicione ao seu `~/.zshrc` (antes de outras chamadas a `compinit`, se houver):
```zsh
fpath=(~/.zsh/completions $fpath)
autoload -Uz compinit && compinit
```
Depois recarregue o shell com `exec zsh`.

Se usar **Oh My Zsh**:
```zsh
mkdir -p "${ZSH_CUSTOM:-~/.oh-my-zsh/custom}/completions"
matiz completion zsh > "${ZSH_CUSTOM:-~/.oh-my-zsh/custom}/completions/_matiz"
exec zsh
```

### Fish
Para testar apenas na sessão atual:
```fish
matiz completion fish | source
```
Para instalar permanentemente por usuário:
```fish
mkdir -p ~/.config/fish/completions
matiz completion fish > ~/.config/fish/completions/matiz.fish
```
Ou para todo o sistema:
```fish
sudo mkdir -p /usr/share/fish/vendor_completions.d
matiz completion fish | sudo tee /usr/share/fish/vendor_completions.d/matiz.fish > /dev/null
```

### PowerShell (`powershell` ou `pwsh`)
Para testar apenas na sessão atual:
```powershell
matiz completion powershell | Out-String | Invoke-Expression
```
Para instalar permanentemente no seu `$PROFILE`:
```powershell
if (!(Test-Path -Path $PROFILE)) {
    New-Item -ItemType File -Path $PROFILE -Force | Out-Null
}
Add-Content -Path $PROFILE -Value "`nmatiz completion powershell | Out-String | Invoke-Expression"
. $PROFILE
```

---

## Web e Design Tokens

### CSS puro
```html
<link rel="stylesheet" href="themes/web/matiz.css" />
<html data-theme="alvorada"> <!-- alvorada | dia | entardecer | noite -->
```
Sem o atributo `data-theme`, a folha usa `dia` no modo claro e `noite` no modo escuro via `prefers-color-scheme`.

### Tailwind CSS v4
Importe `themes/web/tailwind.css` no seu CSS principal após `@import "tailwindcss";`.

### W3C Design Tokens / Base16 / Base24
- W3C DTCG JSON: `themes/web/tokens.json`
- Base16: `themes/base16/matiz-*.yaml`
- Base24: `themes/base24/matiz-*.yaml`

---

## Configuração do Daemon Solar e Logs (`config.json`)

O `matiz install` salva suas preferências em `~/.config/matiz/config.json` e ativa um timer periódico (`matiz-solar.timer` no Linux via `systemd --user`).

A cada execução, o `matiz sync` opera em modo de **reconciliação declarativa**: se você editar o `config.json` (por exemplo, adicionando `"plasma6"` ou outra ferramenta) ou atualizar o binário do Matiz, o daemon detecta a mudança e reaplica o tema automaticamente.

### Níveis de log (`log_level`)
Você pode controlar a verbosidade do serviço em `~/.config/matiz/config.json` com o campo `log_level`:
- `"info"` *(padrão)*: registra verificações, motivo da reconciliação, ações aplicadas e conclusão.
- `"debug"`: inclui localidade, horários solares, `config_hash`, variáveis de ambiente gráfico (`DISPLAY`, `WAYLAND_DISPLAY`, `DBUS_SESSION_BUS_ADDRESS`) e `state.json`.
- `"warn"`: apenas avisos (ex.: falha no `plasma-apply-colorscheme`) e erros.
- `"error"`: apenas erros críticos.

Exemplo de `config.json`:
```json
{
  "log_level": "debug",
  "edit_configs": true,
  "notify_hydration": true,
  "on_switch": ""
}
```

Você também pode sobrescrever pontualmente pela linha de comando e inspecionar os logs do serviço:
```bash
matiz sync --dry-run --log-level debug
journalctl --user -u matiz-solar.service -n 30 --no-pager
```

---

## Troca Automática por Horário do Dia (Circadiana)

Um script simples em Bash retorna a variante ideal de acordo com a hora atual:

```bash
#!/usr/bin/env bash
hora=$(date +%H%M)
if (( 10#$hora >= 530 && 10#$hora < 930 )); then
  echo "alvorada"
elif (( 10#$hora >= 930 && 10#$hora < 1630 )); then
  echo "dia"
elif (( 10#$hora >= 1630 && 10#$hora < 2000 )); then
  echo "entardecer"
else
  echo "noite"
fi
```

Você pode chamá-lo no carregamento do shell (para `fzf`, `tmux` ou `bat`) ou agendá-lo com um `systemd --user` timer / `cron`.
