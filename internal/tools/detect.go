package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Detect verifica quais ferramentas estão instaladas via PATH, arquivo de config
// ou diretório dedicado — evitando falsos positivos em pastas compartilhadas ($HOME, ~/.config).
func Detect(list []Tool) map[string]bool {
	found := make(map[string]bool, len(list))
	home, _ := os.UserHomeDir()
	cfgDir, _ := os.UserConfigDir()
	localData := filepath.Join(home, ".local", "share")

	for _, t := range list {
		if hasBinary(t.Binary, t.AltBinaries) {
			found[t.ID] = true
			continue
		}
		if t.ConfigFile != "" {
			if !isSharedConfigFile(t.ConfigFile, home) {
				if _, err := os.Stat(t.ConfigFile); err == nil {
					found[t.ID] = true
					continue
				}
			}
			dir := filepath.Dir(t.ConfigFile)
			if !isSharedDir(dir, home, cfgDir, localData) {
				if _, err := os.Stat(dir); err == nil {
					found[t.ID] = true
					continue
				}
			}
		}
		if t.ThemeDir != "" {
			if !isSharedDir(t.ThemeDir, home, cfgDir, localData) {
				if _, err := os.Stat(t.ThemeDir); err == nil {
					found[t.ID] = true
					continue
				}
			}
			parent := filepath.Dir(t.ThemeDir)
			if !isSharedDir(parent, home, cfgDir, localData) {
				if _, err := os.Stat(parent); err == nil {
					found[t.ID] = true
					continue
				}
			}
		}
	}
	return found
}

func hasBinary(primary string, alts []string) bool {
	if primary != "" {
		if _, err := exec.LookPath(primary); err == nil {
			return true
		}
	}
	for _, alt := range alts {
		if alt != "" {
			if _, err := exec.LookPath(alt); err == nil {
				return true
			}
		}
	}
	return false
}

func isSharedConfigFile(path, home string) bool {
	clean := filepath.Clean(path)
	for _, name := range []string{".bashrc", ".zshrc", ".profile", ".bash_profile", ".gitconfig"} {
		if home != "" && clean == filepath.Join(home, name) {
			return true
		}
	}
	return false
}

func isSharedDir(dir, home, cfgDir, localData string) bool {
	clean := filepath.Clean(dir)
	if clean == "." || clean == string(filepath.Separator) {
		return true
	}
	for _, shared := range []string{home, cfgDir, localData, filepath.Join(cfgDir, "matiz")} {
		if shared != "" && clean == filepath.Clean(shared) {
			return true
		}
	}
	base := strings.ToLower(filepath.Base(clean))
	switch base {
	case "themes", "colors", "color-schemes", "extensions", "snippets", "styles", "config", ".config", "share", "applications", "matiz":
		return true
	}
	return false
}
