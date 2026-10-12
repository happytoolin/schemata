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
| dive/invalid | 21.29 | 564.10 | 26.50× | 1 / 19 |
| dive/valid | 2.82 | 354.50 | 125.89× | 0 / 11 |
| empty | 1.92 | 34.91 | 18.17× | 0 / 0 |
| integer_bounds/high | 2.43 | 323.30 | 133.15× | 0 / 8 |
| integer_bounds/low | 2.40 | 267.50 | 111.23× | 0 / 8 |
| integer_bounds/valid | 1.91 | 102.50 | 53.69× | 0 / 1 |
| length/invalid | 3.82 | 270.80 | 70.83× | 0 / 8 |
| length/valid | 5.24 | 84.00 | 16.03× | 0 / 1 |
| multiple_rules/valid | 4.37 | 148.90 | 34.09× | 0 / 1 |
| nested/invalid | 4.02 | 716.10 | 178.18× | 0 / 21 |
| nested/nil | 2.44 | 208.80 | 85.43× | 0 / 6 |
| nested/valid | 2.31 | 315.00 | 136.30× | 0 / 8 |
| required_pointers/nil | 3.69 | 551.30 | 149.32× | 0 / 16 |
| required_pointers/zero | 2.06 | 210.00 | 101.79× | 0 / 6 |
| required_slice/nil | 2.49 | 266.50 | 107.11× | 0 / 8 |
| required_slice/valid | 1.90 | 84.95 | 44.69× | 0 / 1 |
| required_values/invalid | 3.60 | 655.30 | 181.88× | 0 / 22 |
| required_values/valid | 2.05 | 158.50 | 77.39× | 0 / 3 |
| siblings/invalid | 2.46 | 331.80 | 134.66× | 0 / 11 |
| siblings/valid | 1.89 | 164.80 | 87.01× | 0 / 4 |
| slice_bounds/empty | 2.35 | 270.20 | 114.73× | 0 / 8 |
| slice_bounds/long | 2.37 | 293.10 | 123.88× | 0 / 8 |
| slice_bounds/valid | 1.98 | 113.20 | 57.26× | 0 / 1 |
| string_bounds/empty | 3.57 | 266.50 | 74.61× | 0 / 8 |
| string_bounds/long | 6.72 | 294.00 | 43.78× | 0 / 8 |
| string_bounds/valid | 5.09 | 110.10 | 21.64× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.47 | 446.00 | 68.89× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.56 | 280.80 | 61.54× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.22 | 140.40 | 26.88× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.45 | 134.50 | 30.22× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 86.08 | 2521.00 | 29.29× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.35 | 1660.00 | 310.11× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.63 | 823.10 | 30.91× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.79 | 550.40 | 114.98× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.67 | 358.60 | 53.72× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.53 | 213.60 | 47.13× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.58 | 70.28 | 12.59× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.54 | 63.60 | 14.01× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.67 | 370.90 | 48.34× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.58 | 231.20 | 41.41× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.06 | 98.45 | 13.94× | 0 / 1 |
| TestChangeTag/valid/Check | 5.68 | 93.37 | 16.43× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.31 | 441.80 | 17.46× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.03 | 299.40 | 12.46× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.60 | 157.00 | 10.06× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.68 | 154.40 | 10.52× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.97 | 432.20 | 54.24× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.75 | 280.40 | 41.57× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.61 | 144.30 | 18.97× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.75 | 138.50 | 20.53× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.54 | 701.20 | 93.03× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.74 | 537.00 | 93.59× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.65 | 380.60 | 57.27× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.80 | 374.60 | 64.59× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.47 | 685.50 | 91.74× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 6.01 | 545.10 | 90.73× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.64 | 383.70 | 57.74× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.89 | 373.30 | 63.42× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.37 | 1293.00 | 154.48× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.86 | 758.60 | 156.15× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.42 | 66.60 | 12.28× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.53 | 60.72 | 13.40× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.00 | 112.80 | 18.82× | 0 / 1 |
| TestDurationType/valid/Check | 4.91 | 110.00 | 22.42× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.66 | 420.00 | 63.08× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.96 | 275.20 | 55.48× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.78 | 143.30 | 24.79× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.88 | 137.00 | 28.06× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.77 | 431.00 | 63.63× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.91 | 287.90 | 58.67× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.76 | 141.00 | 24.46× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.84 | 135.20 | 27.92× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.72 | 641.80 | 95.48× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.85 | 482.00 | 99.38× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.98 | 303.10 | 50.72× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.87 | 300.60 | 61.71× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.74 | 571.30 | 84.76× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.73 | 416.30 | 87.98× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.88 | 263.20 | 44.77× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.76 | 258.30 | 54.25× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.42 | 3142.00 | 301.54× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.61 | 2984.00 | 647.43× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.27 | 1979.00 | 315.48× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.66 | 1993.00 | 427.87× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.52 | 4220.00 | 401.14× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.59 | 3892.00 | 848.48× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.28 | 2023.00 | 322.39× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.77 | 2057.00 | 430.88× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.81 | 3265.00 | 302.04× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.79 | 3024.00 | 631.84× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.29 | 1771.00 | 281.47× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.69 | 1752.00 | 373.72× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.31 | 4259.00 | 376.57× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.74 | 4063.00 | 856.45× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.21 | 1990.00 | 320.19× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.74 | 2003.00 | 422.40× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.47 | 457.00 | 26.16× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.98 | 305.50 | 20.39× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.79 | 163.20 | 6.58× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.12 | 155.20 | 6.43× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.14 | 435.20 | 53.49× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.70 | 284.50 | 42.45× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.64 | 143.00 | 18.72× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.65 | 137.80 | 20.73× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.59 | 361.00 | 54.77× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.59 | 186.40 | 40.60× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.65 | 87.72 | 15.53× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.66 | 82.30 | 17.67× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.21 | 574.90 | 33.40× | 0 / 16 |
| TestGtField/invalid/Check | 15.27 | 418.40 | 27.40× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.93 | 272.40 | 16.09× | 0 / 4 |
| TestGtField/valid/Check | 15.29 | 257.40 | 16.83× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.98 | 594.30 | 29.74× | 0 / 16 |
| TestGteField/invalid/Check | 17.77 | 428.70 | 24.12× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.99 | 244.60 | 16.32× | 0 / 4 |
| TestGteField/valid/Check | 13.60 | 241.30 | 17.74× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 133.80 | 4018.00 | 30.03× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.99 | 2411.00 | 482.88× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.33 | 137.20 | 25.76× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.52 | 133.60 | 29.55× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.06 | 529.50 | 74.98× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.09 | 374.40 | 73.53× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.11 | 210.40 | 34.44× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.04 | 207.10 | 41.06× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.81 | 396.20 | 58.17× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.69 | 231.70 | 49.37× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.86 | 93.68 | 15.98× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.71 | 85.09 | 18.05× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.98 | 430.60 | 30.80× | 0 / 12 |
| TestIsGt/invalid/Check | 12.62 | 259.20 | 20.54× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.35 | 119.60 | 8.96× | 0 / 1 |
| TestIsGt/valid/Check | 12.70 | 114.50 | 9.02× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.23 | 435.40 | 23.88× | 0 / 12 |
| TestIsGte/invalid/Check | 17.04 | 281.90 | 16.54× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.65 | 117.30 | 10.07× | 0 / 1 |
| TestIsGte/valid/Check | 10.76 | 114.90 | 10.68× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.31 | 437.40 | 30.57× | 0 / 12 |
| TestIsLt/invalid/Check | 12.64 | 269.50 | 21.32× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.90 | 124.20 | 8.94× | 0 / 1 |
| TestIsLt/valid/Check | 12.60 | 117.40 | 9.32× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.16 | 443.60 | 24.43× | 0 / 12 |
| TestIsLte/invalid/Check | 17.27 | 289.70 | 16.77× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.77 | 122.50 | 10.41× | 0 / 1 |
| TestIsLte/valid/Check | 10.57 | 120.00 | 11.35× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.17 | 521.60 | 72.73× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.28 | 377.40 | 71.44× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.09 | 198.20 | 32.57× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.96 | 190.50 | 38.44× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.66 | 402.30 | 60.43× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.70 | 234.30 | 49.84× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.75 | 94.92 | 16.50× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.65 | 93.21 | 20.03× | 0 / 1 |
| TestKeys/invalid/AllIssues | 138.90 | 1659.00 | 11.94× | 1 / 38 |
| TestKeys/invalid/Check | 22.23 | 1517.00 | 68.24× | 0 / 37 |
| TestKeys/valid/AllIssues | 90.82 | 1001.00 | 11.02× | 0 / 22 |
| TestKeys/valid/Check | 83.11 | 1004.00 | 12.08× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.86 | 410.40 | 59.79× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.71 | 235.00 | 49.88× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.92 | 91.26 | 15.42× | 0 / 1 |
| TestLenValidation/valid/Check | 4.72 | 85.51 | 18.11× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.81 | 352.40 | 60.67× | 0 / 8 |
| TestLookup/valid/Check | 4.68 | 353.10 | 75.50× | 0 / 8 |
| TestLtField/invalid/AllIssues | 18.08 | 579.90 | 32.07× | 0 / 16 |
| TestLtField/invalid/Check | 9.56 | 422.20 | 44.15× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.82 | 265.60 | 15.79× | 0 / 4 |
| TestLtField/valid/Check | 15.37 | 260.90 | 16.97× | 0 / 4 |
| TestLteField/invalid/AllIssues | 20.03 | 598.60 | 29.89× | 0 / 16 |
| TestLteField/invalid/Check | 10.98 | 448.80 | 40.87× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.89 | 257.90 | 17.32× | 0 / 4 |
| TestLteField/valid/Check | 13.81 | 253.90 | 18.39× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 88.60 | 989.10 | 11.16× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 33.10 | 948.70 | 28.66× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 47.19 | 899.80 | 19.07× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.35 | 891.20 | 24.52× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 36.23 | 348.10 | 9.61× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.53 | 333.70 | 9.95× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 75.98 | 553.60 | 7.29× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.90 | 484.50 | 16.20× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 36.20 | 347.90 | 9.61× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.12 | 352.10 | 10.96× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 8.17 | 113.00 | 13.83× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.92 | 96.77 | 12.22× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 109.00 | 838.60 | 7.69× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 30.89 | 775.40 | 25.10× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 70.88 | 619.90 | 8.75× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 60.04 | 629.80 | 10.49× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 42.91 | 484.50 | 11.29× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.79 | 439.80 | 15.83× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 36.82 | 308.40 | 8.38× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.64 | 293.40 | 9.27× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 68.28 | 587.80 | 8.61× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.18 | 535.80 | 19.01× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 40.47 | 343.50 | 8.49× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.26 | 342.10 | 9.43× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 32.93 | 261.50 | 7.94× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.71 | 257.40 | 8.38× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 65.39 | 480.50 | 7.35× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.89 | 435.70 | 15.08× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 36.99 | 313.60 | 8.48× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.12 | 308.60 | 9.61× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 71.84 | 532.70 | 7.42× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.65 | 482.90 | 16.29× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 72.86 | 579.20 | 7.95× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.47 | 529.20 | 16.30× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 37.55 | 380.70 | 10.14× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.21 | 374.40 | 11.27× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 71.27 | 829.70 | 11.64× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.02 | 781.80 | 26.04× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 66.11 | 550.30 | 8.32× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.06 | 489.60 | 18.09× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 86.78 | 850.10 | 9.80× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.69 | 776.60 | 21.76× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 70.59 | 562.30 | 7.97× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.58 | 504.60 | 17.66× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.80 | 405.10 | 59.59× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.57 | 241.60 | 52.92× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.79 | 100.10 | 17.30× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.66 | 95.69 | 20.53× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.79 | 416.80 | 61.35× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.67 | 252.70 | 54.17× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.84 | 120.40 | 20.62× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.74 | 115.40 | 24.34× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.56 | 383.60 | 58.48× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.57 | 233.90 | 51.15× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.77 | 95.60 | 16.58× | 0 / 1 |
| TestMinValidation/valid/Check | 4.63 | 92.99 | 20.07× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.60 | 1049.00 | 34.28× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.76 | 621.60 | 130.48× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.48 | 475.70 | 73.40× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.80 | 463.40 | 96.58× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.76 | 524.30 | 77.58× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.79 | 370.10 | 77.23× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.91 | 270.60 | 45.76× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.73 | 266.10 | 56.31× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.55 | 342.40 | 52.28× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.72 | 186.00 | 39.44× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.57 | 121.10 | 21.73× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.56 | 111.90 | 24.52× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.73 | 465.50 | 53.32× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.92 | 310.40 | 44.87× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.65 | 151.30 | 7.70× | 0 / 1 |
| TestOmitZero/valid/Check | 18.12 | 147.40 | 8.13× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.75 | 279.20 | 41.39× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.67 | 227.80 | 48.81× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.81 | 73.89 | 12.71× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.73 | 68.15 | 14.42× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.73 | 409.70 | 60.88× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.66 | 263.30 | 56.48× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.80 | 108.50 | 18.70× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.84 | 106.50 | 22.01× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.78 | 429.80 | 63.43× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.86 | 273.80 | 56.33× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.55 | 57.06 | 10.28× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.53 | 50.61 | 11.18× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.66 | 120.00 | 21.20× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.54 | 112.20 | 24.70× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.77 | 683.80 | 100.97× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.72 | 533.60 | 113.12× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.71 | 518.10 | 77.21× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.61 | 456.60 | 99.15× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.73 | 325.40 | 56.75× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.77 | 303.30 | 63.62× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.78 | 370.70 | 54.67× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.69 | 222.40 | 47.39× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.78 | 84.72 | 14.67× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.64 | 79.86 | 17.21× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.72 | 715.60 | 106.42× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.72 | 558.60 | 118.25× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.97 | 260.70 | 43.65× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.90 | 251.40 | 51.32× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.41 | 1971.00 | 307.68× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.21 | 1947.00 | 373.78× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.69 | 1883.00 | 216.59× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.55 | 1578.00 | 284.43× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.17 | 696.70 | 97.17× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.96 | 702.10 | 117.74× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.80 | 328.50 | 56.59× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.84 | 324.20 | 67.01× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.93 | 313.20 | 52.78× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.79 | 315.40 | 65.79× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.64 | 644.60 | 97.01× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.80 | 463.10 | 96.42× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.66 | 432.70 | 64.99× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.78 | 279.90 | 58.59× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.71 | 141.30 | 24.74× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.58 | 138.40 | 30.22× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.62 | 424.80 | 64.12× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.61 | 279.30 | 60.61× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.75 | 139.50 | 24.27× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.78 | 136.80 | 28.64× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.53 | 2087.00 | 218.90× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.78 | 1185.00 | 247.75× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.39 | 372.50 | 58.29× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.95 | 365.90 | 73.98× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.58 | 3365.00 | 290.59× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.69 | 1901.00 | 404.99× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.38 | 457.90 | 71.71× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.74 | 464.30 | 97.93× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.31 | 2200.00 | 236.31× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.58 | 1291.00 | 281.82× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.29 | 358.60 | 57.02× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.70 | 358.80 | 76.31× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 140.80 | 1114.00 | 7.91× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.07 | 1084.00 | 20.05× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 75.26 | 911.00 | 12.10× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 65.11 | 898.10 | 13.79× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.60 | 392.30 | 59.48× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.60 | 242.00 | 52.65× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.71 | 387.30 | 50.25× | 0 / 12 |
| TestTranslations/invalid/Check | 5.64 | 238.90 | 42.37× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.89 | 486.90 | 70.69× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.77 | 272.50 | 57.18× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.89 | 198.90 | 33.75× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.85 | 198.20 | 40.89× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.64 | 197.60 | 29.74× | 0 / 3 |
| eq/invalid/Check | 4.72 | 172.30 | 36.47× | 0 / 3 |
| eq/valid/AllIssues | 5.79 | 54.47 | 9.41× | 0 / 0 |
| eq/valid/Check | 4.77 | 50.59 | 10.60× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.68 | 190.70 | 28.53× | 0 / 3 |
| eqfield/invalid/Check | 4.72 | 166.30 | 35.23× | 0 / 3 |
| eqfield/valid/AllIssues | 5.82 | 51.20 | 8.79× | 0 / 0 |
| eqfield/valid/Check | 4.71 | 45.84 | 9.74× | 0 / 0 |
| gt/invalid/AllIssues | 6.75 | 192.30 | 28.51× | 0 / 3 |
| gt/invalid/Check | 4.70 | 167.90 | 35.75× | 0 / 3 |
| gt/valid/AllIssues | 5.96 | 54.10 | 9.08× | 0 / 0 |
| gt/valid/Check | 4.71 | 48.94 | 10.39× | 0 / 0 |
| gte/invalid/AllIssues | 6.78 | 194.80 | 28.73× | 0 / 3 |
| gte/invalid/Check | 4.72 | 167.30 | 35.47× | 0 / 3 |
| gte/valid/AllIssues | 5.87 | 69.98 | 11.91× | 0 / 0 |
| gte/valid/Check | 4.69 | 64.93 | 13.84× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.78 | 191.70 | 28.29× | 0 / 3 |
| gtefield/invalid/Check | 4.69 | 169.20 | 36.05× | 0 / 3 |
| gtefield/valid/AllIssues | 5.85 | 50.86 | 8.69× | 0 / 0 |
| gtefield/valid/Check | 4.73 | 45.61 | 9.65× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.67 | 190.30 | 28.53× | 0 / 3 |
| gtfield/invalid/Check | 4.72 | 168.90 | 35.79× | 0 / 3 |
| gtfield/valid/AllIssues | 5.84 | 51.31 | 8.79× | 0 / 0 |
| gtfield/valid/Check | 4.72 | 46.45 | 9.85× | 0 / 0 |
| len/invalid/AllIssues | 6.79 | 194.10 | 28.61× | 0 / 3 |
| len/invalid/Check | 4.80 | 169.20 | 35.22× | 0 / 3 |
| len/valid/AllIssues | 5.87 | 55.07 | 9.39× | 0 / 0 |
| len/valid/Check | 4.72 | 50.60 | 10.71× | 0 / 0 |
| lt/invalid/AllIssues | 6.79 | 201.10 | 29.63× | 0 / 3 |
| lt/invalid/Check | 4.80 | 178.50 | 37.20× | 0 / 3 |
| lt/valid/AllIssues | 5.89 | 65.84 | 11.17× | 0 / 0 |
| lt/valid/Check | 4.74 | 59.49 | 12.56× | 0 / 0 |
| lte/invalid/AllIssues | 6.83 | 203.90 | 29.83× | 0 / 3 |
| lte/invalid/Check | 4.68 | 182.70 | 39.06× | 0 / 3 |
| lte/valid/AllIssues | 6.02 | 62.93 | 10.45× | 0 / 0 |
| lte/valid/Check | 4.74 | 58.92 | 12.42× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.78 | 196.30 | 28.97× | 0 / 3 |
| ltefield/invalid/Check | 4.72 | 170.20 | 36.06× | 0 / 3 |
| ltefield/valid/AllIssues | 5.86 | 51.64 | 8.81× | 0 / 0 |
| ltefield/valid/Check | 4.74 | 46.72 | 9.86× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.91 | 192.10 | 27.80× | 0 / 3 |
| ltfield/invalid/Check | 4.71 | 171.60 | 36.41× | 0 / 3 |
| ltfield/valid/AllIssues | 5.88 | 51.47 | 8.75× | 0 / 0 |
| ltfield/valid/Check | 4.74 | 46.25 | 9.76× | 0 / 0 |
| max/invalid/AllIssues | 6.84 | 204.70 | 29.91× | 0 / 3 |
| max/invalid/Check | 4.74 | 180.30 | 38.07× | 0 / 3 |
| max/valid/AllIssues | 5.76 | 65.29 | 11.34× | 0 / 0 |
| max/valid/Check | 4.72 | 60.92 | 12.91× | 0 / 0 |
| min/invalid/AllIssues | 6.79 | 203.10 | 29.91× | 0 / 3 |
| min/invalid/Check | 4.71 | 184.80 | 39.24× | 0 / 3 |
| min/valid/AllIssues | 6.47 | 67.63 | 10.45× | 0 / 0 |
| min/valid/Check | 4.68 | 62.72 | 13.41× | 0 / 0 |
| ne/invalid/AllIssues | 6.83 | 192.40 | 28.18× | 0 / 3 |
| ne/invalid/Check | 4.73 | 169.10 | 35.78× | 0 / 3 |
| ne/valid/AllIssues | 6.02 | 56.40 | 9.37× | 0 / 0 |
| ne/valid/Check | 4.75 | 50.08 | 10.53× | 0 / 0 |
| nefield/invalid/AllIssues | 6.83 | 201.70 | 29.52× | 0 / 3 |
| nefield/invalid/Check | 4.77 | 173.20 | 36.32× | 0 / 3 |
| nefield/valid/AllIssues | 5.99 | 52.83 | 8.83× | 0 / 0 |
| nefield/valid/Check | 4.79 | 47.10 | 9.84× | 0 / 0 |
| omitempty/valid/AllIssues | 5.78 | 45.66 | 7.90× | 0 / 0 |
| omitempty/valid/Check | 4.72 | 40.83 | 8.64× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.97 | 514.50 | 73.81× | 0 / 12 |
| excluded_if/invalid/Check | 4.85 | 379.90 | 78.31× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.07 | 243.60 | 40.12× | 0 / 3 |
| excluded_if/valid/Check | 4.90 | 245.80 | 50.16× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.74 | 491.80 | 73.01× | 0 / 12 |
| excluded_unless/invalid/Check | 4.75 | 369.60 | 77.78× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.84 | 216.20 | 37.01× | 0 / 3 |
| excluded_unless/valid/Check | 4.79 | 211.80 | 44.18× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.75 | 524.10 | 77.68× | 0 / 12 |
| excluded_with/invalid/Check | 4.69 | 392.20 | 83.55× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.87 | 227.40 | 38.76× | 0 / 3 |
| excluded_with/valid/Check | 4.70 | 223.20 | 47.53× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.80 | 604.60 | 88.87× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.70 | 490.50 | 104.30× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.86 | 285.30 | 48.68× | 0 / 4 |
| excluded_with_all/valid/Check | 4.74 | 289.80 | 61.11× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.77 | 497.40 | 73.51× | 0 / 12 |
| excluded_without/invalid/Check | 4.77 | 368.80 | 77.25× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.84 | 239.80 | 41.07× | 0 / 3 |
| excluded_without/valid/Check | 4.93 | 235.30 | 47.76× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.73 | 580.70 | 86.25× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.74 | 455.60 | 96.18× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.86 | 251.90 | 43.02× | 0 / 3 |
| excluded_without_all/valid/Check | 4.72 | 243.70 | 51.63× | 0 / 3 |
| required_if/invalid/AllIssues | 6.69 | 516.50 | 77.16× | 0 / 12 |
| required_if/invalid/Check | 4.90 | 403.20 | 82.32× | 0 / 9 |
| required_if/valid/AllIssues | 5.85 | 220.90 | 37.79× | 0 / 2 |
| required_if/valid/Check | 4.70 | 211.60 | 45.07× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.73 | 494.70 | 73.46× | 0 / 12 |
| required_unless/invalid/Check | 4.79 | 375.00 | 78.26× | 0 / 9 |
| required_unless/valid/AllIssues | 5.83 | 219.50 | 37.62× | 0 / 3 |
| required_unless/valid/Check | 4.75 | 217.00 | 45.70× | 0 / 3 |
| required_with/invalid/AllIssues | 6.72 | 487.30 | 72.53× | 0 / 12 |
| required_with/invalid/Check | 4.69 | 374.50 | 79.87× | 0 / 9 |
| required_with/valid/AllIssues | 5.83 | 216.00 | 37.02× | 0 / 3 |
| required_with/valid/Check | 4.64 | 212.00 | 45.69× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.72 | 654.20 | 97.29× | 0 / 15 |
| required_with_all/invalid/Check | 4.99 | 535.90 | 107.39× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.80 | 254.50 | 43.90× | 0 / 3 |
| required_with_all/valid/Check | 4.80 | 247.00 | 51.50× | 0 / 3 |
| required_without/invalid/AllIssues | 6.93 | 479.80 | 69.27× | 0 / 11 |
| required_without/invalid/Check | 4.93 | 356.30 | 72.20× | 0 / 8 |
| required_without/valid/AllIssues | 6.12 | 229.70 | 37.54× | 0 / 3 |
| required_without/valid/Check | 5.11 | 226.60 | 44.33× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.60 | 448.90 | 68.06× | 0 / 12 |
| required_without_all/invalid/Check | 4.66 | 336.40 | 72.24× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.86 | 200.30 | 34.16× | 0 / 4 |
| required_without_all/valid/Check | 4.68 | 192.30 | 41.05× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.72 | 473.60 | 70.42× | 0 / 11 |
| skip_unless/invalid/Check | 4.75 | 349.80 | 73.60× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.89 | 200.80 | 34.06× | 0 / 2 |
| skip_unless/valid/Check | 4.73 | 197.60 | 41.76× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 83.97 | 633.70 | 7.55× | 0 / 14 |
| dive/invalid/Check | 33.56 | 589.10 | 17.55× | 0 / 13 |
| dive/valid/AllIssues | 41.99 | 374.60 | 8.92× | 0 / 7 |
| dive/valid/Check | 36.46 | 367.30 | 10.07× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.48 | 358.60 | 55.32× | 0 / 8 |
| excluded_with/invalid/Check | 4.68 | 301.90 | 64.56× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.82 | 173.80 | 29.85× | 0 / 2 |
| excluded_with/valid/Check | 4.69 | 172.10 | 36.69× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.62 | 468.30 | 70.76× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.67 | 418.10 | 89.51× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.94 | 241.00 | 40.60× | 0 / 3 |
| excluded_with_all/valid/Check | 4.77 | 237.40 | 49.77× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.58 | 341.40 | 51.86× | 0 / 8 |
| excluded_without/invalid/Check | 4.69 | 293.00 | 62.46× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.92 | 169.90 | 28.71× | 0 / 2 |
| excluded_without/valid/Check | 4.77 | 165.50 | 34.68× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.70 | 459.70 | 68.59× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.74 | 414.40 | 87.39× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.89 | 185.30 | 31.47× | 0 / 2 |
| excluded_without_all/valid/Check | 4.70 | 183.60 | 39.04× | 0 / 2 |
| gt/invalid/AllIssues | 46.28 | 563.20 | 12.17× | 0 / 12 |
| gt/invalid/Check | 17.70 | 493.90 | 27.90× | 0 / 11 |
| gt/valid/AllIssues | 15.10 | 167.90 | 11.12× | 0 / 2 |
| gt/valid/Check | 13.19 | 160.50 | 12.17× | 0 / 2 |
| gte/invalid/AllIssues | 6.83 | 209.60 | 30.71× | 0 / 4 |
| gte/invalid/Check | 4.68 | 161.40 | 34.47× | 0 / 3 |
| gte/valid/AllIssues | 5.70 | 49.25 | 8.64× | 0 / 0 |
| gte/valid/Check | 4.71 | 44.45 | 9.44× | 0 / 0 |
| len/invalid/AllIssues | 29.81 | 416.70 | 13.98× | 0 / 9 |
| len/invalid/Check | 13.70 | 372.00 | 27.15× | 0 / 8 |
| len/valid/AllIssues | 5.80 | 49.84 | 8.59× | 0 / 0 |
| len/valid/Check | 4.69 | 45.50 | 9.70× | 0 / 0 |
| lt/invalid/AllIssues | 6.42 | 205.70 | 32.05× | 0 / 4 |
| lt/invalid/Check | 4.67 | 158.90 | 34.01× | 0 / 3 |
| lte/invalid/AllIssues | 6.51 | 205.30 | 31.53× | 0 / 4 |
| lte/invalid/Check | 4.57 | 161.60 | 35.35× | 0 / 3 |
| min/invalid/AllIssues | 6.63 | 207.80 | 31.34× | 0 / 4 |
| min/invalid/Check | 4.79 | 162.40 | 33.92× | 0 / 3 |
| min/valid/AllIssues | 5.77 | 49.64 | 8.60× | 0 / 0 |
| min/valid/Check | 4.82 | 45.56 | 9.46× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.74 | 222.60 | 33.01× | 0 / 4 |
| omitempty/invalid/Check | 4.80 | 178.10 | 37.09× | 0 / 3 |
| omitempty/valid/AllIssues | 5.79 | 47.45 | 8.19× | 0 / 0 |
| omitempty/valid/Check | 4.73 | 42.86 | 9.06× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.45 | 225.90 | 35.02× | 0 / 4 |
| omitzero/invalid/Check | 4.73 | 179.70 | 37.96× | 0 / 3 |
| omitzero/valid/AllIssues | 5.78 | 46.04 | 7.96× | 0 / 0 |
| omitzero/valid/Check | 4.77 | 40.96 | 8.58× | 0 / 0 |
| required/invalid/AllIssues | 54.03 | 549.60 | 10.17× | 0 / 12 |
| required/invalid/Check | 22.93 | 500.60 | 21.83× | 0 / 11 |
| required/valid/AllIssues | 5.77 | 42.89 | 7.44× | 0 / 0 |
| required/valid/Check | 4.60 | 37.98 | 8.26× | 0 / 0 |
| required_if/invalid/AllIssues | 6.81 | 365.80 | 53.72× | 0 / 8 |
| required_if/invalid/Check | 4.66 | 321.50 | 68.99× | 0 / 7 |
| required_if/valid/AllIssues | 6.64 | 192.50 | 29.00× | 0 / 2 |
| required_if/valid/Check | 4.66 | 188.40 | 40.46× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.57 | 323.70 | 49.26× | 0 / 7 |
| required_unless/invalid/Check | 4.66 | 278.10 | 59.64× | 0 / 6 |
| required_unless/valid/AllIssues | 5.85 | 182.40 | 31.20× | 0 / 2 |
| required_unless/valid/Check | 4.76 | 182.50 | 38.37× | 0 / 2 |
| required_with/invalid/AllIssues | 6.57 | 371.70 | 56.61× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 324.50 | 70.28× | 0 / 8 |
| required_with/valid/AllIssues | 5.85 | 184.00 | 31.43× | 0 / 2 |
| required_with/valid/Check | 4.66 | 178.70 | 38.35× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.39 | 363.70 | 56.87× | 0 / 9 |
| required_with_all/invalid/Check | 4.63 | 321.90 | 69.48× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.88 | 184.60 | 31.42× | 0 / 2 |
| required_with_all/valid/Check | 4.69 | 176.80 | 37.69× | 0 / 2 |
| required_without/valid/AllIssues | 5.82 | 172.40 | 29.63× | 0 / 2 |
| required_without/valid/Check | 4.74 | 171.90 | 36.28× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.83 | 194.70 | 33.41× | 0 / 2 |
| required_without_all/valid/Check | 4.69 | 191.40 | 40.79× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.51 | 360.80 | 55.42× | 0 / 9 |
| skip_unless/invalid/Check | 4.62 | 312.70 | 67.71× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.87 | 172.10 | 29.33× | 0 / 1 |
| skip_unless/valid/Check | 4.78 | 167.50 | 35.06× | 0 / 1 |
| unique/invalid/AllIssues | 39.95 | 423.30 | 10.60× | 0 / 8 |
| unique/invalid/Check | 37.62 | 357.80 | 9.51× | 0 / 7 |
| unique/valid/AllIssues | 35.82 | 251.90 | 7.03× | 0 / 4 |
| unique/valid/Check | 35.06 | 247.70 | 7.07× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.53 | 566.10 | 75.22× | 0 / 14 |
| eqcsfield/invalid/Check | 5.63 | 438.50 | 77.93× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.79 | 195.80 | 28.86× | 0 / 2 |
| eqcsfield/valid/Check | 6.08 | 200.80 | 33.05× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.53 | 322.60 | 42.84× | 0 / 8 |
| eqfield/invalid/Check | 5.62 | 289.50 | 51.51× | 0 / 8 |
| eqfield/valid/AllIssues | 6.72 | 140.70 | 20.95× | 0 / 2 |
| eqfield/valid/Check | 5.87 | 132.00 | 22.49× | 0 / 2 |
| gt/invalid/AllIssues | 54.28 | 993.80 | 18.31× | 1 / 31 |
| gt/invalid/Check | 19.47 | 892.90 | 45.86× | 0 / 28 |
| gt/valid/AllIssues | 25.85 | 117.10 | 4.53× | 0 / 1 |
| gt/valid/Check | 25.11 | 113.80 | 4.53× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.41 | 565.90 | 76.34× | 0 / 14 |
| gtcsfield/invalid/Check | 5.56 | 445.20 | 80.13× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.76 | 298.10 | 44.11× | 0 / 5 |
| gtcsfield/valid/Check | 5.63 | 292.40 | 51.92× | 0 / 5 |
| gte/invalid/AllIssues | 32.22 | 281.20 | 8.73× | 0 / 4 |
| gte/invalid/Check | 31.69 | 231.10 | 7.29× | 0 / 4 |
| gte/valid/AllIssues | 32.59 | 136.30 | 4.18× | 0 / 1 |
| gte/valid/Check | 31.80 | 132.50 | 4.17× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.42 | 567.90 | 76.54× | 0 / 14 |
| gtecsfield/invalid/Check | 5.75 | 448.40 | 78.02× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.77 | 301.60 | 44.53× | 0 / 5 |
| gtecsfield/valid/Check | 6.13 | 297.90 | 48.58× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.60 | 330.80 | 43.51× | 0 / 8 |
| gtefield/invalid/Check | 5.77 | 285.50 | 49.51× | 0 / 8 |
| gtefield/valid/AllIssues | 6.78 | 174.20 | 25.68× | 0 / 4 |
| gtefield/valid/Check | 5.80 | 176.90 | 30.52× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.52 | 327.70 | 43.55× | 0 / 8 |
| gtfield/invalid/Check | 5.79 | 285.30 | 49.23× | 0 / 8 |
| gtfield/valid/AllIssues | 6.77 | 172.40 | 25.48× | 0 / 4 |
| gtfield/valid/Check | 5.79 | 169.40 | 29.28× | 0 / 4 |
| lt/invalid/AllIssues | 32.45 | 267.30 | 8.24× | 0 / 4 |
| lt/invalid/Check | 32.02 | 225.20 | 7.03× | 0 / 4 |
| lt/valid/AllIssues | 32.19 | 135.50 | 4.21× | 0 / 1 |
| lt/valid/Check | 31.83 | 129.20 | 4.06× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.45 | 560.10 | 75.20× | 0 / 14 |
| ltcsfield/invalid/Check | 5.62 | 441.90 | 78.66× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.74 | 293.10 | 43.51× | 0 / 5 |
| ltcsfield/valid/Check | 5.65 | 293.40 | 51.96× | 0 / 5 |
| lte/invalid/AllIssues | 32.02 | 275.00 | 8.59× | 0 / 4 |
| lte/invalid/Check | 31.86 | 236.80 | 7.43× | 0 / 4 |
| lte/valid/AllIssues | 32.30 | 134.60 | 4.17× | 0 / 1 |
| lte/valid/Check | 31.81 | 131.70 | 4.14× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.61 | 564.50 | 74.18× | 0 / 14 |
| ltecsfield/invalid/Check | 5.62 | 443.30 | 78.91× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.79 | 300.80 | 44.27× | 0 / 5 |
| ltecsfield/valid/Check | 5.93 | 296.60 | 50.01× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.60 | 329.30 | 43.31× | 0 / 8 |
| ltefield/invalid/Check | 5.77 | 287.60 | 49.85× | 0 / 8 |
| ltefield/valid/AllIssues | 6.74 | 173.20 | 25.70× | 0 / 4 |
| ltefield/valid/Check | 5.79 | 170.60 | 29.44× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.57 | 329.70 | 43.57× | 0 / 8 |
| ltfield/invalid/Check | 5.76 | 282.50 | 49.05× | 0 / 8 |
| ltfield/valid/AllIssues | 6.78 | 173.30 | 25.56× | 0 / 4 |
| ltfield/valid/Check | 5.85 | 167.80 | 28.67× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.48 | 413.90 | 55.31× | 0 / 8 |
| necsfield/invalid/Check | 5.69 | 321.20 | 56.41× | 0 / 7 |
| necsfield/valid/AllIssues | 6.83 | 292.60 | 42.87× | 0 / 5 |
| necsfield/valid/Check | 5.71 | 290.90 | 50.90× | 0 / 5 |
| nefield/invalid/AllIssues | 7.60 | 280.30 | 36.90× | 0 / 5 |
| nefield/invalid/Check | 5.78 | 267.70 | 46.35× | 0 / 5 |
| nefield/valid/AllIssues | 6.78 | 163.40 | 24.10× | 0 / 4 |
| nefield/valid/Check | 5.70 | 160.10 | 28.09× | 0 / 4 |
| required/invalid/AllIssues | 29.15 | 583.90 | 20.03× | 0 / 13 |
| required/invalid/Check | 26.44 | 520.30 | 19.68× | 0 / 11 |
| required/valid/AllIssues | 13.94 | 153.00 | 10.98× | 0 / 2 |
| required/valid/Check | 12.76 | 142.70 | 11.18× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.51× / — | 3.04× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.78× / 42.92× | 17.44× / 35.86× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.57× / 38.18× | 18.50× / 32.99× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.84× / 13.23× | 6.87× / 13.56× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.62× / 15.81× | 4.55× / 15.40× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.98× / 39.35× | 20.79× / 30.80× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.20× / 5.57× | 6.52× / 5.54× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.92× / 23.93× | 5.74× / 21.79× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.62× / 7.23× | 3.50× / 7.89× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.80× / 41.89× | 7.36× / 32.06× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 55.63× / 82.18× | 41.55× / 19.03× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.50× / 42.98× | 15.07× / 39.56× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.07× / 31.89× | 7.71× / 26.82× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.95× / 31.31× | 7.74× / 26.54× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.70× / 34.30× | 8.53× / 26.93× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.12× / — | 8.92× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 50.16× / 78.31× | 40.12× / 73.81× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 44.18× / 77.78× | 37.01× / 73.01× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.53× / 83.55× | 38.76× / 77.68× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 61.11× / 104.30× | 48.68× / 88.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 47.76× / 77.25× | 41.07× / 73.51× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 51.63× / 96.18× | 43.02× / 86.25× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.09× / 23.07× | 5.89× / 21.48× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.22× / 15.59× | 2.41× / 14.53× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.05× / 231.60× | 7.91× / 20.33× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.44× / 36.57× | 10.95× / 29.07× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.37× / 36.13× | 9.20× / 28.69× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.58× / 36.22× | 9.13× / 28.80× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.85× / 44.52× | 19.69× / 41.56× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.01× / 16.13× | 15.94× / 14.93× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.43× / 18.02× | 3.72× / 19.63× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.94× / 7.00× | 2.03× / 7.07× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.44× / 39.06× | 8.36× / 22.32× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.80× / 30.14× | 6.57× / 25.37× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.23× / 33.10× | 7.71× / 26.70× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.82× / 36.54× | 11.27× / 29.14× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.46× / 35.81× | 9.11× / 28.47× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.32× / 35.92× | 9.11× / 28.63× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.98× / 32.50× | 8.85× / 27.41× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.72× / 29.91× | 4.52× / 25.26× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.80× / 36.96× | 8.72× / 29.27× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.50× / — | 9.41× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.86× / 40.16× | 13.14× / 31.70× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.65× / 35.42× | 14.88× / 29.70× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.92× / 43.23× | 7.15× / 35.05× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.26× / — | 4.71× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.14× / 39.28× | 6.74× / 30.43× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.26× / 35.20× | 8.52× / 28.09× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 19.11× / 40.83× | 18.66× / 33.96× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.62× / 35.72× | 11.23× / 26.26× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.07× / 82.32× | 37.79× / 77.16× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 45.70× / 78.26× | 37.62× / 73.46× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.69× / 79.87× | 37.02× / 72.53× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 51.50× / 107.39× | 43.90× / 97.29× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 44.33× / 72.20× | 37.54× / 69.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.05× / 72.24× | 34.16× / 68.06× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.76× / 73.60× | 34.06× / 70.42× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.88× / 32.42× | 8.01× / 27.12× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.15× / 33.84× | 7.48× / 27.11× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.55× / 36.72× | 18.25× / 30.90× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.83× / 30.49× | 6.75× / 25.58× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.78× / 22.93× | 10.87× / 22.94× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.27× / 22.61× | 11.14× / 22.41× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.66%** of runtime statements. The union with the new upstream and core tests covers **97.66%** (0 additional statements out of 725). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 83.97 | 7.55× | 0 | False |
| Rules/gt/invalid/AllIssues | 67.14 | 20.33× | 2 | False |
| Times/gt/invalid/AllIssues | 54.28 | 18.31× | 1 | False |
| Maps/required/invalid/AllIssues | 54.03 | 10.17× | 0 | False |
| Maps/gt/invalid/AllIssues | 46.28 | 12.17× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 43.82 | 4.55× | 0 | False |
| Rules/email/valid/AllIssues | 43.19 | 15.07× | 0 | False |
| Maps/dive/valid/AllIssues | 41.99 | 8.92× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 140.80 | 7.91× | 1 | False |
| TestKeys/invalid/AllIssues | 138.90 | 11.94× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 133.80 | 30.03× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 109.00 | 7.69× | 1 | False |
| TestKeys/valid/AllIssues | 90.82 | 11.02× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 88.60 | 11.16× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 86.78 | 9.80× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 86.08 | 29.29× | 3 | False |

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
  --current-label 'Small map entry traversal' \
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
