# External schema comparison

This test-only module compares Velo with Tekuri JSON Schema v6 and GoJSONSchema. The versions are pinned in `go.mod`. The root Velo module has no external dependencies.

Both external libraries receive values from the same strict `encoding/json/v2` decoder. A custom number decoder preserves `encoding/json.Number` for their APIs. GoJSONSchema uses `NewRawLoader`, so it does not encode and decode the value again.

`FuzzKeywordsWithTekuri` changes both a schema and an instance. Its seeds are the required and optional suite tests that Velo compiles. Velo compiles with `IgnoreUnknown`, because Tekuri also ignores unknown keywords. Each schema that Velo compiles must also compile with Tekuri, and both libraries must give the same acceptance. Both libraries load the remote documents of the suite from the same memory. Tekuri runs patterns with Go `regexp`, not with ECMA-262. The target therefore gives Tekuri only patterns in a subset where both dialects have the same meaning, and skips schemas with other patterns. It also skips schemas that name the format-assertion vocabulary. Velo applies a known vocabulary that a meta-schema lists with `false`, as the specification says, and Tekuri does not.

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

See [the comparison report](../../docs/benchmarks/consumer-validation.md) for workload definitions, equivalent issue handling, results, and limits. The adapters are specific to the fixtures. They are not public APIs.
