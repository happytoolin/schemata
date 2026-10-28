"""Shared SVG parts of the benchmark charts.

The charts use light and dark tokens in one style block, so each SVG follows
the color scheme of the page that shows it. Velo is blue, and the other
libraries are gray. An image for a fixed theme uses LIGHT or DARK alone.
"""

import textwrap

FONT = 'system-ui, -apple-system, "Segoe UI", Helvetica, Arial, sans-serif'

# Light tokens. The sequential steps go from the lowest bin to 100%.
LIGHT = """.card { fill: #fcfcfb; stroke: rgba(11,11,11,0.10); }
.t1 { fill: #0b0b0b; } .t2 { fill: #52514e; } .t3 { fill: #898781; }
.grid { stroke: #e1e0d9; } .base { stroke: #c3c2b7; }
.na { fill: #f0efec; }
.accent { fill: #2a78d6; } .muted { fill: #a8a7a0; }
.s0 { fill: #86b6ef; } .s1 { fill: #5598e7; } .s2 { fill: #2a78d6; } .s3 { fill: #1c5cab; } .s4 { fill: #104281; }
.on0, .on1 { fill: #0b0b0b; } .on2, .on3, .on4 { fill: #ffffff; }
"""

# Dark tokens: the same roles, stepped for the dark surface.
DARK = """.card { fill: #1a1a19; stroke: rgba(255,255,255,0.10); }
.t1 { fill: #f0efec; } .t2 { fill: #c3c2b7; } .t3 { fill: #898781; }
.grid { stroke: #2c2c2a; } .base { stroke: #383835; }
.na { fill: #262624; }
.accent { fill: #3987e5; } .muted { fill: #6b6a66; }
.s0 { fill: #184f95; } .s1 { fill: #256abf; } .s2 { fill: #3987e5; } .s3 { fill: #6da7ec; } .s4 { fill: #9ec5f4; }
.on0, .on1, .on2 { fill: #ffffff; } .on3, .on4 { fill: #0b0b0b; }
"""

STYLE = "\n" + LIGHT + "@media (prefers-color-scheme: dark) {\n" + textwrap.indent(DARK, "  ") + "}\n"


def esc(text):
    return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def text(x, y, value, cls, size, weight=400, anchor="start"):
    return f'<text x="{x}" y="{y}" class="{cls}" font-size="{size}" font-weight="{weight}" text-anchor="{anchor}">{esc(value)}</text>'


def svg(width, height, title, body):
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" '
        f'font-family=\'{FONT}\' role="img" aria-labelledby="title">\n'
        f"<title id=\"title\">{esc(title)}</title>\n<style>{STYLE}</style>\n"
        f'<rect x="0.5" y="0.5" width="{width - 1}" height="{height - 1}" rx="12" class="card"/>\n'
        + "\n".join(body)
        + "\n</svg>\n"
    )


def bar(x, y, length, thickness, cls):
    """A bar with a square end at the baseline and a 4px rounded data end."""
    if length <= 0:
        return ""
    r = min(4, length, thickness / 2)
    return (
        f'<path class="{cls}" d="M{x},{y} h{length - r:.1f} a{r},{r} 0 0 1 {r},{r} '
        f'v{thickness - 2 * r} a{r},{r} 0 0 1 -{r},{r} h-{length - r:.1f} z"/>'
    )


def column(x, base, height, thickness, cls):
    """A vertical bar that stands on base, with a 4px rounded top."""
    if height <= 0:
        return ""
    r = min(4, height, thickness / 2)
    return (
        f'<path class="{cls}" d="M{x},{base} v-{height - r:.1f} a{r},{r} 0 0 1 {r},-{r} '
        f'h{thickness - 2 * r} a{r},{r} 0 0 1 {r},{r} v{height - r:.1f} z"/>'
    )
