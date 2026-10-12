# Nested path cache with original fallback

Start at PR #14, commit 8378d63. The join-based trial 64797dd saves an allocation on matching paths but has higher fresh-buffer and wrong-cache medians. Its samples and checks remain in the repository.

Keep path reuse. CachedIssuePath only returns a complete matching path from the next unused destination slot. It returns empty on a miss and never changes the destination. Generated AppendIssues first escapes each dynamic key once. It checks the old slot only when capacity is available. A miss uses the original string concatenation. Adjacent literals form one fragment. Check and Validate retain their source. Eligibility stays limited to two or more dynamic map keys, with no slice indices or existing map-entry path cache.

Repeat all four module checks and fuzzing because source changed. Verify the same 1,685 records and all 1,204 native Check and Validate bodies. Measure nested valid and invalid diagnostics and seven destination-buffer controls against the same sealed PR #14 baseline. Correctness finishes before timing. Resolve fresh-buffer and wrong-key costs before broad controls or a matrix update. Keep source and binary hashes for every run.
