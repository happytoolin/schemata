#!/usr/bin/env python3
"""Writes the speed comparison charts and tables.

Usage: speed-charts.py SCHEMA.json VALIDATOR.json CONSUMER.json

Each argument is a median file that scripts/bench-summary.py writes from the
log of bench-schema-libraries.sh, bench-validator.sh, or bench-consumer.sh.
The log must be beside its median file. The script reads the date, the Go
version, the CPU, and the module versions from the logs, and the rule ratios
from docs/benchmarks/upstream-matrix.md. It writes the SVG charts to
docs/images and the tables between the markers of docs/benchmarks/speed.md.
"""

import datetime
import json
import math
import pathlib
import re
import statistics
import sys

from svgchart import bar, column, esc, svg, text

ROOT = pathlib.Path(__file__).resolve().parent.parent
DOC = ROOT / "docs/benchmarks/speed.md"
MATRIX = ROOT / "docs/benchmarks/upstream-matrix.md"
IMAGES = ROOT / "docs/images"

STATES = ["valid", "invalid", "mixed"]

# Benchmark engine, display name, and module of each JSON Schema library.
SCHEMA_LIBS = [
    ("Velo", "Velo", None),
    ("Tekuri", "santhosh-tekuri/jsonschema", "github.com/santhosh-tekuri/jsonschema/v6"),
    ("Kaptinlin", "kaptinlin/jsonschema", "github.com/kaptinlin/jsonschema"),
    ("Google", "google/jsonschema-go", "github.com/google/jsonschema-go"),
    ("GoJSONSchema", "xeipuuv/gojsonschema", "github.com/xeipuuv/gojsonschema"),
    ("Qri", "qri-io/jsonschema", "github.com/qri-io/jsonschema"),
]
ISSUE_ENGINES = ["Velo", "Tekuri", "Kaptinlin", "GoJSONSchema"]
SCHEMA_WORKLOADS = [
    ("SignupSubset", "flat object with 4 properties"),
    ("NestedPayloadSubset", "array of nested objects"),
    ("ConfigSubset", "arrays of numbers and objects"),
    ("Checkout", "local $ref definitions"),
    ("Patch", "5 nullable properties"),
]

# Benchmark, workload, and description of each struct fixture.
VALIDATOR_WORKLOADS = [
    ("BenchmarkValidator", "Text", "12 string fields"),
    ("BenchmarkValidator", "Bounds", "13 number and field comparisons"),
    ("BenchmarkValidator", "Batch", "3 nested structs in a slice"),
    ("BenchmarkConsumer", "Checkout", "nested structs, slice, and pointers"),
    ("BenchmarkConsumer", "Patch", "5 optional pointer fields"),
]
VALIDATOR_MODES = [
    ("Velo/GeneratedDecodeAllIssues", "Velo, generated DecodeJSON"),
    ("Velo/DecodeAllIssues", "Velo, encoding/json/v2"),
    ("GoPlayground/DecodeAllIssues", "go-playground, encoding/json/v2"),
]

RULE_BINS = [(0, 1, "Under 1×"), (1, 2, "1× to 2×"), (2, 5, "2× to 5×"), (5, 10, "5× to 10×"), (10, 20, "10× to 20×"), (20, 50, "20× to 50×"), (50, math.inf, "50× or more")]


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


def ticks(top):
    step = 1 if top <= 6 else 2 if top <= 12 else 5
    return list(range(0, math.ceil(top / step) * step + 1, step))


def schema_row(rows, bench, workload, state, engine):
    mode = "Accept" if bench == "BenchmarkSchemaAcceptance" else "DecodeAllIssues"
    return rows[f"{bench}/{workload}/{state}/{engine}/{mode}"]


def schema_ratios(rows, bench, engine):
    return [
        schema_row(rows, bench, w, s, engine)["ns"] / schema_row(rows, bench, w, s, "Velo")["ns"]
        for w, _ in SCHEMA_WORKLOADS
        for s in STATES
    ]


def footer(meta):
    return f'{meta["cpu"]}, {meta["go"]}, GOMAXPROCS=1, {day(meta["date"])}. Details: docs/benchmarks/speed.md'


def library_rows(body, y, rows_data, x0, track, top, value_label):
    """Draws one labeled bar for each row: (name, version, value, is_velo, tooltip)."""
    row_h, thickness = 36, 16
    plot_h = len(rows_data) * row_h
    for tick in ticks(top):
        x = x0 + track * tick / top
        body.append(f'<line x1="{x:.1f}" y1="{y}" x2="{x:.1f}" y2="{y + plot_h}" class="{"base" if tick == 0 else "grid"}" stroke-width="1"/>')
        body.append(text(round(x, 1), y + plot_h + 14, f"{tick}×", "t3", 11, 400, "middle"))
    for i, (name, version, value, velo, tooltip) in enumerate(rows_data):
        ry = y + i * row_h + (row_h - thickness) / 2
        body.append(text(24, ry + 9, name, "t1", 13, 700 if velo else 400))
        body.append(text(24, ry + 23, version, "t3", 11))
        length = track * value / top
        body.append(f"<g><title>{esc(tooltip)}</title>" + bar(x0, ry, length, thickness, "accent" if velo else "muted") + "</g>")
        body.append(text(round(x0 + length + 8, 1), ry + 12, value_label(i), "t1" if velo else "t2", 12, 600 if velo else 400))
    return y + plot_h + 40


def schema_summary_chart(meta, rows):
    """The median time ratio of each library, for acceptance and for all issues."""
    width, x0 = 880, 260
    track = width - x0 - 200
    body = [
        text(24, 40, "JSON Schema: time per request, compared with Velo", "t1", 20, 600),
        text(24, 64, "Median of 15 request cases. Each case decodes strict JSON and validates it. Lower is better.", "t2", 13),
        text(24, 82, "2× means twice the time of Velo. The range gives the lowest and the highest case.", "t2", 13),
    ]
    y = 118
    panels = [
        ("BenchmarkSchemaAcceptance", "Accept or reject only", [lib[0] for lib in SCHEMA_LIBS]),
        ("BenchmarkSchemaLibraries", "Collect all issues", ISSUE_ENGINES),
    ]
    names = {engine: (name, meta["modules"].get(module, "this repository") if module else "this repository") for engine, name, module in SCHEMA_LIBS}
    top = max(max(schema_ratios(rows, bench, e)) for bench, _, engines in panels for e in engines[1:])
    top = ticks(top)[-1]
    for bench, title, engines in panels:
        stats = []
        for engine in engines:
            r = schema_ratios(rows, bench, engine)
            stats.append((engine, statistics.median(r), min(r), max(r)))
        stats.sort(key=lambda s: s[1])
        body.append(text(24, y, f"{title} ({len(engines)} libraries)", "t1", 14, 600))
        rows_data = []
        for engine, median, low, high in stats:
            name, version = names[engine]
            tooltip = f"{name}: median {times(median)} the time of Velo, {times(low)} to {times(high)}"
            rows_data.append((name, version, median, engine == "Velo", tooltip))

        def label(i, stats=stats):
            engine, median, low, high = stats[i]
            return "1× (Velo)" if engine == "Velo" else f"{times(median)} (range {times(low)} to {times(high)})"

        y = library_rows(body, y + 12, rows_data, x0, track, top, label)
    body.append(text(24, y - 6, footer(meta), "t3", 12))
    return svg(width, y + 10, "JSON Schema: time per request compared with Velo", body)


def schema_requests_chart(meta, rows):
    """The time of each library for valid requests of each workload."""
    width, x0, row_h, thickness = 880, 220, 22, 14
    track = width - x0 - 110
    bench = "BenchmarkSchemaAcceptance"
    top = max(schema_row(rows, bench, w, "valid", e)["ns"] for w, _ in SCHEMA_WORKLOADS for e, _, _ in SCHEMA_LIBS)
    step = 2000 if top <= 16000 else 5000
    top = math.ceil(top / step) * step
    body = [
        text(24, 40, "JSON Schema: time per valid request", "t1", 20, 600),
        text(24, 64, "Strict JSON decoding and validation, accept or reject only. Lower is better. Velo is blue.", "t2", 13),
    ]
    y = 100
    for workload, description in SCHEMA_WORKLOADS:
        body.append(text(24, y, workload, "t1", 14, 600))
        body.append(text(24 + len(workload) * 8.6 + 8, y, description, "t3", 12))
        y += 10
        plot_h = len(SCHEMA_LIBS) * row_h
        for tick in range(0, top + 1, step):
            x = x0 + track * tick / top
            body.append(f'<line x1="{x:.1f}" y1="{y}" x2="{x:.1f}" y2="{y + plot_h}" class="{"base" if tick == 0 else "grid"}" stroke-width="1"/>')
        velo = schema_row(rows, bench, workload, "valid", "Velo")["ns"]
        for i, (engine, name, _) in enumerate(SCHEMA_LIBS):
            row = schema_row(rows, bench, workload, "valid", engine)
            ry = y + i * row_h + (row_h - thickness) / 2
            body.append(text(24, ry + 11, name, "t1" if engine == "Velo" else "t2", 12, 700 if engine == "Velo" else 400))
            length = track * row["ns"] / top
            tooltip = f'{name}, {workload}: {ns(row["ns"])} ns, {row["allocs"]:.0f} allocations'
            body.append(f"<g><title>{esc(tooltip)}</title>" + bar(x0, ry, length, thickness, "accent" if engine == "Velo" else "muted") + "</g>")
            label = micro(row["ns"]) if engine == "Velo" else f'{micro(row["ns"])} ({times(row["ns"] / velo)})'
            body.append(text(round(x0 + length + 6, 1), ry + 11, label, "t1" if engine == "Velo" else "t2", 11, 600 if engine == "Velo" else 400))
        y += plot_h + 32
    y -= 14
    for tick in range(0, top + 1, step):
        body.append(text(round(x0 + track * tick / top, 1), y, f"{tick // 1000} µs", "t3", 11, 400, "middle"))
    y += 28
    body.append(text(24, y, footer(meta), "t3", 12))
    return svg(width, y + 16, "JSON Schema: time per valid request by workload", body)


def validator_rows(rows, bench, workload, state, mode):
    return rows[f"{bench}/{workload}/{state}/{mode}"]


def validator_chart(meta, rows):
    """Velo with two decoders and go-playground for valid requests."""
    width, x0, row_h, thickness = 880, 250, 22, 14
    track = width - x0 - 130
    top = max(validator_rows(rows, b, w, "valid", m)["ns"] for b, w, _ in VALIDATOR_WORKLOADS for m, _ in VALIDATOR_MODES)
    step = 1000
    top = math.ceil(top / step) * step
    body = [
        text(24, 40, "Struct validation: time per valid JSON request", "t1", 20, 600),
        text(24, 64, "Strict JSON decoding into the struct, then all issues. Lower is better. Velo is blue.", "t2", 13),
        text(24, 82, "Both libraries use the same tags and return the same issues. Each body is under 4 KiB,", "t2", 13),
        text(24, 100, "so generated DecodeJSON reads all of them with its own scanner.", "t2", 13),
    ]
    y = 136
    for bench, workload, description in VALIDATOR_WORKLOADS:
        body.append(text(24, y, workload, "t1", 14, 600))
        body.append(text(24 + len(workload) * 8.6 + 8, y, description, "t3", 12))
        y += 10
        plot_h = len(VALIDATOR_MODES) * row_h
        for tick in range(0, top + 1, step):
            x = x0 + track * tick / top
            body.append(f'<line x1="{x:.1f}" y1="{y}" x2="{x:.1f}" y2="{y + plot_h}" class="{"base" if tick == 0 else "grid"}" stroke-width="1"/>')
        fastest = validator_rows(rows, bench, workload, "valid", VALIDATOR_MODES[0][0])["ns"]
        for i, (mode, name) in enumerate(VALIDATOR_MODES):
            row = validator_rows(rows, bench, workload, "valid", mode)
            velo = mode.startswith("Velo/")
            ry = y + i * row_h + (row_h - thickness) / 2
            body.append(text(24, ry + 11, name, "t1" if velo else "t2", 12, 600 if velo else 400))
            length = track * row["ns"] / top
            tooltip = f'{name}, {workload}: {ns(row["ns"])} ns, {row["allocs"]:.0f} allocations'
            body.append(f"<g><title>{esc(tooltip)}</title>" + bar(x0, ry, length, thickness, "accent" if velo else "muted") + "</g>")
            label = micro(row["ns"]) if i == 0 else f'{micro(row["ns"])} ({times(row["ns"] / fastest)})'
            body.append(text(round(x0 + length + 6, 1), ry + 11, label, "t1" if velo else "t2", 11, 600 if velo else 400))
        y += plot_h + 32
    y -= 14
    for tick in range(0, top + 1, step):
        body.append(text(round(x0 + track * tick / top, 1), y, f"{tick // 1000} µs", "t3", 11, 400, "middle"))
    y += 28
    peer = meta["modules"]["github.com/go-playground/validator/v10"]
    body.append(text(24, y, "The ratios compare with the first Velo row. " + f"go-playground/validator {peer}.", "t3", 12))
    body.append(text(24, y + 18, footer(meta), "t3", 12))
    return svg(width, y + 34, "Struct validation: time per valid JSON request by fixture", body)


def matrix_rules():
    """Returns (rule, ratio) for each rule of the matrix with a valid AllIssues ratio."""
    lines = MATRIX.read_text().splitlines()
    start = lines.index("## Rule matrix")
    rules = []
    for line in lines[start + 1 :]:
        if line.startswith("## "):
            break
        cells = [cell.strip() for cell in line.strip("|").split("|")]
        if not line.startswith("| ") or cells[0] == "Upstream rule":
            continue
        match = re.match(r"([\d.]+)× / ", cells[6])
        if match:
            rules.append((cells[0], float(match[1])))
    recorded = re.search(r"Recorded (\d{4}-\d\d-\d\d)", "\n".join(lines[:5]))[1]
    return rules, datetime.date.fromisoformat(recorded)


def rule_chart(rules, recorded, peer):
    """A histogram of the go-playground/Velo time ratio of each rule."""
    width, left, plot_h = 880, 64, 220
    median = statistics.median(r for _, r in rules)
    counts = [[name for name, r in rules if low <= r < high] for low, high, _ in RULE_BINS]
    while not counts[-1]:
        counts.pop()
    bins = RULE_BINS[: len(counts)]
    top = math.ceil(max(len(c) for c in counts) / 10) * 10
    body = [
        text(24, 40, "Struct rules: go-playground time compared with Velo", "t1", 20, 600),
        text(24, 64, f"{len(rules)} rules with valid inputs from the go-playground test suite. The benchmark of each rule", "t2", 13),
        text(24, 82, f"cycles through its inputs, which are already decoded. For the median rule, go-playground takes {times(median)}", "t2", 13),
        text(24, 100, "the time of Velo.", "t2", 13),
    ]
    y0, x0 = 138 + plot_h, left + 24
    track = width - x0 - 40
    slot = track / len(bins)
    thickness = slot - 24
    for tick in range(0, top + 1, 10):
        y = y0 - plot_h * tick / top
        body.append(f'<line x1="{x0}" y1="{y:.1f}" x2="{x0 + track}" y2="{y:.1f}" class="{"base" if tick == 0 else "grid"}" stroke-width="1"/>')
        body.append(text(x0 - 8, round(y + 4, 1), str(tick), "t3", 11, 400, "end"))
    for i, ((low, high, label), names) in enumerate(zip(bins, counts)):
        x = x0 + i * slot + 12
        height = plot_h * len(names) / top
        examples = ", ".join(sorted(names)[:12]) + (", ..." if len(names) > 12 else "")
        tooltip = f"{label}: {len(names)} rules. {examples}"
        body.append(f"<g><title>{esc(tooltip)}</title>" + column(round(x, 1), y0, height, round(thickness, 1), "accent") + "</g>")
        body.append(text(round(x + thickness / 2, 1), round(y0 - height - 8, 1), str(len(names)), "t1", 13, 600, "middle"))
        body.append(text(round(x + thickness / 2, 1), y0 + 18, label, "t2", 12, 400, "middle"))
        if high <= 1:
            body.append(text(round(x + thickness / 2, 1), y0 + 34, "Velo is slower", "t3", 11, 400, "middle"))
    body.append(text(24, y0 - plot_h / 2, "Rules", "t3", 11))
    y = y0 + 62
    body.append(text(24, y, "go-playground time ÷ Velo time. AllIssues mode: both libraries collect all issues of the value.", "t3", 12))
    body.append(text(24, y + 18, f"go-playground/validator {peer}. Recorded {day(recorded)}. Details: docs/benchmarks/upstream-matrix.md", "t3", 12))
    return svg(width, y + 34, "Struct rules: go-playground time compared with Velo", body)


def schema_tables(meta, rows):
    names = {engine: name for engine, name, _ in SCHEMA_LIBS}
    out = ["### JSON Schema: time compared with Velo", ""]
    out.append("The ratio is the library time divided by the Velo time. Each value is the median of the 15 cases.")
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
        for workload, _ in SCHEMA_WORKLOADS:
            for state in STATES:
                cells = [schema_row(rows, bench, workload, state, e) for e in engines]
                out.append(f"| {workload} | {state} | " + " | ".join(f'{ns(c["ns"])} / {c["allocs"]:.0f}' for c in cells) + " |")
    return out


def validator_tables(rows):
    out = ["", "### Struct validation: complete JSON requests", ""]
    out.append("Each cell gives ns/op and allocations per request. The ratios divide the go-playground time by each Velo time.")
    out += ["", "| Fixture | State | Velo, `DecodeJSON` | Velo, `encoding/json/v2` | go-playground | Ratio to `DecodeJSON` | Ratio to `encoding/json/v2` |"]
    out.append("|---|---|---:|---:|---:|---:|---:|")
    for bench, workload, _ in VALIDATOR_WORKLOADS:
        for state in STATES:
            gen, std, peer = (validator_rows(rows, bench, workload, state, m) for m, _ in VALIDATOR_MODES)
            cells = [f'{ns(c["ns"])} / {c["allocs"]:.0f}' for c in (gen, std, peer)]
            out.append(f"| {workload} | {state} | " + " | ".join(cells) + f' | {peer["ns"] / gen["ns"]:.2f}× | {peer["ns"] / std["ns"]:.2f}× |')
    out += ["", "### Struct validation: values that are already decoded", ""]
    out.append("These cases do not decode JSON. `Struct` is the go-playground call without conversion of its errors to Velo issues.")
    out += ["", "| Fixture | State | Velo `ValidateAll` | go-playground, all issues | go-playground `Struct` | Ratio |"]
    out.append("|---|---|---:|---:|---:|---:|")
    for bench, workload, _ in VALIDATOR_WORKLOADS:
        for state in STATES:
            velo, peer, raw = (validator_rows(rows, bench, workload, state, m) for m in ("Velo/AllIssues", "GoPlayground/AllIssues", "GoPlayground/RawStruct"))
            cells = [f'{ns(c["ns"])} / {c["allocs"]:.0f}' for c in (velo, peer, raw)]
            out.append(f"| {workload} | {state} | " + " | ".join(cells) + f' | {peer["ns"] / velo["ns"]:.2f}× |')
    return out


def rule_table(rules):
    out = ["", "### Struct rules: time ratio of each rule", ""]
    out.append("The benchmark of each rule cycles through its valid inputs from the go-playground test suite. The ratios come from the `AllIssues` column of the [upstream matrix](upstream-matrix.md#rule-matrix).")
    out += ["", "| go-playground time ÷ Velo time | Rules | Rules in the group |", "|---|---:|---|"]
    for low, high, label in RULE_BINS:
        names = sorted(name for name, r in rules if low <= r < high)
        if names:
            out.append(f"| {label} | {len(names)} | " + ", ".join(f"`{n}`" for n in names) + " |")
    return out


def main():
    if len(sys.argv) != 4:
        raise SystemExit(__doc__)
    schema_meta, schema = load(sys.argv[1])
    validator_meta, validator = load(sys.argv[2])
    _, consumer = load(sys.argv[3])
    validator |= consumer
    rules, recorded = matrix_rules()
    peer = validator_meta["modules"]["github.com/go-playground/validator/v10"]
    IMAGES.mkdir(exist_ok=True)
    (IMAGES / "json-schema-speed.svg").write_text(schema_summary_chart(schema_meta, schema))
    (IMAGES / "json-schema-speed-requests.svg").write_text(schema_requests_chart(schema_meta, schema))
    (IMAGES / "validator-speed.svg").write_text(validator_chart(validator_meta, validator))
    (IMAGES / "validator-rule-speed.svg").write_text(rule_chart(rules, recorded, peer))
    tables = schema_tables(schema_meta, schema) + validator_tables(validator) + rule_table(rules)
    doc = DOC.read_text()
    start, end = "<!-- speed tables start -->", "<!-- speed tables end -->"
    pattern = re.compile(re.escape(start) + ".*?" + re.escape(end), re.S)
    if not pattern.search(doc):
        raise SystemExit(f"{DOC} has no {start} and {end} markers")
    DOC.write_text(pattern.sub(lambda _: start + "\n\n" + "\n".join(tables) + "\n\n" + end, doc))


if __name__ == "__main__":
    main()
