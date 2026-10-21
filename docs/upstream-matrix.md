# Upstream validator support and speed matrix

Recorded 2026-10-21. Upstream: go-playground/validator v10.30.5.

The adapter runs **1804 cases across 69 upstream tag names** from 125 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 376 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 323 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 757 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 348 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 271 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**1782 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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

### Conditional rule gains

Added derived cases compare this report with the last saved milestone. Complete structs appear in the feature progress totals above; they can contain several rules.

| Rule | Added field groups | Added isolated rules |
|---|---:|---:|
| required_if | 15 | 0 |
| required_unless | 3 | 0 |
| skip_unless | 3 | 0 |
| excluded_if | 0 | 0 |
| excluded_unless | 0 | 0 |
| excluded_with | 0 | 0 |
| excluded_with_all | 0 | 0 |
| excluded_without | 0 | 0 |
| excluded_without_all | 0 | 0 |
| required_with | 0 | 0 |
| required_with_all | 0 | 0 |
| required_without | 0 | 0 |
| required_without_all | 0 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Cross-struct sibling checks | 181 | 93 | 42 | 88 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 54 | 30 | 17 | 24 | 15 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| semver | 47 | 47 | 0 | 0 | 1 |
| port | 46 | 23 | 23 | 23 | 1 |
| url | 44 | 44 | 0 | 0 | 1 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| https_url | 42 | 42 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |
| spicedb | 37 | 37 | 0 | 0 | 1 |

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
| dive/invalid | 33.54 | 917.80 | 27.36× | 1 / 19 |
| dive/valid | 3.96 | 579.00 | 146.21× | 0 / 11 |
| empty | 2.72 | 53.77 | 19.75× | 0 / 0 |
| integer_bounds/high | 3.53 | 545.70 | 154.41× | 0 / 8 |
| integer_bounds/low | 3.37 | 509.00 | 151.13× | 0 / 8 |
| integer_bounds/valid | 3.01 | 147.60 | 49.04× | 0 / 1 |
| length/invalid | 5.42 | 473.20 | 87.35× | 0 / 8 |
| length/valid | 7.58 | 134.10 | 17.70× | 0 / 1 |
| multiple_rules/valid | 6.25 | 203.20 | 32.51× | 0 / 1 |
| nested/invalid | 5.09 | 1150.00 | 225.71× | 0 / 21 |
| nested/nil | 3.54 | 407.10 | 115.07× | 0 / 6 |
| nested/valid | 3.77 | 494.80 | 131.39× | 0 / 8 |
| required_pointers/nil | 5.83 | 1168.00 | 200.34× | 0 / 16 |
| required_pointers/zero | 3.31 | 323.10 | 97.73× | 0 / 6 |
| required_slice/nil | 3.15 | 486.70 | 154.56× | 0 / 8 |
| required_slice/valid | 2.81 | 129.40 | 46.00× | 0 / 1 |
| required_values/invalid | 5.77 | 1326.00 | 229.65× | 0 / 22 |
| required_values/valid | 3.12 | 255.80 | 82.12× | 0 / 3 |
| siblings/invalid | 3.41 | 576.40 | 168.98× | 0 / 11 |
| siblings/valid | 2.53 | 225.30 | 89.02× | 0 / 4 |
| slice_bounds/empty | 3.38 | 434.80 | 128.72× | 0 / 8 |
| slice_bounds/long | 3.34 | 572.30 | 171.40× | 0 / 8 |
| slice_bounds/valid | 2.65 | 149.00 | 56.16× | 0 / 1 |
| string_bounds/empty | 4.64 | 509.20 | 109.77× | 0 / 8 |
| string_bounds/long | 10.45 | 524.90 | 50.23× | 0 / 8 |
| string_bounds/valid | 7.18 | 153.00 | 21.30× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.25 | 759.50 | 82.10× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 6.80 | 451.20 | 66.36× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 7.76 | 239.60 | 30.88× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 7.25 | 204.40 | 28.19× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 119.50 | 4133.00 | 34.59× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 7.97 | 2692.00 | 337.72× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 44.49 | 1305.00 | 29.33× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 7.62 | 918.10 | 120.49× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 7.12 | 576.10 | 80.94× | 0 / 12 |
| TestBoolEqual/invalid/Check | 7.56 | 278.40 | 36.81× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.49 | 101.00 | 11.90× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.07 | 94.53 | 15.57× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 11.83 | 674.30 | 57.00× | 0 / 12 |
| TestChangeTag/invalid/Check | 8.90 | 381.40 | 42.85× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 10.76 | 146.60 | 13.62× | 0 / 1 |
| TestChangeTag/valid/Check | 9.56 | 147.80 | 15.47× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 36.29 | 763.70 | 21.04× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 32.98 | 494.00 | 14.98× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 21.54 | 231.60 | 10.75× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 20.31 | 234.20 | 11.53× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 13.29 | 710.40 | 53.45× | 0 / 14 |
| TestContainsValidation/invalid/Check | 11.00 | 473.70 | 43.06× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 13.03 | 229.70 | 17.63× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.85 | 218.60 | 20.15× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 12.55 | 1202.00 | 95.78× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.36 | 904.40 | 96.58× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 10.70 | 621.00 | 58.04× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 9.45 | 579.60 | 61.33× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.10 | 1119.00 | 100.81× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 9.00 | 918.50 | 102.06× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 9.44 | 591.50 | 62.69× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 8.11 | 571.20 | 70.41× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 13.02 | 2008.00 | 154.22× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.29 | 1233.00 | 169.07× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.06 | 93.73 | 11.63× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 7.51 | 88.14 | 11.73× | 0 / 0 |
| TestDurationType/valid/AllIssues | 8.80 | 175.00 | 19.88× | 0 / 1 |
| TestDurationType/valid/Check | 7.63 | 168.00 | 22.01× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 10.60 | 700.50 | 66.08× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 7.87 | 476.10 | 60.48× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 10.38 | 207.50 | 19.99× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 8.35 | 219.70 | 26.33× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 10.99 | 719.40 | 65.46× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 8.10 | 491.60 | 60.67× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 10.59 | 229.70 | 21.69× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.92 | 229.80 | 29.03× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 10.99 | 1165.00 | 106.01× | 0 / 16 |
| TestExcludedIf/invalid/Check | 9.20 | 856.70 | 93.15× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 10.54 | 493.40 | 46.81× | 0 / 5 |
| TestExcludedIf/valid/Check | 8.14 | 529.40 | 65.04× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 10.11 | 1069.00 | 105.74× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 8.85 | 767.20 | 86.72× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 9.47 | 434.90 | 45.91× | 0 / 4 |
| TestExcludedUnless/valid/Check | 8.41 | 401.70 | 47.78× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 16.44 | 6414.00 | 390.15× | 0 / 64 |
| TestExcludedWith/invalid/Check | 7.43 | 5620.00 | 756.29× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 11.20 | 3433.00 | 306.52× | 0 / 30 |
| TestExcludedWith/valid/Check | 8.28 | 3915.00 | 473.05× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 16.77 | 7224.00 | 430.77× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 7.81 | 6945.00 | 889.59× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 9.94 | 3676.00 | 369.82× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 6.85 | 3545.00 | 517.52× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 16.20 | 6429.00 | 396.85× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 8.02 | 5286.00 | 659.18× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 10.09 | 2916.00 | 289.00× | 0 / 29 |
| TestExcludedWithout/valid/Check | 8.13 | 3141.00 | 386.54× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 18.23 | 7433.00 | 407.73× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.31 | 7436.00 | 1017.65× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 9.23 | 3699.00 | 400.85× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 7.96 | 3233.00 | 406.10× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 24.35 | 842.10 | 34.58× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 21.18 | 514.90 | 24.31× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 35.29 | 255.10 | 7.23× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 35.17 | 240.70 | 6.84× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 13.07 | 859.80 | 65.78× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 11.95 | 541.70 | 45.33× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 13.81 | 250.80 | 18.16× | 0 / 3 |
| TestExcludesValidation/valid/Check | 11.29 | 232.80 | 20.62× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 11.07 | 716.90 | 64.76× | 0 / 10 |
| TestExistsValidation/invalid/Check | 8.23 | 384.00 | 46.68× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 9.27 | 130.30 | 14.05× | 0 / 2 |
| TestExistsValidation/valid/Check | 7.35 | 124.10 | 16.88× | 0 / 2 |
| TestGtField/invalid/AllIssues | 24.68 | 1005.00 | 40.72× | 0 / 16 |
| TestGtField/invalid/Check | 21.61 | 750.10 | 34.71× | 0 / 11 |
| TestGtField/valid/AllIssues | 23.05 | 431.10 | 18.70× | 0 / 4 |
| TestGtField/valid/Check | 19.86 | 416.60 | 20.98× | 0 / 4 |
| TestGteField/invalid/AllIssues | 26.82 | 1088.00 | 40.57× | 0 / 16 |
| TestGteField/invalid/Check | 25.85 | 781.30 | 30.22× | 0 / 11 |
| TestGteField/valid/AllIssues | 23.18 | 415.60 | 17.93× | 0 / 4 |
| TestGteField/valid/Check | 19.70 | 415.70 | 21.10× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 89.99 | 3301.00 | 36.68× | 1 / 46 |
| TestInterfaceErrValidation/invalid/Check | 8.66 | 2030.00 | 234.30× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 8.65 | 250.80 | 28.99× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.09 | 226.70 | 31.98× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 11.26 | 958.80 | 85.15× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 9.19 | 691.50 | 75.21× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 10.05 | 334.40 | 33.27× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.49 | 315.70 | 37.18× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 9.64 | 749.20 | 77.71× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 8.40 | 445.80 | 53.07× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 10.48 | 145.90 | 13.92× | 0 / 1 |
| TestIsEqValidation/valid/Check | 8.78 | 138.80 | 15.80× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 23.51 | 800.20 | 34.04× | 0 / 12 |
| TestIsGt/invalid/Check | 20.79 | 497.10 | 23.91× | 0 / 7 |
| TestIsGt/valid/AllIssues | 22.88 | 189.00 | 8.26× | 0 / 1 |
| TestIsGt/valid/Check | 20.71 | 184.30 | 8.90× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 25.58 | 826.50 | 32.31× | 0 / 12 |
| TestIsGte/invalid/Check | 31.62 | 535.00 | 16.92× | 0 / 7 |
| TestIsGte/valid/AllIssues | 19.84 | 186.60 | 9.41× | 0 / 1 |
| TestIsGte/valid/Check | 17.99 | 180.30 | 10.02× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 21.06 | 849.40 | 40.33× | 0 / 12 |
| TestIsLt/invalid/Check | 20.70 | 538.90 | 26.03× | 0 / 7 |
| TestIsLt/valid/AllIssues | 23.21 | 199.60 | 8.60× | 0 / 1 |
| TestIsLt/valid/Check | 19.43 | 197.50 | 10.16× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 27.19 | 779.40 | 28.66× | 0 / 12 |
| TestIsLte/invalid/Check | 29.18 | 551.10 | 18.89× | 0 / 7 |
| TestIsLte/valid/AllIssues | 17.69 | 192.80 | 10.90× | 0 / 1 |
| TestIsLte/valid/Check | 19.25 | 186.50 | 9.69× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 12.01 | 929.60 | 77.40× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.62 | 742.30 | 86.16× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 9.33 | 324.00 | 34.72× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 8.20 | 343.20 | 41.88× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.63 | 770.40 | 72.47× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 8.28 | 444.10 | 53.63× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 8.89 | 154.30 | 17.35× | 0 / 1 |
| TestIsNeValidation/valid/Check | 7.44 | 137.60 | 18.50× | 0 / 1 |
| TestKeys/invalid/AllIssues | 192.20 | 3384.00 | 17.61× | 1 / 38 |
| TestKeys/invalid/Check | 35.14 | 3139.00 | 89.33× | 0 / 37 |
| TestKeys/valid/AllIssues | 108.50 | 1659.00 | 15.29× | 0 / 22 |
| TestKeys/valid/Check | 110.70 | 1849.00 | 16.70× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 9.78 | 811.40 | 83.00× | 0 / 12 |
| TestLenValidation/invalid/Check | 9.34 | 465.60 | 49.84× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 9.21 | 139.60 | 15.16× | 0 / 1 |
| TestLenValidation/valid/Check | 8.53 | 124.30 | 14.57× | 0 / 1 |
| TestLookup/valid/AllIssues | 10.53 | 591.80 | 56.20× | 0 / 8 |
| TestLookup/valid/Check | 7.65 | 677.80 | 88.59× | 0 / 8 |
| TestLtField/invalid/AllIssues | 25.21 | 989.70 | 39.26× | 0 / 16 |
| TestLtField/invalid/Check | 14.73 | 718.70 | 48.79× | 0 / 11 |
| TestLtField/valid/AllIssues | 20.79 | 449.00 | 21.60× | 0 / 4 |
| TestLtField/valid/Check | 20.94 | 387.60 | 18.51× | 0 / 4 |
| TestLteField/invalid/AllIssues | 24.69 | 1107.00 | 44.84× | 0 / 16 |
| TestLteField/invalid/Check | 14.30 | 753.40 | 52.69× | 0 / 11 |
| TestLteField/valid/AllIssues | 20.57 | 386.00 | 18.77× | 0 / 4 |
| TestLteField/valid/Check | 20.05 | 411.40 | 20.52× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 135.00 | 1751.00 | 12.97× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 49.58 | 1662.00 | 33.52× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 62.26 | 1588.00 | 25.51× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 50.03 | 1549.00 | 30.96× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 44.90 | 571.20 | 12.72× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 46.11 | 560.90 | 12.16× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 97.11 | 908.10 | 9.35× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 43.25 | 886.80 | 20.50× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 49.13 | 572.30 | 11.65× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 43.98 | 578.10 | 13.14× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 11.05 | 168.90 | 15.29× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 12.49 | 172.20 | 13.79× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 120.50 | 1382.00 | 11.47× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 42.87 | 1437.00 | 33.52× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 79.45 | 1007.00 | 12.67× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 74.42 | 1066.00 | 14.32× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 47.38 | 932.80 | 19.69× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 33.30 | 810.10 | 24.33× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 39.59 | 355.50 | 8.98× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 40.08 | 380.80 | 9.50× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 68.91 | 732.50 | 10.63× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 30.70 | 601.00 | 19.58× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 41.20 | 571.10 | 13.86× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 40.60 | 423.60 | 10.43× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 35.05 | 366.90 | 10.47× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 36.28 | 407.90 | 11.24× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 64.38 | 531.70 | 8.26× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 31.84 | 563.10 | 17.69× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 35.33 | 345.60 | 9.78× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 36.37 | 331.50 | 9.11× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 67.50 | 591.30 | 8.76× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 33.95 | 526.10 | 15.50× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 70.06 | 647.10 | 9.24× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.73 | 574.70 | 17.04× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 46.69 | 483.80 | 10.36× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 38.85 | 396.70 | 10.21× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 99.75 | 1441.00 | 14.45× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 42.64 | 1249.00 | 29.29× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 92.29 | 956.20 | 10.36× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 33.85 | 834.50 | 24.65× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 116.10 | 1335.00 | 11.50× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 47.55 | 1329.00 | 27.95× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 102.20 | 913.10 | 8.93× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 39.62 | 778.40 | 19.65× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.59 | 712.20 | 74.30× | 0 / 12 |
| TestMaxValidation/invalid/Check | 6.83 | 448.80 | 65.74× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 9.33 | 150.10 | 16.09× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.54 | 134.70 | 17.86× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.00 | 697.70 | 69.77× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 7.03 | 443.00 | 63.05× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 8.45 | 171.70 | 20.31× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 7.22 | 160.10 | 22.18× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.94 | 630.20 | 63.39× | 0 / 12 |
| TestMinValidation/invalid/Check | 6.77 | 392.00 | 57.90× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 7.68 | 130.90 | 17.03× | 0 / 1 |
| TestMinValidation/valid/Check | 6.53 | 124.40 | 19.05× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 53.60 | 1673.00 | 31.21× | 1 / 27 |
| TestNameNamespace/invalid/Check | 7.02 | 1035.00 | 147.41× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 9.59 | 698.80 | 72.84× | 0 / 12 |
| TestNameNamespace/valid/Check | 7.75 | 724.60 | 93.56× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 10.28 | 868.60 | 84.49× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 7.37 | 592.90 | 80.45× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 8.21 | 395.00 | 48.10× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 6.79 | 409.80 | 60.37× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 9.69 | 534.30 | 55.13× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 5.91 | 287.00 | 48.55× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 7.19 | 161.40 | 22.46× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 7.02 | 150.50 | 21.43× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 9.20 | 581.80 | 63.24× | 0 / 14 |
| TestOmitZero/invalid/Check | 9.29 | 512.40 | 55.14× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 23.81 | 181.60 | 7.63× | 0 / 1 |
| TestOmitZero/valid/Check | 19.46 | 185.40 | 9.53× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 9.40 | 420.80 | 44.75× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 6.36 | 368.90 | 57.98× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 9.22 | 100.50 | 10.90× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 7.90 | 93.37 | 11.82× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.01 | 636.40 | 63.58× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 6.68 | 416.30 | 62.35× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 8.95 | 164.30 | 18.35× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 6.85 | 152.50 | 22.26× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 9.98 | 640.30 | 64.18× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.36 | 430.20 | 58.49× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 8.46 | 90.22 | 10.67× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 7.63 | 74.24 | 9.73× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 8.56 | 174.70 | 20.40× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.13 | 167.60 | 23.49× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 10.41 | 4198.00 | 403.27× | 0 / 31 |
| TestRequiredIf/valid/Check | 9.69 | 3812.00 | 393.35× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 10.40 | 1132.00 | 108.85× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.65 | 851.70 | 111.28× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 9.70 | 857.80 | 88.41× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.20 | 764.90 | 106.27× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 9.26 | 495.40 | 53.53× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 7.98 | 467.80 | 58.64× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 9.99 | 1060.00 | 106.07× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 7.48 | 818.70 | 109.51× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 8.36 | 560.90 | 67.13× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 7.37 | 559.50 | 75.97× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 10.24 | 584.60 | 57.09× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 7.55 | 355.70 | 47.11× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 9.02 | 115.20 | 12.78× | 0 / 1 |
| TestRequiredPtr/valid/Check | 7.87 | 108.70 | 13.82× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 10.60 | 1369.00 | 129.15× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.73 | 972.60 | 125.87× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 9.93 | 1719.00 | 173.15× | 0 / 14 |
| TestRequiredUnless/valid/Check | 9.16 | 1741.00 | 190.02× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 9.69 | 3965.00 | 409.18× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 8.96 | 3473.00 | 387.61× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 13.31 | 3157.00 | 237.19× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 9.67 | 2754.00 | 284.68× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.46 | 1174.00 | 102.44× | 0 / 11 |
| TestRequiredWithout/valid/Check | 11.43 | 1187.00 | 103.85× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 9.49 | 480.30 | 50.62× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 8.18 | 513.80 | 62.80× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 9.99 | 495.40 | 49.59× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 8.76 | 479.60 | 54.72× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 9.86 | 1144.00 | 115.98× | 0 / 15 |
| TestSkipUnless/invalid/Check | 7.64 | 771.70 | 100.94× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 10.86 | 4253.00 | 391.62× | 0 / 33 |
| TestSkipUnless/valid/Check | 9.87 | 4603.00 | 466.41× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 9.26 | 738.10 | 79.71× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 7.17 | 460.40 | 64.19× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 9.22 | 236.30 | 25.63× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 6.81 | 218.00 | 32.03× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.05 | 755.60 | 75.18× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 7.55 | 466.20 | 61.75× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 9.07 | 228.20 | 25.17× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.70 | 219.70 | 28.54× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 14.08 | 4050.00 | 287.64× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 7.22 | 2331.00 | 322.63× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.23 | 539.40 | 58.43× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 8.73 | 577.30 | 66.14× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 19.50 | 6322.00 | 324.21× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 7.54 | 3625.00 | 481.02× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 10.31 | 798.80 | 77.48× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 8.14 | 736.30 | 90.50× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 15.49 | 4167.00 | 269.01× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 7.15 | 2376.00 | 332.12× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 10.59 | 645.80 | 60.98× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 8.96 | 617.90 | 69.00× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 14.33 | 3893.00 | 271.67× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 8.48 | 2295.00 | 270.48× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 10.55 | 469.10 | 44.46× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 8.47 | 432.20 | 51.02× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 202.70 | 2088.00 | 10.30× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 74.86 | 2172.00 | 29.01× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 113.80 | 1656.00 | 14.55× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 102.30 | 1584.00 | 15.48× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 10.42 | 759.10 | 72.85× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.83 | 444.60 | 56.77× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 13.23 | 738.10 | 55.79× | 0 / 12 |
| TestTranslations/invalid/Check | 10.21 | 448.70 | 43.95× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 11.14 | 942.00 | 84.56× | 0 / 12 |
| TestValuerInterface/invalid/Check | 9.15 | 525.80 | 57.44× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 9.80 | 358.60 | 36.59× | 0 / 3 |
| TestValuerInterface/valid/Check | 8.34 | 348.40 | 41.75× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 11.64 | 385.80 | 33.14× | 0 / 3 |
| eq/invalid/Check | 7.68 | 340.90 | 44.36× | 0 / 3 |
| eq/valid/AllIssues | 9.66 | 84.14 | 8.71× | 0 / 0 |
| eq/valid/Check | 8.91 | 82.44 | 9.26× | 0 / 0 |
| eqfield/invalid/AllIssues | 11.09 | 367.00 | 33.09× | 0 / 3 |
| eqfield/invalid/Check | 9.25 | 324.40 | 35.06× | 0 / 3 |
| eqfield/valid/AllIssues | 10.34 | 88.00 | 8.51× | 0 / 0 |
| eqfield/valid/Check | 8.90 | 77.51 | 8.71× | 0 / 0 |
| gt/invalid/AllIssues | 11.10 | 352.80 | 31.78× | 0 / 3 |
| gt/invalid/Check | 8.13 | 348.00 | 42.78× | 0 / 3 |
| gt/valid/AllIssues | 9.50 | 82.86 | 8.72× | 0 / 0 |
| gt/valid/Check | 8.33 | 86.58 | 10.39× | 0 / 0 |
| gte/invalid/AllIssues | 10.79 | 377.30 | 34.97× | 0 / 3 |
| gte/invalid/Check | 8.15 | 313.50 | 38.45× | 0 / 3 |
| gte/valid/AllIssues | 9.52 | 111.20 | 11.68× | 0 / 0 |
| gte/valid/Check | 7.87 | 101.80 | 12.93× | 0 / 0 |
| gtefield/invalid/AllIssues | 9.82 | 348.00 | 35.44× | 0 / 3 |
| gtefield/invalid/Check | 8.54 | 328.40 | 38.46× | 0 / 3 |
| gtefield/valid/AllIssues | 9.92 | 82.02 | 8.27× | 0 / 0 |
| gtefield/valid/Check | 7.50 | 68.39 | 9.11× | 0 / 0 |
| gtfield/invalid/AllIssues | 10.99 | 361.00 | 32.85× | 0 / 3 |
| gtfield/invalid/Check | 8.19 | 324.70 | 39.66× | 0 / 3 |
| gtfield/valid/AllIssues | 9.85 | 76.96 | 7.81× | 0 / 0 |
| gtfield/valid/Check | 7.92 | 71.77 | 9.06× | 0 / 0 |
| len/invalid/AllIssues | 11.04 | 356.00 | 32.25× | 0 / 3 |
| len/invalid/Check | 8.03 | 334.50 | 41.65× | 0 / 3 |
| len/valid/AllIssues | 9.99 | 84.54 | 8.46× | 0 / 0 |
| len/valid/Check | 7.83 | 78.15 | 9.98× | 0 / 0 |
| lt/invalid/AllIssues | 10.02 | 369.30 | 36.86× | 0 / 3 |
| lt/invalid/Check | 7.40 | 334.60 | 45.22× | 0 / 3 |
| lt/valid/AllIssues | 8.49 | 95.21 | 11.22× | 0 / 0 |
| lt/valid/Check | 7.32 | 85.91 | 11.74× | 0 / 0 |
| lte/invalid/AllIssues | 10.74 | 374.00 | 34.82× | 0 / 3 |
| lte/invalid/Check | 7.73 | 339.40 | 43.91× | 0 / 3 |
| lte/valid/AllIssues | 9.26 | 94.44 | 10.20× | 0 / 0 |
| lte/valid/Check | 7.11 | 93.06 | 13.08× | 0 / 0 |
| ltefield/invalid/AllIssues | 10.90 | 356.60 | 32.72× | 0 / 3 |
| ltefield/invalid/Check | 7.12 | 304.20 | 42.74× | 0 / 3 |
| ltefield/valid/AllIssues | 10.68 | 83.09 | 7.78× | 0 / 0 |
| ltefield/valid/Check | 7.50 | 75.98 | 10.13× | 0 / 0 |
| ltfield/invalid/AllIssues | 11.32 | 355.70 | 31.42× | 0 / 3 |
| ltfield/invalid/Check | 7.94 | 326.70 | 41.14× | 0 / 3 |
| ltfield/valid/AllIssues | 8.79 | 70.02 | 7.96× | 0 / 0 |
| ltfield/valid/Check | 8.31 | 76.13 | 9.16× | 0 / 0 |
| max/invalid/AllIssues | 10.52 | 377.10 | 35.85× | 0 / 3 |
| max/invalid/Check | 7.97 | 354.30 | 44.47× | 0 / 3 |
| max/valid/AllIssues | 8.63 | 101.90 | 11.80× | 0 / 0 |
| max/valid/Check | 7.37 | 90.21 | 12.25× | 0 / 0 |
| min/invalid/AllIssues | 12.06 | 397.50 | 32.96× | 0 / 3 |
| min/invalid/Check | 8.43 | 356.60 | 42.30× | 0 / 3 |
| min/valid/AllIssues | 10.02 | 99.85 | 9.97× | 0 / 0 |
| min/valid/Check | 7.79 | 99.98 | 12.84× | 0 / 0 |
| ne/invalid/AllIssues | 12.09 | 359.60 | 29.74× | 0 / 3 |
| ne/invalid/Check | 8.23 | 315.50 | 38.33× | 0 / 3 |
| ne/valid/AllIssues | 8.83 | 91.60 | 10.37× | 0 / 0 |
| ne/valid/Check | 8.29 | 82.12 | 9.91× | 0 / 0 |
| nefield/invalid/AllIssues | 10.53 | 343.40 | 32.61× | 0 / 3 |
| nefield/invalid/Check | 7.23 | 312.90 | 43.30× | 0 / 3 |
| nefield/valid/AllIssues | 9.69 | 78.68 | 8.12× | 0 / 0 |
| nefield/valid/Check | 8.51 | 72.03 | 8.46× | 0 / 0 |
| omitempty/valid/AllIssues | 9.89 | 72.98 | 7.38× | 0 / 0 |
| omitempty/valid/Check | 7.55 | 62.72 | 8.31× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 10.83 | 942.30 | 87.01× | 0 / 12 |
| excluded_if/invalid/Check | 8.88 | 772.80 | 87.07× | 0 / 9 |
| excluded_if/valid/AllIssues | 8.71 | 406.60 | 46.67× | 0 / 3 |
| excluded_if/valid/Check | 7.86 | 405.10 | 51.54× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 9.30 | 797.70 | 85.76× | 0 / 12 |
| excluded_unless/invalid/Check | 9.32 | 734.80 | 78.83× | 0 / 9 |
| excluded_unless/valid/AllIssues | 9.27 | 306.90 | 33.10× | 0 / 3 |
| excluded_unless/valid/Check | 6.23 | 328.50 | 52.76× | 0 / 3 |
| excluded_with/invalid/AllIssues | 9.70 | 902.30 | 93.07× | 0 / 12 |
| excluded_with/invalid/Check | 6.66 | 586.00 | 87.97× | 0 / 9 |
| excluded_with/valid/AllIssues | 9.56 | 381.60 | 39.93× | 0 / 3 |
| excluded_with/valid/Check | 7.45 | 360.80 | 48.40× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 9.58 | 1141.00 | 119.13× | 0 / 14 |
| excluded_with_all/invalid/Check | 8.08 | 844.30 | 104.51× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 9.53 | 478.80 | 50.24× | 0 / 4 |
| excluded_with_all/valid/Check | 7.33 | 472.40 | 64.49× | 0 / 4 |
| excluded_without/invalid/AllIssues | 9.97 | 824.40 | 82.71× | 0 / 12 |
| excluded_without/invalid/Check | 7.57 | 621.00 | 81.99× | 0 / 9 |
| excluded_without/valid/AllIssues | 8.55 | 385.60 | 45.12× | 0 / 3 |
| excluded_without/valid/Check | 7.26 | 381.30 | 52.52× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 10.72 | 1096.00 | 102.24× | 0 / 13 |
| excluded_without_all/invalid/Check | 9.19 | 840.70 | 91.47× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 10.32 | 419.50 | 40.65× | 0 / 3 |
| excluded_without_all/valid/Check | 7.57 | 391.70 | 51.74× | 0 / 3 |
| required_if/invalid/AllIssues | 11.48 | 882.70 | 76.89× | 0 / 12 |
| required_if/invalid/Check | 8.40 | 722.00 | 85.92× | 0 / 9 |
| required_if/valid/AllIssues | 10.00 | 382.00 | 38.21× | 0 / 2 |
| required_if/valid/Check | 8.12 | 393.90 | 48.52× | 0 / 2 |
| required_unless/invalid/AllIssues | 10.28 | 813.00 | 79.09× | 0 / 12 |
| required_unless/invalid/Check | 7.99 | 641.20 | 80.28× | 0 / 9 |
| required_unless/valid/AllIssues | 9.25 | 339.30 | 36.69× | 0 / 3 |
| required_unless/valid/Check | 8.64 | 339.30 | 39.25× | 0 / 3 |
| required_with/invalid/AllIssues | 10.14 | 813.70 | 80.25× | 0 / 12 |
| required_with/invalid/Check | 8.40 | 648.00 | 77.13× | 0 / 9 |
| required_with/valid/AllIssues | 9.21 | 324.30 | 35.23× | 0 / 3 |
| required_with/valid/Check | 7.27 | 336.30 | 46.28× | 0 / 3 |
| required_with_all/invalid/AllIssues | 10.11 | 1044.00 | 103.26× | 0 / 15 |
| required_with_all/invalid/Check | 7.33 | 872.50 | 119.08× | 0 / 12 |
| required_with_all/valid/AllIssues | 9.21 | 382.60 | 41.54× | 0 / 3 |
| required_with_all/valid/Check | 7.81 | 383.90 | 49.15× | 0 / 3 |
| required_without/invalid/AllIssues | 10.93 | 820.70 | 75.09× | 0 / 11 |
| required_without/invalid/Check | 7.99 | 581.10 | 72.73× | 0 / 8 |
| required_without/valid/AllIssues | 10.36 | 348.80 | 33.67× | 0 / 3 |
| required_without/valid/Check | 8.25 | 345.50 | 41.89× | 0 / 3 |
| required_without_all/invalid/AllIssues | 9.65 | 769.30 | 79.72× | 0 / 12 |
| required_without_all/invalid/Check | 7.79 | 571.00 | 73.35× | 0 / 9 |
| required_without_all/valid/AllIssues | 8.39 | 316.40 | 37.69× | 0 / 4 |
| required_without_all/valid/Check | 7.68 | 297.90 | 38.77× | 0 / 4 |
| skip_unless/invalid/AllIssues | 11.21 | 751.00 | 66.99× | 0 / 11 |
| skip_unless/invalid/Check | 8.40 | 549.20 | 65.35× | 0 / 8 |
| skip_unless/valid/AllIssues | 10.50 | 324.20 | 30.88× | 0 / 2 |
| skip_unless/valid/Check | 7.77 | 323.40 | 41.63× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 111.30 | 1265.00 | 11.37× | 0 / 14 |
| dive/invalid/Check | 49.60 | 1077.00 | 21.71× | 0 / 13 |
| dive/valid/AllIssues | 58.21 | 656.20 | 11.27× | 0 / 7 |
| dive/valid/Check | 53.42 | 588.90 | 11.02× | 0 / 7 |
| excluded_with/invalid/AllIssues | 10.43 | 645.40 | 61.88× | 0 / 8 |
| excluded_with/invalid/Check | 7.58 | 544.60 | 71.87× | 0 / 7 |
| excluded_with/valid/AllIssues | 8.66 | 242.40 | 27.98× | 0 / 2 |
| excluded_with/valid/Check | 7.34 | 245.80 | 33.47× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 8.88 | 784.30 | 88.34× | 0 / 10 |
| excluded_with_all/invalid/Check | 6.72 | 640.90 | 95.37× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 9.30 | 376.70 | 40.50× | 0 / 3 |
| excluded_with_all/valid/Check | 7.53 | 383.50 | 50.94× | 0 / 3 |
| excluded_without/invalid/AllIssues | 10.00 | 522.20 | 52.22× | 0 / 8 |
| excluded_without/invalid/Check | 6.95 | 505.80 | 72.81× | 0 / 7 |
| excluded_without/valid/AllIssues | 9.52 | 238.40 | 25.04× | 0 / 2 |
| excluded_without/valid/Check | 7.60 | 271.10 | 35.67× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 8.80 | 696.80 | 79.21× | 0 / 10 |
| excluded_without_all/invalid/Check | 6.75 | 648.10 | 96.00× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 9.62 | 265.50 | 27.61× | 0 / 2 |
| excluded_without_all/valid/Check | 7.35 | 261.00 | 35.51× | 0 / 2 |
| gt/invalid/AllIssues | 65.02 | 896.30 | 13.78× | 0 / 12 |
| gt/invalid/Check | 25.01 | 811.90 | 32.46× | 0 / 11 |
| gt/valid/AllIssues | 20.26 | 272.20 | 13.44× | 0 / 2 |
| gt/valid/Check | 20.60 | 243.30 | 11.81× | 0 / 2 |
| gte/invalid/AllIssues | 7.43 | 251.30 | 33.82× | 0 / 4 |
| gte/invalid/Check | 8.28 | 275.20 | 33.25× | 0 / 3 |
| gte/valid/AllIssues | 6.21 | 53.33 | 8.58× | 0 / 0 |
| gte/valid/Check | 4.82 | 57.55 | 11.93× | 0 / 0 |
| len/invalid/AllIssues | 29.27 | 452.00 | 15.44× | 0 / 9 |
| len/invalid/Check | 14.00 | 378.30 | 27.02× | 0 / 8 |
| len/valid/AllIssues | 9.40 | 70.48 | 7.50× | 0 / 0 |
| len/valid/Check | 4.83 | 46.94 | 9.73× | 0 / 0 |
| lt/invalid/AllIssues | 9.50 | 364.90 | 38.40× | 0 / 4 |
| lt/invalid/Check | 7.21 | 289.80 | 40.22× | 0 / 3 |
| lte/invalid/AllIssues | 10.36 | 353.10 | 34.08× | 0 / 4 |
| lte/invalid/Check | 7.16 | 280.30 | 39.13× | 0 / 3 |
| min/invalid/AllIssues | 9.35 | 353.60 | 37.83× | 0 / 4 |
| min/invalid/Check | 7.28 | 291.70 | 40.05× | 0 / 3 |
| min/valid/AllIssues | 9.22 | 71.43 | 7.74× | 0 / 0 |
| min/valid/Check | 7.53 | 70.94 | 9.43× | 0 / 0 |
| omitempty/invalid/AllIssues | 10.96 | 396.60 | 36.19× | 0 / 4 |
| omitempty/invalid/Check | 8.39 | 304.10 | 36.25× | 0 / 3 |
| omitempty/valid/AllIssues | 9.26 | 74.41 | 8.03× | 0 / 0 |
| omitempty/valid/Check | 7.58 | 67.19 | 8.87× | 0 / 0 |
| omitzero/invalid/AllIssues | 8.99 | 400.20 | 44.50× | 0 / 4 |
| omitzero/invalid/Check | 7.43 | 291.10 | 39.16× | 0 / 3 |
| omitzero/valid/AllIssues | 9.45 | 67.19 | 7.11× | 0 / 0 |
| omitzero/valid/Check | 8.00 | 66.25 | 8.28× | 0 / 0 |
| required/invalid/AllIssues | 81.88 | 906.70 | 11.07× | 0 / 12 |
| required/invalid/Check | 33.63 | 925.60 | 27.52× | 0 / 11 |
| required/valid/AllIssues | 9.57 | 61.59 | 6.44× | 0 / 0 |
| required/valid/Check | 8.08 | 62.74 | 7.77× | 0 / 0 |
| required_if/invalid/AllIssues | 10.61 | 635.80 | 59.92× | 0 / 8 |
| required_if/invalid/Check | 7.30 | 571.80 | 78.36× | 0 / 7 |
| required_if/valid/AllIssues | 10.08 | 324.20 | 32.16× | 0 / 2 |
| required_if/valid/Check | 7.92 | 304.20 | 38.41× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.17 | 607.50 | 66.26× | 0 / 7 |
| required_unless/invalid/Check | 6.62 | 454.20 | 68.63× | 0 / 6 |
| required_unless/valid/AllIssues | 9.11 | 263.80 | 28.96× | 0 / 2 |
| required_unless/valid/Check | 8.64 | 264.40 | 30.59× | 0 / 2 |
| required_with/invalid/AllIssues | 10.60 | 672.20 | 63.42× | 0 / 9 |
| required_with/invalid/Check | 8.51 | 600.60 | 70.57× | 0 / 8 |
| required_with/valid/AllIssues | 9.81 | 296.40 | 30.21× | 0 / 2 |
| required_with/valid/Check | 7.61 | 287.90 | 37.82× | 0 / 2 |
| required_with_all/invalid/AllIssues | 10.04 | 694.20 | 69.14× | 0 / 9 |
| required_with_all/invalid/Check | 7.13 | 572.50 | 80.34× | 0 / 8 |
| required_with_all/valid/AllIssues | 9.63 | 291.60 | 30.27× | 0 / 2 |
| required_with_all/valid/Check | 7.93 | 292.90 | 36.92× | 0 / 2 |
| required_without/valid/AllIssues | 9.16 | 262.40 | 28.64× | 0 / 2 |
| required_without/valid/Check | 6.80 | 267.70 | 39.37× | 0 / 2 |
| required_without_all/valid/AllIssues | 8.54 | 313.30 | 36.69× | 0 / 2 |
| required_without_all/valid/Check | 7.69 | 322.00 | 41.86× | 0 / 2 |
| skip_unless/invalid/AllIssues | 9.75 | 708.40 | 72.68× | 0 / 9 |
| skip_unless/invalid/Check | 7.44 | 636.90 | 85.65× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.77 | 276.10 | 31.49× | 0 / 1 |
| skip_unless/valid/Check | 7.39 | 248.30 | 33.60× | 0 / 1 |
| unique/invalid/AllIssues | 56.93 | 680.00 | 11.94× | 0 / 8 |
| unique/invalid/Check | 53.31 | 667.00 | 12.51× | 0 / 7 |
| unique/valid/AllIssues | 51.81 | 405.50 | 7.83× | 0 / 4 |
| unique/valid/Check | 49.09 | 459.10 | 9.35× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 11.23 | 897.90 | 79.96× | 0 / 14 |
| eqcsfield/invalid/Check | 9.79 | 806.90 | 82.40× | 0 / 11 |
| eqcsfield/valid/AllIssues | 10.70 | 294.80 | 27.55× | 0 / 2 |
| eqcsfield/valid/Check | 8.91 | 297.50 | 33.40× | 0 / 2 |
| eqfield/invalid/AllIssues | 11.28 | 613.90 | 54.42× | 0 / 8 |
| eqfield/invalid/Check | 8.98 | 530.20 | 59.02× | 0 / 8 |
| eqfield/valid/AllIssues | 9.48 | 209.80 | 22.12× | 0 / 2 |
| eqfield/valid/Check | 8.79 | 217.90 | 24.80× | 0 / 2 |
| gt/invalid/AllIssues | 85.27 | 1760.00 | 20.64× | 1 / 31 |
| gt/invalid/Check | 26.76 | 1541.00 | 57.59× | 0 / 28 |
| gt/valid/AllIssues | 35.94 | 190.40 | 5.30× | 0 / 1 |
| gt/valid/Check | 38.05 | 173.80 | 4.57× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 10.85 | 1015.00 | 93.55× | 0 / 14 |
| gtcsfield/invalid/Check | 8.25 | 741.50 | 89.90× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.05 | 541.90 | 53.92× | 0 / 5 |
| gtcsfield/valid/Check | 9.07 | 454.40 | 50.09× | 0 / 5 |
| gte/invalid/AllIssues | 45.81 | 504.60 | 11.02× | 0 / 4 |
| gte/invalid/Check | 42.94 | 460.50 | 10.72× | 0 / 4 |
| gte/valid/AllIssues | 48.67 | 205.60 | 4.22× | 0 / 1 |
| gte/valid/Check | 48.65 | 207.50 | 4.27× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 9.83 | 994.40 | 101.15× | 0 / 14 |
| gtecsfield/invalid/Check | 8.52 | 791.40 | 92.89× | 0 / 11 |
| gtecsfield/valid/AllIssues | 10.92 | 529.90 | 48.53× | 0 / 5 |
| gtecsfield/valid/Check | 8.79 | 554.70 | 63.09× | 0 / 5 |
| gtefield/invalid/AllIssues | 12.27 | 643.20 | 52.42× | 0 / 8 |
| gtefield/invalid/Check | 10.88 | 539.50 | 49.59× | 0 / 8 |
| gtefield/valid/AllIssues | 11.40 | 310.90 | 27.27× | 0 / 4 |
| gtefield/valid/Check | 10.67 | 324.20 | 30.38× | 0 / 4 |
| gtfield/invalid/AllIssues | 12.13 | 593.30 | 48.91× | 0 / 8 |
| gtfield/invalid/Check | 9.28 | 549.50 | 59.24× | 0 / 8 |
| gtfield/valid/AllIssues | 9.85 | 359.70 | 36.54× | 0 / 4 |
| gtfield/valid/Check | 8.82 | 296.50 | 33.63× | 0 / 4 |
| lt/invalid/AllIssues | 47.83 | 489.10 | 10.23× | 0 / 4 |
| lt/invalid/Check | 49.80 | 428.30 | 8.60× | 0 / 4 |
| lt/valid/AllIssues | 47.35 | 230.80 | 4.87× | 0 / 1 |
| lt/valid/Check | 44.03 | 214.40 | 4.87× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 11.59 | 1011.00 | 87.23× | 0 / 14 |
| ltcsfield/invalid/Check | 8.21 | 877.30 | 106.81× | 0 / 11 |
| ltcsfield/valid/AllIssues | 9.89 | 493.70 | 49.92× | 0 / 5 |
| ltcsfield/valid/Check | 9.68 | 473.10 | 48.90× | 0 / 5 |
| lte/invalid/AllIssues | 48.93 | 494.30 | 10.10× | 0 / 4 |
| lte/invalid/Check | 44.89 | 455.50 | 10.15× | 0 / 4 |
| lte/valid/AllIssues | 45.21 | 230.00 | 5.09× | 0 / 1 |
| lte/valid/Check | 45.00 | 235.20 | 5.23× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 10.81 | 936.10 | 86.60× | 0 / 14 |
| ltecsfield/invalid/Check | 10.06 | 838.80 | 83.38× | 0 / 11 |
| ltecsfield/valid/AllIssues | 9.74 | 528.20 | 54.25× | 0 / 5 |
| ltecsfield/valid/Check | 9.55 | 529.30 | 55.41× | 0 / 5 |
| ltefield/invalid/AllIssues | 12.41 | 636.20 | 51.27× | 0 / 8 |
| ltefield/invalid/Check | 9.44 | 562.50 | 59.58× | 0 / 8 |
| ltefield/valid/AllIssues | 10.01 | 300.40 | 30.01× | 0 / 4 |
| ltefield/valid/Check | 9.91 | 306.10 | 30.89× | 0 / 4 |
| ltfield/invalid/AllIssues | 12.51 | 622.40 | 49.75× | 0 / 8 |
| ltfield/invalid/Check | 9.78 | 572.50 | 58.54× | 0 / 8 |
| ltfield/valid/AllIssues | 10.68 | 311.20 | 29.14× | 0 / 4 |
| ltfield/valid/Check | 9.58 | 286.30 | 29.90× | 0 / 4 |
| necsfield/invalid/AllIssues | 11.45 | 693.70 | 60.59× | 0 / 8 |
| necsfield/invalid/Check | 10.22 | 649.90 | 63.59× | 0 / 7 |
| necsfield/valid/AllIssues | 11.03 | 504.70 | 45.76× | 0 / 5 |
| necsfield/valid/Check | 9.18 | 537.00 | 58.51× | 0 / 5 |
| nefield/invalid/AllIssues | 12.07 | 536.30 | 44.43× | 0 / 5 |
| nefield/invalid/Check | 9.04 | 419.50 | 46.38× | 0 / 5 |
| nefield/valid/AllIssues | 11.54 | 310.40 | 26.90× | 0 / 4 |
| nefield/valid/Check | 9.28 | 305.90 | 32.97× | 0 / 4 |
| required/invalid/AllIssues | 40.09 | 1134.00 | 28.29× | 0 / 13 |
| required/invalid/Check | 38.88 | 802.60 | 20.64× | 0 / 11 |
| required/valid/AllIssues | 21.63 | 243.00 | 11.23× | 0 / 2 |
| required/valid/Check | 19.02 | 241.50 | 12.70× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.46× / — | 2.50× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.55× / 42.71× | 16.81× / 39.92× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 16.59× / 39.39× | 14.94× / 33.87× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.14× / 13.35× | 6.90× / 14.42× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 5.44× / 17.19× | 4.43× / 16.94× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 18.28× / 39.90× | 19.12× / 33.31× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.22× / 4.87× | 6.41× / 5.45× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 4.96× / 29.62× | 5.71× / 23.49× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.39× / 9.16× | 3.36× / 9.30× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.23× / 48.33× | 7.31× / 42.97× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 58.79× / 85.86× | 47.67× / 16.09× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.97× / 49.63× | 16.42× / 43.33× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.38× / 36.84× | 7.12× / 31.09× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.20× / 36.32× | 7.57× / 27.16× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 9.96× / 35.45× | 7.74× / 25.99× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 10.22× / — | 8.93× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 51.54× / 87.07× | 46.67× / 87.01× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 52.76× / 78.83× | 33.10× / 85.76× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.40× / 87.97× | 39.93× / 93.07× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 64.49× / 104.51× | 50.24× / 119.13× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 52.52× / 81.99× | 45.12× / 82.71× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 51.74× / 91.47× | 40.65× / 102.24× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.56× / 22.70× | 5.87× / 20.64× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.00× / 19.56× | 2.70× / 17.13× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 75 / 21 | 0 | 7.33× / 206.32× | 6.01× / 21.57× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 9.32× / 43.85× | 8.23× / 33.89× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 9.60× / 39.64× | 9.03× / 30.46× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 7.78× / 41.82× | 8.91× / 32.16× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 22.47× / 49.68× | 16.53× / 42.33× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 18.70× / 15.71× | 16.81× / 15.17× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.26× / 19.99× | 3.74× / 18.77× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.77× / 7.78× | 2.20× / 6.91× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 40 / 12 | 2 | 8.61× / 39.66× | 7.09× / 24.43× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 5.23× / 32.18× | 4.98× / 33.04× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 7.17× / 35.87× | 7.15× / 29.64× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 11.50× / 41.73× | 9.30× / 32.28× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 8.90× / 42.75× | 8.12× / 31.88× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.97× / 37.35× | 8.29× / 32.58× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 50 / 0 | 0 | 9.53× / 36.54× | 9.44× / 33.26× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.22× / 31.33× | 4.56× / 30.78× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 14 / 1 | 0 | 9.47× / 40.13× | 8.93× / 32.87× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 9.09× / — | 8.64× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.33× / 42.93× | 11.00× / 35.69× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 11.22× / 38.48× | 13.63× / 31.16× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 6.16× / 49.28× | 7.10× / 44.84× | Zero scalars/times or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.17× / — | 5.07× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.81× / 37.02× | 6.80× / 35.93× | Zero scalars/times, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.54× / 38.15× | 7.67× / 29.98× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 17.09× / 44.01× | 15.89× / 37.61× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 236 / 97 | 2 | 13.09× / 34.74× | 9.83× / 28.42× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 43 / 11 | 0 | 48.52× / 85.92× | 38.21× / 76.89× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 39.25× / 80.28× | 36.69× / 79.09× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 46.28× / 77.13× | 35.23× / 80.25× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 49.15× / 119.08× | 41.54× / 103.26× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 41.89× / 72.73× | 33.67× / 75.09× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 38.77× / 73.35× | 37.69× / 79.72× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 41.63× / 65.35× | 30.88× / 66.99× | Conditional presence on supported scalars, times, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths or arrays. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.08× / 39.51× | 7.31× / 29.30× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 6.87× / 33.53× | 7.47× / 28.53× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 19.26× / 37.71× | 17.98× / 36.95× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 5.98× / 36.38× | 6.13× / 28.19× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.85× / 23.78× | 10.71× / 25.12× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.58× / 23.76× | 12.08× / 23.70× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The existing root tests cover **97.67%** of runtime statements. The union with the new upstream and core tests covers **97.67%** (0 additional statements out of 730). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Maps/dive/invalid/AllIssues | 111.30 | 11.37× | 0 | False |
| Rules/gt/invalid/AllIssues | 103.30 | 21.57× | 2 | False |
| Times/gt/invalid/AllIssues | 85.27 | 20.64× | 1 | False |
| Maps/required/invalid/AllIssues | 81.88 | 11.07× | 0 | False |
| Rules/boolean/invalid/AllIssues | 74.34 | 5.45× | 2 | False |
| Rules/alphaunicode/valid/AllIssues | 66.92 | 4.43× | 0 | False |
| Maps/gt/invalid/AllIssues | 65.02 | 13.78× | 0 | False |
| Rules/ipv6/invalid/AllIssues | 59.20 | 6.91× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestThreeLevelNestedStructs/invalid/AllIssues | 202.70 | 10.30× | 1 | False |
| TestKeys/invalid/AllIssues | 192.20 | 17.61× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 135.00 | 12.97× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 120.50 | 11.47× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 119.50 | 34.59× | 3 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 116.10 | 11.50× | 1 | False |
| TestThreeLevelNestedStructs/valid/AllIssues | 113.80 | 14.55× | 0 | False |
| TestKeys/valid/AllIssues | 108.50 | 15.29× | 0 | False |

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
  --milestone 'Speed work and cleanup' /tmp/upstream-cases-speed-cleanup.json \
  --history docs/upstream-matrix.md \
  --current-label 'Field types' \
  --date 2026-10-21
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
| TestInterfaceErrValidation | 2 | 4 | 4 | 8 | 20 |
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
| TestIsNeFieldValidation | 9 | 6 | 5 | 1 | 10 |
| TestIsNeValidation | 10 | 4 | 4 | 2 | 1 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 9 | 6 | 5 | 1 | 11 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 10 | 4 | 4 | 2 | 1 |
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
| TestStructOnlyValidation | 0 | 0 | 2 | 8 | 18 |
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
| TestRequiredIfWithNilBytesSlice | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithMaps | 0 | 6 | 12 | 0 | 0 |
| TestRequiredIfWithArrays | 0 | 0 | 0 | 0 | 15 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
