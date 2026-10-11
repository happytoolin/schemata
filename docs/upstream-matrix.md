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

### Time rule gains

These counts compare this report with the last saved milestone. Complete structs appear in the totals above. Derived entries retain their projected tag and are grouped by its first rule.

| Rule | Added variable calls | Added field groups | Added isolated rules |
|---|---:|---:|---:|
| required | 0 | 21 | 26 |
| gt | 2 | 5 | 7 |
| gte | 2 | 2 | 4 |
| lt | 2 | 2 | 4 |
| lte | 2 | 2 | 4 |
| gtfield | 3 | 0 | 2 |
| gtefield | 2 | 0 | 2 |
| ltefield | 2 | 0 | 2 |
| ltfield | 2 | 0 | 2 |
| eqcsfield | 1 | 2 | 0 |
| eqfield | 1 | 2 | 0 |
| gtecsfield | 0 | 3 | 0 |
| ltecsfield | 0 | 3 | 0 |
| necsfield | 1 | 2 | 0 |
| nefield | 1 | 2 | 0 |
| gtcsfield | 0 | 2 | 0 |
| ltcsfield | 0 | 2 | 0 |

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
| dive/invalid | 21.76 | 537.50 | 24.70× | 1 / 19 |
| dive/valid | 4.17 | 344.20 | 82.62× | 0 / 11 |
| empty | 1.89 | 33.55 | 17.75× | 0 / 0 |
| integer_bounds/high | 2.31 | 272.50 | 118.12× | 0 / 8 |
| integer_bounds/low | 2.33 | 248.00 | 106.67× | 0 / 8 |
| integer_bounds/valid | 1.89 | 95.94 | 50.82× | 0 / 1 |
| length/invalid | 3.63 | 260.40 | 71.70× | 0 / 8 |
| length/valid | 5.20 | 84.01 | 16.17× | 0 / 1 |
| multiple_rules/valid | 4.40 | 147.50 | 33.50× | 0 / 1 |
| nested/invalid | 3.81 | 722.40 | 189.76× | 0 / 21 |
| nested/nil | 2.38 | 209.90 | 88.27× | 0 / 6 |
| nested/valid | 2.25 | 313.30 | 139.31× | 0 / 8 |
| required_pointers/nil | 3.59 | 527.80 | 147.10× | 0 / 16 |
| required_pointers/zero | 2.02 | 207.20 | 102.57× | 0 / 6 |
| required_slice/nil | 2.43 | 260.70 | 107.46× | 0 / 8 |
| required_slice/valid | 1.88 | 82.39 | 43.89× | 0 / 1 |
| required_values/invalid | 3.55 | 648.00 | 182.64× | 0 / 22 |
| required_values/valid | 2.05 | 156.40 | 76.44× | 0 / 3 |
| siblings/invalid | 2.46 | 328.60 | 133.79× | 0 / 11 |
| siblings/valid | 1.87 | 164.70 | 88.07× | 0 / 4 |
| slice_bounds/empty | 2.37 | 261.50 | 110.57× | 0 / 8 |
| slice_bounds/long | 2.32 | 287.70 | 124.22× | 0 / 8 |
| slice_bounds/valid | 1.88 | 110.50 | 58.75× | 0 / 1 |
| string_bounds/empty | 3.55 | 259.30 | 73.06× | 0 / 8 |
| string_bounds/long | 6.54 | 288.80 | 44.16× | 0 / 8 |
| string_bounds/valid | 4.81 | 104.40 | 21.69× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.46 | 462.10 | 71.55× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.53 | 281.10 | 62.04× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.19 | 141.00 | 27.17× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.42 | 136.00 | 30.78× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 116.10 | 2715.00 | 23.39× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 5.03 | 1736.00 | 345.27× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 26.85 | 868.90 | 32.36× | 1 / 24 |
| TestArrayStructNamespace/invalid/Check | 4.72 | 557.80 | 118.05× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.65 | 387.60 | 58.25× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.51 | 214.20 | 47.50× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.64 | 68.78 | 12.19× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.55 | 64.13 | 14.09× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.60 | 393.30 | 51.76× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.58 | 234.20 | 42.01× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.09 | 94.32 | 13.30× | 0 / 1 |
| TestChangeTag/valid/Check | 5.71 | 90.64 | 15.86× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 26.29 | 460.80 | 17.53× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.40 | 297.20 | 12.18× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.51 | 158.80 | 10.24× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.28 | 153.90 | 10.78× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.76 | 440.90 | 56.80× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.50 | 273.30 | 42.05× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.55 | 139.80 | 18.52× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.61 | 135.90 | 20.55× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 7.32 | 738.90 | 100.98× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 5.67 | 520.70 | 91.79× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 6.64 | 366.90 | 55.29× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 5.60 | 370.50 | 66.13× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 7.38 | 753.80 | 102.07× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 5.71 | 522.30 | 91.42× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 6.65 | 375.80 | 56.49× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 5.71 | 370.00 | 64.75× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 8.35 | 1339.00 | 160.46× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.59 | 750.90 | 163.52× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 5.19 | 65.52 | 12.62× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 4.43 | 59.45 | 13.43× | 0 / 0 |
| TestDurationType/valid/AllIssues | 5.88 | 108.80 | 18.51× | 0 / 1 |
| TestDurationType/valid/Check | 4.71 | 103.90 | 22.07× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.68 | 445.50 | 66.64× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.85 | 283.20 | 58.34× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.76 | 139.50 | 24.22× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.81 | 139.70 | 29.04× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.59 | 441.00 | 66.94× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.75 | 279.40 | 58.83× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.74 | 140.60 | 24.48× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.89 | 137.40 | 28.08× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.95 | 720.10 | 103.63× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.85 | 479.40 | 98.87× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.87 | 311.80 | 53.08× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.76 | 312.60 | 65.73× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.71 | 639.90 | 95.29× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.70 | 425.00 | 90.44× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.83 | 262.20 | 44.94× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.71 | 264.40 | 56.09× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.00 | 3208.00 | 320.80× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.88 | 2963.00 | 606.92× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.23 | 1977.00 | 317.44× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.58 | 1964.00 | 428.63× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.50 | 4141.00 | 394.38× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.53 | 3927.00 | 866.12× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.29 | 2038.00 | 323.90× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.70 | 2005.00 | 426.50× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.87 | 3318.00 | 305.24× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.69 | 3030.00 | 645.78× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.18 | 1772.00 | 286.92× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.66 | 1783.00 | 382.54× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.12 | 4260.00 | 383.09× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.55 | 4018.00 | 883.85× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.12 | 1994.00 | 325.92× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.78 | 2038.00 | 426.18× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.28 | 513.30 | 29.70× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.50 | 297.20 | 20.50× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.66 | 162.10 | 6.57× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.52 | 157.00 | 6.40× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.14 | 495.60 | 60.89× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.42 | 285.30 | 44.45× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.61 | 145.30 | 19.11× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.58 | 138.60 | 21.06× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.49 | 421.40 | 64.90× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.54 | 189.10 | 41.62× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.61 | 80.23 | 14.29× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.58 | 79.66 | 17.40× | 0 / 2 |
| TestGtField/invalid/AllIssues | 16.92 | 624.20 | 36.89× | 0 / 16 |
| TestGtField/invalid/Check | 15.14 | 422.20 | 27.89× | 0 / 11 |
| TestGtField/valid/AllIssues | 16.77 | 255.70 | 15.25× | 0 / 4 |
| TestGtField/valid/Check | 15.00 | 253.10 | 16.87× | 0 / 4 |
| TestGteField/invalid/AllIssues | 19.62 | 600.30 | 30.60× | 0 / 16 |
| TestGteField/invalid/Check | 17.51 | 422.00 | 24.10× | 0 / 11 |
| TestGteField/valid/AllIssues | 15.44 | 239.30 | 15.50× | 0 / 4 |
| TestGteField/valid/Check | 13.41 | 235.70 | 17.58× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 199.90 | 4096.00 | 20.49× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.83 | 2376.00 | 492.44× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.20 | 133.40 | 25.65× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.43 | 127.80 | 28.86× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.98 | 586.80 | 84.08× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.00 | 364.70 | 72.94× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.98 | 202.60 | 33.90× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 5.05 | 201.30 | 39.88× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 6.78 | 452.50 | 66.79× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.65 | 232.00 | 49.94× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.83 | 88.78 | 15.23× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.61 | 86.03 | 18.67× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 14.42 | 465.50 | 32.28× | 0 / 12 |
| TestIsGt/invalid/Check | 12.49 | 263.60 | 21.10× | 0 / 7 |
| TestIsGt/valid/AllIssues | 13.26 | 116.60 | 8.79× | 0 / 1 |
| TestIsGt/valid/Check | 12.29 | 110.70 | 9.01× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 17.95 | 466.30 | 25.98× | 0 / 12 |
| TestIsGte/invalid/Check | 16.78 | 275.30 | 16.41× | 0 / 7 |
| TestIsGte/valid/AllIssues | 11.47 | 116.90 | 10.19× | 0 / 1 |
| TestIsGte/valid/Check | 10.56 | 108.70 | 10.29× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 13.72 | 491.30 | 35.81× | 0 / 12 |
| TestIsLt/invalid/Check | 12.62 | 278.10 | 22.04× | 0 / 7 |
| TestIsLt/valid/AllIssues | 13.26 | 119.70 | 9.03× | 0 / 1 |
| TestIsLt/valid/Check | 12.42 | 114.00 | 9.18× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 17.84 | 476.60 | 26.72× | 0 / 12 |
| TestIsLte/invalid/Check | 16.99 | 278.30 | 16.38× | 0 / 7 |
| TestIsLte/valid/AllIssues | 11.59 | 119.60 | 10.32× | 0 / 1 |
| TestIsLte/valid/Check | 10.52 | 115.80 | 11.01× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 7.15 | 577.00 | 80.72× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 5.24 | 378.70 | 72.26× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 6.01 | 194.00 | 32.29× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 4.96 | 192.30 | 38.73× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 6.49 | 457.90 | 70.55× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.61 | 234.00 | 50.81× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.71 | 96.24 | 16.84× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.64 | 89.90 | 19.39× | 0 / 1 |
| TestKeys/invalid/AllIssues | 371.10 | 1646.00 | 4.44× | 14 / 38 |
| TestKeys/invalid/Check | 21.60 | 1519.00 | 70.32× | 0 / 37 |
| TestKeys/valid/AllIssues | 279.70 | 968.00 | 3.46× | 12 / 22 |
| TestKeys/valid/Check | 87.84 | 976.30 | 11.11× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.77 | 457.30 | 67.51× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.70 | 236.90 | 50.43× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.82 | 90.64 | 15.57× | 0 / 1 |
| TestLenValidation/valid/Check | 4.66 | 87.18 | 18.72× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.70 | 357.10 | 62.64× | 0 / 8 |
| TestLookup/valid/Check | 4.66 | 354.30 | 75.96× | 0 / 8 |
| TestLtField/invalid/AllIssues | 17.11 | 623.70 | 36.45× | 0 / 16 |
| TestLtField/invalid/Check | 9.60 | 418.60 | 43.60× | 0 / 11 |
| TestLtField/valid/AllIssues | 16.47 | 260.00 | 15.79× | 0 / 4 |
| TestLtField/valid/Check | 14.95 | 258.40 | 17.28× | 0 / 4 |
| TestLteField/invalid/AllIssues | 19.59 | 605.20 | 30.89× | 0 / 16 |
| TestLteField/invalid/Check | 10.76 | 425.80 | 39.57× | 0 / 11 |
| TestLteField/valid/AllIssues | 14.58 | 241.60 | 16.57× | 0 / 4 |
| TestLteField/valid/Check | 13.44 | 237.00 | 17.63× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 183.10 | 957.80 | 5.23× | 7 / 21 |
| TestMapDiveValidation/invalid/Check | 37.92 | 898.70 | 23.70× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 147.20 | 878.80 | 5.97× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 42.71 | 881.10 | 20.63× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 101.70 | 319.60 | 3.14× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 36.97 | 315.10 | 8.52× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 135.20 | 509.10 | 3.77× | 5 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.93 | 463.50 | 15.49× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 102.70 | 327.00 | 3.18× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 36.51 | 324.00 | 8.87× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 46.10 | 95.93 | 2.08× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.74 | 90.30 | 11.67× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 226.80 | 778.00 | 3.43× | 9 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.06 | 738.90 | 26.33× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 195.60 | 597.60 | 3.06× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 66.86 | 603.10 | 9.02× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 109.60 | 467.50 | 4.27× | 4 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 27.33 | 414.80 | 15.18× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 97.07 | 297.40 | 3.06× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 31.32 | 291.20 | 9.30× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 135.60 | 591.10 | 4.36× | 5 / 15 |
| TestMapPointerStructFallback/invalid/Check | 32.78 | 546.10 | 16.66× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 101.80 | 346.20 | 3.40× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 37.12 | 343.30 | 9.25× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 101.00 | 257.10 | 2.55× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 35.19 | 259.60 | 7.38× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 124.90 | 483.30 | 3.87× | 5 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 28.45 | 441.00 | 15.50× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 96.65 | 307.00 | 3.18× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.57 | 304.20 | 9.64× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 142.60 | 532.80 | 3.74× | 5 / 13 |
| TestMapStructBasicValidation/invalid/Check | 34.05 | 478.90 | 14.06× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 142.30 | 580.30 | 4.08× | 5 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.59 | 548.70 | 16.34× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 105.60 | 374.20 | 3.54× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 38.13 | 367.90 | 9.65× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 140.60 | 836.50 | 5.95× | 6 / 18 |
| TestMapStructNamespace/invalid/Check | 32.44 | 787.40 | 24.27× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 134.10 | 536.10 | 4.00× | 5 / 14 |
| TestMapStructPointerValidation/invalid/Check | 31.20 | 489.80 | 15.70× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 184.20 | 837.00 | 4.54× | 6 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 44.78 | 795.10 | 17.76× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 131.10 | 551.50 | 4.21× | 5 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.35 | 503.70 | 17.77× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.51 | 462.80 | 71.09× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.57 | 244.10 | 53.43× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.74 | 105.30 | 18.35× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.60 | 99.11 | 21.53× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.72 | 479.90 | 71.40× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.64 | 257.40 | 55.51× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.82 | 111.50 | 19.15× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.62 | 114.40 | 24.75× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.58 | 455.20 | 69.13× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.54 | 232.30 | 51.12× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.80 | 92.81 | 16.01× | 0 / 1 |
| TestMinValidation/valid/Check | 4.60 | 96.68 | 21.03× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 30.97 | 1074.00 | 34.68× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.77 | 638.10 | 133.80× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.54 | 465.10 | 71.14× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.83 | 463.50 | 96.02× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.68 | 582.80 | 87.27× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.84 | 376.40 | 77.72× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.91 | 281.30 | 47.64× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.78 | 282.40 | 59.04× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.58 | 396.80 | 60.29× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.51 | 188.50 | 41.77× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.52 | 119.60 | 21.68× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.56 | 115.00 | 25.24× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.03 | 526.60 | 58.30× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.93 | 316.90 | 45.76× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.74 | 155.80 | 8.31× | 0 / 1 |
| TestOmitZero/valid/Check | 18.08 | 150.90 | 8.35× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.67 | 290.70 | 43.60× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.83 | 238.70 | 49.45× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.78 | 73.61 | 12.73× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.75 | 67.28 | 14.17× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.69 | 420.20 | 62.82× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.66 | 257.40 | 55.26× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.79 | 109.90 | 18.99× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.64 | 104.00 | 22.41× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.78 | 482.50 | 71.15× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.72 | 282.20 | 59.76× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.59 | 56.62 | 10.13× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.51 | 50.28 | 11.15× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.60 | 117.70 | 21.03× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.53 | 113.70 | 25.08× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.65 | 732.30 | 110.12× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.62 | 536.70 | 116.29× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.65 | 504.20 | 75.79× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.56 | 462.70 | 101.38× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.81 | 339.30 | 58.42× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.70 | 335.80 | 71.48× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.69 | 386.60 | 57.78× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.62 | 219.30 | 47.50× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.83 | 83.80 | 14.37× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.62 | 82.07 | 17.76× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.71 | 770.70 | 114.82× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.86 | 573.40 | 118.03× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.85 | 262.00 | 44.81× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.88 | 259.30 | 53.10× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.36 | 2018.00 | 317.35× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.23 | 2109.00 | 403.40× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.66 | 1799.00 | 207.66× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.49 | 1590.00 | 289.88× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.01 | 695.90 | 99.31× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.84 | 687.40 | 117.69× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.83 | 333.40 | 57.24× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.67 | 335.20 | 71.78× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.83 | 331.30 | 56.79× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.67 | 329.40 | 70.49× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.59 | 675.30 | 102.50× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.73 | 453.20 | 95.79× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.48 | 482.40 | 74.46× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.76 | 277.80 | 58.39× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.59 | 141.50 | 25.30× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.59 | 137.00 | 29.87× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.46 | 493.60 | 76.35× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.56 | 281.60 | 61.73× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.66 | 141.70 | 25.03× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.73 | 137.30 | 29.01× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.52 | 2321.00 | 243.70× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.55 | 1213.00 | 266.59× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.26 | 360.40 | 57.54× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.87 | 368.50 | 75.73× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.56 | 3579.00 | 309.60× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.62 | 1852.00 | 401.30× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.27 | 467.80 | 74.63× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.70 | 455.90 | 96.92× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.24 | 2363.00 | 255.63× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.54 | 1239.00 | 272.67× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.16 | 349.40 | 56.73× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.64 | 353.60 | 76.12× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 296.40 | 1127.00 | 3.80× | 10 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 61.00 | 1079.00 | 17.69× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 246.20 | 906.70 | 3.68× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 79.47 | 921.40 | 11.59× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 6.60 | 397.30 | 60.18× | 0 / 12 |
| TestTimeRequired/invalid/Check | 4.52 | 239.70 | 52.98× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 7.70 | 437.50 | 56.83× | 0 / 12 |
| TestTranslations/invalid/Check | 5.53 | 232.50 | 42.04× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.71 | 561.70 | 83.75× | 0 / 13 |
| TestValuerInterface/invalid/Check | 4.68 | 289.10 | 61.79× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.83 | 219.00 | 37.55× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.73 | 215.50 | 45.56× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.62 | 190.50 | 28.79× | 0 / 3 |
| eq/invalid/Check | 4.68 | 168.60 | 36.03× | 0 / 3 |
| eq/valid/AllIssues | 5.74 | 53.57 | 9.34× | 0 / 0 |
| eq/valid/Check | 4.67 | 48.99 | 10.49× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.82 | 184.40 | 27.05× | 0 / 3 |
| eqfield/invalid/Check | 4.64 | 164.90 | 35.57× | 0 / 3 |
| eqfield/valid/AllIssues | 5.76 | 50.62 | 8.79× | 0 / 0 |
| eqfield/valid/Check | 4.66 | 45.86 | 9.85× | 0 / 0 |
| gt/invalid/AllIssues | 6.61 | 188.20 | 28.46× | 0 / 3 |
| gt/invalid/Check | 4.66 | 168.20 | 36.09× | 0 / 3 |
| gt/valid/AllIssues | 5.76 | 53.67 | 9.31× | 0 / 0 |
| gt/valid/Check | 4.66 | 49.06 | 10.53× | 0 / 0 |
| gte/invalid/AllIssues | 6.63 | 190.00 | 28.67× | 0 / 3 |
| gte/invalid/Check | 4.64 | 169.50 | 36.50× | 0 / 3 |
| gte/valid/AllIssues | 5.76 | 66.10 | 11.48× | 0 / 0 |
| gte/valid/Check | 4.63 | 65.01 | 14.03× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.61 | 187.10 | 28.29× | 0 / 3 |
| gtefield/invalid/Check | 4.65 | 165.20 | 35.50× | 0 / 3 |
| gtefield/valid/AllIssues | 5.69 | 50.76 | 8.92× | 0 / 0 |
| gtefield/valid/Check | 4.65 | 45.34 | 9.76× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.58 | 185.80 | 28.24× | 0 / 3 |
| gtfield/invalid/Check | 4.63 | 162.60 | 35.13× | 0 / 3 |
| gtfield/valid/AllIssues | 5.75 | 50.77 | 8.83× | 0 / 0 |
| gtfield/valid/Check | 4.65 | 45.33 | 9.75× | 0 / 0 |
| len/invalid/AllIssues | 6.73 | 189.00 | 28.10× | 0 / 3 |
| len/invalid/Check | 4.66 | 166.50 | 35.74× | 0 / 3 |
| len/valid/AllIssues | 5.75 | 53.34 | 9.27× | 0 / 0 |
| len/valid/Check | 4.66 | 48.67 | 10.44× | 0 / 0 |
| lt/invalid/AllIssues | 6.65 | 195.20 | 29.34× | 0 / 3 |
| lt/invalid/Check | 4.63 | 176.10 | 38.05× | 0 / 3 |
| lt/valid/AllIssues | 5.76 | 62.24 | 10.81× | 0 / 0 |
| lt/valid/Check | 4.67 | 58.26 | 12.49× | 0 / 0 |
| lte/invalid/AllIssues | 6.65 | 193.70 | 29.14× | 0 / 3 |
| lte/invalid/Check | 4.57 | 175.80 | 38.46× | 0 / 3 |
| lte/valid/AllIssues | 5.77 | 61.83 | 10.72× | 0 / 0 |
| lte/valid/Check | 4.66 | 57.55 | 12.34× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.63 | 186.40 | 28.10× | 0 / 3 |
| ltefield/invalid/Check | 4.62 | 164.90 | 35.68× | 0 / 3 |
| ltefield/valid/AllIssues | 5.75 | 50.14 | 8.72× | 0 / 0 |
| ltefield/valid/Check | 4.67 | 44.94 | 9.61× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.65 | 186.40 | 28.03× | 0 / 3 |
| ltfield/invalid/Check | 4.66 | 163.90 | 35.17× | 0 / 3 |
| ltfield/valid/AllIssues | 5.75 | 50.85 | 8.84× | 0 / 0 |
| ltfield/valid/Check | 4.66 | 45.79 | 9.83× | 0 / 0 |
| max/invalid/AllIssues | 6.66 | 198.30 | 29.76× | 0 / 3 |
| max/invalid/Check | 4.67 | 175.00 | 37.47× | 0 / 3 |
| max/valid/AllIssues | 5.69 | 64.18 | 11.29× | 0 / 0 |
| max/valid/Check | 4.63 | 60.21 | 13.00× | 0 / 0 |
| min/invalid/AllIssues | 6.73 | 202.90 | 30.13× | 0 / 3 |
| min/invalid/Check | 4.62 | 178.90 | 38.71× | 0 / 3 |
| min/valid/AllIssues | 6.47 | 66.65 | 10.31× | 0 / 0 |
| min/valid/Check | 4.66 | 62.49 | 13.42× | 0 / 0 |
| ne/invalid/AllIssues | 6.85 | 188.70 | 27.54× | 0 / 3 |
| ne/invalid/Check | 4.61 | 164.90 | 35.75× | 0 / 3 |
| ne/valid/AllIssues | 5.75 | 54.06 | 9.40× | 0 / 0 |
| ne/valid/Check | 4.66 | 49.58 | 10.64× | 0 / 0 |
| nefield/invalid/AllIssues | 6.61 | 188.00 | 28.45× | 0 / 3 |
| nefield/invalid/Check | 4.64 | 167.90 | 36.15× | 0 / 3 |
| nefield/valid/AllIssues | 5.76 | 50.98 | 8.86× | 0 / 0 |
| nefield/valid/Check | 4.63 | 45.72 | 9.86× | 0 / 0 |
| omitempty/valid/AllIssues | 5.75 | 45.05 | 7.84× | 0 / 0 |
| omitempty/valid/Check | 4.67 | 39.72 | 8.50× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.68 | 515.20 | 77.08× | 0 / 12 |
| excluded_if/invalid/Check | 4.83 | 387.60 | 80.22× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.83 | 247.40 | 42.46× | 0 / 3 |
| excluded_if/valid/Check | 4.75 | 237.30 | 49.97× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.71 | 489.60 | 73.02× | 0 / 12 |
| excluded_unless/invalid/Check | 4.71 | 367.30 | 77.92× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.87 | 224.20 | 38.23× | 0 / 3 |
| excluded_unless/valid/Check | 4.72 | 217.80 | 46.16× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.84 | 525.30 | 76.83× | 0 / 12 |
| excluded_with/invalid/Check | 4.70 | 395.70 | 84.21× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.85 | 237.10 | 40.53× | 0 / 3 |
| excluded_with/valid/Check | 4.66 | 232.40 | 49.90× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.78 | 627.10 | 92.45× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.75 | 502.20 | 105.62× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.84 | 290.50 | 49.74× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 290.00 | 61.41× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.71 | 497.00 | 74.06× | 0 / 12 |
| excluded_without/invalid/Check | 4.67 | 381.50 | 81.62× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.79 | 248.30 | 42.85× | 0 / 3 |
| excluded_without/valid/Check | 4.69 | 244.90 | 52.18× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.71 | 587.10 | 87.47× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.74 | 467.40 | 98.59× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.76 | 261.40 | 45.38× | 0 / 3 |
| excluded_without_all/valid/Check | 4.69 | 251.60 | 53.61× | 0 / 3 |
| required_if/invalid/AllIssues | 6.78 | 524.80 | 77.37× | 0 / 12 |
| required_if/invalid/Check | 4.87 | 400.90 | 82.25× | 0 / 9 |
| required_if/valid/AllIssues | 5.80 | 219.40 | 37.83× | 0 / 2 |
| required_if/valid/Check | 4.66 | 214.70 | 46.03× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.77 | 485.40 | 71.74× | 0 / 12 |
| required_unless/invalid/Check | 4.71 | 370.10 | 78.54× | 0 / 9 |
| required_unless/valid/AllIssues | 5.93 | 220.40 | 37.17× | 0 / 3 |
| required_unless/valid/Check | 4.71 | 218.60 | 46.37× | 0 / 3 |
| required_with/invalid/AllIssues | 6.65 | 494.40 | 74.31× | 0 / 12 |
| required_with/invalid/Check | 4.70 | 382.20 | 81.25× | 0 / 9 |
| required_with/valid/AllIssues | 5.77 | 220.10 | 38.13× | 0 / 3 |
| required_with/valid/Check | 4.66 | 216.10 | 46.34× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.73 | 661.30 | 98.20× | 0 / 15 |
| required_with_all/invalid/Check | 4.79 | 554.80 | 115.75× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.83 | 259.70 | 44.52× | 0 / 3 |
| required_with_all/valid/Check | 4.70 | 256.40 | 54.58× | 0 / 3 |
| required_without/invalid/AllIssues | 6.90 | 493.10 | 71.48× | 0 / 11 |
| required_without/invalid/Check | 4.89 | 366.50 | 74.89× | 0 / 8 |
| required_without/valid/AllIssues | 6.02 | 237.60 | 39.45× | 0 / 3 |
| required_without/valid/Check | 4.96 | 227.90 | 45.99× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.53 | 452.80 | 69.31× | 0 / 12 |
| required_without_all/invalid/Check | 4.61 | 327.70 | 71.15× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.78 | 201.80 | 34.90× | 0 / 4 |
| required_without_all/valid/Check | 4.64 | 194.80 | 41.96× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.78 | 465.80 | 68.74× | 0 / 11 |
| skip_unless/invalid/Check | 4.67 | 349.20 | 74.73× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.78 | 200.20 | 34.66× | 0 / 2 |
| skip_unless/valid/Check | 4.65 | 197.30 | 42.44× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 164.90 | 638.10 | 3.87× | 5 / 14 |
| dive/invalid/Check | 36.10 | 589.50 | 16.33× | 0 / 13 |
| dive/valid/AllIssues | 122.30 | 369.70 | 3.02× | 4 / 7 |
| dive/valid/Check | 41.85 | 366.70 | 8.76× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.52 | 349.90 | 53.70× | 0 / 8 |
| excluded_with/invalid/Check | 4.63 | 304.10 | 65.62× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.88 | 176.20 | 29.96× | 0 / 2 |
| excluded_with/valid/Check | 4.64 | 172.40 | 37.16× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.58 | 454.30 | 69.04× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.54 | 413.10 | 91.01× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.80 | 241.50 | 41.63× | 0 / 3 |
| excluded_with_all/valid/Check | 4.67 | 233.00 | 49.93× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.50 | 346.20 | 53.30× | 0 / 8 |
| excluded_without/invalid/Check | 4.60 | 294.10 | 63.91× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.81 | 170.20 | 29.27× | 0 / 2 |
| excluded_without/valid/Check | 4.70 | 167.20 | 35.60× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.53 | 445.20 | 68.20× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.47 | 405.40 | 90.63× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.85 | 186.50 | 31.86× | 0 / 2 |
| excluded_without_all/valid/Check | 4.60 | 184.30 | 40.07× | 0 / 2 |
| gt/invalid/AllIssues | 103.70 | 547.50 | 5.28× | 3 / 12 |
| gt/invalid/Check | 18.25 | 482.20 | 26.42× | 0 / 11 |
| gt/valid/AllIssues | 33.47 | 166.40 | 4.97× | 1 / 2 |
| gt/valid/Check | 13.54 | 162.90 | 12.03× | 0 / 2 |
| gte/invalid/AllIssues | 6.43 | 205.30 | 31.90× | 0 / 4 |
| gte/invalid/Check | 4.55 | 157.90 | 34.70× | 0 / 3 |
| gte/valid/AllIssues | 5.58 | 48.71 | 8.72× | 0 / 0 |
| gte/valid/Check | 4.58 | 44.50 | 9.73× | 0 / 0 |
| len/invalid/AllIssues | 63.08 | 411.10 | 6.52× | 2 / 9 |
| len/invalid/Check | 14.81 | 359.40 | 24.27× | 0 / 8 |
| len/valid/AllIssues | 5.85 | 48.73 | 8.33× | 0 / 0 |
| len/valid/Check | 4.79 | 44.28 | 9.24× | 0 / 0 |
| lt/invalid/AllIssues | 6.47 | 204.90 | 31.69× | 0 / 4 |
| lt/invalid/Check | 4.68 | 157.90 | 33.72× | 0 / 3 |
| lte/invalid/AllIssues | 6.46 | 206.20 | 31.94× | 0 / 4 |
| lte/invalid/Check | 4.67 | 158.80 | 34.04× | 0 / 3 |
| min/invalid/AllIssues | 6.69 | 208.30 | 31.12× | 0 / 4 |
| min/invalid/Check | 4.75 | 163.10 | 34.32× | 0 / 3 |
| min/valid/AllIssues | 5.83 | 49.57 | 8.50× | 0 / 0 |
| min/valid/Check | 4.77 | 45.83 | 9.60× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.72 | 222.40 | 33.08× | 0 / 4 |
| omitempty/invalid/Check | 4.83 | 175.70 | 36.38× | 0 / 3 |
| omitempty/valid/AllIssues | 5.79 | 47.88 | 8.27× | 0 / 0 |
| omitempty/valid/Check | 4.70 | 42.68 | 9.09× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.52 | 229.80 | 35.25× | 0 / 4 |
| omitzero/invalid/Check | 4.75 | 174.60 | 36.77× | 0 / 3 |
| omitzero/valid/AllIssues | 5.74 | 45.90 | 7.99× | 0 / 0 |
| omitzero/valid/Check | 4.79 | 40.61 | 8.48× | 0 / 0 |
| required/invalid/AllIssues | 112.10 | 552.30 | 4.93× | 4 / 12 |
| required/invalid/Check | 27.21 | 497.80 | 18.29× | 0 / 11 |
| required/valid/AllIssues | 5.75 | 42.72 | 7.42× | 0 / 0 |
| required/valid/Check | 4.61 | 39.58 | 8.58× | 0 / 0 |
| required_if/invalid/AllIssues | 6.71 | 374.50 | 55.82× | 0 / 8 |
| required_if/invalid/Check | 4.67 | 325.60 | 69.71× | 0 / 7 |
| required_if/valid/AllIssues | 5.79 | 202.80 | 35.05× | 0 / 2 |
| required_if/valid/Check | 4.64 | 197.50 | 42.55× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.54 | 327.00 | 50.00× | 0 / 7 |
| required_unless/invalid/Check | 4.52 | 281.80 | 62.37× | 0 / 6 |
| required_unless/valid/AllIssues | 5.89 | 180.40 | 30.61× | 0 / 2 |
| required_unless/valid/Check | 4.69 | 172.80 | 36.85× | 0 / 2 |
| required_with/invalid/AllIssues | 6.49 | 365.00 | 56.25× | 0 / 9 |
| required_with/invalid/Check | 4.55 | 319.20 | 70.11× | 0 / 8 |
| required_with/valid/AllIssues | 5.75 | 181.00 | 31.46× | 0 / 2 |
| required_with/valid/Check | 4.63 | 176.50 | 38.08× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.47 | 371.20 | 57.36× | 0 / 9 |
| required_with_all/invalid/Check | 4.57 | 320.80 | 70.21× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.85 | 179.90 | 30.77× | 0 / 2 |
| required_with_all/valid/Check | 4.65 | 180.40 | 38.80× | 0 / 2 |
| required_without/valid/AllIssues | 5.77 | 182.80 | 31.70× | 0 / 2 |
| required_without/valid/Check | 4.63 | 177.90 | 38.39× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.83 | 198.50 | 34.07× | 0 / 2 |
| required_without_all/valid/Check | 4.66 | 196.30 | 42.10× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.50 | 368.70 | 56.70× | 0 / 9 |
| skip_unless/invalid/Check | 4.55 | 324.10 | 71.22× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.81 | 173.40 | 29.87× | 0 / 1 |
| skip_unless/valid/Check | 4.71 | 165.50 | 35.14× | 0 / 1 |
| unique/invalid/AllIssues | 51.90 | 414.70 | 7.99× | 0 / 8 |
| unique/invalid/Check | 50.16 | 347.80 | 6.93× | 0 / 7 |
| unique/valid/AllIssues | 58.61 | 252.90 | 4.31× | 0 / 4 |
| unique/valid/Check | 58.14 | 245.40 | 4.22× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 7.46 | 578.00 | 77.49× | 0 / 14 |
| eqcsfield/invalid/Check | 5.71 | 442.40 | 77.52× | 0 / 11 |
| eqcsfield/valid/AllIssues | 6.68 | 199.90 | 29.93× | 0 / 2 |
| eqcsfield/valid/Check | 5.74 | 194.50 | 33.87× | 0 / 2 |
| eqfield/invalid/AllIssues | 7.42 | 324.70 | 43.78× | 0 / 8 |
| eqfield/invalid/Check | 5.63 | 287.60 | 51.05× | 0 / 8 |
| eqfield/valid/AllIssues | 6.66 | 135.20 | 20.29× | 0 / 2 |
| eqfield/valid/Check | 5.67 | 133.20 | 23.51× | 0 / 2 |
| gt/invalid/AllIssues | 67.74 | 963.20 | 14.22× | 1 / 31 |
| gt/invalid/Check | 17.32 | 867.10 | 50.06× | 0 / 28 |
| gt/valid/AllIssues | 25.92 | 120.70 | 4.66× | 0 / 1 |
| gt/valid/Check | 24.98 | 113.20 | 4.53× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 7.35 | 564.50 | 76.78× | 0 / 14 |
| gtcsfield/invalid/Check | 5.58 | 440.90 | 78.94× | 0 / 11 |
| gtcsfield/valid/AllIssues | 6.62 | 298.50 | 45.06× | 0 / 5 |
| gtcsfield/valid/Check | 5.62 | 293.50 | 52.26× | 0 / 5 |
| gte/invalid/AllIssues | 31.77 | 277.60 | 8.74× | 0 / 4 |
| gte/invalid/Check | 31.46 | 235.10 | 7.47× | 0 / 4 |
| gte/valid/AllIssues | 31.94 | 133.90 | 4.19× | 0 / 1 |
| gte/valid/Check | 31.74 | 129.80 | 4.09× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 7.47 | 566.70 | 75.89× | 0 / 14 |
| gtecsfield/invalid/Check | 5.58 | 445.10 | 79.80× | 0 / 11 |
| gtecsfield/valid/AllIssues | 6.68 | 312.60 | 46.78× | 0 / 5 |
| gtecsfield/valid/Check | 5.70 | 310.60 | 54.46× | 0 / 5 |
| gtefield/invalid/AllIssues | 7.54 | 323.40 | 42.90× | 0 / 8 |
| gtefield/invalid/Check | 5.70 | 281.00 | 49.29× | 0 / 8 |
| gtefield/valid/AllIssues | 6.75 | 172.00 | 25.49× | 0 / 4 |
| gtefield/valid/Check | 5.73 | 168.70 | 29.44× | 0 / 4 |
| gtfield/invalid/AllIssues | 7.41 | 325.10 | 43.86× | 0 / 8 |
| gtfield/invalid/Check | 5.70 | 283.60 | 49.80× | 0 / 8 |
| gtfield/valid/AllIssues | 6.68 | 174.70 | 26.16× | 0 / 4 |
| gtfield/valid/Check | 5.79 | 167.00 | 28.87× | 0 / 4 |
| lt/invalid/AllIssues | 31.59 | 267.20 | 8.46× | 0 / 4 |
| lt/invalid/Check | 31.25 | 225.20 | 7.21× | 0 / 4 |
| lt/valid/AllIssues | 31.89 | 132.40 | 4.15× | 0 / 1 |
| lt/valid/Check | 31.36 | 126.30 | 4.03× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 7.40 | 572.80 | 77.45× | 0 / 14 |
| ltcsfield/invalid/Check | 5.58 | 440.00 | 78.80× | 0 / 11 |
| ltcsfield/valid/AllIssues | 6.52 | 292.30 | 44.85× | 0 / 5 |
| ltcsfield/valid/Check | 5.58 | 295.90 | 52.99× | 0 / 5 |
| lte/invalid/AllIssues | 31.57 | 270.60 | 8.57× | 0 / 4 |
| lte/invalid/Check | 31.26 | 228.90 | 7.32× | 0 / 4 |
| lte/valid/AllIssues | 31.79 | 134.30 | 4.22× | 0 / 1 |
| lte/valid/Check | 31.47 | 128.90 | 4.10× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 7.35 | 559.90 | 76.22× | 0 / 14 |
| ltecsfield/invalid/Check | 5.66 | 438.20 | 77.48× | 0 / 11 |
| ltecsfield/valid/AllIssues | 6.69 | 309.40 | 46.25× | 0 / 5 |
| ltecsfield/valid/Check | 5.80 | 303.90 | 52.43× | 0 / 5 |
| ltefield/invalid/AllIssues | 7.48 | 323.60 | 43.26× | 0 / 8 |
| ltefield/invalid/Check | 5.71 | 282.10 | 49.42× | 0 / 8 |
| ltefield/valid/AllIssues | 6.75 | 176.00 | 26.06× | 0 / 4 |
| ltefield/valid/Check | 5.75 | 168.00 | 29.24× | 0 / 4 |
| ltfield/invalid/AllIssues | 7.41 | 325.20 | 43.86× | 0 / 8 |
| ltfield/invalid/Check | 5.76 | 278.80 | 48.39× | 0 / 8 |
| ltfield/valid/AllIssues | 6.80 | 172.70 | 25.39× | 0 / 4 |
| ltfield/valid/Check | 5.76 | 170.30 | 29.59× | 0 / 4 |
| necsfield/invalid/AllIssues | 7.40 | 409.10 | 55.31× | 0 / 8 |
| necsfield/invalid/Check | 5.66 | 326.80 | 57.78× | 0 / 7 |
| necsfield/valid/AllIssues | 6.71 | 295.70 | 44.06× | 0 / 5 |
| necsfield/valid/Check | 5.59 | 295.30 | 52.86× | 0 / 5 |
| nefield/invalid/AllIssues | 7.47 | 270.90 | 36.24× | 0 / 5 |
| nefield/invalid/Check | 5.68 | 235.90 | 41.55× | 0 / 5 |
| nefield/valid/AllIssues | 6.62 | 159.80 | 24.16× | 0 / 4 |
| nefield/valid/Check | 5.63 | 155.80 | 27.68× | 0 / 4 |
| required/invalid/AllIssues | 27.41 | 566.40 | 20.66× | 0 / 13 |
| required/invalid/Check | 25.74 | 450.00 | 17.48× | 0 / 11 |
| required/valid/AllIssues | 13.47 | 142.70 | 10.59× | 0 / 2 |
| required/valid/Check | 12.74 | 137.80 | 10.82× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.45× / — | 3.01× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.93× / 42.76× | 17.07× / 35.44× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.25× / 39.57× | 18.93× / 32.96× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.97× / 13.04× | 6.90× / 13.23× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.64× / 16.54× | 4.74× / 16.07× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.84× / 39.41× | 20.47× / 30.01× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.20× / 5.47× | 6.54× / 5.63× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 6.60× / 22.76× | 5.77× / 21.88× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.58× / 7.13× | 3.62× / 7.69× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.58× / 40.59× | 7.36× / 32.16× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.72× / 82.18× | 39.86× / 18.39× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.07× / 1.61× | 4.12× / 1.64× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.07× / 32.38× | 7.71× / 26.22× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.00× / 31.05× | 7.62× / 26.38× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.51× / 34.48× | 8.47× / 26.82× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 14 / 9 | 0 | 10.01× / — | 8.98× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.97× / 80.22× | 42.46× / 77.08× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 46.16× / 77.92× | 38.23× / 73.02× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 49.90× / 84.21× | 40.53× / 76.83× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 61.41× / 105.62× | 49.74× / 92.45× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 52.18× / 81.62× | 42.85× / 74.06× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 53.61× / 98.59× | 45.38× / 87.47× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.97× / 22.47× | 5.85× / 21.01× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.26× / 15.97× | 2.36× / 14.36× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 73 / 23 | 0 | 8.92× / 234.50× | 8.12× / 14.80× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 30 / 6 | 1 | 12.47× / 35.16× | 11.41× / 28.34× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 17 / 13 | 0 | 10.27× / 35.36× | 9.13× / 27.48× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 18 / 13 | 0 | 10.36× / 34.90× | 9.18× / 28.29× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.32× / 45.17× | 19.79× / 42.01× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.15× / 3.26× | 3.18× / 3.27× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.35× / 17.19× | 3.64× / 17.70× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 7.16× | 2.02× / 6.88× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.24× / 37.75× | 8.38× / 21.64× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.60× / 30.12× | 6.54× / 25.41× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 22 / 3 | 0 | 8.36× / 32.27× | 7.70× / 26.39× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 29 / 5 | 1 | 12.31× / 36.10× | 10.77× / 28.98× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 17 / 13 | 0 | 10.52× / 35.53× | 9.01× / 27.80× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 17 / 12 | 0 | 10.40× / 35.79× | 9.20× / 28.16× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.99× / 32.01× | 8.87× / 27.62× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.81× / 29.95× | 4.90× / 24.87× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.79× / 34.53× | 8.70× / 27.72× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 14 / 7 | 0 | 10.57× / — | 9.44× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.32× / 40.04× | 12.72× / 30.86× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.58× / 34.73× | 14.20× / 29.33× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 7.67× / 43.03× | 7.21× / 34.78× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.46× / — | 4.67× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.10× / 38.93× | 6.76× / 29.81× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.26× / 34.38× | 8.42× / 27.30× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.66× / 41.00× | 18.75× / 32.59× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 218 / 115 | 2 | 13.78× / 36.96× | 11.22× / 28.51× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.03× / 82.25× | 37.83× / 77.37× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 46.37× / 78.54× | 37.17× / 71.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 46.34× / 81.25× | 38.13× / 74.31× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.58× / 115.75× | 44.52× / 98.20× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 45.99× / 74.89× | 39.45× / 71.48× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 41.96× / 71.15× | 34.90× / 69.31× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 42.44× / 74.73× | 34.66× / 68.74× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.68× / 32.87× | 7.98× / 27.21× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.17× / 32.64× | 7.58× / 26.34× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.43× / 36.41× | 17.94× / 31.07× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.88× / 30.37× | 6.86× / 25.18× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.99× / 22.86× | 10.83× / 21.96× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.18× / 23.03× | 11.01× / 22.21× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.13%** of runtime statements. The union with the new upstream and core tests covers **97.13%** (0 additional statements out of 593). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in the rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/email | 155.90 | 4.12× | 3 | False |
| Rules/http_url | 123.40 | 3.18× | 0 | False |
| Maps/dive | 122.30 | 3.02× | 4 | False |
| Maps/unique | 58.61 | 4.31× | 0 | False |
| Rules/alphaunicode | 42.14 | 4.74× | 0 | False |
| Rules/ipv6 | 39.69 | 2.02× | 0 | False |
| Maps/gt | 33.47 | 4.97× | 1 | False |
| Times/gte | 31.94 | 4.19× | 0 | False |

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
  --current-label 'Time support' \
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
