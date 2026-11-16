# Schemata

- Keep the runtime module dependency-free and use Go 1.27.1 or later. Test-only dependencies belong in `benchmarks/schema`.
- Prefer the standard library or the original library to a hand copy. A speed gain alone does not justify custom code.
- Read the public contracts in docs/json-schema.md and docs/json-schema-drafts.md before changing acceptance behavior.
- Edit the table generators in benchmarks/schema/cmd, then run `go generate ./...` in benchmarks/schema. Do not hand-edit generated files.
- Keep IsValid, Validate, and ValidateAll acceptance and first-error order consistent.
- An unsupported keyword must cause a compile error. Never silently skip an assertion.
- Run `sh scripts/check.sh` for behavior changes, and `sh scripts/fuzz.sh` when a keyword or parser path changes.
- Keep correctness/fuzz runs separate from timing.
- Keep raw benchmark logs, coverage profiles, and check logs out of git. Put the before and after results of a speed change in its pull request.
- Keep a speed change only if a repeat run confirms the gain and a request workload does not get slower.
- Do not add unsafe access, runtime reflection, or SIMD merely for expected speed. Require a measured workload and keep a portable path.
