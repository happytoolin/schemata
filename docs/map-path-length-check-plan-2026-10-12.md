# Map path cache length check

Start at PR #16, commit 9406aba, with the same sealed baseline and current benchmark harness. Preserve trial 3dc9200 and its report. The trial improves mixed TestKeys diagnostics 1.135× with separate ranges. Its alternating fallback case initially costs 8.7% with separate ranges and repeats a 5.5% higher median with overlapping ranges. The two paths have different lengths and cannot reuse each other.

Add a byte-length guard before single-key cache probes. Compute static literal bytes in the shared pointer-expression analysis. Combine them with the escaped or formatted key length. Call CachedIssuePath only when the next unused destination path has that length. Its existing fragment checks still verify every byte. Keep original concatenation on a miss. Leave multi-key and paired-index cache generation unchanged.

Repeat generation, tests, race tests, vet, importer checks, and fuzzing in all four modules before timing. Keep all captured records and Check/Validate source identical. Measure the target, fallback case, and all eight map buffer controls first. Resolve costs before broader controls and a canonical matrix update.
