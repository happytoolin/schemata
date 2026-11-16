#!/bin/sh
# Timing only. Finish correctness and fuzz checks before running this script.
set -eu
cd "$(dirname "$0")/.."
output=${1:-/tmp/schemata-schema-libraries-bench.txt}
case "$output" in /*) ;; *) output="$PWD/$output" ;; esac
export GOMAXPROCS=1 GOEXPERIMENT= GOWORK=off
cd benchmarks/schema
{
  date -u '+%Y-%m-%dT%H:%M:%SZ'
  go version
  go env GOOS GOARCH GOEXPERIMENT
  go list -m github.com/santhosh-tekuri/jsonschema/v6 github.com/kaptinlin/jsonschema \
    github.com/google/jsonschema-go github.com/xeipuuv/gojsonschema github.com/qri-io/jsonschema
  uname -sm
  for round in 1 2 3 4 5; do
    go test -run '^$' -bench '^BenchmarkSchema(Libraries|Acceptance)$' -benchmem -benchtime=200ms -count=1 -cpu=1 .
  done
} > "$output" 2>&1
