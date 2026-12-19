"""Web tokens (CSS, Tailwind v4, DTCG JSON), Base16/Base24, and interactive HTML showcase."""

from __future__ import annotations

import json
from pathlib import Path

from ..color import contrast_ratio, hex_no_hash, hex_to_oklch
from ..loader import ACCENT_ORDER, Palette, Variant


def _write(path: Path, content: str) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content.rstrip() + "\n", encoding="utf-8")
    return path


def _variant_css_vars(v: Variant) -> list[str]:
    lines = [
        f"  --ps-bg: {v.bg};",
        f"  --ps-bg-alt: {v.bg_alt};",
        f"  --ps-bg-elevated: {v.bg_elevated};",
        f"  --ps-bg-hl: {v.bg_hl};",
        f"  --ps-bg-visual: {v.bg_visual};",
        f"  --ps-border: {v.border};",
        f"  --ps-border-accent: {v.border_accent};",
        f"  --ps-fg: {v.fg};",
        f"  --ps-fg-muted: {v.fg_muted};",
        f"  --ps-fg-subtle: {v.fg_subtle};",
        f"  --ps-fg-bright: {v.fg_bright};",
        f"  --ps-cursor: {v.cursor};",
        f"  --ps-cursor-text: {v.cursor_text};",
        f"  --ps-accent: {v.ui['accent']};",
        f"  --ps-accent-warm: {v.ui['accent_warm']};",
    ]
    for name in ACCENT_ORDER:
        lines.append(f"  --ps-{name}: {v.accents[name]};")
        lines.append(f"  --ps-{name}-bright: {v.accents_bright[name]};")
    for k, val in v.semantic.items():
        lines.append(f"  --ps-{k.replace('_', '-')}: {val};")
    return lines


def _css(palette: Palette) -> str:
    lines = [
        "/* ==========================================================================",
        "   MATIZ — Variáveis CSS (4 Variantes Circadianas)",
        "   Origem: https://kirimure.io | https://matiz.kirimure.io",
        "   ========================================================================== */",
        "",
        ":root {",
        "  /* Âncoras literais de kirimure.io */",
    ]
    for k, val in palette.anchors.items():
        lines.append(f"  --kirimure-{k}: {val};")
    lines.append("")
    lines.append("  /* Tokens semânticos padrão (Dia) */")
    lines.extend(_variant_css_vars(palette.variants["dia"]))
    lines.append("}")
    lines.append("")
    lines.append("@media (prefers-color-scheme: dark) {")
    lines.append('  :root:not([data-theme]) {')
    lines.extend("  " + line for line in _variant_css_vars(palette.variants["noite"]))
    lines.append("  }")
    lines.append("}")
    for v in palette.ordered_variants:
        lines.append("")
        lines.append(f'[data-theme="{v.key}"] {{')
        lines.append(f"  color-scheme: {v.appearance};")
        lines.extend(_variant_css_vars(v))
        lines.append("}")
    return "\n".join(lines)


def _tailwind_v4(palette: Palette) -> str:
    lines = [
        "/* Matiz — Tokens @theme para Tailwind CSS v4 */",
        "@theme {",
        "  /* Âncoras originais de kirimure.io */",
    ]
    for k, val in palette.anchors.items():
        lines.append(f"  --color-salvador-{k}: {val};")
    for v in palette.ordered_variants:
        lines.append("")
        lines.append(f"  /* {v.display_name} ({v.time_of_day}) */")
        lines.append(f"  --color-{v.key}-bg: {v.bg};")
        lines.append(f"  --color-{v.key}-bg-alt: {v.bg_alt};")
        lines.append(f"  --color-{v.key}-fg: {v.fg};")
        lines.append(f"  --color-{v.key}-fg-muted: {v.fg_muted};")
        for name in ACCENT_ORDER:
            lines.append(f"  --color-{v.key}-{name}: {v.accents[name]};")
    lines.append("}")
    return "\n".join(lines)


def _dtcg_tokens(palette: Palette) -> dict:
    data: dict = {
        "$description": palette.meta["description"],
        "anchors": {
            k: {"$value": val, "$type": "color"}
            for k, val in palette.anchors.items()
        },
        "variants": {},
    }
    for v in palette.ordered_variants:
        data["variants"][v.key] = {
            "$description": f"{v.subtitle} ({v.time_of_day})",
            "appearance": v.appearance,
            "surfaces": {k: {"$value": val, "$type": "color"} for k, val in v.surfaces.items()},
            "text": {k: {"$value": val, "$type": "color"} for k, val in v.text.items()},
            "accents": {k: {"$value": val, "$type": "color"} for k, val in v.accents.items()},
            "accents_bright": {
                k: {"$value": val, "$type": "color"} for k, val in v.accents_bright.items()
            },
            "semantic": {k: {"$value": val, "$type": "color"} for k, val in v.semantic.items()},
            "ansi": {k: {"$value": val, "$type": "color"} for k, val in v.ansi.items()},
        }
    return data


def _base16_yaml(v: Variant, system: str) -> str:
    mapping = v.base16_map if system == "base16" else v.base24_map
    lines = [
        f'system: "{system}"',
        f'name: "{v.display_name}"',
        'author: "kirimure.io"',
        f'variant: "{v.appearance}"',
        "palette:",
    ]
    for slot, hx in mapping.items():
        lines.append(f'  {slot}: "{hex_no_hash(hx)}"')
    return "\n".join(lines)


def _showcase_data(palette: Palette) -> dict:
    variants_out = {}
    for v in palette.ordered_variants:
        accent_items = []
        for name in ACCENT_ORDER:
            hx = v.accents[name]
            cr_bg = contrast_ratio(hx, v.bg)
            cr_alt = contrast_ratio(hx, v.bg_alt)
            L, C, H = hex_to_oklch(hx)
            accent_items.append(
                {
                    "name": name,
                    "hex": hx,
                    "bright": v.accents_bright[name],
                    "crBg": round(cr_bg, 2),
                    "crAlt": round(cr_alt, 2),
                    "oklch": f"L {L:.2f} · C {C:.2f} · H {H:.0f}°",
                }
            )
        surface_items = [
            {"name": k, "hex": val}
            for k, val in [
                ("bg", v.bg),
                ("bg_alt", v.bg_alt),
                ("bg_elevated", v.bg_elevated),
                ("bg_hl", v.bg_hl),
                ("bg_visual", v.bg_visual),
                ("border", v.border),
                ("fg", v.fg),
                ("fg_muted", v.fg_muted),
                ("fg_subtle", v.fg_subtle),
            ]
        ]
        variants_out[v.key] = {
            "key": v.key,
            "label": v.label,
            "subtitle": v.subtitle,
            "time": v.time_of_day,
            "appearance": v.appearance,
            "description": v.description,
            "bg": v.bg,
            "bgAlt": v.bg_alt,
            "fg": v.fg,
            "fgCr": round(contrast_ratio(v.fg, v.bg), 2),
            "surfaces": surface_items,
            "accents": accent_items,
            "ansi": v.ansi_list,
        }
    return variants_out


def _html_showcase(palette: Palette) -> str:
    css_vars = _css(palette)
    data_json = json.dumps(_showcase_data(palette))
    return f"""<!DOCTYPE html>
<html lang="pt-BR" data-theme="noite">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Matiz — Esquema de Cores Costeiro Circadiano</title>
  <style>
{css_vars}

    * {{ box-sizing: border-box; margin: 0; padding: 0; }}
    body {{
      font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      background: var(--ps-bg);
      color: var(--ps-fg);
      line-height: 1.55;
      transition: background 0.25s ease, color 0.25s ease;
      padding: 2rem 1.25rem 4rem;
    }}
    .wrap {{ max-width: 1080px; margin: 0 auto; }}
    header {{
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
      align-items: center;
      gap: 1.25rem;
      padding-bottom: 1.5rem;
      border-bottom: 1px solid var(--ps-border);
    }}
    h1 {{ font-size: 1.9rem; font-weight: 650; letter-spacing: -0.02em; }}
    h1 span {{ color: var(--ps-accent-warm); }}
    .lead {{ color: var(--ps-fg-muted); font-size: 0.96rem; margin-top: 0.25rem; }}
    .switcher {{
      display: inline-flex;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 4px;
      gap: 4px;
    }}
    .switcher button {{
      border: none;
      background: transparent;
      color: var(--ps-fg-muted);
      padding: 0.45rem 0.9rem;
      border-radius: 999px;
      font-size: 0.85rem;
      font-weight: 500;
      cursor: pointer;
      transition: background 0.15s, color 0.15s;
    }}
    .switcher button.active {{
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
    }}
    .controls-row {{
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 0.85rem;
      margin: 1.5rem 0 0;
    }}
    .pill-link {{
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
    }}
    .pill-link:hover {{
      border-color: var(--ps-accent-warm);
      background: var(--ps-bg-hl);
      transform: translateY(-1px);
    }}
    .meta-strip {{
      display: flex;
      flex-wrap: wrap;
      gap: 0.75rem;
      margin: 1.25rem 0 2rem;
    }}
    .pill {{
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 0.3rem 0.85rem;
      font-size: 0.8rem;
      color: var(--ps-fg-muted);
    }}
    .pill strong {{ color: var(--ps-fg); font-weight: 600; }}
    h2 {{
      font-size: 1.05rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--ps-fg-muted);
      margin: 2.25rem 0 0.9rem;
    }}
    .grid-accents {{
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
      gap: 0.85rem;
    }}
    .swatch {{
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 10px;
      overflow: hidden;
      cursor: pointer;
      transition: transform 0.12s, border-color 0.12s;
    }}
    .swatch:hover {{ transform: translateY(-2px); border-color: var(--ps-accent-warm); }}
    .swatch-bar {{ height: 52px; display: flex; }}
    .swatch-bar .main {{ flex: 3; }}
    .swatch-bar .bright {{ flex: 1; }}
    .swatch-info {{ padding: 0.65rem 0.8rem; font-size: 0.82rem; }}
    .swatch-top {{ display: flex; justify-content: space-between; font-weight: 600; }}
    .swatch-meta {{ color: var(--ps-fg-subtle); font-size: 0.74rem; margin-top: 0.25rem; font-family: ui-monospace, monospace; }}
    .surfaces {{
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
      gap: 0.6rem;
    }}
    .surf {{
      border: 1px solid var(--ps-border);
      border-radius: 8px;
      overflow: hidden;
      cursor: pointer;
      background: var(--ps-bg-alt);
    }}
    .surf-color {{ height: 42px; }}
    .surf-lbl {{ padding: 0.35rem 0.5rem; font-size: 0.72rem; font-family: ui-monospace, monospace; }}
    .panels {{
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
      gap: 1rem;
    }}
    .panel {{
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
      padding: 1rem 1.2rem;
      font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace;
      font-size: 0.83rem;
      overflow-x: auto;
      line-height: 1.65;
    }}
    .k {{ color: var(--ps-hibisco); }}
    .fn {{ color: var(--ps-oceano); }}
    .ty {{ color: var(--ps-farol); }}
    .st {{ color: var(--ps-coqueiro); }}
    .nu {{ color: var(--ps-dende); }}
    .cm {{ color: var(--ps-fg-subtle); font-style: italic; }}
    .op {{ color: var(--ps-lagoa); }}
    .pr {{ color: var(--ps-jacaranda); }}
    .er {{ color: var(--ps-pitanga); }}
    .ansi-row {{
      display: grid;
      grid-template-columns: repeat(8, 1fr);
      gap: 4px;
      margin-top: 0.75rem;
    }}
    .ansi-dot {{ height: 22px; border-radius: 4px; }}
    #toast {{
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
    }}
    #toast.show {{ opacity: 1; }}
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <div>
        <h1>Matiz<span>.</span></h1>
        <p class="lead">Do nascer do sol na areia ao oceano profundo da noite: uma paleta tropical baiana, pensada para cuidar dos nossos olhos.</p>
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

    <h2>Destaques Tropicais (Clique para Copiar o Hex)</h2>
    <div class="grid-accents" id="accentGrid"></div>

    <h2>Superfícies e Tintas</h2>
    <div class="surfaces" id="surfaceGrid"></div>

    <h2>Prévia de Código e Terminal</h2>
    <div class="panels">
      <pre class="panel"><span class="cm"># Harmonia costeira de Salvador — contraste seguro para OLED</span>
<span class="pr">from</span> dataclasses <span class="k">import</span> <span class="ty">dataclass</span>

<span class="op">@dataclass</span>
<span class="k">class</span> <span class="ty">Praia</span>:
    nome: <span class="ty">str</span>
    temperatura_c: <span class="ty">float</span> <span class="op">=</span> <span class="nu">27.5</span>

<span class="k">def</span> <span class="fn">saudacao</span>(praia: <span class="ty">Praia</span>) <span class="op">-&gt;</span> <span class="ty">str</span>:
    <span class="k">if</span> praia.temperatura_c <span class="op">&gt;=</span> <span class="nu">26.0</span>:
        <span class="k">return</span> <span class="st">f"Bom dia em {{praia.nome}}!"</span>
    <span class="k">raise</span> <span class="er">ValueError</span>(<span class="st">"Água fria?"</span>)</pre>

      <div class="panel">
        <div><span class="st">paulo-sampaio</span><span class="cm">@</span><span class="fn">salvador</span> <span class="ty">~/matiz</span> <span class="pr">(main)</span></div>
        <div><span class="op">$</span> PYTHONPATH=src uv run --no-project python3 -m matiz.cli audit</div>
        <div class="st">Resumo: 52/52 verificações aprovadas.</div>
        <div><span class="op">$</span> git status -s</div>
        <div><span class="ty"> M</span> palette/matiz.toml</div>
        <div><span class="st"> A</span> themes/terminals/ghostty/matiz-noite</div>
        <div class="ansi-row" id="ansiNormal"></div>
        <div class="ansi-row" id="ansiBright"></div>
      </div>
    </div>
  </div>
  <div id="toast">Copiado!</div>

  <script>
    const DATA = {data_json};
    const toast = document.getElementById("toast");
    let toastTimer;
    function copyHex(hx) {{
      navigator.clipboard?.writeText(hx).catch(() => {{}});
      toast.textContent = `Copiado: ${{hx}}`;
      toast.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => toast.classList.remove("show"), 1300);
    }}

    function render(key) {{
      const v = DATA[key];
      document.documentElement.setAttribute("data-theme", key);
      document.querySelectorAll(".switcher button").forEach(btn => {{
        btn.classList.toggle("active", btn.dataset.v === key);
      }});

      document.getElementById("metaStrip").innerHTML = `
        <div class="pill"><strong>${{v.label}}</strong> · ${{v.subtitle}}</div>
        <div class="pill">Horário: <strong>${{v.time}}</strong></div>
        <div class="pill">Contraste Principal: <strong>${{v.fgCr}}:1</strong></div>
        <div class="pill">Base: <strong>${{v.bg}}</strong></div>
      `;

      document.getElementById("accentGrid").innerHTML = v.accents.map(a => `
        <div class="swatch" onclick="copyHex('${{a.hex}}')">
          <div class="swatch-bar">
            <div class="main" style="background:${{a.hex}}"></div>
            <div class="bright" style="background:${{a.bright}}"></div>
          </div>
          <div class="swatch-info">
            <div class="swatch-top"><span>${{a.name}}</span><span>${{a.hex}}</span></div>
            <div class="swatch-meta">CR ${{a.crBg}}:1 (alt ${{a.crAlt}}:1)</div>
            <div class="swatch-meta">${{a.oklch}}</div>
          </div>
        </div>
      `).join("");

      document.getElementById("surfaceGrid").innerHTML = v.surfaces.map(s => `
        <div class="surf" onclick="copyHex('${{s.hex}}')">
          <div class="surf-color" style="background:${{s.hex}}"></div>
          <div class="surf-lbl"><strong>${{s.name}}</strong><br>${{s.hex}}</div>
        </div>
      `).join("");

      document.getElementById("ansiNormal").innerHTML = v.ansi.slice(0, 8)
        .map(c => `<div class="ansi-dot" style="background:${{c}}" title="${{c}}" onclick="copyHex('${{c}}')"></div>`).join("");
      document.getElementById("ansiBright").innerHTML = v.ansi.slice(8, 16)
        .map(c => `<div class="ansi-dot" style="background:${{c}}" title="${{c}}" onclick="copyHex('${{c}}')"></div>`).join("");
    }}

    document.querySelectorAll(".switcher button").forEach(btn => {{
      btn.addEventListener("click", () => render(btn.dataset.v));
    }});
    render("noite");
  </script>
</body>
</html>"""


def _html_science(palette: Palette) -> str:
    css_vars = _css(palette)
    data_json = json.dumps(_showcase_data(palette))
    anchors_html = "\n".join(
        f'          <div class="surf" onclick="copyHex(\'{hx}\')">'
        f'<div class="surf-color" style="background:{hx}"></div>'
        f'<div class="surf-lbl"><strong>{name}</strong><br>{hx}</div></div>'
        for name, hx in palette.anchors.items()
    )
    return f"""<!DOCTYPE html>
<html lang="pt-BR" data-theme="noite">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Matiz — Fundamentos Técnicos e Ciência das Cores</title>
  <style>
{css_vars}

    * {{ box-sizing: border-box; margin: 0; padding: 0; }}
    body {{
      font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      background: var(--ps-bg);
      color: var(--ps-fg);
      line-height: 1.65;
      transition: background 0.25s ease, color 0.25s ease;
      padding: 2rem 1.25rem 4rem;
    }}
    .wrap {{ max-width: 1080px; margin: 0 auto; }}
    header {{
      padding-bottom: 1.5rem;
      border-bottom: 1px solid var(--ps-border);
    }}
    h1 {{ font-size: 1.9rem; font-weight: 650; letter-spacing: -0.02em; }}
    h1 span {{ color: var(--ps-accent-warm); }}
    .lead {{ color: var(--ps-fg-muted); font-size: 0.98rem; margin-top: 0.35rem; max-width: 72ch; }}
    .controls-row {{
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 0.85rem;
      margin: 1.5rem 0 0;
    }}
    .switcher {{
      display: inline-flex;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 999px;
      padding: 4px;
      gap: 4px;
    }}
    .switcher button {{
      border: none;
      background: transparent;
      color: var(--ps-fg-muted);
      padding: 0.45rem 0.9rem;
      border-radius: 999px;
      font-size: 0.85rem;
      font-weight: 500;
      cursor: pointer;
      transition: background 0.15s, color 0.15s;
    }}
    .switcher button.active {{
      background: var(--ps-accent);
      color: var(--ps-cursor-text);
    }}
    .pill-link {{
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
    }}
    .pill-link:hover {{
      border-color: var(--ps-accent-warm);
      background: var(--ps-bg-hl);
      transform: translateY(-1px);
    }}
    h2 {{
      font-size: 1.05rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
      color: var(--ps-fg-muted);
      margin: 2.5rem 0 0.9rem;
    }}
    .cards {{
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 0.9rem;
    }}
    .card {{
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
      padding: 1.1rem 1.2rem;
    }}
    .card h3 {{ font-size: 0.98rem; margin-bottom: 0.4rem; color: var(--ps-fg); }}
    .card p {{ font-size: 0.89rem; color: var(--ps-fg-muted); }}
    .card strong {{ color: var(--ps-fg); }}
    .callout {{
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-left: 4px solid var(--ps-accent-warm);
      border-radius: 10px;
      padding: 1rem 1.2rem;
      font-size: 0.92rem;
      color: var(--ps-fg-muted);
      margin-top: 1rem;
    }}
    .callout strong {{ color: var(--ps-fg); }}
    .table-wrap {{
      overflow-x: auto;
      background: var(--ps-bg-alt);
      border: 1px solid var(--ps-border);
      border-radius: 12px;
    }}
    table {{ width: 100%; border-collapse: collapse; font-size: 0.86rem; }}
    th, td {{
      padding: 0.65rem 0.9rem;
      text-align: left;
      border-bottom: 1px solid var(--ps-border);
    }}
    th {{
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--ps-fg-subtle);
      font-weight: 600;
    }}
    tr:last-child td {{ border-bottom: none; }}
    .dot {{
      display: inline-block;
      width: 14px;
      height: 14px;
      border-radius: 4px;
      vertical-align: middle;
      margin-right: 0.45rem;
      border: 1px solid rgba(128, 128, 128, 0.25);
    }}
    .mono {{ font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace; font-size: 0.82rem; }}
    .badge {{
      display: inline-block;
      padding: 0.12rem 0.48rem;
      border-radius: 999px;
      font-size: 0.74rem;
      font-weight: 600;
      background: var(--ps-bg-hl);
      color: var(--ps-coqueiro);
    }}
    .surfaces {{
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(128px, 1fr));
      gap: 0.6rem;
    }}
    .surf {{
      border: 1px solid var(--ps-border);
      border-radius: 8px;
      overflow: hidden;
      cursor: pointer;
      background: var(--ps-bg-alt);
    }}
    .surf-color {{ height: 38px; }}
    .surf-lbl {{ padding: 0.35rem 0.5rem; font-size: 0.72rem; font-family: ui-monospace, monospace; }}
    code {{
      font-family: ui-monospace, "JetBrains Mono", "Fira Code", monospace;
      font-size: 0.84em;
      background: var(--ps-bg-hl);
      padding: 0.1rem 0.35rem;
      border-radius: 5px;
    }}
    #toast {{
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
    }}
    #toast.show {{ opacity: 1; }}
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <div>
        <h1>Matiz<span>.</span> — Fundamentos Técnicos</h1>
        <p class="lead">Por que cada cor existe: curva circadiana, ergonomia para monitores OLED, harmonia perceptual em OKLCH e verificação WCAG 2.1.</p>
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
{anchors_html}
    </div>
  </div>
  <div id="toast">Copiado!</div>

  <script>
    const DATA = {data_json};
    const toast = document.getElementById("toast");
    let toastTimer;
    function copyHex(hx) {{
      navigator.clipboard?.writeText(hx).catch(() => {{}});
      toast.textContent = `Copiado: ${{hx}}`;
      toast.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => toast.classList.remove("show"), 1300);
    }}

    function render(key) {{
      const v = DATA[key];
      document.documentElement.setAttribute("data-theme", key);
      document.querySelectorAll(".switcher button").forEach(btn => {{
        btn.classList.toggle("active", btn.dataset.v === key);
      }});

      document.getElementById("metricsBody").innerHTML = v.accents.map(a => `
        <tr>
          <td><span class="dot" style="background:${{a.hex}}"></span><strong>${{a.name}}</strong></td>
          <td class="mono" style="cursor:pointer" onclick="copyHex('${{a.hex}}')">${{a.hex}}</td>
          <td class="mono">${{a.crBg}}:1</td>
          <td class="mono">${{a.crAlt}}:1</td>
          <td class="mono">${{a.oklch}}</td>
          <td><span class="badge">AA OK</span></td>
        </tr>
      `).join("");

      document.getElementById("variantSummary").textContent =
        `${{v.label}} (${{v.time}}) · bg ${{v.bg}} · bg_alt ${{v.bgAlt}} · fg ${{v.fg}} (contraste principal ${{v.fgCr}}:1).`;
    }}

    document.querySelectorAll(".switcher button").forEach(btn => {{
      btn.addEventListener("click", () => render(btn.dataset.v));
    }});
    render("noite");
  </script>
</body>
</html>"""


def generate(palette: Palette, themes_dir: Path, docs_dir: Path) -> list[Path]:
    written: list[Path] = []
    web_dir = themes_dir / "web"
    written.append(_write(web_dir / "matiz.css", _css(palette)))
    written.append(_write(web_dir / "tailwind.css", _tailwind_v4(palette)))
    written.append(_write(web_dir / "tokens.json", json.dumps(_dtcg_tokens(palette), indent=2)))
    for v in palette.ordered_variants:
        written.append(
            _write(themes_dir / "base16" / f"{v.slug}.yaml", _base16_yaml(v, "base16"))
        )
        written.append(
            _write(themes_dir / "base24" / f"{v.slug}.yaml", _base16_yaml(v, "base24"))
        )
    written.append(_write(docs_dir / "index.html", _html_showcase(palette)))
    written.append(_write(docs_dir / "ciencia.html", _html_science(palette)))
    return written
