# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **3404 cases across 176 upstream tag names** from 236 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1727 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 416 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 894 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 367 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 232 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 163 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3382 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| Cross-struct sibling checks | 29 | 21 | 8 | 8 | 13 |
| validateFn | 22 | 10 | 10 | 12 | 1 |
| bcp47_language_tag | 9 | 9 | 0 | 0 | 1 |
| mimetype | 9 | 9 | 0 | 0 | 1 |
| Additional map key types | 9 | 3 | 3 | 6 | 1 |
| dir | 6 | 6 | 0 | 0 | 1 |
| image | 6 | 6 | 0 | 0 | 1 |
| dirpath | 5 | 5 | 0 | 0 | 1 |
| filepath | 5 | 5 | 0 | 0 | 1 |
| uds_exists | 5 | 5 | 0 | 0 | 1 |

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
| dive/invalid | 32.73 | 902.30 | 27.57× | 1 / 19 |
| dive/valid | 4.72 | 570.40 | 120.75× | 0 / 11 |
| empty | 2.70 | 53.95 | 19.96× | 0 / 0 |
| integer_bounds/high | 4.01 | 498.90 | 124.41× | 0 / 8 |
| integer_bounds/low | 3.82 | 493.90 | 129.36× | 0 / 8 |
| integer_bounds/valid | 3.05 | 154.20 | 50.62× | 0 / 1 |
| length/invalid | 5.12 | 447.20 | 87.36× | 0 / 8 |
| length/valid | 8.83 | 138.30 | 15.67× | 0 / 1 |
| multiple_rules/valid | 6.41 | 219.90 | 34.29× | 0 / 1 |
| nested/invalid | 6.00 | 1405.00 | 234.09× | 0 / 21 |
| nested/nil | 4.30 | 414.10 | 96.35× | 0 / 6 |
| nested/valid | 3.26 | 571.30 | 175.08× | 0 / 8 |
| required_pointers/nil | 5.40 | 1006.00 | 186.26× | 0 / 16 |
| required_pointers/zero | 3.02 | 310.40 | 102.68× | 0 / 6 |
| required_slice/nil | 3.72 | 441.60 | 118.84× | 0 / 8 |
| required_slice/valid | 2.52 | 149.40 | 59.19× | 0 / 1 |
| required_values/invalid | 5.26 | 1283.00 | 244.06× | 0 / 22 |
| required_values/valid | 3.13 | 247.30 | 79.01× | 0 / 3 |
| siblings/invalid | 3.74 | 500.90 | 133.79× | 0 / 11 |
| siblings/valid | 3.25 | 251.80 | 77.38× | 0 / 4 |
| slice_bounds/empty | 3.63 | 452.60 | 124.61× | 0 / 8 |
| slice_bounds/long | 3.37 | 530.40 | 157.34× | 0 / 8 |
| slice_bounds/valid | 3.74 | 193.50 | 51.71× | 0 / 1 |
| string_bounds/empty | 5.74 | 495.20 | 86.32× | 0 / 8 |
| string_bounds/long | 9.80 | 669.40 | 68.33× | 0 / 8 |
| string_bounds/valid | 7.86 | 170.60 | 21.70× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.41 | 674.40 | 71.64× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 9.14 | 565.90 | 61.90× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 8.52 | 211.80 | 24.87× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 6.85 | 197.40 | 28.83× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 116.40 | 4050.00 | 34.79× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 7.37 | 2738.00 | 371.51× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 46.43 | 1531.00 | 32.97× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.45 | 966.00 | 129.59× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 9.51 | 629.00 | 66.14× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.78 | 368.00 | 54.27× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.80 | 105.30 | 11.96× | 0 / 1 |
| TestBoolEqual/valid/Check | 7.06 | 99.38 | 14.08× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 12.49 | 607.30 | 48.62× | 0 / 12 |
| TestChangeTag/invalid/Check | 9.24 | 425.70 | 46.09× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 10.29 | 144.10 | 14.00× | 0 / 1 |
| TestChangeTag/valid/Check | 8.96 | 129.80 | 14.49× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 18.09 | 1013.00 | 56.00× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 12.20 | 805.50 | 66.02× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 38.24 | 758.70 | 19.84× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 35.06 | 505.20 | 14.41× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 21.77 | 250.80 | 11.52× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 20.09 | 247.70 | 12.33× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 12.01 | 805.60 | 67.08× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 10.67 | 546.10 | 51.18× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 12.59 | 226.00 | 17.95× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 10.80 | 221.90 | 20.55× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 12.36 | 726.20 | 58.75× | 0 / 14 |
| TestContainsValidation/invalid/Check | 11.37 | 531.50 | 46.75× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 13.46 | 221.50 | 16.46× | 0 / 3 |
| TestContainsValidation/valid/Check | 11.94 | 220.90 | 18.50× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 10.94 | 1097.00 | 100.27× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.27 | 797.20 | 85.97× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 11.40 | 432.40 | 37.93× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 8.83 | 435.00 | 49.27× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 13.70 | 2661.00 | 194.23× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 8.98 | 2228.00 | 248.08× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 12.04 | 1231.00 | 102.24× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 9.21 | 1260.00 | 136.78× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 15.97 | 3805.00 | 238.26× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 8.60 | 2756.00 | 320.32× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 11.58 | 1354.00 | 116.93× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 9.28 | 1384.00 | 149.14× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 13.26 | 2696.00 | 203.32× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 8.42 | 1879.00 | 223.08× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 10.93 | 1270.00 | 116.19× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 8.87 | 1297.00 | 146.26× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 16.37 | 3435.00 | 209.84× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 9.16 | 2679.00 | 292.60× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 12.29 | 1515.00 | 123.27× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 10.39 | 1402.00 | 134.94× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.33 | 1126.00 | 99.38× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 8.75 | 800.00 | 91.40× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 10.76 | 461.40 | 42.88× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 8.06 | 437.50 | 54.28× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 12.80 | 2097.00 | 163.83× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.14 | 1223.00 | 171.17× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.19 | 95.75 | 11.70× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 6.81 | 87.02 | 12.77× | 0 / 0 |
| TestDurationType/valid/AllIssues | 10.19 | 174.20 | 17.10× | 0 / 1 |
| TestDurationType/valid/Check | 8.10 | 155.50 | 19.20× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 10.41 | 711.90 | 68.39× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 8.16 | 537.50 | 65.85× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 8.77 | 205.30 | 23.41× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 7.33 | 207.60 | 28.33× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 10.16 | 704.80 | 69.37× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 8.62 | 486.90 | 56.49× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 8.54 | 214.90 | 25.15× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.92 | 227.20 | 28.70× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 10.64 | 1119.00 | 105.17× | 0 / 16 |
| TestExcludedIf/invalid/Check | 7.83 | 849.50 | 108.44× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 9.25 | 443.20 | 47.92× | 0 / 5 |
| TestExcludedIf/valid/Check | 8.14 | 464.60 | 57.09× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 10.92 | 988.60 | 90.53× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.79 | 718.70 | 92.20× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 9.34 | 397.40 | 42.53× | 0 / 4 |
| TestExcludedUnless/valid/Check | 8.01 | 416.30 | 51.97× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 15.55 | 5653.00 | 363.54× | 0 / 64 |
| TestExcludedWith/invalid/Check | 7.12 | 5458.00 | 766.57× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 10.63 | 3461.00 | 325.59× | 0 / 30 |
| TestExcludedWith/valid/Check | 7.35 | 3362.00 | 457.23× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 15.34 | 7036.00 | 458.67× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.81 | 7480.00 | 957.99× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 9.61 | 3218.00 | 334.79× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 7.07 | 3382.00 | 478.56× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 15.95 | 5757.00 | 360.94× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.42 | 5631.00 | 759.41× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 10.12 | 3046.00 | 300.99× | 0 / 29 |
| TestExcludedWithout/valid/Check | 7.27 | 2944.00 | 405.06× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 18.62 | 7690.00 | 413.00× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.09 | 6572.00 | 926.42× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.13 | 3281.00 | 359.36× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 7.10 | 3258.00 | 458.74× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 24.94 | 750.50 | 30.09× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 19.68 | 515.70 | 26.20× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 35.55 | 238.20 | 6.70× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 36.72 | 226.10 | 6.16× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 13.27 | 770.80 | 58.09× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 11.86 | 514.10 | 43.35× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 11.87 | 210.00 | 17.69× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 11.10 | 206.20 | 18.58× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 13.55 | 807.10 | 59.56× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 10.85 | 538.10 | 49.59× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 11.93 | 191.80 | 16.08× | 0 / 3 |
| TestExcludesValidation/valid/Check | 10.54 | 224.80 | 21.33× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 9.17 | 638.00 | 69.58× | 0 / 10 |
| TestExistsValidation/invalid/Check | 6.73 | 327.30 | 48.60× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 9.45 | 111.50 | 11.80× | 0 / 2 |
| TestExistsValidation/valid/Check | 6.86 | 108.90 | 15.87× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 12.98 | 942.10 | 72.58× | 0 / 15 |
| TestFieldContains/invalid/Check | 11.48 | 690.50 | 60.15× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 12.64 | 362.70 | 28.69× | 0 / 4 |
| TestFieldContains/valid/Check | 10.62 | 325.40 | 30.64× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 12.60 | 957.50 | 75.99× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 13.11 | 622.70 | 47.50× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 12.32 | 333.40 | 27.06× | 0 / 4 |
| TestFieldExcludes/valid/Check | 11.22 | 332.60 | 29.64× | 0 / 4 |
| TestGtField/invalid/AllIssues | 22.55 | 1039.00 | 46.08× | 0 / 16 |
| TestGtField/invalid/Check | 20.84 | 735.20 | 35.28× | 0 / 11 |
| TestGtField/valid/AllIssues | 20.77 | 401.30 | 19.32× | 0 / 4 |
| TestGtField/valid/Check | 18.26 | 397.00 | 21.74× | 0 / 4 |
| TestGteField/invalid/AllIssues | 25.52 | 1063.00 | 41.65× | 0 / 16 |
| TestGteField/invalid/Check | 24.05 | 714.70 | 29.72× | 0 / 11 |
| TestGteField/valid/AllIssues | 20.37 | 402.90 | 19.78× | 0 / 4 |
| TestGteField/valid/Check | 20.13 | 410.10 | 20.37× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 85.12 | 2938.00 | 34.52× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 7.73 | 1933.00 | 250.16× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 10.51 | 244.90 | 23.30× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 8.32 | 221.40 | 26.60× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 14.39 | 938.20 | 65.20× | 0 / 13 |
| TestIsDefault/invalid/Check | 8.81 | 527.80 | 59.88× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 10.87 | 212.50 | 19.55× | 0 / 1 |
| TestIsDefault/valid/Check | 10.04 | 230.40 | 22.95× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 10.51 | 1012.00 | 96.29× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.32 | 695.00 | 83.48× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.97 | 345.40 | 34.65× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.39 | 341.00 | 40.62× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 9.13 | 705.00 | 77.22× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 6.91 | 460.30 | 66.60× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 8.45 | 123.40 | 14.61× | 0 / 1 |
| TestIsEqValidation/valid/Check | 5.99 | 116.30 | 19.40× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 21.21 | 741.30 | 34.95× | 0 / 12 |
| TestIsGt/invalid/Check | 19.21 | 501.60 | 26.11× | 0 / 7 |
| TestIsGt/valid/AllIssues | 19.26 | 165.20 | 8.58× | 0 / 1 |
| TestIsGt/valid/Check | 17.38 | 173.80 | 10.00× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 24.44 | 718.10 | 29.38× | 0 / 12 |
| TestIsGte/invalid/Check | 23.07 | 468.80 | 20.32× | 0 / 7 |
| TestIsGte/valid/AllIssues | 15.81 | 169.20 | 10.70× | 0 / 1 |
| TestIsGte/valid/Check | 13.60 | 165.70 | 12.18× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 19.97 | 775.60 | 38.84× | 0 / 12 |
| TestIsLt/invalid/Check | 20.03 | 501.20 | 25.02× | 0 / 7 |
| TestIsLt/valid/AllIssues | 19.06 | 168.70 | 8.85× | 0 / 1 |
| TestIsLt/valid/Check | 19.38 | 177.50 | 9.16× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 22.55 | 808.40 | 35.85× | 0 / 12 |
| TestIsLte/invalid/Check | 23.90 | 541.90 | 22.67× | 0 / 7 |
| TestIsLte/valid/AllIssues | 16.22 | 159.80 | 9.85× | 0 / 1 |
| TestIsLte/valid/Check | 15.74 | 159.60 | 10.14× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 10.28 | 876.10 | 85.22× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.50 | 666.80 | 78.45× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 9.37 | 292.50 | 31.22× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 8.43 | 308.80 | 36.62× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.10 | 719.30 | 71.22× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 6.89 | 417.30 | 60.58× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 8.79 | 132.70 | 15.10× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.46 | 144.50 | 19.38× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 68.63 | 1115.00 | 16.25× | 0 / 15 |
| TestKeyOrs/invalid/Check | 23.38 | 1136.00 | 48.59× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 44.92 | 625.20 | 13.92× | 0 / 8 |
| TestKeyOrs/valid/Check | 45.41 | 648.10 | 14.27× | 0 / 8 |
| TestKeys/invalid/AllIssues | 204.40 | 3166.00 | 15.49× | 1 / 38 |
| TestKeys/invalid/Check | 30.10 | 2708.00 | 89.97× | 0 / 37 |
| TestKeys/valid/AllIssues | 114.30 | 1768.00 | 15.47× | 0 / 22 |
| TestKeys/valid/Check | 120.70 | 1710.00 | 14.17× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 10.73 | 726.60 | 67.72× | 0 / 12 |
| TestLenValidation/invalid/Check | 7.71 | 458.30 | 59.41× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 11.43 | 141.10 | 12.34× | 0 / 1 |
| TestLenValidation/valid/Check | 8.02 | 133.40 | 16.63× | 0 / 1 |
| TestLookup/valid/AllIssues | 10.35 | 635.00 | 61.35× | 0 / 8 |
| TestLookup/valid/Check | 8.16 | 622.20 | 76.23× | 0 / 8 |
| TestLtField/invalid/AllIssues | 22.54 | 1025.00 | 45.47× | 0 / 16 |
| TestLtField/invalid/Check | 14.09 | 842.00 | 59.76× | 0 / 11 |
| TestLtField/valid/AllIssues | 24.16 | 420.70 | 17.41× | 0 / 4 |
| TestLtField/valid/Check | 22.13 | 411.40 | 18.59× | 0 / 4 |
| TestLteField/invalid/AllIssues | 28.29 | 1124.00 | 39.73× | 0 / 16 |
| TestLteField/invalid/Check | 16.03 | 801.60 | 50.01× | 0 / 11 |
| TestLteField/valid/AllIssues | 21.59 | 412.00 | 19.08× | 0 / 4 |
| TestLteField/valid/Check | 20.15 | 474.40 | 23.54× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 128.80 | 1652.00 | 12.83× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 48.12 | 1873.00 | 38.92× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 71.89 | 1635.00 | 22.74× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 55.43 | 1697.00 | 30.62× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 46.81 | 528.50 | 11.29× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 45.28 | 547.60 | 12.09× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 94.96 | 1000.00 | 10.53× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 42.84 | 919.70 | 21.47× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 45.50 | 586.20 | 12.88× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 46.87 | 508.80 | 10.86× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.10 | 159.00 | 14.32× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 14.59 | 179.60 | 12.31× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 143.20 | 1506.00 | 10.52× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 45.49 | 1230.00 | 27.04× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 82.45 | 1017.00 | 12.33× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 89.95 | 1018.00 | 11.32× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 56.67 | 934.20 | 16.48× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 41.93 | 766.70 | 18.29× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 56.53 | 486.50 | 8.61× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 49.84 | 563.30 | 11.30× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 98.32 | 1074.00 | 10.92× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 41.47 | 1094.00 | 26.38× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 52.99 | 592.40 | 11.18× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 53.37 | 605.80 | 11.35× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 45.15 | 473.80 | 10.49× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 48.68 | 493.10 | 10.13× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 87.48 | 915.30 | 10.46× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 42.62 | 833.10 | 19.55× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 55.53 | 585.10 | 10.54× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 49.67 | 554.00 | 11.15× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 105.20 | 1026.00 | 9.75× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 48.16 | 927.40 | 19.26× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 103.40 | 1017.00 | 9.84× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 50.96 | 1009.00 | 19.80× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 52.18 | 636.90 | 12.21× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 49.61 | 634.00 | 12.78× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 102.90 | 1573.00 | 15.29× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 44.74 | 1436.00 | 32.10× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 91.11 | 889.60 | 9.76× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 40.39 | 902.70 | 22.35× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 117.30 | 1577.00 | 13.44× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 55.86 | 1492.00 | 26.71× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 97.17 | 919.70 | 9.46× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 47.40 | 922.30 | 19.46× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.82 | 841.80 | 85.69× | 0 / 12 |
| TestMaxValidation/invalid/Check | 8.28 | 482.20 | 58.23× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 8.23 | 119.90 | 14.56× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.16 | 132.00 | 18.43× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 8.71 | 608.80 | 69.87× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 5.90 | 358.30 | 60.74× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 9.76 | 163.60 | 16.76× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 5.50 | 172.30 | 31.31× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.38 | 627.00 | 66.85× | 0 / 12 |
| TestMinValidation/invalid/Check | 8.62 | 376.00 | 43.62× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 10.44 | 122.90 | 11.77× | 0 / 1 |
| TestMinValidation/valid/Check | 8.13 | 128.60 | 15.81× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 76.28 | 1603.00 | 21.01× | 1 / 27 |
| TestNameNamespace/invalid/Check | 7.91 | 1025.00 | 129.60× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 15.45 | 993.70 | 64.32× | 0 / 12 |
| TestNameNamespace/valid/Check | 9.08 | 914.60 | 100.70× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 11.85 | 858.50 | 72.45× | 0 / 14 |
| TestNestedStructValidation/invalid/Check | 9.84 | 728.30 | 74.01× | 0 / 9 |
| TestNestedStructValidation/valid/AllIssues | 12.55 | 362.20 | 28.86× | 0 / 3 |
| TestNestedStructValidation/valid/Check | 9.04 | 315.90 | 34.93× | 0 / 3 |
| TestNilStructPointerValidation/invalid/AllIssues | 11.17 | 568.40 | 50.89× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 7.71 | 350.60 | 45.49× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 9.20 | 192.10 | 20.88× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 7.96 | 171.40 | 21.55× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 13.91 | 672.50 | 48.35× | 0 / 14 |
| TestOmitZero/invalid/Check | 12.19 | 535.90 | 43.96× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 27.98 | 228.80 | 8.18× | 0 / 1 |
| TestOmitZero/valid/Check | 26.16 | 206.40 | 7.89× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 10.72 | 452.70 | 42.23× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 8.08 | 377.80 | 46.78× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 9.77 | 118.00 | 12.08× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 7.77 | 108.90 | 14.01× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.72 | 667.60 | 62.28× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 8.70 | 488.10 | 56.14× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 8.88 | 158.60 | 17.86× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 7.46 | 150.90 | 20.24× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 12.49 | 754.50 | 60.41× | 0 / 13 |
| TestOrTag/invalid/Check | 10.45 | 512.70 | 49.06× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 11.22 | 707.50 | 63.06× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.81 | 431.10 | 55.18× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 8.42 | 85.50 | 10.15× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 7.08 | 73.99 | 10.45× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 9.83 | 183.50 | 18.66× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.76 | 164.40 | 21.19× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 11.71 | 3790.00 | 323.65× | 0 / 31 |
| TestRequiredIf/valid/Check | 11.34 | 4070.00 | 358.91× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 11.12 | 1092.00 | 98.20× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.98 | 898.70 | 112.56× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 11.53 | 1261.00 | 109.37× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 8.64 | 963.20 | 111.52× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 10.60 | 715.10 | 67.46× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 8.75 | 701.80 | 80.22× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 12.88 | 968.40 | 75.19× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 9.29 | 843.40 | 90.75× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 10.37 | 506.80 | 48.87× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 8.63 | 470.80 | 54.56× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 11.73 | 1139.00 | 97.10× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 7.73 | 963.80 | 124.63× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 9.70 | 596.30 | 61.48× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 8.30 | 626.50 | 75.45× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 11.19 | 639.30 | 57.13× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 8.32 | 401.10 | 48.22× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 10.23 | 133.10 | 13.01× | 0 / 1 |
| TestRequiredPtr/valid/Check | 9.27 | 128.30 | 13.85× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 11.54 | 1309.00 | 113.43× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 8.51 | 1010.00 | 118.70× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 10.62 | 1631.00 | 153.58× | 0 / 14 |
| TestRequiredUnless/valid/Check | 9.74 | 1668.00 | 171.31× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 10.16 | 3246.00 | 319.49× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 8.51 | 3492.00 | 410.34× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 13.88 | 3256.00 | 234.58× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 9.25 | 2564.00 | 277.10× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 13.07 | 1231.00 | 94.19× | 0 / 11 |
| TestRequiredWithout/valid/Check | 10.53 | 1055.00 | 100.19× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 11.40 | 515.00 | 45.18× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 8.64 | 546.70 | 63.26× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 9.43 | 511.10 | 54.20× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 8.74 | 502.80 | 57.50× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.64 | 1150.00 | 119.23× | 0 / 15 |
| TestSkipUnless/invalid/Check | 8.24 | 924.20 | 112.16× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 10.30 | 4219.00 | 409.61× | 0 / 33 |
| TestSkipUnless/valid/Check | 10.56 | 4738.00 | 448.67× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 11.38 | 730.80 | 64.22× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 8.44 | 470.10 | 55.73× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 9.41 | 245.00 | 26.05× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 7.32 | 221.90 | 30.33× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 9.72 | 766.70 | 78.84× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 7.26 | 448.30 | 61.73× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 9.77 | 213.00 | 21.79× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 8.39 | 213.40 | 25.42× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 13.83 | 3457.00 | 249.96× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 7.30 | 2092.00 | 286.65× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 10.24 | 526.40 | 51.41× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 7.73 | 564.80 | 73.10× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 17.38 | 6019.00 | 346.32× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 7.98 | 3446.00 | 431.83× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 10.96 | 642.40 | 58.61× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 8.09 | 683.40 | 84.45× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 15.41 | 3859.00 | 250.42× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 7.12 | 2414.00 | 339.04× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 9.82 | 578.50 | 58.91× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 7.74 | 605.20 | 78.22× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 17.31 | 3700.00 | 213.75× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 6.88 | 1978.00 | 287.33× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 9.15 | 485.80 | 53.12× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 7.96 | 408.80 | 51.37× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 194.10 | 2075.00 | 10.69× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 80.76 | 2021.00 | 25.02× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 87.29 | 1511.00 | 17.31× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 97.48 | 1570.00 | 16.11× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 9.05 | 739.90 | 81.72× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.70 | 447.90 | 58.18× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 11.63 | 700.20 | 60.21× | 0 / 12 |
| TestTranslations/invalid/Check | 9.83 | 461.50 | 46.94× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 12.37 | 934.70 | 75.56× | 0 / 12 |
| TestValuerInterface/invalid/Check | 7.47 | 540.60 | 72.39× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 9.17 | 343.10 | 37.43× | 0 / 3 |
| TestValuerInterface/valid/Check | 7.82 | 319.20 | 40.82× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 25.79 | 852.60 | 33.06× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 26.38 | 566.30 | 21.47× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 50.86 | 398.00 | 7.83× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 50.84 | 363.80 | 7.16× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 11.47 | 688.40 | 60.02× | 0 / 12 |
| Test_port_validator/invalid/Check | 7.93 | 440.30 | 55.49× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 11.17 | 119.90 | 10.73× | 0 / 1 |
| Test_port_validator/valid/Check | 8.71 | 110.20 | 12.65× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 9.80 | 350.80 | 35.78× | 0 / 3 |
| eq/invalid/Check | 8.72 | 343.60 | 39.42× | 0 / 3 |
| eq/valid/AllIssues | 9.51 | 86.07 | 9.05× | 0 / 0 |
| eq/valid/Check | 8.31 | 80.71 | 9.71× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 10.44 | 348.40 | 33.37× | 0 / 3 |
| eqcsfield/invalid/Check | 7.36 | 311.60 | 42.35× | 0 / 3 |
| eqcsfield/valid/AllIssues | 9.88 | 78.55 | 7.95× | 0 / 0 |
| eqcsfield/valid/Check | 7.65 | 66.55 | 8.70× | 0 / 0 |
| eqfield/invalid/AllIssues | 10.74 | 341.20 | 31.77× | 0 / 3 |
| eqfield/invalid/Check | 7.79 | 300.20 | 38.52× | 0 / 3 |
| eqfield/valid/AllIssues | 9.51 | 82.11 | 8.63× | 0 / 0 |
| eqfield/valid/Check | 7.26 | 72.66 | 10.00× | 0 / 0 |
| gt/invalid/AllIssues | 11.15 | 366.20 | 32.84× | 0 / 3 |
| gt/invalid/Check | 6.95 | 316.40 | 45.55× | 0 / 3 |
| gt/valid/AllIssues | 8.81 | 78.84 | 8.94× | 0 / 0 |
| gt/valid/Check | 8.14 | 79.41 | 9.76× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 9.97 | 327.60 | 32.86× | 0 / 3 |
| gtcsfield/invalid/Check | 7.44 | 310.60 | 41.74× | 0 / 3 |
| gtcsfield/valid/AllIssues | 8.00 | 80.92 | 10.11× | 0 / 0 |
| gtcsfield/valid/Check | 8.28 | 71.48 | 8.63× | 0 / 0 |
| gte/invalid/AllIssues | 9.43 | 346.30 | 36.72× | 0 / 3 |
| gte/invalid/Check | 7.63 | 311.70 | 40.85× | 0 / 3 |
| gte/valid/AllIssues | 9.34 | 101.00 | 10.81× | 0 / 0 |
| gte/valid/Check | 6.55 | 86.88 | 13.27× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 9.52 | 334.90 | 35.18× | 0 / 3 |
| gtecsfield/invalid/Check | 8.42 | 296.00 | 35.14× | 0 / 3 |
| gtecsfield/valid/AllIssues | 9.41 | 79.81 | 8.48× | 0 / 0 |
| gtecsfield/valid/Check | 7.68 | 67.51 | 8.78× | 0 / 0 |
| gtefield/invalid/AllIssues | 10.93 | 343.30 | 31.41× | 0 / 3 |
| gtefield/invalid/Check | 8.67 | 294.40 | 33.94× | 0 / 3 |
| gtefield/valid/AllIssues | 9.67 | 80.06 | 8.28× | 0 / 0 |
| gtefield/valid/Check | 7.31 | 68.32 | 9.35× | 0 / 0 |
| gtfield/invalid/AllIssues | 11.34 | 373.40 | 32.93× | 0 / 3 |
| gtfield/invalid/Check | 7.10 | 313.30 | 44.12× | 0 / 3 |
| gtfield/valid/AllIssues | 9.86 | 82.13 | 8.33× | 0 / 0 |
| gtfield/valid/Check | 6.88 | 69.78 | 10.14× | 0 / 0 |
| len/invalid/AllIssues | 10.82 | 346.20 | 32.00× | 0 / 3 |
| len/invalid/Check | 8.32 | 317.20 | 38.12× | 0 / 3 |
| len/valid/AllIssues | 10.86 | 80.85 | 7.44× | 0 / 0 |
| len/valid/Check | 8.16 | 88.36 | 10.82× | 0 / 0 |
| lt/invalid/AllIssues | 10.68 | 335.90 | 31.45× | 0 / 3 |
| lt/invalid/Check | 8.53 | 300.60 | 35.25× | 0 / 3 |
| lt/valid/AllIssues | 9.41 | 100.00 | 10.62× | 0 / 0 |
| lt/valid/Check | 8.06 | 99.14 | 12.29× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 11.46 | 340.10 | 29.68× | 0 / 3 |
| ltcsfield/invalid/Check | 9.91 | 334.00 | 33.71× | 0 / 3 |
| ltcsfield/valid/AllIssues | 8.95 | 79.99 | 8.93× | 0 / 0 |
| ltcsfield/valid/Check | 7.54 | 70.67 | 9.38× | 0 / 0 |
| lte/invalid/AllIssues | 10.33 | 327.20 | 31.67× | 0 / 3 |
| lte/invalid/Check | 7.43 | 319.50 | 43.00× | 0 / 3 |
| lte/valid/AllIssues | 9.28 | 97.44 | 10.50× | 0 / 0 |
| lte/valid/Check | 7.37 | 93.08 | 12.62× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 9.91 | 330.00 | 33.28× | 0 / 3 |
| ltecsfield/invalid/Check | 8.09 | 287.10 | 35.50× | 0 / 3 |
| ltecsfield/valid/AllIssues | 10.45 | 75.07 | 7.18× | 0 / 0 |
| ltecsfield/valid/Check | 8.86 | 77.00 | 8.69× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.64 | 326.40 | 30.68× | 0 / 3 |
| ltefield/invalid/Check | 8.53 | 304.00 | 35.64× | 0 / 3 |
| ltefield/valid/AllIssues | 9.89 | 74.48 | 7.53× | 0 / 0 |
| ltefield/valid/Check | 7.22 | 72.16 | 9.99× | 0 / 0 |
| ltfield/invalid/AllIssues | 10.84 | 323.30 | 29.82× | 0 / 3 |
| ltfield/invalid/Check | 7.13 | 282.30 | 39.58× | 0 / 3 |
| ltfield/valid/AllIssues | 10.01 | 73.48 | 7.34× | 0 / 0 |
| ltfield/valid/Check | 7.13 | 73.94 | 10.36× | 0 / 0 |
| max/invalid/AllIssues | 12.10 | 351.00 | 29.01× | 0 / 3 |
| max/invalid/Check | 7.88 | 328.50 | 41.69× | 0 / 3 |
| max/valid/AllIssues | 9.49 | 104.00 | 10.96× | 0 / 0 |
| max/valid/Check | 7.00 | 97.32 | 13.90× | 0 / 0 |
| min/invalid/AllIssues | 11.37 | 332.00 | 29.20× | 0 / 3 |
| min/invalid/Check | 8.51 | 326.10 | 38.34× | 0 / 3 |
| min/valid/AllIssues | 10.26 | 104.10 | 10.15× | 0 / 0 |
| min/valid/Check | 7.16 | 98.82 | 13.79× | 0 / 0 |
| ne/invalid/AllIssues | 11.09 | 318.60 | 28.73× | 0 / 3 |
| ne/invalid/Check | 8.64 | 296.10 | 34.27× | 0 / 3 |
| ne/valid/AllIssues | 10.74 | 89.65 | 8.35× | 0 / 0 |
| ne/valid/Check | 7.78 | 74.96 | 9.63× | 0 / 0 |
| necsfield/invalid/AllIssues | 9.91 | 323.00 | 32.58× | 0 / 3 |
| necsfield/invalid/Check | 8.24 | 305.60 | 37.09× | 0 / 3 |
| necsfield/valid/AllIssues | 9.12 | 74.54 | 8.17× | 0 / 0 |
| necsfield/valid/Check | 7.63 | 74.53 | 9.77× | 0 / 0 |
| nefield/invalid/AllIssues | 11.75 | 334.30 | 28.45× | 0 / 3 |
| nefield/invalid/Check | 8.08 | 306.70 | 37.94× | 0 / 3 |
| nefield/valid/AllIssues | 10.44 | 79.85 | 7.65× | 0 / 0 |
| nefield/valid/Check | 8.36 | 80.06 | 9.58× | 0 / 0 |
| omitempty/valid/AllIssues | 11.12 | 68.55 | 6.16× | 0 / 0 |
| omitempty/valid/Check | 8.84 | 69.97 | 7.91× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 11.28 | 839.90 | 74.46× | 0 / 13 |
| eqcsfield/invalid/Check | 9.76 | 605.80 | 62.08× | 0 / 10 |
| eqcsfield/valid/AllIssues | 8.75 | 304.20 | 34.78× | 0 / 4 |
| eqcsfield/valid/Check | 7.59 | 327.80 | 43.20× | 0 / 4 |
| excluded_if/invalid/AllIssues | 11.14 | 899.40 | 80.74× | 0 / 12 |
| excluded_if/invalid/Check | 8.37 | 673.70 | 80.45× | 0 / 9 |
| excluded_if/valid/AllIssues | 9.79 | 390.60 | 39.90× | 0 / 3 |
| excluded_if/valid/Check | 7.84 | 373.20 | 47.58× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 11.42 | 870.00 | 76.18× | 0 / 12 |
| excluded_unless/invalid/Check | 9.27 | 618.60 | 66.71× | 0 / 9 |
| excluded_unless/valid/AllIssues | 10.43 | 375.70 | 36.02× | 0 / 3 |
| excluded_unless/valid/Check | 9.87 | 324.70 | 32.91× | 0 / 3 |
| excluded_with/invalid/AllIssues | 10.38 | 903.10 | 87.00× | 0 / 12 |
| excluded_with/invalid/Check | 8.48 | 706.00 | 83.25× | 0 / 9 |
| excluded_with/valid/AllIssues | 9.53 | 368.40 | 38.65× | 0 / 3 |
| excluded_with/valid/Check | 8.38 | 359.90 | 42.95× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 11.03 | 1010.00 | 91.57× | 0 / 14 |
| excluded_with_all/invalid/Check | 8.25 | 775.10 | 93.92× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 9.64 | 431.10 | 44.72× | 0 / 4 |
| excluded_with_all/valid/Check | 7.81 | 444.70 | 56.97× | 0 / 4 |
| excluded_without/invalid/AllIssues | 10.85 | 764.40 | 70.45× | 0 / 12 |
| excluded_without/invalid/Check | 8.35 | 630.90 | 75.58× | 0 / 9 |
| excluded_without/valid/AllIssues | 9.91 | 421.20 | 42.51× | 0 / 3 |
| excluded_without/valid/Check | 8.47 | 360.50 | 42.57× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 11.47 | 946.10 | 82.48× | 0 / 13 |
| excluded_without_all/invalid/Check | 8.91 | 760.90 | 85.40× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 10.22 | 427.80 | 41.86× | 0 / 3 |
| excluded_without_all/valid/Check | 8.12 | 403.90 | 49.71× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 11.12 | 826.90 | 74.36× | 0 / 13 |
| gtcsfield/invalid/Check | 8.03 | 599.50 | 74.68× | 0 / 10 |
| gtcsfield/valid/AllIssues | 10.21 | 371.50 | 36.39× | 0 / 4 |
| gtcsfield/valid/Check | 8.99 | 368.80 | 41.01× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 11.73 | 836.20 | 71.29× | 0 / 13 |
| gtecsfield/invalid/Check | 8.00 | 668.70 | 83.60× | 0 / 10 |
| gtecsfield/valid/AllIssues | 9.93 | 415.40 | 41.82× | 0 / 4 |
| gtecsfield/valid/Check | 8.95 | 402.50 | 44.97× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 11.08 | 838.90 | 75.71× | 0 / 13 |
| ltcsfield/invalid/Check | 8.76 | 621.40 | 70.96× | 0 / 10 |
| ltcsfield/valid/AllIssues | 9.96 | 359.60 | 36.10× | 0 / 4 |
| ltcsfield/valid/Check | 8.67 | 345.30 | 39.84× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 11.06 | 803.70 | 72.67× | 0 / 13 |
| ltecsfield/invalid/Check | 7.92 | 649.40 | 82.04× | 0 / 10 |
| ltecsfield/valid/AllIssues | 9.44 | 380.90 | 40.35× | 0 / 4 |
| ltecsfield/valid/Check | 8.61 | 381.20 | 44.26× | 0 / 4 |
| necsfield/invalid/AllIssues | 9.63 | 757.00 | 78.57× | 0 / 13 |
| necsfield/invalid/Check | 8.85 | 562.90 | 63.58× | 0 / 10 |
| necsfield/valid/AllIssues | 8.04 | 319.20 | 39.69× | 0 / 4 |
| necsfield/valid/Check | 8.05 | 310.30 | 38.53× | 0 / 4 |
| omitempty/valid/AllIssues | 9.28 | 124.60 | 13.42× | 0 / 1 |
| omitempty/valid/Check | 7.80 | 114.80 | 14.72× | 0 / 1 |
| required_if/invalid/AllIssues | 9.41 | 784.00 | 83.33× | 0 / 12 |
| required_if/invalid/Check | 7.43 | 665.90 | 89.56× | 0 / 9 |
| required_if/valid/AllIssues | 10.54 | 384.00 | 36.43× | 0 / 2 |
| required_if/valid/Check | 6.41 | 335.90 | 52.44× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.23 | 833.90 | 81.52× | 0 / 12 |
| required_unless/invalid/Check | 8.35 | 657.90 | 78.78× | 0 / 9 |
| required_unless/valid/AllIssues | 10.34 | 343.00 | 33.17× | 0 / 3 |
| required_unless/valid/Check | 8.28 | 335.90 | 40.59× | 0 / 3 |
| required_with/invalid/AllIssues | 11.27 | 857.90 | 76.12× | 0 / 12 |
| required_with/invalid/Check | 8.44 | 623.40 | 73.88× | 0 / 9 |
| required_with/valid/AllIssues | 10.59 | 371.60 | 35.09× | 0 / 3 |
| required_with/valid/Check | 8.44 | 346.80 | 41.09× | 0 / 3 |
| required_with_all/invalid/AllIssues | 11.66 | 1065.00 | 91.34× | 0 / 15 |
| required_with_all/invalid/Check | 8.64 | 918.20 | 106.31× | 0 / 12 |
| required_with_all/valid/AllIssues | 10.48 | 441.20 | 42.10× | 0 / 3 |
| required_with_all/valid/Check | 8.36 | 414.30 | 49.57× | 0 / 3 |
| required_without/invalid/AllIssues | 11.73 | 827.50 | 70.55× | 0 / 11 |
| required_without/invalid/Check | 8.05 | 618.50 | 76.82× | 0 / 8 |
| required_without/valid/AllIssues | 9.94 | 389.90 | 39.24× | 0 / 3 |
| required_without/valid/Check | 9.12 | 363.50 | 39.85× | 0 / 3 |
| required_without_all/invalid/AllIssues | 10.39 | 738.40 | 71.07× | 0 / 12 |
| required_without_all/invalid/Check | 8.04 | 562.00 | 69.87× | 0 / 9 |
| required_without_all/valid/AllIssues | 9.93 | 321.30 | 32.34× | 0 / 4 |
| required_without_all/valid/Check | 8.09 | 320.60 | 39.62× | 0 / 4 |
| skip_unless/invalid/AllIssues | 11.98 | 796.20 | 66.46× | 0 / 11 |
| skip_unless/invalid/Check | 8.66 | 628.30 | 72.57× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.88 | 330.60 | 37.21× | 0 / 2 |
| skip_unless/valid/Check | 8.41 | 330.60 | 39.32× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 123.00 | 1130.00 | 9.19× | 0 / 14 |
| dive/invalid/Check | 47.96 | 1010.00 | 21.06× | 0 / 13 |
| dive/valid/AllIssues | 54.97 | 568.30 | 10.34× | 0 / 7 |
| dive/valid/Check | 56.60 | 601.80 | 10.63× | 0 / 7 |
| excluded_with/invalid/AllIssues | 10.03 | 602.20 | 60.04× | 0 / 8 |
| excluded_with/invalid/Check | 7.38 | 514.50 | 69.74× | 0 / 7 |
| excluded_with/valid/AllIssues | 9.11 | 277.00 | 30.41× | 0 / 2 |
| excluded_with/valid/Check | 7.96 | 254.80 | 32.01× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 9.84 | 887.60 | 90.19× | 0 / 10 |
| excluded_with_all/invalid/Check | 7.08 | 696.80 | 98.46× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 10.29 | 382.40 | 37.16× | 0 / 3 |
| excluded_with_all/valid/Check | 7.88 | 452.90 | 57.50× | 0 / 3 |
| excluded_without/invalid/AllIssues | 10.45 | 611.40 | 58.51× | 0 / 8 |
| excluded_without/invalid/Check | 8.78 | 535.20 | 60.98× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.65 | 277.20 | 28.73× | 0 / 2 |
| excluded_without/valid/Check | 8.68 | 242.30 | 27.92× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 9.95 | 867.30 | 87.15× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.67 | 738.10 | 96.17× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 10.24 | 313.30 | 30.60× | 0 / 2 |
| excluded_without_all/valid/Check | 7.65 | 301.90 | 39.46× | 0 / 2 |
| gt/invalid/AllIssues | 75.06 | 1013.00 | 13.50× | 0 / 12 |
| gt/invalid/Check | 26.04 | 1014.00 | 38.94× | 0 / 11 |
| gt/valid/AllIssues | 25.42 | 299.00 | 11.76× | 0 / 2 |
| gt/valid/Check | 21.10 | 280.00 | 13.27× | 0 / 2 |
| gte/invalid/AllIssues | 11.01 | 436.00 | 39.60× | 0 / 4 |
| gte/invalid/Check | 8.60 | 341.70 | 39.75× | 0 / 3 |
| gte/valid/AllIssues | 9.47 | 79.07 | 8.35× | 0 / 0 |
| gte/valid/Check | 7.83 | 74.36 | 9.49× | 0 / 0 |
| len/invalid/AllIssues | 39.55 | 749.70 | 18.96× | 0 / 9 |
| len/invalid/Check | 21.37 | 686.30 | 32.12× | 0 / 8 |
| len/valid/AllIssues | 9.47 | 69.98 | 7.39× | 0 / 0 |
| len/valid/Check | 8.08 | 71.47 | 8.85× | 0 / 0 |
| lt/invalid/AllIssues | 10.46 | 366.80 | 35.07× | 0 / 4 |
| lt/invalid/Check | 8.61 | 294.30 | 34.19× | 0 / 3 |
| lte/invalid/AllIssues | 11.73 | 411.20 | 35.06× | 0 / 4 |
| lte/invalid/Check | 7.65 | 303.10 | 39.62× | 0 / 3 |
| min/invalid/AllIssues | 11.26 | 380.50 | 33.79× | 0 / 4 |
| min/invalid/Check | 8.26 | 312.50 | 37.84× | 0 / 3 |
| min/valid/AllIssues | 10.59 | 80.48 | 7.60× | 0 / 0 |
| min/valid/Check | 10.35 | 78.87 | 7.62× | 0 / 0 |
| omitempty/invalid/AllIssues | 10.46 | 478.20 | 45.72× | 0 / 4 |
| omitempty/invalid/Check | 8.29 | 305.00 | 36.81× | 0 / 3 |
| omitempty/valid/AllIssues | 11.04 | 85.41 | 7.74× | 0 / 0 |
| omitempty/valid/Check | 10.73 | 75.72 | 7.06× | 0 / 0 |
| omitzero/invalid/AllIssues | 11.13 | 412.40 | 37.05× | 0 / 4 |
| omitzero/invalid/Check | 7.77 | 343.80 | 44.25× | 0 / 3 |
| omitzero/valid/AllIssues | 9.71 | 78.01 | 8.03× | 0 / 0 |
| omitzero/valid/Check | 9.07 | 65.27 | 7.19× | 0 / 0 |
| required/invalid/AllIssues | 83.40 | 1022.00 | 12.25× | 0 / 12 |
| required/invalid/Check | 39.67 | 881.40 | 22.22× | 0 / 11 |
| required/valid/AllIssues | 11.29 | 79.69 | 7.06× | 0 / 0 |
| required/valid/Check | 8.36 | 66.75 | 7.99× | 0 / 0 |
| required_if/invalid/AllIssues | 12.02 | 856.30 | 71.24× | 0 / 8 |
| required_if/invalid/Check | 9.08 | 588.50 | 64.81× | 0 / 7 |
| required_if/valid/AllIssues | 11.63 | 307.90 | 26.47× | 0 / 2 |
| required_if/valid/Check | 8.75 | 331.70 | 37.93× | 0 / 2 |
| required_unless/invalid/AllIssues | 11.35 | 638.80 | 56.28× | 0 / 7 |
| required_unless/invalid/Check | 8.28 | 570.80 | 68.93× | 0 / 6 |
| required_unless/valid/AllIssues | 10.39 | 294.60 | 28.35× | 0 / 2 |
| required_unless/valid/Check | 10.07 | 314.60 | 31.24× | 0 / 2 |
| required_with/invalid/AllIssues | 11.67 | 685.10 | 58.71× | 0 / 9 |
| required_with/invalid/Check | 7.40 | 603.00 | 81.53× | 0 / 8 |
| required_with/valid/AllIssues | 12.30 | 313.80 | 25.51× | 0 / 2 |
| required_with/valid/Check | 10.32 | 311.10 | 30.15× | 0 / 2 |
| required_with_all/invalid/AllIssues | 11.30 | 750.80 | 66.44× | 0 / 9 |
| required_with_all/invalid/Check | 9.11 | 636.80 | 69.90× | 0 / 8 |
| required_with_all/valid/AllIssues | 11.57 | 331.50 | 28.65× | 0 / 2 |
| required_with_all/valid/Check | 8.90 | 334.70 | 37.61× | 0 / 2 |
| required_without/valid/AllIssues | 10.64 | 316.00 | 29.70× | 0 / 2 |
| required_without/valid/Check | 7.89 | 283.40 | 35.90× | 0 / 2 |
| required_without_all/valid/AllIssues | 10.82 | 321.50 | 29.71× | 0 / 2 |
| required_without_all/valid/Check | 9.62 | 331.80 | 34.50× | 0 / 2 |
| skip_unless/invalid/AllIssues | 11.06 | 768.50 | 69.48× | 0 / 9 |
| skip_unless/invalid/Check | 8.92 | 609.10 | 68.28× | 0 / 8 |
| skip_unless/valid/AllIssues | 12.04 | 313.40 | 26.03× | 0 / 1 |
| skip_unless/valid/Check | 9.44 | 257.60 | 27.29× | 0 / 1 |
| unique/invalid/AllIssues | 67.62 | 751.70 | 11.12× | 0 / 8 |
| unique/invalid/Check | 62.37 | 686.10 | 11.00× | 0 / 7 |
| unique/valid/AllIssues | 56.60 | 392.10 | 6.93× | 0 / 4 |
| unique/valid/Check | 60.08 | 445.00 | 7.41× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 12.46 | 1093.00 | 87.72× | 0 / 14 |
| eqcsfield/invalid/Check | 11.18 | 848.60 | 75.90× | 0 / 11 |
| eqcsfield/valid/AllIssues | 11.74 | 351.60 | 29.95× | 0 / 2 |
| eqcsfield/valid/Check | 9.86 | 340.00 | 34.49× | 0 / 2 |
| eqfield/invalid/AllIssues | 13.18 | 646.50 | 49.05× | 0 / 8 |
| eqfield/invalid/Check | 10.84 | 547.40 | 50.50× | 0 / 8 |
| eqfield/valid/AllIssues | 12.49 | 245.50 | 19.66× | 0 / 2 |
| eqfield/valid/Check | 11.39 | 238.10 | 20.90× | 0 / 2 |
| gt/invalid/AllIssues | 103.80 | 2219.00 | 21.38× | 1 / 31 |
| gt/invalid/Check | 32.97 | 1894.00 | 57.45× | 0 / 28 |
| gt/valid/AllIssues | 50.19 | 216.50 | 4.31× | 0 / 1 |
| gt/valid/Check | 46.21 | 207.20 | 4.48× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 16.01 | 1148.00 | 71.71× | 0 / 14 |
| gtcsfield/invalid/Check | 11.76 | 907.30 | 77.15× | 0 / 11 |
| gtcsfield/valid/AllIssues | 13.03 | 559.60 | 42.95× | 0 / 5 |
| gtcsfield/valid/Check | 12.71 | 592.10 | 46.59× | 0 / 5 |
| gte/invalid/AllIssues | 54.35 | 477.70 | 8.79× | 0 / 4 |
| gte/invalid/Check | 58.09 | 457.60 | 7.88× | 0 / 4 |
| gte/valid/AllIssues | 60.71 | 230.80 | 3.80× | 0 / 1 |
| gte/valid/Check | 53.71 | 252.30 | 4.70× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 15.96 | 1140.00 | 71.43× | 0 / 14 |
| gtecsfield/invalid/Check | 10.20 | 926.80 | 90.86× | 0 / 11 |
| gtecsfield/valid/AllIssues | 13.27 | 524.90 | 39.56× | 0 / 5 |
| gtecsfield/valid/Check | 10.97 | 590.50 | 53.83× | 0 / 5 |
| gtefield/invalid/AllIssues | 13.92 | 613.30 | 44.06× | 0 / 8 |
| gtefield/invalid/Check | 11.52 | 574.60 | 49.88× | 0 / 8 |
| gtefield/valid/AllIssues | 12.08 | 311.80 | 25.81× | 0 / 4 |
| gtefield/valid/Check | 11.08 | 305.70 | 27.59× | 0 / 4 |
| gtfield/invalid/AllIssues | 13.38 | 605.80 | 45.28× | 0 / 8 |
| gtfield/invalid/Check | 10.25 | 514.00 | 50.15× | 0 / 8 |
| gtfield/valid/AllIssues | 12.28 | 321.40 | 26.17× | 0 / 4 |
| gtfield/valid/Check | 10.99 | 305.80 | 27.83× | 0 / 4 |
| lt/invalid/AllIssues | 51.39 | 530.70 | 10.33× | 0 / 4 |
| lt/invalid/Check | 53.26 | 421.80 | 7.92× | 0 / 4 |
| lt/valid/AllIssues | 52.71 | 253.60 | 4.81× | 0 / 1 |
| lt/valid/Check | 55.21 | 226.40 | 4.10× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 13.86 | 1164.00 | 83.98× | 0 / 14 |
| ltcsfield/invalid/Check | 10.38 | 839.70 | 80.90× | 0 / 11 |
| ltcsfield/valid/AllIssues | 14.01 | 539.20 | 38.49× | 0 / 5 |
| ltcsfield/valid/Check | 10.56 | 572.90 | 54.25× | 0 / 5 |
| lte/invalid/AllIssues | 54.15 | 477.10 | 8.81× | 0 / 4 |
| lte/invalid/Check | 53.25 | 411.80 | 7.73× | 0 / 4 |
| lte/valid/AllIssues | 53.13 | 228.50 | 4.30× | 0 / 1 |
| lte/valid/Check | 48.49 | 220.00 | 4.54× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 13.01 | 1085.00 | 83.40× | 0 / 14 |
| ltecsfield/invalid/Check | 10.24 | 857.20 | 83.71× | 0 / 11 |
| ltecsfield/valid/AllIssues | 11.39 | 533.80 | 46.87× | 0 / 5 |
| ltecsfield/valid/Check | 12.09 | 615.00 | 50.87× | 0 / 5 |
| ltefield/invalid/AllIssues | 13.04 | 647.80 | 49.68× | 0 / 8 |
| ltefield/invalid/Check | 10.31 | 679.30 | 65.89× | 0 / 8 |
| ltefield/valid/AllIssues | 12.32 | 362.10 | 29.39× | 0 / 4 |
| ltefield/valid/Check | 12.42 | 340.90 | 27.45× | 0 / 4 |
| ltfield/invalid/AllIssues | 13.96 | 607.00 | 43.48× | 0 / 8 |
| ltfield/invalid/Check | 11.06 | 581.70 | 52.59× | 0 / 8 |
| ltfield/valid/AllIssues | 12.04 | 325.40 | 27.03× | 0 / 4 |
| ltfield/valid/Check | 9.37 | 287.90 | 30.74× | 0 / 4 |
| necsfield/invalid/AllIssues | 15.57 | 827.30 | 53.13× | 0 / 8 |
| necsfield/invalid/Check | 10.18 | 619.60 | 60.86× | 0 / 7 |
| necsfield/valid/AllIssues | 11.06 | 513.20 | 46.40× | 0 / 5 |
| necsfield/valid/Check | 10.33 | 575.90 | 55.75× | 0 / 5 |
| nefield/invalid/AllIssues | 14.18 | 491.90 | 34.69× | 0 / 5 |
| nefield/invalid/Check | 10.34 | 434.30 | 42.00× | 0 / 5 |
| nefield/valid/AllIssues | 10.68 | 283.30 | 26.53× | 0 / 4 |
| nefield/valid/Check | 10.67 | 278.20 | 26.07× | 0 / 4 |
| required/invalid/AllIssues | 43.07 | 908.70 | 21.10× | 0 / 13 |
| required/invalid/Check | 40.08 | 829.00 | 20.68× | 0 / 11 |
| required/valid/AllIssues | 22.44 | 253.70 | 11.31× | 0 / 2 |
| required/valid/Check | 21.69 | 235.30 | 10.85× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.42× / — | 2.80× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 16.05× / 46.09× | 16.52× / 36.01× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.03× / 46.72× | 16.30× / 33.22× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 | 0 | 18.97× / 40.34× | 16.60× / 39.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.57× / 12.58× | 6.49× / 14.46× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 | 0 | 19.57× / 44.01× | 15.10× / 39.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.57× / 16.10× | 4.72× / 16.41× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.17× / 41.49× | 22.08× / 32.38× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 | 0 | 23.23× / 48.63× | 25.24× / 37.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 | 0 | 17.91× / 42.85× | 18.41× / 41.75× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 | 0 | 20.58× / 46.67× | 22.02× / 40.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 | 0 | 23.89× / 51.55× | 25.09× / 35.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | bic | Supported subset | 43 / 0 | 0 | 13.71× / 36.72× | 13.16× / 34.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 | 0 | 16.45× / 56.19× | 15.84× / 44.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 5.80× / 4.99× | 5.56× / 5.02× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | btc_addr | Supported subset | 79 / 0 | 0 | 2.46× / 7.91× | 2.48× / 6.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 | 0 | 6.21× / 7.96× | 5.69× / 7.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 | 0 | 4.51× / 5.34× | 4.13× / 5.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 | 0 | 6.00× / 7.81× | 5.53× / 7.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 | 0 | 4.17× / 8.32× | 3.67× / 7.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 | 0 | 4.48× / 8.17× | 4.47× / 8.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.03× / 24.42× | 4.16× / 22.74× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.45× / 8.79× | 3.46× / 8.47× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 | 0 | 7.04× / 21.35× | 6.64× / 30.14× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 | 0 | 2.76× / 6.67× | 2.66× / 9.33× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 | 0 | 11.58× / 17.45× | 9.70× / 16.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 | 0 | 6.93× / 13.07× | 7.00× / 13.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 | 0 | 12.13× / 33.47× | 18.24× / 29.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 | 0 | 16.91× / 33.27× | 14.26× / 36.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 6.78× / 41.46× | 8.17× / 34.15× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 51.08× / 74.54× | 39.15× / 19.17× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 | 0 | 19.99× / 34.61× | 21.59× / 30.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 | 0 | 14.52× / 29.80× | 14.23× / 32.00× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 | 0 | 15.40× / 41.10× | 14.49× / 26.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 | 3 | 16.86× / 38.52× | 14.35× / 38.52× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.50× / 33.32× | 7.31× / 26.02× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.51× / 37.23× | 8.05× / 29.71× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 | 0 | 11.30× / 52.82× | 10.07× / 32.61× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 | 0 | 7.79× / — | 6.16× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 3 | 0 | 10.20× / 37.08× | 9.78× / 32.99× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 8.74× / — | 8.80× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 | 0 | 11.45× / 32.74× | 12.55× / 33.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 | 0 | 0.28× / 0.47× | 0.25× / 0.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 | 0 | 3.42× / 8.06× | 4.07× / 8.50× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.58× / 80.45× | 39.90× / 80.74× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 32.91× / 66.71× | 36.02× / 76.18× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 42.95× / 83.25× | 38.65× / 87.00× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 56.97× / 93.92× | 44.72× / 91.57× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 42.57× / 75.58× | 42.51× / 70.45× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 49.71× / 85.40× | 41.86× / 82.48× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.80× / 24.07× | 5.81× / 23.72× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 8 / 1 | 0 | 2.95× / 22.49× | 2.35× / 18.64× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 | 0 | 6.03× / 24.50× | 6.96× / 23.22× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 | 0 | 6.55× / 29.96× | 6.81× / 26.14× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 | 0 | 8.16× / 31.71× | 6.18× / 27.45× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 | 0 | 22.65× / 29.73× | 22.23× / 30.00× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 78 / 18 | 0 | 7.87× / 273.34× | 6.94× / 21.96× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 11.73× / 39.50× | 10.33× / 32.14× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 9.78× / 42.98× | 8.97× / 30.46× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 11.01× / 39.11× | 8.29× / 32.93× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.31× / 56.72× | 19.02× / 39.76× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 | 0 | 20.76× / 40.97× | 19.79× / 35.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 19 | 0 | 13.64× / 32.31× | 9.89× / 33.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 | 0 | 6.10× / 17.96× | 7.22× / 19.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 | 0 | 10.95× / 31.92× | 10.08× / 24.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 | 0 | 3.64× / 16.68× | 3.93× / 18.23× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 | 0 | 3.66× / 13.55× | 3.26× / 14.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 | 0 | 6.33× / 24.67× | 6.74× / 28.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 | 0 | 5.80× / 25.45× | 6.45× / 21.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 17.88× / 15.98× | 15.92× / 14.61× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 | 0 | 2.32× / 3.21× | 2.48× / 3.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | ip | Supported subset | 11 / 0 | 0 | 2.21× / 5.17× | 2.50× / 4.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 | 0 | 1.43× / 6.49× | 1.26× / 4.58× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 | 0 | 1.27× / 5.54× | 1.60× / 5.61× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 | 0 | 1.38× / 4.66× | 1.51× / 5.38× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.33× / 17.84× | 3.45× / 17.57× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.89× / 7.54× | 2.01× / 6.68× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 | 0 | 9.55× / 21.15× | 9.69× / 20.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 | 0 | 8.12× / 20.53× | 8.87× / 19.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 | 0 | 6.03× / 16.21× | 5.79× / 16.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isdefault | isdefault | Supported subset | 6 / 3 | 0 | 7.99× / 35.51× | 6.58× / 31.33× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 | 0 | 2.11× / 12.50× | 2.29× / 12.11× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 | 0 | 2.88× / 13.07× | 2.77× / 12.73× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 | 0 | 1.92× / 12.28× | 1.93× / 13.00× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 | 0 | 2.59× / 13.65× | 2.64× / 14.77× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 | 0 | 1.44× / 4.71× | 1.60× / 4.94× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 | 0 | 1.90× / 9.32× | 2.16× / 10.59× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 | 0 | 1.39× / 13.03× | 1.51× / 13.02× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 | 0 | 2.12× / 8.01× | 2.00× / 8.72× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 | 0 | 1.40× / 5.13× | 1.49× / 6.37× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 | 0 | 12.45× / 29.35× | 12.40× / 30.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 28 / 15 | 0 | 1.87× / 1.45× | 1.88× / 1.44× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 | 0 | 16.12× / 18.49× | 16.96× / 18.60× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 | 0 | 15.99× / 30.11× | 13.57× / 26.26× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 12 | 2 | 9.52× / 37.84× | 7.65× / 25.67× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 | 0 | 13.18× / 30.84× | 10.55× / 30.50× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.44× / 37.33× | 6.10× / 25.80× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.43× / 36.70× | 7.41× / 33.73× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 10.23× / 36.80× | 8.68× / 33.20× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 9.98× / 39.71× | 9.21× / 31.68× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.81× / 36.83× | 8.67× / 32.83× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 | 0 | 15.88× / 31.85× | 14.47× / 28.19× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 | 0 | 4.48× / 26.21× | 5.07× / 24.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 | 0 | 9.94× / 36.57× | 8.49× / 29.11× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 | 0 | 16.92× / 33.13× | 16.77× / 30.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 | 0 | 16.33× / 31.45× | 13.76× / 35.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 5.26× / 39.16× | 4.68× / 33.62× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 | 0 | 15.66× / 45.07× | 14.09× / 37.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 | 0 | 9.89× / 39.31× | 8.51× / 34.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 | 0 | 15.51× / 43.56× | 14.09× / 37.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 | 0 | 9.49× / 43.09× | 9.08× / 32.40× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 | 0 | 6.31× / 30.13× | 6.46× / 24.01× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 3 | 0 | 8.92× / 40.29× | 7.11× / 33.85× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 9.67× / — | 8.85× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 13.05× / 43.83× | 10.63× / 34.89× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 6.54× / 27.69× | 8.20× / 26.74× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 | 0 | — / — | — / — | Same as structonly, because Velo has no struct-level rules. |
| number | number | Supported subset | 8 / 1 | 0 | 14.85× / 43.84× | 12.38× / 31.69× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 13.55× / 31.04× | 14.32× / 30.04× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 141 / 23 | 0 | 6.46× / 49.58× | 5.82× / 44.51× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.88× / — | 4.21× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 5.91× / 43.76× | 6.02× / 30.89× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 8.97× / 34.35× | 8.96× / 28.03× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 5.53× / 27.28× | 6.41× / 22.90× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 | 0 | 1.88× / 2.43× | 1.87× / 2.68× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 23 / 7 | 0 | 8.14× / 35.59× | 7.40× / 27.63× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 | 0 | 1.19× / 1.28× | 1.29× / 1.37× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.47× / 40.37× | 18.16× / 33.40× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 239 / 94 | 2 | 11.58× / 38.23× | 9.90× / 33.26× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 52.44× / 89.56× | 36.43× / 83.33× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 40.59× / 78.78× | 33.17× / 81.52× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 41.09× / 73.88× | 35.09× / 76.12× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 49.57× / 106.31× | 42.10× / 91.34× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 39.85× / 76.82× | 39.24× / 70.55× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 39.62× / 69.87× | 32.34× / 71.07× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 | 0 | 3.48× / 18.23× | 3.70× / 16.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 | 0 | 2.90× / 16.46× | 2.86× / 17.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 | 0 | 16.74× / 30.10× | 15.77× / 35.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 | 0 | 14.60× / 29.18× | 15.66× / 30.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 | 0 | 5.69× / 11.34× | 6.82× / 13.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 | 0 | 15.16× / 34.31× | 17.02× / 28.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 | 0 | 13.03× / 25.74× | 13.53× / 25.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 | 0 | 13.91× / 24.12× | 16.02× / 22.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 39.32× / 72.57× | 37.21× / 66.46× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 | 0 | 19.48× / 58.60× | 18.01× / 51.19× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 | 0 | 16.93× / 34.87× | 18.07× / 27.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.04× / 32.34× | 7.69× / 29.28× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.32× / 36.16× | 7.24× / 27.56× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 0 / 1 | 0 | — / — | — / — | Last rule of an ordinary value struct. Velo checks no later rule and no nested field. No struct pointers. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 | 0 | 1.27× / 5.28× | 1.25× / 5.50× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 | 0 | 1.25× / 5.25× | 1.51× / 5.41× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 | 0 | 2.21× / 3.46× | 1.19× / 3.67× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 | 0 | 15.19× / 41.32× | 17.11× / 38.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 | 0 | 15.19× / 34.76× | 14.74× / 38.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 | 0 | 14.99× / 31.44× | 15.22× / 35.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 | 0 | 1.13× / 1.07× | 0.92× / 0.96× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 | 0 | 1.24× / 5.13× | 1.44× / 6.27× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 | 0 | 1.43× / 4.77× | 1.34× / 5.29× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 | 0 | 1.45× / 3.44× | 1.47× / 3.63× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ulid | ulid | Supported subset | 10 / 0 | 0 | 5.97× / 13.93× | 5.96× / 14.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 39 / 30 | 0 | 17.78× / 38.88× | 19.49× / 36.30× | Scalar or scalar-pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | unix_addr | Supported subset | 2 / 0 | 0 | 7.48× / — | 6.95× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 5.30× / 33.63× | 5.26× / 29.11× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 | 0 | 1.38× / 2.77× | 1.39× / 2.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 | 0 | 1.25× / 2.70× | 1.31× / 2.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 | 0 | 13.54× / 45.00× | 13.68× / 37.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | uuid | Supported subset | 9 / 3 | 0 | 7.33× / 29.85× | 7.61× / 31.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 | 0 | 7.74× / 20.04× | 7.86× / 18.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 | 0 | 6.82× / 20.85× | 7.33× / 19.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 9.89× / 23.83× | 11.19× / 21.75× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 10.30× / 22.26× | 11.95× / 22.20× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 | 0 | 7.13× / 14.59× | 6.03× / 14.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 | 0 | 5.62× / 14.60× | 6.19× / 14.80× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 | 0 | 7.57× / 31.13× | 7.54× / 29.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **98.25%** of runtime statements. The union with the new upstream and core tests covers **98.60%** (5 additional statements out of 1425). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 16656.00 | 0.96× | 5 | True |
| Rules/timezone/valid/AllIssues | 14285.00 | 0.92× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 4472.00 | 0.25× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1546.00 | 0.57× | 0 | False |
| Rules/btc_addr/valid/AllIssues | 899.10 | 2.48× | 0 | False |
| Rules/json/invalid/AllIssues | 752.20 | 1.44× | 10 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 736.00 | 1.37× | 0 | True |
| Rules/btc_addr_bech32/valid/AllIssues | 384.80 | 5.69× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 204.40 | 15.49× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 194.10 | 10.69× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 143.20 | 10.52× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 128.80 | 12.83× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 117.30 | 13.44× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 116.40 | 34.79× | 3 | False |
| TestKeys/valid/AllIssues | 114.30 | 15.47× | 0 | False |
| TestMapStructBasicValidation/invalid/AllIssues | 105.20 | 9.75× | 1 | False |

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
  --history /dev/fd/11 \
  --current-label 'Presence rules on value structs' \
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
| TestCrossStructLteFieldValidation | 3 | 7 | 22 | 1 | 5 |
| TestCrossStructLtFieldValidation | 3 | 6 | 16 | 1 | 5 |
| TestCrossStructGteFieldValidation | 3 | 7 | 22 | 1 | 5 |
| TestCrossStructGtFieldValidation | 3 | 6 | 16 | 1 | 5 |
| TestCrossStructNeFieldValidation | 11 | 6 | 6 | 1 | 6 |
| TestCrossStructEqFieldValidation | 11 | 6 | 6 | 1 | 6 |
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
| TestUnixDomainSocketExistsValidation | 0 | 0 | 0 | 0 | 5 |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 9 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 2 | 0 | 0 | 0 | 0 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 20 |
| TestMapDiveValidation | 2 | 5 | 5 | 8 | 4 |
| TestArrayDiveValidation | 2 | 9 | 9 | 26 | 9 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 5 | 0 | 0 | 0 | 0 |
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
| TestISBNValidation | 10 | 0 | 0 | 0 | 0 |
| TestISBN13Validation | 9 | 0 | 0 | 0 | 0 |
| TestISBN10Validation | 10 | 0 | 0 | 0 | 0 |
| TestISSNValidation | 7 | 0 | 0 | 0 | 0 |
| TestExcludesRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestExcludesAllValidation | 4 | 2 | 2 | 0 | 1 |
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
| TestEthereumAddressValidation | 16 | 0 | 0 | 0 | 0 |
| TestEthereumAddressChecksumValidation | 13 | 0 | 0 | 0 | 0 |
| TestBitcoinAddressValidation | 79 | 0 | 0 | 0 | 0 |
| TestBitcoinBech32AddressValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoStructLevelValidation | 0 | 0 | 0 | 4 | 16 |
| TestStructOnlyValidation | 0 | 0 | 4 | 9 | 15 |
| TestGtField | 12 | 12 | 14 | 24 | 18 |
| TestLtField | 11 | 12 | 14 | 24 | 16 |
| TestFieldContains | 3 | 2 | 0 | 0 | 4 |
| TestFieldExcludes | 3 | 2 | 0 | 0 | 4 |
| TestContainsAndExcludes | 0 | 2 | 0 | 0 | 4 |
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
| TestOrigin | 75 | 0 | 0 | 0 | 1 |
| TestOrTag | 6 | 1 | 1 | 2 | 4 |
| TestCmyk | 7 | 0 | 0 | 0 | 1 |
| TestHsla | 8 | 0 | 0 | 0 | 1 |
| TestHsl | 6 | 0 | 0 | 0 | 1 |
| TestRgba | 8 | 0 | 0 | 0 | 1 |
| TestRgb | 7 | 0 | 0 | 0 | 1 |
| TestE164 | 9 | 0 | 0 | 0 | 0 |
| TestEmail | 16 | 0 | 0 | 0 | 1 |
| TestHexColor | 4 | 0 | 0 | 0 | 1 |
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
| TestIsDefault | 0 | 4 | 6 | 0 | 3 |
| TestUniqueValidation | 36 | 0 | 0 | 0 | 17 |
| TestUniqueValidationStructSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationStructPtrSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationNilPtrSlice | 3 | 0 | 0 | 0 | 13 |
| TestHTMLValidation | 9 | 0 | 0 | 0 | 0 |
| TestHTMLEncodedValidation | 16 | 0 | 0 | 0 | 0 |
| TestURLEncodedValidation | 11 | 0 | 0 | 0 | 0 |
| TestKeys | 0 | 4 | 12 | 12 | 11 |
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
| TestKeyOrs | 0 | 3 | 3 | 3 | 3 |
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
| TestJSONValidation | 28 | 0 | 0 | 0 | 15 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 9 | 9 | 0 | 0 |
| Test_port_validator | 0 | 23 | 23 | 0 | 6 |
| Test_port_validator_unsupported_types | 0 | 0 | 0 | 0 | 4 |
| TestLowercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestUppercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestDatetimeValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsIso3166Alpha2Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha2EUValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsIso31662Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3EUValidation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericValidation | 6 | 0 | 0 | 0 | 1 |
| TestIsIso3166AlphaNumericEUValidation | 4 | 0 | 0 | 0 | 1 |
| TestCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestEUCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestIsIso4217Validation | 12 | 0 | 0 | 0 | 0 |
| TestIsIso4217NumericValidation | 11 | 0 | 0 | 0 | 0 |
| TestTimeZoneValidation | 5 | 0 | 0 | 0 | 1 |
| TestDurationType | 0 | 2 | 2 | 0 | 0 |
| TestBCP47LanguageTagValidation | 0 | 0 | 0 | 0 | 10 |
| TestBCP47StrictLanguageTagValidation | 0 | 0 | 0 | 0 | 66 |
| TestBicIso2014FormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestBicIso2022FormatValidation | 43 | 0 | 0 | 0 | 0 |
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 13 | 0 | 0 | 0 | 0 |
| TestRFC1035LabelFormatValidation | 11 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2 | 7 | 0 | 0 | 0 | 2 |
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
| TestMongoDBConnectionStringFormatValidation | 23 | 0 | 0 | 0 | 0 |
| TestSpiceDBValueFormatValidation | 37 | 0 | 0 | 0 | 0 |
| TestCreditCardFormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestLuhnChecksumValidation | 16 | 0 | 0 | 0 | 0 |
| TestMultiOrOperatorGroup | 0 | 0 | 5 | 10 | 5 |
| TestCronExpressionValidation | 17 | 0 | 0 | 0 | 0 |
| TestNestedStructValidation | 0 | 10 | 6 | 0 | 13 |
| TestTimeRequired | 0 | 1 | 1 | 0 | 0 |
| TestOmitNilAndRequired | 0 | 0 | 20 | 40 | 6 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 7 | 0 | 0 | 0 | 0 |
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
