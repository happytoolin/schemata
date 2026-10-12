# Nested path join trial

Candidate 64797dd starts at PR #14, commit 8378d63. It reuses a complete path from the next destination slot when every escaped fragment matches. Its fallback uses strings.Join. Nine paired groups have five samples per binary.

Nested invalid complete diagnostics improves from 122.7 to 94.56 ns, or 1.298×, with separate ranges. Its 32-byte allocation falls to zero. Valid medians are 67.96 and 67.77 ns, with overlapping ranges. Reused-buffer, prefix, and positive-limit controls improve with separate ranges.

Fresh-buffer median rises from 136.6 to 181.6 ns, a 32.9% cost, with overlapping ranges. Wrong-cache rises from 127.7 to 159 ns, a 24.5% cost with separate ranges. Alternating keys rises from 130.7 to 160.5 ns, a 22.8% cost with overlapping ranges. Allocation counts on these paths are unchanged. Keep every sample. Revise the fallback to retain the original concatenation and measure again. Do not update the main matrix or open a PR for this version.

Generation, tests, race tests, and vet pass in all four modules. All 1,685 captured records are unchanged. All 1,204 native Check and Validate methods and existing path helpers are source-identical. New runtime helper statements are covered, 724/741 overall. Mode, map, time, ordered-entry, and path-cache fuzzing pass.

[Target samples](bench-reused-map-issue-paths-focus-2026-10-12.txt), [target medians](bench-reused-map-issue-paths-focus-2026-10-12.json), [buffer samples](bench-reused-map-issue-paths-buffers-2026-10-12.txt), [buffer medians](bench-reused-map-issue-paths-buffers-2026-10-12.json), [paired details](reused-map-issue-paths-join-trial-2026-10-12.json), [checks](reused-map-issue-paths-checks-2026-10-12.txt), [case evidence](reused-map-issue-paths-case-evidence-2026-10-12.json).
