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
| dive/invalid | 21.39 | 538.80 | 25.19× | 1 / 19 |
| dive/valid | 2.80 | 346.00 | 123.53× | 0 / 11 |
| empty | 1.91 | 33.46 | 17.52× | 0 / 0 |
| integer_bounds/high | 2.34 | 275.70 | 117.97× | 0 / 8 |
| integer_bounds/low | 2.31 | 249.70 | 107.91× | 0 / 8 |
| integer_bounds/valid | 1.91 | 105.00 | 55.00× | 0 / 1 |
| length/invalid | 3.77 | 262.00 | 69.59× | 0 / 8 |
| length/valid | 5.29 | 84.33 | 15.94× | 0 / 1 |
| multiple_rules/valid | 4.47 | 147.50 | 32.98× | 0 / 1 |
| nested/invalid | 3.83 | 720.70 | 188.42× | 0 / 21 |
| nested/nil | 2.46 | 209.50 | 85.27× | 0 / 6 |
| nested/valid | 2.30 | 318.30 | 138.51× | 0 / 8 |
| required_pointers/nil | 3.56 | 523.50 | 147.17× | 0 / 16 |
| required_pointers/zero | 2.04 | 208.00 | 101.96× | 0 / 6 |
| required_slice/nil | 2.44 | 255.20 | 104.55× | 0 / 8 |
| required_slice/valid | 1.87 | 83.03 | 44.38× | 0 / 1 |
| required_values/invalid | 3.56 | 648.90 | 182.02× | 0 / 22 |
| required_values/valid | 2.03 | 155.60 | 76.61× | 0 / 3 |
| siblings/invalid | 2.42 | 334.30 | 138.37× | 0 / 11 |
| siblings/valid | 1.87 | 165.40 | 88.54× | 0 / 4 |
| slice_bounds/empty | 2.32 | 262.90 | 113.42× | 0 / 8 |
| slice_bounds/long | 2.32 | 289.50 | 124.84× | 0 / 8 |
| slice_bounds/valid | 1.93 | 107.50 | 55.64× | 0 / 1 |
| string_bounds/empty | 3.55 | 261.70 | 73.72× | 0 / 8 |
| string_bounds/long | 6.69 | 292.30 | 43.67× | 0 / 8 |
| string_bounds/valid | 4.92 | 109.40 | 22.25× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.58 | 431.00 | 65.54× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.52 | 270.80 | 59.91× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.18 | 138.30 | 26.70× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.42 | 132.00 | 29.87× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 83.49 | 2468.00 | 29.56× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.03 | 1637.00 | 325.51× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.02 | 799.90 | 30.74× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.72 | 540.60 | 114.41× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.56 | 348.10 | 53.08× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.53 | 212.80 | 46.93× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.59 | 70.01 | 12.52× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.58 | 64.36 | 14.05× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.79 | 367.10 | 47.15× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.57 | 229.50 | 41.24× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.11 | 96.75 | 13.61× | 0 / 1 |
| TestChangeTag/valid/Check | 5.69 | 91.50 | 16.09× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.54 | 436.60 | 17.09× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.73 | 295.20 | 11.94× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.53 | 156.80 | 10.10× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.30 | 150.80 | 10.55× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.88 | 412.00 | 52.32× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.49 | 275.00 | 42.38× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.71 | 140.80 | 18.26× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.57 | 135.90 | 20.68× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.34 | 667.80 | 90.93× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.58 | 508.80 | 91.15× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.59 | 375.20 | 56.95× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.59 | 363.50 | 65.04× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.47 | 673.40 | 90.11× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.67 | 511.40 | 90.18× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.62 | 368.90 | 55.73× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.74 | 365.30 | 63.60× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.21 | 1231.00 | 149.96× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.64 | 729.90 | 157.41× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.16 | 65.11 | 12.63× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.49 | 59.06 | 13.14× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.86 | 108.90 | 18.59× | 0 / 1 |
| TestDurationType/valid/Check | 4.66 | 103.90 | 22.29× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.62 | 418.20 | 63.17× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.88 | 276.20 | 56.66× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.67 | 140.30 | 24.77× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.86 | 134.30 | 27.64× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.58 | 420.70 | 63.97× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.68 | 271.90 | 58.04× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.72 | 139.50 | 24.37× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.82 | 134.10 | 27.81× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.71 | 640.20 | 95.45× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.86 | 464.90 | 95.70× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.84 | 298.50 | 51.15× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.91 | 291.80 | 59.38× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.74 | 564.20 | 83.75× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.70 | 423.70 | 90.24× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.79 | 256.70 | 44.35× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.71 | 251.20 | 53.34× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.30 | 3103.00 | 301.26× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.56 | 2905.00 | 637.48× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.18 | 1918.00 | 310.46× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.52 | 1930.00 | 426.80× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.41 | 4090.00 | 392.89× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.55 | 3723.00 | 818.60× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.26 | 1978.00 | 315.97× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.75 | 2009.00 | 422.68× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.55 | 3248.00 | 307.87× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.72 | 3018.00 | 639.41× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.16 | 1752.00 | 284.46× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.63 | 1737.00 | 374.76× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.10 | 4212.00 | 379.46× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.68 | 3882.00 | 828.96× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.21 | 1928.00 | 310.37× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.68 | 1898.00 | 405.30× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.06 | 449.10 | 26.32× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.17 | 291.80 | 20.59× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.90 | 160.70 | 6.45× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.73 | 153.70 | 6.22× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.90 | 431.20 | 54.59× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.72 | 279.10 | 41.56× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.64 | 139.80 | 18.30× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.71 | 138.30 | 20.63× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.58 | 352.40 | 53.54× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.53 | 189.00 | 41.69× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.61 | 87.19 | 15.53× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.60 | 79.53 | 17.28× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.21 | 564.30 | 32.79× | 0 / 16 |
| TestGtField/invalid/Check | 14.98 | 402.50 | 26.87× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.64 | 262.50 | 15.78× | 0 / 4 |
| TestGtField/valid/Check | 15.03 | 251.60 | 16.74× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.60 | 571.30 | 29.15× | 0 / 16 |
| TestGteField/invalid/Check | 17.62 | 416.10 | 23.62× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.67 | 242.00 | 16.50× | 0 / 4 |
| TestGteField/valid/Check | 13.41 | 236.10 | 17.61× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 131.90 | 3826.00 | 29.01× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.97 | 2370.00 | 476.38× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.24 | 133.20 | 25.44× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.44 | 128.90 | 29.06× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.94 | 509.90 | 73.44× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 4.99 | 357.40 | 71.59× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.10 | 202.40 | 33.17× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.00 | 201.80 | 40.40× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.71 | 381.10 | 56.80× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.63 | 228.10 | 49.22× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.90 | 92.36 | 15.65× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.64 | 83.54 | 17.99× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.67 | 415.10 | 30.37× | 0 / 12 |
| TestIsGt/invalid/Check | 12.47 | 255.60 | 20.50× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.33 | 119.30 | 8.95× | 0 / 1 |
| TestIsGt/valid/Check | 12.83 | 112.00 | 8.73× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.95 | 428.70 | 23.88× | 0 / 12 |
| TestIsGte/invalid/Check | 16.97 | 278.30 | 16.40× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.49 | 116.40 | 10.13× | 0 / 1 |
| TestIsGte/valid/Check | 10.60 | 111.50 | 10.52× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.03 | 424.00 | 30.22× | 0 / 12 |
| TestIsLt/invalid/Check | 12.51 | 271.40 | 21.69× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.46 | 121.30 | 9.01× | 0 / 1 |
| TestIsLt/valid/Check | 12.48 | 116.50 | 9.33× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.97 | 437.60 | 24.35× | 0 / 12 |
| TestIsLte/invalid/Check | 16.87 | 283.20 | 16.79× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.73 | 123.70 | 10.55× | 0 / 1 |
| TestIsLte/valid/Check | 10.60 | 119.20 | 11.25× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.16 | 524.60 | 73.30× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.25 | 379.60 | 72.30× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.16 | 205.30 | 33.31× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.97 | 194.80 | 39.16× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.65 | 403.60 | 60.68× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.73 | 239.30 | 50.56× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.71 | 94.31 | 16.52× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.66 | 93.55 | 20.09× | 0 / 1 |
| TestKeys/invalid/AllIssues | 151.90 | 1656.00 | 10.90× | 1 / 38 |
| TestKeys/invalid/Check | 21.93 | 1530.00 | 69.77× | 0 / 37 |
| TestKeys/valid/AllIssues | 96.92 | 980.40 | 10.12× | 0 / 22 |
| TestKeys/valid/Check | 81.95 | 989.70 | 12.08× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.74 | 388.30 | 57.62× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.71 | 227.50 | 48.25× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.87 | 89.64 | 15.28× | 0 / 1 |
| TestLenValidation/valid/Check | 4.67 | 83.27 | 17.81× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.64 | 348.60 | 61.79× | 0 / 8 |
| TestLookup/valid/Check | 4.73 | 344.60 | 72.79× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.00 | 566.10 | 33.30× | 0 / 16 |
| TestLtField/invalid/Check | 9.60 | 409.50 | 42.66× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.49 | 259.90 | 15.76× | 0 / 4 |
| TestLtField/valid/Check | 15.23 | 256.40 | 16.84× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.65 | 576.80 | 29.35× | 0 / 16 |
| TestLteField/invalid/Check | 10.66 | 426.60 | 40.02× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.58 | 246.70 | 16.92× | 0 / 4 |
| TestLteField/valid/Check | 13.50 | 239.30 | 17.73× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 97.20 | 948.90 | 9.76× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.68 | 880.70 | 26.95× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 51.79 | 866.20 | 16.73× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.12 | 873.30 | 24.18× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 41.28 | 313.20 | 7.59× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.68 | 310.70 | 9.51× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 76.80 | 510.20 | 6.64× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.08 | 461.90 | 15.88× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 41.93 | 326.30 | 7.78× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.78 | 321.90 | 10.13× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 9.87 | 95.51 | 9.67× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.62 | 93.86 | 12.32× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 116.30 | 784.90 | 6.75× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.15 | 725.40 | 24.89× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 76.91 | 588.30 | 7.65× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.46 | 595.50 | 10.36× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 41.51 | 464.40 | 11.19× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.98 | 408.30 | 15.13× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 35.88 | 287.80 | 8.02× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.40 | 283.80 | 9.04× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 77.60 | 584.90 | 7.54× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.83 | 527.40 | 18.95× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 42.84 | 337.30 | 7.87× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.21 | 332.00 | 9.17× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 39.96 | 258.30 | 6.46× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.25 | 251.50 | 8.31× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 64.84 | 495.50 | 7.64× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.27 | 439.50 | 15.55× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 36.47 | 304.50 | 8.35× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.03 | 299.70 | 9.36× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 78.09 | 523.60 | 6.71× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.67 | 475.40 | 16.02× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 80.81 | 568.40 | 7.03× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.94 | 517.60 | 16.21× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 42.89 | 372.50 | 8.69× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.06 | 371.70 | 11.24× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 74.25 | 823.70 | 11.09× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.65 | 769.00 | 25.94× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 73.87 | 540.90 | 7.32× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.59 | 483.80 | 18.19× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.90 | 824.50 | 8.09× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.22 | 788.20 | 22.38× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 75.19 | 545.60 | 7.26× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.27 | 498.40 | 17.63× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.48 | 393.20 | 60.67× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.57 | 242.20 | 53.02× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.75 | 100.40 | 17.46× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.65 | 100.50 | 21.61× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.75 | 408.30 | 60.50× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.65 | 252.40 | 54.28× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.88 | 117.80 | 20.02× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.66 | 115.00 | 24.70× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.44 | 384.90 | 59.76× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.58 | 226.40 | 49.40× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.77 | 97.95 | 16.99× | 0 / 1 |
| TestMinValidation/valid/Check | 4.63 | 94.00 | 20.29× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.35 | 1034.00 | 34.07× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.79 | 614.00 | 128.21× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.53 | 454.10 | 69.51× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.83 | 475.00 | 98.43× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.71 | 509.50 | 75.87× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.75 | 368.90 | 77.58× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.85 | 266.80 | 45.58× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.72 | 264.10 | 55.97× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.54 | 344.30 | 52.66× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.50 | 180.10 | 40.06× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.53 | 115.30 | 20.85× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.55 | 110.50 | 24.28× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.75 | 457.30 | 52.26× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.95 | 308.70 | 44.42× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.78 | 151.70 | 8.08× | 0 / 1 |
| TestOmitZero/valid/Check | 18.13 | 147.20 | 8.12× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.65 | 275.10 | 41.37× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.72 | 229.60 | 48.61× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.81 | 73.74 | 12.70× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.72 | 68.12 | 14.44× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.76 | 403.10 | 59.61× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.60 | 252.60 | 54.87× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.81 | 108.30 | 18.65× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.63 | 102.50 | 22.16× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.78 | 420.50 | 62.04× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.81 | 275.00 | 57.20× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.57 | 57.40 | 10.31× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.55 | 51.25 | 11.27× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.58 | 115.50 | 20.68× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.58 | 113.10 | 24.68× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.79 | 662.90 | 97.56× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.63 | 516.80 | 111.64× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.63 | 488.50 | 73.69× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.54 | 441.70 | 97.33× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.67 | 313.00 | 55.17× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.69 | 300.40 | 64.08× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.76 | 361.30 | 53.45× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.64 | 209.30 | 45.15× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.78 | 84.36 | 14.60× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.66 | 79.78 | 17.11× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.76 | 711.00 | 105.22× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.74 | 549.00 | 115.73× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.86 | 257.00 | 43.83× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.89 | 257.40 | 52.61× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.45 | 1998.00 | 309.77× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.21 | 1983.00 | 380.98× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.72 | 1767.00 | 202.61× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.62 | 1573.00 | 279.84× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.20 | 707.30 | 98.21× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.88 | 684.50 | 116.39× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.79 | 305.30 | 52.71× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.70 | 309.90 | 65.91× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.81 | 306.40 | 52.73× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.76 | 307.40 | 64.58× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.57 | 605.70 | 92.15× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.78 | 455.10 | 95.21× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.53 | 427.00 | 65.37× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.75 | 276.10 | 58.09× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.64 | 137.10 | 24.32× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.55 | 134.10 | 29.48× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.44 | 422.80 | 65.68× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.58 | 274.10 | 59.82× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.64 | 139.70 | 24.76× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.79 | 136.30 | 28.46× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.35 | 2071.00 | 221.50× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.65 | 1183.00 | 254.24× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.31 | 367.00 | 58.12× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.89 | 360.50 | 73.71× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.59 | 3361.00 | 289.99× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.61 | 1829.00 | 396.57× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.29 | 456.40 | 72.50× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.70 | 451.90 | 96.17× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.23 | 2120.00 | 229.64× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.55 | 1232.00 | 270.95× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.20 | 354.70 | 57.26× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.67 | 348.80 | 74.63× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 154.60 | 1105.00 | 7.15× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.11 | 1048.00 | 19.73× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 88.18 | 896.90 | 10.17× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 66.41 | 888.30 | 13.38× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.57 | 376.80 | 57.33× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.59 | 232.30 | 50.57× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.64 | 378.00 | 49.50× | 0 / 12 |
| TestTranslations/invalid/Check | 5.62 | 231.80 | 41.27× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.90 | 469.50 | 68.02× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.72 | 267.50 | 56.71× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.89 | 197.60 | 33.57× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.80 | 195.30 | 40.70× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.68 | 188.80 | 28.27× | 0 / 3 |
| eq/invalid/Check | 4.71 | 166.60 | 35.36× | 0 / 3 |
| eq/valid/AllIssues | 5.82 | 53.28 | 9.15× | 0 / 0 |
| eq/valid/Check | 4.68 | 49.18 | 10.52× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.80 | 189.70 | 27.91× | 0 / 3 |
| eqfield/invalid/Check | 4.70 | 164.30 | 34.98× | 0 / 3 |
| eqfield/valid/AllIssues | 5.85 | 51.36 | 8.78× | 0 / 0 |
| eqfield/valid/Check | 4.70 | 46.53 | 9.90× | 0 / 0 |
| gt/invalid/AllIssues | 6.62 | 191.90 | 28.99× | 0 / 3 |
| gt/invalid/Check | 4.71 | 164.00 | 34.78× | 0 / 3 |
| gt/valid/AllIssues | 5.79 | 54.74 | 9.46× | 0 / 0 |
| gt/valid/Check | 4.72 | 50.03 | 10.60× | 0 / 0 |
| gte/invalid/AllIssues | 6.75 | 189.10 | 28.03× | 0 / 3 |
| gte/invalid/Check | 4.68 | 168.40 | 35.94× | 0 / 3 |
| gte/valid/AllIssues | 5.79 | 66.67 | 11.51× | 0 / 0 |
| gte/valid/Check | 4.67 | 65.44 | 14.01× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.67 | 187.10 | 28.05× | 0 / 3 |
| gtefield/invalid/Check | 4.69 | 163.70 | 34.92× | 0 / 3 |
| gtefield/valid/AllIssues | 5.83 | 50.83 | 8.72× | 0 / 0 |
| gtefield/valid/Check | 4.74 | 45.35 | 9.56× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.70 | 186.70 | 27.87× | 0 / 3 |
| gtfield/invalid/Check | 4.70 | 166.50 | 35.43× | 0 / 3 |
| gtfield/valid/AllIssues | 5.81 | 50.62 | 8.72× | 0 / 0 |
| gtfield/valid/Check | 4.71 | 45.70 | 9.71× | 0 / 0 |
| len/invalid/AllIssues | 6.69 | 187.80 | 28.06× | 0 / 3 |
| len/invalid/Check | 4.71 | 168.50 | 35.78× | 0 / 3 |
| len/valid/AllIssues | 5.80 | 54.05 | 9.33× | 0 / 0 |
| len/valid/Check | 4.73 | 50.66 | 10.72× | 0 / 0 |
| lt/invalid/AllIssues | 6.72 | 190.60 | 28.36× | 0 / 3 |
| lt/invalid/Check | 4.70 | 175.40 | 37.32× | 0 / 3 |
| lt/valid/AllIssues | 5.74 | 62.89 | 10.95× | 0 / 0 |
| lt/valid/Check | 4.67 | 59.21 | 12.69× | 0 / 0 |
| lte/invalid/AllIssues | 6.77 | 197.10 | 29.10× | 0 / 3 |
| lte/invalid/Check | 4.63 | 173.60 | 37.48× | 0 / 3 |
| lte/valid/AllIssues | 5.82 | 63.61 | 10.93× | 0 / 0 |
| lte/valid/Check | 4.75 | 59.41 | 12.52× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.66 | 186.50 | 28.02× | 0 / 3 |
| ltefield/invalid/Check | 4.72 | 166.10 | 35.17× | 0 / 3 |
| ltefield/valid/AllIssues | 5.82 | 51.15 | 8.79× | 0 / 0 |
| ltefield/valid/Check | 4.68 | 45.49 | 9.71× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.64 | 186.80 | 28.14× | 0 / 3 |
| ltfield/invalid/Check | 4.67 | 162.20 | 34.70× | 0 / 3 |
| ltfield/valid/AllIssues | 5.80 | 50.92 | 8.77× | 0 / 0 |
| ltfield/valid/Check | 4.69 | 45.69 | 9.74× | 0 / 0 |
| max/invalid/AllIssues | 6.78 | 200.10 | 29.53× | 0 / 3 |
| max/invalid/Check | 4.70 | 178.40 | 37.97× | 0 / 3 |
| max/valid/AllIssues | 5.68 | 64.52 | 11.35× | 0 / 0 |
| max/valid/Check | 4.70 | 60.30 | 12.84× | 0 / 0 |
| min/invalid/AllIssues | 6.69 | 201.80 | 30.16× | 0 / 3 |
| min/invalid/Check | 4.69 | 180.90 | 38.56× | 0 / 3 |
| min/valid/AllIssues | 6.42 | 66.46 | 10.36× | 0 / 0 |
| min/valid/Check | 4.66 | 62.86 | 13.50× | 0 / 0 |
| ne/invalid/AllIssues | 6.76 | 187.50 | 27.74× | 0 / 3 |
| ne/invalid/Check | 4.67 | 168.80 | 36.14× | 0 / 3 |
| ne/valid/AllIssues | 5.82 | 54.58 | 9.39× | 0 / 0 |
| ne/valid/Check | 4.70 | 50.67 | 10.79× | 0 / 0 |
| nefield/invalid/AllIssues | 6.55 | 185.50 | 28.30× | 0 / 3 |
| nefield/invalid/Check | 4.68 | 166.20 | 35.47× | 0 / 3 |
| nefield/valid/AllIssues | 5.80 | 50.73 | 8.74× | 0 / 0 |
| nefield/valid/Check | 4.66 | 45.91 | 9.85× | 0 / 0 |
| omitempty/valid/AllIssues | 5.78 | 45.51 | 7.87× | 0 / 0 |
| omitempty/valid/Check | 4.65 | 40.91 | 8.81× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.75 | 496.20 | 73.46× | 0 / 12 |
| excluded_if/invalid/Check | 4.84 | 378.20 | 78.21× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.83 | 230.00 | 39.47× | 0 / 3 |
| excluded_if/valid/Check | 4.78 | 225.00 | 47.05× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.74 | 482.40 | 71.58× | 0 / 12 |
| excluded_unless/invalid/Check | 4.72 | 353.70 | 74.87× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.81 | 212.20 | 36.51× | 0 / 3 |
| excluded_unless/valid/Check | 4.75 | 207.10 | 43.55× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.66 | 498.60 | 74.82× | 0 / 12 |
| excluded_with/invalid/Check | 4.72 | 380.90 | 80.65× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.89 | 225.30 | 38.26× | 0 / 3 |
| excluded_with/valid/Check | 4.72 | 225.80 | 47.81× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.74 | 608.30 | 90.28× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.75 | 479.30 | 100.95× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.82 | 282.90 | 48.59× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 277.60 | 58.79× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.76 | 484.80 | 71.69× | 0 / 12 |
| excluded_without/invalid/Check | 4.71 | 373.40 | 79.33× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.83 | 240.10 | 41.20× | 0 / 3 |
| excluded_without/valid/Check | 4.70 | 235.10 | 50.04× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.81 | 590.20 | 86.64× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.78 | 459.50 | 96.21× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.84 | 254.40 | 43.55× | 0 / 3 |
| excluded_without_all/valid/Check | 4.78 | 247.80 | 51.87× | 0 / 3 |
| required_if/invalid/AllIssues | 6.88 | 528.50 | 76.86× | 0 / 12 |
| required_if/invalid/Check | 4.92 | 408.70 | 83.10× | 0 / 9 |
| required_if/valid/AllIssues | 5.90 | 220.70 | 37.43× | 0 / 2 |
| required_if/valid/Check | 4.74 | 216.50 | 45.66× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.82 | 490.80 | 71.96× | 0 / 12 |
| required_unless/invalid/Check | 4.81 | 372.40 | 77.36× | 0 / 9 |
| required_unless/valid/AllIssues | 5.95 | 218.20 | 36.67× | 0 / 3 |
| required_unless/valid/Check | 4.80 | 215.70 | 44.92× | 0 / 3 |
| required_with/invalid/AllIssues | 6.78 | 490.40 | 72.36× | 0 / 12 |
| required_with/invalid/Check | 4.79 | 376.40 | 78.66× | 0 / 9 |
| required_with/valid/AllIssues | 5.86 | 214.40 | 36.60× | 0 / 3 |
| required_with/valid/Check | 4.70 | 214.00 | 45.56× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.92 | 644.80 | 93.13× | 0 / 15 |
| required_with_all/invalid/Check | 4.84 | 531.20 | 109.75× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.84 | 255.10 | 43.67× | 0 / 3 |
| required_with_all/valid/Check | 4.65 | 249.30 | 53.58× | 0 / 3 |
| required_without/invalid/AllIssues | 6.94 | 470.50 | 67.79× | 0 / 11 |
| required_without/invalid/Check | 4.96 | 352.20 | 70.98× | 0 / 8 |
| required_without/valid/AllIssues | 6.06 | 227.70 | 37.57× | 0 / 3 |
| required_without/valid/Check | 4.96 | 224.60 | 45.25× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.58 | 437.60 | 66.55× | 0 / 12 |
| required_without_all/invalid/Check | 4.64 | 320.50 | 69.13× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.82 | 194.70 | 33.44× | 0 / 4 |
| required_without_all/valid/Check | 4.62 | 190.00 | 41.10× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.74 | 454.50 | 67.41× | 0 / 11 |
| skip_unless/invalid/Check | 4.67 | 337.50 | 72.19× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.85 | 194.10 | 33.20× | 0 / 2 |
| skip_unless/valid/Check | 4.67 | 195.90 | 41.92× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 91.11 | 628.40 | 6.90× | 0 / 14 |
| dive/invalid/Check | 32.73 | 572.30 | 17.49× | 0 / 13 |
| dive/valid/AllIssues | 47.58 | 361.60 | 7.60× | 0 / 7 |
| dive/valid/Check | 36.51 | 365.40 | 10.01× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.45 | 344.90 | 53.51× | 0 / 8 |
| excluded_with/invalid/Check | 4.59 | 297.40 | 64.79× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.75 | 172.40 | 30.00× | 0 / 2 |
| excluded_with/valid/Check | 4.63 | 167.50 | 36.15× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.55 | 446.00 | 68.09× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.56 | 411.50 | 90.18× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.83 | 233.10 | 40.01× | 0 / 3 |
| excluded_with_all/valid/Check | 4.71 | 228.00 | 48.40× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.62 | 338.50 | 51.17× | 0 / 8 |
| excluded_without/invalid/Check | 4.65 | 292.00 | 62.77× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.84 | 167.30 | 28.67× | 0 / 2 |
| excluded_without/valid/Check | 4.68 | 163.10 | 34.87× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.54 | 443.50 | 67.83× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.72 | 399.00 | 84.53× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.84 | 181.00 | 31.01× | 0 / 2 |
| excluded_without_all/valid/Check | 4.67 | 174.30 | 37.29× | 0 / 2 |
| gt/invalid/AllIssues | 50.74 | 553.10 | 10.90× | 0 / 12 |
| gt/invalid/Check | 17.09 | 488.70 | 28.60× | 0 / 11 |
| gt/valid/AllIssues | 15.32 | 167.70 | 10.95× | 0 / 2 |
| gt/valid/Check | 13.04 | 160.80 | 12.33× | 0 / 2 |
| gte/invalid/AllIssues | 6.54 | 204.30 | 31.24× | 0 / 4 |
| gte/invalid/Check | 4.69 | 157.90 | 33.70× | 0 / 3 |
| gte/valid/AllIssues | 5.64 | 48.78 | 8.64× | 0 / 0 |
| gte/valid/Check | 4.72 | 44.61 | 9.46× | 0 / 0 |
| len/invalid/AllIssues | 32.90 | 412.90 | 12.55× | 0 / 9 |
| len/invalid/Check | 13.56 | 364.80 | 26.90× | 0 / 8 |
| len/valid/AllIssues | 5.82 | 49.78 | 8.55× | 0 / 0 |
| len/valid/Check | 4.72 | 44.79 | 9.49× | 0 / 0 |
| lt/invalid/AllIssues | 6.44 | 202.30 | 31.43× | 0 / 4 |
| lt/invalid/Check | 4.58 | 156.90 | 34.26× | 0 / 3 |
| lte/invalid/AllIssues | 6.61 | 209.50 | 31.68× | 0 / 4 |
| lte/invalid/Check | 4.55 | 155.90 | 34.27× | 0 / 3 |
| min/invalid/AllIssues | 6.56 | 215.00 | 32.79× | 0 / 4 |
| min/invalid/Check | 4.75 | 161.10 | 33.91× | 0 / 3 |
| min/valid/AllIssues | 5.81 | 49.80 | 8.58× | 0 / 0 |
| min/valid/Check | 4.83 | 45.07 | 9.33× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.76 | 223.10 | 33.00× | 0 / 4 |
| omitempty/invalid/Check | 4.77 | 174.10 | 36.48× | 0 / 3 |
| omitempty/valid/AllIssues | 5.79 | 47.31 | 8.17× | 0 / 0 |
| omitempty/valid/Check | 4.71 | 42.96 | 9.12× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.42 | 222.70 | 34.70× | 0 / 4 |
| omitzero/invalid/Check | 4.71 | 178.30 | 37.86× | 0 / 3 |
| omitzero/valid/AllIssues | 5.73 | 45.71 | 7.98× | 0 / 0 |
| omitzero/valid/Check | 4.79 | 41.05 | 8.57× | 0 / 0 |
| required/invalid/AllIssues | 60.51 | 549.00 | 9.07× | 0 / 12 |
| required/invalid/Check | 23.09 | 515.90 | 22.34× | 0 / 11 |
| required/valid/AllIssues | 5.77 | 43.54 | 7.55× | 0 / 0 |
| required/valid/Check | 4.62 | 37.92 | 8.22× | 0 / 0 |
| required_if/invalid/AllIssues | 6.81 | 366.80 | 53.88× | 0 / 8 |
| required_if/invalid/Check | 4.69 | 318.00 | 67.83× | 0 / 7 |
| required_if/valid/AllIssues | 6.65 | 195.80 | 29.43× | 0 / 2 |
| required_if/valid/Check | 4.63 | 189.10 | 40.81× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.50 | 316.10 | 48.65× | 0 / 7 |
| required_unless/invalid/Check | 4.56 | 267.30 | 58.67× | 0 / 6 |
| required_unless/valid/AllIssues | 5.83 | 184.20 | 31.57× | 0 / 2 |
| required_unless/valid/Check | 4.74 | 181.80 | 38.37× | 0 / 2 |
| required_with/invalid/AllIssues | 6.50 | 368.80 | 56.76× | 0 / 9 |
| required_with/invalid/Check | 4.59 | 319.40 | 69.63× | 0 / 8 |
| required_with/valid/AllIssues | 5.86 | 181.70 | 30.99× | 0 / 2 |
| required_with/valid/Check | 4.69 | 179.70 | 38.30× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.44 | 362.80 | 56.34× | 0 / 9 |
| required_with_all/invalid/Check | 4.63 | 320.90 | 69.26× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.84 | 181.80 | 31.13× | 0 / 2 |
| required_with_all/valid/Check | 4.71 | 179.50 | 38.13× | 0 / 2 |
| required_without/valid/AllIssues | 5.83 | 171.10 | 29.35× | 0 / 2 |
| required_without/valid/Check | 4.62 | 170.20 | 36.84× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.82 | 192.90 | 33.17× | 0 / 2 |
| required_without_all/valid/Check | 4.67 | 187.60 | 40.18× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.51 | 357.30 | 54.91× | 0 / 9 |
| skip_unless/invalid/Check | 4.52 | 311.80 | 69.00× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.81 | 170.00 | 29.25× | 0 / 1 |
| skip_unless/valid/Check | 4.70 | 164.20 | 34.93× | 0 / 1 |
| unique/invalid/AllIssues | 39.96 | 407.50 | 10.20× | 0 / 8 |
| unique/invalid/Check | 37.67 | 347.40 | 9.22× | 0 / 7 |
| unique/valid/AllIssues | 35.35 | 247.90 | 7.01× | 0 / 4 |
| unique/valid/Check | 35.56 | 247.50 | 6.96× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.36 | 542.50 | 73.75× | 0 / 14 |
| eqcsfield/invalid/Check | 5.71 | 430.10 | 75.31× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.79 | 194.20 | 28.60× | 0 / 2 |
| eqcsfield/valid/Check | 5.73 | 193.20 | 33.71× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.45 | 324.20 | 43.53× | 0 / 8 |
| eqfield/invalid/Check | 5.65 | 276.10 | 48.85× | 0 / 8 |
| eqfield/valid/AllIssues | 6.64 | 135.50 | 20.40× | 0 / 2 |
| eqfield/valid/Check | 5.66 | 129.90 | 22.96× | 0 / 2 |
| gt/invalid/AllIssues | 53.64 | 988.70 | 18.43× | 1 / 31 |
| gt/invalid/Check | 17.35 | 856.40 | 49.36× | 0 / 28 |
| gt/valid/AllIssues | 25.87 | 120.40 | 4.65× | 0 / 1 |
| gt/valid/Check | 25.15 | 114.20 | 4.54× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.32 | 540.80 | 73.92× | 0 / 14 |
| gtcsfield/invalid/Check | 5.66 | 440.10 | 77.77× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.68 | 289.70 | 43.36× | 0 / 5 |
| gtcsfield/valid/Check | 5.61 | 289.30 | 51.60× | 0 / 5 |
| gte/invalid/AllIssues | 31.63 | 275.00 | 8.69× | 0 / 4 |
| gte/invalid/Check | 31.67 | 229.00 | 7.23× | 0 / 4 |
| gte/valid/AllIssues | 32.14 | 136.40 | 4.24× | 0 / 1 |
| gte/valid/Check | 31.66 | 132.80 | 4.19× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.44 | 546.30 | 73.40× | 0 / 14 |
| gtecsfield/invalid/Check | 5.77 | 433.90 | 75.19× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.73 | 293.60 | 43.61× | 0 / 5 |
| gtecsfield/valid/Check | 5.86 | 295.60 | 50.42× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.50 | 324.40 | 43.28× | 0 / 8 |
| gtefield/invalid/Check | 5.74 | 285.10 | 49.70× | 0 / 8 |
| gtefield/valid/AllIssues | 6.76 | 171.60 | 25.38× | 0 / 4 |
| gtefield/valid/Check | 5.78 | 167.50 | 28.96× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.57 | 327.40 | 43.26× | 0 / 8 |
| gtfield/invalid/Check | 5.75 | 283.80 | 49.33× | 0 / 8 |
| gtfield/valid/AllIssues | 6.82 | 172.30 | 25.26× | 0 / 4 |
| gtfield/valid/Check | 5.72 | 167.70 | 29.32× | 0 / 4 |
| lt/invalid/AllIssues | 31.91 | 266.30 | 8.35× | 0 / 4 |
| lt/invalid/Check | 31.69 | 226.30 | 7.14× | 0 / 4 |
| lt/valid/AllIssues | 31.87 | 133.80 | 4.20× | 0 / 1 |
| lt/valid/Check | 31.43 | 127.30 | 4.05× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.34 | 549.80 | 74.88× | 0 / 14 |
| ltcsfield/invalid/Check | 5.62 | 435.90 | 77.49× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.67 | 290.90 | 43.64× | 0 / 5 |
| ltcsfield/valid/Check | 5.65 | 289.10 | 51.17× | 0 / 5 |
| lte/invalid/AllIssues | 31.58 | 268.70 | 8.51× | 0 / 4 |
| lte/invalid/Check | 31.36 | 227.60 | 7.26× | 0 / 4 |
| lte/valid/AllIssues | 31.88 | 134.00 | 4.20× | 0 / 1 |
| lte/valid/Check | 31.56 | 130.10 | 4.12× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.36 | 560.00 | 76.12× | 0 / 14 |
| ltecsfield/invalid/Check | 5.56 | 435.30 | 78.33× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.70 | 293.30 | 43.78× | 0 / 5 |
| ltecsfield/valid/Check | 5.92 | 292.50 | 49.44× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.46 | 320.10 | 42.93× | 0 / 8 |
| ltefield/invalid/Check | 5.72 | 279.10 | 48.81× | 0 / 8 |
| ltefield/valid/AllIssues | 6.83 | 169.80 | 24.86× | 0 / 4 |
| ltefield/valid/Check | 5.72 | 165.00 | 28.87× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.49 | 318.40 | 42.52× | 0 / 8 |
| ltfield/invalid/Check | 5.77 | 282.50 | 48.93× | 0 / 8 |
| ltfield/valid/AllIssues | 6.80 | 175.10 | 25.74× | 0 / 4 |
| ltfield/valid/Check | 5.76 | 165.60 | 28.75× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.37 | 393.50 | 53.41× | 0 / 8 |
| necsfield/invalid/Check | 5.62 | 316.00 | 56.27× | 0 / 7 |
| necsfield/valid/AllIssues | 6.67 | 288.20 | 43.24× | 0 / 5 |
| necsfield/valid/Check | 5.57 | 284.70 | 51.11× | 0 / 5 |
| nefield/invalid/AllIssues | 7.44 | 267.00 | 35.91× | 0 / 5 |
| nefield/invalid/Check | 5.69 | 232.10 | 40.80× | 0 / 5 |
| nefield/valid/AllIssues | 6.58 | 157.30 | 23.89× | 0 / 4 |
| nefield/valid/Check | 5.69 | 154.80 | 27.20× | 0 / 4 |
| required/invalid/AllIssues | 27.29 | 554.30 | 20.31× | 0 / 13 |
| required/invalid/Check | 25.79 | 445.20 | 17.26× | 0 / 11 |
| required/valid/AllIssues | 13.69 | 144.30 | 10.54× | 0 / 2 |
| required/valid/Check | 12.83 | 137.90 | 10.75× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.03× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 20.14× / 42.40× | 17.07× / 34.66× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.73× / 38.38× | 18.27× / 31.94× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.92× / 13.21× | 7.06× / 13.39× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.67× / 16.27× | 4.74× / 16.36× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.99× / 38.92× | 20.71× / 30.80× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.21× / 5.76× | 6.48× / 5.49× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.83× / 22.77× | 5.71× / 22.15× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.65× / 6.84× | 3.55× / 7.60× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.99× / 40.25× | 7.42× / 32.39× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 55.63× / 82.43× | 39.48× / 18.93× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.39× / 41.37× | 15.09× / 39.10× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.04× / 31.92× | 7.64× / 26.52× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.96× / 31.15× | 7.60× / 26.07× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.50× / 34.31× | 8.52× / 27.34× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.21× / — | 8.87× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.05× / 78.21× | 39.47× / 73.46× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.55× / 74.87× | 36.51× / 71.58× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.81× / 80.65× | 38.26× / 74.82× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.79× / 100.95× | 48.59× / 90.28× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.04× / 79.33× | 41.20× / 71.69× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 51.87× / 96.21× | 43.55× / 86.64× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.08× / 22.89× | 5.79× / 21.43× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.31× / 15.40× | 2.35× / 14.42× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.93× / 230.46× | 8.16× / 21.04× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.20× / 35.15× | 10.84× / 28.90× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.39× / 34.96× | 9.11× / 28.30× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.54× / 35.82× | 9.05× / 28.27× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.15× / 42.25× | 19.08× / 39.30× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.80× / 16.15× | 16.41× / 14.87× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.34× / 17.42× | 3.64× / 18.09× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.90× / 6.93× | 1.96× / 7.08× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.66× / 37.77× | 8.32× / 21.39× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.68× / 29.89× | 6.69× / 24.84× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.26× / 32.09× | 7.79× / 26.74× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.81× / 35.68× | 10.47× / 28.37× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.24× / 35.86× | 9.07× / 27.49× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.35× / 35.21× | 9.09× / 28.42× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.98× / 32.41× | 8.97× / 27.83× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.89× / 28.90× | 4.82× / 24.98× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.70× / 35.50× | 8.75× / 28.02× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.51× / — | 9.42× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.21× / 39.54× | 12.89× / 31.80× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.77× / 35.26× | 14.35× / 29.02× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 8.18× / 42.81× | 7.84× / 34.86× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.16× / — | 4.64× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.96× / 38.36× | 7.05× / 30.47× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.55× / 35.24× | 8.59× / 28.02× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.55× / 41.56× | 18.51× / 33.08× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.48× / 35.23× | 11.15× / 27.38× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.66× / 83.10× | 37.43× / 76.86× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.92× / 77.36× | 36.67× / 71.96× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.56× / 78.66× | 36.60× / 72.36× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.58× / 109.75× | 43.67× / 93.13× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.25× / 70.98× | 37.57× / 67.79× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.10× / 69.13× | 33.44× / 66.55× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.92× / 72.19× | 33.20× / 67.41× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.65× / 32.25× | 7.90× / 26.94× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.16× / 33.45× | 7.52× / 26.29× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.80× / 36.80× | 17.66× / 30.69× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.97× / 29.54× | 6.66× / 25.20× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.99× / 23.03× | 10.91× / 21.61× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.36× / 22.52× | 10.96× / 22.10× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 91.11 | 6.90× | 0 | False |
| Rules/gt/invalid/AllIssues | 63.97 | 21.04× | 2 | False |
| Maps/required/invalid/AllIssues | 60.51 | 9.07× | 0 | False |
| Times/gt/invalid/AllIssues | 53.64 | 18.43× | 1 | False |
| Maps/gt/invalid/AllIssues | 50.74 | 10.90× | 0 | False |
| Maps/dive/valid/AllIssues | 47.58 | 7.60× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.51 | 4.74× | 0 | False |
| Rules/email/valid/AllIssues | 42.37 | 15.09× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 154.60 | 7.15× | 1 | False |
| TestKeys/invalid/AllIssues | 151.90 | 10.90× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 131.90 | 29.01× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 116.30 | 6.75× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.90 | 8.09× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 97.20 | 9.76× | 1 | False |
| TestKeys/valid/AllIssues | 96.92 | 10.12× | 0 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 88.18 | 10.17× | 0 | False |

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
  --current-label 'Small map ordering' \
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
