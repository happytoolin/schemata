# Upstream validator support and speed matrix

Recorded 2026-10-27. Upstream: go-playground/validator v10.30.5.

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
| any/duplicates | 190.90 | 951.70 | 4.99× | 2 / 24 |
| any/invalid | 272.10 | 2178.00 | 8.00× | 5 / 60 |
| any/nil | 30.00 | 716.20 | 23.87× | 1 / 20 |
| any/valid | 124.40 | 1369.00 | 11.00× | 0 / 31 |
| dive/invalid | 34.94 | 519.50 | 14.87× | 2 / 19 |
| dive/valid | 2.75 | 331.50 | 120.72× | 0 / 11 |
| empty | 1.78 | 33.91 | 19.08× | 0 / 0 |
| integer_bounds/high | 17.45 | 259.50 | 14.87× | 1 / 8 |
| integer_bounds/low | 19.11 | 237.10 | 12.41× | 1 / 8 |
| integer_bounds/valid | 1.81 | 99.24 | 54.86× | 0 / 1 |
| length/invalid | 18.17 | 249.40 | 13.73× | 1 / 8 |
| length/valid | 4.79 | 82.48 | 17.22× | 0 / 1 |
| multiple_rules/valid | 4.78 | 127.20 | 26.59× | 0 / 1 |
| nested/invalid | 85.53 | 681.20 | 7.96× | 3 / 21 |
| nested/nil | 19.37 | 198.80 | 10.26× | 1 / 6 |
| nested/valid | 2.23 | 300.10 | 134.39× | 0 / 8 |
| pointer_collections/elements | 64.18 | 693.10 | 10.80× | 3 / 21 |
| pointer_collections/invalid | 152.50 | 1139.00 | 7.47× | 5 / 37 |
| pointer_collections/nil | 19.93 | 211.60 | 10.62× | 1 / 6 |
| pointer_collections/valid | 25.41 | 734.10 | 28.89× | 0 / 21 |
| recursive/invalid | 398.00 | 2691.00 | 6.76× | 13 / 76 |
| recursive/valid | 81.92 | 1138.00 | 13.89× | 2 / 25 |
| required_pointers/nil | 68.58 | 508.80 | 7.42× | 2 / 16 |
| required_pointers/zero | 1.99 | 197.50 | 99.50× | 0 / 6 |
| required_slice/nil | 17.04 | 243.80 | 14.31× | 1 / 8 |
| required_slice/valid | 1.79 | 77.14 | 43.07× | 0 / 1 |
| required_values/invalid | 68.48 | 616.50 | 9.00× | 2 / 22 |
| required_values/valid | 1.99 | 150.70 | 75.88× | 0 / 3 |
| siblings/invalid | 16.92 | 313.40 | 18.52× | 1 / 11 |
| siblings/valid | 1.80 | 157.50 | 87.50× | 0 / 4 |
| slice_bounds/empty | 19.34 | 251.20 | 12.99× | 1 / 8 |
| slice_bounds/long | 17.44 | 271.60 | 15.57× | 1 / 8 |
| slice_bounds/valid | 1.80 | 103.40 | 57.51× | 0 / 1 |
| string_bounds/empty | 20.25 | 246.60 | 12.18× | 1 / 8 |
| string_bounds/long | 21.88 | 275.10 | 12.57× | 1 / 8 |
| string_bounds/valid | 4.96 | 100.20 | 20.22× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 19.04 | 371.70 | 19.52× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.85 | 217.50 | 44.86× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 5.25 | 90.58 | 17.24× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.85 | 87.51 | 18.06× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 19.10 | 369.50 | 19.35× | 1 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.84 | 215.90 | 44.62× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 5.25 | 92.90 | 17.68× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.84 | 87.12 | 17.99× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 18.86 | 12571.00 | 666.54× | 1 / 230 |
| TestAbilityToValidateNils/invalid/Check | 4.85 | 12374.00 | 2553.45× | 0 / 225 |
| TestAbilityToValidateNils/valid/AllIssues | 5.26 | 12096.00 | 2299.62× | 0 / 219 |
| TestAbilityToValidateNils/valid/Check | 4.89 | 11841.00 | 2423.45× | 0 / 219 |
| TestAnonymous/invalid/AllIssues | 19.34 | 591.10 | 30.56× | 1 / 16 |
| TestAnonymous/invalid/Check | 4.90 | 369.40 | 75.43× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.19 | 46.78 | 9.02× | 0 / 0 |
| TestAnonymous/valid/Check | 4.78 | 40.17 | 8.41× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 19.04 | 413.30 | 21.71× | 1 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.84 | 265.00 | 54.72× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.20 | 137.60 | 26.47× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.78 | 130.80 | 27.39× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 160.10 | 2378.00 | 14.85× | 6 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.09 | 1576.00 | 309.38× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 39.50 | 772.80 | 19.56× | 2 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.96 | 518.00 | 104.46× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 18.91 | 335.30 | 17.73× | 1 / 12 |
| TestBoolEqual/invalid/Check | 4.85 | 201.30 | 41.54× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.25 | 68.77 | 13.10× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.84 | 63.42 | 13.11× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 19.45 | 354.50 | 18.23× | 1 / 12 |
| TestChangeTag/invalid/Check | 5.93 | 221.20 | 37.33× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.13 | 93.13 | 15.19× | 0 / 1 |
| TestChangeTag/valid/Check | 5.93 | 88.81 | 14.98× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 26.68 | 552.70 | 20.72× | 1 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.11 | 421.70 | 59.28× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 40.44 | 415.60 | 10.28× | 1 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.28 | 281.70 | 11.60× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.42 | 153.40 | 9.95× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 17.09 | 146.00 | 8.54× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 21.40 | 404.00 | 18.88× | 1 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.76 | 268.30 | 39.71× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 6.89 | 143.30 | 20.81× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.78 | 137.70 | 20.32× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 20.88 | 402.20 | 19.26× | 1 / 14 |
| TestContainsValidation/invalid/Check | 6.76 | 262.00 | 38.75× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 6.96 | 137.70 | 19.80× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.80 | 131.70 | 19.38× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 19.58 | 577.50 | 29.49× | 1 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.31 | 436.20 | 82.09× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 5.59 | 265.50 | 47.51× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.28 | 259.00 | 49.03× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 64.10 | 1447.00 | 22.57× | 1 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.35 | 1079.00 | 201.57× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 5.99 | 699.20 | 116.79× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.46 | 695.30 | 127.34× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 86.67 | 1910.00 | 22.04× | 2 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.57 | 1406.00 | 252.65× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 6.51 | 809.50 | 124.39× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.93 | 805.60 | 135.90× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 63.55 | 1448.00 | 22.79× | 1 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.35 | 1062.00 | 198.47× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 5.99 | 694.90 | 115.93× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.52 | 694.90 | 125.84× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 86.69 | 1905.00 | 21.97× | 2 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.51 | 1416.00 | 257.03× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.22 | 807.20 | 129.86× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.65 | 803.50 | 142.31× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 19.71 | 597.80 | 30.33× | 1 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.42 | 447.20 | 82.43× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 5.57 | 269.80 | 48.40× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.17 | 264.80 | 51.23× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 73.27 | 1188.00 | 16.21× | 2 / 44 |
| TestCustomFieldName/invalid/Check | 4.89 | 705.70 | 144.43× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.19 | 64.44 | 12.42× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.78 | 59.08 | 12.37× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.40 | 105.60 | 19.55× | 0 / 1 |
| TestDurationType/valid/Check | 4.88 | 102.10 | 20.90× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 19.57 | 400.50 | 20.46× | 1 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.09 | 264.60 | 51.94× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.38 | 136.20 | 25.32× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.02 | 129.50 | 25.80× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 19.44 | 397.00 | 20.42× | 1 / 14 |
| TestEndsWithValidation/invalid/Check | 4.96 | 264.00 | 53.26× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.47 | 135.30 | 24.75× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.04 | 130.70 | 25.94× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 19.77 | 610.80 | 30.90× | 1 / 16 |
| TestExcludedIf/invalid/Check | 5.01 | 456.90 | 91.14× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.49 | 284.40 | 51.77× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.02 | 281.60 | 56.07× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 19.14 | 544.00 | 28.42× | 1 / 15 |
| TestExcludedUnless/invalid/Check | 5.00 | 398.40 | 79.76× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.45 | 249.00 | 45.68× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.92 | 243.20 | 49.46× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 152.00 | 3044.00 | 20.03× | 3 / 64 |
| TestExcludedWith/invalid/Check | 4.95 | 2819.00 | 570.07× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.18 | 2050.00 | 331.88× | 0 / 32 |
| TestExcludedWith/valid/Check | 4.97 | 2056.00 | 413.85× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 152.20 | 3851.00 | 25.30× | 3 / 76 |
| TestExcludedWithAll/invalid/Check | 4.98 | 3610.00 | 724.46× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.68 | 2465.00 | 369.01× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.13 | 2478.00 | 483.32× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 153.00 | 3101.00 | 20.27× | 3 / 67 |
| TestExcludedWithout/invalid/Check | 4.95 | 2854.00 | 577.15× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 5.97 | 1716.00 | 287.29× | 0 / 30 |
| TestExcludedWithout/valid/Check | 5.00 | 1721.00 | 344.48× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 154.00 | 4015.00 | 26.07× | 3 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.97 | 3730.00 | 749.90× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 5.99 | 1901.00 | 317.31× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.10 | 1889.00 | 370.17× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 29.33 | 422.90 | 14.42× | 1 / 14 |
| TestExcludesAllValidation/invalid/Check | 16.46 | 282.80 | 17.18× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.11 | 152.90 | 6.34× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.12 | 147.90 | 6.13× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 22.29 | 410.50 | 18.42× | 1 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.83 | 273.60 | 40.04× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 6.97 | 139.90 | 20.07× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.76 | 135.30 | 20.02× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 20.95 | 405.70 | 19.37× | 1 / 14 |
| TestExcludesValidation/invalid/Check | 6.76 | 267.80 | 39.60× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 6.93 | 137.80 | 19.89× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.76 | 130.80 | 19.35× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 19.04 | 328.10 | 17.23× | 1 / 10 |
| TestExistsValidation/invalid/Check | 4.85 | 177.00 | 36.50× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.25 | 81.85 | 15.58× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.84 | 76.63 | 15.82× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 20.98 | 463.00 | 22.07× | 1 / 15 |
| TestFieldContains/invalid/Check | 6.74 | 328.00 | 48.68× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 6.91 | 196.20 | 28.41× | 0 / 4 |
| TestFieldContains/valid/Check | 6.74 | 193.50 | 28.73× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 21.60 | 465.20 | 21.54× | 1 / 15 |
| TestFieldExcludes/invalid/Check | 6.73 | 328.80 | 48.83× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 6.93 | 196.20 | 28.31× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.73 | 190.60 | 28.33× | 0 / 4 |
| TestGtField/invalid/AllIssues | 28.19 | 520.30 | 18.46× | 1 / 16 |
| TestGtField/invalid/Check | 13.29 | 377.20 | 28.38× | 0 / 11 |
| TestGtField/valid/AllIssues | 13.94 | 237.00 | 17.00× | 0 / 4 |
| TestGtField/valid/Check | 13.27 | 231.00 | 17.41× | 0 / 4 |
| TestGteField/invalid/AllIssues | 30.17 | 547.80 | 18.16× | 1 / 16 |
| TestGteField/invalid/Check | 14.98 | 393.70 | 26.28× | 0 / 11 |
| TestGteField/valid/AllIssues | 12.71 | 240.10 | 18.89× | 0 / 4 |
| TestGteField/valid/Check | 12.10 | 226.70 | 18.74× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 82.67 | 1206.00 | 14.59× | 2 / 35 |
| TestInterfaceErrValidation/invalid/Check | 9.92 | 823.70 | 83.06× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 128.70 | 24.75× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.78 | 123.10 | 25.77× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 20.83 | 397.60 | 19.09× | 1 / 13 |
| TestIsDefault/invalid/Check | 4.86 | 259.00 | 53.33× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 5.42 | 129.50 | 23.92× | 0 / 1 |
| TestIsDefault/valid/Check | 4.87 | 125.30 | 25.74× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 19.33 | 491.90 | 25.45× | 1 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.21 | 342.20 | 65.66× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.59 | 196.60 | 35.14× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.22 | 190.90 | 36.56× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 5.79 | 490.40 | 84.67× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.68 | 489.20 | 86.11× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 19.08 | 370.40 | 19.41× | 1 / 12 |
| TestIsEqValidation/invalid/Check | 4.86 | 217.50 | 44.78× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.36 | 85.78 | 15.99× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.85 | 78.76 | 16.24× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 27.21 | 397.00 | 14.59× | 1 / 12 |
| TestIsGt/invalid/Check | 12.35 | 247.40 | 20.03× | 0 / 7 |
| TestIsGt/valid/AllIssues | 12.76 | 115.50 | 9.05× | 0 / 1 |
| TestIsGt/valid/Check | 12.38 | 109.40 | 8.84× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 31.21 | 406.20 | 13.02× | 1 / 12 |
| TestIsGte/invalid/Check | 16.66 | 259.50 | 15.58× | 0 / 7 |
| TestIsGte/valid/AllIssues | 10.90 | 112.10 | 10.28× | 0 / 1 |
| TestIsGte/valid/Check | 10.38 | 105.20 | 10.13× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 27.02 | 403.40 | 14.93× | 1 / 12 |
| TestIsLt/invalid/Check | 12.42 | 258.30 | 20.80× | 0 / 7 |
| TestIsLt/valid/AllIssues | 12.70 | 117.20 | 9.23× | 0 / 1 |
| TestIsLt/valid/Check | 12.37 | 111.20 | 8.99× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 31.06 | 413.60 | 13.32× | 1 / 12 |
| TestIsLte/invalid/Check | 16.57 | 267.70 | 16.16× | 0 / 7 |
| TestIsLte/valid/AllIssues | 10.79 | 116.50 | 10.80× | 0 / 1 |
| TestIsLte/valid/Check | 10.40 | 110.70 | 10.64× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 19.57 | 487.40 | 24.91× | 1 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.29 | 351.70 | 66.43× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 5.54 | 187.30 | 33.81× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.08 | 183.30 | 36.08× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 18.91 | 365.50 | 19.33× | 1 / 12 |
| TestIsNeValidation/invalid/Check | 4.86 | 217.30 | 44.69× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.35 | 92.54 | 17.31× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.83 | 86.37 | 17.86× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 67.16 | 598.30 | 8.91× | 2 / 15 |
| TestKeyOrs/invalid/Check | 17.06 | 546.70 | 32.05× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 28.85 | 360.10 | 12.48× | 0 / 8 |
| TestKeyOrs/valid/Check | 30.41 | 354.60 | 11.66× | 0 / 8 |
| TestKeys/invalid/AllIssues | 208.30 | 1541.00 | 7.40× | 4 / 38 |
| TestKeys/invalid/Check | 21.38 | 1425.00 | 66.65× | 0 / 37 |
| TestKeys/valid/AllIssues | 76.16 | 935.40 | 12.28× | 0 / 22 |
| TestKeys/valid/Check | 79.08 | 918.50 | 11.61× | 0 / 22 |
| TestKeysCustomValidation/invalid/AllIssues | 300.80 | 15119.00 | 50.26× | 6 / 277 |
| TestKeysCustomValidation/invalid/Check | 29.90 | 14986.00 | 501.20× | 0 / 276 |
| TestLenValidation/invalid/AllIssues | 19.04 | 368.70 | 19.36× | 1 / 12 |
| TestLenValidation/invalid/Check | 4.89 | 220.20 | 45.01× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.37 | 87.06 | 16.20× | 0 / 1 |
| TestLenValidation/valid/Check | 4.87 | 78.31 | 16.09× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.33 | 331.70 | 62.17× | 0 / 8 |
| TestLookup/valid/Check | 4.92 | 327.10 | 66.44× | 0 / 8 |
| TestLtField/invalid/AllIssues | 28.05 | 524.10 | 18.68× | 1 / 16 |
| TestLtField/invalid/Check | 8.67 | 379.00 | 43.73× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.04 | 237.60 | 16.92× | 0 / 4 |
| TestLtField/valid/Check | 13.22 | 229.20 | 17.34× | 0 / 4 |
| TestLteField/invalid/AllIssues | 30.16 | 549.80 | 18.23× | 1 / 16 |
| TestLteField/invalid/Check | 9.60 | 393.30 | 40.97× | 0 / 11 |
| TestLteField/valid/AllIssues | 12.77 | 241.20 | 18.89× | 0 / 4 |
| TestLteField/valid/Check | 12.11 | 228.00 | 18.83× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 101.40 | 903.60 | 8.91× | 2 / 21 |
| TestMapDiveValidation/invalid/Check | 31.98 | 841.80 | 26.32× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 40.04 | 834.60 | 20.84× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 35.69 | 821.00 | 23.00× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 30.79 | 299.90 | 9.74× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.03 | 296.40 | 9.25× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 76.19 | 486.00 | 6.38× | 2 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.93 | 447.30 | 15.46× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 29.83 | 317.90 | 10.66× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.13 | 309.40 | 9.94× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 6.36 | 95.60 | 15.04× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.48 | 89.20 | 11.92× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 105.70 | 750.50 | 7.10× | 2 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.14 | 698.20 | 24.81× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 54.09 | 572.30 | 10.58× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 55.96 | 569.90 | 10.18× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 63.51 | 442.00 | 6.96× | 1 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.53 | 395.00 | 14.35× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 31.88 | 280.00 | 8.78× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.78 | 276.90 | 9.00× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 76.73 | 550.70 | 7.18× | 2 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.03 | 506.00 | 18.05× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 34.20 | 332.10 | 9.71× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.00 | 320.70 | 9.16× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 26.70 | 247.90 | 9.28× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.51 | 243.50 | 8.25× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 76.87 | 458.40 | 5.96× | 2 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.81 | 414.20 | 14.89× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 31.74 | 289.60 | 9.12× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.74 | 285.90 | 9.30× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 77.32 | 498.40 | 6.45× | 2 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.15 | 449.30 | 15.41× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 79.62 | 545.30 | 6.85× | 2 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.07 | 494.40 | 15.91× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 31.46 | 357.70 | 11.37× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 32.33 | 354.20 | 10.96× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 77.08 | 774.80 | 10.05× | 2 / 18 |
| TestMapStructNamespace/invalid/Check | 29.06 | 740.10 | 25.47× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 73.76 | 502.40 | 6.81× | 2 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.54 | 454.40 | 17.12× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 94.60 | 792.60 | 8.38× | 2 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 34.92 | 748.50 | 21.43× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 74.17 | 527.70 | 7.11× | 2 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.01 | 475.80 | 16.99× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 18.99 | 376.40 | 19.82× | 1 / 12 |
| TestMaxValidation/invalid/Check | 4.85 | 226.60 | 46.71× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.35 | 98.61 | 18.42× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.85 | 95.03 | 19.58× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 20.94 | 392.10 | 18.72× | 1 / 12 |
| TestMinMaxValidation/invalid/Check | 4.88 | 247.30 | 50.71× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.47 | 114.60 | 20.94× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.87 | 113.40 | 23.31× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 18.90 | 364.80 | 19.30× | 1 / 12 |
| TestMinValidation/invalid/Check | 4.86 | 217.80 | 44.81× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.36 | 92.14 | 17.18× | 0 / 1 |
| TestMinValidation/valid/Check | 4.85 | 87.73 | 18.09× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 21.28 | 428.00 | 20.11× | 1 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.89 | 287.80 | 58.82× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 5.38 | 133.20 | 24.78× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.88 | 128.00 | 26.21× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 46.23 | 997.30 | 21.57× | 2 / 27 |
| TestNameNamespace/invalid/Check | 4.97 | 598.00 | 120.35× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.16 | 439.50 | 71.36× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.99 | 435.70 | 87.31× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 21.48 | 8607.00 | 400.70× | 1 / 160 |
| TestNestedStructValidation/invalid/Check | 5.08 | 8504.00 | 1674.68× | 0 / 155 |
| TestNestedStructValidation/valid/AllIssues | 5.49 | 3175.00 | 578.01× | 0 / 54 |
| TestNestedStructValidation/valid/Check | 4.93 | 3191.00 | 647.26× | 0 / 54 |
| TestNilStructPointerValidation/invalid/AllIssues | 18.94 | 324.80 | 17.15× | 1 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.84 | 176.10 | 36.36× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.32 | 112.50 | 21.17× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.76 | 106.50 | 22.38× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 28.26 | 693.30 | 24.53× | 1 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.85 | 337.90 | 69.64× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 5.32 | 157.80 | 29.66× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.84 | 151.10 | 31.23× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 52.14 | 370.50 | 7.11× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 52.02 | 376.60 | 7.24× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 20.92 | 441.60 | 21.11× | 1 / 14 |
| TestOmitZero/invalid/Check | 7.05 | 291.20 | 41.32× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 17.83 | 147.10 | 8.25× | 0 / 1 |
| TestOmitZero/valid/Check | 17.72 | 141.60 | 7.99× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 19.26 | 267.50 | 13.89× | 1 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.95 | 220.40 | 44.55× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.40 | 73.18 | 13.54× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.91 | 67.88 | 13.81× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 19.13 | 381.60 | 19.95× | 1 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.86 | 242.30 | 49.91× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.35 | 103.80 | 19.41× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.83 | 100.40 | 20.79× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 20.53 | 440.00 | 21.43× | 1 / 13 |
| TestOrTag/invalid/Check | 6.73 | 308.80 | 45.91× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 21.01 | 399.90 | 19.03× | 1 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.95 | 262.90 | 53.10× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.26 | 56.62 | 10.76× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.84 | 50.51 | 10.43× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 373.70 | 826.40 | 2.21× | 1 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 354.00 | 693.80 | 1.96× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 116.20 | 319.70 | 2.75× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 115.80 | 312.90 | 2.70× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 60.56 | 891.30 | 14.72× | 1 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.33 | 533.50 | 72.77× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 20.85 | 387.80 | 18.60× | 1 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.87 | 248.60 | 51.07× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.43 | 137.00 | 25.23× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.85 | 130.80 | 26.97× | 0 / 2 |
| TestRequired/invalid/AllIssues | 18.87 | 312.40 | 16.56× | 1 / 10 |
| TestRequired/invalid/Check | 4.84 | 172.90 | 35.69× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 162.90 | 2923.00 | 17.94× | 4 / 50 |
| TestRequiredIf/invalid/Check | 5.02 | 2779.00 | 553.81× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 6.75 | 2332.00 | 345.69× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.03 | 2328.00 | 386.33× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 19.35 | 641.30 | 33.14× | 1 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.12 | 492.70 | 96.21× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 22.41 | 645.70 | 28.81× | 1 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.87 | 510.90 | 104.84× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 5.41 | 385.60 | 71.30× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.85 | 383.60 | 79.06× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 22.48 | 477.60 | 21.25× | 1 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.85 | 436.80 | 90.12× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.34 | 301.30 | 56.42× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.93 | 297.70 | 60.42× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 22.46 | 611.40 | 27.22× | 1 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.85 | 472.10 | 97.28× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 5.34 | 345.50 | 64.71× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.91 | 341.00 | 69.44× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 18.99 | 340.40 | 17.93× | 1 / 11 |
| TestRequiredPtr/invalid/Check | 4.86 | 195.40 | 40.18× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.38 | 92.19 | 17.15× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.84 | 86.91 | 17.94× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 67.96 | 1556.00 | 22.90× | 2 / 31 |
| TestRequiredUnless/invalid/Check | 5.07 | 1378.00 | 271.90× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 5.85 | 959.50 | 164.10× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.09 | 959.40 | 188.45× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 165.40 | 2888.00 | 17.46× | 4 / 55 |
| TestRequiredWith/invalid/Check | 5.03 | 2715.00 | 539.76× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 90.03 | 2980.00 | 33.10× | 3 / 57 |
| TestRequiredWithAll/invalid/Check | 5.01 | 2931.00 | 585.50× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 5.94 | 1914.00 | 322.33× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.28 | 1899.00 | 359.73× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 88.31 | 1695.00 | 19.19× | 2 / 33 |
| TestRequiredWithout/invalid/Check | 5.63 | 1511.00 | 268.38× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 6.40 | 668.90 | 104.47× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.08 | 664.90 | 109.29× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 72.60 | 1792.00 | 24.68× | 2 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.84 | 1713.00 | 353.93× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 5.92 | 1123.00 | 189.57× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 4.97 | 1133.00 | 228.11× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.37 | 302.80 | 56.39× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.95 | 295.80 | 59.77× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.35 | 300.50 | 56.17× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.93 | 297.90 | 60.41× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.21 | 11949.00 | 2291.28× | 0 / 219 |
| TestSQLValueValidation/valid/Check | 4.77 | 12054.00 | 2525.46× | 0 / 219 |
| TestSkipUnless/invalid/AllIssues | 55.15 | 1654.00 | 29.99× | 2 / 30 |
| TestSkipUnless/invalid/Check | 5.11 | 1548.00 | 302.94× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.15 | 2298.00 | 373.48× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.51 | 2300.00 | 417.73× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 19.60 | 406.00 | 20.71× | 1 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.91 | 265.20 | 54.06× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.23 | 135.20 | 25.83× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.85 | 129.90 | 26.80× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 18.75 | 400.10 | 21.34× | 1 / 14 |
| TestStartsWithValidation/invalid/Check | 4.85 | 261.40 | 53.91× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.34 | 136.00 | 25.47× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.91 | 128.60 | 26.18× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 148.10 | 1970.00 | 13.30× | 3 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.86 | 1125.00 | 231.62× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 5.91 | 344.00 | 58.23× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.12 | 336.60 | 65.79× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 286.80 | 3080.00 | 10.74× | 4 / 106 |
| TestStructInt32Validation/invalid/Check | 4.85 | 1740.00 | 359.06× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 5.90 | 445.80 | 75.57× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.95 | 436.60 | 88.13× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 22.71 | 12237.00 | 538.84× | 1 / 224 |
| TestStructLevelInvalidError/invalid/Check | 4.78 | 11638.00 | 2434.22× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 58.63 | 14583.00 | 248.73× | 2 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.27 | 13242.00 | 2510.81× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.12 | 12612.00 | 1772.34× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 5.60 | 12294.00 | 2193.79× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 58.96 | 14264.00 | 241.93× | 2 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.28 | 13048.00 | 2473.55× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.13 | 12494.00 | 1752.56× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 5.60 | 13114.00 | 2342.20× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 23.95 | 12564.00 | 524.59× | 1 / 227 |
| TestStructLevelValidations/invalid/Check | 4.88 | 12095.00 | 2477.47× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.38 | 11845.00 | 1856.29× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.96 | 11782.00 | 2376.36× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 23.79 | 12209.00 | 513.20× | 1 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.86 | 11883.00 | 2447.58× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 28.45 | 695.70 | 24.45× | 1 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.87 | 336.10 | 69.03× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 5.31 | 191.90 | 36.12× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.83 | 188.40 | 38.98× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 148.30 | 2017.00 | 13.60× | 3 / 65 |
| TestStructSliceValidation/invalid/Check | 4.84 | 1146.00 | 236.87× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 5.83 | 337.00 | 57.78× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.93 | 331.20 | 67.19× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 348.60 | 4804.00 | 13.78× | 6 / 155 |
| TestStructStringValidation/invalid/Check | 5.19 | 2750.00 | 529.87× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 39.96 | 887.10 | 22.20× | 0 / 18 |
| TestStructStringValidation/valid/Check | 39.49 | 880.10 | 22.29× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 147.40 | 1893.00 | 12.84× | 3 / 65 |
| TestStructUint64Validation/invalid/Check | 4.87 | 1032.00 | 212.13× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 5.81 | 269.00 | 46.29× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.01 | 267.30 | 53.35× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 130.50 | 1040.00 | 7.97× | 2 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 50.37 | 1010.00 | 20.05× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 62.98 | 858.20 | 13.63× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 63.39 | 844.40 | 13.32× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 19.40 | 361.60 | 18.64× | 1 / 12 |
| TestTimeRequired/invalid/Check | 4.93 | 223.50 | 45.35× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 19.17 | 337.10 | 17.58× | 1 / 11 |
| TestTranslations/invalid/Check | 5.40 | 197.10 | 36.51× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.20 | 77.97 | 15.00× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.78 | 72.91 | 15.27× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 19.36 | 434.30 | 22.43× | 1 / 15 |
| TestUniqueValidation/invalid/Check | 5.28 | 307.20 | 58.18× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 5.42 | 176.30 | 32.56× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.36 | 170.80 | 31.85× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 21.76 | 386.40 | 17.76× | 1 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 7.65 | 251.20 | 32.82× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 7.52 | 140.80 | 18.72× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.40 | 137.70 | 18.61× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 19.44 | 674.20 | 34.68× | 1 / 18 |
| TestValidateFn/invalid/Check | 5.00 | 536.50 | 107.34× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 5.37 | 439.50 | 81.84× | 0 / 8 |
| TestValidateFn/valid/Check | 4.84 | 428.20 | 88.49× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 22.31 | 454.10 | 20.35× | 1 / 12 |
| TestValuerInterface/invalid/Check | 4.88 | 254.10 | 52.05× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.45 | 189.60 | 34.81× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.98 | 186.00 | 37.37× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 32.20 | 405.60 | 12.60× | 1 / 12 |
| Test_hostnameport_validator/invalid/Check | 16.26 | 270.40 | 16.63× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 30.19 | 252.40 | 8.36× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 30.53 | 243.20 | 7.97× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 19.45 | 357.00 | 18.35× | 1 / 12 |
| Test_port_validator/invalid/Check | 4.82 | 212.00 | 43.97× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 5.45 | 83.15 | 15.27× | 0 / 1 |
| Test_port_validator/valid/Check | 4.91 | 78.95 | 16.07× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 19.01 | 180.30 | 9.48× | 1 / 3 |
| eq/invalid/Check | 4.83 | 160.40 | 33.20× | 0 / 3 |
| eq/valid/AllIssues | 5.28 | 52.50 | 9.94× | 0 / 0 |
| eq/valid/Check | 4.88 | 47.92 | 9.81× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 18.97 | 178.40 | 9.40× | 1 / 3 |
| eqcsfield/invalid/Check | 4.86 | 157.40 | 32.37× | 0 / 3 |
| eqcsfield/valid/AllIssues | 5.26 | 50.46 | 9.60× | 0 / 0 |
| eqcsfield/valid/Check | 4.86 | 45.04 | 9.28× | 0 / 0 |
| eqfield/invalid/AllIssues | 19.03 | 176.90 | 9.30× | 1 / 3 |
| eqfield/invalid/Check | 4.86 | 157.40 | 32.37× | 0 / 3 |
| eqfield/valid/AllIssues | 5.28 | 50.50 | 9.57× | 0 / 0 |
| eqfield/valid/Check | 4.89 | 45.09 | 9.22× | 0 / 0 |
| gt/invalid/AllIssues | 18.92 | 179.10 | 9.47× | 1 / 3 |
| gt/invalid/Check | 4.83 | 160.80 | 33.31× | 0 / 3 |
| gt/valid/AllIssues | 5.29 | 52.82 | 9.99× | 0 / 0 |
| gt/valid/Check | 4.89 | 48.37 | 9.89× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 19.03 | 177.10 | 9.31× | 1 / 3 |
| gtcsfield/invalid/Check | 4.87 | 157.70 | 32.42× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.26 | 50.07 | 9.52× | 0 / 0 |
| gtcsfield/valid/Check | 4.86 | 44.43 | 9.15× | 0 / 0 |
| gte/invalid/AllIssues | 18.95 | 180.90 | 9.55× | 1 / 3 |
| gte/invalid/Check | 4.86 | 160.50 | 33.04× | 0 / 3 |
| gte/valid/AllIssues | 5.39 | 68.55 | 12.72× | 0 / 0 |
| gte/valid/Check | 4.85 | 65.29 | 13.45× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 18.92 | 177.10 | 9.36× | 1 / 3 |
| gtecsfield/invalid/Check | 4.84 | 156.70 | 32.39× | 0 / 3 |
| gtecsfield/valid/AllIssues | 5.29 | 50.28 | 9.50× | 0 / 0 |
| gtecsfield/valid/Check | 4.89 | 45.05 | 9.22× | 0 / 0 |
| gtefield/invalid/AllIssues | 19.09 | 177.90 | 9.32× | 1 / 3 |
| gtefield/invalid/Check | 4.87 | 157.00 | 32.26× | 0 / 3 |
| gtefield/valid/AllIssues | 5.29 | 50.37 | 9.51× | 0 / 0 |
| gtefield/valid/Check | 4.89 | 45.49 | 9.30× | 0 / 0 |
| gtfield/invalid/AllIssues | 19.82 | 178.50 | 9.01× | 1 / 3 |
| gtfield/invalid/Check | 5.12 | 158.40 | 30.95× | 0 / 3 |
| gtfield/valid/AllIssues | 5.28 | 50.68 | 9.59× | 0 / 0 |
| gtfield/valid/Check | 4.89 | 45.64 | 9.32× | 0 / 0 |
| len/invalid/AllIssues | 19.17 | 179.50 | 9.36× | 1 / 3 |
| len/invalid/Check | 4.85 | 161.40 | 33.28× | 0 / 3 |
| len/valid/AllIssues | 5.27 | 52.71 | 10.01× | 0 / 0 |
| len/valid/Check | 4.88 | 48.29 | 9.89× | 0 / 0 |
| lt/invalid/AllIssues | 19.30 | 187.70 | 9.73× | 1 / 3 |
| lt/invalid/Check | 4.84 | 167.10 | 34.52× | 0 / 3 |
| lt/valid/AllIssues | 5.27 | 60.99 | 11.57× | 0 / 0 |
| lt/valid/Check | 4.88 | 57.63 | 11.81× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 19.15 | 177.40 | 9.26× | 1 / 3 |
| ltcsfield/invalid/Check | 4.87 | 157.30 | 32.31× | 0 / 3 |
| ltcsfield/valid/AllIssues | 5.27 | 50.36 | 9.56× | 0 / 0 |
| ltcsfield/valid/Check | 4.86 | 44.77 | 9.22× | 0 / 0 |
| lte/invalid/AllIssues | 19.24 | 188.30 | 9.79× | 1 / 3 |
| lte/invalid/Check | 4.86 | 166.70 | 34.32× | 0 / 3 |
| lte/valid/AllIssues | 5.28 | 61.07 | 11.57× | 0 / 0 |
| lte/valid/Check | 4.89 | 57.09 | 11.68× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 19.03 | 177.60 | 9.33× | 1 / 3 |
| ltecsfield/invalid/Check | 4.84 | 157.10 | 32.43× | 0 / 3 |
| ltecsfield/valid/AllIssues | 5.27 | 50.44 | 9.57× | 0 / 0 |
| ltecsfield/valid/Check | 4.89 | 44.52 | 9.11× | 0 / 0 |
| ltefield/invalid/AllIssues | 19.11 | 177.50 | 9.29× | 1 / 3 |
| ltefield/invalid/Check | 4.86 | 157.30 | 32.36× | 0 / 3 |
| ltefield/valid/AllIssues | 5.28 | 50.84 | 9.63× | 0 / 0 |
| ltefield/valid/Check | 4.88 | 44.96 | 9.21× | 0 / 0 |
| ltfield/invalid/AllIssues | 19.17 | 178.50 | 9.31× | 1 / 3 |
| ltfield/invalid/Check | 4.95 | 158.10 | 31.97× | 0 / 3 |
| ltfield/valid/AllIssues | 5.27 | 51.02 | 9.68× | 0 / 0 |
| ltfield/valid/Check | 4.89 | 45.80 | 9.37× | 0 / 0 |
| max/invalid/AllIssues | 23.57 | 189.40 | 8.04× | 1 / 3 |
| max/invalid/Check | 4.83 | 169.10 | 35.00× | 0 / 3 |
| max/valid/AllIssues | 5.23 | 62.32 | 11.91× | 0 / 0 |
| max/valid/Check | 4.86 | 58.15 | 11.97× | 0 / 0 |
| min/invalid/AllIssues | 23.40 | 192.50 | 8.23× | 1 / 3 |
| min/invalid/Check | 4.82 | 171.80 | 35.64× | 0 / 3 |
| min/valid/AllIssues | 6.01 | 65.81 | 10.94× | 0 / 0 |
| min/valid/Check | 5.35 | 61.79 | 11.56× | 0 / 0 |
| ne/invalid/AllIssues | 19.04 | 178.90 | 9.40× | 1 / 3 |
| ne/invalid/Check | 4.86 | 159.40 | 32.83× | 0 / 3 |
| ne/valid/AllIssues | 5.28 | 52.99 | 10.03× | 0 / 0 |
| ne/valid/Check | 4.88 | 48.54 | 9.94× | 0 / 0 |
| necsfield/invalid/AllIssues | 19.03 | 177.70 | 9.34× | 1 / 3 |
| necsfield/invalid/Check | 4.84 | 157.90 | 32.61× | 0 / 3 |
| necsfield/valid/AllIssues | 5.29 | 50.50 | 9.55× | 0 / 0 |
| necsfield/valid/Check | 4.88 | 45.27 | 9.28× | 0 / 0 |
| nefield/invalid/AllIssues | 19.14 | 177.80 | 9.29× | 1 / 3 |
| nefield/invalid/Check | 4.86 | 157.90 | 32.50× | 0 / 3 |
| nefield/valid/AllIssues | 5.29 | 50.82 | 9.60× | 0 / 0 |
| nefield/valid/Check | 4.89 | 45.27 | 9.25× | 0 / 0 |
| omitempty/valid/AllIssues | 5.39 | 45.43 | 8.43× | 0 / 0 |
| omitempty/valid/Check | 4.86 | 39.72 | 8.17× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 19.21 | 439.40 | 22.87× | 1 / 13 |
| eqcsfield/invalid/Check | 4.98 | 324.80 | 65.23× | 0 / 10 |
| eqcsfield/valid/AllIssues | 5.28 | 203.20 | 38.47× | 0 / 4 |
| eqcsfield/valid/Check | 4.91 | 197.40 | 40.24× | 0 / 4 |
| excluded_if/invalid/AllIssues | 19.67 | 472.00 | 24.00× | 1 / 12 |
| excluded_if/invalid/Check | 5.07 | 365.60 | 72.11× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.52 | 224.40 | 40.62× | 0 / 3 |
| excluded_if/valid/Check | 4.99 | 220.40 | 44.19× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 19.31 | 455.50 | 23.59× | 1 / 12 |
| excluded_unless/invalid/Check | 4.95 | 344.80 | 69.73× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.46 | 205.50 | 37.65× | 0 / 3 |
| excluded_unless/valid/Check | 4.93 | 201.90 | 40.91× | 0 / 3 |
| excluded_with/invalid/AllIssues | 19.41 | 473.40 | 24.39× | 1 / 12 |
| excluded_with/invalid/Check | 4.89 | 367.20 | 75.15× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.49 | 220.10 | 40.11× | 0 / 3 |
| excluded_with/valid/Check | 4.94 | 215.40 | 43.61× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 19.33 | 563.40 | 29.15× | 1 / 14 |
| excluded_with_all/invalid/Check | 4.93 | 455.70 | 92.43× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.41 | 277.10 | 51.23× | 0 / 4 |
| excluded_with_all/valid/Check | 4.91 | 268.40 | 54.69× | 0 / 4 |
| excluded_without/invalid/AllIssues | 19.37 | 462.60 | 23.88× | 1 / 12 |
| excluded_without/invalid/Check | 4.89 | 348.50 | 71.33× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.40 | 226.00 | 41.84× | 0 / 3 |
| excluded_without/valid/Check | 4.85 | 222.30 | 45.84× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 19.30 | 544.10 | 28.19× | 1 / 13 |
| excluded_without_all/invalid/Check | 4.93 | 438.00 | 88.75× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.36 | 236.80 | 44.21× | 0 / 3 |
| excluded_without_all/valid/Check | 4.86 | 232.40 | 47.87× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 20.07 | 464.40 | 23.14× | 1 / 13 |
| gtcsfield/invalid/Check | 5.14 | 356.00 | 69.21× | 0 / 10 |
| gtcsfield/valid/AllIssues | 5.50 | 223.80 | 40.69× | 0 / 4 |
| gtcsfield/valid/Check | 5.05 | 219.00 | 43.34× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 19.33 | 479.10 | 24.79× | 1 / 13 |
| gtecsfield/invalid/Check | 5.01 | 354.90 | 70.77× | 0 / 10 |
| gtecsfield/valid/AllIssues | 5.48 | 230.70 | 42.11× | 0 / 4 |
| gtecsfield/valid/Check | 5.04 | 225.00 | 44.65× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 19.81 | 468.30 | 23.64× | 1 / 13 |
| ltcsfield/invalid/Check | 5.01 | 353.40 | 70.58× | 0 / 10 |
| ltcsfield/valid/AllIssues | 5.54 | 226.80 | 40.92× | 0 / 4 |
| ltcsfield/valid/Check | 5.03 | 220.60 | 43.87× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 19.11 | 480.60 | 25.15× | 1 / 13 |
| ltecsfield/invalid/Check | 5.02 | 356.30 | 70.95× | 0 / 10 |
| ltecsfield/valid/AllIssues | 5.48 | 230.80 | 42.09× | 0 / 4 |
| ltecsfield/valid/Check | 5.03 | 224.70 | 44.68× | 0 / 4 |
| necsfield/invalid/AllIssues | 19.20 | 443.70 | 23.11× | 1 / 13 |
| necsfield/invalid/Check | 4.96 | 324.60 | 65.48× | 0 / 10 |
| necsfield/valid/AllIssues | 5.35 | 204.30 | 38.17× | 0 / 4 |
| necsfield/valid/Check | 4.96 | 199.80 | 40.32× | 0 / 4 |
| omitempty/valid/AllIssues | 5.33 | 81.31 | 15.25× | 0 / 1 |
| omitempty/valid/Check | 4.83 | 74.07 | 15.34× | 0 / 1 |
| required/invalid/AllIssues | 19.82 | 421.50 | 21.27× | 1 / 12 |
| required/invalid/Check | 4.82 | 309.40 | 64.16× | 0 / 9 |
| required/valid/AllIssues | 5.56 | 177.80 | 31.98× | 0 / 3 |
| required/valid/Check | 4.97 | 174.80 | 35.17× | 0 / 3 |
| required_if/invalid/AllIssues | 19.65 | 491.10 | 24.99× | 1 / 12 |
| required_if/invalid/Check | 5.16 | 382.00 | 74.07× | 0 / 9 |
| required_if/valid/AllIssues | 5.40 | 226.10 | 41.85× | 0 / 2 |
| required_if/valid/Check | 4.88 | 218.80 | 44.81× | 0 / 2 |
| required_unless/invalid/AllIssues | 19.26 | 452.10 | 23.47× | 1 / 12 |
| required_unless/invalid/Check | 4.93 | 343.10 | 69.61× | 0 / 9 |
| required_unless/valid/AllIssues | 5.40 | 203.00 | 37.61× | 0 / 3 |
| required_unless/valid/Check | 4.90 | 194.00 | 39.60× | 0 / 3 |
| required_with/invalid/AllIssues | 19.38 | 458.70 | 23.67× | 1 / 12 |
| required_with/invalid/Check | 4.91 | 346.60 | 70.65× | 0 / 9 |
| required_with/valid/AllIssues | 5.34 | 208.80 | 39.08× | 0 / 3 |
| required_with/valid/Check | 4.83 | 205.00 | 42.47× | 0 / 3 |
| required_with_all/invalid/AllIssues | 19.16 | 615.20 | 32.11× | 1 / 15 |
| required_with_all/invalid/Check | 5.01 | 501.60 | 100.12× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.54 | 246.60 | 44.51× | 0 / 3 |
| required_with_all/valid/Check | 5.01 | 237.90 | 47.51× | 0 / 3 |
| required_without/invalid/AllIssues | 19.64 | 451.80 | 23.00× | 1 / 11 |
| required_without/invalid/Check | 5.07 | 338.40 | 66.73× | 0 / 8 |
| required_without/valid/AllIssues | 5.53 | 223.00 | 40.34× | 0 / 3 |
| required_without/valid/Check | 5.08 | 213.40 | 42.02× | 0 / 3 |
| required_without_all/invalid/AllIssues | 19.14 | 441.90 | 23.09× | 1 / 12 |
| required_without_all/invalid/Check | 4.88 | 328.10 | 67.16× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.46 | 203.30 | 37.21× | 0 / 3 |
| required_without_all/valid/Check | 4.85 | 195.50 | 40.33× | 0 / 3 |
| skip_unless/invalid/AllIssues | 19.10 | 434.90 | 22.77× | 1 / 11 |
| skip_unless/invalid/Check | 4.94 | 322.80 | 65.37× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.36 | 194.90 | 36.36× | 0 / 2 |
| skip_unless/valid/Check | 4.82 | 188.70 | 39.14× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 90.21 | 605.60 | 6.71× | 1 / 14 |
| dive/invalid/Check | 32.66 | 549.30 | 16.82× | 0 / 13 |
| dive/valid/AllIssues | 35.12 | 345.90 | 9.85× | 0 / 7 |
| dive/valid/Check | 35.71 | 342.60 | 9.59× | 0 / 7 |
| excluded_with/invalid/AllIssues | 19.25 | 331.50 | 17.22× | 1 / 8 |
| excluded_with/invalid/Check | 4.85 | 286.60 | 59.09× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.28 | 167.10 | 31.64× | 0 / 2 |
| excluded_with/valid/Check | 4.94 | 162.20 | 32.85× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 19.25 | 434.80 | 22.59× | 1 / 10 |
| excluded_with_all/invalid/Check | 4.92 | 393.10 | 79.90× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.35 | 222.00 | 41.46× | 0 / 3 |
| excluded_with_all/valid/Check | 4.95 | 221.50 | 44.79× | 0 / 3 |
| excluded_without/invalid/AllIssues | 19.20 | 319.40 | 16.64× | 1 / 8 |
| excluded_without/invalid/Check | 4.84 | 278.60 | 57.50× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.28 | 157.80 | 29.91× | 0 / 2 |
| excluded_without/valid/Check | 4.88 | 153.30 | 31.41× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 19.10 | 429.00 | 22.46× | 1 / 10 |
| excluded_without_all/invalid/Check | 4.93 | 380.40 | 77.08× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.28 | 173.00 | 32.78× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 168.40 | 34.41× | 0 / 2 |
| gt/invalid/AllIssues | 66.13 | 554.00 | 8.38× | 1 / 12 |
| gt/invalid/Check | 18.02 | 492.40 | 27.33× | 0 / 11 |
| gt/valid/AllIssues | 13.61 | 164.40 | 12.08× | 0 / 2 |
| gt/valid/Check | 13.36 | 154.90 | 11.59× | 0 / 2 |
| gte/invalid/AllIssues | 18.96 | 196.70 | 10.37× | 1 / 4 |
| gte/invalid/Check | 4.88 | 151.70 | 31.07× | 0 / 3 |
| gte/valid/AllIssues | 5.29 | 48.56 | 9.18× | 0 / 0 |
| gte/valid/Check | 4.89 | 43.86 | 8.97× | 0 / 0 |
| len/invalid/AllIssues | 49.39 | 346.80 | 7.02× | 1 / 8 |
| len/invalid/Check | 11.57 | 300.30 | 25.96× | 0 / 7 |
| len/valid/AllIssues | 5.41 | 53.54 | 9.90× | 0 / 0 |
| len/valid/Check | 4.86 | 43.60 | 8.97× | 0 / 0 |
| lt/invalid/AllIssues | 18.94 | 197.40 | 10.42× | 1 / 4 |
| lt/invalid/Check | 4.77 | 151.70 | 31.80× | 0 / 3 |
| lte/invalid/AllIssues | 18.96 | 196.40 | 10.36× | 1 / 4 |
| lte/invalid/Check | 4.89 | 150.20 | 30.70× | 0 / 3 |
| min/invalid/AllIssues | 21.53 | 200.80 | 9.33× | 1 / 4 |
| min/invalid/Check | 4.93 | 154.00 | 31.26× | 0 / 3 |
| min/valid/AllIssues | 5.37 | 49.34 | 9.20× | 0 / 0 |
| min/valid/Check | 4.96 | 44.63 | 9.00× | 0 / 0 |
| omitempty/invalid/AllIssues | 19.45 | 213.00 | 10.95× | 1 / 4 |
| omitempty/invalid/Check | 4.96 | 168.40 | 33.97× | 0 / 3 |
| omitempty/valid/AllIssues | 5.37 | 47.56 | 8.86× | 0 / 0 |
| omitempty/valid/Check | 4.85 | 42.37 | 8.73× | 0 / 0 |
| omitzero/invalid/AllIssues | 19.55 | 213.90 | 10.94× | 1 / 4 |
| omitzero/invalid/Check | 4.93 | 169.70 | 34.40× | 0 / 3 |
| omitzero/valid/AllIssues | 5.34 | 45.66 | 8.55× | 0 / 0 |
| omitzero/valid/Check | 4.99 | 40.60 | 8.14× | 0 / 0 |
| required/invalid/AllIssues | 62.24 | 517.00 | 8.31× | 1 / 12 |
| required/invalid/Check | 22.51 | 469.30 | 20.85× | 0 / 11 |
| required/valid/AllIssues | 5.38 | 43.21 | 8.03× | 0 / 0 |
| required/valid/Check | 4.86 | 38.57 | 7.93× | 0 / 0 |
| required_if/invalid/AllIssues | 19.12 | 351.10 | 18.36× | 1 / 8 |
| required_if/invalid/Check | 4.95 | 310.10 | 62.67× | 0 / 7 |
| required_if/valid/AllIssues | 5.40 | 185.50 | 34.38× | 0 / 2 |
| required_if/valid/Check | 4.85 | 181.80 | 37.48× | 0 / 2 |
| required_unless/invalid/AllIssues | 19.28 | 303.50 | 15.74× | 1 / 7 |
| required_unless/invalid/Check | 4.92 | 262.00 | 53.30× | 0 / 6 |
| required_unless/valid/AllIssues | 5.41 | 168.80 | 31.21× | 0 / 2 |
| required_unless/valid/Check | 4.91 | 164.90 | 33.58× | 0 / 2 |
| required_with/invalid/AllIssues | 18.98 | 344.60 | 18.16× | 1 / 9 |
| required_with/invalid/Check | 4.85 | 301.70 | 62.21× | 0 / 8 |
| required_with/valid/AllIssues | 5.37 | 171.00 | 31.83× | 0 / 2 |
| required_with/valid/Check | 4.88 | 167.40 | 34.32× | 0 / 2 |
| required_with_all/invalid/AllIssues | 19.09 | 346.60 | 18.16× | 1 / 9 |
| required_with_all/invalid/Check | 4.84 | 303.40 | 62.71× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.40 | 173.80 | 32.19× | 0 / 2 |
| required_with_all/valid/Check | 4.88 | 167.40 | 34.29× | 0 / 2 |
| required_without/valid/AllIssues | 5.37 | 165.60 | 30.85× | 0 / 2 |
| required_without/valid/Check | 4.84 | 161.40 | 33.35× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.36 | 185.40 | 34.62× | 0 / 2 |
| required_without_all/valid/Check | 4.83 | 183.60 | 38.05× | 0 / 2 |
| skip_unless/invalid/AllIssues | 19.12 | 344.50 | 18.02× | 1 / 9 |
| skip_unless/invalid/Check | 4.90 | 297.50 | 60.69× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.42 | 165.00 | 30.42× | 0 / 1 |
| skip_unless/valid/Check | 4.90 | 159.90 | 32.61× | 0 / 1 |
| unique/invalid/AllIssues | 79.93 | 401.70 | 5.03× | 1 / 9 |
| unique/invalid/Check | 50.60 | 355.60 | 7.03× | 0 / 8 |
| unique/valid/AllIssues | 43.14 | 248.10 | 5.75× | 0 / 4 |
| unique/valid/Check | 43.71 | 241.20 | 5.52× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 20.11 | 518.50 | 25.78× | 1 / 14 |
| eqcsfield/invalid/Check | 5.71 | 409.50 | 71.68× | 0 / 11 |
| eqcsfield/valid/AllIssues | 5.92 | 188.80 | 31.90× | 0 / 2 |
| eqcsfield/valid/Check | 5.76 | 183.30 | 31.81× | 0 / 2 |
| eqfield/invalid/AllIssues | 19.93 | 303.80 | 15.24× | 1 / 8 |
| eqfield/invalid/Check | 5.67 | 265.10 | 46.75× | 0 / 8 |
| eqfield/valid/AllIssues | 5.88 | 199.80 | 33.96× | 0 / 2 |
| eqfield/valid/Check | 5.79 | 194.40 | 33.56× | 0 / 2 |
| gt/invalid/AllIssues | 93.83 | 917.80 | 9.78× | 3 / 31 |
| gt/invalid/Check | 17.06 | 824.70 | 48.34× | 0 / 28 |
| gt/valid/AllIssues | 25.88 | 114.20 | 4.41× | 0 / 1 |
| gt/valid/Check | 25.76 | 109.60 | 4.25× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 20.15 | 523.80 | 26.00× | 1 / 14 |
| gtcsfield/invalid/Check | 5.79 | 408.80 | 70.63× | 0 / 11 |
| gtcsfield/valid/AllIssues | 5.84 | 277.10 | 47.46× | 0 / 5 |
| gtcsfield/valid/Check | 5.78 | 272.60 | 47.16× | 0 / 5 |
| gte/invalid/AllIssues | 44.81 | 264.50 | 5.90× | 1 / 4 |
| gte/invalid/Check | 30.88 | 219.40 | 7.10× | 0 / 4 |
| gte/valid/AllIssues | 31.06 | 129.50 | 4.17× | 0 / 1 |
| gte/valid/Check | 31.00 | 124.00 | 4.00× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 20.39 | 526.40 | 25.82× | 1 / 14 |
| gtecsfield/invalid/Check | 5.72 | 411.50 | 71.99× | 0 / 11 |
| gtecsfield/valid/AllIssues | 5.93 | 281.30 | 47.40× | 0 / 5 |
| gtecsfield/valid/Check | 5.95 | 276.70 | 46.50× | 0 / 5 |
| gtefield/invalid/AllIssues | 20.27 | 308.00 | 15.19× | 1 / 8 |
| gtefield/invalid/Check | 5.87 | 264.90 | 45.10× | 0 / 8 |
| gtefield/valid/AllIssues | 5.94 | 163.50 | 27.53× | 0 / 4 |
| gtefield/valid/Check | 5.88 | 158.10 | 26.91× | 0 / 4 |
| gtfield/invalid/AllIssues | 20.26 | 303.00 | 14.96× | 1 / 8 |
| gtfield/invalid/Check | 5.89 | 266.10 | 45.17× | 0 / 8 |
| gtfield/valid/AllIssues | 5.95 | 163.80 | 27.53× | 0 / 4 |
| gtfield/valid/Check | 5.88 | 159.20 | 27.07× | 0 / 4 |
| lt/invalid/AllIssues | 44.33 | 255.20 | 5.76× | 1 / 4 |
| lt/invalid/Check | 30.92 | 218.80 | 7.08× | 0 / 4 |
| lt/valid/AllIssues | 30.96 | 128.50 | 4.15× | 0 / 1 |
| lt/valid/Check | 31.01 | 121.30 | 3.91× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 20.20 | 525.80 | 26.03× | 1 / 14 |
| ltcsfield/invalid/Check | 5.75 | 416.10 | 72.33× | 0 / 11 |
| ltcsfield/valid/AllIssues | 5.86 | 278.50 | 47.51× | 0 / 5 |
| ltcsfield/valid/Check | 5.71 | 271.40 | 47.57× | 0 / 5 |
| lte/invalid/AllIssues | 44.66 | 259.90 | 5.82× | 1 / 4 |
| lte/invalid/Check | 30.83 | 219.90 | 7.13× | 0 / 4 |
| lte/valid/AllIssues | 30.89 | 130.20 | 4.21× | 0 / 1 |
| lte/valid/Check | 30.94 | 124.40 | 4.02× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 20.33 | 526.90 | 25.92× | 1 / 14 |
| ltecsfield/invalid/Check | 5.78 | 416.60 | 72.04× | 0 / 11 |
| ltecsfield/valid/AllIssues | 5.96 | 285.10 | 47.82× | 0 / 5 |
| ltecsfield/valid/Check | 5.95 | 280.80 | 47.23× | 0 / 5 |
| ltefield/invalid/AllIssues | 20.08 | 303.20 | 15.10× | 1 / 8 |
| ltefield/invalid/Check | 5.87 | 267.50 | 45.58× | 0 / 8 |
| ltefield/valid/AllIssues | 5.92 | 163.30 | 27.57× | 0 / 4 |
| ltefield/valid/Check | 5.87 | 158.90 | 27.09× | 0 / 4 |
| ltfield/invalid/AllIssues | 20.14 | 305.40 | 15.16× | 1 / 8 |
| ltfield/invalid/Check | 5.89 | 267.80 | 45.48× | 0 / 8 |
| ltfield/valid/AllIssues | 5.92 | 165.20 | 27.90× | 0 / 4 |
| ltfield/valid/Check | 5.88 | 157.90 | 26.86× | 0 / 4 |
| necsfield/invalid/AllIssues | 19.94 | 376.20 | 18.87× | 1 / 8 |
| necsfield/invalid/Check | 5.81 | 303.70 | 52.24× | 0 / 7 |
| necsfield/valid/AllIssues | 5.82 | 277.70 | 47.72× | 0 / 5 |
| necsfield/valid/Check | 5.77 | 272.80 | 47.26× | 0 / 5 |
| nefield/invalid/AllIssues | 20.00 | 254.60 | 12.73× | 1 / 5 |
| nefield/invalid/Check | 5.80 | 217.00 | 37.43× | 0 / 5 |
| nefield/valid/AllIssues | 5.79 | 152.30 | 26.29× | 0 / 4 |
| nefield/valid/Check | 5.72 | 147.60 | 25.80× | 0 / 4 |
| required/invalid/AllIssues | 40.22 | 524.50 | 13.04× | 1 / 13 |
| required/invalid/Check | 25.67 | 426.80 | 16.63× | 0 / 11 |
| required/valid/AllIssues | 12.86 | 136.30 | 10.60× | 0 / 2 |
| required/valid/Check | 12.45 | 132.20 | 10.62× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.49× / — | 3.30× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 17.89× / 39.59× | 17.28× / 10.86× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 17.85× / 36.48× | 18.77× / 10.68× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 18.33× / 39.56× | 18.14× / 10.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 6.81× / 13.15× | 6.93× / 7.21× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 19.09× / 40.52× | 18.67× / 11.23× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.51× / 15.97× | 4.64× / 7.95× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 20.98× / 36.28× | 21.05× / 10.64× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 25.33× / 39.59× | 26.31× / 9.56× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.73× / 43.44× | 17.27× / 14.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 24.39× / 45.34× | 24.49× / 12.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 26.48× / 40.06× | 27.61× / 11.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 3.77× / 7.39× | 3.84× / 5.23× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 7.84× / 13.49× | 7.88× / 10.39× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.66× / 41.07× | 15.38× / 11.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 15.15× / 42.39× | 15.53× / 10.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.49× / 5.44× | 8.10× / 4.07× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 10.72× / 18.58× | 10.53× / 10.13× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 4.93× / 6.02× | 5.02× / 5.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 4.25× / 4.71× | 4.41× / 3.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.53× / 6.21× | 4.76× / 4.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.47× / 6.44× | 3.59× / 4.70× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.46× / 8.74× | 4.53× / 6.21× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.81× / 21.88× | 6.37× / 8.12× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 2.85× / 6.66× | 3.36× / 4.52× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.42× / 23.38× | 7.10× / 8.30× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 2.55× / 5.76× | 2.67× / 4.63× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.58× / 13.48× | 9.84× / 8.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.62× / 12.44× | 6.64× / 8.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 17.05× / 33.63× | 17.65× / 11.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.04× / 36.37× | 17.47× / 14.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 0 | 0 | 1.82× / 3.37× | 1.97× / 2.92× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 49.13× / 73.18× | 41.15× / 10.69× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 21.53× / 31.13× | 21.54× / 8.19× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 15.26× / 35.73× | 15.35× / 9.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 14.96× / 30.58× | 15.79× / 8.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 14.98× / 39.63× | 15.10× / 16.96× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.70× / 28.97× | 8.15× / 8.73× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.60× / 28.85× | 8.02× / 8.72× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 12.38× / 42.11× | 12.02× / 11.41× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.53× / — | 8.12× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.19× / 31.84× | 10.27× / 9.47× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 9.91× / — | 10.04× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 12.09× / 33.51× | 12.34× / 10.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 2.02× / 3.39× | 2.03× / 3.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 3.61× / 6.81× | 4.14× / 4.97× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 44.19× / 72.11× | 40.62× / 24.00× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 40.91× / 69.73× | 37.65× / 23.59× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 43.61× / 75.15× | 40.11× / 24.39× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 54.69× / 92.43× | 51.23× / 29.15× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 45.84× / 71.33× | 41.84× / 23.88× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 47.87× / 88.75× | 44.21× / 28.19× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.93× / 21.69× | 6.46× / 8.16× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.22× / 15.61× | 2.41× / 7.31× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.38× / 22.50× | 6.89× / 8.02× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 6.94× / 23.43× | 7.45× / 8.81× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.65× / 23.30× | 7.30× / 8.35× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.30× / 24.64× | 22.49× / 12.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.18× / 178.11× | 9.11× / 10.19× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 1 | 10.72× / 33.79× | 10.32× / 10.08× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 9.92× / 33.15× | 9.88× / 9.61× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 9.49× / 33.31× | 9.36× / 9.65× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 0 | 18.38× / 37.26× | 18.69× / 12.76× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 19.29× / 32.06× | 19.92× / 10.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 11.24× / 26.59× | 11.51× / 13.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.46× / 11.96× | 6.70× / 6.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.37× / 30.19× | 10.51× / 15.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.76× / 16.95× | 3.81× / 9.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.70× / 12.36× | 3.71× / 7.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 6.72× / 23.71× | 6.99× / 9.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 6.83× / 20.94× | 7.25× / 10.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.26× / 15.67× | 16.59× / 9.53× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.30× / 2.99× | 2.34× / 2.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.23× / 5.07× | 2.44× / 3.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.90× | 1.47× / 4.28× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 5.80× | 1.43× / 4.28× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.48× / 5.39× | 1.54× / 4.03× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.56× / 16.74× | 3.90× / 7.58× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.89× / 6.96× | 2.00× / 4.75× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.31× / 18.63× | 9.68× / 7.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.64× / 17.79× | 10.05× / 9.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 5.79× / 12.83× | 6.13× / 7.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.14× / 30.87× | 8.31× / 9.05× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 1.75× / 10.17× | 1.95× / 5.88× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 2.38× / 11.11× | 2.67× / 5.77× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 1.65× / 10.85× | 1.86× / 6.00× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 2.55× / 10.41× | 2.86× / 5.71× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 1.37× / 4.44× | 1.53× / 3.47× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 1.91× / 8.35× | 2.17× / 5.10× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.32× / 9.82× | 1.47× / 5.52× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 1.77× / 5.78× | 2.00× / 4.28× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 1.38× / 4.12× | 1.54× / 3.08× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 13.09× / 27.51× | 13.31× / 9.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.29× / 1.50× | 2.36× / 1.46× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.29× / 15.94× | 15.38× / 8.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.30× / 27.17× | 16.39× / 10.75× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.39× / 35.14× | 9.59× / 9.84× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 14.87× / 27.93× | 15.12× / 10.86× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.63× / 27.51× | 7.57× / 9.47× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 7.97× / 31.18× | 8.38× / 9.21× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 1 | 10.61× / 33.20× | 10.30× / 9.64× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 9.87× / 33.11× | 9.93× / 9.48× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 9.96× / 33.31× | 9.90× / 9.55× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.62× / 23.19× | 11.73× / 11.08× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 5.11× / 24.91× | 5.41× / 8.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.57× / 30.62× | 9.71× / 9.08× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 15.86× / 30.06× | 16.19× / 10.08× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.74× / 30.74× | 16.23× / 10.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.57× / 27.42× | 4.81× / 8.78× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.09× / 37.20× | 14.62× / 10.99× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 9.17× / 31.05× | 9.21× / 17.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 16.82× / 41.83× | 16.41× / 11.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.60× / 31.45× | 9.57× / 9.25× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.74× / 24.87× | 7.55× / 8.15× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.14× / 32.87× | 9.49× / 9.72× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.20× / — | 10.24× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.26× / 35.23× | 10.09× / 10.14× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.47× / 24.57× | 7.87× / 8.56× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.66× / 36.54× | 10.71× / 9.26× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 14.57× / 32.80× | 14.96× / 10.28× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 6.96× / 39.94× | 6.96× / 10.60× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.95× / — | 4.26× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.41× / 34.54× | 6.76× / 9.94× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.94× / 32.54× | 10.41× / 9.36× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.89× / 23.01× | 7.69× / 8.98× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 2.04× / 2.51× | 2.08× / 2.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 7.95× / 32.63× | 8.15× / 8.97× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.24× / 1.26× | 1.28× / 1.27× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 18.16× / 38.26× | 18.59× / 9.73× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 3 | 49.03× / 137.16× | 47.29× / 32.13× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 44.81× / 74.07× | 41.85× / 24.99× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 39.60× / 69.61× | 37.61× / 23.47× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 42.47× / 70.65× | 39.08× / 23.67× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 47.51× / 100.12× | 44.51× / 32.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 42.02× / 66.73× | 40.34× / 23.00× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 40.33× / 67.16× | 37.21× / 23.09× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.52× / 14.91× | 3.54× / 8.58× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 2.92× / 16.32× | 2.93× / 8.52× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 15.25× / 29.85× | 15.53× / 10.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.66× / 28.97× | 15.90× / 10.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 6.89× / 10.90× | 6.89× / 6.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 15.08× / 27.64× | 14.75× / 11.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 15.27× / 23.13× | 15.40× / 12.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 14.71× / 21.04× | 15.11× / 13.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 39.14× / 65.37× | 36.36× / 22.77× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 20.34× / 58.67× | 20.75× / 19.16× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 18.00× / 27.51× | 19.14× / 8.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.21× / 30.36× | 8.75× / 8.84× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.75× / 30.02× | 8.15× / 8.93× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.72× | 1.42× / 4.14× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.46× / 5.42× | 1.51× / 3.99× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.40× / 3.54× | 1.42× / 3.04× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.69× / 30.43× | 16.35× / 10.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.24× / 28.86× | 15.76× / 10.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 15.51× / 28.08× | 15.48× / 11.04× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.02× / 1.03× | 1.01× / 1.02× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.71× | 1.43× / 4.09× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.45× / 5.40× | 1.49× / 4.04× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 3.55× | 1.41× / 3.03× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.46× / 11.66× | 5.62× / 7.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 13.62× / 20.31× | 14.01× / 9.56× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.78× / — | 8.29× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.86× / 27.83× | 7.60× / 9.33× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.40× / 3.15× | 1.43× / 2.71× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.34× / 2.77× | 1.38× / 2.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.42× / 34.51× | 15.80× / 11.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.33× / 37.65× | 8.62× / 16.07× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 3.99× / 32.67× | 3.99× / 15.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 7.03× / 27.95× | 7.23× / 9.58× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.59× / 17.04× | 6.76× / 7.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.72× / 17.10× | 6.89× / 7.75× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 6.75× / 16.93× | 6.84× / 7.61× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 6.81× / 16.67× | 6.94× / 7.69× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 6.04× / 11.51× | 6.11× / 6.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.12× / 11.57× | 6.23× / 6.21× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.78× / 27.78× | 6.96× / 9.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **97.78%** of runtime statements. The union with the new upstream and core tests covers **98.47%** (10 additional statements out of 1442). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8352.00 | 1.02× | 6 | False |
| Rules/timezone/valid/AllIssues | 8146.00 | 1.01× | 7 | True |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 531.80 | 1.27× | 1 | False |
| Rules/json/invalid/AllIssues | 399.50 | 1.46× | 10 | False |
| Core/recursive/invalid/AllIssues | 398.00 | 6.76× | 13 | False |
| Rules/eth_addr_checksum/valid/AllIssues | 348.30 | 2.03× | 0 | False |
| Core/any/invalid/AllIssues | 272.10 | 8.00× | 5 | False |
| Rules/btc_addr_bech32/valid/AllIssues | 239.40 | 5.02× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 373.70 | 2.21× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 348.60 | 13.78× | 6 | False |
| TestKeysCustomValidation/invalid/AllIssues | 300.80 | 50.26× | 6 | False |
| TestStructInt32Validation/invalid/AllIssues | 286.80 | 10.74× | 4 | False |
| TestKeys/invalid/AllIssues | 208.30 | 7.40× | 4 | False |
| TestRequiredWith/invalid/AllIssues | 165.40 | 17.46× | 4 | False |
| TestRequiredIf/invalid/AllIssues | 162.90 | 17.94× | 4 | False |
| TestArrayDiveValidation/invalid/AllIssues | 160.10 | 14.85× | 6 | False |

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
  --date 2026-10-27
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
