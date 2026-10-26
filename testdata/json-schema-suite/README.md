# JSON Schema test fixtures

Unmodified files from [JSON-Schema-Test-Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests), commit `89e83a74014617ffbe79a56d83d14d054cd11417`. The MIT license is in LICENSE.

| Directory | Suite directory |
|---|---|
| This directory | `tests/draft2020-12` |
| `draft2019-09` | `tests/draft2019-09` |
| `draft7` | `tests/draft7` |
| `draft6` | `tests/draft6` |
| `draft4` | `tests/draft4` |
| `draft3` | `tests/draft3` |
| `v1` | `tests/v1`, without `proposals` and without `optional/format-annotation.json` |
| `remotes` | `remotes`, only the documents that the copied tests read |

Each test directory has all required files. Its `optional` directory has all optional files, and `optional/format` has all format files. v1 asserts `format`, so the v1 format files are in `v1/format`, and `v1/format-unsupported.json` records their compile errors. `v1/optional/format-annotation.json` expects `format` as an annotation, so it is left out. The tests serve the [remote documents](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/remotes) through `CompileOptions.Loader` at `http://localhost:1234/`, as the suite expects.

`unsupported.json`, `optional/unsupported.json`, and `optional/format-unsupported.json` in each test directory are Velo's files. Each maps each group that Velo does not compile to the compile error. `TestJSONSchemaSuite` runs the required 2020-12 files. `TestJSONSchemaOptionalSuite` runs the 2020-12 `optional` files with `CompileOptions.AssertContent` and `IgnoreUnknown`. `TestJSONSchemaFormatSuite` runs the 2020-12 `optional/format` files with `CompileOptions.AssertFormat` and `IgnoreUnknown`. `TestJSONSchemaDraftSuites` runs the files of each earlier draft in the same way, with the draft URI as `CompileOptions.DefaultDialect`. `TestJSONSchemaV1Suite` runs the v1 files with `CompileOptions.PreviewV1`. Its format run adds no options, and its optional run adds only `AssertContent`, because v1 refuses unknown keywords. Each test requires the recorded errors exactly, and requires every other group to pass all instance tests in all result modes. Run `go test -run 'TestJSONSchema.*Suite' -update-suite` to rewrite these files and the results tables in `docs/json-schema.md` and `docs/json-schema-drafts.md`.

`TestJSONSchemaRegexSuite` requires every group of the two optional 2020-12 regex files to compile without options and to pass all instance tests. `TestJSONSchemaFormatAssertionSuite` does the same for `format-assertion.json`.
