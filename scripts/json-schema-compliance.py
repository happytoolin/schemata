#!/usr/bin/env python3
"""Writes the JSON Schema compliance charts and tables.

Usage: json-schema-compliance.py

Reads docs/benchmarks/json-schema-compliance.json, which TestCompliance in
benchmarks/schema writes. Writes the SVG charts to docs/images and the result
tables between the markers of docs/benchmarks/json-schema-compliance.md.
"""

import json
import math
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parent.parent
DATA = ROOT / "docs/benchmarks/json-schema-compliance.json"
DOC = ROOT / "docs/benchmarks/json-schema-compliance.md"
IMAGES = ROOT / "docs/images"

DRAFTS = ["2020-12", "2019-09", "7", "6", "4", "3", "v1"]
DRAFT_NAMES = {"2020-12": "2020-12", "2019-09": "2019-09", "7": "Draft 7", "6": "Draft 6", "4": "Draft 4", "3": "Draft 3", "v1": "v1 preview"}
KINDS = ["required", "optional", "format"]
FONT = 'system-ui, -apple-system, "Segoe UI", Helvetica, Arial, sans-serif'

# Light and dark tokens. The sequential steps go from the lowest bin to 100%.
STYLE = """
.card { fill: #fcfcfb; stroke: rgba(11,11,11,0.10); }
.t1 { fill: #0b0b0b; } .t2 { fill: #52514e; } .t3 { fill: #898781; }
.grid { stroke: #e1e0d9; } .base { stroke: #c3c2b7; }
.na { fill: #f0efec; }
.accent { fill: #2a78d6; } .muted { fill: #a8a7a0; }
.s0 { fill: #86b6ef; } .s1 { fill: #5598e7; } .s2 { fill: #2a78d6; } .s3 { fill: #1c5cab; } .s4 { fill: #104281; }
.on0, .on1 { fill: #0b0b0b; } .on2, .on3, .on4 { fill: #ffffff; }
@media (prefers-color-scheme: dark) {
  .card { fill: #1a1a19; stroke: rgba(255,255,255,0.10); }
  .t1 { fill: #f0efec; } .t2 { fill: #c3c2b7; } .t3 { fill: #898781; }
  .grid { stroke: #2c2c2a; } .base { stroke: #383835; }
  .na { fill: #262624; }
  .accent { fill: #3987e5; } .muted { fill: #6b6a66; }
  .s0 { fill: #184f95; } .s1 { fill: #256abf; } .s2 { fill: #3987e5; } .s3 { fill: #6da7ec; } .s4 { fill: #9ec5f4; }
  .on0, .on1, .on2 { fill: #ffffff; } .on3, .on4 { fill: #0b0b0b; }
}
"""

BINS = [(100, "100%"), (95, "95% to 99.9%"), (90, "90% to 94.9%"), (80, "80% to 89.9%"), (0, "Less than 80%")]


def esc(text):
    return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def percent(passed, total):
    """Formats a share. It rounds down, so 100% means every test passed."""
    if passed == total:
        return "100%"
    return f"{math.floor(1000 * passed / total) / 10:.1f}%"


def step(passed, total):
    """Returns the sequential step class of a share, 0 to 4."""
    share = 100 * passed / total
    if passed == total:
        return 4
    for i, (low, _) in enumerate(BINS[1:], start=1):
        if share >= low:
            return 4 - i
    return 0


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


def totals(results, library, draft, kinds=KINDS):
    rows = [r for r in results if r["library"] == library and r["draft"] == draft and r["kind"] in kinds]
    if not rows:
        return None
    return {key: sum(r.get(key, 0) for r in rows) for key in ("total", "passed", "failed", "rejected", "crashed", "unstable")}


def library_label(lib):
    version = "this repository" if lib["version"] == "this repository" else lib["version"]
    return lib["name"], version


def drafts_chart(report):
    """A grid of libraries by draft. Each cell is the share of all tests passed."""
    libs, results = report["libraries"], report["results"]
    width, left, cell_w, cell_h, gap = 880, 24, 86, 46, 4
    label_w = width - 2 * left - len(DRAFTS) * (cell_w + gap) + gap
    top = 112
    body = [
        text(left, 40, "Official JSON Schema Test Suite: tests passed", "t1", 20, 600),
        text(left, 64, "Required, optional, and format tests of each draft together. Each library uses its options for the best result.", "t2", 13),
    ]
    for i, draft in enumerate(DRAFTS):
        x = left + label_w + i * (cell_w + gap) + cell_w / 2
        body.append(text(x, top - 12, DRAFT_NAMES[draft], "t2", 13, 600, "middle"))
    for row, lib in enumerate(libs):
        y = top + row * (cell_h + gap)
        name, version = library_label(lib)
        body.append(text(left, y + 20, name, "t1", 14, 700 if row == 0 else 500))
        body.append(text(left, y + 37, version, "t3", 12))
        for i, draft in enumerate(DRAFTS):
            x = left + label_w + i * (cell_w + gap)
            t = totals(results, lib["name"], draft)
            if t is None:
                body.append(f'<rect x="{x}" y="{y}" width="{cell_w}" height="{cell_h}" rx="4" class="na"/>')
                body.append(text(x + cell_w / 2, y + 28, "not supported", "t3", 11, 400, "middle"))
                continue
            s = step(t["passed"], t["total"])
            body.append(
                f'<g><title>{esc(lib["name"])}, {DRAFT_NAMES[draft]}: {t["passed"]:,} of {t["total"]:,} tests passed</title>'
                f'<rect x="{x}" y="{y}" width="{cell_w}" height="{cell_h}" rx="4" class="s{s}"/></g>'
            )
            body.append(text(x + cell_w / 2, y + 21, percent(t["passed"], t["total"]), f"on{s}", 15, 700, "middle"))
            body.append(text(x + cell_w / 2, y + 37, f'{t["passed"]:,} of {t["total"]:,}', f"on{s}", 11, 400, "middle"))
    y = top + len(libs) * (cell_h + gap) + 22
    x = left
    for i, (_, label) in enumerate(BINS):
        body.append(f'<rect x="{x}" y="{y - 11}" width="14" height="14" rx="3" class="s{4 - i}"/>')
        body.append(text(x + 20, y, label, "t2", 12))
        x += 20 + len(label) * 6.6 + 22
    body.append(f'<rect x="{x}" y="{y - 11}" width="14" height="14" rx="3" class="na"/>')
    body.append(text(x + 20, y, "Not supported", "t2", 12))
    y += 34
    v1 = totals(results, "Velo", "v1", ["optional"])
    notes = [
        f'v1 is not released. In v1, Velo refuses {v1["rejected"]} optional tests that use unknown keywords, as the v1 specification requires.',
        f'Suite commit {report["suite"][:7]}, {report["go"]}. Details: docs/benchmarks/json-schema-compliance.md',
    ]
    for note in notes:
        body.append(text(left, y, note, "t3", 12))
        y += 18
    return svg(width, y + 6, "Official JSON Schema Test Suite: tests passed by library and draft", body)


def draft_2020_chart(report):
    """Bars of the share of tests passed in each part of the 2020-12 suite."""
    libs = [lib for lib in report["libraries"] if "2020-12" in lib["drafts"]]
    results = report["results"]
    width, left, label_w, value_w = 880, 24, 230, 150
    track = width - 2 * left - label_w - value_w
    row_h, thickness = 28, 16
    body = [
        text(left, 40, "Draft 2020-12: tests passed in each part of the suite", "t1", 20, 600),
        text(left, 64, "Velo is blue. Each library uses its options for the best result.", "t2", 13),
    ]
    y = 100
    names = {"required": "Required tests", "optional": "Optional tests", "format": "Format tests"}
    for kind in KINDS:
        total = totals(results, libs[0]["name"], "2020-12", [kind])["total"]
        body.append(text(left, y, f"{names[kind]} ({total:,})", "t1", 14, 600))
        y += 14
        x0 = left + label_w
        plot_h = len(libs) * row_h
        for tick in (0, 25, 50, 75, 100):
            x = x0 + track * tick / 100
            body.append(f'<line x1="{x}" y1="{y}" x2="{x}" y2="{y + plot_h}" class="{"base" if tick == 0 else "grid"}" stroke-width="1"/>')
            body.append(text(x, y + plot_h + 14, f"{tick}%", "t3", 11, 400, "middle"))
        for i, lib in enumerate(libs):
            t = totals(results, lib["name"], "2020-12", [kind])
            ry = y + i * row_h + (row_h - thickness) / 2
            name, _ = library_label(lib)
            body.append(text(left, ry + 12, name, "t1", 13, 700 if i == 0 else 400))
            length = track * t["passed"] / t["total"]
            body.append(
                f'<g><title>{esc(lib["name"])}: {t["passed"]:,} of {t["total"]:,} tests passed</title>'
                + bar(x0, ry, length, thickness, "accent" if i == 0 else "muted")
                + "</g>"
            )
            label = f'{percent(t["passed"], t["total"])}  ({t["passed"]:,} of {t["total"]:,})'
            body.append(text(x0 + length + 8, ry + 12, label, "t1" if i == 0 else "t2", 12, 600 if i == 0 else 400))
        y += plot_h + 44
    body.append(text(left, y + 4, f'Suite commit {report["suite"][:7]}, {report["go"]}. Details: docs/benchmarks/json-schema-compliance.md', "t3", 12))
    return svg(width, y + 20, "Draft 2020-12: tests passed in each part of the official suite", body)


def tables(report):
    libs, results = report["libraries"], report["results"]
    out = ["### All tests by draft", "", "Each cell gives the tests passed of all required, optional, and format tests of the draft.", ""]
    out.append("| Library | Version | " + " | ".join(DRAFT_NAMES[d] for d in DRAFTS) + " |")
    out.append("|---|---|" + "---:|" * len(DRAFTS))
    for lib in libs:
        cells = []
        for draft in DRAFTS:
            t = totals(results, lib["name"], draft)
            cells.append("not supported" if t is None else f'{t["passed"]:,} of {t["total"]:,} ({percent(t["passed"], t["total"])})')
        out.append(f'| {lib["name"]} | {lib["version"]} | ' + " | ".join(cells) + " |")
    for kind in KINDS:
        out += ["", f"### {kind.capitalize()} tests", ""]
        if kind == "required":
            out += ["Failed includes the unstable tests.", ""]
        out.append("| Library | Draft | Tests | Passed | Failed | Rejected | Crashed | Unstable |")
        out.append("|---|---|---:|---:|---:|---:|---:|---:|")
        for lib in libs:
            for draft in DRAFTS:
                t = totals(results, lib["name"], draft, [kind])
                if t is not None:
                    out.append(f'| {lib["name"]} | {DRAFT_NAMES[draft]} | {t["total"]:,} | {t["passed"]:,} | {t["failed"]:,} | {t["rejected"]:,} | {t["crashed"]:,} | {t["unstable"]:,} |')
    out += ["", "### Files with a test that did not pass", ""]
    out.append("| Library | Draft | Part | Files |")
    out.append("|---|---|---|---|")
    for r in results:
        if r.get("files"):
            files = ", ".join(f'`{f["file"].removeprefix("optional/format/").removeprefix("optional/").removeprefix("format/")}` ({f["total"] - f["passed"]})' for f in r["files"])
            out.append(f'| {r["library"]} | {DRAFT_NAMES[r["draft"]]} | {r["kind"]} | {files} |')
    out += ["", "### Settings", ""]
    out.append("| Library | Required | Optional | Format |")
    out.append("|---|---|---|---|")
    for lib in libs:
        s = lib["settings"]
        out.append(f'| {lib["name"]} | {s["required"]} | {s["optional"]} | {s["format"]} |')
    return "\n".join(out)


def main():
    report = json.loads(DATA.read_text())
    IMAGES.mkdir(exist_ok=True)
    (IMAGES / "json-schema-compliance-drafts.svg").write_text(drafts_chart(report))
    (IMAGES / "json-schema-compliance-2020-12.svg").write_text(draft_2020_chart(report))
    doc = DOC.read_text()
    start, end = "<!-- compliance tables start -->", "<!-- compliance tables end -->"
    pattern = re.compile(re.escape(start) + ".*?" + re.escape(end), re.S)
    if not pattern.search(doc):
        raise SystemExit(f"{DOC} has no {start} and {end} markers")
    DOC.write_text(pattern.sub(lambda _: start + "\n\n" + tables(report) + "\n\n" + end, doc))


if __name__ == "__main__":
    main()
