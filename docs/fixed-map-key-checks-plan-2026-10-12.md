# Fixed map key Check trial

Start at PR #12, commit 1860215. The slowest complete diagnostic groups remain Keys, nested structs, and interfaces. The recent entry and cursor trials did not establish a gain without unresolved costs. Keys valid Check is also among the slowest matrix groups at 81.78 ns.

When the key rules contain exactly one eq rule, every entry must use that exact key. An empty map still passes dive. A map with more than one entry must fail. A singleton map can use one lookup for the parsed literal. Generate this path for Check only. Keep diagnostic traversal and first-error order. Parse equality literals with the shared helper used by ordinary eq and ne rules. A matching lookup proves the single supported key assertion.

Test nil and empty maps, correct and missing keys, bad values, extra entries, escaped strings, int, int64, duration and bool keys, key-only tags, and nested pointer values. Run all four modules through generation, tests, race tests, and vet. Run mode, map, time, and entry-order fuzzing before timing. Compare all 1,685 records against the accepted report. Keep runtime source unchanged.

Measure valid and invalid Keys Check with sealed binaries in five alternating serial rounds. If it shows a clear gain, measure struct, rule, map-size, value-size, and path controls. Keep every sample. Resolve control costs before a full matrix refresh. The prior rejected trial evidence stays on separate branches.
