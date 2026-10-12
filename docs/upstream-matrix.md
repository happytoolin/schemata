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
| Single-key path matching | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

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
| dive/invalid | 21.46 | 553.00 | 25.77× | 1 / 19 |
| dive/valid | 2.83 | 352.60 | 124.59× | 0 / 11 |
| empty | 1.90 | 32.71 | 17.18× | 0 / 0 |
| integer_bounds/high | 2.31 | 272.10 | 117.54× | 0 / 8 |
| integer_bounds/low | 2.33 | 246.60 | 105.70× | 0 / 8 |
| integer_bounds/valid | 1.92 | 100.30 | 52.24× | 0 / 1 |
| length/invalid | 3.76 | 268.40 | 71.33× | 0 / 8 |
| length/valid | 5.17 | 86.70 | 16.75× | 0 / 1 |
| multiple_rules/valid | 4.43 | 149.40 | 33.70× | 0 / 1 |
| nested/invalid | 3.85 | 727.40 | 189.03× | 0 / 21 |
| nested/nil | 2.48 | 210.50 | 84.84× | 0 / 6 |
| nested/valid | 2.31 | 314.30 | 136.30× | 0 / 8 |
| required_pointers/nil | 3.65 | 540.60 | 147.91× | 0 / 16 |
| required_pointers/zero | 2.03 | 204.40 | 100.79× | 0 / 6 |
| required_slice/nil | 2.38 | 255.80 | 107.39× | 0 / 8 |
| required_slice/valid | 1.90 | 84.11 | 44.27× | 0 / 1 |
| required_values/invalid | 3.69 | 658.40 | 178.28× | 0 / 22 |
| required_values/valid | 2.04 | 157.10 | 76.97× | 0 / 3 |
| siblings/invalid | 2.49 | 332.60 | 133.57× | 0 / 11 |
| siblings/valid | 1.90 | 166.50 | 87.63× | 0 / 4 |
| slice_bounds/empty | 2.33 | 266.00 | 114.16× | 0 / 8 |
| slice_bounds/long | 2.34 | 287.40 | 122.66× | 0 / 8 |
| slice_bounds/valid | 1.92 | 109.30 | 56.81× | 0 / 1 |
| string_bounds/empty | 3.57 | 256.70 | 71.86× | 0 / 8 |
| string_bounds/long | 6.59 | 288.70 | 43.82× | 0 / 8 |
| string_bounds/valid | 4.79 | 104.10 | 21.75× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.57 | 446.90 | 68.04× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.59 | 288.50 | 62.83× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.27 | 140.40 | 26.66× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.50 | 137.20 | 30.52× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 54.44 | 2589.00 | 47.56× | 1 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.12 | 1666.00 | 325.58× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.81 | 818.50 | 30.53× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.83 | 564.50 | 116.80× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.65 | 353.40 | 53.13× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.62 | 214.50 | 46.46× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.67 | 70.97 | 12.53× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.55 | 66.01 | 14.51× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.70 | 382.30 | 49.62× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.70 | 238.50 | 41.88× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.05 | 98.85 | 14.02× | 0 / 1 |
| TestChangeTag/valid/Check | 5.88 | 94.71 | 16.12× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.39 | 450.70 | 17.75× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.52 | 298.80 | 12.19× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.96 | 160.10 | 10.03× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.73 | 154.50 | 10.49× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.22 | 428.30 | 52.12× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.78 | 276.80 | 40.84× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.87 | 143.10 | 18.19× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.61 | 138.40 | 20.94× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.44 | 702.50 | 94.45× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.69 | 520.70 | 91.53× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.72 | 388.30 | 57.75× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.72 | 373.90 | 65.40× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.42 | 683.60 | 92.15× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.80 | 532.50 | 91.83× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.69 | 372.60 | 55.72× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.71 | 368.40 | 64.54× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.32 | 1244.00 | 149.48× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.67 | 744.10 | 159.34× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.26 | 64.73 | 12.31× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.50 | 59.63 | 13.25× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.90 | 111.20 | 18.85× | 0 / 1 |
| TestDurationType/valid/Check | 4.71 | 102.40 | 21.76× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.62 | 426.30 | 64.41× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.91 | 278.90 | 56.81× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.71 | 141.80 | 24.83× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.88 | 137.00 | 28.10× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.63 | 412.90 | 62.23× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.74 | 273.50 | 57.71× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.76 | 143.20 | 24.84× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.80 | 137.70 | 28.66× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.67 | 642.70 | 96.40× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.84 | 488.00 | 100.78× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.97 | 310.80 | 52.09× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.88 | 302.40 | 61.98× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.80 | 579.00 | 85.10× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.77 | 427.70 | 89.72× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.84 | 263.00 | 45.00× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.76 | 259.10 | 54.44× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.11 | 3176.00 | 314.14× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.63 | 2989.00 | 645.85× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.22 | 1965.00 | 316.02× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.60 | 1945.00 | 423.10× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.79 | 4145.00 | 384.15× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.56 | 3821.00 | 837.75× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.35 | 2029.00 | 319.58× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.79 | 2017.00 | 421.35× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.84 | 3306.00 | 304.98× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.73 | 3142.00 | 663.85× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.35 | 1782.00 | 280.45× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.67 | 1818.00 | 389.13× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.19 | 4237.00 | 378.64× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.71 | 4036.00 | 857.81× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.17 | 1910.00 | 309.66× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.78 | 1966.00 | 411.47× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.22 | 446.10 | 25.91× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.34 | 300.60 | 20.96× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.50 | 158.50 | 6.47× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.05 | 154.20 | 6.41× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.88 | 431.10 | 54.71× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.69 | 286.80 | 42.87× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.63 | 140.80 | 18.45× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.65 | 137.40 | 20.66× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.56 | 346.30 | 52.81× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.50 | 186.90 | 41.49× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.59 | 85.29 | 15.26× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.61 | 82.83 | 17.98× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.09 | 562.20 | 32.90× | 0 / 16 |
| TestGtField/invalid/Check | 15.23 | 405.90 | 26.65× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.73 | 256.40 | 15.33× | 0 / 4 |
| TestGtField/valid/Check | 15.17 | 249.50 | 16.45× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.63 | 564.70 | 28.77× | 0 / 16 |
| TestGteField/invalid/Check | 17.71 | 425.10 | 24.00× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.81 | 241.90 | 16.33× | 0 / 4 |
| TestGteField/valid/Check | 13.51 | 231.50 | 17.14× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 45.74 | 3775.00 | 82.53× | 0 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.89 | 2328.00 | 476.37× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.29 | 135.20 | 25.55× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.42 | 130.60 | 29.56× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.09 | 521.80 | 73.61× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.05 | 352.60 | 69.81× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.10 | 202.60 | 33.23× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.00 | 199.80 | 39.94× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.81 | 392.20 | 57.61× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.68 | 228.60 | 48.81× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.83 | 92.59 | 15.88× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.61 | 85.71 | 18.58× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.98 | 420.50 | 30.08× | 0 / 12 |
| TestIsGt/invalid/Check | 12.65 | 260.20 | 20.57× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.55 | 119.30 | 8.80× | 0 / 1 |
| TestIsGt/valid/Check | 12.59 | 113.90 | 9.05× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.13 | 429.30 | 23.68× | 0 / 12 |
| TestIsGte/invalid/Check | 17.05 | 273.30 | 16.03× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.64 | 116.00 | 9.97× | 0 / 1 |
| TestIsGte/valid/Check | 10.53 | 110.60 | 10.50× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 13.97 | 424.90 | 30.42× | 0 / 12 |
| TestIsLt/invalid/Check | 12.59 | 268.30 | 21.31× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.43 | 123.60 | 9.20× | 0 / 1 |
| TestIsLt/valid/Check | 12.69 | 115.00 | 9.06× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.87 | 433.40 | 24.25× | 0 / 12 |
| TestIsLte/invalid/Check | 17.06 | 280.70 | 16.45× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.58 | 122.70 | 10.60× | 0 / 1 |
| TestIsLte/valid/Check | 10.59 | 117.60 | 11.10× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.05 | 500.60 | 71.00× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.16 | 365.90 | 70.95× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.05 | 194.40 | 32.14× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.92 | 188.30 | 38.29× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.47 | 375.30 | 58.00× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.59 | 225.30 | 49.07× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.66 | 95.04 | 16.78× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.58 | 88.22 | 19.28× | 0 / 1 |
| TestKeys/invalid/AllIssues | 86.31 | 1616.00 | 18.72× | 0 / 38 |
| TestKeys/invalid/Check | 5.41 | 1466.00 | 270.88× | 0 / 37 |
| TestKeys/valid/AllIssues | 14.66 | 988.40 | 67.42× | 0 / 22 |
| TestKeys/valid/Check | 12.53 | 979.20 | 78.15× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.73 | 384.60 | 57.18× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.64 | 226.40 | 48.81× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.88 | 90.89 | 15.46× | 0 / 1 |
| TestLenValidation/valid/Check | 4.64 | 83.61 | 18.00× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.65 | 347.30 | 61.49× | 0 / 8 |
| TestLookup/valid/Check | 4.64 | 346.70 | 74.70× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.03 | 567.90 | 33.35× | 0 / 16 |
| TestLtField/invalid/Check | 9.70 | 406.10 | 41.87× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.52 | 263.40 | 15.94× | 0 / 4 |
| TestLtField/valid/Check | 15.17 | 256.40 | 16.90× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.67 | 576.00 | 29.28× | 0 / 16 |
| TestLteField/invalid/Check | 10.69 | 417.80 | 39.08× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.60 | 247.20 | 16.93× | 0 / 4 |
| TestLteField/valid/Check | 13.53 | 241.60 | 17.86× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 80.59 | 959.20 | 11.90× | 0 / 21 |
| TestMapDiveValidation/invalid/Check | 32.01 | 888.10 | 27.74× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 43.81 | 881.70 | 20.13× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.10 | 864.50 | 23.95× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.73 | 321.90 | 9.84× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.20 | 318.30 | 9.59× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 39.01 | 516.50 | 13.24× | 0 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.41 | 466.90 | 15.88× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.85 | 323.30 | 10.15× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.48 | 319.80 | 10.16× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.61 | 95.70 | 12.58× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.63 | 91.16 | 11.95× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 64.26 | 776.60 | 12.09× | 0 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.79 | 723.40 | 24.28× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.88 | 604.00 | 10.26× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 59.76 | 603.20 | 10.09× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 38.06 | 472.60 | 12.42× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.63 | 420.30 | 15.21× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.63 | 295.90 | 8.80× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.96 | 293.30 | 9.18× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 43.99 | 585.60 | 13.31× | 0 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.57 | 541.20 | 18.94× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.03 | 350.20 | 9.72× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.64 | 341.90 | 9.33× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 30.37 | 261.90 | 8.62× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.20 | 255.00 | 8.44× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 40.10 | 491.60 | 12.26× | 0 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.15 | 441.40 | 15.68× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.03 | 310.00 | 9.39× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.66 | 304.20 | 9.61× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 45.56 | 535.20 | 11.75× | 0 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.76 | 480.20 | 16.14× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.56 | 576.20 | 8.53× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.95 | 539.30 | 16.88× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.99 | 374.30 | 11.01× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.73 | 377.40 | 11.19× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 47.65 | 826.20 | 17.34× | 0 / 18 |
| TestMapStructNamespace/invalid/Check | 29.64 | 771.70 | 26.04× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 41.53 | 539.00 | 12.98× | 0 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.70 | 485.70 | 18.19× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 60.03 | 830.10 | 13.83× | 0 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.86 | 778.20 | 21.70× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 38.83 | 557.10 | 14.35× | 0 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.62 | 503.60 | 17.60× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.63 | 394.60 | 59.47× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.59 | 241.20 | 52.58× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.86 | 104.00 | 17.75× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.67 | 101.40 | 21.71× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.83 | 413.40 | 60.55× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.71 | 256.00 | 54.39× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.89 | 116.90 | 19.85× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.67 | 117.50 | 25.14× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.49 | 389.40 | 60.04× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.57 | 227.80 | 49.80× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.79 | 95.40 | 16.48× | 0 / 1 |
| TestMinValidation/valid/Check | 4.65 | 93.92 | 20.19× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.31 | 1052.00 | 34.71× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.74 | 628.20 | 132.50× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.55 | 464.10 | 70.81× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.80 | 459.30 | 95.63× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.76 | 529.70 | 78.33× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.78 | 371.50 | 77.74× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.93 | 272.00 | 45.88× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.79 | 268.30 | 56.07× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.57 | 342.70 | 52.19× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.59 | 191.90 | 41.84× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.56 | 117.20 | 21.07× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.62 | 112.00 | 24.27× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.92 | 473.70 | 53.12× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.97 | 316.40 | 45.39× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.97 | 155.90 | 8.22× | 0 / 1 |
| TestOmitZero/valid/Check | 18.16 | 151.80 | 8.36× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.67 | 287.00 | 43.01× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.76 | 234.10 | 49.13× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.86 | 74.52 | 12.71× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.76 | 68.69 | 14.42× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.68 | 400.20 | 59.87× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.65 | 263.10 | 56.63× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.83 | 110.80 | 19.00× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.68 | 106.30 | 22.70× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.76 | 422.20 | 62.43× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.80 | 280.70 | 58.47× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.58 | 57.66 | 10.33× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.56 | 50.81 | 11.15× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.69 | 118.00 | 20.74× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.58 | 113.30 | 24.75× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.74 | 674.90 | 100.21× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.65 | 526.20 | 113.21× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.62 | 497.90 | 75.20× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.57 | 447.00 | 97.73× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.74 | 308.60 | 53.78× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.74 | 306.20 | 64.65× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.72 | 365.50 | 54.37× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.67 | 218.70 | 46.80× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.88 | 83.72 | 14.25× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.65 | 80.51 | 17.31× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.81 | 718.30 | 105.54× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.77 | 545.40 | 114.32× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.92 | 257.40 | 43.47× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.86 | 251.90 | 51.83× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.45 | 2003.00 | 310.69× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.29 | 2032.00 | 384.27× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.71 | 1753.00 | 201.31× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.45 | 1579.00 | 289.57× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.18 | 700.00 | 97.53× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.94 | 696.50 | 117.32× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.85 | 316.70 | 54.12× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.73 | 311.30 | 65.81× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.81 | 307.90 | 52.98× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.73 | 306.40 | 64.78× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.61 | 606.50 | 91.78× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.78 | 450.60 | 94.35× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.58 | 435.50 | 66.15× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.69 | 283.70 | 60.52× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.57 | 139.80 | 25.09× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.55 | 134.30 | 29.54× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.54 | 425.20 | 65.05× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.64 | 278.50 | 60.00× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.64 | 141.50 | 25.10× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.80 | 135.30 | 28.20× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.38 | 2072.00 | 220.78× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.62 | 1198.00 | 259.03× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.30 | 365.40 | 58.00× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.89 | 356.20 | 72.87× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.55 | 3282.00 | 284.16× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.57 | 1793.00 | 392.34× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.26 | 452.00 | 72.18× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.72 | 442.80 | 93.75× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.18 | 2097.00 | 228.38× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.51 | 1200.00 | 266.19× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.12 | 353.20 | 57.73× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.67 | 342.30 | 73.31× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 83.32 | 1101.00 | 13.21× | 0 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.23 | 1064.00 | 19.99× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 67.66 | 888.60 | 13.13× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 66.77 | 901.60 | 13.50× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.58 | 377.70 | 57.40× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.55 | 229.60 | 50.48× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.69 | 376.80 | 48.99× | 0 / 12 |
| TestTranslations/invalid/Check | 5.57 | 233.90 | 42.02× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.07 | 473.70 | 66.99× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.69 | 265.40 | 56.60× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.90 | 199.90 | 33.86× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.75 | 192.90 | 40.58× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.59 | 187.70 | 28.48× | 0 / 3 |
| eq/invalid/Check | 4.68 | 168.10 | 35.89× | 0 / 3 |
| eq/valid/AllIssues | 5.73 | 54.68 | 9.55× | 0 / 0 |
| eq/valid/Check | 4.66 | 49.82 | 10.69× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.66 | 186.40 | 28.00× | 0 / 3 |
| eqfield/invalid/Check | 4.68 | 163.80 | 34.99× | 0 / 3 |
| eqfield/valid/AllIssues | 5.72 | 52.42 | 9.16× | 0 / 0 |
| eqfield/valid/Check | 4.64 | 47.39 | 10.20× | 0 / 0 |
| gt/invalid/AllIssues | 6.54 | 185.70 | 28.40× | 0 / 3 |
| gt/invalid/Check | 4.68 | 163.70 | 34.97× | 0 / 3 |
| gt/valid/AllIssues | 5.75 | 54.12 | 9.42× | 0 / 0 |
| gt/valid/Check | 4.65 | 49.42 | 10.63× | 0 / 0 |
| gte/invalid/AllIssues | 6.68 | 185.30 | 27.74× | 0 / 3 |
| gte/invalid/Check | 4.58 | 165.20 | 36.05× | 0 / 3 |
| gte/valid/AllIssues | 5.75 | 67.91 | 11.81× | 0 / 0 |
| gte/valid/Check | 4.61 | 66.04 | 14.34× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.50 | 184.20 | 28.32× | 0 / 3 |
| gtefield/invalid/Check | 4.62 | 161.20 | 34.91× | 0 / 3 |
| gtefield/valid/AllIssues | 5.79 | 52.40 | 9.06× | 0 / 0 |
| gtefield/valid/Check | 4.63 | 47.15 | 10.19× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.68 | 183.20 | 27.42× | 0 / 3 |
| gtfield/invalid/Check | 4.61 | 161.70 | 35.05× | 0 / 3 |
| gtfield/valid/AllIssues | 5.76 | 52.27 | 9.07× | 0 / 0 |
| gtfield/valid/Check | 4.64 | 47.31 | 10.19× | 0 / 0 |
| len/invalid/AllIssues | 6.65 | 188.20 | 28.31× | 0 / 3 |
| len/invalid/Check | 4.64 | 168.00 | 36.18× | 0 / 3 |
| len/valid/AllIssues | 5.72 | 54.17 | 9.46× | 0 / 0 |
| len/valid/Check | 4.65 | 49.40 | 10.62× | 0 / 0 |
| lt/invalid/AllIssues | 6.72 | 197.70 | 29.43× | 0 / 3 |
| lt/invalid/Check | 4.67 | 170.90 | 36.61× | 0 / 3 |
| lt/valid/AllIssues | 5.77 | 62.80 | 10.89× | 0 / 0 |
| lt/valid/Check | 4.64 | 58.45 | 12.60× | 0 / 0 |
| lte/invalid/AllIssues | 6.84 | 198.00 | 28.96× | 0 / 3 |
| lte/invalid/Check | 4.62 | 170.80 | 36.93× | 0 / 3 |
| lte/valid/AllIssues | 5.78 | 62.71 | 10.86× | 0 / 0 |
| lte/valid/Check | 4.64 | 58.33 | 12.56× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.61 | 182.80 | 27.66× | 0 / 3 |
| ltefield/invalid/Check | 4.65 | 163.90 | 35.28× | 0 / 3 |
| ltefield/valid/AllIssues | 5.80 | 52.21 | 9.00× | 0 / 0 |
| ltefield/valid/Check | 4.67 | 47.10 | 10.08× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.73 | 185.40 | 27.54× | 0 / 3 |
| ltfield/invalid/Check | 4.63 | 162.90 | 35.19× | 0 / 3 |
| ltfield/valid/AllIssues | 5.77 | 52.89 | 9.16× | 0 / 0 |
| ltfield/valid/Check | 4.74 | 47.73 | 10.06× | 0 / 0 |
| max/invalid/AllIssues | 6.74 | 202.20 | 29.99× | 0 / 3 |
| max/invalid/Check | 4.70 | 181.60 | 38.67× | 0 / 3 |
| max/valid/AllIssues | 5.74 | 66.64 | 11.61× | 0 / 0 |
| max/valid/Check | 4.68 | 61.69 | 13.18× | 0 / 0 |
| min/invalid/AllIssues | 6.81 | 207.90 | 30.52× | 0 / 3 |
| min/invalid/Check | 4.77 | 183.70 | 38.49× | 0 / 3 |
| min/valid/AllIssues | 6.50 | 67.43 | 10.37× | 0 / 0 |
| min/valid/Check | 4.68 | 63.30 | 13.51× | 0 / 0 |
| ne/invalid/AllIssues | 6.73 | 187.60 | 27.88× | 0 / 3 |
| ne/invalid/Check | 4.67 | 167.40 | 35.82× | 0 / 3 |
| ne/valid/AllIssues | 5.79 | 55.33 | 9.56× | 0 / 0 |
| ne/valid/Check | 4.73 | 50.50 | 10.67× | 0 / 0 |
| nefield/invalid/AllIssues | 6.65 | 187.90 | 28.26× | 0 / 3 |
| nefield/invalid/Check | 4.67 | 163.80 | 35.06× | 0 / 3 |
| nefield/valid/AllIssues | 5.78 | 52.90 | 9.16× | 0 / 0 |
| nefield/valid/Check | 4.74 | 47.81 | 10.08× | 0 / 0 |
| omitempty/valid/AllIssues | 5.81 | 45.66 | 7.86× | 0 / 0 |
| omitempty/valid/Check | 4.63 | 41.14 | 8.89× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.79 | 495.10 | 72.95× | 0 / 12 |
| excluded_if/invalid/Check | 4.86 | 380.90 | 78.33× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.90 | 238.30 | 40.37× | 0 / 3 |
| excluded_if/valid/Check | 4.93 | 234.10 | 47.48× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.83 | 497.40 | 72.88× | 0 / 12 |
| excluded_unless/invalid/Check | 4.73 | 360.20 | 76.12× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.93 | 216.90 | 36.56× | 0 / 3 |
| excluded_unless/valid/Check | 4.78 | 215.50 | 45.09× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.79 | 531.80 | 78.36× | 0 / 12 |
| excluded_with/invalid/Check | 4.81 | 419.60 | 87.25× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.84 | 229.90 | 39.38× | 0 / 3 |
| excluded_with/valid/Check | 4.77 | 224.10 | 46.98× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.79 | 619.50 | 91.24× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.79 | 482.30 | 100.73× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.93 | 282.50 | 47.66× | 0 / 4 |
| excluded_with_all/valid/Check | 4.77 | 283.50 | 59.47× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.79 | 488.90 | 71.98× | 0 / 12 |
| excluded_without/invalid/Check | 4.71 | 368.30 | 78.16× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.84 | 239.60 | 41.03× | 0 / 3 |
| excluded_without/valid/Check | 4.74 | 234.80 | 49.54× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 7.37 | 601.80 | 81.64× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.75 | 465.90 | 98.04× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.89 | 254.00 | 43.09× | 0 / 3 |
| excluded_without_all/valid/Check | 4.73 | 250.40 | 52.94× | 0 / 3 |
| required_if/invalid/AllIssues | 6.83 | 529.70 | 77.52× | 0 / 12 |
| required_if/invalid/Check | 4.97 | 412.20 | 82.90× | 0 / 9 |
| required_if/valid/AllIssues | 5.86 | 219.10 | 37.37× | 0 / 2 |
| required_if/valid/Check | 4.71 | 215.70 | 45.75× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.76 | 488.40 | 72.21× | 0 / 12 |
| required_unless/invalid/Check | 4.79 | 368.50 | 76.92× | 0 / 9 |
| required_unless/valid/AllIssues | 5.85 | 218.20 | 37.27× | 0 / 3 |
| required_unless/valid/Check | 4.77 | 214.10 | 44.87× | 0 / 3 |
| required_with/invalid/AllIssues | 6.74 | 487.70 | 72.39× | 0 / 12 |
| required_with/invalid/Check | 4.75 | 375.30 | 79.03× | 0 / 9 |
| required_with/valid/AllIssues | 5.85 | 220.90 | 37.75× | 0 / 3 |
| required_with/valid/Check | 4.69 | 215.40 | 45.94× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.78 | 658.50 | 97.18× | 0 / 15 |
| required_with_all/invalid/Check | 4.86 | 539.10 | 110.97× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.90 | 256.60 | 43.52× | 0 / 3 |
| required_with_all/valid/Check | 4.72 | 252.40 | 53.47× | 0 / 3 |
| required_without/invalid/AllIssues | 6.98 | 478.40 | 68.54× | 0 / 11 |
| required_without/invalid/Check | 4.91 | 351.20 | 71.47× | 0 / 8 |
| required_without/valid/AllIssues | 6.08 | 230.90 | 37.96× | 0 / 3 |
| required_without/valid/Check | 4.98 | 225.60 | 45.26× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.64 | 443.60 | 66.81× | 0 / 12 |
| required_without_all/invalid/Check | 4.66 | 326.70 | 70.09× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.83 | 196.30 | 33.69× | 0 / 4 |
| required_without_all/valid/Check | 4.67 | 189.10 | 40.47× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.70 | 455.00 | 67.93× | 0 / 11 |
| skip_unless/invalid/Check | 4.72 | 342.30 | 72.55× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.86 | 201.50 | 34.37× | 0 / 2 |
| skip_unless/valid/Check | 4.66 | 195.60 | 41.97× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 79.01 | 641.80 | 8.12× | 0 / 14 |
| dive/invalid/Check | 33.46 | 588.30 | 17.58× | 0 / 13 |
| dive/valid/AllIssues | 37.74 | 374.20 | 9.92× | 0 / 7 |
| dive/valid/Check | 36.87 | 362.30 | 9.83× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.53 | 343.00 | 52.54× | 0 / 8 |
| excluded_with/invalid/Check | 4.65 | 294.50 | 63.36× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.81 | 174.80 | 30.09× | 0 / 2 |
| excluded_with/valid/Check | 4.70 | 169.90 | 36.16× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.65 | 463.20 | 69.68× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.60 | 426.90 | 92.84× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.88 | 237.20 | 40.35× | 0 / 3 |
| excluded_with_all/valid/Check | 4.73 | 234.90 | 49.65× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.65 | 343.50 | 51.67× | 0 / 8 |
| excluded_without/invalid/Check | 4.66 | 297.00 | 63.71× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.91 | 166.30 | 28.12× | 0 / 2 |
| excluded_without/valid/Check | 4.71 | 165.20 | 35.04× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.71 | 447.50 | 66.73× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.68 | 416.00 | 88.79× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.81 | 184.20 | 31.69× | 0 / 2 |
| excluded_without_all/valid/Check | 4.70 | 183.60 | 39.10× | 0 / 2 |
| gt/invalid/AllIssues | 43.46 | 552.10 | 12.70× | 0 / 12 |
| gt/invalid/Check | 10.48 | 475.00 | 45.32× | 0 / 11 |
| gt/valid/AllIssues | 8.34 | 170.10 | 20.39× | 0 / 2 |
| gt/valid/Check | 6.73 | 161.00 | 23.92× | 0 / 2 |
| gte/invalid/AllIssues | 6.63 | 209.30 | 31.58× | 0 / 4 |
| gte/invalid/Check | 4.50 | 162.30 | 36.05× | 0 / 3 |
| gte/valid/AllIssues | 5.61 | 49.20 | 8.77× | 0 / 0 |
| gte/valid/Check | 4.57 | 44.45 | 9.73× | 0 / 0 |
| len/invalid/AllIssues | 31.16 | 408.80 | 13.12× | 0 / 9 |
| len/invalid/Check | 13.69 | 359.10 | 26.23× | 0 / 8 |
| len/valid/AllIssues | 5.74 | 50.61 | 8.82× | 0 / 0 |
| len/valid/Check | 4.76 | 44.38 | 9.31× | 0 / 0 |
| lt/invalid/AllIssues | 6.46 | 204.70 | 31.69× | 0 / 4 |
| lt/invalid/Check | 4.70 | 160.30 | 34.14× | 0 / 3 |
| lte/invalid/AllIssues | 6.51 | 203.10 | 31.19× | 0 / 4 |
| lte/invalid/Check | 4.66 | 155.70 | 33.43× | 0 / 3 |
| min/invalid/AllIssues | 6.67 | 211.30 | 31.69× | 0 / 4 |
| min/invalid/Check | 4.72 | 161.20 | 34.15× | 0 / 3 |
| min/valid/AllIssues | 5.79 | 50.53 | 8.73× | 0 / 0 |
| min/valid/Check | 4.79 | 45.29 | 9.45× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.68 | 223.30 | 33.41× | 0 / 4 |
| omitempty/invalid/Check | 4.80 | 174.10 | 36.27× | 0 / 3 |
| omitempty/valid/AllIssues | 5.82 | 48.08 | 8.26× | 0 / 0 |
| omitempty/valid/Check | 4.74 | 43.05 | 9.08× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.51 | 229.10 | 35.21× | 0 / 4 |
| omitzero/invalid/Check | 4.68 | 174.60 | 37.32× | 0 / 3 |
| omitzero/valid/AllIssues | 5.73 | 46.17 | 8.06× | 0 / 0 |
| omitzero/valid/Check | 4.84 | 41.10 | 8.50× | 0 / 0 |
| required/invalid/AllIssues | 53.51 | 540.70 | 10.10× | 0 / 12 |
| required/invalid/Check | 22.95 | 493.30 | 21.49× | 0 / 11 |
| required/valid/AllIssues | 5.74 | 42.97 | 7.48× | 0 / 0 |
| required/valid/Check | 4.61 | 37.63 | 8.16× | 0 / 0 |
| required_if/invalid/AllIssues | 6.90 | 378.20 | 54.83× | 0 / 8 |
| required_if/invalid/Check | 4.79 | 318.10 | 66.35× | 0 / 7 |
| required_if/valid/AllIssues | 6.64 | 197.50 | 29.76× | 0 / 2 |
| required_if/valid/Check | 4.69 | 190.50 | 40.64× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.58 | 317.70 | 48.26× | 0 / 7 |
| required_unless/invalid/Check | 4.64 | 273.20 | 58.85× | 0 / 6 |
| required_unless/valid/AllIssues | 5.82 | 181.10 | 31.11× | 0 / 2 |
| required_unless/valid/Check | 4.78 | 174.90 | 36.59× | 0 / 2 |
| required_with/invalid/AllIssues | 6.59 | 366.00 | 55.56× | 0 / 9 |
| required_with/invalid/Check | 4.62 | 318.60 | 68.90× | 0 / 8 |
| required_with/valid/AllIssues | 5.83 | 179.10 | 30.70× | 0 / 2 |
| required_with/valid/Check | 4.70 | 177.50 | 37.77× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.52 | 364.70 | 55.94× | 0 / 9 |
| required_with_all/invalid/Check | 4.59 | 322.50 | 70.25× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.86 | 182.40 | 31.12× | 0 / 2 |
| required_with_all/valid/Check | 4.71 | 176.90 | 37.54× | 0 / 2 |
| required_without/valid/AllIssues | 5.92 | 177.20 | 29.91× | 0 / 2 |
| required_without/valid/Check | 4.83 | 176.60 | 36.53× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.82 | 195.80 | 33.62× | 0 / 2 |
| required_without_all/valid/Check | 4.73 | 192.80 | 40.77× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.67 | 367.80 | 55.12× | 0 / 9 |
| skip_unless/invalid/Check | 4.56 | 316.70 | 69.47× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.81 | 170.00 | 29.26× | 0 / 1 |
| skip_unless/valid/Check | 4.76 | 169.50 | 35.62× | 0 / 1 |
| unique/invalid/AllIssues | 40.18 | 417.90 | 10.40× | 0 / 8 |
| unique/invalid/Check | 38.47 | 357.10 | 9.28× | 0 / 7 |
| unique/valid/AllIssues | 35.98 | 251.60 | 6.99× | 0 / 4 |
| unique/valid/Check | 35.31 | 249.20 | 7.06× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.37 | 558.20 | 75.71× | 0 / 14 |
| eqcsfield/invalid/Check | 5.60 | 438.60 | 78.38× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.75 | 197.40 | 29.22× | 0 / 2 |
| eqcsfield/valid/Check | 5.75 | 191.00 | 33.21× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.47 | 330.10 | 44.21× | 0 / 8 |
| eqfield/invalid/Check | 5.69 | 281.40 | 49.49× | 0 / 8 |
| eqfield/valid/AllIssues | 6.75 | 139.60 | 20.69× | 0 / 2 |
| eqfield/valid/Check | 5.74 | 132.50 | 23.10× | 0 / 2 |
| gt/invalid/AllIssues | 35.47 | 995.30 | 28.06× | 0 / 31 |
| gt/invalid/Check | 17.65 | 911.50 | 51.64× | 0 / 28 |
| gt/valid/AllIssues | 26.77 | 119.10 | 4.45× | 0 / 1 |
| gt/valid/Check | 25.81 | 114.70 | 4.44× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.42 | 559.20 | 75.31× | 0 / 14 |
| gtcsfield/invalid/Check | 5.61 | 433.70 | 77.38× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.68 | 287.10 | 42.97× | 0 / 5 |
| gtcsfield/valid/Check | 5.59 | 286.80 | 51.32× | 0 / 5 |
| gte/invalid/AllIssues | 32.15 | 270.10 | 8.40× | 0 / 4 |
| gte/invalid/Check | 31.97 | 232.50 | 7.27× | 0 / 4 |
| gte/valid/AllIssues | 32.28 | 135.20 | 4.19× | 0 / 1 |
| gte/valid/Check | 32.10 | 129.10 | 4.02× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.60 | 567.20 | 74.66× | 0 / 14 |
| gtecsfield/invalid/Check | 5.71 | 433.90 | 75.94× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.83 | 299.50 | 43.82× | 0 / 5 |
| gtecsfield/valid/Check | 5.96 | 290.10 | 48.68× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.42 | 319.30 | 43.04× | 0 / 8 |
| gtefield/invalid/Check | 5.80 | 289.20 | 49.90× | 0 / 8 |
| gtefield/valid/AllIssues | 6.76 | 171.00 | 25.28× | 0 / 4 |
| gtefield/valid/Check | 5.69 | 165.70 | 29.12× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.36 | 317.30 | 43.09× | 0 / 8 |
| gtfield/invalid/Check | 5.70 | 283.30 | 49.73× | 0 / 8 |
| gtfield/valid/AllIssues | 6.70 | 169.00 | 25.21× | 0 / 4 |
| gtfield/valid/Check | 5.65 | 164.30 | 29.07× | 0 / 4 |
| lt/invalid/AllIssues | 31.85 | 262.30 | 8.24× | 0 / 4 |
| lt/invalid/Check | 31.08 | 224.60 | 7.23× | 0 / 4 |
| lt/valid/AllIssues | 32.46 | 133.80 | 4.12× | 0 / 1 |
| lt/valid/Check | 31.49 | 127.40 | 4.05× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.41 | 558.40 | 75.32× | 0 / 14 |
| ltcsfield/invalid/Check | 5.55 | 433.70 | 78.19× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.76 | 292.80 | 43.31× | 0 / 5 |
| ltcsfield/valid/Check | 5.57 | 286.60 | 51.50× | 0 / 5 |
| lte/invalid/AllIssues | 31.94 | 274.20 | 8.58× | 0 / 4 |
| lte/invalid/Check | 31.97 | 229.40 | 7.18× | 0 / 4 |
| lte/valid/AllIssues | 31.84 | 133.00 | 4.18× | 0 / 1 |
| lte/valid/Check | 31.90 | 129.50 | 4.06× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.34 | 551.20 | 75.12× | 0 / 14 |
| ltecsfield/invalid/Check | 5.56 | 432.20 | 77.72× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.76 | 292.50 | 43.26× | 0 / 5 |
| ltecsfield/valid/Check | 5.89 | 295.30 | 50.14× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.49 | 318.10 | 42.46× | 0 / 8 |
| ltefield/invalid/Check | 5.66 | 281.50 | 49.70× | 0 / 8 |
| ltefield/valid/AllIssues | 6.85 | 170.20 | 24.86× | 0 / 4 |
| ltefield/valid/Check | 5.73 | 168.00 | 29.34× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.54 | 321.90 | 42.70× | 0 / 8 |
| ltfield/invalid/Check | 5.72 | 287.00 | 50.15× | 0 / 8 |
| ltfield/valid/AllIssues | 6.78 | 174.90 | 25.81× | 0 / 4 |
| ltfield/valid/Check | 5.87 | 167.90 | 28.62× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.50 | 403.10 | 53.73× | 0 / 8 |
| necsfield/invalid/Check | 5.71 | 319.80 | 55.96× | 0 / 7 |
| necsfield/valid/AllIssues | 6.66 | 293.10 | 43.98× | 0 / 5 |
| necsfield/valid/Check | 5.63 | 287.90 | 51.13× | 0 / 5 |
| nefield/invalid/AllIssues | 7.47 | 268.50 | 35.94× | 0 / 5 |
| nefield/invalid/Check | 5.72 | 227.10 | 39.72× | 0 / 5 |
| nefield/valid/AllIssues | 6.59 | 162.50 | 24.66× | 0 / 4 |
| nefield/valid/Check | 5.68 | 154.30 | 27.17× | 0 / 4 |
| required/invalid/AllIssues | 27.59 | 551.70 | 20.00× | 0 / 13 |
| required/invalid/Check | 26.01 | 450.60 | 17.32× | 0 / 11 |
| required/valid/AllIssues | 13.92 | 142.40 | 10.23× | 0 / 2 |
| required/valid/Check | 12.97 | 140.00 | 10.79× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.50× / — | 3.06× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 20.03× / 42.21× | 16.89× / 35.28× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.15× / 38.40× | 18.30× / 32.68× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.88× / 13.33× | 6.99× / 13.39× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.62× / 16.50× | 4.72× / 16.23× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.90× / 38.92× | 20.49× / 30.37× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.15× / 5.44× | 6.46× / 5.21× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.80× / 23.07× | 5.74× / 21.94× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.72× / 7.14× | 3.47× / 7.78× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.79× / 41.63× | 7.87× / 33.22× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 55.90× / 82.40× | 42.02× / 19.28× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.29× / 40.96× | 15.51× / 39.07× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.99× / 31.62× | 7.85× / 26.89× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.95× / 31.16× | 7.89× / 25.13× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.60× / 34.50× | 8.52× / 27.06× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.27× / — | 9.24× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 47.48× / 78.33× | 40.37× / 72.95× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.09× / 76.12× | 36.56× / 72.88× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 46.98× / 87.25× | 39.38× / 78.36× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.47× / 100.73× | 47.66× / 91.24× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.54× / 78.16× | 41.03× / 71.98× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.94× / 98.04× | 43.09× / 81.64× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.12× / 23.62× | 5.93× / 21.55× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.28× / 15.75× | 2.40× / 14.44× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.00× / 232.81× | 8.19× / 31.85× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.17× / 35.65× | 11.23× / 28.40× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.58× / 35.94× | 9.36× / 27.92× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.59× / 35.59× | 9.30× / 28.34× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.05× / 44.23× | 19.08× / 38.01× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 15.83× / 15.68× | 15.91× / 14.39× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.46× / 17.44× | 3.64× / 17.69× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.91× / 7.10× | 2.04× / 6.90× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.58× / 38.17× | 8.45× / 21.78× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.73× / 30.14× | 6.52× / 25.51× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.34× / 32.04× | 7.86× / 26.66× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.76× / 34.91× | 10.88× / 28.77× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.60× / 35.60× | 9.25× / 28.13× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.64× / 36.12× | 9.37× / 27.42× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.10× / 32.10× | 8.99× / 27.83× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.82× / 28.95× | 4.76× / 24.21× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.86× / 35.39× | 8.71× / 27.80× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.86× / — | 9.70× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.40× / 39.83× | 13.29× / 31.20× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.93× / 34.73× | 14.52× / 29.22× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.46× / 43.38× | 7.02× / 34.31× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.23× / — | 4.65× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.99× / 39.06× | 6.91× / 29.80× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.59× / 35.57× | 8.82× / 27.93× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.40× / 42.74× | 18.46× / 33.91× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.23× / 37.48× | 10.89× / 28.32× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.75× / 82.90× | 37.37× / 77.52× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.87× / 76.92× | 37.27× / 72.21× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.94× / 79.03× | 37.75× / 72.39× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 53.47× / 110.97× | 43.52× / 97.18× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.26× / 71.47× | 37.96× / 68.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.47× / 70.09× | 33.69× / 66.81× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.97× / 72.55× | 34.37× / 67.93× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.90× / 33.24× | 8.05× / 26.72× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.21× / 35.19× | 7.64× / 26.20× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.76× / 36.42× | 18.10× / 30.99× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.82× / 29.88× | 6.53× / 25.39× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.89× / 23.16× | 10.85× / 22.22× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.23× / 23.07× | 10.96× / 22.09× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.81%** of runtime statements. The union with the new upstream and core tests covers **97.81%** (0 additional statements out of 777). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 79.01 | 8.12× | 0 | False |
| Maps/required/invalid/AllIssues | 53.51 | 10.10× | 0 | False |
| Maps/gt/invalid/AllIssues | 43.46 | 12.70× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.37 | 4.72× | 0 | False |
| Rules/gt/invalid/AllIssues | 42.26 | 31.85× | 0 | False |
| Rules/email/valid/AllIssues | 41.59 | 15.51× | 0 | False |
| Rules/boolean/invalid/AllIssues | 40.33 | 5.21× | 2 | False |
| Maps/unique/invalid/AllIssues | 40.18 | 10.40× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 86.31 | 18.72× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 83.32 | 13.21× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 80.59 | 11.90× | 0 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 67.66 | 13.13× | 0 | False |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 67.56 | 8.53× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 64.26 | 12.09× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 60.03 | 13.83× | 0 | False |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.88 | 10.26× | 0 | False |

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
  --milestone 'Nested map path pairs' docs/upstream-three-map-values-cases-2026-10-12.json \
  --current-label 'Single-key path matching' \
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
