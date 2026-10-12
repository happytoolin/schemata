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
| dive/invalid | 21.15 | 546.00 | 25.82× | 1 / 19 |
| dive/valid | 2.84 | 350.20 | 123.31× | 0 / 11 |
| empty | 1.94 | 32.98 | 16.98× | 0 / 0 |
| integer_bounds/high | 2.37 | 278.40 | 117.57× | 0 / 8 |
| integer_bounds/low | 2.35 | 258.00 | 109.55× | 0 / 8 |
| integer_bounds/valid | 1.91 | 102.60 | 53.72× | 0 / 1 |
| length/invalid | 3.66 | 262.40 | 71.64× | 0 / 8 |
| length/valid | 5.21 | 84.83 | 16.28× | 0 / 1 |
| multiple_rules/valid | 4.57 | 147.80 | 32.31× | 0 / 1 |
| nested/invalid | 3.77 | 710.70 | 188.26× | 0 / 21 |
| nested/nil | 2.46 | 208.40 | 84.85× | 0 / 6 |
| nested/valid | 2.34 | 314.30 | 134.55× | 0 / 8 |
| required_pointers/nil | 3.60 | 535.90 | 148.86× | 0 / 16 |
| required_pointers/zero | 2.05 | 208.60 | 101.61× | 0 / 6 |
| required_slice/nil | 2.50 | 254.80 | 102.00× | 0 / 8 |
| required_slice/valid | 1.90 | 84.03 | 44.18× | 0 / 1 |
| required_values/invalid | 3.71 | 673.20 | 181.70× | 0 / 22 |
| required_values/valid | 2.03 | 158.10 | 77.73× | 0 / 3 |
| siblings/invalid | 2.42 | 341.20 | 141.23× | 0 / 11 |
| siblings/valid | 1.89 | 166.10 | 88.02× | 0 / 4 |
| slice_bounds/empty | 2.35 | 275.70 | 117.42× | 0 / 8 |
| slice_bounds/long | 2.54 | 289.00 | 113.60× | 0 / 8 |
| slice_bounds/valid | 1.92 | 110.60 | 57.48× | 0 / 1 |
| string_bounds/empty | 3.53 | 271.90 | 77.03× | 0 / 8 |
| string_bounds/long | 6.62 | 305.90 | 46.19× | 0 / 8 |
| string_bounds/valid | 4.82 | 106.90 | 22.16× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.50 | 439.10 | 67.52× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.56 | 279.50 | 61.35× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.18 | 139.40 | 26.92× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.42 | 134.40 | 30.43× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 104.10 | 2487.00 | 23.89× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.01 | 1649.00 | 328.94× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.52 | 810.20 | 29.44× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.72 | 547.50 | 116.04× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.67 | 351.30 | 52.65× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.46 | 208.40 | 46.71× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.54 | 70.90 | 12.80× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.49 | 65.38 | 14.55× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.66 | 369.20 | 48.23× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.55 | 233.50 | 42.05× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.93 | 97.76 | 14.11× | 0 / 1 |
| TestChangeTag/valid/Check | 5.86 | 91.65 | 15.63× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.53 | 435.90 | 17.07× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.85 | 297.30 | 11.96× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.59 | 155.30 | 9.96× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.43 | 152.30 | 10.55× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.03 | 432.70 | 53.90× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.45 | 276.10 | 42.79× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.75 | 141.00 | 18.20× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.51 | 136.20 | 20.91× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.40 | 672.10 | 90.79× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.62 | 510.70 | 90.90× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.62 | 374.40 | 56.55× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.68 | 368.50 | 64.85× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.37 | 672.50 | 91.31× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.62 | 521.40 | 92.84× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.57 | 370.60 | 56.43× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.58 | 366.20 | 65.62× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.21 | 1223.00 | 149.02× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.62 | 733.60 | 158.79× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.17 | 65.17 | 12.60× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.42 | 59.60 | 13.47× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.85 | 111.00 | 18.96× | 0 / 1 |
| TestDurationType/valid/Check | 4.63 | 104.50 | 22.55× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.56 | 415.20 | 63.29× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.76 | 275.60 | 57.94× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.68 | 139.00 | 24.49× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.71 | 134.70 | 28.62× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.47 | 414.90 | 64.16× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.97 | 271.50 | 54.62× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.70 | 141.20 | 24.79× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.88 | 134.80 | 27.62× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.63 | 657.60 | 99.17× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.79 | 474.10 | 98.94× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.84 | 299.20 | 51.23× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.80 | 294.50 | 61.33× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.71 | 562.10 | 83.78× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.69 | 413.90 | 88.21× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.79 | 253.30 | 43.76× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.72 | 253.50 | 53.75× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.12 | 3208.00 | 317.00× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.67 | 2918.00 | 625.51× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.19 | 1938.00 | 313.29× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.71 | 1936.00 | 410.87× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.39 | 4005.00 | 385.47× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.66 | 3784.00 | 812.71× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.27 | 2065.00 | 329.40× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.50 | 1975.00 | 438.99× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.56 | 3273.00 | 309.94× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.57 | 2938.00 | 642.47× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.17 | 1748.00 | 283.08× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.63 | 1736.00 | 374.70× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.10 | 4136.00 | 372.61× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.65 | 3934.00 | 846.20× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.20 | 1912.00 | 308.34× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.67 | 1933.00 | 413.83× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 16.72 | 439.10 | 26.26× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.32 | 294.40 | 20.56× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.62 | 161.00 | 6.54× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.52 | 152.70 | 6.23× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.71 | 431.70 | 55.98× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.70 | 276.90 | 41.35× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.52 | 140.80 | 18.72× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.53 | 136.40 | 20.88× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.45 | 343.70 | 53.28× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.50 | 184.90 | 41.13× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.58 | 84.96 | 15.23× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.57 | 81.76 | 17.90× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.07 | 562.30 | 32.94× | 0 / 16 |
| TestGtField/invalid/Check | 15.17 | 405.00 | 26.70× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.56 | 259.10 | 15.65× | 0 / 4 |
| TestGtField/valid/Check | 14.96 | 250.60 | 16.75× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.51 | 557.70 | 28.59× | 0 / 16 |
| TestGteField/invalid/Check | 17.57 | 416.10 | 23.68× | 0 / 11 |
| TestGteField/valid/AllIssues | 14.76 | 241.30 | 16.35× | 0 / 4 |
| TestGteField/valid/Check | 13.43 | 230.40 | 17.16× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 173.10 | 3829.00 | 22.12× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.85 | 2361.00 | 486.70× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.19 | 133.40 | 25.69× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.42 | 127.80 | 28.94× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.93 | 508.10 | 73.36× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 4.95 | 354.20 | 71.58× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.02 | 203.70 | 33.85× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.04 | 201.10 | 39.92× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.82 | 396.80 | 58.15× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.67 | 227.50 | 48.67× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.87 | 89.21 | 15.20× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.69 | 84.21 | 17.96× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.17 | 423.50 | 29.89× | 0 / 12 |
| TestIsGt/invalid/Check | 12.67 | 259.60 | 20.49× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.53 | 120.50 | 8.91× | 0 / 1 |
| TestIsGt/valid/Check | 12.68 | 111.30 | 8.78× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.46 | 429.90 | 23.29× | 0 / 12 |
| TestIsGte/invalid/Check | 17.10 | 278.40 | 16.28× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.71 | 118.40 | 10.11× | 0 / 1 |
| TestIsGte/valid/Check | 10.54 | 111.80 | 10.61× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.05 | 423.50 | 30.14× | 0 / 12 |
| TestIsLt/invalid/Check | 12.63 | 269.20 | 21.31× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.49 | 124.70 | 9.24× | 0 / 1 |
| TestIsLt/valid/Check | 12.65 | 116.80 | 9.23× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.01 | 444.20 | 24.66× | 0 / 12 |
| TestIsLte/invalid/Check | 17.09 | 284.10 | 16.62× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.72 | 123.60 | 10.55× | 0 / 1 |
| TestIsLte/valid/Check | 10.70 | 118.40 | 11.07× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.08 | 512.00 | 72.28× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.28 | 367.20 | 69.58× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.06 | 196.30 | 32.38× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.96 | 192.00 | 38.70× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.62 | 387.50 | 58.57× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.60 | 235.50 | 51.16× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.68 | 101.10 | 17.81× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.60 | 96.21 | 20.91× | 0 / 1 |
| TestKeys/invalid/AllIssues | 188.20 | 1672.00 | 8.88× | 2 / 38 |
| TestKeys/invalid/Check | 21.86 | 1517.00 | 69.40× | 0 / 37 |
| TestKeys/valid/AllIssues | 101.80 | 1007.00 | 9.89× | 0 / 22 |
| TestKeys/valid/Check | 81.52 | 992.30 | 12.17× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.75 | 392.20 | 58.15× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.78 | 234.90 | 49.11× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.85 | 90.89 | 15.53× | 0 / 1 |
| TestLenValidation/valid/Check | 4.65 | 85.74 | 18.44× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.73 | 353.60 | 61.70× | 0 / 8 |
| TestLookup/valid/Check | 4.66 | 352.30 | 75.62× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.10 | 577.80 | 33.79× | 0 / 16 |
| TestLtField/invalid/Check | 9.64 | 419.80 | 43.54× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.42 | 263.80 | 16.07× | 0 / 4 |
| TestLtField/valid/Check | 15.20 | 254.50 | 16.74× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.71 | 585.50 | 29.71× | 0 / 16 |
| TestLteField/invalid/Check | 10.76 | 424.00 | 39.41× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.72 | 248.60 | 16.89× | 0 / 4 |
| TestLteField/valid/Check | 13.62 | 242.10 | 17.78× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 96.23 | 946.80 | 9.84× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.01 | 892.10 | 27.87× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 50.99 | 891.60 | 17.49× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.75 | 885.10 | 24.08× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 43.78 | 324.30 | 7.41× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.96 | 322.30 | 9.78× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 77.94 | 512.50 | 6.58× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.68 | 466.80 | 15.73× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 43.48 | 333.50 | 7.67× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.10 | 323.40 | 10.07× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.63 | 100.10 | 8.61× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.73 | 93.75 | 12.13× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 123.80 | 790.10 | 6.38× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.91 | 745.40 | 24.92× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 80.80 | 601.90 | 7.45× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.93 | 597.00 | 10.13× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 43.76 | 481.20 | 11.00× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.53 | 422.80 | 15.36× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 38.17 | 300.20 | 7.86× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.47 | 296.00 | 9.41× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 80.11 | 593.90 | 7.41× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.35 | 549.30 | 19.38× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 43.83 | 350.30 | 7.99× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.51 | 346.00 | 9.48× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 41.64 | 262.40 | 6.30× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.09 | 260.70 | 8.66× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 67.12 | 499.70 | 7.44× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.60 | 433.70 | 15.16× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 38.34 | 309.80 | 8.08× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.92 | 307.10 | 9.62× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 79.50 | 525.10 | 6.61× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.28 | 477.20 | 16.30× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 81.41 | 582.40 | 7.15× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.59 | 519.10 | 16.43× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 44.80 | 380.30 | 8.49× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.53 | 372.00 | 11.09× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 75.34 | 826.00 | 10.96× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.32 | 768.10 | 26.20× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 78.06 | 529.50 | 6.78× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.34 | 486.80 | 18.48× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.10 | 838.00 | 8.29× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.31 | 776.00 | 21.98× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 76.64 | 552.00 | 7.20× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 27.84 | 500.40 | 17.97× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.54 | 401.00 | 61.30× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.65 | 240.90 | 51.84× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.82 | 102.60 | 17.63× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.64 | 102.60 | 22.09× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.74 | 415.60 | 61.65× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.68 | 252.30 | 53.94× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.82 | 119.10 | 20.48× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.66 | 115.60 | 24.83× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.51 | 382.50 | 58.77× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.59 | 229.00 | 49.90× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.82 | 95.62 | 16.43× | 0 / 1 |
| TestMinValidation/valid/Check | 4.75 | 93.98 | 19.79× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.08 | 1031.00 | 34.28× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.76 | 616.30 | 129.37× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.51 | 464.80 | 71.44× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.78 | 454.30 | 95.04× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.86 | 544.40 | 79.38× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.74 | 366.60 | 77.33× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.91 | 269.80 | 45.67× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.68 | 272.30 | 58.23× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.55 | 336.90 | 51.45× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.53 | 183.20 | 40.45× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.46 | 115.70 | 21.17× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.53 | 110.00 | 24.31× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.71 | 470.10 | 53.94× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.94 | 318.40 | 45.89× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.83 | 154.70 | 8.22× | 0 / 1 |
| TestOmitZero/valid/Check | 17.96 | 148.40 | 8.26× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.69 | 276.30 | 41.30× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.74 | 232.40 | 49.08× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.84 | 75.06 | 12.85× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.71 | 69.49 | 14.76× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.67 | 396.50 | 59.40× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.60 | 256.20 | 55.71× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.74 | 110.40 | 19.22× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.65 | 105.50 | 22.69× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.75 | 417.00 | 61.78× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.73 | 276.20 | 58.44× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.52 | 56.81 | 10.29× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.50 | 50.32 | 11.18× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.62 | 117.60 | 20.93× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.51 | 111.40 | 24.68× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.54 | 663.80 | 101.45× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.87 | 513.50 | 105.51× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.42 | 487.50 | 75.88× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.55 | 441.80 | 97.14× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.68 | 305.00 | 53.72× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.66 | 299.30 | 64.21× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.63 | 363.10 | 54.77× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.62 | 214.70 | 46.50× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.76 | 85.59 | 14.85× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.62 | 82.43 | 17.85× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.73 | 699.30 | 103.88× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.71 | 548.40 | 116.56× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.87 | 255.00 | 43.47× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.87 | 250.20 | 51.42× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.29 | 1978.00 | 314.22× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.39 | 2011.00 | 372.75× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.54 | 1739.00 | 203.65× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.42 | 1536.00 | 283.39× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.98 | 677.20 | 97.06× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.82 | 671.60 | 115.36× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.79 | 307.40 | 53.07× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.70 | 304.60 | 64.82× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.77 | 304.40 | 52.77× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.68 | 306.40 | 65.43× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.54 | 596.00 | 91.06× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.79 | 443.00 | 92.41× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.49 | 417.80 | 64.37× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.72 | 276.20 | 58.53× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.54 | 137.10 | 24.77× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.56 | 133.10 | 29.21× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.54 | 419.20 | 64.11× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.55 | 272.60 | 59.90× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.63 | 139.10 | 24.69× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.67 | 134.20 | 28.77× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.40 | 2061.00 | 219.26× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.55 | 1175.00 | 258.24× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.24 | 359.80 | 57.62× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.84 | 357.60 | 73.88× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.51 | 3271.00 | 284.19× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.55 | 1842.00 | 404.39× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.25 | 461.60 | 73.87× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.70 | 451.70 | 96.19× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.27 | 2090.00 | 225.41× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.49 | 1225.00 | 272.71× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.11 | 355.20 | 58.10× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.66 | 342.80 | 73.51× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 157.70 | 1099.00 | 6.97× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 54.43 | 1049.00 | 19.27× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 92.71 | 888.00 | 9.58× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 66.50 | 886.70 | 13.33× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.50 | 380.50 | 58.49× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.54 | 234.50 | 51.69× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.67 | 379.40 | 49.48× | 0 / 12 |
| TestTranslations/invalid/Check | 5.55 | 230.70 | 41.57× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.11 | 474.70 | 66.75× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.76 | 267.60 | 56.27× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.92 | 198.20 | 33.49× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.72 | 192.40 | 40.73× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.58 | 190.00 | 28.86× | 0 / 3 |
| eq/invalid/Check | 4.72 | 166.80 | 35.31× | 0 / 3 |
| eq/valid/AllIssues | 5.78 | 53.26 | 9.21× | 0 / 0 |
| eq/valid/Check | 4.70 | 48.31 | 10.27× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.62 | 188.10 | 28.44× | 0 / 3 |
| eqfield/invalid/Check | 4.67 | 167.00 | 35.74× | 0 / 3 |
| eqfield/valid/AllIssues | 5.80 | 51.05 | 8.80× | 0 / 0 |
| eqfield/valid/Check | 4.68 | 46.05 | 9.84× | 0 / 0 |
| gt/invalid/AllIssues | 6.74 | 190.70 | 28.30× | 0 / 3 |
| gt/invalid/Check | 4.74 | 168.50 | 35.59× | 0 / 3 |
| gt/valid/AllIssues | 5.81 | 53.72 | 9.25× | 0 / 0 |
| gt/valid/Check | 4.71 | 48.81 | 10.36× | 0 / 0 |
| gte/invalid/AllIssues | 6.70 | 189.60 | 28.29× | 0 / 3 |
| gte/invalid/Check | 4.74 | 166.40 | 35.14× | 0 / 3 |
| gte/valid/AllIssues | 5.79 | 68.01 | 11.74× | 0 / 0 |
| gte/valid/Check | 4.66 | 66.20 | 14.21× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.64 | 188.10 | 28.31× | 0 / 3 |
| gtefield/invalid/Check | 4.66 | 165.60 | 35.57× | 0 / 3 |
| gtefield/valid/AllIssues | 5.75 | 50.94 | 8.86× | 0 / 0 |
| gtefield/valid/Check | 4.68 | 44.74 | 9.56× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.61 | 187.50 | 28.38× | 0 / 3 |
| gtfield/invalid/Check | 4.71 | 165.80 | 35.24× | 0 / 3 |
| gtfield/valid/AllIssues | 5.80 | 50.90 | 8.77× | 0 / 0 |
| gtfield/valid/Check | 4.73 | 45.40 | 9.60× | 0 / 0 |
| len/invalid/AllIssues | 6.57 | 193.00 | 29.36× | 0 / 3 |
| len/invalid/Check | 4.74 | 169.10 | 35.65× | 0 / 3 |
| len/valid/AllIssues | 5.80 | 54.04 | 9.31× | 0 / 0 |
| len/valid/Check | 4.70 | 48.66 | 10.36× | 0 / 0 |
| lt/invalid/AllIssues | 6.72 | 198.00 | 29.46× | 0 / 3 |
| lt/invalid/Check | 4.72 | 177.50 | 37.61× | 0 / 3 |
| lt/valid/AllIssues | 5.88 | 63.39 | 10.78× | 0 / 0 |
| lt/valid/Check | 4.79 | 59.45 | 12.41× | 0 / 0 |
| lte/invalid/AllIssues | 6.71 | 196.60 | 29.28× | 0 / 3 |
| lte/invalid/Check | 4.67 | 179.40 | 38.41× | 0 / 3 |
| lte/valid/AllIssues | 5.82 | 65.06 | 11.19× | 0 / 0 |
| lte/valid/Check | 4.70 | 58.42 | 12.44× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.65 | 187.00 | 28.11× | 0 / 3 |
| ltefield/invalid/Check | 4.67 | 167.10 | 35.82× | 0 / 3 |
| ltefield/valid/AllIssues | 5.83 | 50.71 | 8.70× | 0 / 0 |
| ltefield/valid/Check | 4.72 | 45.48 | 9.64× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.69 | 188.10 | 28.10× | 0 / 3 |
| ltfield/invalid/Check | 4.75 | 166.00 | 34.91× | 0 / 3 |
| ltfield/valid/AllIssues | 5.82 | 50.67 | 8.71× | 0 / 0 |
| ltfield/valid/Check | 4.71 | 45.75 | 9.72× | 0 / 0 |
| max/invalid/AllIssues | 6.73 | 200.90 | 29.86× | 0 / 3 |
| max/invalid/Check | 4.70 | 178.30 | 37.96× | 0 / 3 |
| max/valid/AllIssues | 5.74 | 64.52 | 11.24× | 0 / 0 |
| max/valid/Check | 4.67 | 60.04 | 12.86× | 0 / 0 |
| min/invalid/AllIssues | 6.72 | 202.10 | 30.06× | 0 / 3 |
| min/invalid/Check | 4.74 | 184.10 | 38.82× | 0 / 3 |
| min/valid/AllIssues | 6.44 | 66.92 | 10.39× | 0 / 0 |
| min/valid/Check | 4.68 | 62.46 | 13.35× | 0 / 0 |
| ne/invalid/AllIssues | 6.76 | 189.80 | 28.09× | 0 / 3 |
| ne/invalid/Check | 4.70 | 170.20 | 36.21× | 0 / 3 |
| ne/valid/AllIssues | 5.83 | 54.31 | 9.31× | 0 / 0 |
| ne/valid/Check | 4.70 | 49.35 | 10.50× | 0 / 0 |
| nefield/invalid/AllIssues | 6.71 | 187.00 | 27.89× | 0 / 3 |
| nefield/invalid/Check | 4.69 | 168.30 | 35.90× | 0 / 3 |
| nefield/valid/AllIssues | 5.81 | 51.16 | 8.80× | 0 / 0 |
| nefield/valid/Check | 4.69 | 46.16 | 9.84× | 0 / 0 |
| omitempty/valid/AllIssues | 5.79 | 44.65 | 7.71× | 0 / 0 |
| omitempty/valid/Check | 4.68 | 39.64 | 8.48× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.76 | 507.20 | 75.04× | 0 / 12 |
| excluded_if/invalid/Check | 4.82 | 386.40 | 80.18× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.89 | 234.10 | 39.73× | 0 / 3 |
| excluded_if/valid/Check | 4.83 | 233.00 | 48.27× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.74 | 488.90 | 72.54× | 0 / 12 |
| excluded_unless/invalid/Check | 4.74 | 365.00 | 77.02× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.96 | 216.30 | 36.30× | 0 / 3 |
| excluded_unless/valid/Check | 4.76 | 216.80 | 45.53× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.72 | 510.80 | 75.96× | 0 / 12 |
| excluded_with/invalid/Check | 4.73 | 390.00 | 82.44× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.86 | 227.00 | 38.72× | 0 / 3 |
| excluded_with/valid/Check | 4.71 | 227.00 | 48.22× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.69 | 589.20 | 88.10× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.74 | 477.30 | 100.72× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.89 | 281.70 | 47.84× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 276.10 | 58.46× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.80 | 489.30 | 71.93× | 0 / 12 |
| excluded_without/invalid/Check | 4.74 | 372.70 | 78.65× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.83 | 237.90 | 40.78× | 0 / 3 |
| excluded_without/valid/Check | 4.70 | 233.90 | 49.79× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.77 | 583.20 | 86.20× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.76 | 457.20 | 95.97× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.92 | 255.00 | 43.11× | 0 / 3 |
| excluded_without_all/valid/Check | 4.72 | 248.50 | 52.64× | 0 / 3 |
| required_if/invalid/AllIssues | 6.79 | 522.50 | 76.95× | 0 / 12 |
| required_if/invalid/Check | 4.96 | 405.90 | 81.88× | 0 / 9 |
| required_if/valid/AllIssues | 5.85 | 218.20 | 37.29× | 0 / 2 |
| required_if/valid/Check | 4.68 | 213.50 | 45.64× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.73 | 482.80 | 71.74× | 0 / 12 |
| required_unless/invalid/Check | 4.79 | 369.10 | 77.04× | 0 / 9 |
| required_unless/valid/AllIssues | 5.86 | 218.60 | 37.31× | 0 / 3 |
| required_unless/valid/Check | 4.75 | 210.20 | 44.30× | 0 / 3 |
| required_with/invalid/AllIssues | 6.64 | 484.30 | 72.89× | 0 / 12 |
| required_with/invalid/Check | 4.69 | 381.30 | 81.25× | 0 / 9 |
| required_with/valid/AllIssues | 5.73 | 215.90 | 37.66× | 0 / 3 |
| required_with/valid/Check | 4.72 | 209.30 | 44.30× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.67 | 650.70 | 97.60× | 0 / 15 |
| required_with_all/invalid/Check | 4.82 | 538.20 | 111.78× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.82 | 254.40 | 43.75× | 0 / 3 |
| required_with_all/valid/Check | 4.67 | 252.20 | 54.03× | 0 / 3 |
| required_without/invalid/AllIssues | 6.87 | 462.80 | 67.37× | 0 / 11 |
| required_without/invalid/Check | 4.90 | 350.40 | 71.48× | 0 / 8 |
| required_without/valid/AllIssues | 6.03 | 230.30 | 38.21× | 0 / 3 |
| required_without/valid/Check | 4.90 | 220.80 | 45.04× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.60 | 433.80 | 65.71× | 0 / 12 |
| required_without_all/invalid/Check | 4.55 | 320.60 | 70.52× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.90 | 197.70 | 33.50× | 0 / 4 |
| required_without_all/valid/Check | 4.60 | 188.60 | 40.96× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.62 | 457.40 | 69.08× | 0 / 11 |
| skip_unless/invalid/Check | 4.67 | 339.60 | 72.80× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.77 | 198.50 | 34.41× | 0 / 2 |
| skip_unless/valid/Check | 4.63 | 194.90 | 42.08× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 92.26 | 630.10 | 6.83× | 0 / 14 |
| dive/invalid/Check | 32.70 | 570.00 | 17.43× | 0 / 13 |
| dive/valid/AllIssues | 50.05 | 363.60 | 7.26× | 0 / 7 |
| dive/valid/Check | 36.22 | 359.90 | 9.94× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.41 | 341.00 | 53.24× | 0 / 8 |
| excluded_with/invalid/Check | 4.58 | 289.90 | 63.32× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.76 | 170.20 | 29.56× | 0 / 2 |
| excluded_with/valid/Check | 4.65 | 168.30 | 36.21× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.38 | 440.90 | 69.15× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.55 | 396.90 | 87.25× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.80 | 234.50 | 40.44× | 0 / 3 |
| excluded_with_all/valid/Check | 4.70 | 229.80 | 48.92× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.45 | 329.90 | 51.16× | 0 / 8 |
| excluded_without/invalid/Check | 4.54 | 283.70 | 62.53× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.83 | 167.30 | 28.72× | 0 / 2 |
| excluded_without/valid/Check | 4.66 | 159.10 | 34.17× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.55 | 437.80 | 66.82× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.62 | 396.40 | 85.76× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.75 | 177.30 | 30.85× | 0 / 2 |
| excluded_without_all/valid/Check | 4.63 | 176.50 | 38.13× | 0 / 2 |
| gt/invalid/AllIssues | 56.34 | 539.70 | 9.58× | 0 / 12 |
| gt/invalid/Check | 17.13 | 474.80 | 27.72× | 0 / 11 |
| gt/valid/AllIssues | 15.64 | 163.80 | 10.47× | 0 / 2 |
| gt/valid/Check | 12.93 | 160.80 | 12.44× | 0 / 2 |
| gte/invalid/AllIssues | 6.37 | 202.50 | 31.81× | 0 / 4 |
| gte/invalid/Check | 4.55 | 154.40 | 33.92× | 0 / 3 |
| gte/valid/AllIssues | 5.53 | 48.54 | 8.78× | 0 / 0 |
| gte/valid/Check | 4.58 | 43.47 | 9.49× | 0 / 0 |
| len/invalid/AllIssues | 32.66 | 401.50 | 12.29× | 0 / 9 |
| len/invalid/Check | 13.58 | 353.10 | 26.00× | 0 / 8 |
| len/valid/AllIssues | 5.79 | 50.57 | 8.73× | 0 / 0 |
| len/valid/Check | 4.65 | 44.07 | 9.49× | 0 / 0 |
| lt/invalid/AllIssues | 6.48 | 201.70 | 31.15× | 0 / 4 |
| lt/invalid/Check | 4.64 | 156.80 | 33.77× | 0 / 3 |
| lte/invalid/AllIssues | 6.47 | 200.10 | 30.93× | 0 / 4 |
| lte/invalid/Check | 4.66 | 155.10 | 33.30× | 0 / 3 |
| min/invalid/AllIssues | 6.71 | 205.70 | 30.68× | 0 / 4 |
| min/invalid/Check | 4.72 | 158.70 | 33.64× | 0 / 3 |
| min/valid/AllIssues | 5.75 | 49.29 | 8.58× | 0 / 0 |
| min/valid/Check | 4.75 | 44.78 | 9.43× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.66 | 221.50 | 33.27× | 0 / 4 |
| omitempty/invalid/Check | 4.76 | 173.10 | 36.36× | 0 / 3 |
| omitempty/valid/AllIssues | 5.78 | 47.47 | 8.22× | 0 / 0 |
| omitempty/valid/Check | 4.71 | 41.99 | 8.92× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.34 | 221.70 | 34.94× | 0 / 4 |
| omitzero/invalid/Check | 4.67 | 174.50 | 37.33× | 0 / 3 |
| omitzero/valid/AllIssues | 5.72 | 45.78 | 8.00× | 0 / 0 |
| omitzero/valid/Check | 4.81 | 39.92 | 8.29× | 0 / 0 |
| required/invalid/AllIssues | 61.49 | 548.50 | 8.92× | 0 / 12 |
| required/invalid/Check | 23.04 | 493.70 | 21.43× | 0 / 11 |
| required/valid/AllIssues | 5.75 | 42.50 | 7.39× | 0 / 0 |
| required/valid/Check | 4.61 | 37.28 | 8.09× | 0 / 0 |
| required_if/invalid/AllIssues | 6.75 | 367.40 | 54.40× | 0 / 8 |
| required_if/invalid/Check | 4.66 | 323.00 | 69.28× | 0 / 7 |
| required_if/valid/AllIssues | 6.62 | 190.00 | 28.72× | 0 / 2 |
| required_if/valid/Check | 4.63 | 185.60 | 40.09× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.51 | 315.90 | 48.53× | 0 / 7 |
| required_unless/invalid/Check | 4.54 | 269.90 | 59.42× | 0 / 6 |
| required_unless/valid/AllIssues | 5.73 | 179.80 | 31.38× | 0 / 2 |
| required_unless/valid/Check | 4.71 | 174.00 | 36.95× | 0 / 2 |
| required_with/invalid/AllIssues | 6.47 | 355.30 | 54.92× | 0 / 9 |
| required_with/invalid/Check | 4.60 | 311.10 | 67.59× | 0 / 8 |
| required_with/valid/AllIssues | 5.77 | 178.30 | 30.90× | 0 / 2 |
| required_with/valid/Check | 4.60 | 173.60 | 37.71× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.42 | 358.30 | 55.84× | 0 / 9 |
| required_with_all/invalid/Check | 4.59 | 314.00 | 68.39× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.84 | 182.60 | 31.27× | 0 / 2 |
| required_with_all/valid/Check | 4.63 | 174.60 | 37.72× | 0 / 2 |
| required_without/valid/AllIssues | 5.74 | 172.00 | 29.95× | 0 / 2 |
| required_without/valid/Check | 4.63 | 169.00 | 36.51× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.79 | 189.50 | 32.71× | 0 / 2 |
| required_without_all/valid/Check | 4.63 | 187.00 | 40.42× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.56 | 363.00 | 55.33× | 0 / 9 |
| skip_unless/invalid/Check | 4.53 | 311.60 | 68.83× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.78 | 171.70 | 29.73× | 0 / 1 |
| skip_unless/valid/Check | 4.69 | 166.80 | 35.54× | 0 / 1 |
| unique/invalid/AllIssues | 39.36 | 407.20 | 10.35× | 0 / 8 |
| unique/invalid/Check | 38.34 | 355.40 | 9.27× | 0 / 7 |
| unique/valid/AllIssues | 35.64 | 251.10 | 7.05× | 0 / 4 |
| unique/valid/Check | 35.17 | 246.80 | 7.02× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.37 | 553.30 | 75.06× | 0 / 14 |
| eqcsfield/invalid/Check | 5.73 | 440.30 | 76.89× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.72 | 197.30 | 29.37× | 0 / 2 |
| eqcsfield/valid/Check | 5.70 | 190.50 | 33.45× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.41 | 325.00 | 43.89× | 0 / 8 |
| eqfield/invalid/Check | 5.62 | 280.70 | 49.95× | 0 / 8 |
| eqfield/valid/AllIssues | 6.74 | 133.70 | 19.85× | 0 / 2 |
| eqfield/valid/Check | 5.67 | 132.20 | 23.33× | 0 / 2 |
| gt/invalid/AllIssues | 63.63 | 975.60 | 15.33× | 1 / 31 |
| gt/invalid/Check | 17.25 | 867.80 | 50.31× | 0 / 28 |
| gt/valid/AllIssues | 26.42 | 119.20 | 4.51× | 0 / 1 |
| gt/valid/Check | 25.34 | 112.70 | 4.45× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.31 | 549.80 | 75.18× | 0 / 14 |
| gtcsfield/invalid/Check | 5.70 | 429.30 | 75.34× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.72 | 292.70 | 43.57× | 0 / 5 |
| gtcsfield/valid/Check | 5.74 | 286.30 | 49.87× | 0 / 5 |
| gte/invalid/AllIssues | 32.20 | 274.60 | 8.53× | 0 / 4 |
| gte/invalid/Check | 31.78 | 231.70 | 7.29× | 0 / 4 |
| gte/valid/AllIssues | 32.15 | 135.40 | 4.21× | 0 / 1 |
| gte/valid/Check | 31.74 | 131.60 | 4.15× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.42 | 555.50 | 74.92× | 0 / 14 |
| gtecsfield/invalid/Check | 5.64 | 430.40 | 76.26× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.69 | 296.30 | 44.28× | 0 / 5 |
| gtecsfield/valid/Check | 5.82 | 291.00 | 50.03× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.56 | 326.50 | 43.20× | 0 / 8 |
| gtefield/invalid/Check | 5.77 | 285.00 | 49.38× | 0 / 8 |
| gtefield/valid/AllIssues | 6.76 | 170.90 | 25.29× | 0 / 4 |
| gtefield/valid/Check | 5.75 | 168.90 | 29.39× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.50 | 324.10 | 43.20× | 0 / 8 |
| gtfield/invalid/Check | 5.77 | 284.80 | 49.34× | 0 / 8 |
| gtfield/valid/AllIssues | 6.80 | 172.90 | 25.44× | 0 / 4 |
| gtfield/valid/Check | 5.74 | 169.80 | 29.59× | 0 / 4 |
| lt/invalid/AllIssues | 32.03 | 266.70 | 8.33× | 0 / 4 |
| lt/invalid/Check | 31.43 | 228.20 | 7.26× | 0 / 4 |
| lt/valid/AllIssues | 32.29 | 134.00 | 4.15× | 0 / 1 |
| lt/valid/Check | 31.88 | 129.40 | 4.06× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.44 | 555.50 | 74.65× | 0 / 14 |
| ltcsfield/invalid/Check | 5.69 | 437.40 | 76.89× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.63 | 295.10 | 44.52× | 0 / 5 |
| ltcsfield/valid/Check | 5.77 | 289.40 | 50.16× | 0 / 5 |
| lte/invalid/AllIssues | 32.05 | 279.50 | 8.72× | 0 / 4 |
| lte/invalid/Check | 31.78 | 233.50 | 7.35× | 0 / 4 |
| lte/valid/AllIssues | 32.21 | 136.00 | 4.22× | 0 / 1 |
| lte/valid/Check | 32.14 | 131.30 | 4.09× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.44 | 559.40 | 75.16× | 0 / 14 |
| ltecsfield/invalid/Check | 5.74 | 445.10 | 77.50× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.82 | 300.20 | 44.00× | 0 / 5 |
| ltecsfield/valid/Check | 5.87 | 297.60 | 50.72× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.57 | 329.30 | 43.53× | 0 / 8 |
| ltefield/invalid/Check | 5.76 | 287.70 | 49.93× | 0 / 8 |
| ltefield/valid/AllIssues | 6.80 | 173.70 | 25.53× | 0 / 4 |
| ltefield/valid/Check | 5.82 | 171.10 | 29.41× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.56 | 326.00 | 43.11× | 0 / 8 |
| ltfield/invalid/Check | 5.78 | 288.10 | 49.83× | 0 / 8 |
| ltfield/valid/AllIssues | 6.79 | 176.20 | 25.96× | 0 / 4 |
| ltfield/valid/Check | 5.84 | 174.80 | 29.95× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.58 | 413.20 | 54.49× | 0 / 8 |
| necsfield/invalid/Check | 5.73 | 328.50 | 57.32× | 0 / 7 |
| necsfield/valid/AllIssues | 6.69 | 300.90 | 44.96× | 0 / 5 |
| necsfield/valid/Check | 5.76 | 296.30 | 51.47× | 0 / 5 |
| nefield/invalid/AllIssues | 7.52 | 280.10 | 37.24× | 0 / 5 |
| nefield/invalid/Check | 5.70 | 233.00 | 40.88× | 0 / 5 |
| nefield/valid/AllIssues | 6.67 | 162.30 | 24.35× | 0 / 4 |
| nefield/valid/Check | 5.67 | 156.20 | 27.54× | 0 / 4 |
| required/invalid/AllIssues | 27.79 | 567.00 | 20.40× | 0 / 13 |
| required/invalid/Check | 26.09 | 460.80 | 17.66× | 0 / 11 |
| required/valid/AllIssues | 13.99 | 145.50 | 10.40× | 0 / 2 |
| required/valid/Check | 13.08 | 137.50 | 10.51× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.49× / — | 3.06× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.65× / 42.31× | 16.90× / 34.92× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.02× / 37.60× | 18.38× / 32.39× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.88× / 13.09× | 7.24× / 13.55× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.69× / 16.79× | 4.77× / 16.11× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.94× / 38.94× | 20.39× / 30.33× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.10× / 5.48× | 6.51× / 5.58× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.76× / 22.75× | 5.72× / 22.07× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.58× / 7.02× | 3.47× / 7.53× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.67× / 41.25× | 7.69× / 32.03× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.80× / 81.23× | 41.13× / 19.01× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.71× / 40.41× | 15.92× / 38.81× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.96× / 31.30× | 7.65× / 26.23× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.89× / 30.72× | 7.57× / 26.34× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.58× / 33.79× | 8.48× / 26.00× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.87× / — | 8.86× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 48.27× / 80.18× | 39.73× / 75.04× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.53× / 77.02× | 36.30× / 72.54× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.22× / 82.44× | 38.72× / 75.96× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.46× / 100.72× | 47.84× / 88.10× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.79× / 78.65× | 40.78× / 71.93× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 52.64× / 95.97× | 43.11× / 86.20× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.98× / 22.52× | 5.84× / 21.23× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.26× / 15.66× | 2.39× / 14.06× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.88× / 229.69× | 8.11× / 16.47× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 11.94× / 35.27× | 10.74× / 28.19× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.18× / 35.30× | 9.08× / 27.98× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.11× / 35.42× | 9.01× / 27.76× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.84× / 44.32× | 18.78× / 37.37× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.63× / 15.79× | 15.79× / 14.38× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.35× / 17.34× | 3.62× / 18.05× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.91× / 7.17× | 1.98× / 7.09× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.26× / 37.37× | 8.37× / 21.46× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.54× / 29.18× | 6.65× / 24.96× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.30× / 31.85× | 7.70× / 26.62× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.61× / 35.49× | 10.26× / 28.98× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.13× / 35.89× | 8.91× / 28.20× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.22× / 35.69× | 9.01× / 27.30× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.90× / 32.33× | 8.66× / 27.49× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.82× / 29.33× | 4.76× / 25.01× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.72× / 35.62× | 8.71× / 28.07× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.29× / — | 9.31× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.03× / 39.54× | 12.68× / 31.60× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.52× / 35.32× | 14.45× / 29.78× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.50× / 44.52× | 6.95× / 34.18× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.38× / — | 4.58× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.02× / 40.27× | 6.76× / 29.86× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.48× / 35.18× | 8.61× / 27.19× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.39× / 41.80× | 18.35× / 33.00× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 14.12× / 35.94× | 10.86× / 28.07× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 45.64× / 81.88× | 37.29× / 76.95× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.30× / 77.04× | 37.31× / 71.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 44.30× / 81.25× | 37.66× / 72.89× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.03× / 111.78× | 43.75× / 97.60× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.04× / 71.48× | 38.21× / 67.37× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 40.96× / 70.52× | 33.50× / 65.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.08× / 72.80× | 34.41× / 69.08× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.44× / 33.35× | 7.92× / 26.93× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.11× / 34.41× | 7.50× / 26.43× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.25× / 36.13× | 17.73× / 31.29× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.72× / 30.26× | 6.67× / 25.14× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.03× / 22.63× | 10.93× / 21.94× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.06× / 23.03× | 10.92× / 21.78× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 92.26 | 6.83× | 0 | False |
| Rules/gt/invalid/AllIssues | 80.44 | 16.47× | 2 | False |
| Times/gt/invalid/AllIssues | 63.63 | 15.33× | 1 | False |
| Maps/required/invalid/AllIssues | 61.49 | 8.92× | 0 | False |
| Maps/gt/invalid/AllIssues | 56.34 | 9.58× | 0 | False |
| Maps/dive/valid/AllIssues | 50.05 | 7.26× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 42.57 | 4.77× | 0 | False |
| Rules/email/valid/AllIssues | 40.16 | 15.92× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 188.20 | 8.88× | 2 | False |
| TestInterfaceErrValidation/invalid/AllIssues | 173.10 | 22.12× | 6 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 157.70 | 6.97× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 123.80 | 6.38× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 104.10 | 23.89× | 3 | False |
| TestKeys/valid/AllIssues | 101.80 | 9.89× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 101.10 | 8.29× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 96.23 | 9.84× | 1 | False |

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
  --current-label 'Paired slice index paths' \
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
