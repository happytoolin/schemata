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
| dive/invalid | 21.26 | 546.20 | 25.69× | 1 / 19 |
| dive/valid | 2.80 | 346.80 | 123.68× | 0 / 11 |
| empty | 1.90 | 32.95 | 17.31× | 0 / 0 |
| integer_bounds/high | 2.34 | 277.10 | 118.47× | 0 / 8 |
| integer_bounds/low | 2.35 | 254.00 | 108.13× | 0 / 8 |
| integer_bounds/valid | 1.94 | 98.79 | 50.87× | 0 / 1 |
| length/invalid | 3.82 | 265.30 | 69.47× | 0 / 8 |
| length/valid | 5.12 | 86.17 | 16.83× | 0 / 1 |
| multiple_rules/valid | 4.57 | 148.20 | 32.44× | 0 / 1 |
| nested/invalid | 3.82 | 706.70 | 184.85× | 0 / 21 |
| nested/nil | 2.37 | 208.50 | 87.94× | 0 / 6 |
| nested/valid | 2.33 | 308.10 | 132.01× | 0 / 8 |
| required_pointers/nil | 3.59 | 535.00 | 149.19× | 0 / 16 |
| required_pointers/zero | 2.05 | 208.90 | 102.05× | 0 / 6 |
| required_slice/nil | 2.37 | 256.10 | 108.24× | 0 / 8 |
| required_slice/valid | 1.89 | 83.63 | 44.18× | 0 / 1 |
| required_values/invalid | 3.58 | 656.40 | 183.20× | 0 / 22 |
| required_values/valid | 2.05 | 155.80 | 76.00× | 0 / 3 |
| siblings/invalid | 2.46 | 328.00 | 133.44× | 0 / 11 |
| siblings/valid | 1.89 | 165.70 | 87.81× | 0 / 4 |
| slice_bounds/empty | 2.39 | 269.70 | 113.03× | 0 / 8 |
| slice_bounds/long | 2.42 | 285.60 | 118.11× | 0 / 8 |
| slice_bounds/valid | 1.91 | 107.60 | 56.28× | 0 / 1 |
| string_bounds/empty | 3.57 | 259.00 | 72.55× | 0 / 8 |
| string_bounds/long | 6.58 | 294.00 | 44.66× | 0 / 8 |
| string_bounds/valid | 4.88 | 106.20 | 21.78× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.47 | 435.80 | 67.34× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.54 | 281.40 | 62.05× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.21 | 140.70 | 27.01× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.45 | 134.20 | 30.19× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 102.70 | 2446.00 | 23.82× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.02 | 1631.00 | 324.64× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.19 | 836.00 | 30.75× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.65 | 547.10 | 117.73× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.45 | 353.60 | 54.86× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.51 | 206.40 | 45.78× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.61 | 69.95 | 12.48× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.55 | 65.28 | 14.34× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.70 | 371.40 | 48.26× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.64 | 234.70 | 41.62× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.04 | 95.75 | 13.61× | 0 / 1 |
| TestChangeTag/valid/Check | 5.67 | 93.43 | 16.49× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.70 | 439.50 | 17.10× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.81 | 302.60 | 12.20× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.67 | 156.40 | 9.98× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.57 | 150.40 | 10.32× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.95 | 425.50 | 53.50× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.46 | 274.70 | 42.56× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.68 | 140.90 | 18.36× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.55 | 135.70 | 20.73× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.31 | 663.80 | 90.79× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.64 | 521.20 | 92.46× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.65 | 370.70 | 55.73× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.64 | 366.10 | 64.93× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.40 | 687.90 | 92.91× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.63 | 518.50 | 92.10× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.77 | 375.30 | 55.43× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.59 | 364.40 | 65.16× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.28 | 1248.00 | 150.80× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.64 | 742.00 | 160.05× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.21 | 64.98 | 12.46× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.47 | 59.85 | 13.40× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.89 | 112.40 | 19.07× | 0 / 1 |
| TestDurationType/valid/Check | 4.70 | 104.20 | 22.18× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.56 | 420.80 | 64.18× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.81 | 278.10 | 57.82× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.76 | 139.90 | 24.28× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.79 | 135.70 | 28.34× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.59 | 418.50 | 63.52× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.85 | 276.30 | 56.99× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.77 | 141.50 | 24.52× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.92 | 136.30 | 27.71× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.71 | 645.30 | 96.20× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.86 | 478.60 | 98.58× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.94 | 300.60 | 50.57× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.88 | 298.90 | 61.29× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.69 | 583.30 | 87.14× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.72 | 425.10 | 90.10× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.85 | 263.90 | 45.14× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.73 | 251.50 | 53.13× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.23 | 3285.00 | 321.11× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.73 | 2971.00 | 628.25× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.25 | 1973.00 | 315.48× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.75 | 2004.00 | 422.34× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.56 | 4078.00 | 386.17× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.70 | 3816.00 | 811.40× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.28 | 2015.00 | 321.01× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.59 | 2025.00 | 441.08× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.69 | 3282.00 | 307.02× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.68 | 3012.00 | 643.31× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.23 | 1763.00 | 283.08× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.68 | 1751.00 | 374.47× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.15 | 4193.00 | 376.05× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.54 | 3955.00 | 871.53× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.28 | 1890.00 | 300.76× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.68 | 1894.00 | 405.05× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.64 | 446.30 | 25.30× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.34 | 291.80 | 20.35× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.14 | 162.10 | 6.45× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.76 | 156.80 | 6.33× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.15 | 425.50 | 52.21× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.59 | 282.00 | 42.79× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.84 | 144.70 | 18.46× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.52 | 138.80 | 21.29× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.56 | 350.40 | 53.41× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.55 | 189.10 | 41.57× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.64 | 86.46 | 15.33× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.60 | 83.99 | 18.25× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.17 | 567.30 | 33.04× | 0 / 16 |
| TestGtField/invalid/Check | 15.13 | 399.30 | 26.39× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.70 | 262.60 | 15.72× | 0 / 4 |
| TestGtField/valid/Check | 15.19 | 253.20 | 16.67× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.89 | 572.30 | 28.77× | 0 / 16 |
| TestGteField/invalid/Check | 17.67 | 420.60 | 23.80× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.74 | 239.40 | 16.24× | 0 / 4 |
| TestGteField/valid/Check | 13.50 | 233.70 | 17.31× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 172.30 | 3844.00 | 22.31× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.89 | 2383.00 | 487.02× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 133.10 | 25.61× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.44 | 127.40 | 28.71× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.94 | 507.10 | 73.05× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.03 | 357.70 | 71.17× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.03 | 201.90 | 33.47× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.08 | 199.70 | 39.31× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.80 | 385.30 | 56.63× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.67 | 226.00 | 48.44× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.85 | 90.87 | 15.54× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.62 | 83.62 | 18.10× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.76 | 420.50 | 30.56× | 0 / 12 |
| TestIsGt/invalid/Check | 12.31 | 252.60 | 20.52× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.44 | 115.10 | 8.56× | 0 / 1 |
| TestIsGt/valid/Check | 12.41 | 110.20 | 8.88× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.88 | 423.50 | 23.69× | 0 / 12 |
| TestIsGte/invalid/Check | 17.03 | 268.40 | 15.76× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.69 | 112.70 | 9.64× | 0 / 1 |
| TestIsGte/valid/Check | 10.49 | 110.40 | 10.52× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 13.88 | 424.40 | 30.58× | 0 / 12 |
| TestIsLt/invalid/Check | 12.50 | 271.40 | 21.71× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.34 | 121.90 | 9.14× | 0 / 1 |
| TestIsLt/valid/Check | 12.57 | 115.40 | 9.18× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.71 | 423.10 | 23.89× | 0 / 12 |
| TestIsLte/invalid/Check | 16.77 | 273.50 | 16.31× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.47 | 121.50 | 10.59× | 0 / 1 |
| TestIsLte/valid/Check | 10.58 | 120.30 | 11.37× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.13 | 518.90 | 72.80× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.30 | 368.30 | 69.49× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.05 | 192.90 | 31.89× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.97 | 191.90 | 38.63× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.53 | 381.70 | 58.47× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.55 | 229.80 | 50.47× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.64 | 95.36 | 16.90× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.59 | 89.45 | 19.50× | 0 / 1 |
| TestKeys/invalid/AllIssues | 155.60 | 1678.00 | 10.78× | 1 / 38 |
| TestKeys/invalid/Check | 21.76 | 1502.00 | 69.03× | 0 / 37 |
| TestKeys/valid/AllIssues | 101.10 | 978.10 | 9.67× | 0 / 22 |
| TestKeys/valid/Check | 82.45 | 998.40 | 12.11× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.89 | 389.50 | 56.55× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.71 | 231.60 | 49.12× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.87 | 90.19 | 15.35× | 0 / 1 |
| TestLenValidation/valid/Check | 4.65 | 84.87 | 18.26× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.69 | 343.90 | 60.42× | 0 / 8 |
| TestLookup/valid/Check | 4.65 | 345.60 | 74.26× | 0 / 8 |
| TestLtField/invalid/AllIssues | 16.99 | 568.90 | 33.48× | 0 / 16 |
| TestLtField/invalid/Check | 9.44 | 406.50 | 43.07× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.52 | 261.90 | 15.85× | 0 / 4 |
| TestLtField/valid/Check | 15.20 | 257.40 | 16.93× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.68 | 579.50 | 29.45× | 0 / 16 |
| TestLteField/invalid/Check | 10.81 | 425.40 | 39.35× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.70 | 248.10 | 16.88× | 0 / 4 |
| TestLteField/valid/Check | 13.55 | 244.00 | 18.01× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 96.74 | 967.60 | 10.00× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.44 | 893.20 | 27.53× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 51.04 | 887.70 | 17.39× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 35.78 | 871.40 | 24.35× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 43.23 | 319.20 | 7.38× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.19 | 321.00 | 9.67× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 77.87 | 513.40 | 6.59× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.99 | 460.40 | 15.88× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 43.01 | 329.80 | 7.67× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.22 | 320.00 | 10.25× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.58 | 96.59 | 8.34× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.67 | 91.81 | 11.98× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 120.90 | 793.80 | 6.57× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.07 | 744.90 | 25.62× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 80.83 | 600.90 | 7.43× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.97 | 590.60 | 10.19× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 43.55 | 476.10 | 10.93× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.24 | 420.30 | 15.43× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 37.59 | 296.00 | 7.87× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.03 | 285.10 | 9.19× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 77.89 | 590.20 | 7.58× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.95 | 542.50 | 19.41× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 43.72 | 343.10 | 7.85× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.04 | 337.80 | 9.37× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 41.40 | 258.50 | 6.24× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.00 | 251.20 | 8.37× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 67.48 | 486.10 | 7.20× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.87 | 436.50 | 15.66× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 38.22 | 308.80 | 8.08× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.74 | 301.50 | 9.50× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 81.49 | 535.00 | 6.57× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.35 | 485.20 | 16.53× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 81.99 | 583.60 | 7.12× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.85 | 529.40 | 16.62× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 44.88 | 377.90 | 8.42× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.41 | 383.50 | 11.48× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 77.25 | 824.80 | 10.68× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.32 | 794.20 | 27.09× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 77.17 | 542.80 | 7.03× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.25 | 489.90 | 17.98× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.20 | 834.60 | 8.25× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.37 | 785.70 | 22.21× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 76.45 | 547.00 | 7.16× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.17 | 503.10 | 17.86× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.47 | 394.40 | 60.94× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.64 | 240.10 | 51.76× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.77 | 105.50 | 18.27× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.63 | 101.50 | 21.94× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.72 | 418.40 | 62.26× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.66 | 254.50 | 54.58× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.87 | 120.30 | 20.49× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.65 | 116.60 | 25.06× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.53 | 390.60 | 59.85× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.65 | 232.10 | 49.92× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.83 | 96.43 | 16.53× | 0 / 1 |
| TestMinValidation/valid/Check | 4.66 | 94.40 | 20.26× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.50 | 1062.00 | 34.82× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.82 | 627.20 | 130.02× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.55 | 465.90 | 71.14× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.87 | 461.30 | 94.74× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.83 | 523.60 | 76.62× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.82 | 373.60 | 77.46× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.93 | 274.40 | 46.30× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.79 | 266.90 | 55.70× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.66 | 340.40 | 51.09× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.57 | 188.60 | 41.25× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.58 | 117.70 | 21.11× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.58 | 112.40 | 24.56× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.04 | 460.70 | 50.97× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.98 | 310.00 | 44.40× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.99 | 155.10 | 8.17× | 0 / 1 |
| TestOmitZero/valid/Check | 18.50 | 149.70 | 8.09× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.65 | 278.50 | 41.85× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.79 | 230.60 | 48.17× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.88 | 75.08 | 12.76× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.76 | 69.45 | 14.60× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.71 | 396.00 | 58.97× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.69 | 251.50 | 53.65× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.86 | 112.20 | 19.15× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.68 | 106.80 | 22.83× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.79 | 422.00 | 62.12× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.81 | 276.70 | 57.54× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.72 | 57.09 | 9.99× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.57 | 51.07 | 11.18× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.67 | 120.20 | 21.22× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.59 | 112.70 | 24.56× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.62 | 677.70 | 102.29× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.86 | 536.90 | 110.47× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.68 | 501.70 | 75.07× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.62 | 454.90 | 98.42× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.75 | 311.40 | 54.18× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.77 | 304.70 | 63.88× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.75 | 365.10 | 54.06× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.71 | 215.40 | 45.77× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.82 | 86.38 | 14.84× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.67 | 82.04 | 17.57× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.80 | 707.50 | 104.04× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.78 | 559.50 | 117.12× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.92 | 260.00 | 43.90× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.92 | 254.10 | 51.70× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.35 | 1985.00 | 312.70× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.43 | 2018.00 | 371.64× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.60 | 1786.00 | 207.72× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.50 | 1576.00 | 286.39× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.09 | 695.30 | 98.04× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.99 | 677.20 | 113.15× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.87 | 318.50 | 54.23× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.75 | 311.20 | 65.52× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.84 | 307.30 | 52.64× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.74 | 305.60 | 64.42× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.59 | 619.00 | 93.89× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.80 | 457.40 | 95.23× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.56 | 432.50 | 65.91× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.79 | 280.30 | 58.48× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.63 | 140.90 | 25.02× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.61 | 135.30 | 29.35× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.51 | 430.80 | 66.19× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.59 | 276.20 | 60.20× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.70 | 141.80 | 24.89× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.74 | 134.70 | 28.41× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.52 | 2099.00 | 220.41× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.62 | 1201.00 | 259.96× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.29 | 372.50 | 59.24× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.91 | 360.10 | 73.31× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.59 | 3292.00 | 284.04× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.57 | 1837.00 | 402.06× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.31 | 461.60 | 73.17× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.76 | 457.60 | 96.20× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.28 | 2190.00 | 235.97× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.54 | 1234.00 | 271.51× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.16 | 349.20 | 56.70× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.71 | 352.60 | 74.86× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.10 | 1139.00 | 7.11× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.34 | 1087.00 | 20.38× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 93.04 | 912.60 | 9.81× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.04 | 909.80 | 13.99× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.70 | 385.10 | 57.48× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.66 | 237.80 | 51.07× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.77 | 383.20 | 49.32× | 0 / 12 |
| TestTranslations/invalid/Check | 5.54 | 236.10 | 42.62× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.97 | 479.80 | 68.81× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.75 | 271.20 | 57.08× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.83 | 194.90 | 33.44× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.87 | 191.20 | 39.29× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.61 | 188.10 | 28.47× | 0 / 3 |
| eq/invalid/Check | 4.71 | 166.50 | 35.34× | 0 / 3 |
| eq/valid/AllIssues | 5.76 | 53.49 | 9.29× | 0 / 0 |
| eq/valid/Check | 4.68 | 49.30 | 10.53× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.64 | 188.70 | 28.40× | 0 / 3 |
| eqfield/invalid/Check | 4.63 | 162.00 | 34.98× | 0 / 3 |
| eqfield/valid/AllIssues | 5.90 | 51.62 | 8.75× | 0 / 0 |
| eqfield/valid/Check | 4.79 | 48.42 | 10.12× | 0 / 0 |
| gt/invalid/AllIssues | 6.65 | 187.70 | 28.24× | 0 / 3 |
| gt/invalid/Check | 4.67 | 167.40 | 35.88× | 0 / 3 |
| gt/valid/AllIssues | 5.75 | 53.54 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.66 | 48.98 | 10.52× | 0 / 0 |
| gte/invalid/AllIssues | 6.68 | 189.40 | 28.33× | 0 / 3 |
| gte/invalid/Check | 4.65 | 167.30 | 35.98× | 0 / 3 |
| gte/valid/AllIssues | 5.80 | 69.80 | 12.04× | 0 / 0 |
| gte/valid/Check | 4.64 | 64.63 | 13.92× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.63 | 185.10 | 27.91× | 0 / 3 |
| gtefield/invalid/Check | 4.70 | 163.50 | 34.82× | 0 / 3 |
| gtefield/valid/AllIssues | 5.80 | 53.02 | 9.14× | 0 / 0 |
| gtefield/valid/Check | 4.65 | 47.43 | 10.20× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.60 | 188.60 | 28.59× | 0 / 3 |
| gtfield/invalid/Check | 4.64 | 162.00 | 34.88× | 0 / 3 |
| gtfield/valid/AllIssues | 5.79 | 51.68 | 8.93× | 0 / 0 |
| gtfield/valid/Check | 4.67 | 46.97 | 10.05× | 0 / 0 |
| len/invalid/AllIssues | 6.74 | 188.40 | 27.94× | 0 / 3 |
| len/invalid/Check | 4.66 | 164.90 | 35.42× | 0 / 3 |
| len/valid/AllIssues | 5.77 | 54.17 | 9.39× | 0 / 0 |
| len/valid/Check | 4.68 | 48.62 | 10.39× | 0 / 0 |
| lt/invalid/AllIssues | 6.77 | 194.90 | 28.78× | 0 / 3 |
| lt/invalid/Check | 4.65 | 177.20 | 38.11× | 0 / 3 |
| lt/valid/AllIssues | 5.80 | 63.06 | 10.86× | 0 / 0 |
| lt/valid/Check | 4.68 | 58.61 | 12.53× | 0 / 0 |
| lte/invalid/AllIssues | 6.74 | 190.40 | 28.23× | 0 / 3 |
| lte/invalid/Check | 4.61 | 174.20 | 37.78× | 0 / 3 |
| lte/valid/AllIssues | 5.74 | 62.66 | 10.92× | 0 / 0 |
| lte/valid/Check | 4.68 | 58.20 | 12.45× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.67 | 187.70 | 28.12× | 0 / 3 |
| ltefield/invalid/Check | 4.67 | 167.50 | 35.89× | 0 / 3 |
| ltefield/valid/AllIssues | 5.76 | 51.26 | 8.89× | 0 / 0 |
| ltefield/valid/Check | 4.72 | 46.62 | 9.87× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.68 | 189.20 | 28.32× | 0 / 3 |
| ltfield/invalid/Check | 4.67 | 165.10 | 35.37× | 0 / 3 |
| ltfield/valid/AllIssues | 5.80 | 51.57 | 8.89× | 0 / 0 |
| ltfield/valid/Check | 4.72 | 46.37 | 9.83× | 0 / 0 |
| max/invalid/AllIssues | 6.71 | 200.20 | 29.82× | 0 / 3 |
| max/invalid/Check | 4.66 | 179.80 | 38.58× | 0 / 3 |
| max/valid/AllIssues | 5.74 | 64.66 | 11.26× | 0 / 0 |
| max/valid/Check | 4.68 | 60.27 | 12.87× | 0 / 0 |
| min/invalid/AllIssues | 6.79 | 204.30 | 30.10× | 0 / 3 |
| min/invalid/Check | 4.67 | 181.80 | 38.95× | 0 / 3 |
| min/valid/AllIssues | 6.42 | 67.32 | 10.49× | 0 / 0 |
| min/valid/Check | 4.68 | 62.57 | 13.37× | 0 / 0 |
| ne/invalid/AllIssues | 6.71 | 189.10 | 28.18× | 0 / 3 |
| ne/invalid/Check | 4.63 | 165.30 | 35.71× | 0 / 3 |
| ne/valid/AllIssues | 5.80 | 54.32 | 9.37× | 0 / 0 |
| ne/valid/Check | 4.72 | 50.12 | 10.62× | 0 / 0 |
| nefield/invalid/AllIssues | 6.58 | 188.00 | 28.57× | 0 / 3 |
| nefield/invalid/Check | 4.68 | 166.10 | 35.45× | 0 / 3 |
| nefield/valid/AllIssues | 5.85 | 51.55 | 8.82× | 0 / 0 |
| nefield/valid/Check | 4.66 | 47.68 | 10.22× | 0 / 0 |
| omitempty/valid/AllIssues | 5.82 | 45.53 | 7.83× | 0 / 0 |
| omitempty/valid/Check | 4.68 | 40.60 | 8.68× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.80 | 498.30 | 73.31× | 0 / 12 |
| excluded_if/invalid/Check | 4.84 | 381.80 | 78.87× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.89 | 232.90 | 39.56× | 0 / 3 |
| excluded_if/valid/Check | 4.81 | 229.10 | 47.59× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.79 | 489.30 | 72.02× | 0 / 12 |
| excluded_unless/invalid/Check | 4.77 | 365.40 | 76.57× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.85 | 216.60 | 37.00× | 0 / 3 |
| excluded_unless/valid/Check | 4.80 | 212.70 | 44.27× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.81 | 490.90 | 72.06× | 0 / 12 |
| excluded_with/invalid/Check | 4.73 | 384.80 | 81.40× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.88 | 228.60 | 38.86× | 0 / 3 |
| excluded_with/valid/Check | 4.78 | 222.70 | 46.57× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.79 | 600.70 | 88.49× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.77 | 488.70 | 102.45× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.84 | 281.00 | 48.15× | 0 / 4 |
| excluded_with_all/valid/Check | 4.74 | 276.70 | 58.35× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.83 | 478.20 | 69.99× | 0 / 12 |
| excluded_without/invalid/Check | 4.74 | 364.70 | 77.01× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.86 | 238.20 | 40.68× | 0 / 3 |
| excluded_without/valid/Check | 4.72 | 237.90 | 50.45× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.79 | 575.00 | 84.68× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.76 | 456.40 | 95.92× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.86 | 254.20 | 43.36× | 0 / 3 |
| excluded_without_all/valid/Check | 4.70 | 247.00 | 52.52× | 0 / 3 |
| required_if/invalid/AllIssues | 6.74 | 516.40 | 76.62× | 0 / 12 |
| required_if/invalid/Check | 5.03 | 393.00 | 78.07× | 0 / 9 |
| required_if/valid/AllIssues | 5.88 | 219.70 | 37.36× | 0 / 2 |
| required_if/valid/Check | 4.71 | 213.30 | 45.24× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.81 | 482.00 | 70.78× | 0 / 12 |
| required_unless/invalid/Check | 4.75 | 370.20 | 77.87× | 0 / 9 |
| required_unless/valid/AllIssues | 5.87 | 217.00 | 36.94× | 0 / 3 |
| required_unless/valid/Check | 4.76 | 214.40 | 45.00× | 0 / 3 |
| required_with/invalid/AllIssues | 6.70 | 494.10 | 73.77× | 0 / 12 |
| required_with/invalid/Check | 4.73 | 372.70 | 78.86× | 0 / 9 |
| required_with/valid/AllIssues | 5.80 | 215.70 | 37.19× | 0 / 3 |
| required_with/valid/Check | 4.72 | 214.80 | 45.46× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.67 | 658.10 | 98.65× | 0 / 15 |
| required_with_all/invalid/Check | 4.88 | 538.00 | 110.36× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.88 | 254.50 | 43.25× | 0 / 3 |
| required_with_all/valid/Check | 4.72 | 249.70 | 52.90× | 0 / 3 |
| required_without/invalid/AllIssues | 6.88 | 472.80 | 68.73× | 0 / 11 |
| required_without/invalid/Check | 4.93 | 351.50 | 71.27× | 0 / 8 |
| required_without/valid/AllIssues | 6.12 | 233.90 | 38.22× | 0 / 3 |
| required_without/valid/Check | 4.97 | 223.10 | 44.88× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.63 | 447.00 | 67.46× | 0 / 12 |
| required_without_all/invalid/Check | 4.63 | 330.80 | 71.49× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.84 | 199.00 | 34.06× | 0 / 4 |
| required_without_all/valid/Check | 4.70 | 193.30 | 41.15× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.75 | 464.00 | 68.74× | 0 / 11 |
| skip_unless/invalid/Check | 4.74 | 342.30 | 72.17× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.85 | 200.60 | 34.29× | 0 / 2 |
| skip_unless/valid/Check | 4.72 | 196.30 | 41.62× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 94.91 | 642.70 | 6.77× | 0 / 14 |
| dive/invalid/Check | 33.36 | 585.50 | 17.55× | 0 / 13 |
| dive/valid/AllIssues | 49.91 | 369.80 | 7.41× | 0 / 7 |
| dive/valid/Check | 36.57 | 364.40 | 9.96× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.53 | 342.20 | 52.38× | 0 / 8 |
| excluded_with/invalid/Check | 4.59 | 297.00 | 64.76× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.79 | 173.00 | 29.85× | 0 / 2 |
| excluded_with/valid/Check | 4.71 | 168.60 | 35.83× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.50 | 460.30 | 70.83× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.60 | 409.50 | 89.00× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.87 | 231.50 | 39.42× | 0 / 3 |
| excluded_with_all/valid/Check | 4.74 | 230.10 | 48.53× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.54 | 336.80 | 51.53× | 0 / 8 |
| excluded_without/invalid/Check | 4.60 | 283.50 | 61.67× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.89 | 163.60 | 27.75× | 0 / 2 |
| excluded_without/valid/Check | 4.71 | 160.60 | 34.08× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.63 | 455.60 | 68.69× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.56 | 396.50 | 87.03× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.91 | 181.30 | 30.69× | 0 / 2 |
| excluded_without_all/valid/Check | 4.73 | 178.60 | 37.73× | 0 / 2 |
| gt/invalid/AllIssues | 50.60 | 554.90 | 10.97× | 0 / 12 |
| gt/invalid/Check | 17.39 | 509.90 | 29.32× | 0 / 11 |
| gt/valid/AllIssues | 15.84 | 170.90 | 10.79× | 0 / 2 |
| gt/valid/Check | 13.22 | 164.60 | 12.45× | 0 / 2 |
| gte/invalid/AllIssues | 6.60 | 208.40 | 31.59× | 0 / 4 |
| gte/invalid/Check | 4.62 | 160.30 | 34.70× | 0 / 3 |
| gte/valid/AllIssues | 5.61 | 49.73 | 8.86× | 0 / 0 |
| gte/valid/Check | 4.68 | 44.44 | 9.49× | 0 / 0 |
| len/invalid/AllIssues | 32.28 | 420.50 | 13.03× | 0 / 9 |
| len/invalid/Check | 13.77 | 367.60 | 26.70× | 0 / 8 |
| len/valid/AllIssues | 5.85 | 49.72 | 8.50× | 0 / 0 |
| len/valid/Check | 4.77 | 45.37 | 9.50× | 0 / 0 |
| lt/invalid/AllIssues | 6.49 | 204.80 | 31.55× | 0 / 4 |
| lt/invalid/Check | 4.70 | 159.90 | 34.01× | 0 / 3 |
| lte/invalid/AllIssues | 6.74 | 211.00 | 31.29× | 0 / 4 |
| lte/invalid/Check | 4.74 | 157.90 | 33.31× | 0 / 3 |
| min/invalid/AllIssues | 6.62 | 215.70 | 32.56× | 0 / 4 |
| min/invalid/Check | 4.80 | 161.40 | 33.64× | 0 / 3 |
| min/valid/AllIssues | 5.83 | 49.85 | 8.55× | 0 / 0 |
| min/valid/Check | 4.83 | 45.70 | 9.46× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.86 | 226.00 | 32.95× | 0 / 4 |
| omitempty/invalid/Check | 4.77 | 178.40 | 37.41× | 0 / 3 |
| omitempty/valid/AllIssues | 5.87 | 48.23 | 8.21× | 0 / 0 |
| omitempty/valid/Check | 4.78 | 44.53 | 9.32× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.61 | 229.70 | 34.76× | 0 / 4 |
| omitzero/invalid/Check | 4.62 | 181.60 | 39.26× | 0 / 3 |
| omitzero/valid/AllIssues | 5.80 | 46.59 | 8.03× | 0 / 0 |
| omitzero/valid/Check | 4.80 | 41.15 | 8.57× | 0 / 0 |
| required/invalid/AllIssues | 62.75 | 562.80 | 8.97× | 0 / 12 |
| required/invalid/Check | 22.86 | 515.50 | 22.55× | 0 / 11 |
| required/valid/AllIssues | 5.84 | 43.51 | 7.44× | 0 / 0 |
| required/valid/Check | 4.64 | 38.94 | 8.39× | 0 / 0 |
| required_if/invalid/AllIssues | 6.78 | 373.00 | 55.04× | 0 / 8 |
| required_if/invalid/Check | 4.74 | 330.70 | 69.77× | 0 / 7 |
| required_if/valid/AllIssues | 6.71 | 196.20 | 29.23× | 0 / 2 |
| required_if/valid/Check | 4.68 | 189.80 | 40.55× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.49 | 320.50 | 49.40× | 0 / 7 |
| required_unless/invalid/Check | 4.60 | 273.30 | 59.44× | 0 / 6 |
| required_unless/valid/AllIssues | 5.82 | 180.90 | 31.08× | 0 / 2 |
| required_unless/valid/Check | 4.78 | 179.70 | 37.62× | 0 / 2 |
| required_with/invalid/AllIssues | 6.53 | 363.50 | 55.64× | 0 / 9 |
| required_with/invalid/Check | 4.59 | 324.50 | 70.68× | 0 / 8 |
| required_with/valid/AllIssues | 5.82 | 186.60 | 32.07× | 0 / 2 |
| required_with/valid/Check | 4.66 | 174.40 | 37.40× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.52 | 362.70 | 55.65× | 0 / 9 |
| required_with_all/invalid/Check | 4.62 | 312.90 | 67.76× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.83 | 184.00 | 31.59× | 0 / 2 |
| required_with_all/valid/Check | 4.74 | 183.60 | 38.78× | 0 / 2 |
| required_without/valid/AllIssues | 5.79 | 173.60 | 29.97× | 0 / 2 |
| required_without/valid/Check | 4.67 | 168.60 | 36.08× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.75 | 189.30 | 32.90× | 0 / 2 |
| required_without_all/valid/Check | 4.64 | 186.80 | 40.27× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.51 | 359.90 | 55.27× | 0 / 9 |
| skip_unless/invalid/Check | 4.55 | 308.50 | 67.82× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.78 | 167.70 | 28.99× | 0 / 1 |
| skip_unless/valid/Check | 4.70 | 162.10 | 34.50× | 0 / 1 |
| unique/invalid/AllIssues | 39.23 | 410.00 | 10.45× | 0 / 8 |
| unique/invalid/Check | 37.96 | 345.80 | 9.11× | 0 / 7 |
| unique/valid/AllIssues | 35.84 | 250.40 | 6.99× | 0 / 4 |
| unique/valid/Check | 34.59 | 244.80 | 7.08× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.48 | 548.80 | 73.36× | 0 / 14 |
| eqcsfield/invalid/Check | 5.69 | 426.50 | 74.96× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.79 | 195.30 | 28.74× | 0 / 2 |
| eqcsfield/valid/Check | 5.64 | 190.30 | 33.75× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.43 | 320.20 | 43.07× | 0 / 8 |
| eqfield/invalid/Check | 5.63 | 281.30 | 49.94× | 0 / 8 |
| eqfield/valid/AllIssues | 6.65 | 132.70 | 19.96× | 0 / 2 |
| eqfield/valid/Check | 5.67 | 130.40 | 23.00× | 0 / 2 |
| gt/invalid/AllIssues | 61.71 | 958.00 | 15.52× | 1 / 31 |
| gt/invalid/Check | 17.20 | 851.90 | 49.53× | 0 / 28 |
| gt/valid/AllIssues | 25.78 | 118.00 | 4.58× | 0 / 1 |
| gt/valid/Check | 24.91 | 112.50 | 4.52× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.41 | 550.40 | 74.29× | 0 / 14 |
| gtcsfield/invalid/Check | 5.66 | 428.00 | 75.62× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.62 | 290.70 | 43.93× | 0 / 5 |
| gtcsfield/valid/Check | 5.67 | 283.40 | 49.95× | 0 / 5 |
| gte/invalid/AllIssues | 31.65 | 272.30 | 8.60× | 0 / 4 |
| gte/invalid/Check | 31.26 | 227.50 | 7.28× | 0 / 4 |
| gte/valid/AllIssues | 31.83 | 134.60 | 4.23× | 0 / 1 |
| gte/valid/Check | 31.62 | 129.70 | 4.10× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.32 | 538.70 | 73.62× | 0 / 14 |
| gtecsfield/invalid/Check | 5.60 | 439.30 | 78.42× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.69 | 296.50 | 44.32× | 0 / 5 |
| gtecsfield/valid/Check | 5.80 | 292.10 | 50.39× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.42 | 316.90 | 42.68× | 0 / 8 |
| gtefield/invalid/Check | 5.69 | 278.70 | 48.95× | 0 / 8 |
| gtefield/valid/AllIssues | 6.67 | 171.60 | 25.71× | 0 / 4 |
| gtefield/valid/Check | 5.72 | 166.50 | 29.12× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.43 | 318.50 | 42.84× | 0 / 8 |
| gtfield/invalid/Check | 5.68 | 278.60 | 49.01× | 0 / 8 |
| gtfield/valid/AllIssues | 6.79 | 171.00 | 25.18× | 0 / 4 |
| gtfield/valid/Check | 5.74 | 166.10 | 28.94× | 0 / 4 |
| lt/invalid/AllIssues | 31.81 | 266.80 | 8.39× | 0 / 4 |
| lt/invalid/Check | 31.27 | 220.30 | 7.05× | 0 / 4 |
| lt/valid/AllIssues | 31.99 | 134.20 | 4.20× | 0 / 1 |
| lt/valid/Check | 31.80 | 126.10 | 3.97× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.37 | 557.70 | 75.65× | 0 / 14 |
| ltcsfield/invalid/Check | 5.76 | 431.60 | 74.93× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.63 | 295.80 | 44.64× | 0 / 5 |
| ltcsfield/valid/Check | 5.74 | 285.60 | 49.76× | 0 / 5 |
| lte/invalid/AllIssues | 31.95 | 271.90 | 8.51× | 0 / 4 |
| lte/invalid/Check | 31.92 | 237.50 | 7.44× | 0 / 4 |
| lte/valid/AllIssues | 32.32 | 135.10 | 4.18× | 0 / 1 |
| lte/valid/Check | 32.39 | 131.70 | 4.07× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.37 | 554.90 | 75.27× | 0 / 14 |
| ltecsfield/invalid/Check | 5.71 | 438.60 | 76.85× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.76 | 294.90 | 43.60× | 0 / 5 |
| ltecsfield/valid/Check | 5.87 | 296.70 | 50.59× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.57 | 331.90 | 43.87× | 0 / 8 |
| ltefield/invalid/Check | 5.75 | 280.30 | 48.74× | 0 / 8 |
| ltefield/valid/AllIssues | 6.76 | 175.50 | 25.96× | 0 / 4 |
| ltefield/valid/Check | 5.78 | 167.80 | 29.05× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.57 | 325.40 | 42.96× | 0 / 8 |
| ltfield/invalid/Check | 5.87 | 286.00 | 48.70× | 0 / 8 |
| ltfield/valid/AllIssues | 6.81 | 175.00 | 25.71× | 0 / 4 |
| ltfield/valid/Check | 5.81 | 167.70 | 28.86× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.46 | 402.30 | 53.93× | 0 / 8 |
| necsfield/invalid/Check | 5.72 | 319.00 | 55.79× | 0 / 7 |
| necsfield/valid/AllIssues | 6.68 | 294.90 | 44.13× | 0 / 5 |
| necsfield/valid/Check | 5.70 | 290.70 | 50.99× | 0 / 5 |
| nefield/invalid/AllIssues | 7.51 | 267.80 | 35.67× | 0 / 5 |
| nefield/invalid/Check | 5.78 | 230.70 | 39.93× | 0 / 5 |
| nefield/valid/AllIssues | 6.66 | 160.60 | 24.12× | 0 / 4 |
| nefield/valid/Check | 5.69 | 156.40 | 27.47× | 0 / 4 |
| required/invalid/AllIssues | 27.48 | 561.20 | 20.42× | 0 / 13 |
| required/invalid/Check | 26.11 | 454.90 | 17.42× | 0 / 11 |
| required/valid/AllIssues | 13.71 | 145.50 | 10.61× | 0 / 2 |
| required/valid/Check | 12.76 | 139.20 | 10.91× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.49× / — | 3.04× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.82× / 41.99× | 16.84× / 35.73× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.73× / 38.05× | 18.74× / 32.86× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.11× / 13.27× | 6.94× / 14.01× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.82× / 16.56× | 4.83× / 16.31× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.67× / 38.38× | 20.27× / 30.89× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.23× / 5.47× | 6.52× / 5.42× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.88× / 22.88× | 5.89× / 22.02× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.70× / 6.95× | 3.57× / 7.52× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.91× / 40.99× | 7.72× / 31.84× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 53.35× / 78.23× | 41.19× / 19.58× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.86× / 41.48× | 15.70× / 39.99× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.08× / 31.21× | 7.67× / 26.53× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.09× / 30.06× | 7.65× / 25.70× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.71× / 33.87× | 8.67× / 27.56× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.20× / — | 9.12× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.59× / 78.87× | 39.56× / 73.31× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 44.27× / 76.57× | 37.00× / 72.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 46.57× / 81.40× | 38.86× / 72.06× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.35× / 102.45× | 48.15× / 88.49× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.45× / 77.01× | 40.68× / 69.99× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.52× / 95.92× | 43.36× / 84.68× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.21× / 22.41× | 6.01× / 21.26× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.25× / 15.36× | 2.42× / 14.68× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.82× / 224.50× | 8.06× / 16.37× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 11.91× / 35.78× | 10.78× / 28.89× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.48× / 35.88× | 9.12× / 28.46× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.54× / 35.69× | 9.12× / 28.04× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.47× / 44.04× | 18.90× / 37.78× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.37× / 15.27× | 16.17× / 14.58× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.35× / 17.54× | 3.66× / 18.20× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.88× / 6.92× | 1.97× / 6.96× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.65× / 38.37× | 8.58× / 20.96× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.79× / 30.63× | 6.40× / 24.91× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.09× / 31.74× | 7.82× / 26.66× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.25× / 35.13× | 10.49× / 28.69× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.47× / 36.21× | 9.07× / 27.51× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.39× / 35.94× | 9.11× / 27.73× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.74× / 31.79× | 9.03× / 27.56× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.71× / 28.28× | 4.71× / 24.53× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.88× / 35.53× | 8.73× / 27.58× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.55× / — | 9.51× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.65× / 39.58× | 12.66× / 31.46× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.52× / 35.36× | 14.40× / 29.81× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.54× / 42.92× | 7.24× / 34.03× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.28× / — | 4.54× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.02× / 38.04× | 6.78× / 29.97× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.56× / 35.68× | 8.65× / 27.84× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.55× / 41.09× | 18.57× / 33.05× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 14.14× / 34.51× | 11.39× / 26.81× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.24× / 78.07× | 37.36× / 76.62× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 45.00× / 77.87× | 36.94× / 70.78× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.46× / 78.86× | 37.19× / 73.77× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 52.90× / 110.36× | 43.25× / 98.65× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 44.88× / 71.27× | 38.22× / 68.73× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.15× / 71.49× | 34.06× / 67.46× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.62× / 72.17× | 34.29× / 68.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.76× / 32.99× | 7.86× / 26.55× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.16× / 33.87× | 7.61× / 25.86× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.27× / 35.94× | 18.24× / 30.77× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.87× / 29.52× | 6.76× / 24.86× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.99× / 23.06× | 10.90× / 22.17× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.12× / 22.88× | 10.96× / 22.07× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.47%** of runtime statements. The union with the new upstream and core tests covers **97.47%** (0 additional statements out of 672). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 94.91 | 6.77× | 0 | False |
| Rules/gt/invalid/AllIssues | 80.88 | 16.37× | 2 | False |
| Maps/required/invalid/AllIssues | 62.75 | 8.97× | 0 | False |
| Times/gt/invalid/AllIssues | 61.71 | 15.52× | 1 | False |
| Maps/gt/invalid/AllIssues | 50.60 | 10.97× | 0 | False |
| Maps/dive/valid/AllIssues | 49.91 | 7.41× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.40 | 4.83× | 0 | False |
| Rules/email/valid/AllIssues | 40.84 | 15.70× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestInterfaceErrValidation/invalid/AllIssues | 172.30 | 22.31× | 6 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 160.10 | 7.11× | 1 | False |
| TestKeys/invalid/AllIssues | 155.60 | 10.78× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 120.90 | 6.57× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 102.70 | 23.82× | 3 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.20 | 8.25× | 1 | False |
| TestKeys/valid/AllIssues | 101.10 | 9.67× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 96.74 | 10.00× | 1 | False |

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
  --current-label 'Map entry path reuse' \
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
