# Small map value lookup trial

The current matrix puts invalid complete nested map diagnostics first at 154.6 ns per call. Invalid complete Keys is 151.9 ns. PR #7 is ready at `ed1a0d5`, with all CI checks passing.

A separate four-second profile of the nested case uses the sealed final-code paired binary. Its hash matches the paired environment. All full-matrix source hashes match the current files. No timing run was active during profiling.

The [profile](small-map-values-nested-profile-before-2026-10-12.txt) reports iterator next at 15.59% cumulative, initialization at 7.26%, string concatenation at 12.10%, and map lookup functions at 7.26% and 8.33%. These cumulative values overlap and must not be added. System calls account for 33.34%. This profile selects work; it does not prove a speed gain.

The next trial will retain values while collecting keys for maps with at most two entries. It will sort the keys and values together. Larger maps will keep the current key collection, sort, and lookup path. Key checks and value checks will keep the same order and limits. The implementation must keep one validation body and test large-value copies as a control. Candidate `0dcfd34` implements this trial. The [control results](small-map-values-trial-2026-10-12.md) reject it because of large-value copy costs. The next trial will yield ordered keys and keep value loads in the generated body.

Measure the two slowest complete cases first. Keep all imported records, first-error order, and mode parity checks. Measure sizes 0, 1, 2, 3, 8, 9, 64, and 1,024, plus long and escaped keys. Reject the trial if target gains are unclear or controls show a material cost.
