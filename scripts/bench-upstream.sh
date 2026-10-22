#!/bin/sh
# Finish correctness and fuzz checks before running this timing-only script.
# Usage: bench-upstream.sh [OUTPUT [PATTERN]]. PATTERN is a -test.bench
# pattern; the default times every group. VELO_UPSTREAM_ROUNDS sets the number
# of samples (default 5), and VELO_UPSTREAM_BENCHTIME sets the time of each
# sample (default 100ms). The matrix needs the defaults.
set -eu
cd "$(dirname "$0")/.."
output=${1:-/tmp/velo-upstream-bench.txt}
pattern=${2:-'^BenchmarkUpstream(Rules|Core|Structs|Durations|Conditionals|Maps|Times)$'}
rounds=${VELO_UPSTREAM_ROUNDS:-5}
case "$output" in
  /*) ;;
  *) output="$PWD/$output" ;;
esac
if [ -e "$output" ]; then
  echo "Output already exists: $output" >&2
  exit 1
fi
export GOMAXPROCS=1 GOEXPERIMENT= GOWORK=off
bench_duration=${VELO_UPSTREAM_BENCHTIME:-100ms}
export VELO_UPSTREAM_BENCHTIME="$bench_duration" VELO_UPSTREAM_ROUNDS="$rounds" VELO_UPSTREAM_PATTERN="$pattern"
bench_tmp=$(mktemp -d)
trap 'rm -rf "$bench_tmp"' EXIT HUP INT TERM
cd benchmarks/validator
go test -c -o "$bench_tmp/validator.test" .
python3 - "$output" "$bench_tmp/validator.test" <<'PY'
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
module = Path.cwd()
root = module.parents[1]
files = sorted(set(root.glob("*.go")) | set((root / "internal" / "gen").glob("*.go"))
               | set((root / "examples").rglob("*.go"))
               | set(module.glob("*.go")) | set((module / "upstream").glob("*.go"))
               | set((module / "mapvalue").glob("*.go")) | set((module / "fixtures").glob("*.go"))
               | set((module / "cmd" / "upstream-import").glob("*.go"))
               | set((module / "cmd" / "upstream-capture").glob("*.go"))
               | {module / "cmd" / "upstream-capture" / "recorder.txt", module / "testdata" / "captures.json",
                  module / "testdata" / "captures.json.manifest.json", module / "testdata" / "upstream" / "manifest.json"}
               | {root / "go.mod", module / "go.mod", module / "go.sum"})
peer = json.loads(subprocess.check_output(["go", "list", "-m", "-json", "github.com/go-playground/validator/v10"]))
manifest = json.loads((module / "testdata" / "upstream" / "manifest.json").read_text())
if peer["Version"] != manifest["version"] or peer["Sum"] != manifest["module_sum"]:
    raise SystemExit("Peer module does not match the source pin")
data = {"date_utc": datetime.now(timezone.utc).isoformat(), "go_version": subprocess.check_output(["go", "version"], text=True).strip(),
        "go_env": json.loads(subprocess.check_output(["go", "env", "-json", "GOOS", "GOARCH", "GOEXPERIMENT"])),
        "peer": {k: peer[k] for k in ["Path", "Version", "Sum"]}, "benchtime": os.environ["VELO_UPSTREAM_BENCHTIME"],
        "samples": int(os.environ["VELO_UPSTREAM_ROUNDS"]), "pattern": os.environ["VELO_UPSTREAM_PATTERN"], "gomaxprocs": 1, "engine_order": "alternates by round",
        "binary_sha256": hashlib.sha256(Path(sys.argv[2]).read_bytes()).hexdigest(),
        "source_sha256": {str(p.relative_to(root)): hashlib.sha256(p.read_bytes()).hexdigest() for p in files}}
Path(sys.argv[1]).with_suffix(".environment.json").write_text(json.dumps(data, indent=2) + "\n")
PY
# The Go timer stops while macOS sleeps, so idle sleep only adds wall time.
if command -v caffeinate >/dev/null 2>&1; then
  caffeinate -i -w $$ >/dev/null 2>&1 &
fi
exec 3>&2
{
  date -u '+%Y-%m-%dT%H:%M:%SZ'
  go version
  go env GOOS GOARCH GOEXPERIMENT
  go list -m github.com/go-playground/validator/v10
  uname -sm
  round=1
  while [ "$round" -le "$rounds" ]; do
    echo "round $round of $rounds" >&3
    if [ $((round % 2)) -eq 0 ]; then
      export VELO_UPSTREAM_PEER_FIRST=1
    else
      export VELO_UPSTREAM_PEER_FIRST=0
    fi
    "$bench_tmp/validator.test" -test.run '^$' \
      -test.bench "$pattern" \
      -test.benchmem -test.benchtime "$bench_duration" -test.count=1 -test.cpu=1
    round=$((round + 1))
  done
} > "$output" 2>&1
