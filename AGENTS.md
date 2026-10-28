# Velo

- Keep the runtime module dependency-free and use Go 1.27.1 or later. A check that needs another library belongs in the `ext` module.
- Prefer the standard library or the original library to a hand copy. A speed gain alone does not justify custom code.
- A tag with a go-playground name keeps go-playground's results. Give a stricter or different rule its own name.
- Read the public rule contracts in docs/rules.md and docs/json-schema.md before changing acceptance behavior.
- Edit internal/gen and model files, then run `go generate ./...`. Do not hand-edit generated files.
- Keep IsValid, Validate, and ValidateAll acceptance and first-error order consistent.
- Unsupported generation features must return an error. Never silently skip an assertion.
- Run `sh scripts/check.sh` for behavior changes, and `sh scripts/fuzz.sh` when a rule, parser, or generator path changes.
- Keep correctness/fuzz runs separate from timing.
- Keep raw benchmark logs, coverage profiles, and check logs out of git. Record each speed result as one row in docs/benchmarks/performance-log.md.
- Keep a speed change only if a repeat run confirms the gain and a request workload does not get slower.
- Do not add unsafe access, runtime reflection, or SIMD merely for expected speed. Require a measured workload and keep a portable path.
