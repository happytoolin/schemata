# go-playground/validator comparison

This is an optional test and benchmark module. It pins go-playground/validator v10.30.5 without adding dependencies to Velo's runtime module. The local `replace` directive uses the Velo checkout two directories above.

From this directory:

```sh
go mod download
go test ./...
go test -race ./...
go vet ./...
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzSharedChecks$' -fuzztime=15s -parallel=4 .
```

When correctness work finishes, run timing from the repository root:

```sh
sh scripts/bench-validator.sh /tmp/velo-validator-bench.txt
python3 scripts/bench-summary.py /tmp/velo-validator-bench.txt
```

Both libraries use the same tagged [models](../../examples/rules/models.go) and [JSON corpus](../../testdata/validator-requests.json). Tests require identical complete issue lists. The benchmark compares warmed validators, reused issue buffers, and strict decoding for full requests. Raw go-playground errors are measured separately from conversion to Velo-shaped issues.

See the [results, method, differences, and limits](../../docs/validator-comparison.md). Root `go test ./...` does not enter this nested module; run its checks explicitly.
