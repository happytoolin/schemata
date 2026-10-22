# Upstream validator support and speed matrix

Recorded 2026-10-22. Upstream: go-playground/validator v10.30.5.

The adapter runs **1825 cases across 69 upstream tag names** from 126 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 382 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 328 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 767 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 348 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 281 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 226 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

The 153 time cases keep typed time values and pointers. 64 cases use an explicit clock replay offset. The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.

**1803 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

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

### Conditional rule gains

Added derived cases compare this report with the last saved milestone. Complete structs appear in the feature progress totals above; they can contain several rules.

| Rule | Added field groups | Added isolated rules |
|---|---:|---:|
| required_if | 10 | 0 |
| excluded_if | 0 | 0 |
| excluded_unless | 0 | 0 |
| excluded_with | 0 | 0 |
| excluded_with_all | 0 | 0 |
| excluded_without | 0 | 0 |
| excluded_without_all | 0 | 0 |
| required_unless | 0 | 0 |
| required_with | 0 | 0 |
| required_with_all | 0 | 0 |
| required_without | 0 | 0 |
| required_without_all | 0 | 0 |
| skip_unless | 0 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Cross-struct sibling checks | 181 | 93 | 42 | 88 | 15 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 58 | 34 | 17 | 24 | 15 |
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
| dive/invalid | 34.48 | 1075.00 | 31.18× | 1 / 19 |
| dive/valid | 4.20 | 632.70 | 150.82× | 0 / 11 |
| empty | 2.65 | 49.30 | 18.64× | 0 / 0 |
| integer_bounds/high | 3.64 | 600.20 | 165.07× | 0 / 8 |
| integer_bounds/low | 3.50 | 456.10 | 130.46× | 0 / 8 |
| integer_bounds/valid | 2.92 | 150.70 | 51.61× | 0 / 1 |
| length/invalid | 5.18 | 507.80 | 98.01× | 0 / 8 |
| length/valid | 7.71 | 157.40 | 20.43× | 0 / 1 |
| multiple_rules/valid | 6.29 | 210.00 | 33.37× | 0 / 1 |
| nested/invalid | 5.49 | 1547.00 | 281.79× | 0 / 21 |
| nested/nil | 3.50 | 436.50 | 124.57× | 0 / 6 |
| nested/valid | 3.29 | 491.50 | 149.62× | 0 / 8 |
| required_pointers/nil | 5.35 | 1125.00 | 210.36× | 0 / 16 |
| required_pointers/zero | 3.01 | 312.50 | 103.75× | 0 / 6 |
| required_slice/nil | 3.21 | 514.30 | 160.02× | 0 / 8 |
| required_slice/valid | 2.63 | 144.00 | 54.82× | 0 / 1 |
| required_values/invalid | 5.60 | 1340.00 | 239.33× | 0 / 22 |
| required_values/valid | 3.23 | 259.20 | 80.12× | 0 / 3 |
| siblings/invalid | 3.44 | 664.20 | 192.86× | 0 / 11 |
| siblings/valid | 2.67 | 265.00 | 99.18× | 0 / 4 |
| slice_bounds/empty | 3.30 | 493.10 | 149.42× | 0 / 8 |
| slice_bounds/long | 3.48 | 516.30 | 148.36× | 0 / 8 |
| slice_bounds/valid | 2.83 | 188.10 | 66.56× | 0 / 1 |
| string_bounds/empty | 5.46 | 549.50 | 100.59× | 0 / 8 |
| string_bounds/long | 9.80 | 606.20 | 61.83× | 0 / 8 |
| string_bounds/valid | 7.13 | 172.40 | 24.17× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 9.68 | 782.40 | 80.80× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 7.97 | 497.20 | 62.42× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 8.52 | 223.80 | 26.26× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 7.17 | 237.10 | 33.09× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 135.50 | 4769.00 | 35.20× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 8.88 | 3203.00 | 360.78× | 0 / 50 |
| TestArrayStructNamespace/invalid/AllIssues | 52.02 | 1493.00 | 28.70× | 1 / 22 |
| TestArrayStructNamespace/invalid/Check | 6.95 | 956.80 | 137.71× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 9.93 | 622.50 | 62.71× | 0 / 12 |
| TestBoolEqual/invalid/Check | 7.26 | 389.20 | 53.64× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 8.54 | 104.20 | 12.20× | 0 / 1 |
| TestBoolEqual/valid/Check | 7.75 | 101.10 | 13.05× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 11.47 | 707.50 | 61.68× | 0 / 12 |
| TestChangeTag/invalid/Check | 8.41 | 460.60 | 54.77× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 11.67 | 169.40 | 14.52× | 0 / 1 |
| TestChangeTag/valid/Check | 10.85 | 146.10 | 13.47× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 39.00 | 813.50 | 20.86× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 35.57 | 525.80 | 14.78× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 21.50 | 230.20 | 10.71× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 22.06 | 237.90 | 10.78× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 12.05 | 852.90 | 70.78× | 0 / 14 |
| TestContainsValidation/invalid/Check | 11.06 | 509.90 | 46.10× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 11.12 | 223.60 | 20.11× | 0 / 3 |
| TestContainsValidation/valid/Check | 10.86 | 214.80 | 19.78× | 0 / 3 |
| TestCrossStructEqFieldValidation/invalid/AllIssues | 10.93 | 1293.00 | 118.30× | 0 / 17 |
| TestCrossStructEqFieldValidation/invalid/Check | 9.70 | 1011.00 | 104.25× | 0 / 12 |
| TestCrossStructEqFieldValidation/valid/AllIssues | 10.29 | 601.80 | 58.48× | 0 / 6 |
| TestCrossStructEqFieldValidation/valid/Check | 9.78 | 605.70 | 61.96× | 0 / 6 |
| TestCrossStructNeFieldValidation/invalid/AllIssues | 11.23 | 1289.00 | 114.78× | 0 / 17 |
| TestCrossStructNeFieldValidation/invalid/Check | 8.40 | 1026.00 | 122.13× | 0 / 12 |
| TestCrossStructNeFieldValidation/valid/AllIssues | 10.93 | 589.60 | 53.94× | 0 / 6 |
| TestCrossStructNeFieldValidation/valid/Check | 8.38 | 668.00 | 79.72× | 0 / 6 |
| TestCustomFieldName/invalid/AllIssues | 10.71 | 2680.00 | 250.23× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 7.05 | 1661.00 | 235.64× | 0 / 24 |
| TestDatePtrValidationIssueValidation/valid/AllIssues | 8.42 | 93.02 | 11.04× | 0 / 0 |
| TestDatePtrValidationIssueValidation/valid/Check | 7.15 | 84.16 | 11.77× | 0 / 0 |
| TestDurationType/valid/AllIssues | 9.07 | 174.70 | 19.26× | 0 / 1 |
| TestDurationType/valid/Check | 6.82 | 192.80 | 28.27× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 9.51 | 839.90 | 88.32× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 8.17 | 533.80 | 65.36× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 8.85 | 237.50 | 26.84× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 6.79 | 223.60 | 32.94× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 9.54 | 817.70 | 85.71× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 6.68 | 525.00 | 78.59× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 9.89 | 244.80 | 24.75× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 7.52 | 223.20 | 29.67× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 9.02 | 1120.00 | 124.22× | 0 / 16 |
| TestExcludedIf/invalid/Check | 7.36 | 816.80 | 111.05× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 9.14 | 564.20 | 61.73× | 0 / 5 |
| TestExcludedIf/valid/Check | 8.00 | 551.30 | 68.90× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 10.04 | 999.20 | 99.52× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 7.03 | 725.70 | 103.18× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 8.22 | 444.90 | 54.13× | 0 / 4 |
| TestExcludedUnless/valid/Check | 7.80 | 434.50 | 55.69× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 13.85 | 6454.00 | 465.99× | 0 / 64 |
| TestExcludedWith/invalid/Check | 6.49 | 5831.00 | 898.60× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 8.25 | 3630.00 | 440.11× | 0 / 30 |
| TestExcludedWith/valid/Check | 7.25 | 4202.00 | 579.91× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 14.46 | 7116.00 | 492.12× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 6.93 | 6905.00 | 995.82× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 9.52 | 4138.00 | 434.80× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 6.96 | 4108.00 | 590.40× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 17.14 | 7305.00 | 426.20× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 7.84 | 6019.00 | 768.12× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 9.59 | 3617.00 | 377.20× | 0 / 29 |
| TestExcludedWithout/valid/Check | 7.15 | 3444.00 | 481.88× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 17.37 | 7940.00 | 457.11× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 7.96 | 8095.00 | 1016.83× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 10.26 | 3787.00 | 369.10× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 6.97 | 3606.00 | 517.06× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 25.00 | 865.60 | 34.62× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 21.18 | 541.50 | 25.57× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 36.92 | 261.00 | 7.07× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 34.05 | 249.30 | 7.32× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 13.19 | 779.20 | 59.08× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 10.91 | 480.70 | 44.06× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 13.59 | 222.30 | 16.36× | 0 / 3 |
| TestExcludesValidation/valid/Check | 11.68 | 237.10 | 20.30× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 10.26 | 638.20 | 62.20× | 0 / 10 |
| TestExistsValidation/invalid/Check | 7.04 | 334.10 | 47.44× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 8.73 | 128.30 | 14.69× | 0 / 2 |
| TestExistsValidation/valid/Check | 7.48 | 116.10 | 15.52× | 0 / 2 |
| TestGtField/invalid/AllIssues | 23.75 | 960.00 | 40.42× | 0 / 16 |
| TestGtField/invalid/Check | 21.09 | 693.90 | 32.90× | 0 / 11 |
| TestGtField/valid/AllIssues | 24.53 | 401.30 | 16.36× | 0 / 4 |
| TestGtField/valid/Check | 21.65 | 412.40 | 19.05× | 0 / 4 |
| TestGteField/invalid/AllIssues | 27.37 | 916.30 | 33.48× | 0 / 16 |
| TestGteField/invalid/Check | 23.33 | 712.90 | 30.56× | 0 / 11 |
| TestGteField/valid/AllIssues | 22.29 | 416.10 | 18.67× | 0 / 4 |
| TestGteField/valid/Check | 19.22 | 448.20 | 23.32× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 85.79 | 2860.00 | 33.34× | 2 / 46 |
| TestInterfaceErrValidation/invalid/Check | 7.30 | 1985.00 | 271.92× | 0 / 30 |
| TestInterfaceErrValidation/valid/AllIssues | 8.73 | 217.00 | 24.84× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 7.26 | 207.20 | 28.54× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 10.59 | 1007.00 | 95.09× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 8.86 | 642.50 | 72.48× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 9.78 | 342.40 | 35.01× | 0 / 4 |
| TestIsEqFieldValidation/valid/Check | 8.40 | 324.30 | 38.59× | 0 / 4 |
| TestIsEqValidation/invalid/AllIssues | 11.03 | 788.40 | 71.48× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 7.42 | 431.50 | 58.18× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 9.41 | 137.40 | 14.60× | 0 / 1 |
| TestIsEqValidation/valid/Check | 7.97 | 142.50 | 17.89× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 22.21 | 836.00 | 37.64× | 0 / 12 |
| TestIsGt/invalid/Check | 19.52 | 485.00 | 24.85× | 0 / 7 |
| TestIsGt/valid/AllIssues | 19.65 | 183.50 | 9.34× | 0 / 1 |
| TestIsGt/valid/Check | 19.27 | 182.30 | 9.46× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 29.53 | 760.80 | 25.76× | 0 / 12 |
| TestIsGte/invalid/Check | 24.46 | 493.50 | 20.18× | 0 / 7 |
| TestIsGte/valid/AllIssues | 18.07 | 185.70 | 10.28× | 0 / 1 |
| TestIsGte/valid/Check | 17.02 | 181.00 | 10.63× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 23.55 | 753.60 | 32.00× | 0 / 12 |
| TestIsLt/invalid/Check | 21.26 | 527.60 | 24.82× | 0 / 7 |
| TestIsLt/valid/AllIssues | 21.81 | 201.60 | 9.24× | 0 / 1 |
| TestIsLt/valid/Check | 19.67 | 187.80 | 9.55× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 29.07 | 788.60 | 27.13× | 0 / 12 |
| TestIsLte/invalid/Check | 25.06 | 520.80 | 20.78× | 0 / 7 |
| TestIsLte/valid/AllIssues | 19.31 | 183.70 | 9.51× | 0 / 1 |
| TestIsLte/valid/Check | 15.65 | 186.30 | 11.90× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 11.71 | 1013.00 | 86.51× | 0 / 16 |
| TestIsNeFieldValidation/invalid/Check | 8.82 | 664.90 | 75.36× | 0 / 11 |
| TestIsNeFieldValidation/valid/AllIssues | 9.64 | 345.90 | 35.89× | 0 / 4 |
| TestIsNeFieldValidation/valid/Check | 8.63 | 318.70 | 36.91× | 0 / 4 |
| TestIsNeValidation/invalid/AllIssues | 10.06 | 791.30 | 78.66× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 7.87 | 444.70 | 56.51× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 8.02 | 143.40 | 17.87× | 0 / 1 |
| TestIsNeValidation/valid/Check | 6.34 | 135.70 | 21.40× | 0 / 1 |
| TestKeys/invalid/AllIssues | 203.20 | 3211.00 | 15.80× | 1 / 38 |
| TestKeys/invalid/Check | 32.86 | 2984.00 | 90.81× | 0 / 37 |
| TestKeys/valid/AllIssues | 106.80 | 1906.00 | 17.85× | 0 / 22 |
| TestKeys/valid/Check | 123.40 | 1869.00 | 15.15× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 11.06 | 752.40 | 68.03× | 0 / 12 |
| TestLenValidation/invalid/Check | 7.42 | 476.00 | 64.17× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 8.53 | 132.80 | 15.57× | 0 / 1 |
| TestLenValidation/valid/Check | 7.02 | 122.30 | 17.42× | 0 / 1 |
| TestLookup/valid/AllIssues | 8.60 | 585.70 | 68.10× | 0 / 8 |
| TestLookup/valid/Check | 7.21 | 622.40 | 86.26× | 0 / 8 |
| TestLtField/invalid/AllIssues | 20.91 | 1034.00 | 49.45× | 0 / 16 |
| TestLtField/invalid/Check | 12.95 | 746.90 | 57.68× | 0 / 11 |
| TestLtField/valid/AllIssues | 21.21 | 445.20 | 20.99× | 0 / 4 |
| TestLtField/valid/Check | 17.56 | 397.10 | 22.61× | 0 / 4 |
| TestLteField/invalid/AllIssues | 25.20 | 1075.00 | 42.66× | 0 / 16 |
| TestLteField/invalid/Check | 14.25 | 762.80 | 53.53× | 0 / 11 |
| TestLteField/valid/AllIssues | 19.33 | 433.40 | 22.42× | 0 / 4 |
| TestLteField/valid/Check | 18.22 | 390.00 | 21.41× | 0 / 4 |
| TestMapDiveValidation/invalid/AllIssues | 138.00 | 1651.00 | 11.96× | 1 / 21 |
| TestMapDiveValidation/invalid/Check | 47.66 | 1511.00 | 31.70× | 0 / 20 |
| TestMapDiveValidation/valid/AllIssues | 62.11 | 1527.00 | 24.59× | 0 / 19 |
| TestMapDiveValidation/valid/Check | 50.90 | 1561.00 | 30.67× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 50.16 | 509.50 | 10.16× | 0 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 47.22 | 525.00 | 11.12× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 97.24 | 849.90 | 8.74× | 1 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 43.60 | 794.60 | 18.22× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 47.63 | 631.60 | 13.26× | 0 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 44.93 | 581.00 | 12.93× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 14.69 | 184.80 | 12.58× | 0 / 1 |
| TestMapEmptyValueMap/valid/Check | 12.75 | 174.40 | 13.68× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.90 | 1621.00 | 11.50× | 1 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 48.36 | 1418.00 | 29.32× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 79.59 | 938.30 | 11.79× | 0 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 79.23 | 1115.00 | 14.07× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 51.91 | 855.80 | 16.49× | 0 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 40.81 | 745.30 | 18.26× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 46.49 | 461.90 | 9.94× | 0 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 49.35 | 466.30 | 9.45× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 96.43 | 1021.00 | 10.59× | 1 / 15 |
| TestMapPointerStructFallback/invalid/Check | 37.89 | 858.20 | 22.65× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 46.52 | 580.50 | 12.48× | 0 / 7 |
| TestMapPointerStructFallback/valid/Check | 48.68 | 573.60 | 11.78× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 46.63 | 465.10 | 9.97× | 0 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 44.34 | 428.70 | 9.67× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 90.72 | 1021.00 | 11.25× | 1 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 42.27 | 766.20 | 18.13× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 43.29 | 504.00 | 11.64× | 0 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 49.30 | 563.50 | 11.43× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 95.30 | 906.40 | 9.51× | 1 / 13 |
| TestMapStructBasicValidation/invalid/Check | 39.88 | 868.10 | 21.77× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 100.50 | 928.70 | 9.24× | 1 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 37.59 | 882.70 | 23.48× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 42.14 | 590.10 | 14.00× | 0 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 45.46 | 616.60 | 13.56× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 104.50 | 1419.00 | 13.58× | 1 / 18 |
| TestMapStructNamespace/invalid/Check | 38.51 | 1291.00 | 33.52× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 88.57 | 922.50 | 10.42× | 1 / 14 |
| TestMapStructPointerValidation/invalid/Check | 36.83 | 822.20 | 22.32× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 122.70 | 1460.00 | 11.90× | 1 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 51.60 | 1303.00 | 25.25× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 93.85 | 938.10 | 10.00× | 1 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 39.39 | 876.40 | 22.25× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 9.07 | 646.60 | 71.29× | 0 / 12 |
| TestMaxValidation/invalid/Check | 7.89 | 465.00 | 58.92× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 8.37 | 141.60 | 16.93× | 0 / 1 |
| TestMaxValidation/valid/Check | 7.02 | 134.00 | 19.09× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 10.11 | 742.90 | 73.48× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 7.41 | 471.40 | 63.61× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 9.42 | 176.60 | 18.75× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 8.08 | 162.80 | 20.14× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 9.89 | 683.00 | 69.07× | 0 / 12 |
| TestMinValidation/invalid/Check | 7.19 | 444.60 | 61.81× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 9.80 | 143.30 | 14.63× | 0 / 1 |
| TestMinValidation/valid/Check | 7.24 | 140.60 | 19.43× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 61.64 | 1890.00 | 30.66× | 1 / 27 |
| TestNameNamespace/invalid/Check | 7.48 | 1177.00 | 157.44× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 10.62 | 841.60 | 79.25× | 0 / 12 |
| TestNameNamespace/valid/Check | 7.94 | 849.30 | 107.02× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 10.68 | 956.00 | 89.51× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 8.81 | 638.30 | 72.48× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 9.45 | 452.20 | 47.84× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 8.19 | 447.90 | 54.70× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 9.62 | 589.10 | 61.26× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 7.70 | 344.80 | 44.76× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 9.74 | 172.80 | 17.74× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 6.58 | 172.60 | 26.22× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 13.56 | 843.90 | 62.23× | 0 / 14 |
| TestOmitZero/invalid/Check | 11.45 | 555.20 | 48.49× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 26.11 | 235.80 | 9.03× | 0 / 1 |
| TestOmitZero/valid/Check | 26.20 | 233.60 | 8.92× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 10.50 | 563.30 | 53.65× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 7.70 | 385.90 | 50.10× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 8.99 | 106.60 | 11.86× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 7.01 | 99.16 | 14.14× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 10.90 | 817.60 | 75.01× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 7.98 | 518.20 | 64.92× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 8.82 | 187.90 | 21.29× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 7.36 | 164.50 | 22.36× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 9.98 | 835.00 | 83.69× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 7.95 | 550.90 | 69.30× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 8.81 | 85.97 | 9.76× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 7.54 | 76.17 | 10.11× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 9.01 | 190.70 | 21.16× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 7.59 | 183.30 | 24.14× | 0 / 2 |
| TestRequiredIf/valid/AllIssues | 10.61 | 4431.00 | 417.62× | 0 / 31 |
| TestRequiredIf/valid/Check | 9.52 | 4491.00 | 471.69× | 0 / 31 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 10.60 | 1309.00 | 123.49× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 7.52 | 921.40 | 122.51× | 0 / 13 |
| TestRequiredIfWithArrays/invalid/AllIssues | 10.31 | 1207.00 | 117.07× | 0 / 17 |
| TestRequiredIfWithArrays/invalid/Check | 8.05 | 1072.00 | 133.15× | 0 / 12 |
| TestRequiredIfWithArrays/valid/AllIssues | 10.63 | 780.30 | 73.41× | 0 / 6 |
| TestRequiredIfWithArrays/valid/Check | 8.10 | 770.20 | 95.13× | 0 / 6 |
| TestRequiredIfWithMaps/invalid/AllIssues | 10.04 | 970.90 | 96.70× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 7.91 | 910.50 | 115.12× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 9.97 | 581.50 | 58.32× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 7.35 | 528.90 | 71.96× | 0 / 4 |
| TestRequiredIfWithNilBytesSlice/invalid/AllIssues | 9.63 | 1443.00 | 149.83× | 0 / 17 |
| TestRequiredIfWithNilBytesSlice/invalid/Check | 7.03 | 990.80 | 140.92× | 0 / 12 |
| TestRequiredIfWithNilBytesSlice/valid/AllIssues | 8.43 | 705.10 | 83.61× | 0 / 6 |
| TestRequiredIfWithNilBytesSlice/valid/Check | 8.34 | 687.20 | 82.44× | 0 / 6 |
| TestRequiredPtr/invalid/AllIssues | 11.69 | 670.20 | 57.33× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 8.11 | 461.00 | 56.83× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 9.72 | 108.20 | 11.13× | 0 / 1 |
| TestRequiredPtr/valid/Check | 8.14 | 111.80 | 13.74× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 8.85 | 1241.00 | 140.23× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 7.58 | 1046.00 | 137.99× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 10.63 | 1735.00 | 163.22× | 0 / 14 |
| TestRequiredUnless/valid/Check | 7.76 | 1624.00 | 209.17× | 0 / 14 |
| TestRequiredWithAll/valid/AllIssues | 10.78 | 3460.00 | 320.96× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 8.29 | 3426.00 | 413.17× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 13.67 | 3369.00 | 246.45× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 8.41 | 3109.00 | 369.72× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 11.91 | 1228.00 | 103.11× | 0 / 11 |
| TestRequiredWithout/valid/Check | 8.99 | 1309.00 | 145.67× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 8.62 | 467.40 | 54.25× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 7.24 | 458.60 | 63.38× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 8.61 | 479.60 | 55.73× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 6.75 | 472.10 | 69.92× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.93 | 683.00 | 98.60× | 0 / 15 |
| TestSkipUnless/invalid/Check | 5.17 | 564.00 | 109.11× | 0 / 10 |
| TestSkipUnless/valid/AllIssues | 7.87 | 2963.00 | 376.40× | 0 / 33 |
| TestSkipUnless/valid/Check | 5.63 | 2750.00 | 488.45× | 0 / 33 |
| TestStartsNotWithValidation/invalid/AllIssues | 10.30 | 792.00 | 76.89× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 5.16 | 420.50 | 81.52× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 8.58 | 228.50 | 26.63× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 7.29 | 207.80 | 28.50× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 10.69 | 766.40 | 71.69× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 6.80 | 568.10 | 83.53× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 8.55 | 234.60 | 27.45× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 7.04 | 215.20 | 30.55× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 15.33 | 4447.00 | 290.08× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 6.88 | 2357.00 | 342.39× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 9.48 | 535.40 | 56.47× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 7.79 | 535.80 | 68.78× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 17.12 | 5724.00 | 334.35× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 7.88 | 3532.00 | 448.17× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 9.55 | 774.10 | 81.09× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 7.00 | 715.50 | 102.20× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 14.03 | 4434.00 | 316.04× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 6.91 | 2308.00 | 333.82× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 9.40 | 727.50 | 77.42× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 8.24 | 678.60 | 82.31× | 0 / 6 |
| TestStructUint64Validation/invalid/AllIssues | 13.88 | 4381.00 | 315.63× | 0 / 65 |
| TestStructUint64Validation/invalid/Check | 7.73 | 2313.00 | 299.11× | 0 / 35 |
| TestStructUint64Validation/valid/AllIssues | 9.91 | 449.30 | 45.34× | 0 / 6 |
| TestStructUint64Validation/valid/Check | 9.61 | 432.60 | 45.02× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 197.10 | 2083.00 | 10.57× | 1 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 76.39 | 2054.00 | 26.89× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 96.71 | 1909.00 | 19.74× | 0 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 97.05 | 1551.00 | 15.98× | 0 / 18 |
| TestTimeRequired/invalid/AllIssues | 10.25 | 800.90 | 78.14× | 0 / 12 |
| TestTimeRequired/invalid/Check | 7.41 | 469.10 | 63.32× | 0 / 7 |
| TestTranslations/invalid/AllIssues | 11.57 | 751.80 | 64.98× | 0 / 12 |
| TestTranslations/invalid/Check | 8.59 | 420.50 | 48.95× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 10.65 | 989.50 | 92.91× | 0 / 12 |
| TestValuerInterface/invalid/Check | 7.84 | 534.30 | 68.17× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 8.90 | 323.10 | 36.29× | 0 / 3 |
| TestValuerInterface/valid/Check | 6.94 | 304.60 | 43.88× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 9.54 | 340.00 | 35.64× | 0 / 3 |
| eq/invalid/Check | 7.43 | 333.90 | 44.92× | 0 / 3 |
| eq/valid/AllIssues | 8.55 | 89.68 | 10.49× | 0 / 0 |
| eq/valid/Check | 6.94 | 75.84 | 10.92× | 0 / 0 |
| eqfield/invalid/AllIssues | 10.16 | 322.30 | 31.72× | 0 / 3 |
| eqfield/invalid/Check | 7.74 | 337.70 | 43.65× | 0 / 3 |
| eqfield/valid/AllIssues | 8.55 | 74.56 | 8.72× | 0 / 0 |
| eqfield/valid/Check | 7.35 | 73.21 | 9.96× | 0 / 0 |
| gt/invalid/AllIssues | 10.36 | 356.30 | 34.39× | 0 / 3 |
| gt/invalid/Check | 8.07 | 337.10 | 41.77× | 0 / 3 |
| gt/valid/AllIssues | 9.21 | 83.64 | 9.08× | 0 / 0 |
| gt/valid/Check | 6.83 | 73.43 | 10.76× | 0 / 0 |
| gte/invalid/AllIssues | 10.36 | 407.50 | 39.33× | 0 / 3 |
| gte/invalid/Check | 8.00 | 336.00 | 41.99× | 0 / 3 |
| gte/valid/AllIssues | 8.29 | 101.70 | 12.27× | 0 / 0 |
| gte/valid/Check | 7.33 | 101.90 | 13.90× | 0 / 0 |
| gtefield/invalid/AllIssues | 11.16 | 381.50 | 34.18× | 0 / 3 |
| gtefield/invalid/Check | 8.21 | 317.10 | 38.64× | 0 / 3 |
| gtefield/valid/AllIssues | 9.74 | 78.90 | 8.10× | 0 / 0 |
| gtefield/valid/Check | 7.73 | 65.69 | 8.50× | 0 / 0 |
| gtfield/invalid/AllIssues | 9.68 | 362.70 | 37.47× | 0 / 3 |
| gtfield/invalid/Check | 7.27 | 326.10 | 44.87× | 0 / 3 |
| gtfield/valid/AllIssues | 10.06 | 74.60 | 7.42× | 0 / 0 |
| gtfield/valid/Check | 7.92 | 65.96 | 8.33× | 0 / 0 |
| len/invalid/AllIssues | 10.93 | 394.50 | 36.09× | 0 / 3 |
| len/invalid/Check | 7.60 | 342.90 | 45.11× | 0 / 3 |
| len/valid/AllIssues | 9.50 | 82.71 | 8.71× | 0 / 0 |
| len/valid/Check | 7.90 | 80.39 | 10.18× | 0 / 0 |
| lt/invalid/AllIssues | 9.27 | 371.20 | 40.04× | 0 / 3 |
| lt/invalid/Check | 7.64 | 357.80 | 46.86× | 0 / 3 |
| lt/valid/AllIssues | 9.39 | 91.63 | 9.76× | 0 / 0 |
| lt/valid/Check | 7.44 | 85.10 | 11.44× | 0 / 0 |
| lte/invalid/AllIssues | 10.53 | 386.10 | 36.67× | 0 / 3 |
| lte/invalid/Check | 8.01 | 377.20 | 47.11× | 0 / 3 |
| lte/valid/AllIssues | 9.30 | 97.76 | 10.51× | 0 / 0 |
| lte/valid/Check | 9.64 | 91.90 | 9.54× | 0 / 0 |
| ltefield/invalid/AllIssues | 11.02 | 326.70 | 29.65× | 0 / 3 |
| ltefield/invalid/Check | 7.28 | 314.50 | 43.18× | 0 / 3 |
| ltefield/valid/AllIssues | 9.37 | 79.59 | 8.50× | 0 / 0 |
| ltefield/valid/Check | 7.53 | 74.63 | 9.91× | 0 / 0 |
| ltfield/invalid/AllIssues | 10.01 | 334.60 | 33.43× | 0 / 3 |
| ltfield/invalid/Check | 7.46 | 294.40 | 39.48× | 0 / 3 |
| ltfield/valid/AllIssues | 10.47 | 84.74 | 8.09× | 0 / 0 |
| ltfield/valid/Check | 8.14 | 78.06 | 9.58× | 0 / 0 |
| max/invalid/AllIssues | 9.93 | 361.10 | 36.37× | 0 / 3 |
| max/invalid/Check | 8.25 | 347.80 | 42.15× | 0 / 3 |
| max/valid/AllIssues | 8.06 | 91.23 | 11.32× | 0 / 0 |
| max/valid/Check | 6.65 | 86.00 | 12.94× | 0 / 0 |
| min/invalid/AllIssues | 11.03 | 379.80 | 34.43× | 0 / 3 |
| min/invalid/Check | 7.01 | 343.40 | 48.99× | 0 / 3 |
| min/valid/AllIssues | 8.85 | 96.22 | 10.87× | 0 / 0 |
| min/valid/Check | 6.94 | 84.46 | 12.18× | 0 / 0 |
| ne/invalid/AllIssues | 9.91 | 397.30 | 40.09× | 0 / 3 |
| ne/invalid/Check | 6.62 | 338.60 | 51.16× | 0 / 3 |
| ne/valid/AllIssues | 9.83 | 85.90 | 8.74× | 0 / 0 |
| ne/valid/Check | 7.86 | 75.71 | 9.63× | 0 / 0 |
| nefield/invalid/AllIssues | 10.26 | 363.40 | 35.42× | 0 / 3 |
| nefield/invalid/Check | 7.61 | 308.30 | 40.53× | 0 / 3 |
| nefield/valid/AllIssues | 10.40 | 79.61 | 7.65× | 0 / 0 |
| nefield/valid/Check | 6.92 | 71.04 | 10.27× | 0 / 0 |
| omitempty/valid/AllIssues | 9.13 | 74.54 | 8.16× | 0 / 0 |
| omitempty/valid/Check | 8.00 | 62.24 | 7.78× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 11.04 | 918.70 | 83.22× | 0 / 12 |
| excluded_if/invalid/Check | 8.81 | 769.90 | 87.42× | 0 / 9 |
| excluded_if/valid/AllIssues | 9.62 | 457.80 | 47.57× | 0 / 3 |
| excluded_if/valid/Check | 7.55 | 372.80 | 49.35× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 10.13 | 931.80 | 91.98× | 0 / 12 |
| excluded_unless/invalid/Check | 8.04 | 700.10 | 87.10× | 0 / 9 |
| excluded_unless/valid/AllIssues | 10.22 | 354.50 | 34.69× | 0 / 3 |
| excluded_unless/valid/Check | 8.24 | 378.10 | 45.86× | 0 / 3 |
| excluded_with/invalid/AllIssues | 10.85 | 924.30 | 85.19× | 0 / 12 |
| excluded_with/invalid/Check | 8.02 | 717.30 | 89.49× | 0 / 9 |
| excluded_with/valid/AllIssues | 9.87 | 442.00 | 44.77× | 0 / 3 |
| excluded_with/valid/Check | 9.00 | 439.60 | 48.82× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 13.02 | 1189.00 | 91.32× | 0 / 14 |
| excluded_with_all/invalid/Check | 8.59 | 891.10 | 103.79× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 11.74 | 522.30 | 44.49× | 0 / 4 |
| excluded_with_all/valid/Check | 8.43 | 559.00 | 66.33× | 0 / 4 |
| excluded_without/invalid/AllIssues | 12.01 | 1015.00 | 84.51× | 0 / 12 |
| excluded_without/invalid/Check | 9.48 | 736.20 | 77.68× | 0 / 9 |
| excluded_without/valid/AllIssues | 9.90 | 435.60 | 44.00× | 0 / 3 |
| excluded_without/valid/Check | 9.54 | 474.90 | 49.79× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 10.69 | 1169.00 | 109.35× | 0 / 13 |
| excluded_without_all/invalid/Check | 8.38 | 847.10 | 101.04× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 10.71 | 455.90 | 42.57× | 0 / 3 |
| excluded_without_all/valid/Check | 7.84 | 435.90 | 55.61× | 0 / 3 |
| required_if/invalid/AllIssues | 11.12 | 1016.00 | 91.37× | 0 / 12 |
| required_if/invalid/Check | 8.35 | 856.30 | 102.56× | 0 / 9 |
| required_if/valid/AllIssues | 9.62 | 381.00 | 39.60× | 0 / 2 |
| required_if/valid/Check | 8.82 | 392.20 | 44.45× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.80 | 903.00 | 92.11× | 0 / 12 |
| required_unless/invalid/Check | 8.61 | 652.90 | 75.83× | 0 / 9 |
| required_unless/valid/AllIssues | 9.19 | 310.00 | 33.74× | 0 / 3 |
| required_unless/valid/Check | 7.38 | 338.60 | 45.87× | 0 / 3 |
| required_with/invalid/AllIssues | 10.04 | 766.60 | 76.35× | 0 / 12 |
| required_with/invalid/Check | 6.91 | 586.10 | 84.77× | 0 / 9 |
| required_with/valid/AllIssues | 9.90 | 333.70 | 33.71× | 0 / 3 |
| required_with/valid/Check | 7.43 | 322.70 | 43.46× | 0 / 3 |
| required_with_all/invalid/AllIssues | 10.56 | 1015.00 | 96.12× | 0 / 15 |
| required_with_all/invalid/Check | 7.68 | 932.50 | 121.37× | 0 / 12 |
| required_with_all/valid/AllIssues | 8.24 | 382.20 | 46.36× | 0 / 3 |
| required_with_all/valid/Check | 7.28 | 372.30 | 51.13× | 0 / 3 |
| required_without/invalid/AllIssues | 9.96 | 811.30 | 81.44× | 0 / 11 |
| required_without/invalid/Check | 7.39 | 539.60 | 73.04× | 0 / 8 |
| required_without/valid/AllIssues | 9.78 | 360.00 | 36.81× | 0 / 3 |
| required_without/valid/Check | 7.45 | 359.50 | 48.29× | 0 / 3 |
| required_without_all/invalid/AllIssues | 10.08 | 751.90 | 74.59× | 0 / 12 |
| required_without_all/invalid/Check | 7.12 | 520.50 | 73.16× | 0 / 9 |
| required_without_all/valid/AllIssues | 8.22 | 292.90 | 35.64× | 0 / 4 |
| required_without_all/valid/Check | 7.26 | 286.10 | 39.42× | 0 / 4 |
| skip_unless/invalid/AllIssues | 9.52 | 748.50 | 78.63× | 0 / 11 |
| skip_unless/invalid/Check | 7.95 | 561.70 | 70.67× | 0 / 8 |
| skip_unless/valid/AllIssues | 8.31 | 307.00 | 36.95× | 0 / 2 |
| skip_unless/valid/Check | 7.47 | 311.20 | 41.66× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 120.00 | 1282.00 | 10.68× | 0 / 14 |
| dive/invalid/Check | 45.74 | 1140.00 | 24.92× | 0 / 13 |
| dive/valid/AllIssues | 53.23 | 634.90 | 11.93× | 0 / 7 |
| dive/valid/Check | 53.95 | 628.90 | 11.66× | 0 / 7 |
| excluded_with/invalid/AllIssues | 9.18 | 648.10 | 70.61× | 0 / 8 |
| excluded_with/invalid/Check | 7.74 | 607.00 | 78.45× | 0 / 7 |
| excluded_with/valid/AllIssues | 8.09 | 303.50 | 37.54× | 0 / 2 |
| excluded_with/valid/Check | 7.80 | 286.80 | 36.77× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 9.84 | 896.00 | 91.02× | 0 / 10 |
| excluded_with_all/invalid/Check | 7.31 | 723.40 | 99.00× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 8.99 | 411.90 | 45.84× | 0 / 3 |
| excluded_with_all/valid/Check | 7.50 | 432.40 | 57.65× | 0 / 3 |
| excluded_without/invalid/AllIssues | 11.07 | 691.90 | 62.50× | 0 / 8 |
| excluded_without/invalid/Check | 7.05 | 590.70 | 83.76× | 0 / 7 |
| excluded_without/valid/AllIssues | 10.17 | 275.60 | 27.10× | 0 / 2 |
| excluded_without/valid/Check | 7.29 | 282.70 | 38.76× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 9.99 | 805.20 | 80.57× | 0 / 10 |
| excluded_without_all/invalid/Check | 7.60 | 814.10 | 107.09× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 9.56 | 291.30 | 30.47× | 0 / 2 |
| excluded_without_all/valid/Check | 7.83 | 309.60 | 39.53× | 0 / 2 |
| gt/invalid/AllIssues | 62.31 | 1014.00 | 16.27× | 0 / 12 |
| gt/invalid/Check | 24.66 | 912.40 | 37.00× | 0 / 11 |
| gt/valid/AllIssues | 19.30 | 263.20 | 13.64× | 0 / 2 |
| gt/valid/Check | 18.23 | 252.90 | 13.87× | 0 / 2 |
| gte/invalid/AllIssues | 9.98 | 427.40 | 42.83× | 0 / 4 |
| gte/invalid/Check | 6.65 | 316.50 | 47.59× | 0 / 3 |
| gte/valid/AllIssues | 9.72 | 75.96 | 7.82× | 0 / 0 |
| gte/valid/Check | 7.79 | 64.85 | 8.32× | 0 / 0 |
| len/invalid/AllIssues | 44.65 | 852.30 | 19.09× | 0 / 9 |
| len/invalid/Check | 20.98 | 655.60 | 31.25× | 0 / 8 |
| len/valid/AllIssues | 9.45 | 78.72 | 8.33× | 0 / 0 |
| len/valid/Check | 8.19 | 68.31 | 8.34× | 0 / 0 |
| lt/invalid/AllIssues | 10.89 | 387.70 | 35.60× | 0 / 4 |
| lt/invalid/Check | 7.44 | 291.00 | 39.11× | 0 / 3 |
| lte/invalid/AllIssues | 10.36 | 379.70 | 36.65× | 0 / 4 |
| lte/invalid/Check | 7.96 | 305.60 | 38.42× | 0 / 3 |
| min/invalid/AllIssues | 12.40 | 378.10 | 30.49× | 0 / 4 |
| min/invalid/Check | 7.64 | 368.10 | 48.17× | 0 / 3 |
| min/valid/AllIssues | 10.28 | 74.82 | 7.28× | 0 / 0 |
| min/valid/Check | 7.56 | 70.85 | 9.38× | 0 / 0 |
| omitempty/invalid/AllIssues | 10.59 | 443.70 | 41.90× | 0 / 4 |
| omitempty/invalid/Check | 7.88 | 359.10 | 45.55× | 0 / 3 |
| omitempty/valid/AllIssues | 8.73 | 72.44 | 8.30× | 0 / 0 |
| omitempty/valid/Check | 7.56 | 64.00 | 8.46× | 0 / 0 |
| omitzero/invalid/AllIssues | 11.14 | 404.90 | 36.35× | 0 / 4 |
| omitzero/invalid/Check | 7.31 | 357.60 | 48.90× | 0 / 3 |
| omitzero/valid/AllIssues | 8.91 | 71.11 | 7.98× | 0 / 0 |
| omitzero/valid/Check | 8.72 | 68.75 | 7.89× | 0 / 0 |
| required/invalid/AllIssues | 84.62 | 1003.00 | 11.85× | 0 / 12 |
| required/invalid/Check | 33.88 | 985.70 | 29.09× | 0 / 11 |
| required/valid/AllIssues | 9.99 | 66.63 | 6.67× | 0 / 0 |
| required/valid/Check | 7.96 | 55.90 | 7.03× | 0 / 0 |
| required_if/invalid/AllIssues | 10.29 | 717.20 | 69.70× | 0 / 8 |
| required_if/invalid/Check | 9.19 | 681.00 | 74.09× | 0 / 7 |
| required_if/valid/AllIssues | 9.74 | 302.10 | 31.01× | 0 / 2 |
| required_if/valid/Check | 6.75 | 291.20 | 43.15× | 0 / 2 |
| required_unless/invalid/AllIssues | 9.50 | 643.90 | 67.79× | 0 / 7 |
| required_unless/invalid/Check | 7.57 | 493.60 | 65.20× | 0 / 6 |
| required_unless/valid/AllIssues | 10.28 | 294.00 | 28.60× | 0 / 2 |
| required_unless/valid/Check | 7.06 | 245.20 | 34.72× | 0 / 2 |
| required_with/invalid/AllIssues | 9.37 | 611.40 | 65.24× | 0 / 9 |
| required_with/invalid/Check | 7.54 | 538.30 | 71.38× | 0 / 8 |
| required_with/valid/AllIssues | 9.57 | 284.30 | 29.71× | 0 / 2 |
| required_with/valid/Check | 8.84 | 299.30 | 33.86× | 0 / 2 |
| required_with_all/invalid/AllIssues | 11.74 | 607.90 | 51.78× | 0 / 9 |
| required_with_all/invalid/Check | 7.04 | 588.10 | 83.53× | 0 / 8 |
| required_with_all/valid/AllIssues | 8.96 | 288.70 | 32.20× | 0 / 2 |
| required_with_all/valid/Check | 8.07 | 276.70 | 34.29× | 0 / 2 |
| required_without/valid/AllIssues | 7.76 | 230.00 | 29.64× | 0 / 2 |
| required_without/valid/Check | 7.55 | 316.00 | 41.83× | 0 / 2 |
| required_without_all/valid/AllIssues | 8.28 | 228.40 | 27.59× | 0 / 2 |
| required_without_all/valid/Check | 5.52 | 269.20 | 48.75× | 0 / 2 |
| skip_unless/invalid/AllIssues | 9.10 | 694.20 | 76.30× | 0 / 9 |
| skip_unless/invalid/Check | 5.08 | 613.80 | 120.92× | 0 / 8 |
| skip_unless/valid/AllIssues | 7.91 | 253.50 | 32.07× | 0 / 1 |
| skip_unless/valid/Check | 7.02 | 261.20 | 37.20× | 0 / 1 |
| unique/invalid/AllIssues | 54.56 | 701.60 | 12.86× | 0 / 8 |
| unique/invalid/Check | 44.25 | 652.30 | 14.74× | 0 / 7 |
| unique/valid/AllIssues | 48.72 | 419.70 | 8.61× | 0 / 4 |
| unique/valid/Check | 45.66 | 409.00 | 8.96× | 0 / 4 |

## Time values and comparisons

These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. They retain the full tag and are named by its first rule; some groups include container checks or several assertions. Complete structs and maps that contain times have separate tables. Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eqcsfield/invalid/AllIssues | 10.22 | 890.80 | 87.16× | 0 / 14 |
| eqcsfield/invalid/Check | 9.33 | 771.10 | 82.67× | 0 / 11 |
| eqcsfield/valid/AllIssues | 10.12 | 320.10 | 31.63× | 0 / 2 |
| eqcsfield/valid/Check | 9.10 | 298.80 | 32.85× | 0 / 2 |
| eqfield/invalid/AllIssues | 10.73 | 648.30 | 60.42× | 0 / 8 |
| eqfield/invalid/Check | 8.34 | 546.40 | 65.55× | 0 / 8 |
| eqfield/valid/AllIssues | 11.41 | 234.00 | 20.51× | 0 / 2 |
| eqfield/valid/Check | 8.82 | 228.30 | 25.87× | 0 / 2 |
| gt/invalid/AllIssues | 86.26 | 1726.00 | 20.01× | 1 / 31 |
| gt/invalid/Check | 24.72 | 1584.00 | 64.08× | 0 / 28 |
| gt/valid/AllIssues | 35.44 | 202.10 | 5.70× | 0 / 1 |
| gt/valid/Check | 33.60 | 193.60 | 5.76× | 0 / 1 |
| gtcsfield/invalid/AllIssues | 11.26 | 1075.00 | 95.47× | 0 / 14 |
| gtcsfield/invalid/Check | 8.27 | 805.50 | 97.39× | 0 / 11 |
| gtcsfield/valid/AllIssues | 10.67 | 495.00 | 46.39× | 0 / 5 |
| gtcsfield/valid/Check | 8.12 | 539.80 | 66.48× | 0 / 5 |
| gte/invalid/AllIssues | 46.62 | 516.00 | 11.07× | 0 / 4 |
| gte/invalid/Check | 44.99 | 439.40 | 9.77× | 0 / 4 |
| gte/valid/AllIssues | 49.02 | 260.80 | 5.32× | 0 / 1 |
| gte/valid/Check | 46.01 | 222.10 | 4.83× | 0 / 1 |
| gtecsfield/invalid/AllIssues | 10.39 | 1134.00 | 109.14× | 0 / 14 |
| gtecsfield/invalid/Check | 9.21 | 867.00 | 94.09× | 0 / 11 |
| gtecsfield/valid/AllIssues | 10.43 | 504.00 | 48.32× | 0 / 5 |
| gtecsfield/valid/Check | 10.03 | 531.10 | 52.95× | 0 / 5 |
| gtefield/invalid/AllIssues | 14.67 | 618.80 | 42.18× | 0 / 8 |
| gtefield/invalid/Check | 9.74 | 565.30 | 58.04× | 0 / 8 |
| gtefield/valid/AllIssues | 9.79 | 316.90 | 32.36× | 0 / 4 |
| gtefield/valid/Check | 9.91 | 352.60 | 35.56× | 0 / 4 |
| gtfield/invalid/AllIssues | 12.07 | 626.60 | 51.91× | 0 / 8 |
| gtfield/invalid/Check | 9.74 | 538.10 | 55.26× | 0 / 8 |
| gtfield/valid/AllIssues | 10.61 | 307.10 | 28.94× | 0 / 4 |
| gtfield/valid/Check | 8.94 | 298.90 | 33.42× | 0 / 4 |
| lt/invalid/AllIssues | 43.86 | 554.90 | 12.65× | 0 / 4 |
| lt/invalid/Check | 42.34 | 430.30 | 10.16× | 0 / 4 |
| lt/valid/AllIssues | 51.09 | 228.20 | 4.47× | 0 / 1 |
| lt/valid/Check | 44.60 | 217.70 | 4.88× | 0 / 1 |
| ltcsfield/invalid/AllIssues | 11.57 | 967.40 | 83.61× | 0 / 14 |
| ltcsfield/invalid/Check | 8.17 | 696.80 | 85.32× | 0 / 11 |
| ltcsfield/valid/AllIssues | 9.20 | 426.60 | 46.37× | 0 / 5 |
| ltcsfield/valid/Check | 8.50 | 456.70 | 53.71× | 0 / 5 |
| lte/invalid/AllIssues | 43.22 | 401.00 | 9.28× | 0 / 4 |
| lte/invalid/Check | 41.61 | 355.00 | 8.53× | 0 / 4 |
| lte/valid/AllIssues | 46.71 | 191.30 | 4.10× | 0 / 1 |
| lte/valid/Check | 41.55 | 201.20 | 4.84× | 0 / 1 |
| ltecsfield/invalid/AllIssues | 12.81 | 899.40 | 70.21× | 0 / 14 |
| ltecsfield/invalid/Check | 8.58 | 687.60 | 80.10× | 0 / 11 |
| ltecsfield/valid/AllIssues | 11.03 | 498.80 | 45.22× | 0 / 5 |
| ltecsfield/valid/Check | 10.36 | 458.30 | 44.24× | 0 / 5 |
| ltefield/invalid/AllIssues | 10.71 | 526.60 | 49.17× | 0 / 8 |
| ltefield/invalid/Check | 8.44 | 505.00 | 59.83× | 0 / 8 |
| ltefield/valid/AllIssues | 10.81 | 264.30 | 24.45× | 0 / 4 |
| ltefield/valid/Check | 9.64 | 260.30 | 27.00× | 0 / 4 |
| ltfield/invalid/AllIssues | 10.83 | 543.20 | 50.16× | 0 / 8 |
| ltfield/invalid/Check | 8.86 | 462.20 | 52.15× | 0 / 8 |
| ltfield/valid/AllIssues | 10.42 | 287.30 | 27.57× | 0 / 4 |
| ltfield/valid/Check | 8.97 | 279.70 | 31.17× | 0 / 4 |
| necsfield/invalid/AllIssues | 12.06 | 715.40 | 59.32× | 0 / 8 |
| necsfield/invalid/Check | 8.53 | 547.20 | 64.18× | 0 / 7 |
| necsfield/valid/AllIssues | 10.52 | 464.70 | 44.17× | 0 / 5 |
| necsfield/valid/Check | 9.09 | 451.50 | 49.70× | 0 / 5 |
| nefield/invalid/AllIssues | 11.21 | 445.50 | 39.74× | 0 / 5 |
| nefield/invalid/Check | 8.46 | 395.70 | 46.78× | 0 / 5 |
| nefield/valid/AllIssues | 9.97 | 262.50 | 26.32× | 0 / 4 |
| nefield/valid/Check | 8.88 | 239.60 | 26.99× | 0 / 4 |
| required/invalid/AllIssues | 44.67 | 1112.00 | 24.89× | 0 / 13 |
| required/invalid/Check | 37.59 | 834.30 | 22.19× | 0 / 11 |
| required/valid/AllIssues | 22.30 | 228.10 | 10.23× | 0 / 2 |
| required/valid/Check | 22.67 | 238.90 | 10.54× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.14× / — | 2.96× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.69× / 50.11× | 16.08× / 42.49× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.54× / 41.44× | 18.89× / 37.71× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.37× / 16.07× | 6.33× / 16.12× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.83× / 19.96× | 4.46× / 18.94× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 19.33× / 46.13× | 20.99× / 38.70× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 5.52× / 4.67× | 6.92× / 5.27× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 4.87× / 30.12× | 5.03× / 21.94× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.61× / 9.61× | 3.72× / 10.03× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 6.95× / 54.46× | 8.01× / 50.15× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 68.67× / 107.31× | 52.28× / 23.04× | Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 15.43× / 47.13× | 18.53× / 55.93× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 7.63× / 32.78× | 7.89× / 35.14× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.58× / 40.37× | 6.68× / 32.76× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 16 / 18 | 0 | 7.99× / 43.17× | 8.83× / 38.18× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | eqcsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| eqfield | eqfield | Supported subset | 15 / 8 | 0 | 10.19× / — | 8.47× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.35× / 87.42× | 47.57× / 83.22× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.86× / 87.10× | 34.69× / 91.98× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.82× / 89.49× | 44.77× / 85.19× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 66.33× / 103.79× | 44.49× / 91.32× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 49.79× / 77.68× | 44.00× / 84.51× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 55.61× / 101.04× | 42.57× / 109.35× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.59× / 27.52× | 5.48× / 24.18× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.61× / 18.37× | 2.58× / 16.56× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 75 / 21 | 0 | 8.09× / 262.38× | 7.07× / 23.91× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtcsfield | gtcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gte | gte | Supported subset | 34 / 2 | 1 | 9.98× / 39.09× | 8.53× / 33.96× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| gtecsfield | gtecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| gtefield | gtefield | Supported subset | 23 / 7 | 0 | 9.31× / 41.25× | 9.60× / 33.27× | Same-type numeric, duration or time siblings. No string length comparison. |
| gtfield | gtfield | Supported subset | 24 / 7 | 0 | 9.97× / 42.76× | 8.81× / 30.02× | Same-type numeric, duration or time siblings. No string length comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 18.15× / 47.79× | 18.33× / 46.64× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 17.74× / 17.61× | 18.41× / 14.29× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.52× / 20.51× | 3.73× / 20.76× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.86× / 8.65× | 1.99× / 7.38× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 40 / 12 | 2 | 8.66× / 41.30× | 7.62× / 25.29× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 5.55× / 31.35× | 5.91× / 26.22× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 24 / 1 | 0 | 8.35× / 40.08× | 6.57× / 30.89× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltcsfield | ltcsfield | Supported subset | 2 / 20 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| lte | lte | Supported subset | 32 / 2 | 1 | 8.32× / 39.52× | 10.22× / 31.36× | Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time. |
| ltecsfield | ltecsfield | Supported subset | 3 / 25 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| ltefield | ltefield | Supported subset | 23 / 7 | 0 | 8.42× / 41.48× | 6.97× / 35.98× | Same-type numeric, duration or time siblings. No string length comparison. |
| ltfield | ltfield | Supported subset | 23 / 6 | 0 | 9.74× / 40.00× | 9.08× / 35.30× | Same-type numeric, duration or time siblings. No string length comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 50 / 0 | 0 | 8.52× / 36.57× | 9.00× / 34.25× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 126 / 0 | 11 | 4.86× / 35.17× | 5.23× / 31.18× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 14 / 1 | 0 | 9.42× / 48.31× | 9.00× / 35.56× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | necsfield | Supported subset | 3 / 17 | 0 | — / — | — / — | time.Time or *time.Time through a typed ordinary struct/pointer path. Nil paths fail equality and ordering; necsfield passes. No non-time values, dynamic paths or missing fields. |
| nefield | nefield | Supported subset | 15 / 6 | 0 | 10.47× / — | 7.74× / — | Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 12.88× / 50.03× | 11.63× / 39.20× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 15.59× / 36.14× | 13.23× / 35.56× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 134 / 30 | 0 | 7.26× / 60.78× | 6.29× / 39.92× | Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. No ordinary value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.46× / — | 4.65× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 6.19× / 46.23× | 5.94× / 43.32× | Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. No ordinary value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 8.95× / 36.28× | 9.88× / 29.46× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.50× / 52.07× | 17.50× / 41.32× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 238 / 95 | 2 | 10.87× / 41.86× | 10.24× / 34.47× | Supported scalars, times, slices, maps and pointers. Times use Go's zero value. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 53 / 1 | 0 | 44.45× / 102.56× | 39.60× / 91.37× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_unless | required_unless | Supported subset | 25 / 1 | 0 | 45.87× / 75.83× | 33.74× / 92.11× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 43.46× / 84.77× | 33.71× / 76.35× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 51.13× / 121.37× | 46.36× / 96.12× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 48.29× / 73.04× | 36.81× / 81.44× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 39.42× / 73.16× | 35.64× / 74.59× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 21 / 1 | 0 | 41.66× / 70.67× | 36.95× / 78.63× | Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 7.91× / 38.53× | 7.38× / 36.61× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.18× / 39.97× | 7.00× / 33.28× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 23 / 46 | 0 | 15.86× / 40.14× | 14.79× / 33.95× | Supported scalar slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 5.81× / 36.18× | 5.86× / 28.32× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.14× / 26.87× | 10.62× / 24.12× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 10.93× / 30.27× | 11.60× / 25.86× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| Maps/dive/invalid/AllIssues | 120.00 | 10.68× | 0 | False |
| Rules/gt/invalid/AllIssues | 96.85 | 23.91× | 2 | False |
| Rules/boolean/invalid/AllIssues | 86.92 | 5.27× | 2 | False |
| Times/gt/invalid/AllIssues | 86.26 | 20.01× | 1 | False |
| Maps/required/invalid/AllIssues | 84.62 | 11.85× | 0 | False |
| Rules/alphaunicode/valid/AllIssues | 64.92 | 4.46× | 0 | False |
| Maps/gt/invalid/AllIssues | 62.31 | 16.27× | 0 | False |
| Rules/ipv6/valid/AllIssues | 62.04 | 1.99× | 0 | False |

Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. Use the captured inputs and a profile to identify the rule or traversal that costs most.

| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| TestKeys/invalid/AllIssues | 203.20 | 15.80× | 1 | False |
| TestThreeLevelNestedStructs/invalid/AllIssues | 197.10 | 10.57× | 1 | False |
| TestMapNestedEmptyStructs/invalid/AllIssues | 140.90 | 11.50× | 1 | False |
| TestMapDiveValidation/invalid/AllIssues | 138.00 | 11.96× | 1 | False |
| TestArrayDiveValidation/invalid/AllIssues | 135.50 | 35.20× | 3 | False |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 122.70 | 11.90× | 1 | False |
| TestKeys/valid/AllIssues | 106.80 | 17.85× | 0 | False |
| TestMapStructNamespace/invalid/AllIssues | 104.50 | 13.58× | 1 | False |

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
  --milestone 'Field types' /tmp/upstream-cases-field.json \
  --history docs/upstream-matrix.md \
  --current-label 'Fixed arrays' \
  --date 2026-10-22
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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 8 | 0 | 0 | 0 | 9 |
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
| TestUniqueValidation | 20 | 0 | 0 | 0 | 33 |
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
| TestRequiredIfWithArrays | 0 | 5 | 10 | 0 | 0 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. The source pin and license are in benchmarks/validator/testdata/upstream.
