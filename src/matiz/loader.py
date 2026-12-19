"""Carregador TOML e modelo tipado de dados para o Matiz."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
import tomllib

from .color import normalize_hex

DEFAULT_PALETTE_PATH = Path(__file__).resolve().parents[2] / "palette" / "matiz.toml"

VARIANT_ORDER = ("alvorada", "dia", "entardecer", "noite")
ACCENT_ORDER = (
    "oceano",
    "lagoa",
    "coqueiro",
    "farol",
    "dende",
    "pitanga",
    "hibisco",
    "jacaranda",
)
ANSI_ORDER = (
    "black",
    "red",
    "green",
    "yellow",
    "blue",
    "magenta",
    "cyan",
    "white",
    "bright_black",
    "bright_red",
    "bright_green",
    "bright_yellow",
    "bright_blue",
    "bright_magenta",
    "bright_cyan",
    "bright_white",
)


@dataclass(frozen=True)
class Variant:
    key: str
    label: str
    subtitle: str
    time_of_day: str
    appearance: str  # "light" or "dark"
    description: str
    surfaces: dict[str, str]
    text: dict[str, str]
    ui: dict[str, str]
    accents: dict[str, str]
    accents_bright: dict[str, str]
    semantic: dict[str, str]
    ansi: dict[str, str]

    @property
    def is_dark(self) -> bool:
        return self.appearance == "dark"

    @property
    def pascal_name(self) -> str:
        return self.label

    @property
    def slug(self) -> str:
        return f"matiz-{self.key}"

    @property
    def display_name(self) -> str:
        return f"Matiz {self.label}"

    @property
    def bg(self) -> str:
        return self.surfaces["bg"]

    @property
    def bg_alt(self) -> str:
        return self.surfaces["bg_alt"]

    @property
    def bg_elevated(self) -> str:
        return self.surfaces["bg_elevated"]

    @property
    def bg_hl(self) -> str:
        return self.surfaces["bg_hl"]

    @property
    def bg_visual(self) -> str:
        return self.surfaces["bg_visual"]

    @property
    def border(self) -> str:
        return self.surfaces["border"]

    @property
    def border_accent(self) -> str:
        return self.surfaces["border_accent"]

    @property
    def fg(self) -> str:
        return self.text["fg"]

    @property
    def fg_muted(self) -> str:
        return self.text["fg_muted"]

    @property
    def fg_subtle(self) -> str:
        return self.text["fg_subtle"]

    @property
    def fg_bright(self) -> str:
        return self.text["fg_bright"]

    @property
    def cursor(self) -> str:
        return self.text["cursor"]

    @property
    def cursor_text(self) -> str:
        return self.text["cursor_text"]

    @property
    def ansi_list(self) -> list[str]:
        return [self.ansi[name] for name in ANSI_ORDER]

    @property
    def base16_map(self) -> dict[str, str]:
        """Map variant tokens to classic Base16 slots (base00..base0F)."""
        if self.is_dark:
            return {
                "base00": self.bg,
                "base01": self.bg_alt,
                "base02": self.bg_visual,
                "base03": self.fg_subtle,
                "base04": self.fg_muted,
                "base05": self.fg,
                "base06": self.ansi["white"],
                "base07": self.fg_bright,
                "base08": self.accents["pitanga"],
                "base09": self.accents["dende"],
                "base0A": self.accents["farol"],
                "base0B": self.accents["coqueiro"],
                "base0C": self.accents["lagoa"],
                "base0D": self.accents["oceano"],
                "base0E": self.accents["jacaranda"],
                "base0F": self.accents["hibisco"],
            }
        return {
            "base00": self.bg,
            "base01": self.bg_alt,
            "base02": self.bg_hl,
            "base03": self.fg_subtle,
            "base04": self.fg_muted,
            "base05": self.fg,
            "base06": self.fg_bright,
            "base07": self.bg_elevated,
            "base08": self.accents["pitanga"],
            "base09": self.accents["dende"],
            "base0A": self.accents["farol"],
            "base0B": self.accents["coqueiro"],
            "base0C": self.accents["lagoa"],
            "base0D": self.accents["oceano"],
            "base0E": self.accents["jacaranda"],
            "base0F": self.accents["hibisco"],
        }

    @property
    def base24_map(self) -> dict[str, str]:
        """Extend Base16 with Base24 bright/elevated slots (base10..base17)."""
        b24 = dict(self.base16_map)
        b24.update(
            {
                "base10": self.ansi["black"],
                "base11": self.bg_elevated if not self.is_dark else self.ansi["black"],
                "base12": self.accents_bright["pitanga"],
                "base13": self.accents_bright["farol"],
                "base14": self.accents_bright["coqueiro"],
                "base15": self.accents_bright["lagoa"],
                "base16": self.accents_bright["oceano"],
                "base17": self.accents_bright["jacaranda"],
            }
        )
        return b24


@dataclass(frozen=True)
class Palette:
    meta: dict[str, str]
    anchors: dict[str, str]
    variants: dict[str, Variant]

    @property
    def ordered_variants(self) -> list[Variant]:
        return [self.variants[k] for k in VARIANT_ORDER]


def _norm_dict(mapping: dict[str, str]) -> dict[str, str]:
    return {k: normalize_hex(v) for k, v in mapping.items()}


def load_palette(path: Path | None = None) -> Palette:
    """Parse palette/salvador.toml into a validated Palette object."""
    palette_path = path or DEFAULT_PALETTE_PATH
    with palette_path.open("rb") as fh:
        raw = tomllib.load(fh)

    anchors = _norm_dict(raw["anchors"])
    variants: dict[str, Variant] = {}
    for key in VARIANT_ORDER:
        v = raw["variants"][key]
        variants[key] = Variant(
            key=key,
            label=v["label"],
            subtitle=v["subtitle"],
            time_of_day=v["time_of_day"],
            appearance=v["appearance"],
            description=v["description"],
            surfaces=_norm_dict(v["surfaces"]),
            text=_norm_dict(v["text"]),
            ui=_norm_dict(v["ui"]),
            accents=_norm_dict(v["accents"]),
            accents_bright=_norm_dict(v["accents_bright"]),
            semantic=_norm_dict(v["semantic"]),
            ansi=_norm_dict(v["ansi"]),
        )
    return Palette(meta=dict(raw["meta"]), anchors=anchors, variants=variants)
