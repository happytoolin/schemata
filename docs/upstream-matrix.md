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
| dive/invalid | 22.16 | 563.00 | 25.41× | 1 / 19 |
| dive/valid | 2.85 | 360.90 | 126.59× | 0 / 11 |
| empty | 1.92 | 33.51 | 17.50× | 0 / 0 |
| integer_bounds/high | 2.37 | 282.10 | 118.88× | 0 / 8 |
| integer_bounds/low | 2.35 | 259.50 | 110.38× | 0 / 8 |
| integer_bounds/valid | 1.92 | 95.95 | 50.08× | 0 / 1 |
| length/invalid | 3.60 | 264.90 | 73.67× | 0 / 8 |
| length/valid | 5.14 | 84.70 | 16.48× | 0 / 1 |
| multiple_rules/valid | 4.67 | 148.00 | 31.67× | 0 / 1 |
| nested/invalid | 3.86 | 771.90 | 200.03× | 0 / 21 |
| nested/nil | 2.57 | 212.40 | 82.68× | 0 / 6 |
| nested/valid | 2.32 | 319.80 | 138.02× | 0 / 8 |
| required_pointers/nil | 3.64 | 537.80 | 147.83× | 0 / 16 |
| required_pointers/zero | 2.07 | 209.70 | 101.26× | 0 / 6 |
| required_slice/nil | 2.52 | 265.70 | 105.35× | 0 / 8 |
| required_slice/valid | 1.90 | 81.43 | 42.90× | 0 / 1 |
| required_values/invalid | 3.58 | 668.60 | 187.02× | 0 / 22 |
| required_values/valid | 2.05 | 155.40 | 75.80× | 0 / 3 |
| siblings/invalid | 2.48 | 332.30 | 133.78× | 0 / 11 |
| siblings/valid | 1.91 | 164.00 | 86.09× | 0 / 4 |
| slice_bounds/empty | 2.37 | 274.10 | 115.65× | 0 / 8 |
| slice_bounds/long | 2.34 | 289.60 | 123.60× | 0 / 8 |
| slice_bounds/valid | 1.92 | 111.50 | 57.95× | 0 / 1 |
| string_bounds/empty | 3.57 | 266.60 | 74.68× | 0 / 8 |
| string_bounds/long | 6.64 | 296.30 | 44.60× | 0 / 8 |
| string_bounds/valid | 4.90 | 107.00 | 21.85× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.66 | 448.50 | 67.39× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.59 | 303.00 | 65.94× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.28 | 145.80 | 27.61× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.49 | 136.70 | 30.47× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 75.28 | 2622.00 | 34.83× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.14 | 1704.00 | 331.20× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 28.02 | 863.20 | 30.81× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.88 | 582.70 | 119.45× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.60 | 367.90 | 55.74× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.59 | 209.70 | 45.65× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.59 | 69.46 | 12.43× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.63 | 64.09 | 13.84× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.75 | 386.30 | 49.82× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.59 | 233.70 | 41.78× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.03 | 97.06 | 13.80× | 0 / 1 |
| TestChangeTag/valid/Check | 5.76 | 90.67 | 15.73× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.60 | 473.40 | 18.49× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 25.03 | 301.50 | 12.05× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.74 | 160.80 | 10.22× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 16.16 | 154.30 | 9.55× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.12 | 439.90 | 54.15× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.50 | 285.90 | 43.99× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.85 | 147.90 | 18.85× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.51 | 140.90 | 21.65× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.42 | 701.40 | 94.53× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.83 | 530.20 | 91.02× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.69 | 384.60 | 57.46× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.92 | 386.10 | 65.20× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.47 | 677.20 | 90.63× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.85 | 546.90 | 93.54× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.77 | 389.90 | 57.56× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.99 | 395.50 | 66.05× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.71 | 1384.00 | 158.86× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.81 | 785.30 | 163.23× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.45 | 66.41 | 12.19× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.50 | 62.63 | 13.91× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.06 | 111.50 | 18.41× | 0 / 1 |
| TestDurationType/valid/Check | 4.91 | 106.50 | 21.68× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.86 | 447.10 | 65.21× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.07 | 297.50 | 58.66× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.93 | 150.50 | 25.38× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.26 | 145.40 | 27.64× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 7.07 | 458.70 | 64.85× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.93 | 310.10 | 62.93× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.14 | 151.70 | 24.71× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.92 | 142.70 | 28.98× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.88 | 669.70 | 97.28× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.27 | 530.10 | 100.55× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.15 | 314.50 | 51.15× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.00 | 314.60 | 62.87× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.84 | 593.00 | 86.66× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.86 | 436.80 | 89.90× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.98 | 261.00 | 43.62× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.75 | 265.60 | 55.90× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.28 | 3364.00 | 327.24× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.76 | 3139.00 | 659.73× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.30 | 2120.00 | 336.40× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.87 | 2089.00 | 428.78× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.68 | 4643.00 | 434.74× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.78 | 4036.00 | 844.00× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.29 | 2431.00 | 386.43× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.63 | 2027.00 | 438.08× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.75 | 3477.00 | 323.44× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.69 | 3102.00 | 660.84× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.36 | 2052.00 | 322.69× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.69 | 1782.00 | 379.96× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.30 | 4631.00 | 409.82× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 5.52 | 4205.00 | 761.78× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.37 | 2076.00 | 325.70× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.72 | 1968.00 | 416.60× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 18.32 | 485.60 | 26.51× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.73 | 317.70 | 21.57× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.42 | 166.00 | 6.53× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.31 | 159.10 | 6.54× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.33 | 475.10 | 57.03× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.88 | 289.70 | 42.14× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 8.03 | 154.20 | 19.20× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.76 | 138.70 | 20.52× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.88 | 365.00 | 53.04× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.60 | 198.80 | 43.24× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.89 | 84.18 | 14.30× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.73 | 82.35 | 17.41× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.27 | 608.50 | 35.23× | 0 / 16 |
| TestGtField/invalid/Check | 15.89 | 418.30 | 26.32× | 0 / 11 |
| TestGtField/valid/AllIssues | 17.25 | 274.00 | 15.88× | 0 / 4 |
| TestGtField/valid/Check | 15.38 | 266.80 | 17.35× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.48 | 578.20 | 28.23× | 0 / 16 |
| TestGteField/invalid/Check | 17.79 | 427.80 | 24.05× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.77 | 253.90 | 17.19× | 0 / 4 |
| TestGteField/valid/Check | 13.64 | 236.90 | 17.37× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 117.70 | 4031.00 | 34.25× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.95 | 2418.00 | 488.48× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.40 | 138.30 | 25.62× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.51 | 132.70 | 29.44× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.11 | 565.80 | 79.53× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.01 | 364.90 | 72.85× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.36 | 211.40 | 33.27× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.18 | 212.30 | 41.00× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.60 | 417.40 | 54.91× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.88 | 250.10 | 51.23× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.18 | 92.71 | 15.00× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.83 | 86.79 | 17.95× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.16 | 433.90 | 30.64× | 0 / 12 |
| TestIsGt/invalid/Check | 12.66 | 267.20 | 21.11× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.92 | 123.50 | 8.87× | 0 / 1 |
| TestIsGt/valid/Check | 12.65 | 114.20 | 9.03× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.43 | 445.80 | 24.19× | 0 / 12 |
| TestIsGte/invalid/Check | 17.17 | 290.80 | 16.94× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.74 | 118.40 | 10.09× | 0 / 1 |
| TestIsGte/valid/Check | 10.81 | 113.30 | 10.48× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.33 | 435.00 | 30.36× | 0 / 12 |
| TestIsLt/invalid/Check | 12.61 | 268.20 | 21.27× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.48 | 124.70 | 9.25× | 0 / 1 |
| TestIsLt/valid/Check | 12.63 | 117.30 | 9.29× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.22 | 422.10 | 23.17× | 0 / 12 |
| TestIsLte/invalid/Check | 16.96 | 280.30 | 16.53× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.72 | 120.10 | 10.25× | 0 / 1 |
| TestIsLte/valid/Check | 10.47 | 117.30 | 11.20× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.11 | 505.80 | 71.13× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.27 | 363.80 | 69.08× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.11 | 193.20 | 31.60× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.96 | 189.80 | 38.30× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.60 | 390.40 | 59.19× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.61 | 225.10 | 48.88× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.76 | 95.02 | 16.51× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.64 | 88.06 | 18.99× | 0 / 1 |
| TestKeys/invalid/AllIssues | 111.50 | 1765.00 | 15.83× | 1 / 38 |
| TestKeys/invalid/Check | 5.46 | 1509.00 | 276.32× | 0 / 37 |
| TestKeys/valid/AllIssues | 58.45 | 1012.00 | 17.31× | 0 / 22 |
| TestKeys/valid/Check | 12.75 | 987.60 | 77.46× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.83 | 388.30 | 56.83× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.72 | 231.00 | 48.90× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.91 | 91.21 | 15.43× | 0 / 1 |
| TestLenValidation/valid/Check | 4.70 | 85.19 | 18.13× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.73 | 350.50 | 61.21× | 0 / 8 |
| TestLookup/valid/Check | 4.71 | 341.30 | 72.43× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.25 | 579.40 | 33.59× | 0 / 16 |
| TestLtField/invalid/Check | 9.43 | 402.80 | 42.71× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.71 | 267.10 | 15.98× | 0 / 4 |
| TestLtField/valid/Check | 15.38 | 255.20 | 16.59× | 0 / 4 |
| TestLteField/invalid/AllIssues | 20.17 | 615.50 | 30.52× | 0 / 16 |
| TestLteField/invalid/Check | 10.93 | 429.20 | 39.27× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.79 | 245.80 | 16.62× | 0 / 4 |
| TestLteField/valid/Check | 13.82 | 242.20 | 17.53× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 85.99 | 981.30 | 11.41× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 33.24 | 888.90 | 26.74× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.56 | 893.70 | 20.06× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 37.10 | 891.50 | 24.03× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.27 | 324.90 | 9.77× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.58 | 321.90 | 9.59× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 63.99 | 529.90 | 8.28× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.52 | 499.00 | 16.90× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 33.52 | 351.40 | 10.48× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.96 | 340.60 | 10.33× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.89 | 104.10 | 13.19× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 8.03 | 102.60 | 12.78× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 103.60 | 896.10 | 8.65× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 30.15 | 853.50 | 28.31× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.88 | 631.90 | 10.73× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 61.54 | 629.40 | 10.23× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 41.58 | 489.80 | 11.78× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.97 | 449.20 | 16.06× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 35.49 | 326.80 | 9.21× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 32.78 | 303.10 | 9.25× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 77.90 | 682.50 | 8.76× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.70 | 663.40 | 23.11× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 37.56 | 366.80 | 9.77× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.74 | 395.30 | 10.76× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 30.69 | 290.20 | 9.46× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 31.34 | 287.90 | 9.19× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 63.88 | 554.30 | 8.68× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 30.58 | 486.90 | 15.92× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 35.53 | 334.10 | 9.40× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 33.50 | 341.30 | 10.19× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 69.73 | 575.00 | 8.25× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 31.37 | 501.10 | 15.97× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 70.10 | 606.90 | 8.66× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.10 | 570.30 | 17.23× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 35.34 | 399.50 | 11.30× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 34.90 | 419.70 | 12.03× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 69.45 | 854.60 | 12.31× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.79 | 808.40 | 26.26× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 61.46 | 613.90 | 9.99× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 28.51 | 508.50 | 17.84× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 82.93 | 880.00 | 10.61× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 37.78 | 841.80 | 22.28× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 64.95 | 594.70 | 9.16× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 29.46 | 534.80 | 18.15× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.68 | 428.80 | 64.21× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.68 | 257.20 | 54.97× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.90 | 100.60 | 17.04× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.70 | 98.16 | 20.90× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.87 | 432.80 | 62.97× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.82 | 260.30 | 53.96× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.93 | 124.60 | 21.02× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.81 | 116.90 | 24.29× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.60 | 398.80 | 60.40× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.77 | 247.50 | 51.85× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.94 | 97.49 | 16.41× | 0 / 1 |
| TestMinValidation/valid/Check | 4.76 | 88.89 | 18.68× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.00 | 1098.00 | 35.42× | 1 / 27 |
| TestNameNamespace/invalid/Check | 5.00 | 642.30 | 128.33× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.59 | 492.70 | 74.73× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.83 | 475.80 | 98.41× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.84 | 551.70 | 80.69× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 5.09 | 382.60 | 75.17× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.98 | 275.60 | 46.12× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.94 | 280.70 | 56.83× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.66 | 370.90 | 55.67× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.67 | 189.50 | 40.59× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.59 | 119.00 | 21.30× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.93 | 122.40 | 24.81× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.94 | 478.70 | 53.58× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.99 | 322.30 | 46.11× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.32 | 150.90 | 7.81× | 0 / 1 |
| TestOmitZero/valid/Check | 18.23 | 150.00 | 8.23× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.74 | 295.60 | 43.84× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.79 | 241.80 | 50.49× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.88 | 74.59 | 12.69× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 5.04 | 69.06 | 13.70× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.75 | 414.70 | 61.48× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.77 | 260.80 | 54.71× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.94 | 113.90 | 19.17× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.79 | 108.20 | 22.60× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.85 | 442.70 | 64.67× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.89 | 283.70 | 57.99× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.55 | 58.02 | 10.45× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.66 | 50.80 | 10.89× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.67 | 118.90 | 20.97× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.64 | 114.50 | 24.68× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.80 | 725.50 | 106.68× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.73 | 555.40 | 117.32× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.78 | 555.70 | 82.01× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.79 | 486.30 | 101.46× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.78 | 316.20 | 54.69× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.82 | 311.30 | 64.54× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.81 | 366.00 | 53.75× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.71 | 224.50 | 47.62× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.92 | 88.86 | 15.02× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.67 | 78.49 | 16.80× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.72 | 712.40 | 106.08× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.86 | 573.90 | 118.11× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.01 | 258.30 | 42.96× | 0 / 5 |
| TestRequiredUnless/valid/Check | 5.01 | 250.90 | 50.05× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.52 | 2065.00 | 316.86× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.24 | 2015.00 | 384.32× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.74 | 1843.00 | 210.92× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.59 | 1598.00 | 285.97× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.29 | 733.00 | 100.62× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.09 | 712.30 | 116.96× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.93 | 322.40 | 54.40× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.88 | 320.70 | 65.69× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.88 | 320.40 | 54.45× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.85 | 313.10 | 64.57× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.68 | 610.20 | 91.35× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.89 | 463.20 | 94.67× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.77 | 456.20 | 67.37× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.93 | 293.10 | 59.49× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.71 | 144.70 | 25.36× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.64 | 140.10 | 30.19× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.70 | 469.10 | 70.00× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.66 | 291.10 | 62.41× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.72 | 147.10 | 25.71× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.81 | 139.80 | 29.07× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.35 | 2184.00 | 233.53× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.75 | 1222.00 | 257.26× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.33 | 368.10 | 58.17× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.01 | 363.20 | 72.54× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.94 | 3638.00 | 304.69× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.86 | 1778.00 | 365.77× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.52 | 500.80 | 76.85× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.85 | 476.10 | 98.12× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.46 | 2214.00 | 233.96× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.63 | 1271.00 | 274.28× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.54 | 359.70 | 55.04× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.78 | 375.00 | 78.39× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 134.90 | 1154.00 | 8.55× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 52.70 | 1135.00 | 21.54× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 69.99 | 972.20 | 13.89× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.88 | 987.50 | 14.99× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 7.26 | 404.70 | 55.71× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.83 | 273.50 | 56.65× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 8.29 | 415.90 | 50.14× | 0 / 12 |
| TestTranslations/invalid/Check | 5.79 | 256.70 | 44.30× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.28 | 495.60 | 68.08× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.90 | 309.40 | 63.12× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.98 | 214.70 | 35.92× | 0 / 3 |
| TestValuerInterface/valid/Check | 5.33 | 220.40 | 41.32× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 7.03 | 216.90 | 30.84× | 0 / 3 |
| eq/invalid/Check | 4.86 | 188.50 | 38.78× | 0 / 3 |
| eq/valid/AllIssues | 6.28 | 60.65 | 9.65× | 0 / 0 |
| eq/valid/Check | 5.51 | 57.11 | 10.36× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.75 | 205.60 | 30.48× | 0 / 3 |
| eqfield/invalid/Check | 4.86 | 179.50 | 36.96× | 0 / 3 |
| eqfield/valid/AllIssues | 6.01 | 53.94 | 8.97× | 0 / 0 |
| eqfield/valid/Check | 5.13 | 48.92 | 9.54× | 0 / 0 |
| gt/invalid/AllIssues | 6.71 | 191.00 | 28.44× | 0 / 3 |
| gt/invalid/Check | 4.92 | 177.90 | 36.20× | 0 / 3 |
| gt/valid/AllIssues | 5.88 | 56.20 | 9.56× | 0 / 0 |
| gt/valid/Check | 4.81 | 55.33 | 11.50× | 0 / 0 |
| gte/invalid/AllIssues | 6.89 | 198.20 | 28.76× | 0 / 3 |
| gte/invalid/Check | 4.73 | 182.60 | 38.61× | 0 / 3 |
| gte/valid/AllIssues | 5.88 | 67.29 | 11.45× | 0 / 0 |
| gte/valid/Check | 4.73 | 62.51 | 13.21× | 0 / 0 |
| gtefield/invalid/AllIssues | 7.06 | 203.70 | 28.86× | 0 / 3 |
| gtefield/invalid/Check | 4.87 | 180.80 | 37.11× | 0 / 3 |
| gtefield/valid/AllIssues | 5.95 | 54.37 | 9.13× | 0 / 0 |
| gtefield/valid/Check | 5.03 | 47.57 | 9.46× | 0 / 0 |
| gtfield/invalid/AllIssues | 7.05 | 202.90 | 28.80× | 0 / 3 |
| gtfield/invalid/Check | 4.78 | 171.50 | 35.88× | 0 / 3 |
| gtfield/valid/AllIssues | 6.03 | 55.73 | 9.24× | 0 / 0 |
| gtfield/valid/Check | 4.74 | 48.52 | 10.24× | 0 / 0 |
| len/invalid/AllIssues | 7.39 | 210.90 | 28.54× | 0 / 3 |
| len/invalid/Check | 4.96 | 173.90 | 35.05× | 0 / 3 |
| len/valid/AllIssues | 6.13 | 56.64 | 9.24× | 0 / 0 |
| len/valid/Check | 5.16 | 56.65 | 10.99× | 0 / 0 |
| lt/invalid/AllIssues | 6.82 | 203.80 | 29.90× | 0 / 3 |
| lt/invalid/Check | 4.71 | 182.50 | 38.71× | 0 / 3 |
| lt/valid/AllIssues | 5.94 | 63.24 | 10.65× | 0 / 0 |
| lt/valid/Check | 4.78 | 57.88 | 12.11× | 0 / 0 |
| lte/invalid/AllIssues | 6.82 | 209.10 | 30.68× | 0 / 3 |
| lte/invalid/Check | 4.70 | 179.60 | 38.18× | 0 / 3 |
| lte/valid/AllIssues | 5.82 | 64.30 | 11.04× | 0 / 0 |
| lte/valid/Check | 4.77 | 58.81 | 12.34× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.65 | 193.80 | 29.16× | 0 / 3 |
| ltefield/invalid/Check | 4.76 | 169.50 | 35.59× | 0 / 3 |
| ltefield/valid/AllIssues | 5.85 | 53.01 | 9.06× | 0 / 0 |
| ltefield/valid/Check | 4.77 | 48.13 | 10.09× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.84 | 194.10 | 28.37× | 0 / 3 |
| ltfield/invalid/Check | 4.96 | 176.00 | 35.52× | 0 / 3 |
| ltfield/valid/AllIssues | 6.16 | 55.27 | 8.98× | 0 / 0 |
| ltfield/valid/Check | 4.91 | 47.78 | 9.74× | 0 / 0 |
| max/invalid/AllIssues | 6.84 | 208.30 | 30.44× | 0 / 3 |
| max/invalid/Check | 4.74 | 200.30 | 42.26× | 0 / 3 |
| max/valid/AllIssues | 5.80 | 64.76 | 11.16× | 0 / 0 |
| max/valid/Check | 4.78 | 64.93 | 13.60× | 0 / 0 |
| min/invalid/AllIssues | 6.97 | 223.90 | 32.12× | 0 / 3 |
| min/invalid/Check | 4.69 | 188.70 | 40.23× | 0 / 3 |
| min/valid/AllIssues | 6.57 | 70.37 | 10.72× | 0 / 0 |
| min/valid/Check | 4.66 | 63.26 | 13.58× | 0 / 0 |
| ne/invalid/AllIssues | 6.84 | 192.90 | 28.20× | 0 / 3 |
| ne/invalid/Check | 4.98 | 174.30 | 35.00× | 0 / 3 |
| ne/valid/AllIssues | 5.83 | 57.18 | 9.80× | 0 / 0 |
| ne/valid/Check | 4.82 | 53.27 | 11.06× | 0 / 0 |
| nefield/invalid/AllIssues | 6.92 | 190.60 | 27.53× | 0 / 3 |
| nefield/invalid/Check | 4.93 | 197.80 | 40.10× | 0 / 3 |
| nefield/valid/AllIssues | 5.92 | 53.82 | 9.09× | 0 / 0 |
| nefield/valid/Check | 4.72 | 48.03 | 10.18× | 0 / 0 |
| omitempty/valid/AllIssues | 5.79 | 47.70 | 8.24× | 0 / 0 |
| omitempty/valid/Check | 4.75 | 41.67 | 8.77× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 7.13 | 527.00 | 73.91× | 0 / 12 |
| excluded_if/invalid/Check | 4.92 | 428.30 | 87.04× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.92 | 238.40 | 40.28× | 0 / 3 |
| excluded_if/valid/Check | 4.98 | 239.80 | 48.11× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.85 | 491.10 | 71.71× | 0 / 12 |
| excluded_unless/invalid/Check | 4.92 | 376.80 | 76.66× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.98 | 217.40 | 36.37× | 0 / 3 |
| excluded_unless/valid/Check | 4.80 | 211.90 | 44.13× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.86 | 517.10 | 75.41× | 0 / 12 |
| excluded_with/invalid/Check | 4.78 | 400.30 | 83.80× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.97 | 231.60 | 38.77× | 0 / 3 |
| excluded_with/valid/Check | 4.77 | 232.80 | 48.82× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.88 | 630.90 | 91.63× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.93 | 505.20 | 102.54× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.90 | 287.10 | 48.68× | 0 / 4 |
| excluded_with_all/valid/Check | 4.92 | 285.00 | 57.88× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.97 | 498.30 | 71.50× | 0 / 12 |
| excluded_without/invalid/Check | 4.79 | 374.40 | 78.16× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.92 | 241.90 | 40.89× | 0 / 3 |
| excluded_without/valid/Check | 4.73 | 238.80 | 50.46× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.87 | 670.40 | 97.54× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.79 | 474.20 | 99.00× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.97 | 263.30 | 44.11× | 0 / 3 |
| excluded_without_all/valid/Check | 4.77 | 259.40 | 54.35× | 0 / 3 |
| required_if/invalid/AllIssues | 6.79 | 533.90 | 78.67× | 0 / 12 |
| required_if/invalid/Check | 4.97 | 413.20 | 83.11× | 0 / 9 |
| required_if/valid/AllIssues | 5.92 | 220.80 | 37.29× | 0 / 2 |
| required_if/valid/Check | 4.81 | 219.20 | 45.59× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.83 | 517.90 | 75.81× | 0 / 12 |
| required_unless/invalid/Check | 4.87 | 396.70 | 81.44× | 0 / 9 |
| required_unless/valid/AllIssues | 6.14 | 224.30 | 36.54× | 0 / 3 |
| required_unless/valid/Check | 4.85 | 216.10 | 44.58× | 0 / 3 |
| required_with/invalid/AllIssues | 6.89 | 502.70 | 72.91× | 0 / 12 |
| required_with/invalid/Check | 4.89 | 396.40 | 81.00× | 0 / 9 |
| required_with/valid/AllIssues | 5.90 | 222.50 | 37.72× | 0 / 3 |
| required_with/valid/Check | 4.78 | 217.80 | 45.58× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.86 | 672.00 | 97.93× | 0 / 15 |
| required_with_all/invalid/Check | 4.88 | 565.30 | 115.77× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.89 | 260.10 | 44.15× | 0 / 3 |
| required_with_all/valid/Check | 4.81 | 260.30 | 54.08× | 0 / 3 |
| required_without/invalid/AllIssues | 7.08 | 498.90 | 70.52× | 0 / 11 |
| required_without/invalid/Check | 5.07 | 368.10 | 72.63× | 0 / 8 |
| required_without/valid/AllIssues | 6.22 | 241.30 | 38.79× | 0 / 3 |
| required_without/valid/Check | 5.07 | 230.30 | 45.42× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.67 | 455.80 | 68.34× | 0 / 12 |
| required_without_all/invalid/Check | 4.73 | 339.20 | 71.67× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.88 | 199.00 | 33.86× | 0 / 4 |
| required_without_all/valid/Check | 4.75 | 191.60 | 40.36× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.78 | 482.50 | 71.14× | 0 / 11 |
| skip_unless/invalid/Check | 4.73 | 354.70 | 74.97× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.86 | 203.40 | 34.74× | 0 / 2 |
| skip_unless/valid/Check | 4.79 | 202.50 | 42.23× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 80.01 | 661.40 | 8.27× | 0 / 14 |
| dive/invalid/Check | 34.41 | 600.60 | 17.45× | 0 / 13 |
| dive/valid/AllIssues | 38.13 | 378.30 | 9.92× | 0 / 7 |
| dive/valid/Check | 36.73 | 374.20 | 10.19× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.66 | 358.80 | 53.85× | 0 / 8 |
| excluded_with/invalid/Check | 4.65 | 312.30 | 67.15× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.86 | 172.60 | 29.47× | 0 / 2 |
| excluded_with/valid/Check | 4.78 | 175.60 | 36.73× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.53 | 463.60 | 71.02× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.60 | 430.90 | 93.74× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.89 | 233.40 | 39.61× | 0 / 3 |
| excluded_with_all/valid/Check | 4.80 | 232.00 | 48.28× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.68 | 341.40 | 51.10× | 0 / 8 |
| excluded_without/invalid/Check | 4.58 | 298.00 | 65.02× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.91 | 166.70 | 28.21× | 0 / 2 |
| excluded_without/valid/Check | 4.70 | 162.60 | 34.63× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.76 | 445.20 | 65.90× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.71 | 425.60 | 90.36× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.88 | 181.60 | 30.88× | 0 / 2 |
| excluded_without_all/valid/Check | 4.67 | 177.90 | 38.12× | 0 / 2 |
| gt/invalid/AllIssues | 44.27 | 559.40 | 12.64× | 0 / 12 |
| gt/invalid/Check | 10.45 | 483.60 | 46.28× | 0 / 11 |
| gt/valid/AllIssues | 10.51 | 168.60 | 16.04× | 0 / 2 |
| gt/valid/Check | 6.79 | 162.50 | 23.92× | 0 / 2 |
| gte/invalid/AllIssues | 6.54 | 214.60 | 32.82× | 0 / 4 |
| gte/invalid/Check | 4.65 | 163.90 | 35.24× | 0 / 3 |
| gte/valid/AllIssues | 5.61 | 49.89 | 8.90× | 0 / 0 |
| gte/valid/Check | 4.64 | 44.79 | 9.66× | 0 / 0 |
| len/invalid/AllIssues | 29.70 | 429.50 | 14.46× | 0 / 9 |
| len/invalid/Check | 13.81 | 367.00 | 26.57× | 0 / 8 |
| len/valid/AllIssues | 5.84 | 50.01 | 8.57× | 0 / 0 |
| len/valid/Check | 4.74 | 45.68 | 9.64× | 0 / 0 |
| lt/invalid/AllIssues | 6.54 | 211.70 | 32.37× | 0 / 4 |
| lt/invalid/Check | 4.74 | 162.20 | 34.25× | 0 / 3 |
| lte/invalid/AllIssues | 6.70 | 214.90 | 32.09× | 0 / 4 |
| lte/invalid/Check | 4.95 | 179.80 | 36.31× | 0 / 3 |
| min/invalid/AllIssues | 6.72 | 219.20 | 32.62× | 0 / 4 |
| min/invalid/Check | 4.91 | 168.50 | 34.29× | 0 / 3 |
| min/valid/AllIssues | 5.85 | 50.91 | 8.70× | 0 / 0 |
| min/valid/Check | 4.88 | 46.11 | 9.44× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.79 | 234.40 | 34.54× | 0 / 4 |
| omitempty/invalid/Check | 4.79 | 174.70 | 36.51× | 0 / 3 |
| omitempty/valid/AllIssues | 5.86 | 47.93 | 8.18× | 0 / 0 |
| omitempty/valid/Check | 4.76 | 43.17 | 9.07× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.60 | 230.10 | 34.88× | 0 / 4 |
| omitzero/invalid/Check | 4.68 | 178.00 | 37.99× | 0 / 3 |
| omitzero/valid/AllIssues | 5.78 | 46.36 | 8.02× | 0 / 0 |
| omitzero/valid/Check | 4.81 | 41.53 | 8.63× | 0 / 0 |
| required/invalid/AllIssues | 54.21 | 565.80 | 10.44× | 0 / 12 |
| required/invalid/Check | 23.38 | 498.50 | 21.32× | 0 / 11 |
| required/valid/AllIssues | 5.87 | 43.88 | 7.48× | 0 / 0 |
| required/valid/Check | 4.63 | 38.57 | 8.33× | 0 / 0 |
| required_if/invalid/AllIssues | 6.89 | 390.90 | 56.77× | 0 / 8 |
| required_if/invalid/Check | 4.77 | 323.80 | 67.94× | 0 / 7 |
| required_if/valid/AllIssues | 6.78 | 195.90 | 28.89× | 0 / 2 |
| required_if/valid/Check | 4.63 | 186.90 | 40.33× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.60 | 321.70 | 48.74× | 0 / 7 |
| required_unless/invalid/Check | 4.55 | 277.90 | 61.12× | 0 / 6 |
| required_unless/valid/AllIssues | 5.80 | 178.30 | 30.75× | 0 / 2 |
| required_unless/valid/Check | 4.69 | 177.00 | 37.75× | 0 / 2 |
| required_with/invalid/AllIssues | 6.45 | 369.90 | 57.31× | 0 / 9 |
| required_with/invalid/Check | 4.59 | 314.20 | 68.42× | 0 / 8 |
| required_with/valid/AllIssues | 5.87 | 185.70 | 31.62× | 0 / 2 |
| required_with/valid/Check | 4.67 | 177.00 | 37.88× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.47 | 375.10 | 57.98× | 0 / 9 |
| required_with_all/invalid/Check | 4.55 | 319.80 | 70.25× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.92 | 182.70 | 30.86× | 0 / 2 |
| required_with_all/valid/Check | 4.68 | 187.20 | 39.97× | 0 / 2 |
| required_without/valid/AllIssues | 5.85 | 175.70 | 30.01× | 0 / 2 |
| required_without/valid/Check | 4.66 | 171.10 | 36.69× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.81 | 191.70 | 32.99× | 0 / 2 |
| required_without_all/valid/Check | 4.64 | 195.60 | 42.16× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.73 | 364.90 | 54.20× | 0 / 9 |
| skip_unless/invalid/Check | 4.58 | 328.50 | 71.71× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.84 | 172.20 | 29.46× | 0 / 1 |
| skip_unless/valid/Check | 4.74 | 165.00 | 34.79× | 0 / 1 |
| unique/invalid/AllIssues | 39.69 | 401.70 | 10.12× | 0 / 8 |
| unique/invalid/Check | 38.65 | 359.70 | 9.31× | 0 / 7 |
| unique/valid/AllIssues | 36.43 | 255.40 | 7.01× | 0 / 4 |
| unique/valid/Check | 35.02 | 247.30 | 7.06× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.39 | 563.00 | 76.17× | 0 / 14 |
| eqcsfield/invalid/Check | 5.63 | 448.30 | 79.64× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.80 | 197.30 | 29.00× | 0 / 2 |
| eqcsfield/valid/Check | 5.79 | 192.90 | 33.30× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.50 | 325.90 | 43.47× | 0 / 8 |
| eqfield/invalid/Check | 5.66 | 305.00 | 53.88× | 0 / 8 |
| eqfield/valid/AllIssues | 6.73 | 137.50 | 20.42× | 0 / 2 |
| eqfield/valid/Check | 5.73 | 133.40 | 23.30× | 0 / 2 |
| gt/invalid/AllIssues | 50.88 | 970.40 | 19.07× | 1 / 31 |
| gt/invalid/Check | 17.41 | 879.10 | 50.49× | 0 / 28 |
| gt/valid/AllIssues | 26.18 | 119.50 | 4.56× | 0 / 1 |
| gt/valid/Check | 24.94 | 115.20 | 4.62× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.40 | 557.60 | 75.36× | 0 / 14 |
| gtcsfield/invalid/Check | 5.66 | 462.70 | 81.75× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.65 | 291.00 | 43.73× | 0 / 5 |
| gtcsfield/valid/Check | 5.65 | 289.90 | 51.30× | 0 / 5 |
| gte/invalid/AllIssues | 32.09 | 270.70 | 8.44× | 0 / 4 |
| gte/invalid/Check | 31.71 | 239.30 | 7.55× | 0 / 4 |
| gte/valid/AllIssues | 31.97 | 134.20 | 4.20× | 0 / 1 |
| gte/valid/Check | 31.90 | 132.10 | 4.14× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.40 | 541.60 | 73.19× | 0 / 14 |
| gtecsfield/invalid/Check | 5.74 | 441.50 | 76.86× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.75 | 297.10 | 44.03× | 0 / 5 |
| gtecsfield/valid/Check | 5.81 | 289.20 | 49.77× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.43 | 327.90 | 44.13× | 0 / 8 |
| gtefield/invalid/Check | 5.71 | 283.40 | 49.61× | 0 / 8 |
| gtefield/valid/AllIssues | 6.76 | 175.20 | 25.90× | 0 / 4 |
| gtefield/valid/Check | 5.69 | 165.30 | 29.06× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.64 | 329.70 | 43.13× | 0 / 8 |
| gtfield/invalid/Check | 6.42 | 286.10 | 44.55× | 0 / 8 |
| gtfield/valid/AllIssues | 6.79 | 173.50 | 25.55× | 0 / 4 |
| gtfield/valid/Check | 5.71 | 168.20 | 29.46× | 0 / 4 |
| lt/invalid/AllIssues | 32.26 | 284.90 | 8.83× | 0 / 4 |
| lt/invalid/Check | 31.71 | 226.70 | 7.15× | 0 / 4 |
| lt/valid/AllIssues | 32.45 | 132.90 | 4.10× | 0 / 1 |
| lt/valid/Check | 31.81 | 129.90 | 4.08× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.41 | 563.00 | 76.00× | 0 / 14 |
| ltcsfield/invalid/Check | 5.58 | 436.10 | 78.20× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.72 | 292.70 | 43.57× | 0 / 5 |
| ltcsfield/valid/Check | 5.65 | 287.40 | 50.88× | 0 / 5 |
| lte/invalid/AllIssues | 32.53 | 275.60 | 8.47× | 0 / 4 |
| lte/invalid/Check | 31.99 | 233.90 | 7.31× | 0 / 4 |
| lte/valid/AllIssues | 32.49 | 138.30 | 4.26× | 0 / 1 |
| lte/valid/Check | 32.04 | 130.50 | 4.07× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.33 | 558.90 | 76.29× | 0 / 14 |
| ltecsfield/invalid/Check | 5.63 | 445.70 | 79.14× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.73 | 299.30 | 44.50× | 0 / 5 |
| ltecsfield/valid/Check | 5.95 | 296.30 | 49.79× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.66 | 345.90 | 45.13× | 0 / 8 |
| ltefield/invalid/Check | 5.77 | 287.40 | 49.83× | 0 / 8 |
| ltefield/valid/AllIssues | 6.80 | 178.00 | 26.16× | 0 / 4 |
| ltefield/valid/Check | 5.93 | 190.20 | 32.09× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.71 | 350.20 | 45.42× | 0 / 8 |
| ltfield/invalid/Check | 5.90 | 298.20 | 50.53× | 0 / 8 |
| ltfield/valid/AllIssues | 6.90 | 185.00 | 26.82× | 0 / 4 |
| ltfield/valid/Check | 5.88 | 177.50 | 30.19× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.51 | 410.80 | 54.66× | 0 / 8 |
| necsfield/invalid/Check | 5.92 | 337.40 | 57.00× | 0 / 7 |
| necsfield/valid/AllIssues | 6.76 | 299.30 | 44.26× | 0 / 5 |
| necsfield/valid/Check | 5.74 | 301.20 | 52.46× | 0 / 5 |
| nefield/invalid/AllIssues | 7.53 | 286.80 | 38.07× | 0 / 5 |
| nefield/invalid/Check | 5.76 | 234.10 | 40.61× | 0 / 5 |
| nefield/valid/AllIssues | 6.65 | 164.10 | 24.68× | 0 / 4 |
| nefield/valid/Check | 5.72 | 167.50 | 29.29× | 0 / 4 |
| required/invalid/AllIssues | 27.80 | 581.50 | 20.92× | 0 / 13 |
| required/invalid/Check | 26.27 | 460.70 | 17.54× | 0 / 11 |
| required/valid/AllIssues | 13.80 | 147.00 | 10.65× | 0 / 2 |
| required/valid/Check | 12.86 | 139.90 | 10.88× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.49× / — | 3.03× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.00× / 42.04× | 17.06× / 35.93× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.00× / 39.54× | 18.77× / 32.76× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.82× / 13.14× | 6.88× / 13.66× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.49× / 16.09× | 4.56× / 16.21× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.93× / 39.64× | 20.64× / 31.66× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.23× / 5.59× | 6.52× / 5.25× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.80× / 23.31× | 5.74× / 21.90× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 4.34× / 7.57× | 4.00× / 7.88× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.55× / 43.87× | 7.90× / 33.25× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 57.26× / 85.45× | 42.49× / 19.04× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.12× / 41.06× | 15.22× / 39.17× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.15× / 31.18× | 7.78× / 26.87× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.98× / 31.92× | 7.65× / 26.17× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.71× / 34.70× | 8.48× / 26.40× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.31× / — | 9.16× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 48.11× / 87.04× | 40.28× / 73.91× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 44.13× / 76.66× | 36.37× / 71.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.82× / 83.80× | 38.77× / 75.41× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 57.88× / 102.54× | 48.68× / 91.63× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.46× / 78.16× | 40.89× / 71.50× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 54.35× / 99.00× | 44.11× / 97.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.08× / 23.30× | 5.76× / 21.11× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.25× / 16.00× | 2.39× / 14.22× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.05× / 231.72× | 8.12× / 23.07× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.88× / 36.33× | 11.72× / 28.45× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.56× / 37.12× | 9.33× / 27.71× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.62× / 36.41× | 9.22× / 28.55× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.57× / 44.44× | 19.09× / 38.31× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 14.86× / 15.65× | 16.36× / 14.83× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.59× / 17.28× | 3.89× / 20.36× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.96× / 6.99× | 1.92× / 7.11× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.65× / 43.40× | 8.48× / 23.30× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.79× / 31.59× | 6.61× / 25.53× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.32× / 32.59× | 7.72× / 27.27× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.67× / 36.34× | 11.14× / 29.96× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.75× / 36.65× | 8.94× / 28.12× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.69× / 36.45× | 9.32× / 28.70× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.01× / 33.19× | 8.97× / 27.83× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.51× / 31.79× | 5.10× / 24.87× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.24× / 36.08× | 8.79× / 29.04× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.78× / — | 9.76× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.58× / 39.29× | 12.66× / 33.08× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 15.52× / 36.05× | 14.36× / 29.38× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 8.13× / 42.59× | 6.75× / 41.28× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.40× / — | 4.69× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.70× / 39.39× | 6.15× / 29.86× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.53× / 35.33× | 8.77× / 28.08× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.64× / 47.15× | 18.73× / 33.65× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.24× / 36.47× | 10.90× / 26.69× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.59× / 83.11× | 37.29× / 78.67× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.58× / 81.44× | 36.54× / 75.81× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.58× / 81.00× | 37.72× / 72.91× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.08× / 115.77× | 44.15× / 97.93× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.42× / 72.63× | 38.79× / 70.52× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.36× / 71.67× | 33.86× / 68.34× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.23× / 74.97× | 34.74× / 71.14× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.80× / 33.80× | 7.76× / 27.64× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.02× / 33.71× | 7.52× / 27.08× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.84× / 37.69× | 17.32× / 30.57× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 7.01× / 33.01× | 6.44× / 26.03× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.03× / 22.78× | 10.85× / 22.40× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.42× / 23.68× | 11.15× / 22.62× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 80.01 | 8.27× | 0 | False |
| Rules/gt/invalid/AllIssues | 58.51 | 23.07× | 2 | False |
| Maps/required/invalid/AllIssues | 54.21 | 10.44× | 0 | False |
| Times/gt/invalid/AllIssues | 50.88 | 19.07× | 1 | False |
| Rules/alphaunicode/valid/AllIssues | 44.71 | 4.56× | 0 | False |
| Maps/gt/invalid/AllIssues | 44.27 | 12.64× | 0 | False |
| Rules/email/valid/AllIssues | 42.61 | 15.22× | 0 | False |
| Rules/ipv6/valid/AllIssues | 41.79 | 1.92× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 134.90 | 8.55× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 117.70 | 34.25× | 6 | False |
| TestKeys/invalid/AllIssues | 111.50 | 15.83× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 103.60 | 8.65× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 85.99 | 11.41× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 82.93 | 10.61× | 1 | False |
| TestMapPointerStructFallback/invalid/AllIssues | 77.90 | 8.76× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 75.28 | 34.83× | 3 | False |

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
  --current-label 'Fixed map key diagnostics' \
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
