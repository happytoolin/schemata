# Upstream validator support and speed matrix

Recorded 2026-10-21. Upstream: go-playground/validator v10.30.5.

The adapter runs **1685 cases across 69 upstream tag names** from 122 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 346 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 302 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 715 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 322 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 250 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 223 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**1663 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Unsigned integers | 195 | 104 | 42 | 91 | 32 |
| Cross-struct sibling checks | 159 | 81 | 32 | 78 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 52 | 28 | 15 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| semver | 47 | 47 | 0 | 0 | 1 |
| url | 44 | 44 | 0 | 0 | 1 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| https_url | 42 | 42 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |

## Method

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON matrix records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 37.00 | 1045.00 | 28.24× | 1 / 19 |
| dive/valid | 4.78 | 670.90 | 140.41× | 0 / 11 |
| empty | 3.15 | 62.07 | 19.69× | 0 / 0 |
| integer_bounds/high | 3.70 | 510.60 | 137.89× | 0 / 8 |
| integer_bounds/low | 3.69 | 518.30 | 140.35× | 0 / 8 |
| integer_bounds/valid | 3.01 | 165.20 | 54.92× | 0 / 1 |
| length/invalid | 6.17 | 479.10 | 77.71× | 0 / 8 |
| length/valid | 7.94 | 143.40 | 18.07× | 0 / 1 |
| multiple_rules/valid | 6.33 | 256.60 | 40.56× | 0 / 1 |
| nested/invalid | 6.18 | 1383.00 | 223.64× | 0 / 21 |
| nested/nil | 4.40 | 389.90 | 88.53× | 0 / 6 |
| nested/valid | 3.80 | 550.10 | 144.80× | 0 / 8 |
| required_pointers/nil | 6.01 | 1066.00 | 177.25× | 0 / 16 |
| required_pointers/zero | 3.35 | 385.20 | 114.99× | 0 / 6 |
| required_slice/nil | 4.10 | 515.10 | 125.73× | 0 / 8 |
| required_slice/valid | 3.00 | 142.20 | 47.37× | 0 / 1 |
| required_values/invalid | 6.12 | 1332.00 | 217.58× | 0 / 22 |
| required_values/valid | 3.70 | 273.40 | 73.87× | 0 / 3 |
| siblings/invalid | 3.73 | 624.00 | 167.29× | 0 / 11 |
| siblings/valid | 3.00 | 255.60 | 85.34× | 0 / 4 |
| slice_bounds/empty | 3.74 | 535.10 | 143.11× | 0 / 8 |
| slice_bounds/long | 3.64 | 567.50 | 155.82× | 0 / 8 |
| slice_bounds/valid | 2.85 | 185.30 | 65.04× | 0 / 1 |
| string_bounds/empty | 5.42 | 422.60 | 78.04× | 0 / 8 |
| string_bounds/long | 10.19 | 541.40 | 53.13× | 0 / 8 |
| string_bounds/valid | 7.46 | 174.00 | 23.34× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 13.07 | 918.10 | 70.24× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 9.69 | 608.20 | 62.76× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 10.87 | 269.60 | 24.80× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 8.68 | 247.00 | 28.47× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 152.30 | 5292.00 | 34.75× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 9.53 | 3163.00 | 332.04× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 54.04 | 1607.00 | 29.74× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 9.17 | 1473.00 | 160.65× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 11.25 | 743.30 | 66.07× | 0 / 12 |
| TestBoolEqual/invalid/Check | 9.17 | 472.20 | 51.48× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 9.81 | 118.70 | 12.10× | 0 / 1 |
| TestBoolEqual/valid/Check | 8.94 | 107.30 | 12.00× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 15.00 | 749.90 | 49.99× | 0 / 12 |
| TestChangeTag/invalid/Check | 8.41 | 488.50 | 58.11× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 12.60 | 169.90 | 13.48× | 0 / 1 |
| TestChangeTag/valid/Check | 11.56 | 165.40 | 14.31× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 41.96 | 850.60 | 20.27× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 39.71 | 566.70 | 14.27× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 25.86 | 299.50 | 11.58× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 25.45 | 276.00 | 10.84× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 14.26 | 805.10 | 56.46× | 0 / 14 |
| TestContainsValidation/invalid/Check | 11.25 | 530.60 | 47.16× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 12.94 | 228.10 | 17.63× | 0 / 3 |
| TestContainsValidation/valid/Check | 11.75 | 262.30 | 22.32× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 11.60 | 1144.00 | 98.62× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.50 | 1006.00 | 105.87× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 11.29 | 635.50 | 56.29× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 10.47 | 564.90 | 53.95× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 13.78 | 1447.00 | 105.01× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 9.70 | 983.40 | 101.34× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 12.70 | 667.30 | 52.54× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 11.23 | 626.90 | 55.82× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 15.65 | 2466.00 | 157.57× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 10.01 | 1426.00 | 142.46× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 11.58 | 107.50 | 9.28× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 8.42 | 100.80 | 11.98× | 0 / 0 |
| TestDurationType/valid/AllIssues | 11.52 | 196.40 | 17.05× | 0 / 1 |
| TestDurationType/valid/Check | 9.14 | 181.60 | 19.87× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 10.75 | 859.70 | 79.97× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 8.98 | 570.60 | 63.56× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 9.51 | 220.30 | 23.17× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 9.71 | 229.90 | 23.67× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 11.63 | 748.70 | 64.38× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 8.01 | 496.00 | 61.91× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 10.64 | 240.40 | 22.59× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 8.99 | 239.50 | 26.63× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 12.07 | 1356.00 | 112.34× | 0 / 16 |
| TestExcludedIf/invalid/Check | 9.54 | 877.40 | 91.97× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 12.11 | 535.50 | 44.22× | 0 / 5 |
| TestExcludedIf/valid/Check | 9.71 | 585.30 | 60.25× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 12.23 | 1192.00 | 97.47× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 9.18 | 806.50 | 87.84× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 11.13 | 492.70 | 44.27× | 0 / 4 |
| TestExcludedUnless/valid/Check | 9.85 | 458.50 | 46.54× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 18.07 | 6419.00 | 355.23× | 0 / 64 |
| TestExcludedWith/invalid/Check | 9.56 | 5713.00 | 597.53× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 11.84 | 3811.00 | 321.88× | 0 / 30 |
| TestExcludedWith/valid/Check | 10.06 | 3682.00 | 366.00× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 17.56 | 8500.00 | 484.05× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 8.87 | 8469.00 | 954.79× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 12.38 | 3895.00 | 314.62× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 9.38 | 3813.00 | 406.46× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 18.69 | 6809.00 | 364.31× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 8.01 | 5847.00 | 729.60× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 11.49 | 3208.00 | 279.20× | 0 / 29 |
| TestExcludedWithout/valid/Check | 9.00 | 3554.00 | 394.76× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 19.89 | 8107.00 | 407.59× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 9.22 | 7788.00 | 845.05× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 11.97 | 3944.00 | 329.49× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 9.38 | 4004.00 | 426.96× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 28.74 | 967.90 | 33.68× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 23.98 | 640.60 | 26.71× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 40.99 | 286.00 | 6.98× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 40.64 | 290.10 | 7.14× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 13.41 | 875.40 | 65.28× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 13.08 | 557.60 | 42.63× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 13.33 | 256.20 | 19.22× | 0 / 3 |
| TestExcludesValidation/valid/Check | 11.22 | 243.20 | 21.68× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 12.21 | 643.80 | 52.73× | 0 / 10 |
| TestExistsValidation/invalid/Check | 9.22 | 369.20 | 40.05× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 11.01 | 142.10 | 12.91× | 0 / 2 |
| TestExistsValidation/valid/Check | 8.45 | 131.80 | 15.60× | 0 / 2 |
| TestGtField/invalid/AllIssues | 29.69 | 1139.00 | 38.36× | 0 / 16 |
| TestGtField/invalid/Check | 24.60 | 713.60 | 29.01× | 0 / 11 |
| TestGtField/valid/AllIssues | 28.71 | 485.70 | 16.92× | 0 / 4 |
| TestGtField/valid/Check | 28.57 | 445.90 | 15.61× | 0 / 4 |
| TestGteField/invalid/AllIssues | 33.18 | 1155.00 | 34.81× | 0 / 16 |
| TestGteField/invalid/Check | 31.20 | 867.70 | 27.81× | 0 / 11 |
| TestGteField/valid/AllIssues | 27.24 | 451.00 | 16.56× | 0 / 4 |
| TestGteField/valid/Check | 23.68 | 455.20 | 19.22× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 236.20 | 7658.00 | 32.42× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 9.88 | 5095.00 | 515.48× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 9.33 | 230.10 | 24.65× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 8.73 | 217.80 | 24.96× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 11.53 | 862.30 | 74.79× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.75 | 651.30 | 74.40× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 10.65 | 343.80 | 32.28× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.87 | 325.10 | 36.67× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 12.00 | 704.00 | 58.67× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 7.77 | 426.60 | 54.92× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 8.19 | 107.50 | 13.12× | 0 / 1 |
| TestIsEqValidation/valid/Check | 7.26 | 119.40 | 16.43× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 23.96 | 576.70 | 24.07× | 0 / 12 |
| TestIsGt/invalid/Check | 16.65 | 490.20 | 29.44× | 0 / 7 |
| TestIsGt/valid/AllIssues | 23.72 | 197.60 | 8.33× | 0 / 1 |
| TestIsGt/valid/Check | 14.84 | 188.00 | 12.67× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 31.59 | 785.20 | 24.86× | 0 / 12 |
| TestIsGte/invalid/Check | 30.39 | 532.50 | 17.52× | 0 / 7 |
| TestIsGte/valid/AllIssues | 19.78 | 196.20 | 9.92× | 0 / 1 |
| TestIsGte/valid/Check | 16.45 | 181.10 | 11.01× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 24.17 | 784.40 | 32.45× | 0 / 12 |
| TestIsLt/invalid/Check | 21.31 | 506.10 | 23.75× | 0 / 7 |
| TestIsLt/valid/AllIssues | 24.23 | 227.30 | 9.38× | 0 / 1 |
| TestIsLt/valid/Check | 19.23 | 174.80 | 9.09× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 24.09 | 611.60 | 25.39× | 0 / 12 |
| TestIsLte/invalid/Check | 20.97 | 378.50 | 18.05× | 0 / 7 |
| TestIsLte/valid/AllIssues | 14.77 | 165.10 | 11.18× | 0 / 1 |
| TestIsLte/valid/Check | 14.14 | 144.30 | 10.21× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 11.72 | 1027.00 | 87.63× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 7.56 | 630.50 | 83.36× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 11.64 | 314.90 | 27.05× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 10.51 | 335.80 | 31.95× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.91 | 793.40 | 72.72× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 9.53 | 488.90 | 51.33× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 10.96 | 170.20 | 15.53× | 0 / 1 |
| TestIsNeValidation/valid/Check | 9.22 | 165.90 | 17.99× | 0 / 1 |
| TestKeys/invalid/AllIssues | 237.20 | 3432.00 | 14.47× | 1 / 38 |
| TestKeys/invalid/Check | 35.47 | 2990.00 | 84.30× | 0 / 37 |
| TestKeys/valid/AllIssues | 133.60 | 1799.00 | 13.47× | 0 / 22 |
| TestKeys/valid/Check | 146.90 | 1951.00 | 13.28× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 12.29 | 738.60 | 60.10× | 0 / 12 |
| TestLenValidation/invalid/Check | 8.25 | 481.80 | 58.39× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 10.87 | 148.70 | 13.68× | 0 / 1 |
| TestLenValidation/valid/Check | 8.99 | 137.90 | 15.34× | 0 / 1 |
| TestLookup/valid/AllIssues | 10.38 | 681.50 | 65.66× | 0 / 8 |
| TestLookup/valid/Check | 8.87 | 612.50 | 69.05× | 0 / 8 |
| TestLtField/invalid/AllIssues | 31.21 | 1069.00 | 34.25× | 0 / 16 |
| TestLtField/invalid/Check | 18.49 | 768.10 | 41.54× | 0 / 11 |
| TestLtField/valid/AllIssues | 30.04 | 459.90 | 15.31× | 0 / 4 |
| TestLtField/valid/Check | 25.40 | 473.10 | 18.63× | 0 / 4 |
| TestLteField/invalid/AllIssues | 36.22 | 1343.00 | 37.08× | 0 / 16 |
| TestLteField/invalid/Check | 19.62 | 781.10 | 39.81× | 0 / 11 |
| TestLteField/valid/AllIssues | 27.17 | 454.50 | 16.73× | 0 / 4 |
| TestLteField/valid/Check | 24.11 | 447.40 | 18.56× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 154.50 | 1733.00 | 11.22× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 58.90 | 1772.00 | 30.08× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 71.80 | 1858.00 | 25.88× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 66.04 | 1697.00 | 25.70× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 55.71 | 673.90 | 12.10× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 65.59 | 597.30 | 9.11× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 99.47 | 992.80 | 9.98× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 54.02 | 919.20 | 17.02× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 56.63 | 595.70 | 10.52× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 52.75 | 586.00 | 11.11× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 12.96 | 194.30 | 14.99× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 14.66 | 178.40 | 12.17× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 154.70 | 1386.00 | 8.96× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 46.36 | 1388.00 | 29.94× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 94.39 | 1171.00 | 12.41× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 103.30 | 1121.00 | 10.85× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 62.25 | 1070.00 | 17.19× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 51.18 | 951.60 | 18.59× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 58.32 | 572.20 | 9.81× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 57.65 | 595.10 | 10.32× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 105.50 | 1302.00 | 12.34× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 49.41 | 1066.00 | 21.57× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 76.47 | 669.70 | 8.76× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 68.35 | 619.30 | 9.06× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 58.66 | 529.80 | 9.03× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 58.38 | 473.30 | 8.11× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 112.30 | 1023.00 | 9.11× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 49.08 | 950.00 | 19.36× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 56.11 | 599.20 | 10.68× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 58.52 | 596.70 | 10.20× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 114.60 | 1143.00 | 9.97× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 60.50 | 996.60 | 16.47× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 122.80 | 1213.00 | 9.88× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 57.94 | 998.80 | 17.24× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 59.50 | 796.20 | 13.38× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 60.55 | 794.40 | 13.12× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 121.60 | 1677.00 | 13.79× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 55.46 | 1671.00 | 30.13× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 103.00 | 1100.00 | 10.68× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 49.94 | 1025.00 | 20.52× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 104.40 | 1159.00 | 11.10× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 55.82 | 1505.00 | 26.96× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 87.64 | 938.00 | 10.70× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 42.04 | 843.50 | 20.06× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 8.30 | 757.50 | 91.25× | 0 / 12 |
| TestMaxValidation/invalid/Check | 5.84 | 344.60 | 59.01× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 11.84 | 189.20 | 15.98× | 0 / 1 |
| TestMaxValidation/valid/Check | 8.20 | 156.90 | 19.15× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 13.32 | 860.90 | 64.63× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 9.43 | 506.50 | 53.71× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 10.32 | 223.00 | 21.61× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 9.42 | 216.90 | 23.03× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 12.37 | 942.40 | 76.18× | 0 / 12 |
| TestMinValidation/invalid/Check | 9.31 | 588.80 | 63.21× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 11.02 | 177.30 | 16.09× | 0 / 1 |
| TestMinValidation/valid/Check | 10.70 | 169.70 | 15.86× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 68.68 | 1973.00 | 28.73× | 1 / 27 |
| TestNameNamespace/invalid/Check | 9.29 | 1340.00 | 144.30× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 14.32 | 854.20 | 59.65× | 0 / 12 |
| TestNameNamespace/valid/Check | 9.51 | 1014.00 | 106.62× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 10.90 | 975.90 | 89.53× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 9.34 | 829.50 | 88.85× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 11.65 | 529.00 | 45.41× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 8.29 | 493.50 | 59.52× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 12.33 | 708.90 | 57.49× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 9.31 | 377.30 | 40.53× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 13.99 | 221.90 | 15.86× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 9.65 | 192.00 | 19.89× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 16.57 | 1086.00 | 65.54× | 0 / 14 |
| TestOmitZero/invalid/Check | 14.10 | 671.00 | 47.59× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 34.48 | 272.40 | 7.90× | 0 / 1 |
| TestOmitZero/valid/Check | 38.33 | 276.30 | 7.21× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 13.56 | 642.10 | 47.35× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 10.95 | 480.60 | 43.89× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 11.41 | 129.40 | 11.34× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 9.78 | 124.20 | 12.70× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 12.79 | 817.60 | 63.92× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 9.94 | 531.70 | 53.51× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 11.50 | 193.60 | 16.83× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 9.48 | 202.40 | 21.36× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 13.36 | 808.20 | 60.49× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 9.67 | 538.40 | 55.68× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 10.77 | 107.40 | 9.97× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 8.83 | 88.78 | 10.05× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 11.67 | 214.60 | 18.39× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 10.01 | 238.40 | 23.82× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 13.49 | 1409.00 | 104.45× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 10.81 | 1231.00 | 113.88× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 13.56 | 1077.00 | 79.42× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 8.74 | 913.30 | 104.46× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 12.37 | 609.70 | 49.29× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 10.31 | 605.30 | 58.71× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 12.66 | 749.40 | 59.19× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 9.40 | 473.10 | 50.31× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 10.91 | 140.10 | 12.84× | 0 / 1 |
| TestRequiredPtr/valid/Check | 11.07 | 143.50 | 12.96× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 13.38 | 1544.00 | 115.40× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 9.92 | 1243.00 | 125.29× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 10.63 | 494.20 | 46.49× | 0 / 5 |
| TestRequiredUnless/valid/Check | 9.65 | 434.70 | 45.05× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 13.00 | 3840.00 | 295.38× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 10.45 | 4090.00 | 391.39× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 14.31 | 3762.00 | 262.89× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 11.60 | 3161.00 | 272.50× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 13.45 | 1346.00 | 100.07× | 0 / 11 |
| TestRequiredWithout/valid/Check | 13.80 | 1193.00 | 86.45× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 11.42 | 520.50 | 45.58× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 8.20 | 574.50 | 70.03× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 11.69 | 543.80 | 46.52× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 9.12 | 579.70 | 63.58× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 13.04 | 1218.00 | 93.40× | 0 / 15 |
| TestSkipUnless/invalid/Check | 10.03 | 797.40 | 79.50× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 13.43 | 1002.00 | 74.61× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 8.62 | 573.80 | 66.56× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 10.03 | 262.80 | 26.20× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 8.73 | 251.60 | 28.82× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 11.40 | 794.60 | 69.70× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 8.05 | 523.90 | 65.11× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 9.50 | 225.90 | 23.78× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.84 | 234.50 | 29.93× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 15.74 | 3790.00 | 240.79× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 9.98 | 2625.00 | 263.08× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 11.43 | 589.70 | 51.59× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 8.51 | 583.80 | 68.59× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 20.61 | 6143.00 | 298.06× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 8.18 | 3613.00 | 441.69× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 10.18 | 828.40 | 81.38× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 9.09 | 766.40 | 84.36× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 14.76 | 3994.00 | 270.60× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 8.36 | 2242.00 | 268.05× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 10.21 | 614.70 | 60.21× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 8.15 | 596.60 | 73.22× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 190.30 | 2185.00 | 11.48× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 81.27 | 2113.00 | 26.00× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 101.20 | 1631.00 | 16.12× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 110.10 | 1640.00 | 14.90× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 12.33 | 733.30 | 59.47× | 0 / 12 |
| TestTimeRequired/invalid/Check | 9.35 | 467.20 | 49.99× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 16.07 | 773.60 | 48.14× | 0 / 12 |
| TestTranslations/invalid/Check | 10.95 | 499.10 | 45.58× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 15.98 | 952.80 | 59.62× | 0 / 12 |
| TestValuerInterface/invalid/Check | 9.98 | 591.00 | 59.24× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 12.12 | 412.90 | 34.07× | 0 / 3 |
| TestValuerInterface/valid/Check | 9.87 | 373.10 | 37.82× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 13.27 | 353.50 | 26.64× | 0 / 3 |
| eq/invalid/Check | 8.38 | 313.20 | 37.36× | 0 / 3 |
| eq/valid/AllIssues | 10.51 | 102.30 | 9.73× | 0 / 0 |
| eq/valid/Check | 9.14 | 85.02 | 9.31× | 0 / 0 |
| eqfield/invalid/AllIssues | 13.40 | 395.00 | 29.48× | 0 / 3 |
| eqfield/invalid/Check | 9.72 | 309.00 | 31.80× | 0 / 3 |
| eqfield/valid/AllIssues | 11.12 | 84.79 | 7.63× | 0 / 0 |
| eqfield/valid/Check | 9.17 | 80.22 | 8.75× | 0 / 0 |
| gt/invalid/AllIssues | 12.49 | 408.30 | 32.69× | 0 / 3 |
| gt/invalid/Check | 9.61 | 328.40 | 34.18× | 0 / 3 |
| gt/valid/AllIssues | 11.52 | 101.50 | 8.81× | 0 / 0 |
| gt/valid/Check | 9.21 | 95.99 | 10.42× | 0 / 0 |
| gte/invalid/AllIssues | 12.56 | 352.00 | 28.03× | 0 / 3 |
| gte/invalid/Check | 9.64 | 418.20 | 43.36× | 0 / 3 |
| gte/valid/AllIssues | 11.35 | 118.80 | 10.47× | 0 / 0 |
| gte/valid/Check | 8.81 | 121.90 | 13.83× | 0 / 0 |
| gtefield/invalid/AllIssues | 11.37 | 359.60 | 31.63× | 0 / 3 |
| gtefield/invalid/Check | 8.96 | 349.20 | 38.95× | 0 / 3 |
| gtefield/valid/AllIssues | 10.61 | 105.40 | 9.93× | 0 / 0 |
| gtefield/valid/Check | 8.23 | 77.37 | 9.40× | 0 / 0 |
| gtfield/invalid/AllIssues | 12.51 | 353.10 | 28.23× | 0 / 3 |
| gtfield/invalid/Check | 8.05 | 339.30 | 42.13× | 0 / 3 |
| gtfield/valid/AllIssues | 12.19 | 85.64 | 7.03× | 0 / 0 |
| gtfield/valid/Check | 8.93 | 77.70 | 8.70× | 0 / 0 |
| len/invalid/AllIssues | 12.79 | 395.00 | 30.88× | 0 / 3 |
| len/invalid/Check | 9.08 | 328.60 | 36.18× | 0 / 3 |
| len/valid/AllIssues | 13.06 | 121.30 | 9.29× | 0 / 0 |
| len/valid/Check | 9.59 | 107.30 | 11.19× | 0 / 0 |
| lt/invalid/AllIssues | 13.53 | 403.70 | 29.84× | 0 / 3 |
| lt/invalid/Check | 11.16 | 370.90 | 33.23× | 0 / 3 |
| lt/valid/AllIssues | 11.50 | 114.00 | 9.91× | 0 / 0 |
| lt/valid/Check | 10.07 | 106.30 | 10.56× | 0 / 0 |
| lte/invalid/AllIssues | 13.38 | 421.00 | 31.46× | 0 / 3 |
| lte/invalid/Check | 9.10 | 360.40 | 39.61× | 0 / 3 |
| lte/valid/AllIssues | 12.24 | 117.00 | 9.56× | 0 / 0 |
| lte/valid/Check | 9.43 | 113.50 | 12.04× | 0 / 0 |
| ltefield/invalid/AllIssues | 12.15 | 375.80 | 30.93× | 0 / 3 |
| ltefield/invalid/Check | 11.42 | 358.90 | 31.43× | 0 / 3 |
| ltefield/valid/AllIssues | 11.25 | 87.44 | 7.77× | 0 / 0 |
| ltefield/valid/Check | 9.01 | 80.19 | 8.91× | 0 / 0 |
| ltfield/invalid/AllIssues | 11.83 | 332.80 | 28.13× | 0 / 3 |
| ltfield/invalid/Check | 8.80 | 313.90 | 35.65× | 0 / 3 |
| ltfield/valid/AllIssues | 9.81 | 75.07 | 7.65× | 0 / 0 |
| ltfield/valid/Check | 9.49 | 78.63 | 8.28× | 0 / 0 |
| max/invalid/AllIssues | 11.74 | 364.80 | 31.07× | 0 / 3 |
| max/invalid/Check | 7.75 | 313.60 | 40.44× | 0 / 3 |
| max/valid/AllIssues | 11.51 | 110.30 | 9.58× | 0 / 0 |
| max/valid/Check | 8.07 | 107.40 | 13.31× | 0 / 0 |
| min/invalid/AllIssues | 11.95 | 377.20 | 31.56× | 0 / 3 |
| min/invalid/Check | 8.57 | 321.20 | 37.47× | 0 / 3 |
| min/valid/AllIssues | 11.18 | 113.70 | 10.17× | 0 / 0 |
| min/valid/Check | 9.31 | 109.50 | 11.77× | 0 / 0 |
| ne/invalid/AllIssues | 12.73 | 366.30 | 28.77× | 0 / 3 |
| ne/invalid/Check | 8.99 | 326.30 | 36.29× | 0 / 3 |
| ne/valid/AllIssues | 11.40 | 90.07 | 7.90× | 0 / 0 |
| ne/valid/Check | 9.28 | 86.30 | 9.30× | 0 / 0 |
| nefield/invalid/AllIssues | 11.71 | 401.00 | 34.24× | 0 / 3 |
| nefield/invalid/Check | 9.61 | 315.20 | 32.81× | 0 / 3 |
| nefield/valid/AllIssues | 9.94 | 90.77 | 9.13× | 0 / 0 |
| nefield/valid/Check | 8.37 | 75.86 | 9.06× | 0 / 0 |
| omitempty/valid/AllIssues | 10.20 | 69.14 | 6.78× | 0 / 0 |
| omitempty/valid/Check | 7.78 | 62.84 | 8.08× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 11.87 | 932.60 | 78.57× | 0 / 12 |
| excluded_if/invalid/Check | 6.42 | 528.30 | 82.32× | 0 / 9 |
| excluded_if/valid/AllIssues | 9.77 | 413.40 | 42.32× | 0 / 3 |
| excluded_if/valid/Check | 9.17 | 387.70 | 42.27× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 11.50 | 865.40 | 75.25× | 0 / 12 |
| excluded_unless/invalid/Check | 9.20 | 654.00 | 71.09× | 0 / 9 |
| excluded_unless/valid/AllIssues | 10.63 | 366.40 | 34.47× | 0 / 3 |
| excluded_unless/valid/Check | 8.10 | 384.40 | 47.49× | 0 / 3 |
| excluded_with/invalid/AllIssues | 12.49 | 1294.00 | 103.60× | 0 / 12 |
| excluded_with/invalid/Check | 7.95 | 650.40 | 81.80× | 0 / 9 |
| excluded_with/valid/AllIssues | 13.53 | 447.50 | 33.07× | 0 / 3 |
| excluded_with/valid/Check | 8.98 | 419.40 | 46.70× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 14.46 | 1097.00 | 75.86× | 0 / 14 |
| excluded_with_all/invalid/Check | 9.72 | 1057.00 | 108.73× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 12.01 | 477.00 | 39.72× | 0 / 4 |
| excluded_with_all/valid/Check | 9.76 | 539.60 | 55.26× | 0 / 4 |
| excluded_without/invalid/AllIssues | 10.98 | 912.10 | 83.07× | 0 / 12 |
| excluded_without/invalid/Check | 9.44 | 695.50 | 73.69× | 0 / 9 |
| excluded_without/valid/AllIssues | 10.24 | 430.70 | 42.06× | 0 / 3 |
| excluded_without/valid/Check | 8.59 | 417.60 | 48.63× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 13.89 | 1092.00 | 78.62× | 0 / 13 |
| excluded_without_all/invalid/Check | 9.09 | 867.80 | 95.48× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 10.50 | 466.20 | 44.40× | 0 / 3 |
| excluded_without_all/valid/Check | 10.10 | 476.00 | 47.13× | 0 / 3 |
| required_if/invalid/AllIssues | 12.48 | 1017.00 | 81.49× | 0 / 12 |
| required_if/invalid/Check | 9.09 | 823.20 | 90.54× | 0 / 9 |
| required_if/valid/AllIssues | 11.52 | 405.90 | 35.23× | 0 / 2 |
| required_if/valid/Check | 9.86 | 361.60 | 36.69× | 0 / 2 |
| required_unless/invalid/AllIssues | 12.01 | 833.30 | 69.38× | 0 / 12 |
| required_unless/invalid/Check | 8.85 | 738.30 | 83.46× | 0 / 9 |
| required_unless/valid/AllIssues | 10.84 | 371.90 | 34.31× | 0 / 3 |
| required_unless/valid/Check | 8.71 | 359.50 | 41.26× | 0 / 3 |
| required_with/invalid/AllIssues | 13.05 | 979.80 | 75.08× | 0 / 12 |
| required_with/invalid/Check | 8.23 | 808.80 | 98.32× | 0 / 9 |
| required_with/valid/AllIssues | 12.47 | 454.80 | 36.47× | 0 / 3 |
| required_with/valid/Check | 10.00 | 419.40 | 41.94× | 0 / 3 |
| required_with_all/invalid/AllIssues | 13.04 | 1257.00 | 96.40× | 0 / 15 |
| required_with_all/invalid/Check | 12.59 | 1059.00 | 84.11× | 0 / 12 |
| required_with_all/valid/AllIssues | 11.77 | 505.50 | 42.95× | 0 / 3 |
| required_with_all/valid/Check | 9.09 | 490.50 | 53.94× | 0 / 3 |
| required_without/invalid/AllIssues | 12.59 | 891.20 | 70.79× | 0 / 11 |
| required_without/invalid/Check | 9.50 | 715.80 | 75.35× | 0 / 8 |
| required_without/valid/AllIssues | 11.40 | 415.80 | 36.47× | 0 / 3 |
| required_without/valid/Check | 9.87 | 392.50 | 39.78× | 0 / 3 |
| required_without_all/invalid/AllIssues | 12.02 | 1043.00 | 86.77× | 0 / 12 |
| required_without_all/invalid/Check | 9.56 | 581.70 | 60.83× | 0 / 9 |
| required_without_all/valid/AllIssues | 12.21 | 397.20 | 32.53× | 0 / 4 |
| required_without_all/valid/Check | 9.09 | 371.40 | 40.88× | 0 / 4 |
| skip_unless/invalid/AllIssues | 13.68 | 961.20 | 70.26× | 0 / 11 |
| skip_unless/invalid/Check | 9.26 | 757.00 | 81.75× | 0 / 8 |
| skip_unless/valid/AllIssues | 11.81 | 380.90 | 32.25× | 0 / 2 |
| skip_unless/valid/Check | 9.01 | 402.80 | 44.73× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 145.30 | 1273.00 | 8.76× | 0 / 14 |
| dive/invalid/Check | 54.43 | 1340.00 | 24.62× | 0 / 13 |
| dive/valid/AllIssues | 56.31 | 689.20 | 12.24× | 0 / 7 |
| dive/valid/Check | 59.02 | 687.80 | 11.65× | 0 / 7 |
| excluded_with/invalid/AllIssues | 11.59 | 630.90 | 54.43× | 0 / 8 |
| excluded_with/invalid/Check | 9.35 | 618.00 | 66.10× | 0 / 7 |
| excluded_with/valid/AllIssues | 10.38 | 304.50 | 29.34× | 0 / 2 |
| excluded_with/valid/Check | 9.68 | 298.70 | 30.84× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 11.69 | 879.70 | 75.25× | 0 / 10 |
| excluded_with_all/invalid/Check | 7.69 | 759.30 | 98.76× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 8.74 | 383.00 | 43.81× | 0 / 3 |
| excluded_with_all/valid/Check | 7.70 | 364.50 | 47.35× | 0 / 3 |
| excluded_without/invalid/AllIssues | 11.31 | 642.00 | 56.76× | 0 / 8 |
| excluded_without/invalid/Check | 8.36 | 550.50 | 65.87× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.95 | 291.10 | 29.27× | 0 / 2 |
| excluded_without/valid/Check | 9.02 | 271.50 | 30.10× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 11.07 | 859.20 | 77.62× | 0 / 10 |
| excluded_without_all/invalid/Check | 8.82 | 843.10 | 95.62× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 10.78 | 346.10 | 32.11× | 0 / 2 |
| excluded_without_all/valid/Check | 10.51 | 313.60 | 29.84× | 0 / 2 |
| gt/invalid/AllIssues | 71.79 | 1189.00 | 16.56× | 0 / 12 |
| gt/invalid/Check | 27.53 | 952.40 | 34.59× | 0 / 11 |
| gt/valid/AllIssues | 23.18 | 297.90 | 12.85× | 0 / 2 |
| gt/valid/Check | 25.04 | 303.00 | 12.10× | 0 / 2 |
| gte/invalid/AllIssues | 12.38 | 423.20 | 34.18× | 0 / 4 |
| gte/invalid/Check | 9.60 | 291.60 | 30.39× | 0 / 3 |
| gte/valid/AllIssues | 9.34 | 85.85 | 9.19× | 0 / 0 |
| gte/valid/Check | 9.21 | 71.52 | 7.77× | 0 / 0 |
| len/invalid/AllIssues | 49.70 | 856.30 | 17.23× | 0 / 9 |
| len/invalid/Check | 28.88 | 730.70 | 25.30× | 0 / 8 |
| len/valid/AllIssues | 11.95 | 92.55 | 7.74× | 0 / 0 |
| len/valid/Check | 9.45 | 72.97 | 7.72× | 0 / 0 |
| lt/invalid/AllIssues | 11.81 | 404.90 | 34.28× | 0 / 4 |
| lt/invalid/Check | 9.60 | 332.40 | 34.64× | 0 / 3 |
| lte/invalid/AllIssues | 11.62 | 457.20 | 39.35× | 0 / 4 |
| lte/invalid/Check | 10.05 | 339.30 | 33.76× | 0 / 3 |
| min/invalid/AllIssues | 14.10 | 431.20 | 30.58× | 0 / 4 |
| min/invalid/Check | 9.48 | 356.00 | 37.54× | 0 / 3 |
| min/valid/AllIssues | 12.99 | 87.66 | 6.75× | 0 / 0 |
| min/valid/Check | 8.67 | 74.63 | 8.60× | 0 / 0 |
| omitempty/invalid/AllIssues | 13.21 | 406.30 | 30.76× | 0 / 4 |
| omitempty/invalid/Check | 8.79 | 330.10 | 37.58× | 0 / 3 |
| omitempty/valid/AllIssues | 11.51 | 95.87 | 8.33× | 0 / 0 |
| omitempty/valid/Check | 10.28 | 75.40 | 7.33× | 0 / 0 |
| omitzero/invalid/AllIssues | 11.61 | 498.40 | 42.93× | 0 / 4 |
| omitzero/invalid/Check | 9.34 | 387.60 | 41.51× | 0 / 3 |
| omitzero/valid/AllIssues | 12.08 | 84.74 | 7.01× | 0 / 0 |
| omitzero/valid/Check | 9.36 | 87.74 | 9.37× | 0 / 0 |
| required/invalid/AllIssues | 90.41 | 1128.00 | 12.48× | 0 / 12 |
| required/invalid/Check | 35.33 | 939.40 | 26.59× | 0 / 11 |
| required/valid/AllIssues | 11.20 | 80.15 | 7.16× | 0 / 0 |
| required/valid/Check | 8.67 | 70.67 | 8.15× | 0 / 0 |
| required_if/invalid/AllIssues | 14.45 | 787.80 | 54.52× | 0 / 8 |
| required_if/invalid/Check | 9.58 | 623.90 | 65.15× | 0 / 7 |
| required_if/valid/AllIssues | 12.63 | 386.30 | 30.59× | 0 / 2 |
| required_if/valid/Check | 10.65 | 338.50 | 31.78× | 0 / 2 |
| required_unless/invalid/AllIssues | 13.90 | 745.40 | 53.63× | 0 / 7 |
| required_unless/invalid/Check | 9.12 | 563.90 | 61.82× | 0 / 6 |
| required_unless/valid/AllIssues | 10.85 | 335.80 | 30.95× | 0 / 2 |
| required_unless/valid/Check | 9.63 | 370.90 | 38.50× | 0 / 2 |
| required_with/invalid/AllIssues | 11.53 | 718.80 | 62.34× | 0 / 9 |
| required_with/invalid/Check | 8.61 | 629.60 | 73.09× | 0 / 8 |
| required_with/valid/AllIssues | 9.44 | 312.40 | 33.08× | 0 / 2 |
| required_with/valid/Check | 10.05 | 305.90 | 30.44× | 0 / 2 |
| required_with_all/invalid/AllIssues | 13.36 | 786.80 | 58.89× | 0 / 9 |
| required_with_all/invalid/Check | 8.32 | 621.40 | 74.68× | 0 / 8 |
| required_with_all/valid/AllIssues | 12.16 | 368.30 | 30.29× | 0 / 2 |
| required_with_all/valid/Check | 8.57 | 374.50 | 43.67× | 0 / 2 |
| required_without/valid/AllIssues | 12.75 | 308.90 | 24.23× | 0 / 2 |
| required_without/valid/Check | 9.24 | 328.40 | 35.55× | 0 / 2 |
| required_without_all/valid/AllIssues | 11.02 | 348.50 | 31.62× | 0 / 2 |
| required_without_all/valid/Check | 9.63 | 336.30 | 34.91× | 0 / 2 |
| skip_unless/invalid/AllIssues | 11.45 | 646.70 | 56.48× | 0 / 9 |
| skip_unless/invalid/Check | 8.37 | 656.80 | 78.50× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.48 | 281.30 | 29.67× | 0 / 1 |
| skip_unless/valid/Check | 8.57 | 255.10 | 29.76× | 0 / 1 |
| unique/invalid/AllIssues | 57.00 | 670.70 | 11.77× | 0 / 8 |
| unique/invalid/Check | 58.46 | 581.30 | 9.94× | 0 / 7 |
| unique/valid/AllIssues | 60.15 | 443.60 | 7.37× | 0 / 4 |
| unique/valid/Check | 52.03 | 447.00 | 8.59× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 13.31 | 1079.00 | 81.07× | 0 / 14 |
| eqcsfield/invalid/Check | 10.21 | 819.00 | 80.22× | 0 / 11 |
| eqcsfield/valid/AllIssues | 15.03 | 353.50 | 23.52× | 0 / 2 |
| eqcsfield/valid/Check | 10.30 | 336.00 | 32.62× | 0 / 2 |
| eqfield/invalid/AllIssues | 12.93 | 611.70 | 47.31× | 0 / 8 |
| eqfield/invalid/Check | 10.75 | 554.40 | 51.57× | 0 / 8 |
| eqfield/valid/AllIssues | 13.30 | 229.20 | 17.23× | 0 / 2 |
| eqfield/valid/Check | 11.08 | 234.50 | 21.16× | 0 / 2 |
| gt/invalid/AllIssues | 90.79 | 1882.00 | 20.73× | 1 / 31 |
| gt/invalid/Check | 31.05 | 1647.00 | 53.04× | 0 / 28 |
| gt/valid/AllIssues | 45.61 | 198.70 | 4.36× | 0 / 1 |
| gt/valid/Check | 42.58 | 207.80 | 4.88× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.40 | 858.40 | 75.30× | 0 / 14 |
| gtcsfield/invalid/Check | 8.95 | 828.20 | 92.58× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.40 | 500.40 | 48.12× | 0 / 5 |
| gtcsfield/valid/Check | 7.06 | 368.90 | 52.22× | 0 / 5 |
| gte/invalid/AllIssues | 45.81 | 444.10 | 9.69× | 0 / 4 |
| gte/invalid/Check | 40.15 | 393.00 | 9.79× | 0 / 4 |
| gte/valid/AllIssues | 48.36 | 218.40 | 4.52× | 0 / 1 |
| gte/valid/Check | 45.96 | 209.30 | 4.55× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 11.01 | 901.50 | 81.88× | 0 / 14 |
| gtecsfield/invalid/Check | 9.92 | 779.70 | 78.63× | 0 / 11 |
| gtecsfield/valid/AllIssues | 11.71 | 525.40 | 44.87× | 0 / 5 |
| gtecsfield/valid/Check | 10.36 | 497.10 | 47.98× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.04 | 630.80 | 52.39× | 0 / 8 |
| gtefield/invalid/Check | 10.46 | 563.00 | 53.82× | 0 / 8 |
| gtefield/valid/AllIssues | 11.69 | 321.20 | 27.48× | 0 / 4 |
| gtefield/valid/Check | 9.66 | 324.20 | 33.56× | 0 / 4 |
| gtfield/invalid/AllIssues | 13.07 | 641.40 | 49.07× | 0 / 8 |
| gtfield/invalid/Check | 11.38 | 538.20 | 47.29× | 0 / 8 |
| gtfield/valid/AllIssues | 12.07 | 295.20 | 24.46× | 0 / 4 |
| gtfield/valid/Check | 11.28 | 334.10 | 29.62× | 0 / 4 |
| lt/invalid/AllIssues | 52.23 | 564.00 | 10.80× | 0 / 4 |
| lt/invalid/Check | 50.94 | 438.00 | 8.60× | 0 / 4 |
| lt/valid/AllIssues | 53.17 | 240.30 | 4.52× | 0 / 1 |
| lt/valid/Check | 49.11 | 221.90 | 4.52× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 13.74 | 1084.00 | 78.89× | 0 / 14 |
| ltcsfield/invalid/Check | 11.51 | 863.90 | 75.06× | 0 / 11 |
| ltcsfield/valid/AllIssues | 12.35 | 561.70 | 45.48× | 0 / 5 |
| ltcsfield/valid/Check | 10.44 | 527.00 | 50.48× | 0 / 5 |
| lte/invalid/AllIssues | 53.55 | 537.50 | 10.04× | 0 / 4 |
| lte/invalid/Check | 50.22 | 481.00 | 9.58× | 0 / 4 |
| lte/valid/AllIssues | 49.51 | 242.40 | 4.90× | 0 / 1 |
| lte/valid/Check | 51.95 | 240.40 | 4.63× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 13.52 | 1016.00 | 75.15× | 0 / 14 |
| ltecsfield/invalid/Check | 11.63 | 875.30 | 75.26× | 0 / 11 |
| ltecsfield/valid/AllIssues | 12.77 | 551.10 | 43.16× | 0 / 5 |
| ltecsfield/valid/Check | 10.33 | 570.50 | 55.23× | 0 / 5 |
| ltefield/invalid/AllIssues | 16.64 | 636.90 | 38.28× | 0 / 8 |
| ltefield/invalid/Check | 10.82 | 599.50 | 55.41× | 0 / 8 |
| ltefield/valid/AllIssues | 12.73 | 327.00 | 25.69× | 0 / 4 |
| ltefield/valid/Check | 11.29 | 329.70 | 29.20× | 0 / 4 |
| ltfield/invalid/AllIssues | 14.75 | 622.20 | 42.18× | 0 / 8 |
| ltfield/invalid/Check | 11.88 | 554.10 | 46.64× | 0 / 8 |
| ltfield/valid/AllIssues | 13.12 | 344.60 | 26.27× | 0 / 4 |
| ltfield/valid/Check | 12.04 | 346.50 | 28.78× | 0 / 4 |
| necsfield/invalid/AllIssues | 14.10 | 785.20 | 55.69× | 0 / 8 |
| necsfield/invalid/Check | 11.35 | 664.80 | 58.57× | 0 / 7 |
| necsfield/valid/AllIssues | 12.10 | 537.80 | 44.45× | 0 / 5 |
| necsfield/valid/Check | 10.77 | 542.30 | 50.35× | 0 / 5 |
| nefield/invalid/AllIssues | 15.59 | 540.80 | 34.69× | 0 / 5 |
| nefield/invalid/Check | 11.22 | 441.80 | 39.38× | 0 / 5 |
| nefield/valid/AllIssues | 11.81 | 296.60 | 25.11× | 0 / 4 |
| nefield/valid/Check | 11.11 | 290.70 | 26.17× | 0 / 4 |
| required/invalid/AllIssues | 45.77 | 1149.00 | 25.10× | 0 / 13 |
| required/invalid/Check | 49.38 | 907.80 | 18.38× | 0 / 11 |
| required/valid/AllIssues | 24.64 | 287.30 | 11.66× | 0 / 2 |
| required/valid/Check | 25.03 | 262.60 | 10.49× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.13× / — | 2.63× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.52× / 35.96× | 15.84× / 30.89× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 24.73× / 39.55× | 14.47× / 37.61× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.80× / 14.99× | 7.54× / 13.72× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 5.13× / 16.62× | 3.99× / 17.70× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.31× / 37.66× | 19.29× / 33.77× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.43× / 5.25× | 5.90× / 5.22× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.30× / 23.62× | 5.11× / 21.41× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.76× / 9.80× | 3.13× / 8.88× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.66× / 50.52× | 7.13× / 40.02× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.01× / 70.75× | 41.81× / 18.52× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 14.42× / 38.79× | 15.32× / 39.02× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 6.72× / 34.22× | 4.84× / 24.12× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.34× / 25.73× | 6.62× / 30.44× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 8.77× / 33.88× | 6.99× / 29.41× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.82× / — | 8.17× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 42.27× / 82.32× | 42.32× / 78.57× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 47.49× / 71.09× | 34.47× / 75.25× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 46.70× / 81.80× | 33.07× / 103.60× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 55.26× / 108.73× | 39.72× / 75.86× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 48.63× / 73.69× | 42.06× / 83.07× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 47.13× / 95.48× | 44.40× / 78.62× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.57× / 24.01× | 5.92× / 22.76× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.05× / 16.00× | 2.25× / 15.80× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.12× / 227.16× | 9.35× / 21.05× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 9.56× / 34.64× | 9.94× / 32.95× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.22× / 33.42× | 9.05× / 30.81× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 8.07× / 37.57× | 8.99× / 30.28× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 16.07× / 44.83× | 17.03× / 34.08× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.80× / 15.55× | 18.21× / 15.49× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.26× / 21.56× | 3.87× / 20.76× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 2.10× / 7.22× | 2.02× / 7.85× | IPv6 without zones or mapped IPv4 addresses. |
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
| json | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| jwt | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| len | len | Supported subset | 36 / 16 | 2 | 8.81× / 38.89× | 8.25× / 23.26× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.40× / 35.47× | 5.84× / 27.37× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 7.12× / 29.46× | 7.22× / 29.04× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 10.20× / 32.24× | 10.68× / 31.03× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.38× / 38.48× | 7.14× / 32.88× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 8.47× / 40.20× | 7.58× / 28.50× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 7.52× / 25.26× | 8.24× / 32.20× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.37× / 34.72× | 4.39× / 29.16× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 8.81× / 36.77× | 8.54× / 34.30× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 8.10× / — | 9.11× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.60× / 36.88× | 13.30× / 31.54× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 15.98× / 37.82× | 13.13× / 33.42× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.49× / 46.33× | 6.86× / 28.20× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.38× / — | 4.50× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.78× / 40.82× | 6.29× / 32.97× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 7.76× / 39.09× | 8.64× / 30.03× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 15.38× / 44.23× | 15.96× / 35.05× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.14× / 48.32× | 10.13× / 35.43× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 36.69× / 90.54× | 35.23× / 81.49× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 41.26× / 83.46× | 34.31× / 69.38× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 41.94× / 98.32× | 36.47× / 75.08× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.94× / 84.11× | 42.95× / 96.40× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 39.78× / 75.35× | 36.47× / 70.79× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.88× / 60.83× | 32.53× / 86.77× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 44.73× / 81.75× | 32.25× / 70.26× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.52× / 35.19× | 6.58× / 28.54× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.93× / 32.02× | 6.64× / 29.85× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tiger128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tiger160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tiger192 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| timezone | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uds_exists | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ulid | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| unique | unique | Supported subset | 19 / 50 | 0 | 20.04× / 34.58× | 15.48× / 33.75× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.57× / 33.52× | 5.38× / 26.27× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.03× / 25.79× | 11.40× / 21.43× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.96× / 23.60× | 10.39× / 24.02× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid5_rfc4122 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid_rfc4122 | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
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

The existing root tests cover **97.67%** of runtime statements. The union with the new upstream and core tests covers **97.67%** (0 additional statements out of 730). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 145.30 | 8.76× | 0 | False |
| Rules/gt/invalid/AllIssues | 101.80 | 21.05× | 2 | False |
| Times/gt/invalid/AllIssues | 90.79 | 20.73× | 1 | False |
| Maps/required/invalid/AllIssues | 90.41 | 12.48× | 0 | False |
| Rules/email/valid/AllIssues | 74.94 | 15.32× | 0 | False |
| Rules/boolean/invalid/AllIssues | 74.69 | 5.22× | 2 | False |
| Maps/gt/invalid/AllIssues | 71.79 | 16.56× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 71.66 | 3.99× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 237.20 | 14.47× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 236.20 | 32.42× | 6 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 190.30 | 11.48× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 154.70 | 8.96× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 154.50 | 11.22× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 152.30 | 34.75× | 3 | False |
| TestKeys/valid/AllIssues | 133.60 | 13.47× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 122.80 | 9.88× | 1 | False |

## Reproduce

Run correctness first in benchmarks/validator:

```sh
# After changing the source pin or recorder:
go run ./cmd/upstream-capture
# Normal deterministic generation:
go generate ./...
go run ./cmd/upstream-import -source testdata/upstream -output upstream -check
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
  --milestone 'Expanded capture baseline' docs/upstream-milestones/expanded.json \
  --milestone 'Duration support' docs/upstream-milestones/durations.json \
  --milestone 'Omission controls' docs/upstream-milestones/omission.json \
  --milestone 'Conditional rules' docs/upstream-milestones/conditionals.json \
  --milestone 'Map support' docs/upstream-milestones/maps.json \
  --milestone 'Time support' docs/upstream-milestones/times.json \
  --current-label 'Speed work and cleanup' \
  --date 2026-10-21
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass repeated --milestone LABEL REPORT arguments and --current-label LABEL to retain feature progress across saved reports. Use the JSON matrix for absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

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
| TestIPValidation | 0 | 0 | 0 | 0 | 11 |
| TestIPv6Validation | 10 | 0 | 0 | 0 | 0 |
| TestIPv4Validation | 10 | 0 | 0 | 0 | 0 |
| TestCIDRValidation | 0 | 0 | 0 | 0 | 13 |
| TestCIDRv6Validation | 0 | 0 | 0 | 0 | 13 |
| TestCIDRv4Validation | 0 | 0 | 0 | 0 | 20 |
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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 6 | 0 | 0 | 0 | 11 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 2 | 4 | 8 | 22 |
| TestMapDiveValidation | 2 | 5 | 5 | 8 | 4 |
| TestArrayDiveValidation | 2 | 9 | 9 | 26 | 9 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 0 | 0 | 0 | 0 | 5 |
| TestLongitudeValidation | 0 | 0 | 0 | 0 | 11 |
| TestLatitudeValidation | 0 | 0 | 0 | 0 | 11 |
| TestDataURIValidation | 0 | 0 | 0 | 0 | 11 |
| TestMultibyteValidation | 0 | 0 | 0 | 0 | 10 |
| TestPrintableASCIIValidation | 11 | 0 | 0 | 0 | 2 |
| TestASCIIValidation | 10 | 0 | 0 | 0 | 2 |
| TestUUID5Validation | 0 | 0 | 0 | 0 | 6 |
| TestUUID4Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3Validation | 0 | 0 | 0 | 0 | 5 |
| TestUUIDValidation | 0 | 0 | 0 | 0 | 14 |
| TestUUID5RFC4122Validation | 0 | 0 | 0 | 0 | 6 |
| TestUUID4RFC4122Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3RFC4122Validation | 0 | 0 | 0 | 0 | 5 |
| TestUUIDRFC4122Validation | 0 | 0 | 0 | 0 | 8 |
| TestULIDValidation | 0 | 0 | 0 | 0 | 10 |
| TestMD4Validation | 0 | 0 | 0 | 0 | 6 |
| TestMD5Validation | 0 | 0 | 0 | 0 | 6 |
| TestSHA256Validation | 0 | 0 | 0 | 0 | 6 |
| TestSHA384Validation | 0 | 0 | 0 | 0 | 6 |
| TestSHA512Validation | 0 | 0 | 0 | 0 | 6 |
| TestRIPEMD128Validation | 0 | 0 | 0 | 0 | 6 |
| TestRIPEMD160Validation | 0 | 0 | 0 | 0 | 6 |
| TestTIGER128Validation | 0 | 0 | 0 | 0 | 6 |
| TestTIGER160Validation | 0 | 0 | 0 | 0 | 6 |
| TestTIGER192Validation | 0 | 0 | 0 | 0 | 6 |
| TestISBNValidation | 0 | 0 | 0 | 0 | 10 |
| TestISBN13Validation | 0 | 0 | 0 | 0 | 9 |
| TestISBN10Validation | 0 | 0 | 0 | 0 | 10 |
| TestISSNValidation | 0 | 0 | 0 | 0 | 7 |
| TestExcludesRuneValidation | 0 | 0 | 0 | 0 | 6 |
| TestExcludesAllValidation | 2 | 2 | 2 | 0 | 3 |
| TestExcludesValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsRuneValidation | 0 | 0 | 0 | 0 | 6 |
| TestContainsAnyValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsValidation | 2 | 2 | 2 | 0 | 0 |
| TestIsNeFieldValidation | 8 | 6 | 5 | 1 | 11 |
| TestIsNeValidation | 9 | 4 | 4 | 2 | 2 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 8 | 6 | 5 | 1 | 12 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 9 | 4 | 4 | 2 | 2 |
| TestIsEqIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestOneOfValidation | 7 | 0 | 0 | 0 | 25 |
| TestOneOfCIValidation | 0 | 0 | 0 | 0 | 32 |
| TestNoneOfValidation | 0 | 0 | 0 | 0 | 31 |
| TestNoneOfCIValidation | 0 | 0 | 0 | 0 | 26 |
| TestBase32Validation | 0 | 0 | 0 | 0 | 7 |
| TestBase64Validation | 0 | 0 | 0 | 0 | 4 |
| TestBase64URLValidation | 0 | 0 | 0 | 0 | 13 |
| TestBase64RawURLValidation | 0 | 0 | 0 | 0 | 13 |
| TestFileValidation | 0 | 0 | 0 | 0 | 5 |
| TestImageValidation | 0 | 0 | 0 | 0 | 7 |
| TestMIMETypeValidation | 0 | 0 | 0 | 0 | 10 |
| TestFilePathValidation | 0 | 0 | 0 | 0 | 6 |
| TestEthereumAddressValidation | 0 | 0 | 0 | 0 | 16 |
| TestEthereumAddressChecksumValidation | 0 | 0 | 0 | 0 | 13 |
| TestBitcoinAddressValidation | 0 | 0 | 0 | 0 | 79 |
| TestBitcoinBech32AddressValidation | 0 | 0 | 0 | 0 | 20 |
| TestNoStructLevelValidation | 0 | 0 | 0 | 4 | 16 |
| TestStructOnlyValidation | 0 | 0 | 1 | 6 | 21 |
| TestGtField | 8 | 10 | 12 | 20 | 30 |
| TestLtField | 7 | 10 | 12 | 20 | 28 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 7 | 10 | 12 | 20 | 29 |
| TestGteField | 7 | 10 | 12 | 20 | 29 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 0 | 0 | 0 | 0 | 3 |
| TestIsGt | 8 | 6 | 6 | 2 | 3 |
| TestIsGte | 8 | 6 | 6 | 2 | 3 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 8 | 6 | 6 | 2 | 3 |
| TestIsLte | 8 | 6 | 6 | 2 | 3 |
| TestUrnRFC2141 | 0 | 0 | 0 | 0 | 42 |
| TestUrnRFC8141 | 0 | 0 | 0 | 0 | 44 |
| TestUrl | 0 | 0 | 0 | 0 | 45 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 1 |
| TestHttpsUrl | 0 | 0 | 0 | 0 | 43 |
| TestUri | 0 | 0 | 0 | 0 | 34 |
| TestOrigin | 0 | 0 | 0 | 0 | 76 |
| TestOrTag | 0 | 0 | 0 | 0 | 14 |
| TestCmyk | 0 | 0 | 0 | 0 | 8 |
| TestHsla | 0 | 0 | 0 | 0 | 9 |
| TestHsl | 0 | 0 | 0 | 0 | 7 |
| TestRgba | 0 | 0 | 0 | 0 | 9 |
| TestRgb | 0 | 0 | 0 | 0 | 8 |
| TestE164 | 0 | 0 | 0 | 0 | 9 |
| TestEmail | 16 | 0 | 0 | 0 | 1 |
| TestHexColor | 0 | 0 | 0 | 0 | 5 |
| TestHexadecimal | 4 | 0 | 0 | 0 | 1 |
| TestNumber | 8 | 0 | 0 | 0 | 1 |
| TestNumeric | 8 | 0 | 0 | 0 | 1 |
| TestBoolean | 6 | 0 | 0 | 0 | 2 |
| TestAlphaNumeric | 2 | 0 | 0 | 0 | 1 |
| TestAlpha | 5 | 0 | 0 | 0 | 1 |
| TestAlphaSpace | 0 | 0 | 0 | 0 | 5 |
| TestAlphaNumericSpace | 0 | 0 | 0 | 0 | 14 |
| TestStructStringValidation | 0 | 0 | 28 | 8 | 2 |
| TestStructInt32Validation | 0 | 2 | 20 | 8 | 0 |
| TestStructUint64Validation | 0 | 0 | 0 | 0 | 22 |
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
| TestHostnameRFC952Validation | 0 | 0 | 0 | 0 | 26 |
| TestHostnameRFC1123Validation | 0 | 0 | 0 | 0 | 31 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 0 | 0 | 0 | 0 | 25 |
| TestIsDefault | 0 | 0 | 0 | 0 | 13 |
| TestUniqueValidation | 16 | 0 | 0 | 0 | 37 |
| TestUniqueValidationStructSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationStructPtrSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationNilPtrSlice | 3 | 0 | 0 | 0 | 13 |
| TestHTMLValidation | 0 | 0 | 0 | 0 | 9 |
| TestHTMLEncodedValidation | 0 | 0 | 0 | 0 | 16 |
| TestURLEncodedValidation | 0 | 0 | 0 | 0 | 11 |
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
| TestRequiredIf | 0 | 0 | 19 | 0 | 7 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 2 |
| TestRequiredUnless | 0 | 4 | 28 | 0 | 7 |
| TestSkipUnless | 0 | 1 | 24 | 0 | 7 |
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
| TestJSONValidation | 0 | 0 | 0 | 0 | 43 |
| TestJWTValidation | 0 | 0 | 0 | 0 | 6 |
| Test_hostnameport_validator | 0 | 0 | 0 | 0 | 18 |
| Test_port_validator | 0 | 0 | 0 | 0 | 52 |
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
| TestSemverFormatValidation | 0 | 0 | 0 | 0 | 47 |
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
| TestMongoDBObjectIDFormatValidation | 0 | 0 | 0 | 0 | 6 |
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
| TestRequiredIfWithNilBytesSlice | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 0 | 0 | 0 | 15 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are available in benchmarks/validator/upstream/inventory.json. The pinned source and license are in benchmarks/validator/testdata/upstream.
