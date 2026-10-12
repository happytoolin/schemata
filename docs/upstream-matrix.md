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
| dive/invalid | 21.48 | 534.70 | 24.89× | 1 / 19 |
| dive/valid | 2.81 | 343.70 | 122.10× | 0 / 11 |
| empty | 1.94 | 33.01 | 17.03× | 0 / 0 |
| integer_bounds/high | 2.39 | 277.50 | 116.06× | 0 / 8 |
| integer_bounds/low | 2.34 | 253.40 | 108.43× | 0 / 8 |
| integer_bounds/valid | 1.90 | 97.10 | 51.19× | 0 / 1 |
| length/invalid | 3.68 | 268.70 | 72.98× | 0 / 8 |
| length/valid | 5.26 | 83.86 | 15.94× | 0 / 1 |
| multiple_rules/valid | 4.40 | 145.80 | 33.13× | 0 / 1 |
| nested/invalid | 3.84 | 708.60 | 184.44× | 0 / 21 |
| nested/nil | 2.55 | 203.20 | 79.72× | 0 / 6 |
| nested/valid | 2.27 | 310.20 | 136.35× | 0 / 8 |
| required_pointers/nil | 3.60 | 530.00 | 147.18× | 0 / 16 |
| required_pointers/zero | 2.04 | 206.60 | 101.32× | 0 / 6 |
| required_slice/nil | 2.45 | 251.80 | 102.69× | 0 / 8 |
| required_slice/valid | 1.90 | 82.44 | 43.37× | 0 / 1 |
| required_values/invalid | 3.60 | 655.80 | 182.22× | 0 / 22 |
| required_values/valid | 2.04 | 158.00 | 77.34× | 0 / 3 |
| siblings/invalid | 2.50 | 324.50 | 129.64× | 0 / 11 |
| siblings/valid | 1.92 | 161.20 | 84.09× | 0 / 4 |
| slice_bounds/empty | 2.37 | 261.10 | 110.22× | 0 / 8 |
| slice_bounds/long | 2.31 | 283.20 | 122.49× | 0 / 8 |
| slice_bounds/valid | 1.90 | 106.00 | 55.94× | 0 / 1 |
| string_bounds/empty | 3.59 | 259.20 | 72.20× | 0 / 8 |
| string_bounds/long | 6.61 | 287.80 | 43.57× | 0 / 8 |
| string_bounds/valid | 4.82 | 104.20 | 21.60× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.52 | 436.30 | 66.91× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.53 | 274.00 | 60.53× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.23 | 138.10 | 26.39× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.47 | 134.50 | 30.06× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 83.08 | 2572.00 | 30.96× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.02 | 1640.00 | 326.95× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.29 | 810.10 | 30.81× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.59 | 555.00 | 120.86× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.50 | 347.40 | 53.45× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.47 | 206.70 | 46.23× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.55 | 68.63 | 12.37× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.54 | 63.49 | 13.97× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.61 | 367.60 | 48.30× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.56 | 228.00 | 41.01× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.98 | 96.26 | 13.79× | 0 / 1 |
| TestChangeTag/valid/Check | 5.66 | 92.25 | 16.30× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.79 | 438.00 | 16.98× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.72 | 299.30 | 12.11× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.51 | 160.80 | 10.37× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.48 | 152.40 | 10.52× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.93 | 414.50 | 52.24× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.39 | 278.90 | 43.62× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.77 | 140.30 | 18.06× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.40 | 135.10 | 21.11× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.29 | 663.20 | 90.99× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.59 | 508.60 | 91.03× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.59 | 367.80 | 55.79× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.58 | 363.40 | 65.14× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.29 | 665.90 | 91.41× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.60 | 507.50 | 90.61× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.61 | 370.80 | 56.14× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.60 | 367.80 | 65.70× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.20 | 1224.00 | 149.25× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.63 | 726.40 | 156.79× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.17 | 64.83 | 12.55× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.45 | 59.51 | 13.38× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.87 | 108.40 | 18.46× | 0 / 1 |
| TestDurationType/valid/Check | 4.66 | 103.50 | 22.19× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.54 | 420.70 | 64.32× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.77 | 273.90 | 57.47× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.76 | 141.10 | 24.49× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.74 | 137.60 | 29.05× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.52 | 426.50 | 65.42× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.82 | 272.20 | 56.47× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.71 | 140.80 | 24.67× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.90 | 137.20 | 28.01× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.72 | 635.30 | 94.50× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.82 | 472.80 | 98.05× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.87 | 299.40 | 50.98× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.88 | 297.90 | 61.07× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.75 | 580.20 | 85.94× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.68 | 418.60 | 89.52× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.83 | 259.60 | 44.54× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.69 | 252.80 | 53.89× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.40 | 3164.00 | 304.23× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.66 | 2952.00 | 634.02× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.24 | 1951.00 | 312.86× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.71 | 1936.00 | 411.39× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.57 | 4013.00 | 379.66× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.67 | 3855.00 | 824.78× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.18 | 1979.00 | 320.17× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.58 | 1992.00 | 435.12× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.67 | 3208.00 | 300.66× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.61 | 2950.00 | 640.05× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.21 | 1774.00 | 285.90× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.64 | 1773.00 | 382.44× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.13 | 4178.00 | 375.38× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.57 | 3876.00 | 847.58× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.28 | 1939.00 | 308.61× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.65 | 1984.00 | 426.67× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.80 | 447.40 | 25.13× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.19 | 295.10 | 20.80× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.41 | 158.80 | 6.25× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.72 | 158.20 | 6.40× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.22 | 431.10 | 52.41× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.43 | 276.80 | 43.01× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.83 | 141.80 | 18.10× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.42 | 137.40 | 21.41× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.53 | 350.30 | 53.62× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.60 | 185.10 | 40.25× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.63 | 82.39 | 14.64× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.59 | 76.59 | 16.70× | 0 / 2 |
| TestGtField/invalid/AllIssues | 16.91 | 568.60 | 33.63× | 0 / 16 |
| TestGtField/invalid/Check | 15.17 | 406.10 | 26.77× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.58 | 263.90 | 15.92× | 0 / 4 |
| TestGtField/valid/Check | 15.01 | 254.60 | 16.96× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.68 | 561.30 | 28.52× | 0 / 16 |
| TestGteField/invalid/Check | 17.82 | 427.70 | 24.00× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.72 | 246.40 | 16.74× | 0 / 4 |
| TestGteField/valid/Check | 13.43 | 237.30 | 17.67× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 137.00 | 3896.00 | 28.44× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.90 | 2389.00 | 487.25× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.25 | 134.80 | 25.69× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.45 | 133.00 | 29.86× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.02 | 521.80 | 74.36× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.00 | 358.80 | 71.83× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.12 | 206.70 | 33.80× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.09 | 204.30 | 40.15× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.77 | 394.00 | 58.18× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.69 | 232.30 | 49.49× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.95 | 89.83 | 15.09× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.71 | 84.76 | 17.98× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.03 | 423.80 | 30.21× | 0 / 12 |
| TestIsGt/invalid/Check | 12.60 | 266.80 | 21.17× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.48 | 120.70 | 8.95× | 0 / 1 |
| TestIsGt/valid/Check | 12.56 | 113.40 | 9.03× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.08 | 428.10 | 23.68× | 0 / 12 |
| TestIsGte/invalid/Check | 16.97 | 273.20 | 16.10× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.69 | 118.70 | 10.15× | 0 / 1 |
| TestIsGte/valid/Check | 10.60 | 112.10 | 10.58× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.22 | 422.80 | 29.73× | 0 / 12 |
| TestIsLt/invalid/Check | 12.64 | 269.90 | 21.35× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.73 | 120.30 | 8.76× | 0 / 1 |
| TestIsLt/valid/Check | 12.55 | 117.60 | 9.37× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.14 | 427.40 | 23.56× | 0 / 12 |
| TestIsLte/invalid/Check | 17.04 | 282.50 | 16.58× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.75 | 121.40 | 10.33× | 0 / 1 |
| TestIsLte/valid/Check | 10.59 | 118.00 | 11.14× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.13 | 521.50 | 73.18× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.33 | 384.50 | 72.17× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.06 | 196.70 | 32.45× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.98 | 193.30 | 38.83× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.59 | 390.10 | 59.18× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.56 | 231.70 | 50.84× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.70 | 93.30 | 16.36× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.63 | 91.12 | 19.66× | 0 / 1 |
| TestKeys/invalid/AllIssues | 158.70 | 1634.00 | 10.30× | 1 / 38 |
| TestKeys/invalid/Check | 21.88 | 1522.00 | 69.56× | 0 / 37 |
| TestKeys/valid/AllIssues | 101.40 | 981.30 | 9.68× | 0 / 22 |
| TestKeys/valid/Check | 82.97 | 996.90 | 12.02× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.76 | 389.50 | 57.61× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.68 | 231.10 | 49.33× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.88 | 88.39 | 15.02× | 0 / 1 |
| TestLenValidation/valid/Check | 4.71 | 84.14 | 17.86× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.73 | 352.90 | 61.63× | 0 / 8 |
| TestLookup/valid/Check | 4.63 | 345.60 | 74.61× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.03 | 577.40 | 33.90× | 0 / 16 |
| TestLtField/invalid/Check | 9.63 | 415.50 | 43.16× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.61 | 262.80 | 15.82× | 0 / 4 |
| TestLtField/valid/Check | 15.11 | 259.40 | 17.17× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.64 | 569.80 | 29.01× | 0 / 16 |
| TestLteField/invalid/Check | 10.69 | 429.60 | 40.19× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.71 | 246.00 | 16.72× | 0 / 4 |
| TestLteField/valid/Check | 13.45 | 239.30 | 17.79× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 97.02 | 957.90 | 9.87× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.06 | 890.40 | 27.77× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 51.39 | 883.50 | 17.19× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.16 | 889.90 | 24.61× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 43.23 | 323.50 | 7.48× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.00 | 324.60 | 9.84× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 78.85 | 520.50 | 6.60× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.39 | 467.20 | 15.90× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 43.40 | 333.60 | 7.69× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.97 | 327.90 | 10.26× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.68 | 99.94 | 8.56× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.73 | 92.66 | 11.99× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 124.00 | 788.90 | 6.36× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.63 | 745.60 | 25.16× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 83.76 | 597.70 | 7.14× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.66 | 598.10 | 10.20× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 43.55 | 474.40 | 10.89× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.21 | 423.90 | 15.58× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 38.48 | 301.30 | 7.83× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.80 | 296.60 | 9.33× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 79.27 | 587.60 | 7.41× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 29.16 | 538.60 | 18.47× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 44.01 | 340.30 | 7.73× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.86 | 336.80 | 9.39× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 41.71 | 259.70 | 6.23× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.13 | 254.60 | 8.45× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 67.63 | 484.30 | 7.16× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.36 | 438.90 | 15.48× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 37.86 | 305.30 | 8.06× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.69 | 299.80 | 9.46× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 80.40 | 517.60 | 6.44× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.29 | 481.60 | 16.44× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 82.31 | 570.50 | 6.93× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.67 | 513.20 | 16.20× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 44.31 | 372.90 | 8.42× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.07 | 375.20 | 11.35× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 75.36 | 817.80 | 10.85× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.55 | 757.80 | 25.64× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 75.21 | 531.70 | 7.07× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.56 | 478.10 | 18.00× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 102.20 | 825.20 | 8.07× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.37 | 760.30 | 21.50× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 75.38 | 539.40 | 7.16× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.17 | 496.90 | 17.64× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.41 | 391.70 | 61.08× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.56 | 235.20 | 51.56× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.75 | 99.66 | 17.35× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.64 | 100.20 | 21.59× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.66 | 403.00 | 60.48× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.67 | 256.20 | 54.88× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.83 | 117.70 | 20.19× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.60 | 114.00 | 24.80× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.36 | 384.70 | 60.47× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.58 | 226.50 | 49.40× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.74 | 94.80 | 16.50× | 0 / 1 |
| TestMinValidation/valid/Check | 4.59 | 90.73 | 19.77× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 29.63 | 1026.00 | 34.63× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.76 | 612.40 | 128.57× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.51 | 457.20 | 70.23× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.81 | 451.10 | 93.86× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.72 | 511.40 | 76.08× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.77 | 364.40 | 76.46× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.87 | 272.40 | 46.40× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.73 | 270.00 | 57.13× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.48 | 337.40 | 52.10× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.49 | 182.80 | 40.71× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.48 | 116.40 | 21.24× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.54 | 109.90 | 24.21× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.77 | 460.20 | 52.47× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.90 | 309.80 | 44.91× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.86 | 154.00 | 8.17× | 0 / 1 |
| TestOmitZero/valid/Check | 18.39 | 146.20 | 7.95× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.61 | 277.90 | 42.03× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.74 | 230.30 | 48.59× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.76 | 73.73 | 12.80× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.71 | 68.53 | 14.56× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.81 | 393.40 | 57.75× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.62 | 254.70 | 55.18× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.79 | 108.20 | 18.70× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.62 | 102.90 | 22.25× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.76 | 418.50 | 61.88× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.75 | 275.70 | 58.08× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.54 | 57.10 | 10.31× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.49 | 50.28 | 11.20× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.57 | 119.60 | 21.48× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.59 | 112.50 | 24.52× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.55 | 664.50 | 101.40× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.83 | 512.60 | 106.13× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.48 | 494.00 | 76.25× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.60 | 442.80 | 96.32× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.69 | 309.30 | 54.36× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.70 | 300.00 | 63.88× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.64 | 354.00 | 53.28× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.59 | 212.80 | 46.38× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.80 | 84.91 | 14.65× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.62 | 79.86 | 17.29× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.72 | 693.70 | 103.17× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.71 | 546.90 | 116.19× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.85 | 261.00 | 44.58× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.84 | 254.30 | 52.52× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.34 | 1985.00 | 312.99× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.43 | 2014.00 | 370.90× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.71 | 1725.00 | 198.16× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.43 | 1610.00 | 296.39× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.98 | 701.30 | 100.49× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.85 | 686.20 | 117.28× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.81 | 313.20 | 53.89× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.73 | 312.60 | 66.10× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.79 | 311.10 | 53.68× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.68 | 305.80 | 65.36× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.55 | 611.90 | 93.35× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.82 | 451.90 | 93.79× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.40 | 416.20 | 65.03× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.85 | 277.30 | 57.16× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.56 | 141.80 | 25.51× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.62 | 135.40 | 29.31× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.48 | 432.90 | 66.77× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.64 | 288.60 | 62.25× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.78 | 142.40 | 24.63× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.79 | 136.10 | 28.44× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.43 | 2062.00 | 218.71× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.60 | 1191.00 | 258.86× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.29 | 374.00 | 59.51× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.88 | 360.80 | 73.93× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.56 | 3324.00 | 287.54× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.55 | 1836.00 | 403.78× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.29 | 460.50 | 73.26× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.74 | 454.20 | 95.74× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.24 | 2160.00 | 233.87× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.51 | 1224.00 | 271.64× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.17 | 357.00 | 57.90× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.64 | 343.90 | 74.05× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 155.50 | 1098.00 | 7.06× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.51 | 1054.00 | 19.34× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 91.52 | 889.60 | 9.72× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.31 | 892.30 | 13.66× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.53 | 368.90 | 56.54× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.59 | 237.90 | 51.78× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.80 | 380.40 | 48.78× | 0 / 12 |
| TestTranslations/invalid/Check | 5.56 | 230.20 | 41.38× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.91 | 477.90 | 69.19× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.72 | 265.60 | 56.28× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.87 | 201.10 | 34.24× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.76 | 193.30 | 40.60× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.72 | 190.10 | 28.28× | 0 / 3 |
| eq/invalid/Check | 4.66 | 166.40 | 35.71× | 0 / 3 |
| eq/valid/AllIssues | 5.79 | 54.27 | 9.37× | 0 / 0 |
| eq/valid/Check | 4.72 | 49.81 | 10.56× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.66 | 188.70 | 28.32× | 0 / 3 |
| eqfield/invalid/Check | 4.66 | 163.30 | 35.04× | 0 / 3 |
| eqfield/valid/AllIssues | 5.79 | 52.25 | 9.02× | 0 / 0 |
| eqfield/valid/Check | 4.67 | 47.18 | 10.11× | 0 / 0 |
| gt/invalid/AllIssues | 6.69 | 189.30 | 28.29× | 0 / 3 |
| gt/invalid/Check | 4.71 | 169.10 | 35.90× | 0 / 3 |
| gt/valid/AllIssues | 5.83 | 54.69 | 9.39× | 0 / 0 |
| gt/valid/Check | 4.69 | 49.95 | 10.64× | 0 / 0 |
| gte/invalid/AllIssues | 6.75 | 190.70 | 28.26× | 0 / 3 |
| gte/invalid/Check | 4.70 | 170.70 | 36.33× | 0 / 3 |
| gte/valid/AllIssues | 5.81 | 71.11 | 12.23× | 0 / 0 |
| gte/valid/Check | 4.67 | 64.88 | 13.89× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.67 | 187.50 | 28.09× | 0 / 3 |
| gtefield/invalid/Check | 4.70 | 165.90 | 35.28× | 0 / 3 |
| gtefield/valid/AllIssues | 5.80 | 52.70 | 9.09× | 0 / 0 |
| gtefield/valid/Check | 4.70 | 47.41 | 10.09× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.63 | 186.80 | 28.18× | 0 / 3 |
| gtfield/invalid/Check | 4.72 | 166.70 | 35.35× | 0 / 3 |
| gtfield/valid/AllIssues | 5.83 | 52.14 | 8.94× | 0 / 0 |
| gtfield/valid/Check | 4.69 | 47.35 | 10.10× | 0 / 0 |
| len/invalid/AllIssues | 6.65 | 192.00 | 28.86× | 0 / 3 |
| len/invalid/Check | 4.73 | 171.80 | 36.31× | 0 / 3 |
| len/valid/AllIssues | 5.82 | 54.76 | 9.41× | 0 / 0 |
| len/valid/Check | 4.71 | 49.95 | 10.60× | 0 / 0 |
| lt/invalid/AllIssues | 6.74 | 195.50 | 28.99× | 0 / 3 |
| lt/invalid/Check | 4.66 | 175.60 | 37.72× | 0 / 3 |
| lt/valid/AllIssues | 5.80 | 62.87 | 10.84× | 0 / 0 |
| lt/valid/Check | 4.69 | 58.24 | 12.42× | 0 / 0 |
| lte/invalid/AllIssues | 6.68 | 196.70 | 29.44× | 0 / 3 |
| lte/invalid/Check | 4.72 | 177.10 | 37.50× | 0 / 3 |
| lte/valid/AllIssues | 5.81 | 62.88 | 10.83× | 0 / 0 |
| lte/valid/Check | 4.68 | 58.16 | 12.42× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.59 | 186.00 | 28.21× | 0 / 3 |
| ltefield/invalid/Check | 4.65 | 164.90 | 35.45× | 0 / 3 |
| ltefield/valid/AllIssues | 5.82 | 51.92 | 8.93× | 0 / 0 |
| ltefield/valid/Check | 4.72 | 46.78 | 9.92× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.66 | 186.20 | 27.96× | 0 / 3 |
| ltfield/invalid/Check | 4.68 | 166.20 | 35.53× | 0 / 3 |
| ltfield/valid/AllIssues | 5.82 | 52.79 | 9.07× | 0 / 0 |
| ltfield/valid/Check | 4.71 | 47.64 | 10.11× | 0 / 0 |
| max/invalid/AllIssues | 6.71 | 202.30 | 30.13× | 0 / 3 |
| max/invalid/Check | 4.70 | 179.20 | 38.11× | 0 / 3 |
| max/valid/AllIssues | 5.71 | 64.48 | 11.28× | 0 / 0 |
| max/valid/Check | 4.69 | 59.63 | 12.73× | 0 / 0 |
| min/invalid/AllIssues | 6.75 | 203.20 | 30.10× | 0 / 3 |
| min/invalid/Check | 4.69 | 181.20 | 38.64× | 0 / 3 |
| min/valid/AllIssues | 6.42 | 66.77 | 10.39× | 0 / 0 |
| min/valid/Check | 4.67 | 62.43 | 13.37× | 0 / 0 |
| ne/invalid/AllIssues | 6.73 | 187.70 | 27.88× | 0 / 3 |
| ne/invalid/Check | 4.67 | 165.20 | 35.34× | 0 / 3 |
| ne/valid/AllIssues | 5.82 | 54.88 | 9.43× | 0 / 0 |
| ne/valid/Check | 4.71 | 50.26 | 10.67× | 0 / 0 |
| nefield/invalid/AllIssues | 6.57 | 189.00 | 28.75× | 0 / 3 |
| nefield/invalid/Check | 4.66 | 166.30 | 35.67× | 0 / 3 |
| nefield/valid/AllIssues | 5.81 | 51.95 | 8.94× | 0 / 0 |
| nefield/valid/Check | 4.70 | 47.21 | 10.05× | 0 / 0 |
| omitempty/valid/AllIssues | 5.82 | 47.00 | 8.08× | 0 / 0 |
| omitempty/valid/Check | 4.67 | 42.02 | 8.99× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.83 | 502.90 | 73.65× | 0 / 12 |
| excluded_if/invalid/Check | 4.85 | 384.60 | 79.27× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.90 | 232.10 | 39.35× | 0 / 3 |
| excluded_if/valid/Check | 4.82 | 229.00 | 47.53× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.67 | 481.70 | 72.24× | 0 / 12 |
| excluded_unless/invalid/Check | 4.75 | 358.20 | 75.36× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.92 | 215.10 | 36.31× | 0 / 3 |
| excluded_unless/valid/Check | 4.86 | 214.00 | 44.02× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.91 | 502.10 | 72.68× | 0 / 12 |
| excluded_with/invalid/Check | 4.73 | 387.90 | 82.06× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.81 | 226.00 | 38.88× | 0 / 3 |
| excluded_with/valid/Check | 4.73 | 228.20 | 48.25× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.77 | 595.30 | 87.97× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.75 | 486.20 | 102.38× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.81 | 283.30 | 48.76× | 0 / 4 |
| excluded_with_all/valid/Check | 4.73 | 281.60 | 59.51× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.79 | 484.50 | 71.41× | 0 / 12 |
| excluded_without/invalid/Check | 4.75 | 366.50 | 77.14× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.78 | 237.80 | 41.17× | 0 / 3 |
| excluded_without/valid/Check | 4.67 | 232.20 | 49.71× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.74 | 571.00 | 84.77× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.74 | 454.00 | 95.78× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.79 | 249.20 | 43.06× | 0 / 3 |
| excluded_without_all/valid/Check | 4.68 | 247.60 | 52.87× | 0 / 3 |
| required_if/invalid/AllIssues | 6.79 | 515.90 | 75.95× | 0 / 12 |
| required_if/invalid/Check | 4.92 | 403.00 | 81.96× | 0 / 9 |
| required_if/valid/AllIssues | 5.82 | 214.40 | 36.84× | 0 / 2 |
| required_if/valid/Check | 4.72 | 211.40 | 44.81× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.74 | 476.50 | 70.68× | 0 / 12 |
| required_unless/invalid/Check | 4.71 | 360.20 | 76.52× | 0 / 9 |
| required_unless/valid/AllIssues | 5.80 | 210.60 | 36.30× | 0 / 3 |
| required_unless/valid/Check | 4.73 | 210.50 | 44.51× | 0 / 3 |
| required_with/invalid/AllIssues | 6.68 | 487.90 | 73.00× | 0 / 12 |
| required_with/invalid/Check | 4.71 | 365.20 | 77.47× | 0 / 9 |
| required_with/valid/AllIssues | 5.75 | 214.10 | 37.24× | 0 / 3 |
| required_with/valid/Check | 4.63 | 209.70 | 45.26× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.83 | 658.20 | 96.44× | 0 / 15 |
| required_with_all/invalid/Check | 4.80 | 530.80 | 110.54× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.81 | 254.50 | 43.81× | 0 / 3 |
| required_with_all/valid/Check | 4.65 | 246.90 | 53.12× | 0 / 3 |
| required_without/invalid/AllIssues | 6.87 | 466.50 | 67.93× | 0 / 11 |
| required_without/invalid/Check | 4.90 | 348.60 | 71.08× | 0 / 8 |
| required_without/valid/AllIssues | 6.08 | 226.80 | 37.31× | 0 / 3 |
| required_without/valid/Check | 4.90 | 223.50 | 45.64× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.51 | 435.40 | 66.87× | 0 / 12 |
| required_without_all/invalid/Check | 4.54 | 326.00 | 71.73× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.77 | 196.60 | 34.06× | 0 / 4 |
| required_without_all/valid/Check | 4.62 | 188.10 | 40.74× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.74 | 454.70 | 67.44× | 0 / 11 |
| skip_unless/invalid/Check | 4.71 | 337.90 | 71.82× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.83 | 200.10 | 34.35× | 0 / 2 |
| skip_unless/valid/Check | 4.74 | 193.60 | 40.84× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 92.96 | 642.40 | 6.91× | 0 / 14 |
| dive/invalid/Check | 33.15 | 568.90 | 17.16× | 0 / 13 |
| dive/valid/AllIssues | 49.90 | 374.40 | 7.50× | 0 / 7 |
| dive/valid/Check | 36.17 | 355.70 | 9.83× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.43 | 349.00 | 54.26× | 0 / 8 |
| excluded_with/invalid/Check | 4.56 | 290.70 | 63.78× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.78 | 171.60 | 29.71× | 0 / 2 |
| excluded_with/valid/Check | 4.62 | 167.10 | 36.19× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.45 | 447.50 | 69.41× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.60 | 406.40 | 88.41× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.80 | 228.10 | 39.33× | 0 / 3 |
| excluded_with_all/valid/Check | 4.67 | 225.20 | 48.18× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.47 | 329.30 | 50.90× | 0 / 8 |
| excluded_without/invalid/Check | 4.58 | 293.80 | 64.08× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.84 | 162.60 | 27.82× | 0 / 2 |
| excluded_without/valid/Check | 4.65 | 159.60 | 34.31× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.60 | 441.10 | 66.85× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.49 | 397.50 | 88.45× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.83 | 182.00 | 31.20× | 0 / 2 |
| excluded_without_all/valid/Check | 4.64 | 176.80 | 38.09× | 0 / 2 |
| gt/invalid/AllIssues | 50.70 | 559.30 | 11.03× | 0 / 12 |
| gt/invalid/Check | 17.16 | 483.10 | 28.15× | 0 / 11 |
| gt/valid/AllIssues | 15.85 | 166.10 | 10.48× | 0 / 2 |
| gt/valid/Check | 12.83 | 158.40 | 12.35× | 0 / 2 |
| gte/invalid/AllIssues | 6.57 | 205.70 | 31.32× | 0 / 4 |
| gte/invalid/Check | 4.57 | 157.30 | 34.40× | 0 / 3 |
| gte/valid/AllIssues | 5.61 | 49.51 | 8.82× | 0 / 0 |
| gte/valid/Check | 4.56 | 44.18 | 9.68× | 0 / 0 |
| len/invalid/AllIssues | 31.68 | 408.80 | 12.90× | 0 / 9 |
| len/invalid/Check | 13.73 | 364.50 | 26.55× | 0 / 8 |
| len/valid/AllIssues | 5.77 | 49.56 | 8.59× | 0 / 0 |
| len/valid/Check | 4.76 | 45.12 | 9.47× | 0 / 0 |
| lt/invalid/AllIssues | 6.42 | 201.10 | 31.33× | 0 / 4 |
| lt/invalid/Check | 4.65 | 156.50 | 33.67× | 0 / 3 |
| lte/invalid/AllIssues | 6.41 | 202.00 | 31.52× | 0 / 4 |
| lte/invalid/Check | 4.69 | 159.40 | 33.96× | 0 / 3 |
| min/invalid/AllIssues | 6.58 | 205.70 | 31.24× | 0 / 4 |
| min/invalid/Check | 4.72 | 159.60 | 33.80× | 0 / 3 |
| min/valid/AllIssues | 5.77 | 51.19 | 8.87× | 0 / 0 |
| min/valid/Check | 4.76 | 45.18 | 9.48× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.68 | 224.60 | 33.60× | 0 / 4 |
| omitempty/invalid/Check | 4.78 | 172.60 | 36.14× | 0 / 3 |
| omitempty/valid/AllIssues | 5.79 | 48.40 | 8.36× | 0 / 0 |
| omitempty/valid/Check | 4.75 | 43.07 | 9.07× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.46 | 224.90 | 34.81× | 0 / 4 |
| omitzero/invalid/Check | 4.58 | 175.80 | 38.40× | 0 / 3 |
| omitzero/valid/AllIssues | 5.72 | 46.26 | 8.09× | 0 / 0 |
| omitzero/valid/Check | 4.79 | 40.62 | 8.48× | 0 / 0 |
| required/invalid/AllIssues | 61.54 | 540.00 | 8.77× | 0 / 12 |
| required/invalid/Check | 22.92 | 498.60 | 21.75× | 0 / 11 |
| required/valid/AllIssues | 5.76 | 42.83 | 7.44× | 0 / 0 |
| required/valid/Check | 4.61 | 37.92 | 8.23× | 0 / 0 |
| required_if/invalid/AllIssues | 6.71 | 368.90 | 55.02× | 0 / 8 |
| required_if/invalid/Check | 4.67 | 318.20 | 68.11× | 0 / 7 |
| required_if/valid/AllIssues | 6.64 | 193.70 | 29.17× | 0 / 2 |
| required_if/valid/Check | 4.63 | 187.00 | 40.35× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.46 | 316.50 | 48.96× | 0 / 7 |
| required_unless/invalid/Check | 4.52 | 269.50 | 59.61× | 0 / 6 |
| required_unless/valid/AllIssues | 5.76 | 177.60 | 30.84× | 0 / 2 |
| required_unless/valid/Check | 4.69 | 173.00 | 36.92× | 0 / 2 |
| required_with/invalid/AllIssues | 6.47 | 357.70 | 55.30× | 0 / 9 |
| required_with/invalid/Check | 4.58 | 313.60 | 68.55× | 0 / 8 |
| required_with/valid/AllIssues | 5.81 | 178.30 | 30.71× | 0 / 2 |
| required_with/valid/Check | 4.64 | 179.00 | 38.60× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.46 | 358.80 | 55.56× | 0 / 9 |
| required_with_all/invalid/Check | 4.61 | 315.00 | 68.40× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.82 | 181.40 | 31.16× | 0 / 2 |
| required_with_all/valid/Check | 4.69 | 180.30 | 38.47× | 0 / 2 |
| required_without/valid/AllIssues | 5.75 | 172.10 | 29.93× | 0 / 2 |
| required_without/valid/Check | 4.67 | 168.00 | 35.95× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.75 | 191.60 | 33.34× | 0 / 2 |
| required_without_all/valid/Check | 4.64 | 185.90 | 40.06× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.65 | 355.00 | 53.35× | 0 / 9 |
| skip_unless/invalid/Check | 4.54 | 312.40 | 68.84× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.82 | 168.10 | 28.89× | 0 / 1 |
| skip_unless/valid/Check | 4.77 | 164.40 | 34.47× | 0 / 1 |
| unique/invalid/AllIssues | 39.59 | 417.70 | 10.55× | 0 / 8 |
| unique/invalid/Check | 38.24 | 348.20 | 9.11× | 0 / 7 |
| unique/valid/AllIssues | 36.48 | 256.80 | 7.04× | 0 / 4 |
| unique/valid/Check | 35.00 | 247.40 | 7.07× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.46 | 557.90 | 74.77× | 0 / 14 |
| eqcsfield/invalid/Check | 5.74 | 444.00 | 77.31× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.69 | 198.90 | 29.73× | 0 / 2 |
| eqcsfield/valid/Check | 5.71 | 195.30 | 34.19× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.48 | 322.90 | 43.16× | 0 / 8 |
| eqfield/invalid/Check | 5.69 | 285.30 | 50.18× | 0 / 8 |
| eqfield/valid/AllIssues | 6.71 | 136.10 | 20.28× | 0 / 2 |
| eqfield/valid/Check | 5.72 | 133.40 | 23.33× | 0 / 2 |
| gt/invalid/AllIssues | 53.97 | 992.50 | 18.39× | 1 / 31 |
| gt/invalid/Check | 17.50 | 874.60 | 49.98× | 0 / 28 |
| gt/valid/AllIssues | 26.55 | 121.20 | 4.56× | 0 / 1 |
| gt/valid/Check | 25.56 | 113.30 | 4.43× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.48 | 560.30 | 74.90× | 0 / 14 |
| gtcsfield/invalid/Check | 5.74 | 442.40 | 77.06× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.68 | 307.50 | 46.00× | 0 / 5 |
| gtcsfield/valid/Check | 5.71 | 291.40 | 51.02× | 0 / 5 |
| gte/invalid/AllIssues | 32.33 | 278.10 | 8.60× | 0 / 4 |
| gte/invalid/Check | 31.81 | 232.80 | 7.32× | 0 / 4 |
| gte/valid/AllIssues | 32.03 | 136.40 | 4.26× | 0 / 1 |
| gte/valid/Check | 31.94 | 130.90 | 4.10× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.44 | 555.70 | 74.73× | 0 / 14 |
| gtecsfield/invalid/Check | 5.65 | 440.70 | 77.99× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.82 | 302.30 | 44.30× | 0 / 5 |
| gtecsfield/valid/Check | 5.89 | 300.00 | 50.90× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.59 | 347.80 | 45.82× | 0 / 8 |
| gtefield/invalid/Check | 5.76 | 281.80 | 48.92× | 0 / 8 |
| gtefield/valid/AllIssues | 6.82 | 173.80 | 25.48× | 0 / 4 |
| gtefield/valid/Check | 5.83 | 174.10 | 29.88× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.63 | 329.40 | 43.17× | 0 / 8 |
| gtfield/invalid/Check | 5.75 | 289.60 | 50.33× | 0 / 8 |
| gtfield/valid/AllIssues | 6.71 | 176.30 | 26.27× | 0 / 4 |
| gtfield/valid/Check | 5.78 | 172.00 | 29.75× | 0 / 4 |
| lt/invalid/AllIssues | 32.20 | 277.80 | 8.63× | 0 / 4 |
| lt/invalid/Check | 31.82 | 229.90 | 7.23× | 0 / 4 |
| lt/valid/AllIssues | 32.37 | 136.70 | 4.22× | 0 / 1 |
| lt/valid/Check | 32.02 | 130.00 | 4.06× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.57 | 577.70 | 76.31× | 0 / 14 |
| ltcsfield/invalid/Check | 5.76 | 451.00 | 78.30× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.67 | 301.90 | 45.30× | 0 / 5 |
| ltcsfield/valid/Check | 5.81 | 296.90 | 51.10× | 0 / 5 |
| lte/invalid/AllIssues | 32.31 | 288.30 | 8.92× | 0 / 4 |
| lte/invalid/Check | 31.74 | 239.20 | 7.54× | 0 / 4 |
| lte/valid/AllIssues | 32.23 | 137.90 | 4.28× | 0 / 1 |
| lte/valid/Check | 31.97 | 131.90 | 4.13× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.52 | 568.70 | 75.64× | 0 / 14 |
| ltecsfield/invalid/Check | 5.75 | 445.70 | 77.58× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.81 | 300.90 | 44.19× | 0 / 5 |
| ltecsfield/valid/Check | 5.97 | 307.80 | 51.57× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.59 | 331.90 | 43.70× | 0 / 8 |
| ltefield/invalid/Check | 5.80 | 289.00 | 49.84× | 0 / 8 |
| ltefield/valid/AllIssues | 6.76 | 173.50 | 25.67× | 0 / 4 |
| ltefield/valid/Check | 5.83 | 170.40 | 29.24× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.54 | 325.40 | 43.15× | 0 / 8 |
| ltfield/invalid/Check | 5.81 | 288.80 | 49.71× | 0 / 8 |
| ltfield/valid/AllIssues | 6.66 | 172.80 | 25.96× | 0 / 4 |
| ltfield/valid/Check | 5.84 | 170.90 | 29.24× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.53 | 406.90 | 54.05× | 0 / 8 |
| necsfield/invalid/Check | 5.68 | 323.90 | 56.97× | 0 / 7 |
| necsfield/valid/AllIssues | 6.63 | 293.60 | 44.26× | 0 / 5 |
| necsfield/valid/Check | 5.74 | 292.00 | 50.85× | 0 / 5 |
| nefield/invalid/AllIssues | 7.53 | 270.90 | 35.96× | 0 / 5 |
| nefield/invalid/Check | 5.71 | 232.50 | 40.69× | 0 / 5 |
| nefield/valid/AllIssues | 6.62 | 163.10 | 24.65× | 0 / 4 |
| nefield/valid/Check | 5.72 | 157.80 | 27.57× | 0 / 4 |
| required/invalid/AllIssues | 27.57 | 560.30 | 20.32× | 0 / 13 |
| required/invalid/Check | 26.11 | 464.00 | 17.77× | 0 / 11 |
| required/valid/AllIssues | 13.70 | 144.80 | 10.57× | 0 / 2 |
| required/valid/Check | 12.82 | 140.90 | 10.99× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.08× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.96× / 42.59× | 17.12× / 34.00× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.87× / 38.39× | 18.37× / 31.56× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.00× / 13.21× | 6.75× / 13.33× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.63× / 16.50× | 4.70× / 16.16× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.19× / 39.08× | 20.54× / 30.46× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.27× / 5.36× | 6.56× / 5.59× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.91× / 23.55× | 5.70× / 21.87× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.66× / 7.03× | 3.49× / 7.52× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.00× / 42.04× | 7.87× / 32.53× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.49× / 79.16× | 40.90× / 18.69× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.32× / 42.32× | 15.10× / 38.36× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.41× / 31.60× | 7.72× / 26.64× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.02× / 31.00× | 7.60× / 26.04× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.42× / 33.94× | 8.47× / 26.91× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.19× / — | 9.22× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.53× / 79.27× | 39.35× / 73.65× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 44.02× / 75.36× | 36.31× / 72.24× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.25× / 82.06× | 38.88× / 72.68× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.51× / 102.38× | 48.76× / 87.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.71× / 77.14× | 41.17× / 71.41× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.87× / 95.78× | 43.06× / 84.77× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.21× / 22.65× | 5.89× / 21.32× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.26× / 15.35× | 2.40× / 14.09× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.14× / 226.76× | 8.22× / 20.55× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 11.98× / 35.44× | 11.13× / 29.02× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.50× / 34.94× | 9.32× / 28.14× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.65× / 34.83× | 9.27× / 27.98× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.81× / 44.98× | 18.05× / 37.51× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.38× / 16.04× | 16.23× / 14.36× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.27× / 17.91× | 3.62× / 18.08× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.88× / 6.92× | 1.98× / 7.03× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.39× / 38.15× | 8.36× / 21.78× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.69× / 30.54× | 6.50× / 25.80× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.41× / 32.03× | 7.81× / 26.70× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.29× / 35.47× | 10.45× / 29.83× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.46× / 36.21× | 9.16× / 28.01× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.52× / 36.05× | 9.37× / 28.13× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.14× / 32.42× | 8.88× / 27.76× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.56× / 29.19× | 4.68× / 25.38× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.97× / 35.76× | 8.79× / 28.03× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.73× / — | 9.76× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.74× / 39.55× | 12.82× / 31.41× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.53× / 36.07× | 14.32× / 29.31× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.72× / 42.64× | 7.09× / 34.80× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.22× / — | 4.50× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.18× / 40.00× | 6.61× / 29.50× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.65× / 34.79× | 8.78× / 27.80× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.54× / 41.77× | 18.61× / 33.46× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.85× / 35.17× | 11.85× / 27.15× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 44.81× / 81.96× | 36.84× / 75.95× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.51× / 76.52× | 36.30× / 70.68× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.26× / 77.47× | 37.24× / 73.00× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.12× / 110.54× | 43.81× / 96.44× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.64× / 71.08× | 37.31× / 67.93× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.74× / 71.73× | 34.06× / 66.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 40.84× / 71.82× | 34.35× / 67.44× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.85× / 32.53× | 8.02× / 26.28× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.31× / 33.08× | 7.60× / 26.01× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.72× / 36.23× | 17.99× / 30.55× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.95× / 30.58× | 6.72× / 25.41× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.02× / 22.73× | 10.93× / 22.08× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.24× / 22.62× | 11.00× / 22.13× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.49%** of runtime statements. The union with the new upstream and core tests covers **97.49%** (0 additional statements out of 678). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 92.96 | 6.91× | 0 | False |
| Rules/gt/invalid/AllIssues | 65.51 | 20.55× | 2 | False |
| Maps/required/invalid/AllIssues | 61.54 | 8.77× | 0 | False |
| Times/gt/invalid/AllIssues | 53.97 | 18.39× | 1 | False |
| Maps/gt/invalid/AllIssues | 50.70 | 11.03× | 0 | False |
| Maps/dive/valid/AllIssues | 49.90 | 7.50× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.37 | 4.70× | 0 | False |
| Rules/email/valid/AllIssues | 42.35 | 15.10× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 158.70 | 10.30× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 155.50 | 7.06× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 137.00 | 28.44× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 124.00 | 6.36× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 102.20 | 8.07× | 1 | False |
| TestKeys/valid/AllIssues | 101.40 | 9.68× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 97.02 | 9.87× | 1 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 91.52 | 9.72× | 0 | False |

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
  --current-label 'Short index path buffer' \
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
