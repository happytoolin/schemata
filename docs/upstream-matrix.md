# Upstream validator support and speed matrix

Recorded 2026-10-13. Upstream: go-playground/validator v10.30.5.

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
| Fixed-key singleton map traversal | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Displaced map issue paths | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Nested map path pairs | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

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
| dive/invalid | 21.10 | 538.40 | 25.52× | 1 / 19 |
| dive/valid | 2.82 | 350.20 | 124.01× | 0 / 11 |
| empty | 1.94 | 32.40 | 16.74× | 0 / 0 |
| integer_bounds/high | 2.38 | 275.10 | 115.35× | 0 / 8 |
| integer_bounds/low | 2.41 | 253.90 | 105.35× | 0 / 8 |
| integer_bounds/valid | 1.93 | 100.40 | 51.94× | 0 / 1 |
| length/invalid | 3.63 | 269.40 | 74.19× | 0 / 8 |
| length/valid | 5.06 | 86.40 | 17.08× | 0 / 1 |
| multiple_rules/valid | 4.62 | 148.70 | 32.16× | 0 / 1 |
| nested/invalid | 3.85 | 736.50 | 191.50× | 0 / 21 |
| nested/nil | 2.64 | 206.90 | 78.31× | 0 / 6 |
| nested/valid | 2.33 | 316.30 | 135.98× | 0 / 8 |
| required_pointers/nil | 3.83 | 549.50 | 143.29× | 0 / 16 |
| required_pointers/zero | 2.05 | 206.50 | 100.73× | 0 / 6 |
| required_slice/nil | 2.48 | 263.00 | 105.92× | 0 / 8 |
| required_slice/valid | 1.89 | 83.67 | 44.29× | 0 / 1 |
| required_values/invalid | 3.84 | 678.10 | 176.59× | 0 / 22 |
| required_values/valid | 2.05 | 157.70 | 76.93× | 0 / 3 |
| siblings/invalid | 2.50 | 339.00 | 135.60× | 0 / 11 |
| siblings/valid | 1.92 | 163.40 | 85.10× | 0 / 4 |
| slice_bounds/empty | 2.40 | 270.00 | 112.36× | 0 / 8 |
| slice_bounds/long | 2.35 | 289.80 | 123.16× | 0 / 8 |
| slice_bounds/valid | 1.93 | 108.10 | 56.07× | 0 / 1 |
| string_bounds/empty | 3.52 | 269.50 | 76.61× | 0 / 8 |
| string_bounds/long | 6.66 | 297.40 | 44.69× | 0 / 8 |
| string_bounds/valid | 4.89 | 104.70 | 21.40× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.58 | 441.80 | 67.09× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.57 | 273.10 | 59.80× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.26 | 139.30 | 26.46× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.51 | 134.00 | 29.72× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 54.21 | 2516.00 | 46.41× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.07 | 1632.00 | 321.83× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.40 | 803.30 | 30.43× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.80 | 553.30 | 115.20× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.58 | 355.60 | 54.08× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.55 | 215.50 | 47.33× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.58 | 70.06 | 12.56× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.50 | 64.80 | 14.39× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.71 | 375.70 | 48.71× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.61 | 231.20 | 41.25× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.99 | 95.30 | 13.64× | 0 / 1 |
| TestChangeTag/valid/Check | 5.65 | 93.23 | 16.49× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.20 | 435.70 | 17.29× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.19 | 296.50 | 12.26× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.08 | 157.10 | 9.77× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.74 | 149.30 | 9.49× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.02 | 415.80 | 51.88× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.51 | 269.40 | 41.38× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.74 | 139.60 | 18.03× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.46 | 135.50 | 20.97× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.36 | 650.00 | 88.32× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.72 | 509.80 | 89.14× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.65 | 370.90 | 55.80× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.71 | 371.60 | 65.11× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.33 | 668.50 | 91.15× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.61 | 505.40 | 90.07× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.52 | 368.70 | 56.53× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.61 | 365.40 | 65.12× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.24 | 1249.00 | 151.60× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.65 | 717.40 | 154.15× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.27 | 64.70 | 12.27× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.48 | 59.61 | 13.31× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.93 | 110.00 | 18.55× | 0 / 1 |
| TestDurationType/valid/Check | 4.72 | 105.20 | 22.30× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.68 | 437.80 | 65.57× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.80 | 281.20 | 58.52× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.72 | 142.30 | 24.86× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.75 | 135.90 | 28.59× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.58 | 423.20 | 64.35× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.87 | 273.50 | 56.13× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.72 | 140.70 | 24.61× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.87 | 133.70 | 27.45× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.80 | 647.90 | 95.32× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.85 | 480.60 | 99.07× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.84 | 299.40 | 51.24× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.80 | 298.20 | 62.14× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.70 | 568.50 | 84.80× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.68 | 412.10 | 88.04× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.78 | 256.50 | 44.35× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.71 | 248.80 | 52.81× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.13 | 3139.00 | 309.87× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.65 | 2939.00 | 631.64× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.15 | 1904.00 | 309.39× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.71 | 1914.00 | 406.02× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.42 | 3965.00 | 380.52× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.70 | 3772.00 | 803.07× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.19 | 1975.00 | 319.27× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.59 | 1975.00 | 429.91× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.60 | 3242.00 | 305.85× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.54 | 2956.00 | 651.53× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.15 | 1709.00 | 277.93× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.63 | 1735.00 | 374.33× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.16 | 4149.00 | 371.77× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.66 | 3920.00 | 841.56× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.20 | 1911.00 | 308.42× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.70 | 1919.00 | 408.12× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 16.93 | 436.00 | 25.75× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.38 | 295.00 | 20.51× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.47 | 159.60 | 6.52× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.15 | 152.70 | 6.32× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.74 | 421.80 | 54.52× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.70 | 274.50 | 40.96× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.61 | 140.20 | 18.42× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.59 | 135.20 | 20.51× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.52 | 343.90 | 52.73× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.51 | 183.10 | 40.61× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.54 | 86.14 | 15.54× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.58 | 79.12 | 17.29× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.09 | 560.80 | 32.81× | 0 / 16 |
| TestGtField/invalid/Check | 15.10 | 401.10 | 26.56× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.64 | 257.00 | 15.44× | 0 / 4 |
| TestGtField/valid/Check | 15.17 | 254.20 | 16.76× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.71 | 560.30 | 28.43× | 0 / 16 |
| TestGteField/invalid/Check | 17.82 | 415.10 | 23.29× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.82 | 240.60 | 16.23× | 0 / 4 |
| TestGteField/valid/Check | 13.48 | 234.00 | 17.36× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 46.41 | 3784.00 | 81.53× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.81 | 2356.00 | 490.12× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 133.00 | 25.56× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.43 | 125.70 | 28.40× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.91 | 508.60 | 73.57× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.07 | 357.60 | 70.56× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.12 | 207.00 | 33.83× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.00 | 200.30 | 40.08× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.70 | 380.80 | 56.84× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.66 | 224.00 | 48.05× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.81 | 89.71 | 15.45× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.67 | 83.89 | 17.98× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.13 | 421.00 | 29.79× | 0 / 12 |
| TestIsGt/invalid/Check | 12.61 | 253.30 | 20.09× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.54 | 118.30 | 8.74× | 0 / 1 |
| TestIsGt/valid/Check | 12.59 | 110.40 | 8.77× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.33 | 430.20 | 23.47× | 0 / 12 |
| TestIsGte/invalid/Check | 16.92 | 278.80 | 16.48× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.73 | 115.90 | 9.88× | 0 / 1 |
| TestIsGte/valid/Check | 10.55 | 108.00 | 10.24× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.09 | 428.20 | 30.39× | 0 / 12 |
| TestIsLt/invalid/Check | 12.64 | 264.00 | 20.89× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.61 | 120.00 | 8.82× | 0 / 1 |
| TestIsLt/valid/Check | 12.70 | 115.70 | 9.11× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.84 | 421.20 | 23.61× | 0 / 12 |
| TestIsLte/invalid/Check | 16.99 | 275.20 | 16.20× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.55 | 120.00 | 10.39× | 0 / 1 |
| TestIsLte/valid/Check | 10.70 | 115.50 | 10.79× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.04 | 500.40 | 71.10× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.15 | 361.40 | 70.16× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.98 | 193.50 | 32.36× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.91 | 199.40 | 40.63× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.36 | 382.30 | 60.11× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.62 | 225.20 | 48.74× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.67 | 95.35 | 16.83× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.62 | 90.46 | 19.57× | 0 / 1 |
| TestKeys/invalid/AllIssues | 91.04 | 1651.00 | 18.13× | 0 / 38 |
| TestKeys/invalid/Check | 5.38 | 1471.00 | 273.32× | 0 / 37 |
| TestKeys/valid/AllIssues | 14.77 | 955.60 | 64.70× | 0 / 22 |
| TestKeys/valid/Check | 12.44 | 972.30 | 78.16× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.74 | 381.70 | 56.61× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.66 | 227.10 | 48.71× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.86 | 88.63 | 15.12× | 0 / 1 |
| TestLenValidation/valid/Check | 4.66 | 85.02 | 18.24× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.76 | 357.00 | 61.93× | 0 / 8 |
| TestLookup/valid/Check | 4.62 | 347.80 | 75.28× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.17 | 581.00 | 33.84× | 0 / 16 |
| TestLtField/invalid/Check | 9.70 | 413.40 | 42.61× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.69 | 264.00 | 15.82× | 0 / 4 |
| TestLtField/valid/Check | 15.33 | 261.80 | 17.08× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.91 | 571.70 | 28.71× | 0 / 16 |
| TestLteField/invalid/Check | 10.82 | 420.80 | 38.89× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.80 | 244.00 | 16.49× | 0 / 4 |
| TestLteField/valid/Check | 13.60 | 237.80 | 17.49× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 81.69 | 945.80 | 11.58× | 0 / 21 |
| TestMapDiveValidation/invalid/Check | 31.96 | 890.20 | 27.85× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 43.39 | 888.00 | 20.47× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.08 | 873.30 | 24.20× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.65 | 322.30 | 9.87× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.85 | 314.90 | 9.59× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 42.79 | 521.50 | 12.19× | 0 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.02 | 467.80 | 16.12× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.20 | 328.80 | 10.21× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.47 | 323.40 | 10.28× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.71 | 97.35 | 12.63× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.67 | 93.35 | 12.16× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.63 | 788.30 | 11.83× | 0 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.29 | 723.70 | 24.71× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.04 | 601.20 | 10.36× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.19 | 603.50 | 10.37× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 39.64 | 477.30 | 12.04× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.42 | 417.00 | 15.21× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.34 | 298.30 | 8.95× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.46 | 292.00 | 9.28× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 43.59 | 592.70 | 13.60× | 0 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.67 | 540.30 | 18.85× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 35.82 | 348.00 | 9.72× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.09 | 344.70 | 9.55× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 30.43 | 255.50 | 8.40× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.31 | 257.40 | 8.49× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 42.44 | 481.40 | 11.34× | 0 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.07 | 445.60 | 15.87× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.55 | 305.50 | 9.11× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.43 | 300.00 | 9.55× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 45.41 | 535.80 | 11.80× | 0 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.89 | 484.60 | 16.21× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 68.96 | 579.50 | 8.40× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.83 | 532.80 | 16.74× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.97 | 377.10 | 11.10× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.28 | 376.40 | 11.31× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 47.74 | 827.30 | 17.33× | 0 / 18 |
| TestMapStructNamespace/invalid/Check | 29.57 | 786.20 | 26.59× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 41.62 | 548.10 | 13.17× | 0 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.67 | 487.20 | 18.27× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.25 | 843.20 | 14.23× | 0 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.43 | 786.30 | 22.19× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 41.83 | 557.80 | 13.33× | 0 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.08 | 506.80 | 18.05× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.55 | 401.40 | 61.25× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.76 | 247.90 | 52.08× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.85 | 103.90 | 17.75× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.84 | 100.40 | 20.75× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.69 | 412.60 | 61.64× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.71 | 257.10 | 54.53× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.91 | 116.40 | 19.71× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.67 | 116.20 | 24.89× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.42 | 390.80 | 60.82× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.63 | 229.00 | 49.46× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.77 | 94.48 | 16.38× | 0 / 1 |
| TestMinValidation/valid/Check | 4.65 | 90.16 | 19.41× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.71 | 1065.00 | 34.68× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.83 | 611.40 | 126.61× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.52 | 460.90 | 70.73× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.94 | 464.20 | 93.97× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.75 | 519.90 | 77.00× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.81 | 362.50 | 75.43× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.86 | 266.00 | 45.42× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.78 | 268.60 | 56.18× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.55 | 343.80 | 52.46× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.52 | 183.90 | 40.67× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.54 | 114.70 | 20.71× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.60 | 109.20 | 23.75× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.54 | 466.90 | 54.64× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.96 | 310.80 | 44.62× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.71 | 151.90 | 8.12× | 0 / 1 |
| TestOmitZero/valid/Check | 18.01 | 145.80 | 8.10× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.60 | 270.80 | 41.04× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.70 | 227.40 | 48.37× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.94 | 74.21 | 12.50× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.74 | 68.63 | 14.49× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.62 | 392.40 | 59.24× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.62 | 252.00 | 54.51× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.79 | 110.30 | 19.06× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.65 | 103.80 | 22.31× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.73 | 423.20 | 62.90× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.78 | 270.90 | 56.65× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.54 | 56.71 | 10.24× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.54 | 50.64 | 11.15× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.55 | 115.90 | 20.88× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.60 | 112.40 | 24.41× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.61 | 664.70 | 100.50× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.84 | 524.10 | 108.29× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.55 | 497.30 | 75.92× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.58 | 446.30 | 97.42× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.73 | 307.70 | 53.69× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.69 | 302.10 | 64.41× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.71 | 357.40 | 53.30× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.65 | 212.90 | 45.80× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.77 | 83.31 | 14.45× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.63 | 79.82 | 17.25× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.77 | 695.00 | 102.61× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.73 | 550.40 | 116.41× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.88 | 261.10 | 44.43× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.89 | 253.40 | 51.80× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.37 | 2011.00 | 315.95× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.49 | 2015.00 | 367.16× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.57 | 1767.00 | 206.14× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.48 | 1575.00 | 287.20× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.00 | 686.60 | 98.09× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.93 | 683.30 | 115.21× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.86 | 308.00 | 52.52× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.74 | 306.40 | 64.71× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.93 | 307.60 | 51.89× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.68 | 306.20 | 65.46× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.57 | 591.40 | 89.99× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.83 | 450.40 | 93.23× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.46 | 424.30 | 65.71× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.75 | 278.60 | 58.65× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.51 | 138.50 | 25.14× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.59 | 131.60 | 28.69× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.51 | 422.10 | 64.88× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.62 | 277.70 | 60.17× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.65 | 139.60 | 24.72× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.66 | 133.00 | 28.55× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.46 | 2043.00 | 215.98× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.55 | 1188.00 | 261.16× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.21 | 363.50 | 58.50× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.85 | 354.20 | 73.08× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.54 | 3268.00 | 283.19× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.53 | 1784.00 | 394.25× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.27 | 464.60 | 74.08× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.75 | 448.50 | 94.38× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.15 | 2101.00 | 229.54× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.48 | 1221.00 | 272.73× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.11 | 343.40 | 56.18× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.66 | 340.10 | 72.92× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 84.56 | 1110.00 | 13.13× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.25 | 1045.00 | 19.62× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.35 | 871.60 | 13.14× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.62 | 893.40 | 13.61× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.53 | 376.90 | 57.74× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.52 | 232.30 | 51.39× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.48 | 371.20 | 49.63× | 0 / 12 |
| TestTranslations/invalid/Check | 5.59 | 224.70 | 40.21× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.26 | 480.60 | 66.18× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.68 | 262.00 | 55.99× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.84 | 197.80 | 33.88× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.72 | 190.40 | 40.35× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.63 | 184.50 | 27.84× | 0 / 3 |
| eq/invalid/Check | 4.72 | 169.80 | 36.01× | 0 / 3 |
| eq/valid/AllIssues | 5.76 | 54.58 | 9.48× | 0 / 0 |
| eq/valid/Check | 4.67 | 49.72 | 10.66× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.66 | 187.10 | 28.11× | 0 / 3 |
| eqfield/invalid/Check | 4.66 | 162.10 | 34.79× | 0 / 3 |
| eqfield/valid/AllIssues | 5.77 | 51.04 | 8.85× | 0 / 0 |
| eqfield/valid/Check | 4.74 | 45.75 | 9.65× | 0 / 0 |
| gt/invalid/AllIssues | 6.73 | 188.80 | 28.06× | 0 / 3 |
| gt/invalid/Check | 4.67 | 168.90 | 36.18× | 0 / 3 |
| gt/valid/AllIssues | 5.76 | 54.12 | 9.40× | 0 / 0 |
| gt/valid/Check | 4.68 | 48.51 | 10.36× | 0 / 0 |
| gte/invalid/AllIssues | 6.86 | 191.40 | 27.90× | 0 / 3 |
| gte/invalid/Check | 4.68 | 169.50 | 36.20× | 0 / 3 |
| gte/valid/AllIssues | 5.87 | 68.58 | 11.68× | 0 / 0 |
| gte/valid/Check | 4.63 | 63.74 | 13.75× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.74 | 191.00 | 28.35× | 0 / 3 |
| gtefield/invalid/Check | 4.68 | 165.20 | 35.31× | 0 / 3 |
| gtefield/valid/AllIssues | 5.77 | 50.07 | 8.67× | 0 / 0 |
| gtefield/valid/Check | 4.70 | 45.25 | 9.63× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.77 | 188.70 | 27.86× | 0 / 3 |
| gtfield/invalid/Check | 4.71 | 167.00 | 35.44× | 0 / 3 |
| gtfield/valid/AllIssues | 5.87 | 50.74 | 8.65× | 0 / 0 |
| gtfield/valid/Check | 4.70 | 45.61 | 9.71× | 0 / 0 |
| len/invalid/AllIssues | 6.70 | 186.30 | 27.80× | 0 / 3 |
| len/invalid/Check | 4.69 | 167.70 | 35.74× | 0 / 3 |
| len/valid/AllIssues | 5.80 | 54.18 | 9.34× | 0 / 0 |
| len/valid/Check | 4.72 | 49.27 | 10.44× | 0 / 0 |
| lt/invalid/AllIssues | 6.78 | 195.90 | 28.89× | 0 / 3 |
| lt/invalid/Check | 4.66 | 171.10 | 36.72× | 0 / 3 |
| lt/valid/AllIssues | 5.79 | 62.17 | 10.73× | 0 / 0 |
| lt/valid/Check | 4.69 | 57.65 | 12.30× | 0 / 0 |
| lte/invalid/AllIssues | 6.74 | 194.10 | 28.82× | 0 / 3 |
| lte/invalid/Check | 4.66 | 172.80 | 37.08× | 0 / 3 |
| lte/valid/AllIssues | 5.75 | 62.84 | 10.93× | 0 / 0 |
| lte/valid/Check | 4.68 | 58.52 | 12.51× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.55 | 182.60 | 27.87× | 0 / 3 |
| ltefield/invalid/Check | 4.69 | 160.20 | 34.14× | 0 / 3 |
| ltefield/valid/AllIssues | 5.80 | 50.17 | 8.64× | 0 / 0 |
| ltefield/valid/Check | 4.67 | 44.76 | 9.59× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.66 | 187.30 | 28.14× | 0 / 3 |
| ltfield/invalid/Check | 4.68 | 165.10 | 35.26× | 0 / 3 |
| ltfield/valid/AllIssues | 5.81 | 51.04 | 8.79× | 0 / 0 |
| ltfield/valid/Check | 4.70 | 45.38 | 9.65× | 0 / 0 |
| max/invalid/AllIssues | 6.78 | 195.80 | 28.90× | 0 / 3 |
| max/invalid/Check | 4.66 | 178.20 | 38.21× | 0 / 3 |
| max/valid/AllIssues | 5.70 | 63.95 | 11.23× | 0 / 0 |
| max/valid/Check | 4.65 | 58.73 | 12.63× | 0 / 0 |
| min/invalid/AllIssues | 6.76 | 200.80 | 29.71× | 0 / 3 |
| min/invalid/Check | 4.67 | 182.70 | 39.16× | 0 / 3 |
| min/valid/AllIssues | 6.47 | 67.05 | 10.37× | 0 / 0 |
| min/valid/Check | 4.66 | 62.45 | 13.40× | 0 / 0 |
| ne/invalid/AllIssues | 6.77 | 186.70 | 27.58× | 0 / 3 |
| ne/invalid/Check | 4.66 | 165.90 | 35.59× | 0 / 3 |
| ne/valid/AllIssues | 5.80 | 54.09 | 9.32× | 0 / 0 |
| ne/valid/Check | 4.71 | 49.53 | 10.52× | 0 / 0 |
| nefield/invalid/AllIssues | 6.66 | 187.40 | 28.15× | 0 / 3 |
| nefield/invalid/Check | 4.71 | 166.40 | 35.36× | 0 / 3 |
| nefield/valid/AllIssues | 5.79 | 51.34 | 8.86× | 0 / 0 |
| nefield/valid/Check | 4.69 | 46.30 | 9.86× | 0 / 0 |
| omitempty/valid/AllIssues | 5.82 | 45.14 | 7.76× | 0 / 0 |
| omitempty/valid/Check | 4.66 | 39.81 | 8.55× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.72 | 494.60 | 73.59× | 0 / 12 |
| excluded_if/invalid/Check | 4.86 | 386.30 | 79.50× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.87 | 235.00 | 40.04× | 0 / 3 |
| excluded_if/valid/Check | 4.84 | 226.30 | 46.79× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.74 | 477.00 | 70.73× | 0 / 12 |
| excluded_unless/invalid/Check | 4.77 | 366.00 | 76.78× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.89 | 218.90 | 37.15× | 0 / 3 |
| excluded_unless/valid/Check | 4.79 | 212.60 | 44.37× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.90 | 520.30 | 75.38× | 0 / 12 |
| excluded_with/invalid/Check | 4.72 | 378.30 | 80.22× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.17 | 227.00 | 36.81× | 0 / 3 |
| excluded_with/valid/Check | 4.71 | 235.20 | 49.90× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.77 | 581.90 | 85.99× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.79 | 483.30 | 100.79× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.81 | 278.20 | 47.89× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 274.70 | 58.15× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.76 | 482.20 | 71.34× | 0 / 12 |
| excluded_without/invalid/Check | 4.74 | 363.60 | 76.76× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.83 | 238.80 | 40.99× | 0 / 3 |
| excluded_without/valid/Check | 4.72 | 234.00 | 49.62× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.80 | 577.30 | 84.92× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.79 | 467.00 | 97.39× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.83 | 250.80 | 43.02× | 0 / 3 |
| excluded_without_all/valid/Check | 4.68 | 248.80 | 53.15× | 0 / 3 |
| required_if/invalid/AllIssues | 6.81 | 524.20 | 77.00× | 0 / 12 |
| required_if/invalid/Check | 4.95 | 398.90 | 80.60× | 0 / 9 |
| required_if/valid/AllIssues | 5.90 | 221.20 | 37.50× | 0 / 2 |
| required_if/valid/Check | 4.74 | 217.50 | 45.90× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.86 | 491.00 | 71.57× | 0 / 12 |
| required_unless/invalid/Check | 4.84 | 382.70 | 79.05× | 0 / 9 |
| required_unless/valid/AllIssues | 5.86 | 218.80 | 37.34× | 0 / 3 |
| required_unless/valid/Check | 4.77 | 212.30 | 44.50× | 0 / 3 |
| required_with/invalid/AllIssues | 6.74 | 497.90 | 73.83× | 0 / 12 |
| required_with/invalid/Check | 4.73 | 378.00 | 79.90× | 0 / 9 |
| required_with/valid/AllIssues | 5.82 | 217.10 | 37.33× | 0 / 3 |
| required_with/valid/Check | 4.68 | 213.70 | 45.66× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.77 | 656.70 | 97.02× | 0 / 15 |
| required_with_all/invalid/Check | 4.85 | 538.90 | 111.14× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.88 | 255.20 | 43.38× | 0 / 3 |
| required_with_all/valid/Check | 4.70 | 251.60 | 53.49× | 0 / 3 |
| required_without/invalid/AllIssues | 7.01 | 473.20 | 67.54× | 0 / 11 |
| required_without/invalid/Check | 4.95 | 359.00 | 72.51× | 0 / 8 |
| required_without/valid/AllIssues | 6.11 | 229.90 | 37.60× | 0 / 3 |
| required_without/valid/Check | 4.96 | 226.80 | 45.77× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.53 | 434.20 | 66.53× | 0 / 12 |
| required_without_all/invalid/Check | 4.57 | 319.30 | 69.93× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.80 | 191.20 | 32.96× | 0 / 4 |
| required_without_all/valid/Check | 4.62 | 189.20 | 40.94× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.70 | 456.30 | 68.11× | 0 / 11 |
| skip_unless/invalid/Check | 4.65 | 331.80 | 71.34× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.83 | 196.60 | 33.74× | 0 / 2 |
| skip_unless/valid/Check | 4.64 | 198.80 | 42.88× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 78.35 | 647.10 | 8.26× | 0 / 14 |
| dive/invalid/Check | 32.91 | 577.40 | 17.54× | 0 / 13 |
| dive/valid/AllIssues | 37.71 | 370.80 | 9.83× | 0 / 7 |
| dive/valid/Check | 36.75 | 359.80 | 9.79× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.50 | 343.00 | 52.77× | 0 / 8 |
| excluded_with/invalid/Check | 4.58 | 297.50 | 64.89× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.82 | 173.30 | 29.77× | 0 / 2 |
| excluded_with/valid/Check | 4.65 | 168.50 | 36.27× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.51 | 449.50 | 68.99× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.60 | 402.00 | 87.32× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.83 | 233.00 | 39.93× | 0 / 3 |
| excluded_with_all/valid/Check | 4.72 | 228.20 | 48.36× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.55 | 342.00 | 52.21× | 0 / 8 |
| excluded_without/invalid/Check | 4.56 | 287.30 | 63.05× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.75 | 163.20 | 28.37× | 0 / 2 |
| excluded_without/valid/Check | 4.67 | 161.50 | 34.60× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.59 | 446.50 | 67.77× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.67 | 394.40 | 84.40× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.75 | 177.30 | 30.82× | 0 / 2 |
| excluded_without_all/valid/Check | 4.71 | 180.70 | 38.39× | 0 / 2 |
| gt/invalid/AllIssues | 44.16 | 545.10 | 12.34× | 0 / 12 |
| gt/invalid/Check | 10.40 | 479.20 | 46.08× | 0 / 11 |
| gt/valid/AllIssues | 8.22 | 165.20 | 20.09× | 0 / 2 |
| gt/valid/Check | 6.70 | 158.40 | 23.63× | 0 / 2 |
| gte/invalid/AllIssues | 6.45 | 205.60 | 31.90× | 0 / 4 |
| gte/invalid/Check | 4.68 | 160.50 | 34.28× | 0 / 3 |
| gte/valid/AllIssues | 5.57 | 48.97 | 8.79× | 0 / 0 |
| gte/valid/Check | 4.68 | 43.94 | 9.39× | 0 / 0 |
| len/invalid/AllIssues | 30.76 | 410.00 | 13.33× | 0 / 9 |
| len/invalid/Check | 13.80 | 356.10 | 25.80× | 0 / 8 |
| len/valid/AllIssues | 5.85 | 49.74 | 8.51× | 0 / 0 |
| len/valid/Check | 4.71 | 44.30 | 9.40× | 0 / 0 |
| lt/invalid/AllIssues | 6.44 | 205.00 | 31.84× | 0 / 4 |
| lt/invalid/Check | 4.59 | 155.30 | 33.85× | 0 / 3 |
| lte/invalid/AllIssues | 6.48 | 201.90 | 31.16× | 0 / 4 |
| lte/invalid/Check | 4.61 | 159.50 | 34.63× | 0 / 3 |
| min/invalid/AllIssues | 6.61 | 208.50 | 31.56× | 0 / 4 |
| min/invalid/Check | 4.76 | 162.70 | 34.17× | 0 / 3 |
| min/valid/AllIssues | 5.85 | 49.97 | 8.55× | 0 / 0 |
| min/valid/Check | 4.80 | 44.59 | 9.29× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.74 | 223.00 | 33.10× | 0 / 4 |
| omitempty/invalid/Check | 4.78 | 173.60 | 36.35× | 0 / 3 |
| omitempty/valid/AllIssues | 5.83 | 47.90 | 8.21× | 0 / 0 |
| omitempty/valid/Check | 4.71 | 42.70 | 9.07× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.47 | 228.70 | 35.34× | 0 / 4 |
| omitzero/invalid/Check | 4.75 | 178.80 | 37.61× | 0 / 3 |
| omitzero/valid/AllIssues | 5.77 | 47.44 | 8.23× | 0 / 0 |
| omitzero/valid/Check | 4.76 | 40.29 | 8.46× | 0 / 0 |
| required/invalid/AllIssues | 53.69 | 541.10 | 10.08× | 0 / 12 |
| required/invalid/Check | 23.37 | 498.50 | 21.33× | 0 / 11 |
| required/valid/AllIssues | 5.75 | 42.72 | 7.43× | 0 / 0 |
| required/valid/Check | 4.60 | 38.07 | 8.27× | 0 / 0 |
| required_if/invalid/AllIssues | 6.74 | 362.30 | 53.77× | 0 / 8 |
| required_if/invalid/Check | 4.67 | 317.10 | 67.84× | 0 / 7 |
| required_if/valid/AllIssues | 6.53 | 193.30 | 29.61× | 0 / 2 |
| required_if/valid/Check | 4.66 | 186.90 | 40.12× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.38 | 311.50 | 48.84× | 0 / 7 |
| required_unless/invalid/Check | 4.54 | 269.20 | 59.26× | 0 / 6 |
| required_unless/valid/AllIssues | 5.76 | 176.60 | 30.67× | 0 / 2 |
| required_unless/valid/Check | 4.71 | 171.20 | 36.39× | 0 / 2 |
| required_with/invalid/AllIssues | 6.38 | 350.60 | 54.94× | 0 / 9 |
| required_with/invalid/Check | 4.59 | 315.20 | 68.66× | 0 / 8 |
| required_with/valid/AllIssues | 5.79 | 182.30 | 31.47× | 0 / 2 |
| required_with/valid/Check | 4.63 | 172.90 | 37.37× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.40 | 355.90 | 55.60× | 0 / 9 |
| required_with_all/invalid/Check | 4.59 | 312.10 | 67.94× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.82 | 179.90 | 30.91× | 0 / 2 |
| required_with_all/valid/Check | 4.66 | 174.90 | 37.53× | 0 / 2 |
| required_without/valid/AllIssues | 5.73 | 170.00 | 29.65× | 0 / 2 |
| required_without/valid/Check | 4.63 | 166.40 | 35.93× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.75 | 190.50 | 33.15× | 0 / 2 |
| required_without_all/valid/Check | 4.61 | 186.90 | 40.57× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.50 | 358.10 | 55.08× | 0 / 9 |
| skip_unless/invalid/Check | 4.52 | 306.80 | 67.91× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.80 | 169.70 | 29.28× | 0 / 1 |
| skip_unless/valid/Check | 4.76 | 162.50 | 34.12× | 0 / 1 |
| unique/invalid/AllIssues | 39.88 | 410.90 | 10.30× | 0 / 8 |
| unique/invalid/Check | 37.83 | 347.30 | 9.18× | 0 / 7 |
| unique/valid/AllIssues | 36.61 | 248.00 | 6.77× | 0 / 4 |
| unique/valid/Check | 34.68 | 242.60 | 7.00× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.35 | 553.50 | 75.30× | 0 / 14 |
| eqcsfield/invalid/Check | 5.69 | 430.00 | 75.52× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.63 | 194.80 | 29.36× | 0 / 2 |
| eqcsfield/valid/Check | 5.75 | 190.90 | 33.22× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.39 | 313.30 | 42.39× | 0 / 8 |
| eqfield/invalid/Check | 5.58 | 275.80 | 49.44× | 0 / 8 |
| eqfield/valid/AllIssues | 6.64 | 137.50 | 20.69× | 0 / 2 |
| eqfield/valid/Check | 5.71 | 128.30 | 22.46× | 0 / 2 |
| gt/invalid/AllIssues | 34.71 | 978.10 | 28.18× | 0 / 31 |
| gt/invalid/Check | 17.37 | 856.70 | 49.32× | 0 / 28 |
| gt/valid/AllIssues | 26.31 | 120.70 | 4.59× | 0 / 1 |
| gt/valid/Check | 25.84 | 112.90 | 4.37× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.36 | 532.60 | 72.39× | 0 / 14 |
| gtcsfield/invalid/Check | 5.69 | 425.30 | 74.78× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.53 | 286.20 | 43.86× | 0 / 5 |
| gtcsfield/valid/Check | 5.71 | 285.40 | 50.03× | 0 / 5 |
| gte/invalid/AllIssues | 31.92 | 269.10 | 8.43× | 0 / 4 |
| gte/invalid/Check | 30.92 | 221.90 | 7.18× | 0 / 4 |
| gte/valid/AllIssues | 32.20 | 132.60 | 4.12× | 0 / 1 |
| gte/valid/Check | 31.28 | 127.80 | 4.09× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.31 | 548.40 | 74.99× | 0 / 14 |
| gtecsfield/invalid/Check | 5.59 | 429.70 | 76.83× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.69 | 294.60 | 44.06× | 0 / 5 |
| gtecsfield/valid/Check | 5.86 | 291.90 | 49.79× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.50 | 321.70 | 42.88× | 0 / 8 |
| gtefield/invalid/Check | 5.71 | 283.50 | 49.65× | 0 / 8 |
| gtefield/valid/AllIssues | 6.81 | 172.00 | 25.26× | 0 / 4 |
| gtefield/valid/Check | 5.75 | 165.40 | 28.75× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.60 | 319.80 | 42.07× | 0 / 8 |
| gtfield/invalid/Check | 5.71 | 282.70 | 49.54× | 0 / 8 |
| gtfield/valid/AllIssues | 6.74 | 173.80 | 25.81× | 0 / 4 |
| gtfield/valid/Check | 5.79 | 167.50 | 28.93× | 0 / 4 |
| lt/invalid/AllIssues | 32.38 | 270.90 | 8.37× | 0 / 4 |
| lt/invalid/Check | 31.88 | 225.00 | 7.06× | 0 / 4 |
| lt/valid/AllIssues | 32.00 | 133.10 | 4.16× | 0 / 1 |
| lt/valid/Check | 31.81 | 127.10 | 4.00× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.46 | 554.80 | 74.37× | 0 / 14 |
| ltcsfield/invalid/Check | 5.71 | 434.20 | 76.06× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.53 | 290.20 | 44.41× | 0 / 5 |
| ltcsfield/valid/Check | 5.75 | 287.40 | 50.03× | 0 / 5 |
| lte/invalid/AllIssues | 32.14 | 276.00 | 8.59× | 0 / 4 |
| lte/invalid/Check | 31.93 | 230.40 | 7.22× | 0 / 4 |
| lte/valid/AllIssues | 32.34 | 135.60 | 4.19× | 0 / 1 |
| lte/valid/Check | 31.69 | 129.70 | 4.09× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.41 | 551.10 | 74.38× | 0 / 14 |
| ltecsfield/invalid/Check | 5.70 | 441.60 | 77.50× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.73 | 301.60 | 44.81× | 0 / 5 |
| ltecsfield/valid/Check | 5.89 | 293.10 | 49.73× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.46 | 316.40 | 42.41× | 0 / 8 |
| ltefield/invalid/Check | 5.74 | 288.90 | 50.36× | 0 / 8 |
| ltefield/valid/AllIssues | 6.74 | 172.00 | 25.52× | 0 / 4 |
| ltefield/valid/Check | 5.85 | 167.50 | 28.64× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.51 | 324.20 | 43.15× | 0 / 8 |
| ltfield/invalid/Check | 5.73 | 280.70 | 48.96× | 0 / 8 |
| ltfield/valid/AllIssues | 6.83 | 171.00 | 25.05× | 0 / 4 |
| ltfield/valid/Check | 5.87 | 168.30 | 28.66× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.50 | 400.30 | 53.39× | 0 / 8 |
| necsfield/invalid/Check | 5.74 | 322.50 | 56.17× | 0 / 7 |
| necsfield/valid/AllIssues | 6.69 | 288.90 | 43.17× | 0 / 5 |
| necsfield/valid/Check | 5.72 | 291.20 | 50.92× | 0 / 5 |
| nefield/invalid/AllIssues | 7.52 | 277.70 | 36.93× | 0 / 5 |
| nefield/invalid/Check | 5.70 | 229.60 | 40.29× | 0 / 5 |
| nefield/valid/AllIssues | 6.83 | 163.20 | 23.88× | 0 / 4 |
| nefield/valid/Check | 5.82 | 156.10 | 26.81× | 0 / 4 |
| required/invalid/AllIssues | 27.99 | 566.30 | 20.23× | 0 / 13 |
| required/invalid/Check | 26.10 | 466.30 | 17.87× | 0 / 11 |
| required/valid/AllIssues | 13.92 | 145.40 | 10.45× | 0 / 2 |
| required/valid/Check | 13.20 | 148.20 | 11.23× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.47× / — | 3.09× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.40× / 42.61× | 16.82× / 34.60× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.78× / 38.11× | 18.29× / 31.95× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.87× / 12.67× | 6.87× / 13.44× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.53× / 15.98× | 4.78× / 16.17× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.13× / 38.77× | 20.64× / 30.57× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.44× / 5.35× | 6.58× / 5.49× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.90× / 22.30× | 5.74× / 21.43× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.52× / 6.87× | 3.48× / 7.49× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.56× / 40.94× | 7.36× / 31.89× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.59× / 80.40× | 40.89× / 19.13× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.41× / 40.51× | 15.07× / 38.86× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.11× / 31.61× | 7.79× / 26.15× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.86× / 30.87× | 7.72× / 26.05× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.49× / 33.78× | 8.49× / 26.97× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.06× / — | 9.02× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 46.79× / 79.50× | 40.04× / 73.59× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 44.37× / 76.78× | 37.15× / 70.73× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 49.90× / 80.22× | 36.81× / 75.38× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.15× / 100.79× | 47.89× / 85.99× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.62× / 76.76× | 40.99× / 71.34× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.15× / 97.39× | 43.02× / 84.92× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.01× / 22.56× | 5.81× / 21.53× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.21× / 15.46× | 2.41× / 14.30× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.95× / 227.71× | 8.10× / 31.56× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.27× / 35.03× | 11.23× / 28.49× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.20× / 35.04× | 9.02× / 27.92× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.27× / 35.43× | 9.16× / 28.01× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.03× / 43.18× | 19.40× / 39.51× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.69× / 15.93× | 15.99× / 14.61× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.44× / 17.39× | 3.71× / 17.82× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.90× / 6.90× | 1.99× / 6.98× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.16× / 38.02× | 8.45× / 21.03× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.68× / 29.40× | 6.67× / 24.52× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.16× / 32.02× | 7.67× / 26.78× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.74× / 35.90× | 10.33× / 28.40× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.10× / 35.52× | 8.97× / 27.67× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.24× / 35.41× | 8.99× / 27.60× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.83× / 31.81× | 8.80× / 27.78× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.53× / 28.28× | 4.79× / 24.66× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.83× / 35.07× | 8.72× / 28.22× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.28× / — | 9.43× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.45× / 39.43× | 13.13× / 31.76× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.57× / 34.92× | 14.44× / 28.92× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.69× / 43.76× | 6.96× / 34.79× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.31× / — | 4.54× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.89× / 38.66× | 6.96× / 31.01× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.32× / 34.62× | 8.47× / 27.72× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.26× / 42.26× | 18.71× / 33.13× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 14.02× / 35.65× | 10.45× / 27.91× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.90× / 80.60× | 37.50× / 77.00× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.50× / 79.05× | 37.34× / 71.57× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.66× / 79.90× | 37.33× / 73.83× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.49× / 111.14× | 43.38× / 97.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.77× / 72.51× | 37.60× / 67.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.94× / 69.93× | 32.96× / 66.53× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.88× / 71.34× | 33.74× / 68.11× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.40× / 32.51× | 7.92× / 26.65× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.17× / 33.04× | 7.50× / 26.24× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.96× / 35.72× | 17.85× / 30.75× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.87× / 28.93× | 6.49× / 25.27× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.86× / 22.59× | 10.95× / 22.38× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.10× / 22.50× | 11.15× / 22.48× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.80%** of runtime statements. The union with the new upstream and core tests covers **97.80%** (0 additional statements out of 771). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 78.35 | 8.26× | 0 | False |
| Maps/required/invalid/AllIssues | 53.69 | 10.08× | 0 | False |
| Maps/gt/invalid/AllIssues | 44.16 | 12.34× | 0 | False |
| Rules/email/valid/AllIssues | 42.82 | 15.07× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 41.97 | 4.78× | 0 | False |
| Rules/gt/invalid/AllIssues | 41.70 | 31.56× | 0 | False |
| Maps/unique/invalid/AllIssues | 39.88 | 10.30× | 0 | False |
| Rules/ipv6/valid/AllIssues | 39.64 | 1.99× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 91.04 | 18.13× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 84.56 | 13.13× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 81.69 | 11.58× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 68.96 | 8.40× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.63 | 11.83× | 0 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.35 | 13.14× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.25 | 14.23× | 0 | False |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.04 | 10.36× | 0 | False |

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
  --milestone 'Cached map key issue paths' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Fixed-key singleton map traversal' docs/upstream-three-map-values-cases-2026-10-12.json \
  --milestone 'Displaced map issue paths' docs/upstream-three-map-values-cases-2026-10-12.json \
  --current-label 'Nested map path pairs' \
  --date 2026-10-13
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
