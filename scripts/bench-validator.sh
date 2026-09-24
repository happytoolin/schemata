#!/bin/sh
# Run correctness and fuzz checks before this timing-only script.
set -eu
cd "$(dirname "$0")/.."
output=${1:-/tmp/velo-validator-bench.txt}
case "$output" in
  /*) ;;
  *) output="$PWD/$output" ;;
esac
export GOMAXPROCS=1 GOEXPERIMENT= GOWORK=off
cd benchmarks/validator
{
  date -u '+%Y-%m-%dT%H:%M:%SZ'
  go version
  go env GOOS GOARCH GOEXPERIMENT
  go list -m github.com/go-playground/validator/v10
  uname -sm
  for round in 1 2 3 4 5; do
    go test -run '^$' -bench '^BenchmarkValidator$' \
      -benchmem -benchtime=200ms -count=1 -cpu=1 .
  done
} > "$output" 2>&1
