"""Testes de validação dos invariantes e saídas geradas do Matiz."""

from __future__ import annotations

import json
from pathlib import Path
import tempfile
import tomllib
import unittest
import xml.etree.ElementTree as ET

from matiz.audit import audit_palette
from matiz.cli import build_all
from matiz.loader import VARIANT_ORDER, load_palette


EXPECTED_KIRIMURE_ANCHORS = {
    "oceano-azul": "#2c4f6e",
    "oceano-profundo": "#1b354d",
    "oceano-claro": "#3b668d",
    "oceano-brisa": "#6496c2",
    "por-do-sol-farol": "#d3a859",
    "por-do-sol-hover": "#b88d42",
    "areia-fina": "#e8d4b8",
    "areia-suave": "#f7efe4",
    "espuma-da-onda": "#dce5e8",
    "espuma-suave": "#edf3f5",
    "crista-da-onda": "#f5f4f0",
    "renda": "#ffffff",
    "noite-salvador": "#1a2a3a",
    "noite-profunda": "#121e2a",
    "noite-elevada": "#223446",
    "entardecer-ondina": "#4a5568",
    "chuva-em-salvador": "#718096",
    "luz-da-lua": "#f5f8fa",
    "brisa-cinza": "#cbd5e1",
    "nevoa-marinha": "#8ea3b5",
    "areia-noite": "#d5bfa1",
}


class TestMatiz(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.palette = load_palette()

    def test_kirimure_anchors_preserved(self) -> None:
        for key, expected in EXPECTED_KIRIMURE_ANCHORS.items():
            self.assertIn(key, self.palette.anchors)
            self.assertEqual(self.palette.anchors[key], expected)

    def test_four_circadian_variants_present(self) -> None:
        self.assertEqual(tuple(self.palette.variants.keys()), VARIANT_ORDER)

    def test_wcag_oklch_and_oled_audit_passes(self) -> None:
        ok, results = audit_palette(self.palette)
        failures = [f"{r.variant}:{r.item} -> {r.detail}" for r in results if not r.passed]
        self.assertTrue(ok, "Audit failures:\n" + "\n".join(failures))

    def test_build_and_parse_all_structured_outputs(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out_root = Path(tmp)
            written = build_all(self.palette, out_root)
            self.assertGreaterEqual(len(written), 60)

            for path in written:
                self.assertTrue(path.exists(), f"Missing generated file: {path}")
                content = path.read_text(encoding="utf-8")
                self.assertGreater(len(content), 0, f"Empty file: {path}")

                if path.suffix == ".json":
                    parsed = json.loads(content)
                    self.assertIsInstance(parsed, dict)
                elif path.suffix == ".toml":
                    with path.open("rb") as fh:
                        parsed = tomllib.load(fh)
                    self.assertIsInstance(parsed, dict)
                elif path.suffix == ".tmTheme":
                    root = ET.fromstring(content)
                    self.assertEqual(root.tag, "plist")

            # Spot-check showcase HTML contains all 4 variants and technical page link
            html = (out_root / "docs" / "index.html").read_text(encoding="utf-8")
            for key in VARIANT_ORDER:
                self.assertIn(f'data-v="{key}"', html)
            self.assertIn('href="ciencia.html"', html)

            science_html = (out_root / "docs" / "ciencia.html").read_text(encoding="utf-8")
            self.assertIn('href="index.html"', science_html)


if __name__ == "__main__":
    unittest.main()
