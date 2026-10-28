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

**3839 runnable cases agree on acceptance.** 26 cases have fixed acceptance differences. 61 cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. 275 further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. Rejection checks are not runnable cases. 145 entries are not applicable, because they have no Velo form. 8 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| any/duplicates | 194.30 | 957.30 | 4.93× | 2 / 24 |
| any/invalid | 277.20 | 2192.00 | 7.91× | 5 / 60 |
| any/nil | 30.36 | 717.20 | 23.62× | 1 / 20 |
| any/valid | 127.70 | 1355.00 | 10.61× | 0 / 31 |
| dive/invalid | 34.91 | 513.10 | 14.70× | 2 / 19 |
| dive/valid | 2.80 | 327.60 | 116.92× | 0 / 11 |
| empty | 1.77 | 33.88 | 19.10× | 0 / 0 |
| integer_bounds/high | 17.52 | 260.50 | 14.87× | 1 / 8 |
| integer_bounds/low | 18.99 | 238.20 | 12.54× | 1 / 8 |
| integer_bounds/valid | 1.81 | 94.41 | 52.19× | 0 / 1 |
| length/invalid | 18.57 | 245.80 | 13.24× | 1 / 8 |
| length/valid | 5.02 | 80.94 | 16.12× | 0 / 1 |
| multiple_rules/valid | 4.81 | 125.10 | 26.01× | 0 / 1 |
| nested/invalid | 85.45 | 684.10 | 8.01× | 3 / 21 |
| nested/nil | 18.95 | 197.90 | 10.44× | 1 / 6 |
| nested/valid | 2.23 | 298.40 | 133.63× | 0 / 8 |
| pointer_collections/elements | 64.04 | 686.60 | 10.72× | 3 / 21 |
| pointer_collections/invalid | 154.90 | 1146.00 | 7.40× | 5 / 37 |
| pointer_collections/nil | 19.71 | 212.10 | 10.76× | 1 / 6 |
| pointer_collections/valid | 25.96 | 735.50 | 28.33× | 0 / 21 |
| recursive/invalid | 395.70 | 2689.00 | 6.80× | 13 / 76 |
| recursive/valid | 81.75 | 1126.00 | 13.77× | 2 / 25 |
| required_pointers/nil | 69.87 | 505.30 | 7.23× | 2 / 16 |
| required_pointers/zero | 1.99 | 192.90 | 97.13× | 0 / 6 |
| required_slice/nil | 16.86 | 240.80 | 14.28× | 1 / 8 |
| required_slice/valid | 1.80 | 78.14 | 43.34× | 0 / 1 |
| required_values/invalid | 69.84 | 616.50 | 8.83× | 2 / 22 |
| required_values/valid | 1.99 | 148.90 | 74.97× | 0 / 3 |
| siblings/invalid | 17.09 | 311.60 | 18.23× | 1 / 11 |
| siblings/valid | 1.80 | 155.90 | 86.37× | 0 / 4 |
| slice_bounds/empty | 19.11 | 249.10 | 13.04× | 1 / 8 |
| slice_bounds/long | 17.37 | 269.40 | 15.51× | 1 / 8 |
| slice_bounds/valid | 1.81 | 102.90 | 56.69× | 0 / 1 |
| string_bounds/empty | 20.41 | 246.10 | 12.06× | 1 / 8 |
| string_bounds/long | 21.90 | 276.20 | 12.61× | 1 / 8 |
| string_bounds/valid | 4.84 | 98.01 | 20.25× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 18.85 | 370.90 | 19.68× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.85 | 213.10 | 43.94× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 5.26 | 89.33 | 16.99× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.86 | 85.90 | 17.68× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 18.90 | 368.30 | 19.49× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.85 | 213.10 | 43.91× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 5.24 | 89.04 | 16.98× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.85 | 85.42 | 17.62× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 18.95 | 11754.00 | 620.26× | 1 / 230 |
| TestAbilityToValidateNils/invalid/Check | 4.86 | 11902.00 | 2448.47× | 0 / 225 |
| TestAbilityToValidateNils/valid/AllIssues | 5.26 | 11393.00 | 2166.38× | 0 / 219 |
| TestAbilityToValidateNils/valid/Check | 4.86 | 11922.00 | 2452.08× | 0 / 219 |
| TestAnonymous/invalid/AllIssues | 19.03 | 592.40 | 31.13× | 1 / 16 |
| TestAnonymous/invalid/Check | 4.90 | 371.90 | 75.94× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.21 | 46.50 | 8.92× | 0 / 0 |
| TestAnonymous/valid/Check | 4.78 | 40.07 | 8.38× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 18.95 | 418.20 | 22.07× | 1 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.85 | 263.40 | 54.30× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.21 | 134.10 | 25.71× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.78 | 131.80 | 27.60× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 160.40 | 2376.00 | 14.81× | 6 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.13 | 1576.00 | 307.45× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 40.04 | 770.60 | 19.25× | 2 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.94 | 522.50 | 105.77× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 18.89 | 336.40 | 17.81× | 1 / 12 |
| TestBoolEqual/invalid/Check | 4.86 | 201.80 | 41.52× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.26 | 68.95 | 13.10× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.86 | 63.57 | 13.09× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 19.68 | 356.00 | 18.09× | 1 / 12 |
| TestChangeTag/invalid/Check | 5.97 | 224.20 | 37.55× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.08 | 92.73 | 15.24× | 0 / 1 |
| TestChangeTag/valid/Check | 6.00 | 88.48 | 14.75× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 27.11 | 554.20 | 20.44× | 1 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.15 | 434.00 | 60.67× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 40.02 | 423.60 | 10.58× | 1 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.19 | 287.40 | 11.88× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.11 | 155.20 | 10.27× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 17.58 | 153.80 | 8.75× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 22.55 | 422.00 | 18.71× | 1 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.79 | 269.50 | 39.68× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 6.95 | 143.90 | 20.72× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.79 | 137.50 | 20.24× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 21.26 | 401.10 | 18.87× | 1 / 14 |
| TestContainsValidation/invalid/Check | 6.77 | 263.40 | 38.92× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 6.98 | 136.50 | 19.55× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.80 | 134.30 | 19.76× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 19.48 | 579.70 | 29.76× | 1 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.26 | 433.30 | 82.30× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 5.66 | 270.20 | 47.73× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.28 | 261.30 | 49.51× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 62.76 | 1446.00 | 23.04× | 1 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.36 | 1066.00 | 198.77× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.00 | 699.40 | 116.62× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.50 | 690.20 | 125.38× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 86.35 | 1881.00 | 21.78× | 2 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.54 | 1410.00 | 254.74× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 6.22 | 816.70 | 131.20× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.64 | 805.00 | 142.63× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 63.45 | 1449.00 | 22.84× | 1 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.36 | 1068.00 | 199.37× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.00 | 696.70 | 116.10× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.47 | 685.60 | 125.36× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 87.40 | 1889.00 | 21.61× | 2 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.57 | 1409.00 | 253.19× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.28 | 796.90 | 126.83× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.65 | 791.10 | 139.99× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 19.68 | 602.60 | 30.62× | 1 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.49 | 446.40 | 81.30× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 5.62 | 270.20 | 48.12× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.20 | 266.60 | 51.31× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 72.95 | 1169.00 | 16.02× | 2 / 44 |
| TestCustomFieldName/invalid/Check | 4.88 | 701.40 | 143.58× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.21 | 63.25 | 12.15× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.78 | 57.57 | 12.05× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.42 | 104.90 | 19.36× | 0 / 1 |
| TestDurationType/valid/Check | 4.89 | 101.40 | 20.72× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 19.50 | 395.80 | 20.30× | 1 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.96 | 262.80 | 52.98× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.50 | 135.30 | 24.59× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.00 | 129.60 | 25.91× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 19.60 | 397.10 | 20.26× | 1 / 14 |
| TestEndsWithValidation/invalid/Check | 4.97 | 259.80 | 52.28× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.54 | 136.20 | 24.60× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.06 | 131.30 | 25.95× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 19.57 | 606.20 | 30.98× | 1 / 16 |
| TestExcludedIf/invalid/Check | 5.04 | 452.70 | 89.89× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.54 | 287.30 | 51.82× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.99 | 283.30 | 56.78× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 19.07 | 545.80 | 28.62× | 1 / 15 |
| TestExcludedUnless/invalid/Check | 4.98 | 398.40 | 79.95× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.49 | 244.50 | 44.52× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.92 | 242.30 | 49.20× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 152.20 | 3016.00 | 19.82× | 3 / 64 |
| TestExcludedWith/invalid/Check | 4.95 | 2823.00 | 570.88× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.13 | 2018.00 | 329.36× | 0 / 32 |
| TestExcludedWith/valid/Check | 5.04 | 2053.00 | 407.75× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 152.80 | 3826.00 | 25.04× | 3 / 76 |
| TestExcludedWithAll/invalid/Check | 5.00 | 3650.00 | 730.00× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.54 | 2465.00 | 376.62× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.21 | 2459.00 | 471.98× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 152.10 | 3092.00 | 20.33× | 3 / 67 |
| TestExcludedWithout/invalid/Check | 4.95 | 2838.00 | 573.45× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.02 | 1701.00 | 282.56× | 0 / 30 |
| TestExcludedWithout/valid/Check | 4.99 | 1695.00 | 339.82× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 152.80 | 3971.00 | 25.99× | 3 / 79 |
| TestExcludedWithoutAll/invalid/Check | 5.00 | 3706.00 | 741.79× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.04 | 1867.00 | 309.31× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.04 | 1869.00 | 370.69× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 27.79 | 417.90 | 15.04× | 1 / 14 |
| TestExcludesAllValidation/invalid/Check | 16.59 | 280.60 | 16.91× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.15 | 155.50 | 6.44× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.10 | 147.80 | 6.13× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 22.14 | 410.30 | 18.53× | 1 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.75 | 270.70 | 40.07× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 6.96 | 140.70 | 20.21× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.72 | 134.30 | 19.97× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 20.88 | 402.90 | 19.30× | 1 / 14 |
| TestExcludesValidation/invalid/Check | 6.82 | 265.30 | 38.93× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 6.97 | 137.70 | 19.76× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.76 | 131.00 | 19.38× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 18.79 | 330.70 | 17.60× | 1 / 10 |
| TestExistsValidation/invalid/Check | 4.86 | 175.20 | 36.06× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.25 | 80.24 | 15.28× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.85 | 77.48 | 15.97× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 21.10 | 460.60 | 21.83× | 1 / 15 |
| TestFieldContains/invalid/Check | 6.74 | 327.80 | 48.61× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 6.93 | 195.00 | 28.14× | 0 / 4 |
| TestFieldContains/valid/Check | 6.76 | 190.20 | 28.15× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 21.51 | 460.30 | 21.40× | 1 / 15 |
| TestFieldExcludes/invalid/Check | 6.76 | 326.40 | 48.31× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 6.93 | 195.50 | 28.22× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.74 | 189.50 | 28.12× | 0 / 4 |
| TestGtField/invalid/AllIssues | 28.28 | 521.40 | 18.44× | 1 / 16 |
| TestGtField/invalid/Check | 13.43 | 376.50 | 28.03× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.27 | 236.60 | 16.58× | 0 / 4 |
| TestGtField/valid/Check | 13.44 | 226.30 | 16.84× | 0 / 4 |
| TestGteField/invalid/AllIssues | 30.74 | 547.80 | 17.82× | 1 / 16 |
| TestGteField/invalid/Check | 16.94 | 396.70 | 23.42× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.00 | 236.00 | 18.15× | 0 / 4 |
| TestGteField/valid/Check | 12.28 | 229.60 | 18.70× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 81.85 | 1210.00 | 14.78× | 2 / 35 |
| TestInterfaceErrValidation/invalid/Check | 9.91 | 818.90 | 82.65× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.21 | 127.70 | 24.51× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.78 | 123.20 | 25.78× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 20.91 | 399.50 | 19.11× | 1 / 13 |
| TestIsDefault/invalid/Check | 4.87 | 259.50 | 53.26× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 5.46 | 130.70 | 23.93× | 0 / 1 |
| TestIsDefault/valid/Check | 4.86 | 124.10 | 25.53× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 19.40 | 487.50 | 25.13× | 1 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.23 | 340.50 | 65.15× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.60 | 195.50 | 34.93× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.19 | 188.70 | 36.36× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 5.79 | 485.70 | 83.83× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.67 | 488.80 | 86.22× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 18.98 | 365.20 | 19.24× | 1 / 12 |
| TestIsEqValidation/invalid/Check | 4.89 | 217.40 | 44.46× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.38 | 86.95 | 16.15× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.86 | 80.68 | 16.62× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 27.25 | 399.00 | 14.64× | 1 / 12 |
| TestIsGt/invalid/Check | 12.54 | 245.10 | 19.55× | 0 / 7 |
| TestIsGt/valid/AllIssues | 12.83 | 116.60 | 9.09× | 0 / 1 |
| TestIsGt/valid/Check | 12.47 | 109.60 | 8.79× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 31.35 | 405.20 | 12.93× | 1 / 12 |
| TestIsGte/invalid/Check | 16.70 | 262.30 | 15.71× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.06 | 110.50 | 9.99× | 0 / 1 |
| TestIsGte/valid/Check | 10.51 | 106.50 | 10.13× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 27.29 | 405.30 | 14.85× | 1 / 12 |
| TestIsLt/invalid/Check | 12.50 | 254.00 | 20.32× | 0 / 7 |
| TestIsLt/valid/AllIssues | 12.86 | 117.80 | 9.16× | 0 / 1 |
| TestIsLt/valid/Check | 12.54 | 113.80 | 9.07× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 31.25 | 412.70 | 13.21× | 1 / 12 |
| TestIsLte/invalid/Check | 16.65 | 269.20 | 16.17× | 0 / 7 |
| TestIsLte/valid/AllIssues | 10.98 | 114.60 | 10.44× | 0 / 1 |
| TestIsLte/valid/Check | 10.54 | 108.40 | 10.28× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 19.63 | 487.30 | 24.82× | 1 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.36 | 351.50 | 65.57× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.56 | 187.00 | 33.62× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.13 | 183.10 | 35.69× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 18.89 | 365.30 | 19.34× | 1 / 12 |
| TestIsNeValidation/invalid/Check | 4.84 | 220.00 | 45.45× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.36 | 90.95 | 16.97× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.86 | 85.86 | 17.67× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 67.98 | 591.50 | 8.70× | 1 / 15 |
| TestKeyOrs/invalid/Check | 17.22 | 536.40 | 31.15× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 28.72 | 355.40 | 12.37× | 0 / 8 |
| TestKeyOrs/valid/Check | 30.94 | 349.30 | 11.29× | 0 / 8 |
| TestKeys/invalid/AllIssues | 206.30 | 1542.00 | 7.47× | 4 / 38 |
| TestKeys/invalid/Check | 21.21 | 1395.00 | 65.77× | 0 / 37 |
| TestKeys/valid/AllIssues | 75.50 | 922.90 | 12.22× | 0 / 22 |
| TestKeys/valid/Check | 79.68 | 912.30 | 11.45× | 0 / 22 |
| TestKeysCustomValidation/invalid/AllIssues | 294.90 | 14923.00 | 50.60× | 6 / 277 |
| TestKeysCustomValidation/invalid/Check | 30.53 | 15247.00 | 499.41× | 0 / 276 |
| TestLenValidation/invalid/AllIssues | 19.00 | 368.50 | 19.39× | 1 / 12 |
| TestLenValidation/invalid/Check | 4.91 | 218.00 | 44.38× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.37 | 88.01 | 16.39× | 0 / 1 |
| TestLenValidation/valid/Check | 4.88 | 80.37 | 16.47× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.38 | 326.10 | 60.61× | 0 / 8 |
| TestLookup/valid/Check | 4.91 | 322.30 | 65.65× | 0 / 8 |
| TestLtField/invalid/AllIssues | 28.01 | 519.70 | 18.55× | 1 / 16 |
| TestLtField/invalid/Check | 8.90 | 379.50 | 42.65× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.21 | 233.30 | 16.42× | 0 / 4 |
| TestLtField/valid/Check | 13.40 | 230.00 | 17.16× | 0 / 4 |
| TestLteField/invalid/AllIssues | 29.77 | 539.20 | 18.11× | 1 / 16 |
| TestLteField/invalid/Check | 9.57 | 390.60 | 40.82× | 0 / 11 |
| TestLteField/valid/AllIssues | 12.97 | 234.30 | 18.06× | 0 / 4 |
| TestLteField/valid/Check | 12.31 | 231.10 | 18.77× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 100.60 | 886.20 | 8.81× | 2 / 21 |
| TestMapDiveValidation/invalid/Check | 32.00 | 828.60 | 25.89× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 40.96 | 827.60 | 20.21× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 36.24 | 816.80 | 22.54× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 30.67 | 301.80 | 9.84× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.25 | 295.60 | 9.17× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 75.72 | 486.00 | 6.42× | 2 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.71 | 437.30 | 15.23× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 29.91 | 312.70 | 10.45× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 30.80 | 307.50 | 9.98× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 6.41 | 93.08 | 14.53× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.50 | 87.81 | 11.72× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 104.70 | 745.90 | 7.12× | 2 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.11 | 700.90 | 24.93× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 53.57 | 565.60 | 10.56× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.38 | 561.90 | 9.79× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 62.68 | 440.40 | 7.03× | 1 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.26 | 394.60 | 14.48× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 31.55 | 278.20 | 8.82× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.53 | 274.40 | 8.99× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 77.25 | 553.70 | 7.17× | 2 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.68 | 503.50 | 18.19× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 34.04 | 324.30 | 9.53× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.37 | 320.60 | 9.06× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 26.47 | 245.80 | 9.29× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.57 | 241.90 | 8.18× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 77.87 | 457.50 | 5.88× | 2 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.73 | 408.10 | 14.72× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 31.74 | 291.30 | 9.18× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.60 | 287.50 | 9.40× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 77.13 | 495.70 | 6.43× | 2 / 13 |
| TestMapStructBasicValidation/invalid/Check | 28.63 | 447.10 | 15.62× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 79.99 | 535.80 | 6.70× | 2 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.34 | 490.10 | 15.64× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 31.54 | 357.80 | 11.34× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 32.63 | 349.10 | 10.70× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 77.67 | 771.20 | 9.93× | 2 / 18 |
| TestMapStructNamespace/invalid/Check | 29.03 | 729.10 | 25.12× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 72.82 | 505.70 | 6.94× | 2 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.48 | 459.10 | 17.34× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 95.51 | 780.40 | 8.17× | 2 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 34.64 | 735.90 | 21.24× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 74.56 | 518.00 | 6.95× | 2 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.26 | 472.30 | 16.71× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 18.92 | 377.50 | 19.95× | 1 / 12 |
| TestMaxValidation/invalid/Check | 4.84 | 229.00 | 47.30× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.38 | 96.65 | 17.97× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.86 | 92.44 | 19.00× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 20.74 | 390.40 | 18.82× | 1 / 12 |
| TestMinMaxValidation/invalid/Check | 4.89 | 244.60 | 50.04× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.48 | 114.10 | 20.81× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.87 | 107.80 | 22.12× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 18.85 | 368.20 | 19.53× | 1 / 12 |
| TestMinValidation/invalid/Check | 4.86 | 219.70 | 45.22× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.37 | 92.88 | 17.31× | 0 / 1 |
| TestMinValidation/valid/Check | 4.88 | 87.84 | 18.01× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 21.05 | 424.40 | 20.16× | 1 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.90 | 291.80 | 59.55× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 5.39 | 129.70 | 24.08× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.88 | 123.20 | 25.23× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 45.41 | 989.30 | 21.79× | 2 / 27 |
| TestNameNamespace/invalid/Check | 4.97 | 586.90 | 117.97× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.18 | 431.70 | 69.88× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.95 | 428.40 | 86.53× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 21.33 | 8652.00 | 405.63× | 1 / 160 |
| TestNestedStructValidation/invalid/Check | 5.22 | 8649.00 | 1655.94× | 0 / 155 |
| TestNestedStructValidation/valid/AllIssues | 5.48 | 3095.00 | 564.37× | 0 / 54 |
| TestNestedStructValidation/valid/Check | 4.93 | 3109.00 | 630.50× | 0 / 54 |
| TestNilStructPointerValidation/invalid/AllIssues | 18.79 | 324.30 | 17.26× | 1 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.85 | 177.30 | 36.56× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.34 | 110.90 | 20.78× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.77 | 106.00 | 22.20× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 28.03 | 694.40 | 24.77× | 1 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.86 | 335.30 | 68.95× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 5.35 | 158.00 | 29.53× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.85 | 152.00 | 31.34× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 52.42 | 383.40 | 7.31× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 52.15 | 376.60 | 7.22× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 20.94 | 440.80 | 21.05× | 1 / 14 |
| TestOmitZero/invalid/Check | 7.00 | 295.10 | 42.13× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 17.92 | 148.90 | 8.31× | 0 / 1 |
| TestOmitZero/valid/Check | 17.64 | 141.80 | 8.04× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 19.24 | 264.50 | 13.75× | 1 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.95 | 218.00 | 44.08× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.43 | 72.15 | 13.30× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.91 | 67.52 | 13.75× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 19.08 | 375.10 | 19.66× | 1 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.86 | 240.60 | 49.54× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.37 | 104.70 | 19.51× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.84 | 100.10 | 20.69× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 20.59 | 438.50 | 21.30× | 1 / 13 |
| TestOrTag/invalid/Check | 6.70 | 310.50 | 46.37× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 20.97 | 401.40 | 19.14× | 1 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.96 | 258.60 | 52.08× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.28 | 55.73 | 10.56× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.85 | 50.13 | 10.34× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 374.20 | 827.40 | 2.21× | 1 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 353.30 | 692.70 | 1.96× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 117.70 | 317.90 | 2.70× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 118.60 | 313.10 | 2.64× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 59.95 | 886.10 | 14.78× | 1 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.25 | 532.80 | 73.51× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 20.56 | 384.00 | 18.68× | 1 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.87 | 248.50 | 51.06× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.45 | 131.90 | 24.22× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.87 | 129.30 | 26.56× | 0 / 2 |
| TestRequired/invalid/AllIssues | 18.64 | 313.30 | 16.81× | 1 / 10 |
| TestRequired/invalid/Check | 4.85 | 172.50 | 35.57× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 164.90 | 2879.00 | 17.46× | 4 / 50 |
| TestRequiredIf/invalid/Check | 4.99 | 2738.00 | 548.37× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 6.64 | 2324.00 | 350.00× | 0 / 31 |
| TestRequiredIf/valid/Check | 5.96 | 2353.00 | 395.06× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 19.33 | 642.00 | 33.21× | 1 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.04 | 499.90 | 99.09× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 22.38 | 640.80 | 28.63× | 1 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.88 | 512.80 | 105.10× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 5.44 | 384.80 | 70.72× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.87 | 382.90 | 78.61× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 22.24 | 471.70 | 21.21× | 1 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.88 | 431.60 | 88.52× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.84 | 303.30 | 51.93× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.91 | 295.60 | 60.23× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 22.25 | 608.70 | 27.36× | 1 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.88 | 475.60 | 97.48× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 5.35 | 340.00 | 63.50× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.90 | 335.30 | 68.43× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 18.71 | 335.60 | 17.94× | 1 / 11 |
| TestRequiredPtr/invalid/Check | 4.86 | 194.60 | 40.03× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.39 | 89.48 | 16.61× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.87 | 87.30 | 17.94× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 68.43 | 1541.00 | 22.52× | 2 / 31 |
| TestRequiredUnless/invalid/Check | 5.01 | 1372.00 | 274.07× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 5.78 | 964.70 | 166.90× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.09 | 958.30 | 188.27× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 165.00 | 2866.00 | 17.37× | 4 / 55 |
| TestRequiredWith/invalid/Check | 5.05 | 2682.00 | 530.67× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 89.97 | 2978.00 | 33.10× | 3 / 57 |
| TestRequiredWithAll/invalid/Check | 5.04 | 2863.00 | 568.39× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 5.98 | 1918.00 | 320.63× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.29 | 1899.00 | 358.78× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 86.64 | 1681.00 | 19.40× | 2 / 33 |
| TestRequiredWithout/invalid/Check | 5.64 | 1493.00 | 264.76× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.41 | 650.00 | 101.37× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.08 | 650.50 | 107.03× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 71.78 | 1775.00 | 24.73× | 2 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.86 | 1680.00 | 346.04× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 5.99 | 1113.00 | 185.81× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 5.00 | 1111.00 | 221.98× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.38 | 301.50 | 56.01× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.94 | 299.70 | 60.69× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.42 | 292.30 | 53.96× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.94 | 292.60 | 59.22× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.21 | 12105.00 | 2322.52× | 0 / 219 |
| TestSQLValueValidation/valid/Check | 4.79 | 11629.00 | 2425.74× | 0 / 219 |
| TestSkipUnless/invalid/AllIssues | 54.42 | 1673.00 | 30.74× | 2 / 30 |
| TestSkipUnless/invalid/Check | 5.02 | 1561.00 | 311.02× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.09 | 2308.00 | 379.04× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.45 | 2333.00 | 427.99× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 19.62 | 402.60 | 20.52× | 1 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.99 | 265.30 | 53.15× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.28 | 136.30 | 25.83× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.85 | 128.10 | 26.40× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 18.91 | 406.00 | 21.47× | 1 / 14 |
| TestStartsWithValidation/invalid/Check | 4.86 | 263.60 | 54.23× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.43 | 136.80 | 25.17× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.98 | 129.30 | 25.97× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 147.90 | 1958.00 | 13.24× | 3 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.87 | 1132.00 | 232.63× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.01 | 343.50 | 57.12× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.08 | 336.00 | 66.21× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 294.70 | 3121.00 | 10.59× | 4 / 106 |
| TestStructInt32Validation/invalid/Check | 4.85 | 1750.00 | 360.75× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 5.96 | 441.00 | 74.01× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.01 | 429.30 | 85.62× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 23.59 | 11728.00 | 497.16× | 1 / 224 |
| TestStructLevelInvalidError/invalid/Check | 4.79 | 11422.00 | 2383.56× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 57.83 | 13608.00 | 235.31× | 2 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.25 | 13201.00 | 2512.08× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.13 | 12814.00 | 1796.69× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 5.65 | 12597.00 | 2229.16× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 58.11 | 14574.00 | 250.80× | 2 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.31 | 14040.00 | 2644.07× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.12 | 12778.00 | 1794.92× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 5.74 | 12247.00 | 2135.48× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 23.52 | 11898.00 | 505.87× | 1 / 227 |
| TestStructLevelValidations/invalid/Check | 4.86 | 11363.00 | 2338.07× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.44 | 11621.00 | 1804.78× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.91 | 11564.00 | 2356.15× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 23.77 | 11739.00 | 493.86× | 1 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.83 | 11820.00 | 2446.19× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 28.59 | 697.70 | 24.40× | 1 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.86 | 337.30 | 69.35× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 5.36 | 190.20 | 35.49× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.86 | 186.50 | 38.37× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 147.80 | 2018.00 | 13.65× | 3 / 65 |
| TestStructSliceValidation/invalid/Check | 4.87 | 1156.00 | 237.47× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 5.93 | 340.10 | 57.30× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 5.01 | 334.70 | 66.75× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 347.60 | 4828.00 | 13.89× | 6 / 155 |
| TestStructStringValidation/invalid/Check | 5.23 | 2748.00 | 525.13× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 40.99 | 899.10 | 21.93× | 0 / 18 |
| TestStructStringValidation/valid/Check | 38.12 | 892.20 | 23.41× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 149.20 | 1890.00 | 12.67× | 3 / 65 |
| TestStructUint64Validation/invalid/Check | 4.86 | 1044.00 | 214.73× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 5.90 | 270.40 | 45.80× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.02 | 258.30 | 51.43× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 130.50 | 1045.00 | 8.01× | 2 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 51.86 | 1000.00 | 19.28× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 64.61 | 852.10 | 13.19× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 64.66 | 844.20 | 13.06× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 19.25 | 360.00 | 18.70× | 1 / 12 |
| TestTimeRequired/invalid/Check | 4.97 | 222.70 | 44.82× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 19.01 | 336.20 | 17.69× | 1 / 11 |
| TestTranslations/invalid/Check | 5.37 | 199.90 | 37.25× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.21 | 77.15 | 14.82× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.78 | 72.46 | 15.16× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 19.15 | 430.20 | 22.46× | 1 / 15 |
| TestUniqueValidation/invalid/Check | 5.43 | 303.10 | 55.82× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 5.47 | 172.60 | 31.58× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.44 | 169.20 | 31.09× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 21.61 | 383.60 | 17.75× | 1 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 7.80 | 249.70 | 32.00× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 7.38 | 143.30 | 19.43× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.26 | 136.40 | 18.79× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 19.20 | 671.40 | 34.97× | 1 / 18 |
| TestValidateFn/invalid/Check | 5.03 | 532.60 | 105.80× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 5.41 | 434.50 | 80.27× | 0 / 8 |
| TestValidateFn/valid/Check | 4.83 | 426.20 | 88.20× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 22.26 | 454.80 | 20.43× | 1 / 12 |
| TestValuerInterface/invalid/Check | 4.90 | 253.80 | 51.77× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.51 | 190.30 | 34.56× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.99 | 183.40 | 36.78× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 32.14 | 403.50 | 12.55× | 1 / 12 |
| Test_hostnameport_validator/invalid/Check | 16.10 | 267.80 | 16.63× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 30.65 | 248.10 | 8.09× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 30.89 | 242.10 | 7.84× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 20.49 | 356.30 | 17.39× | 1 / 12 |
| Test_port_validator/invalid/Check | 4.82 | 211.60 | 43.93× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 5.38 | 83.01 | 15.42× | 0 / 1 |
| Test_port_validator/valid/Check | 4.86 | 76.13 | 15.68× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 18.89 | 178.00 | 9.42× | 1 / 3 |
| eq/invalid/Check | 4.85 | 158.50 | 32.68× | 0 / 3 |
| eq/valid/AllIssues | 5.28 | 54.26 | 10.27× | 0 / 0 |
| eq/valid/Check | 4.89 | 49.22 | 10.07× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 18.84 | 177.70 | 9.43× | 1 / 3 |
| eqcsfield/invalid/Check | 4.89 | 155.20 | 31.76× | 0 / 3 |
| eqcsfield/valid/AllIssues | 5.31 | 51.03 | 9.60× | 0 / 0 |
| eqcsfield/valid/Check | 4.85 | 46.78 | 9.65× | 0 / 0 |
| eqfield/invalid/AllIssues | 18.90 | 176.90 | 9.36× | 1 / 3 |
| eqfield/invalid/Check | 4.86 | 156.20 | 32.16× | 0 / 3 |
| eqfield/valid/AllIssues | 5.32 | 51.68 | 9.72× | 0 / 0 |
| eqfield/valid/Check | 4.89 | 46.87 | 9.59× | 0 / 0 |
| gt/invalid/AllIssues | 19.19 | 180.50 | 9.41× | 1 / 3 |
| gt/invalid/Check | 4.85 | 162.20 | 33.42× | 0 / 3 |
| gt/valid/AllIssues | 5.28 | 54.15 | 10.25× | 0 / 0 |
| gt/valid/Check | 4.88 | 49.42 | 10.12× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 19.04 | 176.10 | 9.25× | 1 / 3 |
| gtcsfield/invalid/Check | 4.89 | 159.50 | 32.63× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.32 | 50.86 | 9.56× | 0 / 0 |
| gtcsfield/valid/Check | 4.87 | 46.06 | 9.47× | 0 / 0 |
| gte/invalid/AllIssues | 18.92 | 179.10 | 9.47× | 1 / 3 |
| gte/invalid/Check | 4.89 | 159.70 | 32.68× | 0 / 3 |
| gte/valid/AllIssues | 5.39 | 67.66 | 12.55× | 0 / 0 |
| gte/valid/Check | 4.85 | 63.67 | 13.12× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 19.10 | 174.80 | 9.15× | 1 / 3 |
| gtecsfield/invalid/Check | 4.84 | 156.60 | 32.33× | 0 / 3 |
| gtecsfield/valid/AllIssues | 5.32 | 50.70 | 9.52× | 0 / 0 |
| gtecsfield/valid/Check | 4.86 | 46.34 | 9.54× | 0 / 0 |
| gtefield/invalid/AllIssues | 18.83 | 174.50 | 9.27× | 1 / 3 |
| gtefield/invalid/Check | 4.89 | 155.90 | 31.91× | 0 / 3 |
| gtefield/valid/AllIssues | 5.32 | 51.09 | 9.60× | 0 / 0 |
| gtefield/valid/Check | 4.88 | 46.30 | 9.50× | 0 / 0 |
| gtfield/invalid/AllIssues | 18.92 | 177.10 | 9.36× | 1 / 3 |
| gtfield/invalid/Check | 4.86 | 157.40 | 32.41× | 0 / 3 |
| gtfield/valid/AllIssues | 5.30 | 51.44 | 9.71× | 0 / 0 |
| gtfield/valid/Check | 4.88 | 46.78 | 9.59× | 0 / 0 |
| len/invalid/AllIssues | 19.01 | 180.10 | 9.47× | 1 / 3 |
| len/invalid/Check | 4.85 | 160.90 | 33.19× | 0 / 3 |
| len/valid/AllIssues | 5.28 | 54.10 | 10.26× | 0 / 0 |
| len/valid/Check | 4.90 | 49.39 | 10.08× | 0 / 0 |
| lt/invalid/AllIssues | 19.05 | 187.50 | 9.84× | 1 / 3 |
| lt/invalid/Check | 4.83 | 167.00 | 34.56× | 0 / 3 |
| lt/valid/AllIssues | 5.28 | 62.53 | 11.83× | 0 / 0 |
| lt/valid/Check | 4.87 | 57.73 | 11.86× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 18.90 | 177.50 | 9.39× | 1 / 3 |
| ltcsfield/invalid/Check | 4.88 | 156.80 | 32.15× | 0 / 3 |
| ltcsfield/valid/AllIssues | 5.32 | 50.63 | 9.51× | 0 / 0 |
| ltcsfield/valid/Check | 4.86 | 46.21 | 9.51× | 0 / 0 |
| lte/invalid/AllIssues | 18.96 | 186.10 | 9.82× | 1 / 3 |
| lte/invalid/Check | 4.86 | 166.10 | 34.20× | 0 / 3 |
| lte/valid/AllIssues | 5.29 | 62.27 | 11.76× | 0 / 0 |
| lte/valid/Check | 4.89 | 57.40 | 11.75× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 18.96 | 175.50 | 9.26× | 1 / 3 |
| ltecsfield/invalid/Check | 4.85 | 157.50 | 32.47× | 0 / 3 |
| ltecsfield/valid/AllIssues | 5.31 | 50.72 | 9.55× | 0 / 0 |
| ltecsfield/valid/Check | 4.88 | 46.29 | 9.49× | 0 / 0 |
| ltefield/invalid/AllIssues | 19.12 | 177.50 | 9.28× | 1 / 3 |
| ltefield/invalid/Check | 4.87 | 157.80 | 32.42× | 0 / 3 |
| ltefield/valid/AllIssues | 5.33 | 50.80 | 9.53× | 0 / 0 |
| ltefield/valid/Check | 4.87 | 46.79 | 9.61× | 0 / 0 |
| ltfield/invalid/AllIssues | 18.95 | 177.50 | 9.37× | 1 / 3 |
| ltfield/invalid/Check | 4.89 | 158.10 | 32.32× | 0 / 3 |
| ltfield/valid/AllIssues | 5.35 | 51.60 | 9.65× | 0 / 0 |
| ltfield/valid/Check | 4.90 | 47.06 | 9.61× | 0 / 0 |
| max/invalid/AllIssues | 23.63 | 190.50 | 8.06× | 1 / 3 |
| max/invalid/Check | 4.82 | 169.50 | 35.20× | 0 / 3 |
| max/valid/AllIssues | 5.25 | 64.27 | 12.25× | 0 / 0 |
| max/valid/Check | 4.85 | 59.79 | 12.34× | 0 / 0 |
| min/invalid/AllIssues | 23.20 | 190.40 | 8.21× | 1 / 3 |
| min/invalid/Check | 4.82 | 173.70 | 36.04× | 0 / 3 |
| min/valid/AllIssues | 6.08 | 66.19 | 10.90× | 0 / 0 |
| min/valid/Check | 5.46 | 61.86 | 11.33× | 0 / 0 |
| ne/invalid/AllIssues | 19.04 | 177.00 | 9.30× | 1 / 3 |
| ne/invalid/Check | 4.87 | 160.00 | 32.84× | 0 / 3 |
| ne/valid/AllIssues | 5.28 | 55.28 | 10.47× | 0 / 0 |
| ne/valid/Check | 4.88 | 50.20 | 10.28× | 0 / 0 |
| necsfield/invalid/AllIssues | 18.96 | 175.90 | 9.28× | 1 / 3 |
| necsfield/invalid/Check | 4.85 | 156.20 | 32.22× | 0 / 3 |
| necsfield/valid/AllIssues | 5.33 | 50.95 | 9.56× | 0 / 0 |
| necsfield/valid/Check | 4.86 | 46.53 | 9.57× | 0 / 0 |
| nefield/invalid/AllIssues | 18.91 | 176.80 | 9.35× | 1 / 3 |
| nefield/invalid/Check | 4.88 | 156.10 | 31.95× | 0 / 3 |
| nefield/valid/AllIssues | 5.32 | 51.77 | 9.73× | 0 / 0 |
| nefield/valid/Check | 4.88 | 46.82 | 9.59× | 0 / 0 |
| omitempty/valid/AllIssues | 5.46 | 45.86 | 8.39× | 0 / 0 |
| omitempty/valid/Check | 4.92 | 39.95 | 8.12× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 18.92 | 446.40 | 23.59× | 1 / 13 |
| eqcsfield/invalid/Check | 4.97 | 324.60 | 65.29× | 0 / 10 |
| eqcsfield/valid/AllIssues | 5.34 | 201.90 | 37.79× | 0 / 4 |
| eqcsfield/valid/Check | 4.87 | 197.40 | 40.51× | 0 / 4 |
| excluded_if/invalid/AllIssues | 19.58 | 472.40 | 24.13× | 1 / 12 |
| excluded_if/invalid/Check | 5.03 | 363.80 | 72.34× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.51 | 224.70 | 40.77× | 0 / 3 |
| excluded_if/valid/Check | 4.95 | 219.80 | 44.37× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 19.18 | 458.90 | 23.93× | 1 / 12 |
| excluded_unless/invalid/Check | 4.99 | 342.80 | 68.64× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.50 | 207.60 | 37.72× | 0 / 3 |
| excluded_unless/valid/Check | 4.93 | 201.30 | 40.79× | 0 / 3 |
| excluded_with/invalid/AllIssues | 19.32 | 473.80 | 24.52× | 1 / 12 |
| excluded_with/invalid/Check | 4.88 | 361.20 | 73.99× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.63 | 215.20 | 38.21× | 0 / 3 |
| excluded_with/valid/Check | 5.04 | 211.70 | 42.00× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 19.32 | 566.80 | 29.34× | 1 / 14 |
| excluded_with_all/invalid/Check | 4.92 | 453.50 | 92.21× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.45 | 273.70 | 50.19× | 0 / 4 |
| excluded_with_all/valid/Check | 4.88 | 267.10 | 54.73× | 0 / 4 |
| excluded_without/invalid/AllIssues | 19.14 | 458.40 | 23.95× | 1 / 12 |
| excluded_without/invalid/Check | 4.88 | 346.30 | 70.93× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.39 | 226.70 | 42.04× | 0 / 3 |
| excluded_without/valid/Check | 4.85 | 222.10 | 45.76× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 19.25 | 542.80 | 28.20× | 1 / 13 |
| excluded_without_all/invalid/Check | 4.93 | 435.00 | 88.27× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.41 | 238.40 | 44.06× | 0 / 3 |
| excluded_without_all/valid/Check | 4.85 | 234.30 | 48.32× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 19.90 | 463.20 | 23.28× | 1 / 13 |
| gtcsfield/invalid/Check | 4.99 | 353.80 | 70.89× | 0 / 10 |
| gtcsfield/valid/AllIssues | 5.54 | 224.80 | 40.58× | 0 / 4 |
| gtcsfield/valid/Check | 5.03 | 221.00 | 43.97× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 19.20 | 467.80 | 24.36× | 1 / 13 |
| gtecsfield/invalid/Check | 5.03 | 350.30 | 69.67× | 0 / 10 |
| gtecsfield/valid/AllIssues | 5.51 | 226.80 | 41.13× | 0 / 4 |
| gtecsfield/valid/Check | 5.03 | 220.30 | 43.81× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 19.83 | 459.30 | 23.16× | 1 / 13 |
| ltcsfield/invalid/Check | 5.00 | 349.30 | 69.85× | 0 / 10 |
| ltcsfield/valid/AllIssues | 5.53 | 219.00 | 39.61× | 0 / 4 |
| ltcsfield/valid/Check | 5.03 | 214.70 | 42.70× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 19.26 | 469.40 | 24.37× | 1 / 13 |
| ltecsfield/invalid/Check | 5.01 | 348.60 | 69.53× | 0 / 10 |
| ltecsfield/valid/AllIssues | 5.52 | 225.60 | 40.85× | 0 / 4 |
| ltecsfield/valid/Check | 5.03 | 220.10 | 43.74× | 0 / 4 |
| necsfield/invalid/AllIssues | 19.12 | 444.20 | 23.23× | 1 / 13 |
| necsfield/invalid/Check | 4.99 | 326.30 | 65.44× | 0 / 10 |
| necsfield/valid/AllIssues | 5.36 | 203.00 | 37.84× | 0 / 4 |
| necsfield/valid/Check | 4.96 | 198.00 | 39.94× | 0 / 4 |
| omitempty/valid/AllIssues | 5.39 | 82.62 | 15.32× | 0 / 1 |
| omitempty/valid/Check | 4.84 | 75.87 | 15.69× | 0 / 1 |
| required/invalid/AllIssues | 19.41 | 424.60 | 21.88× | 1 / 12 |
| required/invalid/Check | 4.84 | 313.00 | 64.70× | 0 / 9 |
| required/valid/AllIssues | 5.59 | 180.00 | 32.22× | 0 / 3 |
| required/valid/Check | 5.09 | 171.10 | 33.64× | 0 / 3 |
| required_if/invalid/AllIssues | 19.58 | 489.90 | 25.02× | 1 / 12 |
| required_if/invalid/Check | 5.34 | 376.60 | 70.47× | 0 / 9 |
| required_if/valid/AllIssues | 5.39 | 224.40 | 41.62× | 0 / 2 |
| required_if/valid/Check | 4.84 | 218.30 | 45.06× | 0 / 2 |
| required_unless/invalid/AllIssues | 19.13 | 457.70 | 23.93× | 1 / 12 |
| required_unless/invalid/Check | 4.90 | 346.60 | 70.68× | 0 / 9 |
| required_unless/valid/AllIssues | 5.46 | 200.70 | 36.78× | 0 / 3 |
| required_unless/valid/Check | 4.91 | 193.80 | 39.50× | 0 / 3 |
| required_with/invalid/AllIssues | 19.13 | 461.30 | 24.11× | 1 / 12 |
| required_with/invalid/Check | 4.89 | 347.80 | 71.07× | 0 / 9 |
| required_with/valid/AllIssues | 5.38 | 208.10 | 38.67× | 0 / 3 |
| required_with/valid/Check | 4.83 | 204.60 | 42.37× | 0 / 3 |
| required_with_all/invalid/AllIssues | 19.29 | 614.50 | 31.86× | 1 / 15 |
| required_with_all/invalid/Check | 5.00 | 504.50 | 100.84× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.45 | 241.70 | 44.37× | 0 / 3 |
| required_with_all/valid/Check | 4.87 | 237.00 | 48.64× | 0 / 3 |
| required_without/invalid/AllIssues | 19.58 | 450.20 | 22.99× | 1 / 11 |
| required_without/invalid/Check | 5.07 | 332.50 | 65.54× | 0 / 8 |
| required_without/valid/AllIssues | 5.60 | 220.00 | 39.28× | 0 / 3 |
| required_without/valid/Check | 5.09 | 216.20 | 42.43× | 0 / 3 |
| required_without_all/invalid/AllIssues | 19.16 | 438.20 | 22.87× | 1 / 12 |
| required_without_all/invalid/Check | 4.89 | 328.60 | 67.25× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.85 | 201.00 | 34.38× | 0 / 3 |
| required_without_all/valid/Check | 5.38 | 194.90 | 36.25× | 0 / 3 |
| skip_unless/invalid/AllIssues | 19.18 | 431.80 | 22.51× | 1 / 11 |
| skip_unless/invalid/Check | 4.94 | 321.30 | 65.05× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.38 | 193.60 | 35.97× | 0 / 2 |
| skip_unless/valid/Check | 4.83 | 189.60 | 39.26× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 89.48 | 598.10 | 6.68× | 1 / 14 |
| dive/invalid/Check | 32.40 | 550.50 | 16.99× | 0 / 13 |
| dive/valid/AllIssues | 34.93 | 348.20 | 9.97× | 0 / 7 |
| dive/valid/Check | 35.35 | 339.80 | 9.61× | 0 / 7 |
| excluded_with/invalid/AllIssues | 19.11 | 326.90 | 17.11× | 1 / 8 |
| excluded_with/invalid/Check | 4.86 | 281.70 | 58.00× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.29 | 165.90 | 31.35× | 0 / 2 |
| excluded_with/valid/Check | 4.90 | 166.40 | 33.97× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 19.61 | 433.30 | 22.10× | 1 / 10 |
| excluded_with_all/invalid/Check | 4.93 | 399.10 | 80.92× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.37 | 222.40 | 41.44× | 0 / 3 |
| excluded_with_all/valid/Check | 4.96 | 219.10 | 44.20× | 0 / 3 |
| excluded_without/invalid/AllIssues | 19.20 | 318.40 | 16.58× | 1 / 8 |
| excluded_without/invalid/Check | 4.85 | 272.90 | 56.28× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.28 | 156.40 | 29.62× | 0 / 2 |
| excluded_without/valid/Check | 4.89 | 154.50 | 31.60× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 19.21 | 421.70 | 21.95× | 1 / 10 |
| excluded_without_all/invalid/Check | 4.95 | 377.60 | 76.27× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.29 | 171.70 | 32.49× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 166.80 | 34.11× | 0 / 2 |
| gt/invalid/AllIssues | 65.90 | 552.80 | 8.39× | 1 / 12 |
| gt/invalid/Check | 17.70 | 491.50 | 27.77× | 0 / 11 |
| gt/valid/AllIssues | 13.52 | 162.80 | 12.04× | 0 / 2 |
| gt/valid/Check | 13.27 | 156.00 | 11.76× | 0 / 2 |
| gte/invalid/AllIssues | 19.02 | 198.20 | 10.42× | 1 / 4 |
| gte/invalid/Check | 4.88 | 151.00 | 30.93× | 0 / 3 |
| gte/valid/AllIssues | 5.31 | 48.88 | 9.20× | 0 / 0 |
| gte/valid/Check | 4.85 | 44.40 | 9.15× | 0 / 0 |
| len/invalid/AllIssues | 49.00 | 344.90 | 7.04× | 1 / 8 |
| len/invalid/Check | 11.38 | 297.70 | 26.16× | 0 / 7 |
| len/valid/AllIssues | 5.44 | 49.47 | 9.10× | 0 / 0 |
| len/valid/Check | 4.88 | 44.93 | 9.21× | 0 / 0 |
| lt/invalid/AllIssues | 18.71 | 194.40 | 10.39× | 1 / 4 |
| lt/invalid/Check | 4.78 | 152.50 | 31.91× | 0 / 3 |
| lte/invalid/AllIssues | 18.90 | 195.40 | 10.34× | 1 / 4 |
| lte/invalid/Check | 4.88 | 151.50 | 31.03× | 0 / 3 |
| min/invalid/AllIssues | 21.56 | 204.50 | 9.49× | 1 / 4 |
| min/invalid/Check | 4.92 | 153.90 | 31.27× | 0 / 3 |
| min/valid/AllIssues | 5.38 | 49.66 | 9.22× | 0 / 0 |
| min/valid/Check | 4.96 | 45.33 | 9.14× | 0 / 0 |
| omitempty/invalid/AllIssues | 19.16 | 213.90 | 11.16× | 1 / 4 |
| omitempty/invalid/Check | 4.96 | 168.10 | 33.90× | 0 / 3 |
| omitempty/valid/AllIssues | 5.39 | 47.80 | 8.86× | 0 / 0 |
| omitempty/valid/Check | 4.89 | 42.92 | 8.78× | 0 / 0 |
| omitzero/invalid/AllIssues | 19.43 | 213.10 | 10.97× | 1 / 4 |
| omitzero/invalid/Check | 4.94 | 168.70 | 34.16× | 0 / 3 |
| omitzero/valid/AllIssues | 5.35 | 46.17 | 8.63× | 0 / 0 |
| omitzero/valid/Check | 4.98 | 41.13 | 8.26× | 0 / 0 |
| required/invalid/AllIssues | 62.83 | 518.40 | 8.25× | 1 / 12 |
| required/invalid/Check | 22.50 | 468.00 | 20.80× | 0 / 11 |
| required/valid/AllIssues | 5.36 | 43.30 | 8.07× | 0 / 0 |
| required/valid/Check | 4.87 | 38.48 | 7.90× | 0 / 0 |
| required_if/invalid/AllIssues | 19.34 | 350.60 | 18.13× | 1 / 8 |
| required_if/invalid/Check | 4.97 | 305.70 | 61.55× | 0 / 7 |
| required_if/valid/AllIssues | 5.43 | 187.40 | 34.53× | 0 / 2 |
| required_if/valid/Check | 4.86 | 182.00 | 37.42× | 0 / 2 |
| required_unless/invalid/AllIssues | 18.99 | 304.00 | 16.01× | 1 / 7 |
| required_unless/invalid/Check | 4.91 | 258.90 | 52.76× | 0 / 6 |
| required_unless/valid/AllIssues | 5.45 | 171.00 | 31.36× | 0 / 2 |
| required_unless/valid/Check | 4.87 | 167.40 | 34.40× | 0 / 2 |
| required_with/invalid/AllIssues | 19.10 | 344.90 | 18.06× | 1 / 9 |
| required_with/invalid/Check | 4.85 | 300.20 | 61.88× | 0 / 8 |
| required_with/valid/AllIssues | 5.43 | 176.40 | 32.50× | 0 / 2 |
| required_with/valid/Check | 4.89 | 167.40 | 34.25× | 0 / 2 |
| required_with_all/invalid/AllIssues | 19.13 | 345.40 | 18.06× | 1 / 9 |
| required_with_all/invalid/Check | 4.86 | 302.30 | 62.21× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.47 | 177.10 | 32.38× | 0 / 2 |
| required_with_all/valid/Check | 4.88 | 170.70 | 35.02× | 0 / 2 |
| required_without/valid/AllIssues | 5.38 | 165.90 | 30.84× | 0 / 2 |
| required_without/valid/Check | 4.85 | 160.90 | 33.19× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.37 | 183.70 | 34.20× | 0 / 2 |
| required_without_all/valid/Check | 4.83 | 177.80 | 36.80× | 0 / 2 |
| skip_unless/invalid/AllIssues | 19.00 | 341.80 | 17.99× | 1 / 9 |
| skip_unless/invalid/Check | 4.91 | 297.20 | 60.49× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.46 | 164.70 | 30.14× | 0 / 1 |
| skip_unless/valid/Check | 4.92 | 159.80 | 32.48× | 0 / 1 |
| unique/invalid/AllIssues | 80.25 | 402.20 | 5.01× | 1 / 9 |
| unique/invalid/Check | 51.76 | 352.10 | 6.80× | 0 / 8 |
| unique/valid/AllIssues | 44.11 | 244.00 | 5.53× | 0 / 4 |
| unique/valid/Check | 43.96 | 239.20 | 5.44× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 20.03 | 523.10 | 26.12× | 1 / 14 |
| eqcsfield/invalid/Check | 5.77 | 412.90 | 71.58× | 0 / 11 |
| eqcsfield/valid/AllIssues | 5.92 | 186.90 | 31.56× | 0 / 2 |
| eqcsfield/valid/Check | 5.83 | 182.70 | 31.36× | 0 / 2 |
| eqfield/invalid/AllIssues | 19.97 | 301.70 | 15.11× | 1 / 8 |
| eqfield/invalid/Check | 5.74 | 263.90 | 45.94× | 0 / 8 |
| eqfield/valid/AllIssues | 5.91 | 198.60 | 33.59× | 0 / 2 |
| eqfield/valid/Check | 5.82 | 193.00 | 33.16× | 0 / 2 |
| gt/invalid/AllIssues | 94.77 | 917.60 | 9.68× | 3 / 31 |
| gt/invalid/Check | 17.10 | 822.30 | 48.09× | 0 / 28 |
| gt/valid/AllIssues | 25.21 | 113.10 | 4.49× | 0 / 1 |
| gt/valid/Check | 24.99 | 109.40 | 4.38× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 20.06 | 519.90 | 25.92× | 1 / 14 |
| gtcsfield/invalid/Check | 5.77 | 411.50 | 71.29× | 0 / 11 |
| gtcsfield/valid/AllIssues | 5.84 | 276.10 | 47.27× | 0 / 5 |
| gtcsfield/valid/Check | 5.78 | 271.50 | 46.96× | 0 / 5 |
| gte/invalid/AllIssues | 44.54 | 258.70 | 5.81× | 1 / 4 |
| gte/invalid/Check | 30.76 | 218.70 | 7.11× | 0 / 4 |
| gte/valid/AllIssues | 31.06 | 130.20 | 4.19× | 0 / 1 |
| gte/valid/Check | 31.11 | 124.20 | 3.99× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 20.13 | 524.70 | 26.07× | 1 / 14 |
| gtecsfield/invalid/Check | 5.75 | 413.70 | 71.95× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.04 | 283.50 | 46.94× | 0 / 5 |
| gtecsfield/valid/Check | 6.00 | 275.50 | 45.90× | 0 / 5 |
| gtefield/invalid/AllIssues | 20.29 | 305.00 | 15.03× | 1 / 8 |
| gtefield/invalid/Check | 5.89 | 268.10 | 45.50× | 0 / 8 |
| gtefield/valid/AllIssues | 5.96 | 161.40 | 27.09× | 0 / 4 |
| gtefield/valid/Check | 5.88 | 158.70 | 26.99× | 0 / 4 |
| gtfield/invalid/AllIssues | 20.13 | 304.40 | 15.12× | 1 / 8 |
| gtfield/invalid/Check | 5.88 | 265.70 | 45.15× | 0 / 8 |
| gtfield/valid/AllIssues | 5.97 | 163.30 | 27.34× | 0 / 4 |
| gtfield/valid/Check | 5.91 | 158.20 | 26.76× | 0 / 4 |
| lt/invalid/AllIssues | 44.34 | 250.20 | 5.64× | 1 / 4 |
| lt/invalid/Check | 30.82 | 211.90 | 6.88× | 0 / 4 |
| lt/valid/AllIssues | 31.03 | 129.00 | 4.16× | 0 / 1 |
| lt/valid/Check | 31.03 | 119.30 | 3.84× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 20.10 | 526.80 | 26.21× | 1 / 14 |
| ltcsfield/invalid/Check | 5.73 | 413.10 | 72.06× | 0 / 11 |
| ltcsfield/valid/AllIssues | 5.86 | 277.80 | 47.40× | 0 / 5 |
| ltcsfield/valid/Check | 5.74 | 271.30 | 47.24× | 0 / 5 |
| lte/invalid/AllIssues | 44.45 | 255.80 | 5.75× | 1 / 4 |
| lte/invalid/Check | 30.85 | 217.60 | 7.05× | 0 / 4 |
| lte/valid/AllIssues | 30.98 | 130.40 | 4.21× | 0 / 1 |
| lte/valid/Check | 31.00 | 123.40 | 3.98× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 19.97 | 519.10 | 25.99× | 1 / 14 |
| ltecsfield/invalid/Check | 5.79 | 420.00 | 72.59× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.05 | 285.20 | 47.15× | 0 / 5 |
| ltecsfield/valid/Check | 6.02 | 278.10 | 46.19× | 0 / 5 |
| ltefield/invalid/AllIssues | 20.20 | 304.20 | 15.06× | 1 / 8 |
| ltefield/invalid/Check | 5.91 | 264.40 | 44.71× | 0 / 8 |
| ltefield/valid/AllIssues | 5.97 | 163.00 | 27.31× | 0 / 4 |
| ltefield/valid/Check | 5.94 | 157.60 | 26.51× | 0 / 4 |
| ltfield/invalid/AllIssues | 20.15 | 306.20 | 15.20× | 1 / 8 |
| ltfield/invalid/Check | 5.89 | 263.00 | 44.62× | 0 / 8 |
| ltfield/valid/AllIssues | 5.95 | 163.10 | 27.40× | 0 / 4 |
| ltfield/valid/Check | 5.94 | 159.00 | 26.77× | 0 / 4 |
| necsfield/invalid/AllIssues | 19.93 | 378.10 | 18.97× | 1 / 8 |
| necsfield/invalid/Check | 5.82 | 304.00 | 52.21× | 0 / 7 |
| necsfield/valid/AllIssues | 5.86 | 277.60 | 47.41× | 0 / 5 |
| necsfield/valid/Check | 5.78 | 273.50 | 47.34× | 0 / 5 |
| nefield/invalid/AllIssues | 20.11 | 257.90 | 12.82× | 1 / 5 |
| nefield/invalid/Check | 5.79 | 217.90 | 37.60× | 0 / 5 |
| nefield/valid/AllIssues | 5.78 | 151.70 | 26.26× | 0 / 4 |
| nefield/valid/Check | 5.77 | 147.10 | 25.49× | 0 / 4 |
| required/invalid/AllIssues | 40.50 | 523.20 | 12.92× | 1 / 13 |
| required/invalid/Check | 25.61 | 424.10 | 16.56× | 0 / 11 |
| required/valid/AllIssues | 13.08 | 134.40 | 10.28× | 0 / 2 |
| required/valid/Check | 12.61 | 130.60 | 10.36× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.48× / — | 3.30× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 18.00× / 38.82× | 17.28× / 10.91× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 18.88× / 36.13× | 19.85× / 10.59× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 18.99× / 38.80× | 19.07× / 10.35× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 6.69× / 12.85× | 7.04× / 7.40× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 18.92× / 39.94× | 18.58× / 11.23× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.63× / 15.20× | 4.64× / 7.89× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 20.81× / 35.75× | 21.04× / 10.61× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 26.13× / 38.53× | 26.83× / 9.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.60× / 43.13× | 16.97× / 14.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 23.61× / 44.70× | 24.02× / 12.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 26.79× / 39.21× | 27.14× / 10.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 3.87× / 7.53× | 3.96× / 5.27× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 7.85× / 13.61× | 7.93× / 10.33× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.85× / 41.33× | 15.42× / 11.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 14.96× / 41.80× | 15.54× / 10.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.49× / 5.39× | 8.03× / 4.14× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 10.60× / 17.88× | 10.82× / 10.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 4.71× / 12.83× | 4.77× / 10.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 4.16× / 4.70× | 4.40× / 3.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.49× / 6.19× | 4.83× / 4.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.56× / 6.57× | 3.60× / 4.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.46× / 8.47× | 4.58× / 6.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.84× / 21.38× | 6.37× / 8.05× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 2.86× / 6.77× | 3.94× / 4.60× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.43× / 22.70× | 6.99× / 8.34× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 11.83× / 31.25× | 12.52× / 10.87× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.52× / 13.32× | 9.84× / 8.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.42× / 12.49× | 6.60× / 8.70× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 16.85× / 32.28× | 17.31× / 10.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.28× / 35.43× | 17.42× / 13.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 0 | 0 | 1.87× / 3.35× | 2.02× / 2.89× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 48.95× / 73.46× | 41.43× / 10.67× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 21.31× / 31.14× | 21.67× / 8.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 15.22× / 35.15× | 15.30× / 9.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 14.96× / 30.39× | 15.60× / 9.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 15.53× / 39.06× | 15.90× / 16.40× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.78× / 28.95× | 8.11× / 8.82× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.72× / 28.49× | 8.00× / 8.77× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 12.54× / 42.09× | 12.03× / 11.38× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.48× / — | 8.14× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.30× / 31.68× | 10.27× / 9.24× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 10.16× / — | 10.13× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 12.44× / 33.66× | 13.01× / 10.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 2.15× / 3.60× | 2.16× / 3.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 12.65× / 18.12× | 14.68× / 8.14× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 44.37× / 72.34× | 40.77× / 24.13× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.79× / 68.64× | 37.72× / 23.93× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 42.00× / 73.99× | 38.21× / 24.52× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 54.73× / 92.21× | 50.19× / 29.34× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 45.76× / 70.93× | 42.04× / 23.95× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 48.32× / 88.27× | 44.06× / 28.20× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 6.00× / 21.65× | 6.50× / 8.16× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.23× / 15.90× | 2.44× / 7.32× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.52× / 22.23× | 7.04× / 7.96× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 7.04× / 23.69× | 7.55× / 8.85× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.91× / 23.05× | 7.38× / 8.24× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.37× / 23.85× | 22.54× / 12.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.20× / 177.73× | 9.16× / 10.18× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 1 | 10.63× / 33.92× | 11.08× / 10.01× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 10.10× / 33.02× | 9.92× / 9.49× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 10.09× / 33.13× | 9.94× / 9.58× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 0 | 18.52× / 37.66× | 19.06× / 12.74× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 19.08× / 31.42× | 19.74× / 10.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 11.25× / 26.50× | 11.56× / 13.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.56× / 12.32× | 6.65× / 6.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.31× / 30.50× | 10.55× / 15.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.71× / 16.68× | 3.79× / 9.02× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.65× / 12.09× | 3.66× / 7.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 6.88× / 23.21× | 7.12× / 9.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 7.02× / 20.96× | 7.39× / 10.68× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.76× / 15.87× | 17.03× / 9.69× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.30× / 2.97× | 2.36× / 2.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.29× / 5.04× | 2.53× / 3.83× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.90× | 1.46× / 4.32× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.91× | 1.46× / 4.22× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.49× / 5.49× | 1.53× / 4.02× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.51× / 16.62× | 3.76× / 7.55× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.98× / 6.92× | 2.08× / 4.75× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.38× / 18.98× | 9.60× / 7.49× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.58× / 17.78× | 9.93× / 9.84× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 5.89× / 12.73× | 6.00× / 7.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.16× / 30.70× | 8.24× / 9.15× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 7.25× / 24.93× | 7.87× / 8.55× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 7.36× / 26.13× | 7.93× / 8.53× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 7.19× / 25.11× | 7.75× / 8.49× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 6.95× / 25.81× | 7.49× / 8.37× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 6.73× / 11.81× | 7.37× / 6.43× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 6.74× / 24.27× | 7.36× / 8.35× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.32× / 9.97× | 1.45× / 5.52× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 7.12× / 23.93× | 7.66× / 8.33× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 7.58× / 28.43× | 8.48× / 8.98× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 13.27× / 26.85× | 13.39× / 9.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.24× / 1.49× | 2.43× / 1.48× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.15× / 15.29× | 15.49× / 8.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.12× / 26.63× | 16.45× / 10.60× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.35× / 33.72× | 9.61× / 9.73× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 14.77× / 27.51× | 14.90× / 11.04× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.89× / 27.53× | 7.63× / 9.33× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.22× / 30.85× | 8.47× / 9.13× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 1 | 10.98× / 33.08× | 11.01× / 9.64× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 10.04× / 32.74× | 9.96× / 9.47× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 10.22× / 33.12× | 9.96× / 9.71× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.46× / 22.31× | 11.68× / 10.99× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 5.07× / 24.28× | 5.30× / 8.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.63× / 30.28× | 9.66× / 9.05× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 16.02× / 28.80× | 15.66× / 10.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.33× / 30.18× | 15.29× / 10.00× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.81× / 27.33× | 4.94× / 8.68× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.67× / 36.69× | 17.18× / 10.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 8.88× / 29.92× | 8.98× / 17.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 16.90× / 41.95× | 16.46× / 11.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.68× / 31.20× | 9.55× / 9.27× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.92× / 25.02× | 7.53× / 8.04× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.41× / 32.64× | 9.44× / 9.79× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.44× / — | 10.40× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.32× / 35.22× | 10.19× / 10.12× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.46× / 24.32× | 7.89× / 8.48× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.70× / 36.53× | 10.66× / 9.30× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 14.61× / 32.61× | 15.14× / 10.23× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 7.26× / 40.02× | 7.10× / 10.83× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.78× / — | 4.19× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.55× / 34.41× | 6.68× / 10.15× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.88× / 32.26× | 10.36× / 9.47× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.95× / 23.06× | 7.62× / 8.93× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 1.99× / 2.52× | 2.00× / 2.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 7.83× / 32.37× | 7.94× / 9.12× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.25× / 1.27× | 1.28× / 1.26× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 18.28× / 38.17× | 18.64× / 9.78× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 3 | 49.96× / 136.88× | 46.43× / 30.81× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 45.06× / 70.47× | 41.62× / 25.02× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 39.50× / 70.68× | 36.78× / 23.93× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 42.37× / 71.07× | 38.67× / 24.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 48.64× / 100.84× | 44.37× / 31.86× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 42.43× / 65.54× | 39.28× / 22.99× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 36.25× / 67.25× | 34.38× / 22.87× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.49× / 14.82× | 3.52× / 8.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 2.88× / 15.98× | 2.93× / 8.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 14.84× / 29.92× | 16.07× / 10.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.40× / 28.68× | 15.18× / 10.50× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 6.62× / 10.96× | 6.81× / 6.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 14.49× / 27.40× | 13.80× / 11.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 15.35× / 22.69× | 14.93× / 12.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 15.06× / 22.04× | 14.53× / 13.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 39.26× / 65.05× | 35.97× / 22.51× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 20.29× / 58.08× | 20.51× / 19.22× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 17.94× / 26.93× | 19.00× / 9.00× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.32× / 29.57× | 8.67× / 8.88× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.80× / 29.96× | 8.08× / 9.05× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.71× | 1.41× / 4.18× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.48× / 5.41× | 1.52× / 4.04× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 3.53× | 1.43× / 3.04× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.96× / 29.80× | 16.39× / 10.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.36× / 28.59× | 15.91× / 10.46× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 15.82× / 27.90× | 15.78× / 11.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.01× / 1.04× | 1.02× / 1.03× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 5.76× | 1.45× / 4.11× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.48× / 5.34× | 1.52× / 4.03× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.51× | 1.42× / 3.05× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.49× / 11.58× | 5.66× / 7.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 13.15× / 19.33× | 13.32× / 9.24× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.79× / — | 8.21× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.75× / 27.08× | 7.50× / 9.23× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.39× / 3.03× | 1.43× / 2.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.32× / 2.74× | 1.34× / 2.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.37× / 33.77× | 15.86× / 11.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.25× / 37.01× | 8.54× / 15.82× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 3.91× / 32.50× | 3.99× / 14.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 7.06× / 27.87× | 7.22× / 9.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.71× / 16.69× | 6.87× / 7.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.73× / 16.99× | 6.91× / 7.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 6.75× / 16.83× | 6.05× / 7.61× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 6.77× / 16.66× | 6.97× / 7.61× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 5.95× / 11.74× | 6.15× / 6.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.07× / 11.49× | 6.20× / 6.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.82× / 26.27× | 6.99× / 9.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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
| RegisterAlias names a list of rules for every tag of a validator. Velo has no aliases. A VeloTag method gives the rules of each value of a named type. | 65 |
| StructPartial, StructExcept, and StructFiltered check a part of a struct. A Velo model checks all of its rules; declare a model with only the fields to check. | 50 |
| Var with an untyped nil has no type. Each Velo field has a type, and Velo checks typed nil pointers, slices, maps, and any values. | 13 |
| The custom validator reads the field name, the tag, the parent value, or the context from go-playground. A Velo func rule calls a function with only the value. | 5 |
| go-playground rejects a value that is not a struct at run time. Velo generates methods only on struct types. | 5 |
| RegisterCustomTypeFunc replaces each value of a type before the checks. Velo checks the declared value. A valuer type gives the driver.Valuer form. | 4 |
| go-playground panics on this input. | 3 |

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **97.67%** of runtime statements. The union with the new upstream and core tests covers **98.45%** (11 additional statements out of 1419). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8283.00 | 1.03× | 5 | True |
| Rules/timezone/valid/AllIssues | 8038.00 | 1.02× | 6 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 532.50 | 1.26× | 1 | False |
| Rules/json/invalid/AllIssues | 397.70 | 1.48× | 10 | False |
| Core/recursive/invalid/AllIssues | 395.70 | 6.80× | 13 | False |
| Rules/eth_addr_checksum/valid/AllIssues | 325.20 | 2.16× | 0 | False |
| Core/any/invalid/AllIssues | 277.20 | 7.91× | 5 | False |
| Rules/btc_addr_bech32/valid/AllIssues | 253.20 | 4.77× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 374.20 | 2.21× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 347.60 | 13.89× | 6 | False |
| TestKeysCustomValidation/invalid/AllIssues | 294.90 | 50.60× | 6 | False |
| TestStructInt32Validation/invalid/AllIssues | 294.70 | 10.59× | 4 | False |
| TestKeys/invalid/AllIssues | 206.30 | 7.47× | 4 | False |
| TestRequiredWith/invalid/AllIssues | 165.00 | 17.37× | 4 | False |
| TestRequiredIf/invalid/AllIssues | 164.90 | 17.46× | 4 | False |
| TestArrayDiveValidation/invalid/AllIssues | 160.40 | 14.81× | 6 | False |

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
  --history /tmp/upstream-matrix-prev-98.md \
  --removal 'Type rules instead of tag aliases' 'Velo has no tag aliases now. A VeloTag method gives the rules of a named type, so the inventory marks these cases not applicable.' \
  --current-label 'Named map keys' \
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
