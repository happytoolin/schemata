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
| dive/invalid | 22.06 | 555.00 | 25.16× | 1 / 19 |
| dive/valid | 2.78 | 361.20 | 129.79× | 0 / 11 |
| empty | 1.95 | 34.53 | 17.74× | 0 / 0 |
| integer_bounds/high | 2.37 | 280.60 | 118.65× | 0 / 8 |
| integer_bounds/low | 2.34 | 253.30 | 108.11× | 0 / 8 |
| integer_bounds/valid | 1.95 | 97.51 | 50.01× | 0 / 1 |
| length/invalid | 3.82 | 275.20 | 72.12× | 0 / 8 |
| length/valid | 5.29 | 85.34 | 16.13× | 0 / 1 |
| multiple_rules/valid | 4.54 | 150.70 | 33.22× | 0 / 1 |
| nested/invalid | 3.85 | 731.60 | 190.22× | 0 / 21 |
| nested/nil | 2.67 | 219.70 | 82.38× | 0 / 6 |
| nested/valid | 2.39 | 336.30 | 140.48× | 0 / 8 |
| required_pointers/nil | 3.59 | 606.10 | 168.88× | 0 / 16 |
| required_pointers/zero | 2.08 | 210.90 | 101.54× | 0 / 6 |
| required_slice/nil | 2.62 | 264.80 | 101.22× | 0 / 8 |
| required_slice/valid | 1.97 | 85.24 | 43.31× | 0 / 1 |
| required_values/invalid | 3.78 | 668.30 | 176.94× | 0 / 22 |
| required_values/valid | 2.05 | 157.00 | 76.59× | 0 / 3 |
| siblings/invalid | 2.57 | 355.40 | 138.07× | 0 / 11 |
| siblings/valid | 1.95 | 170.00 | 87.00× | 0 / 4 |
| slice_bounds/empty | 2.40 | 273.90 | 113.89× | 0 / 8 |
| slice_bounds/long | 2.37 | 302.80 | 127.87× | 0 / 8 |
| slice_bounds/valid | 1.98 | 111.10 | 56.00× | 0 / 1 |
| string_bounds/empty | 3.53 | 271.10 | 76.84× | 0 / 8 |
| string_bounds/long | 6.63 | 298.50 | 45.04× | 0 / 8 |
| string_bounds/valid | 4.91 | 105.30 | 21.45× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 7.10 | 493.70 | 69.54× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.89 | 316.00 | 64.63× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 6.13 | 154.30 | 25.16× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.62 | 150.90 | 32.66× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 85.25 | 2738.00 | 32.12× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.52 | 1945.00 | 352.36× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 30.32 | 962.30 | 31.74× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.05 | 688.20 | 97.60× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 7.15 | 395.80 | 55.37× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.77 | 247.30 | 51.81× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.27 | 79.84 | 12.73× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.07 | 71.35 | 11.76× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 8.46 | 400.50 | 47.36× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.95 | 292.20 | 49.08× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.40 | 100.10 | 13.53× | 0 / 1 |
| TestChangeTag/valid/Check | 6.04 | 97.46 | 16.14× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.50 | 450.20 | 17.65× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.78 | 320.10 | 12.92× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.20 | 162.80 | 10.05× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.72 | 156.40 | 10.62× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.18 | 444.50 | 54.34× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.63 | 295.80 | 44.60× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 8.00 | 146.30 | 18.28× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.74 | 142.00 | 21.07× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.55 | 710.80 | 94.13× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.65 | 538.10 | 95.17× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 7.04 | 400.70 | 56.96× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 6.01 | 386.70 | 64.31× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.50 | 693.30 | 92.44× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.90 | 551.60 | 93.54× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.73 | 383.60 | 57.01× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.81 | 373.70 | 64.35× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.44 | 1286.00 | 152.35× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.83 | 777.50 | 160.97× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.34 | 67.74 | 12.68× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.53 | 61.52 | 13.59× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.09 | 116.10 | 19.05× | 0 / 1 |
| TestDurationType/valid/Check | 4.87 | 113.10 | 23.20× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.86 | 445.60 | 64.97× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.44 | 292.00 | 53.65× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.04 | 143.30 | 23.72× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.94 | 140.70 | 28.47× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.90 | 441.70 | 64.04× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.90 | 292.50 | 59.68× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.97 | 149.40 | 25.03× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.89 | 138.30 | 28.30× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 7.13 | 724.60 | 101.56× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.96 | 495.10 | 99.86× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.05 | 309.00 | 51.06× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.44 | 310.00 | 56.94× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.96 | 592.60 | 85.19× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.79 | 431.60 | 90.12× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.95 | 259.00 | 43.51× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.81 | 262.40 | 54.58× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.27 | 3382.00 | 329.31× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.76 | 3047.00 | 640.13× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.30 | 1990.00 | 315.97× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.84 | 2078.00 | 429.16× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.73 | 4482.00 | 417.71× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.90 | 4211.00 | 859.91× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.32 | 2004.00 | 317.34× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.63 | 2057.00 | 444.37× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.85 | 3381.00 | 311.61× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.77 | 3318.00 | 696.04× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.65 | 1933.00 | 290.55× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.70 | 1825.00 | 388.30× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.46 | 4390.00 | 383.07× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.83 | 4374.00 | 905.40× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 7.19 | 2144.00 | 298.32× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 5.12 | 2095.00 | 408.86× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 18.27 | 496.30 | 27.16× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.77 | 318.60 | 21.57× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.56 | 166.40 | 6.51× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.01 | 171.50 | 6.86× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.35 | 474.60 | 56.81× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.89 | 294.70 | 42.75× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.81 | 151.80 | 19.44× | 0 / 3 |
| TestExcludesValidation/valid/Check | 7.09 | 150.10 | 21.16× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.98 | 449.20 | 64.37× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.73 | 208.60 | 44.14× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.09 | 94.86 | 15.57× | 0 / 2 |
| TestExistsValidation/valid/Check | 5.34 | 101.10 | 18.94× | 0 / 2 |
| TestGtField/invalid/AllIssues | 18.66 | 645.70 | 34.60× | 0 / 16 |
| TestGtField/invalid/Check | 16.59 | 468.10 | 28.22× | 0 / 11 |
| TestGtField/valid/AllIssues | 17.11 | 270.70 | 15.82× | 0 / 4 |
| TestGtField/valid/Check | 15.51 | 272.50 | 17.57× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.21 | 592.70 | 29.33× | 0 / 16 |
| TestGteField/invalid/Check | 18.45 | 468.50 | 25.39× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.29 | 259.40 | 16.97× | 0 / 4 |
| TestGteField/valid/Check | 13.97 | 243.30 | 17.42× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 128.40 | 3908.00 | 30.44× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 5.07 | 2529.00 | 499.21× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.42 | 145.10 | 26.79× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.78 | 132.70 | 27.77× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.15 | 607.80 | 85.00× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.13 | 374.20 | 73.00× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.47 | 227.90 | 35.20× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.49 | 236.50 | 43.12× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.14 | 405.30 | 56.72× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.88 | 234.60 | 48.03× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.97 | 90.86 | 15.22× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.71 | 87.68 | 18.63× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.98 | 434.60 | 31.09× | 0 / 12 |
| TestIsGt/invalid/Check | 12.98 | 271.70 | 20.93× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.87 | 120.40 | 8.68× | 0 / 1 |
| TestIsGt/valid/Check | 12.67 | 112.30 | 8.86× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.30 | 443.40 | 24.23× | 0 / 12 |
| TestIsGte/invalid/Check | 17.05 | 282.20 | 16.55× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.95 | 118.90 | 9.95× | 0 / 1 |
| TestIsGte/valid/Check | 10.77 | 116.50 | 10.82× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.12 | 449.20 | 31.81× | 0 / 12 |
| TestIsLt/invalid/Check | 12.87 | 281.70 | 21.89× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.83 | 126.00 | 9.11× | 0 / 1 |
| TestIsLt/valid/Check | 12.67 | 116.20 | 9.17× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.24 | 444.20 | 24.35× | 0 / 12 |
| TestIsLte/invalid/Check | 17.29 | 293.80 | 16.99× | 0 / 7 |
| TestIsLte/valid/AllIssues | 12.13 | 125.20 | 10.32× | 0 / 1 |
| TestIsLte/valid/Check | 10.63 | 122.20 | 11.50× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.24 | 535.40 | 73.97× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.37 | 384.40 | 71.58× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.11 | 198.90 | 32.56× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.98 | 194.20 | 39.01× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.60 | 417.30 | 63.21× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.71 | 230.90 | 49.01× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.72 | 96.36 | 16.83× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.70 | 92.68 | 19.71× | 0 / 1 |
| TestKeys/invalid/AllIssues | 111.80 | 1723.00 | 15.41× | 1 / 38 |
| TestKeys/invalid/Check | 5.61 | 1569.00 | 279.93× | 0 / 37 |
| TestKeys/valid/AllIssues | 58.93 | 998.30 | 16.94× | 0 / 22 |
| TestKeys/valid/Check | 12.92 | 1017.00 | 78.72× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.93 | 422.30 | 60.95× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.80 | 236.30 | 49.23× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.03 | 92.38 | 15.31× | 0 / 1 |
| TestLenValidation/valid/Check | 4.91 | 84.63 | 17.22× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.84 | 349.80 | 59.94× | 0 / 8 |
| TestLookup/valid/Check | 4.71 | 355.60 | 75.42× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.31 | 588.50 | 34.00× | 0 / 16 |
| TestLtField/invalid/Check | 9.62 | 423.40 | 43.99× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.66 | 268.80 | 16.13× | 0 / 4 |
| TestLtField/valid/Check | 15.55 | 260.90 | 16.78× | 0 / 4 |
| TestLteField/invalid/AllIssues | 20.53 | 594.40 | 28.95× | 0 / 16 |
| TestLteField/invalid/Check | 10.82 | 443.30 | 40.97× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.77 | 253.40 | 17.16× | 0 / 4 |
| TestLteField/valid/Check | 13.73 | 239.80 | 17.47× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 86.06 | 974.10 | 11.32× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.70 | 885.30 | 27.07× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.97 | 876.80 | 19.50× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.15 | 929.40 | 25.71× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.51 | 346.20 | 10.33× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.26 | 318.40 | 9.57× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 62.59 | 532.30 | 8.50× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.65 | 545.70 | 18.40× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.96 | 339.60 | 10.63× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.75 | 327.30 | 10.31× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 8.03 | 101.50 | 12.64× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.73 | 91.37 | 11.83× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 94.12 | 823.30 | 8.75× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 30.29 | 788.60 | 26.03× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 59.19 | 608.60 | 10.28× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.66 | 599.80 | 10.40× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 38.77 | 488.30 | 12.59× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.63 | 427.10 | 15.46× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.56 | 308.40 | 9.19× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.84 | 331.30 | 10.41× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 66.38 | 613.40 | 9.24× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.25 | 550.40 | 19.48× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 37.03 | 353.40 | 9.54× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.42 | 364.20 | 10.00× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.62 | 306.70 | 10.72× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.82 | 275.30 | 8.93× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 62.09 | 525.10 | 8.46× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 29.00 | 452.40 | 15.60× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 36.26 | 321.90 | 8.88× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.73 | 313.30 | 9.87× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 69.63 | 565.70 | 8.12× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.45 | 559.80 | 18.38× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 70.63 | 605.80 | 8.58× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.91 | 532.90 | 16.19× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.19 | 399.20 | 11.68× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.98 | 383.20 | 11.28× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 69.44 | 834.40 | 12.02× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.22 | 836.00 | 27.66× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 60.49 | 549.40 | 9.08× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.80 | 494.70 | 18.46× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 80.22 | 834.50 | 10.40× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.53 | 816.50 | 22.98× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 62.20 | 560.50 | 9.01× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.21 | 507.50 | 17.99× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.52 | 391.80 | 60.07× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.59 | 254.20 | 55.36× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.85 | 103.20 | 17.63× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.75 | 97.18 | 20.45× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.91 | 410.00 | 59.31× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.69 | 258.20 | 55.09× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.89 | 124.40 | 21.10× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.68 | 116.60 | 24.89× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.66 | 388.00 | 58.23× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.75 | 236.00 | 49.66× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.85 | 97.22 | 16.62× | 0 / 1 |
| TestMinValidation/valid/Check | 4.68 | 94.23 | 20.13× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.83 | 1091.00 | 34.28× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.90 | 658.50 | 134.31× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.64 | 469.50 | 70.75× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.89 | 466.80 | 95.50× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.82 | 541.50 | 79.43× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.93 | 383.50 | 77.76× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.10 | 279.80 | 45.84× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.87 | 270.40 | 55.55× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.56 | 342.80 | 52.22× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.54 | 200.50 | 44.13× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.57 | 116.60 | 20.94× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.61 | 112.10 | 24.33× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.90 | 466.50 | 52.42× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.95 | 308.20 | 44.36× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.86 | 151.10 | 8.01× | 0 / 1 |
| TestOmitZero/valid/Check | 18.25 | 147.30 | 8.07× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.76 | 284.00 | 41.98× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.76 | 235.00 | 49.39× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.86 | 74.50 | 12.72× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.79 | 69.68 | 14.54× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.81 | 403.70 | 59.30× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.68 | 255.70 | 54.67× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.85 | 109.20 | 18.68× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.67 | 106.80 | 22.85× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.76 | 424.80 | 62.81× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.81 | 281.70 | 58.58× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.59 | 57.25 | 10.24× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.57 | 50.82 | 11.12× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.66 | 118.60 | 20.95× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.72 | 120.50 | 25.53× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.75 | 692.60 | 102.58× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.68 | 518.90 | 110.76× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.67 | 495.00 | 74.26× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.57 | 458.10 | 100.17× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.78 | 323.10 | 55.88× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.74 | 307.20 | 64.81× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.76 | 367.80 | 54.42× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.66 | 219.70 | 47.12× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.08 | 89.20 | 14.68× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.82 | 84.32 | 17.51× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.80 | 723.80 | 106.47× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.89 | 592.10 | 121.18× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.08 | 267.80 | 44.05× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.96 | 254.90 | 51.41× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.54 | 2040.00 | 312.07× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.27 | 2051.00 | 388.89× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.79 | 1827.00 | 207.85× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.57 | 1580.00 | 283.82× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.37 | 703.90 | 95.57× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.03 | 728.20 | 120.82× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.86 | 315.60 | 53.86× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.75 | 312.70 | 65.82× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.93 | 313.40 | 52.84× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.78 | 313.10 | 65.50× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.64 | 632.50 | 95.26× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.83 | 469.10 | 97.10× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.69 | 492.00 | 73.55× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.79 | 285.20 | 59.57× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.70 | 142.70 | 25.05× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.66 | 140.20 | 30.09× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.63 | 447.80 | 67.56× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.70 | 290.20 | 61.69× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.80 | 146.80 | 25.31× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.89 | 138.70 | 28.38× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.53 | 2139.00 | 224.52× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.70 | 1240.00 | 263.72× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.52 | 368.10 | 56.49× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.98 | 367.60 | 73.84× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.60 | 3414.00 | 294.31× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.68 | 1915.00 | 409.45× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.41 | 475.70 | 74.21× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.88 | 473.20 | 96.89× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.38 | 2194.00 | 233.78× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.61 | 1285.00 | 278.50× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.29 | 357.70 | 56.88× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.74 | 359.00 | 75.72× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 90.26 | 1145.00 | 12.69× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 55.08 | 1066.00 | 19.35× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 69.68 | 931.20 | 13.36× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.95 | 911.20 | 13.82× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.69 | 391.60 | 58.54× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.61 | 240.90 | 52.21× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.88 | 396.10 | 50.23× | 0 / 12 |
| TestTranslations/invalid/Check | 5.82 | 241.80 | 41.54× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.46 | 502.00 | 67.25× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.76 | 284.20 | 59.66× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.92 | 204.80 | 34.57× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.89 | 201.70 | 41.24× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 7.00 | 205.10 | 29.31× | 0 / 3 |
| eq/invalid/Check | 4.80 | 183.80 | 38.32× | 0 / 3 |
| eq/valid/AllIssues | 5.87 | 56.06 | 9.55× | 0 / 0 |
| eq/valid/Check | 4.77 | 53.03 | 11.11× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.88 | 201.00 | 29.21× | 0 / 3 |
| eqfield/invalid/Check | 4.83 | 181.80 | 37.62× | 0 / 3 |
| eqfield/valid/AllIssues | 5.88 | 52.91 | 8.99× | 0 / 0 |
| eqfield/valid/Check | 4.76 | 47.69 | 10.02× | 0 / 0 |
| gt/invalid/AllIssues | 6.73 | 194.00 | 28.84× | 0 / 3 |
| gt/invalid/Check | 4.74 | 184.40 | 38.89× | 0 / 3 |
| gt/valid/AllIssues | 6.49 | 57.90 | 8.92× | 0 / 0 |
| gt/valid/Check | 4.81 | 52.42 | 10.89× | 0 / 0 |
| gte/invalid/AllIssues | 6.84 | 193.60 | 28.29× | 0 / 3 |
| gte/invalid/Check | 4.86 | 184.00 | 37.84× | 0 / 3 |
| gte/valid/AllIssues | 5.94 | 69.90 | 11.78× | 0 / 0 |
| gte/valid/Check | 4.77 | 69.25 | 14.51× | 0 / 0 |
| gtefield/invalid/AllIssues | 7.10 | 193.60 | 27.28× | 0 / 3 |
| gtefield/invalid/Check | 4.77 | 173.10 | 36.26× | 0 / 3 |
| gtefield/valid/AllIssues | 5.87 | 52.51 | 8.95× | 0 / 0 |
| gtefield/valid/Check | 4.78 | 47.54 | 9.95× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.75 | 192.80 | 28.56× | 0 / 3 |
| gtfield/invalid/Check | 4.78 | 170.00 | 35.59× | 0 / 3 |
| gtfield/valid/AllIssues | 5.87 | 52.75 | 8.99× | 0 / 0 |
| gtfield/valid/Check | 4.76 | 48.28 | 10.14× | 0 / 0 |
| len/invalid/AllIssues | 6.79 | 195.90 | 28.86× | 0 / 3 |
| len/invalid/Check | 4.76 | 172.30 | 36.18× | 0 / 3 |
| len/valid/AllIssues | 5.79 | 54.28 | 9.37× | 0 / 0 |
| len/valid/Check | 4.74 | 50.21 | 10.60× | 0 / 0 |
| lt/invalid/AllIssues | 6.85 | 197.30 | 28.79× | 0 / 3 |
| lt/invalid/Check | 4.69 | 176.20 | 37.60× | 0 / 3 |
| lt/valid/AllIssues | 5.80 | 63.66 | 10.98× | 0 / 0 |
| lt/valid/Check | 4.70 | 58.69 | 12.49× | 0 / 0 |
| lte/invalid/AllIssues | 6.72 | 192.20 | 28.60× | 0 / 3 |
| lte/invalid/Check | 4.69 | 175.00 | 37.32× | 0 / 3 |
| lte/valid/AllIssues | 5.74 | 63.88 | 11.13× | 0 / 0 |
| lte/valid/Check | 4.68 | 58.68 | 12.55× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.69 | 193.20 | 28.89× | 0 / 3 |
| ltefield/invalid/Check | 4.70 | 163.60 | 34.79× | 0 / 3 |
| ltefield/valid/AllIssues | 5.87 | 53.06 | 9.04× | 0 / 0 |
| ltefield/valid/Check | 4.95 | 47.99 | 9.69× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.78 | 191.00 | 28.17× | 0 / 3 |
| ltfield/invalid/Check | 4.89 | 174.80 | 35.78× | 0 / 3 |
| ltfield/valid/AllIssues | 5.97 | 53.23 | 8.91× | 0 / 0 |
| ltfield/valid/Check | 4.77 | 49.57 | 10.39× | 0 / 0 |
| max/invalid/AllIssues | 7.38 | 206.60 | 27.99× | 0 / 3 |
| max/invalid/Check | 5.24 | 221.50 | 42.24× | 0 / 3 |
| max/valid/AllIssues | 6.20 | 66.84 | 10.79× | 0 / 0 |
| max/valid/Check | 4.84 | 63.75 | 13.16× | 0 / 0 |
| min/invalid/AllIssues | 7.00 | 212.10 | 30.32× | 0 / 3 |
| min/invalid/Check | 4.92 | 203.70 | 41.44× | 0 / 3 |
| min/valid/AllIssues | 6.79 | 72.17 | 10.63× | 0 / 0 |
| min/valid/Check | 4.74 | 63.31 | 13.35× | 0 / 0 |
| ne/invalid/AllIssues | 6.90 | 213.90 | 30.99× | 0 / 3 |
| ne/invalid/Check | 4.93 | 171.20 | 34.70× | 0 / 3 |
| ne/valid/AllIssues | 6.00 | 56.80 | 9.46× | 0 / 0 |
| ne/valid/Check | 4.78 | 51.93 | 10.87× | 0 / 0 |
| nefield/invalid/AllIssues | 6.86 | 191.50 | 27.91× | 0 / 3 |
| nefield/invalid/Check | 4.94 | 183.30 | 37.14× | 0 / 3 |
| nefield/valid/AllIssues | 6.03 | 54.01 | 8.96× | 0 / 0 |
| nefield/valid/Check | 4.79 | 50.62 | 10.58× | 0 / 0 |
| omitempty/valid/AllIssues | 5.93 | 46.65 | 7.87× | 0 / 0 |
| omitempty/valid/Check | 5.94 | 44.77 | 7.54× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.88 | 520.10 | 75.58× | 0 / 12 |
| excluded_if/invalid/Check | 4.89 | 401.90 | 82.10× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.10 | 242.10 | 39.67× | 0 / 3 |
| excluded_if/valid/Check | 4.90 | 239.50 | 48.91× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.89 | 525.40 | 76.28× | 0 / 12 |
| excluded_unless/invalid/Check | 4.96 | 391.90 | 78.96× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.19 | 228.40 | 36.87× | 0 / 3 |
| excluded_unless/valid/Check | 4.96 | 237.30 | 47.81× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.83 | 523.70 | 76.72× | 0 / 12 |
| excluded_with/invalid/Check | 4.91 | 419.90 | 85.59× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.09 | 234.10 | 38.43× | 0 / 3 |
| excluded_with/valid/Check | 4.86 | 229.00 | 47.15× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.87 | 620.30 | 90.28× | 0 / 14 |
| excluded_with_all/invalid/Check | 5.01 | 548.50 | 109.46× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.41 | 332.30 | 51.88× | 0 / 4 |
| excluded_with_all/valid/Check | 4.77 | 282.70 | 59.23× | 0 / 4 |
| excluded_without/invalid/AllIssues | 7.32 | 532.90 | 72.78× | 0 / 12 |
| excluded_without/invalid/Check | 5.31 | 437.80 | 82.46× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.08 | 251.70 | 41.43× | 0 / 3 |
| excluded_without/valid/Check | 5.25 | 243.50 | 46.42× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.94 | 588.50 | 84.81× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.87 | 475.40 | 97.72× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.90 | 258.20 | 43.73× | 0 / 3 |
| excluded_without_all/valid/Check | 4.78 | 254.50 | 53.23× | 0 / 3 |
| required_if/invalid/AllIssues | 6.87 | 551.30 | 80.31× | 0 / 12 |
| required_if/invalid/Check | 4.98 | 401.70 | 80.60× | 0 / 9 |
| required_if/valid/AllIssues | 5.93 | 222.40 | 37.49× | 0 / 2 |
| required_if/valid/Check | 4.78 | 213.90 | 44.79× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.78 | 491.10 | 72.39× | 0 / 12 |
| required_unless/invalid/Check | 4.82 | 378.80 | 78.65× | 0 / 9 |
| required_unless/valid/AllIssues | 5.95 | 218.00 | 36.64× | 0 / 3 |
| required_unless/valid/Check | 4.79 | 218.90 | 45.65× | 0 / 3 |
| required_with/invalid/AllIssues | 6.90 | 502.70 | 72.89× | 0 / 12 |
| required_with/invalid/Check | 4.80 | 380.80 | 79.33× | 0 / 9 |
| required_with/valid/AllIssues | 5.93 | 221.60 | 37.37× | 0 / 3 |
| required_with/valid/Check | 4.77 | 222.10 | 46.59× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.87 | 686.70 | 99.97× | 0 / 15 |
| required_with_all/invalid/Check | 4.93 | 552.60 | 112.00× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.88 | 260.70 | 44.33× | 0 / 3 |
| required_with_all/valid/Check | 4.78 | 256.50 | 53.69× | 0 / 3 |
| required_without/invalid/AllIssues | 7.22 | 495.50 | 68.62× | 0 / 11 |
| required_without/invalid/Check | 5.07 | 358.40 | 70.69× | 0 / 8 |
| required_without/valid/AllIssues | 6.27 | 232.50 | 37.06× | 0 / 3 |
| required_without/valid/Check | 5.06 | 230.00 | 45.48× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.59 | 441.50 | 66.96× | 0 / 12 |
| required_without_all/invalid/Check | 4.65 | 334.50 | 71.94× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.91 | 204.50 | 34.63× | 0 / 4 |
| required_without_all/valid/Check | 4.70 | 192.60 | 41.00× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.75 | 459.60 | 68.11× | 0 / 11 |
| skip_unless/invalid/Check | 4.69 | 342.30 | 72.94× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.83 | 198.60 | 34.07× | 0 / 2 |
| skip_unless/valid/Check | 4.68 | 195.90 | 41.82× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 80.62 | 662.30 | 8.22× | 0 / 14 |
| dive/invalid/Check | 33.77 | 578.30 | 17.12× | 0 / 13 |
| dive/valid/AllIssues | 38.37 | 392.50 | 10.23× | 0 / 7 |
| dive/valid/Check | 37.38 | 374.00 | 10.01× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.71 | 376.80 | 56.14× | 0 / 8 |
| excluded_with/invalid/Check | 4.76 | 317.10 | 66.59× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.32 | 181.70 | 28.77× | 0 / 2 |
| excluded_with/valid/Check | 5.13 | 182.30 | 35.54× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 7.53 | 561.60 | 74.57× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.80 | 435.60 | 90.77× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.12 | 244.90 | 39.98× | 0 / 3 |
| excluded_with_all/valid/Check | 5.44 | 245.30 | 45.08× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.77 | 345.60 | 51.04× | 0 / 8 |
| excluded_without/invalid/Check | 4.71 | 305.10 | 64.80× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.03 | 178.00 | 29.52× | 0 / 2 |
| excluded_without/valid/Check | 5.13 | 177.20 | 34.54× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 7.25 | 501.00 | 69.06× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.80 | 409.00 | 85.21× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.31 | 190.70 | 30.24× | 0 / 2 |
| excluded_without_all/valid/Check | 5.55 | 211.80 | 38.14× | 0 / 2 |
| gt/invalid/AllIssues | 47.87 | 585.40 | 12.23× | 0 / 12 |
| gt/invalid/Check | 11.13 | 522.60 | 46.95× | 0 / 11 |
| gt/valid/AllIssues | 10.58 | 178.20 | 16.84× | 0 / 2 |
| gt/valid/Check | 6.88 | 170.60 | 24.80× | 0 / 2 |
| gte/invalid/AllIssues | 6.67 | 217.30 | 32.57× | 0 / 4 |
| gte/invalid/Check | 4.86 | 175.80 | 36.17× | 0 / 3 |
| gte/valid/AllIssues | 5.89 | 50.46 | 8.57× | 0 / 0 |
| gte/valid/Check | 4.87 | 46.00 | 9.44× | 0 / 0 |
| len/invalid/AllIssues | 28.89 | 436.40 | 15.11× | 0 / 9 |
| len/invalid/Check | 14.00 | 377.40 | 26.96× | 0 / 8 |
| len/valid/AllIssues | 6.01 | 52.47 | 8.72× | 0 / 0 |
| len/valid/Check | 4.82 | 46.62 | 9.66× | 0 / 0 |
| lt/invalid/AllIssues | 6.68 | 221.80 | 33.21× | 0 / 4 |
| lt/invalid/Check | 4.94 | 169.40 | 34.31× | 0 / 3 |
| lte/invalid/AllIssues | 6.61 | 218.80 | 33.10× | 0 / 4 |
| lte/invalid/Check | 4.87 | 174.50 | 35.82× | 0 / 3 |
| min/invalid/AllIssues | 6.92 | 223.20 | 32.27× | 0 / 4 |
| min/invalid/Check | 4.98 | 172.90 | 34.70× | 0 / 3 |
| min/valid/AllIssues | 6.01 | 51.57 | 8.58× | 0 / 0 |
| min/valid/Check | 4.92 | 46.75 | 9.51× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.99 | 250.20 | 35.80× | 0 / 4 |
| omitempty/invalid/Check | 4.94 | 188.50 | 38.19× | 0 / 3 |
| omitempty/valid/AllIssues | 8.57 | 60.35 | 7.04× | 0 / 0 |
| omitempty/valid/Check | 5.91 | 50.66 | 8.57× | 0 / 0 |
| omitzero/invalid/AllIssues | 7.12 | 309.80 | 43.54× | 0 / 4 |
| omitzero/invalid/Check | 5.49 | 225.60 | 41.12× | 0 / 3 |
| omitzero/valid/AllIssues | 5.93 | 47.71 | 8.05× | 0 / 0 |
| omitzero/valid/Check | 5.75 | 42.74 | 7.44× | 0 / 0 |
| required/invalid/AllIssues | 54.86 | 606.40 | 11.05× | 0 / 12 |
| required/invalid/Check | 24.78 | 560.90 | 22.64× | 0 / 11 |
| required/valid/AllIssues | 6.08 | 45.20 | 7.43× | 0 / 0 |
| required/valid/Check | 4.75 | 41.85 | 8.80× | 0 / 0 |
| required_if/invalid/AllIssues | 7.08 | 390.30 | 55.11× | 0 / 8 |
| required_if/invalid/Check | 4.83 | 354.50 | 73.37× | 0 / 7 |
| required_if/valid/AllIssues | 6.90 | 209.10 | 30.31× | 0 / 2 |
| required_if/valid/Check | 4.96 | 194.60 | 39.25× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.84 | 354.50 | 51.84× | 0 / 7 |
| required_unless/invalid/Check | 5.03 | 341.60 | 67.89× | 0 / 6 |
| required_unless/valid/AllIssues | 6.11 | 185.10 | 30.28× | 0 / 2 |
| required_unless/valid/Check | 5.91 | 190.10 | 32.15× | 0 / 2 |
| required_with/invalid/AllIssues | 6.78 | 410.00 | 60.49× | 0 / 9 |
| required_with/invalid/Check | 4.74 | 343.50 | 72.51× | 0 / 8 |
| required_with/valid/AllIssues | 6.00 | 191.80 | 31.95× | 0 / 2 |
| required_with/valid/Check | 4.92 | 185.10 | 37.66× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.78 | 383.10 | 56.48× | 0 / 9 |
| required_with_all/invalid/Check | 4.67 | 344.40 | 73.76× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.96 | 200.10 | 33.56× | 0 / 2 |
| required_with_all/valid/Check | 4.84 | 181.70 | 37.56× | 0 / 2 |
| required_without/valid/AllIssues | 5.99 | 187.10 | 31.24× | 0 / 2 |
| required_without/valid/Check | 4.84 | 176.20 | 36.42× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.22 | 212.20 | 34.13× | 0 / 2 |
| required_without_all/valid/Check | 5.17 | 203.20 | 39.30× | 0 / 2 |
| skip_unless/invalid/AllIssues | 7.00 | 402.80 | 57.56× | 0 / 9 |
| skip_unless/invalid/Check | 4.95 | 423.30 | 85.45× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.09 | 179.00 | 29.37× | 0 / 1 |
| skip_unless/valid/Check | 5.08 | 175.20 | 34.50× | 0 / 1 |
| unique/invalid/AllIssues | 40.45 | 454.20 | 11.23× | 0 / 8 |
| unique/invalid/Check | 40.39 | 379.70 | 9.40× | 0 / 7 |
| unique/valid/AllIssues | 36.96 | 267.60 | 7.24× | 0 / 4 |
| unique/valid/Check | 36.56 | 257.00 | 7.03× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.70 | 636.30 | 82.65× | 0 / 14 |
| eqcsfield/invalid/Check | 5.86 | 457.30 | 78.05× | 0 / 11 |
| eqcsfield/valid/AllIssues | 7.11 | 211.60 | 29.77× | 0 / 2 |
| eqcsfield/valid/Check | 6.39 | 205.80 | 32.22× | 0 / 2 |
| eqfield/invalid/AllIssues | 8.09 | 383.40 | 47.40× | 0 / 8 |
| eqfield/invalid/Check | 5.80 | 301.00 | 51.87× | 0 / 8 |
| eqfield/valid/AllIssues | 6.94 | 142.90 | 20.60× | 0 / 2 |
| eqfield/valid/Check | 5.90 | 141.00 | 23.90× | 0 / 2 |
| gt/invalid/AllIssues | 53.43 | 1033.00 | 19.33× | 1 / 31 |
| gt/invalid/Check | 17.71 | 956.40 | 54.00× | 0 / 28 |
| gt/valid/AllIssues | 26.79 | 123.60 | 4.61× | 0 / 1 |
| gt/valid/Check | 25.51 | 118.30 | 4.64× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.78 | 576.40 | 74.14× | 0 / 14 |
| gtcsfield/invalid/Check | 5.90 | 468.80 | 79.47× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.94 | 323.90 | 46.64× | 0 / 5 |
| gtcsfield/valid/Check | 5.85 | 312.20 | 53.40× | 0 / 5 |
| gte/invalid/AllIssues | 34.09 | 305.00 | 8.95× | 0 / 4 |
| gte/invalid/Check | 33.19 | 253.00 | 7.62× | 0 / 4 |
| gte/valid/AllIssues | 33.62 | 157.20 | 4.68× | 0 / 1 |
| gte/valid/Check | 34.55 | 139.40 | 4.03× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.90 | 618.90 | 78.32× | 0 / 14 |
| gtecsfield/invalid/Check | 6.16 | 528.00 | 85.73× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.74 | 316.00 | 46.91× | 0 / 5 |
| gtecsfield/valid/Check | 6.01 | 312.50 | 51.99× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.76 | 359.90 | 46.35× | 0 / 8 |
| gtefield/invalid/Check | 6.13 | 309.50 | 50.46× | 0 / 8 |
| gtefield/valid/AllIssues | 6.99 | 182.70 | 26.15× | 0 / 4 |
| gtefield/valid/Check | 5.82 | 182.60 | 31.38× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.56 | 356.80 | 47.20× | 0 / 8 |
| gtfield/invalid/Check | 6.06 | 285.60 | 47.10× | 0 / 8 |
| gtfield/valid/AllIssues | 7.53 | 201.00 | 26.71× | 0 / 4 |
| gtfield/valid/Check | 6.78 | 179.60 | 26.51× | 0 / 4 |
| lt/invalid/AllIssues | 34.03 | 351.70 | 10.33× | 0 / 4 |
| lt/invalid/Check | 32.36 | 243.90 | 7.54× | 0 / 4 |
| lt/valid/AllIssues | 32.48 | 142.80 | 4.40× | 0 / 1 |
| lt/valid/Check | 35.83 | 140.80 | 3.93× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.51 | 575.40 | 76.57× | 0 / 14 |
| ltcsfield/invalid/Check | 5.66 | 435.60 | 76.96× | 0 / 11 |
| ltcsfield/valid/AllIssues | 7.04 | 309.80 | 44.00× | 0 / 5 |
| ltcsfield/valid/Check | 5.71 | 331.40 | 58.00× | 0 / 5 |
| lte/invalid/AllIssues | 32.85 | 284.10 | 8.65× | 0 / 4 |
| lte/invalid/Check | 34.01 | 238.40 | 7.01× | 0 / 4 |
| lte/valid/AllIssues | 35.63 | 155.80 | 4.37× | 0 / 1 |
| lte/valid/Check | 32.42 | 153.70 | 4.74× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.90 | 716.70 | 90.73× | 0 / 14 |
| ltecsfield/invalid/Check | 6.18 | 537.70 | 87.02× | 0 / 11 |
| ltecsfield/valid/AllIssues | 7.67 | 312.80 | 40.80× | 0 / 5 |
| ltecsfield/valid/Check | 6.22 | 321.90 | 51.71× | 0 / 5 |
| ltefield/invalid/AllIssues | 8.20 | 394.60 | 48.10× | 0 / 8 |
| ltefield/invalid/Check | 6.21 | 312.20 | 50.26× | 0 / 8 |
| ltefield/valid/AllIssues | 7.47 | 183.50 | 24.55× | 0 / 4 |
| ltefield/valid/Check | 6.07 | 204.00 | 33.59× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.76 | 352.80 | 45.43× | 0 / 8 |
| ltfield/invalid/Check | 6.03 | 315.70 | 52.37× | 0 / 8 |
| ltfield/valid/AllIssues | 6.85 | 176.70 | 25.81× | 0 / 4 |
| ltfield/valid/Check | 5.89 | 178.60 | 30.31× | 0 / 4 |
| necsfield/invalid/AllIssues | 8.03 | 423.20 | 52.69× | 0 / 8 |
| necsfield/invalid/Check | 6.02 | 327.10 | 54.35× | 0 / 7 |
| necsfield/valid/AllIssues | 7.12 | 340.40 | 47.79× | 0 / 5 |
| necsfield/valid/Check | 5.84 | 313.30 | 53.67× | 0 / 5 |
| nefield/invalid/AllIssues | 8.27 | 315.80 | 38.17× | 0 / 5 |
| nefield/invalid/Check | 5.97 | 262.00 | 43.92× | 0 / 5 |
| nefield/valid/AllIssues | 6.68 | 174.70 | 26.14× | 0 / 4 |
| nefield/valid/Check | 6.04 | 175.10 | 29.01× | 0 / 4 |
| required/invalid/AllIssues | 29.30 | 584.50 | 19.95× | 0 / 13 |
| required/invalid/Check | 26.77 | 480.60 | 17.95× | 0 / 11 |
| required/valid/AllIssues | 15.46 | 149.40 | 9.66× | 0 / 2 |
| required/valid/Check | 13.00 | 146.30 | 11.25× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.39× / — | 3.06× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.97× / 42.22× | 17.22× / 36.08× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.79× / 38.49× | 19.16× / 31.41× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.83× / 13.20× | 6.90× / 13.66× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.55× / 16.06× | 4.59× / 16.00× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.96× / 39.51× | 20.65× / 31.68× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.15× / 5.52× | 6.56× / 5.38× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.84× / 24.02× | 5.67× / 21.63× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.61× / 7.01× | 3.50× / 7.76× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.01× / 41.49× | 7.87× / 34.32× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 57.26× / 84.11× | 44.49× / 19.15× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.41× / 42.17× | 15.83× / 36.63× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.16× / 30.89× | 7.82× / 26.84× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.87× / 33.26× | 7.71× / 26.65× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.51× / 34.06× | 8.52× / 27.04× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.17× / — | 8.97× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 48.91× / 82.10× | 39.67× / 75.58× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 47.81× / 78.96× | 36.87× / 76.28× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.15× / 85.59× | 38.43× / 76.72× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.23× / 109.46× | 51.88× / 90.28× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 46.42× / 82.46× | 41.43× / 72.78× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.23× / 97.72× | 43.73× / 84.81× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.04× / 22.25× | 5.86× / 22.55× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.22× / 16.44× | 2.40× / 14.38× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.05× / 227.33× | 8.15× / 22.64× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 13.07× / 38.01× | 11.64× / 29.32× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.20× / 35.55× | 9.27× / 28.81× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.66× / 35.66× | 9.17× / 28.88× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.84× / 46.68× | 18.68× / 37.38× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.27× / 15.41× | 16.03× / 15.04× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.41× / 17.87× | 3.70× / 18.22× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 6.94× | 2.04× / 7.11× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.38× / 37.88× | 8.44× / 22.53× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.74× / 30.10× | 6.51× / 25.45× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.44× / 32.47× | 7.86× / 27.16× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.22× / 35.70× | 11.17× / 30.37× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.53× / 36.39× | 9.25× / 27.20× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.47× / 39.22× | 9.14× / 28.72× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.86× / 32.60× | 8.85× / 28.07× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.96× / 28.76× | 4.46× / 25.27× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.80× / 36.16× | 8.65× / 28.19× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.86× / — | 9.71× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.64× / 41.20× | 12.80× / 32.02× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.87× / 37.15× | 14.65× / 29.24× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.70× / 45.03× | 6.89× / 33.31× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.53× / — | 4.59× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.90× / 40.53× | 6.76× / 32.09× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.65× / 36.10× | 8.81× / 28.63× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 19.13× / 42.48× | 19.18× / 34.49× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 11.96× / 37.87× | 11.27× / 31.37× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 44.79× / 80.60× | 37.49× / 80.31× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 45.65× / 78.65× | 36.64× / 72.39× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 46.59× / 79.33× | 37.37× / 72.89× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.69× / 112.00× | 44.33× / 99.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.48× / 70.69× | 37.06× / 68.62× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.00× / 71.94× | 34.63× / 66.96× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.82× / 72.94× | 34.07× / 68.11× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.49× / 33.98× | 7.97× / 33.25× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.18× / 37.82× | 8.33× / 24.76× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 24.58× / 31.48× | 18.72× / 27.81× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.05× / 32.94× | 6.40× / 26.93× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.20× / 23.54× | 10.87× / 23.40× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.43× / 25.63× | 11.43× / 23.95× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.71%** of runtime statements. The union with the new upstream and core tests covers **97.71%** (0 additional statements out of 741). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 80.62 | 8.22× | 0 | False |
| Rules/gt/invalid/AllIssues | 61.05 | 22.64× | 2 | False |
| Maps/required/invalid/AllIssues | 54.86 | 11.05× | 0 | False |
| Times/gt/invalid/AllIssues | 53.43 | 19.33× | 1 | False |
| Maps/gt/invalid/AllIssues | 47.87 | 12.23× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 44.16 | 4.59× | 0 | False |
| Rules/email/valid/AllIssues | 41.81 | 15.83× | 0 | False |
| Maps/unique/invalid/AllIssues | 40.45 | 11.23× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/AllIssues | 128.40 | 30.44× | 6 | False |
| TestKeys/invalid/AllIssues | 111.80 | 15.41× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 94.12 | 8.75× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 90.26 | 12.69× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 86.06 | 11.32× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 85.25 | 32.12× | 3 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 80.22 | 10.40× | 1 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 70.63 | 8.58× | 1 | False |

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
  --current-label 'Cached nested map issue paths' \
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
