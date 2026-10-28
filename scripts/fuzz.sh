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
: > "$work/summary"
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
    # With set -e, a failed command outside "||" would end the group before it
    # writes the status.
    { status=0
      go test -run '^$' -fuzz "^$target\$" -fuzztime "$fuzztime" -fuzzminimizetime 5s "$package" 2>&1 || status=$?
      echo "$status" > "$work/status"; } | tee "$work/out"
    if [ "$(cat "$work/status")" != 0 ]; then
      failed="$failed $target"
    fi
    # The last progress line gives the inputs run, the new interesting
    # inputs, and the corpus size. A target that never leaves the baseline
    # coverage of its corpus fuzzes nothing.
    awk -v target="$target" '
      /now fuzzing/ { fuzzing = 1 }
      /execs: / { line = $0 }
      END {
        execs = "-"; new = "-"; total = "-"
        if (match(line, /execs: [0-9]+/)) execs = substr(line, RSTART + 7, RLENGTH - 7)
        if (match(line, /interesting: [0-9]+/)) new = substr(line, RSTART + 13, RLENGTH - 13)
        if (match(line, /total: [0-9]+/)) total = substr(line, RSTART + 7, RLENGTH - 7)
        printf "%-34s %12s %5s %7s%s\n", target, execs, new, total, fuzzing ? "" : "  baseline only"
      }
    ' "$work/out" >> "$work/summary"
  done < "$work/targets"
done
echo
printf '%-34s %12s %5s %7s\n' target execs new corpus
cat "$work/summary"
if grep -q 'baseline only' "$work/summary"; then
  echo "A target with \"baseline only\" spent FUZZTIME on its corpus. Run it longer." >&2
fi
if [ -n "$failed" ]; then
  echo "failed:$failed" >&2
  exit 1
fi
