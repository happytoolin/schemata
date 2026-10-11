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
| dive/invalid | 21.52 | 543.50 | 25.26× | 1 / 19 |
| dive/valid | 2.78 | 352.90 | 126.76× | 0 / 11 |
| empty | 1.93 | 34.18 | 17.74× | 0 / 0 |
| integer_bounds/high | 2.37 | 288.10 | 121.61× | 0 / 8 |
| integer_bounds/low | 2.39 | 272.10 | 113.75× | 0 / 8 |
| integer_bounds/valid | 1.89 | 97.52 | 51.52× | 0 / 1 |
| length/invalid | 3.70 | 272.60 | 73.68× | 0 / 8 |
| length/valid | 5.09 | 83.61 | 16.42× | 0 / 1 |
| multiple_rules/valid | 4.47 | 146.90 | 32.85× | 0 / 1 |
| nested/invalid | 3.83 | 736.00 | 192.22× | 0 / 21 |
| nested/nil | 2.44 | 209.80 | 86.12× | 0 / 6 |
| nested/valid | 2.31 | 314.10 | 135.92× | 0 / 8 |
| required_pointers/nil | 3.61 | 538.70 | 149.14× | 0 / 16 |
| required_pointers/zero | 2.08 | 207.00 | 99.47× | 0 / 6 |
| required_slice/nil | 2.50 | 263.80 | 105.44× | 0 / 8 |
| required_slice/valid | 1.89 | 81.62 | 43.23× | 0 / 1 |
| required_values/invalid | 3.65 | 653.30 | 179.18× | 0 / 22 |
| required_values/valid | 2.03 | 157.20 | 77.48× | 0 / 3 |
| siblings/invalid | 2.35 | 337.30 | 143.23× | 0 / 11 |
| siblings/valid | 1.90 | 166.70 | 87.83× | 0 / 4 |
| slice_bounds/empty | 2.34 | 278.10 | 118.80× | 0 / 8 |
| slice_bounds/long | 2.37 | 282.30 | 119.32× | 0 / 8 |
| slice_bounds/valid | 1.91 | 110.00 | 57.53× | 0 / 1 |
| string_bounds/empty | 3.57 | 266.40 | 74.54× | 0 / 8 |
| string_bounds/long | 6.62 | 296.40 | 44.75× | 0 / 8 |
| string_bounds/valid | 4.89 | 104.40 | 21.36× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.63 | 454.10 | 68.45× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.62 | 285.40 | 61.82× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.37 | 145.50 | 27.11× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.57 | 142.80 | 31.27× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 123.40 | 2598.00 | 21.05× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.21 | 1699.00 | 326.35× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.83 | 833.10 | 29.94× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.86 | 574.50 | 118.19× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.64 | 368.20 | 55.42× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.62 | 225.00 | 48.65× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.64 | 72.38 | 12.83× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.58 | 66.51 | 14.53× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.73 | 394.40 | 51.04× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.62 | 247.90 | 44.08× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.04 | 97.48 | 13.84× | 0 / 1 |
| TestChangeTag/valid/Check | 5.73 | 95.38 | 16.64× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 27.53 | 446.20 | 16.21× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 28.48 | 305.60 | 10.73× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.07 | 160.10 | 9.96× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.47 | 156.80 | 10.14× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.20 | 440.10 | 53.69× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.66 | 297.20 | 44.66× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.69 | 147.20 | 19.15× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.72 | 140.60 | 20.93× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.50 | 682.90 | 91.11× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 6.30 | 544.70 | 86.47× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.77 | 382.40 | 56.52× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.83 | 373.60 | 64.10× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.45 | 686.90 | 92.21× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.73 | 523.90 | 91.40× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.67 | 376.10 | 56.41× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.98 | 377.90 | 63.15× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.44 | 1441.00 | 170.84× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.73 | 764.90 | 161.71× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.26 | 66.54 | 12.65× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.60 | 61.05 | 13.27× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.00 | 113.20 | 18.86× | 0 / 1 |
| TestDurationType/valid/Check | 4.78 | 105.60 | 22.10× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.68 | 428.00 | 64.05× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.85 | 286.40 | 59.09× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.81 | 143.80 | 24.76× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.78 | 138.10 | 28.88× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.67 | 429.20 | 64.34× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.89 | 281.30 | 57.56× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.84 | 144.80 | 24.81× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.96 | 139.90 | 28.22× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.78 | 655.30 | 96.61× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.90 | 491.90 | 100.43× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.94 | 308.20 | 51.90× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.91 | 312.20 | 63.58× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.78 | 585.70 | 86.34× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.74 | 415.00 | 87.52× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.88 | 261.80 | 44.54× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.77 | 259.00 | 54.25× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.20 | 3260.00 | 319.61× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.72 | 2972.00 | 629.39× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.24 | 1973.00 | 316.08× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.78 | 1950.00 | 408.38× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.49 | 4239.00 | 404.10× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.58 | 3843.00 | 838.35× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.24 | 2079.00 | 333.44× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.61 | 2013.00 | 436.66× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.65 | 3251.00 | 305.26× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.62 | 3055.00 | 661.11× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.22 | 1739.00 | 279.63× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.63 | 1804.00 | 389.63× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.17 | 4192.00 | 375.29× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.54 | 3932.00 | 865.32× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.37 | 1920.00 | 301.55× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.69 | 2029.00 | 432.35× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.23 | 444.00 | 25.77× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.49 | 299.90 | 20.70× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.54 | 164.00 | 6.42× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.13 | 156.90 | 6.24× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.92 | 430.00 | 54.27× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.69 | 284.20 | 42.51× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.56 | 141.40 | 18.69× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.63 | 136.20 | 20.54× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.53 | 349.10 | 53.50× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.53 | 196.50 | 43.36× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.53 | 86.91 | 15.72× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.58 | 80.01 | 17.46× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.10 | 569.10 | 33.28× | 0 / 16 |
| TestGtField/invalid/Check | 15.46 | 404.40 | 26.16× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.51 | 257.80 | 15.61× | 0 / 4 |
| TestGtField/valid/Check | 15.14 | 257.10 | 16.98× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.75 | 570.10 | 28.87× | 0 / 16 |
| TestGteField/invalid/Check | 17.62 | 416.90 | 23.66× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.65 | 241.60 | 16.49× | 0 / 4 |
| TestGteField/valid/Check | 13.36 | 239.80 | 17.95× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 197.90 | 3950.00 | 19.96× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.92 | 2364.00 | 480.88× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.34 | 134.40 | 25.18× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.41 | 128.70 | 29.19× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.08 | 513.00 | 72.51× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.04 | 367.00 | 72.82× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.14 | 208.80 | 34.02× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 4.99 | 204.80 | 41.05× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.77 | 385.80 | 57.02× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.74 | 229.40 | 48.40× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.92 | 88.08 | 14.87× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.73 | 86.11 | 18.21× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.00 | 422.30 | 30.16× | 0 / 12 |
| TestIsGt/invalid/Check | 12.50 | 260.20 | 20.82× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.40 | 118.20 | 8.82× | 0 / 1 |
| TestIsGt/valid/Check | 12.57 | 111.30 | 8.85× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.99 | 440.80 | 24.50× | 0 / 12 |
| TestIsGte/invalid/Check | 16.96 | 285.40 | 16.83× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.61 | 117.40 | 10.11× | 0 / 1 |
| TestIsGte/valid/Check | 10.77 | 113.40 | 10.53× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.10 | 429.40 | 30.45× | 0 / 12 |
| TestIsLt/invalid/Check | 12.57 | 275.40 | 21.91× | 0 / 7 |
| TestIsLt/valid/AllIssues | 14.44 | 122.20 | 8.46× | 0 / 1 |
| TestIsLt/valid/Check | 12.61 | 116.10 | 9.21× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.88 | 428.40 | 23.96× | 0 / 12 |
| TestIsLte/invalid/Check | 16.96 | 286.90 | 16.92× | 0 / 7 |
| TestIsLte/valid/AllIssues | 12.20 | 122.20 | 10.02× | 0 / 1 |
| TestIsLte/valid/Check | 10.49 | 120.80 | 11.52× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.15 | 520.80 | 72.85× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.28 | 376.70 | 71.37× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.15 | 197.10 | 32.06× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.96 | 200.60 | 40.41× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.67 | 392.70 | 58.86× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.69 | 238.40 | 50.86× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.79 | 97.61 | 16.86× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.70 | 91.13 | 19.41× | 0 / 1 |
| TestKeys/invalid/AllIssues | 374.20 | 1679.00 | 4.49× | 14 / 38 |
| TestKeys/invalid/Check | 22.62 | 1530.00 | 67.64× | 0 / 37 |
| TestKeys/valid/AllIssues | 287.10 | 1011.00 | 3.52× | 12 / 22 |
| TestKeys/valid/Check | 82.09 | 986.70 | 12.02× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.76 | 395.30 | 58.44× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.80 | 233.60 | 48.70× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.92 | 89.91 | 15.19× | 0 / 1 |
| TestLenValidation/valid/Check | 4.69 | 85.06 | 18.12× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.72 | 367.60 | 64.28× | 0 / 8 |
| TestLookup/valid/Check | 4.69 | 343.80 | 73.27× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.05 | 577.20 | 33.85× | 0 / 16 |
| TestLtField/invalid/Check | 9.71 | 420.50 | 43.31× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.63 | 265.60 | 15.97× | 0 / 4 |
| TestLtField/valid/Check | 15.29 | 257.50 | 16.84× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.72 | 577.00 | 29.26× | 0 / 16 |
| TestLteField/invalid/Check | 10.94 | 426.70 | 39.00× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.57 | 247.70 | 17.00× | 0 / 4 |
| TestLteField/valid/Check | 13.60 | 240.30 | 17.67× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 183.70 | 981.30 | 5.34× | 7 / 21 |
| TestMapDiveValidation/invalid/Check | 32.96 | 904.60 | 27.45× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 146.20 | 883.00 | 6.04× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 36.54 | 865.90 | 23.70× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 105.50 | 315.30 | 2.99× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.87 | 313.30 | 9.53× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 140.00 | 522.30 | 3.73× | 5 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.47 | 454.60 | 15.43× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 105.40 | 335.90 | 3.19× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.58 | 318.50 | 10.09× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 47.45 | 99.70 | 2.10× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.89 | 94.79 | 12.01× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 230.20 | 800.30 | 3.48× | 9 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 30.01 | 750.60 | 25.01× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 195.40 | 592.80 | 3.03× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 60.67 | 584.10 | 9.63× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 109.00 | 475.40 | 4.36× | 4 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.66 | 419.30 | 15.16× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 102.10 | 296.30 | 2.90× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.63 | 285.30 | 9.02× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 133.30 | 579.70 | 4.35× | 5 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.61 | 531.60 | 18.58× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 103.10 | 339.10 | 3.29× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.07 | 339.30 | 9.41× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 103.20 | 264.10 | 2.56× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.39 | 257.10 | 8.46× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 124.20 | 490.90 | 3.95× | 5 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.99 | 431.50 | 14.88× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 98.50 | 308.20 | 3.13× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.93 | 310.50 | 9.72× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 140.20 | 540.70 | 3.86× | 5 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.76 | 484.40 | 16.28× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 147.00 | 594.40 | 4.04× | 5 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.03 | 522.10 | 15.81× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 108.40 | 386.30 | 3.56× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.79 | 382.70 | 11.33× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 147.10 | 881.40 | 5.99× | 6 / 18 |
| TestMapStructNamespace/invalid/Check | 29.93 | 801.20 | 26.77× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 134.60 | 553.40 | 4.11× | 5 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.46 | 487.20 | 17.74× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 195.30 | 863.90 | 4.42× | 6 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 36.10 | 810.90 | 22.46× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 136.10 | 586.80 | 4.31× | 5 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.99 | 513.30 | 17.71× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.59 | 406.40 | 61.66× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.70 | 243.00 | 51.71× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.84 | 102.30 | 17.51× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.70 | 99.00 | 21.05× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.83 | 428.00 | 62.70× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.78 | 264.10 | 55.27× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.88 | 124.30 | 21.13× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.77 | 118.80 | 24.92× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.80 | 405.30 | 59.61× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.72 | 233.80 | 49.55× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.07 | 97.63 | 16.09× | 0 / 1 |
| TestMinValidation/valid/Check | 4.74 | 94.11 | 19.85× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 32.17 | 1099.00 | 34.16× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.91 | 652.90 | 133.11× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.93 | 502.10 | 72.41× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.87 | 467.90 | 96.06× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.84 | 555.50 | 81.21× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.91 | 388.70 | 79.23× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.00 | 278.80 | 46.49× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.86 | 276.80 | 56.91× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.69 | 357.50 | 53.41× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.59 | 198.00 | 43.15× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.60 | 118.50 | 21.15× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.65 | 113.10 | 24.30× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.96 | 486.80 | 54.30× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.03 | 327.00 | 46.54× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.18 | 154.90 | 8.08× | 0 / 1 |
| TestOmitZero/valid/Check | 18.34 | 147.90 | 8.06× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.78 | 284.70 | 42.01× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.82 | 240.50 | 49.87× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.94 | 75.43 | 12.70× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.77 | 69.00 | 14.46× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.74 | 409.80 | 60.79× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.74 | 262.80 | 55.41× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.87 | 110.60 | 18.85× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.67 | 106.00 | 22.68× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.81 | 426.70 | 62.65× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.83 | 291.00 | 60.20× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.66 | 56.88 | 10.05× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.52 | 50.09 | 11.08× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.63 | 118.60 | 21.06× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.56 | 115.20 | 25.24× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.73 | 686.00 | 101.98× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.90 | 532.10 | 108.66× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.51 | 510.00 | 78.39× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.73 | 471.20 | 99.64× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.80 | 318.30 | 54.87× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.75 | 311.60 | 65.56× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.78 | 365.80 | 53.92× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.70 | 222.50 | 47.34× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.82 | 81.79 | 14.05× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.75 | 79.31 | 16.70× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.87 | 707.60 | 102.95× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.82 | 566.60 | 117.58× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.08 | 263.70 | 43.37× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.96 | 262.60 | 52.96× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.50 | 2132.00 | 328.15× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.59 | 2082.00 | 372.38× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.69 | 1839.00 | 211.60× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.59 | 1610.00 | 287.81× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.20 | 693.90 | 96.43× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.89 | 705.60 | 119.84× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.92 | 315.50 | 53.27× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.76 | 312.90 | 65.67× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.87 | 313.50 | 53.43× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.76 | 312.30 | 65.55× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.83 | 628.30 | 91.94× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.99 | 444.60 | 89.10× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.82 | 451.90 | 66.30× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.89 | 291.20 | 59.53× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.83 | 145.70 | 25.00× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.75 | 142.10 | 29.88× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 7.05 | 438.50 | 62.20× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.64 | 284.70 | 61.32× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.50 | 158.50 | 24.40× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 5.10 | 143.60 | 28.17× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 10.11 | 2359.00 | 233.33× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.85 | 1227.00 | 253.04× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.38 | 386.30 | 60.57× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.29 | 376.50 | 71.13× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 12.53 | 3500.00 | 279.33× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.90 | 2094.00 | 427.70× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.40 | 479.10 | 74.88× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.82 | 460.40 | 95.44× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.41 | 2205.00 | 234.28× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.67 | 1346.00 | 288.41× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.24 | 372.30 | 59.71× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.95 | 409.70 | 82.77× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 331.80 | 1212.00 | 3.65× | 10 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.07 | 1114.00 | 20.60× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 259.80 | 909.90 | 3.50× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.82 | 952.00 | 14.46× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.86 | 414.80 | 60.50× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.65 | 256.40 | 55.14× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.70 | 393.20 | 51.08× | 0 / 12 |
| TestTranslations/invalid/Check | 5.65 | 260.40 | 46.10× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.06 | 479.10 | 67.83× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.77 | 284.50 | 59.63× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.99 | 203.20 | 33.95× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.81 | 197.00 | 40.97× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.84 | 193.40 | 28.26× | 0 / 3 |
| eq/invalid/Check | 4.76 | 172.80 | 36.27× | 0 / 3 |
| eq/valid/AllIssues | 6.00 | 54.97 | 9.16× | 0 / 0 |
| eq/valid/Check | 4.76 | 53.01 | 11.12× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.71 | 195.20 | 29.07× | 0 / 3 |
| eqfield/invalid/Check | 4.73 | 171.10 | 36.19× | 0 / 3 |
| eqfield/valid/AllIssues | 5.93 | 52.49 | 8.85× | 0 / 0 |
| eqfield/valid/Check | 4.73 | 47.79 | 10.11× | 0 / 0 |
| gt/invalid/AllIssues | 6.92 | 227.90 | 32.92× | 0 / 3 |
| gt/invalid/Check | 4.80 | 175.90 | 36.66× | 0 / 3 |
| gt/valid/AllIssues | 6.04 | 56.18 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.81 | 51.34 | 10.66× | 0 / 0 |
| gte/invalid/AllIssues | 6.89 | 201.10 | 29.20× | 0 / 3 |
| gte/invalid/Check | 4.75 | 174.10 | 36.68× | 0 / 3 |
| gte/valid/AllIssues | 5.92 | 70.16 | 11.86× | 0 / 0 |
| gte/valid/Check | 4.84 | 68.74 | 14.20× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.70 | 191.40 | 28.57× | 0 / 3 |
| gtefield/invalid/Check | 4.72 | 165.80 | 35.12× | 0 / 3 |
| gtefield/valid/AllIssues | 5.92 | 51.96 | 8.77× | 0 / 0 |
| gtefield/valid/Check | 4.74 | 47.93 | 10.12× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.79 | 191.40 | 28.20× | 0 / 3 |
| gtfield/invalid/Check | 4.74 | 164.30 | 34.69× | 0 / 3 |
| gtfield/valid/AllIssues | 5.86 | 52.23 | 8.91× | 0 / 0 |
| gtfield/valid/Check | 4.72 | 47.87 | 10.15× | 0 / 0 |
| len/invalid/AllIssues | 6.75 | 194.70 | 28.82× | 0 / 3 |
| len/invalid/Check | 4.85 | 170.60 | 35.20× | 0 / 3 |
| len/valid/AllIssues | 5.80 | 54.73 | 9.43× | 0 / 0 |
| len/valid/Check | 4.77 | 52.17 | 10.94× | 0 / 0 |
| lt/invalid/AllIssues | 6.92 | 210.00 | 30.36× | 0 / 3 |
| lt/invalid/Check | 4.71 | 181.70 | 38.56× | 0 / 3 |
| lt/valid/AllIssues | 5.86 | 64.42 | 11.00× | 0 / 0 |
| lt/valid/Check | 4.74 | 58.71 | 12.39× | 0 / 0 |
| lte/invalid/AllIssues | 6.76 | 198.30 | 29.34× | 0 / 3 |
| lte/invalid/Check | 4.78 | 183.20 | 38.30× | 0 / 3 |
| lte/valid/AllIssues | 5.82 | 62.75 | 10.79× | 0 / 0 |
| lte/valid/Check | 4.73 | 58.52 | 12.36× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.68 | 191.70 | 28.71× | 0 / 3 |
| ltefield/invalid/Check | 4.78 | 165.60 | 34.65× | 0 / 3 |
| ltefield/valid/AllIssues | 5.85 | 51.73 | 8.84× | 0 / 0 |
| ltefield/valid/Check | 4.78 | 48.83 | 10.23× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.76 | 194.70 | 28.81× | 0 / 3 |
| ltfield/invalid/Check | 4.79 | 170.50 | 35.57× | 0 / 3 |
| ltfield/valid/AllIssues | 5.91 | 52.46 | 8.88× | 0 / 0 |
| ltfield/valid/Check | 4.71 | 47.96 | 10.19× | 0 / 0 |
| max/invalid/AllIssues | 6.72 | 200.90 | 29.91× | 0 / 3 |
| max/invalid/Check | 4.71 | 183.80 | 38.98× | 0 / 3 |
| max/valid/AllIssues | 6.06 | 64.06 | 10.56× | 0 / 0 |
| max/valid/Check | 4.84 | 60.25 | 12.44× | 0 / 0 |
| min/invalid/AllIssues | 6.82 | 202.30 | 29.68× | 0 / 3 |
| min/invalid/Check | 4.65 | 180.00 | 38.73× | 0 / 3 |
| min/valid/AllIssues | 6.70 | 69.01 | 10.30× | 0 / 0 |
| min/valid/Check | 4.72 | 65.48 | 13.86× | 0 / 0 |
| ne/invalid/AllIssues | 6.94 | 211.50 | 30.46× | 0 / 3 |
| ne/invalid/Check | 4.88 | 180.20 | 36.89× | 0 / 3 |
| ne/valid/AllIssues | 5.87 | 55.58 | 9.47× | 0 / 0 |
| ne/valid/Check | 4.97 | 50.95 | 10.25× | 0 / 0 |
| nefield/invalid/AllIssues | 6.79 | 199.00 | 29.32× | 0 / 3 |
| nefield/invalid/Check | 4.84 | 172.60 | 35.68× | 0 / 3 |
| nefield/valid/AllIssues | 5.88 | 55.12 | 9.37× | 0 / 0 |
| nefield/valid/Check | 4.93 | 51.32 | 10.41× | 0 / 0 |
| omitempty/valid/AllIssues | 5.94 | 47.43 | 7.98× | 0 / 0 |
| omitempty/valid/Check | 4.74 | 42.25 | 8.91× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.94 | 525.00 | 75.63× | 0 / 12 |
| excluded_if/invalid/Check | 5.23 | 405.90 | 77.57× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.92 | 237.10 | 40.08× | 0 / 3 |
| excluded_if/valid/Check | 4.85 | 240.50 | 49.60× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.84 | 510.80 | 74.69× | 0 / 12 |
| excluded_unless/invalid/Check | 4.92 | 377.30 | 76.70× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.99 | 221.00 | 36.93× | 0 / 3 |
| excluded_unless/valid/Check | 4.82 | 220.00 | 45.67× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.01 | 524.10 | 74.76× | 0 / 12 |
| excluded_with/invalid/Check | 4.79 | 389.40 | 81.36× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.91 | 234.00 | 39.59× | 0 / 3 |
| excluded_with/valid/Check | 4.76 | 227.30 | 47.76× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.79 | 634.70 | 93.50× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.85 | 504.50 | 104.04× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.86 | 281.10 | 47.99× | 0 / 4 |
| excluded_with_all/valid/Check | 4.82 | 283.60 | 58.80× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.98 | 491.60 | 70.45× | 0 / 12 |
| excluded_without/invalid/Check | 4.75 | 367.50 | 77.37× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.84 | 242.80 | 41.58× | 0 / 3 |
| excluded_without/valid/Check | 4.78 | 236.70 | 49.56× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 7.04 | 597.00 | 84.74× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.78 | 459.50 | 96.11× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.95 | 289.20 | 48.59× | 0 / 3 |
| excluded_without_all/valid/Check | 4.89 | 249.90 | 51.13× | 0 / 3 |
| required_if/invalid/AllIssues | 6.93 | 525.70 | 75.90× | 0 / 12 |
| required_if/invalid/Check | 4.98 | 406.00 | 81.48× | 0 / 9 |
| required_if/valid/AllIssues | 6.01 | 235.50 | 39.18× | 0 / 2 |
| required_if/valid/Check | 4.88 | 224.80 | 46.02× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.84 | 525.00 | 76.71× | 0 / 12 |
| required_unless/invalid/Check | 5.17 | 379.50 | 73.46× | 0 / 9 |
| required_unless/valid/AllIssues | 5.88 | 218.40 | 37.16× | 0 / 3 |
| required_unless/valid/Check | 5.09 | 218.40 | 42.93× | 0 / 3 |
| required_with/invalid/AllIssues | 6.86 | 522.00 | 76.07× | 0 / 12 |
| required_with/invalid/Check | 4.83 | 388.30 | 80.31× | 0 / 9 |
| required_with/valid/AllIssues | 5.89 | 219.20 | 37.21× | 0 / 3 |
| required_with/valid/Check | 4.69 | 226.80 | 48.34× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.76 | 653.40 | 96.71× | 0 / 15 |
| required_with_all/invalid/Check | 4.87 | 540.30 | 110.85× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.86 | 253.90 | 43.31× | 0 / 3 |
| required_with_all/valid/Check | 4.69 | 251.70 | 53.67× | 0 / 3 |
| required_without/invalid/AllIssues | 7.04 | 481.70 | 68.47× | 0 / 11 |
| required_without/invalid/Check | 5.07 | 374.50 | 73.90× | 0 / 8 |
| required_without/valid/AllIssues | 6.14 | 232.40 | 37.86× | 0 / 3 |
| required_without/valid/Check | 4.99 | 228.20 | 45.69× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.61 | 486.30 | 73.56× | 0 / 12 |
| required_without_all/invalid/Check | 4.62 | 331.10 | 71.65× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.94 | 200.30 | 33.74× | 0 / 4 |
| required_without_all/valid/Check | 4.73 | 194.70 | 41.15× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.85 | 474.60 | 69.30× | 0 / 11 |
| skip_unless/invalid/Check | 4.77 | 358.80 | 75.19× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.85 | 204.30 | 34.90× | 0 / 2 |
| skip_unless/valid/Check | 4.77 | 200.50 | 42.06× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 184.30 | 653.80 | 3.55× | 5 / 14 |
| dive/invalid/Check | 33.11 | 606.00 | 18.30× | 0 / 13 |
| dive/valid/AllIssues | 126.30 | 381.80 | 3.02× | 4 / 7 |
| dive/valid/Check | 38.14 | 413.50 | 10.84× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.60 | 359.10 | 54.42× | 0 / 8 |
| excluded_with/invalid/Check | 4.63 | 302.80 | 65.36× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.12 | 177.70 | 29.05× | 0 / 2 |
| excluded_with/valid/Check | 4.97 | 190.30 | 38.27× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.73 | 510.00 | 75.76× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.68 | 428.90 | 91.63× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.08 | 243.10 | 40.00× | 0 / 3 |
| excluded_with_all/valid/Check | 4.86 | 248.20 | 51.12× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.74 | 343.10 | 50.89× | 0 / 8 |
| excluded_without/invalid/Check | 5.01 | 311.60 | 62.18× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.95 | 167.90 | 28.21× | 0 / 2 |
| excluded_without/valid/Check | 4.72 | 164.30 | 34.78× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.63 | 456.00 | 68.74× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.62 | 432.10 | 93.49× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.88 | 192.00 | 32.65× | 0 / 2 |
| excluded_without_all/valid/Check | 4.78 | 182.50 | 38.20× | 0 / 2 |
| gt/invalid/AllIssues | 108.40 | 576.30 | 5.32× | 3 / 12 |
| gt/invalid/Check | 17.41 | 495.40 | 28.45× | 0 / 11 |
| gt/valid/AllIssues | 36.02 | 185.30 | 5.14× | 1 / 2 |
| gt/valid/Check | 13.55 | 165.50 | 12.21× | 0 / 2 |
| gte/invalid/AllIssues | 6.67 | 215.70 | 32.34× | 0 / 4 |
| gte/invalid/Check | 4.80 | 174.50 | 36.37× | 0 / 3 |
| gte/valid/AllIssues | 5.71 | 51.76 | 9.07× | 0 / 0 |
| gte/valid/Check | 4.76 | 45.25 | 9.50× | 0 / 0 |
| len/invalid/AllIssues | 65.20 | 430.20 | 6.60× | 2 / 9 |
| len/invalid/Check | 13.86 | 368.40 | 26.58× | 0 / 8 |
| len/valid/AllIssues | 5.93 | 50.64 | 8.54× | 0 / 0 |
| len/valid/Check | 4.72 | 46.20 | 9.78× | 0 / 0 |
| lt/invalid/AllIssues | 6.62 | 212.60 | 32.12× | 0 / 4 |
| lt/invalid/Check | 4.66 | 160.80 | 34.53× | 0 / 3 |
| lte/invalid/AllIssues | 6.62 | 215.50 | 32.55× | 0 / 4 |
| lte/invalid/Check | 4.69 | 164.50 | 35.07× | 0 / 3 |
| min/invalid/AllIssues | 6.75 | 218.20 | 32.32× | 0 / 4 |
| min/invalid/Check | 4.76 | 163.50 | 34.33× | 0 / 3 |
| min/valid/AllIssues | 6.17 | 52.36 | 8.48× | 0 / 0 |
| min/valid/Check | 4.88 | 48.13 | 9.86× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.84 | 238.10 | 34.80× | 0 / 4 |
| omitempty/invalid/Check | 4.84 | 206.50 | 42.70× | 0 / 3 |
| omitempty/valid/AllIssues | 5.95 | 48.32 | 8.13× | 0 / 0 |
| omitempty/valid/Check | 4.87 | 43.56 | 8.94× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.66 | 230.70 | 34.63× | 0 / 4 |
| omitzero/invalid/Check | 4.62 | 194.50 | 42.11× | 0 / 3 |
| omitzero/valid/AllIssues | 5.86 | 48.07 | 8.20× | 0 / 0 |
| omitzero/valid/Check | 4.87 | 42.36 | 8.71× | 0 / 0 |
| required/invalid/AllIssues | 112.60 | 568.20 | 5.05× | 4 / 12 |
| required/invalid/Check | 23.62 | 508.70 | 21.54× | 0 / 11 |
| required/valid/AllIssues | 5.84 | 43.41 | 7.43× | 0 / 0 |
| required/valid/Check | 4.70 | 38.56 | 8.20× | 0 / 0 |
| required_if/invalid/AllIssues | 6.83 | 381.70 | 55.89× | 0 / 8 |
| required_if/invalid/Check | 4.75 | 328.40 | 69.21× | 0 / 7 |
| required_if/valid/AllIssues | 6.77 | 200.10 | 29.56× | 0 / 2 |
| required_if/valid/Check | 4.75 | 192.00 | 40.38× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.07 | 324.30 | 45.87× | 0 / 7 |
| required_unless/invalid/Check | 4.64 | 279.70 | 60.32× | 0 / 6 |
| required_unless/valid/AllIssues | 5.88 | 180.00 | 30.63× | 0 / 2 |
| required_unless/valid/Check | 4.80 | 179.70 | 37.46× | 0 / 2 |
| required_with/invalid/AllIssues | 6.50 | 360.70 | 55.47× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 320.20 | 69.28× | 0 / 8 |
| required_with/valid/AllIssues | 6.02 | 184.50 | 30.63× | 0 / 2 |
| required_with/valid/Check | 4.91 | 181.90 | 37.03× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.68 | 374.20 | 56.02× | 0 / 9 |
| required_with_all/invalid/Check | 4.64 | 322.20 | 69.36× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.90 | 183.60 | 31.14× | 0 / 2 |
| required_with_all/valid/Check | 4.72 | 181.60 | 38.46× | 0 / 2 |
| required_without/valid/AllIssues | 5.85 | 175.40 | 29.98× | 0 / 2 |
| required_without/valid/Check | 4.64 | 171.80 | 37.00× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.84 | 196.40 | 33.65× | 0 / 2 |
| required_without_all/valid/Check | 4.69 | 192.50 | 41.04× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.61 | 370.30 | 56.04× | 0 / 9 |
| skip_unless/invalid/Check | 4.55 | 342.40 | 75.27× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.96 | 173.50 | 29.13× | 0 / 1 |
| skip_unless/valid/Check | 4.85 | 165.90 | 34.22× | 0 / 1 |
| unique/invalid/AllIssues | 46.72 | 425.40 | 9.11× | 0 / 8 |
| unique/invalid/Check | 46.26 | 369.50 | 7.99× | 0 / 7 |
| unique/valid/AllIssues | 51.34 | 262.00 | 5.10× | 0 / 4 |
| unique/valid/Check | 49.98 | 252.80 | 5.06× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.47 | 561.90 | 75.19× | 0 / 14 |
| eqcsfield/invalid/Check | 5.84 | 436.20 | 74.65× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.86 | 196.40 | 28.65× | 0 / 2 |
| eqcsfield/valid/Check | 5.80 | 196.20 | 33.82× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.45 | 335.00 | 44.95× | 0 / 8 |
| eqfield/invalid/Check | 5.62 | 297.40 | 52.90× | 0 / 8 |
| eqfield/valid/AllIssues | 6.71 | 142.10 | 21.18× | 0 / 2 |
| eqfield/valid/Check | 5.96 | 129.20 | 21.68× | 0 / 2 |
| gt/invalid/AllIssues | 69.40 | 1014.00 | 14.61× | 1 / 31 |
| gt/invalid/Check | 17.63 | 930.30 | 52.77× | 0 / 28 |
| gt/valid/AllIssues | 26.66 | 128.90 | 4.83× | 0 / 1 |
| gt/valid/Check | 25.32 | 118.30 | 4.67× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.52 | 587.50 | 78.12× | 0 / 14 |
| gtcsfield/invalid/Check | 5.94 | 452.00 | 76.15× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.79 | 313.80 | 46.24× | 0 / 5 |
| gtcsfield/valid/Check | 5.80 | 300.50 | 51.85× | 0 / 5 |
| gte/invalid/AllIssues | 33.50 | 305.70 | 9.13× | 0 / 4 |
| gte/invalid/Check | 33.34 | 258.50 | 7.75× | 0 / 4 |
| gte/valid/AllIssues | 32.57 | 141.50 | 4.34× | 0 / 1 |
| gte/valid/Check | 32.17 | 136.00 | 4.23× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.53 | 590.50 | 78.47× | 0 / 14 |
| gtecsfield/invalid/Check | 5.69 | 476.90 | 83.80× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.82 | 314.80 | 46.19× | 0 / 5 |
| gtecsfield/valid/Check | 5.93 | 304.10 | 51.30× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.59 | 336.50 | 44.33× | 0 / 8 |
| gtefield/invalid/Check | 5.91 | 306.70 | 51.88× | 0 / 8 |
| gtefield/valid/AllIssues | 6.93 | 188.80 | 27.24× | 0 / 4 |
| gtefield/valid/Check | 6.24 | 185.90 | 29.77× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.62 | 345.90 | 45.41× | 0 / 8 |
| gtfield/invalid/Check | 6.13 | 318.00 | 51.88× | 0 / 8 |
| gtfield/valid/AllIssues | 6.89 | 180.40 | 26.17× | 0 / 4 |
| gtfield/valid/Check | 5.83 | 176.00 | 30.19× | 0 / 4 |
| lt/invalid/AllIssues | 32.66 | 279.00 | 8.54× | 0 / 4 |
| lt/invalid/Check | 32.08 | 236.20 | 7.36× | 0 / 4 |
| lt/valid/AllIssues | 32.93 | 142.90 | 4.34× | 0 / 1 |
| lt/valid/Check | 32.49 | 132.60 | 4.08× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.52 | 571.30 | 75.93× | 0 / 14 |
| ltcsfield/invalid/Check | 5.97 | 450.10 | 75.43× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.77 | 305.50 | 45.12× | 0 / 5 |
| ltcsfield/valid/Check | 5.78 | 316.80 | 54.81× | 0 / 5 |
| lte/invalid/AllIssues | 32.12 | 280.20 | 8.72× | 0 / 4 |
| lte/invalid/Check | 32.09 | 248.00 | 7.73× | 0 / 4 |
| lte/valid/AllIssues | 32.34 | 138.10 | 4.27× | 0 / 1 |
| lte/valid/Check | 31.57 | 129.40 | 4.10× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.46 | 569.40 | 76.37× | 0 / 14 |
| ltecsfield/invalid/Check | 5.71 | 445.00 | 77.88× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.93 | 303.80 | 43.83× | 0 / 5 |
| ltecsfield/valid/Check | 5.84 | 295.80 | 50.65× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.84 | 332.60 | 42.41× | 0 / 8 |
| ltefield/invalid/Check | 5.80 | 292.10 | 50.39× | 0 / 8 |
| ltefield/valid/AllIssues | 6.70 | 173.70 | 25.93× | 0 / 4 |
| ltefield/valid/Check | 5.93 | 172.10 | 29.00× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.79 | 327.50 | 42.06× | 0 / 8 |
| ltfield/invalid/Check | 5.81 | 311.10 | 53.55× | 0 / 8 |
| ltfield/valid/AllIssues | 6.86 | 177.20 | 25.84× | 0 / 4 |
| ltfield/valid/Check | 6.21 | 168.40 | 27.13× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.58 | 410.90 | 54.24× | 0 / 8 |
| necsfield/invalid/Check | 5.75 | 333.90 | 58.11× | 0 / 7 |
| necsfield/valid/AllIssues | 6.71 | 300.10 | 44.75× | 0 / 5 |
| necsfield/valid/Check | 5.76 | 293.30 | 50.95× | 0 / 5 |
| nefield/invalid/AllIssues | 7.83 | 282.20 | 36.05× | 0 / 5 |
| nefield/invalid/Check | 5.85 | 240.40 | 41.11× | 0 / 5 |
| nefield/valid/AllIssues | 6.79 | 163.60 | 24.08× | 0 / 4 |
| nefield/valid/Check | 5.85 | 159.70 | 27.28× | 0 / 4 |
| required/invalid/AllIssues | 27.92 | 569.50 | 20.40× | 0 / 13 |
| required/invalid/Check | 27.00 | 457.80 | 16.96× | 0 / 11 |
| required/valid/AllIssues | 13.86 | 145.10 | 10.47× | 0 / 2 |
| required/valid/Check | 13.12 | 136.90 | 10.43× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.08× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.17× / 43.27× | 16.78× / 36.73× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.46× / 38.79× | 18.02× / 34.40× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.06× / 12.69× | 6.87× / 13.98× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.58× / 15.62× | 4.62× / 16.33× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.48× / 40.59× | 21.42× / 31.72× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.47× / 5.32× | 6.31× / 5.56× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.75× / 23.38× | 5.68× / 22.19× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.68× / 6.45× | 3.55× / 7.33× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.17× / 42.35× | 7.60× / 33.04× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 53.85× / 81.81× | 41.76× / 19.78× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.10× / 1.61× | 4.17× / 1.67× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.14× / 31.96× | 7.72× / 26.32× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.96× / 31.67× | 7.69× / 26.88× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.66× / 34.15× | 8.57× / 27.07× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.73× / — | 8.93× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.60× / 77.57× | 40.08× / 75.63× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.67× / 76.70× | 36.93× / 74.69× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.76× / 81.36× | 39.59× / 74.76× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.80× / 104.04× | 47.99× / 93.50× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.56× / 77.37× | 41.58× / 70.45× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 51.13× / 96.11× | 48.59× / 84.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.01× / 23.53× | 5.85× / 21.40× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.21× / 15.32× | 2.35× / 13.62× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.80× / 230.72× | 8.06× / 14.52× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.71× / 36.65× | 10.93× / 29.67× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.62× / 36.19× | 9.24× / 28.61× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.49× / 36.74× | 9.57× / 28.69× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.60× / 44.23× | 19.29× / 42.48× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.12× / 3.28× | 3.20× / 3.32× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.25× / 17.93× | 3.62× / 18.51× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.85× / 6.89× | 2.22× / 7.16× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 8.95× / 41.95× | 8.71× / 21.48× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.43× / 31.59× | 6.34× / 29.57× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.32× / 35.40× | 7.85× / 20.34× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.86× / 55.86× | 10.80× / 30.06× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.89× / 41.41× | 7.68× / 28.34× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.40× / 35.41× | 9.22× / 30.34× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 8.77× / 32.28× | 8.99× / 28.75× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.52× / 29.30× | 4.47× / 24.34× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.98× / 36.57× | 8.60× / 27.94× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.48× / — | 9.56× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.38× / 41.71× | 12.83× / 32.78× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.43× / 35.09× | 13.80× / 30.33× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.87× / 41.84× | 6.89× / 33.99× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.26× / — | 4.33× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.74× / 39.94× | 6.71× / 29.88× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.54× / 35.35× | 8.62× / 27.49× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.65× / 42.26× | 18.24× / 33.89× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.74× / 34.96× | 11.12× / 27.35× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.02× / 81.48× | 39.18× / 75.90× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 42.93× / 73.46× | 37.16× / 76.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 48.34× / 80.31× | 37.21× / 76.07× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.67× / 110.85× | 43.31× / 96.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.69× / 73.90× | 37.86× / 68.47× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.15× / 71.65× | 33.74× / 73.56× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.06× / 75.19× | 34.90× / 69.30× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.57× / 34.56× | 7.79× / 26.40× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.25× / 32.43× | 7.71× / 27.84× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.41× / 39.32× | 17.64× / 29.77× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.91× / 30.82× | 6.80× / 27.12× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.99× / 21.89× | 10.84× / 22.25× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.17× / 23.11× | 11.03× / 22.32× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.17%** of runtime statements. The union with the new upstream and core tests covers **97.17%** (0 additional statements out of 600). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in the rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/email | 157.50 | 4.17× | 3 | False |
| Maps/dive | 126.30 | 3.02× | 4 | False |
| Rules/http_url | 126.20 | 3.20× | 0 | False |
| Maps/unique | 51.34 | 5.10× | 0 | False |
| Rules/alphaunicode | 43.77 | 4.62× | 0 | False |
| Rules/ipv6 | 42.49 | 2.22× | 0 | False |
| Maps/gt | 36.02 | 5.14× | 1 | False |
| Times/lt | 32.93 | 4.34× | 0 | False |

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
  --current-label 'Simplification and map speed' \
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
