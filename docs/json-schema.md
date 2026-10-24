# JSON Schema

`velo.Compile` accepts a defined subset of JSON Schema 2020-12. This page lists the supported keywords, references, number handling, and issue order. Compilation rejects every keyword outside this subset.

## Supported subset

Velo supports the following subset of JSON Schema 2020-12. Unsupported keywords cause a compile error.

| Keyword | Supported behavior |
|---|---|
| `$defs` | Named schemas for reuse. Every definition is checked at compile time, including unused definitions. |
| `$ref` | Local JSON Pointer fragments such as `#/$defs/address`, including percent escapes. References can target any schema location, such as the root, a `$defs` entry, or an `allOf` entry. Sibling assertions also apply. |
| Boolean schemas | `true` accepts any strict JSON value. `false` rejects every value. |
| `type` | `object`, `array`, `string`, `number`, `integer`, `boolean`, `null`; or a nonempty array of distinct type names. |
| `properties` | Named child schemas. Names compare after JSON decoding, with case preserved. |
| `required` | Unique property names. Tests presence, including properties with null, false, zero, or empty values. |
| `additionalProperties` | Boolean only. `false` closes the object to names declared in `properties`. Defaults to `true`. |
| `items` | One schema for every array element. Boolean schemas are allowed. |
| `minimum`, `maximum` | Inclusive exact numeric bounds. |
| `exclusiveMinimum`, `exclusiveMaximum` | Exclusive exact numeric bounds. Values must be numbers. |
| `minLength`, `maxLength` | Unicode code-point counts after decoding escapes. |
| `minItems`, `maxItems` | Array lengths. |
| `minProperties`, `maxProperties` | Object member counts. |
| `const` | One JSON value of any type. Equality as described under `enum`. |
| `enum` | An array of JSON values of any type. An empty enum rejects everything. Numbers are equal when their values are equal, so `1` equals `1.0`. Strings compare after decoding escapes. Arrays compare element by element. Objects compare by member names and values, in any member order. `true` never equals `1`. |
| `allOf` | A nonempty array of schemas. The value must satisfy each schema. |
| `anyOf` | A nonempty array of schemas. The value must satisfy at least one schema. |
| `oneOf` | A nonempty array of schemas. The value must satisfy exactly one schema. |
| `not` | One schema. The value must not satisfy it. |

Length and count bounds must be nonnegative mathematical integers. Decimal spellings such as `2.0` are allowed. Keywords apply only to their matching instance type. For example, `minimum` alone does not reject a string; add `type` to require a number. There is no coercion, default insertion, string normalization, or implicit nonempty constraint. Contradictory bounds compile and reject values of the affected type.

The compiler accepts these annotations: `$comment`, `title`, `description`, `default`, `examples`, `deprecated`, `readOnly`, and `writeOnly`. They do not change acceptance. `$schema`, when present, must be `https://json-schema.org/draft/2020-12/schema`.

**Every other keyword causes a compile error**, including unknown extension names and misspelled keywords. This includes `$id`, `$anchor`, `$dynamicRef`, conditional rules, regex, `format`, `multipleOf`, `uniqueItems`, tuple arrays, and unevaluated-member rules. Schema-valued `additionalProperties` also causes a compile error. Unsupported assertions are rejected even below `items` or an optional property. The native format predicates have different contracts and are not substituted for JSON Schema formats.

## Local references

```json
{
  "$defs": {
    "count": {"type": "integer", "minimum": 0}
  },
  "type": "object",
  "properties": {
    "quantity": {"$ref": "#/$defs/count", "maximum": 999}
  }
}
```

References never read files or use the network. Remote references, named anchors, missing targets, and targets outside supported schema locations cause a compile error. Recursive data schemas are supported through `properties` and `items`. A cycle of schemas that apply to the same value, through `$ref`, `allOf`, `anyOf`, `oneOf`, or `not`, is rejected because it does not advance into a child instance. Such chains are limited to 256 edges.

Reference assertions run before sibling assertions. Each schema keeps its own `additionalProperties` scope. Definitions do not declare properties. When a reference has assertion siblings, or a schema has composition keywords, validation reads that value again for each schema; it does not merge their rules. This can add work for large nested values. References with no assertion siblings use the normal streaming path.

## Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Velo compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Velo does not allocate a power of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size; an issue limit is not an input-work limit.

## Issues and order

`ValidateJSON` returns a `velo.Issue` or nil. `AppendIssues` preserves existing entries. Its limit counts only new issues; zero means unlimited and a negative value returns the destination unchanged without reading the body. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Existing caller entries remain. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Apply `$ref`, if present, then check the sibling boolean schema or `type`. A type failure stops the remaining rules within that schema. Reference siblings remain independent.
2. Check `const`, then `enum`, then scalar bounds in keyword name order. A `const` or `enum` failure does not stop the remaining rules. When a `const` or `enum` has an object or array alternative, validation reads an object or array value again for the comparison.
3. Visit object members in input order, or array items in index order. An undeclared member of a closed object reports `additionalProperties` at the member path.
4. Report missing properties in `required` array order, at the missing member path.
5. Check container bounds in keyword name order.
6. Apply the `allOf` schemas in array order. Their issues appear unchanged.
7. Check `anyOf`, then `not`, then `oneOf`. Each reports one issue with its keyword at the value path: `anyOf` when no schema passes, `not` when its schema passes, and `oneOf` when the number of passing schemas is not one. Their schemas add no issues of their own.

A type failure in step 1 also stops steps 2 to 7 for that schema. All failed applicable bounds can produce issues. Reordering object members can change which issue comes first. Reordering schema keyword members cannot. Once an issue limit is reached, further schema diagnostics stop, but syntax checking continues.

See the [API tests and example](../schema_test.go) and the [request corpus](../testdata/schema-requests.json). The [consumer comparison](benchmarks/consumer-validation.md) measures schema validation against two other libraries.

## Official test suite

Velo runs every required draft 2020-12 file of the [JSON Schema Test Suite](https://github.com/json-schema-org/JSON-Schema-Test-Suite/tree/89e83a74014617ffbe79a56d83d14d054cd11417/tests/draft2020-12) at commit `89e83a7`. The `optional` files are not included. A test passes when Velo compiles its schema and gives the expected result in all result modes. A test is rejected when Velo does not compile its schema. [`unsupported.json`](../testdata/json-schema-suite/unsupported.json) records the compile error of each rejected group. A compiled schema with a wrong result fails the tests.

| File | Tests | Passed | Rejected |
|---|---:|---:|---:|
| `additionalProperties.json` | 21 | 1 | 20 |
| `allOf.json` | 30 | 22 | 8 |
| `anchor.json` | 8 | 0 | 8 |
| `anyOf.json` | 18 | 18 | 0 |
| `boolean_schema.json` | 18 | 18 | 0 |
| `const.json` | 54 | 54 | 0 |
| `contains.json` | 21 | 0 | 21 |
| `content.json` | 18 | 0 | 18 |
| `default.json` | 7 | 7 | 0 |
| `defs.json` | 2 | 0 | 2 |
| `dependentRequired.json` | 20 | 0 | 20 |
| `dependentSchemas.json` | 20 | 0 | 20 |
| `dynamicRef.json` | 44 | 0 | 44 |
| `enum.json` | 53 | 53 | 0 |
| `exclusiveMaximum.json` | 4 | 4 | 0 |
| `exclusiveMinimum.json` | 4 | 4 | 0 |
| `format.json` | 133 | 0 | 133 |
| `if-then-else.json` | 30 | 0 | 30 |
| `infinite-loop-detection.json` | 2 | 0 | 2 |
| `items.json` | 29 | 12 | 17 |
| `maxContains.json` | 14 | 0 | 14 |
| `maxItems.json` | 6 | 6 | 0 |
| `maxLength.json` | 7 | 7 | 0 |
| `maxProperties.json` | 10 | 10 | 0 |
| `maximum.json` | 8 | 8 | 0 |
| `minContains.json` | 28 | 0 | 28 |
| `minItems.json` | 6 | 6 | 0 |
| `minLength.json` | 7 | 7 | 0 |
| `minProperties.json` | 10 | 10 | 0 |
| `minimum.json` | 11 | 11 | 0 |
| `multipleOf.json` | 11 | 0 | 11 |
| `not.json` | 40 | 38 | 2 |
| `oneOf.json` | 27 | 27 | 0 |
| `pattern.json` | 12 | 0 | 12 |
| `patternProperties.json` | 26 | 0 | 26 |
| `prefixItems.json` | 11 | 0 | 11 |
| `properties.json` | 28 | 20 | 8 |
| `propertyNames.json` | 22 | 0 | 22 |
| `ref.json` | 79 | 30 | 49 |
| `refRemote.json` | 31 | 0 | 31 |
| `required.json` | 18 | 18 | 0 |
| `type.json` | 80 | 80 | 0 |
| `unevaluatedItems.json` | 71 | 0 | 71 |
| `unevaluatedProperties.json` | 129 | 0 | 129 |
| `uniqueItems.json` | 69 | 0 | 69 |
| `vocabulary.json` | 5 | 0 | 5 |
| **Total** | 1302 | 471 | 831 |
