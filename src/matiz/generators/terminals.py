"""Terminal emulator generators (Ghostty, Kitty, Alacritty, WezTerm, Foot, GNOME, Konsole)."""

from __future__ import annotations

from pathlib import Path

from ..color import hex_no_hash, hex_to_rgb
from ..loader import Palette, Variant


def _write(path: Path, content: str, executable: bool = False) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content.rstrip() + "\n", encoding="utf-8")
    if executable:
        path.chmod(0o755)
    return path


def _ghostty(v: Variant) -> str:
    lines = [
        f"# {v.display_name} — {v.subtitle}",
        f"# Horário: {v.time_of_day} | Ajustado para OLED",
        f"background = {v.bg}",
        f"foreground = {v.fg}",
        f"cursor-color = {v.cursor}",
        f"cursor-text = {v.cursor_text}",
        f"selection-background = {v.bg_visual}",
        f"selection-foreground = {v.fg_bright}",
        "",
    ]
    for idx, hx in enumerate(v.ansi_list):
        lines.append(f"palette = {idx}={hx}")
    return "\n".join(lines)


def _kitty(v: Variant) -> str:
    lines = [
        f"# {v.display_name} — {v.subtitle}",
        f"# Horário: {v.time_of_day} | Ajustado para OLED",
        f"foreground            {v.fg}",
        f"background            {v.bg}",
        f"selection_foreground  {v.fg_bright}",
        f"selection_background  {v.bg_visual}",
        f"cursor                {v.cursor}",
        f"cursor_text_color     {v.cursor_text}",
        f"url_color             {v.accents['oceano']}",
        "",
        f"active_border_color   {v.ui['accent']}",
        f"inactive_border_color {v.border}",
        f"bell_border_color     {v.ui['accent_warm']}",
        "",
        f"active_tab_foreground   {v.cursor_text}",
        f"active_tab_background   {v.ui['accent']}",
        f"inactive_tab_foreground {v.fg_muted}",
        f"inactive_tab_background {v.bg_alt}",
        f"tab_bar_background      {v.bg_alt}",
        "",
    ]
    for idx, hx in enumerate(v.ansi_list):
        lines.append(f"color{idx:<2d} {hx}")
    return "\n".join(lines)


def _alacritty(v: Variant) -> str:
    a = v.ansi
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            f"# Horário: {v.time_of_day} | Ajustado para OLED",
            "",
            "[colors.primary]",
            f'background = "{v.bg}"',
            f'foreground = "{v.fg}"',
            f'dim_foreground = "{v.fg_muted}"',
            f'bright_foreground = "{v.fg_bright}"',
            "",
            "[colors.cursor]",
            f'text = "{v.cursor_text}"',
            f'cursor = "{v.cursor}"',
            "",
            "[colors.selection]",
            f'text = "{v.fg_bright}"',
            f'background = "{v.bg_visual}"',
            "",
            "[colors.normal]",
            f'black = "{a["black"]}"',
            f'red = "{a["red"]}"',
            f'green = "{a["green"]}"',
            f'yellow = "{a["yellow"]}"',
            f'blue = "{a["blue"]}"',
            f'magenta = "{a["magenta"]}"',
            f'cyan = "{a["cyan"]}"',
            f'white = "{a["white"]}"',
            "",
            "[colors.bright]",
            f'black = "{a["bright_black"]}"',
            f'red = "{a["bright_red"]}"',
            f'green = "{a["bright_green"]}"',
            f'yellow = "{a["bright_yellow"]}"',
            f'blue = "{a["bright_blue"]}"',
            f'magenta = "{a["bright_magenta"]}"',
            f'cyan = "{a["bright_cyan"]}"',
            f'white = "{a["bright_white"]}"',
        ]
    )


def _wezterm(v: Variant) -> str:
    normals = ", ".join(f'"{hx}"' for hx in v.ansi_list[:8])
    brights = ", ".join(f'"{hx}"' for hx in v.ansi_list[8:])
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            "[colors]",
            f'foreground = "{v.fg}"',
            f'background = "{v.bg}"',
            f'cursor_bg = "{v.cursor}"',
            f'cursor_fg = "{v.cursor_text}"',
            f'cursor_border = "{v.cursor}"',
            f'selection_fg = "{v.fg_bright}"',
            f'selection_bg = "{v.bg_visual}"',
            f'scrollbar_thumb = "{v.border}"',
            f'split = "{v.border}"',
            f"ansi = [{normals}]",
            f"brights = [{brights}]",
            "",
            "[metadata]",
            f'name = "{v.display_name}"',
            'author = "kirimure.io"',
        ]
    )


def _foot(v: Variant) -> str:
    a = v.ansi
    return "\n".join(
        [
            f"# {v.display_name} — {v.subtitle}",
            "[colors]",
            f"foreground={hex_no_hash(v.fg)}",
            f"background={hex_no_hash(v.bg)}",
            f"selection-foreground={hex_no_hash(v.fg_bright)}",
            f"selection-background={hex_no_hash(v.bg_visual)}",
            f"urls={hex_no_hash(v.accents['oceano'])}",
            f"regular0={hex_no_hash(a['black'])}",
            f"regular1={hex_no_hash(a['red'])}",
            f"regular2={hex_no_hash(a['green'])}",
            f"regular3={hex_no_hash(a['yellow'])}",
            f"regular4={hex_no_hash(a['blue'])}",
            f"regular5={hex_no_hash(a['magenta'])}",
            f"regular6={hex_no_hash(a['cyan'])}",
            f"regular7={hex_no_hash(a['white'])}",
            f"bright0={hex_no_hash(a['bright_black'])}",
            f"bright1={hex_no_hash(a['bright_red'])}",
            f"bright2={hex_no_hash(a['bright_green'])}",
            f"bright3={hex_no_hash(a['bright_yellow'])}",
            f"bright4={hex_no_hash(a['bright_blue'])}",
            f"bright5={hex_no_hash(a['bright_magenta'])}",
            f"bright6={hex_no_hash(a['bright_cyan'])}",
            f"bright7={hex_no_hash(a['bright_white'])}",
        ]
    )


def _gnome_terminal(v: Variant) -> str:
    pal_str = ", ".join(f"'{hx}'" for hx in v.ansi_list)
    profile_uuid = {
        "alvorada": "5a1a0001-0001-4000-8000-5a1f0a000001",
        "dia": "5a1a0002-0002-4000-8000-5a1f0a000002",
        "entardecer": "5a1a0003-0003-4000-8000-5a1f0a000003",
        "noite": "5a1a0004-0004-4000-8000-5a1f0a000004",
    }[v.key]
    return "\n".join(
        [
            "#!/usr/bin/env bash",
            "set -euo pipefail",
            f"# Instala o perfil {v.display_name} no GNOME Terminal via dconf",
            f'PROFILE_ID="{profile_uuid}"',
            'PROFILE_PATH="/org/gnome/terminal/legacy/profiles:/:${PROFILE_ID}"',
            'LIST_KEY="/org/gnome/terminal/legacy/profiles:/list"',
            "",
            'CURRENT_LIST="$(dconf read "${LIST_KEY}" || echo "[]")"',
            'if [[ "${CURRENT_LIST}" != *"${PROFILE_ID}"* ]]; then',
            '  if [[ "${CURRENT_LIST}" == "[]" || -z "${CURRENT_LIST}" ]]; then',
            '    dconf write "${LIST_KEY}" "[\'${PROFILE_ID}\']"',
            "  else",
            '    UPDATED="${CURRENT_LIST%]}"',
            '    dconf write "${LIST_KEY}" "${UPDATED}, \'${PROFILE_ID}\']"',
            "  fi",
            "fi",
            "",
            f'dconf write "${{PROFILE_PATH}}/visible-name" "\'{v.display_name}\'"',
            'dconf write "${PROFILE_PATH}/use-theme-colors" "false"',
            'dconf write "${PROFILE_PATH}/use-theme-transparency" "false"',
            f'dconf write "${{PROFILE_PATH}}/background-color" "\'{v.bg}\'"',
            f'dconf write "${{PROFILE_PATH}}/foreground-color" "\'{v.fg}\'"',
            'dconf write "${PROFILE_PATH}/cursor-colors-set" "true"',
            f'dconf write "${{PROFILE_PATH}}/cursor-background-color" "\'{v.cursor}\'"',
            f'dconf write "${{PROFILE_PATH}}/cursor-foreground-color" "\'{v.cursor_text}\'"',
            'dconf write "${PROFILE_PATH}/highlight-colors-set" "true"',
            f'dconf write "${{PROFILE_PATH}}/highlight-background-color" "\'{v.bg_visual}\'"',
            f'dconf write "${{PROFILE_PATH}}/highlight-foreground-color" "\'{v.fg_bright}\'"',
            f'dconf write "${{PROFILE_PATH}}/palette" "[{pal_str}]"',
            f'echo "Perfil {v.display_name} instalado (id: ${{PROFILE_ID}})"',
        ]
    )


def _rgb_csv(hx: str) -> str:
    r, g, b = hex_to_rgb(hx)
    return f"{r},{g},{b}"


def _konsole(v: Variant) -> str:
    lines = [
        "[General]",
        f"Description={v.display_name}",
        "Opacity=1",
        "Wallpaper=",
        "",
        "[Background]",
        f"Color={_rgb_csv(v.bg)}",
        "",
        "[BackgroundIntense]",
        f"Color={_rgb_csv(v.bg_alt)}",
        "",
        "[Foreground]",
        f"Color={_rgb_csv(v.fg)}",
        "",
        "[ForegroundIntense]",
        f"Color={_rgb_csv(v.fg_bright)}",
    ]
    for idx in range(8):
        lines.extend(
            [
                "",
                f"[Color{idx}]",
                f"Color={_rgb_csv(v.ansi_list[idx])}",
                "",
                f"[Color{idx}Intense]",
                f"Color={_rgb_csv(v.ansi_list[idx + 8])}",
            ]
        )
    return "\n".join(lines)


def generate(palette: Palette, out_dir: Path) -> list[Path]:
    written: list[Path] = []
    for v in palette.ordered_variants:
        written.append(_write(out_dir / "ghostty" / v.slug, _ghostty(v)))
        written.append(_write(out_dir / "kitty" / f"{v.slug}.conf", _kitty(v)))
        written.append(_write(out_dir / "alacritty" / f"{v.slug}.toml", _alacritty(v)))
        written.append(_write(out_dir / "wezterm" / f"{v.slug}.toml", _wezterm(v)))
        written.append(_write(out_dir / "foot" / f"{v.slug}.ini", _foot(v)))
        written.append(
            _write(
                out_dir / "gnome-terminal" / f"{v.slug}.sh",
                _gnome_terminal(v),
                executable=True,
            )
        )
        written.append(
            _write(
                out_dir / "konsole" / f"Matiz{v.pascal_name}.colorscheme",
                _konsole(v),
            )
        )
    return written
