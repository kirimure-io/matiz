"""WCAG 2.1 contrast, OKLCH harmony, and OLED ergonomics auditor."""

from __future__ import annotations

from dataclasses import dataclass

from .color import contrast_ratio, hex_to_oklch
from .loader import ACCENT_ORDER, Palette, Variant

# OLED ergonomics & WCAG 2.1 thresholds
OLED_BG_FORBIDDEN = {"#000000", "#ffffff"}
FG_CR_MIN = 9.5
FG_CR_MAX = 13.6
FG_MUTED_CR_MIN = 4.5
FG_SUBTLE_CR_MIN = 4.0
ACCENT_CR_BG_MIN = 4.5
ACCENT_CR_ALT_MIN = 4.2
ACCENT_MAX_CHROMA = 0.14
ACCENT_MAX_L_SPREAD = 0.11


@dataclass(frozen=True)
class CheckResult:
    variant: str
    item: str
    detail: str
    passed: bool


def audit_variant(variant: Variant) -> list[CheckResult]:
    results: list[CheckResult] = []
    bg = variant.bg
    bg_alt = variant.bg_alt

    # OLED canvas check
    results.append(
        CheckResult(
            variant.key,
            "oled:canvas",
            f"bg={bg} (sem #000000/#ffffff puro)",
            bg not in OLED_BG_FORBIDDEN,
        )
    )

    # Primary text OLED comfort band
    fg_cr = contrast_ratio(variant.fg, bg)
    results.append(
        CheckResult(
            variant.key,
            "text:fg",
            f"{variant.fg} em {bg} CR={fg_cr:.2f}:1 (alvo {FG_CR_MIN}..{FG_CR_MAX})",
            FG_CR_MIN <= fg_cr <= FG_CR_MAX,
        )
    )

    # Muted text AA
    muted_cr = contrast_ratio(variant.fg_muted, bg)
    results.append(
        CheckResult(
            variant.key,
            "text:fg_muted",
            f"{variant.fg_muted} em {bg} CR={muted_cr:.2f}:1 (>= {FG_MUTED_CR_MIN})",
            muted_cr >= FG_MUTED_CR_MIN,
        )
    )

    # Subtle / comment text
    subtle_cr = contrast_ratio(variant.fg_subtle, bg)
    results.append(
        CheckResult(
            variant.key,
            "text:fg_subtle",
            f"{variant.fg_subtle} em {bg} CR={subtle_cr:.2f}:1 (>= {FG_SUBTLE_CR_MIN})",
            subtle_cr >= FG_SUBTLE_CR_MIN,
        )
    )

    # Accent WCAG & OKLCH harmony checks
    lightnesses: list[float] = []
    for name in ACCENT_ORDER:
        hx = variant.accents[name]
        cr_bg = contrast_ratio(hx, bg)
        cr_alt = contrast_ratio(hx, bg_alt)
        lightness, chroma, hue = hex_to_oklch(hx)
        lightnesses.append(lightness)
        ok = (
            cr_bg >= ACCENT_CR_BG_MIN
            and cr_alt >= ACCENT_CR_ALT_MIN
            and chroma <= ACCENT_MAX_CHROMA
        )
        results.append(
            CheckResult(
                variant.key,
                f"accent:{name}",
                (
                    f"{hx} CR(bg)={cr_bg:.2f} CR(alt)={cr_alt:.2f} "
                    f"OKLCH=({lightness:.3f}, {chroma:.3f}, {hue:5.1f}°)"
                ),
                ok,
            )
        )

    l_spread = max(lightnesses) - min(lightnesses)
    results.append(
        CheckResult(
            variant.key,
            "harmony:L_spread",
            f"ΔL={l_spread:.3f} (<= {ACCENT_MAX_L_SPREAD:.3f})",
            l_spread <= ACCENT_MAX_L_SPREAD,
        )
    )

    return results


def audit_palette(palette: Palette) -> tuple[bool, list[CheckResult]]:
    all_results: list[CheckResult] = []
    for variant in palette.ordered_variants:
        all_results.extend(audit_variant(variant))
    return all(r.passed for r in all_results), all_results


def format_report(results: list[CheckResult]) -> str:
    lines: list[str] = []
    current: str | None = None
    for r in results:
        if r.variant != current:
            current = r.variant
            if lines:
                lines.append("")
            lines.append(f"=== {current.upper()} ===")
        status = "OK" if r.passed else "FALHA"
        lines.append(f"  [{status}] {r.item:<18s} {r.detail}")
    passed = sum(1 for r in results if r.passed)
    total = len(results)
    lines.append("")
    lines.append(f"Resumo: {passed}/{total} verificações aprovadas.")
    return "\n".join(lines)
