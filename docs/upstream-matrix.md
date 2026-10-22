# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **1897 cases across 72 upstream tag names** from 129 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 454 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 328 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 767 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 348 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**1875 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| Speed work and cleanup | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Field types | 1804 | 376 / 323 / 757 / 348 | 119 | 51 | 21 |
| Fixed arrays | 1825 | 382 / 328 / 767 / 348 | 21 | 11 | 5 |
| Enum rules | 1897 | 454 / 328 / 767 / 348 | 72 | 72 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Cross-struct sibling checks | 181 | 93 | 42 | 88 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| semver | 47 | 47 | 0 | 0 | 1 |
| port | 46 | 23 | 23 | 23 | 1 |
| url | 44 | 44 | 0 | 0 | 1 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| https_url | 42 | 42 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |

## Method

The capture command reads the upstream module from the Go module cache. The manifest and go.sum pin the module version and module checksum. The capture command copies the module to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 32.74 | 941.10 | 28.74× | 1 / 19 |
| dive/valid | 4.13 | 676.90 | 163.70× | 0 / 11 |
| empty | 2.80 | 50.07 | 17.90× | 0 / 0 |
| integer_bounds/high | 3.35 | 527.50 | 157.51× | 0 / 8 |
| integer_bounds/low | 3.29 | 489.00 | 148.54× | 0 / 8 |
| integer_bounds/valid | 2.81 | 149.80 | 53.27× | 0 / 1 |
| length/invalid | 5.50 | 501.60 | 91.13× | 0 / 8 |
| length/valid | 7.49 | 138.00 | 18.42× | 0 / 1 |
| multiple_rules/valid | 6.55 | 243.90 | 37.24× | 0 / 1 |
| nested/invalid | 5.82 | 1368.00 | 235.05× | 0 / 21 |
| nested/nil | 3.91 | 387.50 | 99.00× | 0 / 6 |
| nested/valid | 3.43 | 518.10 | 151.18× | 0 / 8 |
| required_pointers/nil | 5.20 | 1070.00 | 205.65× | 0 / 16 |
| required_pointers/zero | 2.84 | 328.90 | 115.85× | 0 / 6 |
| required_slice/nil | 3.36 | 478.80 | 142.63× | 0 / 8 |
| required_slice/valid | 2.81 | 137.40 | 48.84× | 0 / 1 |
| required_values/invalid | 5.23 | 1155.00 | 220.80× | 0 / 22 |
| required_values/valid | 3.19 | 242.60 | 76.07× | 0 / 3 |
| siblings/invalid | 3.32 | 581.30 | 175.30× | 0 / 11 |
| siblings/valid | 3.19 | 270.40 | 84.87× | 0 / 4 |
| slice_bounds/empty | 3.44 | 510.10 | 148.24× | 0 / 8 |
| slice_bounds/long | 3.42 | 524.20 | 153.14× | 0 / 8 |
| slice_bounds/valid | 2.81 | 177.90 | 63.24× | 0 / 1 |
| string_bounds/empty | 5.59 | 503.80 | 90.16× | 0 / 8 |
| string_bounds/long | 8.67 | 590.20 | 68.05× | 0 / 8 |
| string_bounds/valid | 6.85 | 148.40 | 21.65× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.57 | 759.80 | 79.42× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.35 | 470.70 | 64.05× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 7.88 | 212.70 | 27.01× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 7.04 | 205.80 | 29.22× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 131.20 | 4474.00 | 34.10× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 8.37 | 3072.00 | 366.94× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 51.14 | 1455.00 | 28.45× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.82 | 1003.00 | 128.33× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 9.78 | 604.40 | 61.80× | 0 / 12 |
| TestBoolEqual/invalid/Check | 7.89 | 372.20 | 47.19× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 9.71 | 96.84 | 9.97× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.74 | 101.00 | 14.99× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 11.94 | 675.90 | 56.61× | 0 / 12 |
| TestChangeTag/invalid/Check | 9.55 | 407.30 | 42.64× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 11.11 | 144.10 | 12.97× | 0 / 1 |
| TestChangeTag/valid/Check | 9.49 | 137.10 | 14.45× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 36.93 | 758.70 | 20.54× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 33.52 | 496.60 | 14.82× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 24.63 | 231.40 | 9.40× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 21.53 | 227.60 | 10.57× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 11.93 | 706.00 | 59.18× | 0 / 14 |
| TestContainsValidation/invalid/Check | 10.18 | 490.10 | 48.14× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 11.32 | 217.80 | 19.24× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.10 | 217.50 | 21.53× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 10.90 | 1246.00 | 114.31× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 8.75 | 904.70 | 103.42× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 10.02 | 616.20 | 61.50× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 8.28 | 582.30 | 70.37× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 12.63 | 1308.00 | 103.56× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 10.42 | 972.30 | 93.31× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 11.14 | 638.90 | 57.35× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 9.94 | 615.60 | 61.96× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 10.48 | 2277.00 | 217.27× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.69 | 1379.00 | 179.23× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.77 | 104.30 | 11.90× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 7.55 | 86.45 | 11.45× | 0 / 0 |
| TestDurationType/valid/AllIssues | 9.15 | 165.30 | 18.07× | 0 / 1 |
| TestDurationType/valid/Check | 7.45 | 175.30 | 23.52× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 9.60 | 775.00 | 80.70× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 7.90 | 520.00 | 65.81× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 10.11 | 215.60 | 21.33× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 8.03 | 207.50 | 25.84× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 9.57 | 804.30 | 84.00× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 7.14 | 523.50 | 73.27× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 7.99 | 222.40 | 27.85× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 8.00 | 221.90 | 27.74× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 9.59 | 1143.00 | 119.24× | 0 / 16 |
| TestExcludedIf/invalid/Check | 7.40 | 874.80 | 118.23× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 7.57 | 478.50 | 63.24× | 0 / 5 |
| TestExcludedIf/valid/Check | 7.55 | 474.00 | 62.75× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 9.90 | 1000.00 | 100.99× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 6.53 | 747.00 | 114.38× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 9.15 | 399.80 | 43.67× | 0 / 4 |
| TestExcludedUnless/valid/Check | 8.22 | 386.10 | 46.95× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 13.20 | 6043.00 | 457.80× | 0 / 64 |
| TestExcludedWith/invalid/Check | 7.69 | 5347.00 | 694.96× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 9.09 | 3218.00 | 353.86× | 0 / 30 |
| TestExcludedWith/valid/Check | 7.82 | 3391.00 | 433.47× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 14.46 | 8441.00 | 583.75× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.07 | 7221.00 | 1021.65× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 8.54 | 3701.00 | 433.52× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 6.42 | 3687.00 | 573.94× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 14.78 | 6105.00 | 413.06× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 5.55 | 4950.00 | 892.54× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 7.86 | 3241.00 | 412.50× | 0 / 29 |
| TestExcludedWithout/valid/Check | 5.70 | 3218.00 | 564.86× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 16.23 | 8225.00 | 506.78× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 6.36 | 7526.00 | 1182.96× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.63 | 3266.00 | 339.25× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 6.61 | 3577.00 | 541.15× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 21.91 | 828.90 | 37.83× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 20.03 | 532.70 | 26.60× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 34.19 | 257.30 | 7.53× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 30.63 | 258.30 | 8.43× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 12.83 | 826.30 | 64.40× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 11.51 | 543.80 | 47.25× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 11.66 | 221.80 | 19.02× | 0 / 3 |
| TestExcludesValidation/valid/Check | 9.73 | 222.10 | 22.84× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 10.03 | 667.30 | 66.53× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.66 | 336.00 | 43.85× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 9.65 | 124.10 | 12.87× | 0 / 2 |
| TestExistsValidation/valid/Check | 8.03 | 122.20 | 15.22× | 0 / 2 |
| TestGtField/invalid/AllIssues | 21.14 | 1025.00 | 48.49× | 0 / 16 |
| TestGtField/invalid/Check | 20.72 | 754.80 | 36.43× | 0 / 11 |
| TestGtField/valid/AllIssues | 23.37 | 398.10 | 17.03× | 0 / 4 |
| TestGtField/valid/Check | 20.25 | 398.10 | 19.66× | 0 / 4 |
| TestGteField/invalid/AllIssues | 25.66 | 1095.00 | 42.67× | 0 / 16 |
| TestGteField/invalid/Check | 20.55 | 730.10 | 35.53× | 0 / 11 |
| TestGteField/valid/AllIssues | 22.54 | 401.60 | 17.82× | 0 / 4 |
| TestGteField/valid/Check | 17.44 | 414.40 | 23.76× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 82.65 | 2977.00 | 36.02× | 2 / 46 |
| TestInterfaceErrValidation/invalid/Check | 7.51 | 1991.00 | 264.94× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 8.26 | 237.80 | 28.80× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.21 | 240.90 | 33.41× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 11.11 | 882.60 | 79.44× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 7.92 | 594.20 | 75.03× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.62 | 314.70 | 32.72× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.32 | 326.00 | 39.20× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 10.61 | 815.50 | 76.86× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 7.33 | 475.80 | 64.91× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 8.76 | 140.40 | 16.03× | 0 / 1 |
| TestIsEqValidation/valid/Check | 8.03 | 128.90 | 16.05× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 23.07 | 725.10 | 31.43× | 0 / 12 |
| TestIsGt/invalid/Check | 18.58 | 440.70 | 23.72× | 0 / 7 |
| TestIsGt/valid/AllIssues | 20.42 | 182.40 | 8.93× | 0 / 1 |
| TestIsGt/valid/Check | 18.67 | 176.60 | 9.46× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 27.69 | 731.10 | 26.40× | 0 / 12 |
| TestIsGte/invalid/Check | 23.26 | 499.70 | 21.48× | 0 / 7 |
| TestIsGte/valid/AllIssues | 17.41 | 172.90 | 9.93× | 0 / 1 |
| TestIsGte/valid/Check | 15.27 | 162.30 | 10.63× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 20.39 | 749.60 | 36.76× | 0 / 12 |
| TestIsLt/invalid/Check | 19.04 | 505.90 | 26.57× | 0 / 7 |
| TestIsLt/valid/AllIssues | 19.64 | 177.00 | 9.01× | 0 / 1 |
| TestIsLt/valid/Check | 18.77 | 179.80 | 9.58× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 27.74 | 774.30 | 27.91× | 0 / 12 |
| TestIsLte/invalid/Check | 25.32 | 532.30 | 21.02× | 0 / 7 |
| TestIsLte/valid/AllIssues | 17.03 | 187.50 | 11.01× | 0 / 1 |
| TestIsLte/valid/Check | 16.88 | 185.10 | 10.97× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 11.08 | 929.70 | 83.91× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.71 | 687.60 | 78.91× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 9.70 | 344.60 | 35.53× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 7.94 | 297.30 | 37.43× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.10 | 734.70 | 72.74× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 6.70 | 442.90 | 66.15× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 9.56 | 140.70 | 14.71× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.82 | 136.00 | 17.39× | 0 / 1 |
| TestKeys/invalid/AllIssues | 189.90 | 2795.00 | 14.72× | 1 / 38 |
| TestKeys/invalid/Check | 30.67 | 2848.00 | 92.86× | 0 / 37 |
| TestKeys/valid/AllIssues | 103.80 | 1589.00 | 15.31× | 0 / 22 |
| TestKeys/valid/Check | 112.00 | 1551.00 | 13.85× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 10.16 | 746.00 | 73.43× | 0 / 12 |
| TestLenValidation/invalid/Check | 6.83 | 420.60 | 61.59× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 7.28 | 92.40 | 12.69× | 0 / 1 |
| TestLenValidation/valid/Check | 5.21 | 97.07 | 18.64× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.79 | 361.20 | 62.39× | 0 / 8 |
| TestLookup/valid/Check | 4.85 | 362.00 | 74.69× | 0 / 8 |
| TestLtField/invalid/AllIssues | 23.96 | 989.00 | 41.28× | 0 / 16 |
| TestLtField/invalid/Check | 11.38 | 487.60 | 42.85× | 0 / 11 |
| TestLtField/valid/AllIssues | 21.15 | 417.90 | 19.76× | 0 / 4 |
| TestLtField/valid/Check | 19.66 | 376.00 | 19.13× | 0 / 4 |
| TestLteField/invalid/AllIssues | 25.13 | 1080.00 | 42.98× | 0 / 16 |
| TestLteField/invalid/Check | 14.13 | 778.80 | 55.12× | 0 / 11 |
| TestLteField/valid/AllIssues | 16.80 | 382.50 | 22.77× | 0 / 4 |
| TestLteField/valid/Check | 17.84 | 400.00 | 22.42× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 118.70 | 1843.00 | 15.53× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 41.50 | 1535.00 | 36.99× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 58.62 | 1565.00 | 26.70× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 49.87 | 1417.00 | 28.41× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 45.07 | 550.30 | 12.21× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 44.22 | 553.50 | 12.52× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 95.82 | 891.80 | 9.31× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 41.77 | 851.80 | 20.39× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 45.33 | 559.90 | 12.35× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 45.14 | 513.60 | 11.38× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 12.06 | 172.40 | 14.30× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 12.32 | 171.40 | 13.91× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 134.10 | 1469.00 | 10.95× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 42.07 | 1349.00 | 32.07× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 84.13 | 991.00 | 11.78× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 82.80 | 1121.00 | 13.54× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 53.70 | 922.90 | 17.19× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 39.58 | 704.20 | 17.79× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 44.16 | 515.30 | 11.67× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 43.49 | 498.80 | 11.47× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 102.20 | 1017.00 | 9.95× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 37.70 | 962.10 | 25.52× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 46.87 | 630.40 | 13.45× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 48.86 | 560.50 | 11.47× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 38.54 | 439.40 | 11.40× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 42.21 | 463.40 | 10.98× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 87.96 | 844.20 | 9.60× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 41.34 | 779.30 | 18.85× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 46.13 | 528.70 | 11.46× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 43.85 | 494.10 | 11.27× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 97.95 | 996.00 | 10.17× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 41.60 | 930.90 | 22.38× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 94.05 | 944.80 | 10.05× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 41.54 | 844.50 | 20.33× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 44.13 | 580.50 | 13.15× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 44.03 | 546.80 | 12.42× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 95.45 | 1240.00 | 12.99× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 39.79 | 1152.00 | 28.95× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 86.76 | 867.40 | 10.00× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 37.79 | 833.30 | 22.05× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 131.60 | 1466.00 | 11.14× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 48.85 | 1370.00 | 28.05× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 91.38 | 1029.00 | 11.26× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 40.65 | 786.20 | 19.34× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 10.56 | 713.80 | 67.59× | 0 / 12 |
| TestMaxValidation/invalid/Check | 7.77 | 474.90 | 61.13× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 9.65 | 144.90 | 15.01× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.30 | 140.00 | 19.18× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.97 | 694.10 | 63.27× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 6.99 | 413.40 | 59.13× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 8.92 | 166.40 | 18.66× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 7.51 | 163.70 | 21.80× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.75 | 733.80 | 75.25× | 0 / 12 |
| TestMinValidation/invalid/Check | 7.38 | 408.50 | 55.37× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 8.90 | 148.40 | 16.67× | 0 / 1 |
| TestMinValidation/valid/Check | 8.04 | 137.70 | 17.12× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 55.23 | 1828.00 | 33.10× | 1 / 27 |
| TestNameNamespace/invalid/Check | 8.08 | 1142.00 | 141.37× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 10.48 | 768.70 | 73.35× | 0 / 12 |
| TestNameNamespace/valid/Check | 8.25 | 753.10 | 91.25× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 10.01 | 855.70 | 85.48× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 7.65 | 623.00 | 81.40× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 8.93 | 442.70 | 49.59× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 7.76 | 427.90 | 55.11× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 9.53 | 625.50 | 65.61× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 7.02 | 351.30 | 50.03× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 9.85 | 182.60 | 18.55× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 8.04 | 187.10 | 23.28× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 13.17 | 999.60 | 75.90× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.34 | 617.70 | 54.47× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 27.72 | 235.30 | 8.49× | 0 / 1 |
| TestOmitZero/valid/Check | 26.51 | 245.50 | 9.26× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 10.77 | 521.80 | 48.45× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 8.12 | 429.20 | 52.86× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 8.79 | 104.90 | 11.94× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 7.64 | 106.00 | 13.87× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 9.74 | 778.90 | 79.97× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 7.83 | 488.50 | 62.35× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 8.87 | 153.20 | 17.27× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 7.61 | 152.90 | 20.10× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 10.17 | 695.60 | 68.40× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.19 | 545.40 | 75.89× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 8.54 | 83.02 | 9.72× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 7.34 | 74.40 | 10.14× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 9.51 | 193.00 | 20.30× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 6.79 | 187.80 | 27.67× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 11.11 | 4428.00 | 398.56× | 0 / 31 |
| TestRequiredIf/valid/Check | 10.75 | 4154.00 | 386.42× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 10.04 | 1270.00 | 126.49× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.56 | 953.30 | 126.13× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 10.34 | 1284.00 | 124.18× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 8.83 | 955.60 | 108.20× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 9.64 | 729.10 | 75.60× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 7.84 | 683.30 | 87.13× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 9.69 | 886.50 | 91.48× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.81 | 773.10 | 99.00× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 10.45 | 464.20 | 44.42× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 8.32 | 496.80 | 59.70× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 10.37 | 1112.00 | 107.23× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 6.82 | 902.70 | 132.44× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 9.17 | 632.20 | 68.92× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 8.57 | 600.30 | 70.05× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 10.80 | 662.30 | 61.32× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 6.99 | 395.50 | 56.61× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 9.32 | 106.80 | 11.46× | 0 / 1 |
| TestRequiredPtr/valid/Check | 7.68 | 109.10 | 14.20× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 10.56 | 1339.00 | 126.80× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.27 | 972.60 | 133.73× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 9.93 | 1767.00 | 178.02× | 0 / 14 |
| TestRequiredUnless/valid/Check | 8.43 | 1852.00 | 219.72× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 11.16 | 3496.00 | 313.26× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 9.18 | 3628.00 | 395.08× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 12.75 | 3211.00 | 251.84× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 9.57 | 2940.00 | 307.31× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.78 | 1219.00 | 103.48× | 0 / 11 |
| TestRequiredWithout/valid/Check | 10.30 | 1221.00 | 118.54× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 8.55 | 475.20 | 55.59× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 7.03 | 475.70 | 67.68× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 8.94 | 497.50 | 55.65× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 7.21 | 482.40 | 66.93× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.19 | 1052.00 | 114.48× | 0 / 15 |
| TestSkipUnless/invalid/Check | 8.20 | 864.40 | 105.44× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 9.17 | 4343.00 | 473.82× | 0 / 33 |
| TestSkipUnless/valid/Check | 8.59 | 4547.00 | 529.46× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 9.56 | 727.80 | 76.09× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 7.50 | 538.50 | 71.84× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 7.44 | 206.10 | 27.71× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 6.28 | 196.30 | 31.28× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.19 | 721.30 | 70.79× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 6.43 | 494.10 | 76.82× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 9.49 | 203.80 | 21.48× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.29 | 194.70 | 26.70× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 15.06 | 4098.00 | 272.11× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 7.49 | 2327.00 | 310.76× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.50 | 577.90 | 60.86× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 7.60 | 563.70 | 74.16× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 17.40 | 5492.00 | 315.63× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 6.63 | 3166.00 | 477.17× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 9.16 | 738.10 | 80.60× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 7.20 | 717.50 | 99.61× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 13.76 | 4025.00 | 292.51× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 6.40 | 2348.00 | 366.82× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 8.63 | 554.10 | 64.18× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 6.93 | 600.60 | 86.60× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 13.91 | 3715.00 | 267.07× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 5.95 | 2185.00 | 366.98× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 10.53 | 443.60 | 42.13× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 7.39 | 429.90 | 58.17× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 207.00 | 2103.00 | 10.16× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 78.70 | 1898.00 | 24.12× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 101.70 | 1554.00 | 15.28× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 98.18 | 1633.00 | 16.63× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 9.84 | 697.80 | 70.93× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.75 | 416.90 | 53.76× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 12.24 | 741.40 | 60.57× | 0 / 12 |
| TestTranslations/invalid/Check | 10.55 | 429.90 | 40.75× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 11.51 | 924.40 | 80.31× | 0 / 12 |
| TestValuerInterface/invalid/Check | 8.52 | 513.10 | 60.24× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 8.88 | 317.60 | 35.76× | 0 / 3 |
| TestValuerInterface/valid/Check | 8.17 | 323.50 | 39.59× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 11.01 | 344.90 | 31.33× | 0 / 3 |
| eq/invalid/Check | 9.06 | 319.40 | 35.25× | 0 / 3 |
| eq/valid/AllIssues | 8.64 | 79.31 | 9.18× | 0 / 0 |
| eq/valid/Check | 8.30 | 74.30 | 8.96× | 0 / 0 |
| eqfield/invalid/AllIssues | 10.01 | 326.60 | 32.63× | 0 / 3 |
| eqfield/invalid/Check | 7.42 | 273.50 | 36.84× | 0 / 3 |
| eqfield/valid/AllIssues | 9.68 | 74.85 | 7.73× | 0 / 0 |
| eqfield/valid/Check | 7.65 | 73.39 | 9.59× | 0 / 0 |
| gt/invalid/AllIssues | 10.47 | 356.60 | 34.06× | 0 / 3 |
| gt/invalid/Check | 7.88 | 288.10 | 36.57× | 0 / 3 |
| gt/valid/AllIssues | 10.08 | 104.20 | 10.34× | 0 / 0 |
| gt/valid/Check | 8.25 | 73.41 | 8.90× | 0 / 0 |
| gte/invalid/AllIssues | 11.81 | 336.80 | 28.52× | 0 / 3 |
| gte/invalid/Check | 8.69 | 329.60 | 37.92× | 0 / 3 |
| gte/valid/AllIssues | 8.77 | 105.90 | 12.07× | 0 / 0 |
| gte/valid/Check | 9.55 | 103.30 | 10.81× | 0 / 0 |
| gtefield/invalid/AllIssues | 10.78 | 337.00 | 31.26× | 0 / 3 |
| gtefield/invalid/Check | 7.96 | 294.60 | 37.03× | 0 / 3 |
| gtefield/valid/AllIssues | 9.86 | 82.63 | 8.38× | 0 / 0 |
| gtefield/valid/Check | 7.90 | 71.03 | 8.99× | 0 / 0 |
| gtfield/invalid/AllIssues | 11.24 | 351.80 | 31.30× | 0 / 3 |
| gtfield/invalid/Check | 8.23 | 301.20 | 36.58× | 0 / 3 |
| gtfield/valid/AllIssues | 9.26 | 75.59 | 8.17× | 0 / 0 |
| gtfield/valid/Check | 7.66 | 71.10 | 9.28× | 0 / 0 |
| len/invalid/AllIssues | 10.98 | 357.80 | 32.59× | 0 / 3 |
| len/invalid/Check | 7.28 | 300.10 | 41.25× | 0 / 3 |
| len/valid/AllIssues | 9.06 | 76.22 | 8.41× | 0 / 0 |
| len/valid/Check | 8.06 | 80.76 | 10.02× | 0 / 0 |
| lt/invalid/AllIssues | 9.59 | 339.30 | 35.37× | 0 / 3 |
| lt/invalid/Check | 8.11 | 314.00 | 38.74× | 0 / 3 |
| lt/valid/AllIssues | 9.15 | 78.02 | 8.53× | 0 / 0 |
| lt/valid/Check | 7.15 | 88.24 | 12.34× | 0 / 0 |
| lte/invalid/AllIssues | 9.85 | 351.90 | 35.74× | 0 / 3 |
| lte/invalid/Check | 6.44 | 297.20 | 46.12× | 0 / 3 |
| lte/valid/AllIssues | 7.85 | 91.58 | 11.67× | 0 / 0 |
| lte/valid/Check | 7.63 | 85.60 | 11.21× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.09 | 347.80 | 34.47× | 0 / 3 |
| ltefield/invalid/Check | 7.60 | 313.90 | 41.32× | 0 / 3 |
| ltefield/valid/AllIssues | 8.18 | 73.65 | 9.00× | 0 / 0 |
| ltefield/valid/Check | 7.00 | 72.37 | 10.34× | 0 / 0 |
| ltfield/invalid/AllIssues | 9.66 | 329.30 | 34.10× | 0 / 3 |
| ltfield/invalid/Check | 7.59 | 309.60 | 40.78× | 0 / 3 |
| ltfield/valid/AllIssues | 8.59 | 70.34 | 8.19× | 0 / 0 |
| ltfield/valid/Check | 7.35 | 65.33 | 8.89× | 0 / 0 |
| max/invalid/AllIssues | 9.94 | 344.20 | 34.64× | 0 / 3 |
| max/invalid/Check | 6.43 | 334.10 | 51.98× | 0 / 3 |
| max/valid/AllIssues | 7.68 | 84.90 | 11.05× | 0 / 0 |
| max/valid/Check | 6.64 | 91.79 | 13.83× | 0 / 0 |
| min/invalid/AllIssues | 10.02 | 348.40 | 34.77× | 0 / 3 |
| min/invalid/Check | 6.52 | 325.10 | 49.85× | 0 / 3 |
| min/valid/AllIssues | 8.95 | 96.05 | 10.74× | 0 / 0 |
| min/valid/Check | 7.30 | 80.30 | 11.00× | 0 / 0 |
| ne/invalid/AllIssues | 10.79 | 346.70 | 32.13× | 0 / 3 |
| ne/invalid/Check | 7.14 | 319.30 | 44.73× | 0 / 3 |
| ne/valid/AllIssues | 8.04 | 80.28 | 9.98× | 0 / 0 |
| ne/valid/Check | 7.66 | 78.09 | 10.20× | 0 / 0 |
| nefield/invalid/AllIssues | 10.57 | 335.90 | 31.78× | 0 / 3 |
| nefield/invalid/Check | 6.80 | 305.80 | 44.94× | 0 / 3 |
| nefield/valid/AllIssues | 9.71 | 78.19 | 8.06× | 0 / 0 |
| nefield/valid/Check | 7.56 | 72.57 | 9.60× | 0 / 0 |
| omitempty/valid/AllIssues | 8.59 | 64.90 | 7.56× | 0 / 0 |
| omitempty/valid/Check | 8.04 | 62.75 | 7.80× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 11.13 | 935.90 | 84.09× | 0 / 12 |
| excluded_if/invalid/Check | 7.89 | 717.30 | 90.89× | 0 / 9 |
| excluded_if/valid/AllIssues | 8.49 | 389.00 | 45.82× | 0 / 3 |
| excluded_if/valid/Check | 7.62 | 382.60 | 50.20× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 10.80 | 906.00 | 83.89× | 0 / 12 |
| excluded_unless/invalid/Check | 7.14 | 665.20 | 93.13× | 0 / 9 |
| excluded_unless/valid/AllIssues | 8.22 | 312.30 | 37.98× | 0 / 3 |
| excluded_unless/valid/Check | 7.20 | 348.10 | 48.38× | 0 / 3 |
| excluded_with/invalid/AllIssues | 9.99 | 877.20 | 87.83× | 0 / 12 |
| excluded_with/invalid/Check | 7.13 | 636.50 | 89.22× | 0 / 9 |
| excluded_with/valid/AllIssues | 8.37 | 339.20 | 40.54× | 0 / 3 |
| excluded_with/valid/Check | 6.58 | 371.30 | 56.44× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 10.10 | 938.10 | 92.88× | 0 / 14 |
| excluded_with_all/invalid/Check | 7.12 | 797.10 | 111.91× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 8.58 | 434.60 | 50.65× | 0 / 4 |
| excluded_with_all/valid/Check | 6.93 | 423.40 | 61.05× | 0 / 4 |
| excluded_without/invalid/AllIssues | 9.18 | 820.00 | 89.35× | 0 / 12 |
| excluded_without/invalid/Check | 7.02 | 661.90 | 94.34× | 0 / 9 |
| excluded_without/valid/AllIssues | 8.31 | 378.20 | 45.48× | 0 / 3 |
| excluded_without/valid/Check | 6.56 | 358.60 | 54.63× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 9.10 | 950.40 | 104.41× | 0 / 13 |
| excluded_without_all/invalid/Check | 6.86 | 810.00 | 118.11× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 8.09 | 396.10 | 48.95× | 0 / 3 |
| excluded_without_all/valid/Check | 7.94 | 391.80 | 49.33× | 0 / 3 |
| required_if/invalid/AllIssues | 9.04 | 824.00 | 91.11× | 0 / 12 |
| required_if/invalid/Check | 6.84 | 580.20 | 84.77× | 0 / 9 |
| required_if/valid/AllIssues | 9.29 | 364.30 | 39.21× | 0 / 2 |
| required_if/valid/Check | 5.95 | 355.00 | 59.62× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.16 | 865.80 | 85.22× | 0 / 12 |
| required_unless/invalid/Check | 8.04 | 621.80 | 77.31× | 0 / 9 |
| required_unless/valid/AllIssues | 8.57 | 323.90 | 37.77× | 0 / 3 |
| required_unless/valid/Check | 6.78 | 316.40 | 46.68× | 0 / 3 |
| required_with/invalid/AllIssues | 9.62 | 831.60 | 86.47× | 0 / 12 |
| required_with/invalid/Check | 8.00 | 631.40 | 78.90× | 0 / 9 |
| required_with/valid/AllIssues | 8.68 | 334.10 | 38.51× | 0 / 3 |
| required_with/valid/Check | 6.71 | 328.70 | 48.97× | 0 / 3 |
| required_with_all/invalid/AllIssues | 10.27 | 1129.00 | 109.93× | 0 / 15 |
| required_with_all/invalid/Check | 7.27 | 965.30 | 132.71× | 0 / 12 |
| required_with_all/valid/AllIssues | 8.91 | 389.70 | 43.76× | 0 / 3 |
| required_with_all/valid/Check | 7.60 | 391.70 | 51.53× | 0 / 3 |
| required_without/invalid/AllIssues | 10.80 | 794.00 | 73.52× | 0 / 11 |
| required_without/invalid/Check | 7.86 | 627.20 | 79.80× | 0 / 8 |
| required_without/valid/AllIssues | 10.37 | 372.60 | 35.93× | 0 / 3 |
| required_without/valid/Check | 8.47 | 355.00 | 41.90× | 0 / 3 |
| required_without_all/invalid/AllIssues | 10.44 | 734.50 | 70.35× | 0 / 12 |
| required_without_all/invalid/Check | 7.28 | 609.00 | 83.62× | 0 / 9 |
| required_without_all/valid/AllIssues | 8.23 | 312.10 | 37.94× | 0 / 4 |
| required_without_all/valid/Check | 7.76 | 338.40 | 43.58× | 0 / 4 |
| skip_unless/invalid/AllIssues | 10.45 | 747.60 | 71.54× | 0 / 11 |
| skip_unless/invalid/Check | 7.44 | 570.70 | 76.68× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.77 | 320.70 | 32.81× | 0 / 2 |
| skip_unless/valid/Check | 7.74 | 304.50 | 39.34× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 117.00 | 1249.00 | 10.68× | 0 / 14 |
| dive/invalid/Check | 49.11 | 979.60 | 19.95× | 0 / 13 |
| dive/valid/AllIssues | 52.98 | 641.60 | 12.11× | 0 / 7 |
| dive/valid/Check | 54.44 | 579.70 | 10.65× | 0 / 7 |
| excluded_with/invalid/AllIssues | 10.95 | 652.30 | 59.57× | 0 / 8 |
| excluded_with/invalid/Check | 7.45 | 532.50 | 71.44× | 0 / 7 |
| excluded_with/valid/AllIssues | 9.27 | 298.70 | 32.23× | 0 / 2 |
| excluded_with/valid/Check | 8.47 | 271.60 | 32.08× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 9.51 | 880.20 | 92.60× | 0 / 10 |
| excluded_with_all/invalid/Check | 8.07 | 786.30 | 97.45× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 9.19 | 365.20 | 39.73× | 0 / 3 |
| excluded_with_all/valid/Check | 7.86 | 358.30 | 45.59× | 0 / 3 |
| excluded_without/invalid/AllIssues | 10.37 | 593.50 | 57.23× | 0 / 8 |
| excluded_without/invalid/Check | 7.15 | 469.50 | 65.64× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.05 | 259.00 | 28.61× | 0 / 2 |
| excluded_without/valid/Check | 7.58 | 254.50 | 33.60× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 10.58 | 775.10 | 73.26× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.16 | 696.00 | 97.17× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 9.31 | 283.30 | 30.44× | 0 / 2 |
| excluded_without_all/valid/Check | 7.31 | 301.70 | 41.29× | 0 / 2 |
| gt/invalid/AllIssues | 65.35 | 958.10 | 14.66× | 0 / 12 |
| gt/invalid/Check | 26.29 | 827.50 | 31.48× | 0 / 11 |
| gt/valid/AllIssues | 21.28 | 258.30 | 12.14× | 0 / 2 |
| gt/valid/Check | 19.31 | 250.00 | 12.95× | 0 / 2 |
| gte/invalid/AllIssues | 9.68 | 383.60 | 39.65× | 0 / 4 |
| gte/invalid/Check | 7.29 | 293.80 | 40.29× | 0 / 3 |
| gte/valid/AllIssues | 9.35 | 64.96 | 6.95× | 0 / 0 |
| gte/valid/Check | 8.02 | 65.59 | 8.18× | 0 / 0 |
| len/invalid/AllIssues | 42.47 | 749.50 | 17.65× | 0 / 9 |
| len/invalid/Check | 19.80 | 708.10 | 35.76× | 0 / 8 |
| len/valid/AllIssues | 9.41 | 79.13 | 8.41× | 0 / 0 |
| len/valid/Check | 6.97 | 66.19 | 9.49× | 0 / 0 |
| lt/invalid/AllIssues | 9.23 | 378.00 | 40.94× | 0 / 4 |
| lt/invalid/Check | 7.94 | 314.30 | 39.58× | 0 / 3 |
| lte/invalid/AllIssues | 8.45 | 339.00 | 40.10× | 0 / 4 |
| lte/invalid/Check | 6.72 | 282.10 | 41.95× | 0 / 3 |
| min/invalid/AllIssues | 10.12 | 362.10 | 35.78× | 0 / 4 |
| min/invalid/Check | 7.30 | 269.60 | 36.94× | 0 / 3 |
| min/valid/AllIssues | 9.12 | 70.82 | 7.77× | 0 / 0 |
| min/valid/Check | 6.93 | 64.58 | 9.32× | 0 / 0 |
| omitempty/invalid/AllIssues | 11.23 | 400.20 | 35.64× | 0 / 4 |
| omitempty/invalid/Check | 7.09 | 301.40 | 42.48× | 0 / 3 |
| omitempty/valid/AllIssues | 8.05 | 69.60 | 8.64× | 0 / 0 |
| omitempty/valid/Check | 7.88 | 58.66 | 7.45× | 0 / 0 |
| omitzero/invalid/AllIssues | 10.18 | 386.60 | 37.98× | 0 / 4 |
| omitzero/invalid/Check | 6.58 | 300.30 | 45.65× | 0 / 3 |
| omitzero/valid/AllIssues | 8.72 | 59.94 | 6.88× | 0 / 0 |
| omitzero/valid/Check | 8.48 | 66.56 | 7.85× | 0 / 0 |
| required/invalid/AllIssues | 76.87 | 920.20 | 11.97× | 0 / 12 |
| required/invalid/Check | 29.88 | 876.30 | 29.33× | 0 / 11 |
| required/valid/AllIssues | 8.35 | 60.45 | 7.24× | 0 / 0 |
| required/valid/Check | 6.33 | 53.49 | 8.45× | 0 / 0 |
| required_if/invalid/AllIssues | 9.86 | 722.50 | 73.28× | 0 / 8 |
| required_if/invalid/Check | 6.82 | 606.50 | 88.96× | 0 / 7 |
| required_if/valid/AllIssues | 9.71 | 304.60 | 31.38× | 0 / 2 |
| required_if/valid/Check | 7.42 | 315.80 | 42.57× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.45 | 590.80 | 56.54× | 0 / 7 |
| required_unless/invalid/Check | 6.95 | 501.70 | 72.22× | 0 / 6 |
| required_unless/valid/AllIssues | 10.14 | 261.80 | 25.82× | 0 / 2 |
| required_unless/valid/Check | 6.27 | 257.60 | 41.11× | 0 / 2 |
| required_with/invalid/AllIssues | 9.38 | 650.00 | 69.28× | 0 / 9 |
| required_with/invalid/Check | 7.85 | 569.60 | 72.52× | 0 / 8 |
| required_with/valid/AllIssues | 9.58 | 285.20 | 29.78× | 0 / 2 |
| required_with/valid/Check | 7.33 | 273.80 | 37.35× | 0 / 2 |
| required_with_all/invalid/AllIssues | 10.39 | 717.10 | 69.02× | 0 / 9 |
| required_with_all/invalid/Check | 7.10 | 645.00 | 90.81× | 0 / 8 |
| required_with_all/valid/AllIssues | 9.72 | 295.10 | 30.37× | 0 / 2 |
| required_with_all/valid/Check | 7.73 | 280.50 | 36.30× | 0 / 2 |
| required_without/valid/AllIssues | 9.55 | 251.80 | 26.36× | 0 / 2 |
| required_without/valid/Check | 7.80 | 261.70 | 33.55× | 0 / 2 |
| required_without_all/valid/AllIssues | 8.72 | 286.00 | 32.81× | 0 / 2 |
| required_without_all/valid/Check | 8.92 | 290.70 | 32.59× | 0 / 2 |
| skip_unless/invalid/AllIssues | 8.39 | 709.10 | 84.52× | 0 / 9 |
| skip_unless/invalid/Check | 6.00 | 553.50 | 92.28× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.53 | 254.70 | 29.86× | 0 / 1 |
| skip_unless/valid/Check | 7.62 | 255.20 | 33.49× | 0 / 1 |
| unique/invalid/AllIssues | 57.19 | 759.60 | 13.28× | 0 / 8 |
| unique/invalid/Check | 53.51 | 598.60 | 11.19× | 0 / 7 |
| unique/valid/AllIssues | 54.04 | 400.30 | 7.41× | 0 / 4 |
| unique/valid/Check | 51.56 | 389.50 | 7.55× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 10.96 | 917.50 | 83.71× | 0 / 14 |
| eqcsfield/invalid/Check | 9.13 | 738.10 | 80.88× | 0 / 11 |
| eqcsfield/valid/AllIssues | 10.97 | 300.20 | 27.37× | 0 / 2 |
| eqcsfield/valid/Check | 9.42 | 289.20 | 30.71× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.43 | 586.00 | 51.27× | 0 / 8 |
| eqfield/invalid/Check | 9.00 | 470.60 | 52.31× | 0 / 8 |
| eqfield/valid/AllIssues | 11.14 | 235.40 | 21.13× | 0 / 2 |
| eqfield/valid/Check | 9.34 | 227.20 | 24.32× | 0 / 2 |
| gt/invalid/AllIssues | 88.87 | 1893.00 | 21.30× | 1 / 31 |
| gt/invalid/Check | 26.65 | 1574.00 | 59.06× | 0 / 28 |
| gt/valid/AllIssues | 37.90 | 189.30 | 4.99× | 0 / 1 |
| gt/valid/Check | 36.17 | 175.40 | 4.85× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.42 | 966.10 | 84.60× | 0 / 14 |
| gtcsfield/invalid/Check | 8.70 | 757.30 | 87.03× | 0 / 11 |
| gtcsfield/valid/AllIssues | 9.95 | 496.20 | 49.87× | 0 / 5 |
| gtcsfield/valid/Check | 9.38 | 466.60 | 49.74× | 0 / 5 |
| gte/invalid/AllIssues | 47.60 | 504.80 | 10.61× | 0 / 4 |
| gte/invalid/Check | 42.61 | 419.30 | 9.84× | 0 / 4 |
| gte/valid/AllIssues | 46.79 | 207.20 | 4.43× | 0 / 1 |
| gte/valid/Check | 50.21 | 198.30 | 3.95× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 11.21 | 959.90 | 85.63× | 0 / 14 |
| gtecsfield/invalid/Check | 8.72 | 812.40 | 93.20× | 0 / 11 |
| gtecsfield/valid/AllIssues | 11.81 | 481.10 | 40.74× | 0 / 5 |
| gtecsfield/valid/Check | 10.06 | 487.70 | 48.48× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.69 | 600.60 | 47.33× | 0 / 8 |
| gtefield/invalid/Check | 9.20 | 498.00 | 54.14× | 0 / 8 |
| gtefield/valid/AllIssues | 11.83 | 302.00 | 25.53× | 0 / 4 |
| gtefield/valid/Check | 10.06 | 307.50 | 30.57× | 0 / 4 |
| gtfield/invalid/AllIssues | 12.37 | 576.70 | 46.62× | 0 / 8 |
| gtfield/invalid/Check | 9.94 | 591.10 | 59.49× | 0 / 8 |
| gtfield/valid/AllIssues | 10.82 | 297.70 | 27.51× | 0 / 4 |
| gtfield/valid/Check | 9.51 | 305.40 | 32.10× | 0 / 4 |
| lt/invalid/AllIssues | 41.35 | 507.40 | 12.27× | 0 / 4 |
| lt/invalid/Check | 45.37 | 409.10 | 9.02× | 0 / 4 |
| lt/valid/AllIssues | 44.99 | 218.40 | 4.85× | 0 / 1 |
| lt/valid/Check | 43.66 | 222.60 | 5.10× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 10.65 | 1001.00 | 93.99× | 0 / 14 |
| ltcsfield/invalid/Check | 9.61 | 841.30 | 87.51× | 0 / 11 |
| ltcsfield/valid/AllIssues | 10.94 | 500.40 | 45.74× | 0 / 5 |
| ltcsfield/valid/Check | 9.52 | 470.80 | 49.45× | 0 / 5 |
| lte/invalid/AllIssues | 43.67 | 484.10 | 11.09× | 0 / 4 |
| lte/invalid/Check | 52.67 | 443.30 | 8.42× | 0 / 4 |
| lte/valid/AllIssues | 45.43 | 221.20 | 4.87× | 0 / 1 |
| lte/valid/Check | 50.49 | 212.90 | 4.22× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 12.75 | 977.80 | 76.69× | 0 / 14 |
| ltecsfield/invalid/Check | 9.35 | 773.10 | 82.65× | 0 / 11 |
| ltecsfield/valid/AllIssues | 10.19 | 513.80 | 50.42× | 0 / 5 |
| ltecsfield/valid/Check | 10.16 | 475.50 | 46.80× | 0 / 5 |
| ltefield/invalid/AllIssues | 10.31 | 595.40 | 57.75× | 0 / 8 |
| ltefield/invalid/Check | 9.14 | 516.80 | 56.52× | 0 / 8 |
| ltefield/valid/AllIssues | 10.49 | 284.10 | 27.08× | 0 / 4 |
| ltefield/valid/Check | 9.49 | 283.40 | 29.87× | 0 / 4 |
| ltfield/invalid/AllIssues | 9.67 | 647.20 | 66.90× | 0 / 8 |
| ltfield/invalid/Check | 9.67 | 518.60 | 53.62× | 0 / 8 |
| ltfield/valid/AllIssues | 9.44 | 296.00 | 31.36× | 0 / 4 |
| ltfield/valid/Check | 8.27 | 266.50 | 32.23× | 0 / 4 |
| necsfield/invalid/AllIssues | 9.98 | 700.30 | 70.19× | 0 / 8 |
| necsfield/invalid/Check | 7.35 | 529.90 | 72.11× | 0 / 7 |
| necsfield/valid/AllIssues | 8.86 | 440.00 | 49.67× | 0 / 5 |
| necsfield/valid/Check | 7.87 | 432.60 | 54.99× | 0 / 5 |
| nefield/invalid/AllIssues | 11.59 | 509.20 | 43.93× | 0 / 5 |
| nefield/invalid/Check | 9.16 | 391.00 | 42.67× | 0 / 5 |
| nefield/valid/AllIssues | 10.53 | 270.00 | 25.64× | 0 / 4 |
| nefield/valid/Check | 9.48 | 270.40 | 28.54× | 0 / 4 |
| required/invalid/AllIssues | 40.69 | 1021.00 | 25.09× | 0 / 13 |
| required/invalid/Check | 37.87 | 838.60 | 22.14× | 0 / 11 |
| required/valid/AllIssues | 23.09 | 241.50 | 10.46× | 0 / 2 |
| required/valid/Check | 20.62 | 238.60 | 11.57× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.17× / — | 2.95× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 16.18× / 41.87× | 17.48× / 36.76× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.74× / 37.02× | 17.57× / 34.50× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.63× / 13.82× | 6.65× / 14.49× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.00× / 18.83× | 4.61× / 17.79× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 22.07× / 46.07× | 19.40× / 35.82× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.71× / 4.88× | 6.79× / 5.12× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 4.72× / 24.92× | 5.58× / 22.00× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.64× / 8.45× | 3.35× / 10.72× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.22× / 41.81× | 6.74× / 37.33× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 58.99× / 90.71× | 44.34× / 20.65× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 16.30× / 45.58× | 16.77× / 43.71× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.02× / 34.96× | 7.05× / 34.22× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.53× / 36.74× | 8.34× / 28.24× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 7.51× / 43.33× | 8.05× / 34.14× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 9.65× / — | 8.66× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 50.20× / 90.89× | 45.82× / 84.09× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 48.38× / 93.13× | 37.98× / 83.89× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 56.44× / 89.22× | 40.54× / 87.83× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 61.05× / 111.91× | 50.65× / 92.88× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 54.63× / 94.34× | 45.48× / 89.35× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 49.33× / 118.11× | 48.95× / 104.41× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.74× / 27.99× | 6.20× / 24.17× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.15× / 18.39× | 2.75× / 18.11× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 75 / 21 | 0 | 8.82× / 216.54× | 7.79× / 22.42× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 11.06× / 48.85× | 11.66× / 36.33× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 10.14× / 39.21× | 8.67× / 31.23× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 9.47× / 38.36× | 7.95× / 30.81× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 18.82× / 51.35× | 18.24× / 42.08× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 17.06× / 16.17× | 16.05× / 14.38× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.85× / 20.81× | 3.83× / 19.80× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.86× / 7.61× | 1.97× / 6.59× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 40 / 12 | 2 | 8.85× / 42.60× | 8.22× / 26.67× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.61× / 34.25× | 5.75× / 25.35× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.96× / 32.87× | 7.40× / 30.23× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 9.73× / 36.98× | 8.25× / 30.35× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 9.57× / 42.55× | 7.69× / 31.05× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 8.83× / 38.83× | 8.70× / 33.07× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 50 / 0 | 0 | 10.93× / 36.60× | 8.15× / 31.54× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.67× / 35.04× | 5.53× / 26.25× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 14 / 1 | 0 | 8.68× / 41.24× | 8.68× / 32.84× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 9.66× / — | 8.43× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 11.40× / 42.42× | 8.45× / 36.44× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 7.23× / 27.77× | 7.11× / 29.90× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.38× / 45.73× | 13.09× / 38.52× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 13.58× / 37.12× | 15.12× / 31.34× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 7.12× / 50.09× | 7.13× / 42.01× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.39× / — | 5.00× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.96× / 43.62× | 6.85× / 32.81× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 9.04× / 37.12× | 8.87× / 31.71× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 6.56× / 27.36× | 7.08× / 27.36× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 16.91× / 55.38× | 19.35× / 35.09× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 238 / 95 | 2 | 13.85× / 37.45× | 11.07× / 27.56× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 59.62× / 84.77× | 39.21× / 91.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 46.68× / 77.31× | 37.77× / 85.22× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 48.97× / 78.90× | 38.51× / 86.47× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 51.53× / 132.71× | 43.76× / 109.93× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 41.90× / 79.80× | 35.93× / 73.52× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 43.58× / 83.62× | 37.94× / 70.35× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 39.34× / 76.68× | 32.81× / 71.54× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.45× / 27.17× | 7.90× / 27.34× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.66× / 40.84× | 7.80× / 30.99× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 23 / 46 | 0 | 12.75× / 34.74× | 15.58× / 31.85× | Supported scalar slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.04× / 32.16× | 6.12× / 28.76× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.59× / 23.88× | 10.81× / 23.08× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.52× / 24.69× | 11.10× / 23.36× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 117.00 | 10.68× | 0 | False |
| Rules/gt/invalid/AllIssues | 97.03 | 22.42× | 2 | False |
| Times/gt/invalid/AllIssues | 88.87 | 21.30× | 1 | False |
| Maps/required/invalid/AllIssues | 76.87 | 11.97× | 0 | False |
| Rules/boolean/invalid/AllIssues | 71.37 | 5.12× | 2 | False |
| Maps/gt/invalid/AllIssues | 65.35 | 14.66× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 64.89 | 4.61× | 0 | False |
| Maps/unique/invalid/AllIssues | 57.19 | 13.28× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 207.00 | 10.16× | 1 | False |
| TestKeys/invalid/AllIssues | 189.90 | 14.72× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 134.10 | 10.95× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 131.60 | 11.14× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 131.20 | 34.10× | 3 | False |
| TestMapDiveValidation/invalid/AllIssues | 118.70 | 15.53× | 1 | False |
| TestKeys/valid/AllIssues | 103.80 | 15.31× | 0 | False |
| TestMapPointerStructFallback/invalid/AllIssues | 102.20 | 9.95× | 1 | False |

## Reproduce

Run correctness first in benchmarks/validator:

```sh
# After changing the source pin or recorder:
go run ./cmd/upstream-capture
# Normal deterministic generation:
go generate ./...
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
  --milestone 'Field types' /tmp/upstream-cases-field.json \
  --milestone 'Fixed arrays' /tmp/upstream-cases-arrays.json \
  --history docs/upstream-matrix.md \
  --current-label 'Enum rules' \
  --date 2026-10-22
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass --milestone LABEL REPORT for each saved case report to compare feature progress. Pass --history with the previous matrix to keep progress rows for stages without saved reports. The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 9 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 20 |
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
| TestIsNeFieldValidation | 9 | 6 | 5 | 1 | 10 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 9 | 6 | 5 | 1 | 11 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsEqIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 12 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 12 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 7 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 11 |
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
| TestStructOnlyValidation | 0 | 0 | 2 | 8 | 18 |
| TestGtField | 12 | 12 | 14 | 24 | 18 |
| TestLtField | 11 | 12 | 14 | 24 | 16 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 11 | 12 | 14 | 24 | 17 |
| TestGteField | 11 | 12 | 14 | 24 | 17 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 2 | 0 | 0 | 0 | 1 |
| TestIsGt | 10 | 6 | 6 | 2 | 1 |
| TestIsGte | 10 | 6 | 6 | 2 | 1 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 10 | 6 | 6 | 2 | 1 |
| TestIsLte | 10 | 6 | 6 | 2 | 1 |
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
| TestStructUint64Validation | 0 | 2 | 12 | 8 | 0 |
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
| TestUniqueValidation | 20 | 0 | 0 | 0 | 33 |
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
| TestRequiredIf | 0 | 1 | 22 | 0 | 3 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 2 |
| TestRequiredUnless | 0 | 5 | 31 | 0 | 3 |
| TestSkipUnless | 0 | 2 | 27 | 0 | 3 |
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
| TestRequiredIfWithNilBytesSlice | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 5 | 10 | 0 | 0 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
