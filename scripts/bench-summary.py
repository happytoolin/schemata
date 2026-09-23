"""Summarize repeated Go benchmarks. Usage: python3 scripts/bench-summary.py LOG."""

import json
from pathlib import Path
import re
import statistics
import sys

source = Path(sys.argv[1])
samples = {}
for line in source.read_text().splitlines():
    match = re.fullmatch(
        r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",
        line,
    )
    if match:
        samples.setdefault(match[1], []).append(tuple(map(float, match.groups()[1:])))
if not samples or any(len(values) != 5 for values in samples.values()):
    raise SystemExit("Expected five samples for every benchmark")
rows = [
    {
        "name": name,
        "ns": statistics.median(v[0] for v in values),
        "min_ns": min(v[0] for v in values),
        "max_ns": max(v[0] for v in values),
        "bytes": statistics.median(v[1] for v in values),
        "allocs": statistics.median(v[2] for v in values),
        "samples": len(values),
    }
    for name, values in samples.items()
]
target = source.with_suffix(".json")
target.write_text(json.dumps({"source": source.name, "rows": rows}, indent=2) + "\n")
print(f"Wrote {len(rows)} medians to {target}")
