# Fixed map key-only diagnostics trial

Start at ready PR #13, commit 3cde7c4. The full matrix ranks Keys invalid complete diagnostics first at 129.7 ns, then nested diagnostics at 126.5 ns. Its invalid inputs include a valid singleton key-only map. The fixed-key Check gain does not change diagnostic traversal.

For an exact eq key rule with no scalar or container value assertions, a matching singleton map has no key issue. Use one lookup to prove that case and skip traversal. Empty maps also have no dive issue. More than one entry and a missing singleton key keep the existing sorted traversal and diagnostics. Struct values still use their own tags and do not use this shortcut. Check keeps its accepted lookup implementation. Runtime source stays unchanged.

Move the eq/ne argument check into the shared literal parser so both generation paths use the same validation. Keep errors for missing arguments. Test scalar, slice, map, interface and struct values; nil and empty maps; missing and extra keys; nested required issues; and first-error order. Run generation, tests, race tests, and vet in all four modules. Run mode, map, time, and entry-order fuzzing before timing. Compare all 1,685 records.

Measure Keys valid and invalid complete diagnostics first with sealed binaries and five alternating serial rounds. If it shows a clear gain, measure Check controls, map and value sizes, individual key cases, and path inputs. Keep every sample. Resolve control costs before updating the full matrix. Commit and push the measured result. Continue on the slowest remaining group.
