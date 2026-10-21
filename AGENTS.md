# Velo

- Keep the runtime dependency-free and use Go 1.27.1 or later.
- Read the public rule contracts in README.md before changing acceptance behavior.
- Edit internal/gen and model files, then run `go generate ./...`. Do not hand-edit generated files.
- Keep Check, Validate, and AppendIssues acceptance and first-error order consistent.
- Unsupported generation features must return an error. Never silently skip an assertion.
- Run `go test ./...`, `go test -race ./...`, and `go vet ./...` for behavior changes.
- Keep correctness/fuzz runs separate from timing. Record new benchmarks separately from docs/research.
- Keep raw benchmark logs, coverage profiles, and check logs out of git. Record each speed result as one row in docs/performance-log.md.
- Keep a speed change only if a repeat run confirms the gain and a request workload does not get slower.
- Do not add unsafe access, runtime reflection, or SIMD merely for expected speed. Require a measured workload and keep a portable path.
