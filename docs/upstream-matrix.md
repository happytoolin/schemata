# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **2342 cases across 95 upstream tag names** from 152 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 851 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 351 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 791 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 349 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**2320 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| dive/invalid | 34.91 | 1021.00 | 29.25× | 1 / 19 |
| dive/valid | 4.05 | 629.20 | 155.20× | 0 / 11 |
| empty | 2.53 | 51.41 | 20.32× | 0 / 0 |
| integer_bounds/high | 3.44 | 474.00 | 137.75× | 0 / 8 |
| integer_bounds/low | 3.78 | 489.00 | 129.30× | 0 / 8 |
| integer_bounds/valid | 2.86 | 141.80 | 49.65× | 0 / 1 |
| length/invalid | 5.52 | 463.40 | 83.99× | 0 / 8 |
| length/valid | 7.49 | 140.70 | 18.78× | 0 / 1 |
| multiple_rules/valid | 6.41 | 220.50 | 34.43× | 0 / 1 |
| nested/invalid | 5.74 | 1387.00 | 241.68× | 0 / 21 |
| nested/nil | 3.79 | 437.60 | 115.43× | 0 / 6 |
| nested/valid | 3.23 | 510.50 | 157.95× | 0 / 8 |
| required_pointers/nil | 5.14 | 1052.00 | 204.75× | 0 / 16 |
| required_pointers/zero | 3.16 | 321.10 | 101.61× | 0 / 6 |
| required_slice/nil | 3.92 | 519.80 | 132.47× | 0 / 8 |
| required_slice/valid | 2.65 | 147.30 | 55.50× | 0 / 1 |
| required_values/invalid | 5.04 | 1172.00 | 232.59× | 0 / 22 |
| required_values/valid | 2.84 | 237.00 | 83.57× | 0 / 3 |
| siblings/invalid | 3.68 | 699.90 | 190.19× | 0 / 11 |
| siblings/valid | 2.58 | 285.70 | 110.61× | 0 / 4 |
| slice_bounds/empty | 3.49 | 536.20 | 153.51× | 0 / 8 |
| slice_bounds/long | 3.50 | 560.80 | 160.18× | 0 / 8 |
| slice_bounds/valid | 2.82 | 157.00 | 55.65× | 0 / 1 |
| string_bounds/empty | 4.95 | 502.60 | 101.58× | 0 / 8 |
| string_bounds/long | 10.02 | 512.30 | 51.13× | 0 / 8 |
| string_bounds/valid | 6.57 | 155.70 | 23.70× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 10.02 | 780.40 | 77.88× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.05 | 487.20 | 69.14× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 7.79 | 234.50 | 30.12× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 6.62 | 201.70 | 30.47× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 130.20 | 4292.00 | 32.96× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 8.64 | 2900.00 | 335.73× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 46.07 | 1370.00 | 29.74× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 6.74 | 912.20 | 135.42× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 9.43 | 572.90 | 60.79× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.76 | 376.20 | 55.62× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.13 | 88.91 | 10.93× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.52 | 93.73 | 14.37× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 10.40 | 551.50 | 53.03× | 0 / 12 |
| TestChangeTag/invalid/Check | 7.73 | 379.30 | 49.06× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 10.01 | 131.00 | 13.09× | 0 / 1 |
| TestChangeTag/valid/Check | 8.78 | 143.20 | 16.32× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 36.67 | 726.10 | 19.80× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 33.91 | 495.30 | 14.61× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 21.42 | 226.60 | 10.58× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 20.17 | 229.70 | 11.39× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 11.05 | 678.50 | 61.40× | 0 / 14 |
| TestContainsValidation/invalid/Check | 9.67 | 482.00 | 49.86× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 11.69 | 217.70 | 18.62× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.04 | 198.50 | 19.77× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 12.08 | 1235.00 | 102.24× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 8.52 | 882.40 | 103.54× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 9.89 | 615.20 | 62.17× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 9.83 | 592.70 | 60.27× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.68 | 1155.00 | 98.89× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 9.89 | 831.80 | 84.07× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 10.51 | 574.40 | 54.65× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 8.98 | 596.60 | 66.44× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 12.86 | 1941.00 | 150.93× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.39 | 1290.00 | 174.58× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 7.55 | 90.40 | 11.97× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 6.24 | 79.59 | 12.76× | 0 / 0 |
| TestDurationType/valid/AllIssues | 8.10 | 153.10 | 18.91× | 0 / 1 |
| TestDurationType/valid/Check | 7.30 | 142.70 | 19.55× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 10.35 | 744.00 | 71.88× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 7.12 | 479.90 | 67.44× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 9.00 | 219.90 | 24.43× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 7.18 | 215.60 | 30.02× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 9.41 | 711.30 | 75.62× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 7.50 | 457.60 | 60.97× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 8.73 | 209.40 | 23.99× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.41 | 207.00 | 27.93× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 9.88 | 1041.00 | 105.38× | 0 / 16 |
| TestExcludedIf/invalid/Check | 7.60 | 812.30 | 106.91× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 10.10 | 493.00 | 48.81× | 0 / 5 |
| TestExcludedIf/valid/Check | 7.44 | 516.00 | 69.33× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 9.45 | 1088.00 | 115.17× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.67 | 695.20 | 90.65× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 8.04 | 421.50 | 52.44× | 0 / 4 |
| TestExcludedUnless/valid/Check | 7.70 | 389.40 | 50.60× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 14.07 | 5341.00 | 379.60× | 0 / 64 |
| TestExcludedWith/invalid/Check | 6.56 | 5270.00 | 803.35× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 10.06 | 3821.00 | 379.82× | 0 / 30 |
| TestExcludedWith/valid/Check | 7.40 | 3346.00 | 452.22× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 16.15 | 7594.00 | 470.22× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.65 | 7318.00 | 956.35× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 10.79 | 3626.00 | 336.05× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 8.66 | 3759.00 | 434.11× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 17.74 | 6151.00 | 346.73× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.28 | 6260.00 | 859.42× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 10.01 | 3460.00 | 345.65× | 0 / 29 |
| TestExcludedWithout/valid/Check | 7.70 | 2965.00 | 385.27× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 16.92 | 8793.00 | 519.68× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.99 | 7378.00 | 923.52× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.05 | 3484.00 | 385.06× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 8.37 | 3462.00 | 413.62× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 26.86 | 793.70 | 29.55× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 21.13 | 537.80 | 25.45× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 36.79 | 248.60 | 6.76× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 33.96 | 244.30 | 7.19× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 14.12 | 785.70 | 55.64× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 11.18 | 528.20 | 47.25× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 12.31 | 237.00 | 19.25× | 0 / 3 |
| TestExcludesValidation/valid/Check | 10.94 | 216.00 | 19.74× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 10.76 | 655.90 | 60.96× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.05 | 351.40 | 49.82× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 8.35 | 126.40 | 15.14× | 0 / 2 |
| TestExistsValidation/valid/Check | 6.75 | 125.80 | 18.65× | 0 / 2 |
| TestGtField/invalid/AllIssues | 23.02 | 960.90 | 41.74× | 0 / 16 |
| TestGtField/invalid/Check | 21.07 | 789.70 | 37.48× | 0 / 11 |
| TestGtField/valid/AllIssues | 22.79 | 400.80 | 17.59× | 0 / 4 |
| TestGtField/valid/Check | 20.27 | 405.30 | 20.00× | 0 / 4 |
| TestGteField/invalid/AllIssues | 26.25 | 1061.00 | 40.42× | 0 / 16 |
| TestGteField/invalid/Check | 24.87 | 808.80 | 32.52× | 0 / 11 |
| TestGteField/valid/AllIssues | 20.44 | 418.70 | 20.48× | 0 / 4 |
| TestGteField/valid/Check | 20.13 | 408.90 | 20.31× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 84.64 | 3061.00 | 36.16× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 8.29 | 2012.00 | 242.67× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 8.03 | 233.10 | 29.04× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.26 | 235.80 | 32.49× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 10.24 | 913.00 | 89.16× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 9.63 | 685.80 | 71.21× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.29 | 353.50 | 38.07× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 7.99 | 332.20 | 41.57× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 10.67 | 751.00 | 70.38× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 7.92 | 471.70 | 59.60× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 8.92 | 137.20 | 15.39× | 0 / 1 |
| TestIsEqValidation/valid/Check | 8.31 | 147.60 | 17.76× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 18.46 | 748.50 | 40.55× | 0 / 12 |
| TestIsGt/invalid/Check | 21.16 | 506.10 | 23.92× | 0 / 7 |
| TestIsGt/valid/AllIssues | 20.87 | 189.60 | 9.08× | 0 / 1 |
| TestIsGt/valid/Check | 19.03 | 166.50 | 8.75× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 26.95 | 926.40 | 34.37× | 0 / 12 |
| TestIsGte/invalid/Check | 21.97 | 504.40 | 22.96× | 0 / 7 |
| TestIsGte/valid/AllIssues | 17.55 | 175.30 | 9.99× | 0 / 1 |
| TestIsGte/valid/Check | 13.94 | 172.60 | 12.38× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 20.90 | 763.10 | 36.51× | 0 / 12 |
| TestIsLt/invalid/Check | 16.53 | 480.70 | 29.08× | 0 / 7 |
| TestIsLt/valid/AllIssues | 20.34 | 173.60 | 8.53× | 0 / 1 |
| TestIsLt/valid/Check | 17.84 | 167.90 | 9.41× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 24.94 | 829.00 | 33.24× | 0 / 12 |
| TestIsLte/invalid/Check | 23.11 | 531.10 | 22.98× | 0 / 7 |
| TestIsLte/valid/AllIssues | 16.64 | 176.60 | 10.61× | 0 / 1 |
| TestIsLte/valid/Check | 14.94 | 163.60 | 10.95× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 10.12 | 937.10 | 92.60× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.22 | 673.30 | 81.88× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 8.51 | 316.00 | 37.12× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 7.09 | 343.50 | 48.48× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 9.08 | 794.40 | 87.52× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 7.25 | 488.80 | 67.38× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 9.21 | 159.00 | 17.27× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.19 | 133.50 | 18.56× | 0 / 1 |
| TestKeys/invalid/AllIssues | 184.50 | 3209.00 | 17.39× | 1 / 38 |
| TestKeys/invalid/Check | 28.78 | 2854.00 | 99.17× | 0 / 37 |
| TestKeys/valid/AllIssues | 104.20 | 1645.00 | 15.79× | 0 / 22 |
| TestKeys/valid/Check | 116.20 | 1935.00 | 16.65× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 9.81 | 716.10 | 73.03× | 0 / 12 |
| TestLenValidation/invalid/Check | 7.85 | 448.00 | 57.06× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 9.75 | 126.00 | 12.93× | 0 / 1 |
| TestLenValidation/valid/Check | 7.17 | 118.00 | 16.46× | 0 / 1 |
| TestLookup/valid/AllIssues | 8.42 | 564.90 | 67.09× | 0 / 8 |
| TestLookup/valid/Check | 6.78 | 550.60 | 81.26× | 0 / 8 |
| TestLtField/invalid/AllIssues | 22.16 | 992.50 | 44.79× | 0 / 16 |
| TestLtField/invalid/Check | 15.25 | 720.10 | 47.22× | 0 / 11 |
| TestLtField/valid/AllIssues | 21.77 | 422.80 | 19.42× | 0 / 4 |
| TestLtField/valid/Check | 18.60 | 400.20 | 21.52× | 0 / 4 |
| TestLteField/invalid/AllIssues | 25.10 | 1026.00 | 40.88× | 0 / 16 |
| TestLteField/invalid/Check | 14.24 | 710.30 | 49.88× | 0 / 11 |
| TestLteField/valid/AllIssues | 20.30 | 415.30 | 20.46× | 0 / 4 |
| TestLteField/valid/Check | 17.78 | 398.40 | 22.41× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 120.50 | 1704.00 | 14.14× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 44.46 | 1517.00 | 34.12× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 61.67 | 1434.00 | 23.25× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 50.62 | 1609.00 | 31.79× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 44.27 | 553.60 | 12.51× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 43.60 | 502.60 | 11.53× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 99.77 | 968.50 | 9.71× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 42.16 | 884.60 | 20.98× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 42.43 | 585.90 | 13.81× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 41.48 | 571.10 | 13.77× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.15 | 167.50 | 15.02× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 12.48 | 181.40 | 14.54× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.00 | 1347.00 | 9.62× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 41.41 | 1324.00 | 31.97× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 76.46 | 1036.00 | 13.55× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 80.05 | 1013.00 | 12.65× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 50.09 | 875.40 | 17.48× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 40.68 | 687.00 | 16.89× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 43.78 | 488.20 | 11.15× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 42.58 | 467.50 | 10.98× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 94.03 | 1047.00 | 11.13× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 37.87 | 969.70 | 25.61× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 49.86 | 563.10 | 11.29× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 49.69 | 586.20 | 11.80× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 40.43 | 456.40 | 11.29× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 42.55 | 421.20 | 9.90× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 79.12 | 915.00 | 11.56× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 37.13 | 838.20 | 22.57× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 41.00 | 508.60 | 12.40× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 40.11 | 510.10 | 12.72× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 90.69 | 854.30 | 9.42× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 44.99 | 785.90 | 17.47× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 91.48 | 1048.00 | 11.46× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 45.33 | 874.80 | 19.30× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 47.15 | 619.10 | 13.13× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 47.31 | 650.90 | 13.76× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 100.10 | 1313.00 | 13.12× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 40.83 | 1232.00 | 30.17× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 91.38 | 996.60 | 10.91× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 35.70 | 826.50 | 23.15× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 119.90 | 1519.00 | 12.67× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 48.42 | 1459.00 | 30.13× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 90.80 | 903.70 | 9.95× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 39.32 | 829.90 | 21.11× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.17 | 747.50 | 81.52× | 0 / 12 |
| TestMaxValidation/invalid/Check | 6.74 | 476.90 | 70.76× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 8.24 | 144.20 | 17.49× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.04 | 139.40 | 19.80× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.20 | 750.20 | 73.55× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 6.97 | 460.90 | 66.11× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 9.36 | 167.60 | 17.91× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 6.66 | 150.80 | 22.65× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.66 | 778.60 | 80.62× | 0 / 12 |
| TestMinValidation/invalid/Check | 7.30 | 426.70 | 58.47× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 7.99 | 140.70 | 17.61× | 0 / 1 |
| TestMinValidation/valid/Check | 6.91 | 134.60 | 19.49× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 69.72 | 1943.00 | 27.87× | 1 / 27 |
| TestNameNamespace/invalid/Check | 6.88 | 1158.00 | 168.29× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 9.85 | 900.00 | 91.41× | 0 / 12 |
| TestNameNamespace/valid/Check | 7.31 | 847.40 | 115.92× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 9.21 | 929.30 | 100.86× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 7.47 | 755.50 | 101.15× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 9.10 | 462.50 | 50.80× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 6.37 | 470.20 | 73.83× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 9.83 | 570.70 | 58.07× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 6.74 | 352.80 | 52.34× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 7.50 | 168.40 | 22.44× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 6.68 | 165.50 | 24.76× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 13.28 | 781.70 | 58.86× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.06 | 591.90 | 53.52× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 25.93 | 239.30 | 9.23× | 0 / 1 |
| TestOmitZero/valid/Check | 24.43 | 228.80 | 9.37× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 8.86 | 480.60 | 54.26× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 7.42 | 418.10 | 56.34× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 8.83 | 101.70 | 11.52× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 7.57 | 91.08 | 12.03× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.12 | 736.80 | 72.81× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 7.03 | 486.40 | 69.19× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 8.68 | 167.80 | 19.33× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 6.60 | 157.10 | 23.81× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 9.90 | 800.00 | 80.79× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.64 | 547.00 | 71.56× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 8.75 | 83.51 | 9.55× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 6.87 | 70.53 | 10.26× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 7.70 | 195.60 | 25.42× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.01 | 179.90 | 25.65× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 9.87 | 4129.00 | 418.38× | 0 / 31 |
| TestRequiredIf/valid/Check | 9.85 | 4042.00 | 410.40× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 9.47 | 1155.00 | 121.99× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.18 | 895.60 | 124.65× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 9.57 | 1152.00 | 120.39× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 7.43 | 1004.00 | 135.16× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 8.49 | 639.40 | 75.34× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 6.47 | 625.80 | 96.66× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 9.52 | 874.90 | 91.87× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.21 | 715.70 | 99.20× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 7.87 | 491.30 | 62.43× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 7.06 | 460.10 | 65.15× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 9.25 | 1261.00 | 136.38× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 6.47 | 1012.00 | 156.37× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 8.65 | 633.20 | 73.22× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 7.28 | 577.40 | 79.36× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 9.18 | 652.80 | 71.10× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 6.49 | 375.40 | 57.86× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 8.77 | 115.50 | 13.17× | 0 / 1 |
| TestRequiredPtr/valid/Check | 6.81 | 104.80 | 15.40× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 10.74 | 1268.00 | 118.06× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.69 | 1036.00 | 134.65× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 9.32 | 1818.00 | 195.13× | 0 / 14 |
| TestRequiredUnless/valid/Check | 8.03 | 1645.00 | 204.78× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 9.77 | 3706.00 | 379.29× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 8.53 | 3792.00 | 444.76× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 12.57 | 3343.00 | 265.95× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 8.97 | 2856.00 | 318.39× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.26 | 1233.00 | 109.50× | 0 / 11 |
| TestRequiredWithout/valid/Check | 9.36 | 1212.00 | 129.53× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 8.86 | 526.70 | 59.47× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 7.32 | 536.40 | 73.31× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 8.98 | 472.70 | 52.65× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 7.00 | 464.50 | 66.31× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.46 | 1043.00 | 110.31× | 0 / 15 |
| TestSkipUnless/invalid/Check | 7.81 | 761.20 | 97.45× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 9.05 | 3996.00 | 441.60× | 0 / 33 |
| TestSkipUnless/valid/Check | 8.73 | 4358.00 | 499.31× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 10.71 | 728.80 | 68.05× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 7.88 | 477.20 | 60.53× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 7.24 | 220.60 | 30.47× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 7.24 | 208.10 | 28.73× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 9.40 | 712.40 | 75.82× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 7.19 | 455.50 | 63.33× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 8.86 | 215.40 | 24.32× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 6.89 | 213.60 | 31.01× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 14.51 | 4060.00 | 279.81× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 6.57 | 2246.00 | 341.65× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.28 | 581.40 | 62.62× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 7.98 | 528.90 | 66.27× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 16.28 | 5470.00 | 336.00× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 6.59 | 3225.00 | 489.38× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 9.37 | 658.90 | 70.31× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 6.93 | 620.80 | 89.58× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 13.41 | 3136.00 | 233.86× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 6.45 | 2095.00 | 324.91× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 8.59 | 565.50 | 65.85× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 7.63 | 630.80 | 82.72× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 13.41 | 3783.00 | 282.10× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 6.40 | 2197.00 | 343.50× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 9.27 | 434.30 | 46.84× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 7.83 | 443.90 | 56.68× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 195.00 | 1927.00 | 9.88× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 71.32 | 1758.00 | 24.65× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 92.59 | 1463.00 | 15.80× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 92.31 | 1563.00 | 16.93× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 9.99 | 657.40 | 65.80× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.88 | 436.70 | 55.42× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 11.75 | 730.30 | 62.15× | 0 / 12 |
| TestTranslations/invalid/Check | 9.50 | 407.30 | 42.88× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 10.23 | 847.80 | 82.87× | 0 / 12 |
| TestValuerInterface/invalid/Check | 6.86 | 526.30 | 76.71× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 9.45 | 326.80 | 34.57× | 0 / 3 |
| TestValuerInterface/valid/Check | 7.17 | 310.20 | 43.28× | 0 / 3 |
| Test_port_validator/invalid/AllIssues | 10.11 | 705.60 | 69.79× | 0 / 12 |
| Test_port_validator/invalid/Check | 7.14 | 414.80 | 58.13× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 9.01 | 121.00 | 13.43× | 0 / 1 |
| Test_port_validator/valid/Check | 7.86 | 124.90 | 15.89× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 10.60 | 346.00 | 32.64× | 0 / 3 |
| eq/invalid/Check | 8.37 | 313.40 | 37.47× | 0 / 3 |
| eq/valid/AllIssues | 8.74 | 72.16 | 8.25× | 0 / 0 |
| eq/valid/Check | 6.81 | 71.37 | 10.48× | 0 / 0 |
| eqfield/invalid/AllIssues | 10.50 | 279.80 | 26.65× | 0 / 3 |
| eqfield/invalid/Check | 6.68 | 307.00 | 45.92× | 0 / 3 |
| eqfield/valid/AllIssues | 9.26 | 74.26 | 8.02× | 0 / 0 |
| eqfield/valid/Check | 6.89 | 64.39 | 9.34× | 0 / 0 |
| gt/invalid/AllIssues | 9.95 | 350.50 | 35.24× | 0 / 3 |
| gt/invalid/Check | 7.34 | 297.80 | 40.57× | 0 / 3 |
| gt/valid/AllIssues | 8.92 | 79.66 | 8.93× | 0 / 0 |
| gt/valid/Check | 8.00 | 75.52 | 9.44× | 0 / 0 |
| gte/invalid/AllIssues | 9.45 | 332.70 | 35.20× | 0 / 3 |
| gte/invalid/Check | 7.80 | 303.60 | 38.93× | 0 / 3 |
| gte/valid/AllIssues | 8.72 | 97.48 | 11.18× | 0 / 0 |
| gte/valid/Check | 7.36 | 92.91 | 12.63× | 0 / 0 |
| gtefield/invalid/AllIssues | 9.13 | 336.40 | 36.83× | 0 / 3 |
| gtefield/invalid/Check | 7.10 | 287.90 | 40.56× | 0 / 3 |
| gtefield/valid/AllIssues | 9.15 | 72.98 | 7.97× | 0 / 0 |
| gtefield/valid/Check | 7.42 | 67.75 | 9.12× | 0 / 0 |
| gtfield/invalid/AllIssues | 10.48 | 319.80 | 30.52× | 0 / 3 |
| gtfield/invalid/Check | 7.52 | 309.60 | 41.16× | 0 / 3 |
| gtfield/valid/AllIssues | 9.75 | 80.21 | 8.23× | 0 / 0 |
| gtfield/valid/Check | 7.46 | 64.24 | 8.61× | 0 / 0 |
| len/invalid/AllIssues | 11.14 | 366.00 | 32.85× | 0 / 3 |
| len/invalid/Check | 7.89 | 297.70 | 37.74× | 0 / 3 |
| len/valid/AllIssues | 9.30 | 79.30 | 8.52× | 0 / 0 |
| len/valid/Check | 8.16 | 82.40 | 10.10× | 0 / 0 |
| lt/invalid/AllIssues | 10.87 | 336.50 | 30.96× | 0 / 3 |
| lt/invalid/Check | 7.84 | 294.00 | 37.51× | 0 / 3 |
| lt/valid/AllIssues | 9.57 | 91.58 | 9.57× | 0 / 0 |
| lt/valid/Check | 7.80 | 86.55 | 11.10× | 0 / 0 |
| lte/invalid/AllIssues | 10.14 | 393.20 | 38.78× | 0 / 3 |
| lte/invalid/Check | 7.98 | 350.70 | 43.96× | 0 / 3 |
| lte/valid/AllIssues | 9.38 | 99.48 | 10.60× | 0 / 0 |
| lte/valid/Check | 8.54 | 98.73 | 11.56× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.57 | 324.20 | 30.67× | 0 / 3 |
| ltefield/invalid/Check | 7.65 | 324.50 | 42.44× | 0 / 3 |
| ltefield/valid/AllIssues | 9.91 | 71.32 | 7.20× | 0 / 0 |
| ltefield/valid/Check | 8.25 | 70.89 | 8.59× | 0 / 0 |
| ltfield/invalid/AllIssues | 9.38 | 330.50 | 35.22× | 0 / 3 |
| ltfield/invalid/Check | 8.07 | 344.40 | 42.68× | 0 / 3 |
| ltfield/valid/AllIssues | 9.60 | 74.95 | 7.80× | 0 / 0 |
| ltfield/valid/Check | 7.14 | 70.24 | 9.84× | 0 / 0 |
| max/invalid/AllIssues | 12.13 | 362.40 | 29.88× | 0 / 3 |
| max/invalid/Check | 7.72 | 341.10 | 44.18× | 0 / 3 |
| max/valid/AllIssues | 9.10 | 99.81 | 10.96× | 0 / 0 |
| max/valid/Check | 7.32 | 86.57 | 11.82× | 0 / 0 |
| min/invalid/AllIssues | 12.19 | 331.40 | 27.19× | 0 / 3 |
| min/invalid/Check | 7.09 | 301.30 | 42.48× | 0 / 3 |
| min/valid/AllIssues | 9.23 | 102.30 | 11.08× | 0 / 0 |
| min/valid/Check | 7.44 | 86.99 | 11.69× | 0 / 0 |
| ne/invalid/AllIssues | 10.33 | 359.40 | 34.79× | 0 / 3 |
| ne/invalid/Check | 7.19 | 310.40 | 43.17× | 0 / 3 |
| ne/valid/AllIssues | 8.99 | 76.18 | 8.47× | 0 / 0 |
| ne/valid/Check | 7.52 | 73.81 | 9.82× | 0 / 0 |
| nefield/invalid/AllIssues | 9.14 | 323.50 | 35.40× | 0 / 3 |
| nefield/invalid/Check | 6.36 | 283.20 | 44.54× | 0 / 3 |
| nefield/valid/AllIssues | 8.00 | 74.63 | 9.33× | 0 / 0 |
| nefield/valid/Check | 6.88 | 67.47 | 9.81× | 0 / 0 |
| omitempty/valid/AllIssues | 9.08 | 65.12 | 7.17× | 0 / 0 |
| omitempty/valid/Check | 7.73 | 55.38 | 7.16× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 10.71 | 936.30 | 87.42× | 0 / 12 |
| excluded_if/invalid/Check | 7.88 | 686.00 | 87.03× | 0 / 9 |
| excluded_if/valid/AllIssues | 8.96 | 334.40 | 37.31× | 0 / 3 |
| excluded_if/valid/Check | 7.21 | 350.70 | 48.61× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 10.13 | 760.20 | 75.04× | 0 / 12 |
| excluded_unless/invalid/Check | 8.29 | 633.00 | 76.37× | 0 / 9 |
| excluded_unless/valid/AllIssues | 8.96 | 377.50 | 42.11× | 0 / 3 |
| excluded_unless/valid/Check | 7.99 | 341.00 | 42.69× | 0 / 3 |
| excluded_with/invalid/AllIssues | 10.52 | 894.10 | 84.99× | 0 / 12 |
| excluded_with/invalid/Check | 7.85 | 681.80 | 86.88× | 0 / 9 |
| excluded_with/valid/AllIssues | 8.70 | 361.80 | 41.60× | 0 / 3 |
| excluded_with/valid/Check | 7.81 | 334.90 | 42.90× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 10.36 | 988.50 | 95.42× | 0 / 14 |
| excluded_with_all/invalid/Check | 7.47 | 873.80 | 116.97× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 8.36 | 490.10 | 58.65× | 0 / 4 |
| excluded_with_all/valid/Check | 7.84 | 456.60 | 58.25× | 0 / 4 |
| excluded_without/invalid/AllIssues | 9.01 | 792.50 | 88.01× | 0 / 12 |
| excluded_without/invalid/Check | 7.35 | 654.30 | 89.06× | 0 / 9 |
| excluded_without/valid/AllIssues | 8.32 | 348.60 | 41.90× | 0 / 3 |
| excluded_without/valid/Check | 7.58 | 370.90 | 48.90× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 10.49 | 1169.00 | 111.44× | 0 / 13 |
| excluded_without_all/invalid/Check | 7.15 | 805.50 | 112.69× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 8.92 | 389.00 | 43.60× | 0 / 3 |
| excluded_without_all/valid/Check | 7.67 | 431.30 | 56.27× | 0 / 3 |
| required_if/invalid/AllIssues | 9.82 | 996.90 | 101.55× | 0 / 12 |
| required_if/invalid/Check | 7.38 | 764.20 | 103.61× | 0 / 9 |
| required_if/valid/AllIssues | 7.72 | 406.30 | 52.66× | 0 / 2 |
| required_if/valid/Check | 6.75 | 392.40 | 58.17× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.05 | 887.50 | 88.31× | 0 / 12 |
| required_unless/invalid/Check | 7.48 | 701.00 | 93.68× | 0 / 9 |
| required_unless/valid/AllIssues | 8.44 | 317.10 | 37.59× | 0 / 3 |
| required_unless/valid/Check | 7.35 | 309.80 | 42.17× | 0 / 3 |
| required_with/invalid/AllIssues | 10.03 | 925.60 | 92.28× | 0 / 12 |
| required_with/invalid/Check | 7.42 | 706.50 | 95.20× | 0 / 9 |
| required_with/valid/AllIssues | 8.95 | 340.40 | 38.04× | 0 / 3 |
| required_with/valid/Check | 6.77 | 339.90 | 50.22× | 0 / 3 |
| required_with_all/invalid/AllIssues | 10.40 | 1076.00 | 103.46× | 0 / 15 |
| required_with_all/invalid/Check | 7.28 | 982.60 | 134.90× | 0 / 12 |
| required_with_all/valid/AllIssues | 8.06 | 416.70 | 51.68× | 0 / 3 |
| required_with_all/valid/Check | 7.38 | 393.90 | 53.35× | 0 / 3 |
| required_without/invalid/AllIssues | 9.32 | 829.10 | 89.00× | 0 / 11 |
| required_without/invalid/Check | 7.13 | 680.20 | 95.43× | 0 / 8 |
| required_without/valid/AllIssues | 8.60 | 341.80 | 39.76× | 0 / 3 |
| required_without/valid/Check | 8.38 | 351.90 | 41.99× | 0 / 3 |
| required_without_all/invalid/AllIssues | 9.43 | 753.50 | 79.90× | 0 / 12 |
| required_without_all/invalid/Check | 6.58 | 594.50 | 90.36× | 0 / 9 |
| required_without_all/valid/AllIssues | 9.65 | 320.20 | 33.18× | 0 / 4 |
| required_without_all/valid/Check | 7.57 | 296.70 | 39.21× | 0 / 4 |
| skip_unless/invalid/AllIssues | 9.13 | 810.40 | 88.77× | 0 / 11 |
| skip_unless/invalid/Check | 7.02 | 606.60 | 86.37× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.28 | 289.40 | 31.20× | 0 / 2 |
| skip_unless/valid/Check | 6.91 | 316.90 | 45.88× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 104.50 | 1169.00 | 11.19× | 0 / 14 |
| dive/invalid/Check | 46.88 | 1057.00 | 22.55× | 0 / 13 |
| dive/valid/AllIssues | 50.71 | 647.40 | 12.77× | 0 / 7 |
| dive/valid/Check | 45.48 | 565.40 | 12.43× | 0 / 7 |
| excluded_with/invalid/AllIssues | 10.40 | 658.50 | 63.32× | 0 / 8 |
| excluded_with/invalid/Check | 6.84 | 549.50 | 80.37× | 0 / 7 |
| excluded_with/valid/AllIssues | 8.24 | 290.30 | 35.25× | 0 / 2 |
| excluded_with/valid/Check | 7.35 | 267.10 | 36.33× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 9.46 | 829.50 | 87.70× | 0 / 10 |
| excluded_with_all/invalid/Check | 7.09 | 770.30 | 108.68× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 8.34 | 397.70 | 47.69× | 0 / 3 |
| excluded_with_all/valid/Check | 7.05 | 451.40 | 64.00× | 0 / 3 |
| excluded_without/invalid/AllIssues | 9.19 | 634.40 | 69.00× | 0 / 8 |
| excluded_without/invalid/Check | 6.51 | 569.30 | 87.44× | 0 / 7 |
| excluded_without/valid/AllIssues | 8.00 | 259.50 | 32.43× | 0 / 2 |
| excluded_without/valid/Check | 7.61 | 257.50 | 33.82× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 9.72 | 851.40 | 87.60× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.52 | 801.90 | 106.64× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 8.35 | 287.80 | 34.48× | 0 / 2 |
| excluded_without_all/valid/Check | 7.31 | 285.60 | 39.08× | 0 / 2 |
| gt/invalid/AllIssues | 61.31 | 1049.00 | 17.11× | 0 / 12 |
| gt/invalid/Check | 22.74 | 899.30 | 39.55× | 0 / 11 |
| gt/valid/AllIssues | 20.01 | 278.00 | 13.89× | 0 / 2 |
| gt/valid/Check | 18.79 | 273.40 | 14.55× | 0 / 2 |
| gte/invalid/AllIssues | 9.53 | 377.80 | 39.66× | 0 / 4 |
| gte/invalid/Check | 6.64 | 318.40 | 47.94× | 0 / 3 |
| gte/valid/AllIssues | 7.71 | 70.28 | 9.12× | 0 / 0 |
| gte/valid/Check | 6.83 | 62.23 | 9.10× | 0 / 0 |
| len/invalid/AllIssues | 39.35 | 771.80 | 19.61× | 0 / 9 |
| len/invalid/Check | 19.33 | 639.90 | 33.10× | 0 / 8 |
| len/valid/AllIssues | 8.70 | 72.27 | 8.30× | 0 / 0 |
| len/valid/Check | 7.36 | 61.28 | 8.32× | 0 / 0 |
| lt/invalid/AllIssues | 9.36 | 407.30 | 43.52× | 0 / 4 |
| lt/invalid/Check | 6.48 | 325.20 | 50.19× | 0 / 3 |
| lte/invalid/AllIssues | 9.86 | 431.50 | 43.78× | 0 / 4 |
| lte/invalid/Check | 5.69 | 305.20 | 53.60× | 0 / 3 |
| min/invalid/AllIssues | 10.79 | 392.30 | 36.36× | 0 / 4 |
| min/invalid/Check | 7.59 | 307.60 | 40.52× | 0 / 3 |
| min/valid/AllIssues | 8.21 | 73.11 | 8.91× | 0 / 0 |
| min/valid/Check | 7.54 | 67.16 | 8.91× | 0 / 0 |
| omitempty/invalid/AllIssues | 10.83 | 387.00 | 35.73× | 0 / 4 |
| omitempty/invalid/Check | 8.19 | 325.40 | 39.73× | 0 / 3 |
| omitempty/valid/AllIssues | 9.67 | 71.39 | 7.38× | 0 / 0 |
| omitempty/valid/Check | 7.64 | 65.66 | 8.59× | 0 / 0 |
| omitzero/invalid/AllIssues | 9.65 | 443.70 | 45.96× | 0 / 4 |
| omitzero/invalid/Check | 7.80 | 346.10 | 44.36× | 0 / 3 |
| omitzero/valid/AllIssues | 8.32 | 61.83 | 7.43× | 0 / 0 |
| omitzero/valid/Check | 7.56 | 60.23 | 7.97× | 0 / 0 |
| required/invalid/AllIssues | 77.58 | 1130.00 | 14.57× | 0 / 12 |
| required/invalid/Check | 31.14 | 908.70 | 29.18× | 0 / 11 |
| required/valid/AllIssues | 8.08 | 58.30 | 7.22× | 0 / 0 |
| required/valid/Check | 6.28 | 56.49 | 9.00× | 0 / 0 |
| required_if/invalid/AllIssues | 10.44 | 677.90 | 64.93× | 0 / 8 |
| required_if/invalid/Check | 7.69 | 591.10 | 76.83× | 0 / 7 |
| required_if/valid/AllIssues | 9.71 | 304.30 | 31.35× | 0 / 2 |
| required_if/valid/Check | 7.42 | 289.80 | 39.04× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.81 | 515.30 | 52.50× | 0 / 7 |
| required_unless/invalid/Check | 6.77 | 457.60 | 67.63× | 0 / 6 |
| required_unless/valid/AllIssues | 8.23 | 282.70 | 34.35× | 0 / 2 |
| required_unless/valid/Check | 7.35 | 265.50 | 36.12× | 0 / 2 |
| required_with/invalid/AllIssues | 8.84 | 586.80 | 66.38× | 0 / 9 |
| required_with/invalid/Check | 7.57 | 531.40 | 70.24× | 0 / 8 |
| required_with/valid/AllIssues | 8.64 | 282.40 | 32.68× | 0 / 2 |
| required_with/valid/Check | 7.25 | 286.00 | 39.44× | 0 / 2 |
| required_with_all/invalid/AllIssues | 10.41 | 707.90 | 68.00× | 0 / 9 |
| required_with_all/invalid/Check | 6.73 | 638.30 | 94.82× | 0 / 8 |
| required_with_all/valid/AllIssues | 9.97 | 292.80 | 29.37× | 0 / 2 |
| required_with_all/valid/Check | 7.45 | 298.50 | 40.09× | 0 / 2 |
| required_without/valid/AllIssues | 9.64 | 296.50 | 30.75× | 0 / 2 |
| required_without/valid/Check | 8.65 | 288.70 | 33.36× | 0 / 2 |
| required_without_all/valid/AllIssues | 10.49 | 320.70 | 30.57× | 0 / 2 |
| required_without_all/valid/Check | 8.38 | 336.50 | 40.14× | 0 / 2 |
| skip_unless/invalid/AllIssues | 10.16 | 634.00 | 62.40× | 0 / 9 |
| skip_unless/invalid/Check | 7.33 | 580.20 | 79.14× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.31 | 273.00 | 29.34× | 0 / 1 |
| skip_unless/valid/Check | 8.45 | 273.10 | 32.32× | 0 / 1 |
| unique/invalid/AllIssues | 66.03 | 707.30 | 10.71× | 0 / 8 |
| unique/invalid/Check | 52.55 | 676.30 | 12.87× | 0 / 7 |
| unique/valid/AllIssues | 54.46 | 453.40 | 8.33× | 0 / 4 |
| unique/valid/Check | 51.52 | 416.70 | 8.09× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 12.40 | 987.10 | 79.60× | 0 / 14 |
| eqcsfield/invalid/Check | 9.00 | 777.10 | 86.33× | 0 / 11 |
| eqcsfield/valid/AllIssues | 12.56 | 324.30 | 25.82× | 0 / 2 |
| eqcsfield/valid/Check | 9.48 | 308.60 | 32.55× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.86 | 545.40 | 45.99× | 0 / 8 |
| eqfield/invalid/Check | 9.55 | 501.90 | 52.54× | 0 / 8 |
| eqfield/valid/AllIssues | 10.63 | 218.90 | 20.59× | 0 / 2 |
| eqfield/valid/Check | 9.63 | 211.70 | 21.97× | 0 / 2 |
| gt/invalid/AllIssues | 88.15 | 1619.00 | 18.37× | 1 / 31 |
| gt/invalid/Check | 26.94 | 1592.00 | 59.09× | 0 / 28 |
| gt/valid/AllIssues | 38.57 | 190.40 | 4.94× | 0 / 1 |
| gt/valid/Check | 39.41 | 182.20 | 4.62× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.66 | 916.40 | 78.59× | 0 / 14 |
| gtcsfield/invalid/Check | 9.03 | 743.40 | 82.35× | 0 / 11 |
| gtcsfield/valid/AllIssues | 9.48 | 450.00 | 47.49× | 0 / 5 |
| gtcsfield/valid/Check | 8.69 | 459.60 | 52.86× | 0 / 5 |
| gte/invalid/AllIssues | 45.01 | 432.60 | 9.61× | 0 / 4 |
| gte/invalid/Check | 37.14 | 401.30 | 10.81× | 0 / 4 |
| gte/valid/AllIssues | 42.20 | 217.90 | 5.16× | 0 / 1 |
| gte/valid/Check | 40.34 | 201.20 | 4.99× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 11.04 | 997.40 | 90.34× | 0 / 14 |
| gtecsfield/invalid/Check | 8.72 | 875.00 | 100.38× | 0 / 11 |
| gtecsfield/valid/AllIssues | 10.87 | 527.20 | 48.50× | 0 / 5 |
| gtecsfield/valid/Check | 9.47 | 522.50 | 55.19× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.44 | 663.80 | 53.36× | 0 / 8 |
| gtefield/invalid/Check | 8.67 | 532.90 | 61.44× | 0 / 8 |
| gtefield/valid/AllIssues | 10.42 | 324.20 | 31.11× | 0 / 4 |
| gtefield/valid/Check | 9.34 | 289.70 | 31.01× | 0 / 4 |
| gtfield/invalid/AllIssues | 12.26 | 596.80 | 48.68× | 0 / 8 |
| gtfield/invalid/Check | 9.82 | 503.40 | 51.25× | 0 / 8 |
| gtfield/valid/AllIssues | 10.18 | 332.70 | 32.68× | 0 / 4 |
| gtfield/valid/Check | 8.97 | 297.50 | 33.18× | 0 / 4 |
| lt/invalid/AllIssues | 46.33 | 454.90 | 9.82× | 0 / 4 |
| lt/invalid/Check | 45.33 | 438.80 | 9.68× | 0 / 4 |
| lt/valid/AllIssues | 45.02 | 204.90 | 4.55× | 0 / 1 |
| lt/valid/Check | 44.51 | 199.30 | 4.48× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 10.82 | 1051.00 | 97.13× | 0 / 14 |
| ltcsfield/invalid/Check | 8.39 | 805.70 | 96.08× | 0 / 11 |
| ltcsfield/valid/AllIssues | 11.31 | 517.60 | 45.76× | 0 / 5 |
| ltcsfield/valid/Check | 9.54 | 483.00 | 50.62× | 0 / 5 |
| lte/invalid/AllIssues | 47.97 | 522.20 | 10.89× | 0 / 4 |
| lte/invalid/Check | 48.76 | 428.70 | 8.79× | 0 / 4 |
| lte/valid/AllIssues | 44.16 | 233.60 | 5.29× | 0 / 1 |
| lte/valid/Check | 47.52 | 202.20 | 4.26× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 10.84 | 1111.00 | 102.49× | 0 / 14 |
| ltecsfield/invalid/Check | 8.94 | 721.00 | 80.65× | 0 / 11 |
| ltecsfield/valid/AllIssues | 9.85 | 518.90 | 52.66× | 0 / 5 |
| ltecsfield/valid/Check | 8.80 | 445.90 | 50.65× | 0 / 5 |
| ltefield/invalid/AllIssues | 10.37 | 564.10 | 54.40× | 0 / 8 |
| ltefield/invalid/Check | 8.97 | 509.30 | 56.80× | 0 / 8 |
| ltefield/valid/AllIssues | 10.21 | 276.90 | 27.12× | 0 / 4 |
| ltefield/valid/Check | 8.48 | 290.30 | 34.25× | 0 / 4 |
| ltfield/invalid/AllIssues | 10.47 | 580.00 | 55.40× | 0 / 8 |
| ltfield/invalid/Check | 9.52 | 546.50 | 57.44× | 0 / 8 |
| ltfield/valid/AllIssues | 10.05 | 302.60 | 30.11× | 0 / 4 |
| ltfield/valid/Check | 9.44 | 298.10 | 31.59× | 0 / 4 |
| necsfield/invalid/AllIssues | 11.28 | 770.60 | 68.32× | 0 / 8 |
| necsfield/invalid/Check | 8.94 | 524.70 | 58.68× | 0 / 7 |
| necsfield/valid/AllIssues | 9.81 | 501.70 | 51.14× | 0 / 5 |
| necsfield/valid/Check | 8.26 | 419.60 | 50.80× | 0 / 5 |
| nefield/invalid/AllIssues | 12.03 | 496.60 | 41.28× | 0 / 5 |
| nefield/invalid/Check | 7.95 | 408.40 | 51.37× | 0 / 5 |
| nefield/valid/AllIssues | 10.34 | 269.20 | 26.03× | 0 / 4 |
| nefield/valid/Check | 8.94 | 270.60 | 30.26× | 0 / 4 |
| required/invalid/AllIssues | 39.67 | 1067.00 | 26.90× | 0 / 13 |
| required/invalid/Check | 37.56 | 828.30 | 22.05× | 0 / 11 |
| required/valid/AllIssues | 20.66 | 213.40 | 10.33× | 0 / 2 |
| required/valid/Check | 18.48 | 241.10 | 13.05× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.34× / — | 2.89× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 16.99× / 49.93× | 15.73× / 38.34× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 17.02× / 42.78× | 16.09× / 35.30× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.62× / 15.16× | 6.93× / 15.86× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.54× / 18.66× | 4.61× / 18.04× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 19.47× / 46.27× | 20.75× / 37.09× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.73× / 5.02× | 7.39× / 4.77× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | cidr | Supported subset | 13 / 0 | 0 | 4.31× / 5.35× | 5.04× / 4.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 | 0 | 5.64× / 6.85× | 4.58× / 7.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 | 0 | 4.38× / 6.95× | 4.18× / 8.61× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.92× / 27.27× | 5.30× / 23.79× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.90× / 10.84× | 3.93× / 10.73× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.36× / 65.90× | 6.88× / 43.68× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 61.89× / 83.15× | 52.83× / 20.01× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | e164 | Supported subset | 10 / 0 | 0 | 13.62× / 41.36× | 16.10× / 32.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.41× / 36.53× | 15.69× / 40.81× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.90× / 33.13× | 7.00× / 25.40× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 6.56× / 33.31× | 7.00× / 26.97× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 8.92× / 39.79× | 7.28× / 29.11× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 8.33× / — | 9.52× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 48.61× / 87.03× | 37.31× / 87.42× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 42.69× / 76.37× | 42.11× / 75.04× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 42.90× / 86.88× | 41.60× / 84.99× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.25× / 116.97× | 58.65× / 95.42× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 48.90× / 89.06× | 41.90× / 88.01× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 56.27× / 112.69× | 43.60× / 111.44× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.88× / 29.69× | 5.00× / 27.11× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.63× / 17.69× | 2.59× / 15.86× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 | 0 | 19.33× / 29.95× | 21.66× / 26.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 75 / 21 | 0 | 9.54× / 201.54× | 5.96× / 23.65× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 10.58× / 45.47× | 10.84× / 34.25× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 8.98× / 37.22× | 8.48× / 33.37× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 9.47× / 38.76× | 7.85× / 34.10× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 18.38× / 50.03× | 20.01× / 48.34× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | hostname | Supported subset | 26 / 19 | 0 | 11.97× / 26.44× | 10.30× / 29.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 | 0 | 10.34× / 25.29× | 9.55× / 37.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 17.76× / 16.61× | 17.31× / 14.97× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 | 0 | 2.33× / 3.24× | 2.48× / 3.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | ip | Supported subset | 11 / 0 | 0 | 2.19× / 4.90× | 2.20× / 4.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.32× / 19.55× | 3.14× / 21.14× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.79× / 7.42× | 2.09× / 7.07× | IPv6 without zones or mapped IPv4 addresses. |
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
| json | json | Supported subset | 14 / 29 | 0 | 1.85× / 1.39× | 1.64× / 1.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 | 0 | 14.02× / 29.35× | 16.54× / 30.94× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 12 | 2 | 8.69× / 39.42× | 8.51× / 25.67× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 | 0 | 14.25× / 28.89× | 13.14× / 27.84× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 5.81× / 33.62× | 6.12× / 34.56× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.73× / 35.46× | 6.87× / 31.32× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 10.28× / 34.97× | 10.26× / 33.35× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 8.67× / 38.92× | 8.38× / 34.19× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 10.34× / 34.98× | 8.86× / 30.83× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 50 / 0 | 0 | 8.73× / 33.16× | 8.42× / 31.44× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.95× / 32.82× | 4.70× / 29.10× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 14 / 1 | 0 | 8.65× / 34.93× | 9.27× / 32.39× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 9.64× / — | 9.18× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 11.03× / 41.98× | 8.95× / 30.02× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 8.28× / 29.11× | 7.10× / 25.52× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.52× / 45.63× | 12.11× / 34.48× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 14.45× / 36.46× | 12.82× / 34.10× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 8.10× / 48.92× | 6.85× / 37.35× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.11× / — | 4.90× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.17× / 48.89× | 6.69× / 41.52× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 10.04× / 44.51× | 9.00× / 35.77× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 5.48× / 32.59× | 6.03× / 28.52× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | port | Supported subset | 23 / 7 | 0 | 7.47× / 44.50× | 7.03× / 33.19× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 17.52× / 46.39× | 16.65× / 36.47× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 239 / 94 | 2 | 12.96× / 47.39× | 10.56× / 35.24× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 58.17× / 103.61× | 52.66× / 101.55× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 42.17× / 93.68× | 37.59× / 88.31× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 50.22× / 95.20× | 38.04× / 92.28× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.35× / 134.90× | 51.68× / 103.46× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 41.99× / 95.43× | 39.76× / 89.00× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 39.21× / 90.36× | 33.18× / 79.90× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | semver | Supported subset | 47 / 0 | 0 | 6.37× / 12.37× | 6.81× / 12.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 45.88× / 86.37× | 31.20× / 88.77× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.32× / 42.32× | 7.64× / 30.86× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 6.70× / 41.14× | 6.72× / 32.52× | Strings and non-nil string pointers. See the Velo contract. |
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
| ulid | ulid | Supported subset | 10 / 0 | 0 | 5.84× / 14.73× | 6.53× / 15.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 23 / 46 | 0 | 14.85× / 41.10× | 16.68× / 36.00× | Supported scalar slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 5.43× / 34.45× | 6.37× / 33.16× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 | 0 | 1.43× / 2.65× | 1.45× / 2.75× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 | 0 | 1.30× / 2.74× | 1.35× / 2.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | uuid | Supported subset | 9 / 3 | 0 | 7.41× / 36.43× | 7.16× / 35.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 | 0 | 7.12× / 19.62× | 8.19× / 22.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 | 0 | 6.86× / 24.58× | 7.93× / 21.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.41× / 28.71× | 9.92× / 23.03× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.30× / 25.53× | 11.74× / 25.60× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 | 0 | 6.68× / 13.69× | 6.58× / 16.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 | 0 | 6.70× / 14.83× | 6.68× / 13.90× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 | 0 | 7.77× / 34.56× | 7.06× / 26.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **97.78%** of runtime statements. The union with the new upstream and core tests covers **97.90%** (1 additional statements out of 856). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/json/invalid/AllIssues | 750.10 | 1.45× | 10 | True |
| Rules/https_url/valid/AllIssues | 260.40 | 2.48× | 1 | False |
| Rules/url/valid/AllIssues | 255.30 | 1.35× | 1 | True |
| Rules/uri/valid/AllIssues | 231.70 | 1.45× | 1 | True |
| Rules/https_url/invalid/AllIssues | 193.00 | 3.24× | 1 | False |
| Rules/url/invalid/AllIssues | 152.10 | 2.91× | 0 | False |
| Rules/uri/invalid/AllIssues | 150.40 | 2.75× | 2 | False |
| Rules/json/valid/AllIssues | 105.80 | 1.64× | 1 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 195.00 | 9.88× | 1 | False |
| TestKeys/invalid/AllIssues | 184.50 | 17.39× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.00 | 9.62× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 130.20 | 32.96× | 3 | False |
| TestMapDiveValidation/invalid/AllIssues | 120.50 | 14.14× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 119.90 | 12.67× | 1 | False |
| TestKeys/valid/AllIssues | 104.20 | 15.79× | 0 | False |
| TestMapStructNamespace/invalid/AllIssues | 100.10 | 13.12× | 1 | False |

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
  --history docs/upstream-matrix.md \
  --current-label 'Format rules' \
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
| TestDataURIValidation | 0 | 0 | 0 | 0 | 11 |
| TestMultibyteValidation | 0 | 0 | 0 | 0 | 10 |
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
| TestIsNeFieldValidation | 9 | 6 | 5 | 1 | 10 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 9 | 6 | 5 | 1 | 11 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsEqIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 12 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 12 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 7 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 11 |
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
| TestAlphaSpace | 0 | 0 | 0 | 0 | 5 |
| TestAlphaNumericSpace | 0 | 0 | 0 | 0 | 14 |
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
| TestJWTValidation | 0 | 0 | 0 | 0 | 6 |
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
| TestRequiredIfWithNilBytesSlice | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 5 | 10 | 0 | 0 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
