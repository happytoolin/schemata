# Upstream validator support and speed matrix

Recorded 2026-10-12. Upstream: go-playground/validator v10.30.5.

The adapter runs **1685 cases across 69 upstream tag names** from 122 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 346 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 302 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 715 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 322 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 250 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 223 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**1663 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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
| Simplification and map speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |
| Email and HTTP URL speed | 1685 | 346 / 302 / 715 / 322 | 0 | 0 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Unsigned integers | 195 | 104 | 42 | 91 | 32 |
| Cross-struct sibling checks | 159 | 81 | 32 | 78 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 52 | 28 | 15 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| semver | 47 | 47 | 0 | 0 | 1 |
| url | 44 | 44 | 0 | 0 | 1 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| https_url | 42 | 42 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |

## Method

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.

Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. They do not establish support for the original combined struct or unused sibling members.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Time cases also have a separate table, including typed nested-path context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON matrix records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 21.19 | 538.70 | 25.42× | 1 / 19 |
| dive/valid | 2.86 | 356.40 | 124.53× | 0 / 11 |
| empty | 1.95 | 34.47 | 17.72× | 0 / 0 |
| integer_bounds/high | 2.39 | 282.50 | 118.35× | 0 / 8 |
| integer_bounds/low | 2.45 | 264.50 | 107.96× | 0 / 8 |
| integer_bounds/valid | 2.03 | 101.60 | 49.98× | 0 / 1 |
| length/invalid | 3.72 | 265.90 | 71.50× | 0 / 8 |
| length/valid | 5.00 | 84.12 | 16.83× | 0 / 1 |
| multiple_rules/valid | 4.49 | 147.10 | 32.76× | 0 / 1 |
| nested/invalid | 3.86 | 752.70 | 195.00× | 0 / 21 |
| nested/nil | 2.42 | 210.10 | 86.64× | 0 / 6 |
| nested/valid | 2.36 | 319.00 | 135.28× | 0 / 8 |
| required_pointers/nil | 3.72 | 572.40 | 153.83× | 0 / 16 |
| required_pointers/zero | 2.25 | 213.70 | 94.94× | 0 / 6 |
| required_slice/nil | 2.56 | 268.60 | 105.04× | 0 / 8 |
| required_slice/valid | 1.90 | 82.19 | 43.33× | 0 / 1 |
| required_values/invalid | 3.64 | 685.70 | 188.53× | 0 / 22 |
| required_values/valid | 2.08 | 157.40 | 75.75× | 0 / 3 |
| siblings/invalid | 2.40 | 343.60 | 143.35× | 0 / 11 |
| siblings/valid | 1.92 | 164.30 | 85.66× | 0 / 4 |
| slice_bounds/empty | 2.34 | 265.70 | 113.64× | 0 / 8 |
| slice_bounds/long | 2.38 | 294.50 | 123.69× | 0 / 8 |
| slice_bounds/valid | 1.91 | 111.20 | 58.34× | 0 / 1 |
| string_bounds/empty | 3.55 | 271.80 | 76.52× | 0 / 8 |
| string_bounds/long | 6.63 | 297.70 | 44.89× | 0 / 8 |
| string_bounds/valid | 4.88 | 108.50 | 22.22× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.85 | 484.50 | 70.74× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.64 | 286.70 | 61.72× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.30 | 154.30 | 29.09× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.53 | 140.00 | 30.90× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 123.40 | 2661.00 | 21.56× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.30 | 1770.00 | 334.03× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 27.77 | 850.60 | 30.63× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 4.86 | 632.20 | 130.03× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.56 | 375.30 | 57.18× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.62 | 213.30 | 46.17× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.67 | 70.86 | 12.49× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.73 | 65.95 | 13.94× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.96 | 391.50 | 49.16× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.68 | 235.90 | 41.54× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.27 | 98.40 | 13.54× | 0 / 1 |
| TestChangeTag/valid/Check | 5.86 | 98.90 | 16.89× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 27.96 | 464.10 | 16.60× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 29.04 | 309.30 | 10.65× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 16.56 | 165.40 | 9.99× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.93 | 155.70 | 10.43× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.57 | 443.30 | 51.75× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.69 | 299.20 | 44.70× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.92 | 147.00 | 18.55× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.55 | 144.50 | 22.06× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.63 | 706.80 | 92.68× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.67 | 525.50 | 92.73× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.89 | 385.70 | 56.01× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.85 | 381.20 | 65.17× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.57 | 753.40 | 99.51× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 6.17 | 566.80 | 91.82× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.74 | 391.70 | 58.14× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.75 | 398.30 | 69.29× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.38 | 1423.00 | 169.87× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.69 | 799.20 | 170.51× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.34 | 66.85 | 12.51× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.60 | 60.13 | 13.08× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.95 | 114.20 | 19.19× | 0 / 1 |
| TestDurationType/valid/Check | 4.73 | 106.60 | 22.52× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.67 | 447.20 | 67.01× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.96 | 283.40 | 57.15× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.99 | 143.30 | 23.94× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.87 | 148.30 | 30.45× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.70 | 428.50 | 63.93× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.79 | 302.50 | 63.19× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.79 | 143.40 | 24.76× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.90 | 140.00 | 28.57× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.87 | 644.40 | 93.84× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.94 | 474.70 | 96.02× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.03 | 306.90 | 50.93× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.85 | 304.60 | 62.84× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 7.01 | 612.00 | 87.28× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.74 | 422.10 | 89.09× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.86 | 274.60 | 46.84× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.89 | 255.30 | 52.20× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.36 | 3313.00 | 319.79× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.63 | 3032.00 | 655.28× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.31 | 1991.00 | 315.58× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.56 | 2014.00 | 441.86× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.62 | 4099.00 | 385.97× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.72 | 3944.00 | 835.24× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.25 | 1987.00 | 318.02× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.80 | 2023.00 | 421.63× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.72 | 3315.00 | 309.24× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.67 | 2977.00 | 636.79× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.29 | 1775.00 | 282.42× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.63 | 1783.00 | 385.35× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 12.66 | 5461.00 | 431.36× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.84 | 4204.00 | 869.31× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.46 | 2043.00 | 316.25× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 5.11 | 2064.00 | 403.76× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 18.39 | 450.90 | 24.52× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.44 | 310.10 | 21.48× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 27.68 | 164.10 | 5.93× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 27.51 | 163.40 | 5.94× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.20 | 440.70 | 53.74× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.45 | 277.40 | 42.99× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.88 | 144.60 | 18.35× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.72 | 138.40 | 20.61× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.60 | 357.60 | 54.20× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.68 | 192.10 | 41.06× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.56 | 87.34 | 15.70× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.79 | 83.43 | 17.41× | 0 / 2 |
| TestGtField/invalid/AllIssues | 17.00 | 589.80 | 34.69× | 0 / 16 |
| TestGtField/invalid/Check | 15.10 | 423.80 | 28.07× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.73 | 269.00 | 16.08× | 0 / 4 |
| TestGtField/valid/Check | 15.09 | 256.20 | 16.98× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.58 | 565.90 | 28.90× | 0 / 16 |
| TestGteField/invalid/Check | 18.81 | 456.80 | 24.28× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.10 | 244.70 | 16.21× | 0 / 4 |
| TestGteField/valid/Check | 13.41 | 239.90 | 17.89× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 205.50 | 3946.00 | 19.20× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 5.01 | 2390.00 | 476.57× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.34 | 137.80 | 25.82× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.46 | 129.50 | 29.06× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.97 | 512.90 | 73.61× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.00 | 355.10 | 70.99× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.06 | 208.50 | 34.40× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.05 | 200.00 | 39.56× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.74 | 393.30 | 58.33× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.65 | 228.90 | 49.23× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.85 | 91.61 | 15.67× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.67 | 83.86 | 17.98× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.07 | 433.40 | 30.80× | 0 / 12 |
| TestIsGt/invalid/Check | 12.52 | 266.60 | 21.29× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.46 | 117.60 | 8.74× | 0 / 1 |
| TestIsGt/valid/Check | 12.93 | 112.00 | 8.66× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.88 | 447.90 | 25.05× | 0 / 12 |
| TestIsGte/invalid/Check | 17.02 | 276.50 | 16.25× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.61 | 117.50 | 10.12× | 0 / 1 |
| TestIsGte/valid/Check | 10.71 | 113.40 | 10.59× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 14.52 | 440.90 | 30.37× | 0 / 12 |
| TestIsLt/invalid/Check | 12.54 | 280.10 | 22.34× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.86 | 122.30 | 8.82× | 0 / 1 |
| TestIsLt/valid/Check | 12.84 | 117.30 | 9.14× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 18.36 | 443.30 | 24.14× | 0 / 12 |
| TestIsLte/invalid/Check | 17.04 | 279.40 | 16.40× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.89 | 123.90 | 10.42× | 0 / 1 |
| TestIsLte/valid/Check | 10.56 | 120.50 | 11.41× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.12 | 514.90 | 72.34× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.29 | 367.00 | 69.36× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.01 | 194.10 | 32.29× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.98 | 195.10 | 39.17× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.43 | 399.10 | 62.11× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.70 | 226.30 | 48.16× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.69 | 95.68 | 16.81× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.62 | 93.57 | 20.24× | 0 / 1 |
| TestKeys/invalid/AllIssues | 382.60 | 1718.00 | 4.49× | 15 / 38 |
| TestKeys/invalid/Check | 22.12 | 1537.00 | 69.48× | 0 / 37 |
| TestKeys/valid/AllIssues | 282.20 | 995.60 | 3.53× | 12 / 22 |
| TestKeys/valid/Check | 80.58 | 975.90 | 12.11× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.82 | 399.70 | 58.57× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.67 | 232.40 | 49.73× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.85 | 90.16 | 15.42× | 0 / 1 |
| TestLenValidation/valid/Check | 4.70 | 87.02 | 18.53× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.61 | 348.20 | 62.08× | 0 / 8 |
| TestLookup/valid/Check | 4.66 | 340.60 | 73.11× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.04 | 583.20 | 34.23× | 0 / 16 |
| TestLtField/invalid/Check | 9.48 | 422.90 | 44.60× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.68 | 263.30 | 15.79× | 0 / 4 |
| TestLtField/valid/Check | 15.41 | 261.70 | 16.98× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.85 | 580.10 | 29.22× | 0 / 16 |
| TestLteField/invalid/Check | 10.89 | 433.40 | 39.80× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.65 | 244.50 | 16.69× | 0 / 4 |
| TestLteField/valid/Check | 13.70 | 242.80 | 17.72× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 184.50 | 980.80 | 5.32× | 7 / 21 |
| TestMapDiveValidation/invalid/Check | 32.67 | 888.50 | 27.20× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 149.20 | 882.90 | 5.92× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 36.54 | 897.90 | 24.57× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 108.40 | 324.90 | 3.00× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 32.99 | 323.80 | 9.82× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 141.00 | 521.00 | 3.70× | 5 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.60 | 476.60 | 16.10× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 104.90 | 332.30 | 3.17× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 31.81 | 331.60 | 10.42× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 56.09 | 112.00 | 2.00× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 8.34 | 105.90 | 12.69× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 255.80 | 845.30 | 3.30× | 9 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 31.09 | 819.80 | 26.37× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 222.90 | 664.40 | 2.98× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 58.80 | 657.60 | 11.18× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 118.20 | 504.70 | 4.27× | 4 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 28.10 | 444.30 | 15.81× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 103.20 | 304.10 | 2.95× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 32.03 | 299.20 | 9.34× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 144.50 | 688.80 | 4.77× | 5 / 15 |
| TestMapPointerStructFallback/invalid/Check | 28.06 | 552.00 | 19.67× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 107.70 | 361.60 | 3.36× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 37.61 | 363.50 | 9.66× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 110.80 | 268.60 | 2.42× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 30.56 | 272.60 | 8.92× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 136.70 | 502.90 | 3.68× | 5 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.41 | 452.60 | 15.93× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 100.30 | 317.90 | 3.17× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 32.35 | 325.00 | 10.05× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 144.40 | 555.60 | 3.85× | 5 / 13 |
| TestMapStructBasicValidation/invalid/Check | 30.50 | 496.30 | 16.27× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 145.20 | 602.80 | 4.15× | 5 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 32.80 | 561.10 | 17.11× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 110.90 | 385.50 | 3.48× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 33.67 | 385.50 | 11.45× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 148.40 | 824.30 | 5.55× | 6 / 18 |
| TestMapStructNamespace/invalid/Check | 29.45 | 792.60 | 26.91× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 139.10 | 546.10 | 3.93× | 5 / 14 |
| TestMapStructPointerValidation/invalid/Check | 26.72 | 494.20 | 18.50× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 205.60 | 880.50 | 4.28× | 6 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 35.84 | 828.80 | 23.12× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 141.20 | 570.90 | 4.04× | 5 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.61 | 539.70 | 18.86× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.87 | 405.80 | 59.06× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.62 | 259.10 | 56.08× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.92 | 106.90 | 18.06× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.79 | 101.70 | 21.23× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.83 | 425.70 | 62.30× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.71 | 284.60 | 60.40× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.90 | 123.60 | 20.93× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.64 | 117.20 | 25.26× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.62 | 406.40 | 61.41× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.58 | 230.10 | 50.21× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.91 | 96.92 | 16.40× | 0 / 1 |
| TestMinValidation/valid/Check | 4.70 | 97.91 | 20.82× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.23 | 1066.00 | 34.13× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.84 | 651.30 | 134.54× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.66 | 469.10 | 70.48× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.81 | 473.80 | 98.52× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.84 | 544.80 | 79.61× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.82 | 374.00 | 77.55× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.08 | 278.10 | 45.77× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.83 | 270.40 | 56.04× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.57 | 359.30 | 54.65× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.61 | 196.50 | 42.59× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.76 | 118.20 | 20.52× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.64 | 116.70 | 25.17× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.12 | 487.90 | 53.52× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.03 | 334.90 | 47.62× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 19.39 | 157.50 | 8.12× | 0 / 1 |
| TestOmitZero/valid/Check | 18.85 | 151.20 | 8.02× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.92 | 293.40 | 42.42× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.80 | 241.40 | 50.33× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.87 | 75.19 | 12.82× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.80 | 71.47 | 14.90× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.93 | 438.60 | 63.31× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.64 | 255.00 | 54.96× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.84 | 111.80 | 19.14× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.71 | 108.20 | 22.98× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.93 | 450.10 | 64.96× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.83 | 284.80 | 58.93× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.67 | 57.81 | 10.20× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.70 | 52.91 | 11.27× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 6.04 | 134.90 | 22.32× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.59 | 117.60 | 25.60× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 7.32 | 768.40 | 104.99× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.86 | 566.80 | 116.70× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 7.03 | 529.70 | 75.39× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.98 | 509.70 | 102.31× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.97 | 317.80 | 53.22× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.86 | 323.70 | 66.56× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.81 | 367.70 | 54.03× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.68 | 221.80 | 47.36× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.98 | 88.72 | 14.83× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.80 | 85.57 | 17.81× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.94 | 721.90 | 104.04× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.78 | 569.70 | 119.26× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.02 | 262.40 | 43.58× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.90 | 260.60 | 53.22× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.49 | 2036.00 | 313.57× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.32 | 2216.00 | 416.38× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.84 | 1829.00 | 206.88× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.50 | 1575.00 | 286.52× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.59 | 752.60 | 99.21× | 0 / 11 |
| TestRequiredWithout/valid/Check | 6.02 | 727.10 | 120.72× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.87 | 316.60 | 53.97× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.76 | 318.20 | 66.89× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.96 | 315.60 | 53.00× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.81 | 310.40 | 64.51× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.68 | 611.80 | 91.53× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.81 | 461.00 | 95.88× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.52 | 438.70 | 67.24× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.82 | 292.10 | 60.63× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.68 | 144.60 | 25.44× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.62 | 138.70 | 30.03× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.66 | 435.50 | 65.38× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.68 | 287.30 | 61.43× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.72 | 144.60 | 25.28× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.82 | 145.20 | 30.15× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.94 | 2412.00 | 242.78× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.74 | 1282.00 | 270.41× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.54 | 393.60 | 60.18× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.28 | 401.60 | 76.13× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 12.02 | 3423.00 | 284.78× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.66 | 1960.00 | 420.96× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.40 | 482.70 | 75.42× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.78 | 475.20 | 99.35× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.43 | 2250.00 | 238.57× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.56 | 1249.00 | 273.96× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.34 | 379.10 | 59.81× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.91 | 358.10 | 72.89× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 318.10 | 1268.00 | 3.99× | 10 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 56.16 | 1163.00 | 20.71× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 267.90 | 924.60 | 3.45× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 67.45 | 923.60 | 13.69× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.70 | 385.20 | 57.51× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.68 | 248.40 | 53.07× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.90 | 400.90 | 50.75× | 0 / 12 |
| TestTranslations/invalid/Check | 5.62 | 237.90 | 42.37× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.13 | 521.10 | 73.09× | 0 / 12 |
| TestValuerInterface/invalid/Check | 4.79 | 272.80 | 57.01× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.23 | 207.50 | 33.30× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.92 | 214.40 | 43.55× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.83 | 198.00 | 29.01× | 0 / 3 |
| eq/invalid/Check | 4.82 | 174.90 | 36.28× | 0 / 3 |
| eq/valid/AllIssues | 5.83 | 53.32 | 9.14× | 0 / 0 |
| eq/valid/Check | 4.73 | 50.88 | 10.76× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.71 | 195.80 | 29.20× | 0 / 3 |
| eqfield/invalid/Check | 4.71 | 167.00 | 35.45× | 0 / 3 |
| eqfield/valid/AllIssues | 5.88 | 52.83 | 8.99× | 0 / 0 |
| eqfield/valid/Check | 4.72 | 46.41 | 9.84× | 0 / 0 |
| gt/invalid/AllIssues | 6.77 | 190.60 | 28.16× | 0 / 3 |
| gt/invalid/Check | 4.75 | 172.70 | 36.39× | 0 / 3 |
| gt/valid/AllIssues | 5.87 | 54.27 | 9.25× | 0 / 0 |
| gt/valid/Check | 4.89 | 50.85 | 10.40× | 0 / 0 |
| gte/invalid/AllIssues | 6.94 | 206.30 | 29.71× | 0 / 3 |
| gte/invalid/Check | 4.71 | 169.20 | 35.92× | 0 / 3 |
| gte/valid/AllIssues | 5.90 | 71.56 | 12.14× | 0 / 0 |
| gte/valid/Check | 5.04 | 68.30 | 13.55× | 0 / 0 |
| gtefield/invalid/AllIssues | 7.41 | 198.60 | 26.82× | 0 / 3 |
| gtefield/invalid/Check | 4.84 | 174.80 | 36.15× | 0 / 3 |
| gtefield/valid/AllIssues | 5.87 | 52.81 | 9.00× | 0 / 0 |
| gtefield/valid/Check | 5.07 | 47.79 | 9.43× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.78 | 206.80 | 30.50× | 0 / 3 |
| gtfield/invalid/Check | 4.77 | 168.90 | 35.40× | 0 / 3 |
| gtfield/valid/AllIssues | 5.88 | 50.95 | 8.67× | 0 / 0 |
| gtfield/valid/Check | 4.76 | 46.81 | 9.83× | 0 / 0 |
| len/invalid/AllIssues | 7.30 | 190.80 | 26.15× | 0 / 3 |
| len/invalid/Check | 4.78 | 173.70 | 36.36× | 0 / 3 |
| len/valid/AllIssues | 7.16 | 60.03 | 8.38× | 0 / 0 |
| len/valid/Check | 4.78 | 51.00 | 10.68× | 0 / 0 |
| lt/invalid/AllIssues | 6.89 | 226.00 | 32.78× | 0 / 3 |
| lt/invalid/Check | 5.12 | 196.90 | 38.46× | 0 / 3 |
| lt/valid/AllIssues | 6.05 | 67.14 | 11.10× | 0 / 0 |
| lt/valid/Check | 4.88 | 60.25 | 12.35× | 0 / 0 |
| lte/invalid/AllIssues | 7.06 | 223.80 | 31.71× | 0 / 3 |
| lte/invalid/Check | 4.92 | 191.50 | 38.93× | 0 / 3 |
| lte/valid/AllIssues | 5.99 | 69.05 | 11.52× | 0 / 0 |
| lte/valid/Check | 5.04 | 62.76 | 12.45× | 0 / 0 |
| ltefield/invalid/AllIssues | 7.60 | 215.00 | 28.29× | 0 / 3 |
| ltefield/invalid/Check | 4.93 | 178.90 | 36.30× | 0 / 3 |
| ltefield/valid/AllIssues | 6.57 | 57.11 | 8.70× | 0 / 0 |
| ltefield/valid/Check | 5.31 | 55.13 | 10.38× | 0 / 0 |
| ltfield/invalid/AllIssues | 7.42 | 228.10 | 30.72× | 0 / 3 |
| ltfield/invalid/Check | 5.40 | 217.80 | 40.30× | 0 / 3 |
| ltfield/valid/AllIssues | 6.70 | 57.20 | 8.54× | 0 / 0 |
| ltfield/valid/Check | 5.31 | 49.49 | 9.31× | 0 / 0 |
| max/invalid/AllIssues | 7.28 | 242.00 | 33.26× | 0 / 3 |
| max/invalid/Check | 5.87 | 218.20 | 37.17× | 0 / 3 |
| max/valid/AllIssues | 5.97 | 70.38 | 11.79× | 0 / 0 |
| max/valid/Check | 5.01 | 67.72 | 13.51× | 0 / 0 |
| min/invalid/AllIssues | 6.80 | 217.50 | 31.99× | 0 / 3 |
| min/invalid/Check | 4.87 | 192.90 | 39.59× | 0 / 3 |
| min/valid/AllIssues | 6.60 | 69.23 | 10.49× | 0 / 0 |
| min/valid/Check | 4.79 | 64.65 | 13.51× | 0 / 0 |
| ne/invalid/AllIssues | 7.28 | 195.10 | 26.81× | 0 / 3 |
| ne/invalid/Check | 4.78 | 171.50 | 35.91× | 0 / 3 |
| ne/valid/AllIssues | 5.84 | 55.32 | 9.47× | 0 / 0 |
| ne/valid/Check | 4.99 | 52.95 | 10.60× | 0 / 0 |
| nefield/invalid/AllIssues | 6.85 | 196.60 | 28.70× | 0 / 3 |
| nefield/invalid/Check | 4.69 | 185.30 | 39.48× | 0 / 3 |
| nefield/valid/AllIssues | 5.86 | 52.45 | 8.96× | 0 / 0 |
| nefield/valid/Check | 4.72 | 46.14 | 9.77× | 0 / 0 |
| omitempty/valid/AllIssues | 5.91 | 46.77 | 7.92× | 0 / 0 |
| omitempty/valid/Check | 4.69 | 42.42 | 9.04× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.93 | 529.90 | 76.41× | 0 / 12 |
| excluded_if/invalid/Check | 4.99 | 393.40 | 78.87× | 0 / 9 |
| excluded_if/valid/AllIssues | 6.01 | 235.40 | 39.16× | 0 / 3 |
| excluded_if/valid/Check | 5.28 | 236.30 | 44.77× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 7.07 | 489.80 | 69.27× | 0 / 12 |
| excluded_unless/invalid/Check | 4.75 | 362.40 | 76.25× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.35 | 234.10 | 36.85× | 0 / 3 |
| excluded_unless/valid/Check | 4.98 | 244.60 | 49.13× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.13 | 587.60 | 82.39× | 0 / 12 |
| excluded_with/invalid/Check | 4.86 | 412.80 | 84.90× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.01 | 230.20 | 38.30× | 0 / 3 |
| excluded_with/valid/Check | 5.24 | 233.10 | 44.50× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.75 | 620.60 | 91.94× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.79 | 485.40 | 101.31× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.81 | 287.40 | 49.49× | 0 / 4 |
| excluded_with_all/valid/Check | 4.76 | 283.10 | 59.46× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.83 | 480.30 | 70.27× | 0 / 12 |
| excluded_without/invalid/Check | 4.75 | 369.30 | 77.83× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.86 | 239.70 | 40.91× | 0 / 3 |
| excluded_without/valid/Check | 4.81 | 236.20 | 49.15× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.78 | 591.80 | 87.27× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.75 | 464.10 | 97.62× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 6.04 | 253.70 | 42.03× | 0 / 3 |
| excluded_without_all/valid/Check | 4.75 | 257.20 | 54.18× | 0 / 3 |
| required_if/invalid/AllIssues | 7.06 | 532.10 | 75.34× | 0 / 12 |
| required_if/invalid/Check | 5.08 | 430.50 | 84.83× | 0 / 9 |
| required_if/valid/AllIssues | 5.91 | 220.80 | 37.34× | 0 / 2 |
| required_if/valid/Check | 4.76 | 227.90 | 47.86× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.86 | 546.70 | 79.73× | 0 / 12 |
| required_unless/invalid/Check | 4.85 | 394.00 | 81.30× | 0 / 9 |
| required_unless/valid/AllIssues | 5.99 | 232.70 | 38.85× | 0 / 3 |
| required_unless/valid/Check | 4.95 | 224.90 | 45.45× | 0 / 3 |
| required_with/invalid/AllIssues | 6.80 | 497.40 | 73.19× | 0 / 12 |
| required_with/invalid/Check | 4.73 | 388.90 | 82.17× | 0 / 9 |
| required_with/valid/AllIssues | 5.86 | 225.00 | 38.39× | 0 / 3 |
| required_with/valid/Check | 4.68 | 221.40 | 47.34× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.84 | 660.10 | 96.48× | 0 / 15 |
| required_with_all/invalid/Check | 4.96 | 550.80 | 111.00× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.87 | 257.30 | 43.82× | 0 / 3 |
| required_with_all/valid/Check | 4.80 | 251.20 | 52.32× | 0 / 3 |
| required_without/invalid/AllIssues | 7.01 | 481.30 | 68.62× | 0 / 11 |
| required_without/invalid/Check | 4.96 | 352.80 | 71.20× | 0 / 8 |
| required_without/valid/AllIssues | 6.07 | 228.10 | 37.58× | 0 / 3 |
| required_without/valid/Check | 5.01 | 227.70 | 45.42× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.62 | 441.40 | 66.71× | 0 / 12 |
| required_without_all/invalid/Check | 4.64 | 327.10 | 70.50× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.90 | 198.70 | 33.67× | 0 / 4 |
| required_without_all/valid/Check | 4.63 | 196.60 | 42.49× | 0 / 4 |
| skip_unless/invalid/AllIssues | 7.04 | 460.10 | 65.38× | 0 / 11 |
| skip_unless/invalid/Check | 4.67 | 341.70 | 73.09× | 0 / 8 |
| skip_unless/valid/AllIssues | 6.41 | 238.50 | 37.21× | 0 / 2 |
| skip_unless/valid/Check | 4.64 | 203.80 | 43.95× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 190.70 | 695.10 | 3.64× | 5 / 14 |
| dive/invalid/Check | 38.32 | 662.70 | 17.29× | 0 / 13 |
| dive/valid/AllIssues | 145.10 | 398.20 | 2.74× | 4 / 7 |
| dive/valid/Check | 39.03 | 414.10 | 10.61× | 0 / 7 |
| excluded_with/invalid/AllIssues | 7.12 | 378.50 | 53.18× | 0 / 8 |
| excluded_with/invalid/Check | 4.94 | 325.20 | 65.88× | 0 / 7 |
| excluded_with/valid/AllIssues | 6.19 | 189.80 | 30.64× | 0 / 2 |
| excluded_with/valid/Check | 4.86 | 180.20 | 37.07× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 7.12 | 469.30 | 65.89× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.97 | 440.40 | 88.63× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 6.30 | 243.60 | 38.68× | 0 / 3 |
| excluded_with_all/valid/Check | 4.78 | 244.30 | 51.09× | 0 / 3 |
| excluded_without/invalid/AllIssues | 7.18 | 388.50 | 54.07× | 0 / 8 |
| excluded_without/invalid/Check | 4.98 | 407.70 | 81.93× | 0 / 7 |
| excluded_without/valid/AllIssues | 6.97 | 177.50 | 25.46× | 0 / 2 |
| excluded_without/valid/Check | 5.08 | 175.70 | 34.60× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.67 | 464.20 | 69.54× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.86 | 432.30 | 88.97× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.97 | 183.70 | 30.76× | 0 / 2 |
| excluded_without_all/valid/Check | 4.75 | 185.30 | 39.05× | 0 / 2 |
| gt/invalid/AllIssues | 110.20 | 570.90 | 5.18× | 3 / 12 |
| gt/invalid/Check | 17.42 | 502.30 | 28.83× | 0 / 11 |
| gt/valid/AllIssues | 34.16 | 175.30 | 5.13× | 1 / 2 |
| gt/valid/Check | 13.19 | 168.80 | 12.80× | 0 / 2 |
| gte/invalid/AllIssues | 6.63 | 220.30 | 33.20× | 0 / 4 |
| gte/invalid/Check | 4.81 | 172.20 | 35.79× | 0 / 3 |
| gte/valid/AllIssues | 5.60 | 48.66 | 8.69× | 0 / 0 |
| gte/valid/Check | 4.62 | 44.31 | 9.60× | 0 / 0 |
| len/invalid/AllIssues | 62.21 | 409.90 | 6.59× | 2 / 9 |
| len/invalid/Check | 13.81 | 374.50 | 27.12× | 0 / 8 |
| len/valid/AllIssues | 5.88 | 49.91 | 8.49× | 0 / 0 |
| len/valid/Check | 4.80 | 45.95 | 9.56× | 0 / 0 |
| lt/invalid/AllIssues | 6.54 | 215.20 | 32.89× | 0 / 4 |
| lt/invalid/Check | 4.83 | 166.10 | 34.36× | 0 / 3 |
| lte/invalid/AllIssues | 6.69 | 209.70 | 31.33× | 0 / 4 |
| lte/invalid/Check | 4.81 | 162.10 | 33.68× | 0 / 3 |
| min/invalid/AllIssues | 6.72 | 215.20 | 32.02× | 0 / 4 |
| min/invalid/Check | 4.78 | 165.90 | 34.73× | 0 / 3 |
| min/valid/AllIssues | 5.87 | 49.11 | 8.36× | 0 / 0 |
| min/valid/Check | 4.81 | 44.41 | 9.23× | 0 / 0 |
| omitempty/invalid/AllIssues | 7.19 | 230.60 | 32.09× | 0 / 4 |
| omitempty/invalid/Check | 4.87 | 180.20 | 37.02× | 0 / 3 |
| omitempty/valid/AllIssues | 6.16 | 47.87 | 7.77× | 0 / 0 |
| omitempty/valid/Check | 4.77 | 42.15 | 8.84× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.58 | 237.20 | 36.03× | 0 / 4 |
| omitzero/invalid/Check | 4.88 | 181.10 | 37.13× | 0 / 3 |
| omitzero/valid/AllIssues | 6.04 | 46.96 | 7.77× | 0 / 0 |
| omitzero/valid/Check | 4.82 | 40.59 | 8.42× | 0 / 0 |
| required/invalid/AllIssues | 121.30 | 602.80 | 4.97× | 4 / 12 |
| required/invalid/Check | 23.65 | 559.10 | 23.64× | 0 / 11 |
| required/valid/AllIssues | 6.20 | 46.59 | 7.52× | 0 / 0 |
| required/valid/Check | 5.13 | 40.50 | 7.89× | 0 / 0 |
| required_if/invalid/AllIssues | 6.99 | 384.40 | 54.99× | 0 / 8 |
| required_if/invalid/Check | 5.05 | 373.10 | 73.81× | 0 / 7 |
| required_if/valid/AllIssues | 6.80 | 204.20 | 30.02× | 0 / 2 |
| required_if/valid/Check | 4.76 | 194.60 | 40.88× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.70 | 350.40 | 52.31× | 0 / 7 |
| required_unless/invalid/Check | 4.58 | 280.30 | 61.16× | 0 / 6 |
| required_unless/valid/AllIssues | 6.09 | 190.70 | 31.31× | 0 / 2 |
| required_unless/valid/Check | 4.95 | 191.50 | 38.71× | 0 / 2 |
| required_with/invalid/AllIssues | 6.83 | 420.20 | 61.54× | 0 / 9 |
| required_with/invalid/Check | 4.97 | 378.00 | 76.00× | 0 / 8 |
| required_with/valid/AllIssues | 6.44 | 203.90 | 31.65× | 0 / 2 |
| required_with/valid/Check | 5.29 | 196.10 | 37.09× | 0 / 2 |
| required_with_all/invalid/AllIssues | 7.24 | 436.90 | 60.35× | 0 / 9 |
| required_with_all/invalid/Check | 5.29 | 384.90 | 72.69× | 0 / 8 |
| required_with_all/valid/AllIssues | 6.00 | 196.30 | 32.73× | 0 / 2 |
| required_with_all/valid/Check | 5.12 | 190.80 | 37.26× | 0 / 2 |
| required_without/valid/AllIssues | 5.95 | 191.80 | 32.26× | 0 / 2 |
| required_without/valid/Check | 4.78 | 176.00 | 36.84× | 0 / 2 |
| required_without_all/valid/AllIssues | 6.10 | 200.80 | 32.93× | 0 / 2 |
| required_without_all/valid/Check | 5.14 | 203.40 | 39.55× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.69 | 410.00 | 61.31× | 0 / 9 |
| skip_unless/invalid/Check | 4.95 | 327.90 | 66.22× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.98 | 177.60 | 29.68× | 0 / 1 |
| skip_unless/valid/Check | 4.96 | 173.60 | 35.00× | 0 / 1 |
| unique/invalid/AllIssues | 49.82 | 444.40 | 8.92× | 0 / 8 |
| unique/invalid/Check | 47.13 | 362.10 | 7.68× | 0 / 7 |
| unique/valid/AllIssues | 54.79 | 276.60 | 5.05× | 0 / 4 |
| unique/valid/Check | 53.17 | 259.80 | 4.89× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.50 | 589.30 | 78.57× | 0 / 14 |
| eqcsfield/invalid/Check | 5.69 | 495.70 | 87.12× | 0 / 11 |
| eqcsfield/valid/AllIssues | 7.42 | 204.50 | 27.55× | 0 / 2 |
| eqcsfield/valid/Check | 5.92 | 198.00 | 33.44× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.53 | 353.10 | 46.87× | 0 / 8 |
| eqfield/invalid/Check | 6.03 | 304.30 | 50.48× | 0 / 8 |
| eqfield/valid/AllIssues | 7.04 | 140.80 | 20.00× | 0 / 2 |
| eqfield/valid/Check | 5.84 | 140.50 | 24.04× | 0 / 2 |
| gt/invalid/AllIssues | 74.60 | 1082.00 | 14.50× | 1 / 31 |
| gt/invalid/Check | 18.38 | 1004.00 | 54.62× | 0 / 28 |
| gt/valid/AllIssues | 27.00 | 122.50 | 4.54× | 0 / 1 |
| gt/valid/Check | 26.03 | 126.00 | 4.84× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.62 | 608.80 | 79.85× | 0 / 14 |
| gtcsfield/invalid/Check | 5.82 | 468.00 | 80.37× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.73 | 302.60 | 44.94× | 0 / 5 |
| gtcsfield/valid/Check | 5.67 | 295.50 | 52.10× | 0 / 5 |
| gte/invalid/AllIssues | 32.50 | 291.50 | 8.97× | 0 / 4 |
| gte/invalid/Check | 32.72 | 248.40 | 7.59× | 0 / 4 |
| gte/valid/AllIssues | 33.50 | 142.80 | 4.26× | 0 / 1 |
| gte/valid/Check | 33.09 | 136.70 | 4.13× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.50 | 581.90 | 77.57× | 0 / 14 |
| gtecsfield/invalid/Check | 6.25 | 487.20 | 77.99× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.89 | 313.20 | 45.48× | 0 / 5 |
| gtecsfield/valid/Check | 5.91 | 320.10 | 54.19× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.77 | 342.30 | 44.08× | 0 / 8 |
| gtefield/invalid/Check | 5.91 | 296.40 | 50.14× | 0 / 8 |
| gtefield/valid/AllIssues | 6.82 | 173.70 | 25.48× | 0 / 4 |
| gtefield/valid/Check | 5.89 | 186.50 | 31.68× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.50 | 322.80 | 43.02× | 0 / 8 |
| gtfield/invalid/Check | 5.89 | 309.90 | 52.65× | 0 / 8 |
| gtfield/valid/AllIssues | 6.82 | 176.10 | 25.81× | 0 / 4 |
| gtfield/valid/Check | 5.79 | 170.10 | 29.36× | 0 / 4 |
| lt/invalid/AllIssues | 32.04 | 279.50 | 8.72× | 0 / 4 |
| lt/invalid/Check | 31.43 | 233.00 | 7.41× | 0 / 4 |
| lt/valid/AllIssues | 35.41 | 141.60 | 4.00× | 0 / 1 |
| lt/valid/Check | 34.17 | 130.30 | 3.81× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.90 | 643.10 | 81.37× | 0 / 14 |
| ltcsfield/invalid/Check | 6.04 | 470.50 | 77.85× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.84 | 304.90 | 44.54× | 0 / 5 |
| ltcsfield/valid/Check | 5.71 | 309.50 | 54.17× | 0 / 5 |
| lte/invalid/AllIssues | 32.09 | 277.60 | 8.65× | 0 / 4 |
| lte/invalid/Check | 31.98 | 241.40 | 7.55× | 0 / 4 |
| lte/valid/AllIssues | 32.91 | 140.70 | 4.28× | 0 / 1 |
| lte/valid/Check | 32.54 | 135.80 | 4.17× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.43 | 568.50 | 76.51× | 0 / 14 |
| ltecsfield/invalid/Check | 5.95 | 469.40 | 78.84× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.65 | 299.90 | 45.10× | 0 / 5 |
| ltecsfield/valid/Check | 5.86 | 299.90 | 51.21× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.58 | 331.70 | 43.77× | 0 / 8 |
| ltefield/invalid/Check | 5.78 | 293.50 | 50.80× | 0 / 8 |
| ltefield/valid/AllIssues | 6.71 | 176.80 | 26.37× | 0 / 4 |
| ltefield/valid/Check | 5.91 | 174.30 | 29.48× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.57 | 332.00 | 43.86× | 0 / 8 |
| ltfield/invalid/Check | 5.74 | 284.60 | 49.56× | 0 / 8 |
| ltfield/valid/AllIssues | 6.75 | 174.80 | 25.88× | 0 / 4 |
| ltfield/valid/Check | 5.79 | 167.20 | 28.90× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.43 | 417.60 | 56.18× | 0 / 8 |
| necsfield/invalid/Check | 5.70 | 316.40 | 55.51× | 0 / 7 |
| necsfield/valid/AllIssues | 6.63 | 301.60 | 45.51× | 0 / 5 |
| necsfield/valid/Check | 5.64 | 298.00 | 52.86× | 0 / 5 |
| nefield/invalid/AllIssues | 7.44 | 277.20 | 37.24× | 0 / 5 |
| nefield/invalid/Check | 5.69 | 228.20 | 40.12× | 0 / 5 |
| nefield/valid/AllIssues | 6.63 | 162.80 | 24.54× | 0 / 4 |
| nefield/valid/Check | 5.69 | 155.60 | 27.36× | 0 / 4 |
| required/invalid/AllIssues | 27.60 | 572.10 | 20.73× | 0 / 13 |
| required/invalid/Check | 25.99 | 461.70 | 17.76× | 0 / 11 |
| required/valid/AllIssues | 13.93 | 144.30 | 10.36× | 0 / 2 |
| required/valid/Check | 12.82 | 139.80 | 10.90× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.50× / — | 3.09× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 20.43× / 39.96× | 17.30× / 35.79× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.58× / 38.88× | 18.55× / 33.22× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.14× / 12.73× | 6.87× / 13.57× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.57× / 16.50× | 4.60× / 16.27× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.29× / 39.20× | 20.80× / 31.56× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.17× / 5.41× | 6.49× / 5.44× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.76× / 24.01× | 5.65× / 21.40× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.47× / 6.96× | 3.40× / 6.76× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.83× / 44.77× | 7.59× / 33.71× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.61× / 82.21× | 41.24× / 19.14× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 14.81× / 1.81× | 14.99× / 1.84× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.98× / 32.19× | 7.53× / 26.61× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.91× / 32.15× | 7.38× / 26.70× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.60× / 34.06× | 8.48× / 27.23× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 9.58× / — | 9.06× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 44.77× / 78.87× | 39.16× / 76.41× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 49.13× / 76.25× | 36.85× / 69.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 44.50× / 84.90× | 38.30× / 82.39× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 59.46× / 101.31× | 49.49× / 91.94× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.15× / 77.83× | 40.91× / 70.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 54.18× / 97.62× | 42.03× / 87.27× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.02× / 23.22× | 5.78× / 21.32× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.04× / 15.41× | 2.16× / 14.33× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 9.24× / 230.77× | 8.01× / 14.87× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.23× / 35.53× | 11.35× / 30.00× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.17× / 37.53× | 8.91× / 29.06× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.21× / 36.72× | 8.87× / 28.55× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.27× / 48.73× | 19.10× / 37.67× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 16.37× / 15.35× | 16.03× / 14.61× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.33× / 18.13× | 3.73× / 19.16× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.99× / 6.34× | 2.28× / 7.40× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 10.04× / 39.99× | 8.60× / 22.25× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.74× / 31.42× | 6.04× / 24.19× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.00× / 31.80× | 7.76× / 29.97× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 11.47× / 35.75× | 10.81× / 30.82× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.13× / 36.09× | 8.72× / 28.75× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.37× / 36.44× | 9.05× / 28.32× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.96× / 31.85× | 8.68× / 27.68× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.48× / 29.14× | 4.44× / 25.31× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.84× / 36.14× | 8.43× / 29.85× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.00× / — | 9.10× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.08× / 39.52× | 12.83× / 32.23× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 17.02× / 35.57× | 14.43× / 30.20× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.92× / 43.59× | 7.17× / 34.79× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.39× / — | 4.57× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.62× / 40.71× | 6.16× / 30.36× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.59× / 35.33× | 8.45× / 27.26× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 17.39× / 42.23× | 18.57× / 35.26× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 12.86× / 35.40× | 11.21× / 27.60× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 47.86× / 84.83× | 37.34× / 75.34× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 45.45× / 81.30× | 38.85× / 79.73× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 47.34× / 82.17× | 38.39× / 73.19× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 52.32× / 111.00× | 43.82× / 96.48× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.42× / 71.20× | 37.58× / 68.62× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 42.49× / 70.50× | 33.67× / 66.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 43.95× / 73.09× | 37.21× / 65.38× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.47× / 32.77× | 7.59× / 27.90× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.27× / 33.89× | 7.40× / 26.58× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.25× / 39.12× | 17.40× / 31.89× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.87× / 29.79× | 6.38× / 26.03× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.95× / 22.81× | 10.90× / 23.10× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.45× / 23.81× | 11.20× / 22.45× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.34%** of runtime statements. The union with the new upstream and core tests covers **97.34%** (0 additional statements out of 640). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in the rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive | 145.10 | 2.74× | 4 | False |
| Maps/unique | 54.79 | 5.05× | 0 | False |
| Rules/ipv6 | 48.38 | 2.28× | 0 | True |
| Rules/alphaunicode | 44.52 | 4.60× | 0 | False |
| Rules/email | 42.94 | 14.99× | 0 | False |
| Times/lt | 35.41 | 4.00× | 0 | False |
| Maps/gt | 34.16 | 5.13× | 1 | False |
| Times/gte | 33.50 | 4.26× | 0 | False |

## Reproduce

Run correctness first in benchmarks/validator:

```sh
# After changing the source pin or recorder:
go run ./cmd/upstream-capture
# Normal deterministic generation:
go generate ./...
go run ./cmd/upstream-import -source testdata/upstream -output upstream -check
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
  --milestone 'Expanded capture baseline' docs/upstream-expanded-cases-2026-10-11.json \
  --milestone 'Duration support' docs/upstream-duration-cases-2026-10-11.json \
  --milestone 'Omission controls' docs/upstream-features-cases-2026-10-11.json \
  --milestone 'Conditional rules' docs/upstream-conditional-cases-2026-10-11.json \
  --milestone 'Map support' docs/upstream-maps-cases-2026-10-12.json \
  --milestone 'Time support' docs/upstream-times-cases-2026-10-12.json \
  --milestone 'Simplification and map speed' docs/upstream-simplify-cases-2026-10-12.json \
  --current-label 'Email and HTTP URL speed' \
  --date 2026-10-12
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Pass repeated --milestone LABEL REPORT arguments and --current-label LABEL to retain feature progress across saved reports. Use the JSON matrix for absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 6 | 0 | 0 | 0 | 11 |
| TestDatePtrValidationIssueValidation | 0 | 1 | 0 | 0 | 0 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 2 | 4 | 8 | 22 |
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
| TestIsNeFieldValidation | 8 | 6 | 5 | 1 | 11 |
| TestIsNeValidation | 9 | 4 | 4 | 2 | 2 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 8 | 6 | 5 | 1 | 12 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 9 | 4 | 4 | 2 | 2 |
| TestIsEqIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestOneOfValidation | 7 | 0 | 0 | 0 | 25 |
| TestOneOfCIValidation | 0 | 0 | 0 | 0 | 32 |
| TestNoneOfValidation | 0 | 0 | 0 | 0 | 31 |
| TestNoneOfCIValidation | 0 | 0 | 0 | 0 | 26 |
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
| TestStructOnlyValidation | 0 | 0 | 1 | 6 | 21 |
| TestGtField | 8 | 10 | 12 | 20 | 30 |
| TestLtField | 7 | 10 | 12 | 20 | 28 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 7 | 10 | 12 | 20 | 29 |
| TestGteField | 7 | 10 | 12 | 20 | 29 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 0 | 0 | 0 | 0 | 3 |
| TestIsGt | 8 | 6 | 6 | 2 | 3 |
| TestIsGte | 8 | 6 | 6 | 2 | 3 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 8 | 6 | 6 | 2 | 3 |
| TestIsLte | 8 | 6 | 6 | 2 | 3 |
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
| TestStructUint64Validation | 0 | 0 | 0 | 0 | 22 |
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
| TestUniqueValidation | 16 | 0 | 0 | 0 | 37 |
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
| TestRequiredIf | 0 | 0 | 19 | 0 | 7 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 2 |
| TestRequiredUnless | 0 | 4 | 28 | 0 | 7 |
| TestSkipUnless | 0 | 1 | 24 | 0 | 7 |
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
| TestRequiredIfWithNilBytesSlice | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 0 | 0 | 0 | 15 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are available in benchmarks/validator/upstream/inventory.json. The pinned source and license are in benchmarks/validator/testdata/upstream.
