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
| dive/invalid | 21.79 | 525.80 | 24.13× | 1 / 19 |
| dive/valid | 2.84 | 347.80 | 122.64× | 0 / 11 |
| empty | 1.91 | 33.32 | 17.43× | 0 / 0 |
| integer_bounds/high | 2.32 | 270.20 | 116.37× | 0 / 8 |
| integer_bounds/low | 2.34 | 249.70 | 106.76× | 0 / 8 |
| integer_bounds/valid | 1.90 | 99.35 | 52.23× | 0 / 1 |
| length/invalid | 3.73 | 259.50 | 69.55× | 0 / 8 |
| length/valid | 5.17 | 83.89 | 16.23× | 0 / 1 |
| multiple_rules/valid | 4.45 | 150.30 | 33.77× | 0 / 1 |
| nested/invalid | 3.79 | 717.60 | 189.59× | 0 / 21 |
| nested/nil | 2.43 | 204.80 | 84.21× | 0 / 6 |
| nested/valid | 2.28 | 312.10 | 136.89× | 0 / 8 |
| required_pointers/nil | 3.56 | 525.20 | 147.53× | 0 / 16 |
| required_pointers/zero | 2.02 | 204.80 | 101.29× | 0 / 6 |
| required_slice/nil | 2.46 | 259.00 | 105.33× | 0 / 8 |
| required_slice/valid | 1.87 | 81.71 | 43.79× | 0 / 1 |
| required_values/invalid | 3.56 | 647.40 | 181.75× | 0 / 22 |
| required_values/valid | 2.07 | 154.00 | 74.47× | 0 / 3 |
| siblings/invalid | 2.47 | 326.80 | 132.47× | 0 / 11 |
| siblings/valid | 1.87 | 160.40 | 85.59× | 0 / 4 |
| slice_bounds/empty | 2.32 | 263.50 | 113.53× | 0 / 8 |
| slice_bounds/long | 2.30 | 293.70 | 127.53× | 0 / 8 |
| slice_bounds/valid | 1.89 | 108.80 | 57.51× | 0 / 1 |
| string_bounds/empty | 3.55 | 255.60 | 72.00× | 0 / 8 |
| string_bounds/long | 6.63 | 290.00 | 43.71× | 0 / 8 |
| string_bounds/valid | 4.87 | 102.20 | 20.99× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.41 | 437.20 | 68.16× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.57 | 276.20 | 60.44× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.35 | 141.10 | 26.39× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.51 | 138.30 | 30.67× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 54.32 | 2521.00 | 46.41× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.09 | 1695.00 | 333.27× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.19 | 813.90 | 29.93× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.83 | 578.00 | 119.54× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.56 | 360.50 | 54.93× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.54 | 210.80 | 46.39× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.64 | 69.55 | 12.33× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.54 | 65.10 | 14.33× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.75 | 378.90 | 48.88× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.63 | 237.10 | 42.09× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.04 | 97.21 | 13.81× | 0 / 1 |
| TestChangeTag/valid/Check | 5.70 | 93.23 | 16.37× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.49 | 448.70 | 17.60× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.38 | 298.30 | 12.24× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.75 | 160.20 | 10.17× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.53 | 153.50 | 10.56× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.02 | 424.60 | 52.98× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.59 | 282.20 | 42.84× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.78 | 145.20 | 18.67× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.45 | 140.50 | 21.80× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.40 | 696.90 | 94.19× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.73 | 520.50 | 90.77× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.71 | 385.80 | 57.54× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.80 | 375.80 | 64.83× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.44 | 698.30 | 93.91× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.62 | 514.30 | 91.53× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.71 | 384.30 | 57.30× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.73 | 379.20 | 66.22× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.37 | 1268.00 | 151.46× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.71 | 745.20 | 158.28× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.24 | 65.30 | 12.47× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.50 | 59.88 | 13.31× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.95 | 115.10 | 19.35× | 0 / 1 |
| TestDurationType/valid/Check | 4.74 | 105.30 | 22.23× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.61 | 424.40 | 64.19× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.84 | 280.50 | 57.95× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.82 | 142.40 | 24.48× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.76 | 140.70 | 29.55× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.66 | 427.70 | 64.18× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.86 | 281.20 | 57.82× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.83 | 144.10 | 24.70× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.98 | 138.10 | 27.74× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.78 | 656.50 | 96.84× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.86 | 479.90 | 98.81× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.97 | 305.10 | 51.13× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.86 | 302.60 | 62.26× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.82 | 589.30 | 86.42× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.76 | 424.60 | 89.13× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.90 | 264.90 | 44.88× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.83 | 256.90 | 53.21× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.17 | 3239.00 | 318.49× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.84 | 3004.00 | 620.02× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.26 | 1949.00 | 311.29× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.78 | 1972.00 | 412.72× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.57 | 4070.00 | 385.05× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.70 | 3815.00 | 811.18× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.20 | 1982.00 | 319.68× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.48 | 1970.00 | 439.93× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.73 | 3267.00 | 304.47× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.64 | 2998.00 | 645.43× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.21 | 1777.00 | 286.38× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.65 | 1762.00 | 378.60× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.23 | 4157.00 | 370.17× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.69 | 3919.00 | 835.07× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.25 | 1924.00 | 307.79× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.67 | 1936.00 | 414.12× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.35 | 442.50 | 25.50× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.34 | 296.50 | 20.68× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.93 | 160.10 | 6.42× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.75 | 155.30 | 6.27× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.91 | 421.60 | 53.31× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.70 | 277.30 | 41.42× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.60 | 142.50 | 18.74× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.55 | 135.60 | 20.71× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.58 | 343.10 | 52.10× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.50 | 184.00 | 40.92× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.60 | 87.76 | 15.68× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.59 | 79.41 | 17.31× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.24 | 563.70 | 32.70× | 0 / 16 |
| TestGtField/invalid/Check | 15.07 | 403.90 | 26.80× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.65 | 262.90 | 15.79× | 0 / 4 |
| TestGtField/valid/Check | 15.19 | 252.10 | 16.60× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.84 | 565.90 | 28.52× | 0 / 16 |
| TestGteField/invalid/Check | 17.81 | 425.70 | 23.90× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.78 | 241.80 | 16.36× | 0 / 4 |
| TestGteField/valid/Check | 13.45 | 237.80 | 17.68× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 46.28 | 3853.00 | 83.25× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.85 | 2371.00 | 488.77× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 135.70 | 26.08× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.42 | 127.30 | 28.79× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.96 | 517.10 | 74.24× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.01 | 358.40 | 71.55× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.16 | 205.60 | 33.37× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.00 | 199.20 | 39.88× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.72 | 376.50 | 56.00× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.69 | 230.30 | 49.06× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.88 | 87.82 | 14.95× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.64 | 85.13 | 18.35× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.81 | 428.00 | 30.99× | 0 / 12 |
| TestIsGt/invalid/Check | 12.52 | 259.30 | 20.71× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.52 | 119.20 | 8.82× | 0 / 1 |
| TestIsGt/valid/Check | 12.56 | 111.70 | 8.89× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.88 | 432.10 | 24.17× | 0 / 12 |
| TestIsGte/invalid/Check | 16.84 | 273.20 | 16.22× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.60 | 115.10 | 9.92× | 0 / 1 |
| TestIsGte/valid/Check | 10.72 | 111.00 | 10.35× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.12 | 425.60 | 30.14× | 0 / 12 |
| TestIsLt/invalid/Check | 12.56 | 267.70 | 21.31× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.45 | 120.40 | 8.95× | 0 / 1 |
| TestIsLt/valid/Check | 12.46 | 117.00 | 9.39× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.85 | 433.30 | 24.27× | 0 / 12 |
| TestIsLte/invalid/Check | 16.94 | 283.20 | 16.72× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.73 | 121.90 | 10.39× | 0 / 1 |
| TestIsLte/valid/Check | 10.44 | 119.30 | 11.43× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.08 | 523.80 | 73.93× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.22 | 363.70 | 69.71× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.04 | 195.40 | 32.37× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.91 | 187.90 | 38.26× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.45 | 392.30 | 60.78× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.67 | 233.90 | 50.13× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.72 | 94.46 | 16.53× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.62 | 89.14 | 19.30× | 0 / 1 |
| TestKeys/invalid/AllIssues | 97.36 | 1645.00 | 16.90× | 0 / 38 |
| TestKeys/invalid/Check | 5.45 | 1506.00 | 276.48× | 0 / 37 |
| TestKeys/valid/AllIssues | 14.83 | 999.50 | 67.40× | 0 / 22 |
| TestKeys/valid/Check | 12.97 | 983.60 | 75.84× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.81 | 388.00 | 56.98× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.68 | 233.40 | 49.84× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.88 | 88.82 | 15.11× | 0 / 1 |
| TestLenValidation/valid/Check | 4.69 | 89.41 | 19.08× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.70 | 349.80 | 61.42× | 0 / 8 |
| TestLookup/valid/Check | 4.66 | 341.10 | 73.24× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.02 | 564.60 | 33.17× | 0 / 16 |
| TestLtField/invalid/Check | 9.47 | 408.30 | 43.13× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.32 | 255.40 | 15.65× | 0 / 4 |
| TestLtField/valid/Check | 15.23 | 253.50 | 16.64× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.52 | 559.80 | 28.68× | 0 / 16 |
| TestLteField/invalid/Check | 10.79 | 420.60 | 38.98× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.50 | 240.40 | 16.58× | 0 / 4 |
| TestLteField/valid/Check | 13.53 | 237.90 | 17.58× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 80.78 | 935.10 | 11.58× | 0 / 21 |
| TestMapDiveValidation/invalid/Check | 32.38 | 862.40 | 26.63× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 43.46 | 869.20 | 20.00× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.04 | 866.30 | 24.04× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.35 | 315.00 | 9.74× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.54 | 310.20 | 9.53× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 41.78 | 503.70 | 12.06× | 0 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.68 | 456.90 | 15.93× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.68 | 321.80 | 10.16× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.16 | 319.80 | 10.26× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.62 | 95.04 | 12.48× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.60 | 88.80 | 11.68× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.06 | 777.10 | 11.76× | 0 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.88 | 711.50 | 24.64× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.91 | 585.50 | 10.29× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 55.95 | 581.80 | 10.40× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 39.65 | 460.60 | 11.62× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.89 | 409.90 | 15.24× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.05 | 286.90 | 8.68× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.02 | 282.20 | 9.10× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 42.83 | 568.40 | 13.27× | 0 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.01 | 526.00 | 18.78× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 35.43 | 338.40 | 9.55× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.49 | 323.70 | 9.12× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 29.50 | 256.10 | 8.68× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.80 | 251.10 | 8.43× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 43.09 | 473.30 | 10.98× | 0 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.06 | 430.30 | 15.33× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.03 | 306.60 | 9.28× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.26 | 291.20 | 9.32× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 44.97 | 514.10 | 11.43× | 0 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.34 | 474.00 | 16.16× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.34 | 562.60 | 8.35× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.61 | 516.10 | 16.33× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.87 | 374.00 | 11.04× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.63 | 360.60 | 10.72× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 48.15 | 812.40 | 16.87× | 0 / 18 |
| TestMapStructNamespace/invalid/Check | 29.52 | 771.10 | 26.12× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 41.44 | 538.50 | 12.99× | 0 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.28 | 486.10 | 17.82× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.97 | 820.60 | 13.68× | 0 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.73 | 772.40 | 21.62× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 41.48 | 568.90 | 13.72× | 0 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.58 | 513.80 | 17.98× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.55 | 395.70 | 60.42× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.63 | 237.10 | 51.21× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.85 | 105.50 | 18.04× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.67 | 98.11 | 21.01× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.80 | 408.20 | 60.03× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.70 | 252.00 | 53.63× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.88 | 122.60 | 20.85× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.66 | 115.60 | 24.82× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.55 | 393.50 | 60.03× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.62 | 229.40 | 49.71× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.80 | 95.48 | 16.46× | 0 / 1 |
| TestMinValidation/valid/Check | 4.69 | 92.12 | 19.65× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.04 | 1082.00 | 34.86× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.82 | 616.50 | 127.88× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.59 | 462.90 | 70.26× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.84 | 459.40 | 94.90× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.77 | 523.50 | 77.28× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.81 | 365.60 | 75.95× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.89 | 272.30 | 46.25× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.77 | 268.20 | 56.27× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.57 | 345.00 | 52.50× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.56 | 189.20 | 41.47× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.53 | 118.50 | 21.42× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.59 | 114.00 | 24.81× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.96 | 471.10 | 52.56× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.98 | 316.80 | 45.40× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.92 | 153.40 | 8.11× | 0 / 1 |
| TestOmitZero/valid/Check | 18.16 | 151.90 | 8.36× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.76 | 278.80 | 41.22× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.75 | 231.20 | 48.63× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.82 | 74.95 | 12.88× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.77 | 69.16 | 14.51× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.72 | 400.60 | 59.61× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.65 | 254.20 | 54.71× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.84 | 110.80 | 18.96× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.67 | 105.20 | 22.55× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.85 | 429.70 | 62.74× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.82 | 279.80 | 58.00× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.62 | 56.89 | 10.13× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.58 | 50.57 | 11.04× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.67 | 120.60 | 21.28× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.58 | 116.00 | 25.34× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.71 | 680.90 | 101.55× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.94 | 531.40 | 107.64× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.66 | 507.30 | 76.16× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.69 | 461.10 | 98.40× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.76 | 314.50 | 54.56× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.76 | 306.10 | 64.36× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.76 | 369.20 | 54.62× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.69 | 220.50 | 47.00× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.85 | 85.39 | 14.61× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.66 | 80.48 | 17.26× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.85 | 721.80 | 105.31× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.77 | 564.40 | 118.25× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.96 | 264.10 | 44.27× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.96 | 259.80 | 52.38× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.41 | 2061.00 | 321.68× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.52 | 1999.00 | 362.07× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.73 | 1778.00 | 203.76× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.53 | 1616.00 | 292.01× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.23 | 697.70 | 96.51× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.98 | 686.10 | 114.75× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.89 | 314.90 | 53.45× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.76 | 314.70 | 66.11× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.85 | 311.00 | 53.14× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.74 | 311.40 | 65.74× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.65 | 611.20 | 91.90× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.79 | 447.70 | 93.41× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.56 | 437.30 | 66.70× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 5.03 | 279.80 | 55.58× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.63 | 140.60 | 24.96× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.62 | 139.20 | 30.14× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.52 | 420.00 | 64.42× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.60 | 282.40 | 61.40× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.71 | 142.10 | 24.90× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.72 | 137.40 | 29.10× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.52 | 2091.00 | 219.64× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.59 | 1197.00 | 260.90× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.24 | 378.10 | 60.58× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.92 | 358.60 | 72.96× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.60 | 3291.00 | 283.71× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.63 | 1855.00 | 400.30× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.32 | 465.80 | 73.68× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.75 | 452.30 | 95.18× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.24 | 2145.00 | 232.07× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.54 | 1240.00 | 273.43× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.20 | 356.20 | 57.45× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.68 | 344.20 | 73.47× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 87.49 | 1106.00 | 12.64× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 52.95 | 1074.00 | 20.28× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 68.16 | 911.50 | 13.37× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 66.48 | 893.90 | 13.45× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.55 | 376.60 | 57.53× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.56 | 233.40 | 51.14× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.65 | 383.00 | 50.08× | 0 / 12 |
| TestTranslations/invalid/Check | 5.58 | 232.40 | 41.67× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.96 | 478.20 | 68.74× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.71 | 271.60 | 57.69× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.88 | 198.30 | 33.72× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.81 | 193.40 | 40.20× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.73 | 192.50 | 28.61× | 0 / 3 |
| eq/invalid/Check | 4.73 | 165.00 | 34.89× | 0 / 3 |
| eq/valid/AllIssues | 5.83 | 54.83 | 9.40× | 0 / 0 |
| eq/valid/Check | 4.68 | 49.90 | 10.65× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.75 | 187.60 | 27.78× | 0 / 3 |
| eqfield/invalid/Check | 4.67 | 165.80 | 35.50× | 0 / 3 |
| eqfield/valid/AllIssues | 5.78 | 52.70 | 9.12× | 0 / 0 |
| eqfield/valid/Check | 4.78 | 47.26 | 9.89× | 0 / 0 |
| gt/invalid/AllIssues | 6.68 | 188.50 | 28.20× | 0 / 3 |
| gt/invalid/Check | 4.67 | 166.50 | 35.64× | 0 / 3 |
| gt/valid/AllIssues | 5.85 | 54.41 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.68 | 50.03 | 10.70× | 0 / 0 |
| gte/invalid/AllIssues | 6.79 | 190.70 | 28.09× | 0 / 3 |
| gte/invalid/Check | 4.68 | 167.10 | 35.74× | 0 / 3 |
| gte/valid/AllIssues | 5.82 | 65.02 | 11.17× | 0 / 0 |
| gte/valid/Check | 4.68 | 66.20 | 14.15× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.59 | 187.60 | 28.46× | 0 / 3 |
| gtefield/invalid/Check | 4.66 | 165.60 | 35.54× | 0 / 3 |
| gtefield/valid/AllIssues | 5.85 | 52.06 | 8.90× | 0 / 0 |
| gtefield/valid/Check | 4.66 | 47.85 | 10.27× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.66 | 185.50 | 27.86× | 0 / 3 |
| gtfield/invalid/Check | 4.67 | 167.40 | 35.87× | 0 / 3 |
| gtfield/valid/AllIssues | 5.80 | 51.96 | 8.95× | 0 / 0 |
| gtfield/valid/Check | 4.69 | 47.32 | 10.09× | 0 / 0 |
| len/invalid/AllIssues | 6.71 | 188.30 | 28.07× | 0 / 3 |
| len/invalid/Check | 4.68 | 166.90 | 35.69× | 0 / 3 |
| len/valid/AllIssues | 5.83 | 54.80 | 9.40× | 0 / 0 |
| len/valid/Check | 4.73 | 49.95 | 10.57× | 0 / 0 |
| lt/invalid/AllIssues | 6.85 | 203.90 | 29.77× | 0 / 3 |
| lt/invalid/Check | 4.69 | 178.50 | 38.05× | 0 / 3 |
| lt/valid/AllIssues | 5.87 | 63.33 | 10.78× | 0 / 0 |
| lt/valid/Check | 4.74 | 59.44 | 12.54× | 0 / 0 |
| lte/invalid/AllIssues | 6.75 | 200.50 | 29.72× | 0 / 3 |
| lte/invalid/Check | 4.76 | 179.00 | 37.60× | 0 / 3 |
| lte/valid/AllIssues | 5.84 | 63.40 | 10.86× | 0 / 0 |
| lte/valid/Check | 4.77 | 58.18 | 12.21× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.59 | 182.00 | 27.63× | 0 / 3 |
| ltefield/invalid/Check | 4.66 | 166.30 | 35.68× | 0 / 3 |
| ltefield/valid/AllIssues | 5.80 | 51.36 | 8.86× | 0 / 0 |
| ltefield/valid/Check | 4.67 | 46.89 | 10.05× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.65 | 187.10 | 28.14× | 0 / 3 |
| ltfield/invalid/Check | 4.71 | 163.20 | 34.67× | 0 / 3 |
| ltfield/valid/AllIssues | 5.86 | 53.28 | 9.09× | 0 / 0 |
| ltfield/valid/Check | 4.74 | 48.51 | 10.24× | 0 / 0 |
| max/invalid/AllIssues | 6.81 | 202.10 | 29.67× | 0 / 3 |
| max/invalid/Check | 4.66 | 179.80 | 38.56× | 0 / 3 |
| max/valid/AllIssues | 5.95 | 66.60 | 11.20× | 0 / 0 |
| max/valid/Check | 4.68 | 59.65 | 12.73× | 0 / 0 |
| min/invalid/AllIssues | 6.89 | 202.20 | 29.35× | 0 / 3 |
| min/invalid/Check | 4.74 | 216.40 | 45.64× | 0 / 3 |
| min/valid/AllIssues | 6.39 | 67.54 | 10.57× | 0 / 0 |
| min/valid/Check | 4.68 | 62.75 | 13.42× | 0 / 0 |
| ne/invalid/AllIssues | 6.65 | 188.70 | 28.36× | 0 / 3 |
| ne/invalid/Check | 4.65 | 166.90 | 35.87× | 0 / 3 |
| ne/valid/AllIssues | 5.74 | 54.50 | 9.50× | 0 / 0 |
| ne/valid/Check | 4.67 | 49.50 | 10.61× | 0 / 0 |
| nefield/invalid/AllIssues | 6.59 | 182.50 | 27.69× | 0 / 3 |
| nefield/invalid/Check | 4.64 | 163.50 | 35.21× | 0 / 3 |
| nefield/valid/AllIssues | 5.77 | 52.09 | 9.03× | 0 / 0 |
| nefield/valid/Check | 4.64 | 47.09 | 10.15× | 0 / 0 |
| omitempty/valid/AllIssues | 5.72 | 46.19 | 8.07× | 0 / 0 |
| omitempty/valid/Check | 4.63 | 41.41 | 8.95× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.75 | 487.60 | 72.26× | 0 / 12 |
| excluded_if/invalid/Check | 4.84 | 377.00 | 77.96× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.84 | 233.20 | 39.96× | 0 / 3 |
| excluded_if/valid/Check | 4.78 | 222.40 | 46.58× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.74 | 468.30 | 69.51× | 0 / 12 |
| excluded_unless/invalid/Check | 4.72 | 353.40 | 74.94× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.84 | 211.40 | 36.17× | 0 / 3 |
| excluded_unless/valid/Check | 4.76 | 207.70 | 43.62× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.68 | 484.30 | 72.54× | 0 / 12 |
| excluded_with/invalid/Check | 4.69 | 380.50 | 81.11× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.83 | 227.30 | 38.97× | 0 / 3 |
| excluded_with/valid/Check | 4.74 | 225.20 | 47.50× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.75 | 587.40 | 87.07× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.72 | 470.40 | 99.60× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.80 | 275.80 | 47.54× | 0 / 4 |
| excluded_with_all/valid/Check | 4.73 | 277.10 | 58.56× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.74 | 474.40 | 70.43× | 0 / 12 |
| excluded_without/invalid/Check | 4.69 | 355.40 | 75.84× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.80 | 239.50 | 41.26× | 0 / 3 |
| excluded_without/valid/Check | 4.70 | 231.20 | 49.15× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.76 | 567.00 | 83.89× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.74 | 457.40 | 96.60× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.85 | 251.50 | 43.01× | 0 / 3 |
| excluded_without_all/valid/Check | 4.71 | 247.00 | 52.45× | 0 / 3 |
| required_if/invalid/AllIssues | 6.74 | 520.40 | 77.23× | 0 / 12 |
| required_if/invalid/Check | 4.94 | 400.20 | 81.08× | 0 / 9 |
| required_if/valid/AllIssues | 5.85 | 215.90 | 36.89× | 0 / 2 |
| required_if/valid/Check | 4.74 | 208.30 | 43.92× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.68 | 468.30 | 70.15× | 0 / 12 |
| required_unless/invalid/Check | 4.72 | 363.80 | 77.14× | 0 / 9 |
| required_unless/valid/AllIssues | 5.86 | 211.80 | 36.17× | 0 / 3 |
| required_unless/valid/Check | 4.77 | 207.90 | 43.60× | 0 / 3 |
| required_with/invalid/AllIssues | 6.71 | 497.90 | 74.17× | 0 / 12 |
| required_with/invalid/Check | 4.71 | 366.90 | 77.91× | 0 / 9 |
| required_with/valid/AllIssues | 5.86 | 221.30 | 37.78× | 0 / 3 |
| required_with/valid/Check | 4.69 | 212.30 | 45.25× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.84 | 666.10 | 97.40× | 0 / 15 |
| required_with_all/invalid/Check | 4.93 | 546.10 | 110.82× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.87 | 260.90 | 44.42× | 0 / 3 |
| required_with_all/valid/Check | 4.72 | 250.20 | 52.99× | 0 / 3 |
| required_without/invalid/AllIssues | 6.93 | 469.70 | 67.76× | 0 / 11 |
| required_without/invalid/Check | 4.97 | 344.90 | 69.44× | 0 / 8 |
| required_without/valid/AllIssues | 6.05 | 230.40 | 38.05× | 0 / 3 |
| required_without/valid/Check | 4.96 | 225.40 | 45.45× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.59 | 441.40 | 67.02× | 0 / 12 |
| required_without_all/invalid/Check | 4.62 | 325.30 | 70.49× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.90 | 196.20 | 33.27× | 0 / 4 |
| required_without_all/valid/Check | 4.67 | 190.90 | 40.92× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.69 | 463.50 | 69.27× | 0 / 11 |
| skip_unless/invalid/Check | 4.72 | 340.00 | 72.00× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.87 | 199.90 | 34.07× | 0 / 2 |
| skip_unless/valid/Check | 4.67 | 193.40 | 41.46× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 80.07 | 642.80 | 8.03× | 0 / 14 |
| dive/invalid/Check | 33.09 | 575.30 | 17.39× | 0 / 13 |
| dive/valid/AllIssues | 37.69 | 374.90 | 9.95× | 0 / 7 |
| dive/valid/Check | 36.44 | 358.30 | 9.83× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.54 | 339.60 | 51.93× | 0 / 8 |
| excluded_with/invalid/Check | 4.59 | 312.30 | 68.07× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.79 | 170.50 | 29.47× | 0 / 2 |
| excluded_with/valid/Check | 4.68 | 167.40 | 35.75× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.52 | 452.90 | 69.51× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.62 | 414.80 | 89.86× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.90 | 231.50 | 39.22× | 0 / 3 |
| excluded_with_all/valid/Check | 4.74 | 228.90 | 48.26× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.53 | 334.70 | 51.26× | 0 / 8 |
| excluded_without/invalid/Check | 4.60 | 295.30 | 64.24× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.89 | 165.70 | 28.15× | 0 / 2 |
| excluded_without/valid/Check | 4.68 | 163.90 | 35.02× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.71 | 448.60 | 66.87× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.68 | 399.20 | 85.30× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.85 | 177.70 | 30.36× | 0 / 2 |
| excluded_without_all/valid/Check | 4.73 | 178.60 | 37.77× | 0 / 2 |
| gt/invalid/AllIssues | 44.54 | 556.90 | 12.50× | 0 / 12 |
| gt/invalid/Check | 10.47 | 494.80 | 47.26× | 0 / 11 |
| gt/valid/AllIssues | 8.24 | 168.40 | 20.42× | 0 / 2 |
| gt/valid/Check | 6.72 | 160.90 | 23.95× | 0 / 2 |
| gte/invalid/AllIssues | 6.51 | 217.40 | 33.41× | 0 / 4 |
| gte/invalid/Check | 4.70 | 160.20 | 34.09× | 0 / 3 |
| gte/valid/AllIssues | 5.60 | 49.32 | 8.80× | 0 / 0 |
| gte/valid/Check | 4.71 | 45.19 | 9.60× | 0 / 0 |
| len/invalid/AllIssues | 30.11 | 411.30 | 13.66× | 0 / 9 |
| len/invalid/Check | 13.72 | 365.20 | 26.62× | 0 / 8 |
| len/valid/AllIssues | 5.84 | 50.32 | 8.62× | 0 / 0 |
| len/valid/Check | 4.68 | 46.55 | 9.95× | 0 / 0 |
| lt/invalid/AllIssues | 6.49 | 207.90 | 32.04× | 0 / 4 |
| lt/invalid/Check | 4.62 | 163.10 | 35.33× | 0 / 3 |
| lte/invalid/AllIssues | 6.53 | 206.90 | 31.69× | 0 / 4 |
| lte/invalid/Check | 4.60 | 158.50 | 34.44× | 0 / 3 |
| min/invalid/AllIssues | 6.64 | 212.60 | 32.00× | 0 / 4 |
| min/invalid/Check | 4.74 | 162.90 | 34.39× | 0 / 3 |
| min/valid/AllIssues | 5.85 | 50.23 | 8.59× | 0 / 0 |
| min/valid/Check | 4.84 | 45.91 | 9.49× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.86 | 223.50 | 32.59× | 0 / 4 |
| omitempty/invalid/Check | 4.81 | 182.00 | 37.81× | 0 / 3 |
| omitempty/valid/AllIssues | 5.84 | 48.92 | 8.38× | 0 / 0 |
| omitempty/valid/Check | 4.75 | 43.18 | 9.10× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.54 | 226.10 | 34.58× | 0 / 4 |
| omitzero/invalid/Check | 4.64 | 179.60 | 38.71× | 0 / 3 |
| omitzero/valid/AllIssues | 5.80 | 46.77 | 8.06× | 0 / 0 |
| omitzero/valid/Check | 4.80 | 41.74 | 8.69× | 0 / 0 |
| required/invalid/AllIssues | 54.49 | 556.50 | 10.21× | 0 / 12 |
| required/invalid/Check | 23.32 | 520.10 | 22.30× | 0 / 11 |
| required/valid/AllIssues | 5.83 | 43.11 | 7.39× | 0 / 0 |
| required/valid/Check | 4.69 | 38.21 | 8.14× | 0 / 0 |
| required_if/invalid/AllIssues | 6.85 | 375.90 | 54.86× | 0 / 8 |
| required_if/invalid/Check | 4.75 | 329.90 | 69.39× | 0 / 7 |
| required_if/valid/AllIssues | 6.78 | 197.10 | 29.08× | 0 / 2 |
| required_if/valid/Check | 4.71 | 192.10 | 40.80× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.60 | 321.80 | 48.79× | 0 / 7 |
| required_unless/invalid/Check | 4.55 | 277.40 | 60.90× | 0 / 6 |
| required_unless/valid/AllIssues | 5.76 | 179.30 | 31.13× | 0 / 2 |
| required_unless/valid/Check | 4.78 | 175.00 | 36.63× | 0 / 2 |
| required_with/invalid/AllIssues | 6.57 | 365.30 | 55.62× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 316.20 | 68.44× | 0 / 8 |
| required_with/valid/AllIssues | 5.77 | 176.70 | 30.62× | 0 / 2 |
| required_with/valid/Check | 4.65 | 176.10 | 37.87× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.58 | 375.10 | 57.00× | 0 / 9 |
| required_with_all/invalid/Check | 4.64 | 312.50 | 67.28× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.85 | 180.80 | 30.93× | 0 / 2 |
| required_with_all/valid/Check | 4.75 | 174.10 | 36.67× | 0 / 2 |
| required_without/valid/AllIssues | 5.86 | 174.10 | 29.71× | 0 / 2 |
| required_without/valid/Check | 4.69 | 170.40 | 36.32× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.85 | 194.90 | 33.30× | 0 / 2 |
| required_without_all/valid/Check | 4.63 | 189.10 | 40.85× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.61 | 371.40 | 56.17× | 0 / 9 |
| skip_unless/invalid/Check | 4.55 | 311.30 | 68.48× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.84 | 172.70 | 29.56× | 0 / 1 |
| skip_unless/valid/Check | 4.81 | 167.70 | 34.86× | 0 / 1 |
| unique/invalid/AllIssues | 40.24 | 417.60 | 10.38× | 0 / 8 |
| unique/invalid/Check | 38.69 | 353.50 | 9.14× | 0 / 7 |
| unique/valid/AllIssues | 35.98 | 251.90 | 7.00× | 0 / 4 |
| unique/valid/Check | 35.07 | 252.00 | 7.19× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.52 | 557.30 | 74.14× | 0 / 14 |
| eqcsfield/invalid/Check | 5.86 | 451.00 | 76.99× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.89 | 200.40 | 29.07× | 0 / 2 |
| eqcsfield/valid/Check | 5.77 | 196.00 | 33.96× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.54 | 326.60 | 43.30× | 0 / 8 |
| eqfield/invalid/Check | 5.70 | 300.60 | 52.73× | 0 / 8 |
| eqfield/valid/AllIssues | 6.81 | 137.00 | 20.11× | 0 / 2 |
| eqfield/valid/Check | 5.76 | 134.10 | 23.28× | 0 / 2 |
| gt/invalid/AllIssues | 35.04 | 989.70 | 28.24× | 0 / 31 |
| gt/invalid/Check | 17.57 | 874.40 | 49.77× | 0 / 28 |
| gt/valid/AllIssues | 26.49 | 121.70 | 4.59× | 0 / 1 |
| gt/valid/Check | 25.28 | 114.90 | 4.55× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.39 | 558.90 | 75.61× | 0 / 14 |
| gtcsfield/invalid/Check | 5.74 | 448.60 | 78.15× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.70 | 290.80 | 43.42× | 0 / 5 |
| gtcsfield/valid/Check | 5.75 | 288.20 | 50.09× | 0 / 5 |
| gte/invalid/AllIssues | 31.95 | 271.70 | 8.50× | 0 / 4 |
| gte/invalid/Check | 31.48 | 231.60 | 7.36× | 0 / 4 |
| gte/valid/AllIssues | 32.40 | 137.00 | 4.23× | 0 / 1 |
| gte/valid/Check | 31.92 | 132.60 | 4.15× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.45 | 570.00 | 76.56× | 0 / 14 |
| gtecsfield/invalid/Check | 5.68 | 440.10 | 77.44× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.78 | 299.50 | 44.16× | 0 / 5 |
| gtecsfield/valid/Check | 5.86 | 298.70 | 50.95× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.56 | 328.10 | 43.42× | 0 / 8 |
| gtefield/invalid/Check | 5.83 | 281.60 | 48.34× | 0 / 8 |
| gtefield/valid/AllIssues | 6.84 | 173.00 | 25.28× | 0 / 4 |
| gtefield/valid/Check | 5.71 | 168.10 | 29.41× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.50 | 325.20 | 43.38× | 0 / 8 |
| gtfield/invalid/Check | 5.84 | 284.90 | 48.81× | 0 / 8 |
| gtfield/valid/AllIssues | 6.79 | 175.90 | 25.89× | 0 / 4 |
| gtfield/valid/Check | 5.77 | 170.30 | 29.51× | 0 / 4 |
| lt/invalid/AllIssues | 32.47 | 269.10 | 8.29× | 0 / 4 |
| lt/invalid/Check | 31.95 | 224.60 | 7.03× | 0 / 4 |
| lt/valid/AllIssues | 32.20 | 136.40 | 4.24× | 0 / 1 |
| lt/valid/Check | 32.00 | 129.50 | 4.05× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.47 | 552.50 | 73.95× | 0 / 14 |
| ltcsfield/invalid/Check | 5.76 | 435.10 | 75.56× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.70 | 296.00 | 44.19× | 0 / 5 |
| ltcsfield/valid/Check | 5.81 | 287.10 | 49.43× | 0 / 5 |
| lte/invalid/AllIssues | 32.68 | 277.40 | 8.49× | 0 / 4 |
| lte/invalid/Check | 31.91 | 238.70 | 7.48× | 0 / 4 |
| lte/valid/AllIssues | 32.38 | 138.80 | 4.29× | 0 / 1 |
| lte/valid/Check | 31.79 | 131.50 | 4.14× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.43 | 570.00 | 76.69× | 0 / 14 |
| ltecsfield/invalid/Check | 5.77 | 437.00 | 75.78× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.86 | 296.30 | 43.22× | 0 / 5 |
| ltecsfield/valid/Check | 5.91 | 295.90 | 50.03× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.54 | 323.00 | 42.86× | 0 / 8 |
| ltefield/invalid/Check | 5.77 | 282.80 | 49.00× | 0 / 8 |
| ltefield/valid/AllIssues | 6.72 | 172.60 | 25.68× | 0 / 4 |
| ltefield/valid/Check | 5.76 | 167.80 | 29.14× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.54 | 330.80 | 43.90× | 0 / 8 |
| ltfield/invalid/Check | 5.78 | 282.50 | 48.84× | 0 / 8 |
| ltfield/valid/AllIssues | 6.75 | 173.30 | 25.69× | 0 / 4 |
| ltfield/valid/Check | 5.86 | 170.90 | 29.16× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.52 | 402.20 | 53.48× | 0 / 8 |
| necsfield/invalid/Check | 5.75 | 320.40 | 55.73× | 0 / 7 |
| necsfield/valid/AllIssues | 6.65 | 291.90 | 43.89× | 0 / 5 |
| necsfield/valid/Check | 5.73 | 289.50 | 50.51× | 0 / 5 |
| nefield/invalid/AllIssues | 7.52 | 275.40 | 36.63× | 0 / 5 |
| nefield/invalid/Check | 5.73 | 229.90 | 40.11× | 0 / 5 |
| nefield/valid/AllIssues | 6.62 | 161.60 | 24.40× | 0 / 4 |
| nefield/valid/Check | 5.71 | 158.20 | 27.72× | 0 / 4 |
| required/invalid/AllIssues | 27.97 | 555.60 | 19.86× | 0 / 13 |
| required/invalid/Check | 26.11 | 454.10 | 17.39× | 0 / 11 |
| required/valid/AllIssues | 13.60 | 141.60 | 10.41× | 0 / 2 |
| required/valid/Check | 12.72 | 136.50 | 10.73× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.07× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.04× / 42.79× | 17.25× / 35.40× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.13× / 38.91× | 18.91× / 32.30× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.85× / 13.62× | 6.80× / 14.89× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.62× / 16.17× | 4.65× / 15.98× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.21× / 38.95× | 20.74× / 30.99× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.13× / 5.60× | 6.59× / 5.58× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.92× / 23.43× | 5.74× / 21.86× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.73× / 6.97× | 3.44× / 7.64× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.85× / 41.66× | 7.67× / 32.82× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 52.80× / 81.83× | 40.91× / 18.64× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 14.76× / 41.02× | 14.86× / 39.19× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.17× / 31.63× | 7.75× / 26.58× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.98× / 30.96× | 7.58× / 26.22× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.62× / 34.50× | 8.63× / 26.71× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.23× / — | 9.09× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 46.58× / 77.96× | 39.96× / 72.26× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.62× / 74.94× | 36.17× / 69.51× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.50× / 81.11× | 38.97× / 72.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.56× / 99.60× | 47.54× / 87.07× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.15× / 75.84× | 41.26× / 70.43× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.45× / 96.60× | 43.01× / 83.89× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.97× / 22.85× | 5.85× / 21.75× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.23× / 15.36× | 2.37× / 14.53× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.05× / 231.04× | 8.17× / 31.73× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.18× / 35.96× | 11.30× / 28.61× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.52× / 35.62× | 9.13× / 27.93× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.59× / 35.93× | 9.21× / 28.11× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.27× / 44.36× | 19.62× / 41.12× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.67× / 16.32× | 16.04× / 14.54× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.42× / 17.77× | 3.62× / 17.85× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 7.05× | 1.99× / 6.99× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.35× / 37.60× | 8.42× / 21.98× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.72× / 30.07× | 6.49× / 25.37× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.31× / 31.92× | 7.78× / 26.59× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.03× / 35.15× | 10.92× / 28.87× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.50× / 35.39× | 9.14× / 28.64× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.46× / 34.99× | 9.23× / 27.82× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.08× / 31.95× | 9.02× / 27.73× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.86× / 29.14× | 4.63× / 24.50× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.81× / 34.78× | 8.55× / 27.73× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.76× / — | 9.65× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.50× / 40.29× | 12.76× / 31.32× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.54× / 35.64× | 14.53× / 29.63× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.77× / 43.30× | 7.06× / 34.78× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.31× / — | 4.51× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.94× / 38.83× | 6.71× / 30.12× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.60× / 35.30× | 8.88× / 27.55× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.59× / 41.84× | 18.60× / 33.11× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 14.12× / 35.63× | 11.08× / 27.65× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 43.92× / 81.08× | 36.89× / 77.23× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 43.60× / 77.14× | 36.17× / 70.15× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.25× / 77.91× | 37.78× / 74.17× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 52.99× / 110.82× | 44.42× / 97.40× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.45× / 69.44× | 38.05× / 67.76× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.92× / 70.49× | 33.27× / 67.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.46× / 72.00× | 34.07× / 69.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.83× / 33.13× | 8.00× / 27.36× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.23× / 33.32× | 7.63× / 26.06× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.15× / 36.48× | 18.30× / 30.34× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.91× / 29.61× | 6.76× / 25.32× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.18× / 23.10× | 10.74× / 22.39× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.27× / 23.63× | 11.16× / 22.46× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 80.07 | 8.03× | 0 | False |
| Maps/required/invalid/AllIssues | 54.49 | 10.21× | 0 | False |
| Maps/gt/invalid/AllIssues | 44.54 | 12.50× | 0 | False |
| Rules/email/valid/AllIssues | 43.61 | 14.86× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 43.34 | 4.65× | 0 | False |
| Rules/gt/invalid/AllIssues | 42.39 | 31.73× | 0 | False |
| Maps/unique/invalid/AllIssues | 40.24 | 10.38× | 0 | False |
| Rules/ipv6/valid/AllIssues | 40.08 | 1.99× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 97.36 | 16.90× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 87.49 | 12.64× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 80.78 | 11.58× | 0 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 68.16 | 13.37× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.34 | 8.35× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 66.06 | 11.76× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 59.97 | 13.68× | 0 | False |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.91 | 10.29× | 0 | False |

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
  --current-label 'Fixed-key singleton map traversal' \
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
