# Native check scan follow-up

Measured on 26 September 2026 with Go 1.27.1 on Apple M4, darwin/arm64. These measurements validate already-decoded structs or individual check helpers. They exclude JSON decoding, generation, network, and disk work. All timing runs used `GOMAXPROCS=1`. The workstation was not CPU pinned. Raw samples include repeated runs and rejected experiments.

## Runtime scan audit

- `Unique` compares pairs for at most 32 elements. Larger slices use a map. The pairwise work has a fixed upper bound; work for growing slices is expected linear in slice length. A cutoff probe showed that maps can help 32-element string slices, while pairwise checks were faster for 32-element integer slices. The probe varied too much to justify changing the shared cutoff.
- `RuneLength` validates and counts in one pass for strings of at most 64 bytes. Longer strings use two scans, which is still linear. A prior long ASCII probe found that two scans were faster than the one-pass loop.
- Other character and format helpers scan input once or a fixed number of times. `Numeric` previously searched for a dot and then scanned digits. It now checks the syntax in one pass.
- `Lowercase` and `Uppercase` previously converted the full string before comparing it. They now scan ASCII input directly and use the original conversion for non-ASCII input. Invalid ASCII input no longer allocates.

## Generated `Check` length

When a string has both a length rule and a rule that accepts only ASCII, generated `Check()` uses `len(s)`. Every value that can pass that ASCII rule has equal byte and rune lengths. A non-ASCII value fails the ASCII rule, so the boolean result stays the same. `Validate()` and `AppendIssues()` still use `RuneLength` to preserve issue order and the issue list. The generated `ValidateAll()` method uses `AppendIssues()`.

This applies to rules such as `ascii_alnum`, `slug`, `hex`, `numeric`, and `ipv4`. It removes one scan in common `Check()` paths. A test covers a string with 20 Unicode code points and 40 bytes: its rune length passes `max=32`, but its ASCII rule fails. All result modes agree on acceptance, and diagnostics report only the ASCII failure.

## Results

The table uses medians from the second serial before/after run. The first run had large timing outliers. Values are ns/op.

| Workload | Before | After | Ratio | Allocations before → after |
|---|---:|---:|---:|---:|
| Signup valid `Check` | 43.3 | 31.9 | 1.36× | 0 → 0 |
| Config valid `Check` | 53.8 | 37.2 | 1.45× | 0 → 0 |
| NestedPayload valid `Check` control | 58.3 | 52.0 | 1.12× | 0 → 0 |
| Text valid `Check` | 118.9 | 96.0 | 1.24× | 0 → 0 |
| Text invalid lowercase `Check` | 122.0 | 80.2 | 1.52× | 1 → 0 |
| Text invalid uppercase `Check` | 144.4 | 96.3 | 1.50× | 1 → 0 |

The nested control has no ASCII length change. Its movement shows that machine load affected the request timing. Treat the Signup and Config ratios as tentative. The first Text valid run also had a large after outlier. The allocation change for invalid ASCII case checks was consistent.

Individual helper medians were clearer: valid ASCII `Lowercase` changed from 18.8 to 10.4 ns, and valid ASCII `Uppercase` from 17.3 to 7.5 ns. An early invalid ASCII letter changed from 36.4 to 2.2 ns for `Lowercase`, and from 38.1 to 1.9 ns for `Uppercase`, with one allocation removed in each case. A 16-digit `Numeric` value changed from 12.0 to 7.6 ns; a 64-digit probe changed from 31.7 to 33.9 ns. The complete Text invalid numeric case did not show a clear change.

A direct UUIDv4 syntax check passed differential tests but took about 32 ns per valid value versus about 24 ns for the existing standard-library parser. That experiment was removed.

## Verification

The root module passed `go test ./...`, `go test -race ./...`, `go vet ./...`, and the generator's `-check` command. Bounded fuzz runs checked the text predicates against their old semantics and checked generated `Check` acceptance against diagnostic modes. Timing and correctness runs were separate. Results on other models, inputs, and CPUs can differ.

The raw logs and median files for this report were removed from `docs/` on 21 October 2026. They remain on the `feat/upstream-validation-coverage` branch.
