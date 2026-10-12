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
| dive/invalid | 21.29 | 533.00 | 25.04× | 1 / 19 |
| dive/valid | 2.83 | 353.50 | 124.91× | 0 / 11 |
| empty | 1.95 | 32.92 | 16.89× | 0 / 0 |
| integer_bounds/high | 2.36 | 278.00 | 117.95× | 0 / 8 |
| integer_bounds/low | 2.50 | 252.60 | 100.88× | 0 / 8 |
| integer_bounds/valid | 1.99 | 96.74 | 48.64× | 0 / 1 |
| length/invalid | 3.73 | 263.60 | 70.77× | 0 / 8 |
| length/valid | 5.06 | 85.43 | 16.87× | 0 / 1 |
| multiple_rules/valid | 5.37 | 147.50 | 27.46× | 0 / 1 |
| nested/invalid | 3.85 | 732.90 | 190.61× | 0 / 21 |
| nested/nil | 2.47 | 209.00 | 84.75× | 0 / 6 |
| nested/valid | 2.31 | 319.20 | 138.00× | 0 / 8 |
| required_pointers/nil | 3.63 | 536.40 | 147.73× | 0 / 16 |
| required_pointers/zero | 2.05 | 208.80 | 102.00× | 0 / 6 |
| required_slice/nil | 2.46 | 261.90 | 106.29× | 0 / 8 |
| required_slice/valid | 1.90 | 84.17 | 44.39× | 0 / 1 |
| required_values/invalid | 3.69 | 674.80 | 182.92× | 0 / 22 |
| required_values/valid | 2.04 | 159.40 | 77.98× | 0 / 3 |
| siblings/invalid | 2.49 | 339.10 | 136.08× | 0 / 11 |
| siblings/valid | 1.90 | 166.00 | 87.55× | 0 / 4 |
| slice_bounds/empty | 2.33 | 271.80 | 116.50× | 0 / 8 |
| slice_bounds/long | 2.33 | 290.00 | 124.25× | 0 / 8 |
| slice_bounds/valid | 1.96 | 109.70 | 55.94× | 0 / 1 |
| string_bounds/empty | 3.50 | 265.70 | 75.87× | 0 / 8 |
| string_bounds/long | 6.63 | 292.50 | 44.09× | 0 / 8 |
| string_bounds/valid | 4.89 | 105.70 | 21.61× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.62 | 453.00 | 68.44× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.57 | 276.80 | 60.62× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.25 | 139.40 | 26.58× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.46 | 138.80 | 31.10× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 54.64 | 2557.00 | 46.80× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.15 | 1661.00 | 322.40× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.33 | 799.00 | 30.35× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.66 | 557.40 | 119.51× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.56 | 355.10 | 54.15× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.55 | 213.00 | 46.81× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.63 | 70.20 | 12.48× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.55 | 64.79 | 14.25× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.82 | 376.60 | 48.15× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.59 | 235.60 | 42.12× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.19 | 97.59 | 13.57× | 0 / 1 |
| TestChangeTag/valid/Check | 5.71 | 92.68 | 16.24× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.10 | 441.90 | 17.61× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.42 | 295.50 | 12.10× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.45 | 159.20 | 9.68× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.65 | 152.90 | 10.44× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.87 | 414.50 | 52.66× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.67 | 277.70 | 41.63× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.43 | 141.50 | 19.05× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.70 | 135.60 | 20.24× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.48 | 693.00 | 92.61× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.54 | 513.80 | 92.68× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.81 | 372.70 | 54.74× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.70 | 368.60 | 64.62× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.29 | 672.00 | 92.14× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.81 | 508.30 | 87.46× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.56 | 369.60 | 56.35× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.70 | 368.50 | 64.63× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.18 | 1225.00 | 149.83× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.64 | 744.50 | 160.59× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.19 | 64.69 | 12.46× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.43 | 59.32 | 13.38× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.88 | 110.60 | 18.79× | 0 / 1 |
| TestDurationType/valid/Check | 4.63 | 104.80 | 22.61× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.68 | 421.70 | 63.17× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.86 | 270.70 | 55.72× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.65 | 141.50 | 25.05× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.87 | 133.60 | 27.45× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.49 | 414.10 | 63.85× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.69 | 273.30 | 58.22× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.70 | 139.30 | 24.44× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.77 | 134.10 | 28.11× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.75 | 633.40 | 93.88× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.77 | 482.40 | 101.07× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.86 | 296.20 | 50.58× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.78 | 292.80 | 61.32× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.67 | 561.20 | 84.09× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.67 | 411.70 | 88.12× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.76 | 258.20 | 44.79× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.71 | 249.40 | 52.91× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.02 | 3176.00 | 316.97× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.56 | 2942.00 | 645.03× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.21 | 1928.00 | 310.27× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.59 | 1967.00 | 428.07× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.41 | 4055.00 | 389.53× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.50 | 3698.00 | 821.05× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.18 | 1976.00 | 319.79× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.72 | 1969.00 | 416.72× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.63 | 3233.00 | 304.14× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.66 | 2970.00 | 637.20× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.21 | 1726.00 | 277.76× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.62 | 1756.00 | 380.25× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.04 | 4091.00 | 370.56× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.53 | 3893.00 | 860.14× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.15 | 1900.00 | 308.89× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.71 | 1895.00 | 402.76× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.79 | 445.60 | 25.05× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.16 | 300.40 | 21.21× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.63 | 159.50 | 6.48× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.16 | 153.40 | 6.35× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.21 | 426.90 | 51.98× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.42 | 274.50 | 42.74× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.75 | 144.10 | 18.59× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.49 | 137.80 | 21.25× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.58 | 346.70 | 52.71× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.47 | 186.50 | 41.69× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.57 | 89.41 | 16.04× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.57 | 78.21 | 17.13× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.05 | 575.20 | 33.74× | 0 / 16 |
| TestGtField/invalid/Check | 15.23 | 411.80 | 27.04× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.51 | 256.80 | 15.55× | 0 / 4 |
| TestGtField/valid/Check | 15.10 | 248.70 | 16.47× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.65 | 562.60 | 28.63× | 0 / 16 |
| TestGteField/invalid/Check | 17.67 | 415.60 | 23.52× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.73 | 239.00 | 16.23× | 0 / 4 |
| TestGteField/valid/Check | 13.35 | 236.80 | 17.74× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 46.35 | 3901.00 | 84.16× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.90 | 2371.00 | 484.08× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.23 | 132.70 | 25.37× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.41 | 127.50 | 28.91× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.95 | 512.50 | 73.72× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.01 | 358.70 | 71.53× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.11 | 205.80 | 33.70× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.03 | 197.00 | 39.16× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.77 | 380.90 | 56.25× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.71 | 230.20 | 48.90× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.80 | 92.51 | 15.94× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.66 | 85.51 | 18.37× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.91 | 418.00 | 30.05× | 0 / 12 |
| TestIsGt/invalid/Check | 12.48 | 260.20 | 20.85× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.24 | 117.10 | 8.84× | 0 / 1 |
| TestIsGt/valid/Check | 12.45 | 111.70 | 8.97× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.78 | 415.30 | 23.36× | 0 / 12 |
| TestIsGte/invalid/Check | 16.81 | 273.30 | 16.26× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.60 | 115.80 | 9.98× | 0 / 1 |
| TestIsGte/valid/Check | 10.66 | 109.60 | 10.28× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.17 | 430.70 | 30.40× | 0 / 12 |
| TestIsLt/invalid/Check | 12.53 | 265.90 | 21.22× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.46 | 120.60 | 8.96× | 0 / 1 |
| TestIsLt/valid/Check | 12.46 | 116.10 | 9.32× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.14 | 422.10 | 23.27× | 0 / 12 |
| TestIsLte/invalid/Check | 16.80 | 275.20 | 16.38× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.55 | 120.60 | 10.44× | 0 / 1 |
| TestIsLte/valid/Check | 10.50 | 116.00 | 11.05× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.08 | 505.00 | 71.32× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.21 | 360.90 | 69.22× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.99 | 191.80 | 32.01× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.95 | 190.10 | 38.37× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.52 | 388.40 | 59.55× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.52 | 229.20 | 50.73× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.68 | 93.70 | 16.51× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.63 | 93.56 | 20.22× | 0 / 1 |
| TestKeys/invalid/AllIssues | 88.89 | 1622.00 | 18.25× | 0 / 38 |
| TestKeys/invalid/Check | 5.48 | 1511.00 | 275.93× | 0 / 37 |
| TestKeys/valid/AllIssues | 14.83 | 963.30 | 64.96× | 0 / 22 |
| TestKeys/valid/Check | 12.40 | 952.90 | 76.85× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.73 | 386.00 | 57.36× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.62 | 226.70 | 49.07× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.86 | 91.01 | 15.53× | 0 / 1 |
| TestLenValidation/valid/Check | 4.67 | 84.31 | 18.05× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.65 | 340.00 | 60.19× | 0 / 8 |
| TestLookup/valid/Check | 4.70 | 346.50 | 73.72× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.03 | 573.60 | 33.68× | 0 / 16 |
| TestLtField/invalid/Check | 9.54 | 403.50 | 42.30× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.54 | 260.80 | 15.77× | 0 / 4 |
| TestLtField/valid/Check | 15.17 | 252.40 | 16.64× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.52 | 570.00 | 29.20× | 0 / 16 |
| TestLteField/invalid/Check | 10.84 | 421.60 | 38.89× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.65 | 248.70 | 16.98× | 0 / 4 |
| TestLteField/valid/Check | 13.63 | 237.40 | 17.42× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 81.56 | 931.70 | 11.42× | 0 / 21 |
| TestMapDiveValidation/invalid/Check | 32.09 | 889.60 | 27.72× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.02 | 867.30 | 19.70× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.64 | 865.30 | 23.62× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.03 | 314.80 | 9.53× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.95 | 311.30 | 9.45× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 42.16 | 508.70 | 12.07× | 0 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.71 | 463.20 | 15.59× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.96 | 327.80 | 10.26× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.14 | 319.20 | 9.93× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.69 | 96.98 | 12.61× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.72 | 91.65 | 11.87× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.47 | 780.20 | 11.74× | 0 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.37 | 732.20 | 24.93× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 57.16 | 602.10 | 10.53× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.44 | 600.50 | 10.28× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 40.43 | 468.70 | 11.59× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.31 | 422.10 | 15.46× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.47 | 299.50 | 8.95× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 32.18 | 292.90 | 9.10× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 43.64 | 586.70 | 13.44× | 0 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.79 | 544.00 | 18.90× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.03 | 345.30 | 9.58× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.63 | 343.80 | 9.39× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 30.79 | 263.70 | 8.56× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.11 | 260.70 | 8.66× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 43.63 | 491.90 | 11.27× | 0 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.51 | 436.80 | 15.32× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.94 | 310.90 | 9.16× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.99 | 311.20 | 9.73× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 45.76 | 530.20 | 11.59× | 0 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.13 | 489.10 | 16.79× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.58 | 583.50 | 8.63× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.32 | 526.90 | 16.30× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.06 | 380.70 | 11.18× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.61 | 370.10 | 11.01× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 47.75 | 816.10 | 17.09× | 0 / 18 |
| TestMapStructNamespace/invalid/Check | 29.82 | 772.90 | 25.92× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 42.33 | 544.10 | 12.85× | 0 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.00 | 494.50 | 18.31× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.38 | 826.20 | 13.91× | 0 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 36.05 | 783.70 | 21.74× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 42.17 | 563.80 | 13.37× | 0 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.88 | 510.90 | 17.69× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.53 | 402.70 | 61.64× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.58 | 240.40 | 52.43× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.84 | 104.70 | 17.94× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.69 | 102.30 | 21.83× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.78 | 418.40 | 61.71× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.74 | 253.50 | 53.51× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.88 | 120.70 | 20.52× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.67 | 115.20 | 24.65× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.56 | 391.30 | 59.66× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.61 | 230.40 | 50.01× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.78 | 98.78 | 17.09× | 0 / 1 |
| TestMinValidation/valid/Check | 4.71 | 94.42 | 20.05× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.86 | 1052.00 | 34.09× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.76 | 643.30 | 135.03× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.54 | 474.00 | 72.53× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.85 | 465.90 | 96.04× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.76 | 528.20 | 78.09× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.84 | 378.30 | 78.21× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.90 | 274.50 | 46.49× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.79 | 267.40 | 55.85× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.62 | 336.20 | 50.78× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.54 | 187.90 | 41.42× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.55 | 117.90 | 21.24× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.61 | 113.10 | 24.53× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.09 | 477.30 | 52.51× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.04 | 321.10 | 45.64× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.97 | 155.20 | 8.18× | 0 / 1 |
| TestOmitZero/valid/Check | 18.23 | 148.90 | 8.17× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.67 | 283.70 | 42.51× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.74 | 231.60 | 48.89× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.86 | 75.15 | 12.82× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.78 | 69.26 | 14.49× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.80 | 403.60 | 59.36× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.68 | 258.50 | 55.21× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.83 | 110.00 | 18.88× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.72 | 107.80 | 22.81× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.74 | 421.70 | 62.53× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.81 | 278.60 | 57.88× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.60 | 57.38 | 10.25× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.51 | 50.33 | 11.15× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.64 | 118.60 | 21.04× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.60 | 113.50 | 24.66× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.78 | 685.30 | 101.15× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.71 | 520.50 | 110.58× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.67 | 496.60 | 74.42× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.57 | 459.20 | 100.48× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.92 | 314.70 | 53.12× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.81 | 302.90 | 62.97× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.74 | 355.20 | 52.72× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.66 | 223.70 | 48.04× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.79 | 85.98 | 14.84× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.67 | 82.54 | 17.68× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.85 | 727.40 | 106.22× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.78 | 544.70 | 114.00× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.94 | 255.50 | 43.01× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.89 | 248.60 | 50.79× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.44 | 2006.00 | 311.59× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.28 | 2030.00 | 384.62× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.67 | 1751.00 | 202.05× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.44 | 1563.00 | 287.26× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.17 | 699.70 | 97.60× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.96 | 699.00 | 117.20× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.85 | 304.00 | 51.95× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.73 | 310.70 | 65.66× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.83 | 309.00 | 52.97× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.74 | 304.40 | 64.22× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.58 | 609.40 | 92.54× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.80 | 447.70 | 93.25× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.53 | 427.60 | 65.46× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.76 | 281.10 | 59.01× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.61 | 140.40 | 25.04× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.59 | 135.20 | 29.47× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.49 | 424.10 | 65.38× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.62 | 278.80 | 60.33× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.64 | 142.80 | 25.33× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.80 | 135.90 | 28.29× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.52 | 2073.00 | 217.71× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.63 | 1178.00 | 254.37× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.32 | 361.90 | 57.26× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.89 | 361.10 | 73.80× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.80 | 3283.00 | 278.22× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.62 | 1812.00 | 392.04× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.33 | 461.60 | 72.98× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.73 | 461.30 | 97.44× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.26 | 2141.00 | 231.13× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.59 | 1249.00 | 271.82× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.17 | 352.20 | 57.06× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.81 | 353.70 | 73.58× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 86.90 | 1114.00 | 12.82× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.25 | 1068.00 | 19.69× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.54 | 900.10 | 13.53× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.73 | 892.60 | 13.58× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.57 | 369.80 | 56.29× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.64 | 232.40 | 50.13× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.72 | 377.40 | 48.87× | 0 / 12 |
| TestTranslations/invalid/Check | 5.56 | 235.90 | 42.43× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.83 | 472.60 | 69.25× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.69 | 261.60 | 55.73× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.91 | 197.60 | 33.46× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.80 | 194.80 | 40.61× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.66 | 190.70 | 28.62× | 0 / 3 |
| eq/invalid/Check | 4.72 | 166.00 | 35.18× | 0 / 3 |
| eq/valid/AllIssues | 5.78 | 53.71 | 9.29× | 0 / 0 |
| eq/valid/Check | 4.68 | 48.64 | 10.38× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.67 | 188.30 | 28.25× | 0 / 3 |
| eqfield/invalid/Check | 4.66 | 167.20 | 35.91× | 0 / 3 |
| eqfield/valid/AllIssues | 5.80 | 51.72 | 8.92× | 0 / 0 |
| eqfield/valid/Check | 4.71 | 46.44 | 9.87× | 0 / 0 |
| gt/invalid/AllIssues | 6.77 | 188.60 | 27.85× | 0 / 3 |
| gt/invalid/Check | 4.71 | 169.10 | 35.86× | 0 / 3 |
| gt/valid/AllIssues | 5.81 | 54.36 | 9.36× | 0 / 0 |
| gt/valid/Check | 4.74 | 49.35 | 10.41× | 0 / 0 |
| gte/invalid/AllIssues | 6.68 | 189.40 | 28.37× | 0 / 3 |
| gte/invalid/Check | 4.69 | 166.70 | 35.53× | 0 / 3 |
| gte/valid/AllIssues | 5.84 | 71.37 | 12.21× | 0 / 0 |
| gte/valid/Check | 4.65 | 65.85 | 14.17× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.55 | 184.10 | 28.12× | 0 / 3 |
| gtefield/invalid/Check | 4.60 | 164.40 | 35.71× | 0 / 3 |
| gtefield/valid/AllIssues | 5.76 | 51.19 | 8.89× | 0 / 0 |
| gtefield/valid/Check | 4.69 | 46.09 | 9.82× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.66 | 185.10 | 27.78× | 0 / 3 |
| gtfield/invalid/Check | 4.68 | 168.80 | 36.08× | 0 / 3 |
| gtfield/valid/AllIssues | 5.75 | 50.79 | 8.83× | 0 / 0 |
| gtfield/valid/Check | 4.64 | 45.27 | 9.76× | 0 / 0 |
| len/invalid/AllIssues | 6.66 | 188.90 | 28.36× | 0 / 3 |
| len/invalid/Check | 4.67 | 164.50 | 35.24× | 0 / 3 |
| len/valid/AllIssues | 5.77 | 53.59 | 9.29× | 0 / 0 |
| len/valid/Check | 4.66 | 48.54 | 10.42× | 0 / 0 |
| lt/invalid/AllIssues | 6.78 | 193.00 | 28.49× | 0 / 3 |
| lt/invalid/Check | 4.64 | 174.80 | 37.64× | 0 / 3 |
| lt/valid/AllIssues | 5.80 | 63.45 | 10.95× | 0 / 0 |
| lt/valid/Check | 4.67 | 58.22 | 12.47× | 0 / 0 |
| lte/invalid/AllIssues | 6.74 | 195.60 | 29.02× | 0 / 3 |
| lte/invalid/Check | 4.64 | 176.00 | 37.96× | 0 / 3 |
| lte/valid/AllIssues | 5.78 | 63.45 | 10.97× | 0 / 0 |
| lte/valid/Check | 4.69 | 58.33 | 12.44× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.64 | 187.90 | 28.32× | 0 / 3 |
| ltefield/invalid/Check | 4.65 | 167.20 | 35.97× | 0 / 3 |
| ltefield/valid/AllIssues | 5.77 | 50.78 | 8.80× | 0 / 0 |
| ltefield/valid/Check | 4.69 | 45.99 | 9.80× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.62 | 186.20 | 28.14× | 0 / 3 |
| ltfield/invalid/Check | 4.66 | 166.90 | 35.79× | 0 / 3 |
| ltfield/valid/AllIssues | 5.85 | 50.92 | 8.71× | 0 / 0 |
| ltfield/valid/Check | 4.67 | 45.49 | 9.75× | 0 / 0 |
| max/invalid/AllIssues | 6.74 | 202.20 | 30.00× | 0 / 3 |
| max/invalid/Check | 4.68 | 176.80 | 37.81× | 0 / 3 |
| max/valid/AllIssues | 5.69 | 64.01 | 11.25× | 0 / 0 |
| max/valid/Check | 4.67 | 59.41 | 12.73× | 0 / 0 |
| min/invalid/AllIssues | 6.74 | 197.30 | 29.29× | 0 / 3 |
| min/invalid/Check | 4.64 | 177.20 | 38.20× | 0 / 3 |
| min/valid/AllIssues | 6.40 | 66.72 | 10.43× | 0 / 0 |
| min/valid/Check | 4.61 | 61.91 | 13.44× | 0 / 0 |
| ne/invalid/AllIssues | 6.73 | 187.30 | 27.82× | 0 / 3 |
| ne/invalid/Check | 4.71 | 168.20 | 35.71× | 0 / 3 |
| ne/valid/AllIssues | 5.81 | 53.98 | 9.29× | 0 / 0 |
| ne/valid/Check | 4.68 | 49.32 | 10.53× | 0 / 0 |
| nefield/invalid/AllIssues | 6.62 | 188.60 | 28.47× | 0 / 3 |
| nefield/invalid/Check | 4.64 | 166.60 | 35.89× | 0 / 3 |
| nefield/valid/AllIssues | 5.83 | 51.06 | 8.76× | 0 / 0 |
| nefield/valid/Check | 4.68 | 46.48 | 9.94× | 0 / 0 |
| omitempty/valid/AllIssues | 5.79 | 45.16 | 7.81× | 0 / 0 |
| omitempty/valid/Check | 4.64 | 40.30 | 8.68× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.74 | 502.00 | 74.54× | 0 / 12 |
| excluded_if/invalid/Check | 4.85 | 382.10 | 78.83× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.92 | 238.70 | 40.31× | 0 / 3 |
| excluded_if/valid/Check | 4.80 | 227.30 | 47.30× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.75 | 486.70 | 72.13× | 0 / 12 |
| excluded_unless/invalid/Check | 4.76 | 366.70 | 77.04× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.85 | 216.20 | 36.98× | 0 / 3 |
| excluded_unless/valid/Check | 4.79 | 210.50 | 43.96× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.67 | 501.50 | 75.22× | 0 / 12 |
| excluded_with/invalid/Check | 4.71 | 391.30 | 83.17× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.84 | 229.70 | 39.31× | 0 / 3 |
| excluded_with/valid/Check | 4.78 | 226.70 | 47.42× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.78 | 601.20 | 88.63× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.74 | 480.80 | 101.37× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.79 | 281.50 | 48.63× | 0 / 4 |
| excluded_with_all/valid/Check | 4.76 | 283.80 | 59.63× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.73 | 479.90 | 71.34× | 0 / 12 |
| excluded_without/invalid/Check | 4.74 | 369.80 | 77.97× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.80 | 238.20 | 41.04× | 0 / 3 |
| excluded_without/valid/Check | 4.71 | 233.80 | 49.62× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.67 | 571.90 | 85.68× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.75 | 446.70 | 93.96× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.83 | 250.80 | 43.06× | 0 / 3 |
| excluded_without_all/valid/Check | 4.70 | 249.70 | 53.17× | 0 / 3 |
| required_if/invalid/AllIssues | 6.78 | 520.00 | 76.73× | 0 / 12 |
| required_if/invalid/Check | 4.87 | 403.40 | 82.85× | 0 / 9 |
| required_if/valid/AllIssues | 5.82 | 217.50 | 37.35× | 0 / 2 |
| required_if/valid/Check | 4.71 | 214.40 | 45.47× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.71 | 482.60 | 71.97× | 0 / 12 |
| required_unless/invalid/Check | 4.76 | 370.60 | 77.89× | 0 / 9 |
| required_unless/valid/AllIssues | 5.83 | 214.90 | 36.87× | 0 / 3 |
| required_unless/valid/Check | 4.76 | 208.30 | 43.73× | 0 / 3 |
| required_with/invalid/AllIssues | 6.74 | 496.50 | 73.63× | 0 / 12 |
| required_with/invalid/Check | 4.68 | 368.00 | 78.65× | 0 / 9 |
| required_with/valid/AllIssues | 5.81 | 217.50 | 37.43× | 0 / 3 |
| required_with/valid/Check | 4.69 | 215.30 | 45.90× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.70 | 659.60 | 98.52× | 0 / 15 |
| required_with_all/invalid/Check | 4.86 | 545.00 | 112.21× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.87 | 254.20 | 43.34× | 0 / 3 |
| required_with_all/valid/Check | 4.71 | 250.80 | 53.19× | 0 / 3 |
| required_without/invalid/AllIssues | 6.91 | 472.80 | 68.43× | 0 / 11 |
| required_without/invalid/Check | 4.91 | 349.10 | 71.10× | 0 / 8 |
| required_without/valid/AllIssues | 6.10 | 225.90 | 37.04× | 0 / 3 |
| required_without/valid/Check | 4.96 | 224.90 | 45.34× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.61 | 442.60 | 66.96× | 0 / 12 |
| required_without_all/invalid/Check | 4.65 | 327.60 | 70.42× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.82 | 197.70 | 33.95× | 0 / 4 |
| required_without_all/valid/Check | 4.68 | 190.80 | 40.73× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.61 | 460.70 | 69.75× | 0 / 11 |
| skip_unless/invalid/Check | 4.70 | 339.80 | 72.24× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.82 | 200.90 | 34.55× | 0 / 2 |
| skip_unless/valid/Check | 4.69 | 196.60 | 41.95× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 79.10 | 640.20 | 8.09× | 0 / 14 |
| dive/invalid/Check | 32.73 | 581.80 | 17.78× | 0 / 13 |
| dive/valid/AllIssues | 37.51 | 362.70 | 9.67× | 0 / 7 |
| dive/valid/Check | 35.91 | 362.90 | 10.11× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.52 | 343.90 | 52.75× | 0 / 8 |
| excluded_with/invalid/Check | 4.64 | 296.60 | 63.88× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.82 | 172.30 | 29.58× | 0 / 2 |
| excluded_with/valid/Check | 4.66 | 171.00 | 36.72× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.67 | 449.10 | 67.34× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.57 | 409.00 | 89.46× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.83 | 229.10 | 39.33× | 0 / 3 |
| excluded_with_all/valid/Check | 4.72 | 225.50 | 47.81× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.62 | 335.20 | 50.60× | 0 / 8 |
| excluded_without/invalid/Check | 4.64 | 294.50 | 63.43× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.85 | 167.10 | 28.58× | 0 / 2 |
| excluded_without/valid/Check | 4.68 | 159.40 | 34.08× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.60 | 447.30 | 67.79× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.49 | 400.70 | 89.32× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.83 | 180.50 | 30.97× | 0 / 2 |
| excluded_without_all/valid/Check | 4.67 | 177.50 | 38.05× | 0 / 2 |
| gt/invalid/AllIssues | 44.43 | 560.60 | 12.62× | 0 / 12 |
| gt/invalid/Check | 10.36 | 489.80 | 47.28× | 0 / 11 |
| gt/valid/AllIssues | 8.26 | 166.80 | 20.18× | 0 / 2 |
| gt/valid/Check | 6.69 | 160.30 | 23.96× | 0 / 2 |
| gte/invalid/AllIssues | 6.55 | 210.70 | 32.17× | 0 / 4 |
| gte/invalid/Check | 4.61 | 161.30 | 34.97× | 0 / 3 |
| gte/valid/AllIssues | 5.60 | 48.90 | 8.74× | 0 / 0 |
| gte/valid/Check | 4.62 | 43.79 | 9.48× | 0 / 0 |
| len/invalid/AllIssues | 30.60 | 406.40 | 13.28× | 0 / 9 |
| len/invalid/Check | 13.65 | 362.40 | 26.55× | 0 / 8 |
| len/valid/AllIssues | 5.79 | 49.95 | 8.63× | 0 / 0 |
| len/valid/Check | 4.73 | 44.74 | 9.46× | 0 / 0 |
| lt/invalid/AllIssues | 6.54 | 202.50 | 30.97× | 0 / 4 |
| lt/invalid/Check | 4.67 | 159.10 | 34.05× | 0 / 3 |
| lte/invalid/AllIssues | 6.55 | 206.70 | 31.55× | 0 / 4 |
| lte/invalid/Check | 4.65 | 156.50 | 33.66× | 0 / 3 |
| min/invalid/AllIssues | 6.61 | 212.60 | 32.16× | 0 / 4 |
| min/invalid/Check | 4.75 | 160.40 | 33.76× | 0 / 3 |
| min/valid/AllIssues | 5.76 | 49.00 | 8.50× | 0 / 0 |
| min/valid/Check | 4.74 | 44.21 | 9.33× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.68 | 221.10 | 33.08× | 0 / 4 |
| omitempty/invalid/Check | 4.77 | 176.50 | 37.03× | 0 / 3 |
| omitempty/valid/AllIssues | 5.78 | 47.20 | 8.16× | 0 / 0 |
| omitempty/valid/Check | 4.70 | 42.17 | 8.98× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.38 | 224.90 | 35.26× | 0 / 4 |
| omitzero/invalid/Check | 4.57 | 175.10 | 38.31× | 0 / 3 |
| omitzero/valid/AllIssues | 5.76 | 46.07 | 7.99× | 0 / 0 |
| omitzero/valid/Check | 4.81 | 40.04 | 8.32× | 0 / 0 |
| required/invalid/AllIssues | 53.48 | 552.10 | 10.32× | 0 / 12 |
| required/invalid/Check | 23.14 | 499.40 | 21.58× | 0 / 11 |
| required/valid/AllIssues | 5.80 | 43.01 | 7.42× | 0 / 0 |
| required/valid/Check | 4.67 | 37.54 | 8.04× | 0 / 0 |
| required_if/invalid/AllIssues | 6.74 | 362.80 | 53.83× | 0 / 8 |
| required_if/invalid/Check | 4.70 | 325.30 | 69.26× | 0 / 7 |
| required_if/valid/AllIssues | 6.68 | 191.70 | 28.69× | 0 / 2 |
| required_if/valid/Check | 4.66 | 188.30 | 40.43× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.39 | 316.10 | 49.48× | 0 / 7 |
| required_unless/invalid/Check | 4.55 | 269.70 | 59.33× | 0 / 6 |
| required_unless/valid/AllIssues | 5.80 | 177.80 | 30.63× | 0 / 2 |
| required_unless/valid/Check | 4.73 | 178.00 | 37.62× | 0 / 2 |
| required_with/invalid/AllIssues | 6.45 | 360.10 | 55.84× | 0 / 9 |
| required_with/invalid/Check | 4.58 | 314.60 | 68.73× | 0 / 8 |
| required_with/valid/AllIssues | 5.81 | 181.50 | 31.22× | 0 / 2 |
| required_with/valid/Check | 4.67 | 177.70 | 38.01× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.41 | 362.80 | 56.61× | 0 / 9 |
| required_with_all/invalid/Check | 4.60 | 312.20 | 67.87× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.86 | 180.30 | 30.78× | 0 / 2 |
| required_with_all/valid/Check | 4.66 | 176.40 | 37.89× | 0 / 2 |
| required_without/valid/AllIssues | 5.78 | 174.30 | 30.18× | 0 / 2 |
| required_without/valid/Check | 4.65 | 171.20 | 36.83× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.90 | 194.90 | 33.02× | 0 / 2 |
| required_without_all/valid/Check | 4.66 | 187.10 | 40.12× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.61 | 362.50 | 54.84× | 0 / 9 |
| skip_unless/invalid/Check | 4.58 | 313.20 | 68.44× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.83 | 169.00 | 28.97× | 0 / 1 |
| skip_unless/valid/Check | 4.70 | 165.00 | 35.08× | 0 / 1 |
| unique/invalid/AllIssues | 39.79 | 411.30 | 10.34× | 0 / 8 |
| unique/invalid/Check | 37.72 | 347.80 | 9.22× | 0 / 7 |
| unique/valid/AllIssues | 36.12 | 249.50 | 6.91× | 0 / 4 |
| unique/valid/Check | 35.02 | 249.00 | 7.11× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.40 | 553.90 | 74.85× | 0 / 14 |
| eqcsfield/invalid/Check | 5.58 | 432.80 | 77.52× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.80 | 197.50 | 29.02× | 0 / 2 |
| eqcsfield/valid/Check | 5.74 | 195.40 | 34.05× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.52 | 327.70 | 43.58× | 0 / 8 |
| eqfield/invalid/Check | 5.68 | 290.50 | 51.15× | 0 / 8 |
| eqfield/valid/AllIssues | 6.66 | 135.90 | 20.42× | 0 / 2 |
| eqfield/valid/Check | 5.77 | 133.20 | 23.10× | 0 / 2 |
| gt/invalid/AllIssues | 35.09 | 956.10 | 27.25× | 0 / 31 |
| gt/invalid/Check | 17.19 | 856.20 | 49.81× | 0 / 28 |
| gt/valid/AllIssues | 27.03 | 119.60 | 4.42× | 0 / 1 |
| gt/valid/Check | 25.35 | 112.00 | 4.42× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.37 | 547.80 | 74.36× | 0 / 14 |
| gtcsfield/invalid/Check | 5.58 | 433.70 | 77.79× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.54 | 294.50 | 45.05× | 0 / 5 |
| gtcsfield/valid/Check | 5.62 | 285.90 | 50.92× | 0 / 5 |
| gte/invalid/AllIssues | 31.81 | 269.50 | 8.47× | 0 / 4 |
| gte/invalid/Check | 31.60 | 228.50 | 7.23× | 0 / 4 |
| gte/valid/AllIssues | 32.13 | 134.70 | 4.19× | 0 / 1 |
| gte/valid/Check | 31.54 | 128.50 | 4.07× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.41 | 551.40 | 74.43× | 0 / 14 |
| gtecsfield/invalid/Check | 5.70 | 433.90 | 76.08× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.75 | 296.90 | 44.02× | 0 / 5 |
| gtecsfield/valid/Check | 5.80 | 295.70 | 51.01× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.47 | 326.10 | 43.65× | 0 / 8 |
| gtefield/invalid/Check | 5.76 | 283.70 | 49.21× | 0 / 8 |
| gtefield/valid/AllIssues | 6.87 | 170.70 | 24.86× | 0 / 4 |
| gtefield/valid/Check | 5.72 | 169.60 | 29.64× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.49 | 326.40 | 43.55× | 0 / 8 |
| gtfield/invalid/Check | 5.73 | 290.50 | 50.69× | 0 / 8 |
| gtfield/valid/AllIssues | 6.87 | 174.60 | 25.42× | 0 / 4 |
| gtfield/valid/Check | 5.70 | 169.40 | 29.72× | 0 / 4 |
| lt/invalid/AllIssues | 31.66 | 262.70 | 8.30× | 0 / 4 |
| lt/invalid/Check | 31.47 | 226.10 | 7.18× | 0 / 4 |
| lt/valid/AllIssues | 31.90 | 132.00 | 4.14× | 0 / 1 |
| lt/valid/Check | 31.32 | 126.40 | 4.04× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.38 | 549.60 | 74.44× | 0 / 14 |
| ltcsfield/invalid/Check | 5.56 | 431.40 | 77.58× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.61 | 290.80 | 44.01× | 0 / 5 |
| ltcsfield/valid/Check | 5.58 | 286.40 | 51.34× | 0 / 5 |
| lte/invalid/AllIssues | 31.75 | 267.10 | 8.41× | 0 / 4 |
| lte/invalid/Check | 31.27 | 227.40 | 7.27× | 0 / 4 |
| lte/valid/AllIssues | 31.94 | 136.20 | 4.26× | 0 / 1 |
| lte/valid/Check | 31.57 | 131.10 | 4.15× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.37 | 572.40 | 77.62× | 0 / 14 |
| ltecsfield/invalid/Check | 5.60 | 447.80 | 79.95× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.71 | 300.90 | 44.84× | 0 / 5 |
| ltecsfield/valid/Check | 5.88 | 295.30 | 50.21× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.57 | 346.40 | 45.74× | 0 / 8 |
| ltefield/invalid/Check | 5.81 | 282.20 | 48.58× | 0 / 8 |
| ltefield/valid/AllIssues | 6.82 | 172.40 | 25.28× | 0 / 4 |
| ltefield/valid/Check | 5.80 | 167.70 | 28.89× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.60 | 330.50 | 43.49× | 0 / 8 |
| ltfield/invalid/Check | 5.78 | 294.20 | 50.87× | 0 / 8 |
| ltfield/valid/AllIssues | 6.78 | 176.10 | 25.98× | 0 / 4 |
| ltfield/valid/Check | 5.89 | 171.60 | 29.13× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.50 | 404.70 | 53.94× | 0 / 8 |
| necsfield/invalid/Check | 5.72 | 317.50 | 55.48× | 0 / 7 |
| necsfield/valid/AllIssues | 6.72 | 293.60 | 43.66× | 0 / 5 |
| necsfield/valid/Check | 5.65 | 291.00 | 51.48× | 0 / 5 |
| nefield/invalid/AllIssues | 7.57 | 269.50 | 35.61× | 0 / 5 |
| nefield/invalid/Check | 5.76 | 230.30 | 39.98× | 0 / 5 |
| nefield/valid/AllIssues | 6.80 | 170.60 | 25.07× | 0 / 4 |
| nefield/valid/Check | 5.94 | 157.30 | 26.47× | 0 / 4 |
| required/invalid/AllIssues | 28.10 | 572.20 | 20.36× | 0 / 13 |
| required/invalid/Check | 26.55 | 475.00 | 17.89× | 0 / 11 |
| required/valid/AllIssues | 13.98 | 144.30 | 10.32× | 0 / 2 |
| required/valid/Check | 13.19 | 140.10 | 10.62× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.50× / — | 3.05× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.88× / 41.62× | 17.13× / 35.58× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.99× / 38.63× | 17.86× / 31.97× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.84× / 13.10× | 6.99× / 12.91× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.56× / 16.14× | 4.65× / 15.93× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.02× / 39.13× | 20.86× / 31.07× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.12× / 5.41× | 6.53× / 5.56× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.85× / 22.83× | 5.77× / 22.22× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.53× / 7.04× | 3.37× / 7.74× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.55× / 41.94× | 7.69× / 32.08× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.90× / 78.61× | 41.24× / 18.72× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.46× / 40.20× | 15.43× / 38.71× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.02× / 31.52× | 7.74× / 26.20× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.85× / 31.12× | 7.57× / 26.55× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.59× / 34.77× | 8.51× / 26.23× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.83× / — | 8.71× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.30× / 78.83× | 40.31× / 74.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.96× / 77.04× | 36.98× / 72.13× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.42× / 83.17× | 39.31× / 75.22× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.63× / 101.37× | 48.63× / 88.63× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.62× / 77.97× | 41.04× / 71.34× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.17× / 93.96× | 43.06× / 85.68× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.93× / 22.60× | 5.86× / 21.28× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.23× / 15.64× | 2.37× / 14.01× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.88× / 225.41× | 8.15× / 31.56× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 11.57× / 35.41× | 11.27× / 29.49× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.23× / 34.98× | 8.92× / 28.38× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.32× / 35.74× | 9.14× / 27.96× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.18× / 43.70× | 18.99× / 37.46× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.03× / 15.64× | 16.25× / 14.49× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.40× / 17.59× | 3.72× / 18.49× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.90× / 7.07× | 2.01× / 7.09× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.24× / 37.78× | 8.43× / 22.27× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.51× / 30.00× | 6.52× / 24.90× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.18× / 31.36× | 7.68× / 26.81× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.68× / 35.49× | 10.71× / 28.44× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.18× / 35.93× | 8.99× / 28.04× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.28× / 36.42× | 9.02× / 27.80× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.88× / 31.95× | 8.81× / 28.09× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.92× / 28.52× | 4.72× / 25.68× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.84× / 35.12× | 8.73× / 28.09× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.29× / — | 9.38× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.47× / 39.39× | 12.75× / 31.08× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.48× / 35.30× | 14.54× / 29.64× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.70× / 42.85× | 7.00× / 34.49× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.51× / — | 4.63× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.84× / 39.56× | 6.76× / 30.61× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.38× / 35.02× | 8.51× / 28.09× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.75× / 42.28× | 18.60× / 33.80× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 14.45× / 36.46× | 10.93× / 28.81× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.47× / 82.85× | 37.35× / 76.73× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 43.73× / 77.89× | 36.87× / 71.97× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.90× / 78.65× | 37.43× / 73.63× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.19× / 112.21× | 43.34× / 98.52× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.34× / 71.10× | 37.04× / 68.43× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.73× / 70.42× | 33.95× / 66.96× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.95× / 72.24× | 34.55× / 69.75× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.40× / 33.12× | 7.93× / 27.39× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.07× / 34.87× | 7.63× / 25.91× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.82× / 36.92× | 17.95× / 30.84× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.71× / 30.33× | 6.54× / 25.35× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.03× / 22.69× | 10.92× / 22.38× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.33× / 23.05× | 11.14× / 21.73× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.75%** of runtime statements. The union with the new upstream and core tests covers **97.75%** (0 additional statements out of 755). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 79.10 | 8.09× | 0 | False |
| Maps/required/invalid/AllIssues | 53.48 | 10.32× | 0 | False |
| Maps/gt/invalid/AllIssues | 44.43 | 12.62× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 43.33 | 4.65× | 0 | False |
| Rules/gt/invalid/AllIssues | 41.76 | 31.56× | 0 | False |
| Rules/email/valid/AllIssues | 41.39 | 15.43× | 0 | False |
| Rules/ipv6/valid/AllIssues | 40.05 | 2.01× | 0 | False |
| Maps/unique/invalid/AllIssues | 39.79 | 10.34× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 88.89 | 18.25× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 86.90 | 12.82× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 81.56 | 11.42× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.58 | 8.63× | 1 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.54 | 13.53× | 0 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.47 | 11.74× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.38 | 13.91× | 0 | False |
| TestMapNestedEmptyStructs/valid/AllIssues | 57.16 | 10.53× | 0 | False |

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
  --current-label 'Displaced map issue paths' \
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
