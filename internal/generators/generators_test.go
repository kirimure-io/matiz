package generators

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kirimure/matiz/internal/palette"
)

func TestBuildAllOutputsAndSyntax(t *testing.T) {
	p, err := palette.LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault() erro: %v", err)
	}
	tmp := t.TempDir()
	written, err := BuildAll(p, tmp)
	if err != nil {
		t.Fatalf("BuildAll() erro: %v", err)
	}
	if len(written) != 237 {
		t.Fatalf("esperado 237 arquivos, obtido %d", len(written))
	}

	for _, full := range written {
		data, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("erro ao ler %s: %v", full, err)
		}
		if len(data) == 0 {
			t.Fatalf("arquivo vazio: %s", full)
		}
		switch filepath.Ext(full) {
		case ".json", ".sublime-color-scheme":
			var obj map[string]any
			if err := json.Unmarshal(data, &obj); err != nil {
				t.Fatalf("JSON inválido em %s: %v", full, err)
			}
		case ".theme":
			// Kate usa JSON; btop usa formato próprio chave="valor".
			if strings.Contains(full, string(filepath.Separator)+"kate"+string(filepath.Separator)) {
				var obj map[string]any
				if err := json.Unmarshal(data, &obj); err != nil {
					t.Fatalf("JSON Kate inválido em %s: %v", full, err)
				}
			}
		case ".tmTheme", ".itermcolors", ".terminal", ".xccolortheme":
			var node struct {
				XMLName xml.Name
			}
			if err := xml.Unmarshal(data, &node); err != nil {
				t.Fatalf("XML plist inválido em %s: %v", full, err)
			}
			if node.XMLName.Local != "plist" {
				t.Fatalf("raiz XML inesperada em %s: %s", full, node.XMLName.Local)
			}
		case ".icls", ".xml":
			var node struct {
				XMLName xml.Name
			}
			if err := xml.Unmarshal(data, &node); err != nil {
				t.Fatalf("XML inválido em %s: %v", full, err)
			}
		}
	}

	indexBytes, err := os.ReadFile(filepath.Join(tmp, "docs", "index.html"))
	if err != nil {
		t.Fatalf("erro ao ler docs/index.html: %v", err)
	}
	indexHTML := string(indexBytes)
	for _, key := range palette.VariantOrder {
		if !strings.Contains(indexHTML, `data-v="`+key+`"`) {
			t.Fatalf("index.html não contém variante %s", key)
		}
	}
	if !strings.Contains(indexHTML, `href="ciencia.html"`) {
		t.Fatal("index.html não contém link para ciencia.html")
	}
	scienceBytes, err := os.ReadFile(filepath.Join(tmp, "docs", "ciencia.html"))
	if err != nil {
		t.Fatalf("erro ao ler docs/ciencia.html: %v", err)
	}
	if !strings.Contains(string(scienceBytes), `href="index.html"`) {
		t.Fatal("ciencia.html não contém link de retorno para index.html")
	}
}
