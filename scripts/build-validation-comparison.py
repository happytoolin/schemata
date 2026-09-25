"""Build the offline HTML comparison from checked-in benchmark measurements.

Run from any directory: python3 scripts/build-validation-comparison.py
This copies recorded data. It does not run or combine benchmark workloads.
"""

import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"


def main():
    rows = []
    sources = []

    def read(name):
        path = DOCS / name
        data = path.read_bytes()
        return json.loads(data), {"path": name, "sha256": hashlib.sha256(data).hexdigest(), "count": 0}

    for file, suite, date in [
        ("bench-approaches.json", "approaches", "2026-09-25"),
        ("bench-validator.json", "native", "2026-09-24"),
        ("bench-consumer.json", "native", "2026-09-25"),
        ("bench-schema-libraries.json", "schema", "2026-09-25"),
    ]:
        data, source = read(file)
        for original in data["rows"]:
            parts = original["name"].split("/")
            if parts[0] == "BenchmarkSetup":
                _, workload, engine = parts
                group, input_kind, mode = "setup", "setup", "Compile"
            else:
                _, workload, input_kind, engine, mode = parts
                group = suite
            if file == "bench-validator.json":
                workload = "rules-" + workload.lower()
            row = {k: original[k] for k in ("ns", "min_ns", "max_ns", "bytes", "allocs", "samples")}
            row.update(suite=group, workload=workload, input=input_kind, engine=engine, mode=mode,
                       source=file, date=date, original_name=original["name"])
            rows.append(row)
            source["count"] += 1
        sources.append(source)

    archive, source = read("research/validator-results.json")
    for original in archive["rows"]:
        parts = original["name"].split("/")
        if len(parts) != 4 or parts[0] != "BenchmarkJSON" or parts[-1] not in ("Google", "Tekuri"):
            continue
        _, case, mode, engine = parts
        workload, input_kind = case.rsplit("_", 1)
        row = {k: original[k] for k in ("ns", "min_ns", "max_ns", "bytes", "allocs", "samples")}
        row.update(suite="archive", workload=workload, input=input_kind, engine=engine, mode=mode,
                   source=source["path"], date=archive["environment"]["date"], original_name=original["name"])
        rows.append(row)
        source["count"] += 1
    sources.append(source)

    builds, source = read("bench-approach-builds.json")
    assert len(builds["verification"]) == 10 and all(v["identical"] for v in builds["verification"])
    for original in builds["summary"]:
        row = dict(suite="build", workload="Build", input=original["state"], mode="Build", engine=original["mode"],
                   ns=original["median_ms"] * 1e6, min_ns=original["min_ms"] * 1e6,
                   max_ns=original["max_ms"] * 1e6, samples=original["samples"],
                   generation_ms=original["generation_ms"], build_ms=original["build_ms"],
                   source=source["path"], date=builds["date"][:10])
        rows.append(row)
        source["count"] += 1
    sources.append(source)

    # Every case has its own suite, workload, input, mode, and engine identity.
    # Never aggregate similarly named models across studies.
    keys = [(r["suite"], r["workload"], r["input"], r["mode"], r["engine"]) for r in rows]
    assert len(keys) == len(set(keys))
    assert all(r["samples"] == 5 and r["min_ns"] <= r["ns"] <= r["max_ns"] for r in rows)
    assert len(rows) == 318
    payload = dict(rows=rows, sources=sources,
                   environment=json.loads((DOCS / "bench-approaches-environment.json").read_text()),
                   archived_environment=archive["environment"],
                   build_observations=builds["rows"], build_verification=builds["verification"],
                   note="Separate matched suites. Values are recorded medians, not pooled results. Dates use the source reports.")
    template = (ROOT / "scripts/validation-comparison.template.html").read_text()
    assert template.count("@@BENCHMARK_DATA@@") == 1
    inline_json = json.dumps(payload, separators=(",", ":"), ensure_ascii=True).replace("<", "\\u003c")
    html = template.replace("@@BENCHMARK_DATA@@", inline_json)
    output = DOCS / "validation-comparison.html"
    output.write_text(html)
    print(f"Wrote {output} ({len(rows)} measurement rows, {len(html.encode()):,} bytes)")


if __name__ == "__main__":
    main()
