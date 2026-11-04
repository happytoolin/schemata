# Contributing to Velo

## Requirements

- Go 1.27.1 or later. Do not set `GOEXPERIMENT`.
- A POSIX shell for the scripts in `scripts/`.
- Python 3 for the benchmark summaries and the upstream matrix.

The runtime module must keep zero dependencies outside the standard library. A check that needs a library outside the standard library belongs in the `ext` module. Test-only dependencies belong in a module under `benchmarks/`.

## Repository layout

```text
.                       the velo package: runtime checks, issues, and the JSON Schema runtime
├── cmd/velogen/        the code generator command
├── internal/gen/       the generator: model discovery, rules, and code emission
├── ext/                the ext module: checks that need a library outside the standard library
├── examples/           runnable programs and example models
├── testdata/           request corpora and JSON Schema test fixtures
├── benchmarks/
│   ├── validator/      comparison with go-playground/validator and its pinned upstream cases
│   ├── schema/         comparison with two JSON Schema libraries
│   └── approaches/     comparison of generation with other validation approaches
├── docs/               user documentation, architecture, and benchmark reports
└── scripts/            check, fuzz, and timing scripts
```

`ext/` and each directory under `benchmarks/` are separate Go modules. Each benchmark module has `replace` directives that use this checkout. `go test ./...` in the root does not enter these modules; the scripts below do.

## Generated files

Files named `velo.gen.go` are generator output. Do not edit them. Change `internal/gen` or the model, then run:

```sh
go generate ./...
```

In `benchmarks/validator`, the upstream importer writes the case files in `upstream/` from `testdata/captures.json`. Git ignores those files and the `velo.gen.go` files that `.gitignore` lists there. Run `go generate ./...` in that module before you run its tests.

## Checks

Run the same checks as CI before you open a pull request:

```sh
sh scripts/check.sh                 # all modules
sh scripts/check.sh .               # the root module only
```

For each module, the script runs `go generate` and `go mod tidy`, and fails if either changes a file. Then it runs `velogen -check` (not in `ext`, which has no models), golangci-lint, gofmt, `go vet`, `go test`, and `go test -race`. In the root module, it also checks that the runtime has no dependencies. In `benchmarks/validator`, it also runs the pinned upstream test suite with the capture recorder.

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
FUZZTIME=60s sh scripts/fuzz.sh benchmarks/validator
FUZZ='Parity$' sh scripts/fuzz.sh .                 # targets that match a pattern
```

The script finds every `Fuzz` function and runs each one separately. When a target fails, Go saves the input under `testdata/fuzz/<Target>/`. Fix the bug, then commit that file as a regression seed.

At the end, the script prints a table with one row for each target: the inputs that it ran, the new interesting inputs, and the corpus size. A target marked `baseline only` spent all of `FUZZTIME` on the coverage of its seed corpus and fuzzed no new input. Run such a target again with a longer `FUZZTIME`.

`FuzzUpstreamModes` starts with about 4,300 seed inputs. It needs at least 60 seconds before it fuzzes new inputs.

Ten seconds for each target finds only shallow bugs. CI does not fuzz on pushes and pull requests. Run `scripts/fuzz.sh` locally before a change is merged. For a long hosted run, start the CI workflow by hand in the Actions tab and set `fuzztime`, for example `10m`. Run the same budget before a release, and after a change to a rule, a parser, or the generator:

```sh
FUZZTIME=10m sh scripts/fuzz.sh
```

The targets in `benchmarks/validator` and `benchmarks/schema` compare Velo with go-playground/validator and with the other JSON Schema libraries, so they need the longest runs.

## Mutation testing

`internal/cmd/mutate` checks that the tests detect small changes to the code. It changes one operator at a time, such as `<` to `<=` or `&&` to `||`, and runs the tests against each change. A change that every test run accepts "lives". A lived change marks code that no test checks, or a change that does not alter behavior.

```sh
# The root package, with the go-playground comparison in benchmarks/validator.
go run ./internal/cmd/mutate -test .:. -test benchmarks/validator:. \
  -skip 'TestUpstreamCases/TestUnixDomainSocketExistsValidation' -out /tmp/root.jsonl .
# The JSON Schema package, with the comparisons in benchmarks/schema.
go run ./internal/cmd/mutate -test jsonschema:. -test benchmarks/schema:. jsonschema
# After new tests: run only the changes that lived before.
go run ./internal/cmd/mutate -test .:. -test benchmarks/validator:. \
  -skip 'TestUpstreamCases/TestUnixDomainSocketExistsValidation' -lived /tmp/root.jsonl .
```

The tool gives each change to `go test` through `-overlay`, so the files on disk do not change. It first runs the tests once without a change and stops when they fail, because a failed test would kill every change. In a new checkout, run `go generate ./...` in `benchmarks/validator` first. Changes run in parallel, so skip the upstream socket test: the test process that serves the socket can stop before another one reads it. A whole run of the JSON Schema package took 19 minutes with 6 workers on a 10-core computer.

For each lived change, add a test that fails with the change, or explain in the pull request why no input can show it. Line numbers change with each edit, so the repository keeps no list of these changes. Use an oracle where one exists: go-playground/validator, the standard library, or the specification.

## Tests

Each behavior change needs tests at the matching level:

| Change | Test |
|---|---|
| A rule in the generator | `internal/gen`: a `<Topic>Generation` test that checks the emitted code with `requireGenerated`, and a `<Topic>GenerationErrors` test that passes each rejected model to `requireRejected`. Add the rule to `docs/rules.md`; `TestRulesDocumented` fails until the page names it. |
| A runtime helper | A table test in the root package. Compare with the standard library or a reference implementation in a `Fuzz<Topic>Parity` target when one exists. |
| A go-playground rule | `benchmarks/validator`: a parity test against the pinned go-playground version, and a fuzz target for input classes that a table cannot cover. Add the rule to `sharedPredicates`, so `TestExternalInputs` compares it on the inputs of other libraries. |
| A JSON Schema keyword | `jsonschema/schema_test.go`, plus the JSON Schema Test Suite files in `jsonschema/testdata/json-schema-suite/`. |

`TestForeignSuites` in `benchmarks/schema` also runs the JSON Schema tests of other libraries, such as Ajv. `TestSchemaStore` runs the test files of famous SchemaStore schemas. When Velo gives another result on purpose, add the group to `foreignDifferences`, or the file to `schemaStoreDifferences`, with the reason.

Unsupported generation must return an error. Never skip an assertion silently. `IsValid`, `Validate`, and `ValidateAll` must accept the same values and report the same first issue, so test every result mode. `internal/velotest.Modes` checks the three modes of a generated model.

`TestSchemaModels` in `benchmarks/schema` also runs the suite groups that have an exact struct-tag translation through generated models. When a keyword or rule gets an exact translation, add it to `internal/schemamodel`. When a model gives another result on purpose, add the test to `modelDifferences` with the reason.

## Timing

Run timing only after the checks and fuzz runs finish, on a machine with low load. Timing scripts use `GOMAXPROCS=1` and report medians of several samples:

| Script | Measures |
|---|---|
| `scripts/bench-validator.sh` | Requests against go-playground/validator. |
| `scripts/bench-upstream.sh` | Every pinned upstream case. Feeds `scripts/build-upstream-matrix.py`. |
| `scripts/bench-schema-libraries.sh` | JSON Schema validation against two libraries. |
| `scripts/bench-consumer.sh` | Consumer request fixtures. |
| `scripts/bench-approaches.sh` | Generated checks against other approaches. |

Summarize a run with `python3 scripts/bench-summary.py OUTPUT`. Keep raw logs, coverage profiles, and check logs out of Git. Record each kept, removed, or rejected speed change as one row in the [performance log](docs/benchmarks/performance-log.md), and follow its rules for new speed work.

## Pull requests

- Keep one change in each pull request.
- Use a conventional title, such as `feat: add the iban rule` or `fix: reject NaN in min`.
- Describe the before and after behavior and the checks that you ran.
- Pull requests are merged with squash.
