"""Measure two prebuilt Go test binaries in alternating serial rounds."""

import argparse
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--before", required=True, type=Path)
parser.add_argument("--after", required=True, type=Path)
parser.add_argument("--before-commit", required=True)
parser.add_argument("--bench", required=True)
parser.add_argument("--benchtime", default="500ms")
parser.add_argument("--cwd", type=Path, default=Path.cwd())
parser.add_argument("--output", required=True, type=Path)
args = parser.parse_args()
environment_path = args.output.with_suffix(".environment.json")
if args.output.exists() or environment_path.exists():
    raise SystemExit("Output already exists")
root = Path(__file__).resolve().parents[1]
sources = sorted(p for p in root.rglob("*.go") if ".git" not in p.parts and "testdata" not in p.parts)
environment = {
    "date_utc": datetime.now(timezone.utc).isoformat(),
    "before_commit": args.before_commit,
    "after_source_sha256": {str(p.relative_to(root)): hashlib.sha256(p.read_bytes()).hexdigest() for p in sources},
    "go_version": subprocess.check_output(["go", "version"], text=True).strip(),
    "gomaxprocs": 1,
    "samples": 5,
    "benchtime": args.benchtime,
    "bench": args.bench,
    "working_directory": str(args.cwd.resolve()),
    "order": "alternating before/after binaries, serial",
    "binary_sha256": {label: hashlib.sha256(binary.read_bytes()).hexdigest()
                      for label, binary in (("Before", args.before), ("After", args.after))},
}
environment_path.write_text(json.dumps(environment, indent=2) + "\n")
env = dict(os.environ, GOMAXPROCS="1", GOEXPERIMENT="", GOWORK="off")
with args.output.open("x") as log:
    log.write(json.dumps({k: v for k, v in environment.items() if k != "after_source_sha256"}) + "\n")
    log.flush()
    for round in range(5):
        runs = [("Before", args.before), ("After", args.after)]
        if round % 2:
            runs.reverse()
        for label, binary in runs:
            command = [str(binary.resolve()), "-test.run", "^$", "-test.bench", args.bench,
                       "-test.benchtime", args.benchtime, "-test.benchmem", "-test.cpu", "1"]
            result = subprocess.run(command, cwd=args.cwd, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            log.write(re.sub(r"(?m)^Benchmark", "Benchmark" + label, result.stdout))
            log.flush()
            if result.returncode:
                raise SystemExit(f"Benchmark failed; see {args.output}")
