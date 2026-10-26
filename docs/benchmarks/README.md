# Benchmarks

Velo's benchmarks separate validation of decoded values from complete decode-and-validate calls. Each report states its fixtures, machine, Go version, peer versions, and reproduction commands. The results are for synthetic workloads, not a general speed guarantee. Run comparisons on your deployment hardware before you use these numbers for capacity planning.

## Results

The following request cases include strict JSON decoding and collection of all issues. Both validators return the same ordered paths and rules, use warmed validation state, and reuse the output buffer.

| Valid request | Velo ns/op | go-playground ns/op | Speed ratio | Allocations: Velo / go-playground |
|---|---:|---:|---:|---:|
| Text, 12 fields | 976.5 | 2,791.0 | 2.86× | 1 / 13 |
| Bounds, 13 fields | 956.9 | 2,269.0 | 2.37× | 1 / 22 |
| Batch, 3 nested entries | 2,191.0 | 4,160.0 | 1.90× | 4 / 40 |

These are medians of five 200 ms samples on Apple M4, Go 1.27.1, darwin/arm64, with `GOMAXPROCS=1`, measured on 26 September 2026 against go-playground/validator v10.30.5. Across all nine valid, invalid, and mixed cases, Velo was 1.82–2.94× faster. Go-playground supports more features. See the [request comparison](requests.md) and the [fixed contract differences](upstream-matrix.md#fixed-contract-differences).

With generated `DecodeJSON` and all-issue collection, the median peer/Velo time ratio was 4.29× across 15 complete-request cases. The standard decoder path measured 2.37× in the same run. Flat models gained most. Nested models use the standard decoder and showed little change. The generated path uses more memory on flat models. See the [generated JSON decoding report](generated-decode.md).

A separate eight-field integer fixture measured generated `Check` at 2.365 ns/op with zero allocations for valid input. That is validation alone. The measured optimization did not establish a gain for diagnostics or complete JSON requests. See the [performance log](performance-log.md#september-2026).

## Reports

| Report | Coverage |
|---|---|
| [Request comparison](requests.md) | Native and schema request measurements from 26 September 2026. |
| [Generated JSON decoding](generated-decode.md) | Complete native request speed, allocation cost, and strict decode checks. |
| [Upstream rule matrix](upstream-matrix.md) | Pinned go-playground input cases, core checks, support gaps, and per-rule speed and allocations. |
| [JSON Schema compliance](json-schema-compliance.md) | The official JSON Schema Test Suite results of Velo and five other Go libraries. |
| [Consumer and schema comparison](consumer-validation.md) | Request fixtures, go-playground, Tekuri v6.0.3, and GoJSONSchema v1.2.0. |
| [Generation and runtime approaches](validation-approaches.md) | Generated checks and alternative implementations, including preparation costs. |
| [Performance log](performance-log.md) | Kept, removed, and rejected speed changes, with measured gains and costs. |

## Benchmark modules

Each comparison is a separate Go module, so the peers never become dependencies of the runtime module:

| Module | Compares |
|---|---|
| [`benchmarks/validator`](../../benchmarks/validator) | Generated checks with go-playground/validator, including the pinned upstream test cases. |
| [`benchmarks/schema`](../../benchmarks/schema) | Compiled schemas with Tekuri and GoJSONSchema, and the test suite results of six Go libraries. |
| [`benchmarks/approaches`](../../benchmarks/approaches) | Generated checks with other validation approaches. |

Run the checks and fuzz targets before timing. [CONTRIBUTING.md](../../CONTRIBUTING.md#timing) lists the timing scripts.
