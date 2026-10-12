# Displaced map issue path cache

Refine candidate d1ebc40 against PR #18, commit 5072dbd. Keep the initial 348-pair evidence. It has a clear invalid mixed map-key gain and reduces reported bytes from 13 to 8. Changed-key buffer medians rise in both overlapping runs. Six source-identical Check controls, one Validate control, and one empty-map AllIssues control have separate slower ranges. Keep these costs and repeat them in the final comparison.

Only probe the adjacent saved path when the current slot has a different full byte length. This selects displaced paths and skips same-length text misses. Retain the capacity and adjacent-length checks, exact fragment match, original concatenation fallback, single dynamic map key, and shared per-entry path constraints. No runtime or public helper change is needed.

Run the same four-module generation, tests, race checks, vet, importer, and fuzz checks. Use the same native test source and sealed baseline binary from the first trial. Rebuild only the changed candidate after correctness. Keep captured records and Check and Validate method source identical to PR #18. Measure the mixed target, changed keys, all buffer modes, and prior controls separately from correctness. Preserve all initial and final costs. Update the full matrix only after the final tradeoff is measured.
