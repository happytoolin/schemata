#!/usr/bin/env python3
"""Writes the share images of the speed comparison.

Usage: share-images.py SCHEMA.json VALIDATOR.json CONSUMER.json

The arguments are the same median files as for speed-charts.py. The script
uses the charts of speed-charts.py, so the cards give the same numbers as
docs/benchmarks/speed.md. It writes four 1200x675 cards, each in a light
and a dark version, to docs/images/share. The cards use plain words and leave
out the benchmark names and settings.

To make a PNG at twice the size, open a card in a browser, for example:

  chrome --headless=new --window-size=1200,675 --force-device-scale-factor=2 \\
    --screenshot=card.png file:///absolute/path/to/card.svg
"""

import importlib.util
import pathlib
import statistics
import sys

from svgchart import PAD, RIGHT, baseline, label, page, text, value_bar


def load_charts():
    path = pathlib.Path(__file__).with_name("speed-charts.py")
    spec = importlib.util.spec_from_file_location("speed_charts", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


charts = load_charts()

OUT = charts.IMAGES / "share"
HEIGHT = 675


def overview_card(theme, schema_meta, schema, struct, rules):
    medians = [
        statistics.median(charts.schema_ratios(schema, "BenchmarkSchemaAcceptance", engine)) for engine, _, _ in charts.SCHEMA_LIBS[1:]
    ]
    others = [
        charts.schema_row(schema, "BenchmarkSchemaAcceptance", w, "valid", e)["allocs"]
        for w, _, _ in charts.schema_workloads(schema, "BenchmarkSchemaAcceptance")
        for e, _, _ in charts.SCHEMA_LIBS[1:]
    ]
    velo = [charts.schema_row(schema, "BenchmarkSchemaAcceptance", w, "valid", "Velo")["allocs"] for w, _, _ in charts.schema_workloads(schema, "BenchmarkSchemaAcceptance")]
    allocs = f"{min(velo):.0f}" if min(velo) == max(velo) else f"{min(velo):.0f}–{max(velo):.0f}"
    hero = charts.hero
    tiles = [
        ("JSON Schema", f"{hero(min(medians))}–{hero(max(medians))}×", ["faster than five other", "JSON Schema libraries"], "Median time per request"),
        ("Struct validation", f"{hero(statistics.median(charts.struct_ratios(struct)))}×", ["faster than", "go-playground/validator"], "JSON decoding included"),
        ("Validation rules", f"{hero(statistics.median(r for _, r in rules))}×", ["faster on the median", f"of {len(rules)} matching rules"], "Compared with go-playground"),
        ("Memory", allocs, ["allocations for a valid", "JSON Schema request"], f"Other libraries: {min(others):.0f} to {max(others):.0f}"),
    ]
    gap = 20
    width = (RIGHT - PAD - gap * (len(tiles) - 1)) / len(tiles)
    # A bold character is about 0.56 em wide. All tiles use the size that fits
    # the longest value in the tile, without the padding on each side.
    size = min(72, int((width - 48) / (0.56 * max(len(value) for _, value, _, _ in tiles))))
    body = []
    for i, (kicker, value, lines, detail) in enumerate(tiles):
        x, y = PAD + i * (width + gap), 268
        inner = round(x + 24, 1)
        body.append(f'<rect x="{x:.1f}" y="{y}" width="{width:.1f}" height="290" rx="16" class="na"/>')
        body.append(f'<rect x="{inner}" y="{y + 28}" width="28" height="4" rx="2" class="accent"/>')
        body.append(text(inner, y + 64, kicker, "t2", 17, 600))
        body.append(text(inner, y + 148, value, "t1", size, 700))
        body += [text(inner, y + 196 + 26 * j, line, "t1", 19, 600) for j, line in enumerate(lines)]
        body.append(text(inner, y + 262, detail, "t3", 15))
    notes = ["Each library gets the same requests and must give the same result.", charts.machine(schema_meta)]
    subtitle = ["Velo compared with popular Go libraries on the same JSON requests."]
    return page("Fast, strict validation for Go", subtitle, body, 558, notes, theme, HEIGHT)


def struct_card(theme, meta, rows):
    """Velo and go-playground for a valid request of each struct workload."""
    peer = meta["modules"]["github.com/go-playground/validator/v10"]
    modes = [("Velo/DecodeAllIssues", "Velo", "accent"), ("GoPlayground/DecodeAllIssues", f"go-playground/validator {peer}", "muted")]
    x0, thickness, gap = 400, 18, 4
    cells = {(w, m): charts.validator_rows(rows, b, w, "valid", m)["ns"] for b, w, _, _ in charts.VALIDATOR_WORKLOADS for m, _, _ in modes}
    top = max(cells.values())
    track = RIGHT - 150 - x0
    body = []
    lx = x0
    for _, name, cls in modes:
        body.append(f'<rect x="{lx}" y="254" width="14" height="14" rx="3" class="{cls}"/>')
        body.append(text(lx + 22, 267, name, "t2", 17))
        lx += 22 + len(name) * 9 + 32
    y = 294
    body.append(baseline(x0, y, 60 * len(charts.VALIDATOR_WORKLOADS) - 16))
    for _, workload, name, description in charts.VALIDATOR_WORKLOADS:
        body.append(label(PAD, y + 18, name, 19, True))
        body.append(text(PAD, y + 39, description, "t3", 15))
        velo = cells[workload, modes[0][0]]
        for j, (mode, lib, cls) in enumerate(modes):
            value = cells[workload, mode]
            extra = "" if j == 0 else charts.times(value / velo)
            tooltip = f"{lib}, {name}: {charts.micro(value)}"
            body += value_bar(x0, y + j * (thickness + gap), track * value / top, thickness, cls, tooltip, charts.micro(value), 16, j == 0, extra)
        y += 60
    subtitle = ["Decode a JSON request into a Go struct and check every rule.", "Time per valid request. Shorter bars are faster."]
    notes = ["Both libraries use the same rules and return the same issues.", charts.machine(meta)]
    title = f"{charts.hero(statistics.median(charts.struct_ratios(rows)))}× faster struct validation"
    return page(title, subtitle, body, y - 16, notes, theme, HEIGHT)


def main():
    if len(sys.argv) != 4:
        raise SystemExit(__doc__)
    schema_meta, schema = charts.load(sys.argv[1])
    validator_meta, validator = charts.load(sys.argv[2])
    _, consumer = charts.load(sys.argv[3])
    validator |= consumer
    rules, recorded, _ = charts.matrix_rules()
    OUT.mkdir(exist_ok=True)
    for theme in ("light", "dark"):
        cards = {
            "velo-overview": overview_card(theme, schema_meta, schema, validator, rules),
            "velo-json-schema": charts.schema_summary_chart(schema_meta, schema, theme, HEIGHT, issues=False),
            "velo-structs": struct_card(theme, validator_meta, validator),
            "velo-rules": charts.rule_chart(rules, recorded, validator_meta, theme, HEIGHT),
        }
        for name, content in cards.items():
            (OUT / f"{name}-{theme}.svg").write_text(content)


if __name__ == "__main__":
    main()
