package palette

import (
	"fmt"
	"strings"
)

// parseTOML implementa um parser minimalista (stdlib pura) suficiente para
// palette/matiz.toml: tabelas [a.b.c], pares chave = "valor" e comentários #.
func parseTOML(data []byte) (map[string]map[string]string, error) {
	sections := make(map[string]map[string]string)
	current := ""
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(stripTOMLComment(raw))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, fmt.Errorf("linha %d: seção TOML vazia", lineNo)
			}
			current = name
			if _, ok := sections[current]; !ok {
				sections[current] = make(map[string]string)
			}
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return nil, fmt.Errorf("linha %d: esperado 'chave = \"valor\"', encontrado %q", lineNo, line)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		} else {
			return nil, fmt.Errorf("linha %d: valor deve estar entre aspas duplas: %q", lineNo, val)
		}
		if _, ok := sections[current]; !ok {
			sections[current] = make(map[string]string)
		}
		sections[current][key] = val
	}
	return sections, nil
}

func stripTOMLComment(line string) string {
	inQuotes := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			inQuotes = !inQuotes
		} else if c == '#' && !inQuotes {
			return line[:i]
		}
	}
	return line
}
