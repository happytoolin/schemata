# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **2691 cases across 139 upstream tag names** from 196 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1192 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 355 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 795 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 349 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**2669 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |
| OR assertions | 35 | 12 | 5 | 23 | 4 |
| mongodb_connection_string | 23 | 23 | 0 | 0 | 1 |
| validateFn | 22 | 10 | 10 | 12 | 1 |
| btc_addr_bech32 | 20 | 20 | 0 | 0 | 1 |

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
| dive/invalid | 32.78 | 1054.00 | 32.15× | 1 / 19 |
| dive/valid | 4.04 | 535.50 | 132.42× | 0 / 11 |
| empty | 1.96 | 35.80 | 18.27× | 0 / 0 |
| integer_bounds/high | 3.23 | 522.70 | 161.63× | 0 / 8 |
| integer_bounds/low | 3.24 | 512.50 | 158.18× | 0 / 8 |
| integer_bounds/valid | 2.56 | 138.80 | 54.11× | 0 / 1 |
| length/invalid | 5.10 | 447.70 | 87.72× | 0 / 8 |
| length/valid | 7.25 | 123.10 | 16.97× | 0 / 1 |
| multiple_rules/valid | 5.67 | 202.10 | 35.64× | 0 / 1 |
| nested/invalid | 5.65 | 1405.00 | 248.85× | 0 / 21 |
| nested/nil | 3.48 | 377.40 | 108.57× | 0 / 6 |
| nested/valid | 3.12 | 509.50 | 163.51× | 0 / 8 |
| required_pointers/nil | 4.78 | 1038.00 | 217.20× | 0 / 16 |
| required_pointers/zero | 2.83 | 337.40 | 119.43× | 0 / 6 |
| required_slice/nil | 3.37 | 428.50 | 127.04× | 0 / 8 |
| required_slice/valid | 2.60 | 129.30 | 49.83× | 0 / 1 |
| required_values/invalid | 4.84 | 1232.00 | 254.34× | 0 / 22 |
| required_values/valid | 2.67 | 226.90 | 84.95× | 0 / 3 |
| siblings/invalid | 3.08 | 570.50 | 185.41× | 0 / 11 |
| siblings/valid | 2.72 | 253.90 | 93.38× | 0 / 4 |
| slice_bounds/empty | 3.10 | 519.30 | 167.57× | 0 / 8 |
| slice_bounds/long | 2.94 | 481.40 | 164.02× | 0 / 8 |
| slice_bounds/valid | 2.65 | 166.50 | 62.90× | 0 / 1 |
| string_bounds/empty | 5.03 | 514.10 | 102.19× | 0 / 8 |
| string_bounds/long | 9.57 | 529.10 | 55.29× | 0 / 8 |
| string_bounds/valid | 6.90 | 145.20 | 21.06× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 10.86 | 790.70 | 72.81× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.32 | 558.10 | 76.30× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 8.32 | 228.60 | 27.48× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 7.53 | 231.00 | 30.67× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 136.60 | 4325.00 | 31.66× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 7.75 | 3135.00 | 404.67× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 50.13 | 1430.00 | 28.53× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.50 | 1030.00 | 137.39× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 8.85 | 655.80 | 74.07× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.93 | 395.40 | 57.02× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.42 | 94.15 | 11.18× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.61 | 93.39 | 14.12× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 11.65 | 727.00 | 62.40× | 0 / 12 |
| TestChangeTag/invalid/Check | 8.58 | 435.50 | 50.76× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 10.52 | 141.20 | 13.42× | 0 / 1 |
| TestChangeTag/valid/Check | 9.27 | 132.70 | 14.31× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 35.32 | 796.00 | 22.54× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 32.64 | 543.00 | 16.64× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 22.76 | 249.80 | 10.98× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 20.91 | 235.90 | 11.28× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 11.56 | 765.20 | 66.19× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 10.58 | 527.00 | 49.81× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 11.14 | 215.00 | 19.30× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 10.00 | 237.80 | 23.78× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 12.00 | 759.80 | 63.32× | 0 / 14 |
| TestContainsValidation/invalid/Check | 10.12 | 490.70 | 48.49× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 11.61 | 224.00 | 19.29× | 0 / 3 |
| TestContainsValidation/valid/Check | 9.91 | 203.10 | 20.49× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 12.10 | 1275.00 | 105.37× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.00 | 905.50 | 100.63× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 10.05 | 600.70 | 59.77× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 9.33 | 595.30 | 63.78× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.39 | 1175.00 | 103.16× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 7.30 | 946.40 | 129.63× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 9.64 | 572.20 | 59.38× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 8.20 | 626.70 | 76.46× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 11.97 | 2242.00 | 187.30× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.22 | 1378.00 | 190.96× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 7.42 | 96.56 | 13.01× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 6.56 | 86.47 | 13.19× | 0 / 0 |
| TestDurationType/valid/AllIssues | 8.54 | 163.70 | 19.16× | 0 / 1 |
| TestDurationType/valid/Check | 7.06 | 169.10 | 23.94× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 9.93 | 762.50 | 76.83× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 7.04 | 480.30 | 68.20× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 9.37 | 205.70 | 21.96× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 7.35 | 212.20 | 28.86× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 8.74 | 784.80 | 89.79× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 7.61 | 470.10 | 61.74× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 8.17 | 219.30 | 26.84× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 6.57 | 205.50 | 31.28× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 8.47 | 1044.00 | 123.27× | 0 / 16 |
| TestExcludedIf/invalid/Check | 8.25 | 865.10 | 104.91× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 9.36 | 479.30 | 51.21× | 0 / 5 |
| TestExcludedIf/valid/Check | 8.04 | 523.30 | 65.10× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 9.39 | 1057.00 | 112.52× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.45 | 810.20 | 108.82× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 8.33 | 408.00 | 48.96× | 0 / 4 |
| TestExcludedUnless/valid/Check | 8.05 | 447.50 | 55.60× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 14.34 | 5935.00 | 413.88× | 0 / 64 |
| TestExcludedWith/invalid/Check | 6.97 | 5405.00 | 775.58× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 8.92 | 3542.00 | 397.22× | 0 / 30 |
| TestExcludedWith/valid/Check | 6.92 | 3274.00 | 472.92× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 16.72 | 6881.00 | 411.54× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.56 | 7552.00 | 999.21× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 8.55 | 3362.00 | 393.22× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 6.98 | 3399.00 | 487.17× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 14.85 | 5866.00 | 395.02× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.04 | 5158.00 | 732.25× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 8.96 | 2821.00 | 314.74× | 0 / 29 |
| TestExcludedWithout/valid/Check | 6.57 | 3007.00 | 457.41× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 15.51 | 7484.00 | 482.53× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.13 | 6690.00 | 937.63× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.44 | 3342.00 | 353.95× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 6.47 | 3321.00 | 513.13× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 22.96 | 744.80 | 32.44× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 19.43 | 519.10 | 26.72× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 33.95 | 210.20 | 6.19× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 32.52 | 233.70 | 7.19× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 12.23 | 806.60 | 65.95× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 10.11 | 482.60 | 47.73× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 10.52 | 222.10 | 21.11× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 9.87 | 216.10 | 21.89× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 12.45 | 766.40 | 61.56× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 10.42 | 481.60 | 46.22× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 11.37 | 213.10 | 18.74× | 0 / 3 |
| TestExcludesValidation/valid/Check | 10.09 | 207.00 | 20.52× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 9.86 | 639.70 | 64.88× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.15 | 323.60 | 45.28× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 8.86 | 119.20 | 13.45× | 0 / 2 |
| TestExistsValidation/valid/Check | 6.99 | 123.70 | 17.70× | 0 / 2 |
| TestGtField/invalid/AllIssues | 21.86 | 914.80 | 41.85× | 0 / 16 |
| TestGtField/invalid/Check | 19.48 | 647.70 | 33.25× | 0 / 11 |
| TestGtField/valid/AllIssues | 21.24 | 386.10 | 18.18× | 0 / 4 |
| TestGtField/valid/Check | 20.35 | 382.70 | 18.81× | 0 / 4 |
| TestGteField/invalid/AllIssues | 26.21 | 961.70 | 36.69× | 0 / 16 |
| TestGteField/invalid/Check | 22.66 | 656.70 | 28.98× | 0 / 11 |
| TestGteField/valid/AllIssues | 19.99 | 370.80 | 18.55× | 0 / 4 |
| TestGteField/valid/Check | 18.51 | 375.10 | 20.26× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 80.01 | 3135.00 | 39.18× | 2 / 46 |
| TestInterfaceErrValidation/invalid/Check | 6.90 | 1807.00 | 261.73× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 7.89 | 204.90 | 25.95× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.17 | 213.10 | 29.73× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 10.10 | 847.80 | 83.94× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.72 | 592.80 | 67.96× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.27 | 335.70 | 36.20× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 7.66 | 309.60 | 40.41× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 10.47 | 750.80 | 71.71× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 7.29 | 432.10 | 59.29× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 9.00 | 132.40 | 14.72× | 0 / 1 |
| TestIsEqValidation/valid/Check | 7.79 | 130.90 | 16.80× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 20.49 | 670.50 | 32.72× | 0 / 12 |
| TestIsGt/invalid/Check | 19.34 | 436.60 | 22.57× | 0 / 7 |
| TestIsGt/valid/AllIssues | 21.56 | 185.70 | 8.61× | 0 / 1 |
| TestIsGt/valid/Check | 17.81 | 175.00 | 9.83× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 25.64 | 758.40 | 29.58× | 0 / 12 |
| TestIsGte/invalid/Check | 25.77 | 463.40 | 17.98× | 0 / 7 |
| TestIsGte/valid/AllIssues | 17.12 | 166.40 | 9.72× | 0 / 1 |
| TestIsGte/valid/Check | 16.81 | 155.00 | 9.22× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 19.34 | 642.60 | 33.23× | 0 / 12 |
| TestIsLt/invalid/Check | 18.26 | 418.00 | 22.89× | 0 / 7 |
| TestIsLt/valid/AllIssues | 18.30 | 166.60 | 9.10× | 0 / 1 |
| TestIsLt/valid/Check | 16.63 | 156.00 | 9.38× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 23.57 | 750.70 | 31.85× | 0 / 12 |
| TestIsLte/invalid/Check | 23.28 | 499.80 | 21.47× | 0 / 7 |
| TestIsLte/valid/AllIssues | 18.51 | 184.70 | 9.98× | 0 / 1 |
| TestIsLte/valid/Check | 15.63 | 168.90 | 10.81× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 10.37 | 976.80 | 94.19× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 7.50 | 656.90 | 87.54× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 10.17 | 294.70 | 28.98× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 7.54 | 323.70 | 42.95× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.03 | 684.80 | 68.28× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 7.79 | 424.40 | 54.48× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 8.91 | 140.10 | 15.72× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.95 | 131.10 | 16.49× | 0 / 1 |
| TestKeys/invalid/AllIssues | 194.10 | 2838.00 | 14.62× | 1 / 38 |
| TestKeys/invalid/Check | 30.78 | 2796.00 | 90.84× | 0 / 37 |
| TestKeys/valid/AllIssues | 118.40 | 1623.00 | 13.71× | 0 / 22 |
| TestKeys/valid/Check | 117.30 | 1562.00 | 13.32× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 10.38 | 740.50 | 71.34× | 0 / 12 |
| TestLenValidation/invalid/Check | 7.83 | 476.40 | 60.81× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 10.46 | 125.70 | 12.02× | 0 / 1 |
| TestLenValidation/valid/Check | 8.31 | 119.20 | 14.34× | 0 / 1 |
| TestLookup/valid/AllIssues | 8.32 | 539.30 | 64.80× | 0 / 8 |
| TestLookup/valid/Check | 7.61 | 586.90 | 77.13× | 0 / 8 |
| TestLtField/invalid/AllIssues | 22.95 | 839.50 | 36.58× | 0 / 16 |
| TestLtField/invalid/Check | 13.45 | 703.10 | 52.28× | 0 / 11 |
| TestLtField/valid/AllIssues | 20.24 | 392.90 | 19.41× | 0 / 4 |
| TestLtField/valid/Check | 20.58 | 372.80 | 18.11× | 0 / 4 |
| TestLteField/invalid/AllIssues | 26.24 | 1111.00 | 42.34× | 0 / 16 |
| TestLteField/invalid/Check | 14.49 | 686.30 | 47.36× | 0 / 11 |
| TestLteField/valid/AllIssues | 20.32 | 407.60 | 20.06× | 0 / 4 |
| TestLteField/valid/Check | 17.81 | 359.90 | 20.21× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 122.30 | 1561.00 | 12.76× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 45.53 | 1421.00 | 31.21× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 65.39 | 1487.00 | 22.74× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 53.01 | 1423.00 | 26.84× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 48.01 | 504.70 | 10.51× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 54.76 | 511.70 | 9.34× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 108.60 | 919.70 | 8.47× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 42.39 | 852.30 | 20.11× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 45.63 | 554.50 | 12.15× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 45.15 | 537.20 | 11.90× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.32 | 182.50 | 16.12× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 12.29 | 165.70 | 13.48× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 130.00 | 1421.00 | 10.93× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 41.85 | 1235.00 | 29.51× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 80.02 | 901.60 | 11.27× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 85.68 | 885.00 | 10.33× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 56.85 | 890.30 | 15.66× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 39.57 | 727.60 | 18.39× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 51.26 | 475.20 | 9.27× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 48.48 | 516.70 | 10.66× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 87.29 | 968.20 | 11.09× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 40.74 | 865.20 | 21.24× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 49.88 | 558.40 | 11.19× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 52.44 | 499.80 | 9.53× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 37.94 | 418.00 | 11.02× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 41.34 | 389.00 | 9.41× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 85.80 | 725.60 | 8.46× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 38.67 | 706.40 | 18.27× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 44.37 | 546.50 | 12.32× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 47.34 | 505.20 | 10.67× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 105.50 | 1037.00 | 9.83× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 45.70 | 879.70 | 19.25× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 92.09 | 942.90 | 10.24× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 46.31 | 857.70 | 18.52× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 43.39 | 618.40 | 14.25× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 45.65 | 568.10 | 12.44× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 88.93 | 1396.00 | 15.70× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 38.46 | 1103.00 | 28.68× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 92.30 | 983.50 | 10.66× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 37.90 | 976.00 | 25.75× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 117.10 | 1459.00 | 12.46× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 52.14 | 1346.00 | 25.82× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 90.43 | 1025.00 | 11.33× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 38.96 | 940.50 | 24.14× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 10.02 | 705.50 | 70.41× | 0 / 12 |
| TestMaxValidation/invalid/Check | 7.34 | 453.40 | 61.75× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 8.66 | 147.10 | 16.99× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.48 | 148.20 | 19.82× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.76 | 836.60 | 77.75× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 7.81 | 479.00 | 61.36× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 10.15 | 188.60 | 18.58× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 7.10 | 161.80 | 22.78× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.66 | 784.60 | 81.20× | 0 / 12 |
| TestMinValidation/invalid/Check | 7.60 | 467.00 | 61.42× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 9.23 | 139.30 | 15.09× | 0 / 1 |
| TestMinValidation/valid/Check | 7.89 | 140.20 | 17.77× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 62.39 | 1950.00 | 31.26× | 1 / 27 |
| TestNameNamespace/invalid/Check | 7.59 | 1270.00 | 167.28× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 10.39 | 812.10 | 78.16× | 0 / 12 |
| TestNameNamespace/valid/Check | 8.23 | 776.10 | 94.28× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 11.41 | 1003.00 | 87.91× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 8.19 | 642.60 | 78.49× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 9.40 | 438.70 | 46.69× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 7.95 | 465.10 | 58.47× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 10.52 | 676.40 | 64.30× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 6.97 | 330.60 | 47.46× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 8.63 | 178.90 | 20.73× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 7.47 | 165.90 | 22.21× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 13.26 | 767.80 | 57.90× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.25 | 607.20 | 53.97× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 26.01 | 221.90 | 8.53× | 0 / 1 |
| TestOmitZero/valid/Check | 25.52 | 215.20 | 8.43× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 10.73 | 514.70 | 47.97× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 7.56 | 429.30 | 56.82× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 9.82 | 108.50 | 11.05× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 8.14 | 97.82 | 12.01× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.02 | 708.80 | 70.74× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 7.45 | 492.00 | 66.02× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 9.67 | 172.10 | 17.79× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 7.66 | 168.30 | 21.97× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 11.05 | 794.30 | 71.88× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.85 | 501.00 | 63.85× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 9.28 | 80.24 | 8.64× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 8.06 | 74.79 | 9.27× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 8.27 | 177.70 | 21.50× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.93 | 165.70 | 20.88× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 10.40 | 4302.00 | 413.65× | 0 / 31 |
| TestRequiredIf/valid/Check | 9.89 | 4332.00 | 438.11× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 11.00 | 1261.00 | 114.64× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.40 | 915.30 | 123.76× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 9.81 | 1181.00 | 120.33× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 8.34 | 943.20 | 113.11× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 8.67 | 710.80 | 82.02× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 7.09 | 709.80 | 100.07× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 9.35 | 752.00 | 80.44× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.04 | 746.30 | 106.07× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 8.83 | 485.50 | 54.96× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 7.49 | 486.90 | 65.03× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 10.58 | 1096.00 | 103.59× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 6.45 | 856.60 | 132.72× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 9.30 | 652.80 | 70.22× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 7.96 | 580.90 | 72.99× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 10.02 | 611.40 | 61.02× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 7.22 | 346.10 | 47.93× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 8.50 | 100.40 | 11.81× | 0 / 1 |
| TestRequiredPtr/valid/Check | 7.01 | 107.80 | 15.39× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 9.25 | 1185.00 | 128.05× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.29 | 985.70 | 135.29× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 8.21 | 1552.00 | 188.95× | 0 / 14 |
| TestRequiredUnless/valid/Check | 7.98 | 1725.00 | 216.08× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 10.36 | 3361.00 | 324.42× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 7.45 | 3689.00 | 495.50× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 13.06 | 3331.00 | 255.05× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 8.21 | 2790.00 | 339.95× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.86 | 1317.00 | 111.05× | 0 / 11 |
| TestRequiredWithout/valid/Check | 8.11 | 1145.00 | 141.13× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 8.62 | 454.20 | 52.69× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 8.02 | 501.80 | 62.55× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 9.70 | 479.90 | 49.45× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 7.25 | 460.50 | 63.50× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.85 | 1032.00 | 104.82× | 0 / 15 |
| TestSkipUnless/invalid/Check | 8.61 | 726.20 | 84.38× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 9.81 | 4168.00 | 424.66× | 0 / 33 |
| TestSkipUnless/valid/Check | 8.75 | 3848.00 | 439.62× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 9.80 | 778.90 | 79.47× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 6.76 | 501.50 | 74.19× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 8.59 | 226.50 | 26.37× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 6.80 | 199.90 | 29.41× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.46 | 752.80 | 71.97× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 7.35 | 525.70 | 71.55× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 8.27 | 210.60 | 25.48× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.89 | 198.70 | 25.20× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 14.31 | 3799.00 | 265.48× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 7.59 | 2321.00 | 305.68× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 8.76 | 491.70 | 56.12× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 8.02 | 511.30 | 63.74× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 18.70 | 5795.00 | 309.89× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 7.32 | 3362.00 | 459.54× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 9.92 | 629.20 | 63.40× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 7.03 | 636.40 | 90.54× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 13.53 | 3918.00 | 289.58× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 7.02 | 2263.00 | 322.18× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 9.32 | 553.30 | 59.34× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 7.11 | 594.90 | 83.65× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 13.64 | 3685.00 | 270.16× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 6.88 | 2013.00 | 292.71× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 8.80 | 408.90 | 46.47× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 9.94 | 454.90 | 45.76× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 187.80 | 1924.00 | 10.24× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 77.19 | 2086.00 | 27.02× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 94.76 | 1528.00 | 16.12× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 88.35 | 1457.00 | 16.49× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 9.98 | 706.60 | 70.78× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.32 | 401.30 | 54.81× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 11.00 | 644.60 | 58.60× | 0 / 12 |
| TestTranslations/invalid/Check | 8.15 | 442.10 | 54.26× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 10.87 | 842.30 | 77.49× | 0 / 12 |
| TestValuerInterface/invalid/Check | 7.14 | 497.80 | 69.72× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 9.53 | 291.20 | 30.55× | 0 / 3 |
| TestValuerInterface/valid/Check | 7.17 | 295.40 | 41.19× | 0 / 3 |
| Test_port_validator/invalid/AllIssues | 9.36 | 630.70 | 67.42× | 0 / 12 |
| Test_port_validator/invalid/Check | 6.17 | 416.60 | 67.50× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 8.45 | 116.40 | 13.78× | 0 / 1 |
| Test_port_validator/valid/Check | 7.50 | 117.80 | 15.70× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 9.43 | 328.20 | 34.82× | 0 / 3 |
| eq/invalid/Check | 7.67 | 311.40 | 40.61× | 0 / 3 |
| eq/valid/AllIssues | 8.32 | 81.10 | 9.75× | 0 / 0 |
| eq/valid/Check | 7.33 | 77.14 | 10.52× | 0 / 0 |
| eqfield/invalid/AllIssues | 9.11 | 309.10 | 33.94× | 0 / 3 |
| eqfield/invalid/Check | 7.71 | 278.60 | 36.11× | 0 / 3 |
| eqfield/valid/AllIssues | 9.62 | 73.51 | 7.64× | 0 / 0 |
| eqfield/valid/Check | 7.45 | 65.05 | 8.73× | 0 / 0 |
| gt/invalid/AllIssues | 10.09 | 321.10 | 31.82× | 0 / 3 |
| gt/invalid/Check | 7.60 | 296.40 | 39.02× | 0 / 3 |
| gt/valid/AllIssues | 9.12 | 76.21 | 8.35× | 0 / 0 |
| gt/valid/Check | 6.98 | 73.15 | 10.48× | 0 / 0 |
| gte/invalid/AllIssues | 10.09 | 323.80 | 32.09× | 0 / 3 |
| gte/invalid/Check | 6.78 | 306.30 | 45.16× | 0 / 3 |
| gte/valid/AllIssues | 9.38 | 104.80 | 11.18× | 0 / 0 |
| gte/valid/Check | 8.25 | 96.31 | 11.68× | 0 / 0 |
| gtefield/invalid/AllIssues | 10.77 | 312.10 | 28.98× | 0 / 3 |
| gtefield/invalid/Check | 7.62 | 306.90 | 40.25× | 0 / 3 |
| gtefield/valid/AllIssues | 9.36 | 80.38 | 8.59× | 0 / 0 |
| gtefield/valid/Check | 7.64 | 65.35 | 8.55× | 0 / 0 |
| gtfield/invalid/AllIssues | 10.32 | 325.90 | 31.58× | 0 / 3 |
| gtfield/invalid/Check | 8.13 | 289.50 | 35.61× | 0 / 3 |
| gtfield/valid/AllIssues | 9.79 | 77.26 | 7.89× | 0 / 0 |
| gtfield/valid/Check | 8.36 | 68.07 | 8.14× | 0 / 0 |
| len/invalid/AllIssues | 10.50 | 308.50 | 29.38× | 0 / 3 |
| len/invalid/Check | 7.83 | 310.00 | 39.58× | 0 / 3 |
| len/valid/AllIssues | 9.44 | 78.01 | 8.26× | 0 / 0 |
| len/valid/Check | 7.99 | 79.30 | 9.92× | 0 / 0 |
| lt/invalid/AllIssues | 10.62 | 316.00 | 29.76× | 0 / 3 |
| lt/invalid/Check | 7.01 | 286.50 | 40.89× | 0 / 3 |
| lt/valid/AllIssues | 9.16 | 94.41 | 10.31× | 0 / 0 |
| lt/valid/Check | 7.29 | 91.48 | 12.55× | 0 / 0 |
| lte/invalid/AllIssues | 10.43 | 336.10 | 32.22× | 0 / 3 |
| lte/invalid/Check | 7.13 | 304.90 | 42.77× | 0 / 3 |
| lte/valid/AllIssues | 8.41 | 93.69 | 11.14× | 0 / 0 |
| lte/valid/Check | 7.84 | 84.41 | 10.77× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.06 | 301.00 | 29.92× | 0 / 3 |
| ltefield/invalid/Check | 7.44 | 263.20 | 35.38× | 0 / 3 |
| ltefield/valid/AllIssues | 8.70 | 71.97 | 8.27× | 0 / 0 |
| ltefield/valid/Check | 7.31 | 66.73 | 9.13× | 0 / 0 |
| ltfield/invalid/AllIssues | 9.91 | 310.30 | 31.30× | 0 / 3 |
| ltfield/invalid/Check | 6.93 | 313.70 | 45.29× | 0 / 3 |
| ltfield/valid/AllIssues | 9.21 | 71.25 | 7.73× | 0 / 0 |
| ltfield/valid/Check | 7.59 | 68.06 | 8.97× | 0 / 0 |
| max/invalid/AllIssues | 10.91 | 320.50 | 29.38× | 0 / 3 |
| max/invalid/Check | 7.19 | 309.40 | 43.05× | 0 / 3 |
| max/valid/AllIssues | 8.19 | 88.24 | 10.77× | 0 / 0 |
| max/valid/Check | 6.98 | 84.08 | 12.05× | 0 / 0 |
| min/invalid/AllIssues | 10.49 | 323.40 | 30.83× | 0 / 3 |
| min/invalid/Check | 7.71 | 324.90 | 42.16× | 0 / 3 |
| min/valid/AllIssues | 9.27 | 93.34 | 10.07× | 0 / 0 |
| min/valid/Check | 7.01 | 87.08 | 12.42× | 0 / 0 |
| ne/invalid/AllIssues | 10.53 | 305.60 | 29.02× | 0 / 3 |
| ne/invalid/Check | 7.33 | 281.50 | 38.43× | 0 / 3 |
| ne/valid/AllIssues | 9.68 | 83.64 | 8.64× | 0 / 0 |
| ne/valid/Check | 7.00 | 82.45 | 11.79× | 0 / 0 |
| nefield/invalid/AllIssues | 9.13 | 289.40 | 31.68× | 0 / 3 |
| nefield/invalid/Check | 7.28 | 274.80 | 37.75× | 0 / 3 |
| nefield/valid/AllIssues | 9.95 | 71.59 | 7.20× | 0 / 0 |
| nefield/valid/Check | 6.88 | 65.58 | 9.53× | 0 / 0 |
| omitempty/valid/AllIssues | 9.11 | 63.33 | 6.95× | 0 / 0 |
| omitempty/valid/Check | 7.75 | 62.14 | 8.02× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 9.66 | 848.90 | 87.87× | 0 / 12 |
| excluded_if/invalid/Check | 8.37 | 598.30 | 71.50× | 0 / 9 |
| excluded_if/valid/AllIssues | 9.38 | 409.80 | 43.71× | 0 / 3 |
| excluded_if/valid/Check | 7.50 | 263.20 | 35.11× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 8.47 | 860.70 | 101.58× | 0 / 12 |
| excluded_unless/invalid/Check | 6.99 | 644.30 | 92.12× | 0 / 9 |
| excluded_unless/valid/AllIssues | 9.66 | 386.50 | 40.01× | 0 / 3 |
| excluded_unless/valid/Check | 6.60 | 322.40 | 48.88× | 0 / 3 |
| excluded_with/invalid/AllIssues | 10.03 | 943.90 | 94.11× | 0 / 12 |
| excluded_with/invalid/Check | 6.93 | 716.70 | 103.42× | 0 / 9 |
| excluded_with/valid/AllIssues | 8.22 | 370.40 | 45.03× | 0 / 3 |
| excluded_with/valid/Check | 7.14 | 381.50 | 53.46× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 10.45 | 1115.00 | 106.70× | 0 / 14 |
| excluded_with_all/invalid/Check | 7.30 | 940.50 | 128.85× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 10.20 | 473.30 | 46.40× | 0 / 4 |
| excluded_with_all/valid/Check | 7.49 | 539.70 | 72.04× | 0 / 4 |
| excluded_without/invalid/AllIssues | 10.95 | 891.10 | 81.38× | 0 / 12 |
| excluded_without/invalid/Check | 8.70 | 656.40 | 75.42× | 0 / 9 |
| excluded_without/valid/AllIssues | 8.41 | 391.30 | 46.51× | 0 / 3 |
| excluded_without/valid/Check | 7.79 | 388.10 | 49.79× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 10.42 | 1076.00 | 103.26× | 0 / 13 |
| excluded_without_all/invalid/Check | 8.66 | 836.10 | 96.54× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 9.22 | 411.50 | 44.61× | 0 / 3 |
| excluded_without_all/valid/Check | 7.12 | 388.90 | 54.62× | 0 / 3 |
| required_if/invalid/AllIssues | 11.09 | 902.70 | 81.40× | 0 / 12 |
| required_if/invalid/Check | 8.57 | 823.00 | 95.98× | 0 / 9 |
| required_if/valid/AllIssues | 9.30 | 393.80 | 42.36× | 0 / 2 |
| required_if/valid/Check | 7.58 | 363.90 | 48.00× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.49 | 825.30 | 78.67× | 0 / 12 |
| required_unless/invalid/Check | 7.34 | 647.50 | 88.24× | 0 / 9 |
| required_unless/valid/AllIssues | 9.09 | 311.50 | 34.28× | 0 / 3 |
| required_unless/valid/Check | 7.83 | 323.70 | 41.36× | 0 / 3 |
| required_with/invalid/AllIssues | 10.97 | 878.90 | 80.12× | 0 / 12 |
| required_with/invalid/Check | 7.18 | 642.90 | 89.48× | 0 / 9 |
| required_with/valid/AllIssues | 9.20 | 330.30 | 35.91× | 0 / 3 |
| required_with/valid/Check | 7.44 | 350.50 | 47.08× | 0 / 3 |
| required_with_all/invalid/AllIssues | 11.24 | 1181.00 | 105.07× | 0 / 15 |
| required_with_all/invalid/Check | 7.91 | 982.60 | 124.29× | 0 / 12 |
| required_with_all/valid/AllIssues | 9.77 | 384.60 | 39.37× | 0 / 3 |
| required_with_all/valid/Check | 7.71 | 429.60 | 55.75× | 0 / 3 |
| required_without/invalid/AllIssues | 11.21 | 861.60 | 76.86× | 0 / 11 |
| required_without/invalid/Check | 9.01 | 655.30 | 72.71× | 0 / 8 |
| required_without/valid/AllIssues | 9.10 | 375.90 | 41.30× | 0 / 3 |
| required_without/valid/Check | 8.78 | 376.30 | 42.87× | 0 / 3 |
| required_without_all/invalid/AllIssues | 11.05 | 779.00 | 70.50× | 0 / 12 |
| required_without_all/invalid/Check | 8.37 | 620.40 | 74.09× | 0 / 9 |
| required_without_all/valid/AllIssues | 9.06 | 310.60 | 34.29× | 0 / 4 |
| required_without_all/valid/Check | 7.59 | 352.80 | 46.47× | 0 / 4 |
| skip_unless/invalid/AllIssues | 10.27 | 891.70 | 86.83× | 0 / 11 |
| skip_unless/invalid/Check | 8.21 | 631.40 | 76.92× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.69 | 310.50 | 35.75× | 0 / 2 |
| skip_unless/valid/Check | 7.33 | 301.20 | 41.06× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 108.20 | 1145.00 | 10.58× | 0 / 14 |
| dive/invalid/Check | 45.49 | 1036.00 | 22.77× | 0 / 13 |
| dive/valid/AllIssues | 50.71 | 664.70 | 13.11× | 0 / 7 |
| dive/valid/Check | 51.13 | 619.20 | 12.11× | 0 / 7 |
| excluded_with/invalid/AllIssues | 10.42 | 651.30 | 62.50× | 0 / 8 |
| excluded_with/invalid/Check | 7.27 | 578.60 | 79.60× | 0 / 7 |
| excluded_with/valid/AllIssues | 8.85 | 279.60 | 31.59× | 0 / 2 |
| excluded_with/valid/Check | 7.97 | 258.60 | 32.45× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 9.98 | 842.60 | 84.40× | 0 / 10 |
| excluded_with_all/invalid/Check | 8.30 | 837.30 | 100.83× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 9.74 | 414.50 | 42.57× | 0 / 3 |
| excluded_with_all/valid/Check | 8.29 | 401.90 | 48.51× | 0 / 3 |
| excluded_without/invalid/AllIssues | 8.29 | 643.50 | 77.63× | 0 / 8 |
| excluded_without/invalid/Check | 7.76 | 504.80 | 65.07× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.75 | 294.40 | 30.20× | 0 / 2 |
| excluded_without/valid/Check | 7.61 | 257.60 | 33.86× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 9.97 | 839.40 | 84.23× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.06 | 828.90 | 117.39× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 9.26 | 309.40 | 33.41× | 0 / 2 |
| excluded_without_all/valid/Check | 8.44 | 319.10 | 37.80× | 0 / 2 |
| gt/invalid/AllIssues | 64.65 | 1124.00 | 17.39× | 0 / 12 |
| gt/invalid/Check | 26.07 | 898.50 | 34.46× | 0 / 11 |
| gt/valid/AllIssues | 22.17 | 270.40 | 12.20× | 0 / 2 |
| gt/valid/Check | 19.65 | 267.20 | 13.60× | 0 / 2 |
| gte/invalid/AllIssues | 9.95 | 393.00 | 39.50× | 0 / 4 |
| gte/invalid/Check | 7.38 | 315.30 | 42.72× | 0 / 3 |
| gte/valid/AllIssues | 7.93 | 63.18 | 7.96× | 0 / 0 |
| gte/valid/Check | 7.55 | 59.33 | 7.86× | 0 / 0 |
| len/invalid/AllIssues | 41.73 | 772.00 | 18.50× | 0 / 9 |
| len/invalid/Check | 18.26 | 626.30 | 34.30× | 0 / 8 |
| len/valid/AllIssues | 10.00 | 74.96 | 7.50× | 0 / 0 |
| len/valid/Check | 7.33 | 57.68 | 7.86× | 0 / 0 |
| lt/invalid/AllIssues | 9.45 | 401.20 | 42.48× | 0 / 4 |
| lt/invalid/Check | 7.43 | 306.30 | 41.21× | 0 / 3 |
| lte/invalid/AllIssues | 9.67 | 385.70 | 39.88× | 0 / 4 |
| lte/invalid/Check | 6.71 | 319.40 | 47.58× | 0 / 3 |
| min/invalid/AllIssues | 10.69 | 427.10 | 39.95× | 0 / 4 |
| min/invalid/Check | 7.34 | 322.20 | 43.87× | 0 / 3 |
| min/valid/AllIssues | 9.10 | 72.72 | 7.99× | 0 / 0 |
| min/valid/Check | 7.48 | 66.39 | 8.87× | 0 / 0 |
| omitempty/invalid/AllIssues | 10.60 | 413.40 | 39.00× | 0 / 4 |
| omitempty/invalid/Check | 7.86 | 328.60 | 41.79× | 0 / 3 |
| omitempty/valid/AllIssues | 8.89 | 75.06 | 8.44× | 0 / 0 |
| omitempty/valid/Check | 7.64 | 65.92 | 8.63× | 0 / 0 |
| omitzero/invalid/AllIssues | 10.20 | 425.00 | 41.67× | 0 / 4 |
| omitzero/invalid/Check | 7.02 | 337.10 | 48.01× | 0 / 3 |
| omitzero/valid/AllIssues | 9.34 | 66.06 | 7.08× | 0 / 0 |
| omitzero/valid/Check | 8.90 | 57.55 | 6.46× | 0 / 0 |
| required/invalid/AllIssues | 81.40 | 1008.00 | 12.38× | 0 / 12 |
| required/invalid/Check | 36.88 | 907.50 | 24.61× | 0 / 11 |
| required/valid/AllIssues | 8.59 | 70.77 | 8.24× | 0 / 0 |
| required/valid/Check | 7.16 | 58.49 | 8.17× | 0 / 0 |
| required_if/invalid/AllIssues | 11.39 | 719.00 | 63.13× | 0 / 8 |
| required_if/invalid/Check | 7.17 | 577.40 | 80.51× | 0 / 7 |
| required_if/valid/AllIssues | 10.32 | 306.50 | 29.70× | 0 / 2 |
| required_if/valid/Check | 7.05 | 269.10 | 38.15× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.76 | 547.60 | 50.89× | 0 / 7 |
| required_unless/invalid/Check | 6.46 | 515.60 | 79.84× | 0 / 6 |
| required_unless/valid/AllIssues | 8.86 | 267.20 | 30.15× | 0 / 2 |
| required_unless/valid/Check | 7.60 | 280.30 | 36.86× | 0 / 2 |
| required_with/invalid/AllIssues | 9.42 | 632.00 | 67.06× | 0 / 9 |
| required_with/invalid/Check | 7.02 | 569.40 | 81.13× | 0 / 8 |
| required_with/valid/AllIssues | 8.47 | 286.20 | 33.80× | 0 / 2 |
| required_with/valid/Check | 7.36 | 271.30 | 36.87× | 0 / 2 |
| required_with_all/invalid/AllIssues | 10.06 | 654.70 | 65.08× | 0 / 9 |
| required_with_all/invalid/Check | 7.15 | 616.80 | 86.24× | 0 / 8 |
| required_with_all/valid/AllIssues | 9.29 | 298.70 | 32.17× | 0 / 2 |
| required_with_all/valid/Check | 6.93 | 278.20 | 40.12× | 0 / 2 |
| required_without/valid/AllIssues | 9.97 | 269.20 | 26.99× | 0 / 2 |
| required_without/valid/Check | 7.48 | 238.60 | 31.89× | 0 / 2 |
| required_without_all/valid/AllIssues | 9.19 | 284.20 | 30.93× | 0 / 2 |
| required_without_all/valid/Check | 6.68 | 294.80 | 44.13× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.66 | 384.60 | 57.74× | 0 / 9 |
| skip_unless/invalid/Check | 5.64 | 332.10 | 58.91× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.86 | 176.30 | 30.11× | 0 / 1 |
| skip_unless/valid/Check | 4.77 | 168.70 | 35.34× | 0 / 1 |
| unique/invalid/AllIssues | 56.41 | 422.60 | 7.49× | 0 / 8 |
| unique/invalid/Check | 38.62 | 366.30 | 9.48× | 0 / 7 |
| unique/valid/AllIssues | 50.46 | 385.20 | 7.63× | 0 / 4 |
| unique/valid/Check | 49.54 | 355.00 | 7.17× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 11.86 | 905.30 | 76.33× | 0 / 14 |
| eqcsfield/invalid/Check | 7.92 | 705.50 | 89.08× | 0 / 11 |
| eqcsfield/valid/AllIssues | 9.81 | 285.20 | 29.08× | 0 / 2 |
| eqcsfield/valid/Check | 9.13 | 274.90 | 30.11× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.76 | 519.70 | 44.19× | 0 / 8 |
| eqfield/invalid/Check | 9.25 | 473.30 | 51.17× | 0 / 8 |
| eqfield/valid/AllIssues | 9.27 | 201.90 | 21.77× | 0 / 2 |
| eqfield/valid/Check | 9.04 | 200.00 | 22.12× | 0 / 2 |
| gt/invalid/AllIssues | 80.92 | 1543.00 | 19.07× | 1 / 31 |
| gt/invalid/Check | 23.35 | 1475.00 | 63.17× | 0 / 28 |
| gt/valid/AllIssues | 38.25 | 185.40 | 4.85× | 0 / 1 |
| gt/valid/Check | 37.68 | 171.00 | 4.54× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.89 | 870.20 | 73.19× | 0 / 14 |
| gtcsfield/invalid/Check | 9.34 | 722.40 | 77.33× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.19 | 439.00 | 43.08× | 0 / 5 |
| gtcsfield/valid/Check | 8.80 | 453.70 | 51.53× | 0 / 5 |
| gte/invalid/AllIssues | 42.59 | 438.90 | 10.31× | 0 / 4 |
| gte/invalid/Check | 43.93 | 377.60 | 8.60× | 0 / 4 |
| gte/valid/AllIssues | 48.16 | 211.40 | 4.39× | 0 / 1 |
| gte/valid/Check | 45.92 | 189.60 | 4.13× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 11.08 | 936.50 | 84.52× | 0 / 14 |
| gtecsfield/invalid/Check | 9.56 | 730.10 | 76.35× | 0 / 11 |
| gtecsfield/valid/AllIssues | 10.32 | 447.60 | 43.37× | 0 / 5 |
| gtecsfield/valid/Check | 8.92 | 449.80 | 50.44× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.59 | 535.10 | 42.50× | 0 / 8 |
| gtefield/invalid/Check | 9.23 | 463.30 | 50.18× | 0 / 8 |
| gtefield/valid/AllIssues | 10.39 | 259.70 | 25.00× | 0 / 4 |
| gtefield/valid/Check | 8.71 | 263.40 | 30.23× | 0 / 4 |
| gtfield/invalid/AllIssues | 11.21 | 534.00 | 47.64× | 0 / 8 |
| gtfield/invalid/Check | 9.20 | 470.50 | 51.15× | 0 / 8 |
| gtfield/valid/AllIssues | 10.57 | 273.30 | 25.86× | 0 / 4 |
| gtfield/valid/Check | 8.90 | 271.80 | 30.55× | 0 / 4 |
| lt/invalid/AllIssues | 44.62 | 429.50 | 9.63× | 0 / 4 |
| lt/invalid/Check | 44.83 | 382.30 | 8.53× | 0 / 4 |
| lt/valid/AllIssues | 45.44 | 208.70 | 4.59× | 0 / 1 |
| lt/valid/Check | 45.29 | 192.80 | 4.26× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 11.31 | 860.60 | 76.09× | 0 / 14 |
| ltcsfield/invalid/Check | 8.58 | 676.40 | 78.82× | 0 / 11 |
| ltcsfield/valid/AllIssues | 9.70 | 462.80 | 47.70× | 0 / 5 |
| ltcsfield/valid/Check | 8.49 | 442.10 | 52.08× | 0 / 5 |
| lte/invalid/AllIssues | 49.05 | 538.50 | 10.98× | 0 / 4 |
| lte/invalid/Check | 44.64 | 408.30 | 9.15× | 0 / 4 |
| lte/valid/AllIssues | 43.13 | 205.50 | 4.76× | 0 / 1 |
| lte/valid/Check | 44.08 | 210.50 | 4.78× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 10.68 | 868.80 | 81.35× | 0 / 14 |
| ltecsfield/invalid/Check | 8.38 | 674.10 | 80.42× | 0 / 11 |
| ltecsfield/valid/AllIssues | 11.58 | 472.70 | 40.82× | 0 / 5 |
| ltecsfield/valid/Check | 9.17 | 439.90 | 47.99× | 0 / 5 |
| ltefield/invalid/AllIssues | 11.87 | 546.90 | 46.07× | 0 / 8 |
| ltefield/invalid/Check | 9.70 | 471.30 | 48.58× | 0 / 8 |
| ltefield/valid/AllIssues | 10.89 | 267.50 | 24.56× | 0 / 4 |
| ltefield/valid/Check | 9.13 | 277.90 | 30.44× | 0 / 4 |
| ltfield/invalid/AllIssues | 11.63 | 517.00 | 44.45× | 0 / 8 |
| ltfield/invalid/Check | 9.19 | 457.10 | 49.76× | 0 / 8 |
| ltfield/valid/AllIssues | 11.16 | 287.10 | 25.73× | 0 / 4 |
| ltfield/valid/Check | 9.67 | 275.20 | 28.46× | 0 / 4 |
| necsfield/invalid/AllIssues | 12.05 | 635.20 | 52.71× | 0 / 8 |
| necsfield/invalid/Check | 9.13 | 539.80 | 59.14× | 0 / 7 |
| necsfield/valid/AllIssues | 11.16 | 500.20 | 44.82× | 0 / 5 |
| necsfield/valid/Check | 8.73 | 457.70 | 52.45× | 0 / 5 |
| nefield/invalid/AllIssues | 11.51 | 449.40 | 39.04× | 0 / 5 |
| nefield/invalid/Check | 9.48 | 402.00 | 42.41× | 0 / 5 |
| nefield/valid/AllIssues | 9.43 | 257.20 | 27.27× | 0 / 4 |
| nefield/valid/Check | 9.18 | 301.50 | 32.84× | 0 / 4 |
| required/invalid/AllIssues | 29.15 | 645.00 | 22.13× | 0 / 13 |
| required/invalid/Check | 33.71 | 539.50 | 16.00× | 0 / 11 |
| required/valid/AllIssues | 14.30 | 151.20 | 10.57× | 0 / 2 |
| required/valid/Check | 14.06 | 155.00 | 11.02× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.34× / — | 3.03× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 14.77× / 56.94× | 14.77× / 37.24× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 17.79× / 44.26× | 17.43× / 38.10× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 | 0 | 18.07× / 41.76× | 15.86× / 43.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.08× / 12.98× | 6.25× / 14.07× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 | 0 | 17.06× / 49.98× | 14.97× / 35.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.94× / 17.42× | 5.27× / 17.71× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 18.31× / 35.33× | 17.99× / 34.36× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 | 0 | 22.91× / 44.73× | 22.56× / 37.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 | 0 | 18.03× / 48.12× | 16.53× / 39.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 | 0 | 18.46× / 51.21× | 23.14× / 49.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 | 0 | 23.61× / 41.17× | 27.01× / 40.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 6.15× / 5.18× | 6.35× / 5.41× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | cidr | Supported subset | 13 / 0 | 0 | 4.69× / 5.10× | 4.83× / 5.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 | 0 | 5.63× / 7.03× | 5.44× / 7.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 | 0 | 3.84× / 7.49× | 3.95× / 8.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 | 0 | 4.54× / 9.61× | 4.18× / 9.41× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.27× / 27.32× | 5.58× / 25.17× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.38× / 8.07× | 3.56× / 8.96× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 | 0 | 6.27× / 29.09× | 6.09× / 28.36× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | credit_card | Supported subset | 10 / 0 | 0 | 14.57× / 19.45× | 13.03× / 18.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 | 0 | 7.21× / 13.72× | 6.44× / 15.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 | 0 | 18.24× / 38.02× | 15.82× / 30.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 | 0 | 17.20× / 41.08× | 22.14× / 36.41× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.01× / 59.79× | 7.07× / 36.23× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 59.60× / 120.89× | 51.15× / 20.93× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | e164 | Supported subset | 10 / 0 | 0 | 15.68× / 38.90× | 16.74× / 38.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 | 0 | 13.86× / 40.84× | 15.02× / 30.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 | 3 | 15.57× / 44.25× | 15.18× / 38.27× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 6.99× / 36.29× | 7.62× / 26.75× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.24× / 36.56× | 7.27× / 31.84× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 9.34× / 40.38× | 7.50× / 33.18× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 | 0 | 6.89× / — | 6.54× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 9.31× / — | 9.15× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 35.11× / 71.50× | 43.71× / 87.87× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 48.88× / 92.12× | 40.01× / 101.58× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 53.46× / 103.42× | 45.03× / 94.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 72.04× / 128.85× | 46.40× / 106.70× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.79× / 75.42× | 46.51× / 81.38× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 54.62× / 96.54× | 44.61× / 103.26× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.62× / 24.92× | 5.62× / 21.89× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.24× / 17.69× | 2.41× / 17.10× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 | 0 | 6.39× / 23.53× | 6.23× / 23.86× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 | 0 | 19.50× / 30.74× | 21.42× / 28.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 75 / 21 | 0 | 7.39× / 212.27× | 7.69× / 24.25× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 10.02× / 39.04× | 10.11× / 30.97× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 9.50× / 39.88× | 8.35× / 31.89× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 9.48× / 38.06× | 9.22× / 30.47× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.32× / 40.25× | 17.39× / 38.00× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 4 / 1 | 0 | 18.10× / 36.86× | 19.23× / 34.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 19 | 0 | 10.98× / 26.68× | 12.77× / 28.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 | 0 | 10.12× / 30.48× | 11.36× / 30.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 | 0 | 3.87× / 18.32× | 3.88× / 18.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 | 0 | 3.41× / 13.95× | 3.28× / 15.83× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 | 0 | 6.53× / 35.43× | 6.40× / 29.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 | 0 | 6.42× / 23.86× | 6.47× / 24.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 19.62× / 17.94× | 16.15× / 14.56× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 | 0 | 2.30× / 2.98× | 2.53× / 3.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | ip | Supported subset | 11 / 0 | 0 | 2.78× / 4.66× | 2.33× / 4.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.55× / 20.34× | 3.88× / 21.92× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.97× / 8.14× | 1.93× / 7.94× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 | 0 | 9.73× / 19.91× | 8.88× / 23.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 | 0 | 9.39× / 19.80× | 8.94× / 19.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 | 0 | 6.39× / 16.57× | 6.63× / 15.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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
| issn | issn | Supported subset | 7 / 0 | 0 | 12.71× / 30.88× | 11.35× / 27.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 14 / 29 | 0 | 1.75× / 1.38× | 1.71× / 1.39× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 | 0 | 15.54× / 16.07× | 16.67× / 19.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 | 0 | 15.92× / 28.32× | 17.09× / 25.88× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 40 / 12 | 2 | 9.15× / 37.30× | 8.17× / 26.98× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 | 0 | 14.03× / 33.20× | 15.00× / 30.71× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.25× / 35.38× | 5.75× / 30.83× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 8.70× / 37.70× | 7.90× / 32.08× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 10.10× / 32.42× | 8.73× / 29.86× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 8.79× / 35.45× | 8.30× / 32.89× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.43× / 39.15× | 8.66× / 28.36× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 | 0 | 13.70× / 25.13× | 14.91× / 29.04× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 | 0 | 4.89× / 24.31× | 4.75× / 26.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 | 0 | 8.68× / 33.37× | 7.79× / 35.86× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 | 0 | 15.56× / 35.35× | 17.09× / 36.99× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 | 0 | 16.54× / 39.67× | 14.57× / 35.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 3.94× / 36.22× | 4.49× / 30.73× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 | 0 | 14.82× / 41.33× | 16.40× / 36.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | multibyte | Supported subset | 10 / 0 | 0 | 14.99× / 53.29× | 14.08× / 36.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 | 0 | 9.81× / 38.15× | 7.88× / 31.76× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 | 0 | 6.30× / 25.48× | 7.05× / 25.94× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 10.52× / — | 7.24× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 | 0 | 11.64× / 35.73× | 8.94× / 31.28× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 | 0 | 6.53× / 23.11× | 7.36× / 25.85× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 13.73× / 44.08× | 10.96× / 39.07× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 14.98× / 35.82× | 13.38× / 31.69× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 7.36× / 48.56× | 7.68× / 38.97× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.30× / — | 4.75× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.66× / 46.15× | 5.88× / 37.04× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 | 0 | 9.35× / 45.43× | 10.13× / 34.62× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 | 0 | 6.49× / 25.39× | 5.54× / 26.12× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | port | Supported subset | 23 / 7 | 0 | 7.59× / 37.41× | 7.22× / 29.67× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 16.33× / 42.47× | 17.16× / 39.74× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 239 / 94 | 2 | 10.43× / 43.07× | 11.30× / 30.91× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 48.00× / 95.98× | 42.36× / 81.40× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 41.36× / 88.24× | 34.28× / 78.67× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 47.08× / 89.48× | 35.91× / 80.12× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 55.75× / 124.29× | 39.37× / 105.07× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 42.87× / 72.71× | 41.30× / 76.86× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 46.47× / 74.09× | 34.29× / 70.50× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 7 / 1 | 0 | 4.05× / 12.47× | 4.20× / 11.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 | 0 | 2.85× / 19.74× | 2.51× / 21.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 | 0 | 12.63× / 31.83× | 13.24× / 30.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 | 0 | 14.36× / 33.10× | 14.67× / 25.80× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 | 0 | 6.73× / 12.34× | 6.40× / 12.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 | 0 | 15.18× / 33.20× | 14.53× / 28.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 | 0 | 15.33× / 23.96× | 13.90× / 23.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 | 0 | 15.36× / 23.65× | 12.41× / 26.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 41.06× / 76.92× | 35.75× / 86.83× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | ssn | Supported subset | 5 / 0 | 0 | 17.13× / 29.09× | 16.36× / 27.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 7.98× / 34.86× | 7.94× / 26.97× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 7.82× / 38.85× | 8.42× / 25.61× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tcp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| tiger128 | tiger128 | Supported subset | 6 / 0 | 0 | 13.29× / 38.63× | 14.12× / 38.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 | 0 | 13.96× / 34.19× | 14.38× / 34.33× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 | 0 | 16.37× / 38.75× | 12.79× / 33.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| udp_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uds_exists | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ulid | ulid | Supported subset | 10 / 0 | 0 | 6.29× / 14.62× | 5.80× / 16.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 23 / 46 | 0 | 17.43× / 39.00× | 16.53× / 37.77× | Supported scalar slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.20× / 35.16× | 5.50× / 33.41× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 | 0 | 1.30× / 2.78× | 1.48× / 3.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 | 0 | 1.23× / 3.04× | 1.30× / 3.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 | 0 | 14.35× / 42.36× | 13.46× / 31.99× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | uuid | Supported subset | 9 / 3 | 0 | 7.86× / 33.16× | 6.74× / 26.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 | 0 | 6.91× / 21.57× | 7.34× / 22.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 | 0 | 7.38× / 19.11× | 7.36× / 20.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.60× / 22.07× | 10.09× / 22.42× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 10.91× / 23.71× | 9.99× / 22.64× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 | 0 | 6.15× / 12.27× | 6.32× / 13.70× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 | 0 | 6.82× / 14.50× | 6.30× / 15.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 | 0 | 7.73× / 31.35× | 8.00× / 30.39× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **98.07%** of runtime statements. The union with the new upstream and core tests covers **98.24%** (2 additional statements out of 1137). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/json/invalid/AllIssues | 711.30 | 1.39× | 10 | True |
| Rules/url/valid/AllIssues | 290.90 | 1.30× | 1 | True |
| Rules/https_url/valid/AllIssues | 274.90 | 2.53× | 1 | False |
| Rules/uri/valid/AllIssues | 218.80 | 1.48× | 1 | True |
| Rules/https_url/invalid/AllIssues | 197.70 | 3.28× | 1 | False |
| Rules/rgba/valid/AllIssues | 191.20 | 2.51× | 0 | True |
| Rules/uri/invalid/AllIssues | 162.00 | 3.02× | 2 | False |
| Rules/url/invalid/AllIssues | 150.90 | 3.14× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 194.10 | 14.62× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 187.80 | 10.24× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 136.60 | 31.66× | 3 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 130.00 | 10.93× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 122.30 | 12.76× | 1 | False |
| TestKeys/valid/AllIssues | 118.40 | 13.71× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 117.10 | 12.46× | 1 | False |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 108.60 | 8.47× | 1 | False |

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
  --history docs/upstream-matrix.md \
  --current-label 'Color, checksum, and identifier rules' \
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
| TestMACValidation | 7 | 0 | 0 | 0 | 0 |
| TestIPValidation | 11 | 0 | 0 | 0 | 0 |
| TestIPv6Validation | 10 | 0 | 0 | 0 | 0 |
| TestIPv4Validation | 10 | 0 | 0 | 0 | 0 |
| TestCIDRValidation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv6Validation | 13 | 0 | 0 | 0 | 0 |
| TestCIDRv4Validation | 20 | 0 | 0 | 0 | 0 |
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
| TestEthereumAddressValidation | 0 | 0 | 0 | 0 | 16 |
| TestEthereumAddressChecksumValidation | 0 | 0 | 0 | 0 | 13 |
| TestBitcoinAddressValidation | 0 | 0 | 0 | 0 | 79 |
| TestBitcoinBech32AddressValidation | 0 | 0 | 0 | 0 | 20 |
| TestNoStructLevelValidation | 0 | 0 | 0 | 4 | 16 |
| TestStructOnlyValidation | 0 | 0 | 3 | 9 | 16 |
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
| TestUrl | 44 | 0 | 0 | 0 | 1 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 1 |
| TestHttpsUrl | 42 | 0 | 0 | 0 | 1 |
| TestUri | 33 | 0 | 0 | 0 | 1 |
| TestOrigin | 0 | 0 | 0 | 0 | 76 |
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
| TestIsDefault | 0 | 0 | 0 | 0 | 13 |
| TestUniqueValidation | 20 | 0 | 0 | 0 | 33 |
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
| TestJSONValidation | 14 | 0 | 0 | 0 | 29 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 0 | 0 | 0 | 18 |
| Test_port_validator | 0 | 23 | 23 | 0 | 6 |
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
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 13 | 0 | 0 | 0 | 0 |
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
| TestMongoDBObjectIDFormatValidation | 6 | 0 | 0 | 0 | 0 |
| TestMongoDBConnectionStringFormatValidation | 0 | 0 | 0 | 0 | 23 |
| TestSpiceDBValueFormatValidation | 0 | 0 | 0 | 0 | 37 |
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
