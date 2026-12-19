"""Pontos de entrada CLI para compilar e auditar o Matiz."""

from __future__ import annotations

from pathlib import Path
import sys

from .audit import audit_palette, format_report
from .generators import cli as cli_gen
from .generators import editors as editors_gen
from .generators import terminals as terminals_gen
from .generators import web as web_gen
from .loader import Palette, load_palette

ROOT_DIR = Path(__file__).resolve().parents[2]


def build_all(palette: Palette, out_root: Path) -> list[Path]:
    """Generate all theme artifacts under out_root/themes and out_root/docs."""
    written: list[Path] = []
    themes_dir = out_root / "themes"
    docs_dir = out_root / "docs"
    written.extend(terminals_gen.generate(palette, themes_dir / "terminals"))
    written.extend(editors_gen.generate(palette, themes_dir / "editors"))
    written.extend(cli_gen.generate(palette, themes_dir / "cli"))
    written.extend(web_gen.generate(palette, themes_dir, docs_dir))
    return written


def build_main() -> int:
    palette = load_palette()
    written = build_all(palette, ROOT_DIR)
    print(f"Gerados {len(written)} arquivos do Matiz:")
    for path in written:
        try:
            rel = path.relative_to(ROOT_DIR)
        except ValueError:
            rel = path
        print(f"  - {rel}")
    return 0


def audit_main() -> int:
    palette = load_palette()
    ok, results = audit_palette(palette)
    print(format_report(results))
    return 0 if ok else 1


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "audit":
        raise SystemExit(audit_main())
    raise SystemExit(build_main())
