#!/bin/sh
# Runs the correctness checks that CI runs. Usage: check.sh [MODULE...]
# With no MODULE, checks the root module, the ext module, and each benchmark
# module.
# Run timing only after these checks finish.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
export GOWORK=off GOEXPERIMENT=
modules=${*:-. ext benchmarks/approaches benchmarks/schema benchmarks/validator}
# The tree state includes local edits, so the check also works before a commit.
# It covers the whole repository, because a module can change files outside
# its directory.
state() { { git status --porcelain -- "$root"; git diff -- "$root"; } | git hash-object --stdin; }
for module in $modules; do
  echo "==> $module"
  cd "$root/$module"
  before=$(state)
  go generate ./...
  go mod tidy
  if [ "$(state)" != "$before" ]; then
    echo "go generate or go mod tidy changed files:" >&2
    git status --short -- "$root" >&2
    exit 1
  fi
  # The ext module does not require the runtime module, so it has no velogen.
  if [ "$module" != ext ]; then
    go run github.com/happytoolin/velo/cmd/velogen -check ./...
  fi
  # Reads .golangci.yml at the repository root.
  go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...
  # Checks tracked and new Go files. A deleted file is skipped.
  unformatted=$(git ls-files -co --exclude-standard -- '*.go' |
    while read -r file; do [ ! -f "$file" ] || echo "$file"; done | xargs gofmt -l)
  if [ -n "$unformatted" ]; then
    echo "gofmt needed:" >&2
    echo "$unformatted" >&2
    exit 1
  fi
  if [ "$module" = . ] && [ "$(go list -m all | wc -l | tr -d ' ')" != 1 ]; then
    echo "the runtime module has dependencies" >&2
    exit 1
  fi
  if [ -d cmd/upstream-capture ]; then
    # Runs the pinned upstream test suite with the recorder.
    capture=$(mktemp)
    go run ./cmd/upstream-capture -output "$capture"
    rm -f "$capture"
  fi
  go vet ./...
  go test ./...
  go test -race ./...
done
