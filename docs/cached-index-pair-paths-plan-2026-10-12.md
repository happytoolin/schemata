# Reused paired index paths trial

Start at ready PR #15, commit c3f6700. Its full matrix ranks interface complete diagnostics first at 128.4 ns with six allocations and 96 bytes per call. A separate profile attributes 21.09% cumulative samples to PointerIndexPair. The profiled process also has many syscall samples. Profiles select work and do not prove speed.

Reuse a complete matching path from the next unused destination slot when both indices have one digit. Check the stored length, digits, separator, prefix, and suffix. Keep the existing PointerIndexPair formatter as the fallback for fresh buffers, changed paths, and larger or negative indices. Do not change the destination. Generated AppendIssues uses this helper only where the existing paired-index formatter already applies. Check and Validate keep their source. The accepted nested map cache stays unchanged.

Test reused and fresh destinations, caller prefixes, capacity bounds, changed indices, issue limits, escaped and invalid UTF-8 fragments, negative and large indices, and untouched storage. Run all four module checks and mode/map/time/order/cache fuzzing before timing. Keep all 1,685 case records identical. Seal the before binary with PR #15 generated source and the same new buffer benchmark harness. Existing runtime functions retain source.

Measure the slowest interface valid and invalid diagnostics with five alternating two-second rounds. Then measure eight destination controls and the existing nested index boundary benchmarks. Resolve cold-path and large-index costs before broader controls and a matrix update. Commit and push measured work. Continue on the slowest recorded case.
