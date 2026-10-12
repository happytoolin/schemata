# Fixed-key singleton map traversal

Start at PR #17, commit c71e2e8. Include the provisional offset-based cached-path matcher. Its compiler cost is 66 rather than 100. Its mixed timing ranges overlap. Only the reused map-key buffer has a separate small gain. Preserve the preliminary evidence.

For diagnostic traversal of a small-value map with one exact eq key rule, use a direct lookup when the map contains only that key. Other inputs use the existing sorted entry iterator. Keep Check, key-only maps, bool maps, large-value maps, key checks, value checks, order, and early stopping. Use one shared iterator helper. Do not duplicate generated validation bodies.

Root ordering and early-stop tests cover missing and matching hints, zero through 64 entries, signed and named keys, pointer values, and large copied values. Extend the existing map fuzzer to compare fixed-key iteration with sorted keys. Run all four module checks and fuzz checks. Generated changes must only select the iterator in Validate and AppendIssues. All captured records must remain unchanged.

Before timing, build sealed binaries with the same benchmark source. Include mixed map-key valid and invalid inputs, nested maps, fixed-key scalar rules, map-size controls, issue buffers, and value-copy layouts. Keep all slower results. Require a useful measured gain before updating the full matrix or creating a PR.
