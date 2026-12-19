// Package generators gera todos os 76 arquivos de tema, tokens e vitrine HTML.
package generators

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kirimure/matiz/internal/palette"
)

// GeneratedFile representa um arquivo gerado em memória (caminho relativo à raiz de saída).
type GeneratedFile struct {
	RelPath    string
	Content    string
	Executable bool
}

func makeFile(relPath, content string, exec bool) GeneratedFile {
	return GeneratedFile{
		RelPath:    filepath.ToSlash(relPath),
		Content:    strings.TrimRight(content, "\n") + "\n",
		Executable: exec,
	}
}

// GenerateAllFiles retorna todos os 237 arquivos gerados em memória.
func GenerateAllFiles(p *palette.Palette) ([]GeneratedFile, error) {
	var files []GeneratedFile
	files = append(files, generateTerminals(p)...)
	ed, err := generateEditors(p)
	if err != nil {
		return nil, err
	}
	files = append(files, ed...)
	files = append(files, generateCLI(p)...)
	w, err := generateWeb(p)
	if err != nil {
		return nil, err
	}
	files = append(files, w...)
	w1, err := generateTerminalsAndShells(p)
	if err != nil {
		return nil, err
	}
	files = append(files, w1...)
	w2, err := generateIDEs(p)
	if err != nil {
		return nil, err
	}
	files = append(files, w2...)
	w3, err := generateDesktopAndApps(p)
	if err != nil {
		return nil, err
	}
	files = append(files, w3...)
	w4, err := generateMessaging(p)
	if err != nil {
		return nil, err
	}
	files = append(files, w4...)
	return files, nil
}

// Export devolve o conteúdo gerado para um formato e variante específicos,
// facilitando scripts e integrações da comunidade (`matiz export`).
func Export(p *palette.Palette, format, variantKey string) (string, error) {
	if _, ok := p.Variants[variantKey]; !ok {
		return "", fmt.Errorf("variante inválida: %q (use alvorada, dia, entardecer ou noite)", variantKey)
	}
	format = strings.ToLower(strings.TrimSpace(format))
	files, err := GenerateAllFiles(p)
	if err != nil {
		return "", err
	}
	v := p.Variants[variantKey]
	pascal := strings.ToLower(v.PascalName())
	for _, f := range files {
		rel := strings.ToLower(f.RelPath)
		parts := strings.Split(rel, "/")
		// Casa por nome do diretório de ferramenta (ex.: "themes/cli/btop/..." ou "themes/editors/kate/...").
		hasFormat := false
		for _, seg := range parts {
			if seg == format {
				hasFormat = true
				break
			}
		}
		if hasFormat && (strings.Contains(rel, "-"+variantKey) || strings.Contains(rel, "_"+variantKey) || strings.Contains(rel, "matiz"+pascal)) {
			return f.Content, nil
		}
	}
	// Formatos globais (single-file com as 4 variantes) ou sem variante no nome.
	for _, f := range files {
		rel := strings.ToLower(f.RelPath)
		for _, seg := range strings.Split(rel, "/") {
			if seg == format {
				return f.Content, nil
			}
		}
	}
	return "", fmt.Errorf("formato não encontrado: %q", format)
}

// BuildThemeMap retorna um mapa caminho-relativo -> conteúdo (ex.: "terminals/ghostty/matiz-noite")
// para uso pelo instalador embutido sem depender da pasta themes/ no disco.
func BuildThemeMap(p *palette.Palette) (map[string]GeneratedFile, error) {
	files, err := GenerateAllFiles(p)
	if err != nil {
		return nil, err
	}
	out := make(map[string]GeneratedFile, len(files))
	for _, f := range files {
		if strings.HasPrefix(f.RelPath, "themes/") {
			key := strings.TrimPrefix(f.RelPath, "themes/")
			out[key] = f
		}
	}
	return out, nil
}

// BuildAll grava todos os 76 arquivos em outRoot (themes/ e docs/).
func BuildAll(p *palette.Palette, outRoot string) ([]string, error) {
	files, err := GenerateAllFiles(p)
	if err != nil {
		return nil, err
	}
	written := make([]string, 0, len(files))
	for _, f := range files {
		fullPath := filepath.Join(outRoot, filepath.FromSlash(f.RelPath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return nil, fmt.Errorf("criar diretório para %s: %w", f.RelPath, err)
		}
		mode := os.FileMode(0o644)
		if f.Executable {
			mode = 0o755
		}
		if err := os.WriteFile(fullPath, []byte(f.Content), mode); err != nil {
			return nil, fmt.Errorf("gravar %s: %w", f.RelPath, err)
		}
		written = append(written, fullPath)
	}
	return written, nil
}
