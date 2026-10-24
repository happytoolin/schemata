# Upstream validator support and speed matrix

Recorded 2026-10-24. Upstream: go-playground/validator v10.30.5.

The adapter runs **3959 cases across 193 upstream tag names** from 266 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1989 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 547 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 1026 | 1081 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 397 | 421 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 294 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 265 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 163 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3872 runnable cases agree on acceptance.** 26 cases have fixed acceptance differences. 61 cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. 275 further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. Rejection checks are not runnable cases. 71 entries are not applicable, because they have no Velo form. 8 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| OR rules and argument escapes | 3400 | 1727 / 412 / 894 / 367 | 35 | 13 | 4 |
| Presence rules on value structs | 3404 | 1727 / 416 / 894 / 367 | 4 | 4 | 4 |
| Generation checks and contract classes | 3494 | 1740 / 428 / 951 / 375 | 90 | 25 | 12 |
| URN rules | 3578 | 1824 / 428 / 951 / 375 | 84 | 84 | 0 |
| More generator shapes | 3665 | 1851 / 467 / 971 / 376 | 87 | 66 | 39 |
| validateFn and file-system rules | 3708 | 1876 / 476 / 980 / 376 | 43 | 34 | 9 |
| Image and mimetype rules | 3722 | 1890 / 476 / 980 / 376 | 14 | 14 | 0 |
| go-playground tag names | 3722 | 1890 / 476 / 980 / 376 | 0 | 0 | 0 |
| Recursive models and pointers to collections | 3732 | 1890 / 484 / 982 / 376 | 10 | 8 | 8 |
| Presence rules on any values | 3782 | 1905 / 499 / 997 / 381 | 50 | 30 | 15 |
| BCP 47 language tags | 3856 | 1979 / 499 / 997 / 381 | 74 | 74 | 0 |
| Tagged unexported fields | 3865 | 1979 / 508 / 997 / 381 | 9 | 9 | 9 |
| Tag aliases | 3911 | 1983 / 526 / 1015 / 387 | 46 | 22 | 18 |
| Struct-level rules | 3952 | 1983 / 546 / 1026 / 397 | 41 | 20 | 20 |
| driver.Valuer types | 3959 | 1989 / 547 / 1026 / 397 | 7 | 7 | 1 |
| Not-applicable entries and stable case IDs | 3959 | 1989 / 547 / 1026 / 397 | 0 | 0 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Generation checks and not-applicable entries are outside this feature ranking. The inventory retains each reason. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Aliases that replace a built-in rule | 19 | 19 | 0 | 0 | 1 |
| Custom validators | 16 | 16 | 14 | 0 | 7 |
| Custom type functions other than driver.Valuer | 4 | 4 | 4 | 0 | 2 |
| Named types over time.Time | 2 | 1 | 1 | 1 | 1 |

## Method

The capture command reads the upstream module from the Go module cache. The manifest and go.sum pin the module version and module checksum. The capture command copies the module to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Custom validators, custom type functions other than driver.Valuer, and aliases that replace a built-in rule remain gaps. Partial/filtered struct APIs, untyped nil values, invalid-value errors and expected panics are not applicable. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| any/duplicates | 126.10 | 1003.00 | 7.95× | 0 / 24 |
| any/invalid | 126.40 | 2312.00 | 18.29× | 2 / 60 |
| any/nil | 7.02 | 761.50 | 108.51× | 0 / 20 |
| any/valid | 128.90 | 1439.00 | 11.16× | 0 / 31 |
| dive/invalid | 21.36 | 541.00 | 25.33× | 1 / 19 |
| dive/valid | 2.83 | 344.90 | 121.79× | 0 / 11 |
| empty | 1.93 | 32.85 | 17.05× | 0 / 0 |
| integer_bounds/high | 2.31 | 274.80 | 118.70× | 0 / 8 |
| integer_bounds/low | 2.34 | 250.00 | 106.88× | 0 / 8 |
| integer_bounds/valid | 1.91 | 94.03 | 49.26× | 0 / 1 |
| length/invalid | 3.83 | 262.20 | 68.44× | 0 / 8 |
| length/valid | 5.25 | 82.28 | 15.67× | 0 / 1 |
| multiple_rules/valid | 4.47 | 130.60 | 29.24× | 0 / 1 |
| nested/invalid | 4.08 | 719.90 | 176.36× | 0 / 21 |
| nested/nil | 2.41 | 210.00 | 87.06× | 0 / 6 |
| nested/valid | 2.32 | 309.20 | 133.22× | 0 / 8 |
| pointer_collections/elements | 29.54 | 732.20 | 24.79× | 1 / 21 |
| pointer_collections/invalid | 74.00 | 1220.00 | 16.49× | 2 / 37 |
| pointer_collections/nil | 3.06 | 224.40 | 73.26× | 0 / 6 |
| pointer_collections/valid | 26.88 | 772.70 | 28.75× | 0 / 21 |
| recursive/invalid | 257.20 | 2844.00 | 11.06× | 9 / 76 |
| recursive/valid | 86.64 | 1192.00 | 13.76× | 2 / 25 |
| required_pointers/nil | 3.60 | 534.80 | 148.47× | 0 / 16 |
| required_pointers/zero | 2.04 | 202.20 | 99.12× | 0 / 6 |
| required_slice/nil | 2.51 | 259.10 | 103.31× | 0 / 8 |
| required_slice/valid | 1.91 | 80.35 | 42.16× | 0 / 1 |
| required_values/invalid | 3.58 | 653.50 | 182.64× | 0 / 22 |
| required_values/valid | 2.04 | 150.60 | 73.86× | 0 / 3 |
| siblings/invalid | 2.44 | 331.90 | 136.19× | 0 / 11 |
| siblings/valid | 1.94 | 161.30 | 83.19× | 0 / 4 |
| slice_bounds/empty | 2.32 | 267.10 | 115.28× | 0 / 8 |
| slice_bounds/long | 2.32 | 285.60 | 123.21× | 0 / 8 |
| slice_bounds/valid | 1.93 | 107.00 | 55.58× | 0 / 1 |
| string_bounds/empty | 3.56 | 261.30 | 73.44× | 0 / 8 |
| string_bounds/long | 6.65 | 290.60 | 43.71× | 0 / 8 |
| string_bounds/valid | 4.90 | 98.39 | 20.06× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 7.13 | 392.10 | 55.02× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 5.11 | 230.50 | 45.10× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 6.21 | 92.07 | 14.84× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 5.10 | 87.66 | 17.19× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 7.15 | 393.10 | 54.95× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 5.10 | 229.20 | 44.91× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 6.20 | 91.85 | 14.83× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 5.09 | 89.21 | 17.51× | 0 / 1 |
| TestAliasTags/invalid/AllIssues | 10.75 | 759.00 | 70.60× | 0 / 16 |
| TestAliasTags/invalid/Check | 9.46 | 613.80 | 64.92× | 0 / 11 |
| TestAliasTags/valid/AllIssues | 7.00 | 394.50 | 56.37× | 0 / 5 |
| TestAliasTags/valid/Check | 5.87 | 390.50 | 66.48× | 0 / 5 |
| TestAliasWithOrOperator/invalid/AllIssues | 9.02 | 993.20 | 110.07× | 0 / 20 |
| TestAliasWithOrOperator/invalid/Check | 7.63 | 858.30 | 112.48× | 0 / 15 |
| TestAliasWithOrOperator/valid/AllIssues | 16.77 | 764.20 | 45.57× | 0 / 9 |
| TestAliasWithOrOperator/valid/Check | 16.32 | 766.90 | 46.99× | 0 / 9 |
| TestAnonymous/invalid/AllIssues | 7.14 | 630.30 | 88.25× | 0 / 16 |
| TestAnonymous/invalid/Check | 5.19 | 388.30 | 74.77× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.84 | 47.85 | 8.19× | 0 / 0 |
| TestAnonymous/valid/Check | 5.05 | 41.46 | 8.21× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 7.17 | 440.60 | 61.42× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 5.10 | 278.70 | 54.66× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.85 | 143.20 | 24.47× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 5.05 | 136.80 | 27.09× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 75.44 | 2490.00 | 33.01× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.46 | 1662.00 | 304.56× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.93 | 807.30 | 29.98× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 5.18 | 553.60 | 106.79× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 7.12 | 356.90 | 50.15× | 0 / 12 |
| TestBoolEqual/invalid/Check | 5.11 | 212.80 | 41.66× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.20 | 70.70 | 11.41× | 0 / 1 |
| TestBoolEqual/valid/Check | 5.10 | 65.33 | 12.81× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.91 | 377.10 | 47.67× | 0 / 12 |
| TestChangeTag/invalid/Check | 6.14 | 232.60 | 37.91× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.42 | 93.39 | 12.59× | 0 / 1 |
| TestChangeTag/valid/Check | 6.17 | 89.86 | 14.56× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 11.46 | 587.80 | 51.29× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.67 | 445.10 | 58.02× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 25.93 | 444.30 | 17.13× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 25.18 | 295.80 | 11.75× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.89 | 158.60 | 9.39× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 16.05 | 155.00 | 9.66× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 8.07 | 428.40 | 53.08× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 7.00 | 284.10 | 40.59× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 7.81 | 147.70 | 18.92× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 7.25 | 141.00 | 19.46× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.19 | 425.50 | 51.95× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.98 | 280.30 | 40.15× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.84 | 141.20 | 18.01× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.98 | 136.30 | 19.52× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.42 | 616.10 | 83.07× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.54 | 461.90 | 83.30× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.56 | 276.40 | 42.13× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.53 | 271.90 | 49.13× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 8.40 | 1535.00 | 182.63× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.65 | 1143.00 | 202.37× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.96 | 738.70 | 106.15× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.89 | 732.80 | 124.31× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 9.66 | 2034.00 | 210.54× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.83 | 1482.00 | 254.12× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 7.31 | 855.30 | 117.05× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 6.11 | 850.20 | 139.26× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 8.37 | 1535.00 | 183.48× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.64 | 1139.00 | 201.99× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 7.09 | 736.00 | 103.76× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.90 | 731.00 | 123.90× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 9.47 | 2017.00 | 212.88× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.81 | 1492.00 | 256.62× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 7.26 | 848.00 | 116.76× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 6.09 | 847.70 | 139.17× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.53 | 630.30 | 83.68× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.69 | 477.10 | 83.89× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.58 | 283.10 | 43.04× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.47 | 276.60 | 50.53× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 8.71 | 1247.00 | 143.14× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 5.19 | 742.50 | 143.06× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.84 | 65.96 | 11.29× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 5.06 | 60.27 | 11.92× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.37 | 109.50 | 17.19× | 0 / 1 |
| TestDurationType/valid/Check | 5.19 | 105.40 | 20.32× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 7.15 | 430.60 | 60.22× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.41 | 283.90 | 52.48× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.24 | 141.00 | 22.59× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.31 | 134.60 | 25.33× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 7.18 | 431.80 | 60.13× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.35 | 281.80 | 52.64× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.30 | 141.20 | 22.43× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.36 | 136.30 | 25.43× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 7.21 | 645.70 | 89.57× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.29 | 487.10 | 92.04× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.35 | 302.20 | 47.56× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.33 | 295.90 | 55.50× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 7.23 | 578.00 | 79.92× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 5.28 | 422.40 | 80.03× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.33 | 261.70 | 41.38× | 0 / 4 |
| TestExcludedUnless/valid/Check | 5.24 | 250.80 | 47.86× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.63 | 3239.00 | 304.70× | 0 / 64 |
| TestExcludedWith/invalid/Check | 5.27 | 2981.00 | 565.23× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.86 | 2173.00 | 316.99× | 0 / 32 |
| TestExcludedWith/valid/Check | 5.37 | 2173.00 | 404.50× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 10.85 | 4110.00 | 378.80× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 5.29 | 3874.00 | 731.63× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 7.37 | 2633.00 | 357.50× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.48 | 2633.00 | 480.12× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 11.38 | 3314.00 | 291.21× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 5.27 | 3009.00 | 571.29× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.76 | 1784.00 | 263.71× | 0 / 30 |
| TestExcludedWithout/valid/Check | 5.30 | 1804.00 | 340.51× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.60 | 4272.00 | 368.28× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 5.29 | 3986.00 | 753.92× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.74 | 1938.00 | 287.54× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.30 | 1961.00 | 370.00× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 18.29 | 449.30 | 24.57× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 15.34 | 299.60 | 19.53× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.15 | 160.90 | 6.40× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.20 | 155.90 | 6.19× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 8.32 | 435.80 | 52.39× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 7.30 | 290.10 | 39.73× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 7.89 | 144.40 | 18.29× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 7.06 | 141.00 | 19.98× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.42 | 429.60 | 51.02× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 7.13 | 285.10 | 39.99× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 8.05 | 144.50 | 17.96× | 0 / 3 |
| TestExcludesValidation/valid/Check | 7.02 | 137.90 | 19.64× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 7.15 | 350.10 | 48.94× | 0 / 10 |
| TestExistsValidation/invalid/Check | 5.10 | 187.60 | 36.78× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.21 | 82.34 | 13.26× | 0 / 2 |
| TestExistsValidation/valid/Check | 5.11 | 81.53 | 15.97× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 8.27 | 488.40 | 59.09× | 0 / 15 |
| TestFieldContains/invalid/Check | 6.97 | 344.00 | 49.33× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 7.86 | 205.10 | 26.10× | 0 / 4 |
| TestFieldContains/valid/Check | 7.09 | 198.70 | 28.01× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 8.24 | 487.60 | 59.20× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 7.01 | 348.50 | 49.68× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 7.83 | 206.70 | 26.40× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.92 | 200.00 | 28.92× | 0 / 4 |
| TestGtField/invalid/AllIssues | 15.66 | 554.10 | 35.38× | 0 / 16 |
| TestGtField/invalid/Check | 14.11 | 404.20 | 28.65× | 0 / 11 |
| TestGtField/valid/AllIssues | 15.19 | 252.50 | 16.62× | 0 / 4 |
| TestGtField/valid/Check | 14.09 | 241.20 | 17.12× | 0 / 4 |
| TestGteField/invalid/AllIssues | 18.00 | 573.90 | 31.88× | 0 / 16 |
| TestGteField/invalid/Check | 16.64 | 416.00 | 25.00× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.90 | 246.30 | 17.72× | 0 / 4 |
| TestGteField/valid/Check | 12.77 | 242.00 | 18.95× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 43.87 | 1283.00 | 29.25× | 1 / 35 |
| TestInterfaceErrValidation/invalid/Check | 10.36 | 866.60 | 83.65× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.86 | 134.90 | 23.04× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 5.05 | 129.90 | 25.70× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 7.16 | 425.30 | 59.37× | 0 / 13 |
| TestIsDefault/invalid/Check | 5.14 | 279.30 | 54.30× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 6.32 | 139.50 | 22.06× | 0 / 1 |
| TestIsDefault/valid/Check | 5.15 | 133.90 | 26.02× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.43 | 514.50 | 69.25× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.48 | 360.00 | 65.69× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.62 | 205.00 | 30.96× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.48 | 200.80 | 36.63× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 7.22 | 388.80 | 53.86× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 5.17 | 230.60 | 44.58× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.32 | 88.65 | 14.03× | 0 / 1 |
| TestIsEqValidation/valid/Check | 5.15 | 83.90 | 16.30× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.36 | 420.70 | 29.30× | 0 / 12 |
| TestIsGt/invalid/Check | 13.11 | 259.70 | 19.81× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.65 | 116.30 | 8.52× | 0 / 1 |
| TestIsGt/valid/Check | 13.03 | 114.40 | 8.78× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.53 | 426.10 | 23.00× | 0 / 12 |
| TestIsGte/invalid/Check | 17.15 | 276.60 | 16.13× | 0 / 7 |
| TestIsGte/valid/AllIssues | 12.08 | 111.20 | 9.21× | 0 / 1 |
| TestIsGte/valid/Check | 11.01 | 108.20 | 9.83× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.44 | 425.40 | 29.46× | 0 / 12 |
| TestIsLt/invalid/Check | 13.08 | 267.40 | 20.44× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.77 | 121.00 | 8.79× | 0 / 1 |
| TestIsLt/valid/Check | 13.14 | 115.00 | 8.75× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.42 | 433.20 | 23.52× | 0 / 12 |
| TestIsLte/invalid/Check | 17.20 | 280.50 | 16.31× | 0 / 7 |
| TestIsLte/valid/AllIssues | 12.07 | 116.90 | 9.69× | 0 / 1 |
| TestIsLte/valid/Check | 11.01 | 114.20 | 10.37× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.57 | 517.40 | 68.34× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.70 | 373.30 | 65.54× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.58 | 194.50 | 29.56× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.38 | 190.50 | 35.40× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 7.17 | 389.70 | 54.35× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 5.14 | 232.20 | 45.18× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 6.17 | 95.01 | 15.39× | 0 / 1 |
| TestIsNeValidation/valid/Check | 5.10 | 90.32 | 17.70× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 46.38 | 761.10 | 16.41× | 0 / 17 |
| TestKeyOrs/invalid/Check | 17.97 | 697.60 | 38.82× | 0 / 16 |
| TestKeyOrs/valid/AllIssues | 32.34 | 504.40 | 15.60× | 0 / 10 |
| TestKeyOrs/valid/Check | 31.93 | 498.00 | 15.60× | 0 / 10 |
| TestKeys/invalid/AllIssues | 130.00 | 1638.00 | 12.60× | 1 / 38 |
| TestKeys/invalid/Check | 22.14 | 1497.00 | 67.62× | 0 / 37 |
| TestKeys/valid/AllIssues | 80.50 | 981.00 | 12.19× | 0 / 22 |
| TestKeys/valid/Check | 82.17 | 964.80 | 11.74× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 7.19 | 388.50 | 54.03× | 0 / 12 |
| TestLenValidation/invalid/Check | 5.16 | 232.00 | 44.94× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.32 | 90.61 | 14.33× | 0 / 1 |
| TestLenValidation/valid/Check | 5.15 | 85.37 | 16.58× | 0 / 1 |
| TestLookup/valid/AllIssues | 6.21 | 346.70 | 55.87× | 0 / 8 |
| TestLookup/valid/Check | 5.23 | 348.60 | 66.64× | 0 / 8 |
| TestLtField/invalid/AllIssues | 15.67 | 552.70 | 35.27× | 0 / 16 |
| TestLtField/invalid/Check | 9.38 | 401.20 | 42.76× | 0 / 11 |
| TestLtField/valid/AllIssues | 15.22 | 248.60 | 16.33× | 0 / 4 |
| TestLtField/valid/Check | 13.99 | 242.60 | 17.34× | 0 / 4 |
| TestLteField/invalid/AllIssues | 17.51 | 573.80 | 32.77× | 0 / 16 |
| TestLteField/invalid/Check | 10.10 | 414.80 | 41.07× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.03 | 246.70 | 17.58× | 0 / 4 |
| TestLteField/valid/Check | 12.79 | 245.10 | 19.16× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 82.11 | 943.90 | 11.50× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.69 | 880.20 | 26.93× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 44.19 | 882.80 | 19.98× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 37.12 | 873.40 | 23.53× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 33.37 | 319.20 | 9.57× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 33.08 | 313.90 | 9.49× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 62.70 | 514.00 | 8.20× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 30.31 | 463.00 | 15.28× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 32.60 | 328.60 | 10.08× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 32.36 | 318.70 | 9.85× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 8.08 | 100.50 | 12.44× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.97 | 95.40 | 11.96× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 89.46 | 782.30 | 8.74× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 29.58 | 735.70 | 24.87× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 58.11 | 601.40 | 10.35× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.84 | 593.80 | 10.09× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 39.02 | 465.70 | 11.93× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 28.17 | 419.30 | 14.88× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 33.87 | 295.20 | 8.72× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 32.19 | 289.80 | 9.00× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 64.67 | 581.90 | 9.00× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.92 | 539.00 | 18.64× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 36.12 | 344.00 | 9.52× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.03 | 337.50 | 9.37× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.68 | 260.10 | 9.07× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.88 | 256.30 | 8.30× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 57.91 | 484.80 | 8.37× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.89 | 438.50 | 15.18× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.56 | 304.90 | 9.09× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.98 | 300.00 | 9.38× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 64.82 | 523.40 | 8.07× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.15 | 481.00 | 15.95× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 68.04 | 570.80 | 8.39× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.12 | 518.00 | 16.13× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 34.04 | 374.20 | 10.99× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 34.08 | 369.50 | 10.84× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 67.10 | 822.00 | 12.25× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 30.15 | 772.40 | 25.62× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 60.61 | 540.30 | 8.91× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 27.42 | 483.30 | 17.63× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.05 | 819.90 | 10.12× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 36.38 | 770.90 | 21.19× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 60.97 | 549.10 | 9.01× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 29.11 | 499.50 | 17.16× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 7.13 | 398.30 | 55.84× | 0 / 12 |
| TestMaxValidation/invalid/Check | 5.15 | 240.30 | 46.70× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 6.32 | 100.60 | 15.92× | 0 / 1 |
| TestMaxValidation/valid/Check | 5.14 | 96.21 | 18.72× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 7.20 | 411.70 | 57.18× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 5.18 | 254.60 | 49.15× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 6.33 | 115.80 | 18.30× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 5.15 | 112.10 | 21.75× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 7.17 | 388.00 | 54.11× | 0 / 12 |
| TestMinValidation/invalid/Check | 5.13 | 230.80 | 44.97× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.33 | 93.50 | 14.78× | 0 / 1 |
| TestMinValidation/valid/Check | 5.14 | 90.39 | 17.57× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 7.21 | 451.30 | 62.60× | 0 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 5.17 | 305.50 | 59.07× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 6.24 | 131.00 | 20.98× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 5.17 | 124.50 | 24.10× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.73 | 1043.00 | 33.94× | 1 / 27 |
| TestNameNamespace/invalid/Check | 5.32 | 625.80 | 117.61× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.99 | 460.80 | 65.94× | 0 / 12 |
| TestNameNamespace/valid/Check | 5.36 | 450.10 | 84.05× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 7.20 | 494.70 | 68.73× | 0 / 14 |
| TestNestedStructValidation/invalid/Check | 5.23 | 339.20 | 64.84× | 0 / 9 |
| TestNestedStructValidation/valid/AllIssues | 6.26 | 224.70 | 35.90× | 0 / 3 |
| TestNestedStructValidation/valid/Check | 5.19 | 219.30 | 42.22× | 0 / 3 |
| TestNilStructPointerValidation/invalid/AllIssues | 7.15 | 342.60 | 47.90× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 5.12 | 186.20 | 36.37× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 6.05 | 115.80 | 19.14× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 5.21 | 111.20 | 21.34× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 7.79 | 738.40 | 94.84× | 0 / 21 |
| TestNoStructLevelValidation/invalid/Check | 5.13 | 366.40 | 71.38× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 6.17 | 165.40 | 26.79× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 5.12 | 160.20 | 31.30× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 54.88 | 406.00 | 7.40× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 53.99 | 390.20 | 7.23× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 9.01 | 463.80 | 51.46× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.46 | 310.20 | 41.57× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.36 | 151.80 | 7.84× | 0 / 1 |
| TestOmitZero/valid/Check | 18.52 | 146.70 | 7.92× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 7.18 | 280.30 | 39.03× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 5.24 | 231.90 | 44.29× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 6.29 | 74.58 | 11.85× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 5.21 | 69.50 | 13.34× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 7.23 | 402.70 | 55.73× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 5.14 | 257.30 | 50.05× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.30 | 109.10 | 17.31× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 5.15 | 103.50 | 20.08× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 8.78 | 471.30 | 53.70× | 0 / 13 |
| TestOrTag/invalid/Check | 7.17 | 329.80 | 45.97× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 7.21 | 423.00 | 58.64× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 5.27 | 281.50 | 53.38× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 6.17 | 57.61 | 9.34× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 5.13 | 51.49 | 10.03× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 364.20 | 881.70 | 2.42× | 0 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 370.00 | 724.70 | 1.96× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 120.10 | 336.30 | 2.80× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 121.70 | 334.20 | 2.75× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 16.46 | 950.60 | 57.75× | 0 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.75 | 569.70 | 73.56× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 7.42 | 417.50 | 56.26× | 0 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 5.17 | 270.80 | 52.37× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 6.32 | 137.10 | 21.69× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 5.15 | 130.90 | 25.42× | 0 / 2 |
| TestRequired/invalid/AllIssues | 7.17 | 336.70 | 46.99× | 0 / 10 |
| TestRequired/invalid/Check | 5.12 | 187.40 | 36.62× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 10.44 | 3124.00 | 299.23× | 0 / 50 |
| TestRequiredIf/invalid/Check | 5.40 | 2930.00 | 542.69× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 7.53 | 2460.00 | 326.61× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.56 | 2469.00 | 376.26× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 7.26 | 691.90 | 95.29× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.37 | 530.20 | 98.73× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 7.23 | 691.00 | 95.53× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 5.17 | 548.40 | 106.07× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 6.30 | 415.10 | 65.86× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 5.14 | 411.10 | 79.93× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 7.19 | 509.60 | 70.90× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 5.12 | 459.60 | 89.68× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.27 | 315.60 | 50.30× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 5.23 | 314.30 | 60.14× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 7.18 | 643.20 | 89.62× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 5.12 | 503.40 | 98.34× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 6.29 | 364.50 | 57.97× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 5.23 | 356.30 | 68.10× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 7.20 | 359.20 | 49.88× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 5.15 | 208.40 | 40.49× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.33 | 90.71 | 14.33× | 0 / 1 |
| TestRequiredPtr/valid/Check | 5.14 | 85.94 | 16.73× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 8.05 | 1638.00 | 203.48× | 0 / 31 |
| TestRequiredUnless/invalid/Check | 5.27 | 1458.00 | 276.45× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 6.53 | 1010.00 | 154.77× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.45 | 1014.00 | 186.12× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 9.69 | 3030.00 | 312.73× | 0 / 55 |
| TestRequiredWith/invalid/Check | 5.33 | 2870.00 | 538.36× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 9.21 | 3192.00 | 346.62× | 0 / 57 |
| TestRequiredWithAll/invalid/Check | 5.33 | 3050.00 | 572.34× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 6.78 | 1990.00 | 293.68× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.73 | 2010.00 | 350.66× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 9.28 | 1761.00 | 189.87× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.91 | 1568.00 | 265.54× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.49 | 693.40 | 92.55× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.32 | 694.50 | 109.94× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 8.34 | 1894.00 | 227.13× | 0 / 36 |
| TestRequiredWithoutAll/invalid/Check | 5.13 | 1780.00 | 347.25× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 6.64 | 1171.00 | 176.41× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 5.35 | 1187.00 | 221.79× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.32 | 311.10 | 49.23× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 5.24 | 312.60 | 59.61× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.32 | 309.00 | 48.92× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 5.24 | 302.40 | 57.71× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.84 | 11894.00 | 2036.99× | 0 / 211 |
| TestSQLValueValidation/valid/Check | 5.06 | 12108.00 | 2394.30× | 0 / 211 |
| TestSkipUnless/invalid/AllIssues | 7.73 | 1788.00 | 231.40× | 0 / 30 |
| TestSkipUnless/invalid/Check | 5.30 | 1651.00 | 311.22× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.86 | 2430.00 | 354.12× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.95 | 2453.00 | 412.20× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 7.14 | 435.00 | 60.91× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 5.28 | 280.50 | 53.15× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 6.18 | 139.80 | 22.63× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 5.13 | 138.10 | 26.90× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 7.13 | 427.50 | 59.97× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 5.12 | 280.80 | 54.79× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.22 | 143.90 | 23.14× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 5.24 | 137.70 | 26.30× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.95 | 2075.00 | 208.63× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 5.13 | 1194.00 | 232.84× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.57 | 343.00 | 52.19× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.38 | 333.90 | 62.03× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 12.26 | 3304.00 | 269.49× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 5.12 | 1848.00 | 360.80× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.65 | 455.30 | 68.47× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.31 | 447.20 | 84.25× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 7.19 | 12340.00 | 1716.51× | 0 / 224 |
| TestStructLevelInvalidError/invalid/Check | 5.05 | 11989.00 | 2372.65× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 38.28 | 14677.00 | 383.41× | 1 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.56 | 14529.00 | 2614.07× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.56 | 12805.00 | 1694.23× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 6.81 | 12693.00 | 1864.42× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 38.28 | 14874.00 | 388.56× | 1 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.58 | 13685.00 | 2451.19× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.67 | 13004.00 | 1696.54× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 6.82 | 12793.00 | 1875.81× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 7.23 | 12417.00 | 1718.38× | 0 / 227 |
| TestStructLevelValidations/invalid/Check | 5.18 | 12347.00 | 2384.05× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.23 | 11749.00 | 1886.18× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 5.26 | 12206.00 | 2321.41× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 7.17 | 12544.00 | 1750.49× | 0 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 5.12 | 12385.00 | 2417.06× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 7.80 | 731.10 | 93.78× | 0 / 21 |
| TestStructOnlyValidation/invalid/Check | 5.14 | 361.00 | 70.27× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 6.18 | 200.70 | 32.45× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 5.13 | 196.70 | 38.33× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 9.76 | 2134.00 | 218.65× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 5.13 | 1239.00 | 241.38× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.58 | 345.60 | 52.54× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 5.29 | 343.40 | 64.87× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 102.00 | 5134.00 | 50.33× | 2 / 155 |
| TestStructStringValidation/invalid/Check | 5.46 | 2922.00 | 534.87× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 43.94 | 933.20 | 21.24× | 0 / 18 |
| TestStructStringValidation/valid/Check | 40.15 | 931.60 | 23.20× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 9.66 | 1997.00 | 206.73× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 5.12 | 1116.00 | 218.14× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 6.59 | 261.90 | 39.74× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.31 | 270.90 | 51.04× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 122.70 | 1113.00 | 9.07× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 53.48 | 1067.00 | 19.95× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 68.39 | 907.10 | 13.26× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 66.46 | 906.30 | 13.64× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 7.16 | 380.40 | 53.14× | 0 / 12 |
| TestTimeRequired/invalid/Check | 5.22 | 236.70 | 45.34× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.60 | 358.70 | 47.18× | 0 / 11 |
| TestTranslations/invalid/Check | 5.69 | 209.90 | 36.86× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.87 | 80.12 | 13.65× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 5.07 | 74.62 | 14.72× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 7.56 | 456.30 | 60.39× | 0 / 15 |
| TestUniqueValidation/invalid/Check | 5.58 | 323.40 | 58.00× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 6.66 | 185.20 | 27.80× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.64 | 177.90 | 31.56× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 9.62 | 408.10 | 42.40× | 0 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 8.06 | 265.90 | 32.97× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 8.77 | 148.50 | 16.94× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.80 | 143.30 | 18.37× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 7.19 | 717.80 | 99.86× | 0 / 18 |
| TestValidateFn/invalid/Check | 5.30 | 568.70 | 107.28× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 6.30 | 459.70 | 72.91× | 0 / 8 |
| TestValidateFn/valid/Check | 5.16 | 449.40 | 87.09× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 8.48 | 482.80 | 56.90× | 0 / 12 |
| TestValuerInterface/invalid/Check | 5.18 | 273.10 | 52.69× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.30 | 198.10 | 31.43× | 0 / 3 |
| TestValuerInterface/valid/Check | 5.28 | 195.90 | 37.12× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 17.45 | 430.10 | 24.65× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 17.11 | 284.20 | 16.61× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 32.66 | 261.00 | 7.99× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 32.22 | 254.10 | 7.89× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 7.20 | 374.60 | 52.05× | 0 / 12 |
| Test_port_validator/invalid/Check | 5.15 | 225.60 | 43.84× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 6.29 | 84.66 | 13.46× | 0 / 1 |
| Test_port_validator/valid/Check | 5.14 | 77.88 | 15.15× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 7.16 | 190.50 | 26.60× | 0 / 3 |
| eq/invalid/Check | 5.17 | 171.30 | 33.14× | 0 / 3 |
| eq/valid/AllIssues | 6.25 | 55.36 | 8.85× | 0 / 0 |
| eq/valid/Check | 5.17 | 50.80 | 9.82× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 7.20 | 188.00 | 26.10× | 0 / 3 |
| eqcsfield/invalid/Check | 5.17 | 167.20 | 32.35× | 0 / 3 |
| eqcsfield/valid/AllIssues | 6.17 | 52.70 | 8.54× | 0 / 0 |
| eqcsfield/valid/Check | 5.12 | 48.22 | 9.43× | 0 / 0 |
| eqfield/invalid/AllIssues | 7.27 | 190.00 | 26.14× | 0 / 3 |
| eqfield/invalid/Check | 5.17 | 172.60 | 33.37× | 0 / 3 |
| eqfield/valid/AllIssues | 6.28 | 53.25 | 8.48× | 0 / 0 |
| eqfield/valid/Check | 5.18 | 48.51 | 9.36× | 0 / 0 |
| gt/invalid/AllIssues | 7.16 | 190.40 | 26.58× | 0 / 3 |
| gt/invalid/Check | 5.16 | 172.10 | 33.37× | 0 / 3 |
| gt/valid/AllIssues | 6.27 | 55.20 | 8.81× | 0 / 0 |
| gt/valid/Check | 5.18 | 50.64 | 9.78× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 7.21 | 188.50 | 26.16× | 0 / 3 |
| gtcsfield/invalid/Check | 5.17 | 168.00 | 32.46× | 0 / 3 |
| gtcsfield/valid/AllIssues | 6.18 | 52.52 | 8.50× | 0 / 0 |
| gtcsfield/valid/Check | 5.12 | 48.03 | 9.39× | 0 / 0 |
| gte/invalid/AllIssues | 7.19 | 191.60 | 26.63× | 0 / 3 |
| gte/invalid/Check | 5.17 | 170.40 | 32.93× | 0 / 3 |
| gte/valid/AllIssues | 6.32 | 67.58 | 10.69× | 0 / 0 |
| gte/valid/Check | 5.15 | 65.11 | 12.65× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 7.13 | 187.80 | 26.34× | 0 / 3 |
| gtecsfield/invalid/Check | 5.13 | 166.80 | 32.54× | 0 / 3 |
| gtecsfield/valid/AllIssues | 6.29 | 52.83 | 8.40× | 0 / 0 |
| gtecsfield/valid/Check | 5.19 | 48.24 | 9.30× | 0 / 0 |
| gtefield/invalid/AllIssues | 7.14 | 187.90 | 26.30× | 0 / 3 |
| gtefield/invalid/Check | 5.17 | 167.40 | 32.40× | 0 / 3 |
| gtefield/valid/AllIssues | 6.27 | 53.10 | 8.47× | 0 / 0 |
| gtefield/valid/Check | 5.17 | 48.28 | 9.35× | 0 / 0 |
| gtfield/invalid/AllIssues | 7.14 | 190.40 | 26.68× | 0 / 3 |
| gtfield/invalid/Check | 5.16 | 168.70 | 32.67× | 0 / 3 |
| gtfield/valid/AllIssues | 6.28 | 53.45 | 8.52× | 0 / 0 |
| gtfield/valid/Check | 5.17 | 49.20 | 9.52× | 0 / 0 |
| len/invalid/AllIssues | 7.17 | 192.50 | 26.84× | 0 / 3 |
| len/invalid/Check | 5.17 | 171.20 | 33.11× | 0 / 3 |
| len/valid/AllIssues | 6.28 | 55.60 | 8.86× | 0 / 0 |
| len/valid/Check | 5.19 | 50.71 | 9.78× | 0 / 0 |
| lt/invalid/AllIssues | 7.21 | 198.90 | 27.59× | 0 / 3 |
| lt/invalid/Check | 5.14 | 178.10 | 34.63× | 0 / 3 |
| lt/valid/AllIssues | 6.28 | 64.04 | 10.19× | 0 / 0 |
| lt/valid/Check | 5.19 | 59.26 | 11.42× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 7.20 | 189.30 | 26.30× | 0 / 3 |
| ltcsfield/invalid/Check | 5.18 | 167.60 | 32.33× | 0 / 3 |
| ltcsfield/valid/AllIssues | 6.18 | 52.64 | 8.52× | 0 / 0 |
| ltcsfield/valid/Check | 5.13 | 48.03 | 9.36× | 0 / 0 |
| lte/invalid/AllIssues | 7.21 | 198.60 | 27.54× | 0 / 3 |
| lte/invalid/Check | 5.14 | 177.00 | 34.43× | 0 / 3 |
| lte/valid/AllIssues | 6.28 | 63.59 | 10.13× | 0 / 0 |
| lte/valid/Check | 5.18 | 58.74 | 11.34× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 7.16 | 187.90 | 26.25× | 0 / 3 |
| ltecsfield/invalid/Check | 5.12 | 167.10 | 32.64× | 0 / 3 |
| ltecsfield/valid/AllIssues | 6.26 | 52.68 | 8.41× | 0 / 0 |
| ltecsfield/valid/Check | 5.17 | 48.26 | 9.34× | 0 / 0 |
| ltefield/invalid/AllIssues | 7.15 | 189.00 | 26.43× | 0 / 3 |
| ltefield/invalid/Check | 5.16 | 167.10 | 32.36× | 0 / 3 |
| ltefield/valid/AllIssues | 6.26 | 53.03 | 8.48× | 0 / 0 |
| ltefield/valid/Check | 5.17 | 48.36 | 9.36× | 0 / 0 |
| ltfield/invalid/AllIssues | 7.12 | 189.80 | 26.65× | 0 / 3 |
| ltfield/invalid/Check | 5.16 | 167.60 | 32.51× | 0 / 3 |
| ltfield/valid/AllIssues | 6.27 | 53.07 | 8.46× | 0 / 0 |
| ltfield/valid/Check | 5.17 | 48.56 | 9.39× | 0 / 0 |
| max/invalid/AllIssues | 7.20 | 199.70 | 27.74× | 0 / 3 |
| max/invalid/Check | 5.14 | 180.50 | 35.08× | 0 / 3 |
| max/valid/AllIssues | 6.22 | 66.10 | 10.62× | 0 / 0 |
| max/valid/Check | 5.17 | 61.50 | 11.89× | 0 / 0 |
| min/invalid/AllIssues | 7.20 | 202.70 | 28.17× | 0 / 3 |
| min/invalid/Check | 5.15 | 184.60 | 35.84× | 0 / 3 |
| min/valid/AllIssues | 6.88 | 67.92 | 9.88× | 0 / 0 |
| min/valid/Check | 5.22 | 63.26 | 12.13× | 0 / 0 |
| ne/invalid/AllIssues | 7.23 | 188.30 | 26.03× | 0 / 3 |
| ne/invalid/Check | 5.14 | 168.70 | 32.84× | 0 / 3 |
| ne/valid/AllIssues | 6.27 | 56.45 | 9.01× | 0 / 0 |
| ne/valid/Check | 5.18 | 52.29 | 10.09× | 0 / 0 |
| necsfield/invalid/AllIssues | 7.16 | 186.90 | 26.09× | 0 / 3 |
| necsfield/invalid/Check | 5.12 | 166.90 | 32.58× | 0 / 3 |
| necsfield/valid/AllIssues | 6.28 | 53.02 | 8.45× | 0 / 0 |
| necsfield/valid/Check | 5.17 | 48.27 | 9.34× | 0 / 0 |
| nefield/invalid/AllIssues | 7.11 | 190.00 | 26.71× | 0 / 3 |
| nefield/invalid/Check | 5.16 | 168.50 | 32.69× | 0 / 3 |
| nefield/valid/AllIssues | 6.28 | 53.27 | 8.49× | 0 / 0 |
| nefield/valid/Check | 5.16 | 48.74 | 9.44× | 0 / 0 |
| omitempty/valid/AllIssues | 6.35 | 46.45 | 7.32× | 0 / 0 |
| omitempty/valid/Check | 5.18 | 41.18 | 7.95× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.19 | 464.20 | 64.56× | 0 / 13 |
| eqcsfield/invalid/Check | 5.26 | 341.50 | 64.97× | 0 / 10 |
| eqcsfield/valid/AllIssues | 6.22 | 208.00 | 33.43× | 0 / 4 |
| eqcsfield/valid/Check | 5.22 | 202.60 | 38.78× | 0 / 4 |
| excluded_if/invalid/AllIssues | 7.23 | 498.90 | 69.04× | 0 / 12 |
| excluded_if/invalid/Check | 5.30 | 386.80 | 72.93× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.33 | 236.00 | 37.29× | 0 / 3 |
| excluded_if/valid/Check | 5.29 | 230.90 | 43.62× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 7.17 | 482.00 | 67.24× | 0 / 12 |
| excluded_unless/invalid/Check | 5.25 | 365.70 | 69.68× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.32 | 217.80 | 34.47× | 0 / 3 |
| excluded_unless/valid/Check | 5.27 | 214.00 | 40.58× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.22 | 503.60 | 69.76× | 0 / 12 |
| excluded_with/invalid/Check | 5.22 | 387.30 | 74.18× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.31 | 231.90 | 36.75× | 0 / 3 |
| excluded_with/valid/Check | 5.19 | 226.40 | 43.64× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 7.21 | 603.80 | 83.77× | 0 / 14 |
| excluded_with_all/invalid/Check | 5.27 | 491.10 | 93.13× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.31 | 283.50 | 44.91× | 0 / 4 |
| excluded_with_all/valid/Check | 5.21 | 282.00 | 54.11× | 0 / 4 |
| excluded_without/invalid/AllIssues | 7.28 | 491.00 | 67.47× | 0 / 12 |
| excluded_without/invalid/Check | 5.44 | 368.40 | 67.70× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.32 | 235.90 | 37.33× | 0 / 3 |
| excluded_without/valid/Check | 5.17 | 230.90 | 44.70× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 7.21 | 579.00 | 80.32× | 0 / 13 |
| excluded_without_all/invalid/Check | 5.26 | 462.10 | 87.84× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.31 | 249.30 | 39.52× | 0 / 3 |
| excluded_without_all/valid/Check | 5.16 | 243.30 | 47.14× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 7.28 | 493.80 | 67.85× | 0 / 13 |
| gtcsfield/invalid/Check | 5.32 | 371.70 | 69.83× | 0 / 10 |
| gtcsfield/valid/AllIssues | 6.41 | 238.20 | 37.15× | 0 / 4 |
| gtcsfield/valid/Check | 5.38 | 229.90 | 42.74× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 7.27 | 503.30 | 69.27× | 0 / 13 |
| gtecsfield/invalid/Check | 5.34 | 378.40 | 70.87× | 0 / 10 |
| gtecsfield/valid/AllIssues | 6.40 | 244.60 | 38.21× | 0 / 4 |
| gtecsfield/valid/Check | 5.36 | 237.70 | 44.38× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 7.28 | 495.50 | 68.09× | 0 / 13 |
| ltcsfield/invalid/Check | 5.33 | 373.10 | 69.93× | 0 / 10 |
| ltcsfield/valid/AllIssues | 6.42 | 235.10 | 36.64× | 0 / 4 |
| ltcsfield/valid/Check | 5.37 | 230.30 | 42.88× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 7.26 | 502.20 | 69.14× | 0 / 13 |
| ltecsfield/invalid/Check | 5.34 | 376.10 | 70.39× | 0 / 10 |
| ltecsfield/valid/AllIssues | 6.41 | 243.40 | 37.95× | 0 / 4 |
| ltecsfield/valid/Check | 5.33 | 236.30 | 44.33× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.21 | 463.10 | 64.21× | 0 / 13 |
| necsfield/invalid/Check | 5.27 | 344.30 | 65.29× | 0 / 10 |
| necsfield/valid/AllIssues | 6.31 | 210.70 | 33.40× | 0 / 4 |
| necsfield/valid/Check | 5.25 | 204.30 | 38.88× | 0 / 4 |
| omitempty/valid/AllIssues | 6.40 | 85.36 | 13.34× | 0 / 1 |
| omitempty/valid/Check | 5.27 | 78.71 | 14.95× | 0 / 1 |
| required/invalid/AllIssues | 7.18 | 442.60 | 61.60× | 0 / 12 |
| required/invalid/Check | 5.18 | 329.10 | 63.48× | 0 / 9 |
| required/valid/AllIssues | 6.33 | 178.10 | 28.11× | 0 / 3 |
| required/valid/Check | 5.18 | 174.40 | 33.64× | 0 / 3 |
| required_if/invalid/AllIssues | 7.27 | 522.70 | 71.86× | 0 / 12 |
| required_if/invalid/Check | 5.31 | 399.20 | 75.19× | 0 / 9 |
| required_if/valid/AllIssues | 6.32 | 231.20 | 36.58× | 0 / 2 |
| required_if/valid/Check | 5.18 | 228.00 | 44.01× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.20 | 484.40 | 67.27× | 0 / 12 |
| required_unless/invalid/Check | 5.24 | 365.00 | 69.63× | 0 / 9 |
| required_unless/valid/AllIssues | 6.40 | 211.60 | 33.06× | 0 / 3 |
| required_unless/valid/Check | 5.36 | 204.50 | 38.17× | 0 / 3 |
| required_with/invalid/AllIssues | 7.23 | 488.40 | 67.54× | 0 / 12 |
| required_with/invalid/Check | 5.21 | 370.30 | 71.13× | 0 / 9 |
| required_with/valid/AllIssues | 6.30 | 215.90 | 34.28× | 0 / 3 |
| required_with/valid/Check | 5.14 | 212.80 | 41.36× | 0 / 3 |
| required_with_all/invalid/AllIssues | 7.20 | 651.60 | 90.47× | 0 / 15 |
| required_with_all/invalid/Check | 5.34 | 526.90 | 98.62× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.31 | 258.50 | 40.95× | 0 / 3 |
| required_with_all/valid/Check | 5.19 | 253.00 | 48.77× | 0 / 3 |
| required_without/invalid/AllIssues | 7.36 | 473.90 | 64.35× | 0 / 11 |
| required_without/invalid/Check | 5.40 | 355.10 | 65.81× | 0 / 8 |
| required_without/valid/AllIssues | 6.54 | 232.70 | 35.56× | 0 / 3 |
| required_without/valid/Check | 5.43 | 229.40 | 42.27× | 0 / 3 |
| required_without_all/invalid/AllIssues | 7.18 | 466.00 | 64.89× | 0 / 12 |
| required_without_all/invalid/Check | 5.17 | 347.30 | 67.19× | 0 / 9 |
| required_without_all/valid/AllIssues | 6.31 | 209.90 | 33.27× | 0 / 3 |
| required_without_all/valid/Check | 5.16 | 204.90 | 39.74× | 0 / 3 |
| skip_unless/invalid/AllIssues | 7.18 | 462.80 | 64.44× | 0 / 11 |
| skip_unless/invalid/Check | 5.24 | 339.60 | 64.86× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.39 | 204.00 | 31.92× | 0 / 2 |
| skip_unless/valid/Check | 5.17 | 197.90 | 38.27× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 76.63 | 635.10 | 8.29× | 0 / 14 |
| dive/invalid/Check | 33.34 | 584.30 | 17.53× | 0 / 13 |
| dive/valid/AllIssues | 37.48 | 367.50 | 9.81× | 0 / 7 |
| dive/valid/Check | 36.30 | 363.80 | 10.02× | 0 / 7 |
| excluded_with/invalid/AllIssues | 7.16 | 345.30 | 48.21× | 0 / 8 |
| excluded_with/invalid/Check | 5.15 | 298.50 | 57.97× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.27 | 172.10 | 27.46× | 0 / 2 |
| excluded_with/valid/Check | 5.18 | 169.60 | 32.77× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 7.16 | 459.60 | 64.23× | 0 / 10 |
| excluded_with_all/invalid/Check | 5.22 | 410.10 | 78.61× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.31 | 232.60 | 36.89× | 0 / 3 |
| excluded_with_all/valid/Check | 5.22 | 230.60 | 44.15× | 0 / 3 |
| excluded_without/invalid/AllIssues | 7.11 | 340.00 | 47.82× | 0 / 8 |
| excluded_without/invalid/Check | 5.13 | 293.80 | 57.22× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.27 | 164.90 | 26.29× | 0 / 2 |
| excluded_without/valid/Check | 5.17 | 162.00 | 31.33× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 7.14 | 450.90 | 63.15× | 0 / 10 |
| excluded_without_all/invalid/Check | 5.31 | 404.70 | 76.23× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.26 | 181.90 | 29.03× | 0 / 2 |
| excluded_without_all/valid/Check | 5.17 | 176.60 | 34.18× | 0 / 2 |
| gt/invalid/AllIssues | 44.49 | 612.20 | 13.76× | 0 / 13 |
| gt/invalid/Check | 17.81 | 543.30 | 30.51× | 0 / 12 |
| gt/valid/AllIssues | 14.83 | 201.50 | 13.59× | 0 / 2 |
| gt/valid/Check | 14.02 | 192.80 | 13.75× | 0 / 2 |
| gte/invalid/AllIssues | 7.18 | 210.00 | 29.23× | 0 / 4 |
| gte/invalid/Check | 5.17 | 163.20 | 31.56× | 0 / 3 |
| gte/valid/AllIssues | 6.18 | 50.60 | 8.19× | 0 / 0 |
| gte/valid/Check | 5.12 | 45.57 | 8.90× | 0 / 0 |
| len/invalid/AllIssues | 33.46 | 362.40 | 10.83× | 0 / 8 |
| len/invalid/Check | 11.93 | 311.20 | 26.09× | 0 / 7 |
| len/valid/AllIssues | 6.34 | 55.09 | 8.69× | 0 / 0 |
| len/valid/Check | 5.23 | 45.51 | 8.70× | 0 / 0 |
| lt/invalid/AllIssues | 7.15 | 213.10 | 29.80× | 0 / 4 |
| lt/invalid/Check | 5.05 | 160.40 | 31.74× | 0 / 3 |
| lte/invalid/AllIssues | 7.13 | 209.60 | 29.40× | 0 / 4 |
| lte/invalid/Check | 5.17 | 159.50 | 30.85× | 0 / 3 |
| min/invalid/AllIssues | 7.12 | 212.50 | 29.83× | 0 / 4 |
| min/invalid/Check | 5.24 | 164.60 | 31.44× | 0 / 3 |
| min/valid/AllIssues | 6.29 | 50.86 | 8.09× | 0 / 0 |
| min/valid/Check | 5.23 | 46.59 | 8.91× | 0 / 0 |
| omitempty/invalid/AllIssues | 7.19 | 224.80 | 31.25× | 0 / 4 |
| omitempty/invalid/Check | 5.24 | 178.50 | 34.05× | 0 / 3 |
| omitempty/valid/AllIssues | 6.16 | 49.28 | 8.00× | 0 / 0 |
| omitempty/valid/Check | 5.14 | 44.02 | 8.57× | 0 / 0 |
| omitzero/invalid/AllIssues | 7.17 | 227.90 | 31.77× | 0 / 4 |
| omitzero/invalid/Check | 5.22 | 178.40 | 34.19× | 0 / 3 |
| omitzero/valid/AllIssues | 6.26 | 47.15 | 7.53× | 0 / 0 |
| omitzero/valid/Check | 5.24 | 42.27 | 8.07× | 0 / 0 |
| required/invalid/AllIssues | 52.43 | 552.90 | 10.55× | 0 / 12 |
| required/invalid/Check | 23.54 | 501.20 | 21.29× | 0 / 11 |
| required/valid/AllIssues | 6.33 | 46.74 | 7.38× | 0 / 0 |
| required/valid/Check | 5.13 | 41.58 | 8.11× | 0 / 0 |
| required_if/invalid/AllIssues | 7.23 | 375.80 | 51.99× | 0 / 8 |
| required_if/invalid/Check | 5.29 | 327.20 | 61.79× | 0 / 7 |
| required_if/valid/AllIssues | 7.18 | 195.10 | 27.18× | 0 / 2 |
| required_if/valid/Check | 5.17 | 190.70 | 36.86× | 0 / 2 |
| required_unless/invalid/AllIssues | 7.16 | 323.30 | 45.18× | 0 / 7 |
| required_unless/invalid/Check | 5.19 | 277.70 | 53.47× | 0 / 6 |
| required_unless/valid/AllIssues | 6.29 | 178.50 | 28.37× | 0 / 2 |
| required_unless/valid/Check | 5.24 | 174.00 | 33.22× | 0 / 2 |
| required_with/invalid/AllIssues | 7.13 | 362.60 | 50.85× | 0 / 9 |
| required_with/invalid/Check | 5.12 | 317.60 | 62.06× | 0 / 8 |
| required_with/valid/AllIssues | 6.29 | 180.50 | 28.72× | 0 / 2 |
| required_with/valid/Check | 5.17 | 175.90 | 34.04× | 0 / 2 |
| required_with_all/invalid/AllIssues | 7.15 | 364.70 | 51.01× | 0 / 9 |
| required_with_all/invalid/Check | 5.13 | 319.70 | 62.34× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.36 | 184.80 | 29.07× | 0 / 2 |
| required_with_all/valid/Check | 5.20 | 179.60 | 34.54× | 0 / 2 |
| required_without/valid/AllIssues | 6.31 | 174.10 | 27.57× | 0 / 2 |
| required_without/valid/Check | 5.13 | 167.80 | 32.69× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.29 | 193.20 | 30.70× | 0 / 2 |
| required_without_all/valid/Check | 5.14 | 188.00 | 36.55× | 0 / 2 |
| skip_unless/invalid/AllIssues | 7.14 | 360.20 | 50.46× | 0 / 9 |
| skip_unless/invalid/Check | 5.19 | 314.20 | 60.53× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.29 | 170.90 | 27.15× | 0 / 1 |
| skip_unless/valid/Check | 5.21 | 165.70 | 31.80× | 0 / 1 |
| unique/invalid/AllIssues | 53.17 | 423.20 | 7.96× | 0 / 9 |
| unique/invalid/Check | 52.13 | 372.20 | 7.14× | 0 / 8 |
| unique/valid/AllIssues | 46.04 | 253.90 | 5.51× | 0 / 4 |
| unique/valid/Check | 44.93 | 249.80 | 5.56× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.83 | 553.30 | 70.68× | 0 / 14 |
| eqcsfield/invalid/Check | 6.09 | 434.00 | 71.26× | 0 / 11 |
| eqcsfield/valid/AllIssues | 7.29 | 196.10 | 26.92× | 0 / 2 |
| eqcsfield/valid/Check | 6.11 | 190.70 | 31.21× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.84 | 323.30 | 41.21× | 0 / 8 |
| eqfield/invalid/Check | 6.01 | 284.70 | 47.34× | 0 / 8 |
| eqfield/valid/AllIssues | 7.30 | 136.90 | 18.74× | 0 / 2 |
| eqfield/valid/Check | 6.13 | 131.20 | 21.41× | 0 / 2 |
| gt/invalid/AllIssues | 51.63 | 963.10 | 18.65× | 1 / 31 |
| gt/invalid/Check | 17.78 | 856.50 | 48.17× | 0 / 28 |
| gt/valid/AllIssues | 26.61 | 119.30 | 4.48× | 0 / 1 |
| gt/valid/Check | 25.78 | 114.00 | 4.42× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.83 | 552.70 | 70.61× | 0 / 14 |
| gtcsfield/invalid/Check | 6.09 | 431.60 | 70.85× | 0 / 11 |
| gtcsfield/valid/AllIssues | 7.17 | 290.30 | 40.48× | 0 / 5 |
| gtcsfield/valid/Check | 6.08 | 284.50 | 46.79× | 0 / 5 |
| gte/invalid/AllIssues | 32.46 | 272.80 | 8.40× | 0 / 4 |
| gte/invalid/Check | 31.87 | 229.50 | 7.20× | 0 / 4 |
| gte/valid/AllIssues | 32.57 | 134.50 | 4.13× | 0 / 1 |
| gte/valid/Check | 32.43 | 129.10 | 3.98× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.80 | 558.20 | 71.57× | 0 / 14 |
| gtecsfield/invalid/Check | 6.05 | 436.00 | 72.11× | 0 / 11 |
| gtecsfield/valid/AllIssues | 7.35 | 296.60 | 40.38× | 0 / 5 |
| gtecsfield/valid/Check | 6.26 | 296.70 | 47.38× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.93 | 323.80 | 40.81× | 0 / 8 |
| gtefield/invalid/Check | 6.20 | 282.70 | 45.58× | 0 / 8 |
| gtefield/valid/AllIssues | 7.39 | 173.40 | 23.45× | 0 / 4 |
| gtefield/valid/Check | 6.21 | 167.50 | 26.96× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.97 | 324.40 | 40.69× | 0 / 8 |
| gtfield/invalid/Check | 6.17 | 283.90 | 46.02× | 0 / 8 |
| gtfield/valid/AllIssues | 7.39 | 173.90 | 23.53× | 0 / 4 |
| gtfield/valid/Check | 6.21 | 170.20 | 27.41× | 0 / 4 |
| lt/invalid/AllIssues | 32.66 | 269.60 | 8.25× | 0 / 4 |
| lt/invalid/Check | 31.96 | 228.20 | 7.14× | 0 / 4 |
| lt/valid/AllIssues | 32.39 | 134.00 | 4.14× | 0 / 1 |
| lt/valid/Check | 32.02 | 127.10 | 3.97× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.83 | 554.20 | 70.80× | 0 / 14 |
| ltcsfield/invalid/Check | 6.04 | 439.10 | 72.73× | 0 / 11 |
| ltcsfield/valid/AllIssues | 7.17 | 293.70 | 40.96× | 0 / 5 |
| ltcsfield/valid/Check | 6.05 | 289.00 | 47.79× | 0 / 5 |
| lte/invalid/AllIssues | 32.35 | 275.10 | 8.50× | 0 / 4 |
| lte/invalid/Check | 31.93 | 230.80 | 7.23× | 0 / 4 |
| lte/valid/AllIssues | 32.49 | 133.50 | 4.11× | 0 / 1 |
| lte/valid/Check | 31.92 | 129.00 | 4.04× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.83 | 555.80 | 70.97× | 0 / 14 |
| ltecsfield/invalid/Check | 6.09 | 439.00 | 72.04× | 0 / 11 |
| ltecsfield/valid/AllIssues | 7.36 | 298.20 | 40.51× | 0 / 5 |
| ltecsfield/valid/Check | 6.29 | 290.10 | 46.10× | 0 / 5 |
| ltefield/invalid/AllIssues | 8.07 | 324.90 | 40.25× | 0 / 8 |
| ltefield/invalid/Check | 6.18 | 283.00 | 45.79× | 0 / 8 |
| ltefield/valid/AllIssues | 7.33 | 171.70 | 23.43× | 0 / 4 |
| ltefield/valid/Check | 6.20 | 167.00 | 26.96× | 0 / 4 |
| ltfield/invalid/AllIssues | 8.04 | 325.70 | 40.51× | 0 / 8 |
| ltfield/invalid/Check | 6.20 | 281.90 | 45.50× | 0 / 8 |
| ltfield/valid/AllIssues | 7.33 | 172.90 | 23.60× | 0 / 4 |
| ltfield/valid/Check | 6.20 | 168.30 | 27.16× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.81 | 402.50 | 51.52× | 0 / 8 |
| necsfield/invalid/Check | 6.08 | 321.80 | 52.95× | 0 / 7 |
| necsfield/valid/AllIssues | 7.15 | 293.10 | 41.00× | 0 / 5 |
| necsfield/valid/Check | 6.02 | 286.90 | 47.67× | 0 / 5 |
| nefield/invalid/AllIssues | 7.90 | 271.20 | 34.35× | 0 / 5 |
| nefield/invalid/Check | 6.08 | 231.60 | 38.10× | 0 / 5 |
| nefield/valid/AllIssues | 7.14 | 162.10 | 22.70× | 0 / 4 |
| nefield/valid/Check | 6.05 | 155.40 | 25.67× | 0 / 4 |
| required/invalid/AllIssues | 27.87 | 554.70 | 19.90× | 0 / 13 |
| required/invalid/Check | 26.52 | 448.00 | 16.89× | 0 / 11 |
| required/valid/AllIssues | 14.17 | 142.20 | 10.04× | 0 / 2 |
| required/valid/Check | 13.23 | 136.10 | 10.29× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.42× / — | 3.00× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 8 / 1 / 0 | 0 | 63.76× / 39.19× | 63.50× / 32.63× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 18.12× / 35.86× | 17.07× / 29.91× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 18.50× / 37.38× | 16.89× / 32.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 6.68× / 12.82× | 6.88× / 13.10× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 18.19× / 39.67× | 16.52× / 32.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.56× / 15.64× | 4.67× / 15.91× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 20.07× / 35.86× | 19.69× / 28.92× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 25.12× / 38.69× | 25.01× / 31.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.46× / 42.70× | 16.63× / 39.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 23.18× / 44.87× | 22.87× / 37.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 25.96× / 38.31× | 25.03× / 32.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 3.98× / 7.56× | 4.02× / 8.01× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 7.91× / 13.98× | 8.04× / 14.08× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.43× / 40.65× | 14.88× / 32.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 14.79× / 41.03× | 14.94× / 33.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.05× / 5.35× | 6.82× / 5.40× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 2.53× / 5.86× | 2.57× / 6.04× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 5.05× / 6.11× | 5.05× / 6.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 4.26× / 4.66× | 4.38× / 4.76× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.61× / 6.18× | 4.77× / 6.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.55× / 6.50× | 3.63× / 6.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.41× / 8.81× | 4.49× / 8.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.59× / 21.31× | 5.65× / 21.29× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 3.36× / 6.89× | 3.44× / 7.53× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.26× / 22.18× | 6.34× / 22.31× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 2.58× / 5.88× | 2.73× / 6.28× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.64× / 13.67× | 9.78× / 13.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.38× / 12.42× | 6.35× / 12.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 17.10× / 32.74× | 17.11× / 28.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.66× / 35.91× | 17.52× / 32.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 0 | 0 | 1.86× / 3.30× | 1.97× / 3.44× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 47.90× / 72.61× | 38.21× / 18.51× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 20.81× / 31.48× | 20.55× / 27.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 14.53× / 34.89× | 15.34× / 29.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 14.41× / 30.41× | 14.76× / 24.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 15.06× / 39.69× | 15.20× / 37.65× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.63× / 28.85× | 7.33× / 24.95× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.42× / 28.73× | 7.22× / 24.69× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 34 / 3 / 0 | 0 | 27.87× / 55.41× | 23.88× / 42.45× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.24× / — | 6.90× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.13× / 31.60× | 9.06× / 25.83× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 6 / 1 | 0 | 9.96× / — | 9.03× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 12.32× / 33.20× | 12.52× / 30.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 0.25× / 0.42× | 0.25× / 0.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 4.09× / 7.15× | 4.14× / 7.02× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 43.62× / 72.93× | 37.29× / 69.04× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.58× / 69.68× | 34.47× / 67.24× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 43.64× / 74.18× | 36.75× / 69.76× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 54.11× / 93.13× | 44.91× / 83.77× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 44.70× / 67.70× | 37.33× / 67.47× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 47.14× / 87.84× | 39.52× / 80.32× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.74× / 21.10× | 5.68× / 20.84× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.23× / 16.43× | 2.44× / 14.93× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.27× / 22.29× | 6.24× / 21.24× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 7.02× / 22.95× | 6.84× / 22.83× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.61× / 23.89× | 6.56× / 22.67× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.36× / 24.88× | 21.20× / 23.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 94 / 13 / 0 | 1 | 8.82× / 172.44× | 7.97× / 22.37× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 1 | 10.14× / 33.44× | 9.73× / 27.31× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 9.81× / 32.74× | 8.81× / 26.22× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 9.84× / 31.47× | 8.83× / 26.37× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 0 | 17.78× / 38.64× | 17.43× / 35.76× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 18.36× / 31.77× | 17.81× / 27.75× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 19 | 0 | 11.04× / 26.46× | 11.21× / 25.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.41× / 12.13× | 6.56× / 12.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.15× / 30.42× | 10.43× / 29.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.81× / 16.24× | 3.84× / 15.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.60× / 12.35× | 3.69× / 12.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 7.25× / 23.68× | 7.36× / 23.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 6.92× / 22.12× | 7.28× / 22.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.15× / 15.49× | 16.21× / 14.53× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.33× / 3.05× | 2.36× / 3.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.24× / 5.00× | 2.43× / 5.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.41× / 5.77× | 1.44× / 5.83× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.67× | 1.41× / 5.70× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.47× / 5.32× | 1.51× / 5.43× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.50× / 16.89× | 3.65× / 17.54× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.95× / 7.00× | 2.03× / 6.93× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.03× / 18.56× | 9.29× / 18.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.38× / 17.70× | 9.72× / 18.37× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 5.85× / 13.05× | 6.16× / 13.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 2 / 0 / 0 | 0 | 17.76× / — | 17.97× / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.05× / 30.84× | 7.33× / 25.24× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 1.80× / 10.83× | 1.93× / 12.07× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 2.59× / 11.32× | 2.91× / 12.03× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 1.79× / 11.24× | 2.02× / 11.97× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 2.57× / 11.12× | 2.81× / 12.01× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 1.38× / 4.46× | 1.50× / 4.59× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 1.96× / 8.57× | 2.18× / 9.38× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.30× / 9.97× | 1.44× / 10.63× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 1.77× / 5.93× | 2.03× / 7.09× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 1.32× / 4.18× | 1.49× / 4.62× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 12.63× / 26.79× | 12.09× / 25.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.40× / 1.50× | 2.37× / 1.53× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.15× / 15.33× | 15.13× / 15.80× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.06× / 27.18× | 15.81× / 25.45× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 45 / 8 / 0 | 2 | 9.08× / 36.94× | 8.25× / 24.22× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 14.28× / 27.97× | 14.24× / 26.93× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.48× / 27.80× | 6.35× / 23.92× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 7.86× / 29.76× | 7.32× / 25.45× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 1 | 10.59× / 33.03× | 9.50× / 27.23× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 9.74× / 32.92× | 8.78× / 26.35× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 9.86× / 33.20× | 8.76× / 26.72× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.65× / 23.23× | 11.73× / 23.24× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 4.95× / 24.87× | 5.17× / 23.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.26× / 30.49× | 8.44× / 26.13× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 15.63× / 29.47× | 15.97× / 26.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.73× / 29.72× | 15.29× / 28.04× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.57× / 26.55× | 4.68× / 24.09× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.35× / 36.50× | 16.87× / 32.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 9.23× / 31.33× | 9.27× / 30.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 16.35× / 42.61× | 14.56× / 34.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.37× / 31.63× | 8.45× / 25.57× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.94× / 24.83× | 6.37× / 23.29× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.24× / 32.85× | 8.52× / 26.71× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.17× / — | 9.31× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 9.92× / 35.25× | 9.29× / 27.76× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.23× / 24.10× | 7.12× / 22.05× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.44× / 36.07× | 9.58× / 29.53× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 13 / 0 / 0 | 0 | 32.64× / 55.75× | 30.92× / 48.70× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 166 / 1 / 0 | 0 | 7.50× / 39.65× | 6.87× / 32.61× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.71× / — | 4.01× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.22× / 34.45× | 6.19× / 27.52× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.52× / 32.46× | 9.20× / 26.07× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.42× / 22.85× | 7.14× / 22.35× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 2.00× / 2.52× | 2.02× / 2.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 7.57× / 31.79× | 7.05× / 25.76× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.24× / 1.26× | 1.27× / 1.30× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 15.38× / 38.08× | 17.85× / 31.06× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 3 | 49.44× / 128.61× | 41.55× / 96.03× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 44.01× / 75.19× | 36.58× / 71.86× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 38.17× / 69.63× | 33.06× / 67.27× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 41.36× / 71.13× | 34.28× / 67.54× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 48.77× / 98.62× | 40.95× / 90.47× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 42.27× / 65.81× | 35.56× / 64.35× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 39.74× / 67.19× | 33.27× / 64.89× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.50× / 14.89× | 3.49× / 15.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 2.93× / 16.20× | 2.92× / 15.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 15.70× / 29.49× | 15.44× / 28.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.31× / 29.03× | 14.93× / 26.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 6.78× / 11.06× | 6.85× / 11.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 15.04× / 27.28× | 14.87× / 26.40× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 15.40× / 22.70× | 15.07× / 22.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 14.75× / 22.70× | 15.07× / 22.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 38.27× / 64.86× | 31.92× / 64.44× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 19.89× / 58.87× | 19.74× / 51.28× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 18.17× / 27.36× | 17.45× / 23.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.17× / 29.91× | 7.57× / 25.47× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.57× / 30.42× | 7.29× / 24.77× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 5.64× | 1.42× / 5.52× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.44× / 5.29× | 1.48× / 5.38× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.52× | 1.42× / 3.65× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.38× / 29.11× | 14.99× / 28.70× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 14.93× / 28.80× | 15.59× / 27.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 15.34× / 28.24× | 15.18× / 27.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.02× / 1.03× | 1.01× / 1.03× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 5.65× | 1.41× / 5.59× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.44× / 5.34× | 1.48× / 5.36× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 3.46× | 1.41× / 3.59× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.44× / 11.72× | 5.56× / 12.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 13.80× / 20.68× | 13.00× / 19.27× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.61× / — | 7.10× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.64× / 28.35× | 6.38× / 23.96× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.42× / 3.05× | 1.43× / 3.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.36× / 2.85× | 1.38× / 2.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.20× / 34.83× | 13.27× / 29.68× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.44× / 37.96× | 8.85× / 35.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 4.04× / 33.89× | 4.10× / 33.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 7.00× / 27.72× | 7.10× / 26.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.68× / 17.06× | 6.73× / 17.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.78× / 17.06× | 6.83× / 17.21× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 6.80× / 17.07× | 6.82× / 17.30× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 6.83× / 17.29× | 6.91× / 17.10× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 5.98× / 11.84× | 6.10× / 12.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.01× / 11.79× | 6.16× / 12.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.86× / 27.98× | 6.99× / 25.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| validateFn | validateFn | Supported subset | 9 / 3 / 0 | 1 | — / — | — / — | Values of a declared named type and pointers to them. Calls a method without arguments that returns bool or error; the error text is not kept. A nil pointer skips the call. A generated method name fails generation. |

## Fixed contract differences

| Source case | Reason | Velo / peer acceptance |
|---|---|---|
| TestEmail:9636:run-1 | Velo follows net/mail acceptance, which permits this domain spelling. | True / False |
| TestEmail:9660:run-1 | Velo accepts local email domains through net/mail. | True / False |
| TestEmail:9675:run-1 | Velo requires the parsed address to equal the input; net/mail rewrites this quoted local part. | False / True |
| TestHttpUrl:9008:run-13 | Velo forbids URL credentials. | False / True |
| TestInterfaceErrValidation:3441:run-1 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestInterfaceErrValidation:3441:run-2 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestMapDiveValidation:3563:run-1 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestMapDiveValidation:3563:run-2 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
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
| TestValidateFn:16009:run-1 | Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive. | True / False |
| TestValidateFn:16009:run-2 | Velo skips validateFn for a nil pointer, as it skips nested checks; go-playground rejects nil without an omission directive. | True / False |
| TestArrayDiveValidation:3658:run-1 | Velo continues into the slice after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestMapDiveValidation:3525:run-1 | Velo continues into the map after its length failure; go-playground stops the field. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15764:run-1 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15764:run-2 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15772:run-1 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15772:run-8 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestRegisterStructValidationMapRules:716:run-1 | Velo reports every failed rule on a field; go-playground stops at required. | Both reject; issue lists differ |
| TestRegisterStructValidationMapRules:716:run-3 | Velo reports every failed rule on a field; go-playground stops at required. | Both reject; issue lists differ |

## Fixed contract classes

go-playground has an option or an API path that changes the outcome of these cases. Velo follows one configuration. The tests compare Velo with go-playground in that configuration and require identical issue lists. These cases are not timed.

| Class | Cases | Velo contract | Peer configuration |
|---|---:|---|---|
| legacy_required | 15 | Velo checks required on a value struct. | Struct or Var with WithRequiredStructEnabled. |
| var_struct | 46 | Velo checks the rules of a struct value. go-playground Var skips them. | Struct on the model, which keeps the original tag. |

## Generation rejection checks

Velo must reject these inputs when it generates the model. A test generates each model again and requires the same error. go-playground panics on some inputs. For the others, go-playground gives a runtime result that the Velo contract does not accept.

| Reason | Inputs |
|---|---:|
| go-playground panics on this input | 87 |
| go-playground gives a fixed result for a missing field or a field of another kind; Velo needs a field of the same type | 71 |
| go-playground treats a missing field as absent or failed; Velo rejects a reference to a missing field | 27 |
| go-playground checks the reflect.Value.String text of a value that is not a string; Velo accepts the rule only on strings | 21 |
| go-playground compares the decimal text of an integer, so the alternative never matches; Velo rejects the alternative | 17 |
| go-playground checks no element without dive; Velo requires dive when an element holds a struct with rules | 15 |
| JSON object keys are text; Velo rejects map keys that are not scalars | 9 |
| go-playground reads the dynamic type of an any value with reflection; Velo supports only presence rules on any | 8 |
| go-playground fails every value when the method is missing or does not return bool or error; Velo rejects the method | 4 |
| go-playground uses an empty argument as empty text; Velo rejects an empty argument | 4 |
| JSON has no complex numbers, so Velo rejects complex fields | 2 |
| Velo models hold JSON data, so Velo rejects channel fields | 2 |
| Velo models hold JSON data, so Velo rejects function fields | 2 |
| go-playground compares the bool text, so another value never matches; Velo rejects the value | 2 |
| go-playground fails every value for a country without a postcode pattern; Velo rejects the country | 2 |
| JSON never sets a json:"-" field, but go-playground checks it; Velo requires velo:"-" on it | 1 |
| go-playground fails every file when the argument has no subtype; Velo accepts only image types that mimetype detects | 1 |

## Not applicable entries

These entries have no Velo form. Velo checks a typed struct model with generated methods. The entries are not runnable cases and not feature gaps.

| Reason | Entries |
|---|---:|
| StructPartial, StructExcept, and StructFiltered check a part of a struct. A Velo model checks all of its rules; declare a model with only the fields to check. | 50 |
| Var with an untyped nil has no type. Each Velo field has a type, and Velo checks typed nil pointers, slices, maps, and any values. | 13 |
| go-playground rejects a value that is not a struct at run time. Velo generates methods only on struct types. | 5 |
| go-playground panics on this input. | 3 |

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **90.89%** of runtime statements. The union with the new upstream and core tests covers **91.53%** (23 additional statements out of 3612). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8734.00 | 1.03× | 5 | True |
| Rules/timezone/valid/AllIssues | 8590.00 | 1.01× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 2969.00 | 0.25× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1116.00 | 0.44× | 0 | False |
| Rules/btc_addr/valid/AllIssues | 554.30 | 2.57× | 0 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 541.10 | 1.30× | 0 | False |
| Rules/json/invalid/AllIssues | 402.30 | 1.53× | 9 | False |
| Core/recursive/invalid/AllIssues | 257.20 | 11.06× | 9 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 364.20 | 2.42× | 0 | False |
| TestKeys/invalid/AllIssues | 130.00 | 12.60× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 122.70 | 9.07× | 1 | False |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 120.10 | 2.80× | 0 | False |
| TestStructStringValidation/invalid/AllIssues | 102.00 | 50.33× | 2 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 89.46 | 8.74× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 82.11 | 11.50× | 1 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 81.05 | 10.12× | 1 | False |

## Reproduce

Run correctness first in benchmarks/validator:

```sh
# After changing the source pin or recorder:
go run ./cmd/upstream-capture
# Normal deterministic generation:
go generate ./...
sh ../../scripts/check.sh benchmarks/validator
FUZZ=Upstream FUZZTIME=60s sh ../../scripts/fuzz.sh benchmarks/validator
VELO_UPSTREAM_REPORT=/tmp/upstream-cases.json go test -run '^TestUpstream' \
  -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-added.cover .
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
  --milestone 'Image and mimetype rules' /tmp/upstream-cases-images.json \
  --milestone 'go-playground tag names' /tmp/upstream-cases-tags.json \
  --milestone 'Recursive models and pointers to collections' /tmp/upstream-cases-recursive.json \
  --milestone 'Presence rules on any values' /tmp/upstream-cases-any.json \
  --milestone 'BCP 47 language tags' /tmp/upstream-cases-bcp47.json \
  --milestone 'Tagged unexported fields' /tmp/upstream-cases-private.json \
  --milestone 'Tag aliases' /tmp/upstream-cases-aliases.json \
  --milestone 'Struct-level rules' /tmp/upstream-cases-structlevel.json \
  --milestone 'driver.Valuer types' /tmp/upstream-cases-valuer.json \
  --history /tmp/upstream-matrix-prev-final.md \
  --current-label 'Not-applicable entries and stable case IDs' \
  --date 2026-10-24
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass --milestone LABEL REPORT for each saved case report to compare feature progress. Pass --history with the previous matrix to keep progress rows for stages without saved reports. The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

## Source-function accounting

Imported means replayed input cases from that function. It does not mean the complete function was ported. A zero means no runnable cases were transferred by the current extraction patterns.

| Upstream test function | Var | Struct | Field | Rule | Blocked entries |
|---|---:|---:|---:|---:|---:|
| TestStructLevelInvalidError | 0 | 1 | 0 | 0 | 0 |
| TestNameNamespace | 0 | 2 | 2 | 6 | 0 |
| TestBlankTagNameFuncOmitsNamespace | 0 | 0 | 2 | 0 | 0 |
| TestAnonymous | 0 | 2 | 2 | 0 | 0 |
| TestAnonymousSameStructDifferentTags | 0 | 2 | 2 | 1 | 0 |
| TestStructLevelReturnValidationErrors | 0 | 2 | 0 | 0 | 0 |
| TestStructLevelReturnValidationErrorsWithJSON | 0 | 2 | 0 | 0 | 0 |
| TestStructLevelValidations | 0 | 4 | 0 | 0 | 0 |
| TestRegisterStructValidationMapRules | 0 | 7 | 12 | 10 | 0 |
| TestAliasTags | 4 | 2 | 2 | 3 | 0 |
| TestAliasWithOrOperator | 0 | 13 | 13 | 0 | 0 |
| TestNilValidator | 0 | 0 | 0 | 0 | 0 |
| TestStructPartial | 0 | 0 | 0 | 0 | 0 |
| TestCrossStructLteFieldValidation | 4 | 7 | 22 | 1 | 0 |
| TestCrossStructLtFieldValidation | 4 | 6 | 16 | 1 | 0 |
| TestCrossStructGteFieldValidation | 4 | 7 | 22 | 1 | 0 |
| TestCrossStructGtFieldValidation | 4 | 6 | 16 | 1 | 0 |
| TestCrossStructNeFieldValidation | 12 | 6 | 6 | 1 | 0 |
| TestCrossStructEqFieldValidation | 12 | 6 | 6 | 1 | 0 |
| TestCrossNamespaceFieldValidation | 0 | 0 | 0 | 0 | 0 |
| TestExistsValidation | 0 | 2 | 2 | 0 | 0 |
| TestSQLValue2Validation | 3 | 0 | 0 | 0 | 2 |
| TestSQLValueValidation | 3 | 1 | 0 | 0 | 2 |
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
| TestUnixDomainSocketExistsValidation | 5 | 0 | 0 | 0 | 0 |
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 0 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 2 | 0 | 0 | 0 | 0 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 0 |
| TestInterfaceErrValidation | 4 | 7 | 7 | 12 | 0 |
| TestMapDiveValidation | 3 | 6 | 6 | 9 | 0 |
| TestArrayDiveValidation | 2 | 9 | 9 | 27 | 0 |
| TestNilStructPointerValidation | 0 | 6 | 4 | 0 | 0 |
| TestSSNValidation | 5 | 0 | 0 | 0 | 0 |
| TestLongitudeValidation | 10 | 0 | 0 | 0 | 0 |
| TestLatitudeValidation | 10 | 0 | 0 | 0 | 0 |
| TestDataURIValidation | 11 | 0 | 0 | 0 | 0 |
| TestMultibyteValidation | 10 | 0 | 0 | 0 | 0 |
| TestPrintableASCIIValidation | 11 | 0 | 0 | 0 | 0 |
| TestASCIIValidation | 10 | 0 | 0 | 0 | 0 |
| TestUUID5Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID4Validation | 6 | 0 | 0 | 0 | 0 |
| TestUUID3Validation | 5 | 0 | 0 | 0 | 0 |
| TestUUIDValidation | 10 | 0 | 0 | 0 | 0 |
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
| TestExcludesAllValidation | 5 | 2 | 2 | 0 | 0 |
| TestExcludesValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsRuneValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsAnyValidation | 2 | 2 | 2 | 0 | 0 |
| TestContainsValidation | 2 | 2 | 2 | 0 | 0 |
| TestIsNeFieldValidation | 10 | 6 | 6 | 1 | 0 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 0 |
| TestIsNeIgnoreCaseValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsEqFieldValidation | 10 | 6 | 6 | 1 | 0 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 0 |
| TestIsEqIgnoreCaseValidation | 2 | 0 | 0 | 0 | 0 |
| TestOneOfValidation | 20 | 0 | 0 | 0 | 0 |
| TestOneOfCIValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoneOfValidation | 24 | 0 | 0 | 0 | 0 |
| TestNoneOfCIValidation | 15 | 0 | 0 | 0 | 0 |
| TestBase32Validation | 7 | 0 | 0 | 0 | 0 |
| TestBase64Validation | 4 | 0 | 0 | 0 | 0 |
| TestBase64URLValidation | 13 | 0 | 0 | 0 | 0 |
| TestBase64RawURLValidation | 13 | 0 | 0 | 0 | 0 |
| TestFileValidation | 4 | 0 | 0 | 0 | 0 |
| TestImageValidation | 6 | 0 | 0 | 0 | 0 |
| TestMIMETypeValidation | 8 | 0 | 0 | 0 | 0 |
| TestFilePathValidation | 5 | 0 | 0 | 0 | 0 |
| TestEthereumAddressValidation | 16 | 0 | 0 | 0 | 0 |
| TestEthereumAddressChecksumValidation | 13 | 0 | 0 | 0 | 0 |
| TestBitcoinAddressValidation | 79 | 0 | 0 | 0 | 0 |
| TestBitcoinBech32AddressValidation | 20 | 0 | 0 | 0 | 0 |
| TestNoStructLevelValidation | 0 | 4 | 8 | 8 | 0 |
| TestStructOnlyValidation | 0 | 3 | 11 | 12 | 0 |
| TestGtField | 13 | 12 | 21 | 24 | 0 |
| TestLtField | 12 | 12 | 21 | 24 | 0 |
| TestFieldContains | 3 | 2 | 0 | 0 | 0 |
| TestFieldExcludes | 3 | 2 | 0 | 0 | 0 |
| TestContainsAndExcludes | 0 | 2 | 0 | 0 | 0 |
| TestLteField | 12 | 12 | 21 | 24 | 0 |
| TestGteField | 12 | 12 | 21 | 24 | 0 |
| TestValidateByTagAndValue | 1 | 0 | 0 | 0 | 2 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 1 | 0 | 0 | 0 |
| TestBadParams | 1 | 0 | 0 | 0 | 0 |
| TestLength | 2 | 0 | 0 | 0 | 0 |
| TestIsGt | 10 | 6 | 6 | 2 | 0 |
| TestIsGte | 10 | 6 | 6 | 2 | 0 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 10 | 6 | 6 | 2 | 0 |
| TestIsLte | 10 | 6 | 6 | 2 | 0 |
| TestUrnRFC2141 | 41 | 0 | 0 | 0 | 0 |
| TestUrnRFC8141 | 43 | 0 | 0 | 0 | 0 |
| TestUrl | 44 | 0 | 0 | 0 | 0 |
| TestHttpUrl | 42 | 0 | 0 | 0 | 0 |
| TestHttpsUrl | 42 | 0 | 0 | 0 | 0 |
| TestUri | 33 | 0 | 0 | 0 | 0 |
| TestOrigin | 75 | 0 | 0 | 0 | 0 |
| TestOrTag | 6 | 1 | 1 | 2 | 0 |
| TestCmyk | 7 | 0 | 0 | 0 | 0 |
| TestHsla | 8 | 0 | 0 | 0 | 0 |
| TestHsl | 6 | 0 | 0 | 0 | 0 |
| TestRgba | 8 | 0 | 0 | 0 | 0 |
| TestRgb | 7 | 0 | 0 | 0 | 0 |
| TestE164 | 9 | 0 | 0 | 0 | 0 |
| TestEmail | 16 | 0 | 0 | 0 | 0 |
| TestHexColor | 4 | 0 | 0 | 0 | 0 |
| TestHexadecimal | 4 | 0 | 0 | 0 | 0 |
| TestNumber | 9 | 0 | 0 | 0 | 0 |
| TestNumeric | 9 | 0 | 0 | 0 | 0 |
| TestBoolean | 8 | 0 | 0 | 0 | 0 |
| TestAlphaNumeric | 2 | 0 | 0 | 0 | 0 |
| TestAlpha | 5 | 0 | 0 | 0 | 0 |
| TestAlphaSpace | 4 | 0 | 0 | 0 | 0 |
| TestAlphaNumericSpace | 12 | 0 | 0 | 0 | 0 |
| TestStructStringValidation | 0 | 2 | 28 | 8 | 0 |
| TestStructInt32Validation | 0 | 2 | 20 | 8 | 0 |
| TestStructUint64Validation | 0 | 2 | 12 | 8 | 0 |
| TestStructFloat64Validation | 0 | 2 | 14 | 8 | 0 |
| TestStructSliceValidation | 0 | 2 | 12 | 8 | 0 |
| TestInvalidStruct | 0 | 0 | 0 | 0 | 0 |
| TestInvalidValidatorFunction | 0 | 0 | 0 | 0 | 0 |
| TestCustomFieldName | 0 | 2 | 8 | 0 | 0 |
| TestMultipleRecursiveExtractStructCache | 0 | 0 | 0 | 0 | 0 |
| TestPointerAndOmitEmpty | 0 | 5 | 5 | 10 | 0 |
| TestRequired | 0 | 1 | 1 | 0 | 0 |
| TestBoolEqual | 0 | 2 | 2 | 0 | 0 |
| TestTranslations | 0 | 2 | 2 | 0 | 0 |
| TestTranslationErrors | 0 | 0 | 0 | 0 | 0 |
| TestStructFiltered | 0 | 0 | 0 | 0 | 0 |
| TestRequiredPtr | 0 | 9 | 9 | 0 | 0 |
| TestAlphaUnicodeValidation | 11 | 0 | 0 | 0 | 0 |
| TestAlphanumericUnicodeValidation | 12 | 0 | 0 | 0 | 0 |
| TestArrayStructNamespace | 0 | 1 | 3 | 0 | 0 |
| TestMapStructNamespace | 0 | 1 | 1 | 2 | 0 |
| TestFieldLevelName | 0 | 0 | 0 | 0 | 1 |
| TestValidateStructRegisterCtx | 0 | 0 | 0 | 0 | 1 |
| TestHostnameRFC952Validation | 26 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123Validation | 31 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 25 | 0 | 0 | 0 | 0 |
| TestIsDefault | 0 | 4 | 9 | 0 | 0 |
| TestUniqueValidation | 48 | 2 | 0 | 0 | 0 |
| TestUniqueValidationStructSlice | 3 | 0 | 0 | 0 | 0 |
| TestUniqueValidationStructPtrSlice | 3 | 0 | 0 | 0 | 0 |
| TestUniqueValidationNilPtrSlice | 4 | 6 | 6 | 0 | 0 |
| TestHTMLValidation | 9 | 0 | 0 | 0 | 0 |
| TestHTMLEncodedValidation | 16 | 0 | 0 | 0 | 0 |
| TestURLEncodedValidation | 11 | 0 | 0 | 0 | 0 |
| TestKeys | 0 | 4 | 12 | 12 | 0 |
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
| TestKeyOrs | 0 | 6 | 6 | 6 | 0 |
| TestStructLevelValidationsPointerPassing | 0 | 1 | 0 | 0 | 0 |
| TestDirValidation | 6 | 0 | 0 | 0 | 0 |
| TestDirPathValidation | 5 | 0 | 0 | 0 | 0 |
| TestStartsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestStartsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestRequiredIf | 0 | 2 | 23 | 0 | 0 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 0 |
| TestRequiredUnless | 0 | 6 | 32 | 0 | 0 |
| TestSkipUnless | 0 | 3 | 28 | 0 | 0 |
| TestRequiredWith | 0 | 1 | 19 | 0 | 0 |
| TestExcludedWith | 0 | 3 | 30 | 0 | 0 |
| TestExcludedWithout | 0 | 3 | 28 | 0 | 0 |
| TestExcludedWithAll | 0 | 3 | 30 | 0 | 0 |
| TestExcludedWithoutAll | 0 | 3 | 28 | 0 | 0 |
| TestRequiredWithAll | 0 | 2 | 19 | 0 | 0 |
| TestRequiredWithout | 0 | 5 | 20 | 8 | 0 |
| TestRequiredWithoutAll | 0 | 2 | 15 | 0 | 0 |
| TestExcludedIf | 0 | 11 | 23 | 0 | 0 |
| TestExcludedUnless | 0 | 7 | 14 | 0 | 0 |
| TestLookup | 0 | 1 | 2 | 0 | 0 |
| TestAbilityToValidateNils | 0 | 0 | 0 | 0 | 2 |
| TestRequiredWithoutPointers | 0 | 2 | 4 | 0 | 0 |
| TestRequiredWithoutAllPointers | 0 | 2 | 4 | 0 | 0 |
| TestGetTag | 0 | 0 | 0 | 0 | 1 |
| TestJSONValidation | 42 | 0 | 0 | 0 | 0 |
| TestJWTValidation | 6 | 0 | 0 | 0 | 0 |
| Test_hostnameport_validator | 0 | 9 | 9 | 0 | 0 |
| Test_port_validator | 0 | 26 | 26 | 0 | 0 |
| Test_port_validator_unsupported_types | 0 | 0 | 0 | 0 | 0 |
| TestLowercaseValidation | 3 | 0 | 0 | 0 | 0 |
| TestUppercaseValidation | 3 | 0 | 0 | 0 | 0 |
| TestDatetimeValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha2Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha2EUValidation | 2 | 0 | 0 | 0 | 0 |
| TestIsIso31662Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3Validation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166Alpha3EUValidation | 3 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericValidation | 6 | 0 | 0 | 0 | 0 |
| TestIsIso3166AlphaNumericEUValidation | 4 | 0 | 0 | 0 | 0 |
| TestCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestEUCountryCodeValidation | 8 | 0 | 0 | 0 | 0 |
| TestIsIso4217Validation | 12 | 0 | 0 | 0 | 0 |
| TestIsIso4217NumericValidation | 11 | 0 | 0 | 0 | 0 |
| TestTimeZoneValidation | 5 | 0 | 0 | 0 | 0 |
| TestDurationType | 0 | 2 | 2 | 0 | 0 |
| TestBCP47LanguageTagValidation | 9 | 0 | 0 | 0 | 0 |
| TestBCP47StrictLanguageTagValidation | 65 | 0 | 0 | 0 | 0 |
| TestBicIso2014FormatValidation | 10 | 0 | 0 | 0 | 0 |
| TestBicIso2022FormatValidation | 43 | 0 | 0 | 0 | 0 |
| TestSemverFormatValidation | 47 | 0 | 0 | 0 | 0 |
| TestCveFormatValidation | 13 | 0 | 0 | 0 | 0 |
| TestRFC1035LabelFormatValidation | 11 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2 | 7 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field | 0 | 9 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_WrongField | 0 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_MissingParam | 0 | 0 | 0 | 0 | 0 |
| TestPostCodeByIso3166Alpha2Field_InvalidKind | 0 | 0 | 0 | 0 | 0 |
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
| TestMultiOrOperatorGroup | 0 | 5 | 5 | 10 | 0 |
| TestCronExpressionValidation | 17 | 0 | 0 | 0 | 0 |
| TestNestedStructValidation | 0 | 10 | 10 | 1 | 8 |
| TestTimeRequired | 0 | 1 | 1 | 0 | 0 |
| TestOmitNilAndRequired | 0 | 6 | 20 | 40 | 0 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 7 | 0 | 0 | 0 | 0 |
| TestPrivateFieldsStruct | 0 | 9 | 0 | 0 | 0 |
| TestValidateFn | 0 | 9 | 9 | 0 | 0 |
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
| TestValuerInterface | 0 | 25 | 45 | 0 | 0 |

Source inventory: 4346 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
