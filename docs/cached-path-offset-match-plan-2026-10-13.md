# Cached path offset matching

Start at the accepted PR #17 runtime, commit c71e2e8. Keep the rejected map-pair trial and its evidence. The nested-map baseline profile attributes 9.69% cumulative samples to CachedIssuePath. The accepted matcher does not inline: compiler cost 100 exceeds budget 80.

Match path fragments at a byte offset. Check each fragment length against the remaining cached length before slicing. Compare every fragment and require full byte consumption. Preserve empty, missing-capacity, wrong-fragment, prefix, and changed-path behavior. Do not change the destination. The matcher needs no trimmed string result. Keep the same public helper and fallback behavior. Initial compiler cost is 66, within the inline budget.

Use existing path unit and arbitrary-byte fuzz tests. Run generation, tests, race tests, vet, importer checks, and fuzzing across all four modules before timing. Keep all generated source and 1,685 captured records unchanged. Reuse the sealed PR #17 benchmark binary. Measure nested-map and map-key mixed targets, buffer controls, and path boundary controls. Keep all slower results. Update the full matrix only if the trial is accepted.
