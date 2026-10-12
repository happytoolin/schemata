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
| Invalid email syntax speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Map uniqueness speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Diagnostic path escaping | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Paired slice index paths | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Map entry path reuse | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Short index path buffer | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Small map ordering | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Small map entry traversal | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Small map iterator stop | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Direct index byte stores | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Known map key counts | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Fixed map key checks | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Fixed map key diagnostics | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Cached nested map issue paths | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Cached paired index issue paths | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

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
| dive/invalid | 22.36 | 578.10 | 25.85× | 1 / 19 |
| dive/valid | 2.87 | 367.70 | 128.30× | 0 / 11 |
| empty | 1.95 | 34.99 | 17.94× | 0 / 0 |
| integer_bounds/high | 2.43 | 305.70 | 125.96× | 0 / 8 |
| integer_bounds/low | 2.43 | 261.90 | 107.82× | 0 / 8 |
| integer_bounds/valid | 1.94 | 94.37 | 48.69× | 0 / 1 |
| length/invalid | 3.74 | 285.90 | 76.42× | 0 / 8 |
| length/valid | 5.36 | 90.35 | 16.85× | 0 / 1 |
| multiple_rules/valid | 4.48 | 150.60 | 33.60× | 0 / 1 |
| nested/invalid | 3.89 | 755.70 | 194.37× | 0 / 21 |
| nested/nil | 2.70 | 225.20 | 83.50× | 0 / 6 |
| nested/valid | 2.38 | 336.30 | 141.30× | 0 / 8 |
| required_pointers/nil | 3.65 | 566.10 | 155.05× | 0 / 16 |
| required_pointers/zero | 2.10 | 215.40 | 102.82× | 0 / 6 |
| required_slice/nil | 2.49 | 269.00 | 108.16× | 0 / 8 |
| required_slice/valid | 1.99 | 86.73 | 43.60× | 0 / 1 |
| required_values/invalid | 3.66 | 712.50 | 194.78× | 0 / 22 |
| required_values/valid | 2.11 | 160.70 | 76.09× | 0 / 3 |
| siblings/invalid | 2.55 | 359.90 | 141.08× | 0 / 11 |
| siblings/valid | 1.95 | 169.00 | 86.62× | 0 / 4 |
| slice_bounds/empty | 2.39 | 280.70 | 117.25× | 0 / 8 |
| slice_bounds/long | 2.39 | 298.90 | 125.01× | 0 / 8 |
| slice_bounds/valid | 1.98 | 113.40 | 57.21× | 0 / 1 |
| string_bounds/empty | 3.56 | 274.30 | 76.94× | 0 / 8 |
| string_bounds/long | 7.09 | 341.30 | 48.12× | 0 / 8 |
| string_bounds/valid | 5.11 | 113.40 | 22.19× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.78 | 473.40 | 69.79× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.59 | 280.40 | 61.08× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.29 | 145.20 | 27.43× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.52 | 143.20 | 31.70× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 55.81 | 2620.00 | 46.94× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.23 | 1760.00 | 336.65× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.82 | 856.30 | 30.78× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.85 | 570.00 | 117.60× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.83 | 406.10 | 59.48× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.63 | 223.00 | 48.16× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.95 | 70.56 | 11.85× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.65 | 69.17 | 14.87× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.99 | 391.30 | 48.97× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.74 | 243.50 | 42.44× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.23 | 100.80 | 13.94× | 0 / 1 |
| TestChangeTag/valid/Check | 5.78 | 94.91 | 16.43× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.71 | 457.50 | 17.79× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.32 | 303.80 | 12.49× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.17 | 166.00 | 10.27× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.07 | 156.20 | 10.36× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.26 | 459.80 | 55.64× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.65 | 286.40 | 43.04× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.91 | 148.60 | 18.78× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.58 | 140.30 | 21.32× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.57 | 712.50 | 94.13× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.73 | 536.50 | 93.70× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.83 | 393.70 | 57.66× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.79 | 388.70 | 67.12× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.63 | 714.20 | 93.62× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 6.03 | 545.00 | 90.37× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.70 | 383.60 | 57.22× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.85 | 380.20 | 65.00× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.50 | 1332.00 | 156.71× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 5.00 | 773.80 | 154.91× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.34 | 67.00 | 12.54× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.50 | 60.41 | 13.41× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.95 | 114.70 | 19.27× | 0 / 1 |
| TestDurationType/valid/Check | 4.82 | 105.80 | 21.94× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.84 | 446.40 | 65.25× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.00 | 286.50 | 57.36× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.93 | 146.30 | 24.68× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.95 | 140.30 | 28.34× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.79 | 432.70 | 63.73× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.87 | 305.50 | 62.74× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.00 | 154.80 | 25.78× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.84 | 140.40 | 29.00× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.87 | 650.50 | 94.67× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.98 | 512.00 | 102.75× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.06 | 312.60 | 51.59× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.92 | 306.40 | 62.30× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.93 | 591.60 | 85.36× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.79 | 435.90 | 91.08× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.96 | 273.20 | 45.87× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.90 | 266.10 | 54.26× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.45 | 3640.00 | 348.33× | 0 / 64 |
| TestExcludedWith/invalid/Check | 5.15 | 3383.00 | 656.77× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.40 | 1960.00 | 306.20× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.84 | 2161.00 | 446.21× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.88 | 4883.00 | 448.81× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.60 | 4124.00 | 896.13× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.47 | 2202.00 | 340.34× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.91 | 2151.00 | 438.53× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 11.79 | 3741.00 | 317.30× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.97 | 3406.00 | 685.86× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.82 | 1947.00 | 285.48× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.92 | 1905.00 | 387.12× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.54 | 4538.00 | 393.24× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.96 | 4380.00 | 883.78× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.38 | 2071.00 | 324.56× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.98 | 2083.00 | 418.02× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.97 | 464.00 | 25.82× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 15.77 | 339.70 | 21.54× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.34 | 165.80 | 6.54× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.01 | 173.70 | 6.95× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.66 | 473.60 | 54.71× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 7.17 | 301.00 | 42.00× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 8.26 | 157.30 | 19.03× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.85 | 150.20 | 21.93× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.92 | 397.90 | 57.47× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.88 | 219.10 | 44.93× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.94 | 87.36 | 14.70× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.98 | 87.60 | 17.59× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.76 | 610.20 | 34.36× | 0 / 16 |
| TestGtField/invalid/Check | 15.80 | 483.40 | 30.59× | 0 / 11 |
| TestGtField/valid/AllIssues | 17.17 | 267.80 | 15.60× | 0 / 4 |
| TestGtField/valid/Check | 15.49 | 259.20 | 16.73× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.26 | 605.90 | 29.91× | 0 / 16 |
| TestGteField/invalid/Check | 18.57 | 488.00 | 26.28× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.26 | 248.80 | 16.30× | 0 / 4 |
| TestGteField/valid/Check | 13.95 | 244.00 | 17.49× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 46.84 | 4027.00 | 85.97× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.97 | 2498.00 | 502.21× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.33 | 141.30 | 26.50× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.59 | 132.60 | 28.90× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.44 | 542.90 | 72.98× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.09 | 375.60 | 73.81× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.23 | 212.10 | 34.06× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.42 | 212.40 | 39.20× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.04 | 415.10 | 58.98× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.96 | 233.80 | 47.17× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.93 | 90.76 | 15.30× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.75 | 84.17 | 17.71× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.36 | 430.40 | 29.97× | 0 / 12 |
| TestIsGt/invalid/Check | 13.13 | 273.50 | 20.83× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.82 | 120.70 | 8.73× | 0 / 1 |
| TestIsGt/valid/Check | 12.73 | 119.80 | 9.41× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.34 | 448.50 | 24.45× | 0 / 12 |
| TestIsGte/invalid/Check | 17.39 | 293.30 | 16.87× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.90 | 119.80 | 10.07× | 0 / 1 |
| TestIsGte/valid/Check | 10.83 | 115.30 | 10.65× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.43 | 471.90 | 32.70× | 0 / 12 |
| TestIsLt/invalid/Check | 13.37 | 299.10 | 22.37× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.92 | 132.80 | 9.54× | 0 / 1 |
| TestIsLt/valid/Check | 13.13 | 122.30 | 9.31× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.72 | 495.30 | 26.46× | 0 / 12 |
| TestIsLte/invalid/Check | 17.63 | 294.90 | 16.73× | 0 / 7 |
| TestIsLte/valid/AllIssues | 12.28 | 128.50 | 10.46× | 0 / 1 |
| TestIsLte/valid/Check | 10.68 | 121.50 | 11.38× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.49 | 530.50 | 70.84× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.47 | 393.70 | 71.93× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.23 | 201.20 | 32.28× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.01 | 199.20 | 39.72× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.72 | 401.30 | 59.67× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.79 | 247.10 | 51.58× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.97 | 96.27 | 16.11× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.69 | 92.91 | 19.82× | 0 / 1 |
| TestKeys/invalid/AllIssues | 113.10 | 1709.00 | 15.11× | 1 / 38 |
| TestKeys/invalid/Check | 5.57 | 1585.00 | 284.51× | 0 / 37 |
| TestKeys/valid/AllIssues | 58.97 | 1017.00 | 17.25× | 0 / 22 |
| TestKeys/valid/Check | 12.64 | 1007.00 | 79.67× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.89 | 406.10 | 58.93× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.78 | 234.50 | 49.07× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.96 | 89.55 | 15.02× | 0 / 1 |
| TestLenValidation/valid/Check | 4.79 | 86.36 | 18.02× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.90 | 364.10 | 61.72× | 0 / 8 |
| TestLookup/valid/Check | 4.72 | 349.20 | 74.00× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.49 | 574.90 | 32.87× | 0 / 16 |
| TestLtField/invalid/Check | 9.78 | 431.70 | 44.15× | 0 / 11 |
| TestLtField/valid/AllIssues | 17.28 | 274.20 | 15.87× | 0 / 4 |
| TestLtField/valid/Check | 15.44 | 263.40 | 17.06× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.84 | 589.20 | 29.70× | 0 / 16 |
| TestLteField/invalid/Check | 10.98 | 441.10 | 40.17× | 0 / 11 |
| TestLteField/valid/AllIssues | 15.01 | 248.00 | 16.52× | 0 / 4 |
| TestLteField/valid/Check | 13.73 | 249.80 | 18.19× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 84.58 | 1051.00 | 12.43× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 33.35 | 955.70 | 28.66× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 45.58 | 917.30 | 20.13× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.78 | 903.70 | 24.57× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.07 | 331.90 | 10.04× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.36 | 326.40 | 9.78× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 63.81 | 541.60 | 8.49× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.70 | 487.90 | 16.43× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 33.04 | 335.80 | 10.16× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.98 | 334.00 | 10.44× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.73 | 97.92 | 12.67× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.73 | 98.78 | 12.78× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 92.76 | 796.00 | 8.58× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.60 | 750.50 | 25.35× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.26 | 607.20 | 10.42× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.30 | 598.40 | 10.26× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 39.14 | 484.00 | 12.37× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 28.25 | 442.50 | 15.66× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.69 | 297.80 | 8.84× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.18 | 295.20 | 9.47× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 64.42 | 596.50 | 9.26× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.68 | 552.90 | 19.28× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.86 | 351.80 | 9.54× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.89 | 352.30 | 9.55× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.70 | 255.60 | 8.91× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 31.04 | 261.20 | 8.41× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 60.26 | 489.10 | 8.12× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.15 | 439.20 | 15.60× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.75 | 308.50 | 9.14× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.03 | 307.20 | 9.59× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 66.04 | 526.70 | 7.98× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.31 | 482.80 | 15.93× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 69.19 | 591.20 | 8.54× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.89 | 546.00 | 16.60× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.32 | 383.00 | 11.16× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.26 | 377.30 | 11.34× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 70.21 | 839.50 | 11.96× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.69 | 830.10 | 27.96× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 62.97 | 558.50 | 8.87× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 29.24 | 505.60 | 17.29× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.69 | 846.20 | 10.36× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.90 | 826.10 | 23.01× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 61.82 | 568.90 | 9.20× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.74 | 514.50 | 17.90× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.78 | 395.90 | 58.38× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.61 | 248.20 | 53.83× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.91 | 100.00 | 16.92× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.76 | 98.67 | 20.74× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.87 | 426.50 | 62.10× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.84 | 261.90 | 54.12× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.94 | 124.00 | 20.87× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.74 | 112.10 | 23.63× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.83 | 407.10 | 59.57× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.61 | 236.40 | 51.25× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.86 | 97.57 | 16.66× | 0 / 1 |
| TestMinValidation/valid/Check | 4.67 | 90.67 | 19.44× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.79 | 1064.00 | 34.56× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.77 | 632.30 | 132.64× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.54 | 478.90 | 73.24× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.80 | 459.60 | 95.81× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 7.11 | 560.70 | 78.87× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.92 | 388.60 | 79.05× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.96 | 277.00 | 46.46× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.82 | 268.90 | 55.79× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.56 | 341.20 | 51.98× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.53 | 188.50 | 41.63× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.66 | 120.10 | 21.22× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.79 | 115.70 | 24.17× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.03 | 486.70 | 53.91× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.07 | 328.50 | 46.48× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.24 | 154.00 | 8.00× | 0 / 1 |
| TestOmitZero/valid/Check | 18.29 | 148.50 | 8.12× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.77 | 291.70 | 43.07× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.80 | 243.70 | 50.77× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.89 | 74.50 | 12.65× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.98 | 67.60 | 13.57× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.91 | 406.10 | 58.80× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.72 | 280.00 | 59.27× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.90 | 110.60 | 18.74× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.82 | 109.00 | 22.60× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.80 | 432.00 | 63.52× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.85 | 285.20 | 58.84× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.60 | 58.65 | 10.47× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.59 | 53.30 | 11.61× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.66 | 120.10 | 21.23× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.69 | 116.40 | 24.80× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.77 | 697.30 | 102.98× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.69 | 531.60 | 113.44× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.78 | 521.40 | 76.96× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.60 | 467.20 | 101.63× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.82 | 317.90 | 54.59× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.83 | 316.90 | 65.65× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.91 | 390.10 | 56.44× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.72 | 228.90 | 48.50× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.94 | 92.44 | 15.55× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.80 | 83.14 | 17.32× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.99 | 769.60 | 110.16× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.84 | 644.30 | 133.15× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.05 | 267.80 | 44.23× | 0 / 5 |
| TestRequiredUnless/valid/Check | 5.06 | 256.90 | 50.80× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.74 | 2115.00 | 313.84× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.38 | 2161.00 | 401.75× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 9.21 | 1921.00 | 208.55× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.68 | 1762.00 | 310.32× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.27 | 707.10 | 97.30× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.40 | 697.90 | 109.05× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.92 | 322.40 | 54.44× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.97 | 316.70 | 63.66× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.98 | 323.30 | 54.09× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.81 | 317.50 | 65.95× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.71 | 621.70 | 92.61× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.88 | 469.50 | 96.19× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.59 | 443.20 | 67.29× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.82 | 290.20 | 60.27× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.77 | 146.80 | 25.45× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.67 | 138.40 | 29.67× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.62 | 433.00 | 65.36× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.78 | 283.30 | 59.32× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.79 | 145.90 | 25.18× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.89 | 140.10 | 28.66× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.63 | 2148.00 | 222.96× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.76 | 1246.00 | 261.82× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.50 | 376.10 | 57.83× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.00 | 379.10 | 75.77× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 12.23 | 3463.00 | 283.16× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.70 | 1907.00 | 406.09× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.42 | 484.20 | 75.41× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.81 | 481.10 | 100.00× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.51 | 2251.00 | 236.62× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.63 | 1320.00 | 285.22× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.31 | 368.50 | 58.43× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.75 | 358.70 | 75.55× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 89.59 | 1164.00 | 12.99× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.74 | 1107.00 | 20.60× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 69.73 | 1015.00 | 14.56× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 67.20 | 932.20 | 13.87× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.85 | 387.70 | 56.61× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.67 | 253.80 | 54.30× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.87 | 395.50 | 50.29× | 0 / 12 |
| TestTranslations/invalid/Check | 5.76 | 241.60 | 41.94× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.00 | 487.40 | 69.68× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.75 | 284.30 | 59.85× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.01 | 206.00 | 34.29× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.85 | 198.80 | 40.97× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.92 | 196.90 | 28.45× | 0 / 3 |
| eq/invalid/Check | 5.32 | 178.70 | 33.60× | 0 / 3 |
| eq/valid/AllIssues | 6.15 | 55.79 | 9.07× | 0 / 0 |
| eq/valid/Check | 4.80 | 50.22 | 10.46× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.70 | 193.60 | 28.89× | 0 / 3 |
| eqfield/invalid/Check | 4.80 | 172.40 | 35.92× | 0 / 3 |
| eqfield/valid/AllIssues | 5.95 | 52.86 | 8.89× | 0 / 0 |
| eqfield/valid/Check | 4.79 | 48.10 | 10.05× | 0 / 0 |
| gt/invalid/AllIssues | 6.83 | 196.20 | 28.73× | 0 / 3 |
| gt/invalid/Check | 4.76 | 172.90 | 36.31× | 0 / 3 |
| gt/valid/AllIssues | 5.86 | 55.84 | 9.53× | 0 / 0 |
| gt/valid/Check | 4.81 | 50.13 | 10.43× | 0 / 0 |
| gte/invalid/AllIssues | 6.89 | 203.90 | 29.60× | 0 / 3 |
| gte/invalid/Check | 4.78 | 175.80 | 36.79× | 0 / 3 |
| gte/valid/AllIssues | 5.98 | 69.28 | 11.58× | 0 / 0 |
| gte/valid/Check | 4.76 | 63.23 | 13.28× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.71 | 197.80 | 29.46× | 0 / 3 |
| gtefield/invalid/Check | 4.78 | 176.10 | 36.84× | 0 / 3 |
| gtefield/valid/AllIssues | 5.96 | 53.70 | 9.02× | 0 / 0 |
| gtefield/valid/Check | 5.12 | 48.57 | 9.48× | 0 / 0 |
| gtfield/invalid/AllIssues | 7.34 | 218.20 | 29.74× | 0 / 3 |
| gtfield/invalid/Check | 4.82 | 172.90 | 35.89× | 0 / 3 |
| gtfield/valid/AllIssues | 5.92 | 54.09 | 9.14× | 0 / 0 |
| gtfield/valid/Check | 4.85 | 49.68 | 10.25× | 0 / 0 |
| len/invalid/AllIssues | 6.93 | 218.30 | 31.51× | 0 / 3 |
| len/invalid/Check | 4.81 | 175.60 | 36.54× | 0 / 3 |
| len/valid/AllIssues | 5.89 | 55.45 | 9.42× | 0 / 0 |
| len/valid/Check | 4.87 | 51.11 | 10.49× | 0 / 0 |
| lt/invalid/AllIssues | 6.95 | 214.50 | 30.88× | 0 / 3 |
| lt/invalid/Check | 5.02 | 185.10 | 36.86× | 0 / 3 |
| lt/valid/AllIssues | 5.93 | 64.53 | 10.89× | 0 / 0 |
| lt/valid/Check | 4.80 | 59.87 | 12.48× | 0 / 0 |
| lte/invalid/AllIssues | 6.83 | 198.20 | 29.01× | 0 / 3 |
| lte/invalid/Check | 4.76 | 183.30 | 38.49× | 0 / 3 |
| lte/valid/AllIssues | 5.92 | 63.96 | 10.80× | 0 / 0 |
| lte/valid/Check | 4.78 | 59.84 | 12.51× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.80 | 196.70 | 28.94× | 0 / 3 |
| ltefield/invalid/Check | 4.74 | 167.40 | 35.30× | 0 / 3 |
| ltefield/valid/AllIssues | 5.96 | 52.36 | 8.79× | 0 / 0 |
| ltefield/valid/Check | 4.81 | 48.41 | 10.07× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.76 | 202.50 | 29.94× | 0 / 3 |
| ltfield/invalid/Check | 4.73 | 174.80 | 36.93× | 0 / 3 |
| ltfield/valid/AllIssues | 6.34 | 56.15 | 8.85× | 0 / 0 |
| ltfield/valid/Check | 4.85 | 49.41 | 10.19× | 0 / 0 |
| max/invalid/AllIssues | 7.08 | 214.40 | 30.27× | 0 / 3 |
| max/invalid/Check | 5.03 | 209.10 | 41.60× | 0 / 3 |
| max/valid/AllIssues | 5.86 | 71.68 | 12.23× | 0 / 0 |
| max/valid/Check | 4.94 | 63.55 | 12.86× | 0 / 0 |
| min/invalid/AllIssues | 6.94 | 213.00 | 30.69× | 0 / 3 |
| min/invalid/Check | 4.88 | 193.30 | 39.64× | 0 / 3 |
| min/valid/AllIssues | 6.87 | 67.73 | 9.86× | 0 / 0 |
| min/valid/Check | 4.82 | 64.05 | 13.28× | 0 / 0 |
| ne/invalid/AllIssues | 7.00 | 202.60 | 28.93× | 0 / 3 |
| ne/invalid/Check | 4.86 | 182.10 | 37.45× | 0 / 3 |
| ne/valid/AllIssues | 5.88 | 56.67 | 9.63× | 0 / 0 |
| ne/valid/Check | 4.88 | 51.89 | 10.63× | 0 / 0 |
| nefield/invalid/AllIssues | 6.91 | 196.10 | 28.38× | 0 / 3 |
| nefield/invalid/Check | 4.93 | 181.20 | 36.74× | 0 / 3 |
| nefield/valid/AllIssues | 6.05 | 53.21 | 8.80× | 0 / 0 |
| nefield/valid/Check | 4.81 | 48.12 | 10.00× | 0 / 0 |
| omitempty/valid/AllIssues | 5.91 | 46.34 | 7.84× | 0 / 0 |
| omitempty/valid/Check | 5.22 | 42.49 | 8.14× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.94 | 519.10 | 74.81× | 0 / 12 |
| excluded_if/invalid/Check | 4.89 | 394.90 | 80.69× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.99 | 240.10 | 40.12× | 0 / 3 |
| excluded_if/valid/Check | 4.93 | 236.20 | 47.89× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 7.14 | 505.30 | 70.76× | 0 / 12 |
| excluded_unless/invalid/Check | 4.83 | 374.80 | 77.61× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.22 | 226.30 | 36.39× | 0 / 3 |
| excluded_unless/valid/Check | 5.03 | 219.50 | 43.62× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.01 | 554.20 | 79.05× | 0 / 12 |
| excluded_with/invalid/Check | 4.84 | 427.90 | 88.35× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.05 | 249.20 | 41.19× | 0 / 3 |
| excluded_with/valid/Check | 4.95 | 240.00 | 48.47× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.99 | 616.30 | 88.17× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.84 | 504.30 | 104.24× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.00 | 289.50 | 48.28× | 0 / 4 |
| excluded_with_all/valid/Check | 4.87 | 300.50 | 61.68× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.83 | 508.40 | 74.48× | 0 / 12 |
| excluded_without/invalid/Check | 4.90 | 386.80 | 78.89× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.92 | 242.60 | 40.99× | 0 / 3 |
| excluded_without/valid/Check | 4.80 | 241.70 | 50.33× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.98 | 605.50 | 86.74× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.81 | 483.70 | 100.52× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.93 | 263.80 | 44.47× | 0 / 3 |
| excluded_without_all/valid/Check | 4.87 | 260.10 | 53.45× | 0 / 3 |
| required_if/invalid/AllIssues | 6.90 | 559.10 | 81.04× | 0 / 12 |
| required_if/invalid/Check | 5.08 | 420.60 | 82.78× | 0 / 9 |
| required_if/valid/AllIssues | 6.41 | 241.30 | 37.66× | 0 / 2 |
| required_if/valid/Check | 5.21 | 220.80 | 42.35× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.66 | 532.40 | 69.48× | 0 / 12 |
| required_unless/invalid/Check | 4.86 | 407.40 | 83.81× | 0 / 9 |
| required_unless/valid/AllIssues | 5.98 | 223.70 | 37.38× | 0 / 3 |
| required_unless/valid/Check | 4.93 | 227.00 | 46.02× | 0 / 3 |
| required_with/invalid/AllIssues | 7.09 | 503.60 | 71.04× | 0 / 12 |
| required_with/invalid/Check | 4.86 | 384.20 | 79.00× | 0 / 9 |
| required_with/valid/AllIssues | 6.12 | 235.20 | 38.43× | 0 / 3 |
| required_with/valid/Check | 4.80 | 231.90 | 48.35× | 0 / 3 |
| required_with_all/invalid/AllIssues | 7.17 | 709.50 | 98.89× | 0 / 15 |
| required_with_all/invalid/Check | 5.00 | 548.00 | 109.67× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.99 | 266.80 | 44.52× | 0 / 3 |
| required_with_all/valid/Check | 4.86 | 264.30 | 54.35× | 0 / 3 |
| required_without/invalid/AllIssues | 7.18 | 489.00 | 68.12× | 0 / 11 |
| required_without/invalid/Check | 5.05 | 367.80 | 72.87× | 0 / 8 |
| required_without/valid/AllIssues | 6.32 | 247.20 | 39.10× | 0 / 3 |
| required_without/valid/Check | 5.06 | 234.90 | 46.41× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.79 | 470.40 | 69.29× | 0 / 12 |
| required_without_all/invalid/Check | 4.82 | 338.90 | 70.28× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.92 | 205.40 | 34.68× | 0 / 4 |
| required_without_all/valid/Check | 4.83 | 201.80 | 41.80× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.79 | 489.40 | 72.03× | 0 / 11 |
| skip_unless/invalid/Check | 4.86 | 352.60 | 72.49× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.22 | 209.60 | 33.70× | 0 / 2 |
| skip_unless/valid/Check | 4.79 | 203.80 | 42.58× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 79.20 | 664.60 | 8.39× | 0 / 14 |
| dive/invalid/Check | 34.56 | 598.40 | 17.31× | 0 / 13 |
| dive/valid/AllIssues | 38.40 | 379.60 | 9.89× | 0 / 7 |
| dive/valid/Check | 39.79 | 381.00 | 9.58× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.70 | 395.80 | 59.06× | 0 / 8 |
| excluded_with/invalid/Check | 4.69 | 306.50 | 65.39× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.01 | 179.00 | 29.76× | 0 / 2 |
| excluded_with/valid/Check | 4.82 | 177.40 | 36.82× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.79 | 587.60 | 86.55× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.65 | 423.80 | 91.14× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.95 | 239.40 | 40.21× | 0 / 3 |
| excluded_with_all/valid/Check | 5.03 | 235.50 | 46.84× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.67 | 346.10 | 51.88× | 0 / 8 |
| excluded_without/invalid/Check | 4.70 | 298.20 | 63.45× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.99 | 173.70 | 29.00× | 0 / 2 |
| excluded_without/valid/Check | 4.86 | 167.00 | 34.39× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.67 | 462.20 | 69.31× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.76 | 416.40 | 87.42× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.95 | 187.80 | 31.55× | 0 / 2 |
| excluded_without_all/valid/Check | 4.80 | 181.80 | 37.88× | 0 / 2 |
| gt/invalid/AllIssues | 45.00 | 565.80 | 12.57× | 0 / 12 |
| gt/invalid/Check | 10.61 | 507.10 | 47.79× | 0 / 11 |
| gt/valid/AllIssues | 10.53 | 172.60 | 16.39× | 0 / 2 |
| gt/valid/Check | 6.83 | 168.30 | 24.66× | 0 / 2 |
| gte/invalid/AllIssues | 6.64 | 216.40 | 32.60× | 0 / 4 |
| gte/invalid/Check | 4.67 | 166.00 | 35.54× | 0 / 3 |
| gte/valid/AllIssues | 5.72 | 50.89 | 8.90× | 0 / 0 |
| gte/valid/Check | 4.66 | 45.57 | 9.78× | 0 / 0 |
| len/invalid/AllIssues | 29.79 | 449.10 | 15.08× | 0 / 9 |
| len/invalid/Check | 14.18 | 398.40 | 28.10× | 0 / 8 |
| len/valid/AllIssues | 5.94 | 50.68 | 8.53× | 0 / 0 |
| len/valid/Check | 4.82 | 45.73 | 9.49× | 0 / 0 |
| lt/invalid/AllIssues | 6.58 | 212.20 | 32.23× | 0 / 4 |
| lt/invalid/Check | 4.74 | 161.00 | 33.99× | 0 / 3 |
| lte/invalid/AllIssues | 6.53 | 214.30 | 32.83× | 0 / 4 |
| lte/invalid/Check | 4.74 | 162.60 | 34.28× | 0 / 3 |
| min/invalid/AllIssues | 6.79 | 211.80 | 31.17× | 0 / 4 |
| min/invalid/Check | 4.84 | 171.40 | 35.44× | 0 / 3 |
| min/valid/AllIssues | 5.90 | 50.91 | 8.63× | 0 / 0 |
| min/valid/Check | 4.85 | 46.27 | 9.54× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.83 | 253.70 | 37.16× | 0 / 4 |
| omitempty/invalid/Check | 4.81 | 179.80 | 37.39× | 0 / 3 |
| omitempty/valid/AllIssues | 5.91 | 48.61 | 8.23× | 0 / 0 |
| omitempty/valid/Check | 4.75 | 43.70 | 9.20× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.67 | 236.80 | 35.52× | 0 / 4 |
| omitzero/invalid/Check | 4.81 | 184.70 | 38.40× | 0 / 3 |
| omitzero/valid/AllIssues | 5.91 | 48.95 | 8.29× | 0 / 0 |
| omitzero/valid/Check | 4.90 | 41.82 | 8.54× | 0 / 0 |
| required/invalid/AllIssues | 53.93 | 575.20 | 10.67× | 0 / 12 |
| required/invalid/Check | 23.78 | 524.90 | 22.07× | 0 / 11 |
| required/valid/AllIssues | 6.00 | 44.40 | 7.40× | 0 / 0 |
| required/valid/Check | 4.69 | 38.07 | 8.12× | 0 / 0 |
| required_if/invalid/AllIssues | 6.92 | 375.60 | 54.30× | 0 / 8 |
| required_if/invalid/Check | 4.83 | 333.10 | 68.95× | 0 / 7 |
| required_if/valid/AllIssues | 6.76 | 194.20 | 28.72× | 0 / 2 |
| required_if/valid/Check | 4.75 | 189.50 | 39.89× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.67 | 330.60 | 49.57× | 0 / 7 |
| required_unless/invalid/Check | 4.59 | 282.00 | 61.45× | 0 / 6 |
| required_unless/valid/AllIssues | 5.87 | 181.50 | 30.92× | 0 / 2 |
| required_unless/valid/Check | 4.79 | 183.40 | 38.26× | 0 / 2 |
| required_with/invalid/AllIssues | 6.59 | 380.60 | 57.75× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 327.40 | 70.80× | 0 / 8 |
| required_with/valid/AllIssues | 5.90 | 186.80 | 31.64× | 0 / 2 |
| required_with/valid/Check | 4.68 | 180.90 | 38.62× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.57 | 372.60 | 56.71× | 0 / 9 |
| required_with_all/invalid/Check | 4.68 | 327.90 | 70.11× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.01 | 189.90 | 31.61× | 0 / 2 |
| required_with_all/valid/Check | 4.75 | 180.80 | 38.03× | 0 / 2 |
| required_without/valid/AllIssues | 5.88 | 177.00 | 30.10× | 0 / 2 |
| required_without/valid/Check | 4.74 | 174.00 | 36.69× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.92 | 196.90 | 33.28× | 0 / 2 |
| required_without_all/valid/Check | 4.71 | 191.60 | 40.70× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.62 | 381.10 | 57.58× | 0 / 9 |
| skip_unless/invalid/Check | 4.62 | 317.90 | 68.76× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.04 | 172.20 | 28.50× | 0 / 1 |
| skip_unless/valid/Check | 4.84 | 172.40 | 35.65× | 0 / 1 |
| unique/invalid/AllIssues | 41.02 | 434.60 | 10.59× | 0 / 8 |
| unique/invalid/Check | 38.46 | 363.50 | 9.45× | 0 / 7 |
| unique/valid/AllIssues | 36.28 | 256.90 | 7.08× | 0 / 4 |
| unique/valid/Check | 36.03 | 253.20 | 7.03× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.50 | 576.10 | 76.81× | 0 / 14 |
| eqcsfield/invalid/Check | 5.81 | 463.90 | 79.86× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.93 | 207.70 | 29.99× | 0 / 2 |
| eqcsfield/valid/Check | 5.81 | 201.20 | 34.65× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.50 | 330.90 | 44.15× | 0 / 8 |
| eqfield/invalid/Check | 5.63 | 293.80 | 52.20× | 0 / 8 |
| eqfield/valid/AllIssues | 6.69 | 139.50 | 20.86× | 0 / 2 |
| eqfield/valid/Check | 5.77 | 133.90 | 23.19× | 0 / 2 |
| gt/invalid/AllIssues | 36.45 | 1022.00 | 28.04× | 0 / 31 |
| gt/invalid/Check | 17.96 | 874.10 | 48.67× | 0 / 28 |
| gt/valid/AllIssues | 26.44 | 122.20 | 4.62× | 0 / 1 |
| gt/valid/Check | 25.57 | 120.80 | 4.72× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.51 | 563.80 | 75.10× | 0 / 14 |
| gtcsfield/invalid/Check | 5.61 | 443.90 | 79.14× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.72 | 295.20 | 43.91× | 0 / 5 |
| gtcsfield/valid/Check | 5.64 | 292.10 | 51.75× | 0 / 5 |
| gte/invalid/AllIssues | 32.03 | 283.50 | 8.85× | 0 / 4 |
| gte/invalid/Check | 31.90 | 237.70 | 7.45× | 0 / 4 |
| gte/valid/AllIssues | 32.95 | 138.30 | 4.20× | 0 / 1 |
| gte/valid/Check | 32.12 | 132.30 | 4.12× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.48 | 572.20 | 76.53× | 0 / 14 |
| gtecsfield/invalid/Check | 5.81 | 457.60 | 78.75× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.83 | 307.50 | 45.04× | 0 / 5 |
| gtecsfield/valid/Check | 5.96 | 302.20 | 50.69× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.67 | 338.30 | 44.08× | 0 / 8 |
| gtefield/invalid/Check | 5.85 | 289.30 | 49.46× | 0 / 8 |
| gtefield/valid/AllIssues | 6.99 | 180.90 | 25.89× | 0 / 4 |
| gtefield/valid/Check | 5.82 | 173.60 | 29.81× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.62 | 365.40 | 47.93× | 0 / 8 |
| gtfield/invalid/Check | 5.98 | 304.30 | 50.90× | 0 / 8 |
| gtfield/valid/AllIssues | 6.94 | 181.70 | 26.17× | 0 / 4 |
| gtfield/valid/Check | 5.83 | 171.00 | 29.31× | 0 / 4 |
| lt/invalid/AllIssues | 32.16 | 272.70 | 8.48× | 0 / 4 |
| lt/invalid/Check | 32.05 | 236.80 | 7.39× | 0 / 4 |
| lt/valid/AllIssues | 33.78 | 141.90 | 4.20× | 0 / 1 |
| lt/valid/Check | 32.48 | 130.40 | 4.01× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.46 | 564.80 | 75.72× | 0 / 14 |
| ltcsfield/invalid/Check | 5.68 | 445.70 | 78.48× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.80 | 310.30 | 45.66× | 0 / 5 |
| ltcsfield/valid/Check | 5.74 | 295.70 | 51.53× | 0 / 5 |
| lte/invalid/AllIssues | 33.06 | 289.90 | 8.77× | 0 / 4 |
| lte/invalid/Check | 32.19 | 245.40 | 7.62× | 0 / 4 |
| lte/valid/AllIssues | 32.57 | 143.20 | 4.40× | 0 / 1 |
| lte/valid/Check | 32.65 | 136.60 | 4.18× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.50 | 583.20 | 77.76× | 0 / 14 |
| ltecsfield/invalid/Check | 5.91 | 455.20 | 77.04× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.76 | 298.70 | 44.15× | 0 / 5 |
| ltecsfield/valid/Check | 5.88 | 298.80 | 50.86× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.68 | 328.10 | 42.74× | 0 / 8 |
| ltefield/invalid/Check | 5.81 | 287.80 | 49.52× | 0 / 8 |
| ltefield/valid/AllIssues | 6.79 | 181.40 | 26.73× | 0 / 4 |
| ltefield/valid/Check | 5.79 | 179.80 | 31.03× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.63 | 346.50 | 45.38× | 0 / 8 |
| ltfield/invalid/Check | 5.93 | 293.90 | 49.54× | 0 / 8 |
| ltfield/valid/AllIssues | 6.95 | 175.50 | 25.27× | 0 / 4 |
| ltfield/valid/Check | 5.84 | 168.60 | 28.86× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.55 | 413.00 | 54.69× | 0 / 8 |
| necsfield/invalid/Check | 5.75 | 324.00 | 56.37× | 0 / 7 |
| necsfield/valid/AllIssues | 6.83 | 312.50 | 45.72× | 0 / 5 |
| necsfield/valid/Check | 5.65 | 300.60 | 53.18× | 0 / 5 |
| nefield/invalid/AllIssues | 7.57 | 291.70 | 38.52× | 0 / 5 |
| nefield/invalid/Check | 5.88 | 238.80 | 40.63× | 0 / 5 |
| nefield/valid/AllIssues | 6.81 | 164.60 | 24.18× | 0 / 4 |
| nefield/valid/Check | 5.77 | 164.00 | 28.42× | 0 / 4 |
| required/invalid/AllIssues | 27.74 | 583.00 | 21.02× | 0 / 13 |
| required/invalid/Check | 26.48 | 492.30 | 18.59× | 0 / 11 |
| required/valid/AllIssues | 14.24 | 150.20 | 10.55× | 0 / 2 |
| required/valid/Check | 13.46 | 147.90 | 10.99× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.54× / — | 3.05× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 20.52× / 45.07× | 17.25× / 35.59× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.63× / 40.55× | 18.85× / 32.96× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.54× / 13.64× | 6.83× / 14.34× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.48× / 17.05× | 4.65× / 16.33× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.81× / 42.08× | 20.82× / 30.12× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.29× / 5.33× | 6.61× / 5.84× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 6.16× / 22.67× | 5.66× / 24.56× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.78× / 6.58× | 3.49× / 10.48× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.83× / 43.21× | 7.84× / 33.20× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.00× / 84.14× | 43.97× / 21.96× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.47× / 43.87× | 15.40× / 40.30× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.16× / 34.24× | 7.74× / 31.18× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.91× / 34.76× | 7.67× / 27.56× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.54× / 35.89× | 8.63× / 27.65× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.41× / — | 8.99× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.89× / 80.69× | 40.12× / 74.81× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.62× / 77.61× | 36.39× / 70.76× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.47× / 88.35× | 41.19× / 79.05× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 61.68× / 104.24× | 48.28× / 88.17× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.33× / 78.89× | 40.99× / 74.48× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.45× / 100.52× | 44.47× / 86.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.08× / 23.52× | 5.82× / 21.60× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.27× / 15.49× | 2.40× / 14.87× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.03× / 235.56× | 8.19× / 33.02× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.81× / 38.22× | 11.71× / 29.14× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.54× / 36.26× | 9.08× / 28.45× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.51× / 35.77× | 9.10× / 28.69× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.12× / 46.31× | 18.55× / 37.42× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.43× / 15.96× | 16.32× / 14.88× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.39× / 18.07× | 3.75× / 18.23× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.76× / 6.59× | 1.91× / 7.00× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.34× / 44.30× | 8.36× / 21.40× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.61× / 29.88× | 6.49× / 25.40× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.24× / 35.52× | 7.82× / 25.85× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.67× / 35.33× | 10.96× / 29.50× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.39× / 35.77× | 9.20× / 28.54× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.42× / 36.63× | 9.15× / 27.15× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.99× / 32.54× | 8.93× / 28.97× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.46× / 28.89× | 4.59× / 24.82× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.80× / 37.88× | 8.67× / 26.37× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.95× / — | 9.75× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.76× / 39.79× | 12.38× / 31.16× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.78× / 35.56× | 14.33× / 29.70× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.72× / 42.51× | 7.02× / 34.55× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.31× / — | 4.62× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.56× / 40.58× | 6.65× / 30.37× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.63× / 35.53× | 8.71× / 28.16× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.56× / 43.11× | 17.50× / 33.97× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.62× / 38.60× | 10.52× / 26.63× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 42.35× / 82.78× | 37.66× / 81.04× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 46.02× / 83.81× | 37.38× / 69.48× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 48.35× / 79.00× | 38.43× / 71.04× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.35× / 109.67× | 44.52× / 98.89× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 46.41× / 72.87× | 39.10× / 68.12× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.80× / 70.28× | 34.68× / 69.29× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.58× / 72.49× | 33.70× / 72.03× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.73× / 33.92× | 7.80× / 27.32× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.33× / 34.25× | 7.54× / 25.63× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.03× / 35.47× | 17.89× / 29.70× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.85× / 29.69× | 6.69× / 25.52× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.64× / 23.23× | 10.88× / 22.80× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.11× / 23.16× | 11.03× / 22.32× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.72%** of runtime statements. The union with the new upstream and core tests covers **97.72%** (0 additional statements out of 747). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 79.20 | 8.39× | 0 | False |
| Maps/required/invalid/AllIssues | 53.93 | 10.67× | 0 | False |
| Rules/gt/invalid/AllIssues | 46.15 | 33.02× | 0 | False |
| Maps/gt/invalid/AllIssues | 45.00 | 12.57× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 44.33 | 4.65× | 0 | False |
| Rules/email/valid/AllIssues | 43.62 | 15.40× | 0 | False |
| Rules/boolean/invalid/AllIssues | 41.72 | 5.84× | 2 | False |
| Maps/unique/invalid/AllIssues | 41.02 | 10.59× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 113.10 | 15.11× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 92.76 | 8.58× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 89.59 | 12.99× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 84.58 | 12.43× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.69 | 10.36× | 1 | False |
| TestMapStructNamespace/invalid/AllIssues | 70.21 | 11.96× | 1 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 69.73 | 14.56× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 69.19 | 8.54× | 1 | False |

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
  --milestone 'Sorted map key buffers' docs/upstream-map-buffer-cases-2026-10-12.json \
  --milestone 'Invalid email syntax speed' docs/upstream-email-reject-cases-2026-10-12.json \
  --milestone 'Map uniqueness speed' docs/upstream-map-unique-cases-2026-10-12.json \
  --milestone 'Diagnostic path escaping' docs/upstream-paths-replacer-cases-2026-10-12.json \
  --milestone 'Paired slice index paths' docs/upstream-index-paths-final-cases-2026-10-12.json \
  --milestone 'Map entry path reuse' docs/upstream-map-paths-cases-2026-10-12.json \
  --milestone 'Short index path buffer' docs/upstream-index-buffer-cases-2026-10-12.json \
  --milestone 'Small map ordering' docs/upstream-small-map-sort-pair-cases-2026-10-12.json \
  --milestone 'Small map entry traversal' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Small map iterator stop' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Direct index byte stores' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Known map key counts' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Fixed map key checks' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Fixed map key diagnostics' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Cached nested map issue paths' docs/upstream-three-map-values-cases-2026-10-12.json \
  --current-label 'Cached paired index issue paths' \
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
