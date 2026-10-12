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
| dive/invalid | 21.18 | 538.50 | 25.42× | 1 / 19 |
| dive/valid | 2.90 | 352.50 | 121.51× | 0 / 11 |
| empty | 1.93 | 34.84 | 18.07× | 0 / 0 |
| integer_bounds/high | 2.37 | 284.10 | 119.77× | 0 / 8 |
| integer_bounds/low | 2.34 | 253.40 | 108.38× | 0 / 8 |
| integer_bounds/valid | 1.90 | 105.10 | 55.46× | 0 / 1 |
| length/invalid | 3.69 | 259.80 | 70.46× | 0 / 8 |
| length/valid | 5.05 | 84.67 | 16.77× | 0 / 1 |
| multiple_rules/valid | 4.38 | 146.70 | 33.51× | 0 / 1 |
| nested/invalid | 3.81 | 713.30 | 187.37× | 0 / 21 |
| nested/nil | 2.40 | 205.40 | 85.76× | 0 / 6 |
| nested/valid | 2.28 | 310.50 | 136.18× | 0 / 8 |
| required_pointers/nil | 3.63 | 536.40 | 147.93× | 0 / 16 |
| required_pointers/zero | 2.11 | 206.30 | 97.68× | 0 / 6 |
| required_slice/nil | 2.47 | 254.00 | 102.67× | 0 / 8 |
| required_slice/valid | 1.88 | 80.72 | 42.94× | 0 / 1 |
| required_values/invalid | 3.60 | 659.10 | 182.98× | 0 / 22 |
| required_values/valid | 2.07 | 156.80 | 75.90× | 0 / 3 |
| siblings/invalid | 2.44 | 329.90 | 135.26× | 0 / 11 |
| siblings/valid | 1.88 | 162.20 | 86.37× | 0 / 4 |
| slice_bounds/empty | 2.36 | 265.40 | 112.36× | 0 / 8 |
| slice_bounds/long | 2.36 | 287.70 | 121.80× | 0 / 8 |
| slice_bounds/valid | 1.91 | 108.40 | 56.69× | 0 / 1 |
| string_bounds/empty | 3.56 | 263.20 | 73.87× | 0 / 8 |
| string_bounds/long | 6.58 | 291.40 | 44.32× | 0 / 8 |
| string_bounds/valid | 4.82 | 106.80 | 22.17× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.59 | 438.50 | 66.50× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.57 | 278.20 | 60.92× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.26 | 140.30 | 26.65× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.78 | 138.00 | 28.88× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 76.78 | 2611.00 | 34.01× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.12 | 1679.00 | 327.87× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.87 | 838.30 | 30.08× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.96 | 555.90 | 112.19× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.60 | 365.00 | 55.29× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.63 | 208.80 | 45.08× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.60 | 70.99 | 12.69× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.59 | 64.82 | 14.12× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.85 | 388.40 | 49.46× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.73 | 228.30 | 39.86× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.11 | 98.40 | 13.84× | 0 / 1 |
| TestChangeTag/valid/Check | 5.83 | 93.56 | 16.06× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.82 | 444.50 | 17.22× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.30 | 297.40 | 12.24× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.07 | 160.40 | 9.98× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.75 | 155.50 | 10.54× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.24 | 431.20 | 52.31× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.65 | 287.60 | 43.25× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.82 | 142.10 | 18.18× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.57 | 139.00 | 21.17× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.54 | 695.70 | 92.24× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.59 | 520.30 | 93.13× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.61 | 374.20 | 56.59× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.63 | 368.90 | 65.57× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.41 | 679.30 | 91.67× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.77 | 513.50 | 89.06× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.59 | 371.50 | 56.35× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.71 | 365.20 | 63.90× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.34 | 1264.00 | 151.65× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.67 | 733.40 | 156.91× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.21 | 65.09 | 12.49× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.47 | 59.74 | 13.36× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.90 | 109.90 | 18.62× | 0 / 1 |
| TestDurationType/valid/Check | 4.70 | 103.60 | 22.04× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.64 | 416.20 | 62.68× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.94 | 273.50 | 55.35× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.70 | 141.30 | 24.80× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.89 | 140.90 | 28.83× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.62 | 419.30 | 63.39× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.75 | 271.80 | 57.20× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.84 | 144.10 | 24.69× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.81 | 135.30 | 28.12× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.85 | 631.00 | 92.12× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.87 | 471.60 | 96.86× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.88 | 297.60 | 50.60× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.85 | 295.30 | 60.94× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.74 | 574.90 | 85.27× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.72 | 413.00 | 87.56× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.99 | 257.50 | 43.02× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.70 | 251.20 | 53.41× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.33 | 3241.00 | 313.75× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.80 | 3011.00 | 626.64× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.28 | 1934.00 | 307.86× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.74 | 1919.00 | 404.94× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.65 | 4257.00 | 399.72× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.70 | 3759.00 | 799.62× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.30 | 2014.00 | 319.73× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.64 | 1995.00 | 430.14× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 11.20 | 3350.00 | 299.11× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.70 | 3101.00 | 659.23× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.29 | 1792.00 | 284.72× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.74 | 1800.00 | 379.83× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.24 | 4366.00 | 388.43× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.76 | 4053.00 | 850.93× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.28 | 1956.00 | 311.27× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.68 | 1957.00 | 418.34× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.35 | 453.30 | 26.13× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.49 | 307.50 | 21.22× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.64 | 161.60 | 6.56× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.08 | 156.10 | 6.22× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.91 | 428.10 | 54.11× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.71 | 285.60 | 42.58× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.60 | 144.20 | 18.97× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.71 | 140.60 | 20.94× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.61 | 347.60 | 52.56× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.54 | 183.20 | 40.38× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.64 | 84.83 | 15.03× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.65 | 82.77 | 17.81× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.34 | 576.20 | 33.23× | 0 / 16 |
| TestGtField/invalid/Check | 15.09 | 407.00 | 26.97× | 0 / 11 |
| TestGtField/valid/AllIssues | 17.02 | 264.20 | 15.52× | 0 / 4 |
| TestGtField/valid/Check | 15.26 | 261.00 | 17.10× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.02 | 612.60 | 30.60× | 0 / 16 |
| TestGteField/invalid/Check | 17.74 | 436.80 | 24.62× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.02 | 245.30 | 16.33× | 0 / 4 |
| TestGteField/valid/Check | 13.65 | 247.50 | 18.13× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 122.50 | 3950.00 | 32.24× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.98 | 2407.00 | 483.72× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.34 | 135.10 | 25.31× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.52 | 130.00 | 28.77× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.07 | 524.80 | 74.21× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.08 | 379.10 | 74.70× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.12 | 209.40 | 34.21× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.05 | 204.30 | 40.49× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.81 | 390.30 | 57.34× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.69 | 229.70 | 48.99× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.91 | 86.78 | 14.68× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.68 | 85.78 | 18.31× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.03 | 425.00 | 30.29× | 0 / 12 |
| TestIsGt/invalid/Check | 12.69 | 268.20 | 21.13× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.63 | 117.00 | 8.58× | 0 / 1 |
| TestIsGt/valid/Check | 12.70 | 113.10 | 8.91× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.39 | 444.00 | 24.14× | 0 / 12 |
| TestIsGte/invalid/Check | 17.04 | 280.80 | 16.48× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.64 | 117.10 | 10.06× | 0 / 1 |
| TestIsGte/valid/Check | 10.73 | 115.10 | 10.73× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.17 | 433.00 | 30.56× | 0 / 12 |
| TestIsLt/invalid/Check | 12.78 | 267.50 | 20.93× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.73 | 121.30 | 8.83× | 0 / 1 |
| TestIsLt/valid/Check | 12.65 | 114.60 | 9.06× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.23 | 444.60 | 24.39× | 0 / 12 |
| TestIsLte/invalid/Check | 17.12 | 282.30 | 16.49× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.83 | 121.90 | 10.30× | 0 / 1 |
| TestIsLte/valid/Check | 10.56 | 118.40 | 11.21× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.14 | 511.70 | 71.67× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.23 | 373.10 | 71.39× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.15 | 198.90 | 32.32× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.99 | 191.60 | 38.37× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.60 | 394.60 | 59.80× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.64 | 232.60 | 50.10× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.68 | 96.73 | 17.04× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.65 | 89.20 | 19.19× | 0 / 1 |
| TestKeys/invalid/AllIssues | 135.10 | 1708.00 | 12.64× | 1 / 38 |
| TestKeys/invalid/Check | 21.89 | 1496.00 | 68.34× | 0 / 37 |
| TestKeys/valid/AllIssues | 83.21 | 1001.00 | 12.03× | 0 / 22 |
| TestKeys/valid/Check | 82.27 | 976.50 | 11.87× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.82 | 398.60 | 58.42× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.74 | 231.80 | 48.89× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.92 | 88.61 | 14.97× | 0 / 1 |
| TestLenValidation/valid/Check | 4.74 | 84.74 | 17.89× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.72 | 350.40 | 61.30× | 0 / 8 |
| TestLookup/valid/Check | 4.68 | 353.70 | 75.58× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.28 | 570.90 | 33.04× | 0 / 16 |
| TestLtField/invalid/Check | 9.54 | 417.00 | 43.71× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.60 | 261.20 | 15.73× | 0 / 4 |
| TestLtField/valid/Check | 15.28 | 259.40 | 16.98× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.87 | 572.00 | 28.79× | 0 / 16 |
| TestLteField/invalid/Check | 10.87 | 430.00 | 39.56× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.78 | 249.20 | 16.86× | 0 / 4 |
| TestLteField/valid/Check | 13.64 | 242.70 | 17.79× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 86.50 | 973.30 | 11.25× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 33.21 | 893.20 | 26.90× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.14 | 902.90 | 20.46× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.80 | 884.40 | 24.03× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.10 | 318.30 | 9.62× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.88 | 312.10 | 9.49× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 61.91 | 501.20 | 8.10× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.54 | 463.40 | 15.69× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.38 | 330.50 | 10.21× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.06 | 324.00 | 10.11× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.71 | 95.45 | 12.38× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.71 | 92.86 | 12.05× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 92.45 | 791.10 | 8.56× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.47 | 728.40 | 24.72× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 57.55 | 590.60 | 10.26× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.44 | 587.70 | 10.23× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 41.54 | 461.90 | 11.12× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.86 | 420.60 | 15.10× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 36.41 | 295.70 | 8.12× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.55 | 293.20 | 9.29× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 65.15 | 587.30 | 9.01× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.46 | 524.00 | 18.41× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.61 | 340.80 | 9.31× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 37.10 | 339.10 | 9.14× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 29.29 | 266.40 | 9.10× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.65 | 257.40 | 8.40× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 67.38 | 503.40 | 7.47× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 29.31 | 439.90 | 15.01× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 36.70 | 310.50 | 8.46× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.97 | 303.50 | 9.49× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 66.43 | 521.80 | 7.85× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.95 | 490.70 | 16.38× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.83 | 576.60 | 8.50× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.22 | 524.60 | 16.28× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.64 | 392.70 | 11.34× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.54 | 391.20 | 11.66× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 69.22 | 879.50 | 12.71× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.16 | 800.90 | 26.56× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 59.56 | 522.90 | 8.78× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.32 | 486.90 | 17.82× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 80.81 | 829.90 | 10.27× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.88 | 783.90 | 21.85× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 60.70 | 545.00 | 8.98× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.48 | 497.50 | 17.47× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.54 | 405.40 | 61.95× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.59 | 243.00 | 52.93× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.85 | 101.50 | 17.34× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.78 | 95.34 | 19.94× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.82 | 411.90 | 60.36× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.70 | 251.70 | 53.53× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.93 | 119.10 | 20.09× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.66 | 116.80 | 25.06× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.54 | 381.70 | 58.35× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.56 | 225.70 | 49.48× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.81 | 95.67 | 16.48× | 0 / 1 |
| TestMinValidation/valid/Check | 4.65 | 90.38 | 19.45× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.60 | 1028.00 | 33.59× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.75 | 625.70 | 131.87× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.56 | 463.80 | 70.70× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.82 | 463.00 | 96.08× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.76 | 526.20 | 77.86× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.83 | 369.20 | 76.44× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.88 | 269.70 | 45.89× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.76 | 263.20 | 55.33× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.60 | 346.50 | 52.52× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.59 | 187.20 | 40.78× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.53 | 114.60 | 20.72× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.61 | 111.10 | 24.10× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.84 | 450.20 | 50.93× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.99 | 309.40 | 44.24× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.89 | 153.00 | 8.10× | 0 / 1 |
| TestOmitZero/valid/Check | 18.11 | 149.90 | 8.28× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.79 | 289.20 | 42.59× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.79 | 234.30 | 48.96× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.88 | 74.08 | 12.61× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.80 | 69.01 | 14.36× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.84 | 402.40 | 58.84× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.68 | 261.50 | 55.88× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.87 | 107.00 | 18.23× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.72 | 107.90 | 22.86× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.86 | 446.10 | 65.08× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.78 | 285.80 | 59.80× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.62 | 57.17 | 10.17× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.51 | 50.90 | 11.28× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.64 | 118.30 | 20.99× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.60 | 115.50 | 25.13× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.70 | 680.90 | 101.58× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.74 | 525.10 | 110.87× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.75 | 506.40 | 75.03× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.63 | 447.60 | 96.65× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.80 | 317.50 | 54.74× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.76 | 306.20 | 64.31× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.77 | 365.70 | 54.05× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.76 | 215.00 | 45.13× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.12 | 87.04 | 14.22× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.88 | 81.07 | 16.63× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.78 | 777.00 | 114.65× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.82 | 571.70 | 118.56× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.96 | 256.00 | 42.92× | 0 / 5 |
| TestRequiredUnless/valid/Check | 5.04 | 274.20 | 54.36× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.45 | 2003.00 | 310.54× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.25 | 2000.00 | 380.73× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.89 | 1797.00 | 202.16× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.51 | 1696.00 | 307.58× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.18 | 701.10 | 97.58× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.98 | 715.60 | 119.69× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.89 | 308.80 | 52.45× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.72 | 312.30 | 66.15× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.82 | 313.00 | 53.79× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.74 | 306.70 | 64.73× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.67 | 595.50 | 89.21× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.83 | 468.70 | 97.08× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.55 | 436.30 | 66.59× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.75 | 280.30 | 58.97× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.60 | 142.20 | 25.37× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.61 | 135.60 | 29.45× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.51 | 418.20 | 64.24× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.61 | 277.90 | 60.33× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.65 | 140.70 | 24.90× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.75 | 134.50 | 28.32× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.51 | 2105.00 | 221.42× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.66 | 1179.00 | 252.84× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.35 | 375.00 | 59.02× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.93 | 362.60 | 73.58× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.69 | 3449.00 | 295.04× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.63 | 1825.00 | 394.00× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.37 | 468.10 | 73.54× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.76 | 457.40 | 96.09× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.31 | 2159.00 | 231.78× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.59 | 1225.00 | 266.77× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.24 | 351.80 | 56.42× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.71 | 348.40 | 73.99× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 124.30 | 1114.00 | 8.96× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.44 | 1060.00 | 19.84× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 67.63 | 911.00 | 13.47× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.65 | 911.50 | 13.88× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.57 | 385.50 | 58.71× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.67 | 236.90 | 50.74× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.76 | 380.80 | 49.08× | 0 / 12 |
| TestTranslations/invalid/Check | 5.55 | 232.00 | 41.76× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.94 | 497.30 | 71.64× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.75 | 268.40 | 56.52× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.92 | 197.20 | 33.30× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.82 | 191.80 | 39.80× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.79 | 187.40 | 27.62× | 0 / 3 |
| eq/invalid/Check | 4.74 | 169.30 | 35.69× | 0 / 3 |
| eq/valid/AllIssues | 5.87 | 53.47 | 9.11× | 0 / 0 |
| eq/valid/Check | 4.75 | 48.97 | 10.30× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.67 | 188.60 | 28.25× | 0 / 3 |
| eqfield/invalid/Check | 4.71 | 163.40 | 34.72× | 0 / 3 |
| eqfield/valid/AllIssues | 5.85 | 51.18 | 8.75× | 0 / 0 |
| eqfield/valid/Check | 4.74 | 46.17 | 9.74× | 0 / 0 |
| gt/invalid/AllIssues | 6.99 | 205.80 | 29.44× | 0 / 3 |
| gt/invalid/Check | 4.75 | 169.00 | 35.54× | 0 / 3 |
| gt/valid/AllIssues | 5.88 | 54.87 | 9.33× | 0 / 0 |
| gt/valid/Check | 4.76 | 50.52 | 10.62× | 0 / 0 |
| gte/invalid/AllIssues | 6.82 | 195.70 | 28.68× | 0 / 3 |
| gte/invalid/Check | 4.73 | 170.30 | 36.03× | 0 / 3 |
| gte/valid/AllIssues | 5.89 | 69.18 | 11.74× | 0 / 0 |
| gte/valid/Check | 4.70 | 65.00 | 13.82× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.67 | 191.70 | 28.73× | 0 / 3 |
| gtefield/invalid/Check | 4.77 | 166.10 | 34.84× | 0 / 3 |
| gtefield/valid/AllIssues | 5.87 | 50.42 | 8.59× | 0 / 0 |
| gtefield/valid/Check | 4.75 | 45.34 | 9.56× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.75 | 188.40 | 27.90× | 0 / 3 |
| gtfield/invalid/Check | 4.74 | 169.60 | 35.78× | 0 / 3 |
| gtfield/valid/AllIssues | 5.86 | 50.68 | 8.65× | 0 / 0 |
| gtfield/valid/Check | 4.72 | 45.79 | 9.70× | 0 / 0 |
| len/invalid/AllIssues | 6.76 | 192.00 | 28.38× | 0 / 3 |
| len/invalid/Check | 4.72 | 169.50 | 35.93× | 0 / 3 |
| len/valid/AllIssues | 5.80 | 53.61 | 9.24× | 0 / 0 |
| len/valid/Check | 4.73 | 49.48 | 10.46× | 0 / 0 |
| lt/invalid/AllIssues | 6.79 | 197.70 | 29.10× | 0 / 3 |
| lt/invalid/Check | 4.70 | 176.50 | 37.56× | 0 / 3 |
| lt/valid/AllIssues | 5.82 | 62.70 | 10.77× | 0 / 0 |
| lt/valid/Check | 4.70 | 57.90 | 12.33× | 0 / 0 |
| lte/invalid/AllIssues | 6.79 | 202.10 | 29.76× | 0 / 3 |
| lte/invalid/Check | 4.68 | 178.60 | 38.15× | 0 / 3 |
| lte/valid/AllIssues | 5.79 | 62.72 | 10.83× | 0 / 0 |
| lte/valid/Check | 4.75 | 58.79 | 12.39× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.69 | 187.10 | 27.97× | 0 / 3 |
| ltefield/invalid/Check | 4.74 | 161.60 | 34.13× | 0 / 3 |
| ltefield/valid/AllIssues | 5.77 | 50.07 | 8.68× | 0 / 0 |
| ltefield/valid/Check | 4.69 | 45.16 | 9.62× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.71 | 189.00 | 28.15× | 0 / 3 |
| ltfield/invalid/Check | 4.67 | 166.40 | 35.66× | 0 / 3 |
| ltfield/valid/AllIssues | 5.83 | 50.96 | 8.75× | 0 / 0 |
| ltfield/valid/Check | 4.69 | 45.72 | 9.75× | 0 / 0 |
| max/invalid/AllIssues | 6.80 | 194.50 | 28.60× | 0 / 3 |
| max/invalid/Check | 4.70 | 181.60 | 38.68× | 0 / 3 |
| max/valid/AllIssues | 5.76 | 65.34 | 11.34× | 0 / 0 |
| max/valid/Check | 4.70 | 60.99 | 12.99× | 0 / 0 |
| min/invalid/AllIssues | 6.72 | 196.20 | 29.17× | 0 / 3 |
| min/invalid/Check | 4.67 | 178.80 | 38.25× | 0 / 3 |
| min/valid/AllIssues | 6.38 | 66.33 | 10.40× | 0 / 0 |
| min/valid/Check | 4.67 | 61.50 | 13.18× | 0 / 0 |
| ne/invalid/AllIssues | 6.73 | 188.50 | 28.00× | 0 / 3 |
| ne/invalid/Check | 4.66 | 162.20 | 34.84× | 0 / 3 |
| ne/valid/AllIssues | 5.89 | 54.81 | 9.30× | 0 / 0 |
| ne/valid/Check | 4.76 | 50.15 | 10.52× | 0 / 0 |
| nefield/invalid/AllIssues | 6.66 | 183.10 | 27.48× | 0 / 3 |
| nefield/invalid/Check | 4.66 | 162.70 | 34.91× | 0 / 3 |
| nefield/valid/AllIssues | 5.75 | 50.89 | 8.85× | 0 / 0 |
| nefield/valid/Check | 4.70 | 46.10 | 9.81× | 0 / 0 |
| omitempty/valid/AllIssues | 5.73 | 46.13 | 8.05× | 0 / 0 |
| omitempty/valid/Check | 4.67 | 40.84 | 8.75× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.76 | 493.10 | 72.97× | 0 / 12 |
| excluded_if/invalid/Check | 4.90 | 373.00 | 76.11× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.88 | 237.80 | 40.45× | 0 / 3 |
| excluded_if/valid/Check | 4.80 | 231.00 | 48.11× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.71 | 474.60 | 70.78× | 0 / 12 |
| excluded_unless/invalid/Check | 4.74 | 352.30 | 74.29× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.89 | 214.20 | 36.37× | 0 / 3 |
| excluded_unless/valid/Check | 4.78 | 207.10 | 43.35× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.76 | 506.90 | 74.96× | 0 / 12 |
| excluded_with/invalid/Check | 4.69 | 377.90 | 80.61× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.83 | 223.50 | 38.33× | 0 / 3 |
| excluded_with/valid/Check | 4.75 | 226.20 | 47.64× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.70 | 586.10 | 87.49× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.78 | 480.60 | 100.65× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.88 | 281.20 | 47.79× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 272.50 | 57.77× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.69 | 484.30 | 72.36× | 0 / 12 |
| excluded_without/invalid/Check | 4.73 | 365.10 | 77.24× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.90 | 245.80 | 41.66× | 0 / 3 |
| excluded_without/valid/Check | 4.75 | 238.40 | 50.24× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.80 | 614.40 | 90.37× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.84 | 463.70 | 95.87× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.93 | 255.50 | 43.07× | 0 / 3 |
| excluded_without_all/valid/Check | 4.82 | 253.00 | 52.54× | 0 / 3 |
| required_if/invalid/AllIssues | 6.81 | 531.10 | 77.97× | 0 / 12 |
| required_if/invalid/Check | 4.90 | 407.10 | 83.05× | 0 / 9 |
| required_if/valid/AllIssues | 5.91 | 217.40 | 36.76× | 0 / 2 |
| required_if/valid/Check | 4.69 | 213.10 | 45.43× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.80 | 492.90 | 72.52× | 0 / 12 |
| required_unless/invalid/Check | 4.74 | 371.70 | 78.40× | 0 / 9 |
| required_unless/valid/AllIssues | 5.88 | 216.80 | 36.84× | 0 / 3 |
| required_unless/valid/Check | 4.78 | 209.90 | 43.95× | 0 / 3 |
| required_with/invalid/AllIssues | 6.76 | 495.10 | 73.22× | 0 / 12 |
| required_with/invalid/Check | 4.76 | 375.90 | 78.90× | 0 / 9 |
| required_with/valid/AllIssues | 5.87 | 219.90 | 37.46× | 0 / 3 |
| required_with/valid/Check | 4.71 | 214.30 | 45.52× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.89 | 661.00 | 95.88× | 0 / 15 |
| required_with_all/invalid/Check | 4.87 | 544.10 | 111.72× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.91 | 258.10 | 43.68× | 0 / 3 |
| required_with_all/valid/Check | 4.74 | 257.00 | 54.20× | 0 / 3 |
| required_without/invalid/AllIssues | 6.95 | 479.10 | 68.97× | 0 / 11 |
| required_without/invalid/Check | 4.97 | 353.60 | 71.15× | 0 / 8 |
| required_without/valid/AllIssues | 6.05 | 223.50 | 36.95× | 0 / 3 |
| required_without/valid/Check | 4.95 | 222.60 | 45.02× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.55 | 437.60 | 66.77× | 0 / 12 |
| required_without_all/invalid/Check | 4.61 | 321.60 | 69.79× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.81 | 192.50 | 33.16× | 0 / 4 |
| required_without_all/valid/Check | 4.63 | 188.90 | 40.76× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.80 | 458.20 | 67.38× | 0 / 11 |
| skip_unless/invalid/Check | 4.70 | 336.80 | 71.74× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.79 | 197.40 | 34.09× | 0 / 2 |
| skip_unless/valid/Check | 4.65 | 193.80 | 41.70× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 79.38 | 624.30 | 7.86× | 0 / 14 |
| dive/invalid/Check | 33.13 | 573.80 | 17.32× | 0 / 13 |
| dive/valid/AllIssues | 37.90 | 362.00 | 9.55× | 0 / 7 |
| dive/valid/Check | 36.39 | 358.20 | 9.84× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.51 | 340.40 | 52.27× | 0 / 8 |
| excluded_with/invalid/Check | 4.57 | 292.90 | 64.04× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.86 | 170.30 | 29.08× | 0 / 2 |
| excluded_with/valid/Check | 4.69 | 170.20 | 36.28× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.50 | 458.20 | 70.52× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.63 | 403.40 | 87.11× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.87 | 230.80 | 39.31× | 0 / 3 |
| excluded_with_all/valid/Check | 4.77 | 227.20 | 47.61× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.62 | 337.50 | 50.97× | 0 / 8 |
| excluded_without/invalid/Check | 4.60 | 292.00 | 63.45× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.86 | 167.70 | 28.63× | 0 / 2 |
| excluded_without/valid/Check | 4.71 | 159.80 | 33.91× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.61 | 458.40 | 69.36× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.66 | 399.90 | 85.83× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.88 | 182.30 | 31.01× | 0 / 2 |
| excluded_without_all/valid/Check | 4.74 | 174.20 | 36.78× | 0 / 2 |
| gt/invalid/AllIssues | 45.61 | 566.30 | 12.42× | 0 / 12 |
| gt/invalid/Check | 17.17 | 480.70 | 28.00× | 0 / 11 |
| gt/valid/AllIssues | 14.47 | 168.50 | 11.64× | 0 / 2 |
| gt/valid/Check | 13.01 | 163.70 | 12.58× | 0 / 2 |
| gte/invalid/AllIssues | 6.58 | 202.80 | 30.80× | 0 / 4 |
| gte/invalid/Check | 4.56 | 157.20 | 34.45× | 0 / 3 |
| gte/valid/AllIssues | 5.62 | 49.07 | 8.73× | 0 / 0 |
| gte/valid/Check | 4.63 | 43.83 | 9.46× | 0 / 0 |
| len/invalid/AllIssues | 29.07 | 407.60 | 14.02× | 0 / 9 |
| len/invalid/Check | 13.67 | 362.50 | 26.52× | 0 / 8 |
| len/valid/AllIssues | 5.88 | 49.92 | 8.50× | 0 / 0 |
| len/valid/Check | 4.79 | 44.53 | 9.30× | 0 / 0 |
| lt/invalid/AllIssues | 6.53 | 205.50 | 31.47× | 0 / 4 |
| lt/invalid/Check | 4.71 | 159.10 | 33.76× | 0 / 3 |
| lte/invalid/AllIssues | 6.52 | 206.00 | 31.59× | 0 / 4 |
| lte/invalid/Check | 4.72 | 158.60 | 33.57× | 0 / 3 |
| min/invalid/AllIssues | 6.67 | 211.30 | 31.66× | 0 / 4 |
| min/invalid/Check | 4.78 | 162.80 | 34.07× | 0 / 3 |
| min/valid/AllIssues | 5.86 | 49.63 | 8.48× | 0 / 0 |
| min/valid/Check | 4.84 | 44.88 | 9.27× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.81 | 222.40 | 32.67× | 0 / 4 |
| omitempty/invalid/Check | 4.82 | 176.70 | 36.69× | 0 / 3 |
| omitempty/valid/AllIssues | 5.84 | 47.81 | 8.18× | 0 / 0 |
| omitempty/valid/Check | 4.80 | 42.99 | 8.96× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.57 | 223.80 | 34.07× | 0 / 4 |
| omitzero/invalid/Check | 4.68 | 173.80 | 37.14× | 0 / 3 |
| omitzero/valid/AllIssues | 5.79 | 46.06 | 7.95× | 0 / 0 |
| omitzero/valid/Check | 4.81 | 40.83 | 8.49× | 0 / 0 |
| required/invalid/AllIssues | 52.35 | 555.30 | 10.61× | 0 / 12 |
| required/invalid/Check | 23.09 | 504.90 | 21.87× | 0 / 11 |
| required/valid/AllIssues | 5.84 | 43.18 | 7.40× | 0 / 0 |
| required/valid/Check | 4.68 | 38.38 | 8.20× | 0 / 0 |
| required_if/invalid/AllIssues | 6.90 | 378.80 | 54.87× | 0 / 8 |
| required_if/invalid/Check | 4.74 | 329.10 | 69.45× | 0 / 7 |
| required_if/valid/AllIssues | 6.75 | 194.90 | 28.87× | 0 / 2 |
| required_if/valid/Check | 4.71 | 190.50 | 40.46× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.65 | 322.70 | 48.55× | 0 / 7 |
| required_unless/invalid/Check | 4.64 | 273.50 | 58.94× | 0 / 6 |
| required_unless/valid/AllIssues | 5.85 | 182.30 | 31.17× | 0 / 2 |
| required_unless/valid/Check | 4.78 | 175.30 | 36.64× | 0 / 2 |
| required_with/invalid/AllIssues | 6.57 | 363.80 | 55.38× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 325.90 | 70.62× | 0 / 8 |
| required_with/valid/AllIssues | 5.90 | 182.40 | 30.94× | 0 / 2 |
| required_with/valid/Check | 4.69 | 180.40 | 38.43× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.54 | 370.20 | 56.60× | 0 / 9 |
| required_with_all/invalid/Check | 4.64 | 321.30 | 69.31× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.02 | 182.00 | 30.25× | 0 / 2 |
| required_with_all/valid/Check | 4.73 | 178.30 | 37.68× | 0 / 2 |
| required_without/valid/AllIssues | 5.83 | 173.20 | 29.73× | 0 / 2 |
| required_without/valid/Check | 4.69 | 170.40 | 36.34× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.82 | 192.10 | 33.02× | 0 / 2 |
| required_without_all/valid/Check | 4.68 | 190.10 | 40.64× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.63 | 362.30 | 54.66× | 0 / 9 |
| skip_unless/invalid/Check | 4.58 | 315.30 | 68.80× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.89 | 172.20 | 29.24× | 0 / 1 |
| skip_unless/valid/Check | 4.73 | 163.70 | 34.63× | 0 / 1 |
| unique/invalid/AllIssues | 39.83 | 405.90 | 10.19× | 0 / 8 |
| unique/invalid/Check | 38.01 | 354.30 | 9.32× | 0 / 7 |
| unique/valid/AllIssues | 35.63 | 251.00 | 7.04× | 0 / 4 |
| unique/valid/Check | 34.60 | 245.80 | 7.10× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.42 | 555.30 | 74.88× | 0 / 14 |
| eqcsfield/invalid/Check | 5.67 | 441.70 | 77.93× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.78 | 198.00 | 29.21× | 0 / 2 |
| eqcsfield/valid/Check | 5.77 | 190.80 | 33.08× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.47 | 326.90 | 43.78× | 0 / 8 |
| eqfield/invalid/Check | 5.63 | 277.60 | 49.32× | 0 / 8 |
| eqfield/valid/AllIssues | 6.71 | 137.50 | 20.48× | 0 / 2 |
| eqfield/valid/Check | 5.79 | 132.60 | 22.89× | 0 / 2 |
| gt/invalid/AllIssues | 51.53 | 980.30 | 19.02× | 1 / 31 |
| gt/invalid/Check | 17.51 | 874.50 | 49.94× | 0 / 28 |
| gt/valid/AllIssues | 26.27 | 122.50 | 4.66× | 0 / 1 |
| gt/valid/Check | 25.17 | 114.50 | 4.55× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.51 | 562.90 | 74.91× | 0 / 14 |
| gtcsfield/invalid/Check | 5.67 | 450.90 | 79.52× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.76 | 299.70 | 44.32× | 0 / 5 |
| gtcsfield/valid/Check | 5.67 | 302.70 | 53.38× | 0 / 5 |
| gte/invalid/AllIssues | 32.34 | 272.10 | 8.41× | 0 / 4 |
| gte/invalid/Check | 31.94 | 235.50 | 7.37× | 0 / 4 |
| gte/valid/AllIssues | 32.36 | 135.80 | 4.20× | 0 / 1 |
| gte/valid/Check | 31.96 | 131.90 | 4.13× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.45 | 557.80 | 74.86× | 0 / 14 |
| gtecsfield/invalid/Check | 5.73 | 447.90 | 78.14× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.72 | 300.40 | 44.72× | 0 / 5 |
| gtecsfield/valid/Check | 5.86 | 292.20 | 49.86× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.53 | 328.50 | 43.63× | 0 / 8 |
| gtefield/invalid/Check | 5.79 | 285.40 | 49.29× | 0 / 8 |
| gtefield/valid/AllIssues | 6.79 | 175.60 | 25.88× | 0 / 4 |
| gtefield/valid/Check | 5.82 | 168.20 | 28.91× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.55 | 331.10 | 43.83× | 0 / 8 |
| gtfield/invalid/Check | 5.79 | 295.50 | 51.01× | 0 / 8 |
| gtfield/valid/AllIssues | 6.82 | 173.40 | 25.43× | 0 / 4 |
| gtfield/valid/Check | 5.78 | 172.20 | 29.80× | 0 / 4 |
| lt/invalid/AllIssues | 32.00 | 271.70 | 8.49× | 0 / 4 |
| lt/invalid/Check | 31.59 | 228.10 | 7.22× | 0 / 4 |
| lt/valid/AllIssues | 32.25 | 135.50 | 4.20× | 0 / 1 |
| lt/valid/Check | 31.98 | 128.50 | 4.02× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.42 | 575.60 | 77.60× | 0 / 14 |
| ltcsfield/invalid/Check | 5.60 | 445.10 | 79.43× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.68 | 300.00 | 44.90× | 0 / 5 |
| ltcsfield/valid/Check | 5.70 | 288.90 | 50.67× | 0 / 5 |
| lte/invalid/AllIssues | 32.16 | 273.10 | 8.49× | 0 / 4 |
| lte/invalid/Check | 31.78 | 229.80 | 7.23× | 0 / 4 |
| lte/valid/AllIssues | 32.08 | 137.10 | 4.27× | 0 / 1 |
| lte/valid/Check | 31.86 | 132.00 | 4.14× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.42 | 563.30 | 75.90× | 0 / 14 |
| ltecsfield/invalid/Check | 5.62 | 431.60 | 76.80× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.73 | 293.00 | 43.54× | 0 / 5 |
| ltecsfield/valid/Check | 5.89 | 293.30 | 49.78× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.55 | 327.10 | 43.30× | 0 / 8 |
| ltefield/invalid/Check | 5.78 | 285.60 | 49.45× | 0 / 8 |
| ltefield/valid/AllIssues | 6.83 | 175.00 | 25.63× | 0 / 4 |
| ltefield/valid/Check | 5.78 | 166.60 | 28.83× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.52 | 336.00 | 44.69× | 0 / 8 |
| ltfield/invalid/Check | 5.77 | 288.90 | 50.03× | 0 / 8 |
| ltfield/valid/AllIssues | 6.91 | 179.80 | 26.01× | 0 / 4 |
| ltfield/valid/Check | 5.87 | 169.40 | 28.84× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.55 | 400.70 | 53.07× | 0 / 8 |
| necsfield/invalid/Check | 5.75 | 325.50 | 56.65× | 0 / 7 |
| necsfield/valid/AllIssues | 6.73 | 292.10 | 43.38× | 0 / 5 |
| necsfield/valid/Check | 5.64 | 290.90 | 51.53× | 0 / 5 |
| nefield/invalid/AllIssues | 7.50 | 280.10 | 37.35× | 0 / 5 |
| nefield/invalid/Check | 5.77 | 227.40 | 39.41× | 0 / 5 |
| nefield/valid/AllIssues | 6.57 | 162.40 | 24.71× | 0 / 4 |
| nefield/valid/Check | 5.71 | 158.50 | 27.78× | 0 / 4 |
| required/invalid/AllIssues | 27.95 | 568.00 | 20.32× | 0 / 13 |
| required/invalid/Check | 26.38 | 460.10 | 17.44× | 0 / 11 |
| required/valid/AllIssues | 14.10 | 148.60 | 10.54× | 0 / 2 |
| required/valid/Check | 12.96 | 139.20 | 10.74× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.48× / — | 3.06× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.37× / 41.94× | 17.25× / 34.31× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.89× / 38.46× | 19.18× / 32.57× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.96× / 12.87× | 6.87× / 13.42× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.54× / 16.29× | 4.48× / 16.02× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.95× / 39.97× | 20.74× / 30.53× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.22× / 5.44× | 6.51× / 5.60× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.81× / 22.96× | 5.62× / 21.69× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.59× / 7.02× | 3.51× / 7.70× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.60× / 41.57× | 7.60× / 32.33× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 53.71× / 78.39× | 41.04× / 19.06× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 16.07× / 41.37× | 15.80× / 39.80× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.08× / 31.98× | 7.65× / 26.85× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.01× / 31.19× | 7.64× / 26.33× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.53× / 34.11× | 8.41× / 27.34× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.99× / — | 8.66× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 48.11× / 76.11× | 40.45× / 72.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.35× / 74.29× | 36.37× / 70.78× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.64× / 80.61× | 38.33× / 74.96× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 57.77× / 100.65× | 47.79× / 87.49× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.24× / 77.24× | 41.66× / 72.36× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.54× / 95.87× | 43.07× / 90.37× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.87× / 23.67× | 5.95× / 22.56× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.27× / 15.34× | 2.30× / 15.07× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.93× / 233.30× | 8.33× / 23.07× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 11.90× / 36.30× | 11.51× / 28.24× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.43× / 37.13× | 9.29× / 28.78× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.23× / 36.20× | 8.99× / 30.38× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.15× / 44.72× | 19.02× / 37.75× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.40× / 16.23× | 16.12× / 14.53× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.38× / 17.92× | 3.67× / 18.17× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.96× / 7.19× | 2.02× / 6.89× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.39× / 37.61× | 8.35× / 22.06× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.66× / 30.49× | 6.56× / 25.47× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.17× / 33.17× | 7.65× / 26.21× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.67× / 35.06× | 11.26× / 28.27× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.38× / 35.38× | 8.93× / 29.55× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.33× / 35.35× | 8.95× / 27.76× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.84× / 32.92× | 8.87× / 27.96× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.57× / 29.99× | 4.52× / 24.95× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.77× / 35.34× | 8.57× / 27.20× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.53× / — | 9.32× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.86× / 39.67× | 13.04× / 32.31× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.71× / 36.42× | 14.08× / 29.33× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.79× / 43.63× | 7.01× / 34.50× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.18× / — | 4.63× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.91× / 38.79× | 6.24× / 32.16× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.24× / 35.77× | 8.48× / 28.15× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.96× / 42.27× | 18.45× / 34.13× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 16.20× / 35.23× | 11.21× / 27.50× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.43× / 83.05× | 36.76× / 77.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 43.95× / 78.40× | 36.84× / 72.52× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.52× / 78.90× | 37.46× / 73.22× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.20× / 111.72× | 43.68× / 95.88× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.02× / 71.15× | 36.95× / 68.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.76× / 69.79× | 33.16× / 66.77× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.70× / 71.74× | 34.09× / 67.38× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.86× / 32.20× | 8.08× / 26.30× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.98× / 32.82× | 7.35× / 27.24× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.36× / 36.60× | 17.94× / 31.45× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.30× / 31.52× | 7.12× / 25.04× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.93× / 22.79× | 10.89× / 21.82× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.06× / 22.90× | 11.13× / 22.06× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 79.38 | 7.86× | 0 | False |
| Rules/gt/invalid/AllIssues | 60.89 | 23.07× | 2 | False |
| Maps/required/invalid/AllIssues | 52.35 | 10.61× | 0 | False |
| Times/gt/invalid/AllIssues | 51.53 | 19.02× | 1 | False |
| Maps/gt/invalid/AllIssues | 45.61 | 12.42× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 44.35 | 4.48× | 0 | False |
| Rules/email/valid/AllIssues | 40.60 | 15.80× | 0 | False |
| Rules/ipv6/valid/AllIssues | 40.22 | 2.02× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 135.10 | 12.64× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 124.30 | 8.96× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 122.50 | 32.24× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 92.45 | 8.56× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 86.50 | 11.25× | 1 | False |
| TestKeys/valid/AllIssues | 83.21 | 12.03× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 80.81 | 10.27× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 76.78 | 34.01× | 3 | False |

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
  --current-label 'Direct index byte stores' \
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
