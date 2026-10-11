# Generated JSON decoding for native models — 26 September 2026

## Result

The generated `DecodeJSON` path reached a **4.29× median peer/Velo time ratio** across the 15 complete-request cases. Nine cases reached at least 4×. The same run measured **2.37×** for Velo with standard `encoding/json/v2` decoding. Each complete request decodes strict JSON and collects every validation issue into a reused buffer.

The fast path is an explicit API. Existing calls to `json.Unmarshal` and generated validation methods keep their previous behavior and speed. The result applies to these request fixtures on this machine. It is not a general claim for every Go struct or JSON body.

| Case | State | Velo standard ns/op | Velo `DecodeJSON` ns/op | go-playground ns/op | Peer / `DecodeJSON` |
|---|---|---:|---:|---:|---:|
| Text | valid | 895.2 | 514.4 | 2,253.0 | 4.38× |
| Text | invalid | 920.0 | 547.0 | 2,559.0 | 4.68× |
| Text | mixed | 908.9 | 515.1 | 2,402.0 | 4.66× |
| Bounds | valid | 781.3 | 419.8 | 1,842.0 | 4.39× |
| Bounds | invalid | 797.8 | 442.1 | 2,363.0 | 5.34× |
| Bounds | mixed | 793.8 | 418.7 | 1,994.0 | 4.76× |
| Batch | valid | 2,063.0 | 2,011.0 | 3,658.0 | 1.82× |
| Batch | invalid | 2,135.0 | 2,113.0 | 3,987.0 | 1.89× |
| Batch | mixed | 2,068.0 | 2,125.0 | 3,871.0 | 1.82× |
| Checkout | valid | 1,411.0 | 1,469.0 | 3,178.0 | 2.16× |
| Checkout | invalid | 1,369.0 | 1,426.0 | 3,525.0 | 2.47× |
| Checkout | mixed | 1,375.0 | 1,416.0 | 3,261.0 | 2.30× |
| Patch | valid | 507.6 | 247.8 | 1,064.0 | 4.29× |
| Patch | invalid | 246.6 | 180.4 | 730.9 | 4.05× |
| Patch | mixed | 444.9 | 217.6 | 968.1 | 4.45× |

The summary uses the **median of 15 case ratios**, with each ratio based on that case's median time. The case ratio range is **1.82–5.34×**. The `mixed` state uses 25% invalid requests. All issue lists are checked for equality before timing. The go-playground path includes its adapter to the same path and rule output shape.

## How the decoder works

For a selected model with only simple scalar or scalar-pointer fields, generated code has a direct parser for small JSON objects. It first checks fields in model declaration order. It then tries a name-dispatch parser if the order differs or a field is absent. The parser accepts exact field names, simple string values, JSON numbers, booleans, null, and standard JSON whitespace. It rejects duplicate names and unexpected members.

An input that does not fit that form goes through `encoding/json/v2` with `RejectUnknownMembers(true)`. This includes escaped names or values, bodies over 1 KiB, and models with nested structs or slices. The fallback also determines the error for malformed input. The generated parser uses safe, portable Go. It does not use `unsafe`, runtime reflection, or a runtime dependency.

`DecodeJSON` replaces the receiver only after a successful decode. It preserves the previous value on error. It does not run validation rules; call `Validate`, `ValidateAll`, or `AppendIssues` next. A root JSON `null` becomes a zero-value model. Use standard decoding into a pointer-to-pointer when root-null presence matters.

The fast path makes one stable string copy of a small body. Field strings can share that copy, so the caller may reuse its input buffer after decoding. A retained field string can keep the complete copied body alive. This is bounded by the 1 KiB fast-path limit.

## Cost and limits

The flat-model speed gain has a memory cost. Bytes and allocations per request are shown below for representative valid requests. These are `B/op / allocs/op` from the same run.

| Valid case | Velo standard | Velo `DecodeJSON` | go-playground |
|---|---:|---:|---:|
| Text | 192 / 1 | 576 / 2 | 384 / 13 |
| Bounds | 128 / 1 | 448 / 2 | 792 / 22 |
| Patch | 96 / 6 | 224 / 7 | 184 / 15 |
| Batch | 944 / 4 | 944 / 4 | 1,912 / 40 |
| Checkout | 272 / 6 | 272 / 6 | 800 / 34 |

Batch and Checkout use the standard decoder fallback. Their peer/Velo ratios remain about 1.8–2.5×. Field order, body size, escapes, and model shape can change how often the fast path runs. These benchmarks use synthetic request bodies. They do not measure HTTP handling, parallel throughput, or production tail latency.

A separate five-sample test reversed all 12 Text field names and used compact JSON. It measured **515.3 ns/op** for `DecodeJSON`, **831.7 ns/op** for standard Velo decoding, and **2,248 ns/op** for go-playground. The peer/`DecodeJSON` ratio was **4.36×** on that reordered body. This checks the generated name-dispatch path, but it does not cover every field order or value shape. See its [raw samples](bench-native-decode-reordered-2026-09-26.txt) and [median summary](bench-native-decode-reordered-2026-09-26.json).

The next performance task is a representative nested request corpus. Profile its decode and validation work before extending the generated parser to nested types. Also measure the retained-body memory cost on the application's model lifetime.

## Method and verification

- Source: this working tree at commit `86e5307` plus uncommitted changes, including the generated decoder. All generated files were produced with `go generate ./...` and passed `go run ./cmd/velogen -check ./...`.
- Machine: Apple M4, darwin/arm64, Go 1.27.1. The runs began at 13:27 and 13:28 UTC on 26 September 2026. They used `GOMAXPROCS=1`, `-cpu=1`, and five serial 200 ms samples per case. The workstation was not CPU pinned.
- Peer: go-playground/validator/v10 v10.30.5. Both paths decode the same body and collect the same ordered path and rule issues. Go-playground uses a warmed validator. The destination issue buffer is reused. Decoder preparation and generation are outside the timed call.
- Correctness: the root and validator comparison modules passed `go test ./...`, `go test -race ./...`, and `go vet ./...`. Differential tests checked generated decode results against strict `encoding/json/v2`, including unusual JSON, errors, input-buffer reuse, and the nested fallback. A bounded fuzz run completed 86,464 executions after the final decoder change.

| Suite | Raw five-sample output | Median summary |
|---|---|---|
| Native rules | [text](bench-native-decode-validator-2026-09-26.txt) | [JSON](bench-native-decode-validator-2026-09-26.json) |
| Consumer requests | [text](bench-native-decode-consumer-2026-09-26.txt) | [JSON](bench-native-decode-consumer-2026-09-26.json) |

Run `sh scripts/bench-validator.sh` and `sh scripts/bench-consumer.sh` to reproduce the two suites. The scripts include both Velo decode modes and the go-playground path. Keep correctness and fuzz runs separate from timing.
