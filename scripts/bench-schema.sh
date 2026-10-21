#!/bin/sh
# Correctness and fuzz runs must finish before this timing-only script starts.
set -eu
cd "$(dirname "$0")/.."
export GOMAXPROCS=1 GOEXPERIMENT=
output=${1:-/tmp/velo-json-schema-bench.txt}
{
  go version
  go env GOOS GOARCH GOEXPERIMENT
  uname -sm
  for round in 1 2 3 4 5; do
    go test -run '^$' -bench '^(BenchmarkJSONSchema|BenchmarkSchemaCompile)$' \
      -benchmem -benchtime=200ms -count=1 -cpu=1 .
  done
} > "$output" 2>&1
