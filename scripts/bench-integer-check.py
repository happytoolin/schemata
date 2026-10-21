"""Compare prebuilt approach test binaries without running tests during timing.

Usage: python3 scripts/bench-integer-check.py BEFORE AFTER OUTPUT_PREFIX BASELINE_REF
Build both binaries with `go test -c` in benchmarks/approaches, after correctness
checks finish. Each output log has five samples and works with bench-summary.py.
"""

from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import statistics
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
BENCH = ("^BenchmarkApproaches$/(Bounds|Text|Nested)$/"
         "(valid|invalid|mixed)$/(Generated|ManualDirect)$/"
         "(Check|FirstIssue|AllIssues|DecodeAllIssues)$")
LINE = re.compile(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    before, after, prefix = (Path(p).resolve() for p in sys.argv[1:4])
    baseline = subprocess.check_output(["git", "rev-parse", sys.argv[4]], cwd=ROOT, text=True).strip()
    env = dict(os.environ, GOMAXPROCS="1", GOWORK="off", GOEXPERIMENT="", GOFLAGS="")
    binaries = {"before": before, "after": after}
    logs = {name: prefix.with_name(prefix.name + "-" + name + ".txt") for name in binaries}
    version = subprocess.check_output(["go", "version"], text=True).strip()
    cpu = platform.processor()
    if sys.platform == "darwin":
        cpu = subprocess.check_output(["sysctl", "-n", "machdep.cpu.brand_string"], text=True).strip()
    metadata = dict(started_at=datetime.now(timezone.utc).isoformat(), go=version,
                    cpu=cpu, platform=platform.platform(), baseline_commit=baseline,
                    gomaxprocs=1, benchtime="200ms", rounds=5,
                    binary_sha256={k: sha(p) for k, p in binaries.items()},
                    source_sha256={p: sha(ROOT / p) for p in ["internal/gen/gen.go",
                        "benchmarks/approaches/models/velo.gen.go", "benchmarks/approaches/compare_test.go",
                        "benchmarks/approaches/direct_test.go"]},
                    notes=["Prebuilt binaries; correctness and fuzz checks finished before timing.",
                           "Order alternates by round; only one benchmark process runs at a time.",
                           "Five 200 ms samples per case; one Go execution thread; no CPU pinning.",
                           "Cases and the shared function-call harness match the approach study.",
                           "Ranges are observed extrema, not confidence intervals. No significance test."],
                    order=[])
    for name, log in logs.items():
        log.write_text(f"{metadata['started_at']}\n{version}\n{cpu}\nvariant: {name}\n")
    samples = {name: {} for name in binaries}
    for round_number in range(5):
        order = ["before", "after"] if round_number % 2 == 0 else ["after", "before"]
        for name in order:
            args = [str(binaries[name]), "-test.run=^$", "-test.bench=" + BENCH,
                    "-test.benchmem", "-test.benchtime=200ms", "-test.count=1", "-test.cpu=1"]
            result = subprocess.run(args, cwd=ROOT / "benchmarks/approaches", env=env,
                                    text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            with logs[name].open("a") as log:
                log.write(f"round: {round_number + 1}\n" + result.stdout)
            if result.returncode:
                raise RuntimeError(result.stdout)
            count = 0
            for line in result.stdout.splitlines():
                match = LINE.fullmatch(line)
                if match:
                    case = match[1]
                    samples[name].setdefault(case, []).append(tuple(map(float, match.groups()[1:])))
                    count += 1
            if count != 72:
                raise RuntimeError(f"Expected 72 cases, got {count}")
            metadata["order"].append(dict(round=round_number + 1, variant=name))
            print(f"Round {round_number + 1}/5: {name} complete", flush=True)
    if samples["before"].keys() != samples["after"].keys():
        raise RuntimeError("Mismatched cases")
    rows = []
    for case in samples["before"]:
        row = {"name": case}
        for name in binaries:
            values = samples[name][case]
            if len(values) != 5:
                raise RuntimeError(f"Expected five samples for {case}")
            row[name] = dict(ns=statistics.median(v[0] for v in values),
                             min_ns=min(v[0] for v in values), max_ns=max(v[0] for v in values),
                             bytes=statistics.median(v[1] for v in values),
                             allocs=statistics.median(v[2] for v in values), samples=5)
        row["change_percent"] = (row["after"]["ns"] / row["before"]["ns"] - 1) * 100
        rows.append(row)
    metadata["finished_at"] = datetime.now(timezone.utc).isoformat()
    output = prefix.with_suffix(".json")
    output.write_text(json.dumps(dict(environment=metadata, rows=rows), indent=2) + "\n")
    print(f"Wrote {output}")


if __name__ == "__main__":
    main()
