# Upstream validator support and speed matrix

Recorded 2026-10-29. Upstream: go-playground/validator v10.30.5.

The adapter runs **3926 cases across 189 upstream tag names** from 267 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1985 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 541 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 1009 | 1081 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 391 | 421 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 294 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 257 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 165 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3861 runnable cases agree on acceptance.** 4 cases have fixed acceptance differences. 61 cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. 275 further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. Rejection checks are not runnable cases. 145 entries are not applicable, because they have no Velo form. 8 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| Type rules instead of tag aliases | 3913 | 1985 / 529 / 1008 / 391 | 0 | 0 | 0 |
| Function rules | 3923 | 1985 / 539 / 1008 / 391 | 10 | 10 | 10 |
| Named times | 3925 | 1985 / 540 / 1009 / 391 | 2 | 1 | 1 |
| Named map keys | 3926 | 1985 / 541 / 1009 / 391 | 1 | 1 | 1 |
| go-playground rule semantics | 3926 | 1985 / 541 / 1009 / 391 | 0 | 0 | 0 |

Type rules instead of tag aliases removes 46 runnable cases. Velo has no tag aliases now. A VeloTag method gives the rules of a named type, so the inventory marks these cases not applicable.

## Missing-feature priorities

No inventory entry is blocked. Each entry is a runnable case, a generation check, or not applicable. The inventory retains each reason. Native implementations must keep generation errors for unsupported assertions.

## Method

The capture command reads the upstream module from the Go module cache. The manifest and go.sum pin the module version and module checksum. The capture command copies the module to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion occur only in the comparison, outside AllIssues timing. Velo IsValid uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. The importer ports the custom validators of the upstream tests to func rules. go-playground aliases, custom validators that read go-playground metadata, and custom type functions other than driver.Valuer are not applicable. Partial/filtered struct APIs, untyped nil values, invalid-value errors and expected panics are not applicable. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance through Velo IsValid; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists before timing. Velo calls ValidateAll, and the peer returns its normal errors; peer error creation is included, and the conversion to Velo issues is not. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes and first-error order. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| any/duplicates | 308.70 | 882.10 | 2.86× | 7 / 22 |
| any/invalid | 387.70 | 1891.00 | 4.88× | 9 / 51 |
| any/nil | 35.34 | 641.90 | 18.16× | 1 / 18 |
| any/valid | 302.20 | 1343.00 | 4.44× | 5 / 31 |
| dive/invalid | 34.04 | 457.40 | 13.44× | 2 / 17 |
| dive/valid | 2.74 | 322.10 | 117.47× | 0 / 11 |
| empty | 1.78 | 30.02 | 16.85× | 0 / 0 |
| integer_bounds/high | 17.45 | 220.20 | 12.62× | 1 / 7 |
| integer_bounds/low | 18.88 | 199.60 | 10.57× | 1 / 7 |
| integer_bounds/valid | 1.81 | 94.16 | 52.05× | 0 / 1 |
| length/invalid | 17.73 | 211.80 | 11.95× | 1 / 7 |
| length/invalid_utf8 | 4.08 | 79.60 | 19.51× | 0 / 1 |
| length/valid | 3.50 | 79.57 | 22.77× | 0 / 1 |
| multiple_rules/valid | 44.83 | 125.80 | 2.81× | 0 / 1 |
| nested/invalid | 84.69 | 498.10 | 5.88× | 3 / 15 |
| nested/nil | 18.78 | 159.60 | 8.50× | 1 / 5 |
| nested/valid | 2.23 | 289.70 | 129.79× | 0 / 8 |
| pointer_collections/elements | 101.70 | 597.90 | 5.88× | 6 / 18 |
| pointer_collections/invalid | 219.80 | 1023.00 | 4.65× | 9 / 32 |
| pointer_collections/nil | 19.67 | 175.40 | 8.92× | 1 / 5 |
| pointer_collections/valid | 95.09 | 721.00 | 7.58× | 4 / 21 |
| recursive/invalid | 384.40 | 2239.00 | 5.82× | 13 / 64 |
| recursive/valid | 78.54 | 1115.00 | 14.20× | 2 / 25 |
| required_pointers/nil | 67.42 | 405.40 | 6.01× | 2 / 13 |
| required_pointers/zero | 1.99 | 194.70 | 98.04× | 0 / 6 |
| required_slice/empty | 1.82 | 77.31 | 42.38× | 0 / 1 |
| required_slice/nil | 16.69 | 206.50 | 12.37× | 1 / 7 |
| required_slice/valid | 1.78 | 75.35 | 42.28× | 0 / 1 |
| required_values/invalid | 68.66 | 521.80 | 7.60× | 2 / 19 |
| required_values/valid | 1.98 | 148.80 | 75.00× | 0 / 3 |
| siblings/invalid | 16.86 | 273.40 | 16.22× | 1 / 10 |
| siblings/valid | 1.81 | 155.70 | 86.16× | 0 / 4 |
| slice_bounds/empty | 18.75 | 214.10 | 11.42× | 1 / 7 |
| slice_bounds/long | 17.39 | 235.40 | 13.54× | 1 / 7 |
| slice_bounds/valid | 1.81 | 103.60 | 57.24× | 0 / 1 |
| string_bounds/empty | 19.23 | 208.00 | 10.82× | 1 / 7 |
| string_bounds/long | 21.11 | 235.60 | 11.16× | 1 / 7 |
| string_bounds/valid | 3.45 | 92.51 | 26.80× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues times the Velo issues and the peer errors, without peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 18.75 | 213.20 | 11.37× | 1 / 7 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.88 | 214.90 | 43.99× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 5.25 | 85.49 | 16.28× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.83 | 85.71 | 17.74× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 18.76 | 214.80 | 11.45× | 1 / 7 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.88 | 215.50 | 44.17× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 5.26 | 84.77 | 16.13× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.83 | 84.32 | 17.45× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 18.70 | 12352.00 | 660.53× | 1 / 225 |
| TestAbilityToValidateNils/invalid/Check | 4.89 | 12446.00 | 2545.71× | 0 / 225 |
| TestAbilityToValidateNils/valid/AllIssues | 5.29 | 12157.00 | 2300.28× | 0 / 219 |
| TestAbilityToValidateNils/valid/Check | 4.84 | 12306.00 | 2543.61× | 0 / 219 |
| TestAnonymous/invalid/AllIssues | 19.09 | 357.20 | 18.71× | 1 / 10 |
| TestAnonymous/invalid/Check | 4.91 | 364.90 | 74.27× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.25 | 40.11 | 7.64× | 0 / 0 |
| TestAnonymous/valid/Check | 4.77 | 40.15 | 8.42× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 18.83 | 259.80 | 13.80× | 1 / 8 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.88 | 261.30 | 53.56× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.26 | 131.40 | 24.98× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.77 | 130.20 | 27.30× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 201.50 | 1534.00 | 7.61× | 6 / 50 |
| TestArrayDiveValidation/invalid/Check | 5.12 | 1545.00 | 301.46× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 39.23 | 516.60 | 13.17× | 2 / 16 |
| TestArrayStructNamespace/invalid/Check | 4.92 | 517.20 | 105.02× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 18.84 | 199.90 | 10.61× | 1 / 7 |
| TestBoolEqual/invalid/Check | 4.82 | 199.50 | 41.38× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.26 | 63.77 | 12.12× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.88 | 63.83 | 13.09× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 19.17 | 217.80 | 11.36× | 1 / 7 |
| TestChangeTag/invalid/Check | 5.49 | 217.40 | 39.62× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 5.73 | 87.87 | 15.33× | 0 / 1 |
| TestChangeTag/valid/Check | 5.57 | 87.31 | 15.68× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 26.54 | 417.60 | 15.73× | 1 / 12 |
| TestContainsAndExcludes/invalid/Check | 7.23 | 420.80 | 58.23× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 40.54 | 276.40 | 6.82× | 1 / 9 |
| TestContainsAnyValidation/invalid/Check | 24.34 | 279.90 | 11.50× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 14.92 | 144.70 | 9.70× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.40 | 145.10 | 10.08× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 20.82 | 263.80 | 12.67× | 1 / 9 |
| TestContainsRuneValidation/invalid/Check | 6.75 | 263.90 | 39.09× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 6.84 | 136.20 | 19.90× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.93 | 135.70 | 19.59× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 20.71 | 260.10 | 12.56× | 1 / 9 |
| TestContainsValidation/invalid/Check | 6.74 | 260.50 | 38.64× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 6.95 | 130.70 | 18.80× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.78 | 129.40 | 19.10× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 19.53 | 425.50 | 21.79× | 1 / 12 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.22 | 429.70 | 82.27× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 5.70 | 258.50 | 45.37× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.16 | 257.80 | 49.98× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 68.28 | 1068.00 | 15.64× | 2 / 28 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.33 | 1072.00 | 201.01× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.15 | 694.10 | 112.79× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.54 | 698.50 | 125.97× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 91.79 | 1392.00 | 15.17× | 2 / 37 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.58 | 1384.00 | 248.21× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 6.39 | 808.40 | 126.57× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.64 | 800.50 | 141.83× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 67.98 | 1054.00 | 15.50× | 2 / 28 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.30 | 1067.00 | 201.24× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.16 | 686.60 | 111.50× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.42 | 684.60 | 126.38× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 92.27 | 1388.00 | 15.04× | 2 / 37 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.62 | 1394.00 | 248.22× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.40 | 800.00 | 125.08× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.67 | 798.80 | 140.96× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 19.51 | 442.10 | 22.66× | 1 / 12 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.36 | 447.10 | 83.35× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 5.67 | 263.90 | 46.55× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.12 | 262.10 | 51.20× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 70.49 | 689.00 | 9.77× | 2 / 24 |
| TestCustomFieldName/invalid/Check | 4.88 | 695.80 | 142.73× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.26 | 58.81 | 11.18× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.78 | 58.97 | 12.35× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.42 | 104.70 | 19.30× | 0 / 1 |
| TestDurationType/valid/Check | 4.86 | 106.10 | 21.84× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 19.38 | 260.60 | 13.45× | 1 / 9 |
| TestEndsNotWithValidation/invalid/Check | 5.01 | 262.80 | 52.41× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.35 | 130.80 | 24.43× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.94 | 129.60 | 26.25× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 19.06 | 257.20 | 13.49× | 1 / 9 |
| TestEndsWithValidation/invalid/Check | 4.95 | 261.10 | 52.74× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.42 | 129.60 | 23.89× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.02 | 129.20 | 25.73× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 19.52 | 445.50 | 22.82× | 1 / 11 |
| TestExcludedIf/invalid/Check | 5.06 | 450.50 | 89.03× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.51 | 283.30 | 51.38× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.97 | 278.00 | 55.90× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 18.86 | 392.50 | 20.81× | 1 / 10 |
| TestExcludedUnless/invalid/Check | 4.93 | 395.70 | 80.18× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.48 | 242.30 | 44.23× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.91 | 238.50 | 48.59× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 146.60 | 2757.00 | 18.81× | 3 / 63 |
| TestExcludedWith/invalid/Check | 4.90 | 2771.00 | 565.97× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.14 | 2037.00 | 331.60× | 0 / 32 |
| TestExcludedWith/valid/Check | 5.04 | 2038.00 | 404.12× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 146.60 | 3532.00 | 24.09× | 3 / 75 |
| TestExcludedWithAll/invalid/Check | 4.99 | 3621.00 | 726.38× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.51 | 2450.00 | 376.06× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.06 | 2458.00 | 485.96× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 147.70 | 2779.00 | 18.82× | 3 / 66 |
| TestExcludedWithout/invalid/Check | 4.91 | 2796.00 | 569.10× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 5.94 | 1695.00 | 285.55× | 0 / 30 |
| TestExcludedWithout/valid/Check | 5.00 | 1693.00 | 338.87× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 149.90 | 3684.00 | 24.58× | 3 / 78 |
| TestExcludedWithoutAll/invalid/Check | 4.98 | 3724.00 | 747.79× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.06 | 1851.00 | 305.45× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 4.95 | 1871.00 | 378.06× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 28.40 | 280.60 | 9.88× | 1 / 9 |
| TestExcludesAllValidation/invalid/Check | 14.68 | 278.20 | 18.95× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 23.87 | 148.30 | 6.21× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.33 | 148.30 | 6.10× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 22.23 | 268.70 | 12.09× | 1 / 9 |
| TestExcludesRuneValidation/invalid/Check | 6.90 | 269.20 | 38.99× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 6.93 | 133.80 | 19.29× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.76 | 134.10 | 19.82× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 20.64 | 261.10 | 12.65× | 1 / 9 |
| TestExcludesValidation/invalid/Check | 6.78 | 263.30 | 38.83× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 6.93 | 131.60 | 18.99× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.77 | 130.20 | 19.24× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 18.89 | 174.00 | 9.21× | 1 / 5 |
| TestExistsValidation/invalid/Check | 4.85 | 174.50 | 35.97× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.26 | 74.06 | 14.08× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.88 | 73.99 | 15.15× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 21.16 | 321.60 | 15.20× | 1 / 10 |
| TestFieldContains/invalid/Check | 6.73 | 325.50 | 48.36× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 6.94 | 190.10 | 27.40× | 0 / 4 |
| TestFieldContains/valid/Check | 6.76 | 189.80 | 28.08× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 21.39 | 322.10 | 15.06× | 1 / 10 |
| TestFieldExcludes/invalid/Check | 6.77 | 325.70 | 48.13× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 6.95 | 189.10 | 27.20× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.74 | 191.80 | 28.44× | 0 / 4 |
| TestGtField/invalid/AllIssues | 28.07 | 379.40 | 13.52× | 1 / 11 |
| TestGtField/invalid/Check | 13.61 | 385.50 | 28.32× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.23 | 233.70 | 16.42× | 0 / 4 |
| TestGtField/valid/Check | 13.62 | 235.40 | 17.28× | 0 / 4 |
| TestGteField/invalid/AllIssues | 30.48 | 386.10 | 12.67× | 1 / 11 |
| TestGteField/invalid/Check | 16.89 | 389.30 | 23.05× | 0 / 11 |
| TestGteField/valid/AllIssues | 12.97 | 233.10 | 17.97× | 0 / 4 |
| TestGteField/valid/Check | 12.38 | 231.90 | 18.73× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 116.20 | 816.70 | 7.03× | 4 / 24 |
| TestInterfaceErrValidation/invalid/Check | 9.91 | 820.00 | 82.77× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.25 | 122.40 | 23.32× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.77 | 120.80 | 25.32× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 20.57 | 255.00 | 12.40× | 1 / 8 |
| TestIsDefault/invalid/Check | 4.85 | 262.40 | 54.06× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 5.42 | 121.60 | 22.44× | 0 / 1 |
| TestIsDefault/valid/Check | 4.86 | 121.10 | 24.93× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 19.32 | 334.90 | 17.33× | 1 / 10 |
| TestIsEqFieldValidation/invalid/Check | 5.15 | 339.30 | 65.86× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.73 | 190.40 | 33.22× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.17 | 188.10 | 36.39× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 5.83 | 481.80 | 82.71× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.68 | 485.70 | 85.53× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 18.82 | 213.40 | 11.34× | 1 / 7 |
| TestIsEqValidation/invalid/Check | 4.86 | 213.70 | 43.96× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.40 | 84.20 | 15.59× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.87 | 82.75 | 17.00× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 27.03 | 243.30 | 9.00× | 1 / 7 |
| TestIsGt/invalid/Check | 12.60 | 244.80 | 19.43× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.07 | 108.70 | 8.32× | 0 / 1 |
| TestIsGt/valid/Check | 12.56 | 108.60 | 8.65× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 31.39 | 258.30 | 8.23× | 1 / 7 |
| TestIsGte/invalid/Check | 16.82 | 260.10 | 15.46× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.11 | 102.90 | 9.26× | 0 / 1 |
| TestIsGte/valid/Check | 10.69 | 103.10 | 9.64× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 27.32 | 252.20 | 9.23× | 1 / 7 |
| TestIsLt/invalid/Check | 12.61 | 251.60 | 19.95× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.09 | 111.70 | 8.53× | 0 / 1 |
| TestIsLt/valid/Check | 12.61 | 111.60 | 8.85× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 31.44 | 266.30 | 8.47× | 1 / 7 |
| TestIsLte/invalid/Check | 16.81 | 267.20 | 15.90× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.14 | 113.00 | 10.14× | 0 / 1 |
| TestIsLte/valid/Check | 10.60 | 108.10 | 10.20× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 19.59 | 347.70 | 17.75× | 1 / 11 |
| TestIsNeFieldValidation/invalid/Check | 5.34 | 349.00 | 65.33× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.67 | 181.80 | 32.06× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.07 | 181.90 | 35.88× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 18.91 | 216.90 | 11.47× | 1 / 7 |
| TestIsNeValidation/invalid/Check | 4.83 | 218.10 | 45.12× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.35 | 91.26 | 17.06× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.82 | 88.91 | 18.43× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 132.10 | 527.80 | 4.00× | 6 / 14 |
| TestKeyOrs/invalid/Check | 16.98 | 539.60 | 31.78× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 95.89 | 349.00 | 3.64× | 4 / 8 |
| TestKeyOrs/valid/Check | 30.34 | 344.40 | 11.35× | 0 / 8 |
| TestKeys/invalid/AllIssues | 388.00 | 1393.00 | 3.59× | 16 / 37 |
| TestKeys/invalid/Check | 21.37 | 1407.00 | 65.84× | 0 / 37 |
| TestKeys/valid/AllIssues | 259.50 | 909.40 | 3.50× | 12 / 22 |
| TestKeys/valid/Check | 78.43 | 921.20 | 11.75× | 0 / 22 |
| TestKeysCustomValidation/invalid/AllIssues | 448.20 | 15244.00 | 34.01× | 13 / 276 |
| TestKeysCustomValidation/invalid/Check | 30.16 | 14812.00 | 491.11× | 0 / 276 |
| TestLenValidation/invalid/AllIssues | 18.96 | 216.30 | 11.41× | 1 / 7 |
| TestLenValidation/invalid/Check | 4.89 | 215.70 | 44.11× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.41 | 84.03 | 15.54× | 0 / 1 |
| TestLenValidation/valid/Check | 4.86 | 82.71 | 17.01× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.30 | 324.80 | 61.25× | 0 / 8 |
| TestLookup/valid/Check | 4.90 | 330.80 | 67.55× | 0 / 8 |
| TestLtField/invalid/AllIssues | 27.81 | 376.90 | 13.55× | 1 / 11 |
| TestLtField/invalid/Check | 8.99 | 375.50 | 41.78× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.17 | 228.70 | 16.14× | 0 / 4 |
| TestLtField/valid/Check | 13.53 | 230.40 | 17.03× | 0 / 4 |
| TestLteField/invalid/AllIssues | 29.63 | 385.10 | 13.00× | 1 / 11 |
| TestLteField/invalid/Check | 9.69 | 386.50 | 39.89× | 0 / 11 |
| TestLteField/valid/AllIssues | 12.94 | 232.90 | 18.00× | 0 / 4 |
| TestLteField/valid/Check | 12.34 | 228.60 | 18.53× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 188.00 | 830.00 | 4.41× | 8 / 20 |
| TestMapDiveValidation/invalid/Check | 30.88 | 837.40 | 27.12× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 136.80 | 819.90 | 5.99× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 35.55 | 828.60 | 23.31× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 95.94 | 294.40 | 3.07× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 31.53 | 297.30 | 9.43× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 132.30 | 430.50 | 3.25× | 6 / 11 |
| TestMapEmptyStructValueNoError/invalid/Check | 27.82 | 436.40 | 15.69× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 89.65 | 305.70 | 3.41× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 30.38 | 303.20 | 9.98× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 42.55 | 86.54 | 2.03× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.61 | 87.49 | 11.50× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 219.40 | 688.70 | 3.14× | 10 / 16 |
| TestMapNestedEmptyStructs/invalid/Check | 26.89 | 695.30 | 25.86× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 176.10 | 559.40 | 3.18× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 55.28 | 558.80 | 10.11× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 114.80 | 388.70 | 3.39× | 5 / 11 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.65 | 392.10 | 14.71× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 90.09 | 270.90 | 3.01× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.54 | 273.40 | 8.95× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 135.70 | 494.80 | 3.65× | 6 / 14 |
| TestMapPointerStructFallback/invalid/Check | 26.92 | 500.40 | 18.59× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 95.76 | 319.00 | 3.33× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 34.59 | 318.60 | 9.21× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 95.08 | 238.30 | 2.51× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.22 | 238.20 | 8.15× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 127.80 | 407.90 | 3.19× | 6 / 12 |
| TestMapSliceValueNoFallback/invalid/Check | 26.99 | 408.00 | 15.12× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 89.71 | 282.10 | 3.14× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.09 | 282.10 | 9.38× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 141.30 | 447.50 | 3.17× | 6 / 12 |
| TestMapStructBasicValidation/invalid/Check | 27.77 | 446.60 | 16.08× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 138.90 | 486.00 | 3.50× | 6 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 30.27 | 491.90 | 16.25× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 96.56 | 347.30 | 3.60× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 31.20 | 347.60 | 11.14× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 145.70 | 717.80 | 4.93× | 7 / 17 |
| TestMapStructNamespace/invalid/Check | 28.73 | 722.70 | 25.15× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 138.10 | 452.90 | 3.28× | 6 / 13 |
| TestMapStructPointerValidation/invalid/Check | 26.19 | 453.50 | 17.32× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 182.00 | 725.00 | 3.98× | 7 / 17 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 32.21 | 729.40 | 22.65× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 134.50 | 468.50 | 3.48× | 6 / 12 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 27.34 | 464.60 | 16.99× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 18.79 | 226.20 | 12.04× | 1 / 7 |
| TestMaxValidation/invalid/Check | 4.84 | 225.60 | 46.56× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.37 | 95.88 | 17.84× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.84 | 94.34 | 19.48× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 20.70 | 240.50 | 11.62× | 1 / 7 |
| TestMinMaxValidation/invalid/Check | 4.92 | 242.70 | 49.34× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.46 | 109.40 | 20.05× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.88 | 109.30 | 22.41× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 18.72 | 214.40 | 11.45× | 1 / 7 |
| TestMinValidation/invalid/Check | 4.84 | 219.80 | 45.41× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.38 | 90.76 | 16.88× | 0 / 1 |
| TestMinValidation/valid/Check | 4.86 | 89.89 | 18.48× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 20.69 | 282.90 | 13.67× | 1 / 8 |
| TestMultiOrOperatorGroup/invalid/Check | 4.91 | 286.70 | 58.36× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 5.32 | 122.70 | 23.08× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.89 | 122.30 | 25.01× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 44.95 | 579.10 | 12.88× | 2 / 18 |
| TestNameNamespace/invalid/Check | 4.92 | 583.40 | 118.53× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.12 | 429.90 | 70.22× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.92 | 430.80 | 87.63× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 20.50 | 8554.00 | 417.27× | 1 / 155 |
| TestNestedStructValidation/invalid/Check | 4.93 | 8724.00 | 1769.22× | 0 / 155 |
| TestNestedStructValidation/valid/AllIssues | 5.49 | 3169.00 | 577.34× | 0 / 54 |
| TestNestedStructValidation/valid/Check | 4.90 | 3128.00 | 638.37× | 0 / 54 |
| TestNilStructPointerValidation/invalid/AllIssues | 18.69 | 173.30 | 9.27× | 1 / 5 |
| TestNilStructPointerValidation/invalid/Check | 4.83 | 175.70 | 36.39× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.35 | 107.30 | 20.06× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.75 | 108.30 | 22.81× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 28.14 | 332.00 | 11.80× | 1 / 11 |
| TestNoStructLevelValidation/invalid/Check | 4.89 | 332.10 | 67.87× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 5.32 | 156.00 | 29.35× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.89 | 154.70 | 31.62× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 38.10 | 373.30 | 9.80× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 38.25 | 376.10 | 9.83× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 20.02 | 292.70 | 14.62× | 1 / 9 |
| TestOmitZero/invalid/Check | 6.40 | 292.80 | 45.78× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 14.12 | 144.00 | 10.20× | 0 / 1 |
| TestOmitZero/valid/Check | 14.11 | 143.50 | 10.17× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 19.21 | 227.70 | 11.85× | 1 / 5 |
| TestOmitZeroWithMaps/invalid/Check | 4.91 | 228.20 | 46.49× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.45 | 69.61 | 12.78× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.91 | 69.74 | 14.22× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 19.06 | 238.60 | 12.52× | 1 / 7 |
| TestOmitZeroWithSlices/invalid/Check | 4.86 | 240.60 | 49.47× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.40 | 102.20 | 18.92× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.84 | 103.20 | 21.33× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 81.29 | 305.20 | 3.75× | 1 / 8 |
| TestOrTag/invalid/Check | 57.88 | 306.30 | 5.29× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 21.03 | 262.20 | 12.47× | 1 / 8 |
| TestPointerAndOmitEmpty/invalid/Check | 4.97 | 263.90 | 53.08× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.26 | 50.17 | 9.53× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.83 | 50.39 | 10.44× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 357.90 | 679.60 | 1.90× | 1 / 10 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 336.30 | 691.90 | 2.06× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 106.60 | 310.80 | 2.92× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 106.10 | 311.10 | 2.93× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 66.34 | 529.50 | 7.98× | 2 / 15 |
| TestPrivateFieldsStruct/invalid/Check | 7.25 | 530.70 | 73.23× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 20.32 | 247.90 | 12.20× | 1 / 7 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.86 | 246.70 | 50.77× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.44 | 127.30 | 23.38× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.88 | 125.80 | 25.78× | 0 / 2 |
| TestRequired/invalid/AllIssues | 18.77 | 171.80 | 9.15× | 1 / 5 |
| TestRequired/invalid/Check | 4.82 | 172.10 | 35.68× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 161.70 | 2702.00 | 16.71× | 4 / 49 |
| TestRequiredIf/invalid/Check | 5.11 | 2723.00 | 533.09× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 6.73 | 2327.00 | 345.77× | 0 / 31 |
| TestRequiredIf/valid/Check | 5.90 | 2338.00 | 396.47× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 19.07 | 489.00 | 25.64× | 1 / 13 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.04 | 497.20 | 98.67× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 22.90 | 505.80 | 22.09× | 1 / 12 |
| TestRequiredIfWithArrays/invalid/Check | 4.89 | 512.00 | 104.66× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 5.45 | 381.00 | 69.97× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.85 | 384.30 | 79.19× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 22.62 | 429.80 | 19.00× | 1 / 10 |
| TestRequiredIfWithMaps/invalid/Check | 4.90 | 435.50 | 88.91× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.34 | 294.90 | 55.20× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.91 | 294.70 | 59.98× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 22.27 | 471.10 | 21.15× | 1 / 12 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.89 | 473.10 | 96.81× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 5.34 | 339.00 | 63.53× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.90 | 339.30 | 69.24× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 18.76 | 198.50 | 10.58× | 1 / 6 |
| TestRequiredPtr/invalid/Check | 4.86 | 196.80 | 40.54× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.40 | 85.83 | 15.88× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.83 | 86.62 | 17.93× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 67.14 | 1338.00 | 19.93× | 2 / 28 |
| TestRequiredUnless/invalid/Check | 5.01 | 1368.00 | 273.00× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 5.79 | 949.60 | 164.12× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.09 | 951.40 | 186.73× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 160.10 | 2625.00 | 16.40× | 4 / 54 |
| TestRequiredWith/invalid/Check | 4.97 | 2677.00 | 538.31× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 88.40 | 2809.00 | 31.78× | 3 / 56 |
| TestRequiredWithAll/invalid/Check | 4.96 | 2818.00 | 567.57× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 6.02 | 1870.00 | 310.79× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.18 | 1891.00 | 364.71× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 84.33 | 1463.00 | 17.35× | 2 / 30 |
| TestRequiredWithout/invalid/Check | 5.45 | 1480.00 | 271.61× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.12 | 652.80 | 106.60× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.85 | 669.90 | 114.59× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 70.83 | 1664.00 | 23.49× | 2 / 35 |
| TestRequiredWithoutAll/invalid/Check | 4.88 | 1700.00 | 348.65× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 5.91 | 1121.00 | 189.65× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 5.01 | 1136.00 | 226.93× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.34 | 291.40 | 54.55× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.95 | 297.00 | 60.04× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.35 | 293.00 | 54.79× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.94 | 295.40 | 59.82× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.27 | 12157.00 | 2305.52× | 0 / 219 |
| TestSQLValueValidation/valid/Check | 4.77 | 12225.00 | 2564.51× | 0 / 219 |
| TestSkipUnless/invalid/AllIssues | 53.44 | 1514.00 | 28.33× | 2 / 27 |
| TestSkipUnless/invalid/Check | 5.01 | 1552.00 | 309.72× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.09 | 2278.00 | 373.87× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.38 | 2293.00 | 426.21× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 19.31 | 262.90 | 13.61× | 1 / 9 |
| TestStartsNotWithValidation/invalid/Check | 4.91 | 265.90 | 54.17× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.26 | 128.70 | 24.49× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.89 | 127.60 | 26.12× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 18.77 | 261.90 | 13.95× | 1 / 9 |
| TestStartsWithValidation/invalid/Check | 4.89 | 261.80 | 53.57× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.30 | 130.10 | 24.55× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.91 | 130.40 | 26.58× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 143.80 | 1095.00 | 7.61× | 3 / 36 |
| TestStructFloat64Validation/invalid/Check | 4.89 | 1129.00 | 231.02× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 5.93 | 326.20 | 55.00× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.00 | 331.10 | 66.26× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 279.70 | 1701.00 | 6.08× | 4 / 56 |
| TestStructInt32Validation/invalid/Check | 4.89 | 1694.00 | 346.70× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 5.87 | 417.50 | 71.18× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.01 | 414.40 | 82.75× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 22.61 | 12161.00 | 537.86× | 1 / 219 |
| TestStructLevelInvalidError/invalid/Check | 4.78 | 12120.00 | 2537.69× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 56.68 | 12644.00 | 223.08× | 2 / 242 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.19 | 12557.00 | 2417.60× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.14 | 12410.00 | 1738.83× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 5.53 | 12589.00 | 2276.08× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 56.90 | 12599.00 | 221.42× | 2 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.23 | 12685.00 | 2426.36× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.15 | 12511.00 | 1749.06× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 5.54 | 12396.00 | 2235.93× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 23.86 | 12089.00 | 506.66× | 1 / 222 |
| TestStructLevelValidations/invalid/Check | 4.86 | 11876.00 | 2443.62× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.44 | 12381.00 | 1923.11× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.88 | 11970.00 | 2454.88× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 23.99 | 12094.00 | 504.13× | 1 / 222 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.88 | 11984.00 | 2455.74× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 28.12 | 330.30 | 11.75× | 1 / 11 |
| TestStructOnlyValidation/invalid/Check | 4.88 | 333.80 | 68.43× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 5.30 | 189.70 | 35.80× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.88 | 185.40 | 38.01× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 148.20 | 1154.00 | 7.79× | 3 / 35 |
| TestStructSliceValidation/invalid/Check | 4.81 | 1149.00 | 238.88× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 5.93 | 329.00 | 55.46× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 5.04 | 329.40 | 65.34× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 328.90 | 2704.00 | 8.22× | 6 / 82 |
| TestStructStringValidation/invalid/Check | 5.09 | 2722.00 | 534.25× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 32.96 | 869.50 | 26.38× | 0 / 18 |
| TestStructStringValidation/valid/Check | 30.10 | 852.00 | 28.31× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 145.20 | 1026.00 | 7.07× | 3 / 35 |
| TestStructUint64Validation/invalid/Check | 4.86 | 1047.00 | 215.39× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 5.95 | 255.10 | 42.87× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 4.95 | 254.80 | 51.52× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 279.80 | 999.50 | 3.57× | 11 / 23 |
| TestThreeLevelNestedStructs/invalid/Check | 50.69 | 1003.00 | 19.79× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 227.10 | 841.30 | 3.70× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 63.55 | 843.80 | 13.28× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 19.11 | 219.30 | 11.48× | 1 / 7 |
| TestTimeRequired/invalid/Check | 4.94 | 220.20 | 44.57× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 19.12 | 198.60 | 10.39× | 1 / 6 |
| TestTranslations/invalid/Check | 5.22 | 200.50 | 38.43× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.26 | 71.87 | 13.67× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.77 | 72.07 | 15.12× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 19.16 | 301.70 | 15.75× | 1 / 10 |
| TestUniqueValidation/invalid/Check | 5.19 | 303.60 | 58.54× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 5.39 | 166.00 | 30.79× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.27 | 170.10 | 32.27× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 26.14 | 247.80 | 9.48× | 1 / 7 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 12.35 | 249.80 | 20.23× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 16.36 | 138.30 | 8.45× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 16.34 | 137.80 | 8.43× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 20.15 | 454.10 | 22.54× | 1 / 11 |
| TestValidateFn/invalid/Check | 4.91 | 456.90 | 93.07× | 0 / 11 |
| TestValidateFn/valid/AllIssues | 5.41 | 424.20 | 78.41× | 0 / 8 |
| TestValidateFn/valid/Check | 4.83 | 429.40 | 88.87× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 22.06 | 251.70 | 11.41× | 1 / 7 |
| TestValuerInterface/invalid/Check | 4.86 | 254.70 | 52.36× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.42 | 184.70 | 34.08× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.96 | 183.30 | 36.92× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 64.67 | 264.30 | 4.09× | 1 / 7 |
| Test_hostnameport_validator/invalid/Check | 48.70 | 264.80 | 5.44× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 161.40 | 241.60 | 1.50× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 162.90 | 240.50 | 1.48× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 19.50 | 212.60 | 10.90× | 1 / 7 |
| Test_port_validator/invalid/Check | 5.06 | 210.80 | 41.64× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 5.39 | 80.11 | 14.85× | 0 / 1 |
| Test_port_validator/valid/Check | 4.83 | 80.56 | 16.68× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 18.77 | 158.80 | 8.46× | 1 / 3 |
| eq/invalid/Check | 4.84 | 160.10 | 33.11× | 0 / 3 |
| eq/valid/AllIssues | 5.30 | 48.41 | 9.14× | 0 / 0 |
| eq/valid/Check | 4.93 | 48.38 | 9.82× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 19.05 | 153.50 | 8.06× | 1 / 3 |
| eqcsfield/invalid/Check | 4.87 | 156.20 | 32.09× | 0 / 3 |
| eqcsfield/valid/AllIssues | 5.29 | 45.38 | 8.58× | 0 / 0 |
| eqcsfield/valid/Check | 4.87 | 45.34 | 9.30× | 0 / 0 |
| eqfield/invalid/AllIssues | 18.83 | 154.70 | 8.22× | 1 / 3 |
| eqfield/invalid/Check | 4.83 | 157.20 | 32.55× | 0 / 3 |
| eqfield/valid/AllIssues | 5.30 | 45.53 | 8.59× | 0 / 0 |
| eqfield/valid/Check | 4.93 | 45.56 | 9.25× | 0 / 0 |
| gt/invalid/AllIssues | 18.81 | 159.00 | 8.45× | 1 / 3 |
| gt/invalid/Check | 4.83 | 160.40 | 33.17× | 0 / 3 |
| gt/valid/AllIssues | 5.29 | 48.73 | 9.20× | 0 / 0 |
| gt/valid/Check | 4.92 | 48.44 | 9.85× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 18.95 | 153.50 | 8.10× | 1 / 3 |
| gtcsfield/invalid/Check | 4.84 | 154.80 | 32.01× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.28 | 44.53 | 8.44× | 0 / 0 |
| gtcsfield/valid/Check | 4.89 | 44.80 | 9.17× | 0 / 0 |
| gte/invalid/AllIssues | 18.89 | 159.70 | 8.45× | 1 / 3 |
| gte/invalid/Check | 4.86 | 157.70 | 32.42× | 0 / 3 |
| gte/valid/AllIssues | 5.38 | 64.59 | 12.00× | 0 / 0 |
| gte/valid/Check | 4.85 | 64.20 | 13.23× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 18.77 | 153.60 | 8.18× | 1 / 3 |
| gtecsfield/invalid/Check | 4.83 | 153.80 | 31.86× | 0 / 3 |
| gtecsfield/valid/AllIssues | 5.26 | 44.75 | 8.50× | 0 / 0 |
| gtecsfield/valid/Check | 4.90 | 44.99 | 9.19× | 0 / 0 |
| gtefield/invalid/AllIssues | 18.87 | 154.90 | 8.21× | 1 / 3 |
| gtefield/invalid/Check | 4.86 | 156.90 | 32.30× | 0 / 3 |
| gtefield/valid/AllIssues | 5.26 | 44.93 | 8.55× | 0 / 0 |
| gtefield/valid/Check | 4.90 | 45.03 | 9.18× | 0 / 0 |
| gtfield/invalid/AllIssues | 18.87 | 153.40 | 8.13× | 1 / 3 |
| gtfield/invalid/Check | 4.81 | 154.80 | 32.16× | 0 / 3 |
| gtfield/valid/AllIssues | 5.30 | 45.35 | 8.56× | 0 / 0 |
| gtfield/valid/Check | 4.90 | 45.53 | 9.30× | 0 / 0 |
| len/invalid/AllIssues | 18.92 | 158.20 | 8.36× | 1 / 3 |
| len/invalid/Check | 4.83 | 160.00 | 33.10× | 0 / 3 |
| len/valid/AllIssues | 5.30 | 48.29 | 9.10× | 0 / 0 |
| len/valid/Check | 4.92 | 48.45 | 9.84× | 0 / 0 |
| lt/invalid/AllIssues | 19.04 | 165.40 | 8.69× | 1 / 3 |
| lt/invalid/Check | 4.79 | 166.80 | 34.84× | 0 / 3 |
| lt/valid/AllIssues | 5.30 | 57.25 | 10.80× | 0 / 0 |
| lt/valid/Check | 4.92 | 57.92 | 11.77× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 18.69 | 152.90 | 8.18× | 1 / 3 |
| ltcsfield/invalid/Check | 4.83 | 155.40 | 32.17× | 0 / 3 |
| ltcsfield/valid/AllIssues | 5.27 | 44.71 | 8.48× | 0 / 0 |
| ltcsfield/valid/Check | 4.87 | 45.01 | 9.24× | 0 / 0 |
| lte/invalid/AllIssues | 18.96 | 165.90 | 8.75× | 1 / 3 |
| lte/invalid/Check | 4.83 | 166.30 | 34.45× | 0 / 3 |
| lte/valid/AllIssues | 5.31 | 57.88 | 10.90× | 0 / 0 |
| lte/valid/Check | 4.91 | 57.14 | 11.64× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 18.83 | 155.30 | 8.25× | 1 / 3 |
| ltecsfield/invalid/Check | 4.83 | 154.00 | 31.88× | 0 / 3 |
| ltecsfield/valid/AllIssues | 5.28 | 44.50 | 8.43× | 0 / 0 |
| ltecsfield/valid/Check | 4.89 | 44.65 | 9.14× | 0 / 0 |
| ltefield/invalid/AllIssues | 18.72 | 153.10 | 8.18× | 1 / 3 |
| ltefield/invalid/Check | 4.86 | 154.60 | 31.84× | 0 / 3 |
| ltefield/valid/AllIssues | 5.29 | 44.80 | 8.47× | 0 / 0 |
| ltefield/valid/Check | 4.89 | 44.98 | 9.20× | 0 / 0 |
| ltfield/invalid/AllIssues | 19.35 | 154.20 | 7.97× | 1 / 3 |
| ltfield/invalid/Check | 5.88 | 155.60 | 26.47× | 0 / 3 |
| ltfield/valid/AllIssues | 5.30 | 44.98 | 8.48× | 0 / 0 |
| ltfield/valid/Check | 4.92 | 45.58 | 9.27× | 0 / 0 |
| max/invalid/AllIssues | 23.40 | 168.10 | 7.18× | 1 / 3 |
| max/invalid/Check | 4.79 | 167.60 | 34.95× | 0 / 3 |
| max/valid/AllIssues | 5.25 | 58.55 | 11.14× | 0 / 0 |
| max/valid/Check | 4.87 | 58.75 | 12.06× | 0 / 0 |
| min/invalid/AllIssues | 22.93 | 167.10 | 7.29× | 1 / 3 |
| min/invalid/Check | 4.82 | 170.50 | 35.39× | 0 / 3 |
| min/valid/AllIssues | 6.04 | 62.34 | 10.32× | 0 / 0 |
| min/valid/Check | 5.35 | 61.56 | 11.50× | 0 / 0 |
| ne/invalid/AllIssues | 18.74 | 155.80 | 8.31× | 1 / 3 |
| ne/invalid/Check | 4.82 | 157.20 | 32.63× | 0 / 3 |
| ne/valid/AllIssues | 5.29 | 49.05 | 9.28× | 0 / 0 |
| ne/valid/Check | 4.90 | 49.07 | 10.02× | 0 / 0 |
| necsfield/invalid/AllIssues | 18.79 | 154.20 | 8.21× | 1 / 3 |
| necsfield/invalid/Check | 4.82 | 154.10 | 31.94× | 0 / 3 |
| necsfield/valid/AllIssues | 5.28 | 45.40 | 8.60× | 0 / 0 |
| necsfield/valid/Check | 4.89 | 45.33 | 9.28× | 0 / 0 |
| nefield/invalid/AllIssues | 18.71 | 153.40 | 8.20× | 1 / 3 |
| nefield/invalid/Check | 4.84 | 156.20 | 32.26× | 0 / 3 |
| nefield/valid/AllIssues | 5.28 | 45.41 | 8.60× | 0 / 0 |
| nefield/valid/Check | 4.90 | 45.64 | 9.31× | 0 / 0 |
| omitempty/valid/AllIssues | 5.41 | 39.56 | 7.32× | 0 / 0 |
| omitempty/valid/Check | 4.85 | 39.81 | 8.20× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 19.11 | 320.80 | 16.79× | 1 / 10 |
| eqcsfield/invalid/Check | 4.93 | 322.80 | 65.50× | 0 / 10 |
| eqcsfield/valid/AllIssues | 5.26 | 197.70 | 37.56× | 0 / 4 |
| eqcsfield/valid/Check | 4.91 | 198.50 | 40.41× | 0 / 4 |
| excluded_if/invalid/AllIssues | 19.57 | 354.80 | 18.13× | 1 / 9 |
| excluded_if/invalid/Check | 5.06 | 362.40 | 71.68× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.49 | 217.30 | 39.55× | 0 / 3 |
| excluded_if/valid/Check | 4.96 | 214.10 | 43.13× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 18.96 | 334.70 | 17.65× | 1 / 9 |
| excluded_unless/invalid/Check | 4.89 | 338.70 | 69.22× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.47 | 198.70 | 36.31× | 0 / 3 |
| excluded_unless/valid/Check | 4.92 | 200.00 | 40.69× | 0 / 3 |
| excluded_with/invalid/AllIssues | 19.02 | 360.60 | 18.96× | 1 / 9 |
| excluded_with/invalid/Check | 4.88 | 361.80 | 74.14× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.63 | 215.10 | 38.21× | 0 / 3 |
| excluded_with/valid/Check | 5.08 | 213.10 | 41.99× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 19.22 | 444.70 | 23.14× | 1 / 11 |
| excluded_with_all/invalid/Check | 4.90 | 447.30 | 91.21× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.45 | 264.50 | 48.56× | 0 / 4 |
| excluded_with_all/valid/Check | 4.88 | 265.70 | 54.49× | 0 / 4 |
| excluded_without/invalid/AllIssues | 19.13 | 342.40 | 17.90× | 1 / 9 |
| excluded_without/invalid/Check | 4.87 | 343.50 | 70.53× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.39 | 218.00 | 40.43× | 0 / 3 |
| excluded_without/valid/Check | 4.86 | 217.90 | 44.84× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 19.16 | 427.90 | 22.33× | 1 / 10 |
| excluded_without_all/invalid/Check | 4.90 | 432.00 | 88.15× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.39 | 230.80 | 42.78× | 0 / 3 |
| excluded_without_all/valid/Check | 4.86 | 231.40 | 47.61× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 19.50 | 349.10 | 17.90× | 1 / 10 |
| gtcsfield/invalid/Check | 4.96 | 353.40 | 71.19× | 0 / 10 |
| gtcsfield/valid/AllIssues | 5.46 | 218.00 | 39.91× | 0 / 4 |
| gtcsfield/valid/Check | 5.00 | 218.90 | 43.75× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 19.06 | 349.90 | 18.36× | 1 / 10 |
| gtecsfield/invalid/Check | 4.97 | 352.50 | 70.88× | 0 / 10 |
| gtecsfield/valid/AllIssues | 5.49 | 223.70 | 40.72× | 0 / 4 |
| gtecsfield/valid/Check | 5.02 | 225.20 | 44.84× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 19.44 | 348.00 | 17.90× | 1 / 10 |
| ltcsfield/invalid/Check | 4.94 | 348.40 | 70.51× | 0 / 10 |
| ltcsfield/valid/AllIssues | 5.46 | 220.10 | 40.27× | 0 / 4 |
| ltcsfield/valid/Check | 5.00 | 220.70 | 44.17× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 19.21 | 353.70 | 18.41× | 1 / 10 |
| ltecsfield/invalid/Check | 4.97 | 356.00 | 71.56× | 0 / 10 |
| ltecsfield/valid/AllIssues | 5.49 | 226.80 | 41.28× | 0 / 4 |
| ltecsfield/valid/Check | 5.02 | 227.20 | 45.29× | 0 / 4 |
| necsfield/invalid/AllIssues | 18.89 | 320.50 | 16.97× | 1 / 10 |
| necsfield/invalid/Check | 4.99 | 323.80 | 64.93× | 0 / 10 |
| necsfield/valid/AllIssues | 5.36 | 199.80 | 37.28× | 0 / 4 |
| necsfield/valid/Check | 4.97 | 199.20 | 40.05× | 0 / 4 |
| omitempty/valid/AllIssues | 5.39 | 78.80 | 14.62× | 0 / 1 |
| omitempty/valid/Check | 4.81 | 79.43 | 16.50× | 0 / 1 |
| required/invalid/AllIssues | 19.28 | 303.90 | 15.76× | 1 / 9 |
| required/invalid/Check | 4.87 | 304.20 | 62.43× | 0 / 9 |
| required/valid/AllIssues | 5.42 | 169.80 | 31.32× | 0 / 3 |
| required/valid/Check | 4.87 | 169.60 | 34.83× | 0 / 3 |
| required_if/invalid/AllIssues | 19.44 | 372.70 | 19.17× | 1 / 9 |
| required_if/invalid/Check | 5.35 | 373.40 | 69.81× | 0 / 9 |
| required_if/valid/AllIssues | 5.39 | 220.50 | 40.89× | 0 / 2 |
| required_if/valid/Check | 4.86 | 217.80 | 44.79× | 0 / 2 |
| required_unless/invalid/AllIssues | 18.98 | 342.00 | 18.02× | 1 / 9 |
| required_unless/invalid/Check | 4.87 | 341.00 | 69.98× | 0 / 9 |
| required_unless/valid/AllIssues | 5.44 | 194.90 | 35.82× | 0 / 3 |
| required_unless/valid/Check | 4.89 | 194.00 | 39.64× | 0 / 3 |
| required_with/invalid/AllIssues | 19.08 | 346.40 | 18.16× | 1 / 9 |
| required_with/invalid/Check | 4.89 | 348.50 | 71.28× | 0 / 9 |
| required_with/valid/AllIssues | 5.38 | 198.80 | 36.98× | 0 / 3 |
| required_with/valid/Check | 4.84 | 201.60 | 41.66× | 0 / 3 |
| required_with_all/invalid/AllIssues | 19.07 | 499.80 | 26.21× | 1 / 12 |
| required_with_all/invalid/Check | 4.98 | 500.30 | 100.38× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.40 | 232.70 | 43.08× | 0 / 3 |
| required_with_all/valid/Check | 4.87 | 236.40 | 48.54× | 0 / 3 |
| required_without/invalid/AllIssues | 19.42 | 330.70 | 17.03× | 1 / 8 |
| required_without/invalid/Check | 5.03 | 331.90 | 66.04× | 0 / 8 |
| required_without/valid/AllIssues | 5.50 | 213.80 | 38.88× | 0 / 3 |
| required_without/valid/Check | 5.04 | 211.00 | 41.91× | 0 / 3 |
| required_without_all/invalid/AllIssues | 18.92 | 322.10 | 17.02× | 1 / 9 |
| required_without_all/invalid/Check | 4.88 | 325.50 | 66.67× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.38 | 193.70 | 36.02× | 0 / 3 |
| required_without_all/valid/Check | 4.85 | 195.60 | 40.35× | 0 / 3 |
| skip_unless/invalid/AllIssues | 19.11 | 319.40 | 16.71× | 1 / 8 |
| skip_unless/invalid/Check | 4.90 | 321.60 | 65.66× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.62 | 189.40 | 33.73× | 0 / 2 |
| skip_unless/valid/Check | 5.05 | 186.20 | 36.89× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues returns the peer errors in map iteration order; issue sorting and conversion are not timed. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 164.90 | 539.20 | 3.27× | 6 / 13 |
| dive/invalid/Check | 31.27 | 542.80 | 17.36× | 0 / 13 |
| dive/valid/AllIssues | 111.30 | 339.40 | 3.05× | 4 / 7 |
| dive/valid/Check | 34.78 | 340.20 | 9.78× | 0 / 7 |
| excluded_with/invalid/AllIssues | 18.93 | 278.90 | 14.73× | 1 / 7 |
| excluded_with/invalid/Check | 4.90 | 279.70 | 57.08× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.32 | 161.00 | 30.29× | 0 / 2 |
| excluded_with/valid/Check | 4.92 | 161.90 | 32.94× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 18.93 | 378.90 | 20.02× | 1 / 9 |
| excluded_with_all/invalid/Check | 4.93 | 380.90 | 77.28× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.32 | 217.60 | 40.89× | 0 / 3 |
| excluded_with_all/valid/Check | 4.93 | 217.40 | 44.11× | 0 / 3 |
| excluded_without/invalid/AllIssues | 19.10 | 270.50 | 14.16× | 1 / 7 |
| excluded_without/invalid/Check | 4.88 | 271.90 | 55.69× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.29 | 151.40 | 28.61× | 0 / 2 |
| excluded_without/valid/Check | 4.88 | 153.10 | 31.35× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 18.87 | 371.10 | 19.67× | 1 / 9 |
| excluded_without_all/invalid/Check | 4.94 | 376.20 | 76.18× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.29 | 166.50 | 31.48× | 0 / 2 |
| excluded_without_all/valid/Check | 4.87 | 167.60 | 34.44× | 0 / 2 |
| gt/invalid/AllIssues | 120.20 | 484.80 | 4.03× | 5 / 11 |
| gt/invalid/Check | 17.70 | 490.40 | 27.71× | 0 / 11 |
| gt/valid/AllIssues | 32.88 | 152.10 | 4.63× | 1 / 2 |
| gt/valid/Check | 13.25 | 158.20 | 11.94× | 0 / 2 |
| gte/invalid/AllIssues | 18.82 | 149.60 | 7.95× | 1 / 3 |
| gte/invalid/Check | 4.88 | 150.50 | 30.82× | 0 / 3 |
| gte/valid/AllIssues | 5.28 | 44.20 | 8.37× | 0 / 0 |
| gte/valid/Check | 4.90 | 44.30 | 9.05× | 0 / 0 |
| len/invalid/AllIssues | 93.66 | 292.50 | 3.12× | 4 / 7 |
| len/invalid/Check | 11.42 | 293.10 | 25.67× | 0 / 7 |
| len/valid/AllIssues | 5.42 | 43.91 | 8.10× | 0 / 0 |
| len/valid/Check | 4.86 | 44.29 | 9.12× | 0 / 0 |
| lt/invalid/AllIssues | 18.74 | 150.20 | 8.01× | 1 / 3 |
| lt/invalid/Check | 4.75 | 151.90 | 31.97× | 0 / 3 |
| lte/invalid/AllIssues | 18.85 | 149.20 | 7.92× | 1 / 3 |
| lte/invalid/Check | 4.89 | 148.80 | 30.45× | 0 / 3 |
| min/invalid/AllIssues | 21.36 | 153.50 | 7.19× | 1 / 3 |
| min/invalid/Check | 4.92 | 154.00 | 31.32× | 0 / 3 |
| min/valid/AllIssues | 5.34 | 44.69 | 8.37× | 0 / 0 |
| min/valid/Check | 4.96 | 44.58 | 8.99× | 0 / 0 |
| omitempty/invalid/AllIssues | 19.23 | 166.30 | 8.65× | 1 / 3 |
| omitempty/invalid/Check | 4.96 | 165.70 | 33.39× | 0 / 3 |
| omitempty/valid/AllIssues | 5.39 | 42.94 | 7.97× | 0 / 0 |
| omitempty/valid/Check | 4.87 | 42.58 | 8.74× | 0 / 0 |
| omitzero/invalid/AllIssues | 19.17 | 166.70 | 8.70× | 1 / 3 |
| omitzero/invalid/Check | 4.88 | 168.60 | 34.54× | 0 / 3 |
| omitzero/valid/AllIssues | 5.33 | 41.17 | 7.72× | 0 / 0 |
| omitzero/valid/Check | 4.96 | 40.95 | 8.26× | 0 / 0 |
| required/invalid/AllIssues | 116.90 | 463.00 | 3.96× | 5 / 11 |
| required/invalid/Check | 22.06 | 466.30 | 21.14× | 0 / 11 |
| required/valid/AllIssues | 5.40 | 37.93 | 7.02× | 0 / 0 |
| required/valid/Check | 4.85 | 38.01 | 7.84× | 0 / 0 |
| required_if/invalid/AllIssues | 18.99 | 302.20 | 15.91× | 1 / 7 |
| required_if/invalid/Check | 4.91 | 306.20 | 62.40× | 0 / 7 |
| required_if/valid/AllIssues | 5.39 | 183.80 | 34.07× | 0 / 2 |
| required_if/valid/Check | 4.84 | 184.50 | 38.08× | 0 / 2 |
| required_unless/invalid/AllIssues | 18.96 | 255.40 | 13.47× | 1 / 6 |
| required_unless/invalid/Check | 4.90 | 256.80 | 52.44× | 0 / 6 |
| required_unless/valid/AllIssues | 5.42 | 165.80 | 30.58× | 0 / 2 |
| required_unless/valid/Check | 4.90 | 169.30 | 34.56× | 0 / 2 |
| required_with/invalid/AllIssues | 18.85 | 295.80 | 15.69× | 1 / 8 |
| required_with/invalid/Check | 4.87 | 296.60 | 60.92× | 0 / 8 |
| required_with/valid/AllIssues | 5.42 | 167.30 | 30.86× | 0 / 2 |
| required_with/valid/Check | 4.87 | 168.00 | 34.49× | 0 / 2 |
| required_with_all/invalid/AllIssues | 19.03 | 295.00 | 15.50× | 1 / 8 |
| required_with_all/invalid/Check | 4.88 | 302.10 | 61.87× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.42 | 169.80 | 31.35× | 0 / 2 |
| required_with_all/valid/Check | 4.88 | 170.70 | 34.95× | 0 / 2 |
| required_without/valid/AllIssues | 5.38 | 161.40 | 29.97× | 0 / 2 |
| required_without/valid/Check | 4.84 | 163.90 | 33.85× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.38 | 178.10 | 33.13× | 0 / 2 |
| required_without_all/valid/Check | 4.84 | 179.90 | 37.20× | 0 / 2 |
| skip_unless/invalid/AllIssues | 18.91 | 293.00 | 15.49× | 1 / 8 |
| skip_unless/invalid/Check | 4.91 | 294.40 | 60.02× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.43 | 159.30 | 29.33× | 0 / 1 |
| skip_unless/valid/Check | 4.89 | 156.20 | 31.97× | 0 / 1 |
| unique/invalid/AllIssues | 100.10 | 350.60 | 3.50× | 1 / 8 |
| unique/invalid/Check | 79.38 | 351.90 | 4.43× | 0 / 8 |
| unique/valid/AllIssues | 65.52 | 238.70 | 3.64× | 0 / 4 |
| unique/valid/Check | 65.92 | 238.70 | 3.62× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 20.27 | 407.10 | 20.08× | 1 / 11 |
| eqcsfield/invalid/Check | 5.69 | 410.00 | 72.08× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.11 | 181.40 | 29.69× | 0 / 2 |
| eqcsfield/valid/Check | 5.78 | 181.10 | 31.32× | 0 / 2 |
| eqfield/invalid/AllIssues | 20.08 | 262.20 | 13.06× | 1 / 8 |
| eqfield/invalid/Check | 5.66 | 263.50 | 46.57× | 0 / 8 |
| eqfield/valid/AllIssues | 6.01 | 196.70 | 32.74× | 0 / 2 |
| eqfield/valid/Check | 5.75 | 194.10 | 33.74× | 0 / 2 |
| gt/invalid/AllIssues | 113.60 | 803.60 | 7.07× | 3 / 28 |
| gt/invalid/Check | 17.18 | 808.80 | 47.08× | 0 / 28 |
| gt/valid/AllIssues | 25.60 | 107.30 | 4.19× | 0 / 1 |
| gt/valid/Check | 25.41 | 109.30 | 4.30× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 20.28 | 407.00 | 20.07× | 1 / 11 |
| gtcsfield/invalid/Check | 5.75 | 410.10 | 71.31× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.21 | 272.90 | 43.93× | 0 / 5 |
| gtcsfield/valid/Check | 5.72 | 271.40 | 47.46× | 0 / 5 |
| gte/invalid/AllIssues | 44.26 | 215.10 | 4.86× | 1 / 4 |
| gte/invalid/Check | 30.80 | 217.70 | 7.07× | 0 / 4 |
| gte/valid/AllIssues | 31.31 | 122.90 | 3.93× | 0 / 1 |
| gte/valid/Check | 31.30 | 122.40 | 3.91× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 20.27 | 408.50 | 20.15× | 1 / 11 |
| gtecsfield/invalid/Check | 5.74 | 416.80 | 72.63× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.28 | 276.60 | 44.05× | 0 / 5 |
| gtecsfield/valid/Check | 5.92 | 276.90 | 46.73× | 0 / 5 |
| gtefield/invalid/AllIssues | 20.30 | 263.60 | 12.99× | 1 / 8 |
| gtefield/invalid/Check | 5.91 | 262.60 | 44.41× | 0 / 8 |
| gtefield/valid/AllIssues | 6.32 | 159.40 | 25.21× | 0 / 4 |
| gtefield/valid/Check | 5.95 | 158.00 | 26.58× | 0 / 4 |
| gtfield/invalid/AllIssues | 20.28 | 268.30 | 13.23× | 1 / 8 |
| gtfield/invalid/Check | 5.94 | 266.20 | 44.84× | 0 / 8 |
| gtfield/valid/AllIssues | 6.31 | 159.30 | 25.26× | 0 / 4 |
| gtfield/valid/Check | 5.91 | 158.50 | 26.82× | 0 / 4 |
| lt/invalid/AllIssues | 44.41 | 212.30 | 4.78× | 1 / 4 |
| lt/invalid/Check | 30.96 | 213.50 | 6.90× | 0 / 4 |
| lt/valid/AllIssues | 31.22 | 122.20 | 3.91× | 0 / 1 |
| lt/valid/Check | 31.31 | 120.80 | 3.86× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 20.15 | 410.70 | 20.38× | 1 / 11 |
| ltcsfield/invalid/Check | 5.70 | 410.60 | 72.02× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.21 | 272.60 | 43.93× | 0 / 5 |
| ltcsfield/valid/Check | 5.67 | 272.70 | 48.07× | 0 / 5 |
| lte/invalid/AllIssues | 44.32 | 217.10 | 4.90× | 1 / 4 |
| lte/invalid/Check | 31.05 | 217.60 | 7.01× | 0 / 4 |
| lte/valid/AllIssues | 31.30 | 122.50 | 3.91× | 0 / 1 |
| lte/valid/Check | 31.19 | 123.60 | 3.96× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 20.20 | 411.40 | 20.37× | 1 / 11 |
| ltecsfield/invalid/Check | 5.73 | 409.60 | 71.51× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.29 | 278.80 | 44.36× | 0 / 5 |
| ltecsfield/valid/Check | 5.92 | 280.40 | 47.33× | 0 / 5 |
| ltefield/invalid/AllIssues | 20.27 | 264.40 | 13.04× | 1 / 8 |
| ltefield/invalid/Check | 5.92 | 264.70 | 44.71× | 0 / 8 |
| ltefield/valid/AllIssues | 6.32 | 157.90 | 24.98× | 0 / 4 |
| ltefield/valid/Check | 5.91 | 158.30 | 26.79× | 0 / 4 |
| ltfield/invalid/AllIssues | 20.45 | 264.00 | 12.91× | 1 / 8 |
| ltfield/invalid/Check | 5.93 | 264.60 | 44.63× | 0 / 8 |
| ltfield/valid/AllIssues | 6.35 | 157.60 | 24.83× | 0 / 4 |
| ltfield/valid/Check | 5.92 | 158.70 | 26.80× | 0 / 4 |
| necsfield/invalid/AllIssues | 20.13 | 301.40 | 14.97× | 1 / 7 |
| necsfield/invalid/Check | 5.76 | 302.10 | 52.48× | 0 / 7 |
| necsfield/valid/AllIssues | 6.21 | 276.30 | 44.49× | 0 / 5 |
| necsfield/valid/Check | 5.70 | 273.30 | 47.98× | 0 / 5 |
| nefield/invalid/AllIssues | 20.04 | 216.90 | 10.82× | 1 / 5 |
| nefield/invalid/Check | 5.79 | 216.30 | 37.38× | 0 / 5 |
| nefield/valid/AllIssues | 6.23 | 147.90 | 23.75× | 0 / 4 |
| nefield/valid/Check | 5.64 | 146.30 | 25.92× | 0 / 4 |
| required/invalid/AllIssues | 40.21 | 422.70 | 10.51× | 1 / 11 |
| required/invalid/Check | 25.77 | 424.30 | 16.46× | 0 / 11 |
| required/valid/AllIssues | 13.12 | 131.80 | 10.05× | 0 / 2 |
| required/valid/Check | 12.64 | 130.30 | 10.31× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.51× / — | 2.26× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 1.66× / 3.77× | 1.64× / 2.69× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 1.50× / 4.10× | 1.47× / 2.90× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 1.57× / 4.32× | 1.53× / 2.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 1.22× / 3.10× | 1.23× / 2.36× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 1.54× / 4.07× | 1.51× / 2.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 1.27× / 3.53× | 1.27× / 2.63× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 1.45× / 6.12× | 1.44× / 3.58× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 1.23× / 3.09× | 1.21× / 2.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 1.22× / 2.13× | 1.21× / 1.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 1.36× / 3.08× | 1.34× / 2.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 1.28× / 3.36× | 1.27× / 2.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 1.29× / 2.72× | 1.29× / 2.27× | Strings and non-nil string pointers. The ext module ports go-playground's code with x/text and the go-playground IANA copy. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 1.12× / 1.22× | 1.12× / 1.19× | Strings and non-nil string pointers. The ext module ports go-playground's code with x/text and the go-playground IANA copy. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 1.50× / 3.64× | 1.49× / 2.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 1.48× / 4.08× | 1.48× / 2.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.46× / 5.40× | 7.08× / 3.78× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 1.07× / 1.90× | 1.06× / 1.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 1.26× / 1.40× | 1.28× / 1.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 1.67× / 3.59× | 1.67× / 2.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 1.77× / 2.85× | 1.73× / 2.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 1.47× / 3.24× | 1.46× / 2.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 1.15× / 2.22× | 1.14× / 1.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.78× / 21.61× | 5.62× / 7.08× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 3.61× / 6.67× | 3.42× / 4.03× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.43× / 22.25× | 6.40× / 7.30× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 6.66× / 17.47× | 6.79× / 7.06× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 1.41× / 2.19× | 1.42× / 1.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 1.13× / 1.60× | 1.12× / 1.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 1.30× / 3.81× | 1.27× / 2.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 1.11× / 2.32× | 1.12× / 1.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule, checked by time.Parse. |
| datetime | datetime | Supported subset | 2 / 0 / 0 | 0 | 1.88× / 3.41× | 1.88× / 2.65× | Strings with a layout, checked by time.Parse. A tag without a layout is a generation error. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 49.26× / 73.68× | 40.13× / 9.69× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 1.18× / 5.35× | 1.19× / 3.40× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 1.41× / 7.56× | 1.44× / 4.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 1.58× / 25.75× | 1.57× / 7.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 0 | 1.09× / 1.51× | 1.06× / 1.43× | go-playground's check: net/mail.ParseAddress and its email regular expression. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.94× / 29.33× | 7.36× / 7.49× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.83× / 28.88× | 7.25× / 7.70× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 11.96× / 42.26× | 10.65× / 10.21× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.29× / — | 7.22× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.14× / 31.65× | 9.09× / 8.16× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 9.90× / — | 9.11× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 1.20× / 2.72× | 1.20× / 2.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 1.10× / 1.54× | 1.09× / 1.44× | Strings and non-nil string pointers. The ext module ports go-playground's code with the Keccak-256 of x/crypto. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 7.67× / 11.18× | 7.66× / 6.24× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 43.13× / 71.68× | 39.55× / 18.13× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.69× / 69.22× | 36.31× / 17.65× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 41.99× / 74.14× | 38.21× / 18.96× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 54.49× / 91.21× | 48.56× / 23.14× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 44.84× / 70.53× | 40.43× / 17.90× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 47.61× / 88.15× | 42.78× / 22.33× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.92× / 21.67× | 5.75× / 7.18× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.22× / 15.82× | 2.27× / 6.27× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.40× / 21.92× | 6.25× / 6.96× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 6.89× / 22.90× | 6.67× / 7.72× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.68× / 22.90× | 6.53× / 7.24× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 1.04× / 1.90× | 1.04× / 1.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.08× / 178.32× | 8.16× / 6.99× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 0 | 10.68× / 32.68× | 9.84× / 8.44× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 9.84× / 32.61× | 8.77× / 8.44× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 9.81× / 33.53× | 8.85× / 8.46× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hexadecimal | Supported subset | 4 / 1 / 0 | 0 | 1.40× / 2.42× | 1.40× / 1.99× | go-playground's regular expression: an optional 0x or 0X prefix and hex digits. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 1.53× / 9.25× | 1.50× / 4.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 1.20× / 1.71× | 1.21× / 1.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 1.21× / 3.98× | 1.20× / 3.04× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 1.18× / 1.54× | 1.19× / 1.40× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 1.20× / 2.58× | 1.20× / 2.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 1.13× / 2.36× | 1.13× / 1.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 1.37× / 4.04× | 1.37× / 2.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 1.57× / 1.66× | 1.51× / 1.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 0 | 1.18× / 1.85× | 1.18× / 1.72× | go-playground's check: a url value with the http or https scheme and a host. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 1.17× / 1.78× | 1.18× / 1.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. The ext module detects the file type with mimetype, as go-playground does. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.20× / 5.04× | 2.19× / 3.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.41× / 5.95× | 1.43× / 3.94× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.79× | 1.41× / 3.87× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.50× / 5.52× | 1.50× / 3.64× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 2.65× / 4.60× | 2.57× / 3.27× | go-playground's check: net.ParseIP reads an IPv4 address; mapped IPv6 passes. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.85× / 6.42× | 1.86× / 3.90× | go-playground's check: net.ParseIP reads an address that is not IPv4 or mapped IPv4. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 1.16× / 7.57× | 1.18× / 4.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 1.20× / 2.10× | 1.17× / 1.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 1.29× / 3.83× | 1.29× / 2.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.16× / 30.10× | 7.32× / 8.05× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 4.51× / 17.59× | 4.78× / 6.45× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 4.62× / 16.62× | 4.75× / 6.33× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 4.67× / 17.73× | 4.69× / 6.41× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 4.33× / 17.72× | 4.23× / 6.49× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 4.60× / 10.35× | 4.68× / 5.28× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 6.31× / 17.10× | 6.31× / 6.45× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 4.45× / 16.93× | 4.45× / 6.32× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 4.24× / 17.41× | 4.18× / 5.64× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 5.14× / 20.92× | 5.06× / 5.73× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 1.46× / 4.53× | 1.43× / 3.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.37× / 1.50× | 2.42× / 1.42× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 1.07× / 2.80× | 1.07× / 2.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 2.63× / 5.07× | 2.59× / 3.53× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.63× / 35.46× | 8.92× / 8.83× | Numeric equality or rune/slice/map length. Each invalid UTF-8 byte counts as one rune. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 2.26× / 3.88× | 2.24× / 3.04× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 4.50× / 10.71× | 4.65× / 5.03× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.26× / 32.21× | 7.89× / 8.25× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 0 | 10.37× / 32.77× | 9.59× / 8.25× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 9.79× / 32.69× | 8.65× / 8.35× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 9.96× / 32.91× | 8.88× / 8.39× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 1.26× / 2.49× | 1.25× / 2.15× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 1.97× / 7.06× | 1.88× / 4.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.37× / 31.48× | 8.57× / 8.33× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 15.57× / 30.43× | 14.88× / 9.39× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.87× / 30.61× | 16.18× / 9.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a type/subtype or type/* argument. The ext module detects the file type with mimetype, as go-playground does. An argument without a subtype fails generation. |
| min | min | Supported subset | 126 / 0 / 0 | 0 | 5.47× / 29.68× | 5.28× / 7.01× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 15.59× / 36.99× | 16.25× / 9.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 1.05× / 1.37× | 1.05× / 1.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 1.75× / 3.30× | 1.74× / 2.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.58× / 31.27× | 8.66× / 8.13× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.73× / 24.88× | 6.61× / 7.05× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.15× / 32.73× | 8.42× / 8.58× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.21× / — | 9.24× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.25× / 34.11× | 9.09× / 8.89× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.45× / 24.76× | 7.32× / 7.64× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 2.91× / 5.76× | 2.88× / 3.53× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 1.83× / 4.87× | 1.85× / 3.17× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 7.40× / 40.96× | 6.78× / 10.09× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 4.85× / — | 4.55× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 7.78× / 33.44× | 7.47× / 8.78× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.90× / 32.20× | 9.07× / 8.30× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.99× / 22.78× | 6.96× / 7.96× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 1.19× / 2.08× | 1.20× / 1.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 8.11× / 32.46× | 7.25× / 8.18× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.44× / 1.30× | 1.43× / 1.25× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 1.41× / 4.89× | 1.40× / 3.19× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 1 | 26.86× / 134.44× | 25.37× / 29.25× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Slices and maps must be non-nil; empty ones pass. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 44.79× / 69.81× | 40.89× / 19.17× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 39.64× / 69.98× | 35.82× / 18.02× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 41.66× / 71.28× | 36.98× / 18.16× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 48.54× / 100.38× | 43.08× / 26.21× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 41.91× / 66.04× | 38.88× / 17.03× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 40.35× / 66.67× | 36.02× / 17.02× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 1.19× / 2.80× | 1.17× / 2.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 1.13× / 2.88× | 1.12× / 2.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 15.87× / 30.63× | 15.41× / 9.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 14.81× / 28.96× | 15.25× / 9.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 1.14× / 2.51× | 1.13× / 2.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 15.06× / 27.51× | 14.83× / 10.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 15.12× / 23.39× | 14.91× / 12.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 15.01× / 22.70× | 14.79× / 12.76× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 36.89× / 65.66× | 33.73× / 16.71× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 1.13× / 1.53× | 1.13× / 1.41× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 1.34× / 25.94× | 1.34× / 7.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.24× / 30.04× | 7.63× / 7.78× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.90× / 29.75× | 7.28× / 7.89× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 5.71× | 1.42× / 3.75× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.45× / 5.38× | 1.48× / 3.72× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.35× / 3.55× | 1.38× / 2.79× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.37× / 30.29× | 15.66× / 9.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.26× / 29.42× | 15.26× / 9.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 15.15× / 29.03× | 15.39× / 10.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.02× / 1.03× | 1.03× / 1.03× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 5.75× | 1.41× / 3.73× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.47× / 5.38× | 1.48× / 3.59× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 3.54× | 1.38× / 2.75× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 1.22× / 2.58× | 1.20× / 2.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 3.42× / 6.22× | 3.49× / 4.27× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.80× / — | 7.20× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 3.67× / 10.52× | 3.95× / 5.08× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.42× / 3.13× | 1.42× / 2.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.35× / 2.78× | 1.34× / 2.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 1.83× / 4.21× | 1.81× / 2.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 1.35× / 1.60× | 1.33× / 1.49× | Strings and non-nil string pointers. The ext module calls go-urn, as go-playground does. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 1.27× / 1.62× | 1.28× / 1.50× | Strings and non-nil string pointers. The ext module calls go-urn, as go-playground does. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 1.23× / 3.63× | 1.22× / 2.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 1.21× / 6.09× | 1.20× / 3.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 1.21× / 6.12× | 1.20× / 3.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 1.23× / 6.20× | 1.23× / 3.81× | go-playground's regular expression: a lowercase version 4 UUID with the RFC variant. |
| uuid4_rfc4122 | uuid4_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 1.23× / 6.03× | 1.23× / 3.80× | go-playground's regular expression: a version 4 UUID with the RFC variant, in either case. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 1.21× / 4.20× | 1.21× / 2.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 1.20× / 4.12× | 1.20× / 2.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 1.20× / 3.69× | 1.20× / 2.76× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| validateFn | validateFn | Supported subset | 9 / 3 / 0 | 0 | — / 25.97× | — / 5.76× | Values of a declared named type and pointers to them. Calls a method without arguments that returns bool or error; the error text is not kept. A nil pointer fails the rule when it is first. A generated method name fails generation. |

## Fixed contract differences

| Source case | Reason | Velo / peer acceptance |
|---|---|---|
| TestInterfaceErrValidation:3441:run-1 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestInterfaceErrValidation:3441:run-2 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestMapDiveValidation:3563:run-1 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
| TestMapDiveValidation:3563:run-2 | Velo does not visit a struct inside an any value; go-playground checks its tags. | True / False |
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
| go-playground fails every file when the argument has no subtype; Velo rejects the argument | 1 |

## Not applicable entries

These entries have no Velo form. Velo checks a typed struct model with generated methods. The entries are not runnable cases and not feature gaps.

| Reason | Entries |
|---|---:|
| RegisterAlias names a list of rules for every tag of a validator. Velo has no aliases. A VeloTag method gives the rules of each value of a named type. | 65 |
| StructPartial, StructExcept, and StructFiltered check a part of a struct. A Velo model checks all of its rules; declare a model with only the fields to check. | 50 |
| Var with an untyped nil has no type. Each Velo field has a type, and Velo checks typed nil pointers, slices, maps, and any values. | 13 |
| The custom validator reads the field name, the tag, the parent value, or the context from go-playground. A Velo func rule calls a function with only the value. | 5 |
| go-playground rejects a value that is not a struct at run time. Velo generates methods only on struct types. | 5 |
| RegisterCustomTypeFunc replaces each value of a type before the checks. Velo checks the declared value. A valuer type gives the driver.Valuer form. | 4 |
| go-playground panics on this input. | 3 |

Local core tests also check empty slices and invalid UTF-8 lengths. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **95.99%** of runtime statements. The union with the new upstream and core tests covers **96.24%** (1 additional statements out of 399). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 7954.00 | 1.03× | 5 | False |
| Rules/timezone/valid/AllIssues | 7618.00 | 1.03× | 6 | True |
| Rules/btc_addr/valid/AllIssues | 1294.00 | 1.06× | 0 | False |
| Rules/btc_addr_bech32/valid/AllIssues | 929.60 | 1.28× | 2 | False |
| Rules/fqdn/valid/AllIssues | 834.10 | 1.04× | 0 | False |
| Rules/mongodb_connection_string/valid/AllIssues | 770.10 | 1.05× | 0 | False |
| Rules/bcp47_strict_language_tag/invalid/AllIssues | 722.90 | 1.19× | 2 | False |
| Rules/datauri/valid/AllIssues | 696.90 | 1.12× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeysCustomValidation/invalid/AllIssues | 448.20 | 34.01× | 13 | False |
| TestKeys/invalid/AllIssues | 388.00 | 3.59× | 16 | False |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 357.90 | 1.90× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 328.90 | 8.22× | 6 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 279.80 | 3.57× | 11 | False |
| TestStructInt32Validation/invalid/AllIssues | 279.70 | 6.08× | 4 | False |
| TestKeys/valid/AllIssues | 259.50 | 3.50× | 12 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 227.10 | 3.70× | 9 | False |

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
  --milestone 'Not-applicable entries and stable case IDs' /tmp/upstream-cases-stable.json \
  --milestone 'Type rules instead of tag aliases' /tmp/upstream-cases-typerules.json \
  --milestone 'Function rules' /tmp/upstream-cases-funcs.json \
  --milestone 'Named times' /tmp/upstream-cases-namedtimes.json \
  --milestone 'Named map keys' /tmp/upstream-cases-namedkeys.json \
  --history /tmp/upstream-matrix-prev-namedkeys.md \
  --removal 'Type rules instead of tag aliases' 'Velo has no tag aliases now. A VeloTag method gives the rules of a named type, so the inventory marks these cases not applicable.' \
  --current-label 'go-playground rule semantics' \
  --date 2026-10-29
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass --milestone LABEL REPORT for each saved case report to compare feature progress. Pass --history with the previous matrix to keep progress rows for stages without saved reports. Pass --removal LABEL REASON when a stage removes runnable cases on purpose. The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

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
| TestAliasTags | 0 | 0 | 0 | 0 | 0 |
| TestAliasWithOrOperator | 0 | 0 | 0 | 0 | 0 |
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
| TestSQLValue2Validation | 3 | 0 | 0 | 0 | 0 |
| TestSQLValueValidation | 3 | 1 | 0 | 0 | 0 |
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
| TestIsEqFieldValidationWithAliasTime | 0 | 1 | 1 | 0 | 0 |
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
| TestValidateByTagAndValue | 1 | 0 | 0 | 0 | 0 |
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
| TestFieldLevelName | 0 | 0 | 0 | 0 | 0 |
| TestValidateStructRegisterCtx | 0 | 0 | 0 | 0 | 0 |
| TestHostnameRFC952Validation | 26 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123Validation | 31 | 0 | 0 | 0 | 0 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 0 |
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
| TestKeysCustomValidation | 0 | 1 | 0 | 0 | 0 |
| TestKeyOrs | 0 | 3 | 3 | 3 | 0 |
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
| TestAbilityToValidateNils | 0 | 2 | 0 | 0 | 0 |
| TestRequiredWithoutPointers | 0 | 2 | 4 | 0 | 0 |
| TestRequiredWithoutAllPointers | 0 | 2 | 4 | 0 | 0 |
| TestGetTag | 0 | 0 | 0 | 0 | 0 |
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
| TestNestedStructValidation | 0 | 18 | 10 | 1 | 0 |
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
