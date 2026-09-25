# Review of the consumer and comparison changes

Reviewed on 25 September 2026, before the integer `Check` optimization.

The review covered scalar-pointer rules, imported model discovery, local schema
references, the consumer corpus, external-library comparisons, the approach
benchmarks, and the offline HTML report.

- Pointer rules preserve nil handling, tag order, sibling comparisons, issue
  limits, and existing destination entries. Unknown rules still fail generation.
- Imported models use the active Go build configuration. Their rules are
  expanded into the caller. Generation does not write into dependency modules.
- Schema references retain independent sibling assertions and object closure.
  Reference-only cycles and unsupported keywords are rejected. Malformed JSON
  reports a stable syntax path across result modes.
- Benchmarks keep their distinct input and diagnostic contracts. The archived
  Google study is separate from current Velo measurements.
- Every source hash in `bench-approaches-environment.json` matched the reviewed
  implementation. Rebuilding the HTML report produced an identical file and
  retained all 318 recorded rows.

CI now covers the root and all three benchmark modules. It verifies generated
files in the root and approaches module, and fuzzes approach equivalence.
The Go version is read from each matrix module's `go.mod`. Cache inputs include
all module files, including the approaches module, which has no `go.sum`.
`actionlint` v1.7.12 accepted the workflow. The referenced checkout and setup-go
v7 tags exist.

Local validation passed:

| Module | Checks | Log |
|---|---|---|
| Runtime and examples | Tests, race tests, vet, module diff, no runtime dependencies | [Root](tests-release-root.txt) |
| Native library comparison | Tests, race tests, vet, module diff | [Validator](tests-release-validator.txt) |
| Schema library comparison | Tests, race tests, vet, module diff | [Schema](tests-release-schema.txt) |
| Validation approaches | Tests, race tests, vet, module diff | [Approaches](tests-release-approaches.txt) |

Generation and stale-output checks passed in the root and approaches module.
The five bounded fuzz runs are recorded in [the fuzz log](fuzz-release.txt).
No timing ran during correctness or fuzz checks. GitHub-hosted CI has not run
for these local commits.

The existing limits remain explicit in the public docs: this is a limited rule
and schema subset, and the speed measurements cover one Apple M4 workstation.
Users keep `//go:generate`, committed generated files, and normal Go build and
test commands. No build wrapper was added.
