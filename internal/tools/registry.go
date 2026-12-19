// Package tools reúne o catálogo único das 17 ferramentas suportadas pelo Matiz,
// detecção mediante consentimento, instalação (cópia/symlink), edição segura com
// backup .bak e blocos demarcados, recarga best-effort e desinstalação.
package tools

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kirimure/matiz/internal/palette"
)

// Tool descreve como instalar e ativar o Matiz em uma ferramenta.
type Tool struct {
	ID            string
	Name          string
	Category      string // Terminal | Editor | CLI / TUI
	Binary        string // usado na detecção apenas após consentimento
	ConfigFile    string // caminho absoluto da config pessoal (opcional)
	ThemeDir      string // diretório de destino dos arquivos de tema
	SupportsBlock bool   // true se aceita bloco demarcado seguro # >>> matiz >>>
	ThemeFiles    func(v string) string
	BlockFn       func(variant, destThemeDir string) string
	HintFn        func(variant, destThemeDir string) string
	CommentPrefix string
}

// All retorna as 17 ferramentas suportadas com caminhos ajustados ao SO.
func All(home, configDir string) []Tool {
	isWin := runtime.GOOS == "windows"
	localData := filepath.Join(home, ".local", "share")
	if isWin {
		localData = configDir
	}

	variants := func(base, ext string) func(string) string {
		return func(v string) string {
			return filepath.ToSlash(filepath.Join(base, "matiz-"+v+ext))
		}
	}

	return []Tool{
		{
			ID:            "ghostty",
			Name:          "Ghostty",
			Category:      "Terminal",
			Binary:        "ghostty",
			ConfigFile:    filepath.Join(configDir, "ghostty", "config"),
			ThemeDir:      filepath.Join(configDir, "ghostty", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("terminals/ghostty", ""),
			BlockFn: func(variant, _ string) string {
				return fmt.Sprintf("theme = matiz-%s", variant)
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao ~/.config/ghostty/config:\n  theme = matiz-%s", variant)
			},
		},
		{
			ID:            "kitty",
			Name:          "Kitty",
			Category:      "Terminal",
			Binary:        "kitty",
			ConfigFile:    filepath.Join(configDir, "kitty", "kitty.conf"),
			ThemeDir:      filepath.Join(configDir, "kitty", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("terminals/kitty", ".conf"),
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf("include %s", filepath.Join(dest, "matiz-"+variant+".conf"))
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao ~/.config/kitty/kitty.conf:\n  include %s", filepath.Join(dest, "matiz-"+variant+".conf"))
			},
		},
		{
			ID:            "alacritty",
			Name:          "Alacritty",
			Category:      "Terminal",
			Binary:        "alacritty",
			ConfigFile:    filepath.Join(configDir, "alacritty", "alacritty.toml"),
			ThemeDir:      filepath.Join(configDir, "alacritty", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("terminals/alacritty", ".toml"),
			BlockFn: func(variant, dest string) string {
				p := filepath.ToSlash(filepath.Join(dest, "matiz-"+variant+".toml"))
				return fmt.Sprintf("[general]\nimport = [\"%s\"]", p)
			},
			HintFn: func(variant, dest string) string {
				p := filepath.ToSlash(filepath.Join(dest, "matiz-"+variant+".toml"))
				return fmt.Sprintf("Adicione ao alacritty.toml:\n  [general]\n  import = [\"%s\"]", p)
			},
		},
		{
			ID:            "wezterm",
			Name:          "WezTerm",
			Category:      "Terminal",
			Binary:        "wezterm",
			ConfigFile:    filepath.Join(configDir, "wezterm", "wezterm.lua"),
			ThemeDir:      filepath.Join(configDir, "wezterm", "colors"),
			SupportsBlock: false,
			CommentPrefix: "--",
			ThemeFiles:    variants("terminals/wezterm", ".toml"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao wezterm.lua:\n  config.color_scheme = \"Matiz %s\"", pascal(variant))
			},
		},
		{
			ID:            "foot",
			Name:          "Foot",
			Category:      "Terminal",
			Binary:        "foot",
			ConfigFile:    filepath.Join(configDir, "foot", "foot.ini"),
			ThemeDir:      filepath.Join(configDir, "foot", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("terminals/foot", ".ini"),
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf("include=%s", filepath.Join(dest, "matiz-"+variant+".ini"))
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao foot.ini:\n  include=%s", filepath.Join(dest, "matiz-"+variant+".ini"))
			},
		},
		{
			ID:         "gnome-terminal",
			Name:       "GNOME Terminal",
			Category:   "Terminal",
			Binary:     "gnome-terminal",
			ThemeDir:   filepath.Join(localData, "matiz", "gnome-terminal"),
			ThemeFiles: variants("terminals/gnome-terminal", ".sh"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Execute:\n  %s", filepath.Join(dest, "matiz-"+variant+".sh"))
			},
		},
		{
			ID:       "konsole",
			Name:     "Konsole",
			Category: "Terminal",
			Binary:   "konsole",
			ThemeDir: filepath.Join(localData, "konsole"),
			ThemeFiles: func(v string) string {
				return "terminals/konsole/Matiz" + pascal(v) + ".colorscheme"
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Em Konsole → Configurações → Editar Perfil → Aparência, selecione 'Matiz %s'.", pascal(variant))
			},
		},
		{
			ID:            "neovim",
			Name:          "Neovim",
			Category:      "Editor",
			Binary:        "nvim",
			ConfigFile:    filepath.Join(configDir, "nvim", "init.lua"),
			ThemeDir:      filepath.Join(configDir, "nvim"),
			SupportsBlock: true,
			CommentPrefix: "--",
			BlockFn: func(variant, _ string) string {
				return fmt.Sprintf(`vim.cmd.colorscheme("matiz-%s")`, variant)
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao init.lua:\n  vim.cmd.colorscheme(\"matiz-%s\")", variant)
			},
		},
		{
			ID:            "helix",
			Name:          "Helix",
			Category:      "Editor",
			Binary:        "hx",
			ConfigFile:    filepath.Join(configDir, "helix", "config.toml"),
			ThemeDir:      filepath.Join(configDir, "helix", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles: func(v string) string {
				return "editors/helix/matiz_" + v + ".toml"
			},
			BlockFn: func(variant, _ string) string {
				return fmt.Sprintf(`theme = "matiz_%s"`, variant)
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao config.toml do Helix:\n  theme = \"matiz_%s\"", variant)
			},
		},
		{
			ID:       "zed",
			Name:     "Zed",
			Category: "Editor",
			Binary:   "zed",
			ThemeDir: filepath.Join(configDir, "zed", "themes"),
			ThemeFiles: func(_ string) string {
				return "editors/zed/matiz.json"
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("No Zed, abra o seletor de temas e escolha 'Matiz %s'.", pascal(variant))
			},
		},
		{
			ID:       "vscode",
			Name:     "VS Code",
			Category: "Editor",
			Binary:   "code",
			ThemeDir: filepath.Join(home, ".vscode", "extensions", "matiz-0.1.0"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Reinicie o VS Code e escolha 'Matiz %s' em Color Theme.", pascal(variant))
			},
		},
		{
			ID:            "tmux",
			Name:          "tmux",
			Category:      "CLI / TUI",
			Binary:        "tmux",
			ConfigFile:    filepath.Join(home, ".tmux.conf"),
			ThemeDir:      filepath.Join(configDir, "tmux", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("cli/tmux", ".conf"),
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf("source-file %s", filepath.Join(dest, "matiz-"+variant+".conf"))
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao ~/.tmux.conf:\n  source-file %s", filepath.Join(dest, "matiz-"+variant+".conf"))
			},
		},
		{
			ID:            "fzf",
			Name:          "fzf",
			Category:      "CLI / TUI",
			Binary:        "fzf",
			ConfigFile:    filepath.Join(home, ".bashrc"),
			ThemeDir:      filepath.Join(configDir, "matiz", "fzf"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("cli/fzf", ".sh"),
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf("source %s", filepath.Join(dest, "matiz-"+variant+".sh"))
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao ~/.bashrc ou ~/.zshrc:\n  source %s", filepath.Join(dest, "matiz-"+variant+".sh"))
			},
		},
		{
			ID:       "bat",
			Name:     "bat",
			Category: "CLI / TUI",
			Binary:   "bat",
			ThemeDir: filepath.Join(configDir, "bat", "themes"),
			ThemeFiles: func(v string) string {
				return "cli/bat/Matiz" + pascal(v) + ".tmTheme"
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Execute 'bat cache --build' e adicione --theme=\"Matiz %s\" ao config do bat.", pascal(variant))
			},
		},
		{
			ID:            "delta",
			Name:          "git-delta",
			Category:      "CLI / TUI",
			Binary:        "delta",
			ConfigFile:    filepath.Join(home, ".gitconfig"),
			ThemeDir:      filepath.Join(configDir, "matiz", "delta"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles: func(_ string) string {
				return "cli/delta/matiz.gitconfig"
			},
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf("[include]\n  path = %s\n[delta]\n  features = matiz-%s", filepath.Join(dest, "matiz.gitconfig"), variant)
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao ~/.gitconfig:\n  [include]\n    path = %s\n  [delta]\n    features = matiz-%s", filepath.Join(dest, "matiz.gitconfig"), variant)
			},
		},
		{
			ID:       "lazygit",
			Name:     "lazygit",
			Category: "CLI / TUI",
			Binary:   "lazygit",
			ThemeDir: filepath.Join(configDir, "lazygit", "themes"),
			ThemeFiles: variants("cli/lazygit", ".yml"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Mescle o tema de %s no seu ~/.config/lazygit/config.yml.", filepath.Join(dest, "matiz-"+variant+".yml"))
			},
		},
		{
			ID:       "starship",
			Name:     "Starship",
			Category: "CLI / TUI",
			Binary:   "starship",
			ThemeDir: filepath.Join(configDir, "matiz", "starship"),
			ThemeFiles: func(_ string) string {
				return "cli/starship/matiz.toml"
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Inclua %s no ~/.config/starship.toml e defina palette = \"matiz_%s\".", filepath.Join(dest, "matiz.toml"), variant)
			},
		},
		{
			ID:            "btop",
			Name:          "btop",
			Category:      "CLI / TUI",
			Binary:        "btop",
			ConfigFile:    filepath.Join(configDir, "btop", "btop.conf"),
			ThemeDir:      filepath.Join(configDir, "btop", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("cli/btop", ".theme"),
			BlockFn: func(variant, _ string) string {
				return fmt.Sprintf(`color_theme = "matiz-%s"`, variant)
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao ~/.config/btop/btop.conf:\n  color_theme = \"matiz-%s\"", variant)
			},
		},
		{
			ID:            "glow",
			Name:          "glow",
			Category:      "CLI / TUI",
			Binary:        "glow",
			ConfigFile:    filepath.Join(configDir, "glow", "glow.yml"),
			ThemeDir:      filepath.Join(configDir, "glow", "themes"),
			SupportsBlock: true,
			CommentPrefix: "#",
			ThemeFiles:    variants("cli/glow", ".json"),
			BlockFn: func(variant, dest string) string {
				return fmt.Sprintf(`style: "%s"`, filepath.Join(dest, "matiz-"+variant+".json"))
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Use 'glow --style %s' ou adicione ao ~/.config/glow/glow.yml:\n  style: \"%s\"",
					filepath.Join(dest, "matiz-"+variant+".json"),
					filepath.Join(dest, "matiz-"+variant+".json"))
			},
		},
		{
			ID:         "agy",
			Name:       "Antigravity CLI (agy)",
			Category:   "CLI / TUI",
			Binary:     "agy",
			ThemeDir:   filepath.Join(home, ".gemini", "antigravity-cli", "themes"),
			ThemeFiles: variants("cli/agy", ".json"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("No agy, use /theme e selecione 'Matiz %s' (ou /config).", pascal(variant))
			},
		},
		{
			ID:       "plasma6",
			Name:     "KDE Plasma 6",
			Category: "Desktop",
			Binary:   "plasma-apply-colorscheme",
			ThemeDir: filepath.Join(localData, "color-schemes"),
			ThemeFiles: func(v string) string {
				return "desktop/plasma6/Matiz" + pascal(v) + ".colors"
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Aplique com: plasma-apply-colorscheme Matiz%s (ou em Configurações do Sistema → Cores e Temas).", pascal(variant))
			},
		},
	}
}

// Find retorna uma ferramenta pelo ID.
func Find(list []Tool, id string) (Tool, bool) {
	for _, t := range list {
		if t.ID == id {
			return t, true
		}
	}
	return Tool{}, false
}

// ValidVariant confirma se a string corresponde a uma das 4 variantes.
func ValidVariant(v string) bool {
	for _, k := range palette.VariantOrder {
		if k == v {
			return true
		}
	}
	return false
}

func pascal(variant string) string {
	if variant == "" {
		return ""
	}
	return strings.ToUpper(variant[:1]) + variant[1:]
}
