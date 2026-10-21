#!/bin/sh
# Timing only. Finish correctness and fuzz checks first.
set -eu
cd "$(dirname "$0")/.."
output=${1:-/tmp/velo-approaches-bench.txt}
case "$output" in
  /*) ;;
  *) output="$PWD/$output" ;;
esac
export GOMAXPROCS=1 GOEXPERIMENT= GOWORK=off
cd benchmarks/approaches
{
  date -u '+%Y-%m-%dT%H:%M:%SZ'
  go version
  go env GOOS GOARCH GOEXPERIMENT
  uname -sm
  for round in 1 2 3 4 5; do
    go test -run '^$' -bench '^(BenchmarkApproaches|BenchmarkSetup)$' \
      -benchmem -benchtime=200ms -count=1 -cpu=1 .
  done
} > "$output" 2>&1
