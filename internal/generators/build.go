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

// GenerateAllFiles retorna todos os 76 arquivos gerados em memória.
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
	return files, nil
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
