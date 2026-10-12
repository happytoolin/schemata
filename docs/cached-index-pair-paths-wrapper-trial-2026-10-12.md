# Paired index wrapper trial

Candidate 1ae0ef8 starts at PR #15, commit c3f6700. Interface complete diagnostics improves from 120.9 to 44.44 ns, or 2.720×, with separate ranges. Its six allocations and 96 bytes fall to zero. Valid ranges overlap. Reused-buffer, prefix, and positive-limit controls improve. Fresh, wrong-cache, changed-index, and full-capacity medians are higher with overlapping ranges. The changed-index input changes every issue path.

The 44 boundary pairs confirm allocation gains below index 10. Index 10 complete diagnostics has a separate slower range initially and in the two-second repeat. The repeat is 41.59 to 43.04 ns, a 3.5% cost. The unchanged Check control at index 100 has overlapping repeat ranges, 39.94 to 40.07 ns. Revise generated routing to call the original formatter directly for larger indices and fresh destinations. Keep these 56 pairs and 560 samples. Do not update the main matrix for this version.

All four module checks and fuzzing pass. All 1,685 case records, 1,204 native Check and Validate bodies, and existing path functions are unchanged. Runtime coverage is 730/747 statements. The six new helper statements are covered.

[Target samples](bench-cached-index-pair-paths-focus-2026-10-12.txt), [buffer controls](bench-cached-index-pair-paths-buffers-2026-10-12.txt), [boundaries](bench-cached-index-pair-paths-boundaries-2026-10-12.txt), [index 10 repeat](bench-cached-index-pair-paths-ten-repeat-2026-10-12.txt), [Check repeat](bench-cached-index-pair-paths-check-repeat-2026-10-12.txt), [checks](cached-index-pair-paths-checks-2026-10-12.txt), [case evidence](cached-index-pair-paths-case-evidence-2026-10-12.json).
