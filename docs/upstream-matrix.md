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
| dive/invalid | 21.22 | 541.00 | 25.49× | 1 / 19 |
| dive/valid | 2.84 | 353.50 | 124.56× | 0 / 11 |
| empty | 1.92 | 32.52 | 16.91× | 0 / 0 |
| integer_bounds/high | 2.35 | 272.00 | 115.50× | 0 / 8 |
| integer_bounds/low | 2.32 | 251.90 | 108.62× | 0 / 8 |
| integer_bounds/valid | 1.90 | 99.07 | 52.14× | 0 / 1 |
| length/invalid | 3.61 | 266.30 | 73.77× | 0 / 8 |
| length/valid | 5.36 | 85.78 | 16.00× | 0 / 1 |
| multiple_rules/valid | 4.40 | 152.10 | 34.58× | 0 / 1 |
| nested/invalid | 3.84 | 724.50 | 188.48× | 0 / 21 |
| nested/nil | 2.40 | 206.00 | 85.98× | 0 / 6 |
| nested/valid | 2.31 | 317.80 | 137.87× | 0 / 8 |
| required_pointers/nil | 3.58 | 539.20 | 150.78× | 0 / 16 |
| required_pointers/zero | 2.09 | 203.90 | 97.70× | 0 / 6 |
| required_slice/nil | 2.49 | 257.90 | 103.62× | 0 / 8 |
| required_slice/valid | 1.89 | 82.37 | 43.67× | 0 / 1 |
| required_values/invalid | 3.59 | 649.80 | 181.15× | 0 / 22 |
| required_values/valid | 2.03 | 156.90 | 77.33× | 0 / 3 |
| siblings/invalid | 2.42 | 334.30 | 138.20× | 0 / 11 |
| siblings/valid | 1.89 | 163.30 | 86.49× | 0 / 4 |
| slice_bounds/empty | 2.35 | 269.30 | 114.50× | 0 / 8 |
| slice_bounds/long | 2.33 | 292.10 | 125.63× | 0 / 8 |
| slice_bounds/valid | 1.89 | 110.00 | 58.26× | 0 / 1 |
| string_bounds/empty | 3.45 | 259.40 | 75.21× | 0 / 8 |
| string_bounds/long | 6.57 | 289.90 | 44.14× | 0 / 8 |
| string_bounds/valid | 4.72 | 105.40 | 22.32× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.57 | 443.80 | 67.54× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.55 | 283.30 | 62.25× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.22 | 142.00 | 27.20× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.47 | 135.70 | 30.35× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 74.08 | 2543.00 | 34.33× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.15 | 1679.00 | 325.83× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.19 | 834.90 | 30.71× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.65 | 546.50 | 117.45× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.53 | 349.60 | 53.56× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.55 | 212.70 | 46.76× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.67 | 70.11 | 12.37× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.56 | 65.04 | 14.28× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.65 | 379.70 | 49.63× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.63 | 232.10 | 41.20× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.04 | 98.42 | 13.98× | 0 / 1 |
| TestChangeTag/valid/Check | 5.70 | 93.52 | 16.41× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.66 | 456.80 | 17.80× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.16 | 298.30 | 12.35× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.78 | 157.90 | 10.01× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.54 | 153.70 | 10.57× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.07 | 425.80 | 52.76× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.53 | 282.00 | 43.17× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.85 | 141.40 | 18.02× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.56 | 142.00 | 21.65× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.44 | 711.80 | 95.63× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.67 | 534.50 | 94.20× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.70 | 381.40 | 56.90× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.68 | 369.00 | 64.94× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.42 | 688.30 | 92.79× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.87 | 526.40 | 89.72× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.67 | 376.60 | 56.43× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.71 | 373.60 | 65.39× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.29 | 1244.00 | 150.08× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.69 | 756.60 | 161.22× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.25 | 65.33 | 12.45× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.48 | 60.09 | 13.41× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.95 | 111.00 | 18.65× | 0 / 1 |
| TestDurationType/valid/Check | 4.72 | 104.30 | 22.11× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.65 | 427.30 | 64.22× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.93 | 282.20 | 57.28× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.71 | 143.30 | 25.07× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.87 | 134.90 | 27.69× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.64 | 435.50 | 65.62× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.75 | 279.10 | 58.72× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.79 | 141.80 | 24.50× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.83 | 138.40 | 28.64× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.77 | 651.60 | 96.22× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.90 | 482.10 | 98.41× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.90 | 299.40 | 50.76× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.86 | 296.20 | 60.97× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.82 | 574.20 | 84.21× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.72 | 414.50 | 87.86× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.85 | 255.90 | 43.75× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.72 | 250.80 | 53.11× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.23 | 3145.00 | 307.43× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.67 | 2971.00 | 636.60× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.25 | 1950.00 | 311.85× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.77 | 1932.00 | 405.12× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.49 | 3962.00 | 377.69× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.71 | 3893.00 | 827.24× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.25 | 2011.00 | 321.55× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.58 | 2020.00 | 440.95× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.79 | 3300.00 | 305.84× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.62 | 3066.00 | 663.35× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.27 | 1746.00 | 278.29× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.64 | 1788.00 | 385.43× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.23 | 4186.00 | 372.75× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.58 | 4010.00 | 875.35× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.26 | 1917.00 | 306.38× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.70 | 1960.00 | 417.02× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.99 | 449.00 | 24.96× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.26 | 295.60 | 20.73× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.59 | 161.20 | 6.56× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.41 | 155.10 | 6.35× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.28 | 432.10 | 52.20× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.52 | 286.20 | 43.91× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.77 | 142.90 | 18.38× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.46 | 138.10 | 21.38× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.62 | 339.50 | 51.31× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.56 | 186.20 | 40.87× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.63 | 84.18 | 14.96× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.56 | 80.99 | 17.75× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.23 | 574.50 | 33.34× | 0 / 16 |
| TestGtField/invalid/Check | 15.25 | 404.20 | 26.50× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.80 | 260.70 | 15.52× | 0 / 4 |
| TestGtField/valid/Check | 15.29 | 254.90 | 16.67× | 0 / 4 |
| TestGteField/invalid/AllIssues | 20.02 | 577.60 | 28.85× | 0 / 16 |
| TestGteField/invalid/Check | 17.82 | 424.80 | 23.84× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.94 | 248.90 | 16.66× | 0 / 4 |
| TestGteField/valid/Check | 13.67 | 240.80 | 17.62× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 118.60 | 3901.00 | 32.89× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.94 | 2417.00 | 489.27× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 133.20 | 25.63× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.46 | 127.10 | 28.48× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.96 | 512.00 | 73.57× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.00 | 360.60 | 72.12× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.09 | 205.70 | 33.79× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.07 | 202.00 | 39.87× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.71 | 388.80 | 57.98× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.69 | 227.80 | 48.57× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.83 | 90.75 | 15.56× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.67 | 84.68 | 18.14× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.01 | 420.70 | 30.03× | 0 / 12 |
| TestIsGt/invalid/Check | 12.81 | 258.40 | 20.17× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.70 | 116.40 | 8.50× | 0 / 1 |
| TestIsGt/valid/Check | 12.65 | 116.70 | 9.23× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.19 | 429.80 | 23.63× | 0 / 12 |
| TestIsGte/invalid/Check | 17.16 | 286.30 | 16.68× | 0 / 7 |
| TestIsGte/valid/AllIssues | 12.09 | 116.40 | 9.63× | 0 / 1 |
| TestIsGte/valid/Check | 10.69 | 114.00 | 10.66× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.18 | 432.60 | 30.51× | 0 / 12 |
| TestIsLt/invalid/Check | 12.73 | 271.70 | 21.34× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.63 | 120.60 | 8.85× | 0 / 1 |
| TestIsLt/valid/Check | 12.65 | 115.20 | 9.11× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.19 | 427.60 | 23.51× | 0 / 12 |
| TestIsLte/invalid/Check | 16.96 | 281.60 | 16.60× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.84 | 122.20 | 10.32× | 0 / 1 |
| TestIsLte/valid/Check | 10.69 | 119.60 | 11.19× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.16 | 515.70 | 72.08× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.30 | 375.10 | 70.80× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.00 | 195.50 | 32.58× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.07 | 192.80 | 38.06× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.58 | 391.00 | 59.38× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.55 | 232.10 | 50.97× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.72 | 94.56 | 16.52× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.59 | 88.81 | 19.33× | 0 / 1 |
| TestKeys/invalid/AllIssues | 129.70 | 1638.00 | 12.63× | 1 / 38 |
| TestKeys/invalid/Check | 5.47 | 1500.00 | 274.17× | 0 / 37 |
| TestKeys/valid/AllIssues | 79.62 | 958.20 | 12.03× | 0 / 22 |
| TestKeys/valid/Check | 12.53 | 969.30 | 77.36× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.76 | 405.10 | 59.93× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.67 | 228.90 | 49.07× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.90 | 91.23 | 15.47× | 0 / 1 |
| TestLenValidation/valid/Check | 4.82 | 85.78 | 17.80× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.72 | 345.10 | 60.32× | 0 / 8 |
| TestLookup/valid/Check | 4.63 | 348.50 | 75.22× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.07 | 570.30 | 33.41× | 0 / 16 |
| TestLtField/invalid/Check | 9.63 | 414.90 | 43.08× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.44 | 260.20 | 15.83× | 0 / 4 |
| TestLtField/valid/Check | 15.16 | 257.40 | 16.98× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.89 | 568.00 | 28.56× | 0 / 16 |
| TestLteField/invalid/Check | 10.69 | 425.10 | 39.77× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.63 | 246.50 | 16.85× | 0 / 4 |
| TestLteField/valid/Check | 13.50 | 241.50 | 17.89× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 84.31 | 955.80 | 11.34× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.83 | 897.40 | 27.33× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 43.80 | 866.50 | 19.78× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.43 | 893.50 | 24.53× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.89 | 316.90 | 9.64× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.75 | 312.00 | 9.53× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 62.58 | 519.40 | 8.30× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.44 | 458.10 | 15.56× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.14 | 327.10 | 10.18× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.52 | 325.20 | 10.32× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.58 | 98.17 | 12.96× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.67 | 93.56 | 12.19× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 91.37 | 786.30 | 8.61× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 30.03 | 750.80 | 25.00× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.52 | 584.30 | 10.34× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.20 | 588.30 | 10.11× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 38.10 | 470.00 | 12.34× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.74 | 412.10 | 14.86× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.43 | 296.20 | 8.86× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.34 | 287.80 | 9.18× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 63.02 | 576.10 | 9.14× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.23 | 521.20 | 18.46× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.08 | 339.20 | 9.40× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.20 | 336.30 | 9.29× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 29.03 | 259.00 | 8.92× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.97 | 253.30 | 8.45× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 61.39 | 482.70 | 7.86× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.26 | 429.40 | 15.19× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.64 | 302.10 | 8.98× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.94 | 299.50 | 9.38× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 65.20 | 520.40 | 7.98× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.19 | 481.70 | 16.50× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 66.69 | 560.70 | 8.41× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.38 | 517.00 | 15.97× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.94 | 374.00 | 11.02× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.13 | 367.80 | 11.10× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 67.14 | 802.90 | 11.96× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.64 | 755.10 | 25.48× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 60.57 | 542.10 | 8.95× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.85 | 489.00 | 18.21× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 83.00 | 826.10 | 9.95× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.48 | 785.10 | 22.13× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 62.59 | 558.60 | 8.92× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.89 | 508.40 | 17.60× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.61 | 402.00 | 60.80× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.56 | 246.20 | 53.94× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.84 | 101.60 | 17.41× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.68 | 99.15 | 21.17× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.80 | 411.00 | 60.43× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.71 | 260.00 | 55.19× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.90 | 120.60 | 20.43× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.69 | 112.90 | 24.06× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.52 | 397.00 | 60.92× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.60 | 230.30 | 50.10× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.83 | 96.64 | 16.57× | 0 / 1 |
| TestMinValidation/valid/Check | 4.65 | 92.92 | 19.99× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.62 | 1067.00 | 34.85× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.78 | 629.90 | 131.86× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.58 | 468.20 | 71.17× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.81 | 463.30 | 96.28× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.82 | 553.80 | 81.23× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.80 | 382.90 | 79.77× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.91 | 279.20 | 47.23× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.76 | 287.10 | 60.30× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.67 | 341.30 | 51.15× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.59 | 189.70 | 41.29× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.57 | 117.10 | 21.01× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.68 | 112.30 | 24.02× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.07 | 476.70 | 52.55× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.09 | 322.10 | 45.42× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.07 | 150.70 | 7.90× | 0 / 1 |
| TestOmitZero/valid/Check | 18.31 | 149.00 | 8.14× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.75 | 290.70 | 43.07× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.78 | 236.80 | 49.53× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.80 | 74.51 | 12.86× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.80 | 69.39 | 14.47× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.71 | 406.80 | 60.58× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.70 | 260.90 | 55.53× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.82 | 110.40 | 18.98× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.68 | 105.60 | 22.55× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.84 | 431.40 | 63.07× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.81 | 282.20 | 58.72× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.62 | 58.75 | 10.45× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.50 | 52.82 | 11.72× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.67 | 119.00 | 20.99× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.60 | 115.60 | 25.12× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.76 | 697.90 | 103.29× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.76 | 526.80 | 110.72× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.58 | 501.30 | 76.24× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.77 | 460.20 | 96.56× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.85 | 312.40 | 53.41× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.79 | 308.60 | 64.44× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.72 | 367.10 | 54.65× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.63 | 217.00 | 46.83× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.87 | 86.70 | 14.76× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.68 | 83.70 | 17.90× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.82 | 720.10 | 105.66× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.81 | 553.10 | 114.92× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.04 | 257.70 | 42.65× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.89 | 255.60 | 52.30× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.41 | 1983.00 | 309.22× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.40 | 2029.00 | 375.46× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.71 | 1782.00 | 204.71× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.39 | 1547.00 | 286.96× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.19 | 700.50 | 97.40× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.98 | 694.20 | 116.01× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.78 | 309.10 | 53.52× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.73 | 304.80 | 64.43× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.85 | 311.70 | 53.27× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.71 | 306.40 | 65.00× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.61 | 605.90 | 91.61× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.85 | 453.00 | 93.46× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.66 | 432.10 | 64.93× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.83 | 285.40 | 59.15× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.68 | 140.20 | 24.67× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.55 | 136.10 | 29.91× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.48 | 420.00 | 64.84× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.58 | 280.30 | 61.13× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.60 | 139.80 | 24.97× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.74 | 136.80 | 28.85× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.44 | 2077.00 | 220.09× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.60 | 1162.00 | 252.66× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.26 | 368.00 | 58.80× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.89 | 360.70 | 73.73× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.52 | 3297.00 | 286.20× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.61 | 1838.00 | 399.04× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.33 | 458.40 | 72.41× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.78 | 459.70 | 96.11× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.36 | 2167.00 | 231.64× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.55 | 1224.00 | 268.95× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.23 | 353.40 | 56.73× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.78 | 351.00 | 73.46× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 126.50 | 1145.00 | 9.05× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.76 | 1114.00 | 20.34× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 67.01 | 909.80 | 13.58× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 67.28 | 895.70 | 13.31× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.56 | 376.60 | 57.39× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.63 | 239.90 | 51.84× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.80 | 386.80 | 49.58× | 0 / 12 |
| TestTranslations/invalid/Check | 5.57 | 236.10 | 42.36× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.94 | 486.00 | 70.05× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.73 | 268.80 | 56.82× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.91 | 198.70 | 33.64× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.82 | 194.90 | 40.40× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.63 | 189.50 | 28.56× | 0 / 3 |
| eq/invalid/Check | 4.71 | 166.00 | 35.26× | 0 / 3 |
| eq/valid/AllIssues | 5.78 | 52.83 | 9.15× | 0 / 0 |
| eq/valid/Check | 4.68 | 48.81 | 10.42× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.61 | 186.70 | 28.23× | 0 / 3 |
| eqfield/invalid/Check | 4.67 | 167.20 | 35.84× | 0 / 3 |
| eqfield/valid/AllIssues | 5.83 | 51.55 | 8.85× | 0 / 0 |
| eqfield/valid/Check | 4.68 | 46.09 | 9.84× | 0 / 0 |
| gt/invalid/AllIssues | 6.68 | 185.90 | 27.83× | 0 / 3 |
| gt/invalid/Check | 4.71 | 168.80 | 35.85× | 0 / 3 |
| gt/valid/AllIssues | 5.77 | 53.25 | 9.23× | 0 / 0 |
| gt/valid/Check | 4.71 | 48.56 | 10.32× | 0 / 0 |
| gte/invalid/AllIssues | 6.70 | 190.10 | 28.39× | 0 / 3 |
| gte/invalid/Check | 4.66 | 165.80 | 35.59× | 0 / 3 |
| gte/valid/AllIssues | 5.82 | 66.55 | 11.43× | 0 / 0 |
| gte/valid/Check | 4.66 | 64.88 | 13.91× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.61 | 188.60 | 28.55× | 0 / 3 |
| gtefield/invalid/Check | 4.67 | 166.80 | 35.72× | 0 / 3 |
| gtefield/valid/AllIssues | 5.82 | 50.96 | 8.76× | 0 / 0 |
| gtefield/valid/Check | 4.68 | 45.84 | 9.79× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.62 | 186.20 | 28.14× | 0 / 3 |
| gtfield/invalid/Check | 4.66 | 165.80 | 35.58× | 0 / 3 |
| gtfield/valid/AllIssues | 5.78 | 50.73 | 8.78× | 0 / 0 |
| gtfield/valid/Check | 4.67 | 46.37 | 9.93× | 0 / 0 |
| len/invalid/AllIssues | 6.67 | 192.00 | 28.79× | 0 / 3 |
| len/invalid/Check | 4.69 | 169.00 | 36.01× | 0 / 3 |
| len/valid/AllIssues | 5.86 | 53.03 | 9.04× | 0 / 0 |
| len/valid/Check | 4.65 | 49.02 | 10.53× | 0 / 0 |
| lt/invalid/AllIssues | 6.66 | 195.80 | 29.42× | 0 / 3 |
| lt/invalid/Check | 4.73 | 174.80 | 36.99× | 0 / 3 |
| lt/valid/AllIssues | 5.82 | 62.57 | 10.75× | 0 / 0 |
| lt/valid/Check | 4.67 | 57.35 | 12.29× | 0 / 0 |
| lte/invalid/AllIssues | 6.71 | 193.30 | 28.79× | 0 / 3 |
| lte/invalid/Check | 4.66 | 174.40 | 37.40× | 0 / 3 |
| lte/valid/AllIssues | 5.79 | 61.81 | 10.68× | 0 / 0 |
| lte/valid/Check | 4.64 | 57.66 | 12.42× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.57 | 186.10 | 28.34× | 0 / 3 |
| ltefield/invalid/Check | 4.65 | 162.60 | 34.95× | 0 / 3 |
| ltefield/valid/AllIssues | 5.76 | 50.63 | 8.79× | 0 / 0 |
| ltefield/valid/Check | 4.66 | 45.56 | 9.77× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.59 | 184.20 | 27.93× | 0 / 3 |
| ltfield/invalid/Check | 4.64 | 164.10 | 35.37× | 0 / 3 |
| ltfield/valid/AllIssues | 5.81 | 50.34 | 8.67× | 0 / 0 |
| ltfield/valid/Check | 4.65 | 45.85 | 9.86× | 0 / 0 |
| max/invalid/AllIssues | 6.82 | 197.10 | 28.91× | 0 / 3 |
| max/invalid/Check | 4.64 | 175.90 | 37.91× | 0 / 3 |
| max/valid/AllIssues | 5.74 | 64.36 | 11.21× | 0 / 0 |
| max/valid/Check | 4.66 | 58.95 | 12.65× | 0 / 0 |
| min/invalid/AllIssues | 6.75 | 199.50 | 29.55× | 0 / 3 |
| min/invalid/Check | 4.67 | 180.90 | 38.72× | 0 / 3 |
| min/valid/AllIssues | 6.48 | 65.93 | 10.17× | 0 / 0 |
| min/valid/Check | 4.67 | 62.18 | 13.31× | 0 / 0 |
| ne/invalid/AllIssues | 6.63 | 185.10 | 27.91× | 0 / 3 |
| ne/invalid/Check | 4.61 | 169.30 | 36.76× | 0 / 3 |
| ne/valid/AllIssues | 5.76 | 52.87 | 9.18× | 0 / 0 |
| ne/valid/Check | 4.66 | 49.34 | 10.59× | 0 / 0 |
| nefield/invalid/AllIssues | 6.57 | 184.90 | 28.13× | 0 / 3 |
| nefield/invalid/Check | 4.61 | 161.30 | 34.98× | 0 / 3 |
| nefield/valid/AllIssues | 5.79 | 51.06 | 8.82× | 0 / 0 |
| nefield/valid/Check | 4.64 | 45.64 | 9.83× | 0 / 0 |
| omitempty/valid/AllIssues | 5.81 | 44.76 | 7.71× | 0 / 0 |
| omitempty/valid/Check | 4.77 | 40.24 | 8.44× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.85 | 491.90 | 71.80× | 0 / 12 |
| excluded_if/invalid/Check | 4.86 | 379.60 | 78.17× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.81 | 238.80 | 41.07× | 0 / 3 |
| excluded_if/valid/Check | 4.84 | 227.80 | 47.10× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.70 | 475.70 | 70.98× | 0 / 12 |
| excluded_unless/invalid/Check | 4.76 | 380.80 | 79.95× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.83 | 213.00 | 36.55× | 0 / 3 |
| excluded_unless/valid/Check | 4.75 | 207.70 | 43.72× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.69 | 503.40 | 75.27× | 0 / 12 |
| excluded_with/invalid/Check | 4.69 | 375.00 | 79.94× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.88 | 229.90 | 39.07× | 0 / 3 |
| excluded_with/valid/Check | 4.77 | 222.00 | 46.52× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.86 | 597.10 | 86.99× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.78 | 488.40 | 102.22× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.80 | 276.90 | 47.77× | 0 / 4 |
| excluded_with_all/valid/Check | 4.73 | 272.00 | 57.55× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.69 | 480.60 | 71.87× | 0 / 12 |
| excluded_without/invalid/Check | 4.67 | 359.60 | 77.00× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.81 | 229.70 | 39.51× | 0 / 3 |
| excluded_without/valid/Check | 4.70 | 231.10 | 49.22× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.76 | 569.20 | 84.19× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.72 | 448.50 | 95.00× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.84 | 249.80 | 42.74× | 0 / 3 |
| excluded_without_all/valid/Check | 4.68 | 260.80 | 55.74× | 0 / 3 |
| required_if/invalid/AllIssues | 6.81 | 520.60 | 76.49× | 0 / 12 |
| required_if/invalid/Check | 5.00 | 416.80 | 83.33× | 0 / 9 |
| required_if/valid/AllIssues | 5.87 | 219.90 | 37.45× | 0 / 2 |
| required_if/valid/Check | 4.72 | 216.30 | 45.84× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.71 | 485.10 | 72.30× | 0 / 12 |
| required_unless/invalid/Check | 4.75 | 365.30 | 76.94× | 0 / 9 |
| required_unless/valid/AllIssues | 5.89 | 214.60 | 36.45× | 0 / 3 |
| required_unless/valid/Check | 4.78 | 211.90 | 44.37× | 0 / 3 |
| required_with/invalid/AllIssues | 6.66 | 498.50 | 74.86× | 0 / 12 |
| required_with/invalid/Check | 4.67 | 365.10 | 78.10× | 0 / 9 |
| required_with/valid/AllIssues | 5.81 | 216.60 | 37.28× | 0 / 3 |
| required_with/valid/Check | 4.66 | 213.00 | 45.76× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.78 | 665.20 | 98.11× | 0 / 15 |
| required_with_all/invalid/Check | 4.83 | 542.40 | 112.34× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.01 | 252.70 | 42.04× | 0 / 3 |
| required_with_all/valid/Check | 4.80 | 246.80 | 51.38× | 0 / 3 |
| required_without/invalid/AllIssues | 6.95 | 470.60 | 67.75× | 0 / 11 |
| required_without/invalid/Check | 4.92 | 361.90 | 73.62× | 0 / 8 |
| required_without/valid/AllIssues | 6.11 | 228.90 | 37.46× | 0 / 3 |
| required_without/valid/Check | 4.92 | 227.60 | 46.22× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.57 | 446.40 | 67.99× | 0 / 12 |
| required_without_all/invalid/Check | 4.62 | 327.20 | 70.82× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.84 | 196.10 | 33.56× | 0 / 4 |
| required_without_all/valid/Check | 4.66 | 194.10 | 41.64× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.80 | 463.00 | 68.05× | 0 / 11 |
| skip_unless/invalid/Check | 4.73 | 343.60 | 72.69× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.81 | 200.70 | 34.53× | 0 / 2 |
| skip_unless/valid/Check | 4.68 | 196.80 | 42.04× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 78.32 | 641.70 | 8.19× | 0 / 14 |
| dive/invalid/Check | 33.01 | 579.90 | 17.57× | 0 / 13 |
| dive/valid/AllIssues | 37.54 | 373.90 | 9.96× | 0 / 7 |
| dive/valid/Check | 36.63 | 359.30 | 9.81× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.38 | 336.90 | 52.84× | 0 / 8 |
| excluded_with/invalid/Check | 4.61 | 300.30 | 65.21× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.78 | 173.70 | 30.07× | 0 / 2 |
| excluded_with/valid/Check | 4.67 | 168.80 | 36.11× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.55 | 459.30 | 70.16× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.55 | 402.00 | 88.39× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.83 | 230.40 | 39.52× | 0 / 3 |
| excluded_with_all/valid/Check | 4.73 | 230.70 | 48.74× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.55 | 338.00 | 51.60× | 0 / 8 |
| excluded_without/invalid/Check | 4.61 | 293.70 | 63.76× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.85 | 164.80 | 28.15× | 0 / 2 |
| excluded_without/valid/Check | 4.65 | 158.60 | 34.11× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.51 | 445.20 | 68.38× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.56 | 404.80 | 88.85× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.82 | 183.40 | 31.49× | 0 / 2 |
| excluded_without_all/valid/Check | 4.66 | 178.00 | 38.17× | 0 / 2 |
| gt/invalid/AllIssues | 44.23 | 549.70 | 12.43× | 0 / 12 |
| gt/invalid/Check | 10.52 | 492.60 | 46.83× | 0 / 11 |
| gt/valid/AllIssues | 14.11 | 167.90 | 11.90× | 0 / 2 |
| gt/valid/Check | 6.78 | 164.40 | 24.26× | 0 / 2 |
| gte/invalid/AllIssues | 6.53 | 209.30 | 32.05× | 0 / 4 |
| gte/invalid/Check | 4.61 | 159.40 | 34.61× | 0 / 3 |
| gte/valid/AllIssues | 5.60 | 49.45 | 8.83× | 0 / 0 |
| gte/valid/Check | 4.60 | 44.13 | 9.59× | 0 / 0 |
| len/invalid/AllIssues | 29.39 | 415.80 | 14.15× | 0 / 9 |
| len/invalid/Check | 14.03 | 361.80 | 25.79× | 0 / 8 |
| len/valid/AllIssues | 5.87 | 49.70 | 8.47× | 0 / 0 |
| len/valid/Check | 4.69 | 44.05 | 9.39× | 0 / 0 |
| lt/invalid/AllIssues | 6.60 | 202.10 | 30.61× | 0 / 4 |
| lt/invalid/Check | 4.71 | 162.00 | 34.40× | 0 / 3 |
| lte/invalid/AllIssues | 6.54 | 210.00 | 32.11× | 0 / 4 |
| lte/invalid/Check | 4.68 | 160.30 | 34.22× | 0 / 3 |
| min/invalid/AllIssues | 6.61 | 212.90 | 32.22× | 0 / 4 |
| min/invalid/Check | 4.74 | 163.40 | 34.44× | 0 / 3 |
| min/valid/AllIssues | 5.81 | 49.91 | 8.59× | 0 / 0 |
| min/valid/Check | 4.84 | 44.33 | 9.16× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.75 | 224.20 | 33.20× | 0 / 4 |
| omitempty/invalid/Check | 4.77 | 175.50 | 36.77× | 0 / 3 |
| omitempty/valid/AllIssues | 5.79 | 47.26 | 8.16× | 0 / 0 |
| omitempty/valid/Check | 4.82 | 42.12 | 8.75× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.53 | 223.90 | 34.30× | 0 / 4 |
| omitzero/invalid/Check | 4.80 | 175.20 | 36.53× | 0 / 3 |
| omitzero/valid/AllIssues | 5.86 | 46.24 | 7.89× | 0 / 0 |
| omitzero/valid/Check | 4.86 | 40.66 | 8.36× | 0 / 0 |
| required/invalid/AllIssues | 53.19 | 561.50 | 10.56× | 0 / 12 |
| required/invalid/Check | 23.54 | 508.10 | 21.58× | 0 / 11 |
| required/valid/AllIssues | 5.78 | 42.82 | 7.41× | 0 / 0 |
| required/valid/Check | 4.69 | 37.88 | 8.07× | 0 / 0 |
| required_if/invalid/AllIssues | 6.78 | 374.40 | 55.25× | 0 / 8 |
| required_if/invalid/Check | 4.70 | 325.00 | 69.12× | 0 / 7 |
| required_if/valid/AllIssues | 6.70 | 207.00 | 30.88× | 0 / 2 |
| required_if/valid/Check | 4.71 | 191.00 | 40.60× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.60 | 326.10 | 49.38× | 0 / 7 |
| required_unless/invalid/Check | 4.65 | 289.70 | 62.35× | 0 / 6 |
| required_unless/valid/AllIssues | 5.83 | 183.70 | 31.50× | 0 / 2 |
| required_unless/valid/Check | 4.74 | 180.60 | 38.07× | 0 / 2 |
| required_with/invalid/AllIssues | 6.60 | 375.20 | 56.85× | 0 / 9 |
| required_with/invalid/Check | 4.64 | 333.70 | 71.95× | 0 / 8 |
| required_with/valid/AllIssues | 5.86 | 187.30 | 31.97× | 0 / 2 |
| required_with/valid/Check | 4.65 | 177.10 | 38.12× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.48 | 369.80 | 57.03× | 0 / 9 |
| required_with_all/invalid/Check | 4.58 | 318.10 | 69.38× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.85 | 186.60 | 31.90× | 0 / 2 |
| required_with_all/valid/Check | 4.76 | 180.50 | 37.90× | 0 / 2 |
| required_without/valid/AllIssues | 5.87 | 180.50 | 30.74× | 0 / 2 |
| required_without/valid/Check | 4.69 | 172.00 | 36.69× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.97 | 195.20 | 32.69× | 0 / 2 |
| required_without_all/valid/Check | 4.75 | 192.80 | 40.58× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.68 | 384.50 | 57.56× | 0 / 9 |
| skip_unless/invalid/Check | 4.68 | 343.20 | 73.33× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.85 | 169.50 | 28.96× | 0 / 1 |
| skip_unless/valid/Check | 4.74 | 168.40 | 35.51× | 0 / 1 |
| unique/invalid/AllIssues | 39.70 | 409.60 | 10.32× | 0 / 8 |
| unique/invalid/Check | 38.29 | 359.10 | 9.38× | 0 / 7 |
| unique/valid/AllIssues | 36.35 | 253.00 | 6.96× | 0 / 4 |
| unique/valid/Check | 35.24 | 242.80 | 6.89× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.50 | 549.30 | 73.27× | 0 / 14 |
| eqcsfield/invalid/Check | 5.62 | 436.80 | 77.74× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.78 | 201.00 | 29.65× | 0 / 2 |
| eqcsfield/valid/Check | 5.79 | 196.80 | 33.99× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.86 | 337.70 | 42.99× | 0 / 8 |
| eqfield/invalid/Check | 5.62 | 282.20 | 50.21× | 0 / 8 |
| eqfield/valid/AllIssues | 6.76 | 137.00 | 20.28× | 0 / 2 |
| eqfield/valid/Check | 5.81 | 132.60 | 22.82× | 0 / 2 |
| gt/invalid/AllIssues | 52.77 | 993.40 | 18.83× | 1 / 31 |
| gt/invalid/Check | 17.69 | 903.10 | 51.05× | 0 / 28 |
| gt/valid/AllIssues | 26.89 | 122.00 | 4.54× | 0 / 1 |
| gt/valid/Check | 25.86 | 117.70 | 4.55× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.38 | 554.70 | 75.21× | 0 / 14 |
| gtcsfield/invalid/Check | 5.63 | 441.90 | 78.43× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.68 | 307.50 | 46.02× | 0 / 5 |
| gtcsfield/valid/Check | 5.72 | 290.90 | 50.86× | 0 / 5 |
| gte/invalid/AllIssues | 32.66 | 278.90 | 8.54× | 0 / 4 |
| gte/invalid/Check | 31.68 | 233.70 | 7.38× | 0 / 4 |
| gte/valid/AllIssues | 32.71 | 146.50 | 4.48× | 0 / 1 |
| gte/valid/Check | 32.59 | 133.70 | 4.10× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.43 | 568.80 | 76.59× | 0 / 14 |
| gtecsfield/invalid/Check | 5.77 | 434.50 | 75.30× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.83 | 300.40 | 43.98× | 0 / 5 |
| gtecsfield/valid/Check | 5.88 | 292.70 | 49.77× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.52 | 323.00 | 42.94× | 0 / 8 |
| gtefield/invalid/Check | 5.78 | 292.20 | 50.58× | 0 / 8 |
| gtefield/valid/AllIssues | 6.88 | 174.20 | 25.30× | 0 / 4 |
| gtefield/valid/Check | 5.70 | 166.50 | 29.20× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.52 | 322.60 | 42.89× | 0 / 8 |
| gtfield/invalid/Check | 5.78 | 281.30 | 48.69× | 0 / 8 |
| gtfield/valid/AllIssues | 6.74 | 170.20 | 25.25× | 0 / 4 |
| gtfield/valid/Check | 5.82 | 170.60 | 29.30× | 0 / 4 |
| lt/invalid/AllIssues | 32.13 | 270.70 | 8.43× | 0 / 4 |
| lt/invalid/Check | 31.40 | 229.60 | 7.31× | 0 / 4 |
| lt/valid/AllIssues | 32.37 | 134.10 | 4.14× | 0 / 1 |
| lt/valid/Check | 31.84 | 129.10 | 4.05× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.36 | 554.50 | 75.38× | 0 / 14 |
| ltcsfield/invalid/Check | 5.70 | 439.20 | 77.08× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.55 | 289.20 | 44.12× | 0 / 5 |
| ltcsfield/valid/Check | 5.59 | 287.70 | 51.46× | 0 / 5 |
| lte/invalid/AllIssues | 31.30 | 266.20 | 8.50× | 0 / 4 |
| lte/invalid/Check | 31.47 | 228.70 | 7.27× | 0 / 4 |
| lte/valid/AllIssues | 32.41 | 149.50 | 4.61× | 0 / 1 |
| lte/valid/Check | 31.48 | 128.80 | 4.09× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.38 | 553.20 | 74.94× | 0 / 14 |
| ltecsfield/invalid/Check | 5.58 | 439.40 | 78.79× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.69 | 294.00 | 43.95× | 0 / 5 |
| ltecsfield/valid/Check | 5.84 | 291.10 | 49.82× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.53 | 328.40 | 43.62× | 0 / 8 |
| ltefield/invalid/Check | 5.69 | 279.50 | 49.12× | 0 / 8 |
| ltefield/valid/AllIssues | 6.69 | 169.40 | 25.32× | 0 / 4 |
| ltefield/valid/Check | 5.77 | 164.70 | 28.53× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.46 | 323.50 | 43.35× | 0 / 8 |
| ltfield/invalid/Check | 5.72 | 280.60 | 49.04× | 0 / 8 |
| ltfield/valid/AllIssues | 6.71 | 173.20 | 25.80× | 0 / 4 |
| ltfield/valid/Check | 5.74 | 165.30 | 28.79× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.36 | 398.20 | 54.10× | 0 / 8 |
| necsfield/invalid/Check | 5.65 | 317.50 | 56.15× | 0 / 7 |
| necsfield/valid/AllIssues | 6.66 | 295.90 | 44.42× | 0 / 5 |
| necsfield/valid/Check | 5.57 | 280.50 | 50.35× | 0 / 5 |
| nefield/invalid/AllIssues | 7.41 | 266.90 | 36.00× | 0 / 5 |
| nefield/invalid/Check | 5.71 | 226.60 | 39.71× | 0 / 5 |
| nefield/valid/AllIssues | 6.56 | 158.00 | 24.09× | 0 / 4 |
| nefield/valid/Check | 5.63 | 151.10 | 26.85× | 0 / 4 |
| required/invalid/AllIssues | 27.44 | 549.50 | 20.03× | 0 / 13 |
| required/invalid/Check | 25.67 | 446.90 | 17.41× | 0 / 11 |
| required/valid/AllIssues | 13.89 | 142.80 | 10.28× | 0 / 2 |
| required/valid/Check | 13.02 | 136.30 | 10.47× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.50× / — | 3.11× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.95× / 41.41× | 16.97× / 35.56× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.59× / 38.44× | 18.43× / 31.16× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.91× / 12.99× | 6.84× / 13.12× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.54× / 15.40× | 4.77× / 16.36× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.63× / 39.88× | 20.66× / 31.96× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.06× / 5.71× | 6.39× / 5.72× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.67× / 23.48× | 5.70× / 21.65× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.47× / 7.13× | 3.38× / 7.65× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.62× / 41.66× | 7.45× / 33.33× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 55.67× / 85.16× | 40.69× / 19.28× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.65× / 41.54× | 16.17× / 39.57× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.92× / 31.61× | 7.69× / 26.91× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.23× / 31.01× | 7.60× / 26.37× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.47× / 34.56× | 8.44× / 27.14× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.93× / — | 9.08× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.10× / 78.17× | 41.07× / 71.80× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 43.72× / 79.95× | 36.55× / 70.98× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 46.52× / 79.94× | 39.07× / 75.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 57.55× / 102.22× | 47.77× / 86.99× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.22× / 77.00× | 39.51× / 71.87× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 55.74× / 95.00× | 42.74× / 84.19× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.00× / 23.28× | 5.83× / 20.72× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.25× / 15.47× | 2.38× / 14.31× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.81× / 227.24× | 8.15× / 23.51× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.34× / 35.71× | 11.18× / 28.62× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.26× / 36.20× | 9.07× / 27.72× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.14× / 35.97× | 9.06× / 27.91× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.57× / 44.60× | 18.75× / 37.28× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.65× / 15.74× | 15.99× / 14.86× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.46× / 17.36× | 3.68× / 17.95× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.91× / 7.19× | 2.04× / 7.07× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.42× / 37.62× | 8.27× / 21.76× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.52× / 29.67× | 6.54× / 24.95× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.14× / 31.48× | 7.64× / 26.81× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.50× / 35.56× | 10.08× / 28.62× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.34× / 35.01× | 9.02× / 27.53× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.34× / 35.97× | 9.11× / 27.89× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.92× / 31.73× | 8.80× / 27.33× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.45× / 28.80× | 4.74× / 24.44× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.78× / 35.58× | 8.71× / 27.29× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.38× / — | 9.48× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.92× / 39.71× | 12.83× / 31.77× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.63× / 35.58× | 14.35× / 29.11× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 6.86× / 43.67× | 7.07× / 34.31× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.24× / — | 4.46× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.65× / 38.64× | 6.89× / 30.12× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.37× / 34.80× | 8.48× / 27.30× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 17.99× / 41.20× | 18.65× / 33.18× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.83× / 35.43× | 10.89× / 25.61× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.84× / 83.33× | 37.45× / 76.49× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.37× / 76.94× | 36.45× / 72.30× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.76× / 78.10× | 37.28× / 74.86× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 51.38× / 112.34× | 42.04× / 98.11× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 46.22× / 73.62× | 37.46× / 67.75× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.64× / 70.82× | 33.56× / 67.99× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.04× / 72.69× | 34.53× / 68.05× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.40× / 32.31× | 7.93× / 26.46× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.09× / 33.38× | 7.58× / 26.19× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.95× / 35.39× | 17.87× / 30.44× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.83× / 30.32× | 6.60× / 25.24× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.14× / 22.68× | 10.94× / 22.12× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.36× / 22.80× | 10.95× / 22.30× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 78.32 | 8.19× | 0 | False |
| Rules/gt/invalid/AllIssues | 57.47 | 23.51× | 2 | False |
| Maps/required/invalid/AllIssues | 53.19 | 10.56× | 0 | False |
| Times/gt/invalid/AllIssues | 52.77 | 18.83× | 1 | False |
| Maps/gt/invalid/AllIssues | 44.23 | 12.43× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.84 | 4.77× | 0 | False |
| Rules/email/valid/AllIssues | 41.53 | 16.17× | 0 | False |
| Maps/unique/invalid/AllIssues | 39.70 | 10.32× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 129.70 | 12.63× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 126.50 | 9.05× | 1 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 118.60 | 32.89× | 6 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 91.37 | 8.61× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 84.31 | 11.34× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 83.00 | 9.95× | 1 | False |
| TestKeys/valid/AllIssues | 79.62 | 12.03× | 0 | False |
| TestArrayDiveValidation/invalid/AllIssues | 74.08 | 34.33× | 3 | False |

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
  --current-label 'Fixed map key checks' \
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
