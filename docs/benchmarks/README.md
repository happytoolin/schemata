# Benchmarks

Velo's benchmarks separate validation of decoded values from complete decode-and-validate calls. Each report states its fixtures, machine, Go version, peer versions, and reproduction commands. The results are for synthetic workloads, not a general speed guarantee. Run comparisons on your deployment hardware before you use these numbers for capacity planning.

## Results

The [speed comparison](speed.md) measures complete requests: strict JSON decoding and validation. The libraries return the same results for each request.

- **JSON Schema:** to accept or reject a request, the five other libraries took 7.43× to 16.46× the time of Velo, as medians of 18 cases. To collect all issues, three other libraries took 6.19× to 14.40× the time of Velo, as medians of 15 cases.
- **Struct validation:** go-playground/validator v10.30.5 took 1.93× the time of Velo. Both libraries decode with `encoding/json/v2`. The text fields had the smallest difference, 1.25×.
- **Struct rules:** for the median of 171 rules of the [upstream matrix](upstream-matrix.md#rule-matrix), go-playground/validator took 1.88× the time of Velo.

![JSON Schema: time per request compared with Velo](../images/json-schema-speed.svg)

![Struct validation: time per valid JSON request by fixture](../images/validator-speed.svg)

## Reports

| Report | Coverage |
|---|---|
| [Speed comparison](speed.md) | Velo, five other JSON Schema libraries, and go-playground/validator, with charts. |
| [Upstream rule matrix](upstream-matrix.md) | Pinned go-playground input cases, core checks, support gaps, and per-rule speed and allocations. |
| [JSON Schema compliance](json-schema-compliance.md) | The official JSON Schema Test Suite results of Velo and five other Go libraries. |
| [Consumer fixtures](consumer-validation.md) | The checkout and partial-update fixtures, their checked behavior, and format assertion results. |

## Benchmark modules

Each comparison is a separate Go module, so the peers never become dependencies of the runtime module:

| Module | Compares |
|---|---|
| [`benchmarks/validator`](../../benchmarks/validator) | Generated checks with go-playground/validator, including the pinned upstream test cases. |
| [`benchmarks/schema`](../../benchmarks/schema) | Compiled schemas with five other Go JSON Schema libraries: speed and test suite results. |

Run the checks and fuzz targets before timing. [CONTRIBUTING.md](../../CONTRIBUTING.md#timing) lists the timing scripts.
