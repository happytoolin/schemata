"""Shared SVG parts of the benchmark charts.

The charts use light and dark tokens in one style block, so each SVG follows
the color scheme of the page that shows it. Schemata is blue, and the other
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


def label(x, y, name, size, strong=False, extra="", extra_size=None):
    """A name in primary ink and an optional extra part in muted ink after it."""
    weight = 700 if strong else 400
    out = f'<text x="{x}" y="{y}" font-size="{size}"><tspan class="t1" font-weight="{weight}">{esc(name)}</tspan>'
    if extra:
        out += f'<tspan class="t3" font-size="{extra_size or size}" dx="10">{esc(extra)}</tspan>'
    return out + "</text>"


# The page layout of every chart: margins, the brand line, the title, and the
# subtitle lines. The content starts at content_top(subtitle).
WIDTH, PAD = 1200, 64
RIGHT = WIDTH - PAD
LINK = "github.com/happytoolin/schemata"


def content_top(subtitle):
    return 192 + 30 * len(subtitle) + 40


def notes_top(height, notes):
    """The baseline of the first note when the image height is fixed."""
    return height - 41 - 28 * (len(notes) - 1)


def fit_rows(row_h, y, count, height, notes):
    """The row height for count rows from y. With a fixed image height, the
    rows shrink to end 48px above the first note."""
    return row_h if height is None else min(row_h, (notes_top(height, notes) - 48 - y) / count)


def page(title, subtitle, body, end, notes, theme=None, height=None):
    """A chart page: the brand line, a headline title, a plain subtitle, the
    content in body, and notes in plain words at the bottom.

    The content ends at end. The last note line also holds the repository link.
    With no theme, the image follows the color scheme of the page that shows it,
    and it has a card edge. "light" or "dark" fixes the theme and fills the
    image, for a file to share. A height fixes the image height, and the notes
    then sit at the bottom.
    """
    if height is None:
        first = end + 48
        height = first + 28 * (len(notes) - 1) + 42
    else:
        first = notes_top(height, notes)
    last = first + 28 * (len(notes) - 1)
    if theme is None:
        style, frame = STYLE, f'<rect x="0.5" y="0.5" width="{WIDTH - 1}" height="{height - 1}" rx="16" class="card"/>'
    else:
        style, frame = "\n" + (LIGHT if theme == "light" else DARK), f'<rect width="{WIDTH}" height="{height}" class="card" style="stroke: none"/>'
    head = [
        frame,
        f'<rect x="{PAD}" y="58" width="16" height="16" rx="4" class="accent"/>',
        f'<text x="{PAD + 26}" y="72" font-size="20"><tspan class="t1" font-weight="700">Schemata</tspan>'
        '<tspan class="t3" dx="10">Validation for Go</tspan></text>',
        text(PAD, 148, title, "t1", 44, 700),
    ]
    head += [text(PAD, 192 + 30 * i, line, "t2", 22) for i, line in enumerate(subtitle)]
    foot = [text(PAD, first + 28 * i, note, "t3", 16) for i, note in enumerate(notes)]
    foot.append(text(RIGHT, last, LINK, "t2", 16, 600, "end"))
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{height}" viewBox="0 0 {WIDTH} {height}" '
        f'font-family=\'{FONT}\' role="img" aria-labelledby="title">\n'
        f'<title id="title">{esc(title)}</title>\n<style>{style}</style>\n' + "\n".join(head + body + foot) + "\n</svg>\n"
    )


def value_bar(x0, y, length, thickness, cls, tooltip, value, size, strong=False, extra="", at=None):
    """A bar with its hover text, and its value after the data end or at x at.

    The value is in primary ink when strong and in secondary ink otherwise. An
    extra part follows in muted ink.
    """
    out = [f"<g><title>{esc(tooltip)}</title>" + bar(x0, y, length, thickness, cls) + "</g>"]
    tx, ty = round(x0 + length + 10 if at is None else at, 1), round(y + thickness / 2 + size * 0.36, 1)
    cls_value, weight = ("t1", 700) if strong else ("t2", 400)
    extra_part = f'<tspan class="t3" font-size="{size - 3}" dx="10">{esc(extra)}</tspan>' if extra else ""
    out.append(f'<text x="{tx}" y="{ty}" font-size="{size}"><tspan class="{cls_value}" font-weight="{weight}">{esc(value)}</tspan>{extra_part}</text>')
    return out


def baseline(x, y, height):
    return f'<line x1="{x}" y1="{y}" x2="{x}" y2="{round(y + height, 1)}" class="base" stroke-width="1"/>'


def bar(x, y, length, thickness, cls):
    """A bar with a square end at the baseline and a 4px rounded data end."""
    if length <= 0:
        return ""
    r = min(4, length, thickness / 2)
    return (
        f'<path class="{cls}" d="M{x},{y} h{length - r:.1f} a{r},{r} 0 0 1 {r},{r} '
        f'v{thickness - 2 * r} a{r},{r} 0 0 1 -{r},{r} h-{length - r:.1f} z"/>'
    )
