package tools

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Detect identifica quais ferramentas estão instaladas no sistema.
// Só deve ser chamada após consentimento explícito do usuário.
func Detect(list []Tool) map[string]bool {
	found := make(map[string]bool, len(list))
	for _, t := range list {
		if t.Binary != "" {
			if _, err := exec.LookPath(t.Binary); err == nil {
				found[t.ID] = true
				continue
			}
		}
		if t.ConfigFile != "" {
			if _, err := os.Stat(filepath.Dir(t.ConfigFile)); err == nil {
				found[t.ID] = true
				continue
			}
		}
		if t.ThemeDir != "" {
			if _, err := os.Stat(filepath.Dir(t.ThemeDir)); err == nil && t.ID != "konsole" {
				// Apenas marca por existência direta da pasta da ferramenta quando há binário conhecido
				continue
			}
		}
	}
	return found
}
