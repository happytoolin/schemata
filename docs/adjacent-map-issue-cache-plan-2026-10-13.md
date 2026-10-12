# Adjacent map issue path cache

Start at PR #18, commit 5072dbd. The invalid map-key group remains the slowest full-matrix case at 97.36 ns. The separate profile attributes 13.32% cumulative CPU samples to path concatenation. Two generated key-failure branches account for 98.07% of sampled validation allocation space. Preserve the profile before timing.

The mixed group cycles through an empty-map error list and two identical key/value error lists. The empty case overwrites the first three saved paths. The adjacent slot can still hold the integer-key path. Reusing it can avoid one reconstruction. A simulation over four cycles finds four string-key misses in both variants and reduces integer-key misses from four to one.

For AppendIssues paths shared by key and value checks with one dynamic map key, try the adjacent unused slot after the current-slot miss. Require two spare slots, the exact full byte length, and the existing fragment match. Read a resliced view without changing the destination. Keep original concatenation on a miss. Leave the public CachedIssuePath contract, runtime source, Check, Validate, index paths, and multiple-key paths unchanged.

Add native prefix, capacity-zero/one/two/three, correct/wrong cache, escaped-byte, invalid-UTF-8, and positive-limit storage checks. Run generation, tests, race tests, vet, import checks, and fuzzing in all four modules. Keep all captured records unchanged. Build both timing binaries with the same updated test harness. Measure mixed invalid map keys, buffer cache misses, fresh/full storage, and path controls. Keep all costs. Update the full matrix only if the measured tradeoff is useful.
