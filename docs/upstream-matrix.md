# Upstream validator support and speed matrix

Recorded 2026-10-12. Upstream: go-playground/validator v10.30.5.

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
| Simplification and map speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Email and HTTP URL speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Sorted map key buffers | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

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
| dive/invalid | 22.32 | 560.70 | 25.12× | 1 / 19 |
| dive/valid | 2.88 | 376.30 | 130.89× | 0 / 11 |
| empty | 1.89 | 33.19 | 17.56× | 0 / 0 |
| integer_bounds/high | 2.54 | 278.80 | 109.55× | 0 / 8 |
| integer_bounds/low | 2.31 | 250.50 | 108.35× | 0 / 8 |
| integer_bounds/valid | 1.91 | 95.98 | 50.33× | 0 / 1 |
| length/invalid | 3.75 | 268.80 | 71.66× | 0 / 8 |
| length/valid | 5.10 | 82.45 | 16.17× | 0 / 1 |
| multiple_rules/valid | 4.58 | 151.50 | 33.09× | 0 / 1 |
| nested/invalid | 3.90 | 749.50 | 192.38× | 0 / 21 |
| nested/nil | 2.51 | 212.60 | 84.77× | 0 / 6 |
| nested/valid | 2.31 | 322.50 | 139.31× | 0 / 8 |
| required_pointers/nil | 3.57 | 528.90 | 148.19× | 0 / 16 |
| required_pointers/zero | 2.02 | 207.50 | 102.47× | 0 / 6 |
| required_slice/nil | 2.48 | 262.00 | 105.43× | 0 / 8 |
| required_slice/valid | 1.90 | 81.58 | 43.00× | 0 / 1 |
| required_values/invalid | 3.67 | 644.10 | 175.74× | 0 / 22 |
| required_values/valid | 2.05 | 155.50 | 76.00× | 0 / 3 |
| siblings/invalid | 2.39 | 338.50 | 141.51× | 0 / 11 |
| siblings/valid | 1.89 | 163.60 | 86.47× | 0 / 4 |
| slice_bounds/empty | 2.39 | 269.40 | 112.63× | 0 / 8 |
| slice_bounds/long | 2.34 | 295.00 | 125.91× | 0 / 8 |
| slice_bounds/valid | 1.89 | 108.80 | 57.47× | 0 / 1 |
| string_bounds/empty | 3.51 | 267.70 | 76.33× | 0 / 8 |
| string_bounds/long | 6.70 | 299.00 | 44.61× | 0 / 8 |
| string_bounds/valid | 4.86 | 106.30 | 21.86× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.54 | 448.50 | 68.63× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.59 | 287.30 | 62.63× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 6.28 | 146.40 | 23.32× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.51 | 146.90 | 32.56× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 119.70 | 2623.00 | 21.91× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.25 | 1762.00 | 335.87× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.16 | 835.70 | 30.77× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.82 | 553.80 | 114.99× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.66 | 357.40 | 53.66× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.63 | 220.60 | 47.69× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.82 | 74.46 | 12.80× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.56 | 68.60 | 15.05× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 8.15 | 379.40 | 46.56× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.72 | 239.80 | 41.95× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.15 | 98.11 | 13.71× | 0 / 1 |
| TestChangeTag/valid/Check | 5.74 | 92.17 | 16.07× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 27.26 | 452.90 | 16.61× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 26.04 | 305.20 | 11.72× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.79 | 166.70 | 10.56× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.23 | 158.40 | 10.40× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.90 | 423.20 | 53.56× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.64 | 283.50 | 42.71× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.75 | 144.70 | 18.67× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.72 | 138.20 | 20.56× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.75 | 715.00 | 92.32× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.77 | 572.90 | 99.24× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.76 | 393.70 | 58.20× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.86 | 378.00 | 64.56× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.59 | 681.40 | 89.82× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.76 | 546.10 | 94.86× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.71 | 385.50 | 57.49× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.75 | 385.90 | 67.09× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.55 | 1355.00 | 158.55× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.79 | 781.30 | 163.25× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.30 | 66.31 | 12.52× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.64 | 65.04 | 14.01× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.95 | 114.30 | 19.22× | 0 / 1 |
| TestDurationType/valid/Check | 4.76 | 110.90 | 23.32× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.71 | 440.10 | 65.60× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.95 | 282.30 | 56.98× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.77 | 144.30 | 25.00× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.89 | 139.00 | 28.41× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.68 | 423.50 | 63.44× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.81 | 278.50 | 57.88× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.79 | 143.40 | 24.75× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.85 | 137.50 | 28.37× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.88 | 654.50 | 95.19× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.88 | 480.40 | 98.46× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.00 | 313.40 | 52.24× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.94 | 300.10 | 60.76× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.96 | 592.80 | 85.23× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.88 | 428.60 | 87.85× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.96 | 270.00 | 45.32× | 0 / 4 |
| TestExcludedUnless/valid/Check | 5.07 | 261.90 | 51.65× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.34 | 3399.00 | 328.72× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.71 | 3054.00 | 649.10× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.35 | 1996.00 | 314.53× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.85 | 2024.00 | 417.66× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.72 | 4330.00 | 403.92× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.56 | 3942.00 | 864.66× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.31 | 2077.00 | 329.32× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.74 | 2049.00 | 431.91× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 11.17 | 3524.00 | 315.49× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.78 | 3180.00 | 665.41× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.31 | 1843.00 | 292.12× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.89 | 1842.00 | 376.53× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.73 | 4324.00 | 368.63× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.93 | 4263.00 | 864.88× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.93 | 2400.00 | 241.67× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 5.01 | 2052.00 | 409.58× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 18.80 | 489.70 | 26.05× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 16.56 | 338.10 | 20.42× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 28.30 | 166.50 | 5.88× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 27.01 | 162.30 | 6.01× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.18 | 448.20 | 54.79× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.75 | 297.50 | 44.05× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 18.28 | 172.50 | 9.44× | 0 / 3 |
| TestExcludesValidation/valid/Check | 7.02 | 152.70 | 21.75× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 8.50 | 369.60 | 43.46× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.93 | 236.30 | 47.92× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.04 | 90.68 | 15.01× | 0 / 2 |
| TestExistsValidation/valid/Check | 6.10 | 87.35 | 14.32× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.34 | 604.40 | 34.86× | 0 / 16 |
| TestGtField/invalid/Check | 16.75 | 445.30 | 26.59× | 0 / 11 |
| TestGtField/valid/AllIssues | 17.31 | 282.20 | 16.30× | 0 / 4 |
| TestGtField/valid/Check | 15.66 | 269.90 | 17.23× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.82 | 595.90 | 28.62× | 0 / 16 |
| TestGteField/invalid/Check | 18.26 | 485.30 | 26.58× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.67 | 247.30 | 15.78× | 0 / 4 |
| TestGteField/valid/Check | 13.71 | 245.00 | 17.87× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 207.50 | 4346.00 | 20.94× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 5.05 | 2579.00 | 510.19× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.38 | 139.00 | 25.84× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.52 | 135.80 | 30.05× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.36 | 548.10 | 74.52× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.23 | 417.90 | 79.87× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.74 | 222.70 | 33.03× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.30 | 222.40 | 41.93× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.17 | 683.40 | 95.27× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 5.02 | 270.80 | 53.93× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.13 | 93.98 | 15.34× | 0 / 1 |
| TestIsEqValidation/valid/Check | 5.00 | 93.31 | 18.67× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 15.21 | 468.10 | 30.78× | 0 / 12 |
| TestIsGt/invalid/Check | 13.12 | 284.20 | 21.66× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.91 | 130.90 | 9.41× | 0 / 1 |
| TestIsGt/valid/Check | 13.10 | 119.00 | 9.08× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 19.51 | 565.00 | 28.96× | 0 / 12 |
| TestIsGte/invalid/Check | 18.63 | 328.40 | 17.63× | 0 / 7 |
| TestIsGte/valid/AllIssues | 13.27 | 132.90 | 10.02× | 0 / 1 |
| TestIsGte/valid/Check | 12.51 | 128.60 | 10.28× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.67 | 452.30 | 30.83× | 0 / 12 |
| TestIsLt/invalid/Check | 13.24 | 290.30 | 21.93× | 0 / 7 |
| TestIsLt/valid/AllIssues | 14.66 | 133.30 | 9.09× | 0 / 1 |
| TestIsLt/valid/Check | 13.34 | 121.70 | 9.12× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 19.16 | 472.00 | 24.63× | 0 / 12 |
| TestIsLte/invalid/Check | 18.88 | 361.60 | 19.15× | 0 / 7 |
| TestIsLte/valid/AllIssues | 13.01 | 127.70 | 9.82× | 0 / 1 |
| TestIsLte/valid/Check | 10.98 | 137.10 | 12.49× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.85 | 552.40 | 70.37× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.76 | 389.60 | 67.62× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.34 | 204.70 | 32.28× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.98 | 197.20 | 39.63× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.70 | 397.20 | 59.27× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.67 | 237.50 | 50.91× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.78 | 100.50 | 17.38× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.66 | 91.62 | 19.67× | 0 / 1 |
| TestKeys/invalid/AllIssues | 197.20 | 1665.00 | 8.44× | 2 / 38 |
| TestKeys/invalid/Check | 22.01 | 1528.00 | 69.42× | 0 / 37 |
| TestKeys/valid/AllIssues | 100.70 | 991.80 | 9.85× | 0 / 22 |
| TestKeys/valid/Check | 81.35 | 992.70 | 12.20× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.82 | 403.20 | 59.15× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.72 | 231.40 | 48.97× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.93 | 93.50 | 15.76× | 0 / 1 |
| TestLenValidation/valid/Check | 4.69 | 87.82 | 18.72× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.66 | 349.30 | 61.67× | 0 / 8 |
| TestLookup/valid/Check | 4.73 | 352.80 | 74.57× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.35 | 585.90 | 33.77× | 0 / 16 |
| TestLtField/invalid/Check | 9.62 | 423.20 | 43.99× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.71 | 262.30 | 15.70× | 0 / 4 |
| TestLtField/valid/Check | 15.31 | 261.10 | 17.05× | 0 / 4 |
| TestLteField/invalid/AllIssues | 20.07 | 576.60 | 28.73× | 0 / 16 |
| TestLteField/invalid/Check | 10.80 | 441.50 | 40.88× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.81 | 246.50 | 16.64× | 0 / 4 |
| TestLteField/valid/Check | 13.54 | 244.50 | 18.06× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 98.22 | 957.30 | 9.75× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.47 | 897.70 | 27.65× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 50.62 | 891.50 | 17.61× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.48 | 907.30 | 24.87× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 43.28 | 326.30 | 7.54× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.32 | 322.50 | 9.68× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 83.24 | 525.80 | 6.32× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.49 | 477.70 | 16.20× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 43.01 | 328.40 | 7.64× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.80 | 330.90 | 10.41× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.62 | 100.80 | 8.67× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.85 | 93.62 | 11.92× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 127.30 | 805.70 | 6.33× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.41 | 734.80 | 24.98× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 80.87 | 608.80 | 7.53× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.96 | 623.00 | 10.75× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 47.18 | 480.30 | 10.18× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.81 | 443.10 | 15.93× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 38.54 | 295.70 | 7.67× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 32.23 | 296.90 | 9.21× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 82.67 | 593.90 | 7.18× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.26 | 547.20 | 19.36× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 43.55 | 360.30 | 8.27× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.63 | 337.90 | 9.22× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 41.27 | 262.30 | 6.36× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.96 | 259.00 | 8.64× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 69.72 | 496.60 | 7.12× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.57 | 443.60 | 15.53× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 37.64 | 319.10 | 8.48× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.78 | 306.90 | 9.66× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 85.22 | 534.20 | 6.27× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.38 | 483.60 | 16.46× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 87.37 | 578.60 | 6.62× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.08 | 531.50 | 16.57× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 45.23 | 377.30 | 8.34× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.40 | 372.10 | 11.14× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 75.42 | 822.80 | 10.91× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.50 | 794.00 | 26.92× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 79.68 | 551.70 | 6.92× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.73 | 493.60 | 18.47× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 108.10 | 870.80 | 8.06× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 36.03 | 805.00 | 22.34× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 80.48 | 590.80 | 7.34× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 29.26 | 532.10 | 18.19× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.67 | 403.60 | 60.47× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.71 | 249.90 | 53.03× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.83 | 101.50 | 17.42× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.71 | 100.40 | 21.30× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.80 | 412.40 | 60.65× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.69 | 258.30 | 55.09× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.93 | 118.30 | 19.96× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.76 | 118.90 | 24.98× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.61 | 389.90 | 59.00× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.61 | 236.10 | 51.24× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.88 | 100.30 | 17.06× | 0 / 1 |
| TestMinValidation/valid/Check | 4.68 | 94.50 | 20.20× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.11 | 1057.00 | 33.98× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.79 | 629.30 | 131.49× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.60 | 475.20 | 72.04× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.85 | 467.10 | 96.23× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.82 | 548.80 | 80.49× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.85 | 372.00 | 76.75× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.95 | 274.90 | 46.19× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.87 | 273.80 | 56.19× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.61 | 354.30 | 53.57× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.65 | 190.00 | 40.86× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.59 | 116.80 | 20.88× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.68 | 113.50 | 24.25× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.95 | 476.20 | 53.21× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.01 | 318.60 | 45.44× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.39 | 154.90 | 7.99× | 0 / 1 |
| TestOmitZero/valid/Check | 18.40 | 148.40 | 8.07× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.78 | 280.00 | 41.31× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.86 | 240.40 | 49.42× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.86 | 75.52 | 12.89× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.84 | 70.14 | 14.50× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.81 | 405.50 | 59.53× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.78 | 255.80 | 53.53× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.87 | 111.80 | 19.06× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.73 | 110.20 | 23.29× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 7.02 | 429.70 | 61.19× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.83 | 281.90 | 58.39× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.65 | 57.31 | 10.14× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.58 | 51.40 | 11.22× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.82 | 121.80 | 20.91× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.64 | 115.70 | 24.91× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.90 | 706.10 | 102.35× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.76 | 531.70 | 111.68× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 7.35 | 530.00 | 72.12× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.61 | 470.10 | 101.91× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.08 | 329.00 | 54.16× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.82 | 317.20 | 65.77× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 7.02 | 376.00 | 53.57× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.80 | 233.60 | 48.64× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.09 | 86.84 | 14.25× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.75 | 86.46 | 18.22× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.87 | 730.10 | 106.23× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.82 | 581.70 | 120.66× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.16 | 264.80 | 42.99× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.99 | 271.10 | 54.29× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.61 | 2083.00 | 315.27× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.45 | 2233.00 | 409.80× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.71 | 1804.00 | 207.24× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.56 | 1658.00 | 298.15× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.31 | 711.90 | 97.37× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.19 | 737.20 | 119.10× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.92 | 323.40 | 54.58× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 5.01 | 331.20 | 66.04× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.92 | 318.80 | 53.89× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.88 | 320.00 | 65.52× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.69 | 620.30 | 92.67× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.92 | 467.10 | 95.02× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.70 | 447.10 | 66.75× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.84 | 300.80 | 62.15× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.69 | 143.90 | 25.31× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.68 | 143.70 | 30.72× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.64 | 435.40 | 65.61× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.75 | 293.80 | 61.79× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.83 | 143.80 | 24.66× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.86 | 139.30 | 28.65× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.76 | 2200.00 | 225.46× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.70 | 1241.00 | 263.87× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.42 | 376.90 | 58.70× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.00 | 384.50 | 76.93× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.83 | 3353.00 | 283.43× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.68 | 1873.00 | 400.21× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.36 | 473.00 | 74.37× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.75 | 465.60 | 97.94× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.44 | 2252.00 | 238.69× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.60 | 1284.00 | 279.37× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.25 | 359.40 | 57.53× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.90 | 352.10 | 71.84× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 170.40 | 1120.00 | 6.57× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 55.10 | 1091.00 | 19.80× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 93.21 | 903.30 | 9.69× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 67.13 | 912.40 | 13.59× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.64 | 389.60 | 58.69× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.65 | 236.80 | 50.94× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.73 | 390.00 | 50.47× | 0 / 12 |
| TestTranslations/invalid/Check | 5.63 | 235.80 | 41.91× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.05 | 512.40 | 72.63× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.83 | 274.20 | 56.73× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.91 | 203.60 | 34.44× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.92 | 198.80 | 40.44× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.74 | 192.50 | 28.55× | 0 / 3 |
| eq/invalid/Check | 4.71 | 170.90 | 36.27× | 0 / 3 |
| eq/valid/AllIssues | 5.82 | 54.45 | 9.36× | 0 / 0 |
| eq/valid/Check | 4.72 | 50.38 | 10.67× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.75 | 191.60 | 28.39× | 0 / 3 |
| eqfield/invalid/Check | 4.74 | 167.30 | 35.27× | 0 / 3 |
| eqfield/valid/AllIssues | 5.92 | 54.80 | 9.25× | 0 / 0 |
| eqfield/valid/Check | 4.86 | 48.51 | 9.98× | 0 / 0 |
| gt/invalid/AllIssues | 6.92 | 192.00 | 27.75× | 0 / 3 |
| gt/invalid/Check | 4.83 | 175.60 | 36.38× | 0 / 3 |
| gt/valid/AllIssues | 5.95 | 55.36 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.84 | 51.60 | 10.67× | 0 / 0 |
| gte/invalid/AllIssues | 6.79 | 198.20 | 29.18× | 0 / 3 |
| gte/invalid/Check | 4.83 | 183.20 | 37.97× | 0 / 3 |
| gte/valid/AllIssues | 5.90 | 73.13 | 12.39× | 0 / 0 |
| gte/valid/Check | 4.79 | 68.81 | 14.35× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.73 | 190.10 | 28.26× | 0 / 3 |
| gtefield/invalid/Check | 4.74 | 164.60 | 34.73× | 0 / 3 |
| gtefield/valid/AllIssues | 5.98 | 53.78 | 9.00× | 0 / 0 |
| gtefield/valid/Check | 4.74 | 47.56 | 10.04× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.81 | 190.30 | 27.96× | 0 / 3 |
| gtfield/invalid/Check | 4.95 | 167.80 | 33.91× | 0 / 3 |
| gtfield/valid/AllIssues | 5.86 | 53.37 | 9.11× | 0 / 0 |
| gtfield/valid/Check | 4.73 | 48.32 | 10.21× | 0 / 0 |
| len/invalid/AllIssues | 6.76 | 193.00 | 28.56× | 0 / 3 |
| len/invalid/Check | 4.79 | 172.60 | 36.01× | 0 / 3 |
| len/valid/AllIssues | 5.89 | 55.42 | 9.41× | 0 / 0 |
| len/valid/Check | 4.74 | 50.75 | 10.70× | 0 / 0 |
| lt/invalid/AllIssues | 6.79 | 195.70 | 28.82× | 0 / 3 |
| lt/invalid/Check | 4.81 | 181.20 | 37.66× | 0 / 3 |
| lt/valid/AllIssues | 5.86 | 64.98 | 11.09× | 0 / 0 |
| lt/valid/Check | 4.77 | 61.26 | 12.83× | 0 / 0 |
| lte/invalid/AllIssues | 6.78 | 195.80 | 28.90× | 0 / 3 |
| lte/invalid/Check | 4.72 | 181.30 | 38.41× | 0 / 3 |
| lte/valid/AllIssues | 5.84 | 62.81 | 10.75× | 0 / 0 |
| lte/valid/Check | 4.78 | 59.31 | 12.41× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.68 | 189.40 | 28.33× | 0 / 3 |
| ltefield/invalid/Check | 4.78 | 166.70 | 34.89× | 0 / 3 |
| ltefield/valid/AllIssues | 5.89 | 52.92 | 8.99× | 0 / 0 |
| ltefield/valid/Check | 4.76 | 48.07 | 10.09× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.80 | 192.90 | 28.37× | 0 / 3 |
| ltfield/invalid/Check | 4.73 | 166.70 | 35.24× | 0 / 3 |
| ltfield/valid/AllIssues | 5.88 | 52.59 | 8.94× | 0 / 0 |
| ltfield/valid/Check | 4.73 | 48.11 | 10.17× | 0 / 0 |
| max/invalid/AllIssues | 6.83 | 203.00 | 29.73× | 0 / 3 |
| max/invalid/Check | 4.76 | 178.80 | 37.56× | 0 / 3 |
| max/valid/AllIssues | 5.81 | 65.82 | 11.33× | 0 / 0 |
| max/valid/Check | 4.77 | 60.36 | 12.66× | 0 / 0 |
| min/invalid/AllIssues | 6.86 | 197.40 | 28.78× | 0 / 3 |
| min/invalid/Check | 4.68 | 183.70 | 39.22× | 0 / 3 |
| min/valid/AllIssues | 6.69 | 67.38 | 10.08× | 0 / 0 |
| min/valid/Check | 4.78 | 64.00 | 13.40× | 0 / 0 |
| ne/invalid/AllIssues | 6.76 | 183.60 | 27.17× | 0 / 3 |
| ne/invalid/Check | 4.76 | 175.60 | 36.92× | 0 / 3 |
| ne/valid/AllIssues | 6.02 | 55.29 | 9.19× | 0 / 0 |
| ne/valid/Check | 4.82 | 54.51 | 11.31× | 0 / 0 |
| nefield/invalid/AllIssues | 6.87 | 239.30 | 34.86× | 0 / 3 |
| nefield/invalid/Check | 4.72 | 167.70 | 35.54× | 0 / 3 |
| nefield/valid/AllIssues | 5.88 | 52.77 | 8.97× | 0 / 0 |
| nefield/valid/Check | 4.78 | 49.57 | 10.37× | 0 / 0 |
| omitempty/valid/AllIssues | 5.82 | 46.34 | 7.96× | 0 / 0 |
| omitempty/valid/Check | 4.75 | 41.73 | 8.78× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.74 | 498.00 | 73.85× | 0 / 12 |
| excluded_if/invalid/Check | 4.91 | 375.80 | 76.49× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.04 | 234.90 | 38.88× | 0 / 3 |
| excluded_if/valid/Check | 4.94 | 231.60 | 46.89× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.84 | 479.20 | 70.02× | 0 / 12 |
| excluded_unless/invalid/Check | 4.75 | 360.90 | 76.03× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.91 | 215.20 | 36.44× | 0 / 3 |
| excluded_unless/valid/Check | 4.92 | 213.40 | 43.40× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.01 | 500.10 | 71.38× | 0 / 12 |
| excluded_with/invalid/Check | 4.77 | 384.60 | 80.68× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.91 | 235.20 | 39.82× | 0 / 3 |
| excluded_with/valid/Check | 4.82 | 243.20 | 50.49× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.79 | 614.60 | 90.52× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.86 | 489.10 | 100.58× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.93 | 288.10 | 48.57× | 0 / 4 |
| excluded_with_all/valid/Check | 4.92 | 285.10 | 57.90× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.77 | 494.90 | 73.08× | 0 / 12 |
| excluded_without/invalid/Check | 4.84 | 373.70 | 77.26× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.93 | 248.10 | 41.84× | 0 / 3 |
| excluded_without/valid/Check | 4.83 | 240.60 | 49.82× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.92 | 612.40 | 88.56× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.85 | 486.30 | 100.25× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.96 | 270.50 | 45.36× | 0 / 3 |
| excluded_without_all/valid/Check | 4.80 | 253.70 | 52.80× | 0 / 3 |
| required_if/invalid/AllIssues | 6.99 | 532.10 | 76.10× | 0 / 12 |
| required_if/invalid/Check | 4.95 | 413.20 | 83.44× | 0 / 9 |
| required_if/valid/AllIssues | 6.00 | 224.00 | 37.36× | 0 / 2 |
| required_if/valid/Check | 4.76 | 220.80 | 46.38× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.81 | 493.00 | 72.37× | 0 / 12 |
| required_unless/invalid/Check | 4.77 | 374.30 | 78.44× | 0 / 9 |
| required_unless/valid/AllIssues | 5.97 | 218.70 | 36.61× | 0 / 3 |
| required_unless/valid/Check | 4.79 | 216.30 | 45.12× | 0 / 3 |
| required_with/invalid/AllIssues | 7.04 | 507.90 | 72.18× | 0 / 12 |
| required_with/invalid/Check | 4.80 | 400.20 | 83.39× | 0 / 9 |
| required_with/valid/AllIssues | 5.88 | 218.70 | 37.19× | 0 / 3 |
| required_with/valid/Check | 4.74 | 219.60 | 46.35× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.84 | 670.80 | 98.10× | 0 / 15 |
| required_with_all/invalid/Check | 4.95 | 562.80 | 113.77× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.92 | 258.90 | 43.75× | 0 / 3 |
| required_with_all/valid/Check | 4.75 | 253.50 | 53.32× | 0 / 3 |
| required_without/invalid/AllIssues | 7.04 | 484.80 | 68.87× | 0 / 11 |
| required_without/invalid/Check | 5.04 | 362.20 | 71.79× | 0 / 8 |
| required_without/valid/AllIssues | 6.38 | 246.80 | 38.68× | 0 / 3 |
| required_without/valid/Check | 5.04 | 241.30 | 47.90× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.84 | 481.20 | 70.35× | 0 / 12 |
| required_without_all/invalid/Check | 4.84 | 355.40 | 73.48× | 0 / 9 |
| required_without_all/valid/AllIssues | 6.23 | 229.60 | 36.84× | 0 / 4 |
| required_without_all/valid/Check | 4.95 | 203.40 | 41.08× | 0 / 4 |
| skip_unless/invalid/AllIssues | 7.07 | 510.70 | 72.21× | 0 / 11 |
| skip_unless/invalid/Check | 4.93 | 370.50 | 75.18× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.92 | 207.10 | 34.96× | 0 / 2 |
| skip_unless/valid/Check | 5.01 | 204.30 | 40.78× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 100.60 | 673.60 | 6.70× | 0 / 14 |
| dive/invalid/Check | 34.01 | 628.40 | 18.48× | 0 / 13 |
| dive/valid/AllIssues | 51.99 | 380.40 | 7.32× | 0 / 7 |
| dive/valid/Check | 36.92 | 400.70 | 10.85× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.84 | 376.60 | 55.06× | 0 / 8 |
| excluded_with/invalid/Check | 4.74 | 329.30 | 69.52× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.09 | 184.70 | 30.32× | 0 / 2 |
| excluded_with/valid/Check | 4.85 | 178.10 | 36.71× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.89 | 474.90 | 68.95× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.98 | 442.10 | 88.85× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.99 | 243.40 | 40.65× | 0 / 3 |
| excluded_with_all/valid/Check | 4.84 | 236.90 | 48.97× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.79 | 376.80 | 55.49× | 0 / 8 |
| excluded_without/invalid/Check | 4.70 | 306.30 | 65.21× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.20 | 173.10 | 27.94× | 0 / 2 |
| excluded_without/valid/Check | 4.86 | 184.00 | 37.86× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.96 | 484.90 | 69.63× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.76 | 430.30 | 90.38× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.11 | 206.60 | 33.82× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 192.70 | 39.44× | 0 / 2 |
| gt/invalid/AllIssues | 64.87 | 656.90 | 10.13× | 0 / 12 |
| gt/invalid/Check | 20.14 | 505.90 | 25.12× | 0 / 11 |
| gt/valid/AllIssues | 18.40 | 197.20 | 10.72× | 0 / 2 |
| gt/valid/Check | 14.43 | 172.10 | 11.93× | 0 / 2 |
| gte/invalid/AllIssues | 7.08 | 258.20 | 36.46× | 0 / 4 |
| gte/invalid/Check | 4.99 | 171.30 | 34.32× | 0 / 3 |
| gte/valid/AllIssues | 6.01 | 51.58 | 8.58× | 0 / 0 |
| gte/valid/Check | 5.31 | 47.43 | 8.93× | 0 / 0 |
| len/invalid/AllIssues | 33.91 | 472.60 | 13.94× | 0 / 9 |
| len/invalid/Check | 14.81 | 403.50 | 27.25× | 0 / 8 |
| len/valid/AllIssues | 6.03 | 52.01 | 8.63× | 0 / 0 |
| len/valid/Check | 5.15 | 46.50 | 9.03× | 0 / 0 |
| lt/invalid/AllIssues | 6.70 | 234.40 | 34.99× | 0 / 4 |
| lt/invalid/Check | 4.83 | 172.80 | 35.74× | 0 / 3 |
| lte/invalid/AllIssues | 6.80 | 247.50 | 36.41× | 0 / 4 |
| lte/invalid/Check | 5.43 | 189.30 | 34.89× | 0 / 3 |
| min/invalid/AllIssues | 6.96 | 233.30 | 33.51× | 0 / 4 |
| min/invalid/Check | 5.15 | 179.30 | 34.80× | 0 / 3 |
| min/valid/AllIssues | 6.02 | 52.38 | 8.71× | 0 / 0 |
| min/valid/Check | 5.08 | 48.33 | 9.51× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.97 | 245.60 | 35.21× | 0 / 4 |
| omitempty/invalid/Check | 5.16 | 190.50 | 36.89× | 0 / 3 |
| omitempty/valid/AllIssues | 6.25 | 49.99 | 8.00× | 0 / 0 |
| omitempty/valid/Check | 5.03 | 44.89 | 8.92× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.76 | 231.60 | 34.27× | 0 / 4 |
| omitzero/invalid/Check | 4.96 | 185.10 | 37.29× | 0 / 3 |
| omitzero/valid/AllIssues | 5.90 | 47.11 | 7.98× | 0 / 0 |
| omitzero/valid/Check | 4.97 | 42.24 | 8.49× | 0 / 0 |
| required/invalid/AllIssues | 72.20 | 584.20 | 8.09× | 0 / 12 |
| required/invalid/Check | 23.45 | 514.90 | 21.96× | 0 / 11 |
| required/valid/AllIssues | 6.04 | 45.92 | 7.61× | 0 / 0 |
| required/valid/Check | 5.03 | 40.13 | 7.98× | 0 / 0 |
| required_if/invalid/AllIssues | 6.80 | 386.10 | 56.77× | 0 / 8 |
| required_if/invalid/Check | 4.82 | 334.80 | 69.47× | 0 / 7 |
| required_if/valid/AllIssues | 6.82 | 198.40 | 29.11× | 0 / 2 |
| required_if/valid/Check | 4.76 | 193.90 | 40.77× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.74 | 334.70 | 49.67× | 0 / 7 |
| required_unless/invalid/Check | 4.65 | 282.30 | 60.75× | 0 / 6 |
| required_unless/valid/AllIssues | 5.92 | 191.00 | 32.25× | 0 / 2 |
| required_unless/valid/Check | 4.89 | 182.50 | 37.34× | 0 / 2 |
| required_with/invalid/AllIssues | 6.71 | 373.60 | 55.69× | 0 / 9 |
| required_with/invalid/Check | 4.65 | 326.50 | 70.23× | 0 / 8 |
| required_with/valid/AllIssues | 5.90 | 184.10 | 31.18× | 0 / 2 |
| required_with/valid/Check | 4.92 | 182.00 | 36.99× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.79 | 378.60 | 55.74× | 0 / 9 |
| required_with_all/invalid/Check | 4.64 | 350.00 | 75.35× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.84 | 183.10 | 31.36× | 0 / 2 |
| required_with_all/valid/Check | 4.77 | 179.90 | 37.71× | 0 / 2 |
| required_without/valid/AllIssues | 5.86 | 174.90 | 29.85× | 0 / 2 |
| required_without/valid/Check | 4.69 | 173.40 | 36.96× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.86 | 195.30 | 33.35× | 0 / 2 |
| required_without_all/valid/Check | 4.75 | 191.50 | 40.28× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.69 | 387.20 | 57.88× | 0 / 9 |
| skip_unless/invalid/Check | 4.67 | 329.30 | 70.59× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.88 | 175.20 | 29.79× | 0 / 1 |
| skip_unless/valid/Check | 4.85 | 170.70 | 35.20× | 0 / 1 |
| unique/invalid/AllIssues | 46.71 | 421.40 | 9.02× | 0 / 8 |
| unique/invalid/Check | 45.69 | 357.60 | 7.83× | 0 / 7 |
| unique/valid/AllIssues | 51.03 | 259.00 | 5.08× | 0 / 4 |
| unique/valid/Check | 51.09 | 249.20 | 4.88× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.45 | 572.30 | 76.87× | 0 / 14 |
| eqcsfield/invalid/Check | 5.67 | 436.20 | 76.88× | 0 / 11 |
| eqcsfield/valid/AllIssues | 7.29 | 204.70 | 28.08× | 0 / 2 |
| eqcsfield/valid/Check | 5.86 | 193.60 | 33.05× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.42 | 335.20 | 45.20× | 0 / 8 |
| eqfield/invalid/Check | 5.80 | 282.20 | 48.64× | 0 / 8 |
| eqfield/valid/AllIssues | 6.80 | 140.10 | 20.61× | 0 / 2 |
| eqfield/valid/Check | 6.00 | 140.60 | 23.43× | 0 / 2 |
| gt/invalid/AllIssues | 70.83 | 1037.00 | 14.64× | 1 / 31 |
| gt/invalid/Check | 17.68 | 900.10 | 50.91× | 0 / 28 |
| gt/valid/AllIssues | 26.25 | 121.90 | 4.64× | 0 / 1 |
| gt/valid/Check | 25.47 | 117.40 | 4.61× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.46 | 559.50 | 74.97× | 0 / 14 |
| gtcsfield/invalid/Check | 5.66 | 449.40 | 79.37× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.71 | 301.50 | 44.91× | 0 / 5 |
| gtcsfield/valid/Check | 5.67 | 287.70 | 50.76× | 0 / 5 |
| gte/invalid/AllIssues | 32.29 | 274.90 | 8.51× | 0 / 4 |
| gte/invalid/Check | 31.65 | 231.20 | 7.30× | 0 / 4 |
| gte/valid/AllIssues | 32.76 | 136.30 | 4.16× | 0 / 1 |
| gte/valid/Check | 31.55 | 128.70 | 4.08× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.46 | 558.00 | 74.76× | 0 / 14 |
| gtecsfield/invalid/Check | 5.74 | 440.00 | 76.62× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.88 | 306.30 | 44.55× | 0 / 5 |
| gtecsfield/valid/Check | 5.89 | 298.60 | 50.70× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.71 | 339.80 | 44.06× | 0 / 8 |
| gtefield/invalid/Check | 5.85 | 302.20 | 51.63× | 0 / 8 |
| gtefield/valid/AllIssues | 6.81 | 173.70 | 25.52× | 0 / 4 |
| gtefield/valid/Check | 5.77 | 168.20 | 29.16× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.46 | 340.10 | 45.57× | 0 / 8 |
| gtfield/invalid/Check | 5.74 | 279.90 | 48.77× | 0 / 8 |
| gtfield/valid/AllIssues | 6.74 | 170.50 | 25.29× | 0 / 4 |
| gtfield/valid/Check | 5.69 | 165.20 | 29.01× | 0 / 4 |
| lt/invalid/AllIssues | 32.36 | 268.30 | 8.29× | 0 / 4 |
| lt/invalid/Check | 31.99 | 223.40 | 6.98× | 0 / 4 |
| lt/valid/AllIssues | 32.27 | 134.70 | 4.17× | 0 / 1 |
| lt/valid/Check | 31.42 | 127.80 | 4.07× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.37 | 552.80 | 75.04× | 0 / 14 |
| ltcsfield/invalid/Check | 5.59 | 432.30 | 77.39× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.66 | 290.60 | 43.63× | 0 / 5 |
| ltcsfield/valid/Check | 5.59 | 290.70 | 51.96× | 0 / 5 |
| lte/invalid/AllIssues | 32.00 | 276.80 | 8.65× | 0 / 4 |
| lte/invalid/Check | 32.15 | 232.60 | 7.23× | 0 / 4 |
| lte/valid/AllIssues | 32.11 | 135.40 | 4.22× | 0 / 1 |
| lte/valid/Check | 32.54 | 134.00 | 4.12× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.50 | 556.80 | 74.20× | 0 / 14 |
| ltecsfield/invalid/Check | 5.65 | 456.50 | 80.81× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.94 | 300.10 | 43.24× | 0 / 5 |
| ltecsfield/valid/Check | 5.91 | 300.50 | 50.86× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.59 | 333.70 | 43.94× | 0 / 8 |
| ltefield/invalid/Check | 5.97 | 293.40 | 49.10× | 0 / 8 |
| ltefield/valid/AllIssues | 6.78 | 171.20 | 25.26× | 0 / 4 |
| ltefield/valid/Check | 6.16 | 175.40 | 28.46× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.65 | 335.60 | 43.85× | 0 / 8 |
| ltfield/invalid/Check | 5.82 | 290.90 | 50.01× | 0 / 8 |
| ltfield/valid/AllIssues | 6.76 | 172.50 | 25.50× | 0 / 4 |
| ltfield/valid/Check | 6.02 | 176.00 | 29.25× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.53 | 414.00 | 54.98× | 0 / 8 |
| necsfield/invalid/Check | 5.83 | 321.20 | 55.14× | 0 / 7 |
| necsfield/valid/AllIssues | 6.64 | 298.50 | 44.94× | 0 / 5 |
| necsfield/valid/Check | 5.68 | 286.20 | 50.35× | 0 / 5 |
| nefield/invalid/AllIssues | 7.58 | 275.80 | 36.38× | 0 / 5 |
| nefield/invalid/Check | 5.80 | 236.60 | 40.81× | 0 / 5 |
| nefield/valid/AllIssues | 6.70 | 161.70 | 24.12× | 0 / 4 |
| nefield/valid/Check | 5.75 | 157.70 | 27.42× | 0 / 4 |
| required/invalid/AllIssues | 27.61 | 567.70 | 20.56× | 0 / 13 |
| required/invalid/Check | 26.00 | 454.80 | 17.49× | 0 / 11 |
| required/valid/AllIssues | 13.88 | 142.80 | 10.29× | 0 / 2 |
| required/valid/Check | 12.83 | 140.50 | 10.95× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.09× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.53× / 43.25× | 17.86× / 35.19× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.77× / 38.72× | 18.48× / 32.56× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.90× / 13.17× | 6.88× / 13.95× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.41× / 16.55× | 4.81× / 16.56× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.43× / 37.62× | 20.22× / 32.24× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.13× / 5.67× | 6.25× / 5.58× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.96× / 23.53× | 5.71× / 22.74× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.69× / 6.99× | 3.61× / 7.22× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.86× / 37.58× | 7.42× / 33.95× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 58.90× / 88.22× | 41.26× / 19.60× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 14.87× / 1.81× | 15.00× / 2.04× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.66× / 36.76× | 7.66× / 25.83× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.86× / 32.96× | 7.56× / 27.45× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.19× / 35.21× | 8.12× / 27.76× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.26× / — | 8.92× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 46.89× / 76.49× | 38.88× / 73.85× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.40× / 76.03× | 36.44× / 70.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 50.49× / 80.68× | 39.82× / 71.38× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 57.90× / 100.58× | 48.57× / 90.52× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.82× / 77.26× | 41.84× / 73.08× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.80× / 100.25× | 45.36× / 88.56× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.91× / 24.03× | 5.85× / 20.15× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.21× / 15.95× | 2.19× / 14.65× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.93× / 229.50× | 8.13× / 14.22× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.45× / 35.68× | 10.78× / 28.88× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.39× / 35.80× | 9.19× / 28.87× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.39× / 38.91× | 9.29× / 29.41× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.02× / 41.75× | 19.56× / 43.38× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.07× / 14.42× | 16.86× / 14.73× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.17× / 17.39× | 3.80× / 19.02× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.83× / 7.05× | 1.97× / 7.23× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.39× / 39.44× | 8.34× / 23.12× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.55× / 31.15× | 6.77× / 25.50× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.52× / 32.40× | 7.45× / 26.83× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.41× / 35.13× | 11.17× / 27.46× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.10× / 34.63× | 9.46× / 29.81× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.49× / 36.38× | 10.07× / 28.58× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.97× / 32.94× | 8.74× / 27.76× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.43× / 29.48× | 4.24× / 24.61× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.67× / 34.72× | 10.38× / 29.97× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 11.39× / — | 9.68× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.99× / 39.06× | 12.77× / 32.30× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.25× / 37.33× | 14.13× / 30.00× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.19× / 42.31× | 6.96× / 33.94× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.38× / — | 4.61× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.16× / 38.73× | 6.82× / 30.29× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.08× / 34.22× | 8.48× / 27.34× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.03× / 42.32× | 18.49× / 33.72× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 15.77× / 36.36× | 6.04× / 32.52× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.38× / 83.44× | 37.36× / 76.10× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 45.12× / 78.44× | 36.61× / 72.37× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 46.35× / 83.39× | 37.19× / 72.18× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.32× / 113.77× | 43.75× / 98.10× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 47.90× / 71.79× | 38.68× / 68.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.08× / 73.48× | 36.84× / 70.35× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 40.78× / 75.18× | 34.96× / 72.21× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 13.19× / 44.50× | 7.06× / 25.81× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.25× / 33.16× | 7.89× / 26.71× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.21× / 35.79× | 19.56× / 30.10× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 7.03× / 27.65× | 6.81× / 25.93× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.67× / 20.89× | 10.92× / 23.91× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.60× / 22.19× | 10.72× / 21.10× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.34%** of runtime statements. The union with the new upstream and core tests covers **97.34%** (0 additional statements out of 640). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in the rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive | 51.99 | 7.32× | 0 | False |
| Maps/unique | 51.03 | 5.08× | 0 | False |
| Rules/email | 44.78 | 15.00× | 0 | False |
| Rules/alphaunicode | 43.46 | 4.81× | 0 | False |
| Rules/ipv6 | 42.64 | 1.97× | 0 | False |
| Times/gte | 32.76 | 4.16× | 0 | False |
| Times/lt | 32.27 | 4.17× | 0 | False |
| Times/lte | 32.11 | 4.22× | 0 | False |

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
  --milestone 'Expanded capture baseline' docs/upstream-expanded-cases-2026-10-11.json \
  --milestone 'Duration support' docs/upstream-duration-cases-2026-10-11.json \
  --milestone 'Omission controls' docs/upstream-features-cases-2026-10-11.json \
  --milestone 'Conditional rules' docs/upstream-conditional-cases-2026-10-11.json \
  --milestone 'Map support' docs/upstream-maps-cases-2026-10-12.json \
  --milestone 'Time support' docs/upstream-times-cases-2026-10-12.json \
  --milestone 'Simplification and map speed' docs/upstream-simplify-cases-2026-10-12.json \
  --milestone 'Email and HTTP URL speed' docs/upstream-addresses-cases-2026-10-12.json \
  --current-label 'Sorted map key buffers' \
  --date 2026-10-12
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
