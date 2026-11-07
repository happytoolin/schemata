# Architecture

Velo has three parts: the `velogen` generator, the runtime package that generated code calls, and the `jsonschema` package. The benchmark modules compare each part with other validators.

## Generator

`cmd/velogen/main.go` selects active packages with `go list`. It checks every output before it writes or removes files. The CLI accepts package patterns.

The generator has these parts:

| File | Job |
|---|---|
| `internal/gen/source.go` | Read model declarations and resolve imported field types. |
| `internal/gen/gen.go` | `Generate`: select roots and emit the public methods. The imports follow from the packages that the emitted code uses. |
| `internal/gen/tidy.go` | Remove the blank reads of loop variables from the emitted code, and the variables that a loop does not read. |
| `internal/gen/path.go` | Keep literal fields, slice indices, and map key expressions as path parts. Select the paired-index helper for adjacent slice indices. |
| `internal/gen/walk.go` | Visit fields and slices, handle omission guards, and keep rule order. |
| `internal/gen/kinds.go` | Classify a field type as a basic type, a model, or a pointer, slice, array, map, or `any` value. |
| `internal/gen/recursive.go` | Emit one helper function for each recursive type and method, and for each nested type over the inline budget of 128 fields, and the calls to it. |
| `internal/gen/rules.go` | Parse tags and select the rule expression. `negate` builds the failure condition with as few negations as it can. |
| `internal/gen/alias.go` | Expand go-playground's built-in aliases, such as `iscolor`, in OR groups. |
| `internal/gen/typetag.go` | Read the `VeloTag` methods of type rules. |
| `internal/gen/comparison.go` | Parse exact bounds and build literal, sibling, and time instant comparisons. |
| `internal/gen/conditional.go` | Resolve typed field paths and conditional presence. |
| `internal/gen/map.go` | Check map types and emit key and value traversal. |
| `internal/gen/unique.go` | Emit `unique` checks for elements, map values, and struct fields. |
| `internal/gen/omission.go` | Emit the `omitempty`, `omitzero`, and `omitnil` guards. |
| `internal/gen/duration.go` | Parse `time.Duration` bounds. |
| `internal/gen/embedded.go` | Resolve embedded structs and reject JSON names that two embedded fields share. |
| `internal/gen/method.go` | Emit `validateFn` method calls and `func` rule calls. A call to a generated method is rejected. |
| `internal/gen/structlevel.go` | Emit the calls to `StructIssues` methods. |
| `internal/gen/valuer.go` | Read `//velo:valuer` directives and emit the `Value` calls. |
| `internal/gen/decode.go` | Emit `DecodeJSON`, which calls `encoding/json/v2`. |

Rule tables share comparison operators and string predicate names. Presence checks share the typed conditional presence code. `walk.go` owns traversal. Rule expression code does not open loops or choose a result mode.

The generator emits a separate traversal for `IsValid`, `Validate`, and `ValidateAll`. This keeps the boolean path free of diagnostic paths and map sorting. `Validate` returns at the first failure. `ValidateAll` appends each failure to a local slice, which stays nil for a valid value. The generator shares the rule logic for all modes. Tests require the same acceptance and first issue. Diagnostic issues of a map follow ascending key order, but the traversal never sorts every key. First, the boolean checks of each entry run in map order and keep the failing keys, without an issue or an allocation. `Validate` keeps only the least failing key in a `LeastKey`. `ValidateAll` keeps each failing key in a `FailedKeys` list and sorts only that list. Then the checks of the mode run for those entries, in key order. So a map costs O(n) for a valid value and O(n + f log f) with f failing entries, and a valid map allocates nothing. A map with `bool` keys uses `BoolMapEntries` from `map_entries.go`, which visits `false` before `true`.

A recursive helper takes the issue path as a `velo.Path`, a slice of parts that each call extends with `append` and passes by value. A method starts it in a 16-part array on its stack. Only an issue builds the text with `Path.String`, so the work for paths is linear in the issue paths, and a valid value builds none.

When key and value rules can both report errors at one map entry, `ValidateAll` creates the entry path at the first failure and reuses it. The path variable belongs to one loop iteration. A child field or index clears that reuse, because it has a different path. Valid entries do not construct paths.

## Runtime

The root package holds the exported checks that generated code calls. Each file covers one topic:

| File | Checks |
|---|---|
| `issue.go` | The `Issue` type and its error text. |
| `regexes.go` | go-playground's regular expressions, with its names. Each compiles at its first use, to a table from `internal/regexdfa` or to `regexp`. |
| `text.go` | Character classes, letter case, and slugs. |
| `formats.go` | URLs, URIs, JSON, UUIDs, ULIDs, E.164, semantic versions, host names, IP addresses, CIDR prefixes, dates, and times. |
| `address.go` | Email addresses and HTTP URLs. |
| `encodings.go` | Base64, Base32, hexadecimal, HTML, URL encoding, data URIs, and JWTs. |
| `network.go` | Origins, host and port pairs, DNS labels, MongoDB connection strings, BICs, crypto addresses, and SpiceDB names. |
| `sockets.go` | IP, TCP, UDP, and Unix addresses, resolved by `net` without a DNS lookup. |
| `identifiers.go` | MAC addresses, Luhn checksums, ISBN, ISSN, SSN, EIN, CVE, and cron. |
| `codes.go`, `codes_tables.go` | Country, subdivision, currency, and time zone codes. The code tables are maps, as in go-playground/validator. |
| `colors.go` | Hex, RGB, HSL, and CMYK colors. |
| `files.go` | File-system checks. |
| `unique.go` | Distinct slice elements, map values, and struct keys. |
| `numbers.go` | Finite floating-point values. |
| `valuer.go` | The presence of a `driver.Valuer` result. |
| `map_entries.go` | Iteration over maps with `bool` keys, `false` before `true`. |
| `path.go` | JSON Pointer tokens and paths. |

The `ext` module, a separate Go module in `ext/`, holds the checks that need golang.org/x/text, golang.org/x/crypto, gabriel-vasile/mimetype, or leodido/go-urn: BCP 47 language tags, Ethereum checksums, image and MIME types, and URNs. Generated code imports it only for those rules, so the runtime module keeps no dependencies.

`path.go` escapes JSON Pointer tokens for generated string map paths and JSON Schema object paths with a `strings.Replacer`. Parent paths are concatenated by the caller, except in recursive helpers, which use `Path`. `PointerIndexPair` formats adjacent slice indices with `strconv.Itoa`.

A check with a go-playground name uses go-playground's regular expression or a port of its code. `regexes.go` copies the regular expressions of go-playground v10.30.5 without changes, and the tests compare each check with go-playground. `internal/regexdfa` builds a table of states from the program that `regexp/syntax` compiles for each expression, and the tests compare its result with `regexp`. An expression that the table cannot express uses `regexp`. The Go parsers in `net`, `net/mail`, `net/url`, and `time` do the other work.

## JSON Schema

The `jsonschema` package compiles each draft to the same immutable schema nodes, so validation uses one code path for all drafts.

| File | Job |
|---|---|
| `jsonschema/schema.go` | The public API and `CompileOptions`. Start each validation call. |
| `jsonschema/compile.go` | Check keywords and build the schema nodes. |
| `jsonschema/draft.go` | The keywords, vocabularies, format names, and format checks of each draft. |
| `jsonschema/vocab.go` | `$schema`, custom meta-schemas, `$vocabulary`, and the embedded meta-schemas in `jsonschema/metaschema/`. |
| `jsonschema/refs.go` | Base URIs, `$id`, anchors, `$ref` resolution, Loader calls, and reference cycles. |
| `jsonschema/dynamic.go` | Bind `$dynamicRef` and `$recursiveRef` at compile time. |
| `jsonschema/json.go` | Visit JSON tokens, check the draft 7 content keywords, and record failures. |
| `jsonschema/content.go` | Find the content annotations of a valid body, and check each string-encoded document. |
| `jsonschema/values.go` | Read and compare `const` and `enum` values. |
| `jsonschema/unevaluated.go` | Find the members and items for `unevaluatedProperties` and `unevaluatedItems`. |
| `jsonschema/decimal.go`, `jsonschema/multiple.go` | Compare numbers and check `multipleOf` without conversion to `float64`. |
| `jsonschema/format.go` | The asserted formats. |
| `jsonschema/pattern_limit.go` | Fail the value and stop the check when a pattern match reaches a limit. |
| `internal/idna` | IDNA2008 for `hostname`, `idn-hostname`, and `idn-email`: `idna.go`, `punycode.go`, and `tables.go`. `benchmarks/schema/cmd/idna-tables` generates the tables. |
| `internal/regexdfa` | A table of states for a regular expression, built from its `regexp/syntax` program. It gives the `regexp` result in time linear in the text. |
| `internal/ecmaregex/parse.go` | Parse ECMA-262 patterns and translate them to Go `regexp`. |
| `internal/ecmaregex/engine.go` | The backtracking engine for the patterns that Go `regexp` cannot express, with its step and memory limits. |
| `internal/ecmaregex/set.go`, `internal/ecmaregex/tables.go` | Code point sets and Unicode property tables. `benchmarks/schema/cmd/ecma-property-tables` generates the tables. |

## Upstream comparison

`benchmarks/validator/cmd/upstream-capture` runs the pinned upstream tests from the Go module cache and records their calls. `internal/upstreampin` checks the module checksum against `testdata/upstream/manifest.json`. The importer checks the capture, manifest, and recorder hashes before it accepts that data.

`cmd/upstream-import/capture.go` decides which calls Velo can represent. `models.go` builds typed values. A shared type cache uses the ordered field names, types, JSON names, and both validators' tags as its key. Values are not part of that key. Each case keeps its own value and metadata. A failed generation attempt does not change the cache.

`go generate ./...` runs the importer, which writes `upstream/models.go`, `cases.go`, and `inventory.json`. `velogen` then writes the validation methods. Git ignores these generated files. Shared models reduce generated code without removing input cases. Whole structs and derived field checks keep their separate coverage counts.

`upstream_test.go` checks the fixed contract differences and issue order. `upstream_bench_test.go` groups equivalent cases for timing. Fuzz tests check mode and peer agreement. `scripts/build-upstream-matrix.py` combines the case report, coverage profiles, benchmark samples, and source hashes. Correctness runs finish before timing starts.
