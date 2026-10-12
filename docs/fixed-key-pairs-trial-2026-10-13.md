# Fixed-key map pair trials

Decision: reject both trial implementations. Restore the accepted fixed-key singleton helper from `5f9050d`. Keep the additional ordering, large-value, missing-hint, and early-stop fixture cases. The canonical [coverage and speed matrix](upstream-matrix.md) remains the completed PR #19 measurement.

| Trial | Case | Before ns | Before range | After ns | After range | Decision |
| --- | --- | ---: | --- | ---: | --- | --- |
| Combined dispatch `da1e037` | Invalid mixed maps | 93.40 | 92.81–93.89 | 87.29 | 85.58–89.76 | Separate faster ranges |
| Combined dispatch `da1e037` | Valid mixed maps | 14.86 | 14.53–14.90 | 18.32 | 18.14–19.16 | Separate slower ranges |
| Separate singleton `d92e4b5` | Invalid mixed maps | 92.89 | 92.05–93.40 | 88.29 | 86.04–91.76 | Separate faster ranges |
| Separate singleton `d92e4b5` | Valid mixed maps | 14.73 | 14.62–14.94 | 18.23 | 17.99–18.48 | Separate slower ranges |

Each run uses five alternating serial rounds and two-second samples, with `GOMAXPROCS=1`. The before binary is identical in both runs and matches the accepted displaced-cache source. Both after binaries pass all four modules' generation, tests, race checks, vet, importer checks, and six fuzz runs. All 1,685 captured records and every generated method remain unchanged. Trial coverage is 749/766 statements, with the same 17 uncovered statements. The additional 11 statements are removed by the revert.

Invalid inputs continue to report eight bytes and zero rounded allocations per operation. Some invalid calls still allocate. Valid inputs report zero bytes and allocations. The repeated valid-case cost is about 24%; preserving the singleton branch does not remove it. No cause is established for that cost. The mixed invalid improvement is about 5–7%, which does not justify the valid-case cost. No broader speed claim is made.

Initial evidence: [samples](bench-fixed-key-pairs-focus-2026-10-13.txt), [medians](bench-fixed-key-pairs-focus-2026-10-13.json), [environment](bench-fixed-key-pairs-focus-2026-10-13.environment.json), [checks](fixed-key-pairs-checks-2026-10-13.txt), [case proof](fixed-key-pairs-case-evidence-2026-10-13.json). Refined evidence: [samples](bench-fixed-key-pairs-separate-focus-2026-10-13.txt), [medians](bench-fixed-key-pairs-separate-focus-2026-10-13.json), [environment](bench-fixed-key-pairs-separate-focus-2026-10-13.environment.json), [checks](fixed-key-pairs-separate-checks-2026-10-13.txt), [case proof](fixed-key-pairs-separate-case-evidence-2026-10-13.json).

The current full matrix puts nested invalid complete diagnostics next at 86.90 ns. Profile that case after restoring and checking the accepted runtime source.
