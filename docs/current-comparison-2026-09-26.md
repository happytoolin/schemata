# Current Velo comparison — 26 September 2026

This report records the standard native JSON decoder path from the earlier run. The later [generated native JSON decoder report](native-generated-json-decode-2026-09-26.md) measures an explicit `DecodeJSON` API and reaches a 4.29× median peer/Velo time ratio across the 15 native cases. The JSON Schema results below are separate.

## Summary

Velo is fast on the shared request rules measured here. For complete native requests, which include strict JSON decode and all validation issues, go-playground/validator took **1.82–3.28× Velo's time** across 15 cases. The median case ratio was **2.40×**. Velo used **1–6 allocations per request**, while the go-playground path used **13–51**.

For the shared JSON Schema rules, Tekuri took **2.81–4.24× Velo's time** and GoJSONSchema took **2.34–6.44× Velo's time** across 15 cases. The median case ratios were **3.41×** and **3.59×**. These schema figures measure a different API and must not be combined with the native figures.

These are results for the fixtures in this repository. They do not establish speed for every model, schema, CPU, or service. The broader libraries accept features that Velo does not. Select a library by the rules and error detail the application needs, then measure its real requests.

## Scope and method

- Source: the working tree at `86e5307` plus uncommitted changes. The tracked Go-file diff has SHA-256 `77cb567552b463fc247a40d88ca893512bb4151c4bec5d073f3311c8c982ea4a`. The measurements include the current `ValidateAll` and native scan changes.
- Machine: Apple M4, darwin/arm64, Go 1.27.1. Runs began at 12:36–12:38 UTC on 26 September 2026. Each case has five serial 200 ms samples, with `GOMAXPROCS=1` and `-cpu=1`. Tables use the median of those five samples. The workstation was not CPU pinned.
- Native peer: go-playground/validator/v10 **v10.30.5**. Schema peers: santhosh-tekuri/jsonschema/v6 **v6.0.3** and xeipuuv/gojsonschema **v1.2.0**. The benchmark modules replace the Velo import with this local checkout.
- Native cases use strict `encoding/json/v2` decoding with unknown members rejected. Both validators see the same decoded Go model and produce the same ordered `Path`/`Rule` issues on the fixture corpus. The go-playground result includes an adapter from its field errors to Velo issues. The benchmark checks full issue parity for every fixture, since the two libraries can report different issue counts for a field with several failed rules.
- Schema cases include strict JSON decoding and complete issue collection. Velo validates bytes while streaming. The other libraries receive a decoded tree with `json.Number` values; GoJSONSchema uses a raw loader. All three results are converted to Velo issues and sorted by path and rule. The fixture corpus checks complete issue equality. These schemas use only shared assertions. Tekuri uses draft 2020-12; GoJSONSchema uses draft 7.
- Validators and schemas are prepared before timing. The destination issue slice is reused. Generation, schema compilation, HTTP work, and network I/O are outside each timed request.

The primary tables use `DecodeAllIssues`, the complete request mode. This calls `AppendIssues` with an unlimited issue count and a reused destination. `ValidateAll` returns the same issues through the public convenience API, but it is not the function called in these timed loops. The raw samples also include already-decoded native validation and go-playground's unadapted `Struct` call.

## Native struct validation

Each cell with a slash shows **ns/op / allocations per operation**. The ratio is peer time divided by Velo time. `mixed` uses three valid requests for each invalid request.

| Case | State | Velo ns / alloc | go-playground ns / alloc | Ratio |
|---|---|---:|---:|---:|
| Text | valid | 976.5 / 1 | 2,791.0 / 13 | 2.86× |
| Text | invalid | 1,055.0 / 2 | 3,100.0 / 24 | 2.94× |
| Text | mixed | 1,017.0 / 1 | 2,853.0 / 15 | 2.81× |
| Bounds | valid | 956.9 / 1 | 2,269.0 / 22 | 2.37× |
| Bounds | invalid | 956.0 / 1 | 2,648.0 / 32 | 2.77× |
| Bounds | mixed | 953.9 / 1 | 2,427.0 / 24 | 2.54× |
| Batch | valid | 2,191.0 / 4 | 4,160.0 / 40 | 1.90× |
| Batch | invalid | 2,467.0 / 5 | 4,669.0 / 51 | 1.89× |
| Batch | mixed | 2,464.0 / 4 | 4,480.0 / 42 | 1.82× |
| Checkout | valid | 1,553.0 / 6 | 3,638.0 / 34 | 2.34× |
| Checkout | invalid | 1,576.0 / 6 | 4,039.0 / 43 | 2.56× |
| Checkout | mixed | 1,506.0 / 6 | 3,615.0 / 36 | 2.40× |
| Patch | valid | 555.0 / 6 | 1,116.0 / 15 | 2.01× |
| Patch | invalid | 272.4 / 2 | 892.5 / 15 | 3.28× |
| Patch | mixed | 490.5 / 5 | 1,029.0 / 14 | 2.10× |

The smallest lead is the nested Batch mixed case at **1.82×**. The largest is the invalid Patch case at **3.28×**. Velo's already-decoded validation is much smaller than its complete request time on several fixtures. For example, valid Text is **117.7 ns** after decode and **976.5 ns** with decode. Valid Checkout is **41.91 ns** after decode and **1,553 ns** with decode. These are separate benchmark modes, so their difference is an estimate of remaining request work, not a measured parser profile.

## JSON Schema validation

Each cell with a slash shows **ns/op / allocations per operation**. Ratios are peer time divided by Velo time. All five fixtures use rules shared by the three engines.

| Case | State | Velo ns / alloc | Tekuri ns / alloc | GoJSONSchema ns / alloc | Ratios: Tekuri / GoJSONSchema |
|---|---|---:|---:|---:|---:|
| SignupSubset | valid | 1,223.0 / 19 | 4,166.0 / 66 | 4,841.0 / 107 | 3.41× / 3.96× |
| SignupSubset | invalid | 1,458.0 / 21 | 4,610.0 / 75 | 7,340.0 / 142 | 3.16× / 5.03× |
| SignupSubset | mixed | 1,204.0 / 19 | 4,143.0 / 68 | 5,835.0 / 115 | 3.44× / 4.85× |
| NestedPayloadSubset | valid | 4,422.0 / 46 | 13,426.0 / 172 | 12,329.0 / 218 | 3.04× / 2.79× |
| NestedPayloadSubset | invalid | 4,078.0 / 50 | 13,446.0 / 189 | 14,625.0 / 245 | 3.30× / 3.59× |
| NestedPayloadSubset | mixed | 3,875.0 / 47 | 12,041.0 / 176 | 12,847.0 / 224 | 3.11× / 3.32× |
| ConfigSubset | valid | 2,346.0 / 35 | 9,792.0 / 198 | 7,848.0 / 208 | 4.17× / 3.35× |
| ConfigSubset | invalid | 2,570.0 / 37 | 9,765.0 / 202 | 12,088.0 / 250 | 3.80× / 4.70× |
| ConfigSubset | mixed | 2,347.0 / 36 | 9,961.0 / 199 | 9,500.0 / 218 | 4.24× / 4.05× |
| Checkout | valid | 3,661.0 / 40 | 13,386.0 / 223 | 11,081.0 / 217 | 3.66× / 3.03× |
| Checkout | invalid | 4,063.0 / 44 | 15,983.0 / 241 | 14,145.0 / 246 | 3.93× / 3.48× |
| Checkout | mixed | 3,776.0 / 40 | 14,021.0 / 227 | 11,697.0 / 224 | 3.71× / 3.10× |
| Patch | valid | 816.4 / 12 | 2,542.0 / 37 | 1,914.0 / 36 | 3.11× / 2.34× |
| Patch | invalid | 728.9 / 14 | 2,458.0 / 50 | 4,693.0 / 73 | 3.37× / 6.44× |
| Patch | mixed | 748.9 / 12 | 2,104.0 / 35 | 2,859.0 / 38 | 2.81× / 3.82× |

Velo's schema path has lower request time and fewer allocations on every measured case. This does not make the libraries interchangeable: the measured schemas omit the features that separate their supported drafts and rule sets.

## Capability and API comparison

| Need | Velo | Measured alternative |
|---|---|---|
| Typed Go request models | Generates direct `Check`, first-error `Validate`, all-error `ValidateAll`, and buffer-reusing `AppendIssues` methods. The runtime has no external dependencies. | go-playground checks structs from tags at runtime. It supports maps, arrays, map keys, custom validators, aliases, and translated errors. See its [feature list](https://github.com/go-playground/validator). |
| Native rule coverage | Supports the documented scalar, pointer, slice, nested-struct, and string rules. Generation rejects unsupported rules and model types. It has no custom callbacks, regex tags, maps, fixed arrays, embedded fields, or generics. | go-playground has a much larger built-in rule set and supports runtime extension. Similar rule names can have different acceptance rules. See the [native contract](../README.md#rules-in-this-version) and [contract comparison](validator-comparison.md). |
| Diagnostic detail | `Issue` has a JSON Pointer `Path` and a `Rule`. Velo reports every applicable failed rule per field in `ValidateAll` and `AppendIssues`. | go-playground returns field error metadata and supports translations. Its struct validator stops at the first failed tag on a field. See its [error API and feature list](https://github.com/go-playground/validator). |
| JSON Schema | Streams strict JSON and compares exact decimal numbers. Implements a defined subset of draft 2020-12. Unsupported keywords cause compile errors. Only local JSON Pointer references are supported. See the [exact supported subset](../README.md#supported-subset). | [Tekuri v6](https://github.com/santhosh-tekuri/jsonschema) supports drafts 4, 6, 7, 2019-09, and 2020-12, with custom vocabularies, formats, and structured errors. [GoJSONSchema](https://github.com/xeipuuv/gojsonschema) supports drafts 4, 6, and 7, plus formats and configurable errors. |
| Setup | Native models need a generation step and committed generated code. Schemas compile at runtime. Requires Go 1.27.1 or later. | The peers do not need Velo's model generation step. They bring their own APIs and dependency sets. |

This is a comparison of **three measured peers**, not a survey of every Go validator. The native and schema benchmarks answer different questions. Velo's feature limits can be decisive even when the shared subset is faster.

## What to do next

1. **Measure a real request mix.** Use representative request bodies and models from the target service. Keep the current equality tests. Measure complete request time, allocations, and parallel throughput on the deployment CPU. This is the main missing evidence before making a broad speed claim.
2. **Profile that request mix before more check tuning.** Native checks are already a small part of many complete request timings. The Text and Checkout examples above suggest that decode, allocation, and request shape deserve the next profile. Change code only after a profile shows a specific cost.
3. **State the intended use clearly.** Position native Velo for fixed, typed request models with supported rules. Use go-playground when an application needs its larger rule set or extension and error APIs. Use Tekuri when it needs broad JSON Schema support; use GoJSONSchema for applications tied to its supported older drafts.
4. **Add a regression gate for representative workloads.** Keep the shared diagnostic equality tests and a small set of stable end-to-end benchmarks. Record raw samples and environment details on every comparison. Continue to run correctness and fuzz checks separately from timing.

## Verification and records

The validator and schema comparison modules each passed `go test ./...`, `go test -race ./...`, and `go vet ./...` before timing. A bounded differential fuzz run of the shared native text predicates completed 31,038 executions. The root module's behavior checks were run after the code changes in the prior work; this report changes documentation only.

| Suite | Command | Raw samples | Median summary |
|---|---|---|---|
| Native rules | `sh scripts/bench-validator.sh` | [text](bench-current-validator-2026-09-26.txt) | [JSON](bench-current-validator-2026-09-26.json) |
| Consumer requests | `sh scripts/bench-consumer.sh` | [text](bench-current-consumer-2026-09-26.txt) | [JSON](bench-current-consumer-2026-09-26.json) |
| JSON Schema | `sh scripts/bench-schema-libraries.sh` | [text](bench-current-schema-libraries-2026-09-26.txt) | [JSON](bench-current-schema-libraries-2026-09-26.json) |

The raw files contain all five samples for every timed case. The JSON files contain their medians and minimum and maximum sample times. Earlier reports used a different run and may show different absolute times. Use the records above for the current working tree. Keep this comparison separate from historical work in `docs/research`.
