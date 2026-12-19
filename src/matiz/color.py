"""Pure-stdlib color science helpers (sRGB, WCAG 2.1, OKLCH, mixing)."""

from __future__ import annotations

import math


def normalize_hex(color: str) -> str:
    """Return a canonical lowercase '#rrggbb' string."""
    h = color.strip().lstrip("#").lower()
    if len(h) == 3:
        h = "".join(ch * 2 for ch in h)
    if len(h) != 6 or any(ch not in "0123456789abcdef" for ch in h):
        raise ValueError(f"Invalid hex color: {color!r}")
    return f"#{h}"


def hex_to_rgb(color: str) -> tuple[int, int, int]:
    """Convert '#rrggbb' to integer (R, G, B) tuple in 0..255."""
    h = normalize_hex(color)[1:]
    return int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)


def hex_to_rgb_norm(color: str) -> tuple[float, float, float]:
    """Convert '#rrggbb' to float (r, g, b) tuple in 0.0..1.0."""
    r, g, b = hex_to_rgb(color)
    return r / 255.0, g / 255.0, b / 255.0


def rgb_to_hex(r: int, g: int, b: int) -> str:
    """Convert integer (R, G, B) in 0..255 to '#rrggbb'."""
    return f"#{max(0, min(255, r)):02x}{max(0, min(255, g)):02x}{max(0, min(255, b)):02x}"


def hex_no_hash(color: str) -> str:
    """Return 'rrggbb' without leading '#'."""
    return normalize_hex(color)[1:]


def hex_rgba(color: str, alpha: float) -> str:
    """Return CSS rgba(r, g, b, a) string."""
    r, g, b = hex_to_rgb(color)
    return f"rgba({r}, {g}, {b}, {alpha:.2f})"


def mix(color_a: str, color_b: str, weight: float) -> str:
    """Blend color_a toward color_b by weight in 0.0..1.0 (sRGB)."""
    ra, ga, ba = hex_to_rgb(color_a)
    rb, gb, bb = hex_to_rgb(color_b)
    w = max(0.0, min(1.0, weight))
    return rgb_to_hex(
        round(ra * (1.0 - w) + rb * w),
        round(ga * (1.0 - w) + gb * w),
        round(ba * (1.0 - w) + bb * w),
    )


def _srgb_to_linear(channel: float) -> float:
    if channel <= 0.04045:
        return channel / 12.92
    return ((channel + 0.055) / 1.055) ** 2.4


def relative_luminance(color: str) -> float:
    """Compute WCAG 2.1 relative luminance for '#rrggbb'."""
    r, g, b = (_srgb_to_linear(c) for c in hex_to_rgb_norm(color))
    return 0.2126 * r + 0.7152 * g + 0.0722 * b


def contrast_ratio(fg: str, bg: str) -> float:
    """Compute WCAG 2.1 contrast ratio between two '#rrggbb' colors."""
    l1 = relative_luminance(fg)
    l2 = relative_luminance(bg)
    hi, lo = max(l1, l2), min(l1, l2)
    return (hi + 0.05) / (lo + 0.05)


def hex_to_oklch(color: str) -> tuple[float, float, float]:
    """Convert sRGB '#rrggbb' to OKLCH (L in 0..1, C >= 0, H in 0..360)."""
    r, g, b = (_srgb_to_linear(c) for c in hex_to_rgb_norm(color))
    l = 0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b
    m = 0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b
    s = 0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b
    l_ = math.copysign(abs(l) ** (1.0 / 3.0), l)
    m_ = math.copysign(abs(m) ** (1.0 / 3.0), m)
    s_ = math.copysign(abs(s) ** (1.0 / 3.0), s)
    lightness = 0.2104542553 * l_ + 0.7936177850 * m_ - 0.0040720468 * s_
    a = 1.9779984951 * l_ - 2.4285922050 * m_ + 0.4505937099 * s_
    b_ = 0.0259040371 * l_ + 0.7827717662 * m_ - 0.8086757660 * s_
    chroma = math.hypot(a, b_)
    hue = math.degrees(math.atan2(b_, a)) % 360.0
    return lightness, chroma, hue
