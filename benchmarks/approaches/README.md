# Validation approach comparison

This separate module compares Velo's generated methods with explicit direct
checks, typed field getter plans, cached reflection plans, and Velo JSON Schema.
It adds no dependency to the runtime module. The alternative implementations
are test-only prototypes, not public APIs.

The fixtures cover eight integer fields, four string fields, and two nested
value structs. All use `min` and `max`. The numeric bounds are 1–1000. String
bounds are 3–32 Unicode code points. Native string rules reject invalid UTF-8.
The reflection compiler rejects unsupported fields and assertions.

Native comparisons require the same acceptance, issue order, issue limits, and
destination preservation. Tests include nil roots, lower and upper boundaries,
invalid UTF-8, early and late failures, and multiple failures.

JSON comparisons use complete objects in field declaration order, integer
number spellings, and valid Unicode. Schema rule names are normalized to native
`min` and `max`, including the normalization cost in timing. This restricted
input domain gives equivalent complete diagnostics. It does not make the APIs
interchangeable for arbitrary JSON. For example, missing and null fields,
different member order, or alternate number spellings can differ. Schema
validation also does not return a decoded Go struct.

Run correctness checks from this directory:

```sh
go generate ./...
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzEquivalence$' -fuzztime=15s -parallel=4 .
```

After correctness checks finish, run each timing command separately from the
repository root:

```sh
sh scripts/bench-approaches.sh /tmp/bench-approaches.txt
python3 scripts/bench-summary.py /tmp/bench-approaches.txt
```

The runtime script uses five 200 ms samples per case, one Go execution thread,
`testing.B.Loop`, and reused issue buffers. Each case rotates through 16 inputs.
Mixed cases have 25% invalid input. Invalid cases rotate between first-field,
last-field, middle-field, and multiple-field failures. The common harness uses
function calls and a mode switch for all native engines. Its overhead is
included. `FirstIssue` means `AppendIssues` with limit 1 and a reused buffer;
it does not measure the `Validate() error` API.

Setup benchmarks measure materialization of typed plans, reflection tag
compilation, and JSON Schema compilation. Typed plans can instead be declared
as static package data. No runtime plan is needed for either direct approach.

See [the results and limits](../../docs/validation-approaches.md).