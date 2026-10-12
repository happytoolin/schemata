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
| dive/invalid | 22.10 | 541.60 | 24.51× | 1 / 19 |
| dive/valid | 3.08 | 348.10 | 113.20× | 0 / 11 |
| empty | 1.93 | 33.49 | 17.40× | 0 / 0 |
| integer_bounds/high | 2.33 | 275.40 | 117.94× | 0 / 8 |
| integer_bounds/low | 2.34 | 253.00 | 107.98× | 0 / 8 |
| integer_bounds/valid | 1.93 | 98.94 | 51.37× | 0 / 1 |
| length/invalid | 3.79 | 272.40 | 71.93× | 0 / 8 |
| length/valid | 5.17 | 84.72 | 16.39× | 0 / 1 |
| multiple_rules/valid | 4.46 | 148.80 | 33.37× | 0 / 1 |
| nested/invalid | 3.90 | 724.80 | 185.99× | 0 / 21 |
| nested/nil | 2.45 | 208.80 | 85.26× | 0 / 6 |
| nested/valid | 2.31 | 317.90 | 137.74× | 0 / 8 |
| required_pointers/nil | 3.58 | 538.80 | 150.54× | 0 / 16 |
| required_pointers/zero | 2.04 | 207.20 | 101.72× | 0 / 6 |
| required_slice/nil | 2.51 | 261.50 | 104.14× | 0 / 8 |
| required_slice/valid | 1.92 | 84.34 | 44.02× | 0 / 1 |
| required_values/invalid | 3.58 | 650.90 | 181.56× | 0 / 22 |
| required_values/valid | 2.06 | 160.70 | 77.90× | 0 / 3 |
| siblings/invalid | 2.48 | 333.90 | 134.53× | 0 / 11 |
| siblings/valid | 2.03 | 165.20 | 81.46× | 0 / 4 |
| slice_bounds/empty | 2.37 | 271.00 | 114.35× | 0 / 8 |
| slice_bounds/long | 2.35 | 291.70 | 124.39× | 0 / 8 |
| slice_bounds/valid | 1.93 | 110.60 | 57.42× | 0 / 1 |
| string_bounds/empty | 3.53 | 267.80 | 75.84× | 0 / 8 |
| string_bounds/long | 6.64 | 300.80 | 45.29× | 0 / 8 |
| string_bounds/valid | 4.97 | 109.70 | 22.07× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.48 | 438.40 | 67.62× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.56 | 286.20 | 62.74× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.24 | 142.50 | 27.21× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.48 | 135.60 | 30.29× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 75.78 | 2550.00 | 33.65× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.15 | 1662.00 | 322.66× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.84 | 815.50 | 30.38× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.67 | 559.30 | 119.87× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.56 | 357.50 | 54.51× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.57 | 211.20 | 46.27× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.62 | 69.81 | 12.43× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.54 | 64.69 | 14.25× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.74 | 379.60 | 49.05× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.60 | 233.60 | 41.70× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.13 | 99.92 | 14.02× | 0 / 1 |
| TestChangeTag/valid/Check | 5.72 | 92.68 | 16.21× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.81 | 443.30 | 17.18× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.00 | 295.80 | 12.33× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.70 | 157.10 | 10.01× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.40 | 155.40 | 10.79× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.83 | 413.50 | 52.80× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.64 | 280.10 | 42.21× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.45 | 141.00 | 18.92× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.68 | 135.80 | 20.34× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.31 | 669.70 | 91.66× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.67 | 507.70 | 89.56× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.59 | 372.10 | 56.50× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.75 | 364.00 | 63.36× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.32 | 670.20 | 91.52× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.63 | 577.20 | 102.58× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.57 | 368.20 | 56.01× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.56 | 366.60 | 65.89× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.20 | 1221.00 | 148.96× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.66 | 731.00 | 156.93× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.20 | 64.26 | 12.37× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.44 | 59.39 | 13.37× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.87 | 109.90 | 18.74× | 0 / 1 |
| TestDurationType/valid/Check | 4.69 | 103.00 | 21.97× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.56 | 419.00 | 63.86× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.80 | 268.40 | 55.93× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.71 | 137.90 | 24.16× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.74 | 134.20 | 28.31× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.52 | 420.40 | 64.51× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.77 | 267.00 | 56.01× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.68 | 138.30 | 24.36× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.91 | 133.90 | 27.30× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.74 | 628.70 | 93.35× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.83 | 469.90 | 97.37× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.79 | 299.50 | 51.68× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.77 | 292.30 | 61.24× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.71 | 559.60 | 83.39× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.69 | 414.00 | 88.29× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.79 | 259.30 | 44.78× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.71 | 250.60 | 53.24× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.13 | 3166.00 | 312.54× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.54 | 2869.00 | 632.08× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.21 | 1935.00 | 311.80× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.54 | 1932.00 | 425.64× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.40 | 3978.00 | 382.50× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.60 | 3657.00 | 795.52× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.18 | 1951.00 | 315.80× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.75 | 1982.00 | 417.35× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.72 | 3250.00 | 303.17× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.64 | 2948.00 | 635.89× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.19 | 1724.00 | 278.51× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.64 | 1756.00 | 378.61× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.12 | 4193.00 | 377.07× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.59 | 4174.00 | 909.37× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.15 | 1902.00 | 309.17× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.74 | 1893.00 | 399.45× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.63 | 446.30 | 25.31× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.42 | 311.20 | 21.58× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.23 | 162.20 | 6.69× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.54 | 152.50 | 6.21× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.17 | 424.20 | 51.92× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.45 | 282.50 | 43.83× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.67 | 139.60 | 18.20× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.42 | 135.70 | 21.12× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.64 | 337.80 | 50.85× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.50 | 181.80 | 40.43× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.57 | 85.05 | 15.27× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.58 | 83.21 | 18.16× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.01 | 562.30 | 33.06× | 0 / 16 |
| TestGtField/invalid/Check | 15.03 | 399.40 | 26.57× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.78 | 262.00 | 15.61× | 0 / 4 |
| TestGtField/valid/Check | 15.26 | 253.40 | 16.61× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.02 | 574.30 | 28.69× | 0 / 16 |
| TestGteField/invalid/Check | 18.07 | 419.70 | 23.23× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.74 | 242.40 | 16.45× | 0 / 4 |
| TestGteField/valid/Check | 13.61 | 239.90 | 17.63× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 119.30 | 3878.00 | 32.51× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.85 | 2387.00 | 492.16× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.19 | 134.90 | 26.01× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.42 | 127.40 | 28.81× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.95 | 508.60 | 73.14× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 4.99 | 357.00 | 71.50× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.05 | 207.50 | 34.31× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.00 | 200.10 | 40.01× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.85 | 389.70 | 56.86× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.70 | 247.30 | 52.67× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.82 | 88.63 | 15.24× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.63 | 83.17 | 17.97× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.38 | 427.10 | 29.70× | 0 / 12 |
| TestIsGt/invalid/Check | 12.68 | 281.40 | 22.19× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.56 | 116.90 | 8.62× | 0 / 1 |
| TestIsGt/valid/Check | 12.78 | 112.30 | 8.79× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.21 | 432.50 | 23.75× | 0 / 12 |
| TestIsGte/invalid/Check | 17.04 | 275.50 | 16.17× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.74 | 114.90 | 9.79× | 0 / 1 |
| TestIsGte/valid/Check | 10.77 | 111.50 | 10.35× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.32 | 434.30 | 30.33× | 0 / 12 |
| TestIsLt/invalid/Check | 12.78 | 265.40 | 20.77× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.68 | 125.20 | 9.15× | 0 / 1 |
| TestIsLt/valid/Check | 12.65 | 114.20 | 9.03× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.02 | 439.60 | 24.40× | 0 / 12 |
| TestIsLte/invalid/Check | 17.18 | 279.80 | 16.29× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.81 | 120.60 | 10.21× | 0 / 1 |
| TestIsLte/valid/Check | 10.75 | 117.10 | 10.89× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.00 | 502.40 | 71.77× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.24 | 360.90 | 68.86× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.02 | 195.80 | 32.50× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.98 | 192.80 | 38.75× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.47 | 380.30 | 58.74× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.53 | 223.20 | 49.26× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.63 | 96.82 | 17.19× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.60 | 89.01 | 19.37× | 0 / 1 |
| TestKeys/invalid/AllIssues | 128.70 | 1606.00 | 12.48× | 1 / 38 |
| TestKeys/invalid/Check | 21.70 | 1482.00 | 68.29× | 0 / 37 |
| TestKeys/valid/AllIssues | 78.87 | 963.80 | 12.22× | 0 / 22 |
| TestKeys/valid/Check | 81.78 | 967.10 | 11.83× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.76 | 386.90 | 57.24× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.65 | 229.20 | 49.25× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.88 | 90.03 | 15.31× | 0 / 1 |
| TestLenValidation/valid/Check | 4.68 | 83.87 | 17.91× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.65 | 347.10 | 61.44× | 0 / 8 |
| TestLookup/valid/Check | 4.70 | 342.10 | 72.85× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.27 | 573.00 | 33.18× | 0 / 16 |
| TestLtField/invalid/Check | 9.71 | 415.00 | 42.74× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.94 | 262.10 | 15.47× | 0 / 4 |
| TestLtField/valid/Check | 15.26 | 256.10 | 16.78× | 0 / 4 |
| TestLteField/invalid/AllIssues | 20.03 | 575.10 | 28.71× | 0 / 16 |
| TestLteField/invalid/Check | 10.93 | 426.10 | 38.98× | 0 / 11 |
| TestLteField/valid/AllIssues | 15.07 | 247.40 | 16.42× | 0 / 4 |
| TestLteField/valid/Check | 13.59 | 246.50 | 18.14× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 85.90 | 948.80 | 11.05× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.07 | 903.10 | 28.16× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.23 | 907.90 | 20.53× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.57 | 877.00 | 23.98× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.63 | 319.90 | 9.80× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.00 | 321.60 | 9.75× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 61.80 | 508.00 | 8.22× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 30.05 | 474.00 | 15.77× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.24 | 334.10 | 10.36× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.54 | 327.90 | 10.08× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.73 | 97.83 | 12.66× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.72 | 94.71 | 12.26× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 91.67 | 790.40 | 8.62× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.65 | 740.10 | 24.96× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 57.73 | 602.30 | 10.43× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.56 | 594.10 | 10.32× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 38.96 | 470.70 | 12.08× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.67 | 427.80 | 15.46× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.72 | 300.50 | 8.91× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.66 | 290.70 | 9.18× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 64.62 | 587.70 | 9.09× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.66 | 537.70 | 18.76× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.12 | 348.00 | 9.63× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.11 | 350.80 | 9.71× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.61 | 267.00 | 9.33× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.63 | 261.10 | 8.52× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 60.47 | 490.80 | 8.12× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.23 | 439.30 | 15.56× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.57 | 307.20 | 9.15× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.69 | 306.40 | 9.67× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 65.74 | 537.10 | 8.17× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.96 | 489.60 | 16.34× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.82 | 578.80 | 8.53× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.72 | 518.70 | 16.35× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.23 | 373.50 | 10.91× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.60 | 378.70 | 11.27× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 68.00 | 829.30 | 12.20× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.62 | 783.30 | 26.44× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 59.16 | 540.70 | 9.14× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.92 | 490.20 | 18.21× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.43 | 839.30 | 10.31× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.77 | 773.70 | 21.63× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 61.16 | 553.50 | 9.05× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.74 | 490.90 | 17.08× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.50 | 393.50 | 60.49× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.60 | 237.20 | 51.57× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.82 | 99.61 | 17.12× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.65 | 96.39 | 20.73× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.73 | 413.50 | 61.46× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.70 | 257.60 | 54.82× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.86 | 124.60 | 21.26× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.69 | 112.30 | 23.94× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.65 | 391.50 | 58.88× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.64 | 228.30 | 49.17× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.82 | 96.38 | 16.57× | 0 / 1 |
| TestMinValidation/valid/Check | 4.70 | 91.85 | 19.54× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.39 | 1089.00 | 34.69× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.86 | 655.30 | 134.78× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.72 | 495.60 | 73.78× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.80 | 467.40 | 97.27× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.80 | 527.30 | 77.56× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.86 | 379.30 | 78.08× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.92 | 278.00 | 46.94× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.79 | 271.40 | 56.61× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.54 | 344.70 | 52.67× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.55 | 189.60 | 41.71× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.57 | 115.70 | 20.77× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.57 | 111.30 | 24.34× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.90 | 478.60 | 53.77× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.92 | 309.90 | 44.81× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.90 | 151.60 | 8.02× | 0 / 1 |
| TestOmitZero/valid/Check | 18.17 | 149.80 | 8.24× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.77 | 283.40 | 41.87× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.79 | 233.30 | 48.68× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.83 | 74.85 | 12.85× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.75 | 69.13 | 14.56× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.82 | 405.40 | 59.46× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.68 | 259.80 | 55.56× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.84 | 110.90 | 19.00× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.68 | 106.90 | 22.86× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.79 | 435.50 | 64.11× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.82 | 281.80 | 58.49× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.59 | 57.29 | 10.24× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.56 | 50.75 | 11.12× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.62 | 117.90 | 20.98× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.56 | 114.90 | 25.20× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.54 | 659.10 | 100.86× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.93 | 523.40 | 106.21× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.52 | 489.40 | 75.02× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.54 | 446.80 | 98.31× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.73 | 315.70 | 55.07× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.71 | 297.00 | 62.99× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.90 | 366.40 | 53.09× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.67 | 217.50 | 46.55× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.76 | 87.09 | 15.11× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.72 | 76.16 | 16.12× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.71 | 699.80 | 104.26× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.72 | 556.40 | 117.81× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.86 | 254.00 | 43.36× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.83 | 251.20 | 52.04× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.28 | 2022.00 | 322.23× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.45 | 2005.00 | 367.89× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.61 | 1763.00 | 204.81× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.43 | 1528.00 | 281.24× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.21 | 687.80 | 95.37× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.96 | 707.80 | 118.68× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.78 | 306.40 | 52.99× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.70 | 306.90 | 65.30× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.79 | 303.50 | 52.43× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.70 | 303.20 | 64.55× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.79 | 606.30 | 89.27× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.80 | 439.40 | 91.50× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.54 | 436.80 | 66.76× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.81 | 283.50 | 58.90× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.59 | 141.80 | 25.38× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.61 | 134.20 | 29.09× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.58 | 426.40 | 64.76× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.58 | 283.30 | 61.83× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.67 | 140.20 | 24.72× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.71 | 134.90 | 28.65× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.49 | 2060.00 | 217.05× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.54 | 1204.00 | 265.37× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.22 | 370.20 | 59.52× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.88 | 358.70 | 73.52× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.79 | 3304.00 | 280.24× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.62 | 1853.00 | 400.74× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.47 | 464.20 | 71.71× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.78 | 471.20 | 98.54× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.16 | 2169.00 | 236.84× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.58 | 1346.00 | 294.08× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.12 | 349.10 | 57.03× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.72 | 349.30 | 73.99× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 123.00 | 1106.00 | 8.99× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 52.96 | 1075.00 | 20.30× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 69.14 | 902.50 | 13.05× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 67.31 | 903.80 | 13.43× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.56 | 376.80 | 57.46× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.57 | 235.60 | 51.60× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.59 | 375.90 | 49.55× | 0 / 12 |
| TestTranslations/invalid/Check | 5.56 | 234.10 | 42.10× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.03 | 480.50 | 68.31× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.74 | 264.80 | 55.83× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.90 | 200.10 | 33.90× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.81 | 198.50 | 41.28× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.67 | 195.80 | 29.36× | 0 / 3 |
| eq/invalid/Check | 4.68 | 169.40 | 36.17× | 0 / 3 |
| eq/valid/AllIssues | 5.80 | 53.20 | 9.17× | 0 / 0 |
| eq/valid/Check | 4.72 | 48.84 | 10.34× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.64 | 188.30 | 28.38× | 0 / 3 |
| eqfield/invalid/Check | 4.67 | 168.20 | 36.06× | 0 / 3 |
| eqfield/valid/AllIssues | 5.80 | 51.34 | 8.85× | 0 / 0 |
| eqfield/valid/Check | 4.70 | 46.11 | 9.82× | 0 / 0 |
| gt/invalid/AllIssues | 6.68 | 191.20 | 28.61× | 0 / 3 |
| gt/invalid/Check | 4.72 | 171.30 | 36.29× | 0 / 3 |
| gt/valid/AllIssues | 5.82 | 55.93 | 9.61× | 0 / 0 |
| gt/valid/Check | 4.72 | 48.62 | 10.31× | 0 / 0 |
| gte/invalid/AllIssues | 6.72 | 202.20 | 30.08× | 0 / 3 |
| gte/invalid/Check | 4.76 | 172.40 | 36.20× | 0 / 3 |
| gte/valid/AllIssues | 5.87 | 69.02 | 11.77× | 0 / 0 |
| gte/valid/Check | 4.73 | 67.20 | 14.22× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.78 | 199.20 | 29.37× | 0 / 3 |
| gtefield/invalid/Check | 4.70 | 168.10 | 35.77× | 0 / 3 |
| gtefield/valid/AllIssues | 6.05 | 52.68 | 8.71× | 0 / 0 |
| gtefield/valid/Check | 5.14 | 49.31 | 9.60× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.70 | 191.80 | 28.61× | 0 / 3 |
| gtfield/invalid/Check | 4.72 | 173.50 | 36.76× | 0 / 3 |
| gtfield/valid/AllIssues | 5.86 | 56.15 | 9.59× | 0 / 0 |
| gtfield/valid/Check | 4.70 | 47.65 | 10.15× | 0 / 0 |
| len/invalid/AllIssues | 6.86 | 198.40 | 28.93× | 0 / 3 |
| len/invalid/Check | 4.78 | 182.30 | 38.12× | 0 / 3 |
| len/valid/AllIssues | 6.00 | 55.13 | 9.19× | 0 / 0 |
| len/valid/Check | 4.73 | 50.92 | 10.76× | 0 / 0 |
| lt/invalid/AllIssues | 6.85 | 220.80 | 32.23× | 0 / 3 |
| lt/invalid/Check | 4.81 | 195.90 | 40.76× | 0 / 3 |
| lt/valid/AllIssues | 5.99 | 63.21 | 10.56× | 0 / 0 |
| lt/valid/Check | 4.75 | 58.47 | 12.31× | 0 / 0 |
| lte/invalid/AllIssues | 6.74 | 197.20 | 29.27× | 0 / 3 |
| lte/invalid/Check | 4.67 | 179.80 | 38.46× | 0 / 3 |
| lte/valid/AllIssues | 5.83 | 62.98 | 10.80× | 0 / 0 |
| lte/valid/Check | 4.69 | 58.10 | 12.40× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.64 | 186.40 | 28.06× | 0 / 3 |
| ltefield/invalid/Check | 4.79 | 170.30 | 35.57× | 0 / 3 |
| ltefield/valid/AllIssues | 5.90 | 51.09 | 8.65× | 0 / 0 |
| ltefield/valid/Check | 4.74 | 46.84 | 9.89× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.68 | 188.80 | 28.28× | 0 / 3 |
| ltfield/invalid/Check | 4.71 | 164.50 | 34.96× | 0 / 3 |
| ltfield/valid/AllIssues | 5.83 | 50.86 | 8.73× | 0 / 0 |
| ltfield/valid/Check | 4.72 | 46.82 | 9.92× | 0 / 0 |
| max/invalid/AllIssues | 6.74 | 199.60 | 29.62× | 0 / 3 |
| max/invalid/Check | 4.72 | 183.70 | 38.91× | 0 / 3 |
| max/valid/AllIssues | 5.79 | 64.30 | 11.10× | 0 / 0 |
| max/valid/Check | 4.69 | 59.20 | 12.63× | 0 / 0 |
| min/invalid/AllIssues | 6.84 | 201.10 | 29.38× | 0 / 3 |
| min/invalid/Check | 4.69 | 185.10 | 39.47× | 0 / 3 |
| min/valid/AllIssues | 6.53 | 67.96 | 10.40× | 0 / 0 |
| min/valid/Check | 4.80 | 63.38 | 13.21× | 0 / 0 |
| ne/invalid/AllIssues | 6.74 | 190.50 | 28.26× | 0 / 3 |
| ne/invalid/Check | 4.73 | 166.00 | 35.08× | 0 / 3 |
| ne/valid/AllIssues | 5.84 | 53.86 | 9.23× | 0 / 0 |
| ne/valid/Check | 4.72 | 50.24 | 10.64× | 0 / 0 |
| nefield/invalid/AllIssues | 6.68 | 194.50 | 29.10× | 0 / 3 |
| nefield/invalid/Check | 4.70 | 177.90 | 37.85× | 0 / 3 |
| nefield/valid/AllIssues | 5.82 | 51.32 | 8.81× | 0 / 0 |
| nefield/valid/Check | 4.73 | 46.11 | 9.74× | 0 / 0 |
| omitempty/valid/AllIssues | 5.93 | 46.17 | 7.78× | 0 / 0 |
| omitempty/valid/Check | 4.83 | 42.04 | 8.69× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 7.05 | 529.70 | 75.09× | 0 / 12 |
| excluded_if/invalid/Check | 4.96 | 389.20 | 78.55× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.95 | 247.80 | 41.63× | 0 / 3 |
| excluded_if/valid/Check | 4.88 | 247.00 | 50.56× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.77 | 490.40 | 72.43× | 0 / 12 |
| excluded_unless/invalid/Check | 4.82 | 363.50 | 75.43× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.03 | 227.10 | 37.68× | 0 / 3 |
| excluded_unless/valid/Check | 4.92 | 211.60 | 42.98× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.73 | 509.10 | 75.65× | 0 / 12 |
| excluded_with/invalid/Check | 4.85 | 391.60 | 80.79× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.88 | 232.60 | 39.56× | 0 / 3 |
| excluded_with/valid/Check | 4.80 | 230.20 | 47.93× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.82 | 618.20 | 90.61× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.84 | 488.30 | 100.91× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.85 | 287.50 | 49.12× | 0 / 4 |
| excluded_with_all/valid/Check | 4.76 | 279.30 | 58.68× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.78 | 496.40 | 73.22× | 0 / 12 |
| excluded_without/invalid/Check | 4.74 | 371.20 | 78.25× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.83 | 237.90 | 40.82× | 0 / 3 |
| excluded_without/valid/Check | 4.72 | 233.70 | 49.50× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.72 | 573.80 | 85.36× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.79 | 479.80 | 100.23× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.96 | 255.60 | 42.90× | 0 / 3 |
| excluded_without_all/valid/Check | 4.72 | 244.60 | 51.87× | 0 / 3 |
| required_if/invalid/AllIssues | 6.76 | 516.20 | 76.30× | 0 / 12 |
| required_if/invalid/Check | 4.96 | 403.60 | 81.45× | 0 / 9 |
| required_if/valid/AllIssues | 6.06 | 228.50 | 37.73× | 0 / 2 |
| required_if/valid/Check | 4.79 | 224.80 | 46.91× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.72 | 498.10 | 74.17× | 0 / 12 |
| required_unless/invalid/Check | 4.76 | 365.00 | 76.70× | 0 / 9 |
| required_unless/valid/AllIssues | 5.89 | 214.70 | 36.45× | 0 / 3 |
| required_unless/valid/Check | 4.80 | 211.70 | 44.11× | 0 / 3 |
| required_with/invalid/AllIssues | 6.75 | 489.50 | 72.46× | 0 / 12 |
| required_with/invalid/Check | 4.72 | 371.20 | 78.64× | 0 / 9 |
| required_with/valid/AllIssues | 5.81 | 219.30 | 37.76× | 0 / 3 |
| required_with/valid/Check | 4.69 | 213.20 | 45.48× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.79 | 658.50 | 97.02× | 0 / 15 |
| required_with_all/invalid/Check | 4.87 | 546.20 | 112.20× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.91 | 260.00 | 43.96× | 0 / 3 |
| required_with_all/valid/Check | 4.72 | 249.00 | 52.73× | 0 / 3 |
| required_without/invalid/AllIssues | 6.95 | 495.50 | 71.35× | 0 / 11 |
| required_without/invalid/Check | 5.00 | 367.80 | 73.57× | 0 / 8 |
| required_without/valid/AllIssues | 6.18 | 242.80 | 39.29× | 0 / 3 |
| required_without/valid/Check | 4.99 | 231.10 | 46.36× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.56 | 446.20 | 68.05× | 0 / 12 |
| required_without_all/invalid/Check | 4.64 | 337.10 | 72.71× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.85 | 195.60 | 33.42× | 0 / 4 |
| required_without_all/valid/Check | 4.68 | 191.90 | 40.98× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.85 | 462.20 | 67.45× | 0 / 11 |
| skip_unless/invalid/Check | 4.73 | 332.80 | 70.36× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.81 | 199.00 | 34.25× | 0 / 2 |
| skip_unless/valid/Check | 4.67 | 198.80 | 42.61× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 77.64 | 639.90 | 8.24× | 0 / 14 |
| dive/invalid/Check | 33.67 | 580.20 | 17.23× | 0 / 13 |
| dive/valid/AllIssues | 38.32 | 384.10 | 10.02× | 0 / 7 |
| dive/valid/Check | 36.58 | 357.40 | 9.77× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.50 | 342.40 | 52.72× | 0 / 8 |
| excluded_with/invalid/Check | 4.70 | 304.20 | 64.75× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.79 | 172.40 | 29.75× | 0 / 2 |
| excluded_with/valid/Check | 4.68 | 170.10 | 36.37× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.57 | 442.30 | 67.30× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.59 | 402.30 | 87.69× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.84 | 230.00 | 39.40× | 0 / 3 |
| excluded_with_all/valid/Check | 4.72 | 230.30 | 48.75× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.47 | 338.70 | 52.35× | 0 / 8 |
| excluded_without/invalid/Check | 4.62 | 282.90 | 61.29× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.79 | 165.00 | 28.49× | 0 / 2 |
| excluded_without/valid/Check | 4.66 | 158.90 | 34.09× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.56 | 455.60 | 69.44× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.55 | 398.90 | 87.63× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.82 | 185.40 | 31.88× | 0 / 2 |
| excluded_without_all/valid/Check | 4.62 | 173.10 | 37.50× | 0 / 2 |
| gt/invalid/AllIssues | 44.95 | 568.00 | 12.64× | 0 / 12 |
| gt/invalid/Check | 17.62 | 481.60 | 27.33× | 0 / 11 |
| gt/valid/AllIssues | 13.97 | 164.60 | 11.78× | 0 / 2 |
| gt/valid/Check | 13.33 | 158.60 | 11.90× | 0 / 2 |
| gte/invalid/AllIssues | 6.52 | 204.70 | 31.41× | 0 / 4 |
| gte/invalid/Check | 4.73 | 159.40 | 33.73× | 0 / 3 |
| gte/valid/AllIssues | 5.60 | 50.59 | 9.04× | 0 / 0 |
| gte/valid/Check | 4.71 | 43.60 | 9.27× | 0 / 0 |
| len/invalid/AllIssues | 29.65 | 407.90 | 13.76× | 0 / 9 |
| len/invalid/Check | 14.16 | 374.90 | 26.48× | 0 / 8 |
| len/valid/AllIssues | 5.83 | 52.15 | 8.94× | 0 / 0 |
| len/valid/Check | 4.79 | 44.15 | 9.22× | 0 / 0 |
| lt/invalid/AllIssues | 6.64 | 204.20 | 30.77× | 0 / 4 |
| lt/invalid/Check | 4.58 | 157.70 | 34.45× | 0 / 3 |
| lte/invalid/AllIssues | 6.80 | 207.90 | 30.59× | 0 / 4 |
| lte/invalid/Check | 4.82 | 179.20 | 37.15× | 0 / 3 |
| min/invalid/AllIssues | 6.97 | 216.00 | 30.97× | 0 / 4 |
| min/invalid/Check | 4.78 | 166.90 | 34.92× | 0 / 3 |
| min/valid/AllIssues | 5.91 | 50.02 | 8.47× | 0 / 0 |
| min/valid/Check | 5.18 | 48.01 | 9.27× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.91 | 239.90 | 34.73× | 0 / 4 |
| omitempty/invalid/Check | 4.85 | 180.40 | 37.17× | 0 / 3 |
| omitempty/valid/AllIssues | 6.51 | 47.72 | 7.33× | 0 / 0 |
| omitempty/valid/Check | 4.77 | 44.73 | 9.38× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.52 | 231.10 | 35.47× | 0 / 4 |
| omitzero/invalid/Check | 4.75 | 182.60 | 38.41× | 0 / 3 |
| omitzero/valid/AllIssues | 5.79 | 46.73 | 8.08× | 0 / 0 |
| omitzero/valid/Check | 4.81 | 40.07 | 8.32× | 0 / 0 |
| required/invalid/AllIssues | 52.51 | 548.10 | 10.44× | 0 / 12 |
| required/invalid/Check | 23.67 | 520.90 | 22.01× | 0 / 11 |
| required/valid/AllIssues | 5.80 | 43.54 | 7.50× | 0 / 0 |
| required/valid/Check | 4.65 | 38.30 | 8.23× | 0 / 0 |
| required_if/invalid/AllIssues | 6.78 | 379.70 | 56.04× | 0 / 8 |
| required_if/invalid/Check | 4.70 | 322.00 | 68.47× | 0 / 7 |
| required_if/valid/AllIssues | 6.64 | 196.50 | 29.60× | 0 / 2 |
| required_if/valid/Check | 4.68 | 200.40 | 42.78× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.66 | 330.50 | 49.66× | 0 / 7 |
| required_unless/invalid/Check | 4.65 | 278.20 | 59.88× | 0 / 6 |
| required_unless/valid/AllIssues | 5.78 | 178.40 | 30.86× | 0 / 2 |
| required_unless/valid/Check | 4.73 | 176.10 | 37.20× | 0 / 2 |
| required_with/invalid/AllIssues | 6.53 | 371.80 | 56.93× | 0 / 9 |
| required_with/invalid/Check | 4.61 | 317.80 | 68.91× | 0 / 8 |
| required_with/valid/AllIssues | 5.85 | 187.20 | 32.02× | 0 / 2 |
| required_with/valid/Check | 4.65 | 176.50 | 37.98× | 0 / 2 |
| required_with_all/invalid/AllIssues | 7.00 | 375.30 | 53.62× | 0 / 9 |
| required_with_all/invalid/Check | 4.67 | 322.10 | 69.05× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.96 | 187.20 | 31.42× | 0 / 2 |
| required_with_all/valid/Check | 4.80 | 183.20 | 38.17× | 0 / 2 |
| required_without/valid/AllIssues | 6.09 | 182.00 | 29.89× | 0 / 2 |
| required_without/valid/Check | 4.94 | 175.90 | 35.60× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.05 | 195.00 | 32.25× | 0 / 2 |
| required_without_all/valid/Check | 4.73 | 194.10 | 41.05× | 0 / 2 |
| skip_unless/invalid/AllIssues | 7.22 | 394.50 | 54.66× | 0 / 9 |
| skip_unless/invalid/Check | 4.62 | 324.90 | 70.34× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.95 | 174.60 | 29.35× | 0 / 1 |
| skip_unless/valid/Check | 4.90 | 169.90 | 34.70× | 0 / 1 |
| unique/invalid/AllIssues | 41.93 | 430.20 | 10.26× | 0 / 8 |
| unique/invalid/Check | 38.27 | 403.80 | 10.55× | 0 / 7 |
| unique/valid/AllIssues | 36.42 | 283.10 | 7.77× | 0 / 4 |
| unique/valid/Check | 35.61 | 257.80 | 7.24× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.61 | 622.80 | 81.80× | 0 / 14 |
| eqcsfield/invalid/Check | 5.87 | 479.60 | 81.76× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.81 | 207.60 | 30.49× | 0 / 2 |
| eqcsfield/valid/Check | 5.99 | 199.20 | 33.25× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.30 | 319.90 | 43.81× | 0 / 8 |
| eqfield/invalid/Check | 5.93 | 327.80 | 55.31× | 0 / 8 |
| eqfield/valid/AllIssues | 6.70 | 134.20 | 20.02× | 0 / 2 |
| eqfield/valid/Check | 5.72 | 130.80 | 22.87× | 0 / 2 |
| gt/invalid/AllIssues | 53.26 | 967.80 | 18.17× | 1 / 31 |
| gt/invalid/Check | 17.33 | 873.30 | 50.39× | 0 / 28 |
| gt/valid/AllIssues | 26.38 | 120.40 | 4.56× | 0 / 1 |
| gt/valid/Check | 25.86 | 113.80 | 4.40× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.42 | 551.10 | 74.26× | 0 / 14 |
| gtcsfield/invalid/Check | 5.67 | 430.30 | 75.89× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.69 | 290.60 | 43.41× | 0 / 5 |
| gtcsfield/valid/Check | 5.74 | 286.60 | 49.93× | 0 / 5 |
| gte/invalid/AllIssues | 31.96 | 274.80 | 8.60× | 0 / 4 |
| gte/invalid/Check | 31.57 | 239.60 | 7.59× | 0 / 4 |
| gte/valid/AllIssues | 32.55 | 135.60 | 4.17× | 0 / 1 |
| gte/valid/Check | 32.04 | 131.20 | 4.09× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.37 | 555.40 | 75.32× | 0 / 14 |
| gtecsfield/invalid/Check | 5.78 | 442.60 | 76.57× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.90 | 301.30 | 43.66× | 0 / 5 |
| gtecsfield/valid/Check | 5.85 | 300.40 | 51.32× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.45 | 324.40 | 43.53× | 0 / 8 |
| gtefield/invalid/Check | 5.80 | 288.80 | 49.78× | 0 / 8 |
| gtefield/valid/AllIssues | 6.79 | 181.20 | 26.67× | 0 / 4 |
| gtefield/valid/Check | 5.96 | 174.20 | 29.25× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.81 | 355.40 | 45.51× | 0 / 8 |
| gtfield/invalid/Check | 5.91 | 290.70 | 49.18× | 0 / 8 |
| gtfield/valid/AllIssues | 7.31 | 183.80 | 25.15× | 0 / 4 |
| gtfield/valid/Check | 6.48 | 187.40 | 28.92× | 0 / 4 |
| lt/invalid/AllIssues | 32.79 | 271.00 | 8.26× | 0 / 4 |
| lt/invalid/Check | 32.68 | 236.00 | 7.22× | 0 / 4 |
| lt/valid/AllIssues | 32.47 | 149.80 | 4.61× | 0 / 1 |
| lt/valid/Check | 32.27 | 129.20 | 4.00× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.62 | 568.50 | 74.59× | 0 / 14 |
| ltcsfield/invalid/Check | 5.75 | 443.90 | 77.23× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.69 | 305.10 | 45.59× | 0 / 5 |
| ltcsfield/valid/Check | 5.80 | 307.70 | 53.01× | 0 / 5 |
| lte/invalid/AllIssues | 32.41 | 275.10 | 8.49× | 0 / 4 |
| lte/invalid/Check | 31.98 | 233.90 | 7.31× | 0 / 4 |
| lte/valid/AllIssues | 32.74 | 144.00 | 4.40× | 0 / 1 |
| lte/valid/Check | 32.01 | 131.80 | 4.12× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.52 | 557.30 | 74.10× | 0 / 14 |
| ltecsfield/invalid/Check | 5.73 | 454.30 | 79.23× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.76 | 299.40 | 44.26× | 0 / 5 |
| ltecsfield/valid/Check | 5.88 | 297.40 | 50.59× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.56 | 325.40 | 43.07× | 0 / 8 |
| ltefield/invalid/Check | 5.81 | 287.10 | 49.41× | 0 / 8 |
| ltefield/valid/AllIssues | 6.75 | 173.40 | 25.68× | 0 / 4 |
| ltefield/valid/Check | 5.83 | 166.60 | 28.60× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.55 | 323.80 | 42.88× | 0 / 8 |
| ltfield/invalid/Check | 5.81 | 287.20 | 49.42× | 0 / 8 |
| ltfield/valid/AllIssues | 6.74 | 175.90 | 26.09× | 0 / 4 |
| ltfield/valid/Check | 5.86 | 171.40 | 29.23× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.58 | 405.10 | 53.45× | 0 / 8 |
| necsfield/invalid/Check | 5.84 | 322.60 | 55.25× | 0 / 7 |
| necsfield/valid/AllIssues | 6.71 | 297.50 | 44.31× | 0 / 5 |
| necsfield/valid/Check | 5.83 | 290.30 | 49.79× | 0 / 5 |
| nefield/invalid/AllIssues | 7.58 | 270.90 | 35.74× | 0 / 5 |
| nefield/invalid/Check | 5.76 | 232.10 | 40.32× | 0 / 5 |
| nefield/valid/AllIssues | 6.67 | 160.70 | 24.09× | 0 / 4 |
| nefield/valid/Check | 5.68 | 157.00 | 27.64× | 0 / 4 |
| required/invalid/AllIssues | 27.78 | 567.70 | 20.44× | 0 / 13 |
| required/invalid/Check | 26.15 | 457.30 | 17.49× | 0 / 11 |
| required/valid/AllIssues | 13.70 | 143.40 | 10.47× | 0 / 2 |
| required/valid/Check | 12.91 | 138.60 | 10.74× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.50× / — | 3.09× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 20.32× / 42.61× | 16.95× / 35.34× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.94× / 38.39× | 18.41× / 32.18× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.89× / 12.93× | 6.84× / 13.13× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.49× / 16.69× | 4.74× / 15.64× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.83× / 38.62× | 20.92× / 30.84× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.02× / 5.43× | 6.52× / 5.71× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.74× / 23.06× | 5.70× / 21.64× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.46× / 6.86× | 3.46× / 7.43× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.63× / 40.70× | 7.38× / 32.42× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 53.88× / 81.17× | 40.15× / 19.00× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.18× / 41.27× | 15.70× / 37.96× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.00× / 32.08× | 7.71× / 25.91× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.85× / 31.12× | 7.55× / 26.23× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.36× / 34.77× | 8.50× / 27.09× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.94× / — | 8.93× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 50.56× / 78.55× | 41.63× / 75.09× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 42.98× / 75.43× | 37.68× / 72.43× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.93× / 80.79× | 39.56× / 75.65× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.68× / 100.91× | 49.12× / 90.61× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.50× / 78.25× | 40.82× / 73.22× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 51.87× / 100.23× | 42.90× / 85.36× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.98× / 22.91× | 5.89× / 21.23× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.20× / 15.39× | 2.39× / 14.15× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.84× / 224.48× | 8.05× / 22.85× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.36× / 35.15× | 11.56× / 27.95× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.33× / 35.91× | 8.95× / 28.62× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.33× / 36.39× | 9.07× / 27.98× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.55× / 44.64× | 19.59× / 40.60× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.59× / 15.56× | 15.85× / 14.18× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.39× / 17.27× | 3.70× / 18.07× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 7.06× | 2.01× / 6.97× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.20× / 37.86× | 8.34× / 22.54× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.63× / 30.18× | 6.20× / 25.03× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.16× / 31.82× | 7.68× / 27.01× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.39× / 35.29× | 10.16× / 28.55× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.24× / 36.09× | 9.06× / 28.01× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.37× / 35.67× | 9.20× / 27.82× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.87× / 31.68× | 8.73× / 27.91× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.52× / 29.01× | 4.47× / 24.20× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.77× / 35.65× | 8.53× / 27.47× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.21× / — | 9.41× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.26× / 39.99× | 12.89× / 31.95× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.79× / 36.17× | 14.63× / 28.81× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 8.02× / 44.67× | 9.93× / 32.87× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 3.90× / — | 4.50× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.09× / 37.73× | 6.50× / 31.57× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.13× / 37.67× | 8.43× / 29.64× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 20.39× / 46.52× | 17.82× / 33.63× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.15× / 35.55× | 10.99× / 28.63× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.91× / 81.45× | 37.73× / 76.30× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.11× / 76.70× | 36.45× / 74.17× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.48× / 78.64× | 37.76× / 72.46× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 52.73× / 112.20× | 43.96× / 97.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 46.36× / 73.57× | 39.29× / 71.35× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.98× / 72.71× | 33.42× / 68.05× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.61× / 70.36× | 34.25× / 67.45× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.33× / 33.69× | 7.98× / 26.95× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.14× / 34.69× | 7.45× / 25.92× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.45× / 38.81× | 17.65× / 30.91× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.63× / 30.61× | 6.55× / 24.85× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.05× / 22.47× | 10.84× / 21.96× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.19× / 22.99× | 11.19× / 22.43× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.67%** of runtime statements. The union with the new upstream and core tests covers **97.67%** (0 additional statements out of 730). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 77.64 | 8.24× | 0 | False |
| Rules/gt/invalid/AllIssues | 58.73 | 22.85× | 2 | False |
| Times/gt/invalid/AllIssues | 53.26 | 18.17× | 1 | False |
| Maps/required/invalid/AllIssues | 52.51 | 10.44× | 0 | False |
| Maps/gt/invalid/AllIssues | 44.95 | 12.64× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.77 | 4.74× | 0 | False |
| Maps/unique/invalid/AllIssues | 41.93 | 10.26× | 0 | False |
| Rules/email/valid/AllIssues | 40.46 | 15.70× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 128.70 | 12.48× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 123.00 | 8.99× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 119.30 | 32.51× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 91.67 | 8.62× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 85.90 | 11.05× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.43 | 10.31× | 1 | False |
| TestKeys/valid/AllIssues | 78.87 | 12.22× | 0 | False |
| TestArrayDiveValidation/invalid/AllIssues | 75.78 | 33.65× | 3 | False |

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
  --current-label 'Known map key counts' \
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
