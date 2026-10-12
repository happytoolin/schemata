# Cached map key issue paths

Start at PR #16, commit 9406aba. The full matrix selects TestKeys invalid AllIssues at 113.1 ns. A separate four-second profile attributes 17.12% cumulative sampled time to path concatenation and 26.03% to map iterator Next. Profile samples select the work; they are not timing evidence.

Extend the existing CachedIssuePath generator route to paths with one or more dynamic map keys. Fill an existing per-entry path cache from the destination slot before concatenating. Check the destination only when that per-entry cache is empty. Keep the original concatenation on a miss. A destination without spare capacity skips the cache helper. Slice-index routes retain their source.

Preserve Check and Validate source, issue order, existing destination entries, and issue limits. Use generation for all output files. Test repeated maps, changed keys and values, wrong cached paths, caller prefixes, escaped keys, long keys, invalid UTF-8, and limits. Run generation, tests, race tests, and vet in all four modules. Keep all captured records identical. Run fuzz checks before timing.

Compare sealed binaries with the same benchmark harness. Measure TestKeys valid and invalid inputs and fresh, reused, wrong-cache, changing-key, prefix, and limit controls. Retain higher medians and repeat separate slower ranges. Update the full matrix after a measured gain. Commit and push the evidence. Continue with the next slowest case.
