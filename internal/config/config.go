// Package config gerencia ~/.config/matiz/{config.json,state.json,current}
// com escrita atômica e uma lista curada de cidades brasileiras e globais.
package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Location representa a localidade geográfica do usuário para o cálculo solar.
type Location struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Config representa ~/.config/matiz/config.json.
type Config struct {
	Location        Location `json:"location"`
	InstallMode     string   `json:"install_mode"` // "copy" ou "symlink"
	ThemesDir       string   `json:"themes_dir"`
	EditConfigs     bool     `json:"edit_configs"`
	Tools           []string `json:"tools"`
	NotifyHydration bool     `json:"notify_hydration"`
	OnSwitch        string   `json:"on_switch"`
	LogLevel        string   `json:"log_level,omitempty"` // "error", "warn", "info" (padrão), "debug"
}

// State representa ~/.config/matiz/state.json.
type State struct {
	LastApplied            string `json:"last_applied"`
	LastPeriodID           string `json:"last_period_id"`
	SkippedPeriod          string `json:"skipped_period"`
	ConfigHash             string `json:"config_hash,omitempty"`
	SyncPausedIndefinitely bool   `json:"sync_paused_indefinitely,omitempty"`
	SyncPausedUntil        string `json:"sync_paused_until,omitempty"` // RFC3339
}

// SyncPauseUntilTime interpreta SyncPausedUntil como time.Time (RFC3339).
func (s State) SyncPauseUntilTime() (time.Time, bool) {
	raw := strings.TrimSpace(s.SyncPausedUntil)
	if raw == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// IsSyncPaused informa se a sincronização automática está pausada em now.
func (s State) IsSyncPaused(now time.Time) bool {
	if s.SyncPausedIndefinitely {
		return true
	}
	if t, ok := s.SyncPauseUntilTime(); ok {
		return now.Before(t)
	}
	return false
}

// ConfigHash gera uma assinatura determinística da especificação desejada
// (versão do binário + configuração de ferramentas/modo), permitindo detectar
// alterações em config.json ou atualizações do Matiz para reconciliação.
func ConfigHash(version string, cfg Config) string {
	toolsCopy := append([]string(nil), cfg.Tools...)
	sort.Strings(toolsCopy)
	payload := fmt.Sprintf("%s|%s|%s|%t|%s",
		strings.TrimSpace(version),
		strings.TrimSpace(cfg.InstallMode),
		strings.TrimSpace(cfg.ThemesDir),
		cfg.EditConfigs,
		strings.Join(toolsCopy, ","),
	)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:8])
}

// DefaultConfig retorna valores padrão (Salvador, BA).
func DefaultConfig() Config {
	return Config{
		Location: Location{
			Name:      "Salvador, BA",
			Latitude:  -12.9714,
			Longitude: -38.5014,
		},
		InstallMode:     "copy",
		EditConfigs:     false,
		Tools:           []string{},
		NotifyHydration: true,
		LogLevel:        "info",
	}
}

// NormalizeLogLevel normaliza o nível de log ("error", "warn", "info", "debug").
// Valores vazios ou inválidos retornam "info".
func NormalizeLogLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "error", "warn", "info", "debug":
		return strings.ToLower(strings.TrimSpace(level))
	default:
		return "info"
	}
}

// LogLevelAllows retorna true se configured permitir mensagens de target.
func LogLevelAllows(configured, target string) bool {
	rank := map[string]int{
		"error": 0,
		"warn":  1,
		"info":  2,
		"debug": 3,
	}
	return rank[NormalizeLogLevel(configured)] >= rank[NormalizeLogLevel(target)]
}

// Dir retorna o diretório de configuração do usuário para o Matiz.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "matiz"), nil
}

// ConfigPath retorna o caminho de config.json.
func ConfigPath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// StatePath retorna o caminho de state.json.
func StatePath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "state.json"), nil
}

// CurrentPath retorna o caminho do arquivo texto simples com a variante ativa.
func CurrentPath() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "current"), nil
}

// Load carrega config.json ou retorna DefaultConfig se não existir.
func Load() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return DefaultConfig(), err
	}
	return LoadFrom(path)
}

// LoadFrom carrega uma configuração de um caminho específico.
func LoadFrom(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return DefaultConfig(), err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), fmt.Errorf("config inválido (%s): %w", path, err)
	}
	return cfg, nil
}

// Save grava config.json de forma atômica.
func Save(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveTo(path, cfg)
}

// SaveTo grava a configuração em path de forma atômica.
func SaveTo(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(data, '\n'))
}

// LoadState carrega state.json ou retorna vazio se não existir.
func LoadState() (State, error) {
	path, err := StatePath()
	if err != nil {
		return State{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return State{}, nil
		}
		return State{}, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return State{}, err
	}
	return st, nil
}

// SaveState grava state.json de forma atômica.
func SaveState(st State) error {
	path, err := StatePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, append(data, '\n'))
}

// ReadCurrent lê a variante gravada em ~/.config/matiz/current.
func ReadCurrent() string {
	path, err := CurrentPath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// WriteCurrent grava a variante ativa em ~/.config/matiz/current.
func WriteCurrent(variant string) error {
	path, err := CurrentPath()
	if err != nil {
		return err
	}
	return writeAtomic(path, []byte(strings.TrimSpace(variant)+"\n"))
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
