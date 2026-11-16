# Benchmarks

Each report states its fixtures, machine, Go version, peer versions, and reproduction commands. The results are for synthetic workloads, not a general speed guarantee. Run comparisons on your deployment hardware before you use these numbers for capacity planning.

## Results

The [speed comparison](speed.md) measures complete requests: strict JSON decoding and validation. The libraries return the same results for each request. To accept or reject a request, the five other libraries took 7.43× to 16.46× the time of Schemata, as medians of 18 cases. To collect all issues, three other libraries took 6.19× to 14.40× the time of Schemata, as medians of 15 cases.

![JSON Schema: time per request compared with Schemata](../images/json-schema-speed.svg)

## Reports

| Report | Coverage |
|---|---|
| [Speed comparison](speed.md) | Schemata and five other JSON Schema libraries, with charts. |
| [JSON Schema compliance](json-schema-compliance.md) | The official JSON Schema Test Suite results of Schemata and five other Go libraries. |

## Benchmark module

The comparison is the separate Go module [`benchmarks/schema`](../../benchmarks/schema), so the other libraries never become dependencies of the runtime module. It compares compiled schemas with five other Go JSON Schema libraries: speed and test suite results.

Run the checks and fuzz targets before timing. [CONTRIBUTING.md](../../CONTRIBUTING.md#timing) lists the timing scripts.
