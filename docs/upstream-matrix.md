# Upstream validator support and speed matrix

Recorded 2026-10-11. Upstream: go-playground/validator v10.30.5.

The adapter runs **1312 cases across 63 upstream tag names** from 93 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 302 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 215 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 560 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 235 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 194 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

**1290 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 3 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

## Feature progress

Added counts compare stable case IDs with the previous saved report. Original calls are Var/VarWithValue or complete Struct calls. Field/rule projections stay separate.

| Stage | Runnable | Var / struct / field / rule | Added | Added original calls | Added complete structs |
|---|---:|---|---:|---:|---:|
| Expanded capture baseline | 680 | 242 / 78 / 177 / 183 | 0 | 0 | 0 |
| Duration support | 882 | 292 / 130 / 229 / 231 | 202 | 102 | 52 |
| Omission controls | 1080 | 302 / 177 / 370 / 231 | 198 | 57 | 47 |
| Conditional rules | 1312 | 302 / 215 / 560 / 235 | 232 | 38 | 38 |

### Conditional rule gains

Added derived cases compare this report with the last saved milestone. Complete structs appear in the feature progress totals above; they can contain several rules.

| Rule | Added field groups | Added isolated rules |
|---|---:|---:|
| required_without | 19 | 4 |
| excluded_with | 20 | 0 |
| excluded_with_all | 20 | 0 |
| excluded_without | 18 | 0 |
| excluded_without_all | 18 | 0 |
| required_unless | 18 | 0 |
| excluded_if | 14 | 0 |
| skip_unless | 14 | 0 |
| required_if | 12 | 0 |
| required_with_all | 11 | 0 |
| excluded_unless | 10 | 0 |
| required_with | 10 | 0 |
| required_without_all | 6 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Maps and map traversal | 266 | 112 | 82 | 154 | 39 |
| time.Time | 201 | 85 | 55 | 116 | 19 |
| Unsigned integers | 178 | 87 | 29 | 91 | 32 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Required value structs | 52 | 22 | 22 | 30 | 4 |
| Partial/filtered struct APIs | 50 | 50 | 50 | 0 | 2 |
| Cross-struct sibling checks | 49 | 49 | 0 | 0 | 15 |
| semver | 47 | 47 | 0 | 0 | 1 |
| url | 44 | 44 | 0 | 0 | 1 |
| bic | 43 | 43 | 0 | 0 | 1 |
| urn_rfc8141 | 43 | 43 | 0 | 0 | 1 |
| https_url | 42 | 42 | 0 | 0 | 1 |
| urn_rfc2141 | 41 | 41 | 0 | 0 | 1 |

## Method

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection is confined to the test-only recorder and the peer library. Velo uses generated typed models.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON matrix records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 21.68 | 579.00 | 26.71× | 1 / 19 |
| dive/valid | 3.06 | 357.90 | 116.88× | 0 / 11 |
| empty | 1.93 | 34.40 | 17.83× | 0 / 0 |
| integer_bounds/high | 2.42 | 297.00 | 122.68× | 0 / 8 |
| integer_bounds/low | 2.37 | 257.80 | 109.01× | 0 / 8 |
| integer_bounds/valid | 1.91 | 100.20 | 52.52× | 0 / 1 |
| length/invalid | 3.91 | 275.20 | 70.40× | 0 / 8 |
| length/valid | 5.45 | 88.66 | 16.26× | 0 / 1 |
| multiple_rules/valid | 4.79 | 147.80 | 30.84× | 0 / 1 |
| nested/invalid | 4.26 | 789.40 | 185.44× | 0 / 21 |
| nested/nil | 2.53 | 235.00 | 92.74× | 0 / 6 |
| nested/valid | 2.39 | 330.10 | 138.12× | 0 / 8 |
| required_pointers/nil | 3.62 | 530.50 | 146.71× | 0 / 16 |
| required_pointers/zero | 2.06 | 208.90 | 101.56× | 0 / 6 |
| required_slice/nil | 2.52 | 285.30 | 113.21× | 0 / 8 |
| required_slice/valid | 1.95 | 84.68 | 43.40× | 0 / 1 |
| required_values/invalid | 3.65 | 660.40 | 180.83× | 0 / 22 |
| required_values/valid | 2.05 | 159.40 | 77.87× | 0 / 3 |
| siblings/invalid | 2.71 | 374.00 | 138.21× | 0 / 11 |
| siblings/valid | 1.92 | 176.30 | 91.82× | 0 / 4 |
| slice_bounds/empty | 2.44 | 284.20 | 116.24× | 0 / 8 |
| slice_bounds/long | 2.41 | 304.20 | 126.07× | 0 / 8 |
| slice_bounds/valid | 1.95 | 119.00 | 61.06× | 0 / 1 |
| string_bounds/empty | 3.59 | 269.20 | 74.97× | 0 / 8 |
| string_bounds/long | 6.89 | 298.40 | 43.30× | 0 / 8 |
| string_bounds/valid | 5.05 | 111.00 | 21.99× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 8.01 | 510.30 | 63.74× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 5.69 | 348.80 | 61.26× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 6.54 | 180.50 | 27.60× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 5.15 | 155.10 | 30.14× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 179.00 | 4003.00 | 22.36× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 8.19 | 2880.00 | 351.48× | 0 / 49 |
| TestArrayStructNamespace/invalid/AllIssues | 33.38 | 998.80 | 29.92× | 1 / 24 |
| TestArrayStructNamespace/invalid/Check | 5.39 | 764.30 | 141.85× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 7.15 | 465.40 | 65.06× | 0 / 12 |
| TestBoolEqual/invalid/Check | 6.21 | 304.30 | 48.99× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 6.67 | 88.07 | 13.20× | 0 / 1 |
| TestBoolEqual/valid/Check | 6.55 | 77.28 | 11.81× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 10.27 | 432.30 | 42.09× | 0 / 12 |
| TestChangeTag/invalid/Check | 7.26 | 273.00 | 37.59× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.73 | 110.20 | 14.26× | 0 / 1 |
| TestChangeTag/valid/Check | 6.26 | 116.70 | 18.64× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 28.37 | 533.10 | 18.79× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 26.82 | 344.50 | 12.84× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 17.75 | 170.80 | 9.62× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 16.57 | 187.60 | 11.32× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 9.21 | 482.40 | 52.39× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.84 | 310.60 | 45.42× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 10.77 | 160.10 | 14.87× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.76 | 159.40 | 23.59× | 0 / 3 |
| TestCustomFieldName/invalid/AllIssues | 10.72 | 1483.00 | 138.34× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.99 | 908.30 | 182.13× | 0 / 24 |
| TestDurationType/valid/AllIssues | 6.49 | 117.60 | 18.11× | 0 / 1 |
| TestDurationType/valid/Check | 5.00 | 114.20 | 22.84× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 7.32 | 514.90 | 70.37× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 5.02 | 298.10 | 59.43× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 6.14 | 151.50 | 24.68× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 5.03 | 154.80 | 30.79× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 7.10 | 465.90 | 65.59× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 5.33 | 304.00 | 57.02× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.97 | 151.10 | 25.31× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 5.02 | 142.00 | 28.30× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 7.18 | 744.10 | 103.61× | 0 / 16 |
| TestExcludedIf/invalid/Check | 5.19 | 508.50 | 98.03× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 6.29 | 330.50 | 52.58× | 0 / 5 |
| TestExcludedIf/valid/Check | 5.08 | 329.50 | 64.87× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.97 | 655.80 | 94.08× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 5.06 | 448.10 | 88.63× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 6.36 | 301.80 | 47.49× | 0 / 4 |
| TestExcludedUnless/valid/Check | 5.18 | 286.60 | 55.36× | 0 / 4 |
| TestExcludesAllValidation/invalid/AllIssues | 17.85 | 569.00 | 31.88× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 15.61 | 309.20 | 19.81× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.65 | 166.70 | 6.50× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 25.51 | 163.50 | 6.41× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.62 | 533.80 | 61.93× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.62 | 287.70 | 43.43× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 8.39 | 158.20 | 18.84× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.95 | 143.90 | 20.70× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 7.36 | 494.20 | 67.17× | 0 / 10 |
| TestExistsValidation/invalid/Check | 5.06 | 199.40 | 39.41× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 6.21 | 99.95 | 16.10× | 0 / 2 |
| TestExistsValidation/valid/Check | 5.15 | 89.62 | 17.41× | 0 / 2 |
| TestGtField/invalid/AllIssues | 7.77 | 584.20 | 75.19× | 0 / 15 |
| TestGtField/invalid/Check | 5.28 | 357.80 | 67.73× | 0 / 10 |
| TestGtField/valid/AllIssues | 7.15 | 218.70 | 30.57× | 0 / 3 |
| TestGtField/valid/Check | 5.37 | 213.50 | 39.73× | 0 / 3 |
| TestGteField/invalid/AllIssues | 7.17 | 562.20 | 78.41× | 0 / 15 |
| TestGteField/invalid/Check | 5.50 | 362.20 | 65.83× | 0 / 10 |
| TestGteField/valid/AllIssues | 8.18 | 193.70 | 23.67× | 0 / 3 |
| TestGteField/valid/Check | 5.10 | 185.80 | 36.41× | 0 / 3 |
| TestInterfaceErrValidation/invalid/AllIssues | 209.60 | 4812.00 | 22.96× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 7.34 | 4887.00 | 665.89× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.67 | 140.30 | 24.74× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 5.15 | 155.60 | 30.21× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 7.20 | 557.10 | 77.40× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 5.43 | 405.80 | 74.66× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 6.26 | 154.90 | 24.73× | 0 / 3 |
| TestIsEqFieldValidation/valid/Check | 5.14 | 162.50 | 31.64× | 0 / 3 |
| TestIsEqValidation/invalid/AllIssues | 7.09 | 476.20 | 67.13× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.79 | 260.70 | 54.44× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 6.04 | 92.35 | 15.30× | 0 / 1 |
| TestIsEqValidation/valid/Check | 5.00 | 87.57 | 17.50× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 7.28 | 482.60 | 66.27× | 0 / 12 |
| TestIsGt/invalid/Check | 4.89 | 289.00 | 59.11× | 0 / 7 |
| TestIsGt/valid/AllIssues | 7.28 | 103.60 | 14.22× | 0 / 1 |
| TestIsGt/valid/Check | 4.83 | 93.89 | 19.42× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 7.18 | 480.20 | 66.88× | 0 / 12 |
| TestIsGte/invalid/Check | 5.14 | 303.40 | 58.99× | 0 / 7 |
| TestIsGte/valid/AllIssues | 9.33 | 122.80 | 13.17× | 0 / 1 |
| TestIsGte/valid/Check | 4.88 | 111.70 | 22.91× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 7.09 | 513.40 | 72.42× | 0 / 12 |
| TestIsLt/invalid/Check | 5.33 | 255.10 | 47.82× | 0 / 7 |
| TestIsLt/valid/AllIssues | 6.38 | 102.10 | 15.99× | 0 / 1 |
| TestIsLt/valid/Check | 4.87 | 96.41 | 19.82× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 7.19 | 476.10 | 66.20× | 0 / 12 |
| TestIsLte/invalid/Check | 5.00 | 248.40 | 49.64× | 0 / 7 |
| TestIsLte/valid/AllIssues | 6.18 | 106.30 | 17.21× | 0 / 1 |
| TestIsLte/valid/Check | 5.44 | 98.75 | 18.16× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 6.78 | 547.40 | 80.71× | 0 / 15 |
| TestIsNeFieldValidation/invalid/Check | 4.86 | 370.70 | 76.32× | 0 / 10 |
| TestIsNeFieldValidation/valid/AllIssues | 6.03 | 160.20 | 26.57× | 0 / 3 |
| TestIsNeFieldValidation/valid/Check | 4.91 | 168.40 | 34.27× | 0 / 3 |
| TestIsNeValidation/invalid/AllIssues | 7.18 | 581.90 | 80.99× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.67 | 244.60 | 52.38× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 6.21 | 112.30 | 18.09× | 0 / 1 |
| TestIsNeValidation/valid/Check | 5.19 | 98.29 | 18.94× | 0 / 1 |
| TestLenValidation/invalid/AllIssues | 8.48 | 527.50 | 62.21× | 0 / 12 |
| TestLenValidation/invalid/Check | 5.54 | 274.90 | 49.62× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 12.99 | 163.30 | 12.57× | 0 / 1 |
| TestLenValidation/valid/Check | 5.23 | 119.70 | 22.89× | 0 / 1 |
| TestLookup/valid/AllIssues | 6.97 | 520.80 | 74.69× | 0 / 8 |
| TestLookup/valid/Check | 12.41 | 646.20 | 52.07× | 0 / 8 |
| TestLtField/invalid/AllIssues | 12.75 | 784.00 | 61.49× | 0 / 15 |
| TestLtField/invalid/Check | 5.58 | 413.60 | 74.16× | 0 / 10 |
| TestLtField/valid/AllIssues | 7.28 | 223.80 | 30.75× | 0 / 3 |
| TestLtField/valid/Check | 7.30 | 228.60 | 31.33× | 0 / 3 |
| TestLteField/invalid/AllIssues | 8.13 | 660.50 | 81.28× | 0 / 15 |
| TestLteField/invalid/Check | 6.37 | 414.30 | 65.01× | 0 / 10 |
| TestLteField/valid/AllIssues | 6.33 | 196.10 | 30.97× | 0 / 3 |
| TestLteField/valid/Check | 5.39 | 210.50 | 39.08× | 0 / 3 |
| TestMaxValidation/invalid/AllIssues | 7.56 | 559.60 | 74.02× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.85 | 253.80 | 52.31× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 7.54 | 111.20 | 14.74× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.87 | 102.40 | 21.04× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 8.63 | 613.60 | 71.13× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.89 | 276.10 | 56.46× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 9.30 | 166.30 | 17.89× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 6.06 | 160.80 | 26.54× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 7.15 | 495.00 | 69.21× | 0 / 12 |
| TestMinValidation/invalid/Check | 5.30 | 419.50 | 79.14× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 6.30 | 105.60 | 16.77× | 0 / 1 |
| TestMinValidation/valid/Check | 5.49 | 102.50 | 18.67× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 31.48 | 1104.00 | 35.07× | 1 / 27 |
| TestNameNamespace/invalid/Check | 5.44 | 683.60 | 125.68× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.81 | 547.50 | 80.38× | 0 / 12 |
| TestNameNamespace/valid/Check | 5.37 | 502.00 | 93.48× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 7.09 | 634.80 | 89.57× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.97 | 411.50 | 82.76× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 6.04 | 353.90 | 58.57× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 5.27 | 295.70 | 56.08× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 8.30 | 442.20 | 53.27× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 5.63 | 242.10 | 42.96× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.91 | 125.50 | 21.23× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 5.00 | 125.20 | 25.04× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 11.08 | 553.20 | 49.93× | 0 / 14 |
| TestOmitZero/invalid/Check | 7.90 | 373.60 | 47.27× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 21.41 | 195.30 | 9.12× | 0 / 1 |
| TestOmitZero/valid/Check | 21.07 | 168.10 | 7.98× | 0 / 1 |
| TestOmitZeroWithSlices/invalid/AllIssues | 7.00 | 436.80 | 62.44× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 5.88 | 380.10 | 64.59× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 6.39 | 113.60 | 17.77× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.87 | 115.10 | 23.62× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.97 | 547.00 | 78.46× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 5.01 | 291.00 | 58.13× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.89 | 59.44 | 10.09× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.88 | 53.46 | 10.95× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.80 | 131.10 | 22.59× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.71 | 117.70 | 24.98× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.95 | 768.20 | 110.56× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.89 | 551.70 | 112.75× | 0 / 13 |
| TestRequiredPtr/invalid/AllIssues | 7.69 | 459.40 | 59.72× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.80 | 233.00 | 48.56× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 6.63 | 92.98 | 14.02× | 0 / 1 |
| TestRequiredPtr/valid/Check | 5.21 | 92.21 | 17.71× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 7.58 | 906.40 | 119.63× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 5.32 | 683.60 | 128.50× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 6.08 | 296.20 | 48.71× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.96 | 297.50 | 60.02× | 0 / 5 |
| TestRequiredWithout/invalid/AllIssues | 9.31 | 718.70 | 77.16× | 0 / 16 |
| TestRequiredWithout/invalid/Check | 6.74 | 443.00 | 65.72× | 0 / 11 |
| TestRequiredWithout/valid/AllIssues | 8.32 | 382.00 | 45.94× | 0 / 7 |
| TestRequiredWithout/valid/Check | 6.52 | 442.20 | 67.84× | 0 / 7 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 6.01 | 349.10 | 58.05× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 5.17 | 361.10 | 69.91× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 6.14 | 343.30 | 55.89× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.96 | 355.40 | 71.64× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.82 | 694.30 | 101.88× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.96 | 473.00 | 95.29× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.92 | 500.80 | 72.42× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 5.11 | 297.90 | 58.35× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.95 | 150.20 | 25.24× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.96 | 144.10 | 29.08× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 8.22 | 599.50 | 72.95× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 5.29 | 328.00 | 61.97× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 7.00 | 159.20 | 22.75× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 5.46 | 165.80 | 30.39× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 11.27 | 2561.00 | 227.24× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.80 | 1341.00 | 279.38× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.62 | 372.60 | 56.28× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 5.29 | 389.50 | 73.62× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.91 | 3925.00 | 329.55× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.85 | 1887.00 | 388.83× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 7.42 | 581.90 | 78.45× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 5.14 | 500.50 | 97.30× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.76 | 2735.00 | 280.17× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 5.48 | 1453.00 | 265.00× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.43 | 370.30 | 57.63× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.88 | 384.70 | 78.83× | 0 / 6 |
| TestTranslations/invalid/AllIssues | 8.48 | 451.30 | 53.23× | 0 / 12 |
| TestTranslations/invalid/Check | 5.79 | 254.20 | 43.89× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 7.13 | 569.70 | 79.95× | 0 / 13 |
| TestValuerInterface/invalid/Check | 4.87 | 317.00 | 65.08× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 6.01 | 237.70 | 39.55× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.91 | 232.70 | 47.39× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 7.40 | 193.30 | 26.11× | 0 / 3 |
| eq/invalid/Check | 5.12 | 176.50 | 34.44× | 0 / 3 |
| eq/valid/AllIssues | 6.16 | 63.19 | 10.26× | 0 / 0 |
| eq/valid/Check | 4.86 | 52.43 | 10.79× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.97 | 205.10 | 29.41× | 0 / 3 |
| eqfield/invalid/Check | 4.93 | 181.40 | 36.83× | 0 / 3 |
| eqfield/valid/AllIssues | 6.20 | 55.25 | 8.92× | 0 / 0 |
| eqfield/valid/Check | 5.13 | 49.02 | 9.56× | 0 / 0 |
| gt/invalid/AllIssues | 6.94 | 205.70 | 29.64× | 0 / 3 |
| gt/invalid/Check | 4.89 | 171.90 | 35.17× | 0 / 3 |
| gt/valid/AllIssues | 5.96 | 57.75 | 9.69× | 0 / 0 |
| gt/valid/Check | 5.11 | 52.80 | 10.34× | 0 / 0 |
| gte/invalid/AllIssues | 8.05 | 210.60 | 26.16× | 0 / 3 |
| gte/invalid/Check | 5.07 | 211.40 | 41.69× | 0 / 3 |
| gte/valid/AllIssues | 6.55 | 81.56 | 12.46× | 0 / 0 |
| gte/valid/Check | 5.15 | 72.89 | 14.16× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.95 | 189.60 | 27.26× | 0 / 3 |
| gtefield/invalid/Check | 4.89 | 175.40 | 35.90× | 0 / 3 |
| gtefield/valid/AllIssues | 6.36 | 54.19 | 8.53× | 0 / 0 |
| gtefield/valid/Check | 5.22 | 50.64 | 9.70× | 0 / 0 |
| gtfield/invalid/AllIssues | 7.53 | 203.70 | 27.05× | 0 / 3 |
| gtfield/invalid/Check | 4.83 | 175.40 | 36.28× | 0 / 3 |
| gtfield/valid/AllIssues | 6.10 | 53.93 | 8.84× | 0 / 0 |
| gtfield/valid/Check | 5.31 | 50.03 | 9.43× | 0 / 0 |
| len/invalid/AllIssues | 6.91 | 196.20 | 28.40× | 0 / 3 |
| len/invalid/Check | 4.81 | 171.60 | 35.69× | 0 / 3 |
| len/valid/AllIssues | 6.22 | 57.24 | 9.20× | 0 / 0 |
| len/valid/Check | 4.89 | 52.71 | 10.77× | 0 / 0 |
| lt/invalid/AllIssues | 7.04 | 207.20 | 29.45× | 0 / 3 |
| lt/invalid/Check | 4.88 | 183.90 | 37.65× | 0 / 3 |
| lt/valid/AllIssues | 5.96 | 64.67 | 10.86× | 0 / 0 |
| lt/valid/Check | 4.82 | 61.39 | 12.75× | 0 / 0 |
| lte/invalid/AllIssues | 7.15 | 214.50 | 29.99× | 0 / 3 |
| lte/invalid/Check | 4.79 | 171.10 | 35.70× | 0 / 3 |
| lte/valid/AllIssues | 5.98 | 64.55 | 10.80× | 0 / 0 |
| lte/valid/Check | 4.90 | 60.94 | 12.44× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.80 | 204.90 | 30.12× | 0 / 3 |
| ltefield/invalid/Check | 4.83 | 171.80 | 35.57× | 0 / 3 |
| ltefield/valid/AllIssues | 5.93 | 52.56 | 8.87× | 0 / 0 |
| ltefield/valid/Check | 4.89 | 47.61 | 9.73× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.89 | 188.70 | 27.39× | 0 / 3 |
| ltfield/invalid/Check | 4.72 | 169.00 | 35.81× | 0 / 3 |
| ltfield/valid/AllIssues | 6.06 | 53.98 | 8.91× | 0 / 0 |
| ltfield/valid/Check | 4.88 | 49.29 | 10.10× | 0 / 0 |
| max/invalid/AllIssues | 6.94 | 223.60 | 32.24× | 0 / 3 |
| max/invalid/Check | 4.79 | 180.60 | 37.73× | 0 / 3 |
| max/valid/AllIssues | 5.94 | 65.82 | 11.09× | 0 / 0 |
| max/valid/Check | 4.75 | 61.91 | 13.02× | 0 / 0 |
| min/invalid/AllIssues | 6.93 | 203.70 | 29.39× | 0 / 3 |
| min/invalid/Check | 4.76 | 192.00 | 40.33× | 0 / 3 |
| min/valid/AllIssues | 6.68 | 69.52 | 10.41× | 0 / 0 |
| min/valid/Check | 4.93 | 64.67 | 13.12× | 0 / 0 |
| ne/invalid/AllIssues | 6.84 | 199.00 | 29.10× | 0 / 3 |
| ne/invalid/Check | 4.83 | 175.90 | 36.45× | 0 / 3 |
| ne/valid/AllIssues | 5.85 | 56.10 | 9.58× | 0 / 0 |
| ne/valid/Check | 4.97 | 51.62 | 10.38× | 0 / 0 |
| nefield/invalid/AllIssues | 6.71 | 193.80 | 28.88× | 0 / 3 |
| nefield/invalid/Check | 4.84 | 165.00 | 34.06× | 0 / 3 |
| nefield/valid/AllIssues | 5.85 | 54.07 | 9.24× | 0 / 0 |
| nefield/valid/Check | 4.74 | 48.39 | 10.22× | 0 / 0 |
| omitempty/valid/AllIssues | 5.83 | 45.99 | 7.89× | 0 / 0 |
| omitempty/valid/Check | 4.78 | 41.44 | 8.67× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.92 | 542.40 | 78.42× | 0 / 12 |
| excluded_if/invalid/Check | 4.93 | 398.60 | 80.92× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.94 | 251.80 | 42.40× | 0 / 3 |
| excluded_if/valid/Check | 4.94 | 256.00 | 51.79× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.85 | 521.50 | 76.14× | 0 / 12 |
| excluded_unless/invalid/Check | 4.83 | 383.50 | 79.48× | 0 / 9 |
| excluded_unless/valid/AllIssues | 6.03 | 229.00 | 37.98× | 0 / 3 |
| excluded_unless/valid/Check | 4.91 | 228.40 | 46.56× | 0 / 3 |
| excluded_with/invalid/AllIssues | 7.08 | 540.30 | 76.32× | 0 / 12 |
| excluded_with/invalid/Check | 4.86 | 436.00 | 89.66× | 0 / 9 |
| excluded_with/valid/AllIssues | 6.07 | 246.60 | 40.61× | 0 / 3 |
| excluded_with/valid/Check | 4.83 | 244.90 | 50.72× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 7.07 | 653.80 | 92.42× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.94 | 505.50 | 102.31× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.83 | 283.40 | 48.59× | 0 / 4 |
| excluded_with_all/valid/Check | 4.72 | 297.70 | 63.02× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.76 | 487.70 | 72.10× | 0 / 12 |
| excluded_without/invalid/Check | 4.68 | 377.10 | 80.51× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.82 | 248.10 | 42.62× | 0 / 3 |
| excluded_without/valid/Check | 4.74 | 242.70 | 51.26× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.81 | 597.50 | 87.79× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.73 | 475.30 | 100.57× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.86 | 259.60 | 44.34× | 0 / 3 |
| excluded_without_all/valid/Check | 4.73 | 261.70 | 55.36× | 0 / 3 |
| required_if/invalid/AllIssues | 6.91 | 533.00 | 77.12× | 0 / 12 |
| required_if/invalid/Check | 5.00 | 442.60 | 88.54× | 0 / 9 |
| required_if/valid/AllIssues | 5.85 | 218.10 | 37.30× | 0 / 2 |
| required_if/valid/Check | 4.75 | 215.50 | 45.42× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.83 | 496.10 | 72.62× | 0 / 12 |
| required_unless/invalid/Check | 4.79 | 383.60 | 80.00× | 0 / 9 |
| required_unless/valid/AllIssues | 5.94 | 217.20 | 36.55× | 0 / 3 |
| required_unless/valid/Check | 4.80 | 215.80 | 44.92× | 0 / 3 |
| required_with/invalid/AllIssues | 6.80 | 510.40 | 75.08× | 0 / 12 |
| required_with/invalid/Check | 4.78 | 379.90 | 79.51× | 0 / 9 |
| required_with/valid/AllIssues | 5.90 | 227.50 | 38.56× | 0 / 3 |
| required_with/valid/Check | 4.74 | 226.00 | 47.71× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.78 | 674.40 | 99.54× | 0 / 15 |
| required_with_all/invalid/Check | 4.88 | 557.40 | 114.15× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.90 | 263.30 | 44.62× | 0 / 3 |
| required_with_all/valid/Check | 4.75 | 260.00 | 54.74× | 0 / 3 |
| required_without/invalid/AllIssues | 7.01 | 500.10 | 71.38× | 0 / 11 |
| required_without/invalid/Check | 5.02 | 371.80 | 74.06× | 0 / 8 |
| required_without/valid/AllIssues | 6.14 | 239.80 | 39.07× | 0 / 3 |
| required_without/valid/Check | 5.05 | 233.40 | 46.22× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.60 | 454.20 | 68.79× | 0 / 12 |
| required_without_all/invalid/Check | 4.68 | 336.60 | 71.89× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.88 | 208.20 | 35.41× | 0 / 4 |
| required_without_all/valid/Check | 4.76 | 202.80 | 42.60× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.77 | 487.50 | 72.00× | 0 / 11 |
| skip_unless/invalid/Check | 4.86 | 359.60 | 73.93× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.88 | 214.30 | 36.42× | 0 / 2 |
| skip_unless/valid/Check | 4.80 | 202.50 | 42.22× | 0 / 2 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration and conditional absolute timings are in the separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.48× / — | 3.00× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.02× / 42.52× | 16.56× / 33.68× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.23× / 39.58× | 19.01× / 30.74× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.98× / 12.87× | 6.82× / 13.58× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.60× / 16.01× | 4.66× / 16.61× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 18.53× / 38.89× | 20.41× / 31.56× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.16× / 5.44× | 6.41× / 5.81× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.88× / 23.95× | 5.75× / 23.05× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.70× / 7.15× | 3.54× / 7.59× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 8.05× / 41.42× | 7.96× / 32.02× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 2 / 25 | 0 | 55.22× / 76.68× | 39.65× / 18.69× | Slices, including nested structs and scalar pointers. No map keys or arrays. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.02× / 1.62× | 4.11× / 1.68× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.14× / 30.30× | 7.62× / 25.98× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.17× / 30.87× | 7.54× / 24.76× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.64× / 32.80× | 8.47× / 26.09× | Supported scalar equality; length for slices. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqfield | eqfield | Supported subset | 11 / 12 | 0 | 10.21× / — | 8.99× / — | Same-type scalar siblings, including scalar pointers. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 51.79× / 80.92× | 42.40× / 78.42× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 46.56× / 79.48× | 37.98× / 76.14× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 20 / 4 | 0 | 50.72× / 89.66× | 40.61× / 76.32× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 20 / 4 | 0 | 63.02× / 102.31× | 48.59× / 92.42× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 18 / 4 | 0 | 51.26× / 80.51× | 42.62× / 72.10× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 18 / 4 | 0 | 55.36× / 100.57× | 44.34× / 87.79× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 5.69× / 22.89× | 5.96× / 22.83× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.23× / 16.17× | 2.43× / 14.70× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 24 / 72 | 0 | 8.65× / 239.33× | 8.33× / 15.17× | Numeric or rune/slice length comparison. |
| gtcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gte | gte | Supported subset | 20 / 16 | 1 | 12.36× / 46.76× | 10.74× / 32.33× | Numeric or rune/slice length comparison. |
| gtecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gtefield | gtefield | Supported subset | 13 / 17 | 0 | 10.58× / 34.04× | 9.10× / 27.16× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| gtfield | gtfield | Supported subset | 13 / 18 | 0 | 10.42× / 33.26× | 9.09× / 27.99× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.87× / 44.50× | 18.77× / 41.90× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.78× / 3.30× | 3.78× / 2.99× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.34× / 17.33× | 3.59× / 18.66× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.81× / 6.83× | 1.92× / 7.02× | IPv6 without zones or mapped IPv4 addresses. |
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
| keys | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| latitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| len | len | Supported subset | 30 / 22 | 1 | 9.39× / 36.32× | 8.74× / 22.27× | Numeric equality or rune/slice length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 7.52× / 30.11× | 6.03× / 26.70× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 13 / 12 | 0 | 9.00× / 32.09× | 7.51× / 24.30× | Numeric or rune/slice length comparison. |
| ltcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lte | lte | Supported subset | 20 / 14 | 1 | 12.41× / 34.71× | 11.87× / 26.73× | Numeric or rune/slice length comparison. |
| ltecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ltefield | ltefield | Supported subset | 13 / 17 | 0 | 9.81× / 35.63× | 9.65× / 28.30× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| ltfield | ltfield | Supported subset | 13 / 16 | 0 | 10.72× / 35.40× | 9.21× / 28.46× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.90× / 32.00× | 8.60× / 27.13× | Numeric, exact duration, or rune/slice length bounds. No time.Time, maps or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 110 / 16 | 11 | 4.34× / 28.09× | 4.47× / 23.57× | Numeric, exact duration, or rune/slice length bounds. No time.Time, maps or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.95× / 35.83× | 8.68× / 28.00× | Supported scalar inequality; length for slices. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nefield | nefield | Supported subset | 11 / 10 | 0 | 11.03× / — | 9.42× / — | Same-type scalar siblings, including scalar pointers. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.15× / 40.14× | 12.93× / 33.00× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.40× / 33.93× | 14.43× / 29.44× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 128 / 36 | 0 | 7.04× / 44.24× | 7.12× / 34.91× | Zero scalars or nil slices/pointers skip later checks. Non-nil scalar pointers and empty non-nil slices stay present. No value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.46× / — | 4.65× / — | Nil slices/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 12 / 4 | 0 | 6.37× / 38.95× | 6.43× / 29.33× | Zero scalars, nil/zero scalar pointers and empty slices skip later checks. No value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 10.83× / 46.39× | 9.77× / 24.47× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 15.35× / 54.48× | 15.49× / 34.66× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 165 / 168 | 2 | 11.65× / 39.87× | 11.27× / 28.98× | Supported scalars, slices, scalar pointers and struct pointers. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 12 / 42 | 0 | 45.42× / 88.54× | 37.30× / 77.12× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 18 / 8 | 0 | 44.92× / 80.00× | 36.55× / 72.62× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| required_with | required_with | Supported subset | 10 / 6 | 0 | 47.71× / 79.51× | 38.56× / 75.08× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 11 / 4 | 0 | 54.74× / 114.15× | 44.62× / 99.54× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| required_without | required_without | Supported subset | 23 / 6 | 0 | 46.22× / 74.06× | 39.07× / 71.38× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 6 / 11 | 0 | 42.60× / 71.89× | 35.41× / 68.79× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 14 / 8 | 0 | 42.22× / 73.93× | 36.42× / 72.00× | Conditional presence on supported scalars, pointers, slices or ordinary structs. Typed sibling/dot paths; non-nil empty slices count as present. No maps, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 7.57× / 34.75× | 8.70× / 25.83× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 6.02× / 43.06× | 6.63× / 28.18× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 4 / 65 | 0 | 19.88× / 37.45× | 18.17× / 32.15× | Slices of string, int, int64, time.Duration or bool. No maps, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 7.32× / 30.35× | 6.89× / 27.60× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 11.60× / 20.36× | 9.76× / 23.20× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 10.33× / 25.58× | 9.83× / 22.41× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| TestOmitNilAndRequired:15764:run-2 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |
| TestOmitNilAndRequired:15772:run-8 | Velo reports every failed rule after omitnil; go-playground stops at required. | Both reject; issue lists differ |

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **97.04%** of runtime statements. The union with the new upstream and core tests covers **97.04%** (0 additional statements out of 575). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in this corpus. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| email | 159.10 | 4.11× | 3 | False |
| http_url | 129.40 | 3.78× | 0 | False |
| alphaunicode | 44.06 | 4.66× | 0 | True |
| ipv6 | 41.32 | 1.92× | 0 | False |
| alphanumunicode | 31.79 | 6.82× | 0 | False |
| excludesall | 25.71 | 2.43× | 0 | False |
| uuid4 | 24.85 | 9.76× | 0 | False |
| uuid4_rfc4122 | 24.41 | 9.83× | 0 | False |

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
  --current-label 'Conditional rules' \
  --date 2026-10-11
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
| TestCrossStructLteFieldValidation | 0 | 0 | 0 | 0 | 38 |
| TestCrossStructLtFieldValidation | 0 | 0 | 0 | 0 | 31 |
| TestCrossStructGteFieldValidation | 0 | 0 | 0 | 0 | 38 |
| TestCrossStructGtFieldValidation | 0 | 0 | 0 | 0 | 31 |
| TestCrossStructNeFieldValidation | 0 | 0 | 0 | 0 | 30 |
| TestCrossStructEqFieldValidation | 0 | 0 | 0 | 0 | 30 |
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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 4 | 0 | 0 | 0 | 13 |
| TestDatePtrValidationIssueValidation | 0 | 0 | 0 | 0 | 1 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 2 | 4 | 6 | 24 |
| TestMapDiveValidation | 0 | 0 | 0 | 0 | 24 |
| TestArrayDiveValidation | 2 | 7 | 7 | 18 | 21 |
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
| TestIsNeFieldValidation | 7 | 4 | 3 | 1 | 16 |
| TestIsNeValidation | 9 | 4 | 4 | 2 | 2 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 7 | 4 | 3 | 1 | 17 |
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
| TestGtField | 5 | 8 | 7 | 9 | 51 |
| TestLtField | 5 | 8 | 7 | 9 | 48 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 5 | 8 | 7 | 9 | 49 |
| TestGteField | 5 | 8 | 7 | 9 | 49 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 0 | 0 | 0 | 0 | 3 |
| TestIsGt | 5 | 4 | 4 | 2 | 10 |
| TestIsGte | 5 | 4 | 4 | 2 | 10 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 5 | 4 | 4 | 2 | 10 |
| TestIsLte | 5 | 4 | 4 | 2 | 10 |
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
| TestMapStructNamespace | 0 | 0 | 0 | 0 | 4 |
| TestFieldLevelName | 0 | 0 | 0 | 0 | 1 |
| TestValidateStructRegisterCtx | 0 | 0 | 0 | 0 | 1 |
| TestHostnameRFC952Validation | 0 | 0 | 0 | 0 | 26 |
| TestHostnameRFC1123Validation | 0 | 0 | 0 | 0 | 31 |
| TestHostnameRFC1123AliasValidation | 0 | 0 | 0 | 0 | 19 |
| TestFQDNValidation | 0 | 0 | 0 | 0 | 25 |
| TestIsDefault | 0 | 0 | 0 | 0 | 13 |
| TestUniqueValidation | 4 | 0 | 0 | 0 | 49 |
| TestUniqueValidationStructSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationStructPtrSlice | 0 | 0 | 0 | 0 | 4 |
| TestUniqueValidationNilPtrSlice | 0 | 0 | 0 | 0 | 16 |
| TestHTMLValidation | 0 | 0 | 0 | 0 | 9 |
| TestHTMLEncodedValidation | 0 | 0 | 0 | 0 | 16 |
| TestURLEncodedValidation | 0 | 0 | 0 | 0 | 11 |
| TestKeys | 0 | 0 | 0 | 0 | 39 |
| TestKeysCustomValidation | 0 | 0 | 0 | 0 | 1 |
| TestKeyOrs | 0 | 0 | 0 | 0 | 12 |
| TestStructLevelValidationsPointerPassing | 0 | 0 | 0 | 0 | 1 |
| TestDirValidation | 0 | 0 | 0 | 0 | 7 |
| TestDirPathValidation | 0 | 0 | 0 | 0 | 6 |
| TestStartsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestStartsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestEndsNotWithValidation | 2 | 2 | 2 | 0 | 0 |
| TestRequiredIf | 0 | 0 | 15 | 0 | 11 |
| TestRequiredIfDuplicateParams | 0 | 1 | 1 | 0 | 2 |
| TestRequiredUnless | 0 | 4 | 24 | 0 | 11 |
| TestSkipUnless | 0 | 1 | 20 | 0 | 11 |
| TestRequiredWith | 0 | 0 | 14 | 0 | 8 |
| TestExcludedWith | 0 | 0 | 26 | 0 | 7 |
| TestExcludedWithout | 0 | 0 | 24 | 0 | 7 |
| TestExcludedWithAll | 0 | 0 | 26 | 0 | 7 |
| TestExcludedWithoutAll | 0 | 0 | 24 | 0 | 7 |
| TestRequiredWithAll | 0 | 0 | 15 | 0 | 6 |
| TestRequiredWithout | 0 | 3 | 14 | 8 | 8 |
| TestRequiredWithoutAll | 0 | 0 | 4 | 0 | 13 |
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
| TestTimeRequired | 0 | 0 | 0 | 0 | 2 |
| TestOmitNilAndRequired | 0 | 0 | 20 | 40 | 6 |
| TestOmitZero | 0 | 8 | 16 | 16 | 0 |
| TestEINStringValidation | 0 | 0 | 0 | 0 | 7 |
| TestPrivateFieldsStruct | 0 | 0 | 0 | 0 | 12 |
| TestValidateFn | 0 | 0 | 0 | 0 | 22 |
| TestMapStructBasicValidation | 0 | 0 | 0 | 0 | 2 |
| TestMapStructPointerValidation | 0 | 0 | 0 | 0 | 2 |
| TestMapStructWithKeyValidationOnly | 0 | 0 | 0 | 0 | 2 |
| TestMapStructWithKeyAndValueValidation | 0 | 0 | 0 | 0 | 2 |
| TestMapPointerStructWithNilValue | 0 | 0 | 0 | 0 | 2 |
| TestThreeLevelNestedStructs | 0 | 0 | 0 | 0 | 4 |
| TestMapStructFallbackWithKeysOnly | 0 | 0 | 0 | 0 | 6 |
| TestMapPointerStructFallback | 0 | 0 | 0 | 0 | 6 |
| TestMapNonStructValueSkipsFallback | 0 | 0 | 0 | 0 | 4 |
| TestMapSliceValueNoFallback | 0 | 0 | 0 | 0 | 4 |
| TestMapEmptyStructValueNoError | 0 | 0 | 0 | 0 | 4 |
| TestMapNestedEmptyStructs | 0 | 0 | 0 | 0 | 4 |
| TestMapEmptyValueMap | 0 | 0 | 0 | 0 | 2 |
| TestMapEmptyPointerStructValueNoError | 0 | 0 | 0 | 0 | 4 |
| TestOmitZeroWithSlices | 0 | 8 | 8 | 8 | 0 |
| TestOmitZeroWithMaps | 0 | 0 | 0 | 0 | 24 |
| TestRequiredIfWithNilBytesSlice | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithMaps | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithArrays | 0 | 0 | 0 | 0 | 15 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are available in benchmarks/validator/upstream/inventory.json. The pinned source and license are in benchmarks/validator/testdata/upstream.
