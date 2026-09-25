# Faster generated integer checks

Measured on 25 September 2026 with Go 1.27.1 on Apple M4, darwin/arm64.
The baseline is commit `0d6ea13f273b5404972647fef19ece5ca52ad0e7`.

The generator now joins an integer field's `Check` conditions into one
short-circuit expression. For a range, the change is equivalent to:

```go
// Before
if !(v.N >= 1) { return false }
if !(v.N <= 1000) { return false }

// After
if !(v.N >= 1) || !(v.N <= 1000) { return false }
```

Both forms accept the same values. The combined form lets Go fold the bounds
into one range branch. This is ordinary safe Go. It adds no runtime dependency,
reflection, unsafe access, or architecture-specific source.

Only `Check` conditions for `int` and `int64` fields change. This includes
integer pointers and integer slice elements. Conditions retain tag order and
nil guards. Float checks, string checks, and diagnostic methods retain their
previous generation logic. All 42 generated `Validate` and `AppendIssues`
methods in the repository and approaches module remained byte-identical.

## Runtime measurements

The eight-field integer `Check` used **31.0% less time on valid input**,
**29.9% less on mixed input**, and **7.4% less on invalid input**.
All measured allocation counts and allocated bytes stayed unchanged.

Times below are nanoseconds per validation call. Lower is better.

| Input | Before median [range] | After median [range] | Time reduction | Handwritten median after |
|---|---:|---:|---:|---:|
| Valid | 3.430 [3.399–4.855] | 2.365 [2.268–2.474] | 31.0% | 2.346 |
| Invalid | 2.124 [2.033–2.160] | 1.967 [1.897–1.987] | 7.4% | 1.933 |
| Mixed | 3.055 [2.954–3.104] | 2.141 [2.129–2.193] | 29.9% | 2.156 |

The new generated medians are within 1.8% of the handwritten control in
these three cases, with overlapping sample ranges. Each `Check` recorded
**zero allocations**. Before and after generated ranges did not overlap
for any of these three integer cases.

The nested fixture includes string work and two integer fields. Its `Check`
medians fell 2.8–3.1%; valid and invalid ranges overlap. String-only code did
not change, yet its medians moved from -5.0% to +2.3%, with overlapping
ranges. That variation is a useful limit on interpreting small differences.

The 27 generated diagnostic and JSON-decoding cases changed by -3.5% to
+2.7%, with overlapping ranges in every case. This does **not** establish
an improvement for `Validate`, issue collection, or JSON request handling.
Across 36 unchanged handwritten control cases, changes ranged from -2.2%
to +5.0%; 35 had overlapping ranges.

The fixture checks eight integer fields against 1–1000. Invalid samples rotate
among first-field, last-field, middle-field, and multiple failures. Mixed input
is 25% invalid. Each case rotates through 16 inputs. The same function-call
harness and mode switch are included in both builds.

Two prebuilt test binaries were run one at a time. Before/after order alternated
across five rounds. Each case used a 200 ms timing interval and one Go execution
thread. Tests and fuzzing finished before timing. This run includes 72 cases:
three fixtures, three input states, two engines, and four result modes. The
handwritten engine is a control whose source did not change.

These are five-sample medians on one workstation. The raw min–max ranges are
observed sample variation, not confidence intervals. No statistical significance
test was used. The CPU was not pinned. These results do not establish a speed
change for complete HTTP requests or other CPUs.

## Compiler evidence

For the eight-field `Bounds.Check`, ARM64 symbol size fell from **320 to 208
bytes**. Conditional branches fell from **17 to 9**, including the nil-root
check. The compiler now emits one range branch per field, as it does for the
handwritten form. See the [before](integer-check-before.asm.txt) and
[after](integer-check-after.asm.txt) disassembly.

## Correctness and portability

The new executable generator test checks every integer from -1100 through 1100,
plus signed integer extremes. It covers reversed rule order, negative ranges,
full-width int64 bounds, equal bounds, optional and required pointers, nil
siblings, nested values, collections, multiple failures, issue limits, and
preserved destination entries. Existing unsupported-rule checks also pass.

Tests, race checks, vet, and module checks passed in all four modules:
[root](tests-integer-check-root.txt), [validator](tests-integer-check-validator.txt),
[schema](tests-integer-check-schema.txt), and [approaches](tests-integer-check-approaches.txt).
Both relevant [15-second fuzz runs](fuzz-integer-check.txt) passed.
[Linux AMD64 and 386 builds](tests-integer-check-portable.txt) passed; those are
compile checks, not runtime or speed measurements on those architectures.
Generation and stale-output checks also passed.

## Reproduction and saved evidence

Build the baseline and candidate approach test binaries from their respective
source revisions, using the same Go toolchain and build settings:

```sh
# In benchmarks/approaches at the baseline revision:
go test -c -o /tmp/velo-approaches-before.test .

# In benchmarks/approaches with this change:
go test -c -o /tmp/velo-approaches-after.test .

# From the repository root, after correctness checks finish:
python3 scripts/bench-integer-check.py \
  /tmp/velo-approaches-before.test /tmp/velo-approaches-after.test \
  docs/bench-integer-check 0d6ea13f273b5404972647fef19ece5ca52ad0e7
```

The [comparison data](bench-integer-check.json) records every case, sample ranges,
run order, environment, source hashes, and binary hashes. The
[before samples](bench-integer-check-before.txt) and
[after samples](bench-integer-check-after.txt) retain the raw benchmark output.
The [earlier comparison](validation-comparison.html) retains its original
measurements; this follow-up does not replace them.

The user workflow stays the same: `//go:generate`, committed generated files,
and normal `go build` and `go test` commands.
