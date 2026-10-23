# Upstream validator support and speed matrix

Recorded 2026-10-23. Upstream: go-playground/validator v10.30.5.

The adapter runs **3722 cases across 187 upstream tag names** from 251 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1890 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 476 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 980 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 376 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 285 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 234 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 163 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3637 runnable cases agree on acceptance.** 24 cases have fixed acceptance differences. 61 cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. 264 further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. Rejection checks are not runnable cases. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| Color, checksum, and identifier rules | 2691 | 1192 / 355 / 795 / 349 | 151 | 151 | 0 |
| Service and account rules | 3023 | 1506 / 364 / 804 / 349 | 332 | 323 | 9 |
| Country, currency, and postcode rules | 3093 | 1576 / 364 / 804 / 349 | 70 | 70 | 0 |
| Field text, default, checksum, and time zone rules | 3133 | 1600 / 374 / 810 / 349 | 40 | 34 | 10 |
| Socket address, cross-struct, and unique rules | 3365 | 1718 / 408 / 884 / 355 | 232 | 152 | 34 |
| OR rules and argument escapes | 3400 | 1727 / 412 / 894 / 367 | 35 | 13 | 4 |
| Presence rules on value structs | 3404 | 1727 / 416 / 894 / 367 | 4 | 4 | 4 |
| Generation checks and contract classes | 3494 | 1740 / 428 / 951 / 375 | 90 | 25 | 12 |
| URN rules | 3578 | 1824 / 428 / 951 / 375 | 84 | 84 | 0 |
| More generator shapes | 3665 | 1851 / 467 / 971 / 376 | 87 | 66 | 39 |
| validateFn and file-system rules | 3708 | 1876 / 476 / 980 / 376 | 43 | 34 | 9 |
| Image and mimetype rules | 3722 | 1890 / 476 / 980 / 376 | 14 | 14 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| bcp47_language_tag | 9 | 9 | 0 | 0 | 1 |

## Method

The capture command reads the upstream module from the Go module cache. The manifest and go.sum pin the module version and module checksum. The capture command copies the module to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 20.52 | 518.60 | 25.27× | 1 / 19 |
| dive/valid | 2.75 | 331.50 | 120.59× | 0 / 11 |
| empty | 1.89 | 32.72 | 17.33× | 0 / 0 |
| integer_bounds/high | 2.30 | 263.70 | 114.70× | 0 / 8 |
| integer_bounds/low | 2.31 | 242.90 | 105.33× | 0 / 8 |
| integer_bounds/valid | 1.86 | 94.17 | 50.49× | 0 / 1 |
| length/invalid | 3.63 | 250.60 | 69.04× | 0 / 8 |
| length/valid | 4.94 | 83.22 | 16.84× | 0 / 1 |
| multiple_rules/valid | 4.32 | 123.50 | 28.56× | 0 / 1 |
| nested/invalid | 3.79 | 689.00 | 181.84× | 0 / 21 |
| nested/nil | 2.39 | 200.00 | 83.58× | 0 / 6 |
| nested/valid | 2.26 | 299.40 | 132.36× | 0 / 8 |
| required_pointers/nil | 3.59 | 556.90 | 155.08× | 0 / 16 |
| required_pointers/zero | 2.04 | 200.00 | 97.85× | 0 / 6 |
| required_slice/nil | 2.44 | 246.60 | 100.86× | 0 / 8 |
| required_slice/valid | 1.86 | 79.12 | 42.49× | 0 / 1 |
| required_values/invalid | 3.57 | 661.70 | 185.19× | 0 / 22 |
| required_values/valid | 2.04 | 151.30 | 74.09× | 0 / 3 |
| siblings/invalid | 2.43 | 318.30 | 131.15× | 0 / 11 |
| siblings/valid | 1.85 | 156.10 | 84.56× | 0 / 4 |
| slice_bounds/empty | 2.32 | 256.10 | 110.29× | 0 / 8 |
| slice_bounds/long | 2.30 | 275.70 | 120.03× | 0 / 8 |
| slice_bounds/valid | 1.87 | 106.60 | 57.10× | 0 / 1 |
| string_bounds/empty | 3.48 | 253.50 | 72.82× | 0 / 8 |
| string_bounds/long | 6.43 | 278.10 | 43.26× | 0 / 8 |
| string_bounds/valid | 4.76 | 99.11 | 20.83× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymous/invalid/AllIssues | 6.85 | 601.10 | 87.80× | 0 / 16 |
| TestAnonymous/invalid/Check | 4.93 | 373.00 | 75.63× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.64 | 49.44 | 8.77× | 0 / 0 |
| TestAnonymous/valid/Check | 4.91 | 41.01 | 8.36× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.83 | 425.80 | 62.33× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.82 | 269.80 | 55.95× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.60 | 137.60 | 24.57× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.92 | 131.80 | 26.77× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 73.06 | 2496.00 | 34.16× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.15 | 1653.00 | 320.85× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.42 | 791.70 | 29.97× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 5.03 | 545.70 | 108.42× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.93 | 352.90 | 50.94× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.85 | 203.20 | 41.89× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.03 | 69.68 | 11.56× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.91 | 63.63 | 12.95× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.74 | 362.20 | 46.81× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.92 | 229.20 | 38.73× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.15 | 93.84 | 13.12× | 0 / 1 |
| TestChangeTag/valid/Check | 5.95 | 89.91 | 15.11× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 10.73 | 571.80 | 53.29× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.15 | 427.50 | 59.82× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 25.82 | 425.30 | 16.47× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.79 | 283.80 | 11.45× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 17.22 | 153.80 | 8.93× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 17.54 | 149.40 | 8.52× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 7.82 | 411.80 | 52.64× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.72 | 270.80 | 40.29× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 7.56 | 144.00 | 19.06× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.94 | 139.10 | 20.05× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.81 | 416.40 | 53.29× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.80 | 268.60 | 39.48× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.55 | 138.90 | 18.39× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.94 | 134.80 | 19.42× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.15 | 626.40 | 87.62× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.33 | 457.90 | 85.96× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.35 | 268.40 | 42.27× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.24 | 262.90 | 50.22× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 8.49 | 1513.00 | 178.19× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.54 | 1139.00 | 205.63× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.62 | 711.10 | 107.35× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.65 | 702.80 | 124.46× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 9.09 | 1909.00 | 209.94× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.63 | 1438.00 | 255.42× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 6.91 | 809.80 | 117.18× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.66 | 808.90 | 142.99× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 8.08 | 1519.00 | 187.97× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.42 | 1095.00 | 201.92× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.57 | 699.30 | 106.37× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.53 | 700.00 | 126.63× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 9.26 | 1924.00 | 207.87× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.55 | 1426.00 | 257.08× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 7.11 | 809.20 | 113.86× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.73 | 810.60 | 141.56× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.14 | 610.10 | 85.42× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.47 | 457.50 | 83.62× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.30 | 272.40 | 43.24× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.22 | 272.50 | 52.21× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 8.23 | 1184.00 | 143.78× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.86 | 708.00 | 145.80× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.59 | 64.86 | 11.60× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.92 | 59.00 | 11.99× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.10 | 108.20 | 17.73× | 0 / 1 |
| TestDurationType/valid/Check | 4.94 | 103.90 | 21.03× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.84 | 406.80 | 59.46× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.07 | 266.70 | 52.61× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.01 | 136.30 | 22.67× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.00 | 131.40 | 26.25× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.94 | 405.50 | 58.45× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.04 | 276.40 | 54.88× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.07 | 137.10 | 22.59× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.10 | 131.10 | 25.72× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.89 | 619.70 | 89.93× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.08 | 460.00 | 90.55× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.12 | 295.40 | 48.28× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.00 | 283.60 | 56.70× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.83 | 554.60 | 81.24× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.98 | 403.60 | 81.01× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.06 | 247.80 | 40.86× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.96 | 241.80 | 48.80× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.15 | 3417.00 | 336.65× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.95 | 2872.00 | 579.85× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.44 | 1879.00 | 291.82× | 0 / 30 |
| TestExcludedWith/valid/Check | 5.00 | 1875.00 | 375.08× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.41 | 3914.00 | 375.98× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.98 | 3687.00 | 740.66× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.45 | 1910.00 | 296.35× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.95 | 1908.00 | 385.22× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.58 | 3136.00 | 296.41× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.94 | 2866.00 | 580.28× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.41 | 1686.00 | 262.99× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.93 | 1707.00 | 346.25× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.01 | 4032.00 | 366.21× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.98 | 3788.00 | 760.95× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.40 | 1857.00 | 290.11× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 5.06 | 1852.00 | 366.08× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.52 | 428.40 | 24.45× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 17.00 | 284.10 | 16.71× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.85 | 154.30 | 6.21× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.52 | 150.40 | 6.13× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 8.00 | 419.90 | 52.47× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.83 | 280.50 | 41.07× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 7.67 | 141.10 | 18.40× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.69 | 136.20 | 20.35× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.84 | 412.80 | 52.63× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.83 | 278.20 | 40.70× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.77 | 140.50 | 18.09× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.86 | 132.60 | 19.33× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.83 | 331.20 | 48.46× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.84 | 176.40 | 36.44× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.99 | 82.73 | 13.81× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.92 | 79.96 | 16.26× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 7.85 | 471.60 | 60.06× | 0 / 15 |
| TestFieldContains/invalid/Check | 6.74 | 329.50 | 48.90× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 7.55 | 200.20 | 26.51× | 0 / 4 |
| TestFieldContains/valid/Check | 6.73 | 193.40 | 28.73× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 8.15 | 480.70 | 58.95× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 6.74 | 330.60 | 49.05× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 7.54 | 200.30 | 26.55× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.78 | 193.70 | 28.56× | 0 / 4 |
| TestGtField/invalid/AllIssues | 15.10 | 535.90 | 35.49× | 0 / 16 |
| TestGtField/invalid/Check | 13.30 | 389.30 | 29.27× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.72 | 238.80 | 16.22× | 0 / 4 |
| TestGtField/valid/Check | 13.29 | 231.20 | 17.40× | 0 / 4 |
| TestGteField/invalid/AllIssues | 16.85 | 556.00 | 33.00× | 0 / 16 |
| TestGteField/invalid/Check | 15.01 | 397.90 | 26.51× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.42 | 234.90 | 17.50× | 0 / 4 |
| TestGteField/valid/Check | 12.17 | 234.70 | 19.29× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 43.92 | 1570.00 | 35.75× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 5.01 | 994.60 | 198.64× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 5.59 | 130.70 | 23.40× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.91 | 126.90 | 25.82× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 6.84 | 407.00 | 59.49× | 0 / 13 |
| TestIsDefault/invalid/Check | 4.92 | 266.50 | 54.11× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 6.09 | 130.60 | 21.45× | 0 / 1 |
| TestIsDefault/valid/Check | 4.91 | 125.50 | 25.54× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.10 | 491.10 | 69.14× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.25 | 342.30 | 65.22× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.33 | 201.00 | 31.77× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.25 | 192.30 | 36.64× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.84 | 369.10 | 53.95× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.97 | 221.10 | 44.50× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.05 | 87.70 | 14.50× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.92 | 81.31 | 16.51× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.88 | 402.30 | 28.98× | 0 / 12 |
| TestIsGt/invalid/Check | 12.44 | 249.90 | 20.09× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.31 | 115.80 | 8.70× | 0 / 1 |
| TestIsGt/valid/Check | 12.46 | 109.60 | 8.80× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.96 | 409.20 | 22.78× | 0 / 12 |
| TestIsGte/invalid/Check | 16.67 | 265.90 | 15.95× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.59 | 109.30 | 9.43× | 0 / 1 |
| TestIsGte/valid/Check | 10.45 | 105.10 | 10.06× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 13.83 | 409.90 | 29.64× | 0 / 12 |
| TestIsLt/invalid/Check | 12.50 | 255.20 | 20.42× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.25 | 119.80 | 9.04× | 0 / 1 |
| TestIsLt/valid/Check | 12.49 | 112.40 | 9.00× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.65 | 414.90 | 23.51× | 0 / 12 |
| TestIsLte/invalid/Check | 16.68 | 271.80 | 16.29× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.57 | 115.70 | 10.00× | 0 / 1 |
| TestIsLte/valid/Check | 10.49 | 109.70 | 10.46× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.11 | 496.50 | 69.81× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.32 | 357.20 | 67.18× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.32 | 190.60 | 30.14× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.08 | 186.20 | 36.62× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.87 | 372.00 | 54.16× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.95 | 223.30 | 45.10× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.92 | 92.32 | 15.59× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.85 | 87.34 | 18.00× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 43.16 | 618.20 | 14.32× | 0 / 15 |
| TestKeyOrs/invalid/Check | 17.18 | 546.80 | 31.83× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 31.22 | 362.10 | 11.60× | 0 / 8 |
| TestKeyOrs/valid/Check | 30.37 | 360.90 | 11.88× | 0 / 8 |
| TestKeys/invalid/AllIssues | 123.00 | 1562.00 | 12.70× | 1 / 38 |
| TestKeys/invalid/Check | 21.33 | 1423.00 | 66.71× | 0 / 37 |
| TestKeys/valid/AllIssues | 77.47 | 938.70 | 12.12× | 0 / 22 |
| TestKeys/valid/Check | 80.39 | 942.50 | 11.72× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.84 | 364.90 | 53.32× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.93 | 217.70 | 44.13× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.05 | 87.26 | 14.41× | 0 / 1 |
| TestLenValidation/valid/Check | 4.89 | 80.83 | 16.53× | 0 / 1 |
| TestLookup/valid/AllIssues | 6.06 | 331.20 | 54.62× | 0 / 8 |
| TestLookup/valid/Check | 4.94 | 328.10 | 66.42× | 0 / 8 |
| TestLtField/invalid/AllIssues | 15.16 | 530.80 | 35.01× | 0 / 16 |
| TestLtField/invalid/Check | 8.82 | 386.40 | 43.81× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.99 | 241.60 | 16.12× | 0 / 4 |
| TestLtField/valid/Check | 14.20 | 234.00 | 16.48× | 0 / 4 |
| TestLteField/invalid/AllIssues | 16.85 | 550.30 | 32.66× | 0 / 16 |
| TestLteField/invalid/Check | 9.57 | 394.40 | 41.20× | 0 / 11 |
| TestLteField/valid/AllIssues | 13.53 | 234.40 | 17.32× | 0 / 4 |
| TestLteField/valid/Check | 12.16 | 233.90 | 19.24× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 79.93 | 900.10 | 11.26× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 31.71 | 845.10 | 26.65× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 42.96 | 844.30 | 19.65× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 35.58 | 838.20 | 23.56× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.23 | 305.40 | 9.48× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.24 | 304.90 | 9.46× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 60.24 | 494.50 | 8.21× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.99 | 445.00 | 15.35× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.73 | 318.70 | 10.04× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.64 | 316.00 | 9.99× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.68 | 95.31 | 12.41× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.54 | 89.60 | 11.88× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 89.24 | 747.10 | 8.37× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.00 | 702.30 | 25.08× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.60 | 574.10 | 10.14× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.35 | 572.50 | 9.98× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 37.93 | 443.80 | 11.70× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.19 | 399.10 | 14.68× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 32.81 | 279.00 | 8.50× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.81 | 276.40 | 8.97× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 61.58 | 552.90 | 8.98× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.89 | 506.60 | 18.16× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 35.41 | 330.20 | 9.33× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.47 | 325.00 | 9.16× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 27.92 | 246.00 | 8.81× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.69 | 244.00 | 8.22× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 55.85 | 459.30 | 8.22× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.81 | 409.50 | 14.72× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 32.97 | 294.80 | 8.94× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.27 | 286.90 | 9.17× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 61.79 | 507.60 | 8.21× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 28.98 | 456.80 | 15.76× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 65.24 | 547.20 | 8.39× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.15 | 493.40 | 15.84× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.50 | 360.40 | 10.76× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.16 | 351.70 | 10.61× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 63.71 | 790.70 | 12.41× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.27 | 738.40 | 25.23× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 56.11 | 510.00 | 9.09× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.33 | 459.70 | 17.46× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 78.52 | 791.50 | 10.08× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 34.98 | 742.30 | 21.22× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 59.00 | 524.10 | 8.88× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.06 | 477.50 | 17.02× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.84 | 376.90 | 55.12× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.89 | 227.00 | 46.45× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 6.03 | 95.35 | 15.80× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.82 | 92.61 | 19.20× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.86 | 393.30 | 57.36× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.97 | 244.30 | 49.15× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 6.10 | 112.30 | 18.42× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.91 | 108.30 | 22.04× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.83 | 370.60 | 54.30× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.90 | 219.40 | 44.78× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.04 | 91.15 | 15.09× | 0 / 1 |
| TestMinValidation/valid/Check | 4.86 | 87.53 | 18.00× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 6.84 | 433.90 | 63.40× | 0 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.92 | 296.50 | 60.25× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 6.05 | 124.90 | 20.64× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.88 | 120.50 | 24.71× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 29.31 | 996.10 | 33.98× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.96 | 598.30 | 120.72× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.56 | 438.20 | 66.81× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.94 | 437.80 | 88.61× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.88 | 471.40 | 68.53× | 0 / 14 |
| TestNestedStructValidation/invalid/Check | 4.93 | 323.10 | 65.47× | 0 / 9 |
| TestNestedStructValidation/valid/AllIssues | 6.00 | 213.40 | 35.58× | 0 / 3 |
| TestNestedStructValidation/valid/Check | 4.91 | 206.20 | 42.02× | 0 / 3 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.82 | 328.00 | 48.08× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.83 | 178.50 | 36.94× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.71 | 114.10 | 19.97× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.90 | 108.00 | 22.04× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 7.41 | 693.40 | 93.60× | 0 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.81 | 335.20 | 69.66× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 6.04 | 163.30 | 27.04× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.85 | 157.60 | 32.47× | 0 / 3 |
| TestOmitZero/invalid/AllIssues | 8.90 | 444.10 | 49.89× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.10 | 295.50 | 41.64× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.82 | 147.80 | 7.85× | 0 / 1 |
| TestOmitZero/valid/Check | 17.77 | 144.00 | 8.10× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.89 | 269.10 | 39.05× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.96 | 222.30 | 44.85× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 6.22 | 73.16 | 11.76× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 5.17 | 68.22 | 13.18× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.88 | 382.30 | 55.58× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.87 | 246.00 | 50.52× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.03 | 108.30 | 17.95× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.86 | 102.50 | 21.11× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 8.27 | 450.70 | 54.52× | 0 / 13 |
| TestOrTag/invalid/Check | 6.73 | 314.70 | 46.77× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.84 | 412.90 | 60.35× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 5.03 | 264.60 | 52.59× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 6.03 | 56.42 | 9.35× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.82 | 50.20 | 10.42× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 356.10 | 834.40 | 2.34× | 0 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 357.70 | 697.00 | 1.95× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 119.80 | 321.30 | 2.68× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 120.20 | 320.20 | 2.66× | 0 / 4 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 6.04 | 116.20 | 19.22× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.94 | 110.90 | 22.44× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 7.01 | 2363.00 | 336.99× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.25 | 2392.00 | 382.48× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.88 | 647.00 | 94.05× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.09 | 508.40 | 99.90× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 6.86 | 657.00 | 95.84× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.86 | 522.60 | 107.53× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 6.06 | 387.20 | 63.85× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.92 | 385.20 | 78.37× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.88 | 490.50 | 71.25× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.92 | 445.50 | 90.48× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.13 | 303.30 | 49.50× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 5.04 | 303.00 | 60.18× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 6.89 | 624.70 | 90.65× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.92 | 496.90 | 101.04× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 6.04 | 345.90 | 57.32× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 5.02 | 346.50 | 68.98× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 6.88 | 347.60 | 50.55× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.86 | 206.90 | 42.59× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.04 | 79.49 | 13.17× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.94 | 74.31 | 15.05× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.81 | 682.50 | 100.22× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 5.07 | 533.30 | 105.17× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.40 | 965.50 | 150.93× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.21 | 958.20 | 183.77× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 6.45 | 1899.00 | 294.46× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.29 | 1916.00 | 362.40× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.70 | 1709.00 | 196.46× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.64 | 1526.00 | 270.57× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.36 | 675.70 | 91.78× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.07 | 672.60 | 110.81× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 8.06 | 1814.00 | 225.12× | 0 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.87 | 1709.00 | 351.21× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 6.43 | 1159.00 | 180.14× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 4.90 | 1140.00 | 232.61× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.04 | 301.50 | 49.88× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.98 | 300.00 | 60.24× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.13 | 296.40 | 48.36× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.98 | 295.50 | 59.35× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.84 | 577.40 | 84.40× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.97 | 426.30 | 85.69× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 6.46 | 2341.00 | 362.10× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.72 | 2324.00 | 406.58× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.86 | 409.00 | 59.59× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.94 | 270.20 | 54.67× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 6.01 | 136.80 | 22.76× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.91 | 131.90 | 26.84× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.84 | 407.40 | 59.54× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.90 | 268.50 | 54.80× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.06 | 136.60 | 22.53× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.94 | 132.30 | 26.78× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.72 | 1991.00 | 204.79× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.91 | 1146.00 | 233.59× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.50 | 338.20 | 52.06× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.12 | 344.00 | 67.17× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.57 | 3153.00 | 272.52× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.83 | 1750.00 | 361.94× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.45 | 435.20 | 67.51× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.87 | 438.50 | 90.04× | 0 / 10 |
| TestStructOnlyValidation/invalid/AllIssues | 7.43 | 701.40 | 94.40× | 0 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.83 | 341.70 | 70.77× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 6.04 | 192.90 | 31.93× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.89 | 190.90 | 39.05× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 9.32 | 2029.00 | 217.77× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.81 | 1164.00 | 242.00× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.47 | 340.30 | 52.57× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.89 | 337.60 | 69.00× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 96.68 | 4883.00 | 50.51× | 2 / 155 |
| TestStructStringValidation/invalid/Check | 5.32 | 2804.00 | 527.56× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 42.77 | 879.40 | 20.56× | 0 / 18 |
| TestStructStringValidation/valid/Check | 41.47 | 872.90 | 21.05× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 8.95 | 1927.00 | 215.26× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 4.83 | 1054.00 | 218.31× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 6.43 | 264.10 | 41.05× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.02 | 261.90 | 52.21× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 118.20 | 1069.00 | 9.04× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 51.63 | 1018.00 | 19.72× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.84 | 868.50 | 12.99× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.23 | 862.20 | 13.22× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.82 | 363.00 | 53.21× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.97 | 224.30 | 45.09× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.87 | 365.20 | 46.43× | 0 / 12 |
| TestTranslations/invalid/Check | 5.92 | 222.50 | 37.55× | 0 / 7 |
| TestUnexposedStruct/valid/AllIssues | 5.59 | 79.57 | 14.22× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.92 | 73.55 | 14.96× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 7.12 | 436.40 | 61.27× | 0 / 15 |
| TestUniqueValidation/invalid/Check | 5.33 | 306.50 | 57.46× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 6.43 | 176.50 | 27.43× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.41 | 172.50 | 31.88× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 9.23 | 392.20 | 42.51× | 0 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 7.71 | 250.60 | 32.52× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 8.44 | 145.10 | 17.19× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.33 | 138.30 | 18.87× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 6.89 | 681.10 | 98.88× | 0 / 18 |
| TestValidateFn/invalid/Check | 5.07 | 540.90 | 106.77× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 6.05 | 448.50 | 74.12× | 0 / 8 |
| TestValidateFn/valid/Check | 4.89 | 446.40 | 91.36× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 7.66 | 461.70 | 60.29× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.92 | 256.00 | 52.03× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.11 | 191.70 | 31.36× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.98 | 186.50 | 37.46× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 17.17 | 408.80 | 23.81× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 16.48 | 272.30 | 16.52× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 31.49 | 245.80 | 7.81× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 31.33 | 241.30 | 7.70× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 6.84 | 359.40 | 52.56× | 0 / 12 |
| Test_port_validator/invalid/Check | 4.86 | 213.40 | 43.88× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 6.04 | 81.12 | 13.44× | 0 / 1 |
| Test_port_validator/valid/Check | 4.86 | 75.41 | 15.53× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.86 | 185.10 | 26.97× | 0 / 3 |
| eq/invalid/Check | 4.92 | 162.70 | 33.10× | 0 / 3 |
| eq/valid/AllIssues | 6.06 | 53.91 | 8.90× | 0 / 0 |
| eq/valid/Check | 4.90 | 49.64 | 10.12× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 6.84 | 179.90 | 26.32× | 0 / 3 |
| eqcsfield/invalid/Check | 4.91 | 160.00 | 32.58× | 0 / 3 |
| eqcsfield/valid/AllIssues | 6.04 | 51.78 | 8.58× | 0 / 0 |
| eqcsfield/valid/Check | 4.86 | 46.86 | 9.64× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.92 | 180.80 | 26.11× | 0 / 3 |
| eqfield/invalid/Check | 4.86 | 159.40 | 32.81× | 0 / 3 |
| eqfield/valid/AllIssues | 6.04 | 52.49 | 8.69× | 0 / 0 |
| eqfield/valid/Check | 4.91 | 47.24 | 9.63× | 0 / 0 |
| gt/invalid/AllIssues | 6.87 | 180.90 | 26.34× | 0 / 3 |
| gt/invalid/Check | 4.91 | 160.20 | 32.62× | 0 / 3 |
| gt/valid/AllIssues | 6.04 | 54.22 | 8.98× | 0 / 0 |
| gt/valid/Check | 4.89 | 49.80 | 10.18× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 6.84 | 178.80 | 26.16× | 0 / 3 |
| gtcsfield/invalid/Check | 4.92 | 157.30 | 31.98× | 0 / 3 |
| gtcsfield/valid/AllIssues | 6.04 | 51.51 | 8.52× | 0 / 0 |
| gtcsfield/valid/Check | 4.86 | 46.84 | 9.64× | 0 / 0 |
| gte/invalid/AllIssues | 6.85 | 185.10 | 27.01× | 0 / 3 |
| gte/invalid/Check | 4.92 | 165.30 | 33.57× | 0 / 3 |
| gte/valid/AllIssues | 6.07 | 67.58 | 11.14× | 0 / 0 |
| gte/valid/Check | 4.85 | 64.59 | 13.31× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 6.83 | 178.10 | 26.06× | 0 / 3 |
| gtecsfield/invalid/Check | 4.86 | 159.20 | 32.74× | 0 / 3 |
| gtecsfield/valid/AllIssues | 6.05 | 51.37 | 8.49× | 0 / 0 |
| gtecsfield/valid/Check | 4.89 | 46.72 | 9.55× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.86 | 177.70 | 25.91× | 0 / 3 |
| gtefield/invalid/Check | 4.90 | 157.80 | 32.22× | 0 / 3 |
| gtefield/valid/AllIssues | 6.05 | 52.06 | 8.60× | 0 / 0 |
| gtefield/valid/Check | 4.90 | 46.96 | 9.59× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.86 | 180.40 | 26.31× | 0 / 3 |
| gtfield/invalid/Check | 4.86 | 157.90 | 32.51× | 0 / 3 |
| gtfield/valid/AllIssues | 6.02 | 52.65 | 8.74× | 0 / 0 |
| gtfield/valid/Check | 4.90 | 46.90 | 9.57× | 0 / 0 |
| len/invalid/AllIssues | 6.87 | 180.20 | 26.25× | 0 / 3 |
| len/invalid/Check | 4.91 | 161.50 | 32.87× | 0 / 3 |
| len/valid/AllIssues | 6.04 | 53.95 | 8.93× | 0 / 0 |
| len/valid/Check | 4.89 | 49.57 | 10.14× | 0 / 0 |
| lt/invalid/AllIssues | 6.87 | 188.10 | 27.36× | 0 / 3 |
| lt/invalid/Check | 4.88 | 168.60 | 34.51× | 0 / 3 |
| lt/valid/AllIssues | 6.04 | 62.36 | 10.33× | 0 / 0 |
| lt/valid/Check | 4.89 | 58.10 | 11.87× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 6.82 | 180.10 | 26.41× | 0 / 3 |
| ltcsfield/invalid/Check | 4.91 | 158.10 | 32.23× | 0 / 3 |
| ltcsfield/valid/AllIssues | 6.03 | 51.38 | 8.52× | 0 / 0 |
| ltcsfield/valid/Check | 4.87 | 46.49 | 9.55× | 0 / 0 |
| lte/invalid/AllIssues | 6.79 | 191.40 | 28.19× | 0 / 3 |
| lte/invalid/Check | 4.92 | 167.90 | 34.13× | 0 / 3 |
| lte/valid/AllIssues | 6.06 | 62.12 | 10.25× | 0 / 0 |
| lte/valid/Check | 4.89 | 58.12 | 11.89× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 6.84 | 180.90 | 26.43× | 0 / 3 |
| ltecsfield/invalid/Check | 4.84 | 157.40 | 32.51× | 0 / 3 |
| ltecsfield/valid/AllIssues | 6.08 | 51.30 | 8.44× | 0 / 0 |
| ltecsfield/valid/Check | 4.90 | 46.64 | 9.53× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.87 | 179.00 | 26.06× | 0 / 3 |
| ltefield/invalid/Check | 4.85 | 157.20 | 32.39× | 0 / 3 |
| ltefield/valid/AllIssues | 6.05 | 52.06 | 8.60× | 0 / 0 |
| ltefield/valid/Check | 4.89 | 46.98 | 9.61× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.83 | 180.10 | 26.35× | 0 / 3 |
| ltfield/invalid/Check | 4.83 | 156.90 | 32.48× | 0 / 3 |
| ltfield/valid/AllIssues | 6.02 | 52.00 | 8.64× | 0 / 0 |
| ltfield/valid/Check | 4.90 | 46.93 | 9.58× | 0 / 0 |
| max/invalid/AllIssues | 6.88 | 192.20 | 27.93× | 0 / 3 |
| max/invalid/Check | 4.90 | 171.40 | 34.99× | 0 / 3 |
| max/valid/AllIssues | 6.05 | 64.20 | 10.61× | 0 / 0 |
| max/valid/Check | 4.96 | 60.05 | 12.09× | 0 / 0 |
| min/invalid/AllIssues | 6.89 | 193.30 | 28.06× | 0 / 3 |
| min/invalid/Check | 4.87 | 172.80 | 35.46× | 0 / 3 |
| min/valid/AllIssues | 6.54 | 65.99 | 10.10× | 0 / 0 |
| min/valid/Check | 4.83 | 61.78 | 12.80× | 0 / 0 |
| ne/invalid/AllIssues | 6.84 | 185.20 | 27.06× | 0 / 3 |
| ne/invalid/Check | 4.91 | 160.30 | 32.63× | 0 / 3 |
| ne/valid/AllIssues | 6.04 | 54.75 | 9.06× | 0 / 0 |
| ne/valid/Check | 4.90 | 50.32 | 10.26× | 0 / 0 |
| necsfield/invalid/AllIssues | 6.84 | 177.80 | 25.98× | 0 / 3 |
| necsfield/invalid/Check | 4.82 | 160.70 | 33.33× | 0 / 3 |
| necsfield/valid/AllIssues | 6.04 | 51.88 | 8.59× | 0 / 0 |
| necsfield/valid/Check | 4.90 | 47.10 | 9.61× | 0 / 0 |
| nefield/invalid/AllIssues | 6.88 | 178.60 | 25.94× | 0 / 3 |
| nefield/invalid/Check | 4.89 | 159.10 | 32.54× | 0 / 3 |
| nefield/valid/AllIssues | 6.12 | 52.78 | 8.63× | 0 / 0 |
| nefield/valid/Check | 4.89 | 47.68 | 9.74× | 0 / 0 |
| omitempty/valid/AllIssues | 6.10 | 46.54 | 7.63× | 0 / 0 |
| omitempty/valid/Check | 4.82 | 40.87 | 8.48× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 6.87 | 446.20 | 64.92× | 0 / 13 |
| eqcsfield/invalid/Check | 5.04 | 330.90 | 65.64× | 0 / 10 |
| eqcsfield/valid/AllIssues | 6.02 | 203.20 | 33.74× | 0 / 4 |
| eqcsfield/valid/Check | 4.89 | 200.40 | 40.95× | 0 / 4 |
| excluded_if/invalid/AllIssues | 6.93 | 486.50 | 70.23× | 0 / 12 |
| excluded_if/invalid/Check | 5.13 | 362.10 | 70.61× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.13 | 226.50 | 36.93× | 0 / 3 |
| excluded_if/valid/Check | 5.00 | 222.40 | 44.46× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.89 | 459.50 | 66.67× | 0 / 12 |
| excluded_unless/invalid/Check | 5.09 | 346.60 | 68.11× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.08 | 207.90 | 34.22× | 0 / 3 |
| excluded_unless/valid/Check | 4.96 | 202.70 | 40.84× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.92 | 483.40 | 69.85× | 0 / 12 |
| excluded_with/invalid/Check | 4.90 | 384.90 | 78.58× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.06 | 218.00 | 36.00× | 0 / 3 |
| excluded_with/valid/Check | 4.87 | 212.50 | 43.63× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.89 | 573.20 | 83.17× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.92 | 456.10 | 92.61× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.05 | 268.10 | 44.28× | 0 / 4 |
| excluded_with_all/valid/Check | 4.88 | 262.10 | 53.67× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.88 | 468.60 | 68.07× | 0 / 12 |
| excluded_without/invalid/Check | 4.90 | 347.30 | 70.82× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.05 | 227.90 | 37.66× | 0 / 3 |
| excluded_without/valid/Check | 4.86 | 223.80 | 46.07× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.88 | 553.50 | 80.49× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.94 | 446.40 | 90.40× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.04 | 242.00 | 40.03× | 0 / 3 |
| excluded_without_all/valid/Check | 4.84 | 241.80 | 49.99× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 6.86 | 471.80 | 68.76× | 0 / 13 |
| gtcsfield/invalid/Check | 5.04 | 359.20 | 71.24× | 0 / 10 |
| gtcsfield/valid/AllIssues | 6.13 | 224.80 | 36.65× | 0 / 4 |
| gtcsfield/valid/Check | 5.04 | 218.90 | 43.46× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 6.95 | 475.90 | 68.52× | 0 / 13 |
| gtecsfield/invalid/Check | 5.07 | 357.60 | 70.59× | 0 / 10 |
| gtecsfield/valid/AllIssues | 6.19 | 235.00 | 37.94× | 0 / 4 |
| gtecsfield/valid/Check | 5.04 | 224.00 | 44.48× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 6.90 | 473.40 | 68.62× | 0 / 13 |
| ltcsfield/invalid/Check | 5.04 | 358.00 | 70.98× | 0 / 10 |
| ltcsfield/valid/AllIssues | 6.16 | 227.00 | 36.87× | 0 / 4 |
| ltcsfield/valid/Check | 5.04 | 219.20 | 43.46× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 6.92 | 481.90 | 69.61× | 0 / 13 |
| ltecsfield/invalid/Check | 5.05 | 355.30 | 70.37× | 0 / 10 |
| ltecsfield/valid/AllIssues | 6.14 | 233.20 | 37.97× | 0 / 4 |
| ltecsfield/valid/Check | 5.05 | 228.60 | 45.29× | 0 / 4 |
| necsfield/invalid/AllIssues | 6.84 | 444.30 | 64.98× | 0 / 13 |
| necsfield/invalid/Check | 4.97 | 326.50 | 65.65× | 0 / 10 |
| necsfield/valid/AllIssues | 6.19 | 210.10 | 33.94× | 0 / 4 |
| necsfield/valid/Check | 5.05 | 199.90 | 39.57× | 0 / 4 |
| omitempty/valid/AllIssues | 6.07 | 84.40 | 13.90× | 0 / 1 |
| omitempty/valid/Check | 4.80 | 79.31 | 16.52× | 0 / 1 |
| required/invalid/AllIssues | 6.88 | 423.40 | 61.50× | 0 / 12 |
| required/invalid/Check | 4.91 | 312.90 | 63.71× | 0 / 9 |
| required/valid/AllIssues | 6.12 | 175.90 | 28.74× | 0 / 3 |
| required/valid/Check | 4.96 | 172.20 | 34.68× | 0 / 3 |
| required_if/invalid/AllIssues | 6.88 | 500.50 | 72.69× | 0 / 12 |
| required_if/invalid/Check | 5.00 | 387.40 | 77.51× | 0 / 9 |
| required_if/valid/AllIssues | 6.03 | 224.20 | 37.20× | 0 / 2 |
| required_if/valid/Check | 4.84 | 219.20 | 45.32× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.90 | 466.00 | 67.58× | 0 / 12 |
| required_unless/invalid/Check | 4.94 | 351.40 | 71.12× | 0 / 9 |
| required_unless/valid/AllIssues | 6.05 | 200.80 | 33.17× | 0 / 3 |
| required_unless/valid/Check | 4.94 | 195.50 | 39.60× | 0 / 3 |
| required_with/invalid/AllIssues | 6.87 | 464.80 | 67.63× | 0 / 12 |
| required_with/invalid/Check | 4.91 | 353.00 | 71.85× | 0 / 9 |
| required_with/valid/AllIssues | 6.05 | 209.40 | 34.59× | 0 / 3 |
| required_with/valid/Check | 4.83 | 203.00 | 42.03× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.93 | 630.60 | 91.01× | 0 / 15 |
| required_with_all/invalid/Check | 5.00 | 516.70 | 103.42× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.10 | 242.50 | 39.75× | 0 / 3 |
| required_with_all/valid/Check | 4.87 | 242.50 | 49.79× | 0 / 3 |
| required_without/invalid/AllIssues | 6.98 | 450.40 | 64.55× | 0 / 11 |
| required_without/invalid/Check | 5.09 | 340.70 | 66.99× | 0 / 8 |
| required_without/valid/AllIssues | 6.37 | 222.10 | 34.89× | 0 / 3 |
| required_without/valid/Check | 5.24 | 216.50 | 41.36× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.89 | 444.90 | 64.53× | 0 / 12 |
| required_without_all/invalid/Check | 4.90 | 334.80 | 68.38× | 0 / 9 |
| required_without_all/valid/AllIssues | 6.04 | 201.50 | 33.33× | 0 / 3 |
| required_without_all/valid/Check | 4.88 | 197.90 | 40.55× | 0 / 3 |
| skip_unless/invalid/AllIssues | 6.86 | 439.70 | 64.07× | 0 / 11 |
| skip_unless/invalid/Check | 4.99 | 324.10 | 64.95× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.19 | 195.60 | 31.60× | 0 / 2 |
| skip_unless/valid/Check | 4.85 | 189.30 | 39.00× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 75.28 | 605.60 | 8.04× | 0 / 14 |
| dive/invalid/Check | 32.54 | 558.90 | 17.18× | 0 / 13 |
| dive/valid/AllIssues | 36.68 | 352.40 | 9.61× | 0 / 7 |
| dive/valid/Check | 35.31 | 347.30 | 9.84× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.88 | 327.40 | 47.59× | 0 / 8 |
| excluded_with/invalid/Check | 4.86 | 287.60 | 59.15× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.04 | 167.80 | 27.77× | 0 / 2 |
| excluded_with/valid/Check | 4.96 | 163.50 | 33.00× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.83 | 438.60 | 64.19× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.91 | 390.80 | 79.61× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.05 | 225.10 | 37.18× | 0 / 3 |
| excluded_with_all/valid/Check | 4.96 | 221.00 | 44.51× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.83 | 323.80 | 47.37× | 0 / 8 |
| excluded_without/invalid/Check | 4.87 | 275.70 | 56.64× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.06 | 158.30 | 26.11× | 0 / 2 |
| excluded_without/valid/Check | 4.87 | 154.20 | 31.69× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.80 | 432.70 | 63.63× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.96 | 387.50 | 78.20× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.04 | 175.20 | 29.01× | 0 / 2 |
| excluded_without_all/valid/Check | 4.86 | 170.80 | 35.14× | 0 / 2 |
| gt/invalid/AllIssues | 43.36 | 537.00 | 12.38× | 0 / 12 |
| gt/invalid/Check | 17.29 | 477.60 | 27.62× | 0 / 11 |
| gt/valid/AllIssues | 14.81 | 172.30 | 11.63× | 0 / 2 |
| gt/valid/Check | 13.84 | 168.00 | 12.14× | 0 / 2 |
| gte/invalid/AllIssues | 6.83 | 199.40 | 29.22× | 0 / 4 |
| gte/invalid/Check | 4.95 | 153.70 | 31.06× | 0 / 3 |
| gte/valid/AllIssues | 6.04 | 49.36 | 8.18× | 0 / 0 |
| gte/valid/Check | 4.90 | 44.34 | 9.05× | 0 / 0 |
| len/invalid/AllIssues | 28.95 | 395.90 | 13.68× | 0 / 9 |
| len/invalid/Check | 13.48 | 350.40 | 25.99× | 0 / 8 |
| len/valid/AllIssues | 6.05 | 50.74 | 8.39× | 0 / 0 |
| len/valid/Check | 4.96 | 44.91 | 9.05× | 0 / 0 |
| lt/invalid/AllIssues | 6.85 | 197.50 | 28.83× | 0 / 4 |
| lt/invalid/Check | 4.97 | 152.20 | 30.62× | 0 / 3 |
| lte/invalid/AllIssues | 6.86 | 198.80 | 29.00× | 0 / 4 |
| lte/invalid/Check | 4.96 | 153.40 | 30.91× | 0 / 3 |
| min/invalid/AllIssues | 6.88 | 206.00 | 29.93× | 0 / 4 |
| min/invalid/Check | 5.01 | 159.10 | 31.78× | 0 / 3 |
| min/valid/AllIssues | 6.06 | 50.04 | 8.26× | 0 / 0 |
| min/valid/Check | 5.00 | 45.84 | 9.17× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.85 | 218.90 | 31.96× | 0 / 4 |
| omitempty/invalid/Check | 5.01 | 174.60 | 34.84× | 0 / 3 |
| omitempty/valid/AllIssues | 6.05 | 48.08 | 7.95× | 0 / 0 |
| omitempty/valid/Check | 4.97 | 43.41 | 8.73× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.85 | 218.60 | 31.90× | 0 / 4 |
| omitzero/invalid/Check | 5.01 | 171.10 | 34.14× | 0 / 3 |
| omitzero/valid/AllIssues | 6.03 | 46.49 | 7.71× | 0 / 0 |
| omitzero/valid/Check | 5.02 | 41.35 | 8.23× | 0 / 0 |
| required/invalid/AllIssues | 51.21 | 523.90 | 10.23× | 0 / 12 |
| required/invalid/Check | 23.02 | 493.70 | 21.45× | 0 / 11 |
| required/valid/AllIssues | 6.03 | 46.07 | 7.64× | 0 / 0 |
| required/valid/Check | 4.96 | 39.62 | 8.00× | 0 / 0 |
| required_if/invalid/AllIssues | 6.86 | 361.90 | 52.75× | 0 / 8 |
| required_if/invalid/Check | 5.00 | 313.50 | 62.76× | 0 / 7 |
| required_if/valid/AllIssues | 6.76 | 191.00 | 28.25× | 0 / 2 |
| required_if/valid/Check | 4.85 | 185.70 | 38.26× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.85 | 311.00 | 45.38× | 0 / 7 |
| required_unless/invalid/Check | 4.96 | 265.30 | 53.47× | 0 / 6 |
| required_unless/valid/AllIssues | 6.13 | 174.40 | 28.47× | 0 / 2 |
| required_unless/valid/Check | 5.03 | 170.20 | 33.87× | 0 / 2 |
| required_with/invalid/AllIssues | 6.84 | 347.80 | 50.86× | 0 / 9 |
| required_with/invalid/Check | 4.87 | 303.50 | 62.35× | 0 / 8 |
| required_with/valid/AllIssues | 6.07 | 175.30 | 28.90× | 0 / 2 |
| required_with/valid/Check | 4.94 | 170.40 | 34.52× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.85 | 354.30 | 51.71× | 0 / 9 |
| required_with_all/invalid/Check | 4.87 | 303.50 | 62.32× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.06 | 177.60 | 29.30× | 0 / 2 |
| required_with_all/valid/Check | 4.93 | 172.90 | 35.05× | 0 / 2 |
| required_without/valid/AllIssues | 6.11 | 171.20 | 28.03× | 0 / 2 |
| required_without/valid/Check | 4.87 | 165.30 | 33.97× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.05 | 187.50 | 31.00× | 0 / 2 |
| required_without_all/valid/Check | 4.86 | 183.00 | 37.68× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.93 | 353.30 | 51.00× | 0 / 9 |
| skip_unless/invalid/Check | 4.93 | 312.60 | 63.45× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.08 | 167.00 | 27.46× | 0 / 1 |
| skip_unless/valid/Check | 4.98 | 159.30 | 31.98× | 0 / 1 |
| unique/invalid/AllIssues | 38.52 | 395.00 | 10.25× | 0 / 8 |
| unique/invalid/Check | 36.85 | 338.50 | 9.19× | 0 / 7 |
| unique/valid/AllIssues | 35.29 | 242.10 | 6.86× | 0 / 4 |
| unique/valid/Check | 34.17 | 239.10 | 7.00× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.60 | 528.90 | 69.62× | 0 / 14 |
| eqcsfield/invalid/Check | 5.76 | 415.00 | 72.10× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.89 | 189.30 | 27.48× | 0 / 2 |
| eqcsfield/valid/Check | 5.82 | 184.50 | 31.69× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.44 | 305.90 | 41.10× | 0 / 8 |
| eqfield/invalid/Check | 5.69 | 266.30 | 46.82× | 0 / 8 |
| eqfield/valid/AllIssues | 6.85 | 130.50 | 19.04× | 0 / 2 |
| eqfield/valid/Check | 5.79 | 124.20 | 21.44× | 0 / 2 |
| gt/invalid/AllIssues | 49.89 | 932.30 | 18.69× | 1 / 31 |
| gt/invalid/Check | 17.18 | 830.10 | 48.32× | 0 / 28 |
| gt/valid/AllIssues | 25.97 | 114.70 | 4.42× | 0 / 1 |
| gt/valid/Check | 25.36 | 107.50 | 4.24× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.45 | 527.20 | 70.73× | 0 / 14 |
| gtcsfield/invalid/Check | 5.75 | 413.60 | 71.97× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.88 | 283.00 | 41.16× | 0 / 5 |
| gtcsfield/valid/Check | 5.78 | 277.60 | 48.03× | 0 / 5 |
| gte/invalid/AllIssues | 31.38 | 263.20 | 8.39× | 0 / 4 |
| gte/invalid/Check | 30.97 | 220.60 | 7.12× | 0 / 4 |
| gte/valid/AllIssues | 31.52 | 131.90 | 4.18× | 0 / 1 |
| gte/valid/Check | 31.68 | 126.30 | 3.99× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.42 | 539.40 | 72.70× | 0 / 14 |
| gtecsfield/invalid/Check | 5.87 | 420.00 | 71.55× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.86 | 299.10 | 43.59× | 0 / 5 |
| gtecsfield/valid/Check | 6.10 | 283.40 | 46.45× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.42 | 308.40 | 41.54× | 0 / 8 |
| gtefield/invalid/Check | 6.02 | 271.60 | 45.10× | 0 / 8 |
| gtefield/valid/AllIssues | 6.87 | 165.20 | 24.03× | 0 / 4 |
| gtefield/valid/Check | 5.98 | 160.40 | 26.83× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.44 | 308.40 | 41.43× | 0 / 8 |
| gtfield/invalid/Check | 5.88 | 268.50 | 45.62× | 0 / 8 |
| gtfield/valid/AllIssues | 6.96 | 164.20 | 23.60× | 0 / 4 |
| gtfield/valid/Check | 6.01 | 163.10 | 27.15× | 0 / 4 |
| lt/invalid/AllIssues | 31.26 | 257.80 | 8.25× | 0 / 4 |
| lt/invalid/Check | 31.06 | 218.40 | 7.03× | 0 / 4 |
| lt/valid/AllIssues | 31.99 | 131.70 | 4.12× | 0 / 1 |
| lt/valid/Check | 31.30 | 126.90 | 4.05× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.47 | 534.80 | 71.58× | 0 / 14 |
| ltcsfield/invalid/Check | 5.76 | 427.90 | 74.25× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.85 | 282.60 | 41.23× | 0 / 5 |
| ltcsfield/valid/Check | 5.73 | 279.70 | 48.79× | 0 / 5 |
| lte/invalid/AllIssues | 31.84 | 262.70 | 8.25× | 0 / 4 |
| lte/invalid/Check | 31.10 | 221.20 | 7.11× | 0 / 4 |
| lte/valid/AllIssues | 31.77 | 131.00 | 4.12× | 0 / 1 |
| lte/valid/Check | 31.23 | 127.50 | 4.08× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.46 | 539.00 | 72.24× | 0 / 14 |
| ltecsfield/invalid/Check | 5.74 | 421.80 | 73.51× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.84 | 289.10 | 42.27× | 0 / 5 |
| ltecsfield/valid/Check | 6.00 | 283.80 | 47.26× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.41 | 312.70 | 42.19× | 0 / 8 |
| ltefield/invalid/Check | 5.95 | 269.70 | 45.33× | 0 / 8 |
| ltefield/valid/AllIssues | 6.93 | 166.10 | 23.98× | 0 / 4 |
| ltefield/valid/Check | 5.94 | 166.10 | 27.95× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.62 | 311.10 | 40.83× | 0 / 8 |
| ltfield/invalid/Check | 5.93 | 284.90 | 48.06× | 0 / 8 |
| ltfield/valid/AllIssues | 6.92 | 167.60 | 24.22× | 0 / 4 |
| ltfield/valid/Check | 5.93 | 161.50 | 27.23× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.47 | 395.30 | 52.93× | 0 / 8 |
| necsfield/invalid/Check | 6.00 | 316.30 | 52.74× | 0 / 7 |
| necsfield/valid/AllIssues | 6.86 | 288.70 | 42.08× | 0 / 5 |
| necsfield/valid/Check | 5.86 | 281.00 | 47.95× | 0 / 5 |
| nefield/invalid/AllIssues | 7.48 | 268.20 | 35.86× | 0 / 5 |
| nefield/invalid/Check | 5.87 | 221.90 | 37.78× | 0 / 5 |
| nefield/valid/AllIssues | 6.92 | 154.80 | 22.36× | 0 / 4 |
| nefield/valid/Check | 5.80 | 150.40 | 25.91× | 0 / 4 |
| required/invalid/AllIssues | 27.96 | 562.30 | 20.11× | 0 / 13 |
| required/invalid/Check | 25.87 | 435.60 | 16.84× | 0 / 11 |
| required/valid/AllIssues | 13.81 | 138.90 | 10.06× | 0 / 2 |
| required/valid/Check | 12.67 | 134.10 | 10.58× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.40× / — | 3.03× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 18.57× / 40.23× | 15.89× / 33.27× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 18.17× / 35.90× | 17.96× / 30.30× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 19.07× / 39.54× | 17.68× / 32.99× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 6.79× / 12.74× | 6.91× / 12.61× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 19.75× / 40.68× | 17.16× / 32.80× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.54× / 15.95× | 4.59× / 15.67× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 20.85× / 36.36× | 20.07× / 29.62× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 26.13× / 39.34× | 25.38× / 31.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.80× / 44.31× | 17.06× / 39.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 24.48× / 46.22× | 24.13× / 37.89× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 27.33× / 39.73× | 26.03× / 33.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | — | Unsupported | 0 / 1 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 1 / 65 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.74× / 42.28× | 15.15× / 33.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 15.46× / 42.74× | 15.39× / 33.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.47× / 5.43× | 7.01× / 5.50× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 2.42× / 5.88× | 2.46× / 6.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 4.82× / 5.73× | 4.84× / 5.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 4.36× / 4.70× | 4.36× / 4.75× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.65× / 6.16× | 4.68× / 6.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.49× / 6.50× | 3.48× / 6.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.49× / 8.71× | 4.47× / 9.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.83× / 22.00× | 5.91× / 21.45× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 2.81× / 6.69× | 3.25× / 7.27× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.61× / 23.04× | 6.63× / 22.10× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 2.69× / 5.73× | 2.67× / 6.10× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.73× / 13.62× | 9.99× / 13.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.72× / 12.50× | 6.62× / 12.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 17.46× / 33.41× | 17.47× / 29.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.50× / 36.99× | 17.33× / 33.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 1 | 0 | 7.64× / 37.82× | 7.84× / 33.05× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 26 / 0 / 1 | 0 | 49.22× / 74.14× | 38.43× / 19.07× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 21.45× / 33.00× | 21.39× / 27.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 15.11× / 35.83× | 15.53× / 29.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 15.09× / 31.27× | 15.61× / 25.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 14.79× / 41.79× | 14.73× / 38.74× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.87× / 29.87× | 7.57× / 26.12× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.77× / 29.21× | 7.39× / 25.10× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 12.50× / 41.60× | 10.72× / 32.62× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.53× / — | 7.08× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 1 | 0 | 10.48× / 32.31× | 9.18× / 25.87× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 6 / 2 | 0 | 10.25× / — | 9.07× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 12.18× / 33.87× | 12.21× / 31.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 0.24× / 0.42× | 0.25× / 0.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 4.15× / 7.43× | 4.11× / 7.08× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 44.46× / 70.61× | 36.93× / 70.23× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.84× / 68.11× | 34.22× / 66.67× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 0 / 1 | 0 | 43.63× / 78.58× | 36.00× / 69.85× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 0 / 1 | 0 | 53.67× / 92.61× | 44.28× / 83.17× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 0 / 1 | 0 | 46.07× / 70.82× | 37.66× / 68.07× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 0 / 1 | 0 | 49.99× / 90.40× | 40.03× / 80.49× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.99× / 22.02× | 5.93× / 21.15× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.19× / 15.30× | 2.37× / 15.54× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.55× / 23.05× | 6.39× / 22.06× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 7.17× / 24.14× | 6.96× / 22.78× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.96× / 23.36× | 6.74× / 22.75× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.45× / 25.09× | 21.00× / 24.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 79 / 13 / 4 | 0 | 8.83× / 191.75× | 7.92× / 21.88× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 1 / 1 | 1 | 10.40× / 34.13× | 9.11× / 27.38× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 1 | 0 | 10.11× / 33.10× | 8.91× / 26.61× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 1 | 0 | 10.06× / 33.29× | 8.91× / 26.56× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 2 | 21.04× / 38.63× | 18.83× / 39.29× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 19.06× / 31.94× | 17.99× / 28.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 19 | 0 | 11.39× / 26.98× | 11.38× / 26.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.40× / 12.31× | 6.36× / 12.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.42× / 30.86× | 10.50× / 30.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.84× / 17.76× | 3.83× / 16.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.66× / 12.52× | 3.74× / 12.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 6.85× / 23.23× | 6.90× / 23.39× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 6.79× / 21.27× | 7.09× / 21.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.33× / 16.00× | 16.17× / 14.63× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.33× / 3.00× | 2.35× / 3.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.19× / 5.07× | 2.44× / 5.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 6.04× | 1.43× / 5.88× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.74× | 1.45× / 5.74× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.48× / 5.45× | 1.54× / 5.43× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.47× / 17.14× | 3.64× / 17.72× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.98× / 7.03× | 2.04× / 6.90× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.29× / 19.02× | 9.40× / 19.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.53× / 17.84× | 9.49× / 17.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 5.77× / 13.01× | 5.74× / 13.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | — | Unsupported | 0 / 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.41× / 31.45× | 7.48× / 25.87× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 1.80× / 11.08× | 1.98× / 11.93× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 2.60× / 11.31× | 2.89× / 12.00× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 1.76× / 11.06× | 2.01× / 11.88× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 2.55× / 11.37× | 2.90× / 11.70× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 1.42× / 4.39× | 1.53× / 4.59× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 1.96× / 8.59× | 2.18× / 9.40× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.29× / 10.17× | 1.45× / 10.68× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 1.80× / 6.24× | 1.99× / 6.44× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 1.37× / 4.18× | 1.52× / 4.52× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 13.28× / 27.11× | 12.83× / 26.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.38× / 1.50× | 2.49× / 1.54× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.27× / 15.96× | 15.34× / 16.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.35× / 27.69× | 15.95× / 25.54× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 5 / 7 | 2 | 9.26× / 35.45× | 8.32× / 23.73× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 15.12× / 28.28× | 14.62× / 27.06× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.76× / 28.27× | 6.54× / 23.87× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.11× / 31.57× | 7.60× / 26.27× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 1 / 1 | 1 | 10.32× / 31.96× | 9.65× / 27.24× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 1 | 0 | 10.08× / 33.18× | 8.91× / 26.26× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 1 | 0 | 9.95× / 33.06× | 8.79× / 26.50× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.90× / 23.63× | 11.85× / 23.71× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 5.14× / 24.86× | 5.21× / 22.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.79× / 30.15× | 8.61× / 25.97× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 13.89× / 30.60× | 15.00× / 29.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 14.95× / 31.21× | 15.88× / 30.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.54× / 27.70× | 4.43× / 24.31× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.08× / 38.02× | 14.58× / 33.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 9.21× / 29.43× | 9.14× / 29.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 17.08× / 43.34× | 14.63× / 34.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.71× / 32.16× | 8.58× / 26.09× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.00× / 26.26× | 6.58× / 23.48× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 1 | 0 | 9.78× / 31.45× | 8.65× / 26.69× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 1 | 0 | 10.43× / — | 9.58× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.38× / 35.16× | 9.13× / 28.42× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.78× / 27.51× | 7.11× / 22.78× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Same as structonly, because Velo has no struct-level rules. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.89× / 35.39× | 9.92× / 29.66× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 14.88× / 32.70× | 13.15× / 28.62× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 160 / 0 / 4 | 0 | 6.95× / 41.02× | 7.24× / 32.74× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.72× / — | 4.02× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.49× / 35.74× | 6.50× / 27.73× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.72× / 32.58× | 9.12× / 26.25× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.61× / 23.62× | 7.02× / 22.29× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 1.98× / 2.53× | 2.07× / 2.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 8.08× / 31.92× | 7.28× / 25.94× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.23× / 1.27× | 1.29× / 1.31× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 18.27× / 38.60× | 18.57× / 31.29× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 301 / 16 / 16 | 2 | 11.15× / 32.37× | 10.45× / 26.21× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 53 / 0 / 1 | 0 | 45.32× / 77.51× | 37.20× / 72.69× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 0 / 1 | 0 | 39.60× / 71.12× | 33.17× / 67.58× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 1 / 1 | 0 | 42.03× / 71.85× | 34.59× / 67.63× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 0 / 1 | 0 | 49.79× / 103.42× | 39.75× / 91.01× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 41.36× / 66.99× | 34.89× / 64.55× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 40.55× / 68.38× | 33.33× / 64.53× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.55× / 15.11× | 3.49× / 15.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 2.93× / 16.11× | 2.95× / 15.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 14.73× / 30.73× | 15.82× / 29.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.42× / 29.55× | 14.59× / 28.40× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 6.87× / 10.82× | 6.74× / 11.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 14.36× / 27.17× | 14.64× / 27.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 14.58× / 22.65× | 14.88× / 22.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 14.67× / 22.01× | 14.52× / 22.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 21 / 0 / 1 | 0 | 39.00× / 64.95× | 31.60× / 64.07× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 19.65× / 58.52× | 19.55× / 50.16× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 18.39× / 27.69× | 18.09× / 22.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.30× / 30.21× | 7.57× / 25.20× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.89× / 30.27× | 7.46× / 24.85× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 5.75× | 1.43× / 5.73× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.47× / 5.44× | 1.51× / 5.41× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 3.60× | 1.41× / 3.68× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.33× / 30.31× | 14.43× / 29.89× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.27× / 29.49× | 14.82× / 26.58× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 14.33× / 29.18× | 14.33× / 28.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.02× / 1.05× | 1.03× / 1.04× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 5.80× | 1.42× / 5.48× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.50× / 5.41× | 1.50× / 5.39× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 3.59× | 1.41× / 3.79× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.56× / 11.71× | 5.66× / 12.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 52 / 5 / 12 | 0 | 18.00× / 33.75× | 16.03× / 28.86× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.87× / — | 7.31× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.96× / 28.54× | 6.54× / 24.06× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.40× / 3.08× | 1.49× / 3.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.36× / 2.89× | 1.33× / 2.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.81× / 34.91× | 13.44× / 29.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.46× / 37.61× | 8.46× / 35.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 3.95× / 33.29× | 3.96× / 32.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 7.01× / 28.32× | 7.17× / 26.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.68× / 17.08× | 6.80× / 16.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.70× / 16.96× | 6.88× / 17.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 10.86× / 21.92× | 10.89× / 20.87× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 11.13× / 22.21× | 11.19× / 21.46× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 6.01× / 11.51× | 6.08× / 12.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.13× / 11.55× | 6.18× / 12.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.77× / 28.42× | 6.87× / 26.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| validateFn | validateFn | Supported subset | 9 / 3 / 0 | 1 | — / — | — / — | Values of a declared named type and pointers to them. Calls a method without arguments that returns bool or error; the error text is not kept. A nil pointer skips the call. A generated method name fails generation. |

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
| TestValidateFn:16009:run-1 | Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive. | True / False |
| TestValidateFn:16009:run-2 | Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive. | True / False |
| TestArrayDiveValidation:3658:run-1 | Velo continues into the slice after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestMapDiveValidation:3525:run-1 | Velo continues into the map after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15764:run-2 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15772:run-8 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |

## Fixed contract classes

go-playground has an option or an API path that changes the outcome of these cases. Velo follows one configuration. The tests compare Velo with go-playground in that configuration and require identical issue lists. These cases are not timed.

| Class | Cases | Velo contract | Peer configuration |
|---|---:|---|---|
| legacy_required | 15 | Velo checks required on a value struct. | Struct or Var with WithRequiredStructEnabled. |
| var_struct | 46 | Velo checks the rules of a struct value. go-playground Var skips them. | Struct on the model, which keeps the original tag. |

## Generation rejection checks

Velo must reject these inputs when it generates the model. A test generates each model again and requires the same error. go-playground panics on some inputs. For the others, go-playground gives a runtime result that the Velo contract does not accept.

| Reason | Inputs |
|---|---:|
| go-playground panics on this input | 86 |
| go-playground gives a fixed result for a missing field or a field of another kind; Velo needs a field of the same type | 71 |
| go-playground treats a missing field as absent or failed; Velo rejects a reference to a missing field | 27 |
| go-playground checks the reflect.Value.String text of a value that is not a string; Velo accepts the rule only on strings | 21 |
| go-playground compares the decimal text of an integer, so the alternative never matches; Velo rejects the alternative | 17 |
| go-playground checks no element without dive; Velo requires dive when an element holds a struct with rules | 15 |
| JSON object keys are text; Velo rejects map keys that are not scalars | 9 |
| go-playground fails every value when the method is missing or does not return bool or error; Velo rejects the method | 4 |
| go-playground uses an empty argument as empty text; Velo rejects an empty argument | 4 |
| Velo models hold JSON data, so Velo rejects channel fields | 2 |
| Velo models hold JSON data, so Velo rejects function fields | 2 |
| go-playground compares the bool text, so another value never matches; Velo rejects the value | 2 |
| go-playground fails every value for a country without a postcode pattern; Velo rejects the country | 2 |
| JSON never sets a json:"-" field, but go-playground checks it; Velo requires velo:"-" on it | 1 |
| go-playground fails every file when the argument has no subtype; Velo accepts only image types that mimetype detects | 1 |

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **87.66%** of runtime statements. The union with the new upstream and core tests covers **88.61%** (18 additional statements out of 1888). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8626.00 | 1.04× | 5 | True |
| Rules/timezone/valid/AllIssues | 8547.00 | 1.03× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 2904.00 | 0.25× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1094.00 | 0.43× | 0 | False |
| Rules/btc_addr/valid/AllIssues | 565.30 | 2.46× | 0 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 523.80 | 1.31× | 0 | False |
| Rules/json/invalid/AllIssues | 391.30 | 1.54× | 9 | False |
| Rules/btc_addr_bech32/valid/AllIssues | 251.90 | 4.84× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 356.10 | 2.34× | 0 | False |
| TestKeys/invalid/AllIssues | 123.00 | 12.70× | 1 | False |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 119.80 | 2.68× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 118.20 | 9.04× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 96.68 | 50.51× | 2 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 89.24 | 8.37× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 79.93 | 11.26× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 78.52 | 10.08× | 1 | False |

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
  --milestone 'Text and encoding rules' /tmp/upstream-cases-encodings.json \
  --milestone 'Color, checksum, and identifier rules' /tmp/upstream-cases-identifiers.json \
  --milestone 'Service and account rules' /tmp/upstream-cases-network.json \
  --milestone 'Country, currency, and postcode rules' /tmp/upstream-cases-codes.json \
  --milestone 'Field text, default, checksum, and time zone rules' /tmp/upstream-cases-defaults.json \
  --milestone 'Socket address, cross-struct, and unique rules' /tmp/upstream-cases-sockets.json \
  --milestone 'OR rules and argument escapes' /tmp/upstream-cases-or.json \
  --milestone 'Presence rules on value structs' /tmp/upstream-cases-presence.json \
  --milestone 'Generation checks and contract classes' /tmp/upstream-cases-contracts.json \
  --milestone 'URN rules' /tmp/upstream-cases-urn.json \
  --milestone 'More generator shapes' /tmp/upstream-cases-shapes.json \
  --milestone 'validateFn and file-system rules' /tmp/upstream-cases-files.json \
  --history /tmp/upstream-matrix-prev.md \
  --current-label 'Image and mimetype rules' \
  --date 2026-10-23
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass --milestone LABEL REPORT for each saved case report to compare feature progress. Pass --history with the previous matrix to keep progress rows for stages without saved reports. The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

## Source-function accounting

Imported means replayed input cases from that function. It does not mean the complete function was ported. A zero means no runnable cases were transferred by the current extraction patterns.

| Upstream test function | Var | Struct | Field | Rule | Blocked entries |
|---|---:|---:|---:|---:|---:|
| TestStructLevelInvalidError | 0 | 0 | 0 | 0 | 1 |
| TestNameNamespace | 0 | 2 | 2 | 6 | 0 |
| TestBlankTagNameFuncOmitsNamespace | 0 | 0 | 2 | 0 | 0 |
| TestAnonymous | 0 | 2 | 2 | 0 | 0 |
| TestAnonymousSameStructDifferentTags | 0 | 2 | 2 | 1 | 0 |
| TestStructLevelReturnValidationErrors | 0 | 0 | 0 | 0 | 2 |
| TestStructLevelReturnValidationErrorsWithJSON | 0 | 0 | 0 | 0 | 2 |
| TestStructLevelValidations | 0 | 0 | 0 | 0 | 4 |
| TestRegisterStructValidationMapRules | 0 | 1 | 1 | 0 | 6 |
| TestAliasTags | 0 | 0 | 0 | 0 | 6 |
| TestAliasWithOrOperator | 0 | 0 | 0 | 0 | 13 |
| TestNilValidator | 0 | 0 | 0 | 0 | 0 |
| TestStructPartial | 0 | 0 | 0 | 0 | 36 |
| TestCrossStructLteFieldValidation | 4 | 7 | 22 | 1 | 0 |
| TestCrossStructLtFieldValidation | 4 | 6 | 16 | 1 | 0 |
| TestCrossStructGteFieldValidation | 4 | 7 | 22 | 1 | 0 |
| TestCrossStructGtFieldValidation | 4 | 6 | 16 | 1 | 0 |
| TestCrossStructNeFieldValidation | 12 | 6 | 6 | 1 | 1 |
| TestCrossStructEqFieldValidation | 12 | 6 | 6 | 1 | 1 |
| TestCrossNamespaceFieldValidation | 0 | 0 | 0 | 0 | 0 |
| TestExistsValidation | 0 | 2 | 2 | 0 | 0 |
| TestSQLValue2Validation | 0 | 0 | 0 | 0 | 6 |
| TestSQLValueValidation | 0 | 0 | 0 | 0 | 7 |
| TestMACValidation | 7 | 0 | 0 | 0 | 0 |
| TestIPValidation | 11 | 0 | 0 | 0 | 0 |
| TestIPv6Validation | 10 | 0 | 0 | 0 | 0 |
| TestIPv4Validation | 10 | 0 | 0 | 0 | 0 |
| TestCIDRValidation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv6Validation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv4Validation | 20 | 0 | 0 | 0 | 0 |
| TestTCPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestTCP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestTCP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUnixAddrValidation | 2 | 0 | 0 | 0 | 0 |
| TestUnixDomainSocketExistsValidation | 5 | 0 | 0 | 0 | 0 |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 5 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 2 | 0 | 0 | 0 | 0 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 0 |
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 16 |
| TestMapDiveValidation | 2 | 5 | 5 | 8 | 4 |
| TestArrayDiveValidation | 2 | 9 | 9 | 27 | 0 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 5 | 0 | 0 | 0 | 0 |
| TestLongitudeValidation | 10 | 0 | 0 | 0 | 0 |
| TestLatitudeValidation | 10 | 0 | 0 | 0 | 0 |
| TestDataURIValidation | 11 | 0 | 0 | 0 | 0 |
| TestMultibyteValidation | 10 | 0 | 0 | 0 | 0 |
| TestPrintableASCIIValidation | 11 | 0 | 0 | 0 | 0 |
| TestASCIIValidation | 10 | 0 | 0 | 0 | 0 |
| TestUUID5Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDValidation | 10 | 0 | 0 | 0 | 0 |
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
| TestISBNValidation | 10 | 0 | 0 | 0 | 0 |
| TestISBN13Validation | 9 | 0 | 0 | 0 | 0 |
| TestISBN10Validation | 10 | 0 | 0 | 0 | 0 |
| TestISSNValidation | 7 | 0 | 0 | 0 | 0 |
| TestExcludesRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestExcludesAllValidation | 5 | 2 | 2 | 0 | 0 |
| TestExcludesValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsAnyValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsValidation | 2 | 2 | 2 | 0 | 0 |
| TestIsNeFieldValidation | 10 | 6 | 6 | 1 | 1 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 0 |
| TestIsNeIgnoreCaseValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsEqFieldValidation | 10 | 6 | 6 | 1 | 1 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 0 |
| TestIsEqIgnoreCaseValidation | 2 | 0 | 0 | 0 | 0 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 0 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 0 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 0 |
| TestBase32Validation | 7 | 0 | 0 | 0 | 0 |
| TestBase64Validation | 4 | 0 | 0 | 0 | 0 |
| TestBase64URLValidation | 13 | 0 | 0 | 0 | 0 |
| TestBase64RawURLValidation | 13 | 0 | 0 | 0 | 0 |
| TestFileValidation | 4 | 0 | 0 | 0 | 0 |
| TestImageValidation | 6 | 0 | 0 | 0 | 0 |
| TestMIMETypeValidation | 8 | 0 | 0 | 0 | 0 |
| TestFilePathValidation | 5 | 0 | 0 | 0 | 0 |
| TestEthereumAddressValidation | 16 | 0 | 0 | 0 | 0 |
| TestEthereumAddressChecksumValidation | 13 | 0 | 0 | 0 | 0 |
| TestBitcoinAddressValidation | 79 | 0 | 0 | 0 | 0 |
| TestBitcoinBech32AddressValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoStructLevelValidation | 0 | 4 | 8 | 8 | 0 |
| TestStructOnlyValidation | 0 | 3 | 11 | 12 | 0 |
| TestGtField | 13 | 12 | 21 | 24 | 1 |
| TestLtField | 12 | 12 | 21 | 24 | 1 |
| TestFieldContains | 3 | 2 | 0 | 0 | 0 |
| TestFieldExcludes | 3 | 2 | 0 | 0 | 0 |
| TestContainsAndExcludes | 0 | 2 | 0 | 0 | 0 |
| TestLteField | 12 | 12 | 21 | 24 | 1 |
| TestGteField | 12 | 12 | 21 | 24 | 1 |
| TestValidateByTagAndValue | 1 | 0 | 0 | 0 | 2 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 1 | 0 | 0 | 0 |
| TestBadParams | 1 | 0 | 0 | 0 | 0 |
| TestLength | 2 | 0 | 0 | 0 | 0 |
| TestIsGt | 10 | 6 | 6 | 2 | 0 |
| TestIsGte | 10 | 6 | 6 | 2 | 0 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 10 | 6 | 6 | 2 | 0 |
| TestIsLte | 10 | 6 | 6 | 2 | 0 |
| TestUrnRFC2141 | 41 | 0 | 0 | 0 | 0 |
| TestUrnRFC8141 | 43 | 0 | 0 | 0 | 0 |
| TestUrl | 44 | 0 | 0 | 0 | 0 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 0 |
| TestHttpsUrl | 42 | 0 | 0 | 0 | 0 |
| TestUri | 33 | 0 | 0 | 0 | 0 |
| TestOrigin | 75 | 0 | 0 | 0 | 0 |
| TestOrTag | 6 | 1 | 1 | 2 | 0 |
| TestCmyk | 7 | 0 | 0 | 0 | 0 |
| TestHsla | 8 | 0 | 0 | 0 | 0 |
| TestHsl | 6 | 0 | 0 | 0 | 0 |
| TestRgba | 8 | 0 | 0 | 0 | 0 |
| TestRgb | 7 | 0 | 0 | 0 | 0 |
| TestE164 | 9 | 0 | 0 | 0 | 0 |
| TestEmail | 16 | 0 | 0 | 0 | 0 |
| TestHexColor | 4 | 0 | 0 | 0 | 0 |
| TestHexadecimal | 4 | 0 | 0 | 0 | 0 |
| TestNumber | 9 | 0 | 0 | 0 | 0 |
| TestNumeric | 9 | 0 | 0 | 0 | 0 |
| TestBoolean | 8 | 0 | 0 | 0 | 0 |
| TestAlphaNumeric | 2 | 0 | 0 | 0 | 0 |
| TestAlpha | 5 | 0 | 0 | 0 | 0 |
| TestAlphaSpace | 4 | 0 | 0 | 0 | 0 |
| TestAlphaNumericSpace | 12 | 0 | 0 | 0 | 0 |
| TestStructStringValidation | 0 | 2 | 28 | 8 | 0 |
| TestStructInt32Validation | 0 | 2 | 20 | 8 | 0 |
| TestStructUint64Validation | 0 | 2 | 12 | 8 | 0 |
| TestStructFloat64Validation | 0 | 2 | 14 | 8 | 0 |
| TestStructSliceValidation | 0 | 2 | 12 | 8 | 0 |
| TestInvalidStruct | 0 | 0 | 0 | 0 | 4 |
| TestInvalidValidatorFunction | 0 | 0 | 0 | 0 | 0 |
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
| TestArrayStructNamespace | 0 | 1 | 3 | 0 | 0 |
| TestMapStructNamespace | 0 | 1 | 1 | 2 | 0 |
| TestFieldLevelName | 0 | 0 | 0 | 0 | 1 |
| TestValidateStructRegisterCtx | 0 | 0 | 0 | 0 | 1 |
| TestHostnameRFC952Validation | 26 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123Validation | 31 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 25 | 0 | 0 | 0 | 0 |
| TestIsDefault | 0 | 4 | 9 | 0 | 0 |
| TestUniqueValidation | 36 | 2 | 0 | 0 | 12 |
| TestUniqueValidationStructSlice | 3 | 0 | 0 | 0 | 0 |
| TestUniqueValidationStructPtrSlice | 3 | 0 | 0 | 0 | 0 |
| TestUniqueValidationNilPtrSlice | 4 | 6 | 6 | 0 | 0 |
| TestHTMLValidation | 9 | 0 | 0 | 0 | 0 |
| TestHTMLEncodedValidation | 16 | 0 | 0 | 0 | 0 |
| TestURLEncodedValidation | 11 | 0 | 0 | 0 | 0 |
| TestKeys | 0 | 4 | 12 | 12 | 0 |
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
| TestKeyOrs | 0 | 3 | 3 | 3 | 3 |
| TestStructLevelValidationsPointerPassing | 0 | 0 | 0 | 0 | 1 |
| TestDirValidation | 6 | 0 | 0 | 0 | 0 |
| TestDirPathValidation | 5 | 0 | 0 | 0 | 0 |
| TestStartsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestStartsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestRequiredIf | 0 | 1 | 22 | 0 | 2 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 0 |
| TestRequiredUnless | 0 | 5 | 31 | 0 | 2 |
| TestSkipUnless | 0 | 2 | 27 | 0 | 2 |
| TestRequiredWith | 0 | 0 | 18 | 0 | 2 |
| TestExcludedWith | 0 | 2 | 29 | 0 | 2 |
| TestExcludedWithout | 0 | 2 | 27 | 0 | 2 |
| TestExcludedWithAll | 0 | 2 | 29 | 0 | 2 |
| TestExcludedWithoutAll | 0 | 2 | 27 | 0 | 2 |
| TestRequiredWithAll | 0 | 1 | 18 | 0 | 2 |
| TestRequiredWithout | 0 | 5 | 20 | 8 | 0 |
| TestRequiredWithoutAll | 0 | 2 | 15 | 0 | 0 |
| TestExcludedIf | 0 | 11 | 23 | 0 | 0 |
| TestExcludedUnless | 0 | 7 | 14 | 0 | 0 |
| TestLookup | 0 | 1 | 2 | 0 | 0 |
| TestAbilityToValidateNils | 0 | 0 | 0 | 0 | 2 |
| TestRequiredWithoutPointers | 0 | 2 | 4 | 0 | 0 |
| TestRequiredWithoutAllPointers | 0 | 2 | 4 | 0 | 0 |
| TestGetTag | 0 | 0 | 0 | 0 | 1 |
| TestJSONValidation | 42 | 0 | 0 | 0 | 0 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 9 | 9 | 0 | 0 |
| Test_port_validator | 0 | 26 | 26 | 0 | 0 |
| Test_port_validator_unsupported_types | 0 | 0 | 0 | 0 | 0 |
| TestLowercaseValidation | 3 | 0 | 0 | 0 | 0 |
| TestUppercaseValidation | 3 | 0 | 0 | 0 | 0 |
| TestDatetimeValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsIso3166Alpha2Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha2EUValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsIso31662Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3EUValidation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericValidation | 6 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericEUValidation | 4 | 0 | 0 | 0 | 0 |
| TestCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestEUCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestIsIso4217Validation | 12 | 0 | 0 | 0 | 0 |
| TestIsIso4217NumericValidation | 11 | 0 | 0 | 0 | 0 |
| TestTimeZoneValidation | 5 | 0 | 0 | 0 | 0 |
| TestDurationType | 0 | 2 | 2 | 0 | 0 |
| TestBCP47LanguageTagValidation | 0 | 0 | 0 | 0 | 9 |
| TestBCP47StrictLanguageTagValidation | 0 | 0 | 0 | 0 | 65 |
| TestBicIso2014FormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestBicIso2022FormatValidation | 43 | 0 | 0 | 0 | 0 |
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 13 | 0 | 0 | 0 | 0 |
| TestRFC1035LabelFormatValidation | 11 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2 | 7 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field | 0 | 9 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_WrongField | 0 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_MissingParam | 0 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_InvalidKind | 0 | 0 | 0 | 0 | 0 |
| TestValidate_ValidateMapCtx | 0 | 0 | 0 | 0 | 0 |
| TestValidate_ValidateMapCtxWithKeys | 0 | 0 | 0 | 0 | 0 |
| TestValidateMapWithCrossFieldValidators | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKey | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKeyCtx | 0 | 0 | 0 | 0 | 0 |
| TestMongoDBObjectIDFormatValidation | 6 | 0 | 0 | 0 | 0 |
| TestMongoDBConnectionStringFormatValidation | 23 | 0 | 0 | 0 | 0 |
| TestSpiceDBValueFormatValidation | 37 | 0 | 0 | 0 | 0 |
| TestCreditCardFormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestLuhnChecksumValidation | 16 | 0 | 0 | 0 | 0 |
| TestMultiOrOperatorGroup | 0 | 5 | 5 | 10 | 0 |
| TestCronExpressionValidation | 17 | 0 | 0 | 0 | 0 |
| TestNestedStructValidation | 0 | 10 | 10 | 1 | 8 |
| TestTimeRequired | 0 | 1 | 1 | 0 | 0 |
| TestOmitNilAndRequired | 0 | 0 | 20 | 40 | 6 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 7 | 0 | 0 | 0 | 0 |
| TestPrivateFieldsStruct | 0 | 0 | 0 | 0 | 12 |
| TestValidateFn | 0 | 9 | 9 | 0 | 0 |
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
| TestValuerInterface | 0 | 25 | 45 | 0 | 0 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
