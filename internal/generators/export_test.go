package generators

import (
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/palette"
)

func TestExportAllFormatsAndVariants(t *testing.T) {
	pal, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault failed: %v", err)
	}

	formats := []string{
		"ghostty",
		"kitty",
		"alacritty",
		"wezterm",
		"foot",
		"neovim",
		"vscode",
		"helix",
		"zed",
		"btop",
		"glow",
		"bat",
		"fzf",
		"lazygit",
		"yazi",
		"zellij",
		"tmux",
		"starship",
		"fish",
		"zsh",
		"hyprland",
		"waybar",
		"rofi",
		"plasma6",
		"base16",
		"base24",
	}

	for _, format := range formats {
		for _, variant := range palette.VariantOrder {
			out, err := Export(pal, format, variant)
			if err != nil {
				t.Errorf("Export(%q, %q) failed: %v", format, variant, err)
				continue
			}
			if strings.TrimSpace(out) == "" {
				t.Errorf("Export(%q, %q) returned empty output", format, variant)
			}
		}
	}

	if _, err := Export(pal, "ghostty", "madrugada"); err == nil {
		t.Errorf("expected error for invalid variant")
	}
	if _, err := Export(pal, "formato-inexistente", "noite"); err == nil {
		t.Errorf("expected error for invalid format")
	}
}
