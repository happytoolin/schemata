# Upstream validator support and speed matrix

Recorded 2026-10-28. Upstream: go-playground/validator v10.30.5.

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

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo IsValid uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. The importer ports the custom validators of the upstream tests to func rules. go-playground aliases, custom validators that read go-playground metadata, and custom type functions other than driver.Valuer are not applicable. Partial/filtered struct APIs, untyped nil values, invalid-value errors and expected panics are not applicable. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance through Velo IsValid; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists. Velo calls ValidateAll, and the peer appends to a reused buffer; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes and first-error order. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| any/duplicates | 312.20 | 964.00 | 3.09× | 7 / 24 |
| any/invalid | 397.40 | 2248.00 | 5.66× | 9 / 60 |
| any/nil | 35.30 | 722.20 | 20.46× | 1 / 20 |
| any/valid | 306.00 | 1395.00 | 4.56× | 5 / 31 |
| dive/invalid | 35.17 | 520.10 | 14.79× | 2 / 19 |
| dive/valid | 2.76 | 335.90 | 121.53× | 0 / 11 |
| empty | 1.78 | 32.28 | 18.13× | 0 / 0 |
| integer_bounds/high | 17.91 | 264.50 | 14.77× | 1 / 8 |
| integer_bounds/low | 19.68 | 239.10 | 12.15× | 1 / 8 |
| integer_bounds/valid | 1.81 | 90.21 | 49.78× | 0 / 1 |
| length/invalid | 18.32 | 250.80 | 13.69× | 1 / 8 |
| length/invalid_utf8 | 4.05 | 82.35 | 20.31× | 0 / 1 |
| length/valid | 3.56 | 82.51 | 23.15× | 0 / 1 |
| multiple_rules/valid | 44.49 | 142.50 | 3.20× | 0 / 1 |
| nested/invalid | 87.33 | 694.20 | 7.95× | 3 / 21 |
| nested/nil | 19.79 | 198.50 | 10.03× | 1 / 6 |
| nested/valid | 2.24 | 300.10 | 133.73× | 0 / 8 |
| pointer_collections/elements | 104.20 | 699.50 | 6.71× | 6 / 21 |
| pointer_collections/invalid | 224.30 | 1164.00 | 5.19× | 9 / 37 |
| pointer_collections/nil | 20.42 | 214.10 | 10.48× | 1 / 6 |
| pointer_collections/valid | 97.07 | 736.50 | 7.59× | 4 / 21 |
| recursive/invalid | 392.40 | 2701.00 | 6.88× | 13 / 76 |
| recursive/valid | 80.84 | 1129.00 | 13.97× | 2 / 25 |
| required_pointers/nil | 69.98 | 507.30 | 7.25× | 2 / 16 |
| required_pointers/zero | 2.00 | 197.80 | 99.10× | 0 / 6 |
| required_slice/empty | 1.82 | 79.91 | 43.81× | 0 / 1 |
| required_slice/nil | 17.47 | 244.20 | 13.98× | 1 / 8 |
| required_slice/valid | 1.80 | 79.09 | 44.01× | 0 / 1 |
| required_values/invalid | 71.31 | 615.00 | 8.62× | 2 / 22 |
| required_values/valid | 2.00 | 148.20 | 74.25× | 0 / 3 |
| siblings/invalid | 17.54 | 316.20 | 18.03× | 1 / 11 |
| siblings/valid | 1.81 | 158.10 | 87.35× | 0 / 4 |
| slice_bounds/empty | 19.65 | 252.90 | 12.87× | 1 / 8 |
| slice_bounds/long | 17.89 | 273.00 | 15.26× | 1 / 8 |
| slice_bounds/valid | 1.82 | 101.10 | 55.49× | 0 / 1 |
| string_bounds/empty | 20.09 | 249.20 | 12.40× | 1 / 8 |
| string_bounds/long | 21.47 | 275.40 | 12.83× | 1 / 8 |
| string_bounds/valid | 3.33 | 93.20 | 28.00× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 18.97 | 371.40 | 19.58× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.87 | 218.70 | 44.88× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 5.28 | 87.74 | 16.61× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.86 | 83.43 | 17.18× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 20.62 | 370.60 | 17.97× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.86 | 219.90 | 45.24× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 5.28 | 86.24 | 16.34× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.90 | 83.20 | 16.98× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 19.08 | 12441.00 | 652.04× | 1 / 230 |
| TestAbilityToValidateNils/invalid/Check | 4.92 | 12613.00 | 2565.70× | 0 / 225 |
| TestAbilityToValidateNils/valid/AllIssues | 5.29 | 12367.00 | 2339.13× | 0 / 219 |
| TestAbilityToValidateNils/valid/Check | 4.87 | 12353.00 | 2538.64× | 0 / 219 |
| TestAnonymous/invalid/AllIssues | 19.66 | 598.10 | 30.42× | 1 / 16 |
| TestAnonymous/invalid/Check | 4.92 | 383.10 | 77.79× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.26 | 47.12 | 8.96× | 0 / 0 |
| TestAnonymous/valid/Check | 4.79 | 40.01 | 8.35× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 18.98 | 417.10 | 21.98× | 1 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.86 | 267.00 | 54.98× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.24 | 138.70 | 26.45× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.80 | 133.50 | 27.83× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 206.60 | 2404.00 | 11.64× | 6 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.20 | 1607.00 | 308.92× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 40.90 | 785.20 | 19.20× | 2 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.92 | 532.30 | 108.13× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 19.09 | 336.70 | 17.64× | 1 / 12 |
| TestBoolEqual/invalid/Check | 4.86 | 208.40 | 42.92× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.28 | 69.49 | 13.17× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.86 | 63.67 | 13.10× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 20.57 | 373.90 | 18.18× | 1 / 12 |
| TestChangeTag/invalid/Check | 5.54 | 223.30 | 40.29× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 5.87 | 88.00 | 15.00× | 0 / 1 |
| TestChangeTag/valid/Check | 5.57 | 86.00 | 15.45× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 27.31 | 555.60 | 20.34× | 1 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.13 | 428.40 | 60.10× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 40.28 | 422.20 | 10.48× | 1 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.43 | 284.50 | 11.65× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 14.88 | 152.30 | 10.24× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 17.95 | 147.70 | 8.23× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 21.42 | 406.20 | 18.96× | 1 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.79 | 272.00 | 40.08× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 6.89 | 144.00 | 20.89× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.72 | 138.00 | 20.53× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 21.29 | 403.40 | 18.95× | 1 / 14 |
| TestContainsValidation/invalid/Check | 6.79 | 268.10 | 39.47× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.02 | 138.30 | 19.69× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.90 | 132.70 | 19.22× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 19.86 | 586.70 | 29.54× | 1 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.31 | 444.10 | 83.67× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 5.83 | 272.00 | 46.62× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.22 | 264.20 | 50.63× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 75.98 | 1528.00 | 20.11× | 2 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.47 | 1152.00 | 210.72× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.27 | 740.80 | 118.09× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.58 | 825.20 | 147.86× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 95.75 | 1905.00 | 19.90× | 2 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.56 | 1437.00 | 258.64× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 6.52 | 823.20 | 126.22× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.96 | 825.50 | 138.51× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 70.30 | 1483.00 | 21.10× | 2 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.37 | 1087.00 | 202.38× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.27 | 706.30 | 112.70× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.46 | 703.50 | 128.73× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 94.98 | 1903.00 | 20.04× | 2 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.53 | 1419.00 | 256.60× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.51 | 818.50 | 125.65× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.69 | 817.00 | 143.53× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 20.01 | 603.50 | 30.16× | 1 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.40 | 456.90 | 84.63× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 5.69 | 275.90 | 48.51× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.19 | 269.60 | 51.92× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 73.76 | 1181.00 | 16.01× | 2 / 44 |
| TestCustomFieldName/invalid/Check | 4.88 | 706.00 | 144.70× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.24 | 64.98 | 12.41× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.80 | 59.30 | 12.36× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.45 | 104.20 | 19.12× | 0 / 1 |
| TestDurationType/valid/Check | 4.91 | 102.50 | 20.87× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 19.70 | 401.50 | 20.38× | 1 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.95 | 267.00 | 53.93× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.43 | 136.80 | 25.19× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.98 | 133.50 | 26.80× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 19.53 | 399.30 | 20.45× | 1 / 14 |
| TestEndsWithValidation/invalid/Check | 5.00 | 261.50 | 52.27× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.53 | 137.10 | 24.81× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.97 | 131.90 | 26.56× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 19.69 | 611.20 | 31.04× | 1 / 16 |
| TestExcludedIf/invalid/Check | 5.06 | 460.40 | 90.92× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.56 | 289.60 | 52.06× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.99 | 283.50 | 56.84× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 19.63 | 546.50 | 27.84× | 1 / 15 |
| TestExcludedUnless/invalid/Check | 4.93 | 404.90 | 82.15× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.50 | 251.00 | 45.64× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.92 | 247.40 | 50.29× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 150.90 | 3040.00 | 20.15× | 3 / 64 |
| TestExcludedWith/invalid/Check | 4.96 | 2804.00 | 565.44× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.14 | 2032.00 | 330.73× | 0 / 32 |
| TestExcludedWith/valid/Check | 5.06 | 2076.00 | 410.03× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 151.00 | 3840.00 | 25.43× | 3 / 76 |
| TestExcludedWithAll/invalid/Check | 5.01 | 3659.00 | 730.63× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.63 | 2493.00 | 376.25× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.31 | 2491.00 | 469.11× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 150.20 | 3106.00 | 20.68× | 3 / 67 |
| TestExcludedWithout/invalid/Check | 4.95 | 2820.00 | 569.47× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 5.96 | 1707.00 | 286.51× | 0 / 30 |
| TestExcludedWithout/valid/Check | 4.99 | 1715.00 | 343.89× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 151.30 | 3951.00 | 26.11× | 3 / 79 |
| TestExcludedWithoutAll/invalid/Check | 5.00 | 3737.00 | 746.65× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.08 | 1892.00 | 311.18× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.08 | 1899.00 | 373.75× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 28.97 | 422.60 | 14.59× | 1 / 14 |
| TestExcludesAllValidation/invalid/Check | 17.95 | 287.10 | 15.99× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 23.91 | 154.10 | 6.45× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.14 | 148.80 | 6.16× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 22.53 | 411.60 | 18.27× | 1 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.71 | 273.60 | 40.76× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 7.01 | 141.80 | 20.23× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.77 | 135.70 | 20.05× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 21.03 | 406.60 | 19.33× | 1 / 14 |
| TestExcludesValidation/invalid/Check | 6.83 | 271.80 | 39.81× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 6.97 | 139.70 | 20.05× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.80 | 134.00 | 19.69× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 19.01 | 329.50 | 17.33× | 1 / 10 |
| TestExistsValidation/invalid/Check | 4.85 | 176.50 | 36.38× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.28 | 78.75 | 14.90× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.86 | 75.82 | 15.59× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 20.95 | 463.90 | 22.14× | 1 / 15 |
| TestFieldContains/invalid/Check | 6.73 | 327.10 | 48.61× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 6.96 | 193.40 | 27.79× | 0 / 4 |
| TestFieldContains/valid/Check | 6.74 | 187.90 | 27.88× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 22.06 | 467.40 | 21.19× | 1 / 15 |
| TestFieldExcludes/invalid/Check | 6.81 | 329.80 | 48.43× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 6.96 | 197.00 | 28.32× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.74 | 187.70 | 27.84× | 0 / 4 |
| TestGtField/invalid/AllIssues | 28.46 | 524.00 | 18.41× | 1 / 16 |
| TestGtField/invalid/Check | 13.53 | 380.90 | 28.15× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.32 | 239.30 | 16.71× | 0 / 4 |
| TestGtField/valid/Check | 13.56 | 233.00 | 17.18× | 0 / 4 |
| TestGteField/invalid/AllIssues | 30.53 | 550.60 | 18.03× | 1 / 16 |
| TestGteField/invalid/Check | 15.17 | 396.60 | 26.14× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.03 | 243.20 | 18.66× | 0 / 4 |
| TestGteField/valid/Check | 12.39 | 231.70 | 18.70× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 118.80 | 1220.00 | 10.27× | 4 / 35 |
| TestInterfaceErrValidation/invalid/Check | 9.76 | 844.30 | 86.52× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.24 | 131.80 | 25.16× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.80 | 124.10 | 25.87× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 20.87 | 397.40 | 19.04× | 1 / 13 |
| TestIsDefault/invalid/Check | 4.89 | 262.00 | 53.61× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 5.49 | 125.20 | 22.80× | 0 / 1 |
| TestIsDefault/valid/Check | 4.90 | 121.90 | 24.89× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 19.87 | 492.10 | 24.77× | 1 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.21 | 341.50 | 65.51× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.71 | 195.80 | 34.28× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.18 | 193.40 | 37.32× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 5.84 | 496.00 | 84.95× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.70 | 486.30 | 85.36× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 19.27 | 367.50 | 19.07× | 1 / 12 |
| TestIsEqValidation/invalid/Check | 4.91 | 219.20 | 44.63× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.42 | 84.51 | 15.61× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.89 | 78.85 | 16.13× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 27.59 | 401.80 | 14.56× | 1 / 12 |
| TestIsGt/invalid/Check | 12.50 | 249.90 | 19.99× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.08 | 110.90 | 8.48× | 0 / 1 |
| TestIsGt/valid/Check | 12.48 | 105.80 | 8.48× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 31.81 | 415.50 | 13.06× | 1 / 12 |
| TestIsGte/invalid/Check | 16.75 | 265.00 | 15.82× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.14 | 108.00 | 9.69× | 0 / 1 |
| TestIsGte/valid/Check | 10.62 | 102.70 | 9.67× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 27.63 | 407.30 | 14.74× | 1 / 12 |
| TestIsLt/invalid/Check | 12.57 | 257.50 | 20.49× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.11 | 112.70 | 8.60× | 0 / 1 |
| TestIsLt/valid/Check | 12.43 | 107.90 | 8.68× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 31.65 | 408.50 | 12.91× | 1 / 12 |
| TestIsLte/invalid/Check | 16.77 | 270.30 | 16.12× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.17 | 111.30 | 9.96× | 0 / 1 |
| TestIsLte/valid/Check | 10.61 | 108.70 | 10.25× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 20.10 | 489.90 | 24.37× | 1 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.37 | 357.30 | 66.49× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.67 | 188.90 | 33.29× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.13 | 181.80 | 35.42× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 19.20 | 368.60 | 19.20× | 1 / 12 |
| TestIsNeValidation/invalid/Check | 4.86 | 220.40 | 45.36× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.40 | 89.22 | 16.53× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.87 | 84.47 | 17.33× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 134.90 | 603.10 | 4.47× | 6 / 15 |
| TestKeyOrs/invalid/Check | 16.99 | 544.20 | 32.03× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 97.97 | 363.30 | 3.71× | 4 / 8 |
| TestKeyOrs/valid/Check | 30.21 | 358.30 | 11.86× | 0 / 8 |
| TestKeys/invalid/AllIssues | 400.30 | 1550.00 | 3.87× | 16 / 38 |
| TestKeys/invalid/Check | 21.18 | 1441.00 | 68.04× | 0 / 37 |
| TestKeys/valid/AllIssues | 263.20 | 931.90 | 3.54× | 12 / 22 |
| TestKeys/valid/Check | 79.35 | 941.70 | 11.87× | 0 / 22 |
| TestKeysCustomValidation/invalid/AllIssues | 450.60 | 15191.00 | 33.71× | 13 / 277 |
| TestKeysCustomValidation/invalid/Check | 30.48 | 15929.00 | 522.60× | 0 / 276 |
| TestLenValidation/invalid/AllIssues | 19.17 | 368.60 | 19.23× | 1 / 12 |
| TestLenValidation/invalid/Check | 4.92 | 221.40 | 45.04× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.42 | 85.43 | 15.76× | 0 / 1 |
| TestLenValidation/valid/Check | 4.90 | 79.14 | 16.16× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.43 | 327.60 | 60.31× | 0 / 8 |
| TestLookup/valid/Check | 4.93 | 329.10 | 66.75× | 0 / 8 |
| TestLtField/invalid/AllIssues | 28.35 | 528.90 | 18.66× | 1 / 16 |
| TestLtField/invalid/Check | 8.84 | 384.30 | 43.46× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.34 | 240.40 | 16.76× | 0 / 4 |
| TestLtField/valid/Check | 13.52 | 230.70 | 17.06× | 0 / 4 |
| TestLteField/invalid/AllIssues | 30.11 | 551.30 | 18.31× | 1 / 16 |
| TestLteField/invalid/Check | 9.60 | 397.50 | 41.41× | 0 / 11 |
| TestLteField/valid/AllIssues | 13.06 | 242.20 | 18.55× | 0 / 4 |
| TestLteField/valid/Check | 12.37 | 240.20 | 19.42× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 191.10 | 906.50 | 4.74× | 8 / 21 |
| TestMapDiveValidation/invalid/Check | 31.02 | 849.40 | 27.38× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 139.40 | 836.70 | 6.00× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 35.96 | 832.00 | 23.14× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 97.61 | 303.50 | 3.11× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 31.57 | 303.00 | 9.60× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 135.00 | 485.70 | 3.60× | 6 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.54 | 441.00 | 15.45× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 91.53 | 314.60 | 3.44× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 30.63 | 309.50 | 10.10× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 44.12 | 94.47 | 2.14× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.73 | 88.47 | 11.44× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 223.40 | 755.80 | 3.38× | 10 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.57 | 706.10 | 24.71× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 180.80 | 578.70 | 3.20× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 56.17 | 567.90 | 10.11× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 117.20 | 447.80 | 3.82× | 5 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.94 | 396.90 | 14.73× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 92.15 | 281.10 | 3.05× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.30 | 276.20 | 9.12× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 137.90 | 560.60 | 4.07× | 6 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.36 | 513.20 | 18.76× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 98.33 | 330.10 | 3.36× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 34.27 | 324.90 | 9.48× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 96.93 | 248.60 | 2.56× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.25 | 245.50 | 8.12× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 129.60 | 461.80 | 3.56× | 6 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.14 | 411.90 | 15.18× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 91.41 | 295.00 | 3.23× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.26 | 290.10 | 9.59× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 143.70 | 507.90 | 3.53× | 6 / 13 |
| TestMapStructBasicValidation/invalid/Check | 28.36 | 461.90 | 16.29× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 143.60 | 542.50 | 3.78× | 6 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 30.93 | 492.40 | 15.92× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 100.00 | 357.40 | 3.57× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 31.33 | 350.40 | 11.18× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 150.80 | 778.90 | 5.17× | 7 / 18 |
| TestMapStructNamespace/invalid/Check | 29.30 | 733.40 | 25.03× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 141.20 | 519.50 | 3.68× | 6 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.80 | 468.40 | 17.48× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 185.90 | 797.20 | 4.29× | 7 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 33.09 | 747.20 | 22.58× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 137.60 | 527.00 | 3.83× | 6 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 27.17 | 475.00 | 17.48× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 19.28 | 382.20 | 19.82× | 1 / 12 |
| TestMaxValidation/invalid/Check | 4.86 | 230.50 | 47.47× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.41 | 94.26 | 17.42× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.90 | 89.13 | 18.19× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 21.39 | 396.10 | 18.52× | 1 / 12 |
| TestMinMaxValidation/invalid/Check | 4.91 | 244.50 | 49.84× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.50 | 108.50 | 19.73× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.89 | 105.70 | 21.60× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 19.14 | 367.30 | 19.19× | 1 / 12 |
| TestMinValidation/invalid/Check | 4.85 | 220.80 | 45.52× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.40 | 89.79 | 16.62× | 0 / 1 |
| TestMinValidation/valid/Check | 4.90 | 84.09 | 17.16× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 21.13 | 433.20 | 20.50× | 1 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.92 | 292.30 | 59.43× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 5.46 | 138.40 | 25.32× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.91 | 133.80 | 27.25× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 45.96 | 993.40 | 21.61× | 2 / 27 |
| TestNameNamespace/invalid/Check | 4.95 | 599.70 | 121.13× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.23 | 444.70 | 71.36× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.97 | 441.90 | 88.84× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 20.41 | 8540.00 | 418.42× | 1 / 160 |
| TestNestedStructValidation/invalid/Check | 4.97 | 8634.00 | 1736.18× | 0 / 155 |
| TestNestedStructValidation/valid/AllIssues | 5.53 | 3206.00 | 580.06× | 0 / 54 |
| TestNestedStructValidation/valid/Check | 4.92 | 3269.00 | 664.57× | 0 / 54 |
| TestNilStructPointerValidation/invalid/AllIssues | 19.09 | 323.10 | 16.93× | 1 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.85 | 178.40 | 36.79× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.35 | 111.20 | 20.78× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.80 | 106.30 | 22.14× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 28.67 | 701.80 | 24.48× | 1 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.86 | 342.40 | 70.53× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 5.39 | 159.90 | 29.68× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.86 | 156.20 | 32.11× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 38.11 | 387.80 | 10.18× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 39.01 | 383.50 | 9.83× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 20.37 | 439.20 | 21.56× | 1 / 14 |
| TestOmitZero/invalid/Check | 6.39 | 297.30 | 46.49× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 14.33 | 145.50 | 10.15× | 0 / 1 |
| TestOmitZero/valid/Check | 13.90 | 139.50 | 10.04× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 19.56 | 269.20 | 13.76× | 1 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.96 | 223.30 | 45.00× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.46 | 73.44 | 13.44× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.94 | 68.60 | 13.90× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 19.63 | 378.40 | 19.28× | 1 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.88 | 245.10 | 50.19× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.41 | 104.20 | 19.26× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.88 | 99.79 | 20.47× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 84.96 | 444.60 | 5.23× | 1 / 13 |
| TestOrTag/invalid/Check | 58.78 | 315.20 | 5.36× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 21.21 | 401.30 | 18.92× | 1 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.99 | 265.40 | 53.19× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.32 | 56.59 | 10.64× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.85 | 50.78 | 10.48× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 374.50 | 840.20 | 2.24× | 1 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 353.40 | 698.90 | 1.98× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 117.60 | 323.60 | 2.75× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 117.90 | 317.20 | 2.69× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 67.68 | 893.60 | 13.20× | 2 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.24 | 547.50 | 75.62× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 20.95 | 391.10 | 18.67× | 1 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.89 | 248.50 | 50.84× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.51 | 125.30 | 22.74× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.90 | 124.20 | 25.34× | 0 / 2 |
| TestRequired/invalid/AllIssues | 19.07 | 314.60 | 16.50× | 1 / 10 |
| TestRequired/invalid/Check | 4.85 | 175.00 | 36.08× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 163.80 | 2953.00 | 18.03× | 4 / 50 |
| TestRequiredIf/invalid/Check | 5.03 | 2767.00 | 549.88× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 6.72 | 2411.00 | 358.99× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.02 | 2391.00 | 397.44× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 19.43 | 647.80 | 33.34× | 1 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.09 | 500.80 | 98.29× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 22.75 | 653.90 | 28.74× | 1 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.91 | 518.60 | 105.69× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 5.51 | 386.80 | 70.19× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.91 | 383.60 | 78.21× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 22.48 | 483.60 | 21.51× | 1 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.85 | 437.90 | 90.31× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.24 | 304.60 | 48.85× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 5.91 | 296.10 | 50.14× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 22.92 | 612.60 | 26.73× | 1 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.86 | 477.00 | 98.25× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 5.42 | 347.60 | 64.09× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.93 | 344.50 | 69.81× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 19.05 | 342.20 | 17.96× | 1 / 11 |
| TestRequiredPtr/invalid/Check | 4.91 | 201.80 | 41.13× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.43 | 92.67 | 17.06× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.85 | 90.68 | 18.70× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 69.07 | 1568.00 | 22.70× | 2 / 31 |
| TestRequiredUnless/invalid/Check | 5.13 | 1400.00 | 272.90× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 5.84 | 971.40 | 166.31× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.16 | 977.90 | 189.48× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 162.70 | 2871.00 | 17.65× | 4 / 55 |
| TestRequiredWith/invalid/Check | 5.03 | 2689.00 | 534.38× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 89.15 | 3006.00 | 33.72× | 3 / 57 |
| TestRequiredWithAll/invalid/Check | 5.05 | 2892.00 | 573.01× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 6.04 | 1917.00 | 317.38× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.25 | 1917.00 | 365.42× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 85.74 | 1679.00 | 19.58× | 2 / 33 |
| TestRequiredWithout/invalid/Check | 5.46 | 1503.00 | 275.12× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.28 | 668.40 | 106.38× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.80 | 658.60 | 113.63× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 73.53 | 1799.00 | 24.47× | 2 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.85 | 1703.00 | 350.92× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 5.98 | 1124.00 | 187.87× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 5.02 | 1130.00 | 225.10× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.47 | 305.70 | 55.89× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.97 | 308.50 | 62.07× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.44 | 299.30 | 55.01× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.98 | 299.30 | 60.10× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.26 | 12311.00 | 2339.60× | 0 / 219 |
| TestSQLValueValidation/valid/Check | 4.79 | 12294.00 | 2568.74× | 0 / 219 |
| TestSkipUnless/invalid/AllIssues | 54.94 | 1675.00 | 30.49× | 2 / 30 |
| TestSkipUnless/invalid/Check | 5.18 | 1572.00 | 303.24× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.12 | 2339.00 | 382.06× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.47 | 2348.00 | 429.33× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 19.55 | 407.40 | 20.84× | 1 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.93 | 266.90 | 54.16× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.28 | 136.10 | 25.76× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.85 | 129.60 | 26.71× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 19.23 | 404.60 | 21.04× | 1 / 14 |
| TestStartsWithValidation/invalid/Check | 4.86 | 267.00 | 54.92× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.37 | 137.60 | 25.62× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.94 | 129.90 | 26.27× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 147.80 | 1992.00 | 13.48× | 3 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.86 | 1128.00 | 232.05× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.06 | 336.50 | 55.53× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.09 | 316.20 | 62.17× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 289.70 | 3098.00 | 10.69× | 4 / 106 |
| TestStructInt32Validation/invalid/Check | 4.85 | 1739.00 | 358.78× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.04 | 412.50 | 68.34× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.03 | 411.70 | 81.88× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 23.29 | 12116.00 | 520.22× | 1 / 224 |
| TestStructLevelInvalidError/invalid/Check | 4.81 | 12432.00 | 2586.23× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 58.65 | 14454.00 | 246.45× | 2 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.32 | 13631.00 | 2562.22× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.12 | 12555.00 | 1762.85× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 5.73 | 12376.00 | 2159.48× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 58.73 | 14350.00 | 244.34× | 2 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.32 | 13944.00 | 2619.08× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.14 | 12818.00 | 1796.24× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 5.70 | 12693.00 | 2225.67× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 24.32 | 12373.00 | 508.76× | 1 / 227 |
| TestStructLevelValidations/invalid/Check | 4.90 | 12286.00 | 2508.37× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.47 | 12405.00 | 1917.31× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.93 | 12337.00 | 2503.45× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 24.25 | 12052.00 | 496.99× | 1 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.89 | 12069.00 | 2466.58× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 29.40 | 702.10 | 23.88× | 1 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.89 | 337.90 | 69.10× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 5.39 | 194.80 | 36.12× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.87 | 189.30 | 38.90× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 153.50 | 2031.00 | 13.23× | 3 / 65 |
| TestStructSliceValidation/invalid/Check | 4.85 | 1176.00 | 242.27× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 5.92 | 333.70 | 56.36× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.98 | 334.90 | 67.20× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 345.60 | 4886.00 | 14.14× | 6 / 155 |
| TestStructStringValidation/invalid/Check | 5.12 | 2780.00 | 542.76× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 34.46 | 910.20 | 26.41× | 0 / 18 |
| TestStructStringValidation/valid/Check | 31.29 | 911.00 | 29.11× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 149.30 | 1886.00 | 12.63× | 3 / 65 |
| TestStructUint64Validation/invalid/Check | 4.86 | 1050.00 | 216.23× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 5.95 | 248.50 | 41.79× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.05 | 259.80 | 51.39× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 283.00 | 1063.00 | 3.76× | 11 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 49.26 | 1032.00 | 20.95× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 231.10 | 876.30 | 3.79× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 62.71 | 862.90 | 13.76× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 19.78 | 363.80 | 18.39× | 1 / 12 |
| TestTimeRequired/invalid/Check | 4.95 | 224.90 | 45.41× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 19.54 | 337.30 | 17.26× | 1 / 11 |
| TestTranslations/invalid/Check | 5.26 | 202.00 | 38.42× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.27 | 78.76 | 14.94× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.79 | 72.83 | 15.20× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 19.60 | 438.90 | 22.39× | 1 / 15 |
| TestUniqueValidation/invalid/Check | 5.43 | 308.50 | 56.80× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 5.48 | 177.50 | 32.39× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.42 | 173.60 | 32.05× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 26.82 | 386.40 | 14.41× | 1 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 12.48 | 253.40 | 20.30× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 16.48 | 141.40 | 8.58× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 16.41 | 138.30 | 8.43× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 20.22 | 603.20 | 29.83× | 1 / 16 |
| TestValidateFn/invalid/Check | 4.98 | 468.30 | 93.98× | 0 / 11 |
| TestValidateFn/valid/AllIssues | 5.47 | 443.00 | 80.97× | 0 / 8 |
| TestValidateFn/valid/Check | 4.86 | 433.60 | 89.27× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 22.39 | 460.10 | 20.55× | 1 / 12 |
| TestValuerInterface/invalid/Check | 4.89 | 260.00 | 53.13× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.55 | 195.60 | 35.23× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.99 | 190.90 | 38.23× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 64.89 | 406.60 | 6.27× | 1 / 12 |
| Test_hostnameport_validator/invalid/Check | 49.32 | 268.70 | 5.45× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 164.00 | 249.10 | 1.52× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 163.30 | 243.80 | 1.49× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 20.56 | 357.70 | 17.40× | 1 / 12 |
| Test_port_validator/invalid/Check | 4.89 | 214.40 | 43.83× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 5.44 | 81.60 | 14.99× | 0 / 1 |
| Test_port_validator/valid/Check | 4.86 | 81.26 | 16.72× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 19.44 | 182.90 | 9.41× | 1 / 3 |
| eq/invalid/Check | 4.86 | 162.90 | 33.50× | 0 / 3 |
| eq/valid/AllIssues | 5.31 | 53.82 | 10.13× | 0 / 0 |
| eq/valid/Check | 4.90 | 49.59 | 10.12× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 19.16 | 178.50 | 9.32× | 1 / 3 |
| eqcsfield/invalid/Check | 4.90 | 157.80 | 32.22× | 0 / 3 |
| eqcsfield/valid/AllIssues | 5.31 | 51.57 | 9.71× | 0 / 0 |
| eqcsfield/valid/Check | 4.85 | 46.63 | 9.62× | 0 / 0 |
| eqfield/invalid/AllIssues | 19.16 | 181.60 | 9.48× | 1 / 3 |
| eqfield/invalid/Check | 4.86 | 159.10 | 32.77× | 0 / 3 |
| eqfield/valid/AllIssues | 5.34 | 52.06 | 9.75× | 0 / 0 |
| eqfield/valid/Check | 4.90 | 46.87 | 9.57× | 0 / 0 |
| gt/invalid/AllIssues | 19.10 | 178.80 | 9.36× | 1 / 3 |
| gt/invalid/Check | 4.87 | 161.80 | 33.20× | 0 / 3 |
| gt/valid/AllIssues | 5.36 | 54.07 | 10.10× | 0 / 0 |
| gt/valid/Check | 4.90 | 49.35 | 10.07× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 19.43 | 177.80 | 9.15× | 1 / 3 |
| gtcsfield/invalid/Check | 4.91 | 157.70 | 32.14× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.28 | 51.28 | 9.70× | 0 / 0 |
| gtcsfield/valid/Check | 4.86 | 46.22 | 9.51× | 0 / 0 |
| gte/invalid/AllIssues | 19.20 | 180.20 | 9.39× | 1 / 3 |
| gte/invalid/Check | 4.90 | 162.80 | 33.22× | 0 / 3 |
| gte/valid/AllIssues | 5.42 | 64.23 | 11.84× | 0 / 0 |
| gte/valid/Check | 4.86 | 61.56 | 12.67× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 18.98 | 178.30 | 9.39× | 1 / 3 |
| gtecsfield/invalid/Check | 4.86 | 159.10 | 32.72× | 0 / 3 |
| gtecsfield/valid/AllIssues | 5.33 | 51.23 | 9.61× | 0 / 0 |
| gtecsfield/valid/Check | 4.89 | 46.49 | 9.50× | 0 / 0 |
| gtefield/invalid/AllIssues | 19.16 | 177.10 | 9.24× | 1 / 3 |
| gtefield/invalid/Check | 4.91 | 158.20 | 32.19× | 0 / 3 |
| gtefield/valid/AllIssues | 5.32 | 51.83 | 9.74× | 0 / 0 |
| gtefield/valid/Check | 4.90 | 46.70 | 9.54× | 0 / 0 |
| gtfield/invalid/AllIssues | 19.83 | 178.50 | 9.00× | 1 / 3 |
| gtfield/invalid/Check | 5.13 | 159.40 | 31.07× | 0 / 3 |
| gtfield/valid/AllIssues | 5.36 | 51.83 | 9.68× | 0 / 0 |
| gtfield/valid/Check | 4.90 | 46.73 | 9.53× | 0 / 0 |
| len/invalid/AllIssues | 19.30 | 180.70 | 9.36× | 1 / 3 |
| len/invalid/Check | 4.87 | 161.90 | 33.28× | 0 / 3 |
| len/valid/AllIssues | 5.33 | 53.79 | 10.10× | 0 / 0 |
| len/valid/Check | 4.91 | 49.28 | 10.05× | 0 / 0 |
| lt/invalid/AllIssues | 19.15 | 186.40 | 9.73× | 1 / 3 |
| lt/invalid/Check | 4.84 | 165.70 | 34.21× | 0 / 3 |
| lt/valid/AllIssues | 5.33 | 61.96 | 11.63× | 0 / 0 |
| lt/valid/Check | 4.90 | 58.06 | 11.85× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 19.18 | 179.20 | 9.34× | 1 / 3 |
| ltcsfield/invalid/Check | 4.89 | 159.00 | 32.48× | 0 / 3 |
| ltcsfield/valid/AllIssues | 5.28 | 51.09 | 9.67× | 0 / 0 |
| ltcsfield/valid/Check | 4.86 | 46.26 | 9.51× | 0 / 0 |
| lte/invalid/AllIssues | 19.12 | 188.90 | 9.88× | 1 / 3 |
| lte/invalid/Check | 4.88 | 168.60 | 34.52× | 0 / 3 |
| lte/valid/AllIssues | 5.32 | 62.26 | 11.71× | 0 / 0 |
| lte/valid/Check | 4.91 | 58.08 | 11.83× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 19.15 | 177.90 | 9.29× | 1 / 3 |
| ltecsfield/invalid/Check | 4.85 | 159.70 | 32.92× | 0 / 3 |
| ltecsfield/valid/AllIssues | 5.34 | 51.31 | 9.60× | 0 / 0 |
| ltecsfield/valid/Check | 4.89 | 46.41 | 9.49× | 0 / 0 |
| ltefield/invalid/AllIssues | 19.21 | 176.00 | 9.16× | 1 / 3 |
| ltefield/invalid/Check | 4.90 | 156.30 | 31.90× | 0 / 3 |
| ltefield/valid/AllIssues | 5.31 | 51.55 | 9.70× | 0 / 0 |
| ltefield/valid/Check | 4.91 | 46.92 | 9.56× | 0 / 0 |
| ltfield/invalid/AllIssues | 19.50 | 180.40 | 9.25× | 1 / 3 |
| ltfield/invalid/Check | 5.83 | 158.20 | 27.15× | 0 / 3 |
| ltfield/valid/AllIssues | 5.35 | 51.60 | 9.64× | 0 / 0 |
| ltfield/valid/Check | 4.90 | 47.04 | 9.59× | 0 / 0 |
| max/invalid/AllIssues | 24.07 | 190.20 | 7.90× | 1 / 3 |
| max/invalid/Check | 4.84 | 172.80 | 35.70× | 0 / 3 |
| max/valid/AllIssues | 5.28 | 63.71 | 12.06× | 0 / 0 |
| max/valid/Check | 4.86 | 59.12 | 12.18× | 0 / 0 |
| min/invalid/AllIssues | 24.04 | 191.80 | 7.98× | 1 / 3 |
| min/invalid/Check | 4.83 | 173.60 | 35.93× | 0 / 3 |
| min/valid/AllIssues | 6.10 | 65.98 | 10.82× | 0 / 0 |
| min/valid/Check | 5.35 | 62.18 | 11.62× | 0 / 0 |
| ne/invalid/AllIssues | 19.23 | 178.30 | 9.27× | 1 / 3 |
| ne/invalid/Check | 4.88 | 159.50 | 32.70× | 0 / 3 |
| ne/valid/AllIssues | 5.36 | 55.21 | 10.30× | 0 / 0 |
| ne/valid/Check | 4.90 | 51.04 | 10.41× | 0 / 0 |
| necsfield/invalid/AllIssues | 19.23 | 178.40 | 9.28× | 1 / 3 |
| necsfield/invalid/Check | 4.87 | 160.30 | 32.93× | 0 / 3 |
| necsfield/valid/AllIssues | 5.33 | 51.78 | 9.71× | 0 / 0 |
| necsfield/valid/Check | 4.90 | 46.85 | 9.56× | 0 / 0 |
| nefield/invalid/AllIssues | 19.28 | 179.50 | 9.31× | 1 / 3 |
| nefield/invalid/Check | 4.90 | 158.00 | 32.23× | 0 / 3 |
| nefield/valid/AllIssues | 5.32 | 52.12 | 9.80× | 0 / 0 |
| nefield/valid/Check | 4.91 | 47.23 | 9.63× | 0 / 0 |
| omitempty/valid/AllIssues | 5.41 | 44.79 | 8.29× | 0 / 0 |
| omitempty/valid/Check | 4.85 | 39.77 | 8.21× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 19.28 | 445.20 | 23.09× | 1 / 13 |
| eqcsfield/invalid/Check | 4.98 | 328.20 | 65.93× | 0 / 10 |
| eqcsfield/valid/AllIssues | 5.39 | 206.00 | 38.23× | 0 / 4 |
| eqcsfield/valid/Check | 4.88 | 200.90 | 41.21× | 0 / 4 |
| excluded_if/invalid/AllIssues | 20.01 | 487.40 | 24.36× | 1 / 12 |
| excluded_if/invalid/Check | 5.08 | 370.60 | 73.02× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.55 | 225.60 | 40.63× | 0 / 3 |
| excluded_if/valid/Check | 4.99 | 224.40 | 45.01× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 19.49 | 462.60 | 23.74× | 1 / 12 |
| excluded_unless/invalid/Check | 4.92 | 348.90 | 70.87× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.50 | 208.20 | 37.84× | 0 / 3 |
| excluded_unless/valid/Check | 4.95 | 202.20 | 40.82× | 0 / 3 |
| excluded_with/invalid/AllIssues | 19.58 | 485.60 | 24.80× | 1 / 12 |
| excluded_with/invalid/Check | 4.90 | 369.90 | 75.46× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.63 | 221.70 | 39.36× | 0 / 3 |
| excluded_with/valid/Check | 5.06 | 215.20 | 42.55× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 19.83 | 574.40 | 28.97× | 1 / 14 |
| excluded_with_all/invalid/Check | 4.93 | 459.90 | 93.34× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.48 | 276.40 | 50.47× | 0 / 4 |
| excluded_with_all/valid/Check | 4.92 | 270.80 | 55.04× | 0 / 4 |
| excluded_without/invalid/AllIssues | 19.87 | 466.20 | 23.46× | 1 / 12 |
| excluded_without/invalid/Check | 4.89 | 353.80 | 72.28× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.42 | 227.60 | 41.95× | 0 / 3 |
| excluded_without/valid/Check | 4.89 | 225.40 | 46.05× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 19.87 | 553.00 | 27.83× | 1 / 13 |
| excluded_without_all/invalid/Check | 4.95 | 453.00 | 91.59× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.44 | 242.50 | 44.54× | 0 / 3 |
| excluded_without_all/valid/Check | 5.00 | 238.80 | 47.78× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 20.49 | 474.80 | 23.17× | 1 / 13 |
| gtcsfield/invalid/Check | 5.37 | 360.10 | 67.01× | 0 / 10 |
| gtcsfield/valid/AllIssues | 5.57 | 228.20 | 41.00× | 0 / 4 |
| gtcsfield/valid/Check | 5.18 | 221.40 | 42.71× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 19.65 | 474.20 | 24.13× | 1 / 13 |
| gtecsfield/invalid/Check | 5.03 | 355.90 | 70.70× | 0 / 10 |
| gtecsfield/valid/AllIssues | 5.55 | 234.10 | 42.16× | 0 / 4 |
| gtecsfield/valid/Check | 5.04 | 233.10 | 46.21× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 19.90 | 465.40 | 23.39× | 1 / 13 |
| ltcsfield/invalid/Check | 5.02 | 353.50 | 70.39× | 0 / 10 |
| ltcsfield/valid/AllIssues | 5.55 | 226.50 | 40.80× | 0 / 4 |
| ltcsfield/valid/Check | 5.05 | 220.10 | 43.59× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 19.70 | 476.90 | 24.21× | 1 / 13 |
| ltecsfield/invalid/Check | 5.02 | 353.50 | 70.42× | 0 / 10 |
| ltecsfield/valid/AllIssues | 5.56 | 232.20 | 41.73× | 0 / 4 |
| ltecsfield/valid/Check | 5.07 | 227.20 | 44.84× | 0 / 4 |
| necsfield/invalid/AllIssues | 19.56 | 453.40 | 23.18× | 1 / 13 |
| necsfield/invalid/Check | 5.05 | 329.80 | 65.28× | 0 / 10 |
| necsfield/valid/AllIssues | 5.60 | 209.20 | 37.35× | 0 / 4 |
| necsfield/valid/Check | 5.04 | 206.30 | 40.89× | 0 / 4 |
| omitempty/valid/AllIssues | 5.49 | 81.10 | 14.77× | 0 / 1 |
| omitempty/valid/Check | 4.86 | 76.71 | 15.80× | 0 / 1 |
| required/invalid/AllIssues | 19.76 | 426.00 | 21.56× | 1 / 12 |
| required/invalid/Check | 4.86 | 326.90 | 67.28× | 0 / 9 |
| required/valid/AllIssues | 5.57 | 175.40 | 31.49× | 0 / 3 |
| required/valid/Check | 4.84 | 171.00 | 35.35× | 0 / 3 |
| required_if/invalid/AllIssues | 19.72 | 497.30 | 25.22× | 1 / 12 |
| required_if/invalid/Check | 5.24 | 383.60 | 73.19× | 0 / 9 |
| required_if/valid/AllIssues | 5.53 | 229.10 | 41.42× | 0 / 2 |
| required_if/valid/Check | 4.98 | 221.90 | 44.59× | 0 / 2 |
| required_unless/invalid/AllIssues | 19.82 | 464.20 | 23.42× | 1 / 12 |
| required_unless/invalid/Check | 4.93 | 349.30 | 70.84× | 0 / 9 |
| required_unless/valid/AllIssues | 5.62 | 206.70 | 36.80× | 0 / 3 |
| required_unless/valid/Check | 4.93 | 199.90 | 40.55× | 0 / 3 |
| required_with/invalid/AllIssues | 19.64 | 471.80 | 24.02× | 1 / 12 |
| required_with/invalid/Check | 4.90 | 355.90 | 72.65× | 0 / 9 |
| required_with/valid/AllIssues | 5.47 | 212.70 | 38.91× | 0 / 3 |
| required_with/valid/Check | 4.87 | 207.20 | 42.53× | 0 / 3 |
| required_with_all/invalid/AllIssues | 19.92 | 631.30 | 31.69× | 1 / 15 |
| required_with_all/invalid/Check | 5.01 | 520.80 | 103.85× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.47 | 246.20 | 45.02× | 0 / 3 |
| required_with_all/valid/Check | 4.88 | 245.20 | 50.19× | 0 / 3 |
| required_without/invalid/AllIssues | 20.38 | 451.40 | 22.15× | 1 / 11 |
| required_without/invalid/Check | 5.05 | 339.10 | 67.20× | 0 / 8 |
| required_without/valid/AllIssues | 5.56 | 223.90 | 40.24× | 0 / 3 |
| required_without/valid/Check | 5.06 | 220.90 | 43.67× | 0 / 3 |
| required_without_all/invalid/AllIssues | 19.62 | 445.90 | 22.73× | 1 / 12 |
| required_without_all/invalid/Check | 4.90 | 331.70 | 67.75× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.47 | 207.90 | 37.99× | 0 / 3 |
| required_without_all/valid/Check | 4.87 | 201.30 | 41.36× | 0 / 3 |
| skip_unless/invalid/AllIssues | 19.62 | 437.60 | 22.30× | 1 / 11 |
| skip_unless/invalid/Check | 5.01 | 328.90 | 65.58× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.62 | 201.50 | 35.84× | 0 / 2 |
| skip_unless/valid/Check | 5.04 | 193.10 | 38.31× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 170.00 | 610.90 | 3.59× | 6 / 14 |
| dive/invalid/Check | 31.71 | 560.80 | 17.69× | 0 / 13 |
| dive/valid/AllIssues | 114.10 | 354.40 | 3.11× | 4 / 7 |
| dive/valid/Check | 34.94 | 353.50 | 10.12× | 0 / 7 |
| excluded_with/invalid/AllIssues | 19.49 | 329.50 | 16.91× | 1 / 8 |
| excluded_with/invalid/Check | 4.87 | 285.40 | 58.64× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.33 | 168.00 | 31.50× | 0 / 2 |
| excluded_with/valid/Check | 4.92 | 164.30 | 33.41× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 19.55 | 434.90 | 22.25× | 1 / 10 |
| excluded_with_all/invalid/Check | 4.93 | 393.60 | 79.82× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.39 | 222.70 | 41.32× | 0 / 3 |
| excluded_with_all/valid/Check | 4.97 | 217.70 | 43.80× | 0 / 3 |
| excluded_without/invalid/AllIssues | 19.59 | 321.50 | 16.41× | 1 / 8 |
| excluded_without/invalid/Check | 4.87 | 277.40 | 56.97× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.32 | 160.80 | 30.24× | 0 / 2 |
| excluded_without/valid/Check | 4.90 | 154.80 | 31.58× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 19.48 | 428.70 | 22.01× | 1 / 10 |
| excluded_without_all/invalid/Check | 4.96 | 387.20 | 78.05× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.32 | 174.10 | 32.74× | 0 / 2 |
| excluded_without_all/valid/Check | 4.90 | 169.70 | 34.64× | 0 / 2 |
| gt/invalid/AllIssues | 123.50 | 563.60 | 4.56× | 5 / 12 |
| gt/invalid/Check | 17.84 | 504.20 | 28.26× | 0 / 11 |
| gt/valid/AllIssues | 34.00 | 163.80 | 4.82× | 1 / 2 |
| gt/valid/Check | 13.40 | 159.30 | 11.89× | 0 / 2 |
| gte/invalid/AllIssues | 19.77 | 201.00 | 10.17× | 1 / 4 |
| gte/invalid/Check | 4.90 | 154.90 | 31.59× | 0 / 3 |
| gte/valid/AllIssues | 5.34 | 48.69 | 9.11× | 0 / 0 |
| gte/valid/Check | 4.88 | 44.39 | 9.09× | 0 / 0 |
| len/invalid/AllIssues | 95.53 | 350.10 | 3.66× | 4 / 8 |
| len/invalid/Check | 11.44 | 303.20 | 26.50× | 0 / 7 |
| len/valid/AllIssues | 5.51 | 52.27 | 9.49× | 0 / 0 |
| len/valid/Check | 4.89 | 45.77 | 9.36× | 0 / 0 |
| lt/invalid/AllIssues | 19.15 | 199.90 | 10.44× | 1 / 4 |
| lt/invalid/Check | 4.79 | 153.70 | 32.07× | 0 / 3 |
| lte/invalid/AllIssues | 19.57 | 199.50 | 10.19× | 1 / 4 |
| lte/invalid/Check | 4.90 | 155.30 | 31.69× | 0 / 3 |
| min/invalid/AllIssues | 21.63 | 201.50 | 9.32× | 1 / 4 |
| min/invalid/Check | 4.92 | 157.60 | 32.00× | 0 / 3 |
| min/valid/AllIssues | 5.45 | 49.59 | 9.11× | 0 / 0 |
| min/valid/Check | 4.99 | 45.65 | 9.15× | 0 / 0 |
| omitempty/invalid/AllIssues | 19.98 | 216.20 | 10.82× | 1 / 4 |
| omitempty/invalid/Check | 4.99 | 171.90 | 34.42× | 0 / 3 |
| omitempty/valid/AllIssues | 5.49 | 48.44 | 8.83× | 0 / 0 |
| omitempty/valid/Check | 5.00 | 43.35 | 8.67× | 0 / 0 |
| omitzero/invalid/AllIssues | 19.80 | 217.60 | 10.99× | 1 / 4 |
| omitzero/invalid/Check | 4.99 | 178.90 | 35.87× | 0 / 3 |
| omitzero/valid/AllIssues | 5.43 | 46.06 | 8.48× | 0 / 0 |
| omitzero/valid/Check | 5.01 | 41.19 | 8.23× | 0 / 0 |
| required/invalid/AllIssues | 125.20 | 535.30 | 4.28× | 5 / 12 |
| required/invalid/Check | 22.97 | 482.30 | 21.00× | 0 / 11 |
| required/valid/AllIssues | 5.46 | 43.79 | 8.02× | 0 / 0 |
| required/valid/Check | 4.89 | 39.01 | 7.97× | 0 / 0 |
| required_if/invalid/AllIssues | 19.61 | 357.50 | 18.23× | 1 / 8 |
| required_if/invalid/Check | 4.98 | 313.60 | 62.92× | 0 / 7 |
| required_if/valid/AllIssues | 5.43 | 187.40 | 34.52× | 0 / 2 |
| required_if/valid/Check | 4.89 | 182.10 | 37.24× | 0 / 2 |
| required_unless/invalid/AllIssues | 19.38 | 311.90 | 16.09× | 1 / 7 |
| required_unless/invalid/Check | 4.91 | 268.50 | 54.67× | 0 / 6 |
| required_unless/valid/AllIssues | 5.48 | 172.10 | 31.41× | 0 / 2 |
| required_unless/valid/Check | 4.99 | 170.20 | 34.12× | 0 / 2 |
| required_with/invalid/AllIssues | 19.57 | 353.20 | 18.05× | 1 / 9 |
| required_with/invalid/Check | 4.87 | 306.70 | 62.96× | 0 / 8 |
| required_with/valid/AllIssues | 5.46 | 178.50 | 32.67× | 0 / 2 |
| required_with/valid/Check | 4.92 | 173.10 | 35.15× | 0 / 2 |
| required_with_all/invalid/AllIssues | 19.54 | 357.30 | 18.29× | 1 / 9 |
| required_with_all/invalid/Check | 4.87 | 310.20 | 63.76× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.51 | 180.00 | 32.67× | 0 / 2 |
| required_with_all/valid/Check | 4.92 | 173.70 | 35.30× | 0 / 2 |
| required_without/valid/AllIssues | 5.41 | 168.90 | 31.20× | 0 / 2 |
| required_without/valid/Check | 4.88 | 163.00 | 33.37× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.43 | 187.90 | 34.62× | 0 / 2 |
| required_without_all/valid/Check | 4.85 | 184.50 | 38.06× | 0 / 2 |
| skip_unless/invalid/AllIssues | 19.56 | 344.60 | 17.62× | 1 / 9 |
| skip_unless/invalid/Check | 4.92 | 303.10 | 61.67× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.51 | 161.20 | 29.24× | 0 / 1 |
| skip_unless/valid/Check | 4.96 | 155.70 | 31.39× | 0 / 1 |
| unique/invalid/AllIssues | 102.20 | 408.50 | 4.00× | 1 / 9 |
| unique/invalid/Check | 76.49 | 358.70 | 4.69× | 0 / 8 |
| unique/valid/AllIssues | 66.04 | 247.60 | 3.75× | 0 / 4 |
| unique/valid/Check | 65.46 | 245.30 | 3.75× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 20.94 | 525.40 | 25.09× | 1 / 14 |
| eqcsfield/invalid/Check | 5.73 | 422.20 | 73.73× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.16 | 188.70 | 30.63× | 0 / 2 |
| eqcsfield/valid/Check | 5.90 | 185.70 | 31.48× | 0 / 2 |
| eqfield/invalid/AllIssues | 21.20 | 307.50 | 14.50× | 1 / 8 |
| eqfield/invalid/Check | 5.67 | 273.90 | 48.27× | 0 / 8 |
| eqfield/valid/AllIssues | 6.11 | 201.50 | 32.98× | 0 / 2 |
| eqfield/valid/Check | 5.85 | 200.80 | 34.34× | 0 / 2 |
| gt/invalid/AllIssues | 115.60 | 922.30 | 7.98× | 3 / 31 |
| gt/invalid/Check | 17.24 | 823.30 | 47.76× | 0 / 28 |
| gt/valid/AllIssues | 26.36 | 115.80 | 4.39× | 0 / 1 |
| gt/valid/Check | 26.30 | 110.20 | 4.19× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 20.95 | 528.90 | 25.25× | 1 / 14 |
| gtcsfield/invalid/Check | 5.76 | 417.40 | 72.47× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.23 | 278.10 | 44.61× | 0 / 5 |
| gtcsfield/valid/Check | 5.73 | 275.30 | 48.05× | 0 / 5 |
| gte/invalid/AllIssues | 45.04 | 260.30 | 5.78× | 1 / 4 |
| gte/invalid/Check | 31.04 | 223.00 | 7.18× | 0 / 4 |
| gte/valid/AllIssues | 31.23 | 130.80 | 4.19× | 0 / 1 |
| gte/valid/Check | 31.28 | 121.90 | 3.90× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 20.83 | 531.20 | 25.50× | 1 / 14 |
| gtecsfield/invalid/Check | 5.79 | 419.30 | 72.36× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.37 | 284.90 | 44.76× | 0 / 5 |
| gtecsfield/valid/Check | 5.95 | 277.50 | 46.66× | 0 / 5 |
| gtefield/invalid/AllIssues | 20.85 | 306.50 | 14.70× | 1 / 8 |
| gtefield/invalid/Check | 5.95 | 268.60 | 45.14× | 0 / 8 |
| gtefield/valid/AllIssues | 6.39 | 164.50 | 25.75× | 0 / 4 |
| gtefield/valid/Check | 5.92 | 158.70 | 26.78× | 0 / 4 |
| gtfield/invalid/AllIssues | 20.82 | 309.60 | 14.87× | 1 / 8 |
| gtfield/invalid/Check | 5.92 | 270.20 | 45.60× | 0 / 8 |
| gtfield/valid/AllIssues | 6.38 | 164.90 | 25.87× | 0 / 4 |
| gtfield/valid/Check | 5.94 | 159.30 | 26.80× | 0 / 4 |
| lt/invalid/AllIssues | 45.08 | 253.20 | 5.62× | 1 / 4 |
| lt/invalid/Check | 31.09 | 217.20 | 6.99× | 0 / 4 |
| lt/valid/AllIssues | 31.36 | 127.40 | 4.06× | 0 / 1 |
| lt/valid/Check | 31.33 | 122.90 | 3.92× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 20.83 | 525.60 | 25.23× | 1 / 14 |
| ltcsfield/invalid/Check | 5.78 | 419.00 | 72.54× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.31 | 283.60 | 44.92× | 0 / 5 |
| ltcsfield/valid/Check | 5.77 | 277.00 | 48.02× | 0 / 5 |
| lte/invalid/AllIssues | 44.89 | 259.20 | 5.77× | 1 / 4 |
| lte/invalid/Check | 30.99 | 221.70 | 7.15× | 0 / 4 |
| lte/valid/AllIssues | 31.27 | 131.50 | 4.21× | 0 / 1 |
| lte/valid/Check | 31.33 | 125.80 | 4.02× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 20.82 | 529.00 | 25.41× | 1 / 14 |
| ltecsfield/invalid/Check | 5.72 | 418.40 | 73.16× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.36 | 283.90 | 44.64× | 0 / 5 |
| ltecsfield/valid/Check | 5.96 | 280.20 | 47.03× | 0 / 5 |
| ltefield/invalid/AllIssues | 20.71 | 308.70 | 14.91× | 1 / 8 |
| ltefield/invalid/Check | 5.92 | 268.40 | 45.31× | 0 / 8 |
| ltefield/valid/AllIssues | 6.36 | 163.40 | 25.68× | 0 / 4 |
| ltefield/valid/Check | 6.01 | 160.00 | 26.60× | 0 / 4 |
| ltfield/invalid/AllIssues | 20.72 | 305.80 | 14.76× | 1 / 8 |
| ltfield/invalid/Check | 5.91 | 266.70 | 45.13× | 0 / 8 |
| ltfield/valid/AllIssues | 6.32 | 164.10 | 25.98× | 0 / 4 |
| ltfield/valid/Check | 6.00 | 159.60 | 26.59× | 0 / 4 |
| necsfield/invalid/AllIssues | 20.58 | 383.30 | 18.62× | 1 / 8 |
| necsfield/invalid/Check | 5.82 | 310.00 | 53.29× | 0 / 7 |
| necsfield/valid/AllIssues | 6.29 | 283.10 | 45.00× | 0 / 5 |
| necsfield/valid/Check | 5.79 | 276.40 | 47.70× | 0 / 5 |
| nefield/invalid/AllIssues | 20.70 | 256.20 | 12.38× | 1 / 5 |
| nefield/invalid/Check | 5.80 | 220.20 | 37.98× | 0 / 5 |
| nefield/valid/AllIssues | 6.26 | 153.30 | 24.47× | 0 / 4 |
| nefield/valid/Check | 5.77 | 148.20 | 25.70× | 0 / 4 |
| required/invalid/AllIssues | 40.58 | 530.80 | 13.08× | 1 / 13 |
| required/invalid/Check | 25.84 | 430.70 | 16.67× | 0 / 11 |
| required/valid/AllIssues | 13.14 | 134.00 | 10.20× | 0 / 2 |
| required/valid/Check | 12.63 | 129.00 | 10.21× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.49× / — | 3.29× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 1.63× / 3.83× | 1.73× / 2.90× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 1.49× / 4.15× | 1.51× / 3.12× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 1.56× / 4.31× | 1.60× / 3.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 1.23× / 3.05× | 1.26× / 2.62× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 1.55× / 4.10× | 1.62× / 3.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 1.26× / 3.53× | 1.29× / 2.84× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 1.44× / 6.10× | 1.51× / 3.96× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 1.24× / 3.14× | 1.21× / 2.71× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 1.23× / 2.16× | 1.25× / 2.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 1.35× / 3.14× | 1.38× / 2.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 1.29× / 3.39× | 1.31× / 2.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 1.28× / 2.68× | 1.32× / 2.52× | Strings and non-nil string pointers. The ext module ports go-playground's code with x/text and the go-playground IANA copy. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 1.12× / 1.22× | 1.13× / 1.21× | Strings and non-nil string pointers. The ext module ports go-playground's code with x/text and the go-playground IANA copy. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 1.50× / 3.72× | 1.56× / 2.89× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 1.48× / 4.14× | 1.53× / 3.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.46× / 5.47× | 8.01× / 4.08× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 1.05× / 1.89× | 1.07× / 1.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 1.29× / 1.40× | 1.28× / 1.38× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 1.69× / 3.52× | 1.76× / 2.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 1.77× / 2.88× | 1.83× / 2.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 1.47× / 3.22× | 1.53× / 2.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 1.15× / 2.25× | 1.17× / 2.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.80× / 21.78× | 6.37× / 7.96× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 2.94× / 6.79× | 3.90× / 4.55× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.50× / 22.78× | 7.06× / 8.17× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 11.18× / 32.37× | 11.30× / 11.00× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 1.41× / 2.16× | 1.42× / 2.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 1.13× / 1.64× | 1.14× / 1.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 1.29× / 3.83× | 1.31× / 2.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 1.10× / 2.31× | 1.10× / 2.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule, checked by time.Parse. |
| datetime | datetime | Supported subset | 2 / 0 / 0 | 0 | 1.86× / 3.36× | 1.99× / 2.89× | Strings with a layout, checked by time.Parse. A tag without a layout is a generation error. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 48.33× / 73.50× | 40.67× / 10.82× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 1.19× / 5.46× | 1.23× / 3.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 1.44× / 7.63× | 1.42× / 4.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 1.58× / 25.42× | 1.64× / 8.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 0 | 1.08× / 1.51× | 1.10× / 1.45× | go-playground's check: net/mail.ParseAddress and its email regular expression. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.79× / 29.31× | 8.08× / 8.63× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.65× / 28.86× | 7.90× / 8.67× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 11.99× / 42.63× | 11.55× / 11.18× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.15× / — | 7.73× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.31× / 31.85× | 10.26× / 9.29× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 10.20× / — | 10.18× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 1.22× / 2.69× | 1.21× / 2.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 1.09× / 1.56× | 1.12× / 1.53× | Strings and non-nil string pointers. The ext module ports go-playground's code with the Keccak-256 of x/crypto. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 13.68× / 18.12× | 13.41× / 8.09× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 45.01× / 73.02× | 40.63× / 24.36× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.82× / 70.87× | 37.84× / 23.74× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 42.55× / 75.46× | 39.36× / 24.80× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 55.04× / 93.34× | 50.47× / 28.97× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 46.05× / 72.28× | 41.95× / 23.46× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 47.78× / 91.59× | 44.54× / 27.83× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.95× / 21.92× | 6.48× / 8.12× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.23× / 15.86× | 2.43× / 7.03× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.52× / 22.79× | 6.99× / 7.82× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 7.16× / 23.65× | 7.57× / 8.72× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.94× / 24.18× | 7.42× / 8.26× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 1.04× / 1.92× | 1.04× / 1.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.14× / 184.30× | 9.14× / 8.09× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 0 | 10.48× / 33.15× | 10.57× / 9.41× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 10.09× / 33.38× | 9.94× / 9.05× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 10.14× / 33.44× | 9.97× / 9.53× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hexadecimal | Supported subset | 4 / 1 / 0 | 0 | 1.43× / 2.48× | 1.46× / 2.16× | go-playground's regular expression: an optional 0x or 0X prefix and hex digits. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 1.50× / 9.60× | 1.56× / 5.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 1.22× / 1.72× | 1.25× / 1.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 1.22× / 4.02× | 1.23× / 3.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 1.19× / 1.52× | 1.21× / 1.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 1.20× / 2.62× | 1.22× / 2.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 1.15× / 2.38× | 1.16× / 2.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 1.39× / 4.08× | 1.43× / 3.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 1.54× / 1.66× | 1.59× / 1.60× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 0 | 1.18× / 1.86× | 1.19× / 1.78× | go-playground's check: a url value with the http or https scheme and a host. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 1.17× / 1.80× | 1.19× / 1.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. The ext module detects the file type with mimetype, as go-playground does. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.18× / 4.96× | 2.43× / 3.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.41× / 5.87× | 1.45× / 4.28× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.37× / 5.79× | 1.46× / 4.26× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.46× / 5.38× | 1.52× / 4.09× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 2.55× / 4.59× | 2.74× / 3.52× | go-playground's check: net.ParseIP reads an IPv4 address; mapped IPv6 passes. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.81× / 6.19× | 1.96× / 4.28× | go-playground's check: net.ParseIP reads an address that is not IPv4 or mapped IPv4. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 1.14× / 7.74× | 1.15× / 4.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 1.18× / 2.10× | 1.17× / 1.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 1.40× / 3.94× | 1.34× / 3.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.22× / 30.99× | 8.33× / 9.07× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 7.21× / 25.49× | 7.81× / 8.59× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 7.37× / 26.01× | 7.84× / 8.40× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 7.20× / 25.20× | 7.78× / 8.46× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 6.78× / 26.38× | 7.36× / 8.26× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 6.72× / 11.94× | 7.30× / 6.51× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 6.75× / 24.49× | 7.36× / 8.37× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.30× / 9.95× | 1.47× / 5.47× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 6.97× / 25.47× | 7.49× / 8.47× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 7.64× / 28.79× | 8.39× / 8.90× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 1.40× / 4.52× | 1.44× / 3.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.43× / 1.48× | 2.55× / 1.47× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 1.07× / 2.83× | 1.09× / 2.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 2.58× / 5.09× | 2.64× / 3.83× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.71× / 36.02× | 9.88× / 9.75× | Numeric equality or rune/slice/map length. Each invalid UTF-8 byte counts as one rune. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 2.28× / 3.93× | 2.36× / 3.22× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 4.61× / 10.89× | 5.07× / 5.65× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.45× / 32.21× | 8.73× / 9.35× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 0 | 10.95× / 32.83× | 10.56× / 9.25× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 10.10× / 33.23× | 9.91× / 9.62× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 10.12× / 33.19× | 9.95× / 9.53× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 1.27× / 2.50× | 1.27× / 2.32× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 1.84× / 6.85× | 1.87× / 4.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.68× / 32.08× | 9.79× / 9.10× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 15.12× / 30.60× | 9.61× / 9.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 16.00× / 30.31× | 15.93× / 10.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a type/subtype or type/* argument. The ext module detects the file type with mimetype, as go-playground does. An argument without a subtype fails generation. |
| min | min | Supported subset | 126 / 0 / 0 | 0 | 5.71× / 30.34× | 5.68× / 8.03× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.34× / 36.97× | 16.54× / 10.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 1.05× / 1.37× | 1.05× / 1.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 1.76× / 3.37× | 1.84× / 2.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.59× / 32.01× | 9.53× / 9.11× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.93× / 25.43× | 7.55× / 8.01× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.51× / 33.12× | 9.52× / 9.47× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.48× / — | 10.41× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.14× / 35.18× | 10.10× / 9.83× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.40× / 24.69× | 7.82× / 8.33× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 2.91× / 5.85× | 3.15× / 3.89× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 1.86× / 4.95× | 1.93× / 3.44× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 7.26× / 41.45× | 7.43× / 11.14× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 4.48× / — | 5.05× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 7.16× / 34.83× | 7.78× / 9.87× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.51× / 33.31× | 9.96× / 9.30× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.76× / 22.98× | 7.53× / 8.82× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 1.18× / 2.08× | 1.19× / 1.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 8.10× / 32.68× | 8.21× / 8.96× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.23× / 1.27× | 1.28× / 1.27× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 1.41× / 4.98× | 1.45× / 3.52× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 1 | 26.54× / 132.62× | 25.82× / 31.47× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Slices and maps must be non-nil; empty ones pass. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 44.59× / 73.19× | 41.42× / 25.22× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 40.55× / 70.84× | 36.80× / 23.42× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 42.53× / 72.65× | 38.91× / 24.02× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 50.19× / 103.85× | 45.02× / 31.69× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 43.67× / 67.20× | 40.24× / 22.15× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 41.36× / 67.75× | 37.99× / 22.73× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 1.17× / 2.86× | 1.20× / 2.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 1.12× / 2.92× | 1.14× / 2.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 15.99× / 30.56× | 15.88× / 10.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 14.46× / 29.49× | 14.05× / 10.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 1.14× / 2.54× | 1.15× / 2.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 14.39× / 26.61× | 13.00× / 11.21× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 14.63× / 23.30× | 14.85× / 12.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 14.67× / 22.14× | 14.83× / 13.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 38.31× / 65.58× | 35.84× / 22.30× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 1.13× / 1.54× | 1.14× / 1.48× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 1.33× / 25.45× | 1.38× / 8.63× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.27× / 30.13× | 8.73× / 8.69× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.84× / 30.38× | 8.06× / 8.85× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.63× | 1.44× / 4.12× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.46× / 5.30× | 1.50× / 4.02× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.49× | 1.42× / 3.00× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.38× / 30.53× | 14.90× / 9.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.38× / 29.77× | 15.31× / 10.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 14.44× / 29.08× | 14.89× / 10.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.03× / 1.03× | 1.01× / 1.03× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.37× / 5.72× | 1.41× / 4.11× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.45× / 5.36× | 1.51× / 4.08× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.53× | 1.43× / 3.01× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 1.22× / 2.57× | 1.23× / 2.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 3.74× / 6.32× | 3.90× / 4.68× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.85× / — | 8.21× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 3.41× / 10.97× | 3.88× / 5.60× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.41× / 3.07× | 1.45× / 2.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.34× / 2.84× | 1.37× / 2.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 1.81× / 4.47× | 1.92× / 3.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 1.33× / 1.62× | 1.36× / 1.54× | Strings and non-nil string pointers. The ext module calls go-urn, as go-playground does. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 1.28× / 1.62× | 1.30× / 1.59× | Strings and non-nil string pointers. The ext module calls go-urn, as go-playground does. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 1.22× / 3.69× | 1.24× / 3.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 1.22× / 6.26× | 1.23× / 4.21× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 1.20× / 6.21× | 1.23× / 4.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 1.23× / 6.16× | 1.26× / 4.28× | go-playground's regular expression: a lowercase version 4 UUID with the RFC variant. |
| uuid4_rfc4122 | uuid4_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 1.24× / 6.06× | 1.24× / 4.00× | go-playground's regular expression: a version 4 UUID with the RFC variant, in either case. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 1.21× / 4.26× | 1.24× / 3.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 1.19× / 4.18× | 1.22× / 3.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 1.20× / 3.75× | 1.23× / 3.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| validateFn | validateFn | Supported subset | 9 / 3 / 0 | 0 | — / 26.59× | — / 7.41× | Values of a declared named type and pointers to them. Calls a method without arguments that returns bool or error; the error text is not kept. A nil pointer fails the rule when it is first. A generated method name fails generation. |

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

The existing root tests cover **95.82%** of runtime statements. The union with the new upstream and core tests covers **96.31%** (2 additional statements out of 407). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8130.00 | 1.03× | 5 | True |
| Rules/timezone/valid/AllIssues | 7924.00 | 1.01× | 6 | True |
| Rules/btc_addr/valid/AllIssues | 1306.00 | 1.07× | 0 | False |
| Rules/btc_addr_bech32/valid/AllIssues | 943.70 | 1.28× | 2 | False |
| Rules/fqdn/valid/AllIssues | 840.30 | 1.04× | 0 | False |
| Rules/mongodb_connection_string/valid/AllIssues | 775.00 | 1.05× | 0 | False |
| Rules/bcp47_strict_language_tag/invalid/AllIssues | 733.40 | 1.21× | 2 | False |
| Rules/datauri/valid/AllIssues | 700.80 | 1.10× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeysCustomValidation/invalid/AllIssues | 450.60 | 33.71× | 13 | False |
| TestKeys/invalid/AllIssues | 400.30 | 3.87× | 16 | False |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 374.50 | 2.24× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 345.60 | 14.14× | 6 | False |
| TestStructInt32Validation/invalid/AllIssues | 289.70 | 10.69× | 4 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 283.00 | 3.76× | 11 | False |
| TestKeys/valid/AllIssues | 263.20 | 3.54× | 12 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 231.10 | 3.79× | 9 | False |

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
  --date 2026-10-28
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
