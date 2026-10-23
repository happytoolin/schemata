# JSON Schema

`velo.Compile` accepts a defined subset of JSON Schema 2020-12. This page lists the supported keywords, references, number handling, and issue order. Compilation rejects every keyword outside this subset.

## Supported subset

Velo supports the following subset of JSON Schema 2020-12. Unsupported keywords cause a compile error.

| Keyword | Supported behavior |
|---|---|
| `$defs` | Named schemas for reuse. Every definition is checked at compile time, including unused definitions. |
| `$ref` | Local JSON Pointer fragments such as `#/$defs/address`, including percent escapes. References can target the root, `$defs`, `properties`, or `items` schema locations. Sibling assertions also apply. |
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
| `enum` | Scalar alternatives: string, number, boolean, or null. Exact numeric equality. An empty enum rejects everything. |

Length and count bounds must be nonnegative mathematical integers. Decimal spellings such as `2.0` are allowed. Keywords apply only to their matching instance type. For example, `minimum` alone does not reject a string; add `type` to require a number. There is no coercion, default insertion, string normalization, or implicit nonempty constraint. Contradictory bounds compile and reject values of the affected type.

The compiler accepts these annotations: `$comment`, `title`, `description`, `default`, `examples`, `deprecated`, `readOnly`, and `writeOnly`. They do not change acceptance. `$schema`, when present, must be `https://json-schema.org/draft/2020-12/schema`.

**Every other keyword causes a compile error**, including unknown extension names and misspelled keywords. This includes `$id`, `$anchor`, `$dynamicRef`, composition and conditional rules, regex, `format`, `multipleOf`, `uniqueItems`, tuple arrays, and unevaluated-member rules. Schema-valued `additionalProperties` and object/array enum alternatives also cause compile errors. Unsupported assertions are rejected even below `items` or an optional property. The native format predicates have different contracts and are not substituted for JSON Schema formats.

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

References never read files or use the network. Remote references, named anchors, missing targets, and targets outside supported schema locations cause a compile error. Recursive data schemas are supported through `properties` and `items`. A cycle made only of `$ref` edges is rejected because it does not advance into a child instance. Reference chains are limited to 256 edges.

Reference assertions run before sibling assertions. Each schema keeps its own `additionalProperties` scope. Definitions do not declare properties. When a reference has assertion siblings, validation reads that value for each schema; it does not merge their rules. This can add work for large nested values. References with no assertion siblings use the normal streaming path.

## Exact numbers and strict input

The standard `encoding/json/jsontext` parser checks syntax, duplicate decoded member names, UTF-8, and Unicode escapes. The entire body must contain exactly one JSON value. Unknown property values and the tail after a schema failure still receive strict syntax checks. Unpaired surrogate escapes are rejected.

Numbers never pass through `float64`. Velo compares normalized decimal digits and exponents. `18`, `18.0`, and `1.8e1` are the same integer. `9007199254740993` stays distinct from `9007199254740992`. Large exponents use `math/big.Int` for the exponent alone; Velo does not allocate a power of ten. Negative zero equals zero. Number precision and exponent magnitude have no fixed numeric limit.

The parser allows at most 10,000 nested containers. Compilation allows 256 nested subschemas below the root. There is no byte-size limit in this API. Callers must bound request and schema sizes at their input boundary. Memory and CPU use still grow with input size; an issue limit is not an input-work limit.

## Issues and order

`ValidateJSON` returns a `velo.Issue` or nil. `AppendIssues` preserves existing entries. Its limit counts only new issues; zero means unlimited and a negative value returns the destination unchanged without reading the body. All modes have the same acceptance and first-error order.

Paths are JSON Pointers. Rules use the schema keyword, such as `type`, `minimum`, or `required`. A boolean false schema uses `false`. Syntax errors produce one `json` issue at the parser's path and replace this call's schema issues. Existing caller entries remain. Issues contain no rejected values and remain valid after later calls.

The traversal order is fixed:

1. Apply `$ref`, if present, then check the sibling boolean schema or `type`. A type failure stops the remaining rules within that schema. Reference siblings remain independent.
2. Check `enum`, then scalar bounds in keyword name order.
3. Visit object members in input order, or array items in index order. An undeclared member of a closed object reports `additionalProperties` at the member path.
4. Report missing properties in `required` array order, at the missing member path.
5. Check container bounds in keyword name order.

All failed applicable bounds can produce issues. Reordering object members can change which issue comes first. Reordering schema keyword members cannot. Once an issue limit is reached, further schema diagnostics stop, but syntax checking continues.

See the [API tests and example](../schema_test.go) and the [request corpus](../testdata/schema-requests.json). The [consumer comparison](benchmarks/consumer-validation.md) measures schema validation against two other libraries.

