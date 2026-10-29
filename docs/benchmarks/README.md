# Benchmarks

Velo's benchmarks separate validation of decoded values from complete decode-and-validate calls. Each report states its fixtures, machine, Go version, peer versions, and reproduction commands. The results are for synthetic workloads, not a general speed guarantee. Run comparisons on your deployment hardware before you use these numbers for capacity planning.

## Results

The [speed comparison](speed.md) of 28 and 29 October 2026 measures complete requests: strict JSON decoding and validation. The libraries return the same results for each request.

- **JSON Schema:** to accept or reject a request, the five other libraries took 7.43× to 16.46× the time of Velo, as medians of 18 cases. To collect all issues, three other libraries took 6.19× to 14.40× the time of Velo, as medians of 15 cases.
- **Struct validation:** go-playground/validator v10.30.5 took 1.93× the time of Velo. Both libraries decode with `encoding/json/v2`. The text fields had the smallest difference, 1.25×.
- **Struct rules:** for the median of 171 rules of the [upstream matrix](upstream-matrix.md#rule-matrix), go-playground/validator took 1.88× the time of Velo.
- **Cost of the quality changes:** Velo now uses standard and upstream code in place of its own decoder and rule code. A struct request takes a median of 2.33× the time that it took with the removed decoder. The JSON Schema requests did not change. The second change set of 29 October 2026 did not change the request cases. See the [performance log](performance-log.md#removed-for-quality).

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

A separate eight-field integer fixture measured generated `Check`, now `IsValid`, at 2.365 ns/op with zero allocations for valid input. That is validation alone. The measured optimization did not establish a gain for diagnostics or complete JSON requests. See the [performance log](performance-log.md#september-2026).

## Reports

The reports keep the method names of their run. Before 27 October 2026, `Check` and `CheckJSON` were the names of `IsValid`, and `ValidateJSON` and `ValidateAllJSON` were the names of the schema `Validate` and `ValidateAll`. `AppendIssues` filled a caller-owned slice up to a limit. It no longer exists.

| Report | Coverage |
|---|---|
| [Speed comparison](speed.md) | Velo, five other JSON Schema libraries, and go-playground/validator on 28 and 29 October 2026, with charts. |
| [Upstream rule matrix](upstream-matrix.md) | Pinned go-playground input cases, core checks, support gaps, and per-rule speed and allocations. |
| [JSON Schema compliance](json-schema-compliance.md) | The official JSON Schema Test Suite results of Velo and five other Go libraries. |
| [Consumer fixtures](consumer-validation.md) | The checkout and partial-update fixtures, their checked behavior, and format assertion results. |
| [Generation and runtime approaches](validation-approaches.md) | Generated checks and alternative implementations, including preparation costs. |
| [Performance log](performance-log.md) | Kept, removed, and rejected speed changes, with measured gains and costs. |

## Benchmark modules

Each comparison is a separate Go module, so the peers never become dependencies of the runtime module:

| Module | Compares |
|---|---|
| [`benchmarks/validator`](../../benchmarks/validator) | Generated checks with go-playground/validator, including the pinned upstream test cases. |
| [`benchmarks/schema`](../../benchmarks/schema) | Compiled schemas with five other Go JSON Schema libraries: speed and test suite results. |
| [`benchmarks/approaches`](../../benchmarks/approaches) | Generated checks with other validation approaches. |

Run the checks and fuzz targets before timing. [CONTRIBUTING.md](../../CONTRIBUTING.md#timing) lists the timing scripts.
