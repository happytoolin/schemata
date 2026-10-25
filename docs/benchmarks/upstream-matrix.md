# Upstream validator support and speed matrix

Recorded 2026-10-25. Upstream: go-playground/validator v10.30.5.

The adapter runs **3925 cases across 189 upstream tag names** from 266 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 1985 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 540 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 1009 | 1081 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 391 | 421 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 294 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 256 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 165 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**3838 runnable cases agree on acceptance.** 26 cases have fixed acceptance differences. 61 cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. 275 further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. Rejection checks are not runnable cases. 145 entries are not applicable, because they have no Velo form. 8 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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

Type rules instead of tag aliases removes 46 runnable cases. Velo has no tag aliases now. A VeloTag method gives the rules of a named type, so the inventory marks these cases not applicable.

### Time rule gains

These counts compare this report with the last saved milestone. Complete structs appear in the totals above. Derived entries retain their projected tag and are grouped by its first rule.

| Rule | Added variable calls | Added field groups | Added isolated rules |
|---|---:|---:|---:|
| eqfield | 0 | 1 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Generation checks and not-applicable entries are outside this feature ranking. The inventory retains each reason. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Named and sized map key types | 1 | 1 | 1 | 0 | 1 |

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
| any/duplicates | 124.40 | 973.70 | 7.83× | 0 / 24 |
| any/invalid | 117.70 | 2241.00 | 19.04× | 2 / 60 |
| any/nil | 7.04 | 740.80 | 105.24× | 0 / 20 |
| any/valid | 129.30 | 1422.00 | 11.00× | 0 / 31 |
| dive/invalid | 20.98 | 535.20 | 25.51× | 1 / 19 |
| dive/valid | 2.77 | 343.50 | 123.92× | 0 / 11 |
| empty | 1.89 | 32.67 | 17.26× | 0 / 0 |
| integer_bounds/high | 2.28 | 274.50 | 120.34× | 0 / 8 |
| integer_bounds/low | 2.30 | 246.40 | 107.22× | 0 / 8 |
| integer_bounds/valid | 1.90 | 94.08 | 49.52× | 0 / 1 |
| length/invalid | 3.73 | 255.30 | 68.48× | 0 / 8 |
| length/valid | 4.92 | 83.09 | 16.87× | 0 / 1 |
| multiple_rules/valid | 4.41 | 125.80 | 28.51× | 0 / 1 |
| nested/invalid | 3.79 | 708.00 | 186.71× | 0 / 21 |
| nested/nil | 2.35 | 209.20 | 89.21× | 0 / 6 |
| nested/valid | 2.27 | 307.20 | 135.27× | 0 / 8 |
| pointer_collections/elements | 29.13 | 718.70 | 24.67× | 1 / 21 |
| pointer_collections/invalid | 71.46 | 1208.00 | 16.90× | 2 / 37 |
| pointer_collections/nil | 3.01 | 223.00 | 74.09× | 0 / 6 |
| pointer_collections/valid | 27.48 | 771.00 | 28.06× | 0 / 21 |
| recursive/invalid | 254.40 | 2917.00 | 11.47× | 9 / 76 |
| recursive/valid | 87.29 | 1177.00 | 13.48× | 2 / 25 |
| required_pointers/nil | 3.51 | 522.20 | 148.61× | 0 / 16 |
| required_pointers/zero | 2.01 | 201.60 | 100.10× | 0 / 6 |
| required_slice/nil | 2.40 | 249.20 | 103.88× | 0 / 8 |
| required_slice/valid | 1.86 | 81.02 | 43.63× | 0 / 1 |
| required_values/invalid | 3.56 | 649.20 | 182.51× | 0 / 22 |
| required_values/valid | 2.00 | 151.30 | 75.46× | 0 / 3 |
| siblings/invalid | 2.43 | 330.30 | 135.87× | 0 / 11 |
| siblings/valid | 1.85 | 160.10 | 86.31× | 0 / 4 |
| slice_bounds/empty | 2.31 | 260.70 | 112.66× | 0 / 8 |
| slice_bounds/long | 2.31 | 281.20 | 121.57× | 0 / 8 |
| slice_bounds/valid | 1.86 | 103.70 | 55.63× | 0 / 1 |
| string_bounds/empty | 3.35 | 256.70 | 76.70× | 0 / 8 |
| string_bounds/long | 6.53 | 288.30 | 44.18× | 0 / 8 |
| string_bounds/valid | 4.81 | 101.50 | 21.11× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| StructValidationTestStructReturnValidationErrors/invalid/AllIssues | 6.83 | 381.40 | 55.83× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors/invalid/Check | 4.86 | 222.20 | 45.74× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors/valid/AllIssues | 6.04 | 91.34 | 15.12× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors/valid/Check | 4.84 | 86.22 | 17.80× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/invalid/AllIssues | 6.86 | 380.30 | 55.42× | 0 / 12 |
| StructValidationTestStructReturnValidationErrors2/invalid/Check | 4.90 | 223.10 | 45.55× | 0 / 7 |
| StructValidationTestStructReturnValidationErrors2/valid/AllIssues | 6.03 | 91.24 | 15.13× | 0 / 1 |
| StructValidationTestStructReturnValidationErrors2/valid/Check | 4.84 | 85.81 | 17.72× | 0 / 1 |
| TestAbilityToValidateNils/invalid/AllIssues | 6.92 | 12509.00 | 1808.18× | 0 / 228 |
| TestAbilityToValidateNils/invalid/Check | 4.89 | 12505.00 | 2557.78× | 0 / 223 |
| TestAbilityToValidateNils/valid/AllIssues | 6.07 | 12414.00 | 2044.47× | 0 / 217 |
| TestAbilityToValidateNils/valid/Check | 4.89 | 12138.00 | 2479.67× | 0 / 217 |
| TestAnonymous/invalid/AllIssues | 6.83 | 603.60 | 88.36× | 0 / 16 |
| TestAnonymous/invalid/Check | 4.97 | 378.90 | 76.18× | 0 / 10 |
| TestAnonymous/valid/AllIssues | 5.61 | 47.73 | 8.51× | 0 / 0 |
| TestAnonymous/valid/Check | 4.85 | 40.88 | 8.42× | 0 / 0 |
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.89 | 427.10 | 62.00× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.92 | 272.40 | 55.42× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.61 | 139.90 | 24.94× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.81 | 136.90 | 28.47× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 74.01 | 2430.00 | 32.83× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.14 | 1630.00 | 317.00× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.01 | 784.50 | 30.16× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 5.00 | 538.40 | 107.57× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.83 | 345.00 | 50.54× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.89 | 203.70 | 41.65× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.04 | 69.79 | 11.56× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.86 | 64.05 | 13.17× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.74 | 367.40 | 47.44× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.93 | 225.70 | 38.04× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.12 | 93.94 | 13.19× | 0 / 1 |
| TestChangeTag/valid/Check | 5.94 | 89.01 | 14.98× | 0 / 1 |
| TestContainsAndExcludes/invalid/AllIssues | 11.15 | 568.30 | 50.97× | 0 / 17 |
| TestContainsAndExcludes/invalid/Check | 7.16 | 426.60 | 59.55× | 0 / 12 |
| TestContainsAnyValidation/invalid/AllIssues | 25.38 | 429.80 | 16.93× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.83 | 285.60 | 11.50× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 17.51 | 153.30 | 8.75× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 16.70 | 150.20 | 8.99× | 0 / 3 |
| TestContainsRuneValidation/invalid/AllIssues | 7.83 | 416.60 | 53.20× | 0 / 14 |
| TestContainsRuneValidation/invalid/Check | 6.77 | 271.90 | 40.17× | 0 / 9 |
| TestContainsRuneValidation/valid/AllIssues | 7.44 | 143.60 | 19.30× | 0 / 3 |
| TestContainsRuneValidation/valid/Check | 6.79 | 138.50 | 20.39× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.86 | 410.20 | 52.21× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.79 | 268.80 | 39.59× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.65 | 138.50 | 18.10× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.81 | 134.60 | 19.75× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.12 | 595.50 | 83.68× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.30 | 447.30 | 84.40× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.29 | 268.40 | 42.64× | 0 / 5 |
| TestCrossStructEqFieldValidation/valid/Check | 5.26 | 264.20 | 50.19× | 0 / 5 |
| TestCrossStructGtFieldValidation/invalid/AllIssues | 8.06 | 1485.00 | 184.13× | 0 / 42 |
| TestCrossStructGtFieldValidation/invalid/Check | 5.36 | 1100.00 | 205.30× | 0 / 28 |
| TestCrossStructGtFieldValidation/valid/AllIssues | 6.60 | 717.60 | 108.66× | 0 / 14 |
| TestCrossStructGtFieldValidation/valid/Check | 5.49 | 723.60 | 131.92× | 0 / 14 |
| TestCrossStructGteFieldValidation/invalid/AllIssues | 9.26 | 2011.00 | 217.17× | 0 / 54 |
| TestCrossStructGteFieldValidation/invalid/Check | 5.61 | 1451.00 | 258.78× | 0 / 37 |
| TestCrossStructGteFieldValidation/valid/AllIssues | 7.31 | 820.00 | 112.19× | 0 / 16 |
| TestCrossStructGteFieldValidation/valid/Check | 6.15 | 831.90 | 135.33× | 0 / 16 |
| TestCrossStructLtFieldValidation/invalid/AllIssues | 8.10 | 1506.00 | 185.86× | 0 / 42 |
| TestCrossStructLtFieldValidation/invalid/Check | 5.38 | 1096.00 | 203.64× | 0 / 28 |
| TestCrossStructLtFieldValidation/valid/AllIssues | 6.76 | 701.30 | 103.73× | 0 / 14 |
| TestCrossStructLtFieldValidation/valid/Check | 5.44 | 706.30 | 129.93× | 0 / 14 |
| TestCrossStructLteFieldValidation/invalid/AllIssues | 9.15 | 1976.00 | 216.03× | 0 / 54 |
| TestCrossStructLteFieldValidation/invalid/Check | 5.54 | 1425.00 | 256.99× | 0 / 37 |
| TestCrossStructLteFieldValidation/valid/AllIssues | 6.98 | 821.20 | 117.60× | 0 / 16 |
| TestCrossStructLteFieldValidation/valid/Check | 5.67 | 825.90 | 145.74× | 0 / 16 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.17 | 631.00 | 88.05× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.39 | 461.40 | 85.65× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.36 | 275.90 | 43.39× | 0 / 5 |
| TestCrossStructNeFieldValidation/valid/Check | 5.17 | 275.00 | 53.21× | 0 / 5 |
| TestCustomFieldName/invalid/AllIssues | 8.29 | 1243.00 | 149.89× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.99 | 727.30 | 145.75× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.58 | 64.51 | 11.55× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.80 | 59.75 | 12.44× | 0 / 0 |
| TestDurationType/valid/AllIssues | 6.17 | 111.20 | 18.03× | 0 / 1 |
| TestDurationType/valid/Check | 4.90 | 105.60 | 21.55× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.81 | 406.40 | 59.69× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.08 | 269.20 | 52.99× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.06 | 139.60 | 23.04× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.03 | 132.40 | 26.32× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.83 | 406.10 | 59.50× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.04 | 269.00 | 53.32× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 6.05 | 138.20 | 22.83× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.10 | 130.80 | 25.66× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.86 | 617.20 | 89.92× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.03 | 465.90 | 92.64× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.07 | 290.10 | 47.78× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.01 | 284.00 | 56.66× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.80 | 557.80 | 81.99× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.98 | 409.90 | 82.24× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.07 | 249.70 | 41.11× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.93 | 240.50 | 48.82× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.08 | 3070.00 | 304.56× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.94 | 2820.00 | 570.62× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.55 | 2112.00 | 322.54× | 0 / 32 |
| TestExcludedWith/valid/Check | 4.98 | 2084.00 | 418.73× | 0 / 32 |
| TestExcludedWithAll/invalid/AllIssues | 10.39 | 3926.00 | 377.86× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.98 | 3690.00 | 741.11× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.82 | 2588.00 | 379.36× | 0 / 38 |
| TestExcludedWithAll/valid/Check | 5.14 | 2534.00 | 493.00× | 0 / 38 |
| TestExcludedWithout/invalid/AllIssues | 10.73 | 3156.00 | 294.13× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.96 | 2930.00 | 591.20× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.45 | 1771.00 | 274.79× | 0 / 30 |
| TestExcludedWithout/valid/Check | 4.96 | 1740.00 | 350.59× | 0 / 30 |
| TestExcludedWithoutAll/invalid/AllIssues | 10.97 | 4069.00 | 370.92× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.99 | 3819.00 | 765.02× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.46 | 1891.00 | 292.72× | 0 / 33 |
| TestExcludedWithoutAll/valid/Check | 5.13 | 1881.00 | 366.67× | 0 / 33 |
| TestExcludesAllValidation/invalid/AllIssues | 18.16 | 428.70 | 23.61× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 17.03 | 288.30 | 16.93× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.51 | 157.60 | 6.43× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.28 | 151.40 | 6.24× | 0 / 3 |
| TestExcludesRuneValidation/invalid/AllIssues | 7.92 | 414.80 | 52.34× | 0 / 14 |
| TestExcludesRuneValidation/invalid/Check | 6.82 | 277.40 | 40.66× | 0 / 9 |
| TestExcludesRuneValidation/valid/AllIssues | 7.66 | 142.90 | 18.66× | 0 / 3 |
| TestExcludesRuneValidation/valid/Check | 6.79 | 136.60 | 20.13× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.93 | 414.90 | 52.32× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.76 | 270.50 | 40.04× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.73 | 139.80 | 18.09× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.75 | 132.30 | 19.60× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.82 | 334.30 | 49.02× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.86 | 177.30 | 36.45× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.04 | 84.54 | 14.01× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.86 | 78.87 | 16.24× | 0 / 2 |
| TestFieldContains/invalid/AllIssues | 8.04 | 470.80 | 58.57× | 0 / 15 |
| TestFieldContains/invalid/Check | 6.75 | 330.50 | 48.93× | 0 / 10 |
| TestFieldContains/valid/AllIssues | 7.83 | 198.60 | 25.36× | 0 / 4 |
| TestFieldContains/valid/Check | 6.76 | 193.30 | 28.57× | 0 / 4 |
| TestFieldExcludes/invalid/AllIssues | 8.10 | 470.70 | 58.11× | 0 / 15 |
| TestFieldExcludes/invalid/Check | 6.75 | 329.70 | 48.84× | 0 / 10 |
| TestFieldExcludes/valid/AllIssues | 7.82 | 198.90 | 25.44× | 0 / 4 |
| TestFieldExcludes/valid/Check | 6.78 | 194.20 | 28.63× | 0 / 4 |
| TestGtField/invalid/AllIssues | 15.32 | 536.50 | 35.02× | 0 / 16 |
| TestGtField/invalid/Check | 13.52 | 393.60 | 29.11× | 0 / 11 |
| TestGtField/valid/AllIssues | 14.92 | 241.60 | 16.19× | 0 / 4 |
| TestGtField/valid/Check | 13.51 | 237.30 | 17.56× | 0 / 4 |
| TestGteField/invalid/AllIssues | 17.33 | 555.00 | 32.03× | 0 / 16 |
| TestGteField/invalid/Check | 15.15 | 399.60 | 26.38× | 0 / 11 |
| TestGteField/valid/AllIssues | 13.62 | 241.10 | 17.70× | 0 / 4 |
| TestGteField/valid/Check | 12.27 | 242.20 | 19.74× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 42.58 | 1225.00 | 28.77× | 1 / 35 |
| TestInterfaceErrValidation/invalid/Check | 9.91 | 833.90 | 84.17× | 0 / 24 |
| TestInterfaceErrValidation/valid/AllIssues | 5.56 | 129.30 | 23.25× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.78 | 125.70 | 26.29× | 0 / 3 |
| TestIsDefault/invalid/AllIssues | 6.81 | 402.10 | 59.05× | 0 / 13 |
| TestIsDefault/invalid/Check | 4.88 | 260.10 | 53.31× | 0 / 8 |
| TestIsDefault/valid/AllIssues | 6.05 | 127.70 | 21.09× | 0 / 1 |
| TestIsDefault/valid/Check | 4.88 | 125.30 | 25.68× | 0 / 1 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.09 | 492.90 | 69.56× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.23 | 342.10 | 65.36× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.30 | 200.30 | 31.79× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.23 | 196.30 | 37.53× | 0 / 4 |
| TestIsEqFieldValidationWithAliasTime/valid/AllIssues | 6.90 | 487.80 | 70.70× | 0 / 6 |
| TestIsEqFieldValidationWithAliasTime/valid/Check | 5.72 | 486.20 | 85.03× | 0 / 6 |
| TestIsEqValidation/invalid/AllIssues | 6.82 | 366.10 | 53.70× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.98 | 222.30 | 44.66× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.06 | 88.70 | 14.65× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.87 | 81.03 | 16.63× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 13.88 | 406.90 | 29.32× | 0 / 12 |
| TestIsGt/invalid/Check | 12.59 | 255.80 | 20.32× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.31 | 115.00 | 8.64× | 0 / 1 |
| TestIsGt/valid/Check | 12.42 | 108.80 | 8.76× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.72 | 409.20 | 23.09× | 0 / 12 |
| TestIsGte/invalid/Check | 17.32 | 272.50 | 15.73× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.67 | 108.60 | 9.31× | 0 / 1 |
| TestIsGte/valid/Check | 10.80 | 106.70 | 9.88× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 13.97 | 409.90 | 29.34× | 0 / 12 |
| TestIsLt/invalid/Check | 12.61 | 262.10 | 20.79× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.38 | 119.70 | 8.95× | 0 / 1 |
| TestIsLt/valid/Check | 12.50 | 112.00 | 8.96× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.75 | 416.00 | 23.44× | 0 / 12 |
| TestIsLte/invalid/Check | 17.03 | 276.40 | 16.23× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.62 | 118.80 | 10.22× | 0 / 1 |
| TestIsLte/valid/Check | 10.48 | 108.80 | 10.38× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.12 | 489.70 | 68.73× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.31 | 357.00 | 67.24× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.29 | 191.00 | 30.38× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 5.08 | 184.10 | 36.28× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.82 | 369.10 | 54.11× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.87 | 221.30 | 45.47× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.92 | 91.94 | 15.54× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.83 | 88.89 | 18.42× | 0 / 1 |
| TestKeyOrs/invalid/AllIssues | 43.11 | 608.60 | 14.12× | 0 / 15 |
| TestKeyOrs/invalid/Check | 17.38 | 556.50 | 32.02× | 0 / 14 |
| TestKeyOrs/valid/AllIssues | 31.39 | 366.60 | 11.68× | 0 / 8 |
| TestKeyOrs/valid/Check | 30.08 | 359.20 | 11.94× | 0 / 8 |
| TestKeys/invalid/AllIssues | 123.20 | 1556.00 | 12.63× | 1 / 38 |
| TestKeys/invalid/Check | 21.34 | 1436.00 | 67.29× | 0 / 37 |
| TestKeys/valid/AllIssues | 79.65 | 938.50 | 11.78× | 0 / 22 |
| TestKeys/valid/Check | 80.78 | 929.40 | 11.51× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.82 | 369.50 | 54.19× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.92 | 220.00 | 44.72× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 6.06 | 87.90 | 14.50× | 0 / 1 |
| TestLenValidation/valid/Check | 4.88 | 81.71 | 16.74× | 0 / 1 |
| TestLookup/valid/AllIssues | 6.10 | 330.80 | 54.27× | 0 / 8 |
| TestLookup/valid/Check | 4.93 | 338.10 | 68.59× | 0 / 8 |
| TestLtField/invalid/AllIssues | 15.28 | 533.50 | 34.91× | 0 / 16 |
| TestLtField/invalid/Check | 8.87 | 386.40 | 43.57× | 0 / 11 |
| TestLtField/valid/AllIssues | 14.93 | 240.70 | 16.12× | 0 / 4 |
| TestLtField/valid/Check | 13.58 | 238.40 | 17.56× | 0 / 4 |
| TestLteField/invalid/AllIssues | 17.11 | 553.20 | 32.33× | 0 / 16 |
| TestLteField/invalid/Check | 9.72 | 407.30 | 41.91× | 0 / 11 |
| TestLteField/valid/AllIssues | 13.69 | 242.00 | 17.68× | 0 / 4 |
| TestLteField/valid/Check | 12.27 | 240.80 | 19.63× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 79.04 | 905.70 | 11.46× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 32.02 | 848.30 | 26.49× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 42.94 | 846.90 | 19.72× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 35.95 | 855.10 | 23.79× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 32.14 | 308.60 | 9.60× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.42 | 305.10 | 9.41× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 59.83 | 485.40 | 8.11× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 28.71 | 449.00 | 15.64× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 31.97 | 319.70 | 10.00× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.07 | 321.40 | 10.34× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 7.67 | 94.84 | 12.37× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.47 | 90.26 | 12.08× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 88.54 | 758.20 | 8.56× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.52 | 707.60 | 24.81× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 56.04 | 572.20 | 10.21× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.05 | 568.90 | 9.80× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 38.21 | 452.60 | 11.85× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.50 | 403.90 | 14.69× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 32.50 | 279.30 | 8.59× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.14 | 273.20 | 8.77× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 61.94 | 571.90 | 9.23× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.14 | 514.20 | 18.27× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 35.29 | 333.80 | 9.46× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 35.53 | 323.30 | 9.10× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 28.87 | 250.80 | 8.69× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 29.72 | 247.90 | 8.34× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 58.36 | 467.30 | 8.01× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.85 | 415.40 | 14.92× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 33.06 | 298.90 | 9.04× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 30.93 | 288.30 | 9.32× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 61.71 | 507.90 | 8.23× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 29.36 | 453.70 | 15.45× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 65.08 | 553.00 | 8.50× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 31.34 | 502.40 | 16.03× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 33.35 | 365.40 | 10.96× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 32.55 | 352.30 | 10.82× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 65.00 | 791.80 | 12.18× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 29.63 | 752.80 | 25.41× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 57.12 | 512.40 | 8.97× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.31 | 457.70 | 17.40× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 79.07 | 800.20 | 10.12× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 34.86 | 749.60 | 21.50× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 58.88 | 530.50 | 9.01× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 27.71 | 474.40 | 17.12× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.82 | 384.60 | 56.43× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.86 | 230.50 | 47.44× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 6.02 | 96.29 | 15.99× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.86 | 94.24 | 19.38× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.83 | 403.60 | 59.11× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.91 | 242.90 | 49.52× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 6.14 | 113.40 | 18.48× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.88 | 105.40 | 21.58× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.84 | 378.30 | 55.32× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.86 | 223.90 | 46.03× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.04 | 91.66 | 15.16× | 0 / 1 |
| TestMinValidation/valid/Check | 4.88 | 87.67 | 17.96× | 0 / 1 |
| TestMultiOrOperatorGroup/invalid/AllIssues | 6.85 | 439.10 | 64.09× | 0 / 13 |
| TestMultiOrOperatorGroup/invalid/Check | 4.91 | 295.10 | 60.09× | 0 / 8 |
| TestMultiOrOperatorGroup/valid/AllIssues | 6.00 | 123.70 | 20.61× | 0 / 1 |
| TestMultiOrOperatorGroup/valid/Check | 4.88 | 120.90 | 24.75× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 29.13 | 1048.00 | 35.98× | 1 / 27 |
| TestNameNamespace/invalid/Check | 5.02 | 600.40 | 119.67× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.62 | 445.40 | 67.27× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.97 | 434.10 | 87.29× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.93 | 8727.00 | 1258.94× | 0 / 159 |
| TestNestedStructValidation/invalid/Check | 5.09 | 8679.00 | 1704.10× | 0 / 154 |
| TestNestedStructValidation/valid/AllIssues | 6.07 | 3364.00 | 554.02× | 0 / 53 |
| TestNestedStructValidation/valid/Check | 4.96 | 3081.00 | 620.67× | 0 / 53 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.83 | 330.00 | 48.30× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.89 | 182.80 | 37.36× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.74 | 115.30 | 20.07× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.80 | 108.20 | 22.54× | 0 / 1 |
| TestNoStructLevelValidation/invalid/AllIssues | 7.39 | 720.30 | 97.44× | 0 / 21 |
| TestNoStructLevelValidation/invalid/Check | 4.88 | 350.00 | 71.79× | 0 / 11 |
| TestNoStructLevelValidation/valid/AllIssues | 6.06 | 162.10 | 26.76× | 0 / 3 |
| TestNoStructLevelValidation/valid/Check | 4.87 | 156.20 | 32.11× | 0 / 3 |
| TestOmitNilAndRequired/valid/AllIssues | 53.47 | 390.60 | 7.31× | 0 / 5 |
| TestOmitNilAndRequired/valid/Check | 52.39 | 388.80 | 7.42× | 0 / 5 |
| TestOmitZero/invalid/AllIssues | 8.87 | 450.00 | 50.74× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.08 | 299.50 | 42.31× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.57 | 147.00 | 7.92× | 0 / 1 |
| TestOmitZero/valid/Check | 17.64 | 145.10 | 8.23× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.88 | 271.80 | 39.50× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.97 | 225.60 | 45.42× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 6.07 | 74.38 | 12.25× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.95 | 69.92 | 14.12× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.89 | 391.20 | 56.77× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.86 | 250.30 | 51.51× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.06 | 105.50 | 17.40× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.86 | 101.30 | 20.84× | 0 / 1 |
| TestOrTag/invalid/AllIssues | 8.23 | 455.00 | 55.29× | 0 / 13 |
| TestOrTag/invalid/Check | 6.70 | 319.30 | 47.64× | 0 / 8 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.84 | 425.10 | 62.18× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.97 | 266.20 | 53.60× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 6.01 | 56.37 | 9.38× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.86 | 50.88 | 10.47× | 0 / 0 |
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 354.30 | 833.40 | 2.35× | 0 / 15 |
| TestPostCodeByIso3166Alpha2Field/invalid/Check | 353.90 | 691.10 | 1.95× | 0 / 10 |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 120.10 | 322.90 | 2.69× | 0 / 4 |
| TestPostCodeByIso3166Alpha2Field/valid/Check | 117.40 | 320.30 | 2.73× | 0 / 4 |
| TestPrivateFieldsStruct/invalid/AllIssues | 13.59 | 904.10 | 66.53× | 0 / 29 |
| TestPrivateFieldsStruct/invalid/Check | 7.33 | 536.80 | 73.19× | 0 / 15 |
| TestRegisterStructValidationMapRules/invalid/AllIssues | 6.96 | 397.50 | 57.12× | 0 / 12 |
| TestRegisterStructValidationMapRules/invalid/Check | 4.88 | 254.10 | 52.05× | 0 / 7 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 6.09 | 130.80 | 21.46× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.88 | 129.20 | 26.46× | 0 / 2 |
| TestRequired/invalid/AllIssues | 6.81 | 321.50 | 47.20× | 0 / 10 |
| TestRequired/invalid/Check | 4.88 | 178.00 | 36.45× | 0 / 5 |
| TestRequiredIf/invalid/AllIssues | 9.73 | 3092.00 | 317.91× | 0 / 50 |
| TestRequiredIf/invalid/Check | 4.97 | 2807.00 | 564.22× | 0 / 49 |
| TestRequiredIf/valid/AllIssues | 6.99 | 2397.00 | 342.77× | 0 / 31 |
| TestRequiredIf/valid/Check | 6.13 | 2381.00 | 388.61× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.84 | 654.50 | 95.69× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 5.09 | 500.70 | 98.31× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 6.86 | 663.60 | 96.81× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 4.92 | 523.40 | 106.30× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 6.05 | 392.40 | 64.84× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 4.90 | 382.30 | 78.04× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.86 | 482.80 | 70.43× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.88 | 446.80 | 91.48× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 6.08 | 301.30 | 49.60× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 5.00 | 296.80 | 59.35× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 6.84 | 619.40 | 90.50× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 4.87 | 483.20 | 99.20× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 6.04 | 345.60 | 57.24× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 4.93 | 340.80 | 69.13× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 6.78 | 343.00 | 50.58× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.86 | 206.20 | 42.43× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.08 | 89.62 | 14.75× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.86 | 84.72 | 17.42× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 7.69 | 1563.00 | 203.20× | 0 / 31 |
| TestRequiredUnless/invalid/Check | 5.04 | 1406.00 | 279.25× | 0 / 28 |
| TestRequiredUnless/valid/AllIssues | 6.41 | 986.50 | 154.00× | 0 / 14 |
| TestRequiredUnless/valid/Check | 5.08 | 967.50 | 190.27× | 0 / 14 |
| TestRequiredWith/invalid/AllIssues | 9.46 | 2895.00 | 305.93× | 0 / 55 |
| TestRequiredWith/invalid/Check | 5.04 | 2751.00 | 545.94× | 0 / 54 |
| TestRequiredWithAll/invalid/AllIssues | 8.97 | 3068.00 | 342.07× | 0 / 57 |
| TestRequiredWithAll/invalid/Check | 5.03 | 2881.00 | 573.22× | 0 / 56 |
| TestRequiredWithAll/valid/AllIssues | 6.56 | 1977.00 | 301.51× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.35 | 1959.00 | 366.10× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.69 | 1696.00 | 195.28× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.62 | 1524.00 | 271.03× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.26 | 686.10 | 94.44× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.09 | 672.60 | 110.50× | 0 / 11 |
| TestRequiredWithoutAll/invalid/AllIssues | 8.06 | 1894.00 | 234.84× | 0 / 36 |
| TestRequiredWithoutAll/invalid/Check | 4.91 | 1796.00 | 366.08× | 0 / 35 |
| TestRequiredWithoutAll/valid/AllIssues | 6.43 | 1157.00 | 179.94× | 0 / 19 |
| TestRequiredWithoutAll/valid/Check | 5.01 | 1159.00 | 231.38× | 0 / 19 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.07 | 304.70 | 50.24× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.99 | 305.50 | 61.20× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.08 | 304.20 | 50.02× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.95 | 300.10 | 60.59× | 0 / 8 |
| TestSQLValueValidation/valid/AllIssues | 5.61 | 12386.00 | 2207.45× | 0 / 211 |
| TestSQLValueValidation/valid/Check | 4.82 | 12119.00 | 2516.40× | 0 / 211 |
| TestSkipUnless/invalid/AllIssues | 7.38 | 1709.00 | 231.54× | 0 / 30 |
| TestSkipUnless/invalid/Check | 5.12 | 1621.00 | 316.73× | 0 / 27 |
| TestSkipUnless/valid/AllIssues | 6.50 | 2394.00 | 368.36× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.58 | 2411.00 | 432.00× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.81 | 407.40 | 59.84× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.95 | 274.20 | 55.44× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 6.05 | 139.30 | 23.02× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.89 | 130.00 | 26.60× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.80 | 400.70 | 58.90× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.86 | 268.90 | 55.28× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 6.02 | 139.40 | 23.16× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.93 | 132.40 | 26.84× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.41 | 1974.00 | 209.82× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.86 | 1168.00 | 240.48× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.38 | 327.50 | 51.31× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.12 | 337.60 | 65.91× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.53 | 3125.00 | 271.03× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.85 | 1751.00 | 361.03× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.48 | 432.60 | 66.77× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.97 | 428.90 | 86.28× | 0 / 10 |
| TestStructLevelInvalidError/invalid/AllIssues | 6.85 | 11733.00 | 1713.35× | 0 / 224 |
| TestStructLevelInvalidError/invalid/Check | 4.79 | 12182.00 | 2540.56× | 0 / 219 |
| TestStructLevelReturnValidationErrors/invalid/AllIssues | 36.89 | 14409.00 | 390.59× | 1 / 257 |
| TestStructLevelReturnValidationErrors/invalid/Check | 5.32 | 14365.00 | 2702.73× | 0 / 242 |
| TestStructLevelReturnValidationErrors/valid/AllIssues | 7.29 | 13315.00 | 1825.72× | 0 / 228 |
| TestStructLevelReturnValidationErrors/valid/Check | 6.57 | 12706.00 | 1934.83× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/AllIssues | 36.12 | 14380.00 | 398.12× | 1 / 257 |
| TestStructLevelReturnValidationErrorsWithJSON/invalid/Check | 5.31 | 14234.00 | 2682.12× | 0 / 242 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/AllIssues | 7.31 | 13892.00 | 1900.67× | 0 / 228 |
| TestStructLevelReturnValidationErrorsWithJSON/valid/Check | 6.62 | 13835.00 | 2088.30× | 0 / 228 |
| TestStructLevelValidations/invalid/AllIssues | 6.89 | 12575.00 | 1823.79× | 0 / 227 |
| TestStructLevelValidations/invalid/Check | 4.93 | 12447.00 | 2522.70× | 0 / 222 |
| TestStructLevelValidations/valid/AllIssues | 6.04 | 11796.00 | 1952.33× | 0 / 216 |
| TestStructLevelValidations/valid/Check | 4.95 | 11832.00 | 2391.75× | 0 / 216 |
| TestStructLevelValidationsPointerPassing/invalid/AllIssues | 6.85 | 12093.00 | 1765.66× | 0 / 227 |
| TestStructLevelValidationsPointerPassing/invalid/Check | 4.91 | 11964.00 | 2435.67× | 0 / 222 |
| TestStructOnlyValidation/invalid/AllIssues | 7.37 | 703.20 | 95.43× | 0 / 21 |
| TestStructOnlyValidation/invalid/Check | 4.89 | 339.10 | 69.35× | 0 / 11 |
| TestStructOnlyValidation/valid/AllIssues | 6.04 | 198.20 | 32.79× | 0 / 3 |
| TestStructOnlyValidation/valid/Check | 4.86 | 190.50 | 39.18× | 0 / 3 |
| TestStructSliceValidation/invalid/AllIssues | 9.07 | 2039.00 | 224.73× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.86 | 1166.00 | 239.77× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.40 | 336.00 | 52.48× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.93 | 334.70 | 67.89× | 0 / 6 |
| TestStructStringValidation/invalid/AllIssues | 98.46 | 4865.00 | 49.41× | 2 / 155 |
| TestStructStringValidation/invalid/Check | 5.20 | 2770.00 | 532.28× | 0 / 82 |
| TestStructStringValidation/valid/AllIssues | 43.56 | 904.10 | 20.76× | 0 / 18 |
| TestStructStringValidation/valid/Check | 39.02 | 900.60 | 23.08× | 0 / 18 |
| TestStructUint64Validation/invalid/AllIssues | 8.81 | 1928.00 | 218.72× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 4.86 | 1065.00 | 219.18× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 6.42 | 259.20 | 40.35× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 5.04 | 257.30 | 51.08× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 119.10 | 1070.00 | 8.98× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 51.65 | 1021.00 | 19.77× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 66.31 | 864.10 | 13.03× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 64.98 | 847.10 | 13.04× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.86 | 369.30 | 53.86× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.93 | 231.40 | 46.90× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.24 | 341.40 | 47.18× | 0 / 11 |
| TestTranslations/invalid/Check | 5.37 | 206.20 | 38.41× | 0 / 6 |
| TestUnexposedStruct/valid/AllIssues | 5.59 | 79.51 | 14.23× | 0 / 1 |
| TestUnexposedStruct/valid/Check | 4.78 | 74.61 | 15.61× | 0 / 1 |
| TestUniqueValidation/invalid/AllIssues | 7.14 | 439.00 | 61.51× | 0 / 15 |
| TestUniqueValidation/invalid/Check | 5.27 | 311.30 | 59.03× | 0 / 10 |
| TestUniqueValidation/valid/AllIssues | 6.43 | 175.70 | 27.34× | 0 / 4 |
| TestUniqueValidation/valid/Check | 5.38 | 174.20 | 32.36× | 0 / 4 |
| TestUniqueValidationNilPtrSlice/invalid/AllIssues | 9.22 | 389.70 | 42.27× | 0 / 12 |
| TestUniqueValidationNilPtrSlice/invalid/Check | 7.65 | 250.60 | 32.76× | 0 / 7 |
| TestUniqueValidationNilPtrSlice/valid/AllIssues | 8.43 | 144.50 | 17.15× | 0 / 1 |
| TestUniqueValidationNilPtrSlice/valid/Check | 7.34 | 137.90 | 18.77× | 0 / 1 |
| TestValidateFn/invalid/AllIssues | 6.88 | 692.80 | 100.73× | 0 / 18 |
| TestValidateFn/invalid/Check | 5.01 | 540.00 | 107.70× | 0 / 13 |
| TestValidateFn/valid/AllIssues | 6.07 | 445.30 | 73.36× | 0 / 8 |
| TestValidateFn/valid/Check | 4.85 | 436.50 | 90.04× | 0 / 8 |
| TestValuerInterface/invalid/AllIssues | 7.77 | 460.90 | 59.35× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.88 | 266.00 | 54.55× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.06 | 192.40 | 31.73× | 0 / 3 |
| TestValuerInterface/valid/Check | 5.00 | 186.30 | 37.30× | 0 / 3 |
| Test_hostnameport_validator/invalid/AllIssues | 16.56 | 410.90 | 24.81× | 0 / 12 |
| Test_hostnameport_validator/invalid/Check | 16.37 | 269.70 | 16.48× | 0 / 7 |
| Test_hostnameport_validator/valid/AllIssues | 31.26 | 247.60 | 7.92× | 0 / 1 |
| Test_hostnameport_validator/valid/Check | 30.88 | 252.00 | 8.16× | 0 / 1 |
| Test_port_validator/invalid/AllIssues | 6.85 | 361.80 | 52.85× | 0 / 12 |
| Test_port_validator/invalid/Check | 4.83 | 215.00 | 44.53× | 0 / 7 |
| Test_port_validator/valid/AllIssues | 6.12 | 86.23 | 14.09× | 0 / 1 |
| Test_port_validator/valid/Check | 4.90 | 78.06 | 15.92× | 0 / 1 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.86 | 182.40 | 26.60× | 0 / 3 |
| eq/invalid/Check | 4.88 | 160.80 | 32.93× | 0 / 3 |
| eq/valid/AllIssues | 6.03 | 53.21 | 8.82× | 0 / 0 |
| eq/valid/Check | 4.91 | 48.77 | 9.94× | 0 / 0 |
| eqcsfield/invalid/AllIssues | 6.83 | 180.40 | 26.41× | 0 / 3 |
| eqcsfield/invalid/Check | 4.89 | 158.10 | 32.35× | 0 / 3 |
| eqcsfield/valid/AllIssues | 6.02 | 50.44 | 8.38× | 0 / 0 |
| eqcsfield/valid/Check | 4.86 | 45.34 | 9.33× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.88 | 181.50 | 26.40× | 0 / 3 |
| eqfield/invalid/Check | 4.87 | 159.90 | 32.85× | 0 / 3 |
| eqfield/valid/AllIssues | 6.04 | 50.87 | 8.42× | 0 / 0 |
| eqfield/valid/Check | 4.89 | 45.67 | 9.35× | 0 / 0 |
| gt/invalid/AllIssues | 6.86 | 184.90 | 26.94× | 0 / 3 |
| gt/invalid/Check | 4.86 | 163.20 | 33.57× | 0 / 3 |
| gt/valid/AllIssues | 6.05 | 53.19 | 8.79× | 0 / 0 |
| gt/valid/Check | 4.90 | 48.73 | 9.94× | 0 / 0 |
| gtcsfield/invalid/AllIssues | 6.83 | 179.40 | 26.29× | 0 / 3 |
| gtcsfield/invalid/Check | 4.90 | 160.60 | 32.78× | 0 / 3 |
| gtcsfield/valid/AllIssues | 5.98 | 50.03 | 8.37× | 0 / 0 |
| gtcsfield/valid/Check | 4.84 | 45.05 | 9.31× | 0 / 0 |
| gte/invalid/AllIssues | 6.84 | 182.90 | 26.76× | 0 / 3 |
| gte/invalid/Check | 4.89 | 165.50 | 33.84× | 0 / 3 |
| gte/valid/AllIssues | 6.05 | 65.25 | 10.79× | 0 / 0 |
| gte/valid/Check | 4.84 | 62.71 | 12.96× | 0 / 0 |
| gtecsfield/invalid/AllIssues | 6.78 | 180.60 | 26.63× | 0 / 3 |
| gtecsfield/invalid/Check | 4.88 | 160.10 | 32.84× | 0 / 3 |
| gtecsfield/valid/AllIssues | 6.04 | 50.13 | 8.31× | 0 / 0 |
| gtecsfield/valid/Check | 4.89 | 44.77 | 9.16× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.83 | 177.10 | 25.94× | 0 / 3 |
| gtefield/invalid/Check | 4.89 | 159.40 | 32.58× | 0 / 3 |
| gtefield/valid/AllIssues | 6.03 | 49.99 | 8.29× | 0 / 0 |
| gtefield/valid/Check | 4.88 | 44.84 | 9.19× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.90 | 178.60 | 25.89× | 0 / 3 |
| gtfield/invalid/Check | 5.10 | 161.50 | 31.65× | 0 / 3 |
| gtfield/valid/AllIssues | 6.06 | 50.59 | 8.35× | 0 / 0 |
| gtfield/valid/Check | 4.87 | 45.43 | 9.32× | 0 / 0 |
| len/invalid/AllIssues | 6.87 | 181.30 | 26.41× | 0 / 3 |
| len/invalid/Check | 4.88 | 169.50 | 34.74× | 0 / 3 |
| len/valid/AllIssues | 6.04 | 53.25 | 8.81× | 0 / 0 |
| len/valid/Check | 4.88 | 48.92 | 10.01× | 0 / 0 |
| lt/invalid/AllIssues | 6.87 | 190.00 | 27.67× | 0 / 3 |
| lt/invalid/Check | 4.83 | 167.80 | 34.78× | 0 / 3 |
| lt/valid/AllIssues | 6.03 | 61.93 | 10.27× | 0 / 0 |
| lt/valid/Check | 4.90 | 57.59 | 11.74× | 0 / 0 |
| ltcsfield/invalid/AllIssues | 6.82 | 179.30 | 26.30× | 0 / 3 |
| ltcsfield/invalid/Check | 4.89 | 158.00 | 32.34× | 0 / 3 |
| ltcsfield/valid/AllIssues | 6.06 | 50.23 | 8.29× | 0 / 0 |
| ltcsfield/valid/Check | 4.86 | 45.09 | 9.27× | 0 / 0 |
| lte/invalid/AllIssues | 6.80 | 190.00 | 27.94× | 0 / 3 |
| lte/invalid/Check | 4.85 | 166.70 | 34.37× | 0 / 3 |
| lte/valid/AllIssues | 6.04 | 61.24 | 10.13× | 0 / 0 |
| lte/valid/Check | 4.89 | 58.16 | 11.90× | 0 / 0 |
| ltecsfield/invalid/AllIssues | 6.83 | 180.20 | 26.36× | 0 / 3 |
| ltecsfield/invalid/Check | 4.86 | 158.40 | 32.57× | 0 / 3 |
| ltecsfield/valid/AllIssues | 6.07 | 49.69 | 8.19× | 0 / 0 |
| ltecsfield/valid/Check | 4.89 | 45.09 | 9.21× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.84 | 180.50 | 26.37× | 0 / 3 |
| ltefield/invalid/Check | 4.89 | 157.90 | 32.32× | 0 / 3 |
| ltefield/valid/AllIssues | 6.03 | 50.20 | 8.32× | 0 / 0 |
| ltefield/valid/Check | 4.92 | 45.43 | 9.24× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.93 | 181.70 | 26.22× | 0 / 3 |
| ltfield/invalid/Check | 5.10 | 159.70 | 31.33× | 0 / 3 |
| ltfield/valid/AllIssues | 6.04 | 50.62 | 8.38× | 0 / 0 |
| ltfield/valid/Check | 4.91 | 45.76 | 9.33× | 0 / 0 |
| max/invalid/AllIssues | 6.92 | 194.30 | 28.10× | 0 / 3 |
| max/invalid/Check | 4.84 | 173.10 | 35.76× | 0 / 3 |
| max/valid/AllIssues | 5.99 | 63.41 | 10.58× | 0 / 0 |
| max/valid/Check | 4.82 | 59.29 | 12.29× | 0 / 0 |
| min/invalid/AllIssues | 6.91 | 196.30 | 28.40× | 0 / 3 |
| min/invalid/Check | 4.86 | 176.80 | 36.42× | 0 / 3 |
| min/valid/AllIssues | 6.56 | 65.71 | 10.02× | 0 / 0 |
| min/valid/Check | 4.88 | 61.61 | 12.62× | 0 / 0 |
| ne/invalid/AllIssues | 6.80 | 181.90 | 26.75× | 0 / 3 |
| ne/invalid/Check | 4.89 | 160.30 | 32.79× | 0 / 3 |
| ne/valid/AllIssues | 6.05 | 54.31 | 8.97× | 0 / 0 |
| ne/valid/Check | 4.89 | 49.66 | 10.15× | 0 / 0 |
| necsfield/invalid/AllIssues | 6.74 | 180.80 | 26.82× | 0 / 3 |
| necsfield/invalid/Check | 4.89 | 158.20 | 32.35× | 0 / 3 |
| necsfield/valid/AllIssues | 6.04 | 50.38 | 8.35× | 0 / 0 |
| necsfield/valid/Check | 4.88 | 45.44 | 9.30× | 0 / 0 |
| nefield/invalid/AllIssues | 6.82 | 180.50 | 26.45× | 0 / 3 |
| nefield/invalid/Check | 4.90 | 160.70 | 32.80× | 0 / 3 |
| nefield/valid/AllIssues | 6.07 | 51.38 | 8.46× | 0 / 0 |
| nefield/valid/Check | 4.88 | 45.81 | 9.38× | 0 / 0 |
| omitempty/valid/AllIssues | 6.04 | 44.98 | 7.45× | 0 / 0 |
| omitempty/valid/Check | 4.88 | 39.50 | 8.10× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 6.84 | 454.50 | 66.41× | 0 / 13 |
| eqcsfield/invalid/Check | 4.97 | 327.70 | 65.87× | 0 / 10 |
| eqcsfield/valid/AllIssues | 6.04 | 202.10 | 33.45× | 0 / 4 |
| eqcsfield/valid/Check | 4.89 | 201.30 | 41.20× | 0 / 4 |
| excluded_if/invalid/AllIssues | 6.83 | 494.10 | 72.38× | 0 / 12 |
| excluded_if/invalid/Check | 5.07 | 370.00 | 72.98× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.12 | 228.00 | 37.28× | 0 / 3 |
| excluded_if/valid/Check | 5.02 | 228.40 | 45.53× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.92 | 464.70 | 67.17× | 0 / 12 |
| excluded_unless/invalid/Check | 4.95 | 344.70 | 69.59× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.08 | 207.00 | 34.07× | 0 / 3 |
| excluded_unless/valid/Check | 4.92 | 204.10 | 41.46× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.93 | 480.10 | 69.27× | 0 / 12 |
| excluded_with/invalid/Check | 4.88 | 366.00 | 74.92× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.13 | 218.80 | 35.70× | 0 / 3 |
| excluded_with/valid/Check | 4.95 | 216.80 | 43.78× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.90 | 571.40 | 82.81× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.94 | 456.10 | 92.40× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 6.06 | 272.50 | 44.96× | 0 / 4 |
| excluded_with_all/valid/Check | 4.89 | 270.10 | 55.20× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.91 | 469.90 | 67.96× | 0 / 12 |
| excluded_without/invalid/Check | 4.88 | 356.80 | 73.07× | 0 / 9 |
| excluded_without/valid/AllIssues | 6.04 | 226.00 | 37.44× | 0 / 3 |
| excluded_without/valid/Check | 4.84 | 222.90 | 46.03× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.87 | 555.00 | 80.81× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.94 | 446.20 | 90.31× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.06 | 238.40 | 39.35× | 0 / 3 |
| excluded_without_all/valid/Check | 4.86 | 237.10 | 48.78× | 0 / 3 |
| gtcsfield/invalid/AllIssues | 6.89 | 477.00 | 69.25× | 0 / 13 |
| gtcsfield/invalid/Check | 5.22 | 365.80 | 70.12× | 0 / 10 |
| gtcsfield/valid/AllIssues | 6.14 | 226.90 | 36.95× | 0 / 4 |
| gtcsfield/valid/Check | 5.06 | 224.80 | 44.45× | 0 / 4 |
| gtecsfield/invalid/AllIssues | 7.10 | 489.40 | 68.90× | 0 / 13 |
| gtecsfield/invalid/Check | 5.05 | 368.30 | 72.92× | 0 / 10 |
| gtecsfield/valid/AllIssues | 6.13 | 234.50 | 38.25× | 0 / 4 |
| gtecsfield/valid/Check | 5.06 | 228.60 | 45.15× | 0 / 4 |
| ltcsfield/invalid/AllIssues | 6.87 | 478.20 | 69.61× | 0 / 13 |
| ltcsfield/invalid/Check | 5.02 | 356.50 | 71.00× | 0 / 10 |
| ltcsfield/valid/AllIssues | 6.14 | 228.90 | 37.29× | 0 / 4 |
| ltcsfield/valid/Check | 5.10 | 222.50 | 43.66× | 0 / 4 |
| ltecsfield/invalid/AllIssues | 6.96 | 484.00 | 69.57× | 0 / 13 |
| ltecsfield/invalid/Check | 5.08 | 360.40 | 71.01× | 0 / 10 |
| ltecsfield/valid/AllIssues | 6.11 | 234.30 | 38.33× | 0 / 4 |
| ltecsfield/valid/Check | 5.07 | 228.70 | 45.07× | 0 / 4 |
| necsfield/invalid/AllIssues | 6.84 | 458.80 | 67.12× | 0 / 13 |
| necsfield/invalid/Check | 4.99 | 328.40 | 65.81× | 0 / 10 |
| necsfield/valid/AllIssues | 6.05 | 207.20 | 34.22× | 0 / 4 |
| necsfield/valid/Check | 4.96 | 203.50 | 41.00× | 0 / 4 |
| omitempty/valid/AllIssues | 6.03 | 81.70 | 13.54× | 0 / 1 |
| omitempty/valid/Check | 4.84 | 77.00 | 15.92× | 0 / 1 |
| required/invalid/AllIssues | 6.87 | 423.90 | 61.70× | 0 / 12 |
| required/invalid/Check | 4.84 | 308.40 | 63.75× | 0 / 9 |
| required/valid/AllIssues | 6.07 | 172.90 | 28.50× | 0 / 3 |
| required/valid/Check | 4.87 | 173.10 | 35.57× | 0 / 3 |
| required_if/invalid/AllIssues | 6.88 | 509.60 | 74.02× | 0 / 12 |
| required_if/invalid/Check | 5.11 | 378.60 | 74.05× | 0 / 9 |
| required_if/valid/AllIssues | 6.08 | 223.00 | 36.70× | 0 / 2 |
| required_if/valid/Check | 4.87 | 223.00 | 45.80× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.91 | 467.30 | 67.66× | 0 / 12 |
| required_unless/invalid/Check | 4.96 | 344.70 | 69.43× | 0 / 9 |
| required_unless/valid/AllIssues | 6.06 | 204.80 | 33.78× | 0 / 3 |
| required_unless/valid/Check | 4.91 | 198.00 | 40.29× | 0 / 3 |
| required_with/invalid/AllIssues | 6.85 | 487.60 | 71.19× | 0 / 12 |
| required_with/invalid/Check | 4.92 | 354.30 | 72.01× | 0 / 9 |
| required_with/valid/AllIssues | 6.07 | 211.50 | 34.85× | 0 / 3 |
| required_with/valid/Check | 4.84 | 207.70 | 42.89× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.95 | 635.70 | 91.48× | 0 / 15 |
| required_with_all/invalid/Check | 5.07 | 517.50 | 102.09× | 0 / 12 |
| required_with_all/valid/AllIssues | 6.16 | 245.60 | 39.84× | 0 / 3 |
| required_with_all/valid/Check | 5.00 | 244.00 | 48.76× | 0 / 3 |
| required_without/invalid/AllIssues | 7.02 | 456.30 | 65.04× | 0 / 11 |
| required_without/invalid/Check | 5.10 | 339.70 | 66.62× | 0 / 8 |
| required_without/valid/AllIssues | 6.30 | 221.40 | 35.15× | 0 / 3 |
| required_without/valid/Check | 5.11 | 217.50 | 42.57× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.89 | 448.00 | 64.97× | 0 / 12 |
| required_without_all/invalid/Check | 4.91 | 327.40 | 66.68× | 0 / 9 |
| required_without_all/valid/AllIssues | 6.14 | 206.90 | 33.71× | 0 / 3 |
| required_without_all/valid/Check | 5.06 | 203.20 | 40.17× | 0 / 3 |
| skip_unless/invalid/AllIssues | 6.91 | 446.00 | 64.54× | 0 / 11 |
| skip_unless/invalid/Check | 4.97 | 330.80 | 66.55× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.03 | 199.20 | 33.02× | 0 / 2 |
| skip_unless/valid/Check | 4.84 | 192.30 | 39.72× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 74.49 | 618.90 | 8.31× | 0 / 14 |
| dive/invalid/Check | 32.52 | 564.70 | 17.36× | 0 / 13 |
| dive/valid/AllIssues | 37.44 | 364.30 | 9.73× | 0 / 7 |
| dive/valid/Check | 35.19 | 347.10 | 9.86× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.83 | 333.60 | 48.81× | 0 / 8 |
| excluded_with/invalid/Check | 4.89 | 289.00 | 59.09× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.07 | 169.00 | 27.86× | 0 / 2 |
| excluded_with/valid/Check | 4.91 | 162.40 | 33.08× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.82 | 438.60 | 64.31× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.93 | 391.30 | 79.39× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.08 | 224.20 | 36.84× | 0 / 3 |
| excluded_with_all/valid/Check | 4.98 | 220.70 | 44.32× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.88 | 330.60 | 48.06× | 0 / 8 |
| excluded_without/invalid/Check | 4.88 | 279.90 | 57.38× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.04 | 164.60 | 27.26× | 0 / 2 |
| excluded_without/valid/Check | 4.90 | 155.60 | 31.76× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.81 | 427.80 | 62.86× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.96 | 387.20 | 77.99× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 6.03 | 172.30 | 28.57× | 0 / 2 |
| excluded_without_all/valid/Check | 4.89 | 168.10 | 34.37× | 0 / 2 |
| gt/invalid/AllIssues | 44.43 | 561.50 | 12.64× | 0 / 12 |
| gt/invalid/Check | 17.89 | 504.10 | 28.18× | 0 / 11 |
| gt/valid/AllIssues | 14.32 | 166.70 | 11.64× | 0 / 2 |
| gt/valid/Check | 13.34 | 161.70 | 12.12× | 0 / 2 |
| gte/invalid/AllIssues | 6.85 | 197.60 | 28.86× | 0 / 4 |
| gte/invalid/Check | 4.89 | 156.80 | 32.09× | 0 / 3 |
| gte/valid/AllIssues | 6.05 | 49.25 | 8.14× | 0 / 0 |
| gte/valid/Check | 4.88 | 44.39 | 9.10× | 0 / 0 |
| len/invalid/AllIssues | 31.59 | 345.60 | 10.94× | 0 / 8 |
| len/invalid/Check | 11.46 | 304.20 | 26.54× | 0 / 7 |
| len/valid/AllIssues | 6.04 | 52.77 | 8.74× | 0 / 0 |
| len/valid/Check | 4.95 | 45.96 | 9.28× | 0 / 0 |
| lt/invalid/AllIssues | 6.86 | 200.70 | 29.25× | 0 / 4 |
| lt/invalid/Check | 4.79 | 154.20 | 32.19× | 0 / 3 |
| lte/invalid/AllIssues | 6.84 | 201.60 | 29.45× | 0 / 4 |
| lte/invalid/Check | 4.91 | 155.40 | 31.68× | 0 / 3 |
| min/invalid/AllIssues | 6.89 | 206.90 | 30.02× | 0 / 4 |
| min/invalid/Check | 4.92 | 157.00 | 31.88× | 0 / 3 |
| min/valid/AllIssues | 6.06 | 49.62 | 8.19× | 0 / 0 |
| min/valid/Check | 5.01 | 45.20 | 9.03× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.83 | 216.90 | 31.74× | 0 / 4 |
| omitempty/invalid/Check | 4.96 | 169.80 | 34.24× | 0 / 3 |
| omitempty/valid/AllIssues | 5.94 | 47.82 | 8.05× | 0 / 0 |
| omitempty/valid/Check | 4.90 | 42.87 | 8.75× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.86 | 218.10 | 31.81× | 0 / 4 |
| omitzero/invalid/Check | 4.93 | 171.20 | 34.73× | 0 / 3 |
| omitzero/valid/AllIssues | 6.04 | 46.02 | 7.62× | 0 / 0 |
| omitzero/valid/Check | 4.99 | 41.34 | 8.29× | 0 / 0 |
| required/invalid/AllIssues | 50.15 | 529.00 | 10.55× | 0 / 12 |
| required/invalid/Check | 22.75 | 485.80 | 21.35× | 0 / 11 |
| required/valid/AllIssues | 6.13 | 45.43 | 7.41× | 0 / 0 |
| required/valid/Check | 4.90 | 40.78 | 8.33× | 0 / 0 |
| required_if/invalid/AllIssues | 6.81 | 360.00 | 52.85× | 0 / 8 |
| required_if/invalid/Check | 4.96 | 316.10 | 63.76× | 0 / 7 |
| required_if/valid/AllIssues | 6.75 | 188.80 | 27.95× | 0 / 2 |
| required_if/valid/Check | 4.90 | 186.80 | 38.15× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.82 | 315.80 | 46.30× | 0 / 7 |
| required_unless/invalid/Check | 4.93 | 270.20 | 54.79× | 0 / 6 |
| required_unless/valid/AllIssues | 6.03 | 176.10 | 29.19× | 0 / 2 |
| required_unless/valid/Check | 4.99 | 172.50 | 34.60× | 0 / 2 |
| required_with/invalid/AllIssues | 6.87 | 357.70 | 52.05× | 0 / 9 |
| required_with/invalid/Check | 4.87 | 308.60 | 63.32× | 0 / 8 |
| required_with/valid/AllIssues | 6.07 | 180.80 | 29.79× | 0 / 2 |
| required_with/valid/Check | 4.91 | 173.80 | 35.40× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.82 | 354.00 | 51.90× | 0 / 9 |
| required_with_all/invalid/Check | 4.85 | 310.00 | 63.94× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.11 | 185.60 | 30.40× | 0 / 2 |
| required_with_all/valid/Check | 4.91 | 174.00 | 35.44× | 0 / 2 |
| required_without/valid/AllIssues | 6.06 | 171.90 | 28.38× | 0 / 2 |
| required_without/valid/Check | 4.88 | 168.00 | 34.39× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.10 | 187.20 | 30.71× | 0 / 2 |
| required_without_all/valid/Check | 4.87 | 183.10 | 37.64× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.91 | 357.10 | 51.66× | 0 / 9 |
| skip_unless/invalid/Check | 4.94 | 312.30 | 63.19× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.14 | 169.40 | 27.61× | 0 / 1 |
| skip_unless/valid/Check | 4.94 | 160.00 | 32.40× | 0 / 1 |
| unique/invalid/AllIssues | 51.91 | 410.50 | 7.91× | 0 / 9 |
| unique/invalid/Check | 50.75 | 368.60 | 7.26× | 0 / 8 |
| unique/valid/AllIssues | 45.29 | 248.20 | 5.48× | 0 / 4 |
| unique/valid/Check | 44.03 | 247.30 | 5.62× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.36 | 528.00 | 71.70× | 0 / 14 |
| eqcsfield/invalid/Check | 5.79 | 425.50 | 73.51× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.86 | 190.70 | 27.82× | 0 / 2 |
| eqcsfield/valid/Check | 5.90 | 186.00 | 31.52× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.46 | 314.00 | 42.08× | 0 / 8 |
| eqfield/invalid/Check | 5.74 | 281.80 | 49.09× | 0 / 8 |
| eqfield/valid/AllIssues | 6.91 | 202.20 | 29.25× | 0 / 2 |
| eqfield/valid/Check | 5.82 | 197.30 | 33.92× | 0 / 2 |
| gt/invalid/AllIssues | 50.04 | 928.20 | 18.55× | 1 / 31 |
| gt/invalid/Check | 17.40 | 830.80 | 47.75× | 0 / 28 |
| gt/valid/AllIssues | 27.47 | 117.30 | 4.27× | 0 / 1 |
| gt/valid/Check | 26.48 | 112.00 | 4.23× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.38 | 530.60 | 71.93× | 0 / 14 |
| gtcsfield/invalid/Check | 5.83 | 418.70 | 71.88× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.84 | 283.40 | 41.41× | 0 / 5 |
| gtcsfield/valid/Check | 5.79 | 280.70 | 48.46× | 0 / 5 |
| gte/invalid/AllIssues | 31.87 | 264.80 | 8.31× | 0 / 4 |
| gte/invalid/Check | 31.62 | 221.40 | 7.00× | 0 / 4 |
| gte/valid/AllIssues | 31.95 | 133.40 | 4.18× | 0 / 1 |
| gte/valid/Check | 31.47 | 127.70 | 4.06× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.42 | 530.90 | 71.57× | 0 / 14 |
| gtecsfield/invalid/Check | 5.78 | 415.30 | 71.91× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.88 | 287.10 | 41.71× | 0 / 5 |
| gtecsfield/valid/Check | 6.01 | 282.60 | 47.02× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.42 | 314.10 | 42.33× | 0 / 8 |
| gtefield/invalid/Check | 5.91 | 270.10 | 45.72× | 0 / 8 |
| gtefield/valid/AllIssues | 6.91 | 164.90 | 23.85× | 0 / 4 |
| gtefield/valid/Check | 5.90 | 158.60 | 26.90× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.50 | 318.20 | 42.41× | 0 / 8 |
| gtfield/invalid/Check | 5.93 | 268.90 | 45.36× | 0 / 8 |
| gtfield/valid/AllIssues | 6.99 | 164.30 | 23.49× | 0 / 4 |
| gtfield/valid/Check | 5.95 | 161.10 | 27.09× | 0 / 4 |
| lt/invalid/AllIssues | 31.76 | 257.40 | 8.10× | 0 / 4 |
| lt/invalid/Check | 31.46 | 220.00 | 6.99× | 0 / 4 |
| lt/valid/AllIssues | 31.85 | 129.60 | 4.07× | 0 / 1 |
| lt/valid/Check | 31.44 | 124.60 | 3.96× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.42 | 538.30 | 72.55× | 0 / 14 |
| ltcsfield/invalid/Check | 5.80 | 416.10 | 71.69× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.85 | 278.60 | 40.70× | 0 / 5 |
| ltcsfield/valid/Check | 5.79 | 276.80 | 47.78× | 0 / 5 |
| lte/invalid/AllIssues | 31.91 | 268.80 | 8.42× | 0 / 4 |
| lte/invalid/Check | 31.65 | 224.90 | 7.11× | 0 / 4 |
| lte/valid/AllIssues | 32.09 | 133.20 | 4.15× | 0 / 1 |
| lte/valid/Check | 31.67 | 129.00 | 4.07× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.42 | 548.20 | 73.86× | 0 / 14 |
| ltecsfield/invalid/Check | 5.83 | 427.60 | 73.29× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.83 | 285.80 | 41.83× | 0 / 5 |
| ltecsfield/valid/Check | 6.06 | 281.90 | 46.51× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.47 | 315.50 | 42.23× | 0 / 8 |
| ltefield/invalid/Check | 5.94 | 282.80 | 47.58× | 0 / 8 |
| ltefield/valid/AllIssues | 6.95 | 166.10 | 23.91× | 0 / 4 |
| ltefield/valid/Check | 5.97 | 159.80 | 26.77× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.49 | 319.60 | 42.69× | 0 / 8 |
| ltfield/invalid/Check | 5.92 | 275.80 | 46.56× | 0 / 8 |
| ltfield/valid/AllIssues | 6.92 | 167.80 | 24.24× | 0 / 4 |
| ltfield/valid/Check | 6.01 | 162.60 | 27.04× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.48 | 390.50 | 52.23× | 0 / 8 |
| necsfield/invalid/Check | 5.82 | 315.60 | 54.21× | 0 / 7 |
| necsfield/valid/AllIssues | 6.96 | 285.30 | 40.99× | 0 / 5 |
| necsfield/valid/Check | 5.76 | 281.80 | 48.93× | 0 / 5 |
| nefield/invalid/AllIssues | 7.50 | 267.40 | 35.66× | 0 / 5 |
| nefield/invalid/Check | 5.97 | 224.50 | 37.63× | 0 / 5 |
| nefield/valid/AllIssues | 6.88 | 158.10 | 22.98× | 0 / 4 |
| nefield/valid/Check | 5.80 | 158.40 | 27.30× | 0 / 4 |
| required/invalid/AllIssues | 27.79 | 544.80 | 19.60× | 0 / 13 |
| required/invalid/Check | 26.24 | 446.70 | 17.02× | 0 / 11 |
| required/valid/AllIssues | 13.71 | 140.40 | 10.24× | 0 / 2 |
| required/valid/Check | 12.80 | 135.70 | 10.60× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. File-system rules (`dir`, `dirpath`, `file`, `filepath`, `image`, `mimetype`, `uds_exists`) read the file system, so they are not timed.

| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 / 0 | 0 | 2.48× / — | 3.08× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 / 0 | 0 | 17.91× / 40.92× | 15.80× / 33.67× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 / 0 | 0 | 18.61× / 36.91× | 17.87× / 31.35× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | alphanumspace | Supported subset | 12 / 2 / 0 | 0 | 18.27× / 39.81× | 16.83× / 33.99× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 / 0 | 0 | 6.78× / 13.01× | 6.78× / 13.25× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | alphaspace | Supported subset | 4 / 1 / 0 | 0 | 19.41× / 41.19× | 16.98× / 32.76× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 / 0 | 0 | 4.63× / 15.31× | 4.65× / 15.64× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 / 0 | 0 | 21.00× / 36.67× | 19.81× / 29.12× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | base32 | Supported subset | 7 / 0 / 0 | 0 | 25.50× / 41.14× | 25.43× / 32.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64 | base64 | Supported subset | 4 / 0 / 0 | 0 | 16.52× / 44.72× | 16.90× / 40.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64rawurl | base64rawurl | Supported subset | 13 / 0 / 0 | 0 | 24.15× / 46.08× | 23.50× / 38.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| base64url | base64url | Supported subset | 13 / 0 / 0 | 0 | 26.55× / 39.84× | 25.90× / 33.90× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bcp47_language_tag | bcp47_language_tag | Supported subset | 9 / 1 / 0 | 0 | 3.87× / 7.23× | 3.90× / 7.90× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bcp47_strict_language_tag | bcp47_strict_language_tag | Supported subset | 65 / 1 / 0 | 0 | 8.04× / 13.86× | 8.11× / 14.07× | Strings and non-nil string pointers. Same acceptance as go-playground; tables come from x/text and the go-playground IANA copy, and a differential fuzz test compares them. |
| bic | bic | Supported subset | 43 / 0 / 0 | 0 | 15.89× / 41.35× | 14.98× / 33.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| bic_iso_9362_2014 | bic_iso_9362_2014 | Supported subset | 10 / 0 / 0 | 0 | 15.11× / 43.97× | 15.52× / 33.46× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| boolean | boolean | Supported subset | 10 / 0 / 0 | 0 | 7.47× / 5.48× | 7.01× / 5.47× | Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes. |
| btc_addr | btc_addr | Supported subset | 79 / 0 / 0 | 0 | 2.52× / 5.89× | 2.53× / 6.03× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| btc_addr_bech32 | btc_addr_bech32 | Supported subset | 20 / 0 / 0 | 0 | 4.87× / 5.79× | 4.90× / 5.89× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidr | cidr | Supported subset | 13 / 0 / 0 | 0 | 4.06× / 4.43× | 4.23× / 4.68× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv4 | cidrv4 | Supported subset | 20 / 0 / 0 | 0 | 4.64× / 5.98× | 4.76× / 6.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cidrv6 | cidrv6 | Supported subset | 13 / 0 / 0 | 0 | 3.24× / 6.21× | 3.30× / 6.34× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cmyk | cmyk | Supported subset | 7 / 1 / 0 | 0 | 4.49× / 8.73× | 4.53× / 9.30× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| contains | contains | Supported subset | 4 / 0 / 0 | 0 | 5.76× / 22.17× | 5.82× / 22.26× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 / 0 | 0 | 3.00× / 6.99× | 2.94× / 7.44× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | containsrune | Supported subset | 4 / 0 / 0 | 0 | 6.48× / 24.06× | 6.44× / 22.23× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| country_code | country_code | Supported subset | 8 / 0 / 0 | 0 | 2.56× / 5.77× | 2.60× / 5.99× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| credit_card | credit_card | Supported subset | 10 / 0 / 0 | 0 | 9.79× / 13.74× | 9.97× / 14.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cron | cron | Supported subset | 17 / 0 / 0 | 0 | 6.72× / 12.74× | 6.79× / 12.81× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| cve | cve | Supported subset | 13 / 0 / 0 | 0 | 17.07× / 32.29× | 17.30× / 29.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| datauri | datauri | Supported subset | 11 / 0 / 0 | 0 | 17.47× / 36.93× | 17.60× / 32.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| date | date | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 0 / 0 | 0 | 1.86× / 3.35× | 1.93× / 3.48× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | dir | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dirpath | dirpath | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| dive | dive | Supported subset | 27 / 0 / 0 | 1 | 49.91× / 73.31× | 38.04× / 18.56× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | dns_rfc1035_label | Supported subset | 11 / 0 / 0 | 0 | 21.18× / 35.88× | 21.34× / 27.32× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| e164 | e164 | Supported subset | 10 / 0 / 0 | 0 | 15.23× / 36.13× | 15.90× / 29.86× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ein | ein | Supported subset | 7 / 0 / 0 | 0 | 14.83× / 31.13× | 15.55× / 25.31× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| email | email | Supported subset | 17 / 1 / 0 | 3 | 14.87× / 40.92× | 15.06× / 36.98× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 / 0 | 0 | 7.64× / 29.74× | 7.45× / 25.81× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 / 0 | 0 | 7.61× / 29.24× | 7.29× / 25.84× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 31 / 3 / 0 | 0 | 12.29× / 42.57× | 10.82× / 32.92× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | eq_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 7.29× / — | 7.02× / — | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| eqcsfield | eqcsfield | Supported subset | 17 / 2 / 0 | 0 | 10.23× / 32.09× | 9.01× / 26.25× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 16 / 6 / 0 | 0 | 10.06× / — | 8.79× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | eth_addr | Supported subset | 16 / 0 / 0 | 0 | 11.83× / 34.21× | 11.95× / 31.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eth_addr_checksum | eth_addr_checksum | Supported subset | 13 / 0 / 0 | 0 | 0.25× / 0.42× | 0.25× / 0.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| eu_country_code | eu_country_code | Supported subset | 8 / 0 / 0 | 0 | 3.89× / 7.32× | 4.01× / 6.87× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| excluded_if | excluded_if | Supported subset | 14 / 1 / 0 | 0 | 45.53× / 72.98× | 37.28× / 72.38× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 / 0 | 0 | 41.46× / 69.59× | 34.07× / 67.17× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 24 / 0 / 0 | 0 | 43.78× / 74.92× | 35.70× / 69.27× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 24 / 0 / 0 | 0 | 55.20× / 92.40× | 44.96× / 82.81× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 22 / 0 / 0 | 0 | 46.03× / 73.07× | 37.44× / 67.96× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 22 / 0 / 0 | 0 | 48.78× / 90.31× | 39.35× / 80.81× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 / 0 | 0 | 5.95× / 22.08× | 6.01× / 21.07× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 9 / 0 / 0 | 0 | 2.21× / 15.33× | 2.40× / 15.65× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | excludesrune | Supported subset | 4 / 0 / 0 | 0 | 6.52× / 22.57× | 6.28× / 21.76× | Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground. |
| fieldcontains | fieldcontains | Supported subset | 3 / 5 / 0 | 0 | 6.96× / 23.88× | 6.84× / 22.64× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| fieldexcludes | fieldexcludes | Supported subset | 3 / 5 / 0 | 0 | 6.76× / 24.58× | 6.47× / 23.10× | Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground. |
| file | file | Supported subset | 4 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| filepath | filepath | Supported subset | 5 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| finite | finite | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | fqdn | Supported subset | 25 / 0 / 0 | 0 | 22.22× / 24.64× | 21.20× / 23.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| gt | gt | Supported subset | 88 / 13 / 0 | 1 | 9.18× / 183.78× | 7.92× / 23.05× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 / 0 | 1 | 10.55× / 34.93× | 9.12× / 27.98× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 6 / 0 | 0 | 9.28× / 33.62× | 8.79× / 29.23× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 6 / 0 | 0 | 10.06× / 34.27× | 8.89× / 27.11× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 / 0 | 0 | 18.22× / 38.32× | 17.69× / 38.70× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | hexcolor | Supported subset | 5 / 1 / 0 | 0 | 18.87× / 32.12× | 17.87× / 28.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname | hostname | Supported subset | 26 / 0 / 0 | 0 | 11.36× / 27.02× | 11.52× / 27.01× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_port | hostname_port | Supported subset | 9 / 0 / 0 | 0 | 6.32× / 12.36× | 6.48× / 13.10× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hostname_rfc1123 | hostname_rfc1123 | Supported subset | 31 / 0 / 0 | 0 | 10.36× / 31.48× | 10.66× / 29.55× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsl | hsl | Supported subset | 6 / 1 / 0 | 0 | 3.80× / 17.19× | 3.83× / 16.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| hsla | hsla | Supported subset | 8 / 1 / 0 | 0 | 3.68× / 12.32× | 3.72× / 12.25× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html | html | Supported subset | 9 / 0 / 0 | 0 | 7.44× / 23.66× | 7.46× / 23.73× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| html_encoded | html_encoded | Supported subset | 16 / 0 / 0 | 0 | 6.64× / 20.94× | 6.91× / 21.20× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| http_url | http_url | Supported subset | 42 / 1 / 0 | 1 | 16.29× / 15.81× | 16.22× / 14.52× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | https_url | Supported subset | 42 / 1 / 0 | 0 | 2.31× / 3.03× | 2.33× / 3.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| image | image | Supported subset | 6 / 1 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Reads the file and detects the image type as mimetype v1.4.15 does; a differential fuzz test compares the detection. |
| ip | ip | Supported subset | 11 / 0 / 0 | 0 | 2.15× / 5.05× | 2.29× / 5.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ip4_addr | ip4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.43× / 5.94× | 1.44× / 5.67× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip6_addr | ip6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.37× / 5.74× | 1.42× / 5.77× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ip_addr | ip_addr | Supported subset | 6 / 0 / 0 | 0 | 1.47× / 5.45× | 1.55× / 5.52× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| ipv4 | ipv4 | Supported subset | 10 / 0 / 0 | 0 | 3.56× / 17.25× | 3.74× / 17.88× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 / 0 | 0 | 1.76× / 6.96× | 1.82× / 6.98× | IPv6 without zones or mapped IPv4 addresses. |
| isbn | isbn | Supported subset | 10 / 0 / 0 | 0 | 9.13× / 19.40× | 9.26× / 18.85× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn10 | isbn10 | Supported subset | 10 / 0 / 0 | 0 | 9.54× / 17.92× | 9.54× / 18.66× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isbn13 | isbn13 | Supported subset | 9 / 0 / 0 | 0 | 6.19× / 13.24× | 6.30× / 14.09× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| iscolor | iscolor | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| isdefault | isdefault | Supported subset | 9 / 0 / 0 | 0 | 8.37× / 31.84× | 7.38× / 25.42× | Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero. |
| iso3166_1_alpha2 | iso3166_1_alpha2 | Supported subset | 3 / 0 / 0 | 0 | 1.76× / 10.58× | 1.91× / 11.90× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha2_eu | iso3166_1_alpha2_eu | Supported subset | 2 / 0 / 0 | 0 | 2.57× / 11.36× | 2.83× / 11.99× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3 | iso3166_1_alpha3 | Supported subset | 3 / 0 / 0 | 0 | 1.72× / 11.18× | 1.98× / 12.50× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha3_eu | iso3166_1_alpha3_eu | Supported subset | 3 / 0 / 0 | 0 | 2.56× / 10.92× | 2.78× / 11.99× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso3166_1_alpha_numeric | iso3166_1_alpha_numeric | Supported subset | 6 / 1 / 0 | 0 | 1.38× / 4.47× | 1.52× / 4.68× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_1_alpha_numeric_eu | iso3166_1_alpha_numeric_eu | Supported subset | 4 / 1 / 0 | 0 | 1.98× / 8.86× | 2.19× / 9.03× | Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail. |
| iso3166_2 | iso3166_2 | Supported subset | 3 / 0 / 0 | 0 | 1.29× / 10.10× | 1.42× / 10.89× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217 | iso4217 | Supported subset | 12 / 0 / 0 | 0 | 1.83× / 6.26× | 2.02× / 6.88× | Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables. |
| iso4217_numeric | iso4217_numeric | Supported subset | 11 / 0 / 0 | 0 | 1.33× / 4.18× | 1.48× / 4.58× | Integers. Same code table as go-playground; negative integers fail. |
| issn | issn | Supported subset | 7 / 0 / 0 | 0 | 13.14× / 27.97× | 12.44× / 26.69× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| json | json | Supported subset | 42 / 1 / 0 | 0 | 2.38× / 1.48× | 2.41× / 1.52× | Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them. |
| jwt | jwt | Supported subset | 6 / 0 / 0 | 0 | 15.27× / 16.08× | 15.02× / 16.26× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| keys | keys | Supported subset | 0 / 1 / 0 | 0 | — / — | — / — | Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool. |
| latitude | latitude | Supported subset | 10 / 1 / 0 | 0 | 16.40× / 27.88× | 16.01× / 25.83× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| len | len | Supported subset | 44 / 8 / 0 | 2 | 9.64× / 35.85× | 8.51× / 22.00× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | longitude | Supported subset | 10 / 1 / 0 | 0 | 14.73× / 28.74× | 14.54× / 27.08× | Strings, integers and floats; same text grammar and range as go-playground. NaN fails. |
| lowercase | lowercase | Supported subset | 3 / 1 / 0 | 0 | 6.56× / 28.45× | 6.51× / 24.88× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 / 0 | 0 | 8.06× / 31.99× | 7.61× / 26.44× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 19 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 / 0 | 1 | 10.80× / 33.79× | 9.86× / 28.01× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 25 / 3 / 0 | 0 | — / — | — / — | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 6 / 0 | 0 | 9.94× / 33.22× | 8.72× / 26.65× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 5 / 0 | 0 | 9.96× / 33.57× | 8.82× / 26.70× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | luhn_checksum | Supported subset | 16 / 0 / 0 | 0 | 11.71× / 23.91× | 11.75× / 23.21× | Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail. |
| mac | mac | Supported subset | 7 / 0 / 0 | 0 | 4.99× / 25.16× | 5.14× / 22.96× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| max | max | Supported subset | 50 / 0 / 0 | 0 | 9.77× / 31.57× | 8.76× / 26.84× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | md4 | Supported subset | 6 / 0 / 0 | 0 | 15.72× / 30.57× | 15.23× / 29.87× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| md5 | md5 | Supported subset | 6 / 0 / 0 | 0 | 15.95× / 31.49× | 15.00× / 29.72× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mimetype | mimetype | Supported subset | 8 / 2 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with image/* or one of the 35 image types that mimetype v1.4.15 detects. Other arguments fail generation, because Velo detects only image types. |
| min | min | Supported subset | 126 / 0 / 0 | 11 | 4.81× / 27.63× | 4.90× / 25.40× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | mongodb | Supported subset | 6 / 0 / 0 | 0 | 16.05× / 37.58× | 14.75× / 33.78× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| mongodb_connection_string | mongodb_connection_string | Supported subset | 23 / 0 / 0 | 0 | 9.33× / 29.94× | 9.37× / 29.83× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| multibyte | multibyte | Supported subset | 10 / 0 / 0 | 0 | 16.91× / 42.89× | 14.83× / 34.47× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ne | ne | Supported subset | 14 / 1 / 0 | 0 | 9.66× / 32.09× | 8.49× / 25.57× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | ne_ignore_case | Supported subset | 2 / 1 / 0 | 0 | 6.87× / 25.90× | 6.42× / 22.91× | Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does. |
| necsfield | necsfield | Supported subset | 17 / 2 / 0 | 0 | 9.23× / 33.76× | 8.27× / 27.10× | Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 5 / 0 | 0 | 10.16× / — | 9.30× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | noneof | Supported subset | 24 / 7 / 0 | 0 | 10.14× / 36.16× | 9.18× / 28.49× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| noneofci | noneofci | Supported subset | 15 / 11 / 0 | 0 | 7.44× / 24.43× | 7.09× / 22.88× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| nostructlevel | nostructlevel | Supported subset | 0 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule. |
| number | number | Supported subset | 9 / 0 / 0 | 0 | 10.65× / 37.47× | 9.80× / 30.07× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| numeric | numeric | Supported subset | 9 / 0 / 0 | 0 | 14.71× / 33.03× | 13.15× / 29.05× | Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes. |
| omitempty | omitempty | Supported subset | 165 / 1 / 0 | 0 | 6.76× / 41.82× | 6.86× / 32.68× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero. |
| omitnil | omitnil | Supported subset | 10 / 0 / 0 | 2 | 3.67× / — | 3.90× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 / 0 | 0 | 6.47× / 34.82× | 6.19× / 28.27× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers. |
| oneof | oneof | Supported subset | 20 / 12 / 0 | 0 | 9.96× / 33.67× | 9.30× / 26.60× | Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | oneofci | Supported subset | 20 / 12 / 0 | 0 | 6.63× / 23.38× | 7.16× / 23.02× | Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| origin | origin | Supported subset | 75 / 1 / 0 | 0 | 2.01× / 2.55× | 2.06× / 2.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| port | port | Supported subset | 26 / 4 / 0 | 0 | 8.05× / 33.01× | 7.29× / 26.65× | Integers only; 1 to 65535. |
| postcode_iso3166_alpha2 | postcode_iso3166_alpha2 | Supported subset | 7 / 2 / 0 | 0 | 1.23× / 1.27× | 1.27× / 1.31× | Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground. |
| postcode_iso3166_alpha2_field | postcode_iso3166_alpha2_field | Supported subset | 0 / 11 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground. |
| printascii | printascii | Supported subset | 11 / 2 / 0 | 0 | 18.27× / 39.62× | 18.14× / 31.85× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 325 / 16 / 0 | 3 | 49.91× / 133.25× | 42.11× / 97.66× | Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. A value struct needs one present field, as with WithRequiredStructEnabled. |
| required_if | required_if | Supported subset | 54 / 0 / 0 | 0 | 45.80× / 74.05× | 36.70× / 74.02× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 26 / 0 / 0 | 0 | 40.29× / 69.43× | 33.78× / 67.66× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 15 / 1 / 0 | 0 | 42.89× / 72.01× | 34.85× / 71.19× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 15 / 0 / 0 | 0 | 48.76× / 102.09× | 39.84× / 91.48× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 / 0 | 0 | 42.57× / 66.62× | 35.15× / 65.04× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 17 / 0 / 0 | 0 | 40.17× / 66.68× | 33.71× / 64.97× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | rgb | Supported subset | 15 / 3 / 0 | 0 | 3.55× / 14.99× | 3.52× / 15.29× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| rgba | rgba | Supported subset | 8 / 1 / 0 | 0 | 2.93× / 16.56× | 2.97× / 15.93× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd128 | ripemd128 | Supported subset | 6 / 0 / 0 | 0 | 13.92× / 30.83× | 15.10× / 29.91× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| ripemd160 | ripemd160 | Supported subset | 6 / 0 / 0 | 0 | 15.50× / 29.41× | 14.69× / 28.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| semver | semver | Supported subset | 47 / 0 / 0 | 0 | 6.77× / 11.05× | 6.82× / 11.42× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha256 | sha256 | Supported subset | 6 / 0 / 0 | 0 | 14.65× / 26.98× | 14.13× / 27.41× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha384 | sha384 | Supported subset | 6 / 0 / 0 | 0 | 13.58× / 22.72× | 14.60× / 23.40× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| sha512 | sha512 | Supported subset | 6 / 0 / 0 | 0 | 8.63× / 14.67× | 14.21× / 22.79× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| skip_unless | skip_unless | Supported subset | 22 / 0 / 0 | 0 | 39.72× / 66.55× | 33.02× / 64.54× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | spicedb | Supported subset | 37 / 0 / 0 | 0 | 20.11× / 59.05× | 19.60× / 51.60× | Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground. |
| ssn | ssn | Supported subset | 5 / 0 / 0 | 0 | 17.90× / 27.41× | 17.83× / 23.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 / 0 | 0 | 8.28× / 30.26× | 7.64× / 25.89× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 / 0 | 0 | 7.75× / 30.87× | 7.43× / 25.11× | Strings and non-nil string pointers. See the Velo contract. |
| structonly | structonly | Supported subset | 1 / 0 / 0 | 0 | — / — | — / — | Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules. |
| tcp4_addr | tcp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 5.68× | 1.41× / 5.51× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp6_addr | tcp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.44× / 5.36× | 1.49× / 5.46× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tcp_addr | tcp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 3.48× | 1.40× / 3.65× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| tiger128 | tiger128 | Supported subset | 6 / 0 / 0 | 0 | 15.87× / 30.49× | 14.96× / 29.60× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger160 | tiger160 | Supported subset | 6 / 0 / 0 | 0 | 15.24× / 29.56× | 15.52× / 29.43× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| tiger192 | tiger192 | Supported subset | 6 / 0 / 0 | 0 | 13.65× / 28.86× | 14.83× / 28.17× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| timezone | timezone | Supported subset | 5 / 1 / 0 | 0 | 0.99× / 1.01× | 1.03× / 1.04× | Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does. |
| udp4_addr | udp4_addr | Supported subset | 6 / 0 / 0 | 0 | 1.38× / 5.65× | 1.41× / 5.64× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp6_addr | udp6_addr | Supported subset | 6 / 0 / 0 | 0 | 1.48× / 5.48× | 1.53× / 5.32× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| udp_addr | udp_addr | Supported subset | 6 / 0 / 0 | 0 | 1.42× / 3.51× | 1.38× / 3.69× | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uds_exists | uds_exists | Supported subset | 5 / 0 / 0 | 0 | — / — | — / — | Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them. |
| ulid | ulid | Supported subset | 10 / 0 / 0 | 0 | 5.54× / 11.77× | 5.75× / 12.36× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| unique | unique | Supported subset | 64 / 5 / 0 | 0 | 13.65× / 20.53× | 13.31× / 19.33× | Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values. |
| unix_addr | unix_addr | Supported subset | 2 / 0 / 0 | 0 | 7.83× / — | 7.25× / — | Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them. |
| uppercase | uppercase | Supported subset | 3 / 1 / 0 | 0 | 6.82× / 28.11× | 6.58× / 24.44× | Strings and non-nil string pointers. See the Velo contract. |
| uri | uri | Supported subset | 33 / 1 / 0 | 0 | 1.41× / 3.03× | 1.43× / 3.12× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url | url | Supported subset | 44 / 1 / 0 | 0 | 1.34× / 2.81× | 1.36× / 2.98× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| url_encoded | url_encoded | Supported subset | 11 / 0 / 0 | 0 | 15.55× / 35.21× | 13.34× / 29.44× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc2141 | urn_rfc2141 | Supported subset | 41 / 1 / 0 | 0 | 8.63× / 38.67× | 8.57× / 36.16× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| urn_rfc8141 | urn_rfc8141 | Supported subset | 43 / 1 / 0 | 0 | 3.99× / 34.19× | 3.98× / 32.77× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid | uuid | Supported subset | 10 / 2 / 0 | 0 | 6.93× / 28.38× | 7.09× / 26.62× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3 | uuid3 | Supported subset | 5 / 0 / 0 | 0 | 6.66× / 17.22× | 6.80× / 17.24× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid3_rfc4122 | uuid3_rfc4122 | Supported subset | 5 / 0 / 0 | 0 | 6.72× / 17.05× | 6.78× / 17.53× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid4 | uuid4 | Supported subset | 6 / 0 / 0 | 0 | 6.80× / 17.03× | 6.27× / 16.96× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 / 0 | 0 | 6.79× / 17.30× | 6.84× / 17.49× | Mapped to uuid4. Only copied canonical test values establish agreement. |
| uuid5 | uuid5 | Supported subset | 6 / 0 / 0 | 0 | 6.04× / 11.85× | 6.07× / 12.05× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid5_rfc4122 | uuid5_rfc4122 | Supported subset | 6 / 0 / 0 | 0 | 6.11× / 11.73× | 6.12× / 12.11× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
| uuid_rfc4122 | uuid_rfc4122 | Supported subset | 8 / 0 / 0 | 0 | 6.82× / 28.58× | 6.91× / 26.48× | Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them. |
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
| Rules/timezone/invalid/AllIssues | 8497.00 | 1.04× | 5 | True |
| Rules/timezone/valid/AllIssues | 8185.00 | 1.03× | 7 | True |
| Rules/eth_addr_checksum/valid/AllIssues | 2894.00 | 0.25× | 0 | False |
| Rules/eth_addr_checksum/invalid/AllIssues | 1094.00 | 0.43× | 0 | False |
| Rules/btc_addr/valid/AllIssues | 543.80 | 2.53× | 0 | False |
| Rules/postcode_iso3166_alpha2/invalid/AllIssues | 520.20 | 1.31× | 0 | False |
| Rules/json/invalid/AllIssues | 390.40 | 1.52× | 9 | False |
| Core/recursive/invalid/AllIssues | 254.40 | 11.47× | 9 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestPostCodeByIso3166Alpha2Field/invalid/AllIssues | 354.30 | 2.35× | 0 | False |
| TestKeys/invalid/AllIssues | 123.20 | 12.63× | 1 | False |
| TestPostCodeByIso3166Alpha2Field/valid/AllIssues | 120.10 | 2.69× | 0 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 119.10 | 8.98× | 1 | False |
| TestStructStringValidation/invalid/AllIssues | 98.46 | 49.41× | 2 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 88.54 | 8.56× | 1 | False |
| TestKeys/valid/AllIssues | 79.65 | 11.78× | 0 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 79.07 | 10.12× | 1 | False |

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
  --history /tmp/upstream-matrix-prev-final.md \
  --removal 'Type rules instead of tag aliases' 'Velo has no tag aliases now. A VeloTag method gives the rules of a named type, so the inventory marks these cases not applicable.' \
  --current-label 'Named times' \
  --date 2026-10-25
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
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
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
