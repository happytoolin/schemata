#!/usr/bin/env python3
"""Writes the speed comparison charts and tables.

Usage: speed-charts.py SCHEMA.json

The argument is a median file that scripts/bench-summary.py writes from the
log of bench-schema-libraries.sh. The log must be beside its median file. The
script reads the date, the Go version, the CPU, and the module versions from
the log. It writes the SVG charts to docs/images and the tables between the
markers of docs/benchmarks/speed.md.
"""

import datetime
import json
import pathlib
import re
import statistics
import sys

from svgchart import PAD, RIGHT, baseline, content_top, fit_rows, label, page, text, value_bar

ROOT = pathlib.Path(__file__).resolve().parent.parent
DOC = ROOT / "docs/benchmarks/speed.md"
IMAGES = ROOT / "docs/images"

STATES = ["valid", "invalid", "mixed"]

# Benchmark engine, display name, and module of each JSON Schema library.
SCHEMA_LIBS = [
    ("Schemata", "Schemata", None),
    ("Tekuri", "santhosh-tekuri/jsonschema", "github.com/santhosh-tekuri/jsonschema/v6"),
    ("Kaptinlin", "kaptinlin/jsonschema", "github.com/kaptinlin/jsonschema"),
    ("Google", "google/jsonschema-go", "github.com/google/jsonschema-go"),
    ("GoJSONSchema", "xeipuuv/gojsonschema", "github.com/xeipuuv/gojsonschema"),
    ("Qri", "qri-io/jsonschema", "github.com/qri-io/jsonschema"),
]
ISSUE_ENGINES = ["Schemata", "Tekuri", "Kaptinlin", "GoJSONSchema"]

# Benchmark workload, chart name, and description of each JSON Schema workload.
SCHEMA_WORKLOADS = [
    ("SignupSubset", "Sign-up form", "a flat object with 4 properties"),
    ("NestedPayloadSubset", "Nested payload", "a list of nested objects"),
    ("ConfigSubset", "Configuration", "lists of numbers and objects"),
    ("Checkout", "Checkout order", "shared definitions with $ref"),
    ("Patch", "Partial update", "5 properties that can be null"),
    ("Payment", "Payment", "oneOf, anyOf, and allOf with $ref"),
]
NUMBERS = {5: "five", 6: "six", 7: "seven"}


def load(path):
    path = pathlib.Path(path)
    data = json.loads(path.read_text())
    log = (path.parent / data["source"]).read_text().splitlines()
    meta = {
        "date": datetime.date.fromisoformat(log[0][:10]),
        "go": log[1].split()[2],
        "cpu": next(line.removeprefix("cpu: ") for line in log if line.startswith("cpu: ")),
        "modules": dict(line.split()[:2] for line in log if line.startswith("github.com/")),
    }
    rows = {re.sub(r"-\d+$", "", row["name"]): row for row in data["rows"]}
    return meta, rows


def day(date):
    return f"{date.day} {date:%B %Y}"


def ns(value):
    return f"{value:,.0f}" if value >= 100 else f"{value:.1f}"


def micro(value):
    value /= 1000
    return f"{value:.2f} µs" if value < 10 else f"{value:.1f} µs"


def times(value):
    return f"{value:.1f}×" if value < 10 else f"{value:.0f}×"


def hero(value):
    """A ratio for a title: one decimal under 10, without a trailing .0."""
    shown = f"{value:.1f}" if value < 10 else f"{value:.0f}"
    return shown.removesuffix(".0")


def schema_row(rows, bench, workload, state, engine):
    mode = "Accept" if bench == "BenchmarkSchemaAcceptance" else "DecodeAllIssues"
    return rows[f"{bench}/{workload}/{state}/{engine}/{mode}"]


def schema_workloads(rows, bench):
    """The workloads of SCHEMA_WORKLOADS that bench measured. The all-issues
    benchmark leaves out Payment, because the libraries report the failures of
    oneOf and anyOf subschemas in different ways."""
    mode = "Accept" if bench == "BenchmarkSchemaAcceptance" else "DecodeAllIssues"
    return [w for w in SCHEMA_WORKLOADS if f"{bench}/{w[0]}/valid/Schemata/{mode}" in rows]


def schema_cases(rows, bench):
    """A phrase such as "18 cases in six workloads"."""
    count = len(schema_workloads(rows, bench))
    return f"{count * len(STATES)} cases in {NUMBERS.get(count, count)} workloads"


def schema_ratios(rows, bench, engine):
    return [
        schema_row(rows, bench, w, s, engine)["ns"] / schema_row(rows, bench, w, s, "Schemata")["ns"]
        for w, _, _ in schema_workloads(rows, bench)
        for s in STATES
    ]


def machine(meta, date=None):
    return f'{meta["cpu"]} · Go {meta["go"].removeprefix("go")} · one CPU core · {day(date or meta["date"])}'


def schema_summary_chart(meta, rows, theme=None, height=None, issues=True):
    """The median time ratio of each library, for acceptance and, with issues,
    for all issues."""
    names = {engine: (name, meta["modules"].get(module, "") if module else "") for engine, name, module in SCHEMA_LIBS}
    panels = [
        ("BenchmarkSchemaAcceptance", "Accept or reject a request", [engine for engine, _, _ in SCHEMA_LIBS]),
        ("BenchmarkSchemaLibraries", "Collect every issue", ISSUE_ENGINES),
    ][: 2 if issues else 1]
    stats = {}
    for bench, _, engines in panels:
        for engine in engines:
            r = schema_ratios(rows, bench, engine)
            stats[bench, engine] = (statistics.median(r), min(r), max(r))
    accept = [stats[panels[0][0], e][0] for e in panels[0][2] if e != "Schemata"]
    top = max(median for median, _, _ in stats.values())
    x0, thickness = 450, 24
    track = RIGHT - 200 - x0
    subtitle = ["Time to decode and validate a JSON request, compared with Schemata.", "Shorter bars are faster."]
    notes = [f"Median of {schema_cases(rows, panels[0][0])}. The small numbers give the lowest and the highest case."]
    if issues:
        notes.append(f"The second group has {schema_cases(rows, panels[1][0])}, without Payment, and without google/jsonschema-go")
        notes.append("and qri-io/jsonschema, which cannot list every issue.")
    notes.append(machine(meta))
    y = content_top(subtitle)
    row_h = fit_rows(46, y + 16, len(panels[0][2]), height, notes)
    body = []
    for bench, heading, engines in panels:
        body.append(text(PAD, y, heading, "t1", 20, 600))
        y += 16
        order = sorted(engines, key=lambda e, bench=bench: stats[bench, e][0])
        body.append(baseline(x0, y, row_h * len(order)))
        for i, engine in enumerate(order):
            median, low, high = stats[bench, engine]
            name, version = names[engine]
            schemata = engine == "Schemata"
            ry = round(y + i * row_h + (row_h - thickness) / 2, 1)
            body.append(label(PAD, ry + 19, name, 19, schemata, version, 15))
            tooltip = f"{name}: {times(median)} the time of Schemata, {times(low)} to {times(high)}"
            value, extra = ("1×", "") if schemata else (times(median), f"{times(low)} to {times(high)}")
            body += value_bar(x0, ry, track * median / top, thickness, "accent" if schemata else "muted", tooltip, value, 19, schemata, extra)
        y += row_h * len(order) + 44
    title = f"{hero(min(accept))}× to {hero(max(accept))}× faster JSON Schema validation"
    return page(title, subtitle, body, y - 44, notes, theme, height)


def workload_rows(body, y, name, description, entries, top, x0, track):
    """One workload: a heading, then one bar for each (label, ns, class, strong) entry.

    The first entry is the reference for the ratios after the other values.
    """
    row_h, thickness = 30, 18
    body.append(label(PAD, y, name, 20, True, description, 16))
    y += 14
    body.append(baseline(x0, y, row_h * len(entries)))
    reference = entries[0][1]
    for i, (lib, value, cls, strong) in enumerate(entries):
        ry = y + i * row_h + (row_h - thickness) / 2
        body.append(label(PAD, ry + 15, lib, 17, strong))
        extra = "" if i == 0 else times(value / reference)
        body += value_bar(x0, ry, track * value / top, thickness, cls, f"{lib}, {name}: {micro(value)}", micro(value), 16, strong, extra)
    return y + row_h * len(entries) + 44


def schema_requests_chart(meta, rows, theme=None):
    """The time of each library for valid requests of each workload."""
    bench = "BenchmarkSchemaAcceptance"
    workloads = schema_workloads(rows, bench)
    cells = {(w, e): schema_row(rows, bench, w, "valid", e)["ns"] for w, _, _ in workloads for e, _, _ in SCHEMA_LIBS}
    top = max(cells.values())
    x0 = 380
    track = RIGHT - 150 - x0
    subtitle = [f"Time to decode and validate one valid request, in {NUMBERS.get(len(workloads), len(workloads))} workloads.", "Shorter bars are faster. The small numbers compare with Schemata."]
    y = content_top(subtitle)
    body = []
    for workload, name, description in workloads:
        entries = [(lib, cells[workload, engine], "accent" if engine == "Schemata" else "muted", engine == "Schemata") for engine, lib, _ in SCHEMA_LIBS]
        y = workload_rows(body, y, name, description, entries, top, x0, track)
    schemata = [cells[w, "Schemata"] for w, _, _ in workloads]
    title = f"Schemata: {micro(min(schemata)).removesuffix(' µs')} to {micro(max(schemata))} per request"
    notes = ["Each library gets the same requests and must give the same result.", machine(meta)]
    return page(title, subtitle, body, y - 44, notes, theme)


def schema_tables(meta, rows):
    names = {engine: name for engine, name, _ in SCHEMA_LIBS}
    out = ["### JSON Schema: time compared with Schemata", ""]
    out.append(f"The ratio is the library time divided by the Schemata time. An accept-or-reject value is the median of {schema_cases(rows, 'BenchmarkSchemaAcceptance')}. An all-issues value is the median of {schema_cases(rows, 'BenchmarkSchemaLibraries')}: the libraries report the failures of `oneOf` and `anyOf` subschemas in different ways, so that mode leaves out Payment.")
    out += ["", "| Library | Version | Accept or reject | Range | All issues | Range |", "|---|---|---:|---:|---:|---:|"]
    for engine, name, module in SCHEMA_LIBS:
        version = meta["modules"].get(module, "this repository") if module else "this repository"
        cells = []
        for bench, engines in (("BenchmarkSchemaAcceptance", [e for e, _, _ in SCHEMA_LIBS]), ("BenchmarkSchemaLibraries", ISSUE_ENGINES)):
            if engine not in engines:
                cells += ["not measured", ""]
                continue
            r = schema_ratios(rows, bench, engine)
            cells += [f"{statistics.median(r):.2f}×", f"{min(r):.2f}× to {max(r):.2f}×"]
        out.append(f"| {name} | {version} | " + " | ".join(cells) + " |")
    for bench, title, engines in (
        ("BenchmarkSchemaAcceptance", "JSON Schema: accept or reject", [e for e, _, _ in SCHEMA_LIBS]),
        ("BenchmarkSchemaLibraries", "JSON Schema: all issues", ISSUE_ENGINES),
    ):
        out += ["", f"### {title}", "", "Each cell gives ns/op and allocations per request.", ""]
        out.append("| Workload | State | " + " | ".join(names[e] for e in engines) + " |")
        out.append("|---|---|" + "---:|" * len(engines))
        for workload, _, _ in schema_workloads(rows, bench):
            for state in STATES:
                cells = [schema_row(rows, bench, workload, state, e) for e in engines]
                out.append(f"| {workload} | {state} | " + " | ".join(f'{ns(c["ns"])} / {c["allocs"]:.0f}' for c in cells) + " |")
    return out


def main():
    if len(sys.argv) != 2:
        raise SystemExit(__doc__)
    schema_meta, schema = load(sys.argv[1])
    IMAGES.mkdir(exist_ok=True)
    (IMAGES / "json-schema-speed.svg").write_text(schema_summary_chart(schema_meta, schema))
    (IMAGES / "json-schema-speed-requests.svg").write_text(schema_requests_chart(schema_meta, schema))
    tables = schema_tables(schema_meta, schema)
    doc = DOC.read_text()
    start, end = "<!-- speed tables start -->", "<!-- speed tables end -->"
    pattern = re.compile(re.escape(start) + ".*?" + re.escape(end), re.S)
    if not pattern.search(doc):
        raise SystemExit(f"{DOC} has no {start} and {end} markers")
    DOC.write_text(pattern.sub(lambda _: start + "\n\n" + "\n".join(tables) + "\n\n" + end, doc))


if __name__ == "__main__":
    main()
