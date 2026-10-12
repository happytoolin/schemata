# Pointer-selected map pair yields

Use the runtime and benchmark source from PR #17, commit c71e2e8. Preserve the rejected saved-first-entry trial and its rollback. That trial did not establish a mixed-case gain. Earlier pointer-order and indexed-read trials also did not establish a target gain.

Keep the existing two-entry collection array and one map iteration. Select the two entries through local pointers. Swap the pointers when needed, then yield both entries directly. This combines removal of whole-value swaps and the yield loop. Preserve the first consumer stop. Other sizes and bool maps retain their source. Use existing ordering, pointer-value, named-key, stop, and fuzz tests.

Run generation, tests, race tests, vet, importer checks, and fuzzing in all four modules before timing. Keep all generated files and captured records identical. Reuse the sealed PR #17 native binary because its benchmark harness remains unchanged. Measure mixed TestKeys valid and invalid inputs, then buffer controls. Retain the change only with measured gains. Keep all costs.
