# Fixed-key map pairs

The current full matrix selects invalid mixed `TestKeys` complete diagnostics at 88.89 ns. A separate four-second CPU profile assigns 26.81% cumulative time to iterator advance and 7.93% to iterator initialization. The allocation profile assigns the remaining validation allocation to string key error paths.

This trial extends the existing fixed-key entry helper to matching two-entry maps. A direct lookup obtains the expected value. Iteration stops at the other entry. Both values are yielded in ascending order, with the original early-stop contract. Missing hints and larger maps use the existing ordered helper. No generator or generated method is changed. This differs from the rejected generic pointer-selected pair trial, which changed how two already-collected entries were yielded.

Measure mixed map-key diagnostics first. Retain valid, missing-hint, issue-limit, changing-key, size, nested-map, and large-value controls. Reject an unsupported timing claim. Preserve complete captured results and first-error order. Correctness and fuzz runs precede timing.
