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
	Category      string   // Terminal | Shell | Editor | CLI / TUI | Apps | Desktop
	Binary        string   // usado na detecção apenas após consentimento
	AltBinaries   []string // nomes alternativos do binário (ex.: batcat no Debian)
	ConfigFile    string   // caminho absoluto da config pessoal (opcional)
	ThemeDir      string   // diretório de destino dos arquivos de tema
	SupportsBlock bool     // true se aceita bloco demarcado seguro # >>> matiz >>>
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
			AltBinaries:   []string{"wezterm-gui"},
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
			AltBinaries:   []string{"helix"},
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
			AltBinaries: []string{"code-insiders", "codium", "vscodium"},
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
			AltBinaries: []string{"batcat"},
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
			AltBinaries:   []string{"git-delta"},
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
			ConfigFile: filepath.Join(home, ".gemini", "antigravity-cli", "settings.json"),
			ThemeDir:   filepath.Join(home, ".gemini", "antigravity-cli", "themes"),
			ThemeFiles: variants("cli/agy", ".json"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("No agy, use /theme e selecione 'Matiz %s' (ou /config).", pascal(variant))
			},
		},
		{
			ID:         "eza",
			Name:       "eza",
			Category:   "CLI / TUI",
			Binary:     "eza",
			ConfigFile: filepath.Join(configDir, "eza", "theme.yml"),
			ThemeDir:   filepath.Join(configDir, "eza", "themes"),
			ThemeFiles: variants("cli/eza", ".yml"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Execute:\n  ln -sf %s ~/.config/eza/theme.yml", filepath.Join(dest, "matiz-"+variant+".yml"))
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
		// ── Terminais adicionais ────────────────────────────────────────────────
		{
			ID:         "terminator",
			Name:       "Terminator",
			Category:   "Terminal",
			Binary:     "terminator",
			ThemeDir:   filepath.Join(configDir, "terminator", "themes"),
			ThemeFiles: variants("terminals/terminator", ".conf"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Inclua o trecho de %s no seu ~/.config/terminator/config.", filepath.Join(dest, "matiz-"+variant+".conf"))
			},
		},
		{
			ID:         "termux",
			Name:       "Termux",
			Category:   "Terminal",
			Binary:     "termux-info",
			ThemeDir:   filepath.Join(home, ".termux", "matiz"),
			ThemeFiles: variants("terminals/termux", ".properties"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Copie %s para ~/.termux/colors.properties e execute 'termux-reload-settings'.", filepath.Join(dest, "matiz-"+variant+".properties"))
			},
		},
		// ── Shells ──────────────────────────────────────────────────────────────
		{
			ID:         "fish",
			Name:       "Fish",
			Category:   "Shell",
			Binary:     "fish",
			ThemeDir:   filepath.Join(configDir, "fish", "themes"),
			ThemeFiles: variants("shells/fish", ".theme"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Ative com: fish_config theme save \"Matiz %s\"", pascal(variant))
			},
		},
		{
			ID:         "zsh",
			Name:       "Zsh (syntax)",
			Category:   "Shell",
			Binary:     "zsh",
			ThemeDir:   filepath.Join(configDir, "zsh", "themes"),
			ThemeFiles: variants("shells/zsh", ".zsh"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione ao ~/.zshrc: source %s", filepath.Join(dest, "matiz-"+variant+".zsh"))
			},
		},
		{
			ID:         "oh-my-posh",
			Name:       "Oh My Posh",
			Category:   "Shell",
			Binary:     "oh-my-posh",
			ThemeDir:   filepath.Join(configDir, "oh-my-posh", "themes"),
			ThemeFiles: variants("shells/oh-my-posh", ".omp.json"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Use '--config %s' ao inicializar oh-my-posh.", filepath.Join(dest, "matiz-"+variant+".omp.json"))
			},
		},
		// ── Editores e IDEs adicionais ──────────────────────────────────────────
		{
			ID:         "vim",
			Name:       "Vim",
			Category:   "Editor",
			Binary:     "vim",
			ThemeDir:   filepath.Join(home, ".vim", "colors"),
			ThemeFiles: variants("editors/vim/colors", ".vim"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Adicione ao ~/.vimrc: colorscheme matiz-%s", variant)
			},
		},
		{
			ID:       "emacs",
			Name:     "Emacs",
			Category: "Editor",
			Binary:   "emacs",
			ThemeDir: filepath.Join(configDir, "emacs", "themes"),
			ThemeFiles: func(v string) string {
				return "editors/emacs/matiz-" + v + "-theme.el"
			},
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Adicione %s a custom-theme-load-path e carregue 'matiz-%s.", dest, variant)
			},
		},
		{
			ID:          "sublime-text",
			Name:        "Sublime Text",
			Category:    "Editor",
			Binary:      "subl",
			AltBinaries: []string{"sublime_text"},
			ThemeDir:    filepath.Join(configDir, "sublime-text", "Packages", "User"),
			ThemeFiles: func(v string) string {
				return "editors/sublime-text/Matiz" + pascal(v) + ".sublime-color-scheme"
			},
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Selecione 'Matiz%s' em UI: Select Color Scheme.", pascal(variant))
			},
		},
		{
			ID:         "kate",
			Name:       "Kate",
			Category:   "Editor",
			Binary:     "kate",
			ThemeDir:   filepath.Join(localData, "org.kde.syntax-highlighting", "themes"),
			ThemeFiles: variants("editors/kate", ".theme"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Selecione 'Matiz %s' em Configurações → Fontes e Cores.", pascal(variant))
			},
		},
		{
			ID:         "geany",
			Name:       "Geany",
			Category:   "Editor",
			Binary:     "geany",
			ThemeDir:   filepath.Join(configDir, "geany", "colorschemes"),
			ThemeFiles: variants("editors/geany", ".conf"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("Selecione 'Matiz %s' em Exibir → Mudar Esquema de Cores.", pascal(variant))
			},
		},
		// ── CLI / TUI adicionais ────────────────────────────────────────────────
		{
			ID:         "yazi",
			Name:       "Yazi",
			Category:   "CLI / TUI",
			Binary:     "yazi",
			ThemeDir:   filepath.Join(configDir, "yazi", "themes"),
			ThemeFiles: variants("cli/yazi", ".toml"),
			HintFn: func(variant, dest string) string {
				return fmt.Sprintf("Copie %s para ~/.config/yazi/theme.toml.", filepath.Join(dest, "matiz-"+variant+".toml"))
			},
		},
		{
			ID:         "zellij",
			Name:       "Zellij",
			Category:   "CLI / TUI",
			Binary:     "zellij",
			ThemeDir:   filepath.Join(configDir, "zellij", "themes"),
			ThemeFiles: variants("cli/zellij", ".kdl"),
			HintFn: func(variant, _ string) string {
				return fmt.Sprintf("No ~/.config/zellij/config.kdl, defina: theme \"matiz-%s\"", variant)
			},
		},
		// ── Desktop Linux ───────────────────────────────────────────────────────
		{
			ID:         "rofi",
			Name:       "Rofi",
			Category:   "Desktop",
			Binary:     "rofi",
			ThemeDir:   filepath.Join(configDir, "rofi", "themes"),
			ThemeFiles: variants("desktop/rofi", ".rasi"),
		},
		{
			ID:         "fuzzel",
			Name:       "Fuzzel",
			Category:   "Desktop",
			Binary:     "fuzzel",
			ThemeDir:   filepath.Join(configDir, "fuzzel", "themes"),
			ThemeFiles: variants("desktop/fuzzel", ".ini"),
		},
		{
			ID:         "wofi",
			Name:       "Wofi",
			Category:   "Desktop",
			Binary:     "wofi",
			ThemeDir:   filepath.Join(configDir, "wofi", "themes"),
			ThemeFiles: variants("desktop/wofi", ".css"),
		},
		{
			ID:         "waybar",
			Name:       "Waybar",
			Category:   "Desktop",
			Binary:     "waybar",
			ThemeDir:   filepath.Join(configDir, "waybar", "themes"),
			ThemeFiles: variants("desktop/waybar", ".css"),
		},
		{
			ID:         "polybar",
			Name:       "Polybar",
			Category:   "Desktop",
			Binary:     "polybar",
			ThemeDir:   filepath.Join(configDir, "polybar", "themes"),
			ThemeFiles: variants("desktop/polybar", ".ini"),
		},
		{
			ID:         "i3",
			Name:       "i3",
			Category:   "Desktop",
			Binary:     "i3",
			ThemeDir:   filepath.Join(configDir, "i3", "themes"),
			ThemeFiles: variants("desktop/i3", ".conf"),
		},
		{
			ID:         "sway",
			Name:       "Sway",
			Category:   "Desktop",
			Binary:     "sway",
			ThemeDir:   filepath.Join(configDir, "sway", "themes"),
			ThemeFiles: variants("desktop/sway", ".conf"),
		},
		{
			ID:         "hyprland",
			Name:       "Hyprland",
			Category:   "Desktop",
			Binary:     "Hyprland",
			AltBinaries: []string{"hyprland"},
			ThemeDir:   filepath.Join(configDir, "hypr", "themes"),
			ThemeFiles: variants("desktop/hyprland", ".conf"),
		},
		{
			ID:         "dunst",
			Name:       "Dunst",
			Category:   "Desktop",
			Binary:     "dunst",
			ThemeDir:   filepath.Join(configDir, "dunst", "themes"),
			ThemeFiles: variants("desktop/dunst", ".conf"),
		},
		{
			ID:         "mako",
			Name:       "Mako",
			Category:   "Desktop",
			Binary:     "mako",
			ThemeDir:   filepath.Join(configDir, "mako", "themes"),
			ThemeFiles: variants("desktop/mako", ".conf"),
		},
		{
			ID:         "gtk",
			Name:       "GTK 3/4",
			Category:   "Desktop",
			ThemeDir:   filepath.Join(configDir, "gtk-3.0", "themes"),
			ThemeFiles: variants("desktop/gtk", ".css"),
		},
		// ── Apps & Comunicação ──────────────────────────────────────────────────
		{
			ID:         "obsidian",
			Name:       "Obsidian",
			Category:   "Apps",
			Binary:     "obsidian",
			ThemeDir:   filepath.Join(configDir, "obsidian", "snippets"),
			ThemeFiles: variants("apps/obsidian", ".css"),
		},
		{
			ID:         "typora",
			Name:       "Typora",
			Category:   "Apps",
			Binary:     "typora",
			ThemeDir:   filepath.Join(configDir, "Typora", "themes"),
			ThemeFiles: variants("apps/typora", ".css"),
		},
		{
			ID:          "discord",
			Name:        "Discord",
			Category:    "Apps",
			Binary:      "discord",
			AltBinaries: []string{"vesktop"},
			ThemeDir:    filepath.Join(configDir, "vesktop", "themes"),
			ThemeFiles:  variants("apps/discord", ".theme.css"),
		},
		{
			ID:          "telegram",
			Name:        "Telegram",
			Category:    "Apps",
			Binary:      "telegram-desktop",
			AltBinaries: []string{"Telegram"},
			ThemeDir:    filepath.Join(localData, "TelegramDesktop", "themes"),
			ThemeFiles:  variants("apps/telegram", ".tdesktop-theme"),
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
