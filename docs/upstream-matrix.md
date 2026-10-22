# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **2540 cases across 122 upstream tag names** from 179 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1041 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 355 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 795 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 349 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**2518 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

## Feature progress

Added counts compare stable case IDs with the previous saved report. Original calls are Var/VarWithValue or complete Struct calls. Field/rule projections stay separate.

| Stage | Runnable | Var / struct / field / rule | Added | Added original calls | Added complete structs |
|---|---:|---|---:|---:|---:|
| Expanded capture baseline | 680 | 242 / 78 / 177 / 183 | 0 | 0 | 0 |
| Duration support | 882 | 292 / 130 / 229 / 231 | 202 | 102 | 52 |
| Omission controls | 1080 | 302 / 177 / 370 / 231 | 198 | 57 | 47 |
| Conditional rules | 1312 | 302 / 215 / 560 / 235 | 232 | 38 | 38 |
| Map support | 1532 | 325 / 273 / 665 / 269 | 220 | 81 | 58 |
| Time support | 1685 | 346 / 302 / 715 / 322 | 153 | 50 | 29 |
| Speed work and cleanup | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Field types | 1804 | 376 / 323 / 757 / 348 | 119 | 51 | 21 |
| Fixed arrays | 1825 | 382 / 328 / 767 / 348 | 21 | 11 | 5 |
| Enum rules | 1897 | 454 / 328 / 767 / 348 | 72 | 72 | 0 |
| Format rules | 2342 | 851 / 351 / 791 / 349 | 445 | 420 | 23 |
| Text and encoding rules | 2540 | 1041 / 355 / 795 / 349 | 198 | 194 | 4 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Cross-struct sibling checks | 181 | 93 | 42 | 88 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |
| OR assertions | 35 | 12 | 5 | 23 | 4 |
| mongodb_connection_string | 23 | 23 | 0 | 0 | 1 |
| validateFn | 22 | 10 | 10 | 12 | 1 |
| btc_addr_bech32 | 20 | 20 | 0 | 0 | 1 |

## Method

The capture command reads the upstream module from the Go module cache. The manifest and go.sum pin the module version and module checksum. The capture command copies the module to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 29.91 | 1016.00 | 33.97× | 1 / 19 |
| dive/valid | 4.28 | 568.00 | 132.71× | 0 / 11 |
| empty | 2.73 | 49.96 | 18.31× | 0 / 0 |
| integer_bounds/high | 3.30 | 517.40 | 156.93× | 0 / 8 |
| integer_bounds/low | 3.12 | 424.20 | 135.96× | 0 / 8 |
| integer_bounds/valid | 2.68 | 138.10 | 51.47× | 0 / 1 |
| length/invalid | 4.96 | 473.70 | 95.58× | 0 / 8 |
| length/valid | 6.94 | 120.80 | 17.41× | 0 / 1 |
| multiple_rules/valid | 7.94 | 225.30 | 28.36× | 0 / 1 |
| nested/invalid | 5.06 | 1282.00 | 253.16× | 0 / 21 |
| nested/nil | 3.21 | 391.00 | 122.00× | 0 / 6 |
| nested/valid | 2.92 | 454.90 | 155.89× | 0 / 8 |
| required_pointers/nil | 5.29 | 1085.00 | 205.30× | 0 / 16 |
| required_pointers/zero | 2.90 | 334.90 | 115.56× | 0 / 6 |
| required_slice/nil | 3.02 | 459.10 | 151.87× | 0 / 8 |
| required_slice/valid | 2.73 | 114.20 | 41.89× | 0 / 1 |
| required_values/invalid | 5.43 | 1276.00 | 235.08× | 0 / 22 |
| required_values/valid | 4.03 | 239.20 | 59.40× | 0 / 3 |
| siblings/invalid | 2.99 | 569.20 | 190.50× | 0 / 11 |
| siblings/valid | 2.55 | 237.60 | 93.32× | 0 / 4 |
| slice_bounds/empty | 3.62 | 451.70 | 124.95× | 0 / 8 |
| slice_bounds/long | 3.22 | 526.90 | 163.58× | 0 / 8 |
| slice_bounds/valid | 2.60 | 152.20 | 58.61× | 0 / 1 |
| string_bounds/empty | 4.96 | 500.40 | 100.85× | 0 / 8 |
| string_bounds/long | 7.57 | 472.90 | 62.51× | 0 / 8 |
| string_bounds/valid | 6.32 | 140.60 | 22.26× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.46 | 706.80 | 74.72× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.23 | 468.50 | 64.80× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 8.27 | 205.40 | 24.85× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 6.69 | 213.50 | 31.92× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 121.60 | 4323.00 | 35.55× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 7.55 | 3241.00 | 429.04× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 42.49 | 1383.00 | 32.55× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.02 | 988.60 | 140.89× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 10.37 | 573.90 | 55.34× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.75 | 367.10 | 54.34× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.93 | 102.90 | 11.52× | 0 / 1 |
| TestBoolEqual/valid/Check | 7.15 | 104.50 | 14.61× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 12.24 | 595.50 | 48.65× | 0 / 12 |
| TestChangeTag/invalid/Check | 8.65 | 392.20 | 45.32× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 11.52 | 151.80 | 13.18× | 0 / 1 |
| TestChangeTag/valid/Check | 9.63 | 138.90 | 14.43× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 37.49 | 757.80 | 20.21× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 35.18 | 501.50 | 14.26× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 22.55 | 248.00 | 11.00× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 20.79 | 231.70 | 11.14× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 13.47 | 761.40 | 56.53× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 10.82 | 526.90 | 48.70× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 11.60 | 228.70 | 19.72× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 10.92 | 221.80 | 20.31× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 11.80 | 764.90 | 64.82× | 0 / 14 |
| TestContainsValidation/invalid/Check | 10.81 | 499.50 | 46.21× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 11.32 | 222.10 | 19.62× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.70 | 221.20 | 20.67× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 11.20 | 1124.00 | 100.36× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.21 | 895.20 | 97.17× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 11.51 | 592.00 | 51.43× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 8.55 | 570.80 | 66.78× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.12 | 1086.00 | 97.66× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 9.03 | 873.20 | 96.72× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 10.07 | 603.50 | 59.93× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 8.23 | 558.00 | 67.81× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 11.68 | 2122.00 | 181.68× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.72 | 1126.00 | 145.85× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.22 | 90.37 | 10.99× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 7.16 | 84.98 | 11.86× | 0 / 0 |
| TestDurationType/valid/AllIssues | 8.47 | 161.40 | 19.05× | 0 / 1 |
| TestDurationType/valid/Check | 7.52 | 167.80 | 22.32× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 8.96 | 650.10 | 72.58× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 7.64 | 496.40 | 64.98× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 9.16 | 217.90 | 23.78× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 8.88 | 212.50 | 23.92× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 10.47 | 792.10 | 75.65× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 7.20 | 493.40 | 68.53× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 10.37 | 225.80 | 21.77× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.84 | 212.10 | 27.04× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 11.66 | 1153.00 | 98.89× | 0 / 16 |
| TestExcludedIf/invalid/Check | 7.48 | 799.70 | 106.85× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 8.51 | 481.20 | 56.52× | 0 / 5 |
| TestExcludedIf/valid/Check | 7.56 | 467.00 | 61.78× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 10.97 | 953.60 | 86.93× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.48 | 695.20 | 92.90× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 9.38 | 441.20 | 47.04× | 0 / 4 |
| TestExcludedUnless/valid/Check | 8.72 | 400.80 | 45.97× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 17.02 | 5836.00 | 342.89× | 0 / 64 |
| TestExcludedWith/invalid/Check | 7.12 | 5186.00 | 728.78× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 10.12 | 3226.00 | 318.77× | 0 / 30 |
| TestExcludedWith/valid/Check | 7.16 | 3368.00 | 470.26× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 15.28 | 7012.00 | 458.90× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.65 | 6736.00 | 880.87× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 9.38 | 3420.00 | 364.45× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 7.91 | 3590.00 | 453.80× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 16.33 | 5784.00 | 354.19× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.30 | 5702.00 | 780.88× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 10.30 | 2844.00 | 276.12× | 0 / 29 |
| TestExcludedWithout/valid/Check | 8.20 | 3221.00 | 392.61× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 18.24 | 7411.00 | 406.30× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.45 | 6750.00 | 905.68× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 10.57 | 3502.00 | 331.32× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 7.37 | 3382.00 | 458.76× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 22.59 | 867.00 | 38.38× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 20.12 | 533.20 | 26.50× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 33.46 | 217.70 | 6.51× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 33.91 | 229.50 | 6.77× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 12.53 | 820.00 | 65.44× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 10.67 | 476.80 | 44.69× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 12.79 | 229.60 | 17.95× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 10.39 | 197.90 | 19.05× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 12.42 | 777.40 | 62.59× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 10.43 | 518.60 | 49.72× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 11.43 | 219.80 | 19.23× | 0 / 3 |
| TestExcludesValidation/valid/Check | 10.41 | 228.80 | 21.98× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 10.27 | 673.60 | 65.59× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.48 | 344.80 | 46.09× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 8.91 | 119.80 | 13.44× | 0 / 2 |
| TestExistsValidation/valid/Check | 8.62 | 128.40 | 14.90× | 0 / 2 |
| TestGtField/invalid/AllIssues | 23.67 | 1015.00 | 42.88× | 0 / 16 |
| TestGtField/invalid/Check | 19.51 | 704.30 | 36.10× | 0 / 11 |
| TestGtField/valid/AllIssues | 21.71 | 396.00 | 18.24× | 0 / 4 |
| TestGtField/valid/Check | 19.27 | 375.20 | 19.47× | 0 / 4 |
| TestGteField/invalid/AllIssues | 25.62 | 988.30 | 38.58× | 0 / 16 |
| TestGteField/invalid/Check | 22.62 | 696.20 | 30.78× | 0 / 11 |
| TestGteField/valid/AllIssues | 19.92 | 408.50 | 20.51× | 0 / 4 |
| TestGteField/valid/Check | 18.09 | 376.90 | 20.83× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 94.88 | 2901.00 | 30.58× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 7.74 | 1827.00 | 236.08× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 8.66 | 236.90 | 27.36× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 6.97 | 230.20 | 33.00× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 10.25 | 909.40 | 88.72× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.41 | 705.50 | 83.91× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.82 | 327.50 | 33.36× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.35 | 322.20 | 38.61× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 10.62 | 736.30 | 69.33× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 8.40 | 432.00 | 51.42× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 9.38 | 126.80 | 13.52× | 0 / 1 |
| TestIsEqValidation/valid/Check | 7.45 | 121.30 | 16.28× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 19.89 | 712.60 | 35.83× | 0 / 12 |
| TestIsGt/invalid/Check | 20.06 | 506.50 | 25.25× | 0 / 7 |
| TestIsGt/valid/AllIssues | 20.32 | 196.70 | 9.68× | 0 / 1 |
| TestIsGt/valid/Check | 19.19 | 173.10 | 9.02× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 28.61 | 892.40 | 31.19× | 0 / 12 |
| TestIsGte/invalid/Check | 27.65 | 618.80 | 22.38× | 0 / 7 |
| TestIsGte/valid/AllIssues | 19.11 | 182.10 | 9.53× | 0 / 1 |
| TestIsGte/valid/Check | 18.09 | 200.60 | 11.09× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 21.08 | 849.80 | 40.31× | 0 / 12 |
| TestIsLt/invalid/Check | 23.04 | 521.30 | 22.63× | 0 / 7 |
| TestIsLt/valid/AllIssues | 21.60 | 203.70 | 9.43× | 0 / 1 |
| TestIsLt/valid/Check | 20.51 | 184.60 | 9.00× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 30.19 | 780.00 | 25.84× | 0 / 12 |
| TestIsLte/invalid/Check | 27.05 | 464.50 | 17.17× | 0 / 7 |
| TestIsLte/valid/AllIssues | 17.94 | 166.60 | 9.29× | 0 / 1 |
| TestIsLte/valid/Check | 18.68 | 184.70 | 9.89× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 11.96 | 914.00 | 76.42× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.43 | 686.70 | 81.50× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 10.62 | 314.20 | 29.59× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 7.98 | 299.80 | 37.56× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 9.26 | 779.60 | 84.23× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 7.72 | 468.20 | 60.63× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 9.32 | 142.70 | 15.31× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.33 | 123.90 | 16.91× | 0 / 1 |
| TestKeys/invalid/AllIssues | 194.10 | 3052.00 | 15.72× | 1 / 38 |
| TestKeys/invalid/Check | 30.52 | 2725.00 | 89.29× | 0 / 37 |
| TestKeys/valid/AllIssues | 107.40 | 1787.00 | 16.64× | 0 / 22 |
| TestKeys/valid/Check | 114.30 | 1578.00 | 13.81× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 11.76 | 721.80 | 61.38× | 0 / 12 |
| TestLenValidation/invalid/Check | 8.16 | 436.80 | 53.56× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 9.47 | 136.80 | 14.45× | 0 / 1 |
| TestLenValidation/valid/Check | 7.36 | 124.50 | 16.93× | 0 / 1 |
| TestLookup/valid/AllIssues | 8.25 | 587.10 | 71.17× | 0 / 8 |
| TestLookup/valid/Check | 7.71 | 588.00 | 76.27× | 0 / 8 |
| TestLtField/invalid/AllIssues | 23.21 | 1018.00 | 43.86× | 0 / 16 |
| TestLtField/invalid/Check | 13.75 | 752.90 | 54.76× | 0 / 11 |
| TestLtField/valid/AllIssues | 23.79 | 420.20 | 17.66× | 0 / 4 |
| TestLtField/valid/Check | 24.07 | 384.30 | 15.97× | 0 / 4 |
| TestLteField/invalid/AllIssues | 24.19 | 1079.00 | 44.61× | 0 / 16 |
| TestLteField/invalid/Check | 16.18 | 793.40 | 49.04× | 0 / 11 |
| TestLteField/valid/AllIssues | 21.40 | 401.40 | 18.76× | 0 / 4 |
| TestLteField/valid/Check | 19.47 | 395.20 | 20.30× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 121.70 | 1845.00 | 15.16× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 46.29 | 1744.00 | 37.68× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 66.43 | 1568.00 | 23.60× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 52.10 | 1512.00 | 29.02× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 47.50 | 546.30 | 11.50× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 49.00 | 555.10 | 11.33× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 98.98 | 968.70 | 9.79× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 43.01 | 871.50 | 20.26× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 50.74 | 541.50 | 10.67× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 52.24 | 600.70 | 11.50× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 12.79 | 178.60 | 13.96× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 14.04 | 166.80 | 11.88× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.90 | 1465.00 | 10.40× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 47.34 | 1317.00 | 27.82× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 93.00 | 1017.00 | 10.94× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 90.81 | 1108.00 | 12.20× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 58.05 | 895.50 | 15.43× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 41.85 | 837.40 | 20.01× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 48.80 | 490.20 | 10.05× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 44.64 | 520.70 | 11.66× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 103.70 | 1103.00 | 10.64× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 38.81 | 1040.00 | 26.80× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 49.14 | 543.00 | 11.05× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 50.31 | 551.20 | 10.96× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 39.98 | 402.80 | 10.08× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 43.67 | 412.10 | 9.44× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 84.81 | 884.30 | 10.43× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 41.16 | 752.80 | 18.29× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 44.38 | 461.30 | 10.39× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 44.34 | 489.00 | 11.03× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 107.50 | 956.20 | 8.89× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 43.66 | 878.70 | 20.13× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 105.10 | 900.50 | 8.57× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 42.91 | 916.30 | 21.35× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 48.67 | 610.50 | 12.54× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 47.30 | 637.70 | 13.48× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 106.80 | 1531.00 | 14.34× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 43.17 | 1383.00 | 32.04× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 90.69 | 934.60 | 10.31× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 39.96 | 831.00 | 20.80× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 128.50 | 1476.00 | 11.49× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 56.05 | 1323.00 | 23.60× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 94.93 | 1050.00 | 11.06× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 41.16 | 864.70 | 21.01× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.75 | 721.70 | 73.99× | 0 / 12 |
| TestMaxValidation/invalid/Check | 7.08 | 484.80 | 68.43× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 10.59 | 163.80 | 15.47× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.93 | 159.80 | 20.15× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.73 | 779.10 | 72.61× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 7.89 | 442.30 | 56.04× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 9.24 | 174.60 | 18.90× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 7.28 | 161.70 | 22.22× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 10.19 | 648.50 | 63.64× | 0 / 12 |
| TestMinValidation/invalid/Check | 7.48 | 438.70 | 58.66× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 9.78 | 154.80 | 15.83× | 0 / 1 |
| TestMinValidation/valid/Check | 7.96 | 150.70 | 18.93× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 58.21 | 1741.00 | 29.91× | 1 / 27 |
| TestNameNamespace/invalid/Check | 8.09 | 1145.00 | 141.57× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 12.50 | 843.50 | 67.48× | 0 / 12 |
| TestNameNamespace/valid/Check | 7.78 | 759.90 | 97.62× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 12.55 | 977.20 | 77.86× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 8.08 | 732.20 | 90.59× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 9.70 | 461.50 | 47.58× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 8.27 | 455.70 | 55.11× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 10.67 | 580.30 | 54.39× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 8.70 | 335.80 | 38.61× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 9.06 | 178.20 | 19.66× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 7.49 | 174.10 | 23.25× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 15.21 | 951.70 | 62.57× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.99 | 548.90 | 45.78× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 28.13 | 238.70 | 8.49× | 0 / 1 |
| TestOmitZero/valid/Check | 28.27 | 224.00 | 7.92× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 9.92 | 537.80 | 54.20× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 8.21 | 442.90 | 53.95× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 9.33 | 130.30 | 13.97× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 9.04 | 102.00 | 11.29× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.66 | 771.00 | 72.33× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 9.02 | 498.60 | 55.28× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 10.36 | 173.50 | 16.75× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 7.27 | 175.00 | 24.08× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 11.49 | 767.20 | 66.77× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 8.52 | 518.00 | 60.81× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 9.40 | 81.35 | 8.66× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 7.80 | 80.87 | 10.36× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 9.76 | 194.10 | 19.90× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.86 | 181.60 | 23.10× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 12.59 | 4766.00 | 378.55× | 0 / 31 |
| TestRequiredIf/valid/Check | 10.46 | 4210.00 | 402.49× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 11.39 | 1149.00 | 100.88× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 8.23 | 954.00 | 115.88× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 11.30 | 1361.00 | 120.44× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 8.05 | 1141.00 | 141.69× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 11.84 | 737.00 | 62.25× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 9.56 | 650.40 | 68.06× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 9.52 | 920.60 | 96.69× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.22 | 795.80 | 110.19× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 8.92 | 485.60 | 54.45× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 8.20 | 507.90 | 61.97× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 11.44 | 1125.00 | 98.34× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 8.77 | 841.00 | 95.92× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 8.04 | 560.50 | 69.71× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 7.47 | 511.70 | 68.54× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 10.04 | 594.20 | 59.18× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 7.66 | 354.80 | 46.32× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 8.18 | 114.80 | 14.04× | 0 / 1 |
| TestRequiredPtr/valid/Check | 7.13 | 102.70 | 14.40× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 11.01 | 1214.00 | 110.26× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.38 | 927.00 | 125.59× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 10.19 | 1818.00 | 178.41× | 0 / 14 |
| TestRequiredUnless/valid/Check | 8.20 | 1790.00 | 218.24× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 10.39 | 3484.00 | 335.32× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 8.76 | 3620.00 | 413.19× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 13.98 | 3198.00 | 228.76× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 9.34 | 2844.00 | 304.63× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.25 | 1245.00 | 110.67× | 0 / 11 |
| TestRequiredWithout/valid/Check | 10.46 | 1159.00 | 110.80× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 8.93 | 505.30 | 56.57× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 7.77 | 509.50 | 65.61× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 9.85 | 519.10 | 52.71× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 7.75 | 533.80 | 68.88× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 10.47 | 1009.00 | 96.37× | 0 / 15 |
| TestSkipUnless/invalid/Check | 8.55 | 796.40 | 93.09× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 10.55 | 3996.00 | 378.77× | 0 / 33 |
| TestSkipUnless/valid/Check | 8.99 | 4060.00 | 451.36× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 11.44 | 775.60 | 67.80× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 8.42 | 544.00 | 64.59× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 9.83 | 230.70 | 23.47× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 8.04 | 238.90 | 29.73× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.14 | 885.80 | 87.36× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 8.08 | 483.90 | 59.86× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 8.49 | 235.70 | 27.78× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 8.67 | 227.90 | 26.28× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 15.16 | 4052.00 | 267.28× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 7.71 | 2106.00 | 273.05× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.43 | 547.40 | 58.02× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 8.14 | 552.00 | 67.79× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 17.99 | 5734.00 | 318.73× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 8.05 | 3634.00 | 451.43× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 8.76 | 673.90 | 76.95× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 8.22 | 765.70 | 93.18× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 15.05 | 4076.00 | 270.83× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 7.02 | 2453.00 | 349.23× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 10.17 | 511.20 | 50.27× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 7.87 | 638.10 | 81.08× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 13.41 | 3830.00 | 285.61× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 7.34 | 2285.00 | 311.44× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 9.69 | 435.40 | 44.94× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 8.15 | 416.70 | 51.12× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 190.30 | 2092.00 | 10.99× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 79.58 | 1879.00 | 23.61× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 100.80 | 1546.00 | 15.34× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 103.00 | 1583.00 | 15.37× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 9.84 | 742.50 | 75.45× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.73 | 445.30 | 57.59× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 12.89 | 703.00 | 54.54× | 0 / 12 |
| TestTranslations/invalid/Check | 10.00 | 421.20 | 42.12× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 11.53 | 823.20 | 71.40× | 0 / 12 |
| TestValuerInterface/invalid/Check | 7.37 | 501.60 | 68.09× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 10.29 | 328.30 | 31.90× | 0 / 3 |
| TestValuerInterface/valid/Check | 8.05 | 304.00 | 37.76× | 0 / 3 |
| Test_port_validator/invalid/AllIssues | 10.38 | 756.40 | 72.87× | 0 / 12 |
| Test_port_validator/invalid/Check | 8.71 | 427.50 | 49.09× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 10.06 | 134.30 | 13.35× | 0 / 1 |
| Test_port_validator/valid/Check | 8.88 | 122.80 | 13.83× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 11.88 | 362.60 | 30.52× | 0 / 3 |
| eq/invalid/Check | 8.07 | 326.50 | 40.44× | 0 / 3 |
| eq/valid/AllIssues | 9.53 | 79.35 | 8.32× | 0 / 0 |
| eq/valid/Check | 8.00 | 69.32 | 8.67× | 0 / 0 |
| eqfield/invalid/AllIssues | 9.55 | 340.10 | 35.63× | 0 / 3 |
| eqfield/invalid/Check | 7.37 | 312.20 | 42.34× | 0 / 3 |
| eqfield/valid/AllIssues | 10.00 | 78.21 | 7.82× | 0 / 0 |
| eqfield/valid/Check | 7.31 | 70.33 | 9.63× | 0 / 0 |
| gt/invalid/AllIssues | 10.32 | 343.50 | 33.28× | 0 / 3 |
| gt/invalid/Check | 8.27 | 339.40 | 41.06× | 0 / 3 |
| gt/valid/AllIssues | 9.42 | 84.87 | 9.01× | 0 / 0 |
| gt/valid/Check | 8.46 | 79.26 | 9.37× | 0 / 0 |
| gte/invalid/AllIssues | 10.01 | 367.70 | 36.73× | 0 / 3 |
| gte/invalid/Check | 8.26 | 351.80 | 42.62× | 0 / 3 |
| gte/valid/AllIssues | 9.59 | 117.00 | 12.20× | 0 / 0 |
| gte/valid/Check | 9.01 | 104.70 | 11.63× | 0 / 0 |
| gtefield/invalid/AllIssues | 11.12 | 348.00 | 31.29× | 0 / 3 |
| gtefield/invalid/Check | 8.01 | 307.10 | 38.33× | 0 / 3 |
| gtefield/valid/AllIssues | 9.06 | 90.38 | 9.97× | 0 / 0 |
| gtefield/valid/Check | 9.22 | 74.86 | 8.12× | 0 / 0 |
| gtfield/invalid/AllIssues | 10.02 | 370.60 | 36.99× | 0 / 3 |
| gtfield/invalid/Check | 8.06 | 312.70 | 38.77× | 0 / 3 |
| gtfield/valid/AllIssues | 10.76 | 84.31 | 7.84× | 0 / 0 |
| gtfield/valid/Check | 8.49 | 71.49 | 8.42× | 0 / 0 |
| len/invalid/AllIssues | 10.92 | 368.20 | 33.72× | 0 / 3 |
| len/invalid/Check | 8.98 | 313.30 | 34.90× | 0 / 3 |
| len/valid/AllIssues | 12.76 | 84.83 | 6.65× | 0 / 0 |
| len/valid/Check | 7.89 | 81.24 | 10.30× | 0 / 0 |
| lt/invalid/AllIssues | 11.13 | 366.30 | 32.91× | 0 / 3 |
| lt/invalid/Check | 8.12 | 342.20 | 42.13× | 0 / 3 |
| lt/valid/AllIssues | 9.72 | 105.40 | 10.84× | 0 / 0 |
| lt/valid/Check | 8.77 | 94.65 | 10.80× | 0 / 0 |
| lte/invalid/AllIssues | 11.51 | 373.00 | 32.41× | 0 / 3 |
| lte/invalid/Check | 8.02 | 324.40 | 40.47× | 0 / 3 |
| lte/valid/AllIssues | 10.51 | 112.50 | 10.70× | 0 / 0 |
| lte/valid/Check | 8.15 | 98.53 | 12.09× | 0 / 0 |
| ltefield/invalid/AllIssues | 9.78 | 357.10 | 36.50× | 0 / 3 |
| ltefield/invalid/Check | 7.86 | 300.40 | 38.21× | 0 / 3 |
| ltefield/valid/AllIssues | 9.08 | 80.91 | 8.91× | 0 / 0 |
| ltefield/valid/Check | 7.69 | 71.47 | 9.29× | 0 / 0 |
| ltfield/invalid/AllIssues | 9.47 | 338.70 | 35.78× | 0 / 3 |
| ltfield/invalid/Check | 6.89 | 312.40 | 45.32× | 0 / 3 |
| ltfield/valid/AllIssues | 8.40 | 72.54 | 8.63× | 0 / 0 |
| ltfield/valid/Check | 7.46 | 74.66 | 10.01× | 0 / 0 |
| max/invalid/AllIssues | 10.19 | 365.50 | 35.87× | 0 / 3 |
| max/invalid/Check | 7.70 | 312.70 | 40.62× | 0 / 3 |
| max/valid/AllIssues | 9.40 | 101.90 | 10.84× | 0 / 0 |
| max/valid/Check | 8.22 | 89.36 | 10.87× | 0 / 0 |
| min/invalid/AllIssues | 10.19 | 370.60 | 36.37× | 0 / 3 |
| min/invalid/Check | 8.79 | 330.70 | 37.62× | 0 / 3 |
| min/valid/AllIssues | 10.04 | 92.81 | 9.24× | 0 / 0 |
| min/valid/Check | 7.26 | 90.00 | 12.39× | 0 / 0 |
| ne/invalid/AllIssues | 10.31 | 364.70 | 35.37× | 0 / 3 |
| ne/invalid/Check | 7.75 | 307.40 | 39.64× | 0 / 3 |
| ne/valid/AllIssues | 10.44 | 90.97 | 8.71× | 0 / 0 |
| ne/valid/Check | 8.59 | 79.62 | 9.27× | 0 / 0 |
| nefield/invalid/AllIssues | 10.81 | 365.30 | 33.79× | 0 / 3 |
| nefield/invalid/Check | 7.39 | 309.40 | 41.86× | 0 / 3 |
| nefield/valid/AllIssues | 8.37 | 77.28 | 9.23× | 0 / 0 |
| nefield/valid/Check | 7.02 | 64.87 | 9.24× | 0 / 0 |
| omitempty/valid/AllIssues | 9.06 | 66.16 | 7.30× | 0 / 0 |
| omitempty/valid/Check | 6.83 | 60.77 | 8.90× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 9.23 | 845.60 | 91.58× | 0 / 12 |
| excluded_if/invalid/Check | 8.81 | 701.60 | 79.62× | 0 / 9 |
| excluded_if/valid/AllIssues | 9.18 | 350.80 | 38.22× | 0 / 3 |
| excluded_if/valid/Check | 8.79 | 371.60 | 42.26× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 9.79 | 835.10 | 85.29× | 0 / 12 |
| excluded_unless/invalid/Check | 6.79 | 639.50 | 94.24× | 0 / 9 |
| excluded_unless/valid/AllIssues | 8.47 | 330.10 | 38.97× | 0 / 3 |
| excluded_unless/valid/Check | 8.49 | 282.40 | 33.25× | 0 / 3 |
| excluded_with/invalid/AllIssues | 9.99 | 856.60 | 85.77× | 0 / 12 |
| excluded_with/invalid/Check | 6.78 | 699.90 | 103.17× | 0 / 9 |
| excluded_with/valid/AllIssues | 7.97 | 358.30 | 44.98× | 0 / 3 |
| excluded_with/valid/Check | 7.32 | 355.10 | 48.51× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 9.95 | 1077.00 | 108.24× | 0 / 14 |
| excluded_with_all/invalid/Check | 7.58 | 834.80 | 110.16× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 8.04 | 445.80 | 55.43× | 0 / 4 |
| excluded_with_all/valid/Check | 7.98 | 494.30 | 61.96× | 0 / 4 |
| excluded_without/invalid/AllIssues | 11.29 | 813.50 | 72.05× | 0 / 12 |
| excluded_without/invalid/Check | 7.04 | 657.40 | 93.31× | 0 / 9 |
| excluded_without/valid/AllIssues | 10.14 | 374.60 | 36.94× | 0 / 3 |
| excluded_without/valid/Check | 7.54 | 376.40 | 49.95× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 11.56 | 925.60 | 80.07× | 0 / 13 |
| excluded_without_all/invalid/Check | 7.49 | 773.30 | 103.29× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 9.36 | 428.60 | 45.80× | 0 / 3 |
| excluded_without_all/valid/Check | 7.87 | 396.70 | 50.41× | 0 / 3 |
| required_if/invalid/AllIssues | 11.35 | 920.60 | 81.11× | 0 / 12 |
| required_if/invalid/Check | 8.23 | 768.70 | 93.42× | 0 / 9 |
| required_if/valid/AllIssues | 8.70 | 374.80 | 43.08× | 0 / 2 |
| required_if/valid/Check | 8.06 | 376.80 | 46.74× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.48 | 820.00 | 78.24× | 0 / 12 |
| required_unless/invalid/Check | 7.61 | 635.00 | 83.48× | 0 / 9 |
| required_unless/valid/AllIssues | 9.43 | 336.90 | 35.73× | 0 / 3 |
| required_unless/valid/Check | 7.61 | 339.60 | 44.64× | 0 / 3 |
| required_with/invalid/AllIssues | 10.69 | 817.30 | 76.45× | 0 / 12 |
| required_with/invalid/Check | 7.07 | 645.90 | 91.42× | 0 / 9 |
| required_with/valid/AllIssues | 9.45 | 354.90 | 37.55× | 0 / 3 |
| required_with/valid/Check | 7.30 | 328.90 | 45.02× | 0 / 3 |
| required_with_all/invalid/AllIssues | 10.92 | 1143.00 | 104.67× | 0 / 15 |
| required_with_all/invalid/Check | 8.39 | 938.60 | 111.84× | 0 / 12 |
| required_with_all/valid/AllIssues | 9.31 | 398.40 | 42.81× | 0 / 3 |
| required_with_all/valid/Check | 7.13 | 379.50 | 53.24× | 0 / 3 |
| required_without/invalid/AllIssues | 10.64 | 814.70 | 76.57× | 0 / 11 |
| required_without/invalid/Check | 8.39 | 668.40 | 79.62× | 0 / 8 |
| required_without/valid/AllIssues | 9.40 | 386.20 | 41.10× | 0 / 3 |
| required_without/valid/Check | 8.23 | 366.00 | 44.48× | 0 / 3 |
| required_without_all/invalid/AllIssues | 9.74 | 825.20 | 84.75× | 0 / 12 |
| required_without_all/invalid/Check | 7.77 | 629.40 | 81.01× | 0 / 9 |
| required_without_all/valid/AllIssues | 9.11 | 312.10 | 34.26× | 0 / 4 |
| required_without_all/valid/Check | 7.84 | 320.50 | 40.86× | 0 / 4 |
| skip_unless/invalid/AllIssues | 11.25 | 844.40 | 75.06× | 0 / 11 |
| skip_unless/invalid/Check | 8.24 | 676.50 | 82.08× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.40 | 320.90 | 34.14× | 0 / 2 |
| skip_unless/valid/Check | 8.05 | 321.30 | 39.91× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 119.80 | 1162.00 | 9.70× | 0 / 14 |
| dive/invalid/Check | 49.92 | 1062.00 | 21.27× | 0 / 13 |
| dive/valid/AllIssues | 58.10 | 666.60 | 11.47× | 0 / 7 |
| dive/valid/Check | 52.65 | 593.60 | 11.27× | 0 / 7 |
| excluded_with/invalid/AllIssues | 11.19 | 611.50 | 54.65× | 0 / 8 |
| excluded_with/invalid/Check | 8.74 | 540.10 | 61.76× | 0 / 7 |
| excluded_with/valid/AllIssues | 10.04 | 277.40 | 27.63× | 0 / 2 |
| excluded_with/valid/Check | 7.86 | 266.00 | 33.86× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 10.40 | 763.70 | 73.43× | 0 / 10 |
| excluded_with_all/invalid/Check | 8.01 | 758.00 | 94.61× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 9.70 | 376.80 | 38.85× | 0 / 3 |
| excluded_with_all/valid/Check | 7.09 | 368.80 | 52.00× | 0 / 3 |
| excluded_without/invalid/AllIssues | 10.40 | 554.10 | 53.28× | 0 / 8 |
| excluded_without/invalid/Check | 7.77 | 513.30 | 66.04× | 0 / 7 |
| excluded_without/valid/AllIssues | 10.26 | 266.40 | 25.96× | 0 / 2 |
| excluded_without/valid/Check | 8.35 | 255.50 | 30.59× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 9.98 | 821.60 | 82.36× | 0 / 10 |
| excluded_without_all/invalid/Check | 8.03 | 709.10 | 88.36× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 10.34 | 284.00 | 27.47× | 0 / 2 |
| excluded_without_all/valid/Check | 7.80 | 282.20 | 36.16× | 0 / 2 |
| gt/invalid/AllIssues | 66.22 | 971.10 | 14.66× | 0 / 12 |
| gt/invalid/Check | 25.73 | 822.40 | 31.96× | 0 / 11 |
| gt/valid/AllIssues | 21.98 | 239.20 | 10.88× | 0 / 2 |
| gt/valid/Check | 17.07 | 260.10 | 15.24× | 0 / 2 |
| gte/invalid/AllIssues | 9.26 | 370.10 | 39.98× | 0 / 4 |
| gte/invalid/Check | 6.78 | 270.60 | 39.92× | 0 / 3 |
| gte/valid/AllIssues | 8.84 | 72.23 | 8.17× | 0 / 0 |
| gte/valid/Check | 6.82 | 72.01 | 10.56× | 0 / 0 |
| len/invalid/AllIssues | 43.52 | 713.20 | 16.39× | 0 / 9 |
| len/invalid/Check | 18.45 | 623.30 | 33.78× | 0 / 8 |
| len/valid/AllIssues | 9.79 | 82.85 | 8.46× | 0 / 0 |
| len/valid/Check | 8.45 | 74.01 | 8.76× | 0 / 0 |
| lt/invalid/AllIssues | 10.38 | 368.60 | 35.51× | 0 / 4 |
| lt/invalid/Check | 7.18 | 294.30 | 40.97× | 0 / 3 |
| lte/invalid/AllIssues | 9.76 | 353.60 | 36.24× | 0 / 4 |
| lte/invalid/Check | 7.19 | 300.30 | 41.75× | 0 / 3 |
| min/invalid/AllIssues | 8.97 | 369.80 | 41.21× | 0 / 4 |
| min/invalid/Check | 7.39 | 313.80 | 42.48× | 0 / 3 |
| min/valid/AllIssues | 9.32 | 70.63 | 7.58× | 0 / 0 |
| min/valid/Check | 7.74 | 68.30 | 8.83× | 0 / 0 |
| omitempty/invalid/AllIssues | 9.28 | 401.30 | 43.26× | 0 / 4 |
| omitempty/invalid/Check | 6.93 | 317.60 | 45.80× | 0 / 3 |
| omitempty/valid/AllIssues | 9.04 | 70.78 | 7.83× | 0 / 0 |
| omitempty/valid/Check | 7.14 | 61.33 | 8.58× | 0 / 0 |
| omitzero/invalid/AllIssues | 9.33 | 361.50 | 38.76× | 0 / 4 |
| omitzero/invalid/Check | 7.72 | 298.80 | 38.71× | 0 / 3 |
| omitzero/valid/AllIssues | 7.57 | 65.56 | 8.67× | 0 / 0 |
| omitzero/valid/Check | 7.18 | 54.07 | 7.53× | 0 / 0 |
| required/invalid/AllIssues | 77.04 | 889.70 | 11.55× | 0 / 12 |
| required/invalid/Check | 33.32 | 871.00 | 26.14× | 0 / 11 |
| required/valid/AllIssues | 9.93 | 59.99 | 6.04× | 0 / 0 |
| required/valid/Check | 7.92 | 59.84 | 7.56× | 0 / 0 |
| required_if/invalid/AllIssues | 10.58 | 699.00 | 66.07× | 0 / 8 |
| required_if/invalid/Check | 7.61 | 529.50 | 69.60× | 0 / 7 |
| required_if/valid/AllIssues | 9.47 | 261.20 | 27.59× | 0 / 2 |
| required_if/valid/Check | 7.22 | 272.20 | 37.70× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.91 | 580.50 | 58.55× | 0 / 7 |
| required_unless/invalid/Check | 6.95 | 496.60 | 71.48× | 0 / 6 |
| required_unless/valid/AllIssues | 9.03 | 285.20 | 31.57× | 0 / 2 |
| required_unless/valid/Check | 8.32 | 267.80 | 32.18× | 0 / 2 |
| required_with/invalid/AllIssues | 10.19 | 642.60 | 63.06× | 0 / 9 |
| required_with/invalid/Check | 8.49 | 582.40 | 68.61× | 0 / 8 |
| required_with/valid/AllIssues | 9.06 | 259.90 | 28.68× | 0 / 2 |
| required_with/valid/Check | 7.68 | 292.60 | 38.08× | 0 / 2 |
| required_with_all/invalid/AllIssues | 10.14 | 642.10 | 63.32× | 0 / 9 |
| required_with_all/invalid/Check | 7.56 | 541.50 | 71.61× | 0 / 8 |
| required_with_all/valid/AllIssues | 10.23 | 290.10 | 28.36× | 0 / 2 |
| required_with_all/valid/Check | 7.78 | 260.40 | 33.48× | 0 / 2 |
| required_without/valid/AllIssues | 9.80 | 255.60 | 26.07× | 0 / 2 |
| required_without/valid/Check | 7.11 | 290.20 | 40.79× | 0 / 2 |
| required_without_all/valid/AllIssues | 9.73 | 310.60 | 31.93× | 0 / 2 |
| required_without_all/valid/Check | 7.82 | 276.90 | 35.43× | 0 / 2 |
| skip_unless/invalid/AllIssues | 9.49 | 590.10 | 62.19× | 0 / 9 |
| skip_unless/invalid/Check | 8.06 | 613.60 | 76.09× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.83 | 262.40 | 29.73× | 0 / 1 |
| skip_unless/valid/Check | 7.96 | 254.50 | 31.95× | 0 / 1 |
| unique/invalid/AllIssues | 56.39 | 655.70 | 11.63× | 0 / 8 |
| unique/invalid/Check | 52.76 | 568.70 | 10.78× | 0 / 7 |
| unique/valid/AllIssues | 51.49 | 388.10 | 7.54× | 0 / 4 |
| unique/valid/Check | 50.10 | 417.00 | 8.32× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 11.64 | 923.50 | 79.34× | 0 / 14 |
| eqcsfield/invalid/Check | 8.80 | 729.50 | 82.88× | 0 / 11 |
| eqcsfield/valid/AllIssues | 10.12 | 318.10 | 31.43× | 0 / 2 |
| eqcsfield/valid/Check | 9.43 | 298.60 | 31.68× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.80 | 545.50 | 46.23× | 0 / 8 |
| eqfield/invalid/Check | 8.58 | 537.60 | 62.67× | 0 / 8 |
| eqfield/valid/AllIssues | 9.87 | 201.40 | 20.40× | 0 / 2 |
| eqfield/valid/Check | 9.13 | 201.40 | 22.06× | 0 / 2 |
| gt/invalid/AllIssues | 82.87 | 1724.00 | 20.80× | 1 / 31 |
| gt/invalid/Check | 24.65 | 1624.00 | 65.88× | 0 / 28 |
| gt/valid/AllIssues | 40.89 | 178.90 | 4.38× | 0 / 1 |
| gt/valid/Check | 38.38 | 182.30 | 4.75× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 10.84 | 963.80 | 88.91× | 0 / 14 |
| gtcsfield/invalid/Check | 9.14 | 749.50 | 81.98× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.85 | 452.40 | 41.70× | 0 / 5 |
| gtcsfield/valid/Check | 8.39 | 435.70 | 51.91× | 0 / 5 |
| gte/invalid/AllIssues | 42.60 | 470.80 | 11.05× | 0 / 4 |
| gte/invalid/Check | 43.41 | 408.70 | 9.41× | 0 / 4 |
| gte/valid/AllIssues | 45.74 | 211.00 | 4.61× | 0 / 1 |
| gte/valid/Check | 44.97 | 196.90 | 4.38× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 10.44 | 956.60 | 91.63× | 0 / 14 |
| gtecsfield/invalid/Check | 8.37 | 771.60 | 92.23× | 0 / 11 |
| gtecsfield/valid/AllIssues | 9.78 | 448.00 | 45.83× | 0 / 5 |
| gtecsfield/valid/Check | 9.38 | 473.00 | 50.42× | 0 / 5 |
| gtefield/invalid/AllIssues | 11.56 | 614.70 | 53.17× | 0 / 8 |
| gtefield/invalid/Check | 9.79 | 493.40 | 50.37× | 0 / 8 |
| gtefield/valid/AllIssues | 11.44 | 282.20 | 24.67× | 0 / 4 |
| gtefield/valid/Check | 8.98 | 285.40 | 31.76× | 0 / 4 |
| gtfield/invalid/AllIssues | 13.21 | 565.10 | 42.78× | 0 / 8 |
| gtfield/invalid/Check | 10.06 | 523.70 | 52.06× | 0 / 8 |
| gtfield/valid/AllIssues | 10.22 | 291.20 | 28.49× | 0 / 4 |
| gtfield/valid/Check | 9.71 | 273.70 | 28.19× | 0 / 4 |
| lt/invalid/AllIssues | 46.53 | 463.70 | 9.97× | 0 / 4 |
| lt/invalid/Check | 45.50 | 410.90 | 9.03× | 0 / 4 |
| lt/valid/AllIssues | 44.98 | 211.10 | 4.69× | 0 / 1 |
| lt/valid/Check | 46.87 | 209.80 | 4.48× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 12.90 | 961.40 | 74.53× | 0 / 14 |
| ltcsfield/invalid/Check | 9.08 | 756.20 | 83.29× | 0 / 11 |
| ltcsfield/valid/AllIssues | 10.92 | 459.40 | 42.07× | 0 / 5 |
| ltcsfield/valid/Check | 8.94 | 454.60 | 50.87× | 0 / 5 |
| lte/invalid/AllIssues | 50.16 | 517.10 | 10.31× | 0 / 4 |
| lte/invalid/Check | 46.91 | 467.50 | 9.97× | 0 / 4 |
| lte/valid/AllIssues | 47.17 | 231.70 | 4.91× | 0 / 1 |
| lte/valid/Check | 44.39 | 219.30 | 4.94× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 11.49 | 1115.00 | 97.04× | 0 / 14 |
| ltecsfield/invalid/Check | 9.13 | 751.90 | 82.38× | 0 / 11 |
| ltecsfield/valid/AllIssues | 10.41 | 472.20 | 45.36× | 0 / 5 |
| ltecsfield/valid/Check | 10.49 | 478.10 | 45.58× | 0 / 5 |
| ltefield/invalid/AllIssues | 11.75 | 565.10 | 48.09× | 0 / 8 |
| ltefield/invalid/Check | 9.19 | 546.60 | 59.47× | 0 / 8 |
| ltefield/valid/AllIssues | 10.18 | 301.20 | 29.59× | 0 / 4 |
| ltefield/valid/Check | 7.67 | 279.10 | 36.38× | 0 / 4 |
| ltfield/invalid/AllIssues | 11.92 | 577.10 | 48.41× | 0 / 8 |
| ltfield/invalid/Check | 9.48 | 515.60 | 54.41× | 0 / 8 |
| ltfield/valid/AllIssues | 11.12 | 292.50 | 26.30× | 0 / 4 |
| ltfield/valid/Check | 9.26 | 281.40 | 30.39× | 0 / 4 |
| necsfield/invalid/AllIssues | 10.96 | 753.70 | 68.77× | 0 / 8 |
| necsfield/invalid/Check | 9.38 | 560.60 | 59.75× | 0 / 7 |
| necsfield/valid/AllIssues | 9.88 | 501.50 | 50.75× | 0 / 5 |
| necsfield/valid/Check | 9.18 | 461.60 | 50.27× | 0 / 5 |
| nefield/invalid/AllIssues | 10.80 | 499.80 | 46.28× | 0 / 5 |
| nefield/invalid/Check | 8.51 | 442.10 | 51.98× | 0 / 5 |
| nefield/valid/AllIssues | 9.92 | 283.90 | 28.62× | 0 / 4 |
| nefield/valid/Check | 8.76 | 264.60 | 30.19× | 0 / 4 |
| required/invalid/AllIssues | 40.65 | 1070.00 | 26.32× | 0 / 13 |
| required/invalid/Check | 41.25 | 790.80 | 19.17× | 0 / 11 |
| required/valid/AllIssues | 21.98 | 254.60 | 11.58× | 0 / 2 |
| required/valid/Check | 21.28 | 227.90 | 10.71× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 1.86× / — | 2.82× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 15.71× / 40.99× | 16.91× / 37.98× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 15.68× / 37.72× | 17.01× / 30.22× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 | 0 | 20.88× / 44.67× | 15.08× / 34.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.53× / 13.69× | 6.78× / 13.68× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 | 0 | 16.91× / 42.49× | 15.71× / 35.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.57× / 17.01× | 4.71× / 16.89× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.29× / 39.71× | 18.97× / 34.37× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 | 0 | 27.05× / 46.37× | 25.58× / 39.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 | 0 | 14.51× / 48.29× | 17.23× / 39.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 | 0 | 18.47× / 47.46× | 21.14× / 38.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 | 0 | 22.84× / 38.89× | 23.25× / 40.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.51× / 4.89× | 5.88× / 3.71× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | cidr | Supported subset | 13 / 0 | 0 | 4.85× / 4.79× | 5.39× / 5.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 | 0 | 4.96× / 8.28× | 5.28× / 7.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 | 0 | 4.02× / 6.75× | 4.31× / 7.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.71× / 24.54× | 5.55× / 23.15× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.78× / 9.77× | 3.26× / 8.38× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 | 0 | 6.05× / 26.96× | 5.87× / 28.15× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | datauri | Supported subset | 11 / 0 | 0 | 19.19× / 40.31× | 17.22× / 35.60× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.35× / 50.18× | 8.05× / 39.26× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 49.16× / 93.31× | 43.56× / 19.13× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | e164 | Supported subset | 10 / 0 | 0 | 13.17× / 42.07× | 14.60× / 31.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 17.06× / 48.61× | 15.86× / 36.27× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 6.93× / 38.76× | 8.41× / 25.51× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.60× / 33.17× | 8.86× / 29.24× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 9.98× / 42.78× | 7.69× / 29.54× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 | 0 | 6.90× / — | 6.24× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 8.45× / — | 8.94× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 42.26× / 79.62× | 38.22× / 91.58× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 33.25× / 94.24× | 38.97× / 85.29× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.51× / 103.17× | 44.98× / 85.77× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 61.96× / 110.16× | 55.43× / 108.24× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.95× / 93.31× | 36.94× / 72.05× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 50.41× / 103.29× | 45.80× / 80.07× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.74× / 25.41× | 5.35× / 23.82× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.56× / 16.17× | 2.61× / 16.68× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 | 0 | 6.67× / 25.31× | 5.98× / 22.97× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 | 0 | 21.40× / 29.41× | 19.14× / 26.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 75 / 21 | 0 | 8.49× / 202.28× | 8.42× / 22.74× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 10.71× / 36.57× | 10.23× / 32.48× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 8.89× / 44.86× | 8.94× / 33.09× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 11.13× / 41.84× | 9.58× / 34.95× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.97× / 47.47× | 20.06× / 41.62× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | hostname | Supported subset | 26 / 19 | 0 | 11.14× / 27.14× | 11.17× / 28.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 | 0 | 10.45× / 28.86× | 10.40× / 28.71× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | html | Supported subset | 9 / 0 | 0 | 6.15× / 25.11× | 6.57× / 24.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 | 0 | 6.65× / 24.28× | 6.28× / 23.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 18.36× / 16.40× | 17.02× / 15.94× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 | 0 | 2.38× / 3.01× | 2.25× / 3.41× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | ip | Supported subset | 11 / 0 | 0 | 2.12× / 4.46× | 2.31× / 5.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.39× / 19.90× | 3.98× / 21.21× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 2.31× / 7.71× | 1.96× / 6.93× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isbn10 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isbn13 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iscolor | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isdefault | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha2 | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha2_eu | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha3 | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha3_eu | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha_numeric | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_1_alpha_numeric_eu | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso3166_2 | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso4217 | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| iso4217_numeric | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| issn | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| json | json | Supported subset | 14 / 29 | 0 | 1.73× / 1.58× | 1.71× / 1.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 | 0 | 15.79× / 18.92× | 16.22× / 17.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 | 0 | 14.76× / 27.20× | 13.96× / 26.26× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 12 | 2 | 8.42× / 37.10× | 8.80× / 23.71× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 | 0 | 13.44× / 30.32× | 12.40× / 27.44× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.37× / 29.45× | 6.74× / 25.79× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.34× / 35.02× | 7.50× / 27.37× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 11.59× / 36.46× | 8.45× / 28.14× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 11.45× / 34.70× | 8.77× / 32.84× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.48× / 36.69× | 8.63× / 30.29× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 50 / 0 | 0 | 8.53× / 36.88× | 7.73× / 29.54× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 | 0 | 13.86× / 27.10× | 15.52× / 33.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 | 0 | 15.72× / 36.23× | 14.54× / 30.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.66× / 33.54× | 4.55× / 29.76× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 | 0 | 15.91× / 39.57× | 16.10× / 35.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | multibyte | Supported subset | 10 / 0 | 0 | 18.92× / 56.09× | 14.69× / 34.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 | 0 | 8.80× / 39.33× | 8.36× / 31.82× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 | 0 | 7.29× / 23.90× | 6.56× / 23.14× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 10.01× / — | 12.15× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 9.98× / 43.14× | 8.89× / 35.76× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 7.06× / 27.44× | 7.16× / 23.62× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.38× / 47.34× | 16.18× / 35.94× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 13.78× / 34.87× | 14.12× / 34.02× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 6.90× / 44.20× | 6.22× / 37.79× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.56× / — | 4.73× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.82× / 44.23× | 6.80× / 31.92× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 10.68× / 37.00× | 9.61× / 27.44× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 6.10× / 25.02× | 6.15× / 25.23× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | port | Supported subset | 23 / 7 | 0 | 7.29× / 34.76× | 7.53× / 27.29× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 16.05× / 41.86× | 16.40× / 36.60× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 239 / 94 | 2 | 12.58× / 38.02× | 10.27× / 31.07× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 46.74× / 93.42× | 43.08× / 81.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 44.64× / 83.48× | 35.73× / 78.24× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.02× / 91.42× | 37.55× / 76.45× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.24× / 111.84× | 42.81× / 104.67× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 44.48× / 79.62× | 41.10× / 76.57× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.86× / 81.01× | 34.26× / 84.75× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 | 0 | 16.00× / 35.21× | 16.39× / 31.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 | 0 | 13.28× / 29.80× | 13.62× / 36.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 | 0 | 6.80× / 12.75× | 6.80× / 12.60× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 | 0 | 15.48× / 27.24× | 17.10× / 33.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 | 0 | 13.99× / 22.51× | 16.40× / 28.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 | 0 | 16.39× / 24.26× | 13.40× / 26.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 39.91× / 82.08× | 34.14× / 75.06× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.93× / 41.93× | 6.24× / 27.94× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.22× / 36.04× | 7.52× / 28.10× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tiger128 | tiger128 | Supported subset | 6 / 0 | 0 | 15.45× / 28.11× | 17.91× / 30.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 | 0 | 15.52× / 31.66× | 14.41× / 29.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 | 0 | 15.09× / 27.57× | 14.68× / 31.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uds_exists | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ulid | ulid | Supported subset | 10 / 0 | 0 | 5.74× / 15.59× | 6.65× / 15.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 23 / 46 | 0 | 16.19× / 36.31× | 14.51× / 32.30× | Supported scalar slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 5.60× / 38.97× | 5.89× / 32.51× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 | 0 | 1.47× / 2.95× | 1.44× / 2.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 | 0 | 1.29× / 2.80× | 1.37× / 2.89× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 | 0 | 15.76× / 37.12× | 11.94× / 38.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | uuid | Supported subset | 9 / 3 | 0 | 8.76× / 40.71× | 7.90× / 28.83× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 | 0 | 7.20× / 18.04× | 8.44× / 18.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 | 0 | 7.65× / 20.38× | 7.31× / 18.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 9.53× / 24.22× | 11.83× / 21.28× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 9.43× / 23.72× | 11.91× / 23.16× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 | 0 | 6.62× / 13.00× | 6.02× / 13.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 | 0 | 6.27× / 13.51× | 6.72× / 14.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 | 0 | 7.06× / 29.62× | 7.58× / 28.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| validateFn | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |

## Fixed contract differences

| Source case | Reason | Velo / peer acceptance |
|---|---|---|
| TestEmail:9636:run-1 | Velo follows net/mail acceptance, which permits this domain spelling. | True / False |
| TestEmail:9660:run-1 | Velo accepts local email domains through net/mail. | True / False |
| TestEmail:9675:run-1 | Velo requires the parsed address to equal the input; net/mail rewrites this quoted local part. | False / True |
| TestHexadecimal:9724:run-1 | Velo hex accepts digits without a 0x or 0X prefix. | False / True |
| TestHexadecimal:9728:run-1 | Velo hex accepts digits without a 0x or 0X prefix. | False / True |
| TestHttpUrl:9008:run-13 | Velo forbids URL credentials. | False / True |
| TestOmitNilAndRequired:15763:run-7 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitNilAndRequired:15764:run-7 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitNilAndRequired:15771:run-7 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitNilAndRequired:15771:run-13 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitNilAndRequired:15772:run-7 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitNilAndRequired:15772:run-13 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitZero:15806:run-5 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitZero:15807:run-5 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitZero:15814:run-5 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestOmitZero:15815:run-5 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestPointerAndOmitEmpty:10414:run-3 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestPointerAndOmitEmpty:10414:run-4 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestRequiredPtr:10842:run-1 | Velo requires a nonempty slice; go-playground requires a non-nil slice. | False / True |
| TestRequiredPtr:10842:run-2 | Velo requires a nonempty slice; go-playground requires a non-nil slice. | False / True |
| TestRequiredWithout:13167:run-7 | Velo skips value rules for nil scalar pointers; go-playground rejects nil without an omission directive. | True / False |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation:3238:run-1 | Velo requires a nonempty slice; go-playground requires a non-nil slice. | False / True |
| TestArrayDiveValidation:3658:run-1 | Velo continues into the slice after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestMapDiveValidation:3525:run-1 | Velo continues into the map after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15764:run-2 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15772:run-8 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **97.95%** of runtime statements. The union with the new upstream and core tests covers **98.06%** (1 additional statements out of 928). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/json/invalid/AllIssues | 732.90 | 1.44× | 10 | True |
| Rules/https_url/valid/AllIssues | 287.20 | 2.25× | 1 | False |
| Rules/url/valid/AllIssues | 281.00 | 1.37× | 1 | True |
| Rules/uri/valid/AllIssues | 226.40 | 1.44× | 1 | True |
| Rules/https_url/invalid/AllIssues | 200.00 | 3.41× | 1 | False |
| Rules/url/invalid/AllIssues | 154.00 | 2.89× | 0 | False |
| Rules/uri/invalid/AllIssues | 151.40 | 2.96× | 2 | False |
| Maps/dive/invalid/AllIssues | 119.80 | 9.70× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 194.10 | 15.72× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 190.30 | 10.99× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.90 | 10.40× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 128.50 | 11.49× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 121.70 | 15.16× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 121.60 | 35.55× | 3 | False |
| TestMapStructBasicValidation/invalid/AllIssues | 107.50 | 8.89× | 1 | False |
| TestKeys/valid/AllIssues | 107.40 | 16.64× | 0 | False |

## Reproduce

Run correctness first in benchmarks/validator:

```sh
# After changing the source pin or recorder:
go run ./cmd/upstream-capture
# Normal deterministic generation:
go generate ./...
go run github.com/happytoolin/velo/cmd/velogen -check ./...
go test ./...
go test -race ./...
go vet ./...
VELO_UPSTREAM_REPORT=/tmp/upstream-cases.json go test -run '^TestUpstream' \
  -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-added.cover .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamModes$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamDurations$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamConditionals$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamMaps$' -fuzztime=15s -parallel=4 .
GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamTimes$' -fuzztime=15s -parallel=4 .
```

Then run the baseline coverage and timing from the repository root:

```sh
go test -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-baseline.cover .
sh scripts/bench-upstream.sh /tmp/upstream-bench.txt
python3 scripts/bench-summary.py /tmp/upstream-bench.txt
python3 scripts/build-upstream-matrix.py --bench /tmp/upstream-bench.json \
  --environment /tmp/upstream-bench.environment.json \
  --cases /tmp/upstream-cases.json --baseline-cover /tmp/upstream-baseline.cover \
  --added-cover /tmp/upstream-added.cover --output /tmp/upstream-matrix.md \
  --milestone 'Field types' /tmp/upstream-cases-field.json \
  --milestone 'Fixed arrays' /tmp/upstream-cases-arrays.json \
  --milestone 'Enum rules' /tmp/upstream-cases-enums.json \
  --milestone 'Format rules' /tmp/upstream-cases-formats.json \
  --history docs/upstream-matrix.md \
  --current-label 'Text and encoding rules' \
  --date 2026-10-22
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass --milestone LABEL REPORT for each saved case report to compare feature progress. Pass --history with the previous matrix to keep progress rows for stages without saved reports. The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

## Source-function accounting

Imported means replayed input cases from that function. It does not mean the complete function was ported. A zero means no runnable cases were transferred by the current extraction patterns.

| Upstream test function | Var | Struct | Field | Rule | Blocked entries |
|---|---:|---:|---:|---:|---:|
| TestStructLevelInvalidError | 0 | 0 | 0 | 0 | 1 |
| TestNameNamespace | 0 | 2 | 2 | 6 | 0 |
| TestBlankTagNameFuncOmitsNamespace | 0 | 0 | 2 | 0 | 1 |
| TestAnonymous | 0 | 0 | 2 | 0 | 2 |
| TestAnonymousSameStructDifferentTags | 0 | 2 | 2 | 1 | 0 |
| TestStructLevelReturnValidationErrors | 0 | 0 | 0 | 0 | 2 |
| TestStructLevelReturnValidationErrorsWithJSON | 0 | 0 | 0 | 0 | 2 |
| TestStructLevelValidations | 0 | 0 | 0 | 0 | 4 |
| TestRegisterStructValidationMapRules | 0 | 1 | 1 | 0 | 6 |
| TestAliasTags | 0 | 0 | 0 | 0 | 6 |
| TestAliasWithOrOperator | 0 | 0 | 0 | 0 | 13 |
| TestNilValidator | 0 | 0 | 0 | 0 | 0 |
| TestStructPartial | 0 | 0 | 0 | 0 | 36 |
| TestCrossStructLteFieldValidation | 0 | 0 | 3 | 0 | 35 |
| TestCrossStructLtFieldValidation | 0 | 0 | 2 | 0 | 29 |
| TestCrossStructGteFieldValidation | 0 | 0 | 3 | 0 | 35 |
| TestCrossStructGtFieldValidation | 0 | 0 | 2 | 0 | 29 |
| TestCrossStructNeFieldValidation | 1 | 2 | 2 | 0 | 25 |
| TestCrossStructEqFieldValidation | 1 | 2 | 2 | 0 | 25 |
| TestCrossNamespaceFieldValidation | 0 | 0 | 0 | 0 | 0 |
| TestExistsValidation | 0 | 2 | 2 | 0 | 0 |
| TestSQLValue2Validation | 0 | 0 | 0 | 0 | 6 |
| TestSQLValueValidation | 0 | 0 | 0 | 0 | 7 |
| TestMACValidation | 0 | 0 | 0 | 0 | 7 |
| TestIPValidation | 11 | 0 | 0 | 0 | 0 |
| TestIPv6Validation | 10 | 0 | 0 | 0 | 0 |
| TestIPv4Validation | 10 | 0 | 0 | 0 | 0 |
| TestCIDRValidation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv6Validation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv4Validation | 20 | 0 | 0 | 0 | 0 |
| TestTCPAddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestTCP6AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestTCP4AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestUDPAddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestUDP6AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestUDP4AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestIPAddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestIP6AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestIP4AddrValidation | 0 | 0 | 0 | 0 | 6 |
| TestUnixAddrValidation | 0 | 0 | 0 | 0 | 2 |
| TestUnixDomainSocketExistsValidation | 0 | 0 | 0 | 0 | 5 |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 9 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 20 |
| TestMapDiveValidation | 2 | 5 | 5 | 8 | 4 |
| TestArrayDiveValidation | 2 | 9 | 9 | 26 | 9 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 0 | 0 | 0 | 0 | 5 |
| TestLongitudeValidation | 10 | 0 | 0 | 0 | 1 |
| TestLatitudeValidation | 10 | 0 | 0 | 0 | 1 |
| TestDataURIValidation | 11 | 0 | 0 | 0 | 0 |
| TestMultibyteValidation | 10 | 0 | 0 | 0 | 0 |
| TestPrintableASCIIValidation | 11 | 0 | 0 | 0 | 2 |
| TestASCIIValidation | 10 | 0 | 0 | 0 | 2 |
| TestUUID5Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDValidation | 9 | 0 | 0 | 0 | 5 |
| TestUUID5RFC4122Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4RFC4122Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3RFC4122Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDRFC4122Validation | 8 | 0 | 0 | 0 | 0 |
| TestULIDValidation | 10 | 0 | 0 | 0 | 0 |
| TestMD4Validation | 6 | 0 | 0 | 0 | 0 |
| TestMD5Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA256Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA384Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA512Validation | 6 | 0 | 0 | 0 | 0 |
| TestRIPEMD128Validation | 6 | 0 | 0 | 0 | 0 |
| TestRIPEMD160Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER128Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER160Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER192Validation | 6 | 0 | 0 | 0 | 0 |
| TestISBNValidation | 0 | 0 | 0 | 0 | 10 |
| TestISBN13Validation | 0 | 0 | 0 | 0 | 9 |
| TestISBN10Validation | 0 | 0 | 0 | 0 | 10 |
| TestISSNValidation | 0 | 0 | 0 | 0 | 7 |
| TestExcludesRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestExcludesAllValidation | 2 | 2 | 2 | 0 | 3 |
| TestExcludesValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsAnyValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsValidation | 2 | 2 | 2 | 0 | 0 |
| TestIsNeFieldValidation | 9 | 6 | 5 | 1 | 10 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsNeIgnoreCaseValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsEqFieldValidation | 9 | 6 | 5 | 1 | 11 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsEqIgnoreCaseValidation | 2 | 0 | 0 | 0 | 1 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 12 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 12 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 7 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 11 |
| TestBase32Validation | 7 | 0 | 0 | 0 | 0 |
| TestBase64Validation | 4 | 0 | 0 | 0 | 0 |
| TestBase64URLValidation | 13 | 0 | 0 | 0 | 0 |
| TestBase64RawURLValidation | 13 | 0 | 0 | 0 | 0 |
| TestFileValidation | 0 | 0 | 0 | 0 | 5 |
| TestImageValidation | 0 | 0 | 0 | 0 | 7 |
| TestMIMETypeValidation | 0 | 0 | 0 | 0 | 10 |
| TestFilePathValidation | 0 | 0 | 0 | 0 | 6 |
| TestEthereumAddressValidation | 0 | 0 | 0 | 0 | 16 |
| TestEthereumAddressChecksumValidation | 0 | 0 | 0 | 0 | 13 |
| TestBitcoinAddressValidation | 0 | 0 | 0 | 0 | 79 |
| TestBitcoinBech32AddressValidation | 0 | 0 | 0 | 0 | 20 |
| TestNoStructLevelValidation | 0 | 0 | 0 | 4 | 16 |
| TestStructOnlyValidation | 0 | 0 | 3 | 9 | 16 |
| TestGtField | 12 | 12 | 14 | 24 | 18 |
| TestLtField | 11 | 12 | 14 | 24 | 16 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 11 | 12 | 14 | 24 | 17 |
| TestGteField | 11 | 12 | 14 | 24 | 17 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 2 | 0 | 0 | 0 | 1 |
| TestIsGt | 10 | 6 | 6 | 2 | 1 |
| TestIsGte | 10 | 6 | 6 | 2 | 1 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 10 | 6 | 6 | 2 | 1 |
| TestIsLte | 10 | 6 | 6 | 2 | 1 |
| TestUrnRFC2141 | 0 | 0 | 0 | 0 | 42 |
| TestUrnRFC8141 | 0 | 0 | 0 | 0 | 44 |
| TestUrl | 44 | 0 | 0 | 0 | 1 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 1 |
| TestHttpsUrl | 42 | 0 | 0 | 0 | 1 |
| TestUri | 33 | 0 | 0 | 0 | 1 |
| TestOrigin | 0 | 0 | 0 | 0 | 76 |
| TestOrTag | 0 | 0 | 0 | 0 | 14 |
| TestCmyk | 0 | 0 | 0 | 0 | 8 |
| TestHsla | 0 | 0 | 0 | 0 | 9 |
| TestHsl | 0 | 0 | 0 | 0 | 7 |
| TestRgba | 0 | 0 | 0 | 0 | 9 |
| TestRgb | 0 | 0 | 0 | 0 | 8 |
| TestE164 | 9 | 0 | 0 | 0 | 0 |
| TestEmail | 16 | 0 | 0 | 0 | 1 |
| TestHexColor | 0 | 0 | 0 | 0 | 5 |
| TestHexadecimal | 4 | 0 | 0 | 0 | 1 |
| TestNumber | 8 | 0 | 0 | 0 | 1 |
| TestNumeric | 8 | 0 | 0 | 0 | 1 |
| TestBoolean | 6 | 0 | 0 | 0 | 2 |
| TestAlphaNumeric | 2 | 0 | 0 | 0 | 1 |
| TestAlpha | 5 | 0 | 0 | 0 | 1 |
| TestAlphaSpace | 4 | 0 | 0 | 0 | 1 |
| TestAlphaNumericSpace | 12 | 0 | 0 | 0 | 2 |
| TestStructStringValidation | 0 | 0 | 28 | 8 | 2 |
| TestStructInt32Validation | 0 | 2 | 20 | 8 | 0 |
| TestStructUint64Validation | 0 | 2 | 12 | 8 | 0 |
| TestStructFloat64Validation | 0 | 2 | 14 | 8 | 0 |
| TestStructSliceValidation | 0 | 2 | 12 | 8 | 0 |
| TestInvalidStruct | 0 | 0 | 0 | 0 | 4 |
| TestInvalidValidatorFunction | 0 | 0 | 0 | 0 | 1 |
| TestCustomFieldName | 0 | 2 | 8 | 0 | 0 |
| TestMultipleRecursiveExtractStructCache | 0 | 0 | 0 | 0 | 0 |
| TestPointerAndOmitEmpty | 0 | 5 | 5 | 10 | 4 |
| TestRequired | 0 | 0 | 0 | 0 | 2 |
| TestBoolEqual | 0 | 2 | 2 | 0 | 0 |
| TestTranslations | 0 | 1 | 1 | 0 | 2 |
| TestTranslationErrors | 0 | 0 | 0 | 0 | 0 |
| TestStructFiltered | 0 | 0 | 0 | 0 | 15 |
| TestRequiredPtr | 0 | 7 | 7 | 0 | 4 |
| TestAlphaUnicodeValidation | 11 | 0 | 0 | 0 | 0 |
| TestAlphanumericUnicodeValidation | 12 | 0 | 0 | 0 | 0 |
| TestArrayStructNamespace | 0 | 1 | 3 | 0 | 2 |
| TestMapStructNamespace | 0 | 1 | 1 | 2 | 0 |
| TestFieldLevelName | 0 | 0 | 0 | 0 | 1 |
| TestValidateStructRegisterCtx | 0 | 0 | 0 | 0 | 1 |
| TestHostnameRFC952Validation | 26 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123Validation | 31 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 25 | 0 | 0 | 0 | 0 |
| TestIsDefault | 0 | 0 | 0 | 0 | 13 |
| TestUniqueValidation | 20 | 0 | 0 | 0 | 33 |
| TestUniqueValidationStructSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationStructPtrSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationNilPtrSlice | 3 | 0 | 0 | 0 | 13 |
| TestHTMLValidation | 9 | 0 | 0 | 0 | 0 |
| TestHTMLEncodedValidation | 16 | 0 | 0 | 0 | 0 |
| TestURLEncodedValidation | 11 | 0 | 0 | 0 | 0 |
| TestKeys | 0 | 4 | 12 | 12 | 11 |
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
| TestKeyOrs | 0 | 0 | 0 | 3 | 9 |
| TestStructLevelValidationsPointerPassing | 0 | 0 | 0 | 0 | 1 |
| TestDirValidation | 0 | 0 | 0 | 0 | 7 |
| TestDirPathValidation | 0 | 0 | 0 | 0 | 6 |
| TestStartsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestStartsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestRequiredIf | 0 | 1 | 22 | 0 | 3 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 2 |
| TestRequiredUnless | 0 | 5 | 31 | 0 | 3 |
| TestSkipUnless | 0 | 2 | 27 | 0 | 3 |
| TestRequiredWith | 0 | 0 | 18 | 0 | 4 |
| TestExcludedWith | 0 | 2 | 29 | 0 | 2 |
| TestExcludedWithout | 0 | 2 | 27 | 0 | 2 |
| TestExcludedWithAll | 0 | 2 | 29 | 0 | 2 |
| TestExcludedWithoutAll | 0 | 2 | 27 | 0 | 2 |
| TestRequiredWithAll | 0 | 1 | 18 | 0 | 2 |
| TestRequiredWithout | 0 | 5 | 20 | 8 | 0 |
| TestRequiredWithoutAll | 0 | 0 | 11 | 0 | 6 |
| TestExcludedIf | 0 | 11 | 23 | 0 | 3 |
| TestExcludedUnless | 0 | 7 | 14 | 0 | 3 |
| TestLookup | 0 | 1 | 2 | 0 | 0 |
| TestAbilityToValidateNils | 0 | 0 | 0 | 0 | 2 |
| TestRequiredWithoutPointers | 0 | 2 | 4 | 0 | 0 |
| TestRequiredWithoutAllPointers | 0 | 2 | 4 | 0 | 0 |
| TestGetTag | 0 | 0 | 0 | 0 | 1 |
| TestJSONValidation | 14 | 0 | 0 | 0 | 29 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 0 | 0 | 0 | 18 |
| Test_port_validator | 0 | 23 | 23 | 0 | 6 |
| Test_port_validator_unsupported_types | 0 | 0 | 0 | 0 | 4 |
| TestLowercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestUppercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestDatetimeValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsIso3166Alpha2Validation | 0 | 0 | 0 | 0 | 3 |
| TestIsIso3166Alpha2EUValidation | 0 | 0 | 0 | 0 | 2 |
| TestIsIso31662Validation | 0 | 0 | 0 | 0 | 3 |
| TestIsIso3166Alpha3Validation | 0 | 0 | 0 | 0 | 3 |
| TestIsIso3166Alpha3EUValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsIso3166AlphaNumericValidation | 0 | 0 | 0 | 0 | 7 |
| TestIsIso3166AlphaNumericEUValidation | 0 | 0 | 0 | 0 | 5 |
| TestCountryCodeValidation | 0 | 0 | 0 | 0 | 8 |
| TestEUCountryCodeValidation | 0 | 0 | 0 | 0 | 8 |
| TestIsIso4217Validation | 0 | 0 | 0 | 0 | 12 |
| TestIsIso4217NumericValidation | 0 | 0 | 0 | 0 | 11 |
| TestTimeZoneValidation | 0 | 0 | 0 | 0 | 6 |
| TestDurationType | 0 | 2 | 2 | 0 | 0 |
| TestBCP47LanguageTagValidation | 0 | 0 | 0 | 0 | 10 |
| TestBCP47StrictLanguageTagValidation | 0 | 0 | 0 | 0 | 66 |
| TestBicIso2014FormatValidation | 0 | 0 | 0 | 0 | 10 |
| TestBicIso2022FormatValidation | 0 | 0 | 0 | 0 | 43 |
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 0 | 0 | 0 | 0 | 13 |
| TestRFC1035LabelFormatValidation | 0 | 0 | 0 | 0 | 11 |
| TestPostCodeByIso3166Alpha2 | 0 | 0 | 0 | 0 | 9 |
| TestPostCodeByIso3166Alpha2Field | 0 | 0 | 0 | 0 | 18 |
| TestPostCodeByIso3166Alpha2Field_WrongField | 0 | 0 | 0 | 0 | 2 |
| TestPostCodeByIso3166Alpha2Field_MissingParam | 0 | 0 | 0 | 0 | 2 |
| TestPostCodeByIso3166Alpha2Field_InvalidKind | 0 | 0 | 0 | 0 | 1 |
| TestValidate_ValidateMapCtx | 0 | 0 | 0 | 0 | 0 |
| TestValidate_ValidateMapCtxWithKeys | 0 | 0 | 0 | 0 | 0 |
| TestValidateMapWithCrossFieldValidators | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKey | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKeyCtx | 0 | 0 | 0 | 0 | 0 |
| TestMongoDBObjectIDFormatValidation | 6 | 0 | 0 | 0 | 0 |
| TestMongoDBConnectionStringFormatValidation | 0 | 0 | 0 | 0 | 23 |
| TestSpiceDBValueFormatValidation | 0 | 0 | 0 | 0 | 37 |
| TestCreditCardFormatValidation | 0 | 0 | 0 | 0 | 10 |
| TestLuhnChecksumValidation | 0 | 0 | 0 | 0 | 16 |
| TestMultiOrOperatorGroup | 0 | 0 | 0 | 0 | 20 |
| TestCronExpressionValidation | 0 | 0 | 0 | 0 | 17 |
| TestNestedStructValidation | 0 | 6 | 6 | 0 | 17 |
| TestTimeRequired | 0 | 1 | 1 | 0 | 0 |
| TestOmitNilAndRequired | 0 | 0 | 20 | 40 | 6 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 0 | 0 | 0 | 0 | 7 |
| TestPrivateFieldsStruct | 0 | 0 | 0 | 0 | 12 |
| TestValidateFn | 0 | 0 | 0 | 0 | 22 |
| TestMapStructBasicValidation | 0 | 1 | 1 | 0 | 0 |
| TestMapStructPointerValidation | 0 | 1 | 1 | 0 | 0 |
| TestMapStructWithKeyValidationOnly | 0 | 1 | 1 | 0 | 0 |
| TestMapStructWithKeyAndValueValidation | 0 | 1 | 1 | 0 | 0 |
| TestMapPointerStructWithNilValue | 0 | 1 | 1 | 0 | 0 |
| TestThreeLevelNestedStructs | 0 | 2 | 2 | 0 | 0 |
| TestMapStructFallbackWithKeysOnly | 0 | 3 | 3 | 0 | 0 |
| TestMapPointerStructFallback | 0 | 3 | 3 | 0 | 0 |
| TestMapNonStructValueSkipsFallback | 0 | 2 | 2 | 0 | 0 |
| TestMapSliceValueNoFallback | 0 | 2 | 2 | 0 | 0 |
| TestMapEmptyStructValueNoError | 0 | 2 | 2 | 0 | 0 |
| TestMapNestedEmptyStructs | 0 | 2 | 2 | 0 | 0 |
| TestMapEmptyValueMap | 0 | 1 | 1 | 0 | 0 |
| TestMapEmptyPointerStructValueNoError | 0 | 2 | 2 | 0 | 0 |
| TestOmitZeroWithSlices | 0 | 8 | 8 | 8 | 0 |
| TestOmitZeroWithMaps | 0 | 8 | 8 | 8 | 0 |
| TestRequiredIfWithNilBytesSlice | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 5 | 10 | 0 | 0 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
