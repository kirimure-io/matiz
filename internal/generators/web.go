package generators

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/kirimure/matiz/internal/color"
	"github.com/kirimure/matiz/internal/palette"
)

func variantCSSVars(v *palette.Variant) []string {
	lines := []string{
		fmt.Sprintf("  --ps-bg: %s;", v.BG()),
		fmt.Sprintf("  --ps-bg-alt: %s;", v.BGAlt()),
		fmt.Sprintf("  --ps-bg-elevated: %s;", v.BGElevated()),
		fmt.Sprintf("  --ps-bg-hl: %s;", v.BGHL()),
		fmt.Sprintf("  --ps-bg-visual: %s;", v.BGVisual()),
		fmt.Sprintf("  --ps-border: %s;", v.Border()),
		fmt.Sprintf("  --ps-border-accent: %s;", v.BorderAccent()),
		fmt.Sprintf("  --ps-fg: %s;", v.FG()),
		fmt.Sprintf("  --ps-fg-muted: %s;", v.FGMuted()),
		fmt.Sprintf("  --ps-fg-subtle: %s;", v.FGSubtle()),
		fmt.Sprintf("  --ps-fg-bright: %s;", v.FGBright()),
		fmt.Sprintf("  --ps-cursor: %s;", v.Cursor()),
		fmt.Sprintf("  --ps-cursor-text: %s;", v.CursorText()),
		fmt.Sprintf("  --ps-accent: %s;", v.UI["accent"]),
		fmt.Sprintf("  --ps-accent-warm: %s;", v.UI["accent_warm"]),
	}
	for _, name := range palette.AccentOrder {
		lines = append(lines,
			fmt.Sprintf("  --ps-%s: %s;", name, v.Accents[name]),
			fmt.Sprintf("  --ps-%s-bright: %s;", name, v.AccentsBright[name]),
		)
	}
	for _, k := range palette.SemanticOrder {
		lines = append(lines, fmt.Sprintf("  --ps-%s: %s;", strings.ReplaceAll(k, "_", "-"), v.Semantic[k]))
	}
	return lines
}

func css(p *palette.Palette) string {
	lines := []string{
		"/* ==========================================================================",
		"   MATIZ — Variáveis CSS (4 Variantes Circadianas)",
		"   Origem: https://kirimure.io | https://matiz.kirimure.io",
		"   ========================================================================== */",
		"",
		":root {",
		"  /* Âncoras literais de kirimure.io */",
	}
	for _, k := range palette.AnchorOrder {
		lines = append(lines, fmt.Sprintf("  --kirimure-%s: %s;", k, p.Anchors[k]))
	}
	lines = append(lines, "", "  /* Tokens semânticos padrão (Dia) */")
	lines = append(lines, variantCSSVars(p.Variants["dia"])...)
	lines = append(lines, "}", "", "@media (prefers-color-scheme: dark) {", "  :root:not([data-theme]) {")
	for _, l := range variantCSSVars(p.Variants["noite"]) {
		lines = append(lines, "  "+l)
	}
	lines = append(lines, "  }", "}")
	for _, v := range p.OrderedVariants() {
		lines = append(lines, "", fmt.Sprintf(`[data-theme="%s"] {`, v.Key), fmt.Sprintf("  color-scheme: %s;", v.Appearance))
		lines = append(lines, variantCSSVars(v)...)
		lines = append(lines, "}")
	}
	return strings.Join(lines, "\n")
}

func tailwindV4(p *palette.Palette) string {
	lines := []string{
		"/* Matiz — Tokens @theme para Tailwind CSS v4 */",
		"@theme {",
		"  /* Âncoras originais de kirimure.io */",
	}
	for _, k := range palette.AnchorOrder {
		lines = append(lines, fmt.Sprintf("  --color-salvador-%s: %s;", k, p.Anchors[k]))
	}
	for _, v := range p.OrderedVariants() {
		lines = append(lines, "",
			fmt.Sprintf("  /* %s (%s) */", v.DisplayName(), v.TimeOfDay),
			fmt.Sprintf("  --color-%s-bg: %s;", v.Key, v.BG()),
			fmt.Sprintf("  --color-%s-bg-alt: %s;", v.Key, v.BGAlt()),
			fmt.Sprintf("  --color-%s-fg: %s;", v.Key, v.FG()),
			fmt.Sprintf("  --color-%s-fg-muted: %s;", v.Key, v.FGMuted()),
		)
		for _, name := range palette.AccentOrder {
			lines = append(lines, fmt.Sprintf("  --color-%s-%s: %s;", v.Key, name, v.Accents[name]))
		}
	}
	lines = append(lines, "}")
	return strings.Join(lines, "\n")
}

func dtcgTokens(p *palette.Palette) map[string]any {
	anchors := make(map[string]any, len(p.Anchors))
	for k, val := range p.Anchors {
		anchors[k] = map[string]string{"$value": val, "$type": "color"}
	}
	colorGroup := func(m map[string]string) map[string]any {
		out := make(map[string]any, len(m))
		for k, val := range m {
			out[k] = map[string]string{"$value": val, "$type": "color"}
		}
		return out
	}
	variants := make(map[string]any, len(p.Variants))
	for _, v := range p.OrderedVariants() {
		variants[v.Key] = map[string]any{
			"$description":   fmt.Sprintf("%s (%s)", v.Subtitle, v.TimeOfDay),
			"appearance":     v.Appearance,
			"surfaces":       colorGroup(v.Surfaces),
			"text":           colorGroup(v.Text),
			"accents":        colorGroup(v.Accents),
			"accents_bright": colorGroup(v.AccentsBright),
			"semantic":       colorGroup(v.Semantic),
			"ansi":           colorGroup(v.ANSI),
		}
	}
	return map[string]any{
		"$description": p.Meta["description"],
		"anchors":      anchors,
		"variants":     variants,
	}
}

func baseYAML(v *palette.Variant, system string) string {
	slots := v.Base16Slots()
	if system == "base24" {
		slots = v.Base24Slots()
	}
	lines := []string{
		fmt.Sprintf(`system: "%s"`, system),
		fmt.Sprintf(`name: "%s"`, v.DisplayName()),
		`author: "kirimure.io"`,
		fmt.Sprintf(`variant: "%s"`, v.Appearance),
		"palette:",
	}
	for _, s := range slots {
		lines = append(lines, fmt.Sprintf(`  %s: "%s"`, s.Key, color.HexNoHash(s.Value)))
	}
	return strings.Join(lines, "\n")
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

func showcaseDataJSON(p *palette.Palette) (string, error) {
	out := make(map[string]any, len(p.Variants))
	for _, v := range p.OrderedVariants() {
		accentItems := make([]map[string]any, 0, len(palette.AccentOrder))
		for _, name := range palette.AccentOrder {
			hx := v.Accents[name]
			l, c, h := color.HexToOKLCH(hx)
			accentItems = append(accentItems, map[string]any{
				"name":   name,
				"hex":    hx,
				"bright": v.AccentsBright[name],
				"crBg":   round2(color.ContrastRatio(hx, v.BG())),
				"crAlt":  round2(color.ContrastRatio(hx, v.BGAlt())),
				"oklch":  fmt.Sprintf("L %.2f · C %.2f · H %.0f°", l, c, h),
			})
		}
		surfaces := []map[string]string{
			{"name": "bg", "hex": v.BG()},
			{"name": "bg_alt", "hex": v.BGAlt()},
			{"name": "bg_elevated", "hex": v.BGElevated()},
			{"name": "bg_hl", "hex": v.BGHL()},
			{"name": "bg_visual", "hex": v.BGVisual()},
			{"name": "border", "hex": v.Border()},
			{"name": "fg", "hex": v.FG()},
			{"name": "fg_muted", "hex": v.FGMuted()},
			{"name": "fg_subtle", "hex": v.FGSubtle()},
		}
		out[v.Key] = map[string]any{
			"key":         v.Key,
			"label":       v.Label,
			"subtitle":    v.Subtitle,
			"time":        v.TimeOfDay,
			"appearance":  v.Appearance,
			"description": v.Description,
			"bg":          v.BG(),
			"bgAlt":       v.BGAlt(),
			"fg":          v.FG(),
			"fgCr":        round2(color.ContrastRatio(v.FG(), v.BG())),
			"surfaces":    surfaces,
			"accents":     accentItems,
			"ansi":        v.ANSIList(),
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

const farolSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" width="128" height="128" role="img" aria-label="Matiz — Farol da Barra">
  <title>Matiz — Farol da Barra</title>
  <rect width="128" height="128" rx="28" fill="#121e2a"/>
  <circle cx="64" cy="40" r="24" fill="#d3a859" opacity="0.18"/>
  <circle cx="64" cy="40" r="14" fill="#d3a859" opacity="0.28"/>
  <polygon points="56,36 14,24 14,44 56,42" fill="#d3a859" opacity="0.28"/>
  <polygon points="72,36 114,24 114,44 72,42" fill="#d3a859" opacity="0.28"/>
  <path d="M55 31 Q64 21 73 31 Z" fill="#2c4f6e"/>
  <rect x="57" y="31" width="14" height="11" rx="2" fill="#d3a859"/>
  <rect x="54" y="42" width="20" height="4" rx="2" fill="#1a2a3a"/>
  <polygon points="56,46 72,46 78,94 50,94" fill="#f7efe4"/>
  <polygon points="54.2,58 73.8,58 75.3,70 52.7,70" fill="#1a2a3a"/>
  <polygon points="51.2,82 76.8,82 78,94 50,94" fill="#1a2a3a"/>
  <path d="M26 96 Q48 86 64 88 Q82 86 102 96 Z" fill="#223446"/>
  <path d="M12 96 Q38 88 64 96 T116 96 L116 116 L12 116 Z" fill="#2c4f6e"/>
  <path d="M12 104 Q38 97 64 104 T116 104 L116 116 L12 116 Z" fill="#56b6b2" opacity="0.85"/>
  <path d="M12 112 Q40 107 64 112 T116 112 L116 116 L12 116 Z" fill="#f7efe4" opacity="0.92"/>
</svg>`

const supportedAppsJSON = `[
  {"cat":"Terminais","apps":["Ghostty","Kitty","Alacritty","WezTerm","Foot","GNOME Terminal","Konsole","Windows Terminal","iTerm2","Terminal.app (macOS)","Termux","Terminator"]},
  {"cat":"Shells","apps":["Fish","Zsh (zsh-syntax-highlighting)","Oh My Posh"]},
  {"cat":"Editores e IDEs","apps":["Neovim","Vim clássico","VS Code","Helix","Zed","JetBrains IDEs","Sublime Text","Emacs","Notepad++","Xcode","Kate / KDE","Geany"]},
  {"cat":"CLI / TUI","apps":["tmux","fzf","bat","git-delta","lazygit","Starship","btop","glow","Antigravity CLI (agy)","eza","Zellij","Yazi"]},
  {"cat":"Apps e Comunicação","apps":["Obsidian","Typora","Insomnia","DBeaver","Discord (Vesktop / BetterDiscord)","Slack","Telegram Desktop"]},
  {"cat":"Desktop Linux","apps":["KDE Plasma 6","Rofi","Fuzzel","Wofi","Waybar","Polybar","i3","Sway","Hyprland","Dunst","Mako","GTK 3/4"]},
  {"cat":"Navegadores","apps":["Firefox","Google Chrome (MV3)"]},
  {"cat":"Web e Padrões","apps":["CSS Custom Properties","Tailwind CSS v4","W3C DTCG JSON","Base16","Base24"]}
]`

func htmlShowcase(p *palette.Palette) (string, error) {
	cssVars := css(p)
	dataJSON, err := showcaseDataJSON(p)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR" data-theme="noite">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Matiz — Esquema de Cores Costeiro Circadiano</title>
  <link rel="icon" type="image/svg+xml" href="favicon.svg" />
  <style>
%s

    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      background: var(--ps-bg);
      color: var(--ps-fg);
      line-height: 1.55;
      transition: background 0.25s ease, color 0.25s ease;
      padding: 2rem 1.25rem 4rem;
    }
    .wrap { max-width: 1080px; margin: 0 auto; }
    header {
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      align-items: center;
      gap: 1.25rem;
      padding-bottom: 1.5rem;
      border-bottom: 1px solid var(--ps-border);
    }
    .brand-row { display: flex; align-items: center; gap: 0.85rem; }
    .brand-icon { width: 44px; height: 44px; border-radius: 11px; flex-shrink: 0; border: 1px solid var(--ps-border); }
    .apps-header {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 0.75rem;
      margin: 2.5rem 0 1rem;
    }
    .apps-header h2 { margin: 0; }
    .apps-search {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.42rem 0.95rem;
      color: var(--ps-fg);
      font-size: 0.84rem;
      min-width: 220px;
      outline: none;
    }
    .apps-search:focus { border-color: var(--ps-accent-warm); }
    .apps-search::placeholder { color: var(--ps-fg-subtle); }
    .apps-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 0.85rem;
    }
    .app-card {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
      padding: 0.95rem 1.05rem;
    }
    .app-card h3 {
      font-size: 0.78rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--ps-accent-warm);
      margin-bottom: 0.6rem;
    }
    .app-tags { display: flex; flex-wrap: wrap; gap: 0.4rem; }
    .app-tag {
      font-size: 0.78rem;
      color: var(--ps-fg);
      background: var(--ps-bg-hl);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.18rem 0.6rem;
    }
    h1 { font-size: 1.9rem; font-weight: 650; letter-spacing: -0.02em; }
    h1 span { color: var(--ps-accent-warm); }
    .lead { color: var(--ps-fg-muted); font-size: 0.96rem; margin-top: 0.25rem; }
    .switcher {
      display: inline-flex;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 4px;
      gap: 4px;
    }
    .switcher button {
      border: none;
      background: transparent;
      color: var(--ps-fg-muted);
      padding: 0.45rem 0.9rem;
      border-radius: 999px;
      font-size: 0.85rem;
      font-weight: 500;
      cursor: pointer;
      transition: background 0.15s, color 0.15s;
    }
    .switcher button.active {
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
    }
    .controls-row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 0.85rem;
      margin: 1.5rem 0 0;
    }
    .pill-link {
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.5rem 1rem;
      font-size: 0.85rem;
      font-weight: 500;
      color: var(--ps-fg);
      text-decoration: none;
      transition: border-color 0.15s, background 0.15s, transform 0.12s;
    }
    .pill-link:hover {
      border-color: var(--ps-accent-warm);
      background: var(--ps-bg-hl);
      transform: translateY(-1px);
    }
    .cta-box {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 1.25rem;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-left: 4px solid var(--ps-accent-warm);
      border-radius: 14px;
      padding: 1.25rem 1.4rem;
      margin: 0 0 2rem;
    }
    .cta-box.cta-footer { margin: 2.75rem 0 0; }
    .cta-copy { max-width: 58ch; }
    .cta-copy h3 { font-size: 1.08rem; font-weight: 650; color: var(--ps-fg); margin-bottom: 0.25rem; }
    .cta-copy p { font-size: 0.9rem; color: var(--ps-fg-muted); }
    .cta-actions { display: flex; flex-wrap: wrap; gap: 0.65rem; }
    .btn-primary, .btn-secondary {
      display: inline-flex;
      align-items: center;
      gap: 0.45rem;
      padding: 0.62rem 1.15rem;
      border-radius: 999px;
      font-size: 0.88rem;
      font-weight: 600;
      text-decoration: none;
      transition: transform 0.12s, opacity 0.15s, border-color 0.15s;
    }
    .btn-primary {
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
      border: 1px solid var(--ps-accent);
    }
    .btn-primary:hover { transform: translateY(-1px); opacity: 0.92; }
    .btn-secondary {
      background: transparent;
      color: var(--ps-fg);
      border: 1px solid var(--ps-border);
    }
    .btn-secondary:hover { transform: translateY(-1px); border-color: var(--ps-accent-warm); }
    .meta-strip {
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin: 1.25rem 0 2rem;
    }
    .pill {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.3rem 0.85rem;
      font-size: 0.8rem;
      color: var(--ps-fg-muted);
    }
    .pill strong { color: var(--ps-fg); font-weight: 600; }
    h2 {
      font-size: 1.05rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--ps-fg-muted);
      margin: 2.25rem 0 0.9rem;
    }
    .grid-accents {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
      gap: 0.85rem;
    }
    .swatch {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 10px;
      overflow: hidden;
      cursor: pointer;
      transition: transform 0.12s, border-color 0.12s;
    }
    .swatch:hover { transform: translateY(-2px); border-color: var(--ps-accent-warm); }
    .swatch-bar { height: 52px; display: flex; }
    .swatch-bar .main { flex: 3; }
    .swatch-bar .bright { flex: 1; }
    .swatch-info { padding: 0.65rem 0.8rem; font-size: 0.82rem; }
    .swatch-top { display: flex; justify-content: space-between; font-weight: 600; }
    .swatch-meta { color: var(--ps-fg-subtle); font-size: 0.74rem; margin-top: 0.25rem; font-family: ui-monospace, monospace; }
    .surfaces {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
      gap: 0.6rem;
    }
    .surf {
      border: 1px solid var(--ps-border);
      border-radius: 8px;
      overflow: hidden;
      cursor: pointer;
      background: var(--ps-bg-alt);
    }
    .surf-color { height: 42px; }
    .surf-lbl { padding: 0.35rem 0.5rem; font-size: 0.72rem; font-family: ui-monospace, monospace; }
    .panels {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
      gap: 1rem;
    }
    .panel {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
      padding: 1rem 1.2rem;
      font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace;
      font-size: 0.83rem;
      overflow-x: auto;
      line-height: 1.65;
    }
    .k { color: var(--ps-hibisco); }
    .fn { color: var(--ps-oceano); }
    .ty { color: var(--ps-farol); }
    .st { color: var(--ps-coqueiro); }
    .nu { color: var(--ps-dende); }
    .cm { color: var(--ps-fg-subtle); font-style: italic; }
    .op { color: var(--ps-lagoa); }
    .pr { color: var(--ps-jacaranda); }
    .er { color: var(--ps-pitanga); }
    .ansi-row {
      display: grid;
      grid-template-columns: repeat(8, 1fr);
      gap: 4px;
      margin-top: 0.75rem;
    }
    .ansi-dot { height: 22px; border-radius: 4px; }
    #toast {
      position: fixed;
      bottom: 1.25rem;
      right: 1.25rem;
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
      padding: 0.55rem 1rem;
      border-radius: 8px;
      font-size: 0.82rem;
      font-weight: 500;
      opacity: 0;
      pointer-events: none;
      transition: opacity 0.2s;
    }
    #toast.show { opacity: 1; }
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <div class="brand-row">
        <img class="brand-icon" src="favicon.svg" alt="Ícone Matiz — Farol da Barra" />
        <div>
          <h1>Matiz<span>.</span></h1>
          <p class="lead">Do nascer do sol na areia ao oceano profundo da noite: uma paleta tropical baiana, pensada para cuidar dos nossos olhos.</p>
        </div>
      </div>
    </header>

    <div class="controls-row">
      <div class="switcher" role="tablist" aria-label="Variante por horário do dia">
        <button data-v="alvorada">Alvorada</button>
        <button data-v="dia">Dia</button>
        <button data-v="entardecer">Entardecer</button>
        <button data-v="noite" class="active">Noite</button>
      </div>
      <a class="pill-link" href="ciencia.html">Explicações técnicas →</a>
    </div>

    <div class="meta-strip" id="metaStrip"></div>

    <section class="cta-box" aria-label="Instalar o Matiz">
      <div class="cta-copy">
        <h3>Leve o Matiz para o seu ambiente em segundos</h3>
        <p>Binário único com instalador TUI e ajuste solar offline. Pacotes prontos para Linux (<code>.deb</code>, <code>.rpm</code>, AppImage, Flatpak), macOS (<code>.dmg</code>, <code>.pkg</code>, Homebrew) e Windows (Winget, Scoop, Chocolatey, <code>.zip</code>).</p>
      </div>
      <div class="cta-actions">
        <a class="btn-primary" href="https://github.com/kirimure-io/matiz/releases/latest" target="_blank" rel="noopener">Baixar última release →</a>
        <a class="btn-secondary" href="https://github.com/kirimure-io/matiz" target="_blank" rel="noopener">Ver no GitHub</a>
      </div>
    </section>

    <h2>Destaques Tropicais (Clique para Copiar o Hex)</h2>
    <div class="grid-accents" id="accentGrid"></div>

    <h2>Superfícies e Tintas</h2>
    <div class="surfaces" id="surfaceGrid"></div>

    <h2>Prévia de Código e Terminal</h2>
    <div class="panels">
      <pre class="panel"><span class="cm">// Harmonia costeira de Salvador — contraste seguro para OLED</span>
<span class="pr">package</span> main

<span class="k">type</span> <span class="ty">Praia</span> <span class="k">struct</span> {
    Nome         <span class="ty">string</span>
    TemperaturaC <span class="ty">float64</span>
}

<span class="k">func</span> <span class="fn">Saudacao</span>(p <span class="ty">Praia</span>) <span class="ty">string</span> {
    <span class="k">if</span> p.TemperaturaC <span class="op">&gt;=</span> <span class="nu">26.0</span> {
        <span class="k">return</span> <span class="st">"Bom dia em "</span> <span class="op">+</span> p.Nome <span class="op">+</span> <span class="st">"!"</span>
    }
    <span class="k">return</span> <span class="er">"Água fria?"</span>
}</pre>

      <div class="panel">
        <div><span class="st">paulo-sampaio</span><span class="cm">@</span><span class="fn">salvador</span> <span class="ty">~/matiz</span> <span class="pr">(main)</span></div>
        <div><span class="op">$</span> matiz audit</div>
        <div class="st">Resumo: 64/64 verificações aprovadas.</div>
        <div><span class="op">$</span> git status -s</div>
        <div><span class="ty"> M</span> palette/matiz.toml</div>
        <div><span class="st"> A</span> themes/terminals/ghostty/matiz-noite</div>
        <div class="ansi-row" id="ansiNormal"></div>
        <div class="ansi-row" id="ansiBright"></div>
      </div>
    </div>

    <div class="apps-header">
      <h2 id="appsTitle">Apps e Ferramentas Suportadas</h2>
      <input id="appsSearch" class="apps-search" type="search" placeholder="Filtrar app (ex.: neovim, kitty, zed)..." aria-label="Filtrar apps suportadas" />
    </div>
    <div class="apps-grid" id="appsGrid"></div>
    <p class="lead" style="margin-top:1rem; font-size:0.88rem;">
      Faltou sua app favorita? <a href="https://github.com/kirimure-io/matiz/issues/new?template=solicitar-app.yml" target="_blank" rel="noopener" style="color:var(--ps-oceano); font-weight:600; text-decoration:underline;">Peça suporte abrindo uma issue →</a>
    </p>

    <section class="cta-box cta-footer" aria-label="Começar com o Matiz no GitHub">
      <div class="cta-copy">
        <h3>Pronto para cuidar melhor dos seus olhos?</h3>
        <p>Siga o guia de instalação passo a passo, baixe o pacote para o seu sistema ou contribua com novas ferramentas no repositório oficial do Matiz.</p>
      </div>
      <div class="cta-actions">
        <a class="btn-primary" href="https://github.com/kirimure-io/matiz/blob/main/docs/INSTALACAO.md" target="_blank" rel="noopener">Como instalar →</a>
        <a class="btn-secondary" href="https://github.com/kirimure-io/matiz" target="_blank" rel="noopener">GitHub</a>
      </div>
    </section>
  </div>
  <div id="toast">Copiado!</div>

  <script>
    const DATA = %s;
    const APPS = %s;
    const toast = document.getElementById("toast");
    let toastTimer;
    function copyHex(hx) {
      navigator.clipboard?.writeText(hx).catch(() => {});
      toast.textContent = ` + "`Copiado: ${hx}`" + `;
      toast.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => toast.classList.remove("show"), 1300);
    }

    function render(key) {
      const v = DATA[key];
      document.documentElement.setAttribute("data-theme", key);
      document.querySelectorAll(".switcher button").forEach(btn => {
        btn.classList.toggle("active", btn.dataset.v === key);
      });

      document.getElementById("metaStrip").innerHTML = ` + "`" + `
        <div class="pill"><strong>${v.label}</strong> · ${v.subtitle}</div>
        <div class="pill">Horário: <strong>${v.time}</strong></div>
        <div class="pill">Contraste Principal: <strong>${v.fgCr}:1</strong></div>
        <div class="pill">Base: <strong>${v.bg}</strong></div>
      ` + "`" + `;

      document.getElementById("accentGrid").innerHTML = v.accents.map(a => ` + "`" + `
        <div class="swatch" onclick="copyHex('${a.hex}')">
          <div class="swatch-bar">
            <div class="main" style="background:${a.hex}"></div>
            <div class="bright" style="background:${a.bright}"></div>
          </div>
          <div class="swatch-info">
            <div class="swatch-top"><span>${a.name}</span><span>${a.hex}</span></div>
            <div class="swatch-meta">CR ${a.crBg}:1 (alt ${a.crAlt}:1)</div>
            <div class="swatch-meta">${a.oklch}</div>
          </div>
        </div>
      ` + "`" + `).join("");

      document.getElementById("surfaceGrid").innerHTML = v.surfaces.map(s => ` + "`" + `
        <div class="surf" onclick="copyHex('${s.hex}')">
          <div class="surf-color" style="background:${s.hex}"></div>
          <div class="surf-lbl"><strong>${s.name}</strong><br>${s.hex}</div>
        </div>
      ` + "`" + `).join("");

      document.getElementById("ansiNormal").innerHTML = v.ansi.slice(0, 8)
        .map(c => ` + "`<div class=\"ansi-dot\" style=\"background:${c}\" title=\"${c}\" onclick=\"copyHex('${c}')\"></div>`" + `).join("");
      document.getElementById("ansiBright").innerHTML = v.ansi.slice(8, 16)
        .map(c => ` + "`<div class=\"ansi-dot\" style=\"background:${c}\" title=\"${c}\" onclick=\"copyHex('${c}')\"></div>`" + `).join("");
    }

    document.querySelectorAll(".switcher button").forEach(btn => {
      btn.addEventListener("click", () => render(btn.dataset.v));
    });

    function renderApps(filter = "") {
      const q = filter.trim().toLowerCase();
      let total = 0;
      const cards = APPS.map(group => {
        const list = q ? group.apps.filter(a => a.toLowerCase().includes(q) || group.cat.toLowerCase().includes(q)) : group.apps;
        if (!list.length) return "";
        total += list.length;
        return '<div class="app-card"><h3>' + group.cat + ' (' + list.length + ')</h3><div class="app-tags">' +
          list.map(a => '<span class="app-tag">' + a + '</span>').join("") +
          '</div></div>';
      }).filter(Boolean).join("");
      document.getElementById("appsGrid").innerHTML = cards || ` + "`<p class=\"lead\">Nenhuma app encontrada para \"${filter}\".</p>`" + `;
      document.getElementById("appsTitle").textContent = ` + "`Apps e Ferramentas Suportadas (${total})`" + `;
    }
    document.getElementById("appsSearch").addEventListener("input", e => renderApps(e.target.value));
    renderApps();
    render("noite");
  </script>
</body>
</html>`, cssVars, dataJSON, supportedAppsJSON), nil
}

func htmlScience(p *palette.Palette) (string, error) {
	cssVars := css(p)
	dataJSON, err := showcaseDataJSON(p)
	if err != nil {
		return "", err
	}
	var anchorCards []string
	for _, name := range palette.AnchorOrder {
		hx := p.Anchors[name]
		anchorCards = append(anchorCards, fmt.Sprintf(
			`          <div class="surf" onclick="copyHex('%s')"><div class="surf-color" style="background:%s"></div><div class="surf-lbl"><strong>%s</strong><br>%s</div></div>`,
			hx, hx, name, hx,
		))
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR" data-theme="noite">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Matiz — Fundamentos Técnicos e Ciência das Cores</title>
  <link rel="icon" type="image/svg+xml" href="favicon.svg" />
  <style>
%s

    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      background: var(--ps-bg);
      color: var(--ps-fg);
      line-height: 1.65;
      transition: background 0.25s ease, color 0.25s ease;
      padding: 2rem 1.25rem 4rem;
    }
    .wrap { max-width: 1080px; margin: 0 auto; }
    header {
      padding-bottom: 1.5rem;
      border-bottom: 1px solid var(--ps-border);
    }
    .brand-row { display: flex; align-items: center; gap: 0.85rem; }
    .brand-icon { width: 42px; height: 42px; border-radius: 10px; flex-shrink: 0; border: 1px solid var(--ps-border); }
    h1 { font-size: 1.9rem; font-weight: 650; letter-spacing: -0.02em; }
    h1 span { color: var(--ps-accent-warm); }
    .lead { color: var(--ps-fg-muted); font-size: 0.98rem; margin-top: 0.35rem; max-width: 72ch; }
    .controls-row {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 0.85rem;
      margin: 1.5rem 0 0;
    }
    .switcher {
      display: inline-flex;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 4px;
      gap: 4px;
    }
    .switcher button {
      border: none;
      background: transparent;
      color: var(--ps-fg-muted);
      padding: 0.45rem 0.9rem;
      border-radius: 999px;
      font-size: 0.85rem;
      font-weight: 500;
      cursor: pointer;
      transition: background 0.15s, color 0.15s;
    }
    .switcher button.active {
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
    }
    .pill-link {
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.5rem 1rem;
      font-size: 0.85rem;
      font-weight: 500;
      color: var(--ps-fg);
      text-decoration: none;
      transition: border-color 0.15s, background 0.15s, transform 0.12s;
    }
    .pill-link:hover {
      border-color: var(--ps-accent-warm);
      background: var(--ps-bg-hl);
      transform: translateY(-1px);
    }
    h2 {
      font-size: 1.05rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--ps-fg-muted);
      margin: 2.5rem 0 0.9rem;
    }
    .cards {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 0.9rem;
    }
    .card {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
      padding: 1.1rem 1.2rem;
    }
    .card h3 { font-size: 0.98rem; margin-bottom: 0.4rem; color: var(--ps-fg); }
    .card p { font-size: 0.89rem; color: var(--ps-fg-muted); }
    .card strong { color: var(--ps-fg); }
    .callout {
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-left: 4px solid var(--ps-accent-warm);
      border-radius: 10px;
      padding: 1rem 1.2rem;
      font-size: 0.92rem;
      color: var(--ps-fg-muted);
      margin-top: 1rem;
    }
    .callout strong { color: var(--ps-fg); }
    .table-wrap {
      overflow-x: auto;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
    }
    table { width: 100%%; border-collapse: collapse; font-size: 0.86rem; }
    th, td {
      padding: 0.65rem 0.9rem;
      text-align: left;
      border-bottom: 1px solid var(--ps-border);
    }
    th {
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--ps-fg-subtle);
      font-weight: 600;
    }
    tr:last-child td { border-bottom: none; }
    .dot {
      display: inline-block;
      width: 14px;
      height: 14px;
      border-radius: 4px;
      vertical-align: middle;
      margin-right: 0.45rem;
      border: 1px solid rgba(128, 128, 128, 0.25);
    }
    .mono { font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace; font-size: 0.82rem; }
    .badge {
      display: inline-block;
      padding: 0.12rem 0.48rem;
      border-radius: 999px;
      font-size: 0.74rem;
      font-weight: 600;
      background: var(--ps-bg-hl);
      color: var(--ps-coqueiro);
    }
    .surfaces {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(128px, 1fr));
      gap: 0.6rem;
    }
    .surf {
      border: 1px solid var(--ps-border);
      border-radius: 8px;
      overflow: hidden;
      cursor: pointer;
      background: var(--ps-bg-alt);
    }
    .surf-color { height: 38px; }
    .surf-lbl { padding: 0.35rem 0.5rem; font-size: 0.72rem; font-family: ui-monospace, monospace; }
    code {
      font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace;
      font-size: 0.84em;
      background: var(--ps-bg-hl);
      padding: 0.1rem 0.35rem;
      border-radius: 5px;
    }
    #toast {
      position: fixed;
      bottom: 1.25rem;
      right: 1.25rem;
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
      padding: 0.55rem 1rem;
      border-radius: 8px;
      font-size: 0.82rem;
      font-weight: 500;
      opacity: 0;
      pointer-events: none;
      transition: opacity 0.2s;
    }
    #toast.show { opacity: 1; }
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <div class="brand-row">
        <img class="brand-icon" src="favicon.svg" alt="Ícone Matiz — Farol da Barra" />
        <div>
          <h1>Matiz<span>.</span> — Fundamentos Técnicos</h1>
          <p class="lead">Por que cada cor existe: curva circadiana, ergonomia para monitores OLED, harmonia perceptual em OKLCH e verificação WCAG 2.1.</p>
        </div>
      </div>
    </header>

    <div class="controls-row">
      <div class="switcher" role="tablist" aria-label="Variante por horário do dia">
        <button data-v="alvorada">Alvorada</button>
        <button data-v="dia">Dia</button>
        <button data-v="entardecer">Entardecer</button>
        <button data-v="noite" class="active">Noite</button>
      </div>
      <a class="pill-link" href="index.html">← Voltar para a vitrine</a>
    </div>

    <h2>1. Ergonomia para Monitores OLED</h2>
    <div class="cards">
      <div class="card">
        <h3>Sem #000000 nem #ffffff nas bases</h3>
        <p>Preto absoluto provoca <em>black smear</em> e halos intensos ao rolar texto claro. Branco absoluto gera brilho excessivo e fadiga visual. No modo <strong>Dia</strong>, <code>#ffffff</code> (Renda) fica restrito a pequenos cartões elevados.</p>
      </div>
      <div class="card">
        <h3>Faixa de conforto 9.5:1 – 13.6:1</h3>
        <p>No modo <strong>Noite</strong>, texto muito claro (<code>#f5f8fa</code>, ~16.5:1) brilha demais em OLED (<em>halation</em>). A tinta principal usa <code>#d2dde5</code> (<strong>12.22:1</strong>): nitidez AAA sem agredir os olhos.</p>
      </div>
      <div class="card">
        <h3>Teto de croma OKLCH (C ≤ 0.14)</h3>
        <p>Saturação extrema causa <em>fringing</em> colorido nas bordas de subpixels OLED/QD-OLED. Os 8 destaques mantêm cores tropicais ricas, sem virar neon.</p>
      </div>
    </div>

    <h2>2. Harmonia Perceptual (Solarized + OKLCH)</h2>
    <div class="callout">
      Assim como no Solarized, nenhuma cor de sintaxe "grita" mais alto do que as outras. Todos os 8 destaques são calibrados em <strong>OKLCH</strong> dentro de uma faixa estreita de luminosidade (<strong>ΔL ≤ 0.11</strong>) e precisam passar <strong>WCAG 2.1 AA (≥ 4.5:1)</strong> no fundo principal (<code>bg</code>) e <strong>≥ 4.2:1</strong> em painéis secundários (<code>bg_alt</code>).
    </div>

    <h2>3. Métricas Reais da Variante Selecionada</h2>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>Token</th>
            <th>Hex</th>
            <th>Contraste em bg</th>
            <th>Contraste em bg_alt</th>
            <th>OKLCH</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody id="metricsBody"></tbody>
      </table>
    </div>
    <p class="lead" id="variantSummary" style="margin-top:0.75rem; font-size:0.86rem;"></p>

    <h2>4. Os dois tons de Farol (amarelo)</h2>
    <div class="callout">
      O dourado original de <code>kirimure.io</code> (<code>#d3a859</code>, <em>Pôr do Sol no Farol</em>) tem ótimo contraste no escuro (<strong>6.76:1</strong> em Entardecer e <strong>7.64:1</strong> em Noite), mas contraste baixo como <em>texto</em> sobre areia clara. Em <strong>Alvorada</strong> e <strong>Dia</strong>, <code>#d3a859</code> continua sendo usado em elementos decorativos/UI, enquanto o texto usa <code>#825b18</code> (mesma matiz dourada, <strong>5.33:1 / 5.52:1</strong>).
    </div>

    <h2>5. E em telas não-OLED (IPS, VA, TN e mini-LED)?</h2>
    <div class="cards">
      <div class="card">
        <h3>Funciona igualmente bem</h3>
        <p>Os mesmos limites criados para OLED atuam como um piso de qualidade em LCD: contraste WCAG 2.1 AAA no texto principal (<strong>10.37:1–13.29:1</strong>), <strong>≥ 4.5:1</strong> nos 8 destaques e harmonia OKLCH (<strong>ΔL ≤ 0.11</strong>) que se mantém em qualquer painel calibrado.</p>
      </div>
      <div class="card">
        <h3>Noite em painéis IPS</h3>
        <p>Como telas LCD mantêm o <em>backlight</em> aceso, o fundo azul-marinho (<code>#121e2a</code>) pode parecer levemente mais claro ou apresentar discreto <em>IPS glow</em> nos cantos à noite — comportamento natural da tecnologia, sem prejuízo à leitura.</p>
      </div>
      <div class="card">
        <h3>Ambientes muito iluminados</h3>
        <p>Perto de janelas ou sob luz forte do dia, prefira a variante <strong>Dia</strong> (<code>#f5f4f0</code>, <strong>13.29:1</strong>), que oferece maior nitidez do que <strong>Alvorada</strong> (<code>#f7efe4</code>), pensada para a luz suave da manhã.</p>
      </div>
    </div>

    <h2>6. As 21 Cores-mãe da kirimure.io</h2>
    <p class="lead" style="margin-bottom:0.85rem;">Os tons que deram origem a toda a família — a mesma mistura de areia, espuma, mar profundo e sol dourado que mora na <code>kirimure.io</code>. Clique em qualquer cor para copiar.</p>
    <div class="surfaces">
%s
    </div>
  </div>
  <div id="toast">Copiado!</div>

  <script>
    const DATA = %s;
    const toast = document.getElementById("toast");
    let toastTimer;
    function copyHex(hx) {
      navigator.clipboard?.writeText(hx).catch(() => {});
      toast.textContent = ` + "`Copiado: ${hx}`" + `;
      toast.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => toast.classList.remove("show"), 1300);
    }

    function render(key) {
      const v = DATA[key];
      document.documentElement.setAttribute("data-theme", key);
      document.querySelectorAll(".switcher button").forEach(btn => {
        btn.classList.toggle("active", btn.dataset.v === key);
      });

      document.getElementById("metricsBody").innerHTML = v.accents.map(a => ` + "`" + `
        <tr>
          <td><span class="dot" style="background:${a.hex}"></span><strong>${a.name}</strong></td>
          <td class="mono" style="cursor:pointer" onclick="copyHex('${a.hex}')">${a.hex}</td>
          <td class="mono">${a.crBg}:1</td>
          <td class="mono">${a.crAlt}:1</td>
          <td class="mono">${a.oklch}</td>
          <td><span class="badge">AA OK</span></td>
        </tr>
      ` + "`" + `).join("");

      document.getElementById("variantSummary").textContent =
        ` + "`${v.label} (${v.time}) · bg ${v.bg} · bg_alt ${v.bgAlt} · fg ${v.fg} (contraste principal ${v.fgCr}:1).`" + `;
    }

    document.querySelectorAll(".switcher button").forEach(btn => {
      btn.addEventListener("click", () => render(btn.dataset.v));
    });
    render("noite");
  </script>
</body>
</html>`, cssVars, strings.Join(anchorCards, "\n"), dataJSON), nil
}

func generateWeb(p *palette.Palette) ([]GeneratedFile, error) {
	tokensJSON, err := marshalPretty(dtcgTokens(p))
	if err != nil {
		return nil, err
	}
	indexHTML, err := htmlShowcase(p)
	if err != nil {
		return nil, err
	}
	scienceHTML, err := htmlScience(p)
	if err != nil {
		return nil, err
	}

	files := []GeneratedFile{
		makeFile("themes/web/matiz.css", css(p), false),
		makeFile("themes/web/tailwind.css", tailwindV4(p), false),
		makeFile("themes/web/tokens.json", tokensJSON, false),
	}
	for _, v := range p.OrderedVariants() {
		files = append(files,
			makeFile("themes/base16/"+v.Slug()+".yaml", baseYAML(v, "base16"), false),
			makeFile("themes/base24/"+v.Slug()+".yaml", baseYAML(v, "base24"), false),
		)
	}
	files = append(files,
		makeFile("docs/favicon.svg", farolSVG, false),
		makeFile("docs/index.html", indexHTML, false),
		makeFile("docs/ciencia.html", scienceHTML, false),
	)
	return files, nil
}
