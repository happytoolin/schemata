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

## Speed

The [speed comparison](speed.md) times these fixtures with go-playground/validator and five JSON Schema libraries.
