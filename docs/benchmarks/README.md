# Benchmarks

Velo's benchmarks separate validation of decoded values from complete decode-and-validate calls. Each report states its fixtures, machine, Go version, peer versions, and reproduction commands. The results are for synthetic workloads, not a general speed guarantee. Run comparisons on your deployment hardware before you use these numbers for capacity planning.

## Results

The [speed comparison](speed.md) of 27 October 2026 measures complete requests: strict JSON decoding and validation. The libraries return the same results for each request.

- **JSON Schema:** to accept or reject a request, the five other libraries took 7.7× to 16.3× the time of Velo, as medians of 15 cases. To collect all issues, three other libraries took 6.0× to 14.1× the time of Velo.
- **Struct validation:** go-playground/validator v10.30.5 took 4.1× the time of Velo with generated `DecodeJSON`, and 2.4× the time of Velo with `encoding/json/v2`. `Batch`, with a body over 1 KiB, had the smallest difference, 1.8×.
- **Struct rules:** for the median of 176 rules of the [upstream matrix](upstream-matrix.md#rule-matrix), go-playground/validator took 7.6× the time of Velo.

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

A separate eight-field integer fixture measured generated `Check`, now `IsValid`, at 2.365 ns/op with zero allocations for valid input. That is validation alone. The measured optimization did not establish a gain for diagnostics or complete JSON requests. See the [performance log](performance-log.md#september-2026).

## Reports

The reports keep the method names of their run. Before 27 October 2026, `Check` and `CheckJSON` were the names of `IsValid`, and `ValidateJSON` and `ValidateAllJSON` were the names of the schema `Validate` and `ValidateAll`. `AppendIssues` filled a caller-owned slice up to a limit. It no longer exists.

| Report | Coverage |
|---|---|
| [Speed comparison](speed.md) | Velo, five other JSON Schema libraries, and go-playground/validator on 27 October 2026, with charts. |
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
| [`benchmarks/schema`](../../benchmarks/schema) | Compiled schemas with five other Go JSON Schema libraries: speed and test suite results. |
| [`benchmarks/approaches`](../../benchmarks/approaches) | Generated checks with other validation approaches. |

Run the checks and fuzz targets before timing. [CONTRIBUTING.md](../../CONTRIBUTING.md#timing) lists the timing scripts.
