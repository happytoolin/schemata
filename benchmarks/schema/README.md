# External schema comparison

This test-only module compares Velo with Tekuri JSON Schema v6 and GoJSONSchema. The versions are pinned in `go.mod`. The root Velo module has no external dependencies.

Both external libraries receive values from the same strict `encoding/json/v2` decoder. A custom number decoder preserves `encoding/json.Number` for their APIs. GoJSONSchema uses `NewRawLoader`, so it does not encode and decode the value again.

Run correctness checks from this directory:

```sh
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzEquivalentRequests$' -fuzztime=10s -parallel=4 .
```

After those checks finish, run timing from the repository root:

```sh
sh scripts/bench-schema-libraries.sh /tmp/velo-schema-libraries.txt
python3 scripts/bench-summary.py /tmp/velo-schema-libraries.txt
```

See [the comparison report](../../docs/consumer-validation.md) for workload definitions, equivalent issue handling, results, and limits. The adapters are specific to the fixtures. They are not public APIs.
