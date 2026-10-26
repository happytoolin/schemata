# Consumer validation and external schema comparison

This change adds scalar pointers, imported nested structs, local schema references, and CI. It tests both validation APIs with checkout and partial-update models. These are self-contained application fixtures made for this repository. They are not production traffic from a deployed consumer.

## Checked behavior

The [consumer models](../../examples/consumer/models.go) use an imported [address model](../../examples/consumer/shared/address.go), nested line items, prices in integer minor units, a discount pointer, and a required confirmation pointer. The patch model covers pointers to string, int, int64, float64, and bool. The [shared corpus](../../testdata/consumer-requests.json) contains valid, invalid, omitted, null, zero, false, and multiple-failure cases.

- Both APIs agree on acceptance for the shared request corpus. Each API preserves its own issue names and order.
- Native tests cover nil roots, required pointers, optional pointers, sibling comparisons, pointer slice elements, NaN, issue limits, prefixes, and concurrent reads.
- Generator tests compile the generated code in a separate module. They check aliases for imports, package names that differ from directory names, transitive imported structs, changed imported tags, active build tags, and errors before output writes.
- Schema tests cover forward and recursive references, boolean targets, escaped pointers, sibling assertions, separate object closure, missing targets, unsupported definitions, reference cycles, stable issue paths, and concurrent reads.
- Tekuri checks reference siblings and recursive data independently. GoJSONSchema is used only for the common draft-7 assertions in the shared corpus.

Scalar-pointer `required` means non-nil. Other rules apply only when the pointer is non-nil. A supplied zero or false is retained. Missing and null still both become nil after typed decoding. Imported model rules are expanded during generation, so importing a model does not require its package to have generated methods.

Local `$ref` and `$dynamicRef` support JSON Pointer fragments, `$anchor` and `$dynamicAnchor` names, and embedded `$id` resources at supported schema locations. `$defs` entries are checked even when unused. References run before sibling rules. Cycles through `properties` or `items` work; cycles through only `$ref` are rejected. A remote reference needs a `CompileOptions.Loader`, and a reference to a location that is not a schema is rejected. See [References](../json-schema.md#references). These choices follow the [2020-12 reference and sibling rules](https://json-schema.org/draft/2020-12/json-schema-core#section-8.2.3.1).

Fuzzing found that token reads and bulk value reads could report different pointers for the malformed input `[,`. Syntax failures now use a token scan for their path. This keeps paths stable across schemas and result modes. The [failing input](../../jsonschema/testdata/fuzz/FuzzReferences/728700bd4873c2f7) and the initial failure log are retained. Only malformed JSON pays for the extra token scan.

## Format assertion

The 21 `optional/format` files of the [official test suite](../json-schema.md#official-test-suite) have 896 tests. Each library ran them with format assertion on. Velo used `AssertFormat` and `IgnoreUnknown`, because `unknown.json` tests unknown format names. Tekuri used `AssertFormat` and draft 2020-12. GoJSONSchema used draft 7, which ignores the newer formats, such as `duration`.

| Library | Correct | Wrong | Rejected schema |
|---|---:|---:|---:|
| Velo with `AssertFormat` and `IgnoreUnknown` | 896 | 0 | 0 |
| Tekuri | 762 | 134 | 0 |
| GoJSONSchema | 687 | 209 | 0 |

Tekuri gives 134 wrong results. For example, it accepts `P1Y2D` as a `duration`, a space in a `uri`, `{}` as a `uri-template`, and `(?i)abc` as a `regex`. Thus Tekuri is not a test oracle for formats. The format checks are fuzzed against each other, `net/netip`, and `jsontext.Pointer` instead. The `hostname` and `idn-hostname` checks are compared with Python idna and `golang.org/x/net/idna`, and the `regex` check with Node.

## CI and correctness

The [workflow](../../.github/workflows/ci.yml) runs `scripts/check.sh` and `scripts/fuzz.sh` in the root module and each benchmark module. The checks include generated output, module files, staticcheck, tests, race tests, and vet. They also check that the runtime module has no external modules. The fuzz job runs every fuzz target for 10 seconds. No timing results are used as CI pass thresholds.

Local checks use Go 1.27.1. They ran separately from timing:

- Root tests, race tests, and vet.
- Native comparison checks.
- Schema comparison checks.
- Pointer, reference, and compiler fuzz checks: 1,072,849, 394,637, and 892,954 executions.
- External schema acceptance fuzz checks: 213,752 executions.

Hosted GitHub Actions execution is separate from these local checks.

## Benchmark method

The native comparison uses [go-playground/validator v10.30.5](https://github.com/go-playground/validator/tree/v10.30.5). The schema comparison uses [Tekuri v6.0.3](https://github.com/santhosh-tekuri/jsonschema/tree/v6.0.3) and [GoJSONSchema v1.2.0](https://github.com/xeipuuv/gojsonschema/tree/v1.2.0). All external dependencies remain in separate benchmark modules.

Every reported request includes strict parsing and complete issue collection. Setup and schema compilation are outside the timed loop. Results reuse a destination slice with capacity 32 and have no issue limit. There is no network or disk I/O in the measured request. The byte inputs retain their checked-in whitespace.

The native path decodes a fresh typed value, rejects unknown members, and returns the same ordered `Path`/`Rule` list in both libraries. The fixture rules have no overlapping failures on a field, so go-playground's first-failed-tag behavior produces the same diagnostics as Velo. Optional pointers use go-playground's `omitnil` rule. The benchmark also records already-decoded checks and go-playground's raw error cost.

The schema comparison uses the three existing schema workloads plus Checkout and Patch. Both external libraries receive a strict decoded tree with exact `json.Number` values. GoJSONSchema receives that tree through `NewRawLoader`; it does not serialize it again. Velo validates during parsing. Conversion of errors and sorting by path and rule are timed for all engines. Required and additional-property errors become one issue per property. Sorting permits comparison of complete issue lists across libraries with different traversal order. This benchmark does not claim equivalent first-error order.

All timed schemas use assertions shared by draft 7 and 2020-12. Checkout uses local references without assertion siblings. The separate Tekuri tests cover 2020-12 reference siblings. The corpus has no object or array enum values and no formats. The diagnostic adapter for GoJSONSchema is limited to the plain field names in these fixtures. Differential fuzzing checks acceptance on arbitrary strict JSON with numeric strings of at most 128 characters and exponents between -100 and 100. This bound protects the external libraries' numeric materialization; it does not change Velo's exact-number contract.

The benchmark cycles through 16 prepared requests. Mixed input is 25% invalid. Native valid requests use the first valid template; schema valid requests rotate through each workload's valid templates. The two paths therefore must not be compared directly with each other. They use different input types and validation contracts.

## Measured native results

Measured on 25 September 2026 (India time), with Go 1.27.1 on Apple M4, darwin/arm64. Values are medians of five 200 ms samples, with `GOMAXPROCS=1` and `-cpu=1`. The workstation was not CPU-pinned. Correctness and fuzz checks finished before timing.

Strict decoding plus all issues was **2.00–2.97× faster** for Velo across these six consumer cases. This is a result for these fixtures, not a general speed claim.

| Workload / input | Velo ns/op | go-playground ns/op | Ratio | Allocations: Velo / go-playground |
|---|---:|---:|---:|---:|
| Checkout / valid | 1,253.0 | 2,737.0 | 2.18× | 6 / 34 |
| Checkout / invalid | 1,261.0 | 2,962.0 | 2.35× | 6 / 43 |
| Checkout / mixed | 1,273.0 | 2,828.0 | 2.22× | 6 / 36 |
| Patch / valid | 466.1 | 933.6 | 2.00× | 6 / 15 |
| Patch / invalid | 217.2 | 644.8 | 2.97× | 2 / 15 |
| Patch / mixed | 402.2 | 829.3 | 2.06× | 5 / 14 |

Native invalid Patch bodies contain fewer supplied fields than the full valid body. Their lower time includes less decoding work. Mixed allocation counts are rounded by Go.

## Measured schema results

The schema batch used the same machine and sampling settings as the native batch. Strict parsing plus equivalent complete diagnostics was **2.88–3.72× faster than Tekuri** and **2.35–6.10× faster than GoJSONSchema** in these 15 cases.

| Workload / input | Velo ns/op | Tekuri ns/op | GoJSONSchema ns/op | Allocations: Velo / Tekuri / GoJSONSchema |
|---|---:|---:|---:|---:|
| SignupSubset / valid | 884.2 | 2,714.0 | 3,551.0 | 19 / 66 / 107 |
| SignupSubset / invalid | 962.1 | 2,901.0 | 5,099.0 | 21 / 75 / 142 |
| SignupSubset / mixed | 876.9 | 2,737.0 | 3,899.0 | 19 / 68 / 115 |
| NestedPayloadSubset / valid | 3,006.0 | 9,258.0 | 9,053.0 | 46 / 172 / 218 |
| NestedPayloadSubset / invalid | 3,202.0 | 9,511.0 | 10,458.0 | 50 / 189 / 245 |
| NestedPayloadSubset / mixed | 3,085.0 | 9,005.0 | 9,716.0 | 47 / 176 / 224 |
| ConfigSubset / valid | 1,899.0 | 7,061.0 | 5,698.0 | 35 / 198 / 208 |
| ConfigSubset / invalid | 2,002.0 | 7,124.0 | 8,956.0 | 37 / 202 / 250 |
| ConfigSubset / mixed | 1,934.0 | 7,026.0 | 6,652.0 | 35 / 199 / 218 |
| Checkout / valid | 2,730.0 | 10,066.0 | 7,722.0 | 40 / 223 / 217 |
| Checkout / invalid | 2,896.0 | 10,428.0 | 9,199.0 | 44 / 241 / 246 |
| Checkout / mixed | 2,785.0 | 10,146.0 | 7,983.0 | 40 / 227 / 224 |
| Patch / valid | 575.3 | 1,673.0 | 1,350.0 | 12 / 37 / 36 |
| Patch / invalid | 533.3 | 1,612.0 | 3,252.0 | 14 / 50 / 73 |
| Patch / mixed | 546.8 | 1,573.0 | 1,600.0 | 12 / 35 / 38 |

These are complete implementation comparisons. Velo streams validation; the external libraries validate a decoded tree. The ratios include parser, allocation, numeric, rule, and error representation costs. They do not isolate one algorithm. The libraries have different features. For example, both external libraries accept custom format checks, and Velo does not.

## Reproduce

Finish all correctness and fuzz runs first. From the root:

```sh
sh scripts/check.sh
sh scripts/fuzz.sh . benchmarks/schema
```

Then run the timing scripts one at a time:

```sh
sh scripts/bench-consumer.sh /tmp/velo-consumer.txt
python3 scripts/bench-summary.py /tmp/velo-consumer.txt
sh scripts/bench-schema-libraries.sh /tmp/velo-schema-libraries.txt
python3 scripts/bench-summary.py /tmp/velo-schema-libraries.txt
```

Each script runs five rounds at 200 ms per case with one Go execution thread. Shared-workstation timing can vary. These measurements do not establish production readiness, HTTP latency, parallel throughput, or results on another CPU. References with assertion siblings replay the value, so large recursive values can cost more than the reference-only Checkout fixture measures.

The raw logs and median files for this report were removed from `docs/` on 21 October 2026. They remain in commit `3c651bc` of PR #23.
