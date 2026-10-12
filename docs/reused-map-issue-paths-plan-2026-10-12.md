# Reused nested map issue paths trial

Start at PR #14, commit 8378d63. Its matrix ranks nested invalid complete diagnostics first at 134.9 ns. The same input constructs one 32-byte path on every call. A separate four-second CPU profile attributes 21.20% cumulative time to path concatenation. Rune counting is 2.65% flat time. Profile samples are not benchmark evidence.

The runtime helper ReuseIssuePath reads the next unused issue slot when the destination has capacity. It returns that stored path only when every escaped fragment matches the complete string. It does not change the destination. A fresh buffer or a different path uses ordinary string joining. Generated AppendIssues uses it only for paths with at least two dynamic map keys and no slice indices or lazy map-entry path cache. Check and Validate retain existing path code.

Test fresh and reused buffers, changed keys, caller prefixes, limits, escaping, invalid UTF-8, empty fragments, and untouched destination storage. Run all four module checks and fuzzing before timing. Add explicit fresh-buffer, wrong-cache, alternating-key, prefix, and limit controls. Seal the before binary with PR #14 generated source and the same new benchmark harness. Existing runtime functions retain their source. The new helper is unused by baseline generated code.

Measure nested valid and invalid complete diagnostics first with five alternating two-second rounds. Then measure the buffer controls and existing map, value-size, path, and struct controls if the target improves. Record cold-path costs. Update the full coverage and speed matrix only for an accepted candidate. Commit and push each completed result. Continue on the slowest measured case.
