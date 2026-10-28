#!/usr/bin/env python3
"""Writes the share images of the speed comparison.

Usage: share-images.py SCHEMA.json VALIDATOR.json CONSUMER.json

The arguments are the same median files as for speed-charts.py. The script
uses the data functions of speed-charts.py, so the cards give the same numbers
as docs/benchmarks/speed.md. It writes four 1200x675 cards, each in a light
and a dark version, to docs/images/share. The cards use plain words and leave
out the benchmark names and settings.

To make a PNG at twice the size, open a card in a browser, for example:

  chrome --headless=new --window-size=1200,675 --force-device-scale-factor=2 \\
    --screenshot=card.png file:///absolute/path/to/card.svg
"""

import importlib.util
import math
import pathlib
import statistics
import sys

from svgchart import DARK, FONT, LIGHT, bar, esc, text


def load_charts():
    path = pathlib.Path(__file__).with_name("speed-charts.py")
    spec = importlib.util.spec_from_file_location("speed_charts", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


charts = load_charts()

OUT = charts.IMAGES / "share"
WIDTH, HEIGHT, PAD = 1200, 675, 64
RIGHT = WIDTH - PAD
LINK = "github.com/happytoolin/velo"

# Plain names of the struct fixtures, in the order of VALIDATOR_WORKLOADS.
STRUCT_NAMES = {
    "Text": ("Text fields", "12 string checks"),
    "Bounds": ("Number limits", "13 number and field comparisons"),
    "Batch": ("Batch of records", "3 nested records in a list"),
    "Checkout": ("Checkout order", "addresses, line items, optional fields"),
    "Patch": ("Partial update", "5 optional fields"),
}

RULE_ROWS = [
    (0, 1, "Velo slower"),
    (1, 2, "1× to 2× faster"),
    (2, 5, "2× to 5× faster"),
    (5, 10, "5× to 10× faster"),
    (10, 20, "10× to 20× faster"),
    (20, math.inf, "20× or more faster"),
]


def hero(value):
    """A ratio for a headline: one decimal under 10, without a trailing .0."""
    shown = f"{value:.1f}" if value < 10 else f"{value:.0f}"
    return shown.removesuffix(".0")


def machine(meta):
    return f'{meta["cpu"]} · Go {meta["go"].removeprefix("go")} · one CPU core · {charts.day(meta["date"])}'


def card(theme, title, subtitle, note, meta, body):
    """A full-bleed card with the brand line, the title, and two footer lines."""
    head = [
        f'<rect width="{WIDTH}" height="{HEIGHT}" class="card" style="stroke: none"/>',
        f'<rect x="{PAD}" y="58" width="16" height="16" rx="4" class="accent"/>',
        f'<text x="{PAD + 26}" y="72" font-size="20"><tspan class="t1" font-weight="700">Velo</tspan>'
        f'<tspan class="t3" dx="10">Validation for Go</tspan></text>',
        text(PAD, 148, title, "t1", 44, 700),
    ]
    head += [text(PAD, 192 + 30 * i, line, "t2", 22) for i, line in enumerate(subtitle)]
    foot = [
        text(PAD, 606, note, "t3", 16),
        text(PAD, 634, machine(meta), "t3", 16),
        text(RIGHT, 634, LINK, "t2", 16, 600, "end"),
    ]
    style = LIGHT if theme == "light" else DARK
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{WIDTH}" height="{HEIGHT}" viewBox="0 0 {WIDTH} {HEIGHT}" '
        f'font-family=\'{FONT}\' role="img" aria-labelledby="title">\n'
        f'<title id="title">{esc(title)}</title>\n<style>\n{style}</style>\n' + "\n".join(head + body + foot) + "\n</svg>\n"
    )


def schema_medians(meta, rows):
    """(name, version, median ratio, is Velo) of each library in accept-or-reject mode, fastest first."""
    out = []
    for engine, name, module in charts.SCHEMA_LIBS:
        ratios = charts.schema_ratios(rows, "BenchmarkSchemaAcceptance", engine)
        out.append((name, meta["modules"].get(module, "") if module else "", statistics.median(ratios), engine == "Velo"))
    return sorted(out, key=lambda r: r[2])


def struct_ratios(rows):
    """go-playground time ÷ Velo time for each struct case, with the generated decoder."""
    return [
        charts.validator_rows(rows, b, w, s, "GoPlayground/DecodeAllIssues")["ns"]
        / charts.validator_rows(rows, b, w, s, "Velo/GeneratedDecodeAllIssues")["ns"]
        for b, w, _ in charts.VALIDATOR_WORKLOADS
        for s in charts.STATES
    ]


def overview_card(theme, schema_meta, schema, struct, rules):
    medians = [m for _, _, m, velo in schema_medians(schema_meta, schema) if not velo]
    others = [
        charts.schema_row(schema, "BenchmarkSchemaAcceptance", w, "valid", e)["allocs"]
        for w, _ in charts.SCHEMA_WORKLOADS
        for e, _, _ in charts.SCHEMA_LIBS[1:]
    ]
    velo = max(charts.schema_row(schema, "BenchmarkSchemaAcceptance", w, "valid", "Velo")["allocs"] for w, _ in charts.SCHEMA_WORKLOADS)
    tiles = [
        ("JSON Schema", f"{hero(min(medians))}–{hero(max(medians))}×", ["faster than five other", "JSON Schema libraries"], "Median time per request"),
        ("Struct validation", f"{hero(statistics.median(struct_ratios(struct)))}×", ["faster than", "go-playground/validator"], "JSON decoding included"),
        ("Validation rules", f"{hero(statistics.median(r for _, r in rules))}×", ["faster on the median", f"of {len(rules)} shared rules"], "Compared with go-playground"),
        ("Memory", f"{velo:.0f}", ["allocations for a valid", "JSON Schema request"], f"Other libraries: {min(others):.0f} to {max(others):.0f}"),
    ]
    gap = 20
    width = (RIGHT - PAD - gap * (len(tiles) - 1)) / len(tiles)
    body = []
    for i, (kicker, value, lines, detail) in enumerate(tiles):
        x, y = PAD + i * (width + gap), 268
        inner = round(x + 24, 1)
        body.append(f'<rect x="{x:.1f}" y="{y}" width="{width:.1f}" height="290" rx="16" class="na"/>')
        body.append(f'<rect x="{inner}" y="{y + 28}" width="28" height="4" rx="2" class="accent"/>')
        body.append(text(inner, y + 64, kicker, "t2", 17, 600))
        body.append(text(inner, y + 148, value, "t1", 72, 700))
        body += [text(inner, y + 196 + 26 * j, line, "t1", 19, 600) for j, line in enumerate(lines)]
        body.append(text(inner, y + 262, detail, "t3", 15))
    return card(
        theme,
        "Fast, strict validation for Go",
        ["Velo compared with popular Go libraries on the same JSON requests."],
        "Each library gets the same requests and must give the same result.",
        schema_meta,
        body,
    )


def schema_card(theme, meta, rows):
    libs = schema_medians(meta, rows)
    others = [m for _, _, m, velo in libs if not velo]
    x0, top, row_h, thickness = 450, max(others), 50, 24
    track = RIGHT - 90 - x0
    y = 262
    body = [f'<line x1="{x0}" y1="{y}" x2="{x0}" y2="{y + row_h * len(libs)}" class="base" stroke-width="1"/>']
    for i, (name, version, median, velo) in enumerate(libs):
        ry = y + i * row_h + (row_h - thickness) / 2
        weight = 700 if velo else 400
        body.append(
            f'<text x="{PAD}" y="{ry + 18}" font-size="20"><tspan class="t1" font-weight="{weight}">{esc(name)}</tspan>'
            + (f'<tspan class="t3" font-size="15" dx="8">{esc(version)}</tspan>' if version else "")
            + "</text>"
        )
        length = track * median / top
        tip = f"{name}: {charts.times(median)} the time of Velo (median of 15 requests)"
        body.append(f"<g><title>{esc(tip)}</title>" + bar(x0, ry, length, thickness, "accent" if velo else "muted") + "</g>")
        shown = "1×" if velo else charts.times(median)
        body.append(text(round(x0 + length + 10, 1), ry + 18, shown, "t1" if velo else "t2", 19, 700 if velo else 400))
    return card(
        theme,
        f"{hero(min(others))}× to {hero(max(others))}× faster JSON Schema validation",
        ["Time to decode and validate a JSON request, compared with Velo.", "Shorter bars are faster."],
        "Median of 15 requests in five workloads, with valid and invalid input.",
        meta,
        body,
    )


def struct_card(theme, meta, rows):
    peer = meta["modules"]["github.com/go-playground/validator/v10"]
    modes = [("Velo/GeneratedDecodeAllIssues", "Velo", "accent"), ("GoPlayground/DecodeAllIssues", f"go-playground/validator {peer}", "muted")]
    x0, thickness, gap = 400, 18, 4
    times_ns = {(w, m): charts.validator_rows(rows, b, w, "valid", m)["ns"] for b, w, _ in charts.VALIDATOR_WORKLOADS for m, _, _ in modes}
    top = max(times_ns.values())
    track = RIGHT - 150 - x0
    body = []
    lx = x0
    for _, label, cls in modes:
        body.append(f'<rect x="{lx}" y="254" width="14" height="14" rx="3" class="{cls}"/>')
        body.append(text(lx + 22, 267, label, "t2", 17))
        lx += 22 + len(label) * 9 + 32
    y = 294
    body.append(f'<line x1="{x0}" y1="{y}" x2="{x0}" y2="{y + 60 * len(charts.VALIDATOR_WORKLOADS) - 16}" class="base" stroke-width="1"/>')
    for _, workload, _ in charts.VALIDATOR_WORKLOADS:
        name, description = STRUCT_NAMES[workload]
        body.append(text(PAD, y + 18, name, "t1", 19, 600))
        body.append(text(PAD, y + 39, description, "t3", 15))
        velo = times_ns[(workload, modes[0][0])]
        for j, (mode, label, cls) in enumerate(modes):
            value = times_ns[(workload, mode)]
            ry = y + j * (thickness + gap)
            length = track * value / top
            shown = charts.micro(value) if j == 0 else f"{charts.micro(value)} ({charts.times(value / velo)})"
            body.append(f"<g><title>{esc(f'{label}, {name}: {charts.micro(value)}')}</title>" + bar(x0, ry, length, thickness, cls) + "</g>")
            body.append(text(round(x0 + length + 10, 1), ry + 14, shown, "t1" if j == 0 else "t2", 16, 600 if j == 0 else 400))
        y += 60
    return card(
        theme,
        f"{hero(statistics.median(struct_ratios(rows)))}× faster struct validation",
        ["Decode a JSON request into a Go struct and check every rule.", "Time per valid request. Shorter bars are faster."],
        "Both libraries use the same rules and return the same issues.",
        meta,
        body,
    )


def rules_card(theme, meta, rules):
    counts = [sum(low <= r < high for _, r in rules) for low, high, _ in RULE_ROWS]
    x0, row_h, thickness = 300, 50, 24
    track = RIGHT - 110 - x0
    y = 262
    body = [f'<line x1="{x0}" y1="{y}" x2="{x0}" y2="{y + row_h * len(RULE_ROWS)}" class="base" stroke-width="1"/>']
    for i, ((_, _, label), count) in enumerate(zip(RULE_ROWS, counts)):
        ry = y + i * row_h + (row_h - thickness) / 2
        body.append(text(PAD, ry + 18, label, "t1", 19))
        length = track * count / max(counts)
        body.append(f"<g><title>{esc(f'{label}: {count} rules')}</title>" + bar(x0, ry, length, thickness, "accent") + "</g>")
        body.append(text(round(x0 + length + 10, 1), ry + 18, f"{count} rules" if count != 1 else "1 rule", "t2", 18))
    return card(
        theme,
        f"{hero(statistics.median(r for _, r in rules))}× faster on the median rule",
        [f"{len(rules)} rules that Velo shares with go-playground/validator,", "checked with inputs from its own test suite."],
        "Each rule checks values that are already decoded.",
        meta,
        body,
    )


def main():
    if len(sys.argv) != 4:
        raise SystemExit(__doc__)
    schema_meta, schema = charts.load(sys.argv[1])
    validator_meta, validator = charts.load(sys.argv[2])
    _, consumer = charts.load(sys.argv[3])
    validator |= consumer
    rules, _ = charts.matrix_rules()
    OUT.mkdir(exist_ok=True)
    for theme in ("light", "dark"):
        cards = {
            "velo-overview": overview_card(theme, schema_meta, schema, validator, rules),
            "velo-json-schema": schema_card(theme, schema_meta, schema),
            "velo-structs": struct_card(theme, validator_meta, validator),
            "velo-rules": rules_card(theme, validator_meta, rules),
        }
        for name, content in cards.items():
            (OUT / f"{name}-{theme}.svg").write_text(content)


if __name__ == "__main__":
    main()
