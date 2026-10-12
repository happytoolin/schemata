# Direct index byte stores trial

The PR #10 matrix ranks invalid complete interface diagnostics first at 138.2 ns. The fixed pair table trial did not improve this case and was reverted on branch feat/index-pair-table. Its evidence remains at commit 4cc1fb7. This branch starts from PR #10 at 925e75e.

Keep the existing 16-byte stack buffer and decimal fallback. Write the three single-digit index bytes directly into the final buffer. This removes the temporary three-byte array and its copy for paths that fit. Long fragments keep the old array and string join. The existing reference test now covers all 100 single-digit pairs.

Run all four modules through generation, normal tests, race checks, and vet. Check the importer and generated source. Run mode, map, time, and pair-path fuzzing before timing. Use sealed binaries for five alternating serial rounds at GOMAXPROCS=1. Measure complete interface and array diagnostics, greater-than rules, map controls, path fragment lengths, and nested indices through 1,024. Retain all initial samples and repeat any clear regression. Accept only with a measured target gain and covered contracts. Then refresh the full matrix.
