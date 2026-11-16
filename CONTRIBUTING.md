# Contributing to Velo

## Requirements

- Go 1.27.1 or later. Do not set `GOEXPERIMENT`.
- A POSIX shell for the scripts in `scripts/`.
- Python 3 for the benchmark summaries and charts.

The runtime module must keep zero dependencies outside the standard library. Test-only dependencies belong in the `benchmarks/schema` module.

## Repository layout

```text
.                       the velo package: the Issue type
├── jsonschema/         the JSON Schema compiler and validator
├── internal/           IDNA, regular expressions, and the mutation test tool
├── examples/           runnable programs
├── testdata/           request corpora
├── benchmarks/schema/  comparison with other JSON Schema libraries, and external suites
├── docs/               user documentation, architecture, and benchmark reports
└── scripts/            check, fuzz, and timing scripts
```

`benchmarks/schema` is a separate Go module. Its `replace` directive uses this checkout. `go test ./...` in the root does not enter this module; the scripts below do.

## Generated files

`internal/idna/tables.go` and `internal/ecmaregex/tables.go` are generator output. Do not edit them. Change the generator in `benchmarks/schema/cmd`, then run `go generate ./...` in `benchmarks/schema`.

## Checks

Run the same checks as CI before you open a pull request:

```sh
sh scripts/check.sh                 # all modules
sh scripts/check.sh .               # the root module only
```

For each module, the script runs `go generate` and `go mod tidy`, and fails if either changes a file. Then it runs golangci-lint, gofmt, `go vet`, `go test`, and `go test -race`. In the root module, it also checks that the runtime has no dependencies.

## Lint

`scripts/check.sh` runs golangci-lint v2.15.0 in each module. All modules use `.golangci.yml` at the repository root. To run only the linter in one module:

```sh
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...
```

The configuration enables three groups of linters:

- Complexity and nesting: `gocognit` and `gocyclo` above 20, `nestif` at 4 or more, `funlen` above 100 lines or 60 statements, `maintidx`, and the revive rule `max-control-nesting` above 4. `funlen` does not check tests, because a table-driven test keeps its cases in the function.
- Errors and likely bugs, such as `errcheck`, `errorlint`, `gosec`, `govet`, and `staticcheck` with all checks.
- Idiomatic and simple code, such as `gocritic`, `revive`, `modernize`, and `unparam`.

Keep each function under the complexity limits. Use an early return, a `switch`, or a small helper with a clear name in place of nested `if` and `else` blocks. Clear code is better than short code.

When a finding is wrong for one line, add `//nolint:<linter> // <reason>`. The linter rejects a `nolint` comment without a linter name or a reason. A hot path can stay above a limit when a split makes it slower. Give the measurement in the pull request.

## Fuzzing

```sh
sh scripts/fuzz.sh                                  # every target, 10 seconds each
FUZZTIME=60s sh scripts/fuzz.sh benchmarks/schema
FUZZ='Parity$' sh scripts/fuzz.sh .                 # targets that match a pattern
```

The script finds every `Fuzz` function and runs each one separately. When a target fails, Go saves the input under `testdata/fuzz/<Target>/`. Fix the bug, then commit that file as a regression seed.

At the end, the script prints a table with one row for each target: the inputs that it ran, the new interesting inputs, and the corpus size. A target marked `baseline only` spent all of `FUZZTIME` on the coverage of its seed corpus and fuzzed no new input. Run such a target again with a longer `FUZZTIME`.

Ten seconds for each target finds only shallow bugs. CI does not fuzz on pushes and pull requests. Run `scripts/fuzz.sh` locally before a change is merged. For a long hosted run, start the CI workflow by hand in the Actions tab and set `fuzztime`, for example `10m`. Run the same budget before a release, and after a change to a keyword or a parser:

```sh
FUZZTIME=10m sh scripts/fuzz.sh
```

The targets in `benchmarks/schema` compare Velo with the other JSON Schema libraries, so they need the longest runs.

## Mutation testing

`internal/cmd/mutate` checks that the tests detect small changes to the code. It changes one operator at a time, such as `<` to `<=` or `&&` to `||`, and runs the tests against each change. A change that every test run accepts "lives". A lived change marks code that no test checks, or a change that does not alter behavior.

```sh
# The JSON Schema package, with the comparisons in benchmarks/schema.
go run ./internal/cmd/mutate -test jsonschema:. -test benchmarks/schema:. -out /tmp/jsonschema.jsonl jsonschema
# After new tests: run only the changes that lived before.
go run ./internal/cmd/mutate -test jsonschema:. -test benchmarks/schema:. -lived /tmp/jsonschema.jsonl jsonschema
```

The tool gives each change to `go test` through `-overlay`, so the files on disk do not change. It first runs the tests once without a change and stops when they fail, because a failed test would kill every change. Changes run in parallel. A whole run of the JSON Schema package took 19 minutes with 6 workers on a 10-core computer.

For each lived change, add a test that fails with the change, or explain in the pull request why no input can show it. Line numbers change with each edit, so the repository keeps no list of these changes. Use an oracle where one exists: another JSON Schema library, the standard library, or the specification.

## Tests

Each behavior change needs tests at the matching level:

| Change | Test |
|---|---|
| An internal helper, such as `internal/idna` | A table test in its package. Compare with the standard library or a reference implementation in a fuzz target when one exists. |
| A JSON Schema keyword | `jsonschema/schema_test.go`, plus the JSON Schema Test Suite files in `jsonschema/testdata/json-schema-suite/`. |

`TestForeignSuites` in `benchmarks/schema` also runs the JSON Schema tests of other libraries, such as Ajv. `TestSchemaStore` runs the test files of famous SchemaStore schemas. When Velo gives another result on purpose, add the group to `foreignDifferences`, or the file to `schemaStoreDifferences`, with the reason.

An unsupported keyword must cause a compile error. Never skip an assertion silently. `IsValid`, `Validate`, and `ValidateAll` must accept the same documents and report the same first issue, so test every result mode. `assertJSONModes` in the `jsonschema` tests checks the three modes.

## Timing

Run timing only after the checks and fuzz runs finish, on a machine with low load. Timing scripts use `GOMAXPROCS=1` and report medians of several samples:

| Script | Measures |
|---|---|
| `scripts/bench-schema-libraries.sh` | JSON Schema validation against five other libraries. |

Summarize a run with `python3 scripts/bench-summary.py OUTPUT`. Keep raw logs, coverage profiles, and check logs out of Git. Put the before and after results of a speed change in its pull request.

## Pull requests

- Keep one change in each pull request.
- Use a conventional title, such as `feat: add the duration format` or `fix: reject NaN in minimum`.
- Describe the before and after behavior and the checks that you ran.
- Pull requests are merged with squash.
