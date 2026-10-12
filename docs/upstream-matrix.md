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
| dive/invalid | 21.87 | 555.30 | 25.39× | 1 / 19 |
| dive/valid | 2.82 | 355.60 | 125.92× | 0 / 11 |
| empty | 1.95 | 34.12 | 17.52× | 0 / 0 |
| integer_bounds/high | 2.45 | 299.10 | 121.93× | 0 / 8 |
| integer_bounds/low | 2.38 | 267.10 | 112.46× | 0 / 8 |
| integer_bounds/valid | 1.93 | 100.70 | 52.20× | 0 / 1 |
| length/invalid | 3.82 | 274.00 | 71.78× | 0 / 8 |
| length/valid | 5.08 | 83.75 | 16.47× | 0 / 1 |
| multiple_rules/valid | 4.44 | 148.80 | 33.54× | 0 / 1 |
| nested/invalid | 3.85 | 750.00 | 194.65× | 0 / 21 |
| nested/nil | 2.63 | 212.40 | 80.82× | 0 / 6 |
| nested/valid | 2.33 | 323.50 | 138.72× | 0 / 8 |
| required_pointers/nil | 3.70 | 566.70 | 153.04× | 0 / 16 |
| required_pointers/zero | 2.07 | 213.40 | 102.99× | 0 / 6 |
| required_slice/nil | 2.51 | 261.90 | 104.18× | 0 / 8 |
| required_slice/valid | 1.90 | 83.11 | 43.65× | 0 / 1 |
| required_values/invalid | 3.81 | 801.80 | 210.67× | 0 / 22 |
| required_values/valid | 2.07 | 156.70 | 75.77× | 0 / 3 |
| siblings/invalid | 2.50 | 342.70 | 136.86× | 0 / 11 |
| siblings/valid | 1.92 | 163.60 | 85.34× | 0 / 4 |
| slice_bounds/empty | 2.42 | 275.50 | 113.61× | 0 / 8 |
| slice_bounds/long | 2.38 | 297.70 | 125.08× | 0 / 8 |
| slice_bounds/valid | 1.99 | 109.80 | 55.26× | 0 / 1 |
| string_bounds/empty | 3.71 | 286.60 | 77.25× | 0 / 8 |
| string_bounds/long | 6.62 | 299.90 | 45.34× | 0 / 8 |
| string_bounds/valid | 4.96 | 121.00 | 24.40× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.58 | 439.40 | 66.77× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.60 | 282.50 | 61.47× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.27 | 141.50 | 26.85× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.47 | 136.50 | 30.51× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 82.89 | 2531.00 | 30.53× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.08 | 1698.00 | 334.19× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.77 | 812.40 | 30.35× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.78 | 560.80 | 117.30× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.66 | 358.20 | 53.77× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.56 | 213.80 | 46.88× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.61 | 70.70 | 12.61× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.66 | 64.36 | 13.82× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.76 | 380.00 | 48.97× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.70 | 228.80 | 40.13× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.04 | 96.57 | 13.71× | 0 / 1 |
| TestChangeTag/valid/Check | 5.69 | 95.43 | 16.77× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.33 | 447.10 | 17.65× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 23.99 | 296.00 | 12.34× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.82 | 160.80 | 10.16× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.66 | 155.20 | 10.59× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.35 | 430.10 | 51.50× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.57 | 279.00 | 42.49× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.87 | 146.70 | 18.65× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.54 | 138.20 | 21.12× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.48 | 691.10 | 92.41× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.77 | 523.80 | 90.73× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.69 | 376.10 | 56.25× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.71 | 374.80 | 65.65× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.54 | 673.80 | 89.38× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.77 | 522.10 | 90.53× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.61 | 376.40 | 56.98× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.74 | 374.40 | 65.28× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.34 | 1269.00 | 152.23× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.78 | 754.00 | 157.67× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.26 | 68.16 | 12.95× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.53 | 61.52 | 13.59× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.93 | 111.90 | 18.85× | 0 / 1 |
| TestDurationType/valid/Check | 4.72 | 105.60 | 22.37× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.77 | 440.50 | 65.09× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.08 | 288.60 | 56.84× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.80 | 145.90 | 25.16× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.90 | 138.60 | 28.26× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.79 | 449.20 | 66.11× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.92 | 282.80 | 57.50× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.81 | 145.90 | 25.11× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.93 | 137.70 | 27.95× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.76 | 650.70 | 96.20× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.09 | 492.40 | 96.78× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.08 | 311.00 | 51.15× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.12 | 313.30 | 61.22× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.87 | 629.60 | 91.68× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.76 | 430.10 | 90.43× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.92 | 269.80 | 45.54× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.81 | 265.60 | 55.24× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.30 | 3299.00 | 320.29× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.75 | 3060.00 | 644.75× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.36 | 1994.00 | 313.52× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.91 | 2068.00 | 420.92× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.71 | 4243.00 | 396.17× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.76 | 4018.00 | 844.47× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.29 | 2013.00 | 319.93× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.64 | 2033.00 | 438.15× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.84 | 3422.00 | 315.68× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.69 | 3007.00 | 641.42× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.32 | 1814.00 | 286.84× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.74 | 1850.00 | 390.62× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.31 | 4475.00 | 395.67× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.77 | 4152.00 | 870.08× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.25 | 1957.00 | 313.12× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.86 | 1964.00 | 403.95× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.36 | 448.30 | 25.82× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.73 | 302.50 | 20.54× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.53 | 161.10 | 6.57× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.85 | 157.90 | 6.35× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.19 | 424.00 | 51.76× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.70 | 287.60 | 42.95× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.66 | 144.10 | 18.81× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.74 | 142.10 | 21.09× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.65 | 369.90 | 55.62× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.56 | 189.00 | 41.48× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.67 | 87.62 | 15.46× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.64 | 82.69 | 17.80× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.18 | 572.50 | 33.32× | 0 / 16 |
| TestGtField/invalid/Check | 15.34 | 414.10 | 26.99× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.87 | 260.70 | 15.45× | 0 / 4 |
| TestGtField/valid/Check | 15.28 | 256.80 | 16.81× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.89 | 594.00 | 29.86× | 0 / 16 |
| TestGteField/invalid/Check | 17.96 | 421.10 | 23.45× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.93 | 240.90 | 16.14× | 0 / 4 |
| TestGteField/valid/Check | 13.68 | 237.70 | 17.38× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 138.20 | 4019.00 | 29.08× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.97 | 2437.00 | 490.05× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.23 | 134.00 | 25.63× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.49 | 130.40 | 29.07× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.03 | 538.40 | 76.62× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.03 | 369.00 | 73.35× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.08 | 215.30 | 35.39× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.17 | 205.80 | 39.79× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.90 | 389.10 | 56.42× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.73 | 253.50 | 53.58× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.90 | 88.79 | 15.05× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.80 | 83.61 | 17.43× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.11 | 424.80 | 30.11× | 0 / 12 |
| TestIsGt/invalid/Check | 12.61 | 273.00 | 21.65× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.85 | 118.20 | 8.53× | 0 / 1 |
| TestIsGt/valid/Check | 13.18 | 117.00 | 8.88× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.60 | 440.30 | 23.67× | 0 / 12 |
| TestIsGte/invalid/Check | 17.35 | 272.70 | 15.72× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.58 | 117.20 | 10.12× | 0 / 1 |
| TestIsGte/valid/Check | 10.78 | 112.30 | 10.42× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.23 | 430.80 | 30.27× | 0 / 12 |
| TestIsLt/invalid/Check | 12.57 | 266.20 | 21.18× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.60 | 123.90 | 9.11× | 0 / 1 |
| TestIsLt/valid/Check | 12.71 | 112.10 | 8.82× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.03 | 445.90 | 24.73× | 0 / 12 |
| TestIsLte/invalid/Check | 17.02 | 286.60 | 16.84× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.70 | 122.90 | 10.50× | 0 / 1 |
| TestIsLte/valid/Check | 10.45 | 118.90 | 11.38× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.18 | 511.50 | 71.25× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.20 | 378.20 | 72.70× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.04 | 199.40 | 33.02× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.07 | 188.60 | 37.20× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.52 | 381.90 | 58.54× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.64 | 233.60 | 50.39× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.73 | 98.28 | 17.15× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.82 | 91.77 | 19.02× | 0 / 1 |
| TestKeys/invalid/AllIssues | 134.20 | 1693.00 | 12.62× | 1 / 38 |
| TestKeys/invalid/Check | 21.69 | 1468.00 | 67.68× | 0 / 37 |
| TestKeys/valid/AllIssues | 82.91 | 984.10 | 11.87× | 0 / 22 |
| TestKeys/valid/Check | 81.10 | 968.00 | 11.94× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.80 | 400.00 | 58.86× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.71 | 241.60 | 51.34× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.91 | 90.21 | 15.28× | 0 / 1 |
| TestLenValidation/valid/Check | 4.66 | 84.35 | 18.12× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.70 | 348.50 | 61.10× | 0 / 8 |
| TestLookup/valid/Check | 4.67 | 344.80 | 73.80× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.35 | 559.20 | 32.23× | 0 / 16 |
| TestLtField/invalid/Check | 9.44 | 405.70 | 42.99× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.77 | 267.30 | 15.94× | 0 / 4 |
| TestLtField/valid/Check | 15.27 | 252.30 | 16.52× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.81 | 576.10 | 29.08× | 0 / 16 |
| TestLteField/invalid/Check | 10.90 | 432.70 | 39.70× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.88 | 239.80 | 16.12× | 0 / 4 |
| TestLteField/valid/Check | 13.59 | 236.90 | 17.43× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 83.94 | 949.10 | 11.31× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.21 | 867.40 | 26.93× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 43.51 | 874.00 | 20.09× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.14 | 882.10 | 24.41× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.51 | 316.80 | 9.74× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.63 | 312.40 | 9.57× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 61.78 | 514.40 | 8.33× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.96 | 464.10 | 16.03× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.15 | 326.50 | 10.16× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.46 | 323.30 | 10.28× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.71 | 98.31 | 12.76× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.71 | 92.44 | 11.99× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 90.93 | 766.60 | 8.43× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.93 | 733.60 | 25.36× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.12 | 596.00 | 10.62× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.72 | 590.50 | 10.06× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 41.38 | 464.40 | 11.22× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.84 | 415.50 | 15.48× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 36.88 | 289.20 | 7.84× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.03 | 292.00 | 9.41× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 63.49 | 590.10 | 9.29× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 29.04 | 546.60 | 18.82× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.22 | 338.30 | 9.34× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.03 | 335.60 | 9.31× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.57 | 254.80 | 8.92× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.25 | 261.40 | 8.64× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 64.78 | 480.60 | 7.42× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.56 | 442.20 | 15.48× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 37.13 | 312.80 | 8.42× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.06 | 300.10 | 9.36× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 69.56 | 565.80 | 8.13× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.13 | 497.60 | 16.52× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 70.29 | 586.10 | 8.34× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.53 | 610.60 | 18.21× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.13 | 383.10 | 11.22× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.43 | 390.00 | 11.67× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 69.72 | 807.80 | 11.59× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.37 | 791.90 | 26.08× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 60.53 | 534.00 | 8.82× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.53 | 491.10 | 17.84× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.73 | 822.60 | 10.06× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.99 | 780.70 | 21.69× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 61.75 | 589.70 | 9.55× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.95 | 501.50 | 17.32× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.72 | 447.80 | 66.66× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.92 | 242.20 | 49.26× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 6.13 | 103.30 | 16.85× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.78 | 99.50 | 20.83× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.82 | 421.30 | 61.74× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.76 | 258.90 | 54.41× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.95 | 142.30 | 23.93× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.71 | 115.50 | 24.50× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.82 | 416.20 | 61.01× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.66 | 235.50 | 50.58× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.03 | 96.65 | 16.02× | 0 / 1 |
| TestMinValidation/valid/Check | 4.77 | 93.44 | 19.60× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 35.15 | 1228.00 | 34.94× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.77 | 752.00 | 157.65× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.76 | 486.10 | 71.93× | 0 / 12 |
| TestNameNamespace/valid/Check | 5.39 | 514.00 | 95.29× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.96 | 572.00 | 82.15× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.97 | 395.00 | 79.41× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.13 | 283.30 | 46.21× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 5.11 | 307.40 | 60.19× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.70 | 375.70 | 56.04× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.59 | 201.20 | 43.84× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 6.08 | 119.40 | 19.64× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.96 | 132.00 | 26.60× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.00 | 478.00 | 53.12× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.02 | 325.00 | 46.31× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.44 | 157.00 | 8.08× | 0 / 1 |
| TestOmitZero/valid/Check | 18.29 | 149.30 | 8.16× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.69 | 287.30 | 42.92× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.95 | 241.70 | 48.83× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.83 | 74.89 | 12.86× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.78 | 67.47 | 14.12× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.75 | 405.20 | 60.07× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.70 | 253.40 | 53.94× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.86 | 109.40 | 18.66× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.66 | 105.90 | 22.72× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 7.13 | 440.10 | 61.70× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.85 | 281.50 | 58.07× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.62 | 58.06 | 10.33× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.80 | 51.04 | 10.64× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.72 | 119.10 | 20.83× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.81 | 114.90 | 23.90× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.67 | 679.60 | 101.83× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.80 | 533.60 | 111.21× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.67 | 507.20 | 76.09× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.59 | 474.40 | 103.29× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.75 | 306.00 | 53.24× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.76 | 298.90 | 62.78× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.76 | 367.40 | 54.37× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.67 | 213.50 | 45.71× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.82 | 86.38 | 14.84× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.68 | 77.85 | 16.65× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.81 | 712.60 | 104.59× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.89 | 564.20 | 115.33× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.96 | 259.60 | 43.59× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.92 | 255.40 | 51.86× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.41 | 2057.00 | 320.90× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.21 | 1993.00 | 382.83× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.61 | 1748.00 | 203.00× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.52 | 1577.00 | 285.74× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.20 | 697.00 | 96.79× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.93 | 692.20 | 116.65× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.88 | 323.90 | 55.13× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.75 | 327.80 | 68.94× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.88 | 313.60 | 53.36× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.75 | 310.10 | 65.35× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.54 | 600.80 | 91.91× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.78 | 444.50 | 93.03× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.56 | 432.60 | 65.90× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.70 | 281.90 | 59.98× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.78 | 140.20 | 24.28× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.59 | 137.80 | 30.01× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.60 | 434.40 | 65.84× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.65 | 284.80 | 61.21× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.68 | 143.10 | 25.18× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.83 | 137.00 | 28.38× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.57 | 2093.00 | 218.75× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.67 | 1231.00 | 263.48× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.34 | 362.00 | 57.05× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.08 | 365.50 | 71.89× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.53 | 3330.00 | 288.81× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.66 | 1824.00 | 391.58× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.30 | 474.50 | 75.31× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.81 | 441.40 | 91.82× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.28 | 2163.00 | 233.13× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.60 | 1232.00 | 267.77× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.32 | 367.80 | 58.23× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.76 | 354.90 | 74.59× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 123.60 | 1132.00 | 9.16× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.62 | 1118.00 | 20.85× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 70.76 | 929.60 | 13.14× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 68.50 | 913.40 | 13.33× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.95 | 396.40 | 57.04× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.65 | 236.40 | 50.88× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 8.04 | 379.50 | 47.17× | 0 / 12 |
| TestTranslations/invalid/Check | 5.64 | 238.80 | 42.33× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.06 | 526.60 | 74.58× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.92 | 275.10 | 55.89× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.96 | 202.80 | 34.01× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.82 | 200.80 | 41.70× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.80 | 190.60 | 28.05× | 0 / 3 |
| eq/invalid/Check | 4.75 | 180.40 | 38.02× | 0 / 3 |
| eq/valid/AllIssues | 5.82 | 53.38 | 9.17× | 0 / 0 |
| eq/valid/Check | 4.71 | 50.38 | 10.69× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.61 | 186.20 | 28.15× | 0 / 3 |
| eqfield/invalid/Check | 4.66 | 165.60 | 35.57× | 0 / 3 |
| eqfield/valid/AllIssues | 6.01 | 52.16 | 8.67× | 0 / 0 |
| eqfield/valid/Check | 4.67 | 45.50 | 9.74× | 0 / 0 |
| gt/invalid/AllIssues | 6.99 | 192.50 | 27.54× | 0 / 3 |
| gt/invalid/Check | 4.75 | 173.60 | 36.51× | 0 / 3 |
| gt/valid/AllIssues | 5.85 | 54.48 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.76 | 50.22 | 10.54× | 0 / 0 |
| gte/invalid/AllIssues | 6.82 | 197.00 | 28.91× | 0 / 3 |
| gte/invalid/Check | 4.71 | 177.60 | 37.69× | 0 / 3 |
| gte/valid/AllIssues | 5.84 | 69.04 | 11.81× | 0 / 0 |
| gte/valid/Check | 4.71 | 67.28 | 14.28× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.89 | 198.20 | 28.75× | 0 / 3 |
| gtefield/invalid/Check | 4.70 | 171.50 | 36.52× | 0 / 3 |
| gtefield/valid/AllIssues | 5.79 | 50.51 | 8.72× | 0 / 0 |
| gtefield/valid/Check | 4.73 | 46.96 | 9.92× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.79 | 185.30 | 27.30× | 0 / 3 |
| gtfield/invalid/Check | 4.72 | 170.90 | 36.22× | 0 / 3 |
| gtfield/valid/AllIssues | 5.83 | 50.90 | 8.73× | 0 / 0 |
| gtfield/valid/Check | 4.81 | 46.41 | 9.65× | 0 / 0 |
| len/invalid/AllIssues | 6.71 | 196.20 | 29.22× | 0 / 3 |
| len/invalid/Check | 4.73 | 172.80 | 36.56× | 0 / 3 |
| len/valid/AllIssues | 5.99 | 55.11 | 9.20× | 0 / 0 |
| len/valid/Check | 4.77 | 50.32 | 10.56× | 0 / 0 |
| lt/invalid/AllIssues | 6.81 | 203.20 | 29.82× | 0 / 3 |
| lt/invalid/Check | 4.74 | 180.80 | 38.17× | 0 / 3 |
| lt/valid/AllIssues | 5.95 | 63.83 | 10.73× | 0 / 0 |
| lt/valid/Check | 4.74 | 60.22 | 12.70× | 0 / 0 |
| lte/invalid/AllIssues | 6.84 | 200.60 | 29.33× | 0 / 3 |
| lte/invalid/Check | 4.69 | 187.40 | 39.98× | 0 / 3 |
| lte/valid/AllIssues | 5.86 | 63.63 | 10.85× | 0 / 0 |
| lte/valid/Check | 4.79 | 60.60 | 12.65× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.73 | 201.30 | 29.91× | 0 / 3 |
| ltefield/invalid/Check | 4.71 | 171.30 | 36.36× | 0 / 3 |
| ltefield/valid/AllIssues | 5.83 | 50.94 | 8.73× | 0 / 0 |
| ltefield/valid/Check | 4.73 | 46.06 | 9.73× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.68 | 197.70 | 29.57× | 0 / 3 |
| ltfield/invalid/Check | 4.76 | 191.50 | 40.21× | 0 / 3 |
| ltfield/valid/AllIssues | 5.87 | 51.50 | 8.77× | 0 / 0 |
| ltfield/valid/Check | 4.78 | 46.04 | 9.63× | 0 / 0 |
| max/invalid/AllIssues | 6.66 | 202.70 | 30.43× | 0 / 3 |
| max/invalid/Check | 4.73 | 183.30 | 38.76× | 0 / 3 |
| max/valid/AllIssues | 5.97 | 66.25 | 11.09× | 0 / 0 |
| max/valid/Check | 4.84 | 61.32 | 12.66× | 0 / 0 |
| min/invalid/AllIssues | 7.12 | 211.00 | 29.64× | 0 / 3 |
| min/invalid/Check | 4.76 | 189.20 | 39.73× | 0 / 3 |
| min/valid/AllIssues | 6.47 | 69.78 | 10.79× | 0 / 0 |
| min/valid/Check | 4.86 | 65.06 | 13.40× | 0 / 0 |
| ne/invalid/AllIssues | 6.92 | 190.80 | 27.58× | 0 / 3 |
| ne/invalid/Check | 4.70 | 167.20 | 35.59× | 0 / 3 |
| ne/valid/AllIssues | 5.86 | 55.84 | 9.53× | 0 / 0 |
| ne/valid/Check | 4.76 | 51.18 | 10.74× | 0 / 0 |
| nefield/invalid/AllIssues | 6.74 | 189.60 | 28.14× | 0 / 3 |
| nefield/invalid/Check | 4.83 | 177.10 | 36.67× | 0 / 3 |
| nefield/valid/AllIssues | 5.86 | 51.36 | 8.76× | 0 / 0 |
| nefield/valid/Check | 4.75 | 46.59 | 9.80× | 0 / 0 |
| omitempty/valid/AllIssues | 5.86 | 46.48 | 7.94× | 0 / 0 |
| omitempty/valid/Check | 4.71 | 41.48 | 8.81× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 7.12 | 509.80 | 71.60× | 0 / 12 |
| excluded_if/invalid/Check | 4.92 | 397.50 | 80.83× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.11 | 240.40 | 39.35× | 0 / 3 |
| excluded_if/valid/Check | 4.84 | 239.30 | 49.45× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 7.09 | 495.70 | 69.87× | 0 / 12 |
| excluded_unless/invalid/Check | 4.84 | 372.20 | 76.87× | 0 / 9 |
| excluded_unless/valid/AllIssues | 9.94 | 228.70 | 23.01× | 0 / 3 |
| excluded_unless/valid/Check | 4.89 | 283.00 | 57.92× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.83 | 524.30 | 76.72× | 0 / 12 |
| excluded_with/invalid/Check | 5.25 | 482.30 | 91.95× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.33 | 251.00 | 39.68× | 0 / 3 |
| excluded_with/valid/Check | 5.12 | 233.90 | 45.71× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 7.11 | 650.80 | 91.56× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.91 | 535.10 | 108.89× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.95 | 298.70 | 50.24× | 0 / 4 |
| excluded_with_all/valid/Check | 4.76 | 284.20 | 59.68× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.79 | 592.70 | 87.24× | 0 / 12 |
| excluded_without/invalid/Check | 4.79 | 365.70 | 76.33× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.14 | 249.30 | 40.62× | 0 / 3 |
| excluded_without/valid/Check | 4.87 | 254.60 | 52.27× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 7.24 | 732.60 | 101.23× | 0 / 13 |
| excluded_without_all/invalid/Check | 5.20 | 496.30 | 95.52× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.95 | 267.90 | 45.06× | 0 / 3 |
| excluded_without_all/valid/Check | 4.75 | 252.50 | 53.17× | 0 / 3 |
| required_if/invalid/AllIssues | 6.94 | 539.60 | 77.79× | 0 / 12 |
| required_if/invalid/Check | 5.11 | 430.60 | 84.22× | 0 / 9 |
| required_if/valid/AllIssues | 6.09 | 218.10 | 35.80× | 0 / 2 |
| required_if/valid/Check | 4.92 | 219.40 | 44.60× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.78 | 547.50 | 70.34× | 0 / 12 |
| required_unless/invalid/Check | 5.13 | 409.90 | 79.89× | 0 / 9 |
| required_unless/valid/AllIssues | 6.04 | 238.80 | 39.54× | 0 / 3 |
| required_unless/valid/Check | 5.34 | 227.40 | 42.59× | 0 / 3 |
| required_with/invalid/AllIssues | 7.16 | 550.20 | 76.87× | 0 / 12 |
| required_with/invalid/Check | 5.35 | 373.20 | 69.77× | 0 / 9 |
| required_with/valid/AllIssues | 5.96 | 224.00 | 37.56× | 0 / 3 |
| required_with/valid/Check | 5.00 | 221.40 | 44.30× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.84 | 664.80 | 97.24× | 0 / 15 |
| required_with_all/invalid/Check | 4.90 | 557.90 | 113.79× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.96 | 261.90 | 43.96× | 0 / 3 |
| required_with_all/valid/Check | 4.79 | 259.70 | 54.22× | 0 / 3 |
| required_without/invalid/AllIssues | 7.04 | 588.30 | 83.58× | 0 / 11 |
| required_without/invalid/Check | 5.07 | 363.00 | 71.64× | 0 / 8 |
| required_without/valid/AllIssues | 6.13 | 229.00 | 37.34× | 0 / 3 |
| required_without/valid/Check | 5.42 | 236.30 | 43.63× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.78 | 456.90 | 67.43× | 0 / 12 |
| required_without_all/invalid/Check | 4.67 | 339.70 | 72.77× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.87 | 200.70 | 34.21× | 0 / 4 |
| required_without_all/valid/Check | 4.81 | 195.40 | 40.59× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.86 | 456.60 | 66.59× | 0 / 11 |
| skip_unless/invalid/Check | 4.74 | 342.30 | 72.23× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.85 | 201.90 | 34.54× | 0 / 2 |
| skip_unless/valid/Check | 4.72 | 208.50 | 44.16× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 82.17 | 673.10 | 8.19× | 0 / 14 |
| dive/invalid/Check | 34.08 | 579.60 | 17.01× | 0 / 13 |
| dive/valid/AllIssues | 39.18 | 364.10 | 9.29× | 0 / 7 |
| dive/valid/Check | 38.10 | 390.40 | 10.25× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.64 | 389.10 | 58.56× | 0 / 8 |
| excluded_with/invalid/Check | 4.74 | 304.50 | 64.24× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.86 | 176.10 | 30.04× | 0 / 2 |
| excluded_with/valid/Check | 4.88 | 173.50 | 35.53× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.59 | 454.10 | 68.94× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.62 | 405.10 | 87.70× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.31 | 237.10 | 37.57× | 0 / 3 |
| excluded_with_all/valid/Check | 4.79 | 234.50 | 48.97× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.70 | 365.80 | 54.56× | 0 / 8 |
| excluded_without/invalid/Check | 4.78 | 311.50 | 65.17× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.98 | 171.60 | 28.69× | 0 / 2 |
| excluded_without/valid/Check | 4.79 | 165.00 | 34.43× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.63 | 465.60 | 70.18× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.76 | 415.20 | 87.23× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.88 | 185.00 | 31.49× | 0 / 2 |
| excluded_without_all/valid/Check | 4.72 | 187.00 | 39.63× | 0 / 2 |
| gt/invalid/AllIssues | 47.13 | 575.60 | 12.21× | 0 / 12 |
| gt/invalid/Check | 17.49 | 497.20 | 28.43× | 0 / 11 |
| gt/valid/AllIssues | 14.64 | 181.00 | 12.36× | 0 / 2 |
| gt/valid/Check | 13.16 | 163.90 | 12.45× | 0 / 2 |
| gte/invalid/AllIssues | 6.62 | 212.90 | 32.17× | 0 / 4 |
| gte/invalid/Check | 4.61 | 167.70 | 36.35× | 0 / 3 |
| gte/valid/AllIssues | 5.72 | 50.31 | 8.79× | 0 / 0 |
| gte/valid/Check | 4.64 | 45.62 | 9.83× | 0 / 0 |
| len/invalid/AllIssues | 28.62 | 423.40 | 14.79× | 0 / 9 |
| len/invalid/Check | 13.82 | 368.30 | 26.65× | 0 / 8 |
| len/valid/AllIssues | 6.07 | 50.66 | 8.35× | 0 / 0 |
| len/valid/Check | 4.81 | 45.06 | 9.37× | 0 / 0 |
| lt/invalid/AllIssues | 6.71 | 205.80 | 30.67× | 0 / 4 |
| lt/invalid/Check | 4.75 | 166.30 | 34.99× | 0 / 3 |
| lte/invalid/AllIssues | 6.69 | 215.00 | 32.14× | 0 / 4 |
| lte/invalid/Check | 4.72 | 166.90 | 35.34× | 0 / 3 |
| min/invalid/AllIssues | 6.77 | 215.10 | 31.75× | 0 / 4 |
| min/invalid/Check | 4.77 | 170.70 | 35.76× | 0 / 3 |
| min/valid/AllIssues | 5.85 | 50.22 | 8.59× | 0 / 0 |
| min/valid/Check | 4.99 | 47.23 | 9.47× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.94 | 239.70 | 34.54× | 0 / 4 |
| omitempty/invalid/Check | 4.84 | 261.10 | 53.90× | 0 / 3 |
| omitempty/valid/AllIssues | 5.91 | 48.60 | 8.22× | 0 / 0 |
| omitempty/valid/Check | 4.88 | 43.10 | 8.84× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.67 | 233.40 | 34.99× | 0 / 4 |
| omitzero/invalid/Check | 4.92 | 186.90 | 37.95× | 0 / 3 |
| omitzero/valid/AllIssues | 5.86 | 46.28 | 7.90× | 0 / 0 |
| omitzero/valid/Check | 4.85 | 41.05 | 8.46× | 0 / 0 |
| required/invalid/AllIssues | 53.56 | 565.10 | 10.55× | 0 / 12 |
| required/invalid/Check | 23.82 | 526.40 | 22.10× | 0 / 11 |
| required/valid/AllIssues | 5.98 | 44.11 | 7.38× | 0 / 0 |
| required/valid/Check | 4.79 | 38.31 | 8.00× | 0 / 0 |
| required_if/invalid/AllIssues | 6.92 | 376.00 | 54.30× | 0 / 8 |
| required_if/invalid/Check | 5.06 | 347.60 | 68.72× | 0 / 7 |
| required_if/valid/AllIssues | 6.79 | 194.40 | 28.62× | 0 / 2 |
| required_if/valid/Check | 4.79 | 191.10 | 39.90× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.61 | 332.80 | 50.32× | 0 / 7 |
| required_unless/invalid/Check | 4.63 | 277.40 | 59.95× | 0 / 6 |
| required_unless/valid/AllIssues | 5.81 | 183.70 | 31.63× | 0 / 2 |
| required_unless/valid/Check | 4.89 | 176.90 | 36.18× | 0 / 2 |
| required_with/invalid/AllIssues | 6.58 | 376.40 | 57.23× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 322.40 | 69.75× | 0 / 8 |
| required_with/valid/AllIssues | 5.84 | 187.90 | 32.20× | 0 / 2 |
| required_with/valid/Check | 4.65 | 180.10 | 38.71× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.46 | 362.90 | 56.14× | 0 / 9 |
| required_with_all/invalid/Check | 4.61 | 315.70 | 68.45× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.88 | 184.50 | 31.40× | 0 / 2 |
| required_with_all/valid/Check | 4.73 | 176.40 | 37.32× | 0 / 2 |
| required_without/valid/AllIssues | 6.04 | 172.60 | 28.60× | 0 / 2 |
| required_without/valid/Check | 4.71 | 170.60 | 36.18× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.87 | 192.60 | 32.82× | 0 / 2 |
| required_without_all/valid/Check | 4.66 | 188.10 | 40.40× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.61 | 371.70 | 56.23× | 0 / 9 |
| skip_unless/invalid/Check | 4.59 | 313.70 | 68.31× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.90 | 174.10 | 29.51× | 0 / 1 |
| skip_unless/valid/Check | 4.87 | 176.40 | 36.23× | 0 / 1 |
| unique/invalid/AllIssues | 39.60 | 415.40 | 10.49× | 0 / 8 |
| unique/invalid/Check | 38.75 | 358.70 | 9.26× | 0 / 7 |
| unique/valid/AllIssues | 36.09 | 252.10 | 6.99× | 0 / 4 |
| unique/valid/Check | 35.37 | 250.30 | 7.08× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 8.03 | 575.60 | 71.70× | 0 / 14 |
| eqcsfield/invalid/Check | 5.71 | 490.30 | 85.85× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.76 | 201.40 | 29.80× | 0 / 2 |
| eqcsfield/valid/Check | 5.85 | 231.10 | 39.53× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.47 | 326.50 | 43.71× | 0 / 8 |
| eqfield/invalid/Check | 5.62 | 282.70 | 50.30× | 0 / 8 |
| eqfield/valid/AllIssues | 6.73 | 135.60 | 20.14× | 0 / 2 |
| eqfield/valid/Check | 5.75 | 132.40 | 23.01× | 0 / 2 |
| gt/invalid/AllIssues | 54.32 | 971.60 | 17.89× | 1 / 31 |
| gt/invalid/Check | 17.62 | 872.70 | 49.53× | 0 / 28 |
| gt/valid/AllIssues | 26.31 | 120.60 | 4.58× | 0 / 1 |
| gt/valid/Check | 25.52 | 114.40 | 4.48× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.35 | 550.20 | 74.90× | 0 / 14 |
| gtcsfield/invalid/Check | 5.55 | 444.00 | 79.96× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.82 | 299.40 | 43.93× | 0 / 5 |
| gtcsfield/valid/Check | 5.70 | 297.10 | 52.17× | 0 / 5 |
| gte/invalid/AllIssues | 32.08 | 270.20 | 8.42× | 0 / 4 |
| gte/invalid/Check | 31.73 | 228.50 | 7.20× | 0 / 4 |
| gte/valid/AllIssues | 31.90 | 132.80 | 4.16× | 0 / 1 |
| gte/valid/Check | 32.14 | 130.90 | 4.07× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.37 | 550.70 | 74.77× | 0 / 14 |
| gtecsfield/invalid/Check | 5.71 | 425.60 | 74.54× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.73 | 297.30 | 44.18× | 0 / 5 |
| gtecsfield/valid/Check | 5.81 | 287.50 | 49.45× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.53 | 318.20 | 42.27× | 0 / 8 |
| gtefield/invalid/Check | 5.70 | 287.70 | 50.49× | 0 / 8 |
| gtefield/valid/AllIssues | 6.80 | 172.50 | 25.36× | 0 / 4 |
| gtefield/valid/Check | 5.74 | 166.50 | 28.99× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.58 | 319.30 | 42.15× | 0 / 8 |
| gtfield/invalid/Check | 5.73 | 302.10 | 52.69× | 0 / 8 |
| gtfield/valid/AllIssues | 6.82 | 172.80 | 25.33× | 0 / 4 |
| gtfield/valid/Check | 5.74 | 171.40 | 29.88× | 0 / 4 |
| lt/invalid/AllIssues | 32.35 | 267.00 | 8.25× | 0 / 4 |
| lt/invalid/Check | 31.82 | 232.20 | 7.30× | 0 / 4 |
| lt/valid/AllIssues | 32.54 | 132.50 | 4.07× | 0 / 1 |
| lt/valid/Check | 31.94 | 129.10 | 4.04× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.36 | 547.30 | 74.40× | 0 / 14 |
| ltcsfield/invalid/Check | 5.60 | 441.50 | 78.78× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.63 | 294.60 | 44.46× | 0 / 5 |
| ltcsfield/valid/Check | 5.63 | 292.90 | 52.00× | 0 / 5 |
| lte/invalid/AllIssues | 32.36 | 273.50 | 8.45× | 0 / 4 |
| lte/invalid/Check | 31.96 | 234.30 | 7.33× | 0 / 4 |
| lte/valid/AllIssues | 32.59 | 136.10 | 4.18× | 0 / 1 |
| lte/valid/Check | 32.15 | 132.10 | 4.11× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.46 | 570.70 | 76.53× | 0 / 14 |
| ltecsfield/invalid/Check | 5.63 | 435.60 | 77.32× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.77 | 304.30 | 44.94× | 0 / 5 |
| ltecsfield/valid/Check | 6.04 | 298.30 | 49.40× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.65 | 329.90 | 43.13× | 0 / 8 |
| ltefield/invalid/Check | 5.81 | 298.80 | 51.39× | 0 / 8 |
| ltefield/valid/AllIssues | 6.80 | 173.90 | 25.58× | 0 / 4 |
| ltefield/valid/Check | 5.83 | 169.40 | 29.08× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.53 | 336.30 | 44.65× | 0 / 8 |
| ltfield/invalid/Check | 5.81 | 283.10 | 48.70× | 0 / 8 |
| ltfield/valid/AllIssues | 6.86 | 177.80 | 25.93× | 0 / 4 |
| ltfield/valid/Check | 5.97 | 174.80 | 29.26× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.48 | 412.00 | 55.06× | 0 / 8 |
| necsfield/invalid/Check | 5.78 | 321.30 | 55.63× | 0 / 7 |
| necsfield/valid/AllIssues | 6.65 | 305.20 | 45.91× | 0 / 5 |
| necsfield/valid/Check | 5.73 | 293.10 | 51.12× | 0 / 5 |
| nefield/invalid/AllIssues | 7.52 | 275.60 | 36.67× | 0 / 5 |
| nefield/invalid/Check | 5.78 | 238.70 | 41.29× | 0 / 5 |
| nefield/valid/AllIssues | 6.62 | 161.50 | 24.38× | 0 / 4 |
| nefield/valid/Check | 5.69 | 158.20 | 27.82× | 0 / 4 |
| required/invalid/AllIssues | 28.03 | 579.50 | 20.67× | 0 / 13 |
| required/invalid/Check | 26.76 | 476.40 | 17.80× | 0 / 11 |
| required/valid/AllIssues | 13.93 | 148.40 | 10.65× | 0 / 2 |
| required/valid/Check | 13.00 | 141.10 | 10.85× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.52× / — | 3.08× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.31× / 43.11× | 17.30× / 35.65× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 17.14× / 37.00× | 18.22× / 32.52× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.17× / 13.80× | 6.96× / 13.34× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.70× / 16.70× | 4.46× / 16.33× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.61× / 36.79× | 20.62× / 30.66× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.76× / 5.38× | 6.51× / 5.47× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.90× / 23.35× | 5.65× / 22.46× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.65× / 7.06× | 3.53× / 7.84× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.67× / 42.41× | 7.98× / 31.41× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.54× / 86.14× | 41.52× / 19.23× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.73× / 42.35× | 15.43× / 39.34× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.09× / 31.90× | 7.62× / 27.12× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.90× / 32.03× | 7.66× / 26.33× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.84× / 34.62× | 8.58× / 26.66× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.24× / — | 8.98× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.45× / 80.83× | 39.35× / 71.60× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 57.92× / 76.87× | 23.01× / 69.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 45.71× / 91.95× | 39.68× / 76.72× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.68× / 108.89× | 50.24× / 91.56× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 52.27× / 76.33× | 40.62× / 87.24× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.17× / 95.52× | 45.06× / 101.23× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.48× / 29.77× | 5.69× / 24.65× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.20× / 16.41× | 2.44× / 16.00× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.91× / 229.00× | 8.13× / 21.81× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.95× / 35.99× | 11.70× / 28.88× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.40× / 39.01× | 9.04× / 27.35× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.38× / 34.19× | 8.75× / 28.30× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.96× / 44.70× | 19.25× / 37.63× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.78× / 18.67× | 16.13× / 13.57× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.38× / 17.69× | 3.69× / 18.29× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.95× / 8.31× | 2.00× / 6.71× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.58× / 38.66× | 8.16× / 22.23× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.67× / 30.51× | 6.78× / 25.30× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.31× / 30.26× | 7.76× / 26.59× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.06× / 36.24× | 11.00× / 29.20× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.66× / 35.17× | 9.20× / 28.16× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 11.04× / 34.36× | 9.11× / 30.27× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.98× / 37.50× | 8.76× / 27.40× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.62× / 29.90× | 4.41× / 24.58× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.77× / 39.09× | 8.71× / 27.33× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.50× / — | 9.52× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.71× / 39.25× | 12.67× / 32.08× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.69× / 35.23× | 14.09× / 29.51× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 8.09× / 42.83× | 6.91× / 34.76× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.24× / — | 4.65× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.74× / 39.93× | 6.16× / 29.85× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.47× / 35.76× | 8.61× / 27.59× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.96× / 41.80× | 18.49× / 33.16× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.25× / 35.58× | 10.65× / 29.76× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 44.60× / 84.22× | 35.80× / 77.79× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 42.59× / 79.89× | 39.54× / 70.34× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 44.30× / 69.77× | 37.56× / 76.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.22× / 113.79× | 43.96× / 97.24× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 43.63× / 71.64× | 37.34× / 83.58× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.59× / 72.77× | 34.21× / 67.43× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 44.16× / 72.23× | 34.54× / 66.59× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.75× / 33.41× | 7.82× / 28.08× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.23× / 33.88× | 7.54× / 25.96× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.67× / 36.97× | 17.77× / 31.78× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 7.00× / 30.73× | 6.70× / 25.12× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.51× / 22.78× | 10.96× / 21.98× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.19× / 23.12× | 11.18× / 22.32× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.67%** of runtime statements. The union with the new upstream and core tests covers **97.67%** (0 additional statements out of 729). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 82.17 | 8.19× | 0 | False |
| Rules/gt/invalid/AllIssues | 65.39 | 21.81× | 2 | False |
| Times/gt/invalid/AllIssues | 54.32 | 17.89× | 1 | False |
| Maps/required/invalid/AllIssues | 53.56 | 10.55× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 48.93 | 4.46× | 0 | False |
| Maps/gt/invalid/AllIssues | 47.13 | 12.21× | 0 | False |
| Rules/email/valid/AllIssues | 42.62 | 15.43× | 0 | False |
| Rules/ipv6/valid/AllIssues | 40.51 | 2.00× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/AllIssues | 138.20 | 29.08× | 6 | False |
| TestKeys/invalid/AllIssues | 134.20 | 12.62× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 123.60 | 9.16× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 90.93 | 8.43× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 83.94 | 11.31× | 1 | False |
| TestKeys/valid/AllIssues | 82.91 | 11.87× | 0 | False |
| TestArrayDiveValidation/invalid/AllIssues | 82.89 | 30.53× | 3 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.73 | 10.06× | 1 | False |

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
  --current-label 'Small map iterator stop' \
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
