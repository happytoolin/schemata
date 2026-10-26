# Property name sources

Unmodified source files for `internal/ecmaregex/tables.go`:

- `PropertyValueAliases.txt`: [Unicode 17.0.0](https://www.unicode.org/Public/17.0.0/ucd/PropertyValueAliases.txt), the Unicode version of the Go 1.27 `unicode` package. The [Unicode License v3](https://www.unicode.org/license.txt) applies.
- `PropList.txt`, `DerivedCoreProperties.txt`, `DerivedBinaryProperties.txt`, `DerivedNormalizationProps.txt`, and `ScriptExtensions.txt`: the binary properties and the Script_Extensions values of [Unicode 17.0.0](https://www.unicode.org/Public/17.0.0/ucd/). The [Unicode License v3](https://www.unicode.org/license.txt) applies.
- `emoji-data.txt`: the emoji properties of [Unicode 17.0.0](https://www.unicode.org/Public/17.0.0/ucd/emoji/emoji-data.txt). The [Unicode License v3](https://www.unicode.org/license.txt) applies.
- `CaseFolding.txt`: the case folding of [Unicode 17.0.0](https://www.unicode.org/Public/17.0.0/ucd/CaseFolding.txt). The tests use it to check that `unicode.SimpleFold` has the simple case folding of ECMA-262. The [Unicode License v3](https://www.unicode.org/license.txt) applies.
- `table-nonbinary-unicode-properties.html` and `table-binary-unicode-properties.html`: the property name tables of ECMA-262 2025 (16th edition), from [tc39/ecma262](https://github.com/tc39/ecma262/tree/2e1eeda78a104b5e50eec93214fb800309ee379f) at tag `es2025`, commit `2e1eeda78a104b5e50eec93214fb800309ee379f`. The [Ecma text copyright policy](https://ecma-international.org/policies/by-ipr/ecma-text-copyright-policy/#alternative-copyright-notice) applies.

`LICENSE` is a copy of <https://www.unicode.org/license.txt>, the Unicode License v3.

Run `go generate ./...` in `benchmarks/schema` after a change.
