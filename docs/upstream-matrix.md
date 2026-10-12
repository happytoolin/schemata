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
| Cached map key issue paths | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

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
| dive/invalid | 23.59 | 650.00 | 27.55× | 1 / 19 |
| dive/valid | 3.13 | 438.30 | 139.99× | 0 / 11 |
| empty | 2.06 | 38.15 | 18.47× | 0 / 0 |
| integer_bounds/high | 2.66 | 320.10 | 120.43× | 0 / 8 |
| integer_bounds/low | 2.74 | 311.00 | 113.42× | 0 / 8 |
| integer_bounds/valid | 2.04 | 121.50 | 59.50× | 0 / 1 |
| length/invalid | 3.94 | 292.40 | 74.27× | 0 / 8 |
| length/valid | 5.39 | 92.84 | 17.22× | 0 / 1 |
| multiple_rules/valid | 5.02 | 162.40 | 32.33× | 0 / 1 |
| nested/invalid | 4.08 | 929.30 | 227.55× | 0 / 21 |
| nested/nil | 2.81 | 239.70 | 85.27× | 0 / 6 |
| nested/valid | 2.49 | 361.50 | 145.30× | 0 / 8 |
| required_pointers/nil | 3.86 | 653.00 | 169.21× | 0 / 16 |
| required_pointers/zero | 2.40 | 244.00 | 101.58× | 0 / 6 |
| required_slice/nil | 2.60 | 297.30 | 114.35× | 0 / 8 |
| required_slice/valid | 2.08 | 100.30 | 48.22× | 0 / 1 |
| required_values/invalid | 4.28 | 972.00 | 227.00× | 0 / 22 |
| required_values/valid | 2.25 | 173.50 | 77.18× | 0 / 3 |
| siblings/invalid | 2.71 | 397.90 | 146.56× | 0 / 11 |
| siblings/valid | 2.09 | 184.20 | 88.18× | 0 / 4 |
| slice_bounds/empty | 2.56 | 310.30 | 121.07× | 0 / 8 |
| slice_bounds/long | 2.52 | 336.70 | 133.56× | 0 / 8 |
| slice_bounds/valid | 2.07 | 119.70 | 57.88× | 0 / 1 |
| string_bounds/empty | 3.86 | 312.80 | 80.97× | 0 / 8 |
| string_bounds/long | 7.36 | 345.80 | 47.00× | 0 / 8 |
| string_bounds/valid | 5.15 | 121.80 | 23.65× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 8.38 | 539.80 | 64.40× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 5.27 | 347.00 | 65.83× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.87 | 160.00 | 27.27× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 5.19 | 158.70 | 30.59× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 67.42 | 2865.00 | 42.49× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.70 | 2090.00 | 366.67× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 31.82 | 1010.00 | 31.74× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 5.64 | 712.50 | 126.26× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 7.33 | 430.90 | 58.77× | 0 / 12 |
| TestBoolEqual/invalid/Check | 5.27 | 253.90 | 48.21× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 7.23 | 74.35 | 10.28× | 0 / 1 |
| TestBoolEqual/valid/Check | 5.11 | 75.03 | 14.69× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 8.31 | 472.40 | 56.83× | 0 / 12 |
| TestChangeTag/invalid/Check | 6.43 | 324.00 | 50.35× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 8.21 | 111.70 | 13.61× | 0 / 1 |
| TestChangeTag/valid/Check | 6.49 | 103.80 | 16.00× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 28.42 | 607.40 | 21.37× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 36.87 | 388.40 | 10.53× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 17.95 | 178.10 | 9.92× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 16.22 | 179.80 | 11.09× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.71 | 499.00 | 57.28× | 0 / 14 |
| TestContainsValidation/invalid/Check | 7.55 | 374.20 | 49.56× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 9.06 | 182.40 | 20.12× | 0 / 3 |
| TestContainsValidation/valid/Check | 7.68 | 158.00 | 20.58× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 9.93 | 921.90 | 92.82× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 6.72 | 612.20 | 91.07× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 8.10 | 439.60 | 54.26× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 6.27 | 415.20 | 66.25× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 8.65 | 829.50 | 95.90× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 6.68 | 644.20 | 96.42× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 7.35 | 485.80 | 66.10× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 6.39 | 434.30 | 67.93× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 11.82 | 1802.00 | 152.45× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 6.15 | 1091.00 | 177.31× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.81 | 76.95 | 13.25× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 5.10 | 83.26 | 16.32× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.92 | 121.70 | 17.60× | 0 / 1 |
| TestDurationType/valid/Check | 6.15 | 120.60 | 19.61× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 8.22 | 513.80 | 62.48× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.33 | 331.40 | 62.21× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.56 | 159.60 | 24.32× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.40 | 171.20 | 31.72× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 7.06 | 533.30 | 75.54× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.31 | 314.10 | 59.20× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.45 | 157.80 | 24.45× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.50 | 160.60 | 29.17× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 7.48 | 775.60 | 103.68× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.26 | 537.40 | 102.17× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.59 | 350.30 | 53.15× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.32 | 338.20 | 63.60× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 7.32 | 729.00 | 99.63× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 5.33 | 486.60 | 91.21× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.34 | 298.00 | 47.00× | 0 / 4 |
| TestExcludedUnless/valid/Check | 5.14 | 290.10 | 56.41× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 11.27 | 3770.00 | 334.52× | 0 / 64 |
| TestExcludedWith/invalid/Check | 5.22 | 3445.00 | 660.34× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 7.62 | 2248.00 | 294.90× | 0 / 30 |
| TestExcludedWith/valid/Check | 5.32 | 2407.00 | 452.10× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 11.72 | 5175.00 | 441.55× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 5.39 | 4809.00 | 892.37× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 7.10 | 2306.00 | 324.74× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 5.28 | 2463.00 | 466.57× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 12.94 | 4198.00 | 324.42× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.93 | 3943.00 | 799.15× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.61 | 2099.00 | 317.60× | 0 / 29 |
| TestExcludedWithout/valid/Check | 5.45 | 2078.00 | 381.00× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 12.28 | 5074.00 | 413.19× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 5.15 | 5252.00 | 1020.60× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.82 | 2270.00 | 332.89× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 5.26 | 2331.00 | 443.07× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 18.41 | 508.30 | 27.61× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 15.42 | 340.70 | 22.09× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 27.47 | 198.40 | 7.22× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 26.80 | 169.80 | 6.34× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 9.03 | 487.80 | 54.02× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 7.25 | 365.70 | 50.46× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 8.29 | 156.20 | 18.84× | 0 / 3 |
| TestExcludesValidation/valid/Check | 7.11 | 155.70 | 21.91× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 7.25 | 404.00 | 55.74× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.87 | 217.50 | 44.69× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.06 | 89.37 | 14.74× | 0 / 2 |
| TestExistsValidation/valid/Check | 5.13 | 87.75 | 17.12× | 0 / 2 |
| TestGtField/invalid/AllIssues | 19.34 | 693.40 | 35.85× | 0 / 16 |
| TestGtField/invalid/Check | 17.20 | 484.20 | 28.15× | 0 / 11 |
| TestGtField/valid/AllIssues | 19.11 | 302.50 | 15.83× | 0 / 4 |
| TestGtField/valid/Check | 17.06 | 298.10 | 17.47× | 0 / 4 |
| TestGteField/invalid/AllIssues | 22.12 | 672.50 | 30.40× | 0 / 16 |
| TestGteField/invalid/Check | 19.76 | 547.10 | 27.69× | 0 / 11 |
| TestGteField/valid/AllIssues | 16.88 | 281.30 | 16.66× | 0 / 4 |
| TestGteField/valid/Check | 14.81 | 265.40 | 17.92× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 48.96 | 4461.00 | 91.12× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 5.17 | 2890.00 | 559.32× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 6.06 | 151.60 | 25.02× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.97 | 151.40 | 30.46× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.81 | 617.00 | 78.98× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.50 | 419.20 | 76.20× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.77 | 247.00 | 36.50× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.63 | 231.60 | 41.14× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.38 | 453.70 | 61.47× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 5.04 | 285.20 | 56.60× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.45 | 92.39 | 14.32× | 0 / 1 |
| TestIsEqValidation/valid/Check | 5.02 | 88.63 | 17.67× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 15.90 | 483.30 | 30.40× | 0 / 12 |
| TestIsGt/invalid/Check | 13.92 | 316.60 | 22.74× | 0 / 7 |
| TestIsGt/valid/AllIssues | 14.83 | 139.80 | 9.43× | 0 / 1 |
| TestIsGt/valid/Check | 13.74 | 131.20 | 9.55× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 19.15 | 488.40 | 25.50× | 0 / 12 |
| TestIsGte/invalid/Check | 18.84 | 328.10 | 17.42× | 0 / 7 |
| TestIsGte/valid/AllIssues | 12.54 | 127.00 | 10.13× | 0 / 1 |
| TestIsGte/valid/Check | 11.28 | 121.80 | 10.80× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 15.21 | 490.20 | 32.23× | 0 / 12 |
| TestIsLt/invalid/Check | 13.49 | 312.70 | 23.18× | 0 / 7 |
| TestIsLt/valid/AllIssues | 14.95 | 138.20 | 9.24× | 0 / 1 |
| TestIsLt/valid/Check | 13.41 | 131.20 | 9.78× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 20.42 | 527.90 | 25.85× | 0 / 12 |
| TestIsLte/invalid/Check | 18.53 | 331.30 | 17.88× | 0 / 7 |
| TestIsLte/valid/AllIssues | 12.47 | 134.80 | 10.81× | 0 / 1 |
| TestIsLte/valid/Check | 11.60 | 130.50 | 11.25× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.60 | 590.30 | 77.64× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.51 | 427.00 | 77.51× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.49 | 216.20 | 33.34× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.34 | 218.00 | 40.79× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 7.12 | 447.30 | 62.80× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.89 | 263.40 | 53.85× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 6.13 | 99.67 | 16.26× | 0 / 1 |
| TestIsNeValidation/valid/Check | 5.15 | 96.57 | 18.75× | 0 / 1 |
| TestKeys/invalid/AllIssues | 106.10 | 1862.00 | 17.55× | 0 / 38 |
| TestKeys/invalid/Check | 5.86 | 1780.00 | 303.70× | 0 / 37 |
| TestKeys/valid/AllIssues | 63.00 | 1180.00 | 18.73× | 0 / 22 |
| TestKeys/valid/Check | 13.08 | 1295.00 | 99.01× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 7.21 | 418.30 | 58.03× | 0 / 12 |
| TestLenValidation/invalid/Check | 5.04 | 268.20 | 53.19× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.27 | 95.62 | 15.26× | 0 / 1 |
| TestLenValidation/valid/Check | 4.99 | 87.97 | 17.64× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.98 | 387.80 | 64.86× | 0 / 8 |
| TestLookup/valid/Check | 4.90 | 364.30 | 74.33× | 0 / 8 |
| TestLtField/invalid/AllIssues | 18.40 | 638.90 | 34.72× | 0 / 16 |
| TestLtField/invalid/Check | 10.32 | 461.70 | 44.74× | 0 / 11 |
| TestLtField/valid/AllIssues | 17.48 | 289.50 | 16.56× | 0 / 4 |
| TestLtField/valid/Check | 15.72 | 284.50 | 18.10× | 0 / 4 |
| TestLteField/invalid/AllIssues | 21.45 | 663.20 | 30.92× | 0 / 16 |
| TestLteField/invalid/Check | 11.53 | 476.80 | 41.35× | 0 / 11 |
| TestLteField/valid/AllIssues | 15.87 | 265.10 | 16.70× | 0 / 4 |
| TestLteField/valid/Check | 14.47 | 262.70 | 18.15× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 90.18 | 1096.00 | 12.15× | 0 / 21 |
| TestMapDiveValidation/invalid/Check | 33.88 | 997.40 | 29.44× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 47.15 | 980.50 | 20.80× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 39.81 | 997.70 | 25.06× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 34.38 | 344.30 | 10.01× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 34.84 | 346.40 | 9.94× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 45.09 | 579.20 | 12.85× | 0 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 30.70 | 514.00 | 16.74× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 34.61 | 367.10 | 10.61× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 33.22 | 358.30 | 10.79× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 8.10 | 109.20 | 13.48× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 8.31 | 102.60 | 12.35× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 73.19 | 875.50 | 11.96× | 0 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 31.55 | 853.40 | 27.05× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 61.03 | 657.10 | 10.77× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 61.89 | 676.90 | 10.94× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 42.14 | 524.20 | 12.44× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 28.85 | 507.90 | 17.60× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 35.10 | 326.80 | 9.31× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 34.16 | 331.30 | 9.70× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 45.20 | 647.50 | 14.33× | 0 / 15 |
| TestMapPointerStructFallback/invalid/Check | 29.43 | 580.00 | 19.71× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.87 | 364.80 | 9.89× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 37.87 | 369.50 | 9.76× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 32.06 | 288.00 | 8.98× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 31.67 | 281.60 | 8.89× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 45.11 | 542.60 | 12.03× | 0 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 29.67 | 479.20 | 16.15× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 35.10 | 334.30 | 9.52× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.82 | 340.80 | 10.38× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 47.69 | 605.50 | 12.70× | 0 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.59 | 535.30 | 17.50× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 71.61 | 623.00 | 8.70× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.97 | 548.10 | 16.62× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 35.94 | 417.90 | 11.63× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 34.53 | 402.20 | 11.65× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 50.52 | 907.20 | 17.96× | 0 / 18 |
| TestMapStructNamespace/invalid/Check | 31.03 | 848.70 | 27.35× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 43.76 | 594.90 | 13.59× | 0 / 14 |
| TestMapStructPointerValidation/invalid/Check | 28.62 | 546.50 | 19.10× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 61.52 | 911.30 | 14.81× | 0 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 37.00 | 866.90 | 23.43× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 44.03 | 591.90 | 13.44× | 0 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 29.92 | 535.10 | 17.88× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.77 | 429.60 | 63.48× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.73 | 259.90 | 54.91× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 6.45 | 106.30 | 16.48× | 0 / 1 |
| TestMaxValidation/valid/Check | 5.08 | 100.10 | 19.71× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 7.47 | 481.70 | 64.45× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 5.33 | 301.70 | 56.58× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 6.41 | 131.50 | 20.51× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 5.12 | 125.40 | 24.47× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 7.18 | 420.70 | 58.61× | 0 / 12 |
| TestMinValidation/invalid/Check | 5.00 | 265.10 | 53.02× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.25 | 102.20 | 16.34× | 0 / 1 |
| TestMinValidation/valid/Check | 4.91 | 95.92 | 19.54× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 34.30 | 1202.00 | 35.04× | 1 / 27 |
| TestNameNamespace/invalid/Check | 5.03 | 707.30 | 140.56× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 7.03 | 503.70 | 71.69× | 0 / 12 |
| TestNameNamespace/valid/Check | 5.08 | 516.30 | 101.67× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 7.19 | 591.10 | 82.19× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 5.25 | 455.50 | 86.81× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.24 | 318.80 | 51.08× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 5.62 | 312.80 | 55.66× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 7.25 | 415.70 | 57.33× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 5.22 | 235.70 | 45.11× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 6.00 | 125.20 | 20.87× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 5.21 | 125.00 | 24.02× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.22 | 537.50 | 58.28× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.53 | 350.30 | 46.53× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 20.66 | 163.90 | 7.93× | 0 / 1 |
| TestOmitZero/valid/Check | 19.46 | 159.80 | 8.21× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 7.51 | 336.20 | 44.77× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 5.04 | 271.10 | 53.83× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 6.32 | 83.00 | 13.13× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 5.29 | 73.49 | 13.91× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 7.41 | 455.40 | 61.48× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 5.19 | 302.70 | 58.32× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.24 | 121.50 | 19.48× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 5.08 | 112.40 | 22.13× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 7.45 | 487.20 | 65.44× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 5.40 | 324.90 | 60.21× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 6.24 | 67.00 | 10.74× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 5.01 | 53.73 | 10.72× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.89 | 129.50 | 21.99× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.97 | 131.80 | 26.50× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 7.23 | 787.20 | 108.85× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.14 | 583.60 | 113.59× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 7.09 | 548.60 | 77.40× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.82 | 518.90 | 107.75× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.02 | 338.30 | 56.19× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.98 | 334.30 | 67.18× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 7.09 | 410.60 | 57.92× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.86 | 238.30 | 49.08× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.31 | 90.64 | 14.37× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.82 | 85.00 | 17.64× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 7.54 | 876.90 | 116.38× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 5.01 | 656.50 | 131.01× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.43 | 281.00 | 43.72× | 0 / 5 |
| TestRequiredUnless/valid/Check | 5.33 | 284.80 | 53.44× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.97 | 2326.00 | 333.72× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 6.14 | 2430.00 | 395.70× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 9.40 | 2123.00 | 225.75× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 6.13 | 1741.00 | 284.11× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.85 | 800.20 | 101.94× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.51 | 819.80 | 125.99× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.63 | 374.60 | 56.53× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 5.19 | 349.50 | 67.34× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.28 | 376.80 | 59.96× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 5.47 | 342.30 | 62.54× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 7.89 | 733.60 | 92.92× | 0 / 15 |
| TestSkipUnless/invalid/Check | 5.75 | 515.00 | 89.55× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.91 | 487.40 | 70.55× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 5.24 | 311.30 | 59.43× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 6.55 | 178.90 | 27.31× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.96 | 147.30 | 29.72× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 7.48 | 529.70 | 70.81× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 5.43 | 363.80 | 66.95× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.62 | 169.90 | 25.66× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 5.49 | 161.70 | 29.44× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 10.80 | 2565.00 | 237.50× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 5.62 | 1681.00 | 299.00× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 7.39 | 441.40 | 59.73× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.56 | 405.50 | 72.93× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 12.71 | 4040.00 | 317.86× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 5.92 | 2349.00 | 396.79× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 7.80 | 539.20 | 69.08× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.58 | 508.10 | 91.04× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.87 | 2586.00 | 262.14× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.93 | 1563.00 | 317.10× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.72 | 390.10 | 58.03× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 5.18 | 401.60 | 77.45× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 97.11 | 1316.00 | 13.55× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 60.77 | 1277.00 | 21.01× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 72.79 | 1004.00 | 13.79× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 71.99 | 1030.00 | 14.31× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 7.79 | 451.80 | 58.03× | 0 / 12 |
| TestTimeRequired/invalid/Check | 5.02 | 297.00 | 59.14× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 8.54 | 465.60 | 54.51× | 0 / 12 |
| TestTranslations/invalid/Check | 6.25 | 298.00 | 47.64× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.43 | 566.00 | 76.22× | 0 / 12 |
| TestValuerInterface/invalid/Check | 5.46 | 319.40 | 58.52× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.56 | 220.70 | 33.66× | 0 / 3 |
| TestValuerInterface/valid/Check | 5.11 | 214.10 | 41.87× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 7.07 | 216.00 | 30.54× | 0 / 3 |
| eq/invalid/Check | 5.52 | 221.60 | 40.13× | 0 / 3 |
| eq/valid/AllIssues | 6.22 | 57.78 | 9.29× | 0 / 0 |
| eq/valid/Check | 5.01 | 54.50 | 10.89× | 0 / 0 |
| eqfield/invalid/AllIssues | 7.37 | 217.20 | 29.47× | 0 / 3 |
| eqfield/invalid/Check | 5.22 | 202.00 | 38.66× | 0 / 3 |
| eqfield/valid/AllIssues | 6.25 | 57.63 | 9.21× | 0 / 0 |
| eqfield/valid/Check | 5.55 | 53.24 | 9.60× | 0 / 0 |
| gt/invalid/AllIssues | 7.46 | 229.20 | 30.74× | 0 / 3 |
| gt/invalid/Check | 5.10 | 204.20 | 40.04× | 0 / 3 |
| gt/valid/AllIssues | 6.52 | 61.91 | 9.50× | 0 / 0 |
| gt/valid/Check | 5.34 | 56.40 | 10.55× | 0 / 0 |
| gte/invalid/AllIssues | 7.73 | 225.60 | 29.19× | 0 / 3 |
| gte/invalid/Check | 5.49 | 215.80 | 39.32× | 0 / 3 |
| gte/valid/AllIssues | 6.48 | 80.93 | 12.50× | 0 / 0 |
| gte/valid/Check | 5.25 | 69.71 | 13.29× | 0 / 0 |
| gtefield/invalid/AllIssues | 7.42 | 224.50 | 30.24× | 0 / 3 |
| gtefield/invalid/Check | 5.45 | 197.70 | 36.28× | 0 / 3 |
| gtefield/valid/AllIssues | 6.36 | 56.58 | 8.90× | 0 / 0 |
| gtefield/valid/Check | 5.18 | 52.82 | 10.19× | 0 / 0 |
| gtfield/invalid/AllIssues | 7.47 | 227.40 | 30.44× | 0 / 3 |
| gtfield/invalid/Check | 5.11 | 207.50 | 40.61× | 0 / 3 |
| gtfield/valid/AllIssues | 6.36 | 56.29 | 8.85× | 0 / 0 |
| gtfield/valid/Check | 5.15 | 51.52 | 10.01× | 0 / 0 |
| len/invalid/AllIssues | 7.37 | 216.30 | 29.36× | 0 / 3 |
| len/invalid/Check | 5.06 | 199.60 | 39.45× | 0 / 3 |
| len/valid/AllIssues | 6.39 | 59.57 | 9.32× | 0 / 0 |
| len/valid/Check | 4.96 | 54.86 | 11.05× | 0 / 0 |
| lt/invalid/AllIssues | 7.65 | 245.20 | 32.06× | 0 / 3 |
| lt/invalid/Check | 5.29 | 216.20 | 40.86× | 0 / 3 |
| lt/valid/AllIssues | 6.57 | 73.70 | 11.23× | 0 / 0 |
| lt/valid/Check | 5.37 | 67.82 | 12.62× | 0 / 0 |
| lte/invalid/AllIssues | 7.40 | 237.10 | 32.05× | 0 / 3 |
| lte/invalid/Check | 5.08 | 208.10 | 41.00× | 0 / 3 |
| lte/valid/AllIssues | 6.19 | 71.32 | 11.51× | 0 / 0 |
| lte/valid/Check | 5.30 | 63.89 | 12.06× | 0 / 0 |
| ltefield/invalid/AllIssues | 7.26 | 219.80 | 30.29× | 0 / 3 |
| ltefield/invalid/Check | 4.91 | 201.30 | 40.99× | 0 / 3 |
| ltefield/valid/AllIssues | 7.47 | 58.76 | 7.87× | 0 / 0 |
| ltefield/valid/Check | 5.49 | 52.54 | 9.56× | 0 / 0 |
| ltfield/invalid/AllIssues | 7.34 | 221.00 | 30.10× | 0 / 3 |
| ltfield/invalid/Check | 5.23 | 189.80 | 36.30× | 0 / 3 |
| ltfield/valid/AllIssues | 6.23 | 55.72 | 8.94× | 0 / 0 |
| ltfield/valid/Check | 4.89 | 50.62 | 10.35× | 0 / 0 |
| max/invalid/AllIssues | 7.22 | 225.30 | 31.22× | 0 / 3 |
| max/invalid/Check | 5.03 | 207.80 | 41.35× | 0 / 3 |
| max/valid/AllIssues | 6.08 | 70.33 | 11.57× | 0 / 0 |
| max/valid/Check | 5.18 | 65.26 | 12.60× | 0 / 0 |
| min/invalid/AllIssues | 7.41 | 224.50 | 30.30× | 0 / 3 |
| min/invalid/Check | 4.84 | 206.90 | 42.74× | 0 / 3 |
| min/valid/AllIssues | 7.26 | 75.99 | 10.46× | 0 / 0 |
| min/valid/Check | 5.11 | 68.01 | 13.30× | 0 / 0 |
| ne/invalid/AllIssues | 7.12 | 238.40 | 33.48× | 0 / 3 |
| ne/invalid/Check | 4.98 | 194.70 | 39.10× | 0 / 3 |
| ne/valid/AllIssues | 6.26 | 63.06 | 10.08× | 0 / 0 |
| ne/valid/Check | 5.16 | 54.43 | 10.55× | 0 / 0 |
| nefield/invalid/AllIssues | 7.62 | 217.70 | 28.56× | 0 / 3 |
| nefield/invalid/Check | 5.15 | 194.90 | 37.83× | 0 / 3 |
| nefield/valid/AllIssues | 6.57 | 56.78 | 8.64× | 0 / 0 |
| nefield/valid/Check | 5.13 | 51.21 | 9.98× | 0 / 0 |
| omitempty/valid/AllIssues | 6.34 | 51.61 | 8.14× | 0 / 0 |
| omitempty/valid/Check | 5.27 | 44.78 | 8.50× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 7.29 | 567.60 | 77.91× | 0 / 12 |
| excluded_if/invalid/Check | 5.28 | 443.90 | 84.06× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.25 | 250.70 | 40.12× | 0 / 3 |
| excluded_if/valid/Check | 5.11 | 252.50 | 49.41× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 7.89 | 640.20 | 81.11× | 0 / 12 |
| excluded_unless/invalid/Check | 5.13 | 389.70 | 75.96× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.43 | 241.50 | 37.56× | 0 / 3 |
| excluded_unless/valid/Check | 4.98 | 236.90 | 47.55× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.29 | 628.50 | 86.23× | 0 / 12 |
| excluded_with/invalid/Check | 5.19 | 462.70 | 89.19× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.34 | 248.60 | 39.24× | 0 / 3 |
| excluded_with/valid/Check | 5.40 | 240.10 | 44.47× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 7.14 | 657.80 | 92.13× | 0 / 14 |
| excluded_with_all/invalid/Check | 5.21 | 586.10 | 112.56× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.24 | 315.30 | 50.55× | 0 / 4 |
| excluded_with_all/valid/Check | 5.43 | 310.60 | 57.17× | 0 / 4 |
| excluded_without/invalid/AllIssues | 7.14 | 535.90 | 75.04× | 0 / 12 |
| excluded_without/invalid/Check | 4.95 | 400.20 | 80.85× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.18 | 261.70 | 42.37× | 0 / 3 |
| excluded_without/valid/Check | 4.94 | 255.70 | 51.77× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 7.28 | 648.10 | 89.01× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.92 | 478.90 | 97.34× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.15 | 273.50 | 44.44× | 0 / 3 |
| excluded_without_all/valid/Check | 5.09 | 278.20 | 54.63× | 0 / 3 |
| required_if/invalid/AllIssues | 8.22 | 606.00 | 73.73× | 0 / 12 |
| required_if/invalid/Check | 5.36 | 470.50 | 87.73× | 0 / 9 |
| required_if/valid/AllIssues | 6.25 | 243.60 | 38.99× | 0 / 2 |
| required_if/valid/Check | 5.08 | 236.80 | 46.64× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.18 | 530.80 | 73.94× | 0 / 12 |
| required_unless/invalid/Check | 5.14 | 424.20 | 82.50× | 0 / 9 |
| required_unless/valid/AllIssues | 6.12 | 226.70 | 37.02× | 0 / 3 |
| required_unless/valid/Check | 5.03 | 233.00 | 46.37× | 0 / 3 |
| required_with/invalid/AllIssues | 7.92 | 566.50 | 71.49× | 0 / 12 |
| required_with/invalid/Check | 5.08 | 414.90 | 81.72× | 0 / 9 |
| required_with/valid/AllIssues | 6.28 | 241.50 | 38.48× | 0 / 3 |
| required_with/valid/Check | 5.28 | 241.00 | 45.64× | 0 / 3 |
| required_with_all/invalid/AllIssues | 7.74 | 802.80 | 103.69× | 0 / 15 |
| required_with_all/invalid/Check | 5.21 | 657.50 | 126.20× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.18 | 272.60 | 44.12× | 0 / 3 |
| required_with_all/valid/Check | 5.32 | 279.50 | 52.54× | 0 / 3 |
| required_without/invalid/AllIssues | 7.33 | 544.90 | 74.31× | 0 / 11 |
| required_without/invalid/Check | 5.18 | 388.40 | 74.95× | 0 / 8 |
| required_without/valid/AllIssues | 6.59 | 241.60 | 36.63× | 0 / 3 |
| required_without/valid/Check | 5.31 | 248.10 | 46.74× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.85 | 480.10 | 70.13× | 0 / 12 |
| required_without_all/invalid/Check | 4.96 | 382.10 | 77.07× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.98 | 215.60 | 36.03× | 0 / 4 |
| required_without_all/valid/Check | 5.09 | 203.60 | 39.98× | 0 / 4 |
| skip_unless/invalid/AllIssues | 7.34 | 513.50 | 70.00× | 0 / 11 |
| skip_unless/invalid/Check | 4.96 | 374.00 | 75.43× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.14 | 228.70 | 37.24× | 0 / 2 |
| skip_unless/valid/Check | 4.89 | 215.60 | 44.13× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 85.12 | 762.50 | 8.96× | 0 / 14 |
| dive/invalid/Check | 36.02 | 687.50 | 19.09× | 0 / 13 |
| dive/valid/AllIssues | 40.39 | 410.80 | 10.17× | 0 / 7 |
| dive/valid/Check | 41.25 | 436.00 | 10.57× | 0 / 7 |
| excluded_with/invalid/AllIssues | 7.25 | 414.50 | 57.18× | 0 / 8 |
| excluded_with/invalid/Check | 5.02 | 354.00 | 70.46× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.43 | 185.20 | 28.79× | 0 / 2 |
| excluded_with/valid/Check | 4.99 | 193.20 | 38.73× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 7.04 | 525.60 | 74.65× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.81 | 441.00 | 91.74× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.19 | 260.40 | 42.10× | 0 / 3 |
| excluded_with_all/valid/Check | 5.10 | 246.80 | 48.37× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.93 | 371.30 | 53.57× | 0 / 8 |
| excluded_without/invalid/Check | 4.79 | 315.70 | 65.96× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.08 | 175.70 | 28.87× | 0 / 2 |
| excluded_without/valid/Check | 4.96 | 180.20 | 36.36× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.80 | 482.60 | 70.99× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.66 | 444.00 | 95.28× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.03 | 202.60 | 33.58× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 188.20 | 38.47× | 0 / 2 |
| gt/invalid/AllIssues | 47.51 | 610.90 | 12.86× | 0 / 12 |
| gt/invalid/Check | 10.65 | 539.80 | 50.69× | 0 / 11 |
| gt/valid/AllIssues | 10.89 | 183.40 | 16.84× | 0 / 2 |
| gt/valid/Check | 7.22 | 174.00 | 24.10× | 0 / 2 |
| gte/invalid/AllIssues | 6.68 | 239.30 | 35.82× | 0 / 4 |
| gte/invalid/Check | 4.96 | 178.90 | 36.08× | 0 / 3 |
| gte/valid/AllIssues | 5.88 | 52.35 | 8.91× | 0 / 0 |
| gte/valid/Check | 4.99 | 48.05 | 9.64× | 0 / 0 |
| len/invalid/AllIssues | 32.61 | 483.90 | 14.84× | 0 / 9 |
| len/invalid/Check | 14.30 | 398.30 | 27.85× | 0 / 8 |
| len/valid/AllIssues | 6.10 | 52.95 | 8.68× | 0 / 0 |
| len/valid/Check | 4.99 | 48.13 | 9.64× | 0 / 0 |
| lt/invalid/AllIssues | 6.84 | 238.00 | 34.77× | 0 / 4 |
| lt/invalid/Check | 4.95 | 183.50 | 37.05× | 0 / 3 |
| lte/invalid/AllIssues | 6.73 | 234.90 | 34.92× | 0 / 4 |
| lte/invalid/Check | 5.00 | 174.80 | 34.97× | 0 / 3 |
| min/invalid/AllIssues | 7.30 | 242.30 | 33.17× | 0 / 4 |
| min/invalid/Check | 4.98 | 180.10 | 36.14× | 0 / 3 |
| min/valid/AllIssues | 6.19 | 55.64 | 8.99× | 0 / 0 |
| min/valid/Check | 5.00 | 48.55 | 9.71× | 0 / 0 |
| omitempty/invalid/AllIssues | 7.29 | 276.30 | 37.92× | 0 / 4 |
| omitempty/invalid/Check | 5.02 | 201.60 | 40.14× | 0 / 3 |
| omitempty/valid/AllIssues | 6.31 | 54.80 | 8.68× | 0 / 0 |
| omitempty/valid/Check | 5.23 | 49.35 | 9.44× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.74 | 276.60 | 41.06× | 0 / 4 |
| omitzero/invalid/Check | 4.87 | 195.30 | 40.14× | 0 / 3 |
| omitzero/valid/AllIssues | 6.05 | 48.88 | 8.08× | 0 / 0 |
| omitzero/valid/Check | 5.04 | 43.40 | 8.62× | 0 / 0 |
| required/invalid/AllIssues | 56.69 | 631.30 | 11.14× | 0 / 12 |
| required/invalid/Check | 24.02 | 555.80 | 23.14× | 0 / 11 |
| required/valid/AllIssues | 6.24 | 46.51 | 7.46× | 0 / 0 |
| required/valid/Check | 4.91 | 40.35 | 8.22× | 0 / 0 |
| required_if/invalid/AllIssues | 7.22 | 421.30 | 58.38× | 0 / 8 |
| required_if/invalid/Check | 5.00 | 358.70 | 71.77× | 0 / 7 |
| required_if/valid/AllIssues | 7.46 | 226.00 | 30.28× | 0 / 2 |
| required_if/valid/Check | 5.12 | 220.30 | 43.04× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.12 | 378.30 | 53.16× | 0 / 7 |
| required_unless/invalid/Check | 4.84 | 319.40 | 65.99× | 0 / 6 |
| required_unless/valid/AllIssues | 6.07 | 190.70 | 31.41× | 0 / 2 |
| required_unless/valid/Check | 5.11 | 196.00 | 38.38× | 0 / 2 |
| required_with/invalid/AllIssues | 6.75 | 401.60 | 59.51× | 0 / 9 |
| required_with/invalid/Check | 5.10 | 347.90 | 68.27× | 0 / 8 |
| required_with/valid/AllIssues | 5.98 | 188.70 | 31.54× | 0 / 2 |
| required_with/valid/Check | 4.84 | 191.40 | 39.55× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.83 | 430.90 | 63.12× | 0 / 9 |
| required_with_all/invalid/Check | 4.85 | 356.90 | 73.60× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.35 | 196.60 | 30.97× | 0 / 2 |
| required_with_all/valid/Check | 4.89 | 213.50 | 43.63× | 0 / 2 |
| required_without/valid/AllIssues | 6.12 | 190.40 | 31.09× | 0 / 2 |
| required_without/valid/Check | 4.98 | 189.60 | 38.05× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.51 | 215.10 | 33.04× | 0 / 2 |
| required_without_all/valid/Check | 4.93 | 207.20 | 42.05× | 0 / 2 |
| skip_unless/invalid/AllIssues | 7.16 | 401.00 | 56.04× | 0 / 9 |
| skip_unless/invalid/Check | 4.85 | 348.50 | 71.80× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.20 | 182.60 | 29.46× | 0 / 1 |
| skip_unless/valid/Check | 5.03 | 179.20 | 35.65× | 0 / 1 |
| unique/invalid/AllIssues | 41.24 | 460.50 | 11.17× | 0 / 8 |
| unique/invalid/Check | 40.09 | 379.40 | 9.46× | 0 / 7 |
| unique/valid/AllIssues | 41.59 | 279.40 | 6.72× | 0 / 4 |
| unique/valid/Check | 36.67 | 267.50 | 7.29× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 8.01 | 644.60 | 80.46× | 0 / 14 |
| eqcsfield/invalid/Check | 6.05 | 498.70 | 82.39× | 0 / 11 |
| eqcsfield/valid/AllIssues | 7.13 | 214.90 | 30.14× | 0 / 2 |
| eqcsfield/valid/Check | 6.26 | 217.10 | 34.67× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.75 | 355.30 | 45.82× | 0 / 8 |
| eqfield/invalid/Check | 6.08 | 332.10 | 54.62× | 0 / 8 |
| eqfield/valid/AllIssues | 7.14 | 143.80 | 20.15× | 0 / 2 |
| eqfield/valid/Check | 5.94 | 142.90 | 24.06× | 0 / 2 |
| gt/invalid/AllIssues | 37.13 | 1078.00 | 29.03× | 0 / 31 |
| gt/invalid/Check | 18.55 | 990.80 | 53.41× | 0 / 28 |
| gt/valid/AllIssues | 27.89 | 129.80 | 4.65× | 0 / 1 |
| gt/valid/Check | 26.48 | 120.40 | 4.55× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.92 | 606.70 | 76.61× | 0 / 14 |
| gtcsfield/invalid/Check | 6.00 | 486.80 | 81.12× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.96 | 325.00 | 46.68× | 0 / 5 |
| gtcsfield/valid/Check | 6.53 | 314.90 | 48.25× | 0 / 5 |
| gte/invalid/AllIssues | 34.57 | 317.50 | 9.18× | 0 / 4 |
| gte/invalid/Check | 33.86 | 265.50 | 7.84× | 0 / 4 |
| gte/valid/AllIssues | 34.18 | 144.50 | 4.23× | 0 / 1 |
| gte/valid/Check | 34.49 | 150.10 | 4.35× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 8.13 | 621.50 | 76.47× | 0 / 14 |
| gtecsfield/invalid/Check | 5.99 | 507.80 | 84.80× | 0 / 11 |
| gtecsfield/valid/AllIssues | 7.07 | 321.60 | 45.49× | 0 / 5 |
| gtecsfield/valid/Check | 6.23 | 320.40 | 51.41× | 0 / 5 |
| gtefield/invalid/AllIssues | 8.03 | 361.30 | 44.99× | 0 / 8 |
| gtefield/invalid/Check | 6.09 | 321.90 | 52.87× | 0 / 8 |
| gtefield/valid/AllIssues | 7.30 | 191.00 | 26.15× | 0 / 4 |
| gtefield/valid/Check | 5.95 | 189.90 | 31.90× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.98 | 368.50 | 46.17× | 0 / 8 |
| gtfield/invalid/Check | 6.20 | 332.30 | 53.61× | 0 / 8 |
| gtfield/valid/AllIssues | 7.18 | 195.40 | 27.21× | 0 / 4 |
| gtfield/valid/Check | 6.21 | 188.90 | 30.39× | 0 / 4 |
| lt/invalid/AllIssues | 34.80 | 296.00 | 8.51× | 0 / 4 |
| lt/invalid/Check | 33.39 | 260.00 | 7.79× | 0 / 4 |
| lt/valid/AllIssues | 35.72 | 154.00 | 4.31× | 0 / 1 |
| lt/valid/Check | 34.05 | 142.30 | 4.18× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.99 | 604.70 | 75.65× | 0 / 14 |
| ltcsfield/invalid/Check | 6.20 | 470.50 | 75.87× | 0 / 11 |
| ltcsfield/valid/AllIssues | 7.04 | 338.90 | 48.13× | 0 / 5 |
| ltcsfield/valid/Check | 6.37 | 333.30 | 52.30× | 0 / 5 |
| lte/invalid/AllIssues | 34.38 | 315.80 | 9.19× | 0 / 4 |
| lte/invalid/Check | 33.33 | 264.50 | 7.94× | 0 / 4 |
| lte/valid/AllIssues | 35.42 | 150.70 | 4.25× | 0 / 1 |
| lte/valid/Check | 34.52 | 152.70 | 4.42× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.88 | 634.80 | 80.53× | 0 / 14 |
| ltecsfield/invalid/Check | 6.04 | 485.70 | 80.39× | 0 / 11 |
| ltecsfield/valid/AllIssues | 7.32 | 339.70 | 46.41× | 0 / 5 |
| ltecsfield/valid/Check | 6.31 | 331.90 | 52.59× | 0 / 5 |
| ltefield/invalid/AllIssues | 8.11 | 364.40 | 44.93× | 0 / 8 |
| ltefield/invalid/Check | 6.13 | 333.00 | 54.36× | 0 / 8 |
| ltefield/valid/AllIssues | 7.08 | 190.80 | 26.95× | 0 / 4 |
| ltefield/valid/Check | 6.25 | 186.20 | 29.77× | 0 / 4 |
| ltfield/invalid/AllIssues | 8.06 | 365.10 | 45.32× | 0 / 8 |
| ltfield/invalid/Check | 6.13 | 320.20 | 52.26× | 0 / 8 |
| ltfield/valid/AllIssues | 7.43 | 195.70 | 26.34× | 0 / 4 |
| ltfield/valid/Check | 6.23 | 186.90 | 30.01× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.99 | 460.30 | 57.59× | 0 / 8 |
| necsfield/invalid/Check | 6.31 | 372.30 | 58.98× | 0 / 7 |
| necsfield/valid/AllIssues | 7.35 | 326.60 | 44.45× | 0 / 5 |
| necsfield/valid/Check | 5.98 | 319.10 | 53.33× | 0 / 5 |
| nefield/invalid/AllIssues | 7.96 | 311.00 | 39.05× | 0 / 5 |
| nefield/invalid/Check | 6.42 | 288.70 | 44.95× | 0 / 5 |
| nefield/valid/AllIssues | 7.22 | 175.20 | 24.25× | 0 / 4 |
| nefield/valid/Check | 6.14 | 169.90 | 27.67× | 0 / 4 |
| required/invalid/AllIssues | 29.81 | 635.00 | 21.30× | 0 / 13 |
| required/invalid/Check | 27.76 | 543.80 | 19.59× | 0 / 11 |
| required/valid/AllIssues | 16.08 | 170.30 | 10.59× | 0 / 2 |
| required/valid/Check | 14.61 | 167.00 | 11.43× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 2.98× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.62× / 44.99× | 17.15× / 35.52× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.00× / 39.60× | 18.44× / 36.32× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.78× / 12.64× | 6.13× / 15.00× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.57× / 17.16× | 4.69× / 17.50× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.95× / 43.86× | 21.54× / 33.76× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.12× / 5.43× | 6.44× / 5.16× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.83× / 28.29× | 5.82× / 23.79× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.75× / 7.26× | 3.61× / 8.10× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.03× / 46.42× | 7.44× / 34.89× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.65× / 83.47× | 42.14× / 20.52× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 16.25× / 45.26× | 16.77× / 41.53× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.07× / 33.60× | 7.60× / 28.00× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.66× / 32.15× | 6.84× / 29.53× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.77× / 41.41× | 8.35× / 28.27× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.34× / — | 9.21× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.41× / 84.06× | 40.12× / 77.91× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 47.55× / 75.96× | 37.56× / 81.11× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 44.47× / 89.19× | 39.24× / 86.23× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 57.17× / 112.56× | 50.55× / 92.13× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 51.77× / 80.85× | 42.37× / 75.04× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 54.63× / 97.34× | 44.44× / 89.01× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.01× / 23.42× | 5.81× / 22.25× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.30× / 15.34× | 2.53× / 15.91× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.83× / 254.71× | 7.89× / 33.64× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.97× / 37.47× | 11.40× / 31.61× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.54× / 38.34× | 9.37× / 29.30× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.65× / 37.57× | 9.20× / 28.54× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.68× / 48.03× | 19.06× / 42.66× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.76× / 15.55× | 16.39× / 14.57× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.29× / 18.27× | 3.48× / 18.76× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 7.35× | 2.00× / 7.01× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.22× / 40.83× | 8.35× / 24.26× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.69× / 33.22× | 6.48× / 26.89× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.39× / 33.32× | 7.71× / 27.90× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.11× / 35.84× | 11.03× / 31.95× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.59× / 37.90× | 9.02× / 29.70× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.47× / 38.72× | 9.36× / 30.21× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.06× / 35.27× | 8.64× / 29.13× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.72× / 30.97× | 4.81× / 25.42× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.51× / 36.97× | 8.74× / 30.97× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.84× / — | 9.68× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.35× / 40.49× | 12.89× / 34.36× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 17.20× / 37.70× | 14.36× / 32.12× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.96× / 45.99× | 6.69× / 35.80× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.48× / — | 4.55× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.45× / 41.91× | 6.62× / 32.68× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.86× / 39.27× | 9.04× / 28.91× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.42× / 43.55× | 17.85× / 36.27× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.51× / 37.83× | 12.31× / 29.14× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.64× / 87.73× | 38.99× / 73.73× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 46.37× / 82.50× | 37.02× / 73.94× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.64× / 81.72× | 38.48× / 71.49× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 52.54× / 126.20× | 44.12× / 103.69× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 46.74× / 74.95× | 36.63× / 74.31× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 39.98× / 77.07× | 36.03× / 70.13× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 44.13× / 75.43× | 37.24× / 70.00× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.86× / 34.32× | 8.25× / 29.92× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.35× / 36.06× | 7.58× / 26.21× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 18.85× / 34.01× | 16.45× / 35.77× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.78× / 31.97× | 6.24× / 27.57× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.22× / 23.41× | 11.51× / 23.47× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.94× / 23.02× | 11.32× / 24.14× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 85.12 | 8.96× | 0 | False |
| Maps/required/invalid/AllIssues | 56.69 | 11.14× | 0 | False |
| Maps/gt/invalid/AllIssues | 47.51 | 12.86× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 47.30 | 4.69× | 0 | False |
| Rules/boolean/invalid/AllIssues | 46.97 | 5.16× | 2 | False |
| Rules/gt/invalid/AllIssues | 44.11 | 33.64× | 0 | False |
| Rules/email/valid/AllIssues | 41.75 | 16.77× | 0 | False |
| Rules/ipv6/valid/AllIssues | 41.74 | 2.00× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 106.10 | 17.55× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 97.11 | 13.55× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 90.18 | 12.15× | 0 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 73.19 | 11.96× | 0 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 72.79 | 13.79× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 71.61 | 8.70× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 67.42 | 42.49× | 1 | False |
| TestKeys/valid/AllIssues | 63.00 | 18.73× | 0 | False |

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
  --milestone 'Cached paired index issue paths' docs/upstream-three-map-values-cases-2026-10-12.json \
  --current-label 'Cached map key issue paths' \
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
