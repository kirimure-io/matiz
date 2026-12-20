package tools

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// HistoryFile representa um arquivo de histórico de comandos de um shell suportado.
type HistoryFile struct {
	Shell string
	Path  string
}

// FindHistoryFiles lista todos os arquivos de histórico existentes para os shells
// suportados pelo Matiz (bash, zsh, fish e powershell).
func FindHistoryFiles(home, configDir string) []HistoryFile {
	var candidates []HistoryFile

	if hf := os.Getenv("HISTFILE"); hf != "" {
		candidates = append(candidates, HistoryFile{Shell: "HISTFILE", Path: hf})
	}
	candidates = append(candidates, HistoryFile{
		Shell: "bash",
		Path:  filepath.Join(home, ".bash_history"),
	})
	if zdot := os.Getenv("ZDOTDIR"); zdot != "" {
		candidates = append(candidates, HistoryFile{
			Shell: "zsh",
			Path:  filepath.Join(zdot, ".zsh_history"),
		})
	}
	candidates = append(candidates, HistoryFile{
		Shell: "zsh",
		Path:  filepath.Join(home, ".zsh_history"),
	})

	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	candidates = append(candidates, HistoryFile{
		Shell: "fish",
		Path:  filepath.Join(dataHome, "fish", "fish_history"),
	})

	if runtime.GOOS == "windows" {
		candidates = append(candidates, HistoryFile{
			Shell: "powershell",
			Path:  filepath.Join(configDir, "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt"),
		})
	} else {
		candidates = append(candidates, HistoryFile{
			Shell: "powershell",
			Path:  filepath.Join(dataHome, "powershell", "PSReadLine", "ConsoleHost_history.txt"),
		})
	}

	seen := make(map[string]bool)
	var found []HistoryFile
	for _, c := range candidates {
		clean := filepath.Clean(c.Path)
		if seen[clean] {
			continue
		}
		if info, err := os.Stat(clean); err == nil && !info.IsDir() {
			seen[clean] = true
			found = append(found, HistoryFile{Shell: c.Shell, Path: clean})
		}
	}
	return found
}

// DetectFromHistory lê apenas os tokens iniciais de comando dos arquivos de histórico
// informados para ratificar quais ferramentas da lista foram efetivamente usadas.
// Nenhuma linha de comando é armazenada ou exibida.
func DetectFromHistory(list []Tool, files []HistoryFile) map[string]bool {
	binToID := make(map[string]string, len(list)*2)
	for _, t := range list {
		if t.Binary != "" {
			binToID[strings.ToLower(t.Binary)] = t.ID
		}
		for _, alt := range t.AltBinaries {
			if alt != "" {
				binToID[strings.ToLower(alt)] = t.ID
			}
		}
	}

	matched := make(map[string]bool)
	for _, hf := range files {
		scanHistoryFile(hf, binToID, matched)
	}
	return matched
}

func scanHistoryFile(hf HistoryFile, binToID map[string]string, matched map[string]bool) {
	f, err := os.Open(hf.Path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	// Alguns históricos têm linhas longas; limita a 256 KB por linha.
	sc.Buffer(make([]byte, 0, 64*1024), 256*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		cmd := extractHistoryCommand(hf.Shell, line)
		if cmd == "" {
			continue
		}
		if id, ok := binToID[strings.ToLower(cmd)]; ok {
			matched[id] = true
		}
	}
}

func extractHistoryCommand(shell, line string) string {
	switch shell {
	case "fish":
		if !strings.HasPrefix(line, "- cmd:") {
			return ""
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "- cmd:"))
	case "zsh":
		// Formato estendido do zsh: ": 1700000000:0;comando args"
		if strings.HasPrefix(line, ":") {
			if idx := strings.IndexByte(line, ';'); idx >= 0 {
				line = strings.TrimSpace(line[idx+1:])
			}
		}
	}
	fields := strings.Fields(line)
	for _, tok := range fields {
		// Ignora atribuições de variável (ex.: FOO=bar cmd) e wrappers comuns.
		if strings.Contains(tok, "=") && !strings.HasPrefix(tok, "/") {
			continue
		}
		if tok == "sudo" || tok == "env" || tok == "exec" || tok == "nohup" {
			continue
		}
		return filepath.Base(tok)
	}
	return ""
}
