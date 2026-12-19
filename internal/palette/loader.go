// Package palette carrega e audita a fonte única de verdade (palette/matiz.toml).
package palette

import (
	"fmt"
	"os"

	"github.com/kirimure/matiz/internal/color"
	paletteassets "github.com/kirimure/matiz/palette"
)

// VariantOrder define a ordem circadiana canônica das 4 variantes.
var VariantOrder = []string{"alvorada", "dia", "entardecer", "noite"}

// AnchorOrder preserva uma ordem determinística para as 21 cores-mãe da kirimure.io.
var AnchorOrder = []string{
	"oceano-azul",
	"oceano-profundo",
	"oceano-claro",
	"oceano-brisa",
	"por-do-sol-farol",
	"por-do-sol-hover",
	"areia-fina",
	"areia-suave",
	"espuma-da-onda",
	"espuma-suave",
	"crista-da-onda",
	"renda",
	"noite-salvador",
	"noite-profunda",
	"noite-elevada",
	"entardecer-ondina",
	"chuva-em-salvador",
	"luz-da-lua",
	"brisa-cinza",
	"nevoa-marinha",
	"areia-noite",
}

// AccentOrder define a ordem canônica dos 8 destaques tropicais.
var AccentOrder = []string{
	"oceano",
	"lagoa",
	"coqueiro",
	"farol",
	"dende",
	"pitanga",
	"hibisco",
	"jacaranda",
}

// SemanticOrder preserva ordem estável para chaves semânticas.
var SemanticOrder = []string{
	"error", "warn", "info", "hint", "ok", "diff_add", "diff_change", "diff_delete",
}

// ANSIOrder define a ordem dos 16 slots ANSI (0..15).
var ANSIOrder = []string{
	"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white",
	"bright_black", "bright_red", "bright_green", "bright_yellow",
	"bright_blue", "bright_magenta", "bright_cyan", "bright_white",
}

// Variant representa uma das 4 variantes circadianas do Matiz.
type Variant struct {
	Key           string
	Label         string
	Subtitle      string
	TimeOfDay     string
	Appearance    string // "light" ou "dark"
	Description   string
	Surfaces      map[string]string
	Text          map[string]string
	UI            map[string]string
	Accents       map[string]string
	AccentsBright map[string]string
	Semantic      map[string]string
	ANSI          map[string]string
}

func (v *Variant) IsDark() bool        { return v.Appearance == "dark" }
func (v *Variant) PascalName() string  { return v.Label }
func (v *Variant) Slug() string        { return "matiz-" + v.Key }
func (v *Variant) DisplayName() string { return "Matiz " + v.Label }
func (v *Variant) BG() string          { return v.Surfaces["bg"] }
func (v *Variant) BGAlt() string       { return v.Surfaces["bg_alt"] }
func (v *Variant) BGElevated() string  { return v.Surfaces["bg_elevated"] }
func (v *Variant) BGHL() string        { return v.Surfaces["bg_hl"] }
func (v *Variant) BGVisual() string    { return v.Surfaces["bg_visual"] }
func (v *Variant) Border() string      { return v.Surfaces["border"] }
func (v *Variant) BorderAccent() string {
	return v.Surfaces["border_accent"]
}
func (v *Variant) FG() string         { return v.Text["fg"] }
func (v *Variant) FGMuted() string    { return v.Text["fg_muted"] }
func (v *Variant) FGSubtle() string   { return v.Text["fg_subtle"] }
func (v *Variant) FGBright() string   { return v.Text["fg_bright"] }
func (v *Variant) Cursor() string     { return v.Text["cursor"] }
func (v *Variant) CursorText() string { return v.Text["cursor_text"] }

// ANSIList retorna os 16 hexes ANSI em ordem 0..15.
func (v *Variant) ANSIList() []string {
	out := make([]string, len(ANSIOrder))
	for i, k := range ANSIOrder {
		out[i] = v.ANSI[k]
	}
	return out
}

// Slot representa um par ordenado chave/cor (para YAML Base16/Base24).
type Slot struct {
	Key   string
	Value string
}

// Base16Slots retorna o mapeamento ordenado Base16 (base00..base0F).
func (v *Variant) Base16Slots() []Slot {
	if v.IsDark() {
		return []Slot{
			{"base00", v.BG()},
			{"base01", v.BGAlt()},
			{"base02", v.BGVisual()},
			{"base03", v.FGSubtle()},
			{"base04", v.FGMuted()},
			{"base05", v.FG()},
			{"base06", v.ANSI["white"]},
			{"base07", v.FGBright()},
			{"base08", v.Accents["pitanga"]},
			{"base09", v.Accents["dende"]},
			{"base0A", v.Accents["farol"]},
			{"base0B", v.Accents["coqueiro"]},
			{"base0C", v.Accents["lagoa"]},
			{"base0D", v.Accents["oceano"]},
			{"base0E", v.Accents["jacaranda"]},
			{"base0F", v.Accents["hibisco"]},
		}
	}
	return []Slot{
		{"base00", v.BG()},
		{"base01", v.BGAlt()},
		{"base02", v.BGHL()},
		{"base03", v.FGSubtle()},
		{"base04", v.FGMuted()},
		{"base05", v.FG()},
		{"base06", v.FGBright()},
		{"base07", v.BGElevated()},
		{"base08", v.Accents["pitanga"]},
		{"base09", v.Accents["dende"]},
		{"base0A", v.Accents["farol"]},
		{"base0B", v.Accents["coqueiro"]},
		{"base0C", v.Accents["lagoa"]},
		{"base0D", v.Accents["oceano"]},
		{"base0E", v.Accents["jacaranda"]},
		{"base0F", v.Accents["hibisco"]},
	}
}

// Base24Slots estende Base16 com base10..base17.
func (v *Variant) Base24Slots() []Slot {
	b24 := v.Base16Slots()
	b11 := v.ANSI["black"]
	if !v.IsDark() {
		b11 = v.BGElevated()
	}
	return append(b24,
		Slot{"base10", v.ANSI["black"]},
		Slot{"base11", b11},
		Slot{"base12", v.AccentsBright["pitanga"]},
		Slot{"base13", v.AccentsBright["farol"]},
		Slot{"base14", v.AccentsBright["coqueiro"]},
		Slot{"base15", v.AccentsBright["lagoa"]},
		Slot{"base16", v.AccentsBright["oceano"]},
		Slot{"base17", v.AccentsBright["jacaranda"]},
	)
}

// Palette agrega metadados, cores-mãe e as 4 variantes.
type Palette struct {
	Meta     map[string]string
	Anchors  map[string]string
	Variants map[string]*Variant
}

// OrderedVariants retorna as 4 variantes na ordem circadiana canônica.
func (p *Palette) OrderedVariants() []*Variant {
	out := make([]*Variant, 0, len(VariantOrder))
	for _, k := range VariantOrder {
		out = append(out, p.Variants[k])
	}
	return out
}

func normMap(src map[string]string, section string) (map[string]string, error) {
	if len(src) == 0 {
		return nil, fmt.Errorf("seção ausente ou vazia: [%s]", section)
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		h, err := color.NormalizeHex(v)
		if err != nil {
			return nil, fmt.Errorf("seção [%s].%s: %w", section, k, err)
		}
		dst[k] = h
	}
	return dst, nil
}

// LoadFromBytes analisa o conteúdo TOML e valida as cores.
func LoadFromBytes(data []byte) (*Palette, error) {
	secs, err := parseTOML(data)
	if err != nil {
		return nil, err
	}
	meta := secs["meta"]
	if len(meta) == 0 {
		return nil, fmt.Errorf("seção [meta] ausente")
	}
	anchors, err := normMap(secs["anchors"], "anchors")
	if err != nil {
		return nil, err
	}
	variants := make(map[string]*Variant, len(VariantOrder))
	for _, key := range VariantOrder {
		base := "variants." + key
		hdr := secs[base]
		if len(hdr) == 0 {
			return nil, fmt.Errorf("seção [%s] ausente", base)
		}
		surfaces, err := normMap(secs[base+".surfaces"], base+".surfaces")
		if err != nil {
			return nil, err
		}
		text, err := normMap(secs[base+".text"], base+".text")
		if err != nil {
			return nil, err
		}
		ui, err := normMap(secs[base+".ui"], base+".ui")
		if err != nil {
			return nil, err
		}
		accents, err := normMap(secs[base+".accents"], base+".accents")
		if err != nil {
			return nil, err
		}
		accentsBright, err := normMap(secs[base+".accents_bright"], base+".accents_bright")
		if err != nil {
			return nil, err
		}
		semantic, err := normMap(secs[base+".semantic"], base+".semantic")
		if err != nil {
			return nil, err
		}
		ansi, err := normMap(secs[base+".ansi"], base+".ansi")
		if err != nil {
			return nil, err
		}
		variants[key] = &Variant{
			Key:           key,
			Label:         hdr["label"],
			Subtitle:      hdr["subtitle"],
			TimeOfDay:     hdr["time_of_day"],
			Appearance:    hdr["appearance"],
			Description:   hdr["description"],
			Surfaces:      surfaces,
			Text:          text,
			UI:            ui,
			Accents:       accents,
			AccentsBright: accentsBright,
			Semantic:      semantic,
			ANSI:          ansi,
		}
	}
	return &Palette{
		Meta:     meta,
		Anchors:  anchors,
		Variants: variants,
	}, nil
}

// LoadDefault carrega o palette/matiz.toml embutido no binário.
func LoadDefault() (*Palette, error) {
	return LoadFromBytes(paletteassets.MatizTOML)
}

// LoadFromFile carrega uma paleta a partir de um arquivo no disco.
func LoadFromFile(path string) (*Palette, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return LoadFromBytes(data)
}
