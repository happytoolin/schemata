# Single-key path matching

The accepted full matrix selects invalid mixed map-key diagnostics at 91.04 ns. A separate CPU profile assigns 4.32% cumulative time to CachedIssuePath. Map iteration remains the largest code cost; previous pair lookup trials are rejected because valid cases slow by about 24%.

This trial matches an escaped map key and its prefix directly. The generator selects the new helper only for one dynamic key and two fragments. The adjacent saved-path probe uses the same selected helper. Other shapes retain their current helper. Cache misses retain the generated concatenation. Map traversal, acceptance, and issue order are unchanged.

Use the accepted PR #20 binary as the before binary. The benchmark test code remains unchanged. All four module checks and six fuzz runs must pass before timing. Compare complete captured records, Check/Validate source, cache misses, changing keys, issue limits, mixed structs, nested maps, map sizes, and value copies. Preserve all higher medians and reject unsupported speed claims.
