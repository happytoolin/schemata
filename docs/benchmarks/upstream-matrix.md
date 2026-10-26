# Upstream validator support and speed matrix

Recorded 2026-10-26. Upstream: go-playground/validator v10.30.5.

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

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. The importer ports the custom validators of the upstream tests to func rules. go-playground aliases, custom validators that read go-playground metadata, and custom type functions other than driver.Valuer are not applicable. Partial/filtered struct APIs, untyped nil values, invalid-value errors and expected panics are not applicable. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON file that the builder writes next to this report records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| any/duplicates | 122.80 | 958.60 | 7.81× | 0 / 24 |
| any/invalid | 121.70 | 2198.00 | 18.06× | 2 / 60 |
| any/nil | 7.45 | 723.90 | 97.19× | 0 / 20 |
| any/valid | 126.40 | 1367.00 | 10.81× | 0 / 31 |
| dive/invalid | 20.60 | 513.00 | 24.90× | 1 / 19 |
| dive/valid | 2.74 | 334.80 | 122.28× | 0 / 11 |
| empty | 1.87 | 34.67 | 18.54× | 0 / 0 |
| integer_bounds/high | 2.28 | 261.80 | 114.72× | 0 / 8 |
| integer_bounds/low | 2.30 | 238.00 | 103.66× | 0 / 8 |
| integer_bounds/valid | 1.88 | 95.26 | 50.64× | 0 / 1 |
| length/invalid | 3.69 | 251.20 | 67.98× | 0 / 8 |
| length/valid | 5.13 | 82.63 | 16.10× | 0 / 1 |
| multiple_rules/valid | 4.28 | 127.00 | 29.65× | 0 / 1 |
| nested/invalid | 3.74 | 693.80 | 185.31× | 0 / 21 |
| nested/nil | 2.54 | 197.20 | 77.55× | 0 / 6 |
| nested/valid | 2.24 | 291.90 | 130.14× | 0 / 8 |
| pointer_collections/elements | 28.81 | 700.20 | 24.30× | 1 / 21 |
| pointer_collections/invalid | 70.86 | 1154.00 | 16.29× | 2 / 37 |
| pointer_collections/nil | 3.00 | 214.20 | 71.38× | 0 / 6 |
| pointer_collections/valid | 26.69 | 727.30 | 27.25× | 0 / 21 |
| recursive/invalid | 244.90 | 2684.00 | 10.96× | 9 / 76 |
| recursive/valid | 83.06 | 1129.00 | 13.59× | 2 / 25 |
| required_pointers/nil | 3.51 | 515.30 | 146.81× | 0 / 16 |
| required_pointers/zero | 2.03 | 197.00 | 97.24× | 0 / 6 |
| required_slice/nil | 2.44 | 249.90 | 102.33× | 0 / 8 |
| required_slice/valid | 1.84 | 78.57 | 42.70× | 0 / 1 |
| required_values/invalid | 3.48 | 626.40 | 180.16× | 0 / 22 |
| required_values/valid | 1.99 | 151.40 | 76.20× | 0 / 3 |
| siblings/invalid | 2.37 | 320.10 | 135.01× | 0 / 11 |
| siblings/valid | 1.85 | 159.90 | 86.57× | 0 / 4 |
| slice_bounds/empty | 2.27 | 255.60 | 112.40× | 0 / 8 |
| slice_bounds/long | 2.28 | 274.20 | 120.47× | 0 / 8 |
| slice_bounds/valid | 1.90 | 103.50 | 54.45× | 0 / 1 |
| string_bounds/empty | 3.47 | 251.80 | 72.61× | 0 / 8 |
| string_bounds/long | 6.47 | 275.40 | 42.58× | 0 / 8 |
| string_bounds/valid | 4.71 | 96.46 | 20.49× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 6.81 | 371.60 | 54.54× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.81 | 217.60 | 45.21× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 6.00 | 91.25 | 15.20× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.83 | 86.33 | 17.86× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 6.82 | 371.70 | 54.47× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.86 | 217.10 | 44.63× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 6.02 | 91.35 | 15.18× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.86 | 87.32 | 17.96× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 6.84 | 12543.00 | 1833.50× | 0 / 230 |
| TestAbilityToValidateNils/invalid/Check | 4.84 | 12251.00 | 2530.68× | 0 / 225 |
| TestAbilityToValidateNils/valid/AllIssues | 6.00 | 12058.00 | 2009.00× | 0 / 219 |
| TestAbilityToValidateNils/valid/Check | 4.86 | 11880.00 | 2443.94× | 0 / 219 |
| TestAnonymous/invalid/AllIssues | 6.80 | 594.10 | 87.38× | 0 / 16 |
| TestAnonymous/invalid/Check | 4.90 | 379.00 | 77.38× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.55 | 46.97 | 8.46× | 0 / 0 |
| TestAnonymous/valid/Check | 4.77 | 40.38 | 8.47× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.78 | 415.60 | 61.32× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.83 | 264.60 | 54.84× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.56 | 137.00 | 24.63× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.76 | 129.00 | 27.10× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 71.76 | 2375.00 | 33.10× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.44 | 1570.00 | 288.55× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 25.61 | 775.90 | 30.30× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.94 | 522.60 | 105.73× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.80 | 335.30 | 49.33× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.82 | 199.80 | 41.44× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.00 | 69.09 | 11.52× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.83 | 63.90 | 13.23× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.67 | 359.60 | 46.90× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.92 | 222.10 | 37.49× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.07 | 93.90 | 13.28× | 0 / 1 |
| TestChangeTag/valid/Check | 5.89 | 88.88 | 15.08× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 11.01 | 559.20 | 50.79× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.15 | 424.40 | 59.33× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 25.29 | 416.10 | 16.45× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.28 | 281.60 | 11.60× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 18.59 | 154.50 | 8.31× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.23 | 147.60 | 9.69× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 7.75 | 408.10 | 52.66× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.73 | 266.40 | 39.58× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 7.42 | 141.80 | 19.12× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.85 | 138.60 | 20.22× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.00 | 403.80 | 50.46× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.77 | 264.00 | 38.98× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.80 | 137.40 | 17.62× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.79 | 131.70 | 19.38× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.05 | 590.00 | 83.74× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.29 | 433.70 | 82.00× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.28 | 265.50 | 42.25× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.25 | 260.00 | 49.53× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 7.97 | 1473.00 | 184.86× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.32 | 1085.00 | 203.91× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.62 | 722.00 | 109.08× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.55 | 705.00 | 126.96× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 9.12 | 1891.00 | 207.23× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.57 | 1441.00 | 258.57× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 7.22 | 805.40 | 111.61× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 5.94 | 797.20 | 134.21× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 7.90 | 1481.00 | 187.42× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.33 | 1079.00 | 202.40× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.71 | 702.50 | 104.69× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.43 | 686.90 | 126.52× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 9.02 | 1892.00 | 209.78× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.47 | 1407.00 | 257.03× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.92 | 804.70 | 116.37× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.63 | 804.50 | 143.00× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.09 | 603.70 | 85.14× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.34 | 451.20 | 84.46× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.29 | 273.10 | 43.41× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.11 | 271.90 | 53.24× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 8.29 | 1225.00 | 147.86× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.90 | 727.30 | 148.40× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.56 | 65.01 | 11.68× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.78 | 59.65 | 12.47× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.12 | 108.80 | 17.79× | 0 / 1 |
| TestDurationType/valid/Check | 4.88 | 104.80 | 21.46× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.75 | 401.70 | 59.48× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.04 | 265.50 | 52.65× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.03 | 138.10 | 22.90× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.98 | 130.60 | 26.21× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.84 | 405.10 | 59.24× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.00 | 274.10 | 54.79× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.05 | 138.80 | 22.95× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.10 | 132.20 | 25.90× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.91 | 637.90 | 92.36× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.08 | 469.50 | 92.51× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.08 | 294.90 | 48.47× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.01 | 288.60 | 57.59× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.78 | 552.70 | 81.58× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 5.00 | 400.50 | 80.12× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.23 | 255.30 | 40.97× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.93 | 244.00 | 49.51× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.95 | 3228.00 | 294.79× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.95 | 2819.00 | 569.15× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.58 | 2026.00 | 308.04× | 0 / 32 |
| TestExcludedWith/valid/Check | 5.12 | 2068.00 | 404.06× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 10.45 | 3847.00 | 368.13× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.96 | 3638.00 | 733.47× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.75 | 2473.00 | 366.48× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.09 | 2514.00 | 494.01× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 11.03 | 3090.00 | 280.15× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.93 | 2898.00 | 587.47× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.41 | 1720.00 | 268.25× | 0 / 30 |
| TestExcludedWithout/valid/Check | 4.96 | 1727.00 | 348.40× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.17 | 4020.00 | 359.89× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.97 | 3837.00 | 772.19× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.43 | 1875.00 | 291.65× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.11 | 1894.00 | 371.01× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 18.80 | 423.20 | 22.51× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 15.91 | 282.50 | 17.76× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.53 | 156.90 | 6.40× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.32 | 149.80 | 6.16× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 7.93 | 411.60 | 51.92× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.95 | 274.50 | 39.52× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 7.62 | 141.50 | 18.58× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.74 | 136.20 | 20.22× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.00 | 414.80 | 51.85× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.77 | 268.90 | 39.73× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.68 | 137.30 | 17.87× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.77 | 131.80 | 19.47× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.80 | 336.80 | 49.54× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.81 | 176.80 | 36.73× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.00 | 82.36 | 13.73× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.84 | 80.13 | 16.56× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 8.09 | 468.40 | 57.88× | 0 / 15 |
| TestFieldContains/invalid/Check | 6.73 | 329.90 | 49.03× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 7.71 | 197.50 | 25.61× | 0 / 4 |
| TestFieldContains/valid/Check | 6.73 | 192.10 | 28.56× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 7.98 | 465.10 | 58.31× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 6.74 | 328.30 | 48.68× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 7.73 | 196.30 | 25.40× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.78 | 191.50 | 28.24× | 0 / 4 |
| TestGtField/invalid/AllIssues | 15.22 | 526.90 | 34.62× | 0 / 16 |
| TestGtField/invalid/Check | 13.45 | 378.20 | 28.12× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.92 | 239.20 | 16.03× | 0 / 4 |
| TestGtField/valid/Check | 13.55 | 230.00 | 16.97× | 0 / 4 |
| TestGteField/invalid/AllIssues | 17.51 | 551.50 | 31.50× | 0 / 16 |
| TestGteField/invalid/Check | 16.26 | 395.10 | 24.30× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.54 | 239.20 | 17.67× | 0 / 4 |
| TestGteField/valid/Check | 12.22 | 229.40 | 18.77× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 42.54 | 1219.00 | 28.66× | 1 / 35 |
| TestInterfaceErrValidation/invalid/Check | 9.82 | 823.10 | 83.78× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.59 | 127.60 | 22.82× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.76 | 123.50 | 25.92× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 6.78 | 405.00 | 59.70× | 0 / 13 |
| TestIsDefault/invalid/Check | 4.85 | 262.00 | 54.07× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 6.02 | 129.00 | 21.42× | 0 / 1 |
| TestIsDefault/valid/Check | 4.84 | 125.10 | 25.83× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.07 | 488.00 | 69.05× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.22 | 343.00 | 65.71× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.29 | 197.00 | 31.34× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.19 | 192.60 | 37.10× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 6.88 | 490.80 | 71.39× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.68 | 495.90 | 87.31× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 6.79 | 367.20 | 54.05× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.87 | 219.20 | 44.98× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.02 | 88.80 | 14.75× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.86 | 81.06 | 16.69× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.94 | 415.30 | 29.79× | 0 / 12 |
| TestIsGt/invalid/Check | 12.68 | 249.90 | 19.71× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.42 | 113.90 | 8.49× | 0 / 1 |
| TestIsGt/valid/Check | 12.58 | 107.80 | 8.57× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 18.08 | 406.60 | 22.49× | 0 / 12 |
| TestIsGte/invalid/Check | 17.06 | 263.90 | 15.47× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.70 | 115.30 | 9.85× | 0 / 1 |
| TestIsGte/valid/Check | 10.59 | 105.70 | 9.98× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.01 | 415.20 | 29.64× | 0 / 12 |
| TestIsLt/invalid/Check | 12.71 | 257.70 | 20.28× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.55 | 120.90 | 8.92× | 0 / 1 |
| TestIsLt/valid/Check | 12.66 | 113.50 | 8.97× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.00 | 418.40 | 23.24× | 0 / 12 |
| TestIsLte/invalid/Check | 17.01 | 268.30 | 15.77× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.66 | 118.10 | 10.13× | 0 / 1 |
| TestIsLte/valid/Check | 10.62 | 112.60 | 10.60× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.11 | 488.20 | 68.66× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.29 | 352.20 | 66.53× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.23 | 188.10 | 30.19× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.05 | 183.00 | 36.27× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.82 | 369.70 | 54.18× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.83 | 219.40 | 45.43× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.88 | 91.13 | 15.51× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.84 | 87.76 | 18.15× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 42.59 | 595.70 | 13.99× | 0 / 15 |
| TestKeyOrs/invalid/Check | 17.11 | 533.90 | 31.20× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 31.24 | 353.60 | 11.32× | 0 / 8 |
| TestKeyOrs/valid/Check | 30.32 | 348.40 | 11.49× | 0 / 8 |
| TestKeys/invalid/AllIssues | 123.60 | 1548.00 | 12.52× | 1 / 38 |
| TestKeys/invalid/Check | 21.49 | 1423.00 | 66.22× | 0 / 37 |
| TestKeys/valid/AllIssues | 77.82 | 928.30 | 11.93× | 0 / 22 |
| TestKeys/valid/Check | 79.94 | 914.70 | 11.44× | 0 / 22 |
| TestKeysCustomValidation/invalid/AllIssues | 187.10 | 15134.00 | 80.89× | 3 / 277 |
| TestKeysCustomValidation/invalid/Check | 30.34 | 15077.00 | 496.93× | 0 / 276 |
| TestLenValidation/invalid/AllIssues | 6.78 | 364.80 | 53.83× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.89 | 219.70 | 44.88× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.02 | 88.78 | 14.74× | 0 / 1 |
| TestLenValidation/valid/Check | 4.86 | 81.62 | 16.80× | 0 / 1 |
| TestLookup/valid/AllIssues | 6.04 | 327.40 | 54.21× | 0 / 8 |
| TestLookup/valid/Check | 4.89 | 327.00 | 66.82× | 0 / 8 |
| TestLtField/invalid/AllIssues | 15.20 | 530.70 | 34.91× | 0 / 16 |
| TestLtField/invalid/Check | 8.83 | 385.00 | 43.59× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.81 | 239.50 | 16.17× | 0 / 4 |
| TestLtField/valid/Check | 13.37 | 231.10 | 17.28× | 0 / 4 |
| TestLteField/invalid/AllIssues | 16.94 | 548.50 | 32.38× | 0 / 16 |
| TestLteField/invalid/Check | 9.63 | 397.40 | 41.27× | 0 / 11 |
| TestLteField/valid/AllIssues | 13.61 | 240.60 | 17.68× | 0 / 4 |
| TestLteField/valid/Check | 12.16 | 231.30 | 19.02× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 81.86 | 900.00 | 10.99× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 33.85 | 846.00 | 24.99× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 42.45 | 826.40 | 19.47× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 35.91 | 823.40 | 22.93× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 31.58 | 304.80 | 9.65× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.27 | 303.70 | 9.41× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 59.46 | 484.40 | 8.15× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.59 | 439.80 | 15.38× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.17 | 312.10 | 10.01× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 30.83 | 305.00 | 9.89× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.63 | 93.94 | 12.31× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.47 | 88.81 | 11.88× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 87.01 | 744.70 | 8.56× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 27.78 | 700.70 | 25.22× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 55.89 | 569.20 | 10.18× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 57.57 | 565.20 | 9.82× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 37.99 | 445.30 | 11.72× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.00 | 396.50 | 14.69× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 32.78 | 279.00 | 8.51× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.76 | 273.90 | 8.90× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 61.68 | 557.40 | 9.04× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 27.88 | 506.90 | 18.18× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 34.97 | 332.00 | 9.49× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.72 | 326.50 | 9.14× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.19 | 250.30 | 8.88× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.58 | 239.50 | 8.10× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 56.79 | 464.00 | 8.17× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.95 | 411.50 | 14.72× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 32.98 | 291.20 | 8.83× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.68 | 282.20 | 9.20× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 61.76 | 502.40 | 8.13× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 28.47 | 454.90 | 15.98× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 64.16 | 540.50 | 8.42× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.25 | 492.80 | 15.77× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 32.69 | 360.40 | 11.02× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 32.68 | 354.50 | 10.85× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 64.75 | 783.90 | 12.11× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 28.86 | 723.50 | 25.07× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 56.10 | 510.90 | 9.11× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.04 | 459.20 | 17.63× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 78.27 | 801.50 | 10.24× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.11 | 743.00 | 21.16× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 57.99 | 528.00 | 9.11× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 27.95 | 477.80 | 17.09× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.78 | 375.00 | 55.35× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.83 | 226.90 | 46.99× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.99 | 97.58 | 16.30× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.85 | 93.94 | 19.36× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.81 | 391.90 | 57.56× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.88 | 242.00 | 49.59× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 6.06 | 112.30 | 18.54× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.86 | 107.10 | 22.06× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.80 | 366.40 | 53.87× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.83 | 217.00 | 44.96× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.00 | 91.58 | 15.27× | 0 / 1 |
| TestMinValidation/valid/Check | 4.85 | 88.44 | 18.23× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 6.80 | 440.70 | 64.81× | 0 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.88 | 293.80 | 60.22× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 5.99 | 131.40 | 21.94× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.89 | 121.30 | 24.81× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 29.21 | 1003.00 | 34.34× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.96 | 600.10 | 121.04× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.56 | 443.00 | 67.51× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.93 | 437.10 | 88.66× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.87 | 8854.00 | 1289.73× | 0 / 160 |
| TestNestedStructValidation/invalid/Check | 5.04 | 8319.00 | 1649.94× | 0 / 155 |
| TestNestedStructValidation/valid/AllIssues | 6.00 | 3161.00 | 526.39× | 0 / 54 |
| TestNestedStructValidation/valid/Check | 4.89 | 3041.00 | 621.75× | 0 / 54 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.79 | 330.70 | 48.69× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.82 | 177.10 | 36.74× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.68 | 112.90 | 19.86× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.76 | 107.00 | 22.46× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 7.36 | 702.50 | 95.49× | 0 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.83 | 348.10 | 72.03× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 6.03 | 160.60 | 26.64× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.84 | 158.30 | 32.73× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 52.37 | 386.00 | 7.37× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 52.23 | 377.80 | 7.23× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 8.79 | 442.30 | 50.34× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.01 | 296.10 | 42.23× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.58 | 144.50 | 7.78× | 0 / 1 |
| TestOmitZero/valid/Check | 17.69 | 143.30 | 8.10× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.85 | 269.00 | 39.28× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.93 | 220.10 | 44.62× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 6.00 | 73.41 | 12.23× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.91 | 68.54 | 13.96× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.85 | 380.60 | 55.55× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.85 | 244.70 | 50.50× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.01 | 106.10 | 17.65× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.83 | 101.50 | 21.00× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 8.19 | 442.20 | 53.98× | 0 / 13 |
| TestOrTag/invalid/Check | 6.67 | 313.00 | 46.90× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.77 | 401.60 | 59.29× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.97 | 266.80 | 53.69× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.99 | 56.15 | 9.38× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.83 | 50.07 | 10.36× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 351.80 | 830.20 | 2.36× | 0 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 355.30 | 692.70 | 1.95× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 118.30 | 317.70 | 2.69× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 117.30 | 318.40 | 2.71× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 13.30 | 896.80 | 67.43× | 0 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.29 | 535.70 | 73.49× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 6.91 | 387.70 | 56.08× | 0 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.85 | 252.70 | 52.07× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 6.06 | 130.80 | 21.59× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.84 | 128.30 | 26.49× | 0 / 2 |
| TestRequired/invalid/AllIssues | 6.80 | 312.50 | 45.97× | 0 / 10 |
| TestRequired/invalid/Check | 4.84 | 173.40 | 35.86× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 9.70 | 2940.00 | 303.25× | 0 / 50 |
| TestRequiredIf/invalid/Check | 4.96 | 2723.00 | 549.55× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 7.00 | 2342.00 | 334.38× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.05 | 2370.00 | 391.99× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.81 | 639.70 | 93.89× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.14 | 498.90 | 97.04× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 6.80 | 641.90 | 94.45× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.88 | 514.00 | 105.44× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 6.01 | 382.60 | 63.61× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.86 | 383.50 | 78.94× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.79 | 477.90 | 70.41× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.83 | 436.70 | 90.32× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.20 | 295.20 | 47.62× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 5.17 | 292.30 | 56.55× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 6.78 | 603.90 | 89.07× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.83 | 471.70 | 97.64× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 5.99 | 338.60 | 56.49× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.93 | 337.50 | 68.42× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 6.78 | 343.50 | 50.66× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.85 | 199.80 | 41.20× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.04 | 89.74 | 14.86× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.85 | 87.41 | 18.04× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 7.65 | 1547.00 | 202.25× | 0 / 31 |
| TestRequiredUnless/invalid/Check | 5.02 | 1382.00 | 275.35× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 6.32 | 956.90 | 151.48× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.11 | 956.90 | 187.44× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 9.29 | 2831.00 | 304.77× | 0 / 55 |
| TestRequiredWith/invalid/Check | 5.01 | 2694.00 | 537.94× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 8.87 | 3025.00 | 341.08× | 0 / 57 |
| TestRequiredWithAll/invalid/Check | 4.99 | 2882.00 | 578.13× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 6.55 | 1921.00 | 293.10× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.23 | 1923.00 | 367.83× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.65 | 1697.00 | 196.21× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.58 | 1495.00 | 267.83× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.24 | 666.10 | 91.95× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.95 | 658.60 | 110.67× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 8.04 | 1816.00 | 225.95× | 0 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.83 | 1706.00 | 353.14× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 6.41 | 1141.00 | 178.00× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 4.97 | 1139.00 | 229.13× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.03 | 304.50 | 50.51× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.92 | 301.80 | 61.30× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.03 | 298.20 | 49.45× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.93 | 288.40 | 58.53× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.56 | 11614.00 | 2090.35× | 0 / 211 |
| TestSQLValueValidation/valid/Check | 4.77 | 11485.00 | 2407.25× | 0 / 211 |
| TestSkipUnless/invalid/AllIssues | 7.38 | 1681.00 | 227.90× | 0 / 30 |
| TestSkipUnless/invalid/Check | 5.04 | 1604.00 | 318.06× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.46 | 2330.00 | 360.40× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.57 | 2364.00 | 424.26× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.80 | 411.00 | 60.47× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.95 | 273.70 | 55.25× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.99 | 136.10 | 22.71× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.83 | 129.90 | 26.88× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.80 | 408.00 | 60.00× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.83 | 265.70 | 55.02× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.01 | 136.40 | 22.70× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.94 | 130.10 | 26.32× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.48 | 1983.00 | 209.22× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.83 | 1140.00 | 236.02× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.38 | 331.90 | 51.99× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.08 | 337.60 | 66.39× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.52 | 3126.00 | 271.35× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.83 | 1742.00 | 360.96× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.45 | 443.60 | 68.79× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.94 | 425.60 | 86.19× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 6.83 | 12097.00 | 1771.68× | 0 / 224 |
| TestStructLevelInvalidError/invalid/Check | 4.79 | 11560.00 | 2413.87× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 36.96 | 14227.00 | 384.93× | 1 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.28 | 14482.00 | 2743.84× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.35 | 13505.00 | 1836.92× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 6.55 | 13259.00 | 2023.35× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 36.57 | 14902.00 | 407.49× | 1 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.26 | 13950.00 | 2650.58× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.30 | 13391.00 | 1833.88× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 6.59 | 13734.00 | 2084.38× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 6.90 | 12522.00 | 1814.78× | 0 / 227 |
| TestStructLevelValidations/invalid/Check | 4.89 | 12431.00 | 2544.21× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.07 | 11953.00 | 1969.52× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.91 | 11681.00 | 2379.02× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 6.84 | 12366.00 | 1808.69× | 0 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.87 | 11931.00 | 2451.41× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 7.38 | 699.50 | 94.72× | 0 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.85 | 343.60 | 70.79× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 6.03 | 194.60 | 32.28× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.84 | 188.80 | 39.02× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 9.34 | 2048.00 | 219.30× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.83 | 1169.00 | 242.28× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.42 | 334.90 | 52.18× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.91 | 331.30 | 67.43× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 98.33 | 4876.00 | 49.59× | 2 / 155 |
| TestStructStringValidation/invalid/Check | 5.18 | 2814.00 | 543.03× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 42.81 | 893.00 | 20.86× | 0 / 18 |
| TestStructStringValidation/valid/Check | 38.86 | 894.80 | 23.03× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 9.18 | 1909.00 | 208.02× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 4.83 | 1049.00 | 217.00× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 6.42 | 260.00 | 40.47× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.01 | 257.60 | 51.41× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 117.10 | 1061.00 | 9.06× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 51.90 | 1014.00 | 19.54× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.43 | 851.10 | 12.81× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 63.97 | 848.10 | 13.26× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.81 | 361.00 | 53.01× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.92 | 225.80 | 45.87× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.22 | 338.30 | 46.88× | 0 / 11 |
| TestTranslations/invalid/Check | 5.38 | 203.00 | 37.75× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.57 | 78.22 | 14.03× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.77 | 72.87 | 15.28× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 7.09 | 438.80 | 61.85× | 0 / 15 |
| TestUniqueValidation/invalid/Check | 5.28 | 309.00 | 58.48× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 6.39 | 174.40 | 27.28× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.36 | 170.90 | 31.87× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 9.24 | 395.80 | 42.83× | 0 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 7.67 | 254.40 | 33.17× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 8.44 | 144.70 | 17.15× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.34 | 140.40 | 19.13× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 6.87 | 696.70 | 101.43× | 0 / 18 |
| TestValidateFn/invalid/Check | 5.02 | 545.60 | 108.66× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 6.00 | 442.40 | 73.68× | 0 / 8 |
| TestValidateFn/valid/Check | 4.86 | 436.00 | 89.75× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 7.25 | 468.00 | 64.55× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.90 | 261.40 | 53.31× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.08 | 192.30 | 31.61× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.98 | 186.70 | 37.49× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 16.75 | 414.60 | 24.75× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 15.89 | 275.40 | 17.33× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 31.63 | 245.40 | 7.76× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 31.06 | 240.00 | 7.73× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 6.87 | 361.90 | 52.69× | 0 / 12 |
| Test_port_validator/invalid/Check | 4.84 | 215.30 | 44.47× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 6.08 | 83.63 | 13.76× | 0 / 1 |
| Test_port_validator/valid/Check | 4.90 | 77.97 | 15.91× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.85 | 180.30 | 26.31× | 0 / 3 |
| eq/invalid/Check | 4.86 | 161.80 | 33.29× | 0 / 3 |
| eq/valid/AllIssues | 6.01 | 53.88 | 8.96× | 0 / 0 |
| eq/valid/Check | 4.88 | 49.62 | 10.17× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 6.80 | 176.80 | 26.01× | 0 / 3 |
| eqcsfield/invalid/Check | 4.87 | 158.10 | 32.44× | 0 / 3 |
| eqcsfield/valid/AllIssues | 6.00 | 51.35 | 8.57× | 0 / 0 |
| eqcsfield/valid/Check | 4.84 | 46.63 | 9.64× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.81 | 177.80 | 26.12× | 0 / 3 |
| eqfield/invalid/Check | 4.86 | 157.50 | 32.40× | 0 / 3 |
| eqfield/valid/AllIssues | 6.00 | 51.71 | 8.62× | 0 / 0 |
| eqfield/valid/Check | 4.88 | 46.95 | 9.62× | 0 / 0 |
| gt/invalid/AllIssues | 6.83 | 183.40 | 26.84× | 0 / 3 |
| gt/invalid/Check | 4.88 | 164.00 | 33.64× | 0 / 3 |
| gt/valid/AllIssues | 6.03 | 54.40 | 9.03× | 0 / 0 |
| gt/valid/Check | 4.89 | 49.58 | 10.13× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 6.81 | 181.20 | 26.62× | 0 / 3 |
| gtcsfield/invalid/Check | 4.88 | 159.10 | 32.62× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.99 | 51.28 | 8.56× | 0 / 0 |
| gtcsfield/valid/Check | 4.83 | 46.16 | 9.56× | 0 / 0 |
| gte/invalid/AllIssues | 6.81 | 182.60 | 26.82× | 0 / 3 |
| gte/invalid/Check | 4.91 | 167.20 | 34.05× | 0 / 3 |
| gte/valid/AllIssues | 6.07 | 66.17 | 10.91× | 0 / 0 |
| gte/valid/Check | 4.84 | 63.27 | 13.08× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 6.81 | 179.20 | 26.32× | 0 / 3 |
| gtecsfield/invalid/Check | 4.86 | 160.90 | 33.12× | 0 / 3 |
| gtecsfield/valid/AllIssues | 6.01 | 51.04 | 8.50× | 0 / 0 |
| gtecsfield/valid/Check | 4.88 | 46.41 | 9.50× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.84 | 178.70 | 26.12× | 0 / 3 |
| gtefield/invalid/Check | 4.89 | 158.00 | 32.34× | 0 / 3 |
| gtefield/valid/AllIssues | 6.04 | 51.52 | 8.53× | 0 / 0 |
| gtefield/valid/Check | 4.87 | 46.54 | 9.55× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.95 | 180.90 | 26.03× | 0 / 3 |
| gtfield/invalid/Check | 5.10 | 160.20 | 31.41× | 0 / 3 |
| gtfield/valid/AllIssues | 6.02 | 51.53 | 8.56× | 0 / 0 |
| gtfield/valid/Check | 4.89 | 46.82 | 9.57× | 0 / 0 |
| len/invalid/AllIssues | 6.82 | 184.10 | 26.98× | 0 / 3 |
| len/invalid/Check | 4.85 | 164.50 | 33.90× | 0 / 3 |
| len/valid/AllIssues | 6.01 | 53.74 | 8.95× | 0 / 0 |
| len/valid/Check | 4.87 | 49.62 | 10.18× | 0 / 0 |
| lt/invalid/AllIssues | 6.84 | 190.80 | 27.89× | 0 / 3 |
| lt/invalid/Check | 4.83 | 169.90 | 35.21× | 0 / 3 |
| lt/valid/AllIssues | 6.00 | 63.39 | 10.56× | 0 / 0 |
| lt/valid/Check | 4.86 | 59.00 | 12.13× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 6.80 | 178.80 | 26.29× | 0 / 3 |
| ltcsfield/invalid/Check | 4.88 | 157.70 | 32.35× | 0 / 3 |
| ltcsfield/valid/AllIssues | 6.00 | 51.04 | 8.51× | 0 / 0 |
| ltcsfield/valid/Check | 4.83 | 46.18 | 9.56× | 0 / 0 |
| lte/invalid/AllIssues | 6.79 | 187.40 | 27.60× | 0 / 3 |
| lte/invalid/Check | 4.84 | 169.10 | 34.91× | 0 / 3 |
| lte/valid/AllIssues | 6.02 | 63.33 | 10.53× | 0 / 0 |
| lte/valid/Check | 4.86 | 58.66 | 12.07× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 6.71 | 178.40 | 26.60× | 0 / 3 |
| ltecsfield/invalid/Check | 4.84 | 157.70 | 32.58× | 0 / 3 |
| ltecsfield/valid/AllIssues | 6.01 | 51.37 | 8.55× | 0 / 0 |
| ltecsfield/valid/Check | 4.90 | 46.50 | 9.49× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.83 | 182.20 | 26.70× | 0 / 3 |
| ltefield/invalid/Check | 4.90 | 159.80 | 32.61× | 0 / 3 |
| ltefield/valid/AllIssues | 6.02 | 51.37 | 8.53× | 0 / 0 |
| ltefield/valid/Check | 4.88 | 46.38 | 9.50× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.90 | 183.20 | 26.55× | 0 / 3 |
| ltfield/invalid/Check | 5.11 | 160.10 | 31.36× | 0 / 3 |
| ltfield/valid/AllIssues | 6.01 | 51.62 | 8.59× | 0 / 0 |
| ltfield/valid/Check | 4.88 | 46.79 | 9.59× | 0 / 0 |
| max/invalid/AllIssues | 6.85 | 194.30 | 28.36× | 0 / 3 |
| max/invalid/Check | 4.84 | 172.30 | 35.58× | 0 / 3 |
| max/valid/AllIssues | 5.97 | 66.21 | 11.09× | 0 / 0 |
| max/valid/Check | 4.84 | 60.81 | 12.56× | 0 / 0 |
| min/invalid/AllIssues | 6.91 | 195.90 | 28.37× | 0 / 3 |
| min/invalid/Check | 4.85 | 178.30 | 36.76× | 0 / 3 |
| min/valid/AllIssues | 6.50 | 66.45 | 10.22× | 0 / 0 |
| min/valid/Check | 4.88 | 61.99 | 12.69× | 0 / 0 |
| ne/invalid/AllIssues | 6.78 | 178.40 | 26.31× | 0 / 3 |
| ne/invalid/Check | 4.86 | 157.80 | 32.49× | 0 / 3 |
| ne/valid/AllIssues | 6.06 | 55.46 | 9.15× | 0 / 0 |
| ne/valid/Check | 4.86 | 50.60 | 10.42× | 0 / 0 |
| necsfield/invalid/AllIssues | 6.82 | 178.00 | 26.12× | 0 / 3 |
| necsfield/invalid/Check | 4.86 | 159.60 | 32.83× | 0 / 3 |
| necsfield/valid/AllIssues | 6.00 | 51.79 | 8.63× | 0 / 0 |
| necsfield/valid/Check | 4.89 | 46.76 | 9.57× | 0 / 0 |
| nefield/invalid/AllIssues | 6.86 | 180.10 | 26.27× | 0 / 3 |
| nefield/invalid/Check | 4.88 | 159.50 | 32.69× | 0 / 3 |
| nefield/valid/AllIssues | 6.10 | 52.65 | 8.63× | 0 / 0 |
| nefield/valid/Check | 4.88 | 47.11 | 9.65× | 0 / 0 |
| omitempty/valid/AllIssues | 6.02 | 45.99 | 7.64× | 0 / 0 |
| omitempty/valid/Check | 4.86 | 40.57 | 8.35× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 6.86 | 455.80 | 66.41× | 0 / 13 |
| eqcsfield/invalid/Check | 4.96 | 330.30 | 66.53× | 0 / 10 |
| eqcsfield/valid/AllIssues | 6.04 | 205.60 | 34.06× | 0 / 4 |
| eqcsfield/valid/Check | 4.86 | 204.90 | 42.13× | 0 / 4 |
| excluded_if/invalid/AllIssues | 6.79 | 482.60 | 71.05× | 0 / 12 |
| excluded_if/invalid/Check | 5.08 | 375.70 | 73.90× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.16 | 228.40 | 37.10× | 0 / 3 |
| excluded_if/valid/Check | 5.02 | 223.80 | 44.55× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.91 | 462.50 | 66.89× | 0 / 12 |
| excluded_unless/invalid/Check | 4.97 | 355.40 | 71.44× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.09 | 209.40 | 34.41× | 0 / 3 |
| excluded_unless/valid/Check | 4.96 | 206.20 | 41.58× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.92 | 487.20 | 70.45× | 0 / 12 |
| excluded_with/invalid/Check | 4.92 | 375.40 | 76.38× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.14 | 225.10 | 36.66× | 0 / 3 |
| excluded_with/valid/Check | 4.98 | 219.00 | 43.99× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.86 | 571.10 | 83.29× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.95 | 457.80 | 92.50× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.07 | 278.20 | 45.85× | 0 / 4 |
| excluded_with_all/valid/Check | 4.89 | 275.00 | 56.27× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.91 | 469.70 | 67.96× | 0 / 12 |
| excluded_without/invalid/Check | 4.91 | 355.40 | 72.44× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.03 | 227.50 | 37.76× | 0 / 3 |
| excluded_without/valid/Check | 4.86 | 219.80 | 45.22× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.86 | 555.40 | 80.91× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.92 | 441.70 | 89.79× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.04 | 238.90 | 39.55× | 0 / 3 |
| excluded_without_all/valid/Check | 4.86 | 234.00 | 48.13× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 6.87 | 471.20 | 68.56× | 0 / 13 |
| gtcsfield/invalid/Check | 5.16 | 360.00 | 69.81× | 0 / 10 |
| gtcsfield/valid/AllIssues | 6.13 | 229.40 | 37.42× | 0 / 4 |
| gtcsfield/valid/Check | 5.02 | 222.10 | 44.21× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 6.91 | 482.50 | 69.83× | 0 / 13 |
| gtecsfield/invalid/Check | 5.03 | 355.10 | 70.57× | 0 / 10 |
| gtecsfield/valid/AllIssues | 6.12 | 235.20 | 38.43× | 0 / 4 |
| gtecsfield/valid/Check | 5.02 | 227.50 | 45.30× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 6.85 | 473.30 | 69.10× | 0 / 13 |
| ltcsfield/invalid/Check | 5.00 | 358.80 | 71.77× | 0 / 10 |
| ltcsfield/valid/AllIssues | 6.13 | 230.10 | 37.53× | 0 / 4 |
| ltcsfield/valid/Check | 5.05 | 225.90 | 44.69× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 6.91 | 483.50 | 70.00× | 0 / 13 |
| ltecsfield/invalid/Check | 5.01 | 359.60 | 71.72× | 0 / 10 |
| ltecsfield/valid/AllIssues | 6.14 | 236.10 | 38.43× | 0 / 4 |
| ltecsfield/valid/Check | 5.04 | 234.30 | 46.47× | 0 / 4 |
| necsfield/invalid/AllIssues | 6.80 | 455.90 | 67.04× | 0 / 13 |
| necsfield/invalid/Check | 4.95 | 329.40 | 66.61× | 0 / 10 |
| necsfield/valid/AllIssues | 6.04 | 210.10 | 34.78× | 0 / 4 |
| necsfield/valid/Check | 4.96 | 203.90 | 41.11× | 0 / 4 |
| omitempty/valid/AllIssues | 6.04 | 82.57 | 13.67× | 0 / 1 |
| omitempty/valid/Check | 4.83 | 77.01 | 15.93× | 0 / 1 |
| required/invalid/AllIssues | 6.91 | 420.60 | 60.91× | 0 / 12 |
| required/invalid/Check | 4.86 | 311.10 | 64.01× | 0 / 9 |
| required/valid/AllIssues | 6.07 | 177.50 | 29.27× | 0 / 3 |
| required/valid/Check | 4.96 | 171.20 | 34.49× | 0 / 3 |
| required_if/invalid/AllIssues | 6.82 | 495.80 | 72.66× | 0 / 12 |
| required_if/invalid/Check | 5.15 | 384.80 | 74.72× | 0 / 9 |
| required_if/valid/AllIssues | 6.01 | 220.80 | 36.72× | 0 / 2 |
| required_if/valid/Check | 4.85 | 217.40 | 44.86× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.89 | 463.60 | 67.28× | 0 / 12 |
| required_unless/invalid/Check | 4.91 | 348.30 | 70.89× | 0 / 9 |
| required_unless/valid/AllIssues | 6.03 | 202.80 | 33.63× | 0 / 3 |
| required_unless/valid/Check | 4.90 | 199.30 | 40.71× | 0 / 3 |
| required_with/invalid/AllIssues | 6.79 | 469.00 | 69.04× | 0 / 12 |
| required_with/invalid/Check | 4.90 | 355.00 | 72.40× | 0 / 9 |
| required_with/valid/AllIssues | 6.01 | 211.60 | 35.20× | 0 / 3 |
| required_with/valid/Check | 4.84 | 203.50 | 42.08× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.87 | 624.20 | 90.91× | 0 / 15 |
| required_with_all/invalid/Check | 5.07 | 505.50 | 99.80× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.12 | 246.20 | 40.20× | 0 / 3 |
| required_with_all/valid/Check | 5.00 | 238.40 | 47.72× | 0 / 3 |
| required_without/invalid/AllIssues | 6.95 | 450.50 | 64.86× | 0 / 11 |
| required_without/invalid/Check | 5.08 | 338.60 | 66.61× | 0 / 8 |
| required_without/valid/AllIssues | 6.27 | 221.80 | 35.36× | 0 / 3 |
| required_without/valid/Check | 5.06 | 215.10 | 42.49× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.86 | 446.90 | 65.12× | 0 / 12 |
| required_without_all/invalid/Check | 4.89 | 331.50 | 67.81× | 0 / 9 |
| required_without_all/valid/AllIssues | 6.06 | 206.10 | 34.01× | 0 / 3 |
| required_without_all/valid/Check | 4.84 | 199.20 | 41.16× | 0 / 3 |
| skip_unless/invalid/AllIssues | 6.89 | 433.50 | 62.91× | 0 / 11 |
| skip_unless/invalid/Check | 4.96 | 325.10 | 65.60× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.01 | 192.90 | 32.09× | 0 / 2 |
| skip_unless/valid/Check | 4.83 | 187.50 | 38.80× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 75.31 | 603.50 | 8.01× | 0 / 14 |
| dive/invalid/Check | 32.51 | 552.40 | 16.99× | 0 / 13 |
| dive/valid/AllIssues | 36.39 | 352.60 | 9.69× | 0 / 7 |
| dive/valid/Check | 35.29 | 346.80 | 9.83× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.82 | 335.10 | 49.16× | 0 / 8 |
| excluded_with/invalid/Check | 4.84 | 282.30 | 58.37× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.01 | 166.10 | 27.61× | 0 / 2 |
| excluded_with/valid/Check | 4.89 | 164.30 | 33.58× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.80 | 438.80 | 64.52× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.90 | 386.00 | 78.73× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.05 | 223.90 | 36.98× | 0 / 3 |
| excluded_with_all/valid/Check | 4.94 | 221.50 | 44.82× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.79 | 319.30 | 47.00× | 0 / 8 |
| excluded_without/invalid/Check | 4.84 | 277.80 | 57.35× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.02 | 157.10 | 26.09× | 0 / 2 |
| excluded_without/valid/Check | 4.89 | 153.90 | 31.49× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.79 | 430.00 | 63.30× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.94 | 381.20 | 77.23× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.99 | 172.20 | 28.74× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 168.30 | 34.44× | 0 / 2 |
| gt/invalid/AllIssues | 44.72 | 555.80 | 12.43× | 0 / 12 |
| gt/invalid/Check | 18.40 | 490.50 | 26.66× | 0 / 11 |
| gt/valid/AllIssues | 14.29 | 165.70 | 11.60× | 0 / 2 |
| gt/valid/Check | 13.37 | 157.50 | 11.78× | 0 / 2 |
| gte/invalid/AllIssues | 6.81 | 197.70 | 29.01× | 0 / 4 |
| gte/invalid/Check | 4.87 | 152.70 | 31.38× | 0 / 3 |
| gte/valid/AllIssues | 6.00 | 49.22 | 8.20× | 0 / 0 |
| gte/valid/Check | 4.85 | 44.32 | 9.14× | 0 / 0 |
| len/invalid/AllIssues | 30.12 | 343.50 | 11.40× | 0 / 8 |
| len/invalid/Check | 11.35 | 302.00 | 26.61× | 0 / 7 |
| len/valid/AllIssues | 6.02 | 48.84 | 8.11× | 0 / 0 |
| len/valid/Check | 4.90 | 44.49 | 9.08× | 0 / 0 |
| lt/invalid/AllIssues | 6.79 | 196.30 | 28.92× | 0 / 4 |
| lt/invalid/Check | 4.77 | 151.50 | 31.77× | 0 / 3 |
| lte/invalid/AllIssues | 6.81 | 197.20 | 28.95× | 0 / 4 |
| lte/invalid/Check | 4.87 | 150.40 | 30.91× | 0 / 3 |
| min/invalid/AllIssues | 6.86 | 203.10 | 29.61× | 0 / 4 |
| min/invalid/Check | 4.90 | 155.50 | 31.73× | 0 / 3 |
| min/valid/AllIssues | 6.00 | 49.98 | 8.33× | 0 / 0 |
| min/valid/Check | 4.96 | 45.24 | 9.13× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.79 | 212.80 | 31.36× | 0 / 4 |
| omitempty/invalid/Check | 4.93 | 167.30 | 33.96× | 0 / 3 |
| omitempty/valid/AllIssues | 5.88 | 48.10 | 8.18× | 0 / 0 |
| omitempty/valid/Check | 4.86 | 42.89 | 8.83× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.80 | 213.90 | 31.44× | 0 / 4 |
| omitzero/invalid/Check | 4.91 | 170.60 | 34.74× | 0 / 3 |
| omitzero/valid/AllIssues | 5.99 | 46.55 | 7.77× | 0 / 0 |
| omitzero/valid/Check | 4.97 | 41.53 | 8.36× | 0 / 0 |
| required/invalid/AllIssues | 50.69 | 514.00 | 10.14× | 0 / 12 |
| required/invalid/Check | 22.78 | 473.30 | 20.78× | 0 / 11 |
| required/valid/AllIssues | 6.04 | 43.54 | 7.21× | 0 / 0 |
| required/valid/Check | 4.87 | 38.51 | 7.91× | 0 / 0 |
| required_if/invalid/AllIssues | 6.79 | 353.90 | 52.15× | 0 / 8 |
| required_if/invalid/Check | 4.93 | 306.80 | 62.17× | 0 / 7 |
| required_if/valid/AllIssues | 6.66 | 190.90 | 28.65× | 0 / 2 |
| required_if/valid/Check | 4.85 | 184.40 | 38.01× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.82 | 303.50 | 44.53× | 0 / 7 |
| required_unless/invalid/Check | 4.91 | 259.60 | 52.87× | 0 / 6 |
| required_unless/valid/AllIssues | 6.00 | 172.10 | 28.67× | 0 / 2 |
| required_unless/valid/Check | 4.93 | 167.30 | 33.94× | 0 / 2 |
| required_with/invalid/AllIssues | 6.79 | 343.00 | 50.48× | 0 / 9 |
| required_with/invalid/Check | 4.83 | 302.20 | 62.59× | 0 / 8 |
| required_with/valid/AllIssues | 6.03 | 174.00 | 28.84× | 0 / 2 |
| required_with/valid/Check | 4.88 | 171.60 | 35.15× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.79 | 345.50 | 50.87× | 0 / 9 |
| required_with_all/invalid/Check | 4.83 | 298.40 | 61.75× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.02 | 177.60 | 29.51× | 0 / 2 |
| required_with_all/valid/Check | 4.89 | 169.60 | 34.65× | 0 / 2 |
| required_without/valid/AllIssues | 6.01 | 169.50 | 28.22× | 0 / 2 |
| required_without/valid/Check | 4.83 | 164.40 | 34.07× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.01 | 204.50 | 34.03× | 0 / 2 |
| required_without_all/valid/Check | 4.81 | 201.10 | 41.79× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.81 | 344.70 | 50.64× | 0 / 9 |
| skip_unless/invalid/Check | 4.90 | 295.60 | 60.33× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.98 | 163.80 | 27.37× | 0 / 1 |
| skip_unless/valid/Check | 4.92 | 159.60 | 32.47× | 0 / 1 |
| unique/invalid/AllIssues | 51.87 | 403.40 | 7.78× | 0 / 9 |
| unique/invalid/Check | 51.12 | 353.10 | 6.91× | 0 / 8 |
| unique/valid/AllIssues | 44.99 | 244.20 | 5.43× | 0 / 4 |
| unique/valid/Check | 43.69 | 240.50 | 5.50× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.38 | 526.50 | 71.34× | 0 / 14 |
| eqcsfield/invalid/Check | 5.76 | 412.60 | 71.59× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.85 | 188.50 | 27.51× | 0 / 2 |
| eqcsfield/valid/Check | 5.86 | 183.00 | 31.25× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.38 | 306.80 | 41.59× | 0 / 8 |
| eqfield/invalid/Check | 5.67 | 266.00 | 46.89× | 0 / 8 |
| eqfield/valid/AllIssues | 6.87 | 196.50 | 28.59× | 0 / 2 |
| eqfield/valid/Check | 5.79 | 193.10 | 33.33× | 0 / 2 |
| gt/invalid/AllIssues | 49.44 | 933.20 | 18.88× | 1 / 31 |
| gt/invalid/Check | 17.36 | 819.60 | 47.21× | 0 / 28 |
| gt/valid/AllIssues | 27.77 | 115.80 | 4.17× | 0 / 1 |
| gt/valid/Check | 26.65 | 109.60 | 4.11× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.36 | 526.20 | 71.49× | 0 / 14 |
| gtcsfield/invalid/Check | 5.78 | 417.70 | 72.22× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.79 | 276.00 | 40.63× | 0 / 5 |
| gtcsfield/valid/Check | 5.77 | 275.00 | 47.68× | 0 / 5 |
| gte/invalid/AllIssues | 31.47 | 260.30 | 8.27× | 0 / 4 |
| gte/invalid/Check | 30.89 | 220.20 | 7.13× | 0 / 4 |
| gte/valid/AllIssues | 31.89 | 131.50 | 4.12× | 0 / 1 |
| gte/valid/Check | 31.49 | 126.20 | 4.01× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.39 | 523.40 | 70.82× | 0 / 14 |
| gtecsfield/invalid/Check | 5.71 | 410.40 | 71.81× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.85 | 280.20 | 40.92× | 0 / 5 |
| gtecsfield/valid/Check | 5.96 | 276.30 | 46.40× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.36 | 307.10 | 41.75× | 0 / 8 |
| gtefield/invalid/Check | 5.89 | 266.30 | 45.19× | 0 / 8 |
| gtefield/valid/AllIssues | 6.84 | 161.90 | 23.68× | 0 / 4 |
| gtefield/valid/Check | 5.85 | 158.00 | 26.99× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.36 | 307.40 | 41.74× | 0 / 8 |
| gtfield/invalid/Check | 5.85 | 266.60 | 45.56× | 0 / 8 |
| gtfield/valid/AllIssues | 6.92 | 165.90 | 23.98× | 0 / 4 |
| gtfield/valid/Check | 5.86 | 159.60 | 27.24× | 0 / 4 |
| lt/invalid/AllIssues | 31.63 | 254.90 | 8.06× | 0 / 4 |
| lt/invalid/Check | 30.90 | 217.60 | 7.04× | 0 / 4 |
| lt/valid/AllIssues | 31.92 | 129.10 | 4.04× | 0 / 1 |
| lt/valid/Check | 31.47 | 122.20 | 3.88× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.38 | 533.50 | 72.29× | 0 / 14 |
| ltcsfield/invalid/Check | 5.75 | 415.60 | 72.24× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.79 | 277.70 | 40.89× | 0 / 5 |
| ltcsfield/valid/Check | 5.75 | 274.10 | 47.65× | 0 / 5 |
| lte/invalid/AllIssues | 31.52 | 265.80 | 8.43× | 0 / 4 |
| lte/invalid/Check | 31.13 | 222.60 | 7.15× | 0 / 4 |
| lte/valid/AllIssues | 31.99 | 131.60 | 4.11× | 0 / 1 |
| lte/valid/Check | 31.49 | 126.60 | 4.02× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.40 | 529.60 | 71.61× | 0 / 14 |
| ltecsfield/invalid/Check | 5.75 | 415.00 | 72.19× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.81 | 284.90 | 41.83× | 0 / 5 |
| ltecsfield/valid/Check | 5.96 | 277.80 | 46.63× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.37 | 312.00 | 42.32× | 0 / 8 |
| ltefield/invalid/Check | 5.87 | 267.10 | 45.49× | 0 / 8 |
| ltefield/valid/AllIssues | 6.86 | 165.50 | 24.11× | 0 / 4 |
| ltefield/valid/Check | 5.93 | 159.30 | 26.86× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.34 | 306.20 | 41.72× | 0 / 8 |
| ltfield/invalid/Check | 5.90 | 269.80 | 45.72× | 0 / 8 |
| ltfield/valid/AllIssues | 6.85 | 163.00 | 23.80× | 0 / 4 |
| ltfield/valid/Check | 5.85 | 157.20 | 26.86× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.42 | 382.10 | 51.53× | 0 / 8 |
| necsfield/invalid/Check | 5.79 | 305.80 | 52.79× | 0 / 7 |
| necsfield/valid/AllIssues | 6.84 | 282.80 | 41.33× | 0 / 5 |
| necsfield/valid/Check | 5.72 | 273.60 | 47.84× | 0 / 5 |
| nefield/invalid/AllIssues | 7.43 | 258.40 | 34.76× | 0 / 5 |
| nefield/invalid/Check | 5.82 | 220.10 | 37.80× | 0 / 5 |
| nefield/valid/AllIssues | 6.82 | 153.30 | 22.46× | 0 / 4 |
| nefield/valid/Check | 5.73 | 147.10 | 25.68× | 0 / 4 |
| required/invalid/AllIssues | 27.30 | 524.40 | 19.21× | 0 / 13 |
| required/invalid/Check | 25.86 | 432.90 | 16.74× | 0 / 11 |
| required/valid/AllIssues | 13.61 | 136.00 | 9.99× | 0 / 2 |
| required/valid/Check | 12.70 | 132.20 | 10.41× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.49× / — | 3.11× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 18.25× / 39.74× | 15.87× / 33.55× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 18.52× / 36.08× | 18.29× / 30.60× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 18.65× / 39.55× | 16.99× / 32.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 7.02× / 12.80× | 7.08× / 12.79× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 19.20× / 39.92× | 17.30× / 32.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.61× / 15.80× | 4.66× / 15.42× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 21.54× / 35.69× | 20.20× / 28.95× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 25.97× / 39.00× | 25.72× / 32.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.70× / 43.55× | 17.17× / 39.74× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 24.68× / 45.25× | 24.05× / 37.88× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 27.22× / 39.31× | 26.20× / 32.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 3.83× / 7.07× | 3.79× / 7.54× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 7.79× / 13.98× | 7.98× / 14.02× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.86× / 41.14× | 15.27× / 31.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 14.98× / 41.93× | 15.42× / 32.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.56× / 5.38× | 7.03× / 5.55× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 2.54× / 5.76× | 2.54× / 5.90× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 4.90× / 5.93× | 4.99× / 6.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 3.96× / 4.45× | 4.08× / 4.59× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.59× / 5.85× | 4.67× / 6.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.17× / 6.27× | 3.21× / 6.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.53× / 8.66× | 4.56× / 8.67× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.87× / 21.50× | 5.94× / 20.45× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 3.28× / 6.74× | 3.32× / 7.31× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.49× / 22.82× | 6.50× / 21.95× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 2.47× / 5.77× | 2.52× / 6.15× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.61× / 13.38× | 9.88× / 13.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.59× / 12.44× | 6.58× / 12.58× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 17.41× / 33.41× | 17.08× / 29.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.53× / 36.68× | 17.72× / 32.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 0 | 0 | 1.92× / 3.37× | 2.00× / 3.47× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 49.51× / 71.84× | 37.83× / 18.22× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 21.47× / 35.41× | 21.41× / 27.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 15.52× / 35.76× | 15.02× / 29.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 15.09× / 30.90× | 15.78× / 24.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 15.08× / 40.09× | 15.13× / 37.28× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.83× / 28.94× | 7.54× / 25.13× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.73× / 28.67× | 7.43× / 24.61× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 12.42× / 41.99× | 10.81× / 31.98× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.56× / — | 7.18× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.42× / 31.47× | 9.16× / 25.70× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 10.34× / — | 9.11× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 12.34× / 33.76× | 12.55× / 30.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 0.24× / 0.41× | 0.24× / 0.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 4.07× / 7.39× | 4.04× / 6.77× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 44.55× / 73.90× | 37.10× / 71.05× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 41.58× / 71.44× | 34.41× / 66.89× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 43.99× / 76.38× | 36.66× / 70.45× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 56.27× / 92.50× | 45.85× / 83.29× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 45.22× / 72.44× | 37.76× / 67.96× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 48.13× / 89.79× | 39.55× / 80.91× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.99× / 21.78× | 5.91× / 20.61× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.28× / 15.67× | 2.44× / 15.67× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.59× / 22.56× | 6.40× / 21.37× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 7.11× / 23.72× | 6.95× / 22.51× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.95× / 23.29× | 6.64× / 22.55× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.78× / 24.72× | 21.63× / 23.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.16× / 177.09× | 8.14× / 22.33× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 1 | 10.45× / 33.88× | 9.26× / 27.17× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 10.20× / 33.09× | 8.91× / 26.46× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 10.14× / 33.25× | 8.93× / 26.26× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 0 | 18.63× / 36.37× | 17.90× / 36.60× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 19.14× / 31.85× | 18.10× / 27.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 11.51× / 26.54× | 11.66× / 26.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.44× / 12.27× | 6.46× / 12.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.38× / 30.86× | 10.50× / 30.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.81× / 17.11× | 3.80× / 16.14× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.67× / 12.29× | 3.71× / 12.18× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 6.96× / 23.03× | 6.98× / 23.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 6.96× / 20.77× | 6.94× / 20.46× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.54× / 15.67× | 16.38× / 14.47× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.33× / 3.01× | 2.37× / 3.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.20× / 5.04× | 2.34× / 5.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.87× | 1.46× / 5.87× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.41× / 5.78× | 1.43× / 5.74× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.47× / 5.34× | 1.50× / 5.50× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.59× / 16.78× | 3.74× / 17.58× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.85× / 7.06× | 1.92× / 7.02× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.33× / 18.59× | 9.42× / 18.54× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.79× / 17.65× | 9.65× / 18.06× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 5.70× / 13.03× | 5.77× / 13.51× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.31× / 31.19× | 7.48× / 25.03× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 1.80× / 10.07× | 1.97× / 11.86× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 2.55× / 10.94× | 2.82× / 11.79× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 1.81× / 11.01× | 1.96× / 11.72× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 2.65× / 11.45× | 2.82× / 11.96× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 1.39× / 4.42× | 1.54× / 4.57× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 2.06× / 8.62× | 2.25× / 9.31× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.31× / 9.81× | 1.44× / 10.55× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 1.74× / 6.17× | 1.91× / 6.77× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 1.39× / 3.99× | 1.48× / 4.44× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 13.03× / 27.45× | 12.46× / 25.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.35× / 1.50× | 2.37× / 1.53× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.49× / 15.71× | 15.26× / 15.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.43× / 26.82× | 16.03× / 25.37× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.68× / 35.35× | 8.62× / 22.23× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 14.91× / 28.03× | 14.66× / 26.50× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.68× / 28.23× | 6.59× / 23.86× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.07× / 30.57× | 7.62× / 25.69× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 1 | 11.06× / 33.80× | 9.75× / 27.53× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 10.06× / 32.95× | 8.84× / 26.36× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 10.09× / 33.09× | 8.95× / 26.39× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.72× / 23.22× | 11.72× / 23.30× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 5.02× / 24.89× | 5.07× / 23.04× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.79× / 30.76× | 8.76× / 26.23× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 14.84× / 30.59× | 15.08× / 28.65× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.31× / 30.25× | 15.42× / 28.92× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.43× / 26.78× | 4.73× / 24.32× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 15.87× / 37.93× | 14.67× / 33.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 9.25× / 30.61× | 9.08× / 29.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 16.96× / 42.70× | 14.85× / 34.45× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.76× / 32.07× | 8.61× / 25.29× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.96× / 24.85× | 6.54× / 22.76× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.52× / 32.66× | 8.55× / 26.16× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.46× / — | 9.09× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.34× / 35.37× | 9.20× / 27.74× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.56× / 24.26× | 7.15× / 22.27× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.75× / 36.46× | 9.88× / 28.97× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 14.96× / 32.58× | 13.11× / 28.86× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 6.83× / 40.35× | 6.87× / 33.00× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.66× / — | 3.98× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.40× / 35.21× | 6.23× / 27.47× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 10.00× / 32.77× | 9.34× / 25.99× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.83× / 23.05× | 7.40× / 22.08× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 2.01× / 2.55× | 2.03× / 2.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 8.07× / 32.81× | 7.28× / 26.27× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.26× / 1.26× | 1.28× / 1.30× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 18.64× / 38.50× | 18.38× / 31.58× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 3 | 50.00× / 133.30× | 41.73× / 98.44× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 44.86× / 74.72× | 36.72× / 72.66× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 40.71× / 70.89× | 33.63× / 67.28× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 42.08× / 72.40× | 35.20× / 69.04× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 47.72× / 99.80× | 40.20× / 90.91× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 42.49× / 66.61× | 35.36× / 64.86× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 41.16× / 67.81× | 34.01× / 65.12× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.56× / 14.77× | 3.54× / 15.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 3.00× / 16.01× | 3.00× / 15.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 15.93× / 30.90× | 15.09× / 29.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.87× / 28.64× | 15.37× / 28.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 7.05× / 11.12× | 6.96× / 11.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 15.21× / 27.49× | 14.97× / 26.58× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 14.90× / 22.49× | 14.63× / 22.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 15.23× / 22.01× | 14.94× / 22.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 38.80× / 65.60× | 32.09× / 62.91× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 19.97× / 58.85× | 19.92× / 51.18× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 17.88× / 27.87× | 18.36× / 22.95× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.38× / 30.12× | 7.66× / 25.61× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.85× / 30.79× | 7.46× / 24.99× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.34× / 5.75× | 1.41× / 5.69× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.46× / 5.49× | 1.53× / 5.45× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 3.53× | 1.39× / 3.64× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.51× / 29.45× | 15.80× / 28.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.67× / 28.87× | 15.21× / 27.64× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 14.45× / 28.83× | 15.01× / 27.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 1.00× / 1.01× | 1.03× / 1.01× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.39× / 5.65× | 1.41× / 5.59× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.46× / 5.38× | 1.50× / 5.39× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.55× | 1.42× / 3.65× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.44× / 11.62× | 5.71× / 12.15× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 13.54× / 20.08× | 12.60× / 19.18× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.93× / — | 7.34× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.94× / 27.91× | 6.65× / 24.28× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.41× / 3.09× | 1.46× / 3.22× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.34× / 2.80× | 1.35× / 2.94× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.83× / 34.59× | 13.55× / 29.46× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.29× / 37.33× | 8.11× / 34.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 3.95× / 32.82× | 3.93× / 32.27× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 6.94× / 28.01× | 7.14× / 25.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.68× / 16.86× | 6.76× / 16.57× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.75× / 16.81× | 6.90× / 16.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 6.80× / 16.71× | 6.24× / 16.38× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 6.83× / 16.82× | 6.87× / 16.98× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 6.03× / 11.51× | 5.97× / 12.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.13× / 11.78× | 6.17× / 11.97× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.93× / 28.02× | 7.03× / 25.28× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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

The existing root tests cover **93.66%** of runtime statements. The union with the new upstream and core tests covers **94.09%** (23 additional statements out of 5430). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/timezone/invalid/AllIssues | 8454.00 | 1.01× | 5 | True |
| Rules/timezone/valid/AllIssues | 8014.00 | 1.03× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 2888.00 | 0.24× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1085.00 | 0.43× | 0 | False |
| Rules/btc_addr/valid/AllIssues | 542.80 | 2.54× | 0 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 516.00 | 1.30× | 0 | False |
| Rules/json/invalid/AllIssues | 381.60 | 1.53× | 9 | False |
| Core/recursive/invalid/AllIssues | 244.90 | 10.96× | 9 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 351.80 | 2.36× | 0 | False |
| TestKeysCustomValidation/invalid/AllIssues | 187.10 | 80.89× | 3 | False |
| TestKeys/invalid/AllIssues | 123.60 | 12.52× | 1 | False |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 118.30 | 2.69× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 117.10 | 9.06× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 98.33 | 49.59× | 2 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 87.01 | 8.56× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 81.86 | 10.99× | 1 | False |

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
  --date 2026-10-26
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
