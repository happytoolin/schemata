# Earlier JSON Schema drafts

`velo.Compile` also accepts schemas of draft 2019-09. This page lists the differences from the 2020-12 rules in [JSON Schema](json-schema.md). Each draft compiles to the same internal schema nodes. Validation therefore uses the same code, the same result modes, and the same issue order for each draft. An issue uses the keyword of the schema as its rule, such as `additionalItems`. Draft 3 and other drafts cause a compile error.

## Select the draft

`$schema` at the root of a document selects its dialect:

| Draft | `$schema` |
|---|---|
| 2020-12 | `https://json-schema.org/draft/2020-12/schema` |
| 2019-09 | `https://json-schema.org/draft/2019-09/schema` |

An empty fragment, as in `https://json-schema.org/draft/2019-09/schema#`, is allowed. Another URI names a custom meta-schema. See [Meta-schemas and vocabularies](json-schema.md#meta-schemas-and-vocabularies).

A document without `$schema` uses `CompileOptions.DefaultDialect`. The empty string means 2020-12. The option applies to the root, to each document that the Loader returns, and to each custom meta-schema without `$schema`. Another URI than the URIs in the table causes a compile error.

```go
schema, err := velo.CompileOptions{
	DefaultDialect: "https://json-schema.org/draft/2019-09/schema",
}.Compile([]byte(`{"items": [{"type": "integer"}], "additionalItems": false}`))
```

Each document keeps its own draft. A `$ref` from a 2020-12 document can refer to a 2019-09 document, and the reverse. Each keyword then has the meaning of the draft of its own document. In one document, an embedded resource must use the dialect of the document root, as in 2020-12.

A custom meta-schema has the draft of its own `$schema`. Its `$vocabulary` can name the vocabularies of that draft. Other vocabularies are unknown.

## Draft 2019-09

Draft 2019-09 has the 2020-12 keywords, with these differences:

| Keyword | Behavior |
|---|---|
| `$recursiveRef` | The value must be `"#"`. The specification defines no other value. It works as `"$ref": "#"`. When the root of the target resource has `"$recursiveAnchor": true`, the target is the outermost resource in the dynamic scope that has `"$recursiveAnchor": true`. `$recursiveRef` and `$ref` in the same schema cause a compile error. |
| `$recursiveAnchor` | A boolean. `true` is allowed only at the root of a resource: a document root or a schema with `$id`. `false` has no effect. |
| `items` | A schema applies to every item. A nonempty array of schemas applies to the items by position, as `prefixItems` does in 2020-12. |
| `additionalItems` | One schema for each item after the array form of `items`. When `items` is absent or is a schema, `additionalItems` has no effect, but it must be a supported schema. `false` reports `additionalItems` at the item path. |
| `contains` | It evaluates no items for `unevaluatedItems`. The 2019-09 specification gives `unevaluatedItems` only the results of `items`, `additionalItems`, `unevaluatedItems`, and the schemas that apply to the same value. |
| `$anchor` | The name starts with a letter. The other characters are letters, digits, `-`, `_`, `:`, and `.`. |
| `prefixItems`, `$dynamicRef`, `$dynamicAnchor` | Unknown keywords. They cause a compile error, unless `IgnoreUnknown` is true. |
| `definitions`, `dependencies` | The 2019-09 meta-schema keeps them from draft 7, as the 2020-12 meta-schema does. They work as in 2020-12. |
| `format` | The same 19 format names as in 2020-12. |

The 2019-09 vocabularies are `https://json-schema.org/draft/2019-09/vocab/` followed by `core`, `applicator`, `validation`, `meta-data`, `format`, or `content`. The applicator vocabulary also has `unevaluatedItems` and `unevaluatedProperties`. The format vocabulary works by its value, as the 2019-09 specification says. With `true`, `format` is an assertion. With `false`, `format` is an annotation, unless `AssertFormat` is true. The 2019-09 meta-schema has the format vocabulary with `false`.

Velo embeds the 2019-09 meta-schema and its six vocabulary meta-schemas. A reference to `https://json-schema.org/draft/2019-09/schema` or to `https://json-schema.org/draft/2019-09/meta/<name>` works without a Loader. See [metaschema/README.md](../metaschema/README.md) for the origin of the copies.

## Issue order

The [issue order](json-schema.md#issues-and-order) of 2020-12 applies, with these additions:

- Step 1 applies `$recursiveRef` as `$dynamicRef`.
- Step 3 gives an item its schema in the array form of `items`, or else the `additionalItems` schema. When `additionalItems` is `false`, each extra item reports `additionalItems` at the item path.

## Deliberate rejections

Velo never compiles a schema and then gives a wrong result. When the specification is unclear, Velo rejects the schema at compile time:

- A `$recursiveRef` with another value than `"#"`. The specification defines only `"#"`.
- `"$recursiveAnchor": true` outside the root of a resource. Only the root can be the target of `"$recursiveRef": "#"`, and the specification does not say how such an anchor changes the dynamic scope.
- `$recursiveRef` together with `$ref` in one schema, as for `$dynamicRef`.
- In one document, an embedded resource with another dialect than the document root.

## Official test suite results

Velo runs the required, optional, and format files of each draft of the [JSON Schema Test Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests) at commit `89e83a7`. Each run gives the draft URI as `DefaultDialect`. The optional runs add `IgnoreUnknown`, and the format runs add `AssertFormat` and `IgnoreUnknown`. A test passes when Velo compiles its schema and gives the expected result in all result modes. A test is rejected when Velo does not compile its schema. The `unsupported.json` files in each draft directory of [the suite copy](../testdata/json-schema-suite) record the compile error of each rejected group. A compiled schema with a wrong result fails the tests.

### Draft 2019-09

| draft2019-09 file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalItems.json` | 19 | 19 | 0 |
| `additionalProperties.json` | 21 | 21 | 0 |
| `allOf.json` | 30 | 30 | 0 |
| `anchor.json` | 8 | 8 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 21 | 21 | 0 |
| `content.json` | 18 | 18 | 0 |
| `default.json` | 7 | 7 | 0 |
| `defs.json` | 2 | 2 | 0 |
| `dependentRequired.json` | 20 | 20 | 0 |
| `dependentSchemas.json` | 20 | 20 | 0 |
| `enum.json` | 53 | 53 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 114 | 114 | 0 |
| `if-then-else.json` | 30 | 30 | 0 |
| `infinite-loop-detection.json` | 2 | 2 | 0 |
| `items.json` | 28 | 28 | 0 |
| `maxContains.json` | 14 | 14 | 0 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minContains.json` | 28 | 28 | 0 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 11 | 0 |
| `not.json` | 40 | 40 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 9 | 9 | 0 |
| `patternProperties.json` | 23 | 23 | 0 |
| `properties.json` | 28 | 28 | 0 |
| `propertyNames.json` | 22 | 22 | 0 |
| `recursiveRef.json` | 34 | 34 | 0 |
| `ref.json` | 81 | 81 | 0 |
| `refRemote.json` | 31 | 31 | 0 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `unevaluatedItems.json` | 56 | 56 | 0 |
| `unevaluatedProperties.json` | 129 | 129 | 0 |
| `uniqueItems.json` | 69 | 69 | 0 |
| `vocabulary.json` | 5 | 5 | 0 |
| **Total** | 1261 | 1261 | 0 |

| draft2019-09 optional file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `anchor.json` | 4 | 4 | 0 |
| `bignum.json` | 9 | 9 | 0 |
| `cross-draft.json` | 3 | 2 | 1 |
| `dependencies-compatibility.json` | 36 | 36 | 0 |
| `ecmascript-regex.json` | 74 | 74 | 0 |
| `float-overflow.json` | 1 | 1 | 0 |
| `id.json` | 3 | 3 | 0 |
| `no-schema.json` | 3 | 3 | 0 |
| `non-bmp-regex.json` | 12 | 12 | 0 |
| `refOfUnknownKeyword.json` | 10 | 10 | 0 |
| `unknownKeyword.json` | 3 | 3 | 0 |
| **Total** | 158 | 157 | 1 |

| draft2019-09 format file | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `date-time.json` | 47 | 47 | 0 |
| `date.json` | 81 | 81 | 0 |
| `duration.json` | 52 | 52 | 0 |
| `ecmascript-regex.json` | 12 | 12 | 0 |
| `email.json` | 71 | 71 | 0 |
| `hostname.json` | 66 | 66 | 0 |
| `idn-email.json` | 24 | 0 | 24 |
| `idn-hostname.json` | 101 | 0 | 101 |
| `ipv4.json` | 41 | 41 | 0 |
| `ipv6.json` | 51 | 51 | 0 |
| `iri-reference.json` | 21 | 21 | 0 |
| `iri.json` | 26 | 26 | 0 |
| `json-pointer.json` | 40 | 40 | 0 |
| `regex.json` | 18 | 18 | 0 |
| `relative-json-pointer.json` | 26 | 26 | 0 |
| `time.json` | 56 | 56 | 0 |
| `unknown.json` | 7 | 7 | 0 |
| `uri-reference.json` | 31 | 31 | 0 |
| `uri-template.json` | 48 | 48 | 0 |
| `uri.json` | 48 | 48 | 0 |
| `uuid.json` | 29 | 29 | 0 |
| **Total** | 896 | 771 | 125 |
