# Property name sources

Unmodified source files for `schema_ecmaregex_tables.go`:

- `PropertyValueAliases.txt`: [Unicode 17.0.0](https://www.unicode.org/Public/17.0.0/ucd/PropertyValueAliases.txt), the Unicode version of the Go 1.27 `unicode` package. The [Unicode License v3](https://www.unicode.org/license.txt) applies.
- `table-nonbinary-unicode-properties.html` and `table-binary-unicode-properties.html`: the property name tables of ECMA-262 2025 (16th edition), from [tc39/ecma262](https://github.com/tc39/ecma262/tree/2e1eeda78a104b5e50eec93214fb800309ee379f) at tag `es2025`, commit `2e1eeda78a104b5e50eec93214fb800309ee379f`. The [Ecma text copyright policy](https://ecma-international.org/policies/by-ipr/ecma-text-copyright-policy/#alternative-copyright-notice) applies.

Run `go generate ./...` in `benchmarks/schema` after a change.
