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

from svgchart import PAD, RIGHT, content_top, esc, label, page, text, value_bar

ROOT = pathlib.Path(__file__).resolve().parent.parent
DATA = ROOT / "docs/benchmarks/json-schema-compliance.json"
DOC = ROOT / "docs/benchmarks/json-schema-compliance.md"
IMAGES = ROOT / "docs/images"

DRAFTS = ["2020-12", "2019-09", "7", "6", "4", "3", "v1"]
DRAFT_NAMES = {"2020-12": "2020-12", "2019-09": "2019-09", "7": "Draft 7", "6": "Draft 6", "4": "Draft 4", "3": "Draft 3", "v1": "v1 preview"}
KINDS = ["required", "optional", "format"]
BINS = [(100, "100%"), (95, "95% to 99.9%"), (90, "90% to 94.9%"), (80, "80% to 89.9%"), (0, "Less than 80%")]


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


def totals(results, library, draft, kinds=KINDS):
    rows = [r for r in results if r["library"] == library and r["draft"] == draft and r["kind"] in kinds]
    if not rows:
        return None
    return {key: sum(r.get(key, 0) for r in rows) for key in ("total", "passed", "failed", "rejected", "crashed", "unstable")}


def library_label(lib):
    """The name and the version of a library. Schemata has no version in the charts."""
    return lib["name"], "" if lib["version"] == "this repository" else lib["version"]


def suite_note(report):
    return f'Official JSON Schema Test Suite · Go {report["go"].removeprefix("go")}'


def drafts_chart(report):
    """A grid of libraries by draft. Each cell is the share of all tests passed."""
    libs, results = report["libraries"], report["results"]
    label_w, gap, cell_h = 300, 6, 60
    cell_w = round((RIGHT - PAD - label_w - gap * (len(DRAFTS) - 1)) / len(DRAFTS), 1)
    subtitle = ["Tests passed in the official JSON Schema Test Suite, by library and draft.", "Required, optional, and format tests together. Each library uses its best options."]
    top = content_top(subtitle) + 12
    body = []
    for i, draft in enumerate(DRAFTS):
        x = round(PAD + label_w + i * (cell_w + gap) + cell_w / 2, 1)
        body.append(text(x, top - 14, DRAFT_NAMES[draft], "t2", 16, 600, "middle"))
    for row, lib in enumerate(libs):
        y = top + row * (cell_h + gap)
        name, version = library_label(lib)
        body.append(text(PAD, y + (27 if version else 37), name, "t1", 19, 700 if row == 0 else 400))
        if version:
            body.append(text(PAD, y + 49, version, "t3", 15))
        for i, draft in enumerate(DRAFTS):
            x = round(PAD + label_w + i * (cell_w + gap), 1)
            mid = round(x + cell_w / 2, 1)
            t = totals(results, lib["name"], draft)
            if t is None:
                body.append(f'<rect x="{x}" y="{y}" width="{cell_w}" height="{cell_h}" rx="6" class="na"/>')
                body.append(text(mid, y + 35, "not supported", "t3", 13, 400, "middle"))
                continue
            s = step(t["passed"], t["total"])
            body.append(
                f'<g><title>{esc(lib["name"])}, {DRAFT_NAMES[draft]}: {t["passed"]:,} of {t["total"]:,} tests passed</title>'
                f'<rect x="{x}" y="{y}" width="{cell_w}" height="{cell_h}" rx="6" class="s{s}"/></g>'
            )
            body.append(text(mid, y + 28, percent(t["passed"], t["total"]), f"on{s}", 19, 700, "middle"))
            body.append(text(mid, y + 47, f'{t["passed"]:,} of {t["total"]:,}', f"on{s}", 13, 400, "middle"))
    y = top + len(libs) * (cell_h + gap) + 30
    x = PAD
    for i, (_, name) in enumerate(BINS):
        body.append(f'<rect x="{x}" y="{y - 13}" width="16" height="16" rx="4" class="s{4 - i}"/>')
        body.append(text(x + 24, y, name, "t2", 16))
        x += 24 + len(name) * 8.4 + 28
    body.append(f'<rect x="{x}" y="{y - 13}" width="16" height="16" rx="4" class="na"/>')
    body.append(text(x + 24, y, "Not supported", "t2", 16))
    v1 = totals(results, "Schemata", "v1", ["optional"])
    notes = [
        f'v1 is not released. In v1, Schemata refuses {v1["rejected"]} optional tests that use unknown keywords, as the v1 specification requires.',
        suite_note(report),
    ]
    released = [totals(results, "Schemata", d) for d in DRAFTS if d != "v1"]
    if all(t["passed"] == t["total"] for t in released):
        title = "Schemata passes 100% on every released draft"
    else:
        title = "Official JSON Schema Test Suite: tests passed"
    return page(title, subtitle, body, y, notes)


def draft_2020_chart(report):
    """Bars of the share of tests passed in each part of the 2020-12 suite."""
    libs = [lib for lib in report["libraries"] if "2020-12" in lib["drafts"]]
    results = report["results"]
    x0, row_h, thickness = 400, 40, 22
    track = RIGHT - 230 - x0
    subtitle = ["Tests passed in each part of the official suite. Longer bars are better."]
    y = content_top(subtitle)
    names = {"required": "Required tests", "optional": "Optional tests", "format": "Format tests"}
    body = []
    for kind in KINDS:
        total = totals(results, libs[0]["name"], "2020-12", [kind])["total"]
        body.append(label(PAD, y, names[kind], 20, True, f"{total:,} tests", 16))
        y += 16
        for i, lib in enumerate(libs):
            t = totals(results, lib["name"], "2020-12", [kind])
            ry = y + i * row_h + (row_h - thickness) / 2
            name, _ = library_label(lib)
            schemata = i == 0
            body.append(label(PAD, ry + 17, name, 18, schemata))
            body.append(f'<rect x="{x0}" y="{ry}" width="{track}" height="{thickness}" rx="4" class="na"/>')
            tooltip = f'{lib["name"]}: {t["passed"]:,} of {t["total"]:,} tests passed'
            length, value = track * t["passed"] / t["total"], percent(t["passed"], t["total"])
            extra = f'{t["passed"]:,} of {t["total"]:,}'
            body += value_bar(x0, ry, length, thickness, "accent" if schemata else "muted", tooltip, value, 18, schemata, extra, at=x0 + track + 14)
        y += row_h * len(libs) + 44
    schemata = [totals(results, libs[0]["name"], "2020-12", [kind]) for kind in KINDS]
    total = sum(t["total"] for t in schemata)
    if all(t["passed"] == t["total"] for t in schemata):
        title = f"Draft 2020-12: Schemata passes all {total:,} tests"
    else:
        title = "Draft 2020-12: tests passed in each part of the suite"
    notes = ["Each library uses its options for the best result.", suite_note(report)]
    return page(title, subtitle, body, y - 44, notes)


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
