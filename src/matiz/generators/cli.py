"""CLI & TUI tool generators (tmux, fzf, bat, delta, lazygit, Starship)."""

from __future__ import annotations

from pathlib import Path
from xml.sax.saxutils import escape

from ..color import mix
from ..loader import Palette, Variant


def _write(path: Path, content: str) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content.rstrip() + "\n", encoding="utf-8")
    return path


def _tmux(v: Variant) -> str:
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            f"# Inclua no ~/.tmux.conf: source-file /caminho/para/{v.slug}.conf",
            f'set -g status-style "fg={v.fg_muted},bg={v.bg_alt}"',
            f'set -g status-left "#[fg={v.cursor_text},bg={v.ui["accent"]},bold] #S #[fg={v.ui["accent"]},bg={v.bg_alt}] "',
            f'set -g status-right "#[fg={v.fg_subtle}]%H:%M #[fg={v.cursor_text},bg={v.ui["accent_warm"]},bold] #h "',
            f'set -g window-status-style "fg={v.fg_subtle},bg={v.bg_alt}"',
            f'set -g window-status-current-style "fg={v.fg_bright},bg={v.bg_visual},bold"',
            'set -g window-status-format " #I:#W "',
            'set -g window-status-current-format " #I:#W "',
            f'set -g pane-border-style "fg={v.border}"',
            f'set -g pane-active-border-style "fg={v.ui["accent"]}"',
            f'set -g message-style "fg={v.fg_bright},bg={v.bg_elevated}"',
            f'set -g message-command-style "fg={v.cursor_text},bg={v.ui["accent_warm"]}"',
            f'set -g mode-style "fg={v.fg_bright},bg={v.bg_visual}"',
            f'set -g display-panes-active-colour "{v.ui["accent_warm"]}"',
            f'set -g display-panes-colour "{v.ui["accent"]}"',
            f'set -g clock-mode-colour "{v.ui["accent"]}"',
        ]
    )


def _fzf(v: Variant) -> str:
    colors = ",".join(
        [
            f"fg:{v.fg}",
            f"bg:{v.bg}",
            f"hl:{v.accents['farol']}",
            f"fg+:{v.fg_bright}",
            f"bg+:{v.bg_hl}",
            f"hl+:{v.accents_bright['farol']}",
            f"info:{v.accents['oceano']}",
            f"prompt:{v.accents['lagoa']}",
            f"pointer:{v.ui['accent_warm']}",
            f"marker:{v.accents['coqueiro']}",
            f"spinner:{v.accents['jacaranda']}",
            f"header:{v.fg_muted}",
            f"border:{v.border}",
            f"label:{v.fg_muted}",
        ]
    )
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            f"# Uso: source /caminho/para/{v.slug}.sh",
            f'export FZF_DEFAULT_OPTS="${{FZF_DEFAULT_OPTS:-}} --color={colors}"',
        ]
    )


def _bat_tmtheme(v: Variant) -> str:
    a = v.accents

    def rule(name: str, scope: str, fg: str, font_style: str = "") -> str:
        style_xml = (
            f"\n        <key>fontStyle</key>\n        <string>{escape(font_style)}</string>"
            if font_style
            else ""
        )
        return f"""    <dict>
      <key>name</key>
      <string>{escape(name)}</string>
      <key>scope</key>
      <string>{escape(scope)}</string>
      <key>settings</key>
      <dict>
        <key>foreground</key>
        <string>{fg}</string>{style_xml}
      </dict>
    </dict>"""

    rules = "\n".join(
        [
            rule("Comment", "comment, punctuation.definition.comment", v.fg_subtle, "italic"),
            rule("String", "string, string.quoted", a["coqueiro"]),
            rule("Number & Constant", "constant.numeric, constant.language, constant.other", a["dende"]),
            rule("Keyword", "keyword, storage.type, storage.modifier", a["hibisco"]),
            rule("Operator", "keyword.operator", a["lagoa"]),
            rule("Function", "entity.name.function, support.function", a["oceano"]),
            rule("Type & Class", "entity.name.type, entity.name.class, support.type", a["farol"]),
            rule("Import & Macro", "keyword.control.import, meta.preprocessor, entity.name.namespace", a["jacaranda"]),
            rule("Tag", "entity.name.tag", a["oceano"]),
            rule("Attribute", "entity.other.attribute-name, variable.other.property", a["lagoa"]),
            rule("Builtin Variable", "variable.language", a["pitanga"], "italic"),
            rule("Heading", "markup.heading", a["oceano"], "bold"),
            rule("Invalid", "invalid", v.semantic["error"], "underline"),
        ]
    )

    return f"""<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>name</key>
  <string>{escape(v.display_name)}</string>
  <key>author</key>
  <string>kirimure.io</string>
  <key>settings</key>
  <array>
    <dict>
      <key>settings</key>
      <dict>
        <key>background</key>
        <string>{v.bg}</string>
        <key>foreground</key>
        <string>{v.fg}</string>
        <key>caret</key>
        <string>{v.cursor}</string>
        <key>selection</key>
        <string>{v.bg_visual}</string>
        <key>lineHighlight</key>
        <string>{v.bg_hl}</string>
        <key>gutterForeground</key>
        <string>{v.fg_subtle}</string>
      </dict>
    </dict>
{rules}
  </array>
</dict>
</plist>"""


def _delta_gitconfig(palette: Palette) -> str:
    sections = [
        "# Temas Matiz para git-delta",
        "# Inclua no ~/.gitconfig:",
        "#   [include]",
        "#     path = /caminho/para/matiz.gitconfig",
        "#   [delta]",
        "#     features = matiz-noite",
        "",
    ]
    for v in palette.ordered_variants:
        plus_bg = mix(v.bg, v.semantic["diff_add"], 0.16)
        plus_emph_bg = mix(v.bg, v.semantic["diff_add"], 0.30)
        minus_bg = mix(v.bg, v.semantic["diff_delete"], 0.16)
        minus_emph_bg = mix(v.bg, v.semantic["diff_delete"], 0.30)
        sections.extend(
            [
                f'[delta "{v.slug}"]',
                f"  dark = {'true' if v.is_dark else 'false'}",
                f"  light = {'false' if v.is_dark else 'true'}",
                f'  syntax-theme = "{v.display_name}"',
                f'  file-style = bold "{v.accents["oceano"]}"',
                f'  file-decoration-style = "{v.border}" ul',
                f'  hunk-header-style = file line-number syntax "{v.fg_muted}"',
                f'  hunk-header-decoration-style = "{v.border}" box',
                f'  line-numbers-left-style = "{v.fg_subtle}"',
                f'  line-numbers-right-style = "{v.fg_subtle}"',
                f'  line-numbers-minus-style = "{v.semantic["diff_delete"]}"',
                f'  line-numbers-plus-style = "{v.semantic["diff_add"]}"',
                f'  line-numbers-zero-style = "{v.fg_subtle}"',
                f'  plus-style = syntax "{plus_bg}"',
                f'  plus-emph-style = syntax "{plus_emph_bg}"',
                f'  minus-style = syntax "{minus_bg}"',
                f'  minus-emph-style = syntax "{minus_emph_bg}"',
                f'  blame-palette = "{v.bg}" "{v.bg_alt}" "{v.bg_hl}" "{v.bg_elevated}"',
                "",
            ]
        )
    return "\n".join(sections)


def _lazygit(v: Variant) -> str:
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            "gui:",
            "  theme:",
            "    activeBorderColor:",
            f'      - "{v.ui["accent"]}"',
            "      - bold",
            "    inactiveBorderColor:",
            f'      - "{v.border}"',
            "    searchingActiveBorderColor:",
            f'      - "{v.ui["accent_warm"]}"',
            "    optionsTextColor:",
            f'      - "{v.accents["oceano"]}"',
            "    selectedLineBgColor:",
            f'      - "{v.bg_visual}"',
            "    inactiveViewSelectedLineBgColor:",
            f'      - "{v.bg_hl}"',
            "    cherryPickedCommitFgColor:",
            f'      - "{v.cursor_text}"',
            "    cherryPickedCommitBgColor:",
            f'      - "{v.accents["jacaranda"]}"',
            "    markedBaseCommitFgColor:",
            f'      - "{v.cursor_text}"',
            "    markedBaseCommitBgColor:",
            f'      - "{v.accents["farol"]}"',
            "    unstagedChangesColor:",
            f'      - "{v.semantic["error"]}"',
            "    defaultFgColor:",
            f'      - "{v.fg}"',
        ]
    )


def _starship(palette: Palette) -> str:
    lines = [
        "# Paletas Matiz para Starship",
        '# Defina: palette = "matiz_noite" (ou matiz_alvorada / matiz_dia / matiz_entardecer)',
        "",
    ]
    for v in palette.ordered_variants:
        lines.extend(
            [
                f"[palettes.matiz_{v.key}]",
                f'bg = "{v.bg}"',
                f'bg_alt = "{v.bg_alt}"',
                f'bg_elevated = "{v.bg_elevated}"',
                f'fg = "{v.fg}"',
                f'fg_muted = "{v.fg_muted}"',
                f'fg_subtle = "{v.fg_subtle}"',
                f'oceano = "{v.accents["oceano"]}"',
                f'lagoa = "{v.accents["lagoa"]}"',
                f'coqueiro = "{v.accents["coqueiro"]}"',
                f'farol = "{v.accents["farol"]}"',
                f'dende = "{v.accents["dende"]}"',
                f'pitanga = "{v.accents["pitanga"]}"',
                f'hibisco = "{v.accents["hibisco"]}"',
                f'jacaranda = "{v.accents["jacaranda"]}"',
                f'accent_warm = "{v.ui["accent_warm"]}"',
                "",
            ]
        )
    return "\n".join(lines)


def generate(palette: Palette, out_dir: Path) -> list[Path]:
    written: list[Path] = []
    for v in palette.ordered_variants:
        written.append(_write(out_dir / "tmux" / f"{v.slug}.conf", _tmux(v)))
        written.append(_write(out_dir / "fzf" / f"{v.slug}.sh", _fzf(v)))
        written.append(
            _write(out_dir / "bat" / f"Matiz{v.pascal_name}.tmTheme", _bat_tmtheme(v))
        )
        written.append(_write(out_dir / "lazygit" / f"{v.slug}.yml", _lazygit(v)))
    written.append(_write(out_dir / "delta" / "matiz.gitconfig", _delta_gitconfig(palette)))
    written.append(_write(out_dir / "starship" / "matiz.toml", _starship(palette)))
    return written
