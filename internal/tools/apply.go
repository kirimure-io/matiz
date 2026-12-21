package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kirimure/matiz/internal/generators"
	"github.com/kirimure/matiz/internal/palette"
)

const (
	blockStartSuffix = ">>> matiz >>>"
	blockEndSuffix   = "<<< matiz <<<"
)

// Options controla a instalação ou desinstalação.
type Options struct {
	Mode        string // "copy" ou "symlink"
	ThemesDir   string // usado apenas no modo symlink
	EditConfigs bool
	DryRun      bool
	Variant     string // variante inicial a ativar nos blocos
}

// Report resume as ações executadas (ou planejadas em --dry-run).
type Report struct {
	Actions []string
	Hints   []string
}

func (r *Report) log(format string, args ...any) {
	r.Actions = append(r.Actions, fmt.Sprintf(format, args...))
}

// Install instala as 4 variantes para as ferramentas selecionadas.
func Install(p *palette.Palette, selected []Tool, opts Options) (*Report, error) {
	rep := &Report{}
	var themeMap map[string]generators.GeneratedFile
	if opts.Mode != "symlink" {
		var err error
		themeMap, err = generators.BuildThemeMap(p)
		if err != nil {
			return nil, err
		}
	}
	active := opts.Variant
	if !ValidVariant(active) {
		active = "noite"
	}

	for _, t := range selected {
		if err := installTool(t, themeMap, opts, rep); err != nil {
			return rep, fmt.Errorf("%s: %w", t.Name, err)
		}
		if opts.EditConfigs && t.SupportsBlock && t.ConfigFile != "" && t.BlockFn != nil {
			block := t.BlockFn(active, t.ThemeDir)
			if err := UpsertBlock(t.ConfigFile, t.CommentPrefix, block, opts.DryRun, rep); err != nil {
				return rep, fmt.Errorf("%s (config): %w", t.Name, err)
			}
		} else if opts.EditConfigs && isManagedConfig(t.ID) {
			if err := applyManagedConfig(t, active, opts.DryRun, rep); err != nil {
				return rep, fmt.Errorf("%s (config): %w", t.Name, err)
			}
		} else if t.HintFn != nil {
			rep.Hints = append(rep.Hints, fmt.Sprintf("[%s]\n%s", t.Name, t.HintFn(active, t.ThemeDir)))
		}
	}
	return rep, nil
}

func installTool(t Tool, themeMap map[string]generators.GeneratedFile, opts Options, rep *Report) error {
	// Casos de diretório multi-arquivo: neovim e vscode.
	if t.ID == "neovim" || t.ID == "vscode" {
		prefix := "editors/" + t.ID + "/"
		if opts.Mode == "symlink" && opts.ThemesDir != "" {
			if t.ID == "vscode" {
				src := filepath.Join(opts.ThemesDir, "editors", "vscode")
				return makeSymlink(src, t.ThemeDir, opts.DryRun, rep)
			}
			// Neovim: cria symlinks de colors/ e lua/matiz/ sem sobrescrever init.lua
			for _, sub := range []string{
				filepath.Join("lua", "matiz"),
				filepath.Join("colors", "matiz-alvorada.lua"),
				filepath.Join("colors", "matiz-dia.lua"),
				filepath.Join("colors", "matiz-entardecer.lua"),
				filepath.Join("colors", "matiz-noite.lua"),
			} {
				if err := makeSymlink(filepath.Join(opts.ThemesDir, "editors", "neovim", sub), filepath.Join(t.ThemeDir, sub), opts.DryRun, rep); err != nil {
					return err
				}
			}
			return nil
		}
		for rel, f := range themeMap {
			if strings.HasPrefix(rel, prefix) {
				sub := strings.TrimPrefix(rel, prefix)
				dst := filepath.Join(t.ThemeDir, filepath.FromSlash(sub))
				if err := writeFile(dst, []byte(f.Content), f.Executable, opts.DryRun, rep); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if t.ThemeFiles == nil {
		return nil
	}
	seen := make(map[string]bool)
	for _, v := range palette.VariantOrder {
		rel := t.ThemeFiles(v)
		if seen[rel] {
			continue
		}
		seen[rel] = true
		dst := filepath.Join(t.ThemeDir, filepath.Base(filepath.FromSlash(rel)))
		if opts.Mode == "symlink" && opts.ThemesDir != "" {
			src := filepath.Join(opts.ThemesDir, filepath.FromSlash(rel))
			if err := makeSymlink(src, dst, opts.DryRun, rep); err != nil {
				return err
			}
			continue
		}
		f, ok := themeMap[rel]
		if !ok {
			return fmt.Errorf("arquivo de tema ausente: %s", rel)
		}
		if err := writeFile(dst, []byte(f.Content), f.Executable, opts.DryRun, rep); err != nil {
			return err
		}
	}
	return nil
}

// SwitchVariant atualiza apenas os blocos demarcados das ferramentas selecionadas.
func SwitchVariant(selected []Tool, variant string, dryRun bool) (*Report, error) {
	if !ValidVariant(variant) {
		return nil, fmt.Errorf("variante inválida: %q (use alvorada, dia, entardecer ou noite)", variant)
	}
	rep := &Report{}
	for _, t := range selected {
		if isManagedConfig(t.ID) {
			if err := applyManagedConfig(t, variant, dryRun, rep); err != nil {
				return rep, fmt.Errorf("%s: %w", t.Name, err)
			}
			continue
		}
		if !t.SupportsBlock || t.ConfigFile == "" || t.BlockFn == nil {
			continue
		}
		block := t.BlockFn(variant, t.ThemeDir)
		if err := UpsertBlock(t.ConfigFile, t.CommentPrefix, block, dryRun, rep); err != nil {
			return rep, fmt.Errorf("%s: %w", t.Name, err)
		}
	}
	return rep, nil
}

// Uninstall remove blocos demarcados e arquivos de tema instalados (mantendo backups .bak).
func Uninstall(selected []Tool, dryRun bool) (*Report, error) {
	rep := &Report{}
	for _, t := range selected {
		if isManagedConfig(t.ID) {
			if err := removeManagedConfig(t, dryRun, rep); err != nil {
				return rep, fmt.Errorf("%s (config): %w", t.Name, err)
			}
		} else if t.SupportsBlock && t.ConfigFile != "" {
			if err := RemoveBlock(t.ConfigFile, t.CommentPrefix, dryRun, rep); err != nil {
				return rep, fmt.Errorf("%s (config): %w", t.Name, err)
			}
		}
		if t.ID == "vscode" {
			removePath(t.ThemeDir, dryRun, rep)
			continue
		}
		if t.ID == "neovim" {
			removePath(filepath.Join(t.ThemeDir, "lua", "matiz"), dryRun, rep)
			for _, v := range palette.VariantOrder {
				removePath(filepath.Join(t.ThemeDir, "colors", "matiz-"+v+".lua"), dryRun, rep)
			}
			continue
		}
		if t.ThemeFiles == nil {
			continue
		}
		seen := make(map[string]bool)
		for _, v := range palette.VariantOrder {
			rel := t.ThemeFiles(v)
			if seen[rel] {
				continue
			}
			seen[rel] = true
			removePath(filepath.Join(t.ThemeDir, filepath.Base(filepath.FromSlash(rel))), dryRun, rep)
		}
	}
	return rep, nil
}

// UpsertBlock insere ou substitui de forma idempotente o bloco demarcado em path,
// criando um backup path.bak na primeira edição.
func UpsertBlock(path, commentPrefix, content string, dryRun bool, rep *Report) error {
	if commentPrefix == "" {
		commentPrefix = "#"
	}
	startMarker := commentPrefix + " " + blockStartSuffix
	endMarker := commentPrefix + " " + blockEndSuffix
	block := startMarker + "\n" + strings.TrimRight(content, "\n") + "\n" + endMarker + "\n"

	existingBytes, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	existed := err == nil
	existing := string(existingBytes)

	var updated string
	startIdx := strings.Index(existing, startMarker)
	endIdx := strings.Index(existing, endMarker)
	if startIdx >= 0 && endIdx > startIdx {
		afterEnd := endIdx + len(endMarker)
		if afterEnd < len(existing) && existing[afterEnd] == '\n' {
			afterEnd++
		}
		updated = existing[:startIdx] + block + existing[afterEnd:]
	} else {
		if len(existing) > 0 && !strings.HasSuffix(existing, "\n") {
			existing += "\n"
		}
		if len(existing) > 0 {
			existing += "\n"
		}
		updated = existing + block
	}

	if updated == string(existingBytes) {
		rep.log("inalterado: %s", path)
		return nil
	}
	if dryRun {
		if existed {
			rep.log("[dry-run] atualizaria bloco em %s (backup .bak se ainda não existir)", path)
		} else {
			rep.log("[dry-run] criaria %s com bloco matiz", path)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if existed {
		bak := path + ".bak"
		if _, err := os.Stat(bak); os.IsNotExist(err) {
			if err := os.WriteFile(bak, existingBytes, 0o644); err != nil {
				return fmt.Errorf("backup %s: %w", bak, err)
			}
			rep.log("backup criado: %s", bak)
		}
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return err
	}
	rep.log("config atualizada: %s", path)
	return nil
}

// RemoveBlock remove o bloco demarcado do arquivo, se presente.
func RemoveBlock(path, commentPrefix string, dryRun bool, rep *Report) error {
	if commentPrefix == "" {
		commentPrefix = "#"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	existing := string(data)
	startMarker := commentPrefix + " " + blockStartSuffix
	endMarker := commentPrefix + " " + blockEndSuffix
	startIdx := strings.Index(existing, startMarker)
	endIdx := strings.Index(existing, endMarker)
	if startIdx < 0 || endIdx <= startIdx {
		return nil
	}
	afterEnd := endIdx + len(endMarker)
	for afterEnd < len(existing) && existing[afterEnd] == '\n' {
		afterEnd++
	}
	before := strings.TrimRight(existing[:startIdx], "\n")
	after := existing[afterEnd:]
	var updated string
	if before != "" && after != "" {
		updated = before + "\n\n" + after
	} else if before != "" {
		updated = before + "\n"
	} else {
		updated = after
	}
	if dryRun {
		rep.log("[dry-run] removeria bloco matiz de %s", path)
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return err
	}
	rep.log("bloco removido: %s", path)
	return nil
}

func writeFile(dst string, data []byte, exec bool, dryRun bool, rep *Report) error {
	if dryRun {
		rep.log("[dry-run] copiaria %s", dst)
		return nil
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("diretório de destino inacessível ou symlink quebrado (%s): %w", dir, err)
	}
	// Se dst já existir como symlink (inclusive quebrado), remove antes de copiar
	// para evitar erro "no such file or directory" ou escrita no alvo errado.
	if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(dst); err != nil {
			return err
		}
	}
	mode := os.FileMode(0o644)
	if exec {
		mode = 0o755
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return err
	}
	rep.log("copiado: %s", dst)
	return nil
}

func makeSymlink(src, dst string, dryRun bool, rep *Report) error {
	if dryRun {
		rep.log("[dry-run] criaria symlink %s -> %s", dst, src)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	_ = os.RemoveAll(dst)
	if err := os.Symlink(src, dst); err != nil {
		return err
	}
	rep.log("symlink: %s -> %s", dst, src)
	return nil
}

func removePath(path string, dryRun bool, rep *Report) {
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return
	}
	if dryRun {
		rep.log("[dry-run] removeria %s", path)
		return
	}
	if err := os.RemoveAll(path); err == nil {
		rep.log("removido: %s", path)
	}
}

func isManagedConfig(id string) bool {
	return id == "agy" || id == "eza"
}

func applyManagedConfig(t Tool, variant string, dryRun bool, rep *Report) error {
	if t.ConfigFile == "" {
		return nil
	}
	switch t.ID {
	case "agy":
		return applyAgyConfig(t.ConfigFile, "Matiz "+pascal(variant), dryRun, rep)
	case "eza":
		target := filepath.Join(t.ThemeDir, "matiz-"+variant+".yml")
		return applyEzaConfig(t.ConfigFile, target, dryRun, rep)
	default:
		return nil
	}
}

func removeManagedConfig(t Tool, dryRun bool, rep *Report) error {
	if t.ConfigFile == "" {
		return nil
	}
	switch t.ID {
	case "agy":
		return removeAgyConfig(t.ConfigFile, dryRun, rep)
	case "eza":
		return removeEzaConfig(t.ConfigFile, t.ThemeDir, dryRun, rep)
	default:
		return nil
	}
}

func applyAgyConfig(path, scheme string, dryRun bool, rep *Report) error {
	data := map[string]any{}
	existingBytes, err := os.ReadFile(path)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if existed && len(strings.TrimSpace(string(existingBytes))) > 0 {
		if err := json.Unmarshal(existingBytes, &data); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", path, err)
		}
	}
	if cur, ok := data["colorScheme"].(string); ok && cur == scheme {
		rep.log("inalterado: %s", path)
		return nil
	}
	if dryRun {
		if existed {
			rep.log("[dry-run] atualizaria colorScheme para %q em %s (backup .bak se ainda não existir)", scheme, path)
		} else {
			rep.log("[dry-run] criaria %s com colorScheme=%q", path, scheme)
		}
		return nil
	}
	data["colorScheme"] = scheme
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if existed {
		bak := path + ".bak"
		if _, err := os.Stat(bak); os.IsNotExist(err) {
			if err := os.WriteFile(bak, existingBytes, 0o644); err != nil {
				return fmt.Errorf("backup %s: %w", bak, err)
			}
			rep.log("backup criado: %s", bak)
		}
	}
	if err := os.WriteFile(path, encoded, 0o644); err != nil {
		return err
	}
	rep.log("config atualizada: %s (colorScheme=%s)", path, scheme)
	return nil
}

func removeAgyConfig(path string, dryRun bool, rep *Report) error {
	existingBytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data := map[string]any{}
	if err := json.Unmarshal(existingBytes, &data); err != nil {
		return fmt.Errorf("JSON inválido em %s: %w", path, err)
	}
	cur, ok := data["colorScheme"].(string)
	if !ok || !strings.HasPrefix(cur, "Matiz ") {
		return nil
	}
	if dryRun {
		rep.log("[dry-run] removeria colorScheme de %s", path)
		return nil
	}
	delete(data, "colorScheme")
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(path, encoded, 0o644); err != nil {
		return err
	}
	rep.log("colorScheme removido: %s", path)
	return nil
}

func applyEzaConfig(path, target string, dryRun bool, rep *Report) error {
	fi, err := os.Lstat(path)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if runtime.GOOS == "windows" {
		srcBytes, err := os.ReadFile(target)
		if err != nil {
			return err
		}
		if exists && fi.Mode().IsRegular() {
			cur, _ := os.ReadFile(path)
			if string(cur) == string(srcBytes) {
				rep.log("inalterado: %s", path)
				return nil
			}
		}
		if dryRun {
			rep.log("[dry-run] copiaria %s para %s (backup .bak se ainda não existir)", target, path)
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if exists && fi.Mode().IsRegular() {
			if err := backupOnce(path, rep); err != nil {
				return err
			}
		}
		if err := os.WriteFile(path, srcBytes, 0o644); err != nil {
			return err
		}
		rep.log("config atualizada: %s", path)
		return nil
	}
	if exists && fi.Mode()&os.ModeSymlink != 0 {
		if link, err := os.Readlink(path); err == nil && filepath.Clean(link) == filepath.Clean(target) {
			rep.log("inalterado: %s", path)
			return nil
		}
	}
	if dryRun {
		if exists && fi.Mode().IsRegular() {
			rep.log("[dry-run] faria backup de %s e criaria symlink -> %s", path, target)
		} else {
			rep.log("[dry-run] criaria symlink %s -> %s", path, target)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if exists && fi.Mode().IsRegular() {
		if err := backupOnce(path, rep); err != nil {
			return err
		}
	}
	if exists {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	if err := os.Symlink(target, path); err != nil {
		return err
	}
	rep.log("symlink: %s -> %s", path, target)
	return nil
}

func removeEzaConfig(path, themeDir string, dryRun bool, rep *Report) error {
	fi, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	managed := false
	if fi.Mode()&os.ModeSymlink != 0 {
		if link, err := os.Readlink(path); err == nil {
			cleanLink := filepath.Clean(link)
			cleanDir := filepath.Clean(themeDir) + string(filepath.Separator)
			if strings.HasPrefix(cleanLink, cleanDir) {
				managed = true
			}
		}
	} else if fi.Mode().IsRegular() {
		if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), "Matiz ") {
			managed = true
		}
	}
	if !managed {
		return nil
	}
	if dryRun {
		rep.log("[dry-run] removeria %s", path)
		return nil
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	rep.log("removido: %s", path)
	return nil
}

func backupOnce(path string, rep *Report) error {
	bak := path + ".bak"
	if _, err := os.Stat(bak); !os.IsNotExist(err) {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(bak, data, 0o644); err != nil {
		return fmt.Errorf("backup %s: %w", bak, err)
	}
	rep.log("backup criado: %s", bak)
	return nil
}
