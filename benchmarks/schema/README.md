# External schema comparison

This test-only module compares Velo with five other Go JSON Schema libraries: Tekuri JSON Schema v6, kaptinlin/jsonschema, google/jsonschema-go, GoJSONSchema, and qri-io/jsonschema. The versions are pinned in `go.mod`. The root Velo module has no external dependencies.

`BenchmarkSchemaLibraries` times requests that collect all issues. Velo, Tekuri, kaptinlin, and GoJSONSchema take part, and the tests require the same issue lists from each. google/jsonschema-go stops at the first error, and qri-io/jsonschema gives no keyword for an error. `BenchmarkSchemaAcceptance` therefore times only acceptance, for all six libraries. Before each benchmark, each library must give the same results as Velo for each request.

The external libraries receive values from the same strict `encoding/json/v2` decoder. A custom number decoder preserves `encoding/json.Number` for Tekuri, kaptinlin, and GoJSONSchema. google/jsonschema-go and qri-io/jsonschema get `float64` numbers: google/jsonschema-go gives `json.Number` the string type, and qri-io/jsonschema cannot read it. GoJSONSchema uses `NewRawLoader`, so it does not encode and decode the value again.

`FuzzKeywordsWithTekuri` changes a draft, a schema, and an instance. Its seeds are the required and optional suite tests of each draft that Velo compiles. The draft is the dialect of a schema without `$schema`: Velo gets it as `DefaultDialect`, and Tekuri as its default draft. Velo compiles with `IgnoreUnknown`, because Tekuri also ignores unknown keywords. Each schema that Velo compiles must also compile with Tekuri, and both libraries must give the same acceptance. Both libraries load the remote documents of the suite from the same memory. Tekuri runs patterns with Go `regexp`, not with ECMA-262. The target therefore gives Tekuri only patterns in a subset where both dialects have the same meaning, and skips schemas with other patterns. It also skips schemas that name the format-assertion vocabulary. Velo applies a known vocabulary that a meta-schema lists with `false`, as the specification says, and Tekuri does not.

`TestCompliance` runs the official JSON Schema Test Suite on Velo, Tekuri, kaptinlin/jsonschema, google/jsonschema-go, GoJSONSchema, and qri-io/jsonschema. It runs only with `-compliance`, and writes the results file. Each library runs in worker processes, so a crash or an endless loop stops only one schema group. See [the compliance report](../../docs/benchmarks/json-schema-compliance.md) for the method and the run commands.

Four tests run the tests of other projects. Each copy is a compressed archive in `testdata`, with its license and a README that gives the commit and the command that writes it again.

- `TestJSONTestSuite` reads the 318 parsing cases of [JSONTestSuite](https://github.com/nst/JSONTestSuite) with schemas that read every value. Valid JSON must give the expected result. Malformed JSON must give one `json` issue. `jsonTestSuiteAccepts` gives the Velo result of each case that JSONTestSuite leaves to the parser.
- `TestForeignSuites` runs the Extra-Test-Suite of Tekuri JSON Schema and the canonical suite of [jsonschema-rs](https://github.com/Stranger6667/jsonschema). For a canonical case, Velo must also give the same result for the schema and for the canonical form that jsonschema-rs gives. The test also runs the suite-format tests of [Ajv](https://github.com/ajv-validator/ajv) with draft 7. `foreignDifferences` lists each group where Velo differs, with the reason, such as a schema cycle or a dialect change in an embedded resource.
- `TestSchemaStore` runs the test files of 36 famous schemas of [SchemaStore](https://github.com/SchemaStore/schemastore), such as `package`, `tsconfig`, and `github-action`. Each file in `src/test` must be valid, and each file in `src/negative_test` must be invalid. The loader serves the SchemaStore URIs of the schemas. `schemaStoreDifferences` lists each file where Velo differs, with the reason.

`cmd/idna-tables` writes `internal/idna/tables.go` of the Velo runtime from the Unicode files in `testdata/unicode`. `go generate ./...` runs it. Its tests compare the tables with IANA and Python idna. `TestIDNACorpus` compares the `hostname` and `idn-hostname` formats with the Python idna results in `testdata/idna`. `FuzzIDNAReference` compares the formats with `golang.org/x/net/idna` and `golang.org/x/text/secure/bidirule`, and lists the known differences.

`TestSchemaModels` runs the required suite files of 2020-12 and draft 7 through the struct-tag generator. `cmd/schema-models` translates a group to a Go model with `velo` tags only when each keyword has an exact rule, such as `minLength` to `min` or `enum` to `oneof`. `go generate ./...` writes the models to `schemamodels`, and Git ignores them. The test decodes `{"v": instance}` with `DecodeJSON`, and `IsValid`, `Validate`, and `ValidateAll` must agree. A test counts only when the model can read the instance as the schema does. Each counted test must give the suite result and the `jsonschema` result. `modelDifferences` lists each difference with the reason, and is empty. `FuzzSchemaModels` changes the instances and compares each model with `jsonschema` in the same way.

| Suite part | Groups | Tests |
|---|---|---|
| Translated to a model | 139 (79 of 2020-12, 60 of draft 7) | 645 |
| Counted | | 563 |
| Excluded: another type than the keywords give, which the model cannot decode | | 56 |
| Excluded: an integer outside `int64` | | 18 |
| Excluded: null for a required position without a type | | 4 |
| Excluded: a member outside `properties` of an open object | | 4 |
| Skipped: no exact rule, such as `allOf` (59 groups), `$defs` (58), `$id` (33), and `contains` (27). The test logs each reason. | 503 | 1,586 |

Run the correctness checks from the repository root:

```sh
sh scripts/check.sh benchmarks/schema
sh scripts/fuzz.sh benchmarks/schema
```

After those checks finish, run timing from the repository root:

```sh
sh scripts/bench-schema-libraries.sh /tmp/velo-schema-libraries.txt
python3 scripts/bench-summary.py /tmp/velo-schema-libraries.txt
```

See [the speed comparison](../../docs/benchmarks/speed.md) for the results, the charts, and the method, and [the earlier comparison report](../../docs/benchmarks/consumer-validation.md) for the workload definitions. The adapters are specific to the fixtures. They are not public APIs.
