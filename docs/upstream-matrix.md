# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **3365 cases across 176 upstream tag names** from 234 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1718 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 408 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 884 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 355 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 163 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3343 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| Format rules | 2342 | 851 / 351 / 791 / 349 | 445 | 420 | 23 |
| Text and encoding rules | 2540 | 1041 / 355 / 795 / 349 | 198 | 194 | 4 |
| Color, checksum, and identifier rules | 2691 | 1192 / 355 / 795 / 349 | 151 | 151 | 0 |
| Service and account rules | 3023 | 1506 / 364 / 804 / 349 | 332 | 323 | 9 |
| Country, currency, and postcode rules | 3093 | 1576 / 364 / 804 / 349 | 70 | 70 | 0 |
| Field text, default, checksum, and time zone rules | 3133 | 1600 / 374 / 810 / 349 | 40 | 34 | 10 |
| Socket address, cross-struct, and unique rules | 3365 | 1718 / 408 / 884 / 355 | 232 | 152 | 34 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| OR assertions | 35 | 12 | 5 | 23 | 4 |
| Cross-struct sibling checks | 29 | 21 | 8 | 8 | 13 |
| validateFn | 22 | 10 | 10 | 12 | 1 |
| bcp47_language_tag | 9 | 9 | 0 | 0 | 1 |
| mimetype | 9 | 9 | 0 | 0 | 1 |
| Additional map key types | 9 | 3 | 3 | 6 | 1 |
| dir | 6 | 6 | 0 | 0 | 1 |
| image | 6 | 6 | 0 | 0 | 1 |
| dirpath | 5 | 5 | 0 | 0 | 1 |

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
| dive/invalid | 23.08 | 649.00 | 28.12× | 1 / 19 |
| dive/valid | 3.32 | 401.90 | 120.91× | 0 / 11 |
| empty | 2.69 | 49.05 | 18.24× | 0 / 0 |
| integer_bounds/high | 3.25 | 539.50 | 165.95× | 0 / 8 |
| integer_bounds/low | 3.55 | 456.40 | 128.45× | 0 / 8 |
| integer_bounds/valid | 2.63 | 129.20 | 49.07× | 0 / 1 |
| length/invalid | 4.71 | 464.70 | 98.66× | 0 / 8 |
| length/valid | 7.48 | 128.50 | 17.18× | 0 / 1 |
| multiple_rules/valid | 4.91 | 159.10 | 32.42× | 0 / 1 |
| nested/invalid | 4.53 | 1153.00 | 254.36× | 0 / 21 |
| nested/nil | 3.59 | 293.40 | 81.75× | 0 / 6 |
| nested/valid | 3.12 | 351.90 | 112.90× | 0 / 8 |
| required_pointers/nil | 5.17 | 1027.00 | 198.84× | 0 / 16 |
| required_pointers/zero | 2.81 | 322.60 | 115.01× | 0 / 6 |
| required_slice/nil | 3.08 | 342.70 | 111.12× | 0 / 8 |
| required_slice/valid | 2.19 | 106.70 | 48.68× | 0 / 1 |
| required_values/invalid | 4.85 | 1239.00 | 255.41× | 0 / 22 |
| required_values/valid | 3.19 | 224.50 | 70.33× | 0 / 3 |
| siblings/invalid | 2.77 | 417.30 | 150.38× | 0 / 11 |
| siblings/valid | 2.58 | 206.50 | 79.91× | 0 / 4 |
| slice_bounds/empty | 3.08 | 492.30 | 159.79× | 0 / 8 |
| slice_bounds/long | 3.61 | 538.10 | 148.98× | 0 / 8 |
| slice_bounds/valid | 2.63 | 160.00 | 60.88× | 0 / 1 |
| string_bounds/empty | 4.92 | 451.70 | 91.90× | 0 / 8 |
| string_bounds/long | 8.76 | 546.60 | 62.38× | 0 / 8 |
| string_bounds/valid | 6.54 | 136.70 | 20.92× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.03 | 755.00 | 83.62× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.48 | 519.10 | 69.42× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 8.32 | 208.80 | 25.11× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 7.02 | 235.00 | 33.47× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 128.80 | 4520.00 | 35.09× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 8.74 | 3312.00 | 378.82× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 47.36 | 1273.00 | 26.88× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.22 | 1026.00 | 142.11× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 9.17 | 736.30 | 80.30× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.77 | 383.90 | 56.72× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.52 | 106.40 | 12.48× | 0 / 1 |
| TestBoolEqual/valid/Check | 7.07 | 98.59 | 13.94× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 10.38 | 642.60 | 61.91× | 0 / 12 |
| TestChangeTag/invalid/Check | 9.27 | 425.20 | 45.86× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 10.41 | 134.30 | 12.90× | 0 / 1 |
| TestChangeTag/valid/Check | 9.08 | 127.20 | 14.00× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 16.71 | 1101.00 | 65.89× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 10.47 | 822.60 | 78.57× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 38.66 | 737.10 | 19.07× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 40.37 | 526.50 | 13.04× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 20.36 | 228.50 | 11.22× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 22.15 | 230.70 | 10.42× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 11.30 | 759.20 | 67.19× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 10.48 | 454.60 | 43.38× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 12.64 | 200.70 | 15.88× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 10.69 | 217.90 | 20.38× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 12.29 | 693.80 | 56.45× | 0 / 14 |
| TestContainsValidation/invalid/Check | 9.91 | 528.60 | 53.36× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 10.56 | 202.60 | 19.19× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.12 | 202.60 | 20.02× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 13.37 | 1128.00 | 84.37× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 8.12 | 863.20 | 106.34× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 8.42 | 441.80 | 52.48× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 9.38 | 469.30 | 50.03× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 11.10 | 2828.00 | 254.77× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 6.58 | 1992.00 | 302.87× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 10.00 | 1146.00 | 114.61× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 6.47 | 1231.00 | 190.20× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 13.48 | 3687.00 | 273.52× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 8.60 | 2513.00 | 292.38× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 9.05 | 1415.00 | 156.34× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 7.73 | 1430.00 | 184.99× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 12.77 | 2739.00 | 214.49× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 8.59 | 2153.00 | 250.76× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 10.41 | 1317.00 | 126.51× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 9.35 | 1417.00 | 151.50× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 15.90 | 3902.00 | 245.41× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 10.65 | 3190.00 | 299.53× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 11.90 | 1419.00 | 119.24× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 9.96 | 1533.00 | 153.92× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 9.94 | 1258.00 | 126.57× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 8.99 | 867.10 | 96.40× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 10.31 | 445.20 | 43.18× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 8.86 | 424.00 | 47.83× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 12.51 | 2152.00 | 172.02× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.32 | 1323.00 | 180.69× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.36 | 92.67 | 11.08× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 7.07 | 89.59 | 12.67× | 0 / 0 |
| TestDurationType/valid/AllIssues | 8.61 | 163.90 | 19.04× | 0 / 1 |
| TestDurationType/valid/Check | 8.07 | 155.70 | 19.29× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 10.35 | 724.80 | 70.03× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 8.25 | 531.70 | 64.45× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 10.27 | 230.40 | 22.43× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 7.84 | 201.80 | 25.74× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 10.91 | 731.70 | 67.07× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 8.01 | 490.40 | 61.23× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 9.14 | 217.80 | 23.82× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.90 | 208.60 | 26.40× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 10.31 | 1007.00 | 97.67× | 0 / 16 |
| TestExcludedIf/invalid/Check | 8.69 | 903.70 | 103.98× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 9.26 | 482.40 | 52.11× | 0 / 5 |
| TestExcludedIf/valid/Check | 7.98 | 439.60 | 55.10× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 10.58 | 961.10 | 90.84× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.99 | 694.60 | 86.97× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 8.64 | 425.40 | 49.25× | 0 / 4 |
| TestExcludedUnless/valid/Check | 7.76 | 405.90 | 52.29× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 15.40 | 5832.00 | 378.70× | 0 / 64 |
| TestExcludedWith/invalid/Check | 8.07 | 4880.00 | 604.33× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 9.31 | 3484.00 | 374.02× | 0 / 30 |
| TestExcludedWith/valid/Check | 8.21 | 3306.00 | 402.88× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 16.53 | 6850.00 | 414.40× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.63 | 6397.00 | 838.07× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 10.26 | 3296.00 | 321.25× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 7.66 | 3077.00 | 401.59× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 16.50 | 5659.00 | 342.97× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.07 | 5192.00 | 734.06× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 10.29 | 2921.00 | 283.87× | 0 / 29 |
| TestExcludedWithout/valid/Check | 7.39 | 2918.00 | 394.64× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 18.72 | 7613.00 | 406.68× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.77 | 6298.00 | 810.34× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.86 | 3389.00 | 343.75× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 8.63 | 3194.00 | 369.93× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 25.51 | 774.50 | 30.36× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 21.33 | 501.50 | 23.51× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 40.42 | 238.20 | 5.89× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 37.67 | 246.20 | 6.54× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 12.63 | 733.20 | 58.05× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 11.26 | 473.70 | 42.07× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 11.75 | 218.00 | 18.55× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 9.92 | 222.60 | 22.45× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 13.12 | 731.90 | 55.79× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 10.22 | 493.40 | 48.28× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 12.29 | 220.00 | 17.90× | 0 / 3 |
| TestExcludesValidation/valid/Check | 11.25 | 204.20 | 18.15× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 10.64 | 584.60 | 54.94× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.10 | 309.00 | 43.50× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 9.35 | 126.80 | 13.56× | 0 / 2 |
| TestExistsValidation/valid/Check | 8.29 | 124.80 | 15.06× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 14.00 | 850.20 | 60.73× | 0 / 15 |
| TestFieldContains/invalid/Check | 11.42 | 624.40 | 54.68× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 12.03 | 336.40 | 27.96× | 0 / 4 |
| TestFieldContains/valid/Check | 10.56 | 336.50 | 31.87× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 13.07 | 844.00 | 64.58× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 11.02 | 638.80 | 57.97× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 12.29 | 364.40 | 29.65× | 0 / 4 |
| TestFieldExcludes/valid/Check | 10.08 | 337.10 | 33.44× | 0 / 4 |
| TestGtField/invalid/AllIssues | 24.33 | 906.00 | 37.24× | 0 / 16 |
| TestGtField/invalid/Check | 19.85 | 703.60 | 35.45× | 0 / 11 |
| TestGtField/valid/AllIssues | 21.04 | 366.60 | 17.42× | 0 / 4 |
| TestGtField/valid/Check | 20.69 | 365.40 | 17.66× | 0 / 4 |
| TestGteField/invalid/AllIssues | 24.23 | 933.30 | 38.52× | 0 / 16 |
| TestGteField/invalid/Check | 21.59 | 704.60 | 32.64× | 0 / 11 |
| TestGteField/valid/AllIssues | 19.05 | 352.80 | 18.52× | 0 / 4 |
| TestGteField/valid/Check | 18.75 | 381.10 | 20.33× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 78.78 | 3124.00 | 39.65× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 7.19 | 1866.00 | 259.67× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 7.87 | 207.50 | 26.35× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.00 | 202.10 | 28.88× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 11.86 | 681.40 | 57.45× | 0 / 13 |
| TestIsDefault/invalid/Check | 7.69 | 486.80 | 63.34× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 9.38 | 197.20 | 21.01× | 0 / 1 |
| TestIsDefault/valid/Check | 6.98 | 208.50 | 29.87× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 9.54 | 834.20 | 87.40× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.51 | 658.30 | 77.32× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.64 | 286.90 | 29.77× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.23 | 292.20 | 35.52× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 9.92 | 654.60 | 65.97× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 6.21 | 419.00 | 67.45× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 8.31 | 121.50 | 14.61× | 0 / 1 |
| TestIsEqValidation/valid/Check | 8.31 | 119.30 | 14.35× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 20.13 | 726.70 | 36.10× | 0 / 12 |
| TestIsGt/invalid/Check | 18.65 | 421.00 | 22.57× | 0 / 7 |
| TestIsGt/valid/AllIssues | 20.69 | 177.20 | 8.56× | 0 / 1 |
| TestIsGt/valid/Check | 19.47 | 168.80 | 8.67× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 28.01 | 709.10 | 25.32× | 0 / 12 |
| TestIsGte/invalid/Check | 25.74 | 500.60 | 19.45× | 0 / 7 |
| TestIsGte/valid/AllIssues | 18.91 | 180.70 | 9.56× | 0 / 1 |
| TestIsGte/valid/Check | 17.54 | 160.70 | 9.16× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 20.43 | 726.80 | 35.58× | 0 / 12 |
| TestIsLt/invalid/Check | 20.54 | 461.80 | 22.48× | 0 / 7 |
| TestIsLt/valid/AllIssues | 20.80 | 182.10 | 8.75× | 0 / 1 |
| TestIsLt/valid/Check | 20.05 | 175.30 | 8.74× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 26.77 | 685.80 | 25.62× | 0 / 12 |
| TestIsLte/invalid/Check | 25.97 | 503.70 | 19.40× | 0 / 7 |
| TestIsLte/valid/AllIssues | 17.78 | 176.10 | 9.90× | 0 / 1 |
| TestIsLte/valid/Check | 15.80 | 160.20 | 10.14× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 10.59 | 823.80 | 77.79× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.43 | 641.70 | 76.16× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 9.81 | 280.20 | 28.57× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 7.59 | 304.50 | 40.11× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 8.59 | 673.40 | 78.37× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 7.16 | 401.20 | 56.02× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 9.60 | 127.00 | 13.24× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.73 | 121.30 | 15.69× | 0 / 1 |
| TestKeys/invalid/AllIssues | 172.80 | 2925.00 | 16.93× | 1 / 38 |
| TestKeys/invalid/Check | 31.46 | 2691.00 | 85.54× | 0 / 37 |
| TestKeys/valid/AllIssues | 118.50 | 1660.00 | 14.01× | 0 / 22 |
| TestKeys/valid/Check | 113.30 | 1744.00 | 15.39× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 11.06 | 687.30 | 62.14× | 0 / 12 |
| TestLenValidation/invalid/Check | 7.52 | 403.30 | 53.66× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 10.12 | 127.00 | 12.55× | 0 / 1 |
| TestLenValidation/valid/Check | 7.24 | 120.40 | 16.63× | 0 / 1 |
| TestLookup/valid/AllIssues | 8.95 | 554.50 | 61.99× | 0 / 8 |
| TestLookup/valid/Check | 7.66 | 562.20 | 73.42× | 0 / 8 |
| TestLtField/invalid/AllIssues | 20.72 | 948.90 | 45.80× | 0 / 16 |
| TestLtField/invalid/Check | 12.80 | 678.70 | 53.02× | 0 / 11 |
| TestLtField/valid/AllIssues | 21.77 | 380.60 | 17.48× | 0 / 4 |
| TestLtField/valid/Check | 19.79 | 377.00 | 19.05× | 0 / 4 |
| TestLteField/invalid/AllIssues | 24.02 | 998.10 | 41.55× | 0 / 16 |
| TestLteField/invalid/Check | 13.89 | 659.50 | 47.48× | 0 / 11 |
| TestLteField/valid/AllIssues | 20.33 | 375.20 | 18.46× | 0 / 4 |
| TestLteField/valid/Check | 18.11 | 357.60 | 19.75× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 116.10 | 1585.00 | 13.65× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 46.00 | 1425.00 | 30.98× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 65.69 | 1380.00 | 21.01× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 53.04 | 1347.00 | 25.40× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 51.64 | 496.10 | 9.61× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 48.22 | 508.90 | 10.55× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 92.33 | 815.10 | 8.83× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 44.27 | 795.10 | 17.96× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 43.35 | 538.70 | 12.43× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 47.42 | 523.10 | 11.03× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.68 | 159.50 | 13.66× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 11.86 | 161.20 | 13.59× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 127.80 | 1251.00 | 9.79× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 42.65 | 1251.00 | 29.33× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 78.12 | 954.40 | 12.22× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 89.72 | 978.60 | 10.91× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 54.21 | 782.50 | 14.43× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 39.25 | 676.70 | 17.24× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 46.01 | 458.80 | 9.97× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 44.85 | 436.30 | 9.73× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 93.46 | 972.90 | 10.41× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 38.62 | 864.10 | 22.37× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 47.73 | 534.70 | 11.20× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 52.09 | 528.80 | 10.15× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 37.97 | 395.00 | 10.40× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 41.56 | 394.00 | 9.48× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 86.44 | 835.40 | 9.66× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 38.75 | 773.10 | 19.95× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 47.21 | 455.00 | 9.64× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 44.13 | 470.00 | 10.65× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 97.40 | 903.10 | 9.27× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 41.47 | 826.50 | 19.93× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 103.00 | 1010.00 | 9.81× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 48.25 | 906.00 | 18.78× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 48.88 | 610.90 | 12.50× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 48.30 | 593.90 | 12.30× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 103.30 | 1376.00 | 13.32× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 40.77 | 1314.00 | 32.23× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 89.53 | 864.60 | 9.66× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 39.74 | 853.90 | 21.49× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 113.40 | 1364.00 | 12.03× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 50.08 | 1373.00 | 27.42× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 84.43 | 912.70 | 10.81× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 40.59 | 792.60 | 19.53× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.88 | 740.70 | 75.01× | 0 / 12 |
| TestMaxValidation/invalid/Check | 6.95 | 448.50 | 64.50× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 9.84 | 147.20 | 14.96× | 0 / 1 |
| TestMaxValidation/valid/Check | 8.10 | 137.80 | 17.02× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.21 | 799.30 | 78.29× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 7.59 | 483.40 | 63.71× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 10.26 | 154.00 | 15.01× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 7.66 | 165.70 | 21.64× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.54 | 728.10 | 76.34× | 0 / 12 |
| TestMinValidation/invalid/Check | 8.48 | 430.60 | 50.78× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 9.52 | 129.50 | 13.60× | 0 / 1 |
| TestMinValidation/valid/Check | 7.92 | 140.80 | 17.78× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 60.95 | 1783.00 | 29.25× | 1 / 27 |
| TestNameNamespace/invalid/Check | 7.25 | 1121.00 | 154.62× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 9.84 | 770.40 | 78.26× | 0 / 12 |
| TestNameNamespace/valid/Check | 7.57 | 797.50 | 105.42× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 10.25 | 972.30 | 94.86× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 7.42 | 704.80 | 95.00× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 8.88 | 431.80 | 48.65× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 6.80 | 429.50 | 63.15× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 9.49 | 665.60 | 70.11× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 7.53 | 363.60 | 48.32× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 8.78 | 170.00 | 19.37× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 7.67 | 168.60 | 21.99× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 11.29 | 840.20 | 74.42× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.16 | 580.90 | 52.05× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 22.83 | 201.90 | 8.84× | 0 / 1 |
| TestOmitZero/valid/Check | 24.07 | 180.70 | 7.51× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 9.49 | 507.00 | 53.40× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 5.92 | 401.80 | 67.86× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 8.42 | 84.45 | 10.03× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 6.72 | 85.41 | 12.72× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 8.61 | 671.40 | 78.00× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 7.05 | 474.60 | 67.30× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 7.39 | 152.80 | 20.68× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 6.84 | 141.40 | 20.68× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 9.52 | 674.30 | 70.81× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.20 | 476.20 | 66.13× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 7.84 | 73.00 | 9.31× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 6.25 | 62.98 | 10.08× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 7.01 | 161.00 | 22.98× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 6.13 | 148.80 | 24.26× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 9.83 | 3576.00 | 363.90× | 0 / 31 |
| TestRequiredIf/valid/Check | 9.35 | 3749.00 | 400.96× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 9.05 | 1178.00 | 130.14× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.04 | 934.20 | 132.70× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 9.95 | 1196.00 | 120.23× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 7.47 | 900.40 | 120.49× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 9.20 | 696.70 | 75.72× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 6.97 | 697.70 | 100.09× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 10.72 | 795.10 | 74.17× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.66 | 772.10 | 100.81× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 7.91 | 483.40 | 61.10× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 7.62 | 483.60 | 63.45× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 8.47 | 1009.00 | 119.10× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 6.28 | 834.90 | 133.05× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 8.91 | 561.20 | 62.99× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 6.56 | 533.10 | 81.24× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 9.93 | 644.80 | 64.91× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 5.86 | 353.60 | 60.30× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 9.04 | 107.70 | 11.91× | 0 / 1 |
| TestRequiredPtr/valid/Check | 7.30 | 106.40 | 14.58× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 10.63 | 1175.00 | 110.54× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 6.28 | 965.70 | 153.68× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 9.41 | 1609.00 | 170.92× | 0 / 14 |
| TestRequiredUnless/valid/Check | 8.28 | 1516.00 | 183.11× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 9.80 | 3275.00 | 334.08× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 7.80 | 3263.00 | 418.33× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 12.64 | 2985.00 | 236.16× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 7.89 | 2610.00 | 330.59× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.46 | 1106.00 | 96.51× | 0 / 11 |
| TestRequiredWithout/valid/Check | 9.82 | 1057.00 | 107.63× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 9.01 | 496.10 | 55.07× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 7.71 | 455.20 | 59.02× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 8.93 | 475.70 | 53.28× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 7.61 | 495.20 | 65.04× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.77 | 1056.00 | 108.10× | 0 / 15 |
| TestSkipUnless/invalid/Check | 7.35 | 708.80 | 96.45× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 9.98 | 4407.00 | 441.41× | 0 / 33 |
| TestSkipUnless/valid/Check | 8.51 | 4268.00 | 501.35× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 9.99 | 696.10 | 69.67× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 6.89 | 494.00 | 71.73× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 8.56 | 228.70 | 26.71× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 7.63 | 206.00 | 27.01× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.08 | 728.60 | 72.28× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 7.31 | 513.80 | 70.33× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 10.53 | 221.50 | 21.04× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.81 | 209.40 | 26.82× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 16.02 | 3683.00 | 229.90× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 8.10 | 2147.00 | 264.93× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.47 | 558.50 | 58.98× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 7.50 | 499.40 | 66.63× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 19.05 | 6307.00 | 331.08× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 8.05 | 3182.00 | 395.43× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 10.98 | 675.70 | 61.54× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 8.01 | 804.20 | 100.40× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 14.95 | 3955.00 | 264.55× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 7.76 | 2418.00 | 311.60× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 9.59 | 542.20 | 56.52× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 7.92 | 525.50 | 66.36× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 12.64 | 3476.00 | 275.00× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 7.22 | 2042.00 | 282.75× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 9.62 | 393.40 | 40.89× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 7.74 | 370.40 | 47.87× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 168.30 | 1704.00 | 10.12× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 76.70 | 1793.00 | 23.38× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 88.69 | 1388.00 | 15.65× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 88.10 | 1375.00 | 15.61× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 10.27 | 613.80 | 59.77× | 0 / 12 |
| TestTimeRequired/invalid/Check | 6.14 | 377.20 | 61.47× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 10.77 | 583.60 | 54.19× | 0 / 12 |
| TestTranslations/invalid/Check | 7.45 | 364.10 | 48.85× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 10.05 | 765.50 | 76.17× | 0 / 12 |
| TestValuerInterface/invalid/Check | 7.62 | 446.10 | 58.57× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 7.88 | 277.90 | 35.29× | 0 / 3 |
| TestValuerInterface/valid/Check | 6.38 | 277.40 | 43.51× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 27.12 | 722.00 | 26.62× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 21.55 | 428.60 | 19.89× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 43.71 | 381.00 | 8.72× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 44.59 | 377.10 | 8.46× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 11.33 | 655.40 | 57.85× | 0 / 12 |
| Test_port_validator/invalid/Check | 7.66 | 398.90 | 52.06× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 8.91 | 124.80 | 14.00× | 0 / 1 |
| Test_port_validator/valid/Check | 7.66 | 109.40 | 14.28× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 11.52 | 333.40 | 28.94× | 0 / 3 |
| eq/invalid/Check | 7.70 | 327.00 | 42.49× | 0 / 3 |
| eq/valid/AllIssues | 9.04 | 82.84 | 9.17× | 0 / 0 |
| eq/valid/Check | 7.64 | 78.09 | 10.22× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 10.82 | 339.10 | 31.34× | 0 / 3 |
| eqcsfield/invalid/Check | 8.69 | 297.90 | 34.28× | 0 / 3 |
| eqcsfield/valid/AllIssues | 8.73 | 79.14 | 9.07× | 0 / 0 |
| eqcsfield/valid/Check | 7.41 | 64.94 | 8.76× | 0 / 0 |
| eqfield/invalid/AllIssues | 9.31 | 333.30 | 35.79× | 0 / 3 |
| eqfield/invalid/Check | 7.63 | 304.80 | 39.96× | 0 / 3 |
| eqfield/valid/AllIssues | 8.80 | 71.64 | 8.14× | 0 / 0 |
| eqfield/valid/Check | 7.38 | 64.64 | 8.76× | 0 / 0 |
| gt/invalid/AllIssues | 9.78 | 332.40 | 34.00× | 0 / 3 |
| gt/invalid/Check | 7.86 | 296.60 | 37.76× | 0 / 3 |
| gt/valid/AllIssues | 10.16 | 82.65 | 8.13× | 0 / 0 |
| gt/valid/Check | 8.05 | 75.44 | 9.38× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 9.76 | 355.40 | 36.43× | 0 / 3 |
| gtcsfield/invalid/Check | 6.88 | 281.60 | 40.96× | 0 / 3 |
| gtcsfield/valid/AllIssues | 7.84 | 71.47 | 9.12× | 0 / 0 |
| gtcsfield/valid/Check | 6.70 | 65.87 | 9.83× | 0 / 0 |
| gte/invalid/AllIssues | 9.32 | 329.40 | 35.34× | 0 / 3 |
| gte/invalid/Check | 6.89 | 281.80 | 40.91× | 0 / 3 |
| gte/valid/AllIssues | 8.47 | 95.86 | 11.31× | 0 / 0 |
| gte/valid/Check | 6.50 | 88.06 | 13.55× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 9.51 | 300.60 | 31.61× | 0 / 3 |
| gtecsfield/invalid/Check | 6.32 | 286.30 | 45.33× | 0 / 3 |
| gtecsfield/valid/AllIssues | 8.20 | 74.65 | 9.10× | 0 / 0 |
| gtecsfield/valid/Check | 6.69 | 65.27 | 9.76× | 0 / 0 |
| gtefield/invalid/AllIssues | 11.00 | 308.10 | 28.01× | 0 / 3 |
| gtefield/invalid/Check | 6.48 | 318.10 | 49.10× | 0 / 3 |
| gtefield/valid/AllIssues | 9.10 | 75.43 | 8.29× | 0 / 0 |
| gtefield/valid/Check | 7.27 | 70.00 | 9.63× | 0 / 0 |
| gtfield/invalid/AllIssues | 10.03 | 330.30 | 32.93× | 0 / 3 |
| gtfield/invalid/Check | 7.54 | 310.50 | 41.20× | 0 / 3 |
| gtfield/valid/AllIssues | 9.06 | 78.49 | 8.66× | 0 / 0 |
| gtfield/valid/Check | 8.33 | 65.89 | 7.91× | 0 / 0 |
| len/invalid/AllIssues | 9.88 | 327.20 | 33.11× | 0 / 3 |
| len/invalid/Check | 7.88 | 326.00 | 41.38× | 0 / 3 |
| len/valid/AllIssues | 9.80 | 79.79 | 8.14× | 0 / 0 |
| len/valid/Check | 7.78 | 76.25 | 9.80× | 0 / 0 |
| lt/invalid/AllIssues | 9.63 | 320.10 | 33.23× | 0 / 3 |
| lt/invalid/Check | 7.18 | 309.20 | 43.07× | 0 / 3 |
| lt/valid/AllIssues | 9.58 | 91.81 | 9.58× | 0 / 0 |
| lt/valid/Check | 8.39 | 89.13 | 10.63× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 10.03 | 312.00 | 31.11× | 0 / 3 |
| ltcsfield/invalid/Check | 7.39 | 273.40 | 37.00× | 0 / 3 |
| ltcsfield/valid/AllIssues | 8.94 | 76.67 | 8.58× | 0 / 0 |
| ltcsfield/valid/Check | 7.38 | 69.01 | 9.35× | 0 / 0 |
| lte/invalid/AllIssues | 10.73 | 341.70 | 31.85× | 0 / 3 |
| lte/invalid/Check | 6.75 | 303.80 | 45.02× | 0 / 3 |
| lte/valid/AllIssues | 8.93 | 88.27 | 9.89× | 0 / 0 |
| lte/valid/Check | 8.58 | 94.13 | 10.97× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 9.73 | 350.60 | 36.04× | 0 / 3 |
| ltecsfield/invalid/Check | 7.21 | 288.80 | 40.08× | 0 / 3 |
| ltecsfield/valid/AllIssues | 8.84 | 72.61 | 8.22× | 0 / 0 |
| ltecsfield/valid/Check | 7.20 | 64.09 | 8.91× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.32 | 328.80 | 31.86× | 0 / 3 |
| ltefield/invalid/Check | 7.27 | 316.30 | 43.52× | 0 / 3 |
| ltefield/valid/AllIssues | 8.98 | 73.58 | 8.19× | 0 / 0 |
| ltefield/valid/Check | 7.50 | 67.91 | 9.06× | 0 / 0 |
| ltfield/invalid/AllIssues | 10.12 | 321.10 | 31.73× | 0 / 3 |
| ltfield/invalid/Check | 7.99 | 295.60 | 37.01× | 0 / 3 |
| ltfield/valid/AllIssues | 8.97 | 73.99 | 8.25× | 0 / 0 |
| ltfield/valid/Check | 8.03 | 68.27 | 8.51× | 0 / 0 |
| max/invalid/AllIssues | 10.34 | 346.30 | 33.49× | 0 / 3 |
| max/invalid/Check | 7.80 | 315.90 | 40.49× | 0 / 3 |
| max/valid/AllIssues | 9.79 | 95.71 | 9.78× | 0 / 0 |
| max/valid/Check | 7.72 | 94.91 | 12.29× | 0 / 0 |
| min/invalid/AllIssues | 12.05 | 364.30 | 30.23× | 0 / 3 |
| min/invalid/Check | 7.92 | 350.50 | 44.24× | 0 / 3 |
| min/valid/AllIssues | 9.30 | 97.05 | 10.44× | 0 / 0 |
| min/valid/Check | 8.03 | 96.75 | 12.05× | 0 / 0 |
| ne/invalid/AllIssues | 10.38 | 322.40 | 31.06× | 0 / 3 |
| ne/invalid/Check | 7.34 | 314.90 | 42.92× | 0 / 3 |
| ne/valid/AllIssues | 8.61 | 82.54 | 9.59× | 0 / 0 |
| ne/valid/Check | 7.25 | 75.91 | 10.47× | 0 / 0 |
| necsfield/invalid/AllIssues | 9.79 | 328.50 | 33.57× | 0 / 3 |
| necsfield/invalid/Check | 7.74 | 302.30 | 39.07× | 0 / 3 |
| necsfield/valid/AllIssues | 9.12 | 75.52 | 8.28× | 0 / 0 |
| necsfield/valid/Check | 7.48 | 72.78 | 9.73× | 0 / 0 |
| nefield/invalid/AllIssues | 10.43 | 312.00 | 29.91× | 0 / 3 |
| nefield/invalid/Check | 7.16 | 310.90 | 43.43× | 0 / 3 |
| nefield/valid/AllIssues | 8.57 | 75.85 | 8.85× | 0 / 0 |
| nefield/valid/Check | 7.70 | 69.39 | 9.01× | 0 / 0 |
| omitempty/valid/AllIssues | 8.36 | 62.41 | 7.46× | 0 / 0 |
| omitempty/valid/Check | 6.94 | 58.95 | 8.49× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 9.87 | 831.40 | 84.21× | 0 / 13 |
| eqcsfield/invalid/Check | 7.52 | 576.70 | 76.65× | 0 / 10 |
| eqcsfield/valid/AllIssues | 9.05 | 305.60 | 33.76× | 0 / 4 |
| eqcsfield/valid/Check | 7.22 | 326.20 | 45.20× | 0 / 4 |
| excluded_if/invalid/AllIssues | 10.78 | 866.40 | 80.37× | 0 / 12 |
| excluded_if/invalid/Check | 7.43 | 631.80 | 85.05× | 0 / 9 |
| excluded_if/valid/AllIssues | 8.10 | 332.60 | 41.07× | 0 / 3 |
| excluded_if/valid/Check | 6.92 | 381.10 | 55.08× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 9.69 | 816.70 | 84.33× | 0 / 12 |
| excluded_unless/invalid/Check | 7.34 | 617.70 | 84.17× | 0 / 9 |
| excluded_unless/valid/AllIssues | 8.99 | 316.50 | 35.19× | 0 / 3 |
| excluded_unless/valid/Check | 7.62 | 345.60 | 45.34× | 0 / 3 |
| excluded_with/invalid/AllIssues | 9.61 | 879.10 | 91.46× | 0 / 12 |
| excluded_with/invalid/Check | 6.95 | 704.50 | 101.34× | 0 / 9 |
| excluded_with/valid/AllIssues | 9.87 | 361.40 | 36.61× | 0 / 3 |
| excluded_with/valid/Check | 7.25 | 344.90 | 47.61× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 10.91 | 1083.00 | 99.27× | 0 / 14 |
| excluded_with_all/invalid/Check | 7.73 | 874.20 | 113.11× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 9.04 | 459.30 | 50.79× | 0 / 4 |
| excluded_with_all/valid/Check | 7.66 | 399.70 | 52.19× | 0 / 4 |
| excluded_without/invalid/AllIssues | 8.85 | 853.10 | 96.45× | 0 / 12 |
| excluded_without/invalid/Check | 7.78 | 646.60 | 83.16× | 0 / 9 |
| excluded_without/valid/AllIssues | 7.11 | 342.80 | 48.21× | 0 / 3 |
| excluded_without/valid/Check | 6.67 | 327.00 | 48.99× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 8.22 | 930.20 | 113.22× | 0 / 13 |
| excluded_without_all/invalid/Check | 7.08 | 821.70 | 115.99× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 7.70 | 382.20 | 49.64× | 0 / 3 |
| excluded_without_all/valid/Check | 6.42 | 346.70 | 53.99× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 9.76 | 771.20 | 79.02× | 0 / 13 |
| gtcsfield/invalid/Check | 6.70 | 646.70 | 96.58× | 0 / 10 |
| gtcsfield/valid/AllIssues | 8.63 | 398.50 | 46.16× | 0 / 4 |
| gtcsfield/valid/Check | 6.89 | 339.40 | 49.29× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 8.96 | 857.10 | 95.64× | 0 / 13 |
| gtecsfield/invalid/Check | 6.69 | 614.80 | 91.91× | 0 / 10 |
| gtecsfield/valid/AllIssues | 8.39 | 343.40 | 40.92× | 0 / 4 |
| gtecsfield/valid/Check | 6.58 | 363.90 | 55.26× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 8.46 | 784.60 | 92.75× | 0 / 13 |
| ltcsfield/invalid/Check | 8.23 | 564.50 | 68.55× | 0 / 10 |
| ltcsfield/valid/AllIssues | 8.25 | 340.60 | 41.28× | 0 / 4 |
| ltcsfield/valid/Check | 7.12 | 353.60 | 49.65× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 10.34 | 823.20 | 79.61× | 0 / 13 |
| ltecsfield/invalid/Check | 7.24 | 627.20 | 86.67× | 0 / 10 |
| ltecsfield/valid/AllIssues | 9.34 | 339.70 | 36.38× | 0 / 4 |
| ltecsfield/valid/Check | 7.47 | 365.40 | 48.88× | 0 / 4 |
| necsfield/invalid/AllIssues | 9.67 | 867.70 | 89.70× | 0 / 13 |
| necsfield/invalid/Check | 6.70 | 610.40 | 91.08× | 0 / 10 |
| necsfield/valid/AllIssues | 7.92 | 274.80 | 34.70× | 0 / 4 |
| necsfield/valid/Check | 7.41 | 307.30 | 41.48× | 0 / 4 |
| omitempty/valid/AllIssues | 8.96 | 116.00 | 12.95× | 0 / 1 |
| omitempty/valid/Check | 6.39 | 105.70 | 16.55× | 0 / 1 |
| required_if/invalid/AllIssues | 10.47 | 823.00 | 78.61× | 0 / 12 |
| required_if/invalid/Check | 7.65 | 673.40 | 88.03× | 0 / 9 |
| required_if/valid/AllIssues | 8.78 | 349.00 | 39.76× | 0 / 2 |
| required_if/valid/Check | 6.68 | 352.00 | 52.69× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.58 | 773.60 | 80.77× | 0 / 12 |
| required_unless/invalid/Check | 8.03 | 646.20 | 80.49× | 0 / 9 |
| required_unless/valid/AllIssues | 9.05 | 307.10 | 33.93× | 0 / 3 |
| required_unless/valid/Check | 7.18 | 327.20 | 45.55× | 0 / 3 |
| required_with/invalid/AllIssues | 9.96 | 798.60 | 80.17× | 0 / 12 |
| required_with/invalid/Check | 7.75 | 579.10 | 74.76× | 0 / 9 |
| required_with/valid/AllIssues | 10.31 | 308.00 | 29.87× | 0 / 3 |
| required_with/valid/Check | 8.25 | 331.30 | 40.14× | 0 / 3 |
| required_with_all/invalid/AllIssues | 9.99 | 1007.00 | 100.75× | 0 / 15 |
| required_with_all/invalid/Check | 7.26 | 924.50 | 127.27× | 0 / 12 |
| required_with_all/valid/AllIssues | 9.22 | 396.30 | 43.00× | 0 / 3 |
| required_with_all/valid/Check | 6.46 | 394.10 | 60.97× | 0 / 3 |
| required_without/invalid/AllIssues | 8.63 | 779.30 | 90.25× | 0 / 11 |
| required_without/invalid/Check | 8.05 | 580.30 | 72.08× | 0 / 8 |
| required_without/valid/AllIssues | 10.57 | 411.60 | 38.94× | 0 / 3 |
| required_without/valid/Check | 8.48 | 348.80 | 41.12× | 0 / 3 |
| required_without_all/invalid/AllIssues | 10.55 | 762.20 | 72.25× | 0 / 12 |
| required_without_all/invalid/Check | 9.15 | 673.30 | 73.56× | 0 / 9 |
| required_without_all/valid/AllIssues | 9.48 | 300.60 | 31.69× | 0 / 4 |
| required_without_all/valid/Check | 8.67 | 326.20 | 37.62× | 0 / 4 |
| skip_unless/invalid/AllIssues | 10.98 | 800.80 | 72.93× | 0 / 11 |
| skip_unless/invalid/Check | 7.45 | 619.20 | 83.13× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.16 | 291.80 | 31.86× | 0 / 2 |
| skip_unless/valid/Check | 7.83 | 302.40 | 38.63× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 116.20 | 1012.00 | 8.71× | 0 / 14 |
| dive/invalid/Check | 48.63 | 990.40 | 20.37× | 0 / 13 |
| dive/valid/AllIssues | 52.42 | 620.60 | 11.84× | 0 / 7 |
| dive/valid/Check | 55.00 | 555.80 | 10.11× | 0 / 7 |
| excluded_with/invalid/AllIssues | 9.88 | 701.40 | 70.97× | 0 / 8 |
| excluded_with/invalid/Check | 7.55 | 495.60 | 65.68× | 0 / 7 |
| excluded_with/valid/AllIssues | 10.74 | 287.70 | 26.79× | 0 / 2 |
| excluded_with/valid/Check | 8.00 | 270.90 | 33.88× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 10.30 | 821.20 | 79.73× | 0 / 10 |
| excluded_with_all/invalid/Check | 7.20 | 700.80 | 97.35× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 9.38 | 375.90 | 40.06× | 0 / 3 |
| excluded_with_all/valid/Check | 7.59 | 349.50 | 46.04× | 0 / 3 |
| excluded_without/invalid/AllIssues | 10.66 | 707.90 | 66.41× | 0 / 8 |
| excluded_without/invalid/Check | 7.78 | 538.90 | 69.28× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.45 | 238.80 | 25.26× | 0 / 2 |
| excluded_without/valid/Check | 8.43 | 242.80 | 28.80× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 10.20 | 755.60 | 74.08× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.27 | 662.70 | 91.11× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 10.03 | 272.60 | 27.18× | 0 / 2 |
| excluded_without_all/valid/Check | 7.29 | 272.80 | 37.43× | 0 / 2 |
| gt/invalid/AllIssues | 60.23 | 941.00 | 15.62× | 0 / 12 |
| gt/invalid/Check | 23.59 | 795.50 | 33.72× | 0 / 11 |
| gt/valid/AllIssues | 20.86 | 244.10 | 11.70× | 0 / 2 |
| gt/valid/Check | 19.89 | 240.20 | 12.08× | 0 / 2 |
| gte/invalid/AllIssues | 9.08 | 321.70 | 35.44× | 0 / 4 |
| gte/invalid/Check | 6.80 | 260.20 | 38.27× | 0 / 3 |
| gte/valid/AllIssues | 8.03 | 64.99 | 8.10× | 0 / 0 |
| gte/valid/Check | 7.05 | 58.41 | 8.28× | 0 / 0 |
| len/invalid/AllIssues | 36.16 | 645.40 | 17.85× | 0 / 9 |
| len/invalid/Check | 18.95 | 564.70 | 29.80× | 0 / 8 |
| len/valid/AllIssues | 8.97 | 78.80 | 8.78× | 0 / 0 |
| len/valid/Check | 7.53 | 64.19 | 8.53× | 0 / 0 |
| lt/invalid/AllIssues | 9.37 | 344.40 | 36.76× | 0 / 4 |
| lt/invalid/Check | 7.78 | 270.10 | 34.74× | 0 / 3 |
| lte/invalid/AllIssues | 9.38 | 347.40 | 37.05× | 0 / 4 |
| lte/invalid/Check | 7.59 | 279.60 | 36.85× | 0 / 3 |
| min/invalid/AllIssues | 10.14 | 362.80 | 35.78× | 0 / 4 |
| min/invalid/Check | 7.58 | 283.60 | 37.40× | 0 / 3 |
| min/valid/AllIssues | 9.61 | 82.30 | 8.56× | 0 / 0 |
| min/valid/Check | 8.10 | 71.95 | 8.88× | 0 / 0 |
| omitempty/invalid/AllIssues | 9.97 | 388.80 | 38.99× | 0 / 4 |
| omitempty/invalid/Check | 9.01 | 309.90 | 34.39× | 0 / 3 |
| omitempty/valid/AllIssues | 10.34 | 78.83 | 7.62× | 0 / 0 |
| omitempty/valid/Check | 8.60 | 68.43 | 7.96× | 0 / 0 |
| omitzero/invalid/AllIssues | 10.41 | 373.60 | 35.89× | 0 / 4 |
| omitzero/invalid/Check | 8.51 | 318.30 | 37.43× | 0 / 3 |
| omitzero/valid/AllIssues | 8.38 | 64.80 | 7.73× | 0 / 0 |
| omitzero/valid/Check | 7.71 | 51.26 | 6.65× | 0 / 0 |
| required/invalid/AllIssues | 78.38 | 967.50 | 12.34× | 0 / 12 |
| required/invalid/Check | 34.52 | 749.40 | 21.71× | 0 / 11 |
| required/valid/AllIssues | 10.25 | 70.13 | 6.84× | 0 / 0 |
| required/valid/Check | 8.98 | 54.65 | 6.09× | 0 / 0 |
| required_if/invalid/AllIssues | 11.89 | 638.60 | 53.71× | 0 / 8 |
| required_if/invalid/Check | 9.10 | 587.00 | 64.53× | 0 / 7 |
| required_if/valid/AllIssues | 9.14 | 301.20 | 32.94× | 0 / 2 |
| required_if/valid/Check | 7.85 | 297.60 | 37.91× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.50 | 547.80 | 52.17× | 0 / 7 |
| required_unless/invalid/Check | 7.52 | 510.30 | 67.85× | 0 / 6 |
| required_unless/valid/AllIssues | 10.38 | 306.60 | 29.54× | 0 / 2 |
| required_unless/valid/Check | 7.23 | 265.50 | 36.72× | 0 / 2 |
| required_with/invalid/AllIssues | 9.76 | 635.00 | 65.06× | 0 / 9 |
| required_with/invalid/Check | 6.95 | 558.40 | 80.30× | 0 / 8 |
| required_with/valid/AllIssues | 9.18 | 276.50 | 30.13× | 0 / 2 |
| required_with/valid/Check | 8.47 | 276.10 | 32.60× | 0 / 2 |
| required_with_all/invalid/AllIssues | 9.18 | 629.90 | 68.65× | 0 / 9 |
| required_with_all/invalid/Check | 7.88 | 548.20 | 69.55× | 0 / 8 |
| required_with_all/valid/AllIssues | 9.04 | 274.70 | 30.38× | 0 / 2 |
| required_with_all/valid/Check | 7.64 | 280.70 | 36.74× | 0 / 2 |
| required_without/valid/AllIssues | 9.42 | 276.30 | 29.32× | 0 / 2 |
| required_without/valid/Check | 7.30 | 256.30 | 35.11× | 0 / 2 |
| required_without_all/valid/AllIssues | 9.38 | 290.50 | 30.99× | 0 / 2 |
| required_without_all/valid/Check | 7.48 | 294.80 | 39.42× | 0 / 2 |
| skip_unless/invalid/AllIssues | 9.52 | 625.20 | 65.69× | 0 / 9 |
| skip_unless/invalid/Check | 7.24 | 550.50 | 75.99× | 0 / 8 |
| skip_unless/valid/AllIssues | 9.69 | 243.30 | 25.10× | 0 / 1 |
| skip_unless/valid/Check | 7.91 | 263.70 | 33.33× | 0 / 1 |
| unique/invalid/AllIssues | 59.42 | 702.80 | 11.83× | 0 / 8 |
| unique/invalid/Check | 54.00 | 581.00 | 10.76× | 0 / 7 |
| unique/valid/AllIssues | 49.52 | 388.50 | 7.85× | 0 / 4 |
| unique/valid/Check | 48.77 | 385.10 | 7.90× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 10.76 | 987.80 | 91.80× | 0 / 14 |
| eqcsfield/invalid/Check | 9.58 | 773.80 | 80.80× | 0 / 11 |
| eqcsfield/valid/AllIssues | 11.37 | 301.80 | 26.54× | 0 / 2 |
| eqcsfield/valid/Check | 10.65 | 299.00 | 28.08× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.80 | 547.80 | 46.42× | 0 / 8 |
| eqfield/invalid/Check | 8.82 | 534.90 | 60.62× | 0 / 8 |
| eqfield/valid/AllIssues | 9.96 | 208.40 | 20.93× | 0 / 2 |
| eqfield/valid/Check | 8.70 | 225.70 | 25.95× | 0 / 2 |
| gt/invalid/AllIssues | 89.30 | 1775.00 | 19.88× | 1 / 31 |
| gt/invalid/Check | 26.70 | 1534.00 | 57.45× | 0 / 28 |
| gt/valid/AllIssues | 40.62 | 169.80 | 4.18× | 0 / 1 |
| gt/valid/Check | 36.13 | 166.10 | 4.60× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.27 | 894.50 | 79.37× | 0 / 14 |
| gtcsfield/invalid/Check | 9.09 | 743.00 | 81.73× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.94 | 489.50 | 44.74× | 0 / 5 |
| gtcsfield/valid/Check | 9.11 | 475.40 | 52.20× | 0 / 5 |
| gte/invalid/AllIssues | 48.52 | 436.20 | 8.99× | 0 / 4 |
| gte/invalid/Check | 49.39 | 376.10 | 7.61× | 0 / 4 |
| gte/valid/AllIssues | 46.64 | 219.30 | 4.70× | 0 / 1 |
| gte/valid/Check | 43.88 | 196.10 | 4.47× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 12.33 | 937.50 | 76.03× | 0 / 14 |
| gtecsfield/invalid/Check | 8.57 | 755.60 | 88.19× | 0 / 11 |
| gtecsfield/valid/AllIssues | 11.76 | 440.00 | 37.41× | 0 / 5 |
| gtecsfield/valid/Check | 9.60 | 426.00 | 44.39× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.38 | 567.70 | 45.86× | 0 / 8 |
| gtefield/invalid/Check | 9.58 | 497.90 | 51.96× | 0 / 8 |
| gtefield/valid/AllIssues | 10.42 | 295.50 | 28.36× | 0 / 4 |
| gtefield/valid/Check | 9.63 | 276.00 | 28.67× | 0 / 4 |
| gtfield/invalid/AllIssues | 12.76 | 572.70 | 44.88× | 0 / 8 |
| gtfield/invalid/Check | 8.98 | 515.60 | 57.40× | 0 / 8 |
| gtfield/valid/AllIssues | 10.70 | 278.90 | 26.07× | 0 / 4 |
| gtfield/valid/Check | 9.32 | 297.10 | 31.87× | 0 / 4 |
| lt/invalid/AllIssues | 44.20 | 451.50 | 10.21× | 0 / 4 |
| lt/invalid/Check | 47.60 | 409.40 | 8.60× | 0 / 4 |
| lt/valid/AllIssues | 44.55 | 203.40 | 4.57× | 0 / 1 |
| lt/valid/Check | 43.44 | 193.00 | 4.44× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 10.87 | 1021.00 | 93.93× | 0 / 14 |
| ltcsfield/invalid/Check | 8.15 | 799.60 | 98.09× | 0 / 11 |
| ltcsfield/valid/AllIssues | 10.36 | 475.20 | 45.87× | 0 / 5 |
| ltcsfield/valid/Check | 8.49 | 435.60 | 51.30× | 0 / 5 |
| lte/invalid/AllIssues | 44.10 | 486.50 | 11.03× | 0 / 4 |
| lte/invalid/Check | 42.80 | 404.60 | 9.45× | 0 / 4 |
| lte/valid/AllIssues | 45.29 | 201.60 | 4.45× | 0 / 1 |
| lte/valid/Check | 41.34 | 214.80 | 5.20× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 11.55 | 983.30 | 85.13× | 0 / 14 |
| ltecsfield/invalid/Check | 9.53 | 806.40 | 84.63× | 0 / 11 |
| ltecsfield/valid/AllIssues | 10.50 | 451.40 | 42.99× | 0 / 5 |
| ltecsfield/valid/Check | 8.65 | 485.10 | 56.06× | 0 / 5 |
| ltefield/invalid/AllIssues | 10.27 | 582.60 | 56.73× | 0 / 8 |
| ltefield/invalid/Check | 9.11 | 538.10 | 59.04× | 0 / 8 |
| ltefield/valid/AllIssues | 10.61 | 295.00 | 27.80× | 0 / 4 |
| ltefield/valid/Check | 8.64 | 290.80 | 33.67× | 0 / 4 |
| ltfield/invalid/AllIssues | 11.93 | 617.40 | 51.75× | 0 / 8 |
| ltfield/invalid/Check | 9.59 | 540.20 | 56.36× | 0 / 8 |
| ltfield/valid/AllIssues | 10.51 | 281.40 | 26.77× | 0 / 4 |
| ltfield/valid/Check | 8.85 | 321.80 | 36.37× | 0 / 4 |
| necsfield/invalid/AllIssues | 10.84 | 721.10 | 66.52× | 0 / 8 |
| necsfield/invalid/Check | 9.10 | 583.50 | 64.16× | 0 / 7 |
| necsfield/valid/AllIssues | 11.06 | 542.10 | 49.01× | 0 / 5 |
| necsfield/valid/Check | 9.06 | 463.20 | 51.14× | 0 / 5 |
| nefield/invalid/AllIssues | 11.39 | 515.20 | 45.23× | 0 / 5 |
| nefield/invalid/Check | 8.72 | 434.50 | 49.83× | 0 / 5 |
| nefield/valid/AllIssues | 9.57 | 276.60 | 28.89× | 0 / 4 |
| nefield/valid/Check | 8.58 | 274.10 | 31.93× | 0 / 4 |
| required/invalid/AllIssues | 39.24 | 1030.00 | 26.25× | 0 / 13 |
| required/invalid/Check | 39.96 | 859.20 | 21.50× | 0 / 11 |
| required/valid/AllIssues | 20.39 | 231.90 | 11.37× | 0 / 2 |
| required/valid/Check | 19.46 | 219.50 | 11.28× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.00× / — | 3.22× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 15.12× / 49.96× | 17.10× / 37.45× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 17.73× / 39.45× | 17.04× / 37.80× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 | 0 | 14.78× / 45.87× | 18.51× / 44.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.47× / 13.95× | 6.90× / 14.40× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 | 0 | 19.14× / 47.79× | 16.30× / 33.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.70× / 18.73× | 4.94× / 16.91× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 19.66× / 37.31× | 19.57× / 41.25× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 | 0 | 21.72× / 54.19× | 22.32× / 34.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 | 0 | 15.28× / 39.73× | 17.05× / 43.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 | 0 | 20.83× / 52.62× | 19.00× / 40.23× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 | 0 | 24.71× / 45.65× | 22.72× / 37.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | bic | Supported subset | 43 / 0 | 0 | 15.88× / 51.20× | 14.08× / 41.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 | 0 | 14.81× / 52.18× | 14.52× / 38.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.17× / 5.19× | 6.56× / 5.23× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | btc_addr | Supported subset | 79 / 0 | 0 | 2.50× / 5.91× | 2.54× / 6.37× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 | 0 | 4.02× / 6.08× | 5.64× / 6.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 | 0 | 4.40× / 4.78× | 4.20× / 4.37× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 | 0 | 4.53× / 6.53× | 6.45× / 6.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 | 0 | 3.68× / 7.11× | 3.66× / 7.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 | 0 | 4.65× / 9.66× | 4.55× / 9.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.73× / 24.59× | 5.59× / 21.57× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.51× / 7.33× | 3.12× / 7.83× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 | 0 | 6.12× / 24.88× | 6.21× / 23.00× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 | 0 | 2.34× / 6.73× | 2.52× / 6.54× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 | 0 | 12.35× / 15.22× | 12.44× / 14.71× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 | 0 | 6.35× / 14.56× | 6.88× / 14.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 | 0 | 17.01× / 36.23× | 15.95× / 29.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 | 0 | 18.60× / 36.65× | 16.04× / 34.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.22× / 44.18× | 6.89× / 37.16× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 47.47× / 89.48× | 41.22× / 22.74× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 | 0 | 20.78× / 47.39× | 18.87× / 29.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 | 0 | 14.50× / 41.80× | 14.75× / 30.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 | 0 | 13.48× / 32.71× | 14.51× / 32.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 | 3 | 15.72× / 52.19× | 15.46× / 39.55× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.16× / 36.42× | 5.56× / 29.16× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.54× / 35.09× | 6.89× / 30.13× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 9.92× / 32.94× | 8.19× / 30.27× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 | 0 | 5.81× / — | 6.12× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 3 | 0 | 11.11× / 35.09× | 9.12× / 33.04× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 9.11× / — | 8.96× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 | 0 | 14.14× / 38.26× | 11.85× / 37.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 | 0 | 0.28× / 0.46× | 0.29× / 0.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 | 0 | 3.70× / 7.79× | 3.30× / 8.03× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 55.08× / 85.05× | 41.07× / 80.37× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.34× / 84.17× | 35.19× / 84.33× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 47.61× / 101.34× | 36.61× / 91.46× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 52.19× / 113.11× | 50.79× / 99.27× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 48.99× / 83.16× | 48.21× / 96.45× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.99× / 115.99× | 49.64× / 113.22× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.20× / 26.36× | 4.74× / 23.69× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.15× / 17.98× | 2.52× / 16.66× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 | 0 | 5.68× / 24.64× | 5.69× / 26.01× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 | 0 | 6.54× / 27.68× | 6.45× / 24.66× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 | 0 | 7.44× / 24.61× | 6.25× / 27.96× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 | 0 | 23.61× / 30.33× | 21.48× / 27.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 75 / 21 | 0 | 9.76× / 253.74× | 7.90× / 24.30× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 11.14× / 41.38× | 10.47× / 28.69× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 9.74× / 41.35× | 8.82× / 34.38× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 8.49× / 42.27× | 8.32× / 33.26× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 17.81× / 38.87× | 17.18× / 40.83× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 4 / 1 | 0 | 18.15× / 36.85× | 20.19× / 35.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 19 | 0 | 11.30× / 29.99× | 9.97× / 27.70× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 | 0 | 6.41× / 14.07× | 6.37× / 15.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 | 0 | 9.72× / 32.25× | 9.93× / 31.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 | 0 | 4.01× / 17.66× | 3.94× / 17.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 | 0 | 3.57× / 11.84× | 3.89× / 13.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 | 0 | 6.01× / 25.29× | 6.93× / 26.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 | 0 | 6.52× / 22.14× | 7.15× / 22.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 18.17× / 15.88× | 17.21× / 15.22× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 | 0 | 2.44× / 3.32× | 2.09× / 3.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | ip | Supported subset | 11 / 0 | 0 | 2.31× / 4.91× | 2.62× / 5.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 | 0 | 1.35× / 5.52× | 1.44× / 6.06× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 | 0 | 1.36× / 5.62× | 1.38× / 5.78× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 | 0 | 1.41× / 5.29× | 1.74× / 5.56× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.42× / 17.66× | 3.68× / 18.71× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.81× / 9.27× | 2.08× / 8.00× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 | 0 | 9.52× / 21.16× | 8.51× / 19.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 | 0 | 9.29× / 17.83× | 9.99× / 19.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 | 0 | 5.84× / 15.34× | 5.69× / 12.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| isdefault | isdefault | Supported subset | 6 / 3 | 0 | 8.32× / 36.60× | 7.21× / 30.64× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 | 0 | 1.78× / 13.16× | 2.05× / 11.68× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 | 0 | 2.71× / 13.35× | 3.06× / 13.26× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 | 0 | 1.80× / 13.31× | 2.00× / 11.92× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 | 0 | 2.61× / 12.29× | 2.92× / 12.56× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 | 0 | 1.30× / 4.54× | 1.28× / 5.04× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 | 0 | 1.94× / 9.15× | 2.00× / 9.86× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 | 0 | 1.38× / 10.84× | 1.55× / 11.16× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 | 0 | 1.81× / 7.64× | 1.84× / 8.00× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 | 0 | 1.26× / 4.77× | 1.31× / 5.21× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 | 0 | 11.89× / 26.75× | 12.01× / 28.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 28 / 15 | 0 | 1.79× / 1.37× | 1.81× / 1.32× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 | 0 | 15.10× / 18.27× | 15.48× / 20.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 | 0 | 16.67× / 29.42× | 13.27× / 26.94× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 12 | 2 | 8.82× / 41.78× | 7.95× / 25.95× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 | 0 | 14.60× / 32.46× | 12.48× / 34.58× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.05× / 27.28× | 5.68× / 24.78× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.86× / 38.51× | 7.61× / 26.44× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 12.59× / 40.11× | 9.63× / 34.06× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 9.47× / 37.61× | 8.52× / 32.68× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.31× / 37.68× | 7.84× / 31.98× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 | 0 | 14.32× / 29.62× | 14.28× / 26.68× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 | 0 | 5.22× / 31.27× | 4.65× / 28.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 | 0 | 9.41× / 33.36× | 8.75× / 27.68× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 | 0 | 16.43× / 39.80× | 15.77× / 33.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 | 0 | 13.49× / 32.13× | 12.40× / 34.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.49× / 32.28× | 5.10× / 27.69× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 | 0 | 15.40× / 48.47× | 14.75× / 31.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 | 0 | 9.46× / 34.49× | 8.79× / 29.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 | 0 | 17.88× / 44.49× | 14.23× / 42.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 | 0 | 10.20× / 36.19× | 7.71× / 32.66× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 | 0 | 7.18× / 25.30× | 6.64× / 25.21× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 3 | 0 | 9.41× / 38.42× | 8.66× / 29.85× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 9.69× / — | 9.10× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 9.86× / 42.66× | 8.98× / 31.56× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 6.71× / 28.45× | 7.01× / 24.46× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.47× / 38.91× | 10.48× / 33.70× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 18.98× / 42.61× | 14.65× / 32.65× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 140 / 24 | 0 | 6.70× / 52.32× | 6.68× / 36.92× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.97× / — | 4.13× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 5.60× / 42.40× | 6.51× / 30.99× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 9.86× / 37.57× | 11.32× / 28.28× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 6.31× / 22.00× | 6.33× / 23.96× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 | 0 | 2.00× / 2.49× | 2.21× / 2.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 23 / 7 | 0 | 7.42× / 29.57× | 7.27× / 26.80× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 | 0 | 1.06× / 1.43× | 1.40× / 1.30× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.33× / 41.52× | 18.08× / 36.84× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 239 / 94 | 2 | 11.71× / 32.04× | 9.29× / 32.28× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 52.69× / 88.03× | 39.76× / 78.61× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 45.55× / 80.49× | 33.93× / 80.77× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 40.14× / 74.76× | 29.87× / 80.17× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 60.97× / 127.27× | 43.00× / 100.75× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 41.12× / 72.08× | 38.94× / 90.25× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 37.62× / 73.56× | 31.69× / 72.25× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 7 / 1 | 0 | 3.74× / 12.68× | 3.67× / 11.76× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 | 0 | 3.08× / 18.73× | 3.03× / 18.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 | 0 | 14.80× / 30.61× | 17.55× / 32.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 | 0 | 14.64× / 29.51× | 14.42× / 30.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 | 0 | 6.46× / 12.54× | 5.93× / 12.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 | 0 | 15.29× / 32.68× | 16.04× / 32.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 | 0 | 14.59× / 23.54× | 15.39× / 25.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 | 0 | 14.41× / 24.66× | 14.49× / 27.41× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 38.63× / 83.13× | 31.86× / 72.93× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 | 0 | 19.79× / 52.72× | 19.00× / 56.61× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 | 0 | 17.66× / 33.10× | 17.71× / 25.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 7.62× / 35.03× | 7.01× / 36.08× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.79× / 34.91× | 5.65× / 27.72× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 | 0 | 1.32× / 6.09× | 1.32× / 5.35× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 | 0 | 1.25× / 5.32× | 1.38× / 5.77× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 | 0 | 1.23× / 3.06× | 1.26× / 3.47× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 | 0 | 15.48× / 36.12× | 14.49× / 34.39× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 | 0 | 13.70× / 35.64× | 16.24× / 35.00× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 | 0 | 17.09× / 33.55× | 13.12× / 32.23× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 | 0 | 1.07× / 0.94× | 0.99× / 1.03× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 | 0 | 1.39× / 5.62× | 1.30× / 5.34× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 | 0 | 1.21× / 5.35× | 1.49× / 4.56× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 | 0 | 1.39× / 3.78× | 1.29× / 3.32× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ulid | ulid | Supported subset | 10 / 0 | 0 | 6.21× / 15.35× | 5.89× / 14.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 39 / 30 | 0 | 19.84× / 40.57× | 19.31× / 36.01× | Scalar or scalar-pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | unix_addr | Supported subset | 2 / 0 | 0 | 7.32× / — | 6.41× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.30× / 34.71× | 5.83× / 32.82× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 | 0 | 1.37× / 3.03× | 1.35× / 2.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 | 0 | 1.29× / 2.71× | 1.38× / 2.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 | 0 | 14.93× / 43.04× | 13.17× / 33.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | uuid | Supported subset | 9 / 3 | 0 | 7.76× / 29.74× | 7.56× / 26.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 | 0 | 6.98× / 22.46× | 7.91× / 19.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 | 0 | 7.55× / 20.56× | 7.46× / 18.83× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.27× / 22.69× | 10.76× / 22.11× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.15× / 21.38× | 11.05× / 22.55× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 | 0 | 6.51× / 14.20× | 6.48× / 13.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 | 0 | 6.53× / 15.75× | 6.27× / 14.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 | 0 | 7.83× / 35.20× | 7.18× / 31.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **98.25%** of runtime statements. The union with the new upstream and core tests covers **98.60%** (5 additional statements out of 1425). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 16168.00 | 1.03× | 5 | True |
| Rules/timezone/valid/AllIssues | 14081.00 | 0.99× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 3955.00 | 0.29× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1453.00 | 0.59× | 0 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 816.80 | 1.30× | 0 | True |
| Rules/json/invalid/AllIssues | 730.00 | 1.32× | 10 | True |
| Rules/btc_addr/valid/AllIssues | 571.30 | 2.54× | 0 | False |
| Rules/origin/valid/AllIssues | 321.30 | 2.21× | 1 | True |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 172.80 | 16.93× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 168.30 | 10.12× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 128.80 | 35.09× | 3 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 127.80 | 9.79× | 1 | False |
| TestKeys/valid/AllIssues | 118.50 | 14.01× | 0 | False |
| TestMapDiveValidation/invalid/AllIssues | 116.10 | 13.65× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 113.40 | 12.03× | 1 | False |
| TestMapStructNamespace/invalid/AllIssues | 103.30 | 13.32× | 1 | False |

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
  --milestone 'Enum rules' /tmp/upstream-cases-enums.json \
  --milestone 'Format rules' /tmp/upstream-cases-formats.json \
  --milestone 'Text and encoding rules' /tmp/upstream-cases-encodings.json \
  --milestone 'Color, checksum, and identifier rules' /tmp/upstream-cases-identifiers.json \
  --milestone 'Service and account rules' /tmp/upstream-cases-network.json \
  --milestone 'Country, currency, and postcode rules' /tmp/upstream-cases-codes.json \
  --milestone 'Field text, default, checksum, and time zone rules' /tmp/upstream-cases-defaults.json \
  --history docs/upstream-matrix.md \
  --current-label 'Socket address, cross-struct, and unique rules' \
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
| TestCrossStructLteFieldValidation | 3 | 7 | 22 | 1 | 5 |
| TestCrossStructLtFieldValidation | 3 | 6 | 16 | 1 | 5 |
| TestCrossStructGteFieldValidation | 3 | 7 | 22 | 1 | 5 |
| TestCrossStructGtFieldValidation | 3 | 6 | 16 | 1 | 5 |
| TestCrossStructNeFieldValidation | 11 | 6 | 6 | 1 | 6 |
| TestCrossStructEqFieldValidation | 11 | 6 | 6 | 1 | 6 |
| TestCrossNamespaceFieldValidation | 0 | 0 | 0 | 0 | 0 |
| TestExistsValidation | 0 | 2 | 2 | 0 | 0 |
| TestSQLValue2Validation | 0 | 0 | 0 | 0 | 6 |
| TestSQLValueValidation | 0 | 0 | 0 | 0 | 7 |
| TestMACValidation | 7 | 0 | 0 | 0 | 0 |
| TestIPValidation | 11 | 0 | 0 | 0 | 0 |
| TestIPv6Validation | 10 | 0 | 0 | 0 | 0 |
| TestIPv4Validation | 10 | 0 | 0 | 0 | 0 |
| TestCIDRValidation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv6Validation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv4Validation | 20 | 0 | 0 | 0 | 0 |
| TestTCPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestTCP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestTCP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUDP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIPAddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIP6AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestIP4AddrValidation | 6 | 0 | 0 | 0 | 0 |
| TestUnixAddrValidation | 2 | 0 | 0 | 0 | 0 |
| TestUnixDomainSocketExistsValidation | 0 | 0 | 0 | 0 | 5 |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 9 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 20 |
| TestMapDiveValidation | 2 | 5 | 5 | 8 | 4 |
| TestArrayDiveValidation | 2 | 9 | 9 | 26 | 9 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 5 | 0 | 0 | 0 | 0 |
| TestLongitudeValidation | 10 | 0 | 0 | 0 | 1 |
| TestLatitudeValidation | 10 | 0 | 0 | 0 | 1 |
| TestDataURIValidation | 11 | 0 | 0 | 0 | 0 |
| TestMultibyteValidation | 10 | 0 | 0 | 0 | 0 |
| TestPrintableASCIIValidation | 11 | 0 | 0 | 0 | 2 |
| TestASCIIValidation | 10 | 0 | 0 | 0 | 2 |
| TestUUID5Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDValidation | 9 | 0 | 0 | 0 | 5 |
| TestUUID5RFC4122Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4RFC4122Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3RFC4122Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDRFC4122Validation | 8 | 0 | 0 | 0 | 0 |
| TestULIDValidation | 10 | 0 | 0 | 0 | 0 |
| TestMD4Validation | 6 | 0 | 0 | 0 | 0 |
| TestMD5Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA256Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA384Validation | 6 | 0 | 0 | 0 | 0 |
| TestSHA512Validation | 6 | 0 | 0 | 0 | 0 |
| TestRIPEMD128Validation | 6 | 0 | 0 | 0 | 0 |
| TestRIPEMD160Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER128Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER160Validation | 6 | 0 | 0 | 0 | 0 |
| TestTIGER192Validation | 6 | 0 | 0 | 0 | 0 |
| TestISBNValidation | 10 | 0 | 0 | 0 | 0 |
| TestISBN13Validation | 9 | 0 | 0 | 0 | 0 |
| TestISBN10Validation | 10 | 0 | 0 | 0 | 0 |
| TestISSNValidation | 7 | 0 | 0 | 0 | 0 |
| TestExcludesRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestExcludesAllValidation | 2 | 2 | 2 | 0 | 3 |
| TestExcludesValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsAnyValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsValidation | 2 | 2 | 2 | 0 | 0 |
| TestIsNeFieldValidation | 9 | 6 | 5 | 1 | 10 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsNeIgnoreCaseValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsEqFieldValidation | 9 | 6 | 5 | 1 | 11 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsEqIgnoreCaseValidation | 2 | 0 | 0 | 0 | 1 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 12 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 12 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 7 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 11 |
| TestBase32Validation | 7 | 0 | 0 | 0 | 0 |
| TestBase64Validation | 4 | 0 | 0 | 0 | 0 |
| TestBase64URLValidation | 13 | 0 | 0 | 0 | 0 |
| TestBase64RawURLValidation | 13 | 0 | 0 | 0 | 0 |
| TestFileValidation | 0 | 0 | 0 | 0 | 5 |
| TestImageValidation | 0 | 0 | 0 | 0 | 7 |
| TestMIMETypeValidation | 0 | 0 | 0 | 0 | 10 |
| TestFilePathValidation | 0 | 0 | 0 | 0 | 6 |
| TestEthereumAddressValidation | 16 | 0 | 0 | 0 | 0 |
| TestEthereumAddressChecksumValidation | 13 | 0 | 0 | 0 | 0 |
| TestBitcoinAddressValidation | 79 | 0 | 0 | 0 | 0 |
| TestBitcoinBech32AddressValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoStructLevelValidation | 0 | 0 | 0 | 4 | 16 |
| TestStructOnlyValidation | 0 | 0 | 3 | 9 | 16 |
| TestGtField | 12 | 12 | 14 | 24 | 18 |
| TestLtField | 11 | 12 | 14 | 24 | 16 |
| TestFieldContains | 3 | 2 | 0 | 0 | 4 |
| TestFieldExcludes | 3 | 2 | 0 | 0 | 4 |
| TestContainsAndExcludes | 0 | 2 | 0 | 0 | 4 |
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
| TestUrl | 44 | 0 | 0 | 0 | 1 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 1 |
| TestHttpsUrl | 42 | 0 | 0 | 0 | 1 |
| TestUri | 33 | 0 | 0 | 0 | 1 |
| TestOrigin | 75 | 0 | 0 | 0 | 1 |
| TestOrTag | 0 | 0 | 0 | 0 | 14 |
| TestCmyk | 7 | 0 | 0 | 0 | 1 |
| TestHsla | 8 | 0 | 0 | 0 | 1 |
| TestHsl | 6 | 0 | 0 | 0 | 1 |
| TestRgba | 8 | 0 | 0 | 0 | 1 |
| TestRgb | 7 | 0 | 0 | 0 | 1 |
| TestE164 | 9 | 0 | 0 | 0 | 0 |
| TestEmail | 16 | 0 | 0 | 0 | 1 |
| TestHexColor | 4 | 0 | 0 | 0 | 1 |
| TestHexadecimal | 4 | 0 | 0 | 0 | 1 |
| TestNumber | 8 | 0 | 0 | 0 | 1 |
| TestNumeric | 8 | 0 | 0 | 0 | 1 |
| TestBoolean | 6 | 0 | 0 | 0 | 2 |
| TestAlphaNumeric | 2 | 0 | 0 | 0 | 1 |
| TestAlpha | 5 | 0 | 0 | 0 | 1 |
| TestAlphaSpace | 4 | 0 | 0 | 0 | 1 |
| TestAlphaNumericSpace | 12 | 0 | 0 | 0 | 2 |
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
| TestHostnameRFC952Validation | 26 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123Validation | 31 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 25 | 0 | 0 | 0 | 0 |
| TestIsDefault | 0 | 4 | 6 | 0 | 3 |
| TestUniqueValidation | 36 | 0 | 0 | 0 | 17 |
| TestUniqueValidationStructSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationStructPtrSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationNilPtrSlice | 3 | 0 | 0 | 0 | 13 |
| TestHTMLValidation | 9 | 0 | 0 | 0 | 0 |
| TestHTMLEncodedValidation | 16 | 0 | 0 | 0 | 0 |
| TestURLEncodedValidation | 11 | 0 | 0 | 0 | 0 |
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
| TestJSONValidation | 28 | 0 | 0 | 0 | 15 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 9 | 9 | 0 | 0 |
| Test_port_validator | 0 | 23 | 23 | 0 | 6 |
| Test_port_validator_unsupported_types | 0 | 0 | 0 | 0 | 4 |
| TestLowercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestUppercaseValidation | 3 | 0 | 0 | 0 | 1 |
| TestDatetimeValidation | 2 | 0 | 0 | 0 | 1 |
| TestIsIso3166Alpha2Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha2EUValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsIso31662Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3EUValidation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericValidation | 6 | 0 | 0 | 0 | 1 |
| TestIsIso3166AlphaNumericEUValidation | 4 | 0 | 0 | 0 | 1 |
| TestCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestEUCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestIsIso4217Validation | 12 | 0 | 0 | 0 | 0 |
| TestIsIso4217NumericValidation | 11 | 0 | 0 | 0 | 0 |
| TestTimeZoneValidation | 5 | 0 | 0 | 0 | 1 |
| TestDurationType | 0 | 2 | 2 | 0 | 0 |
| TestBCP47LanguageTagValidation | 0 | 0 | 0 | 0 | 10 |
| TestBCP47StrictLanguageTagValidation | 0 | 0 | 0 | 0 | 66 |
| TestBicIso2014FormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestBicIso2022FormatValidation | 43 | 0 | 0 | 0 | 0 |
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 13 | 0 | 0 | 0 | 0 |
| TestRFC1035LabelFormatValidation | 11 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2 | 7 | 0 | 0 | 0 | 2 |
| TestPostCodeByIso3166Alpha2Field | 0 | 0 | 0 | 0 | 18 |
| TestPostCodeByIso3166Alpha2Field_WrongField | 0 | 0 | 0 | 0 | 2 |
| TestPostCodeByIso3166Alpha2Field_MissingParam | 0 | 0 | 0 | 0 | 2 |
| TestPostCodeByIso3166Alpha2Field_InvalidKind | 0 | 0 | 0 | 0 | 1 |
| TestValidate_ValidateMapCtx | 0 | 0 | 0 | 0 | 0 |
| TestValidate_ValidateMapCtxWithKeys | 0 | 0 | 0 | 0 | 0 |
| TestValidateMapWithCrossFieldValidators | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKey | 0 | 0 | 0 | 0 | 0 |
| TestValidate_VarWithKeyCtx | 0 | 0 | 0 | 0 | 0 |
| TestMongoDBObjectIDFormatValidation | 6 | 0 | 0 | 0 | 0 |
| TestMongoDBConnectionStringFormatValidation | 23 | 0 | 0 | 0 | 0 |
| TestSpiceDBValueFormatValidation | 37 | 0 | 0 | 0 | 0 |
| TestCreditCardFormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestLuhnChecksumValidation | 16 | 0 | 0 | 0 | 0 |
| TestMultiOrOperatorGroup | 0 | 0 | 0 | 0 | 20 |
| TestCronExpressionValidation | 17 | 0 | 0 | 0 | 0 |
| TestNestedStructValidation | 0 | 6 | 6 | 0 | 17 |
| TestTimeRequired | 0 | 1 | 1 | 0 | 0 |
| TestOmitNilAndRequired | 0 | 0 | 20 | 40 | 6 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 7 | 0 | 0 | 0 | 0 |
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
