#!/bin/sh
# Runs every fuzz target, one at a time. Usage: fuzz.sh [MODULE...]
# With no MODULE, fuzzes the root module and each benchmark module.
# FUZZTIME sets the time for each target (default 10s). FUZZ is an awk
# regular expression that selects targets by name (default: all targets).
# Run timing only after these runs finish.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
export GOWORK=off GOEXPERIMENT=
fuzztime=${FUZZTIME:-10s}
pattern=${FUZZ:-.}
modules=${*:-. benchmarks/approaches benchmarks/schema benchmarks/validator}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
failed=
for module in $modules; do
  cd "$root/$module"
  go generate ./...
  go test -list '^Fuzz' ./... > "$work/list"
  # go test -list prints the target names of each package before its "ok" line.
  awk -v pattern="$pattern" '
    /^Fuzz/ { if ($1 ~ pattern) names[n++] = $1; next }
    /^ok/ { for (i = 0; i < n; i++) print $2, names[i]; n = 0 }
  ' "$work/list" > "$work/targets"
  while read -r package target; do
    echo "==> $target ($fuzztime)"
    # A short minimization time keeps a slow target from pausing every worker.
    if ! go test -run '^$' -fuzz "^$target\$" -fuzztime "$fuzztime" -fuzzminimizetime 5s "$package"; then
      failed="$failed $target"
    fi
  done < "$work/targets"
done
if [ -n "$failed" ]; then
  echo "failed:$failed" >&2
  exit 1
fi
