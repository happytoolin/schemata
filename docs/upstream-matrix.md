# Upstream validator support and speed matrix

Recorded 2026-10-12. Upstream: go-playground/validator v10.30.5.

The adapter runs **1532 cases across 63 upstream tag names** from 114 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 325 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 273 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 665 | 1052 | Captured field value and full field tag; peer field API or a typed conditional projection. |
| Individual rules | 269 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.
The 250 conditional projections retain typed sibling values. Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. The JSON report marks these entries with context=true; they remain derived cases.

The 220 map cases keep declared key/value types, nil state and entries. Maps use a separate timing group, including conditional projections that contain maps. Complete structs stay in the struct table.

**1510 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 4 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

## Feature progress

Added counts compare stable case IDs with the previous saved report. Original calls are Var/VarWithValue or complete Struct calls. Field/rule projections stay separate.

| Stage | Runnable | Var / struct / field / rule | Added | Added original calls | Added complete structs |
|---|---:|---|---:|---:|---:|
| Expanded capture baseline | 680 | 242 / 78 / 177 / 183 | 0 | 0 | 0 |
| Duration support | 882 | 292 / 130 / 229 / 231 | 202 | 102 | 52 |
| Omission controls | 1080 | 302 / 177 / 370 / 231 | 198 | 57 | 47 |
| Conditional rules | 1312 | 302 / 215 / 560 / 235 | 232 | 38 | 38 |
| Map support | 1532 | 325 / 273 / 665 / 269 | 220 | 81 | 58 |

### Map rule gains

These counts compare this report with the last saved milestone. Complete structs appear in the progress totals above. They can contain several rules. Derived entries keep the complete projected tag, and the table groups them by its first rule.

| Rule | Added variable calls | Added field groups | Added isolated rules |
|---|---:|---:|---:|
| gt | 1 | 15 | 19 |
| dive | 0 | 24 | 0 |
| required_if | 0 | 16 | 0 |
| unique | 15 | 0 | 0 |
| min | 0 | 0 | 8 |
| required_without_all | 0 | 7 | 0 |
| len | 2 | 0 | 4 |
| required | 2 | 2 | 2 |
| required_without | 0 | 6 | 0 |
| omitempty | 0 | 4 | 0 |
| omitzero | 0 | 4 | 0 |
| required_unless | 0 | 4 | 0 |
| required_with | 0 | 4 | 0 |
| skip_unless | 0 | 4 | 0 |
| excluded_with | 0 | 3 | 0 |
| excluded_with_all | 0 | 3 | 0 |
| excluded_without | 0 | 3 | 0 |
| excluded_without_all | 0 | 3 | 0 |
| required_with_all | 0 | 3 | 0 |
| gte | 1 | 0 | 1 |
| lt | 1 | 0 | 0 |
| lte | 1 | 0 | 0 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| time.Time | 204 | 86 | 56 | 118 | 20 |
| Unsigned integers | 181 | 90 | 32 | 91 | 32 |
| btc_addr | 79 | 79 | 0 | 0 | 1 |
| origin | 75 | 75 | 0 | 0 | 1 |
| bcp47_strict_language_tag | 65 | 65 | 0 | 0 | 1 |
| Dynamic values and map uniqueness | 52 | 28 | 15 | 24 | 15 |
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

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection is confined to the test-only recorder and peer adapter. Velo uses generated typed models.

Velo reports map issues in ascending key order, with key checks before value checks. The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. It retains declared field order and the order of issues within an entry. The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion remain inside AllIssues timing. Velo Check uses unsorted iteration because it returns only acceptance.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Conditional field/rule projections use Struct on the same typed sibling context in both engines. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Conditional projections also have a separate timing table. Map cases have a separate table; its conditional cases retain their sibling context. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON matrix records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 20.89 | 541.10 | 25.90× | 1 / 19 |
| dive/valid | 2.81 | 341.50 | 121.49× | 0 / 11 |
| empty | 1.90 | 33.41 | 17.61× | 0 / 0 |
| integer_bounds/high | 2.33 | 267.50 | 114.71× | 0 / 8 |
| integer_bounds/low | 2.37 | 241.00 | 101.64× | 0 / 8 |
| integer_bounds/valid | 1.88 | 103.60 | 55.08× | 0 / 1 |
| length/invalid | 3.80 | 265.90 | 70.01× | 0 / 8 |
| length/valid | 5.21 | 85.41 | 16.40× | 0 / 1 |
| multiple_rules/valid | 4.35 | 142.30 | 32.74× | 0 / 1 |
| nested/invalid | 3.82 | 706.20 | 185.01× | 0 / 21 |
| nested/nil | 2.40 | 202.20 | 84.36× | 0 / 6 |
| nested/valid | 2.35 | 316.00 | 134.30× | 0 / 8 |
| required_pointers/nil | 3.57 | 519.00 | 145.42× | 0 / 16 |
| required_pointers/zero | 2.05 | 204.10 | 99.51× | 0 / 6 |
| required_slice/nil | 2.44 | 253.80 | 104.06× | 0 / 8 |
| required_slice/valid | 1.90 | 83.08 | 43.73× | 0 / 1 |
| required_values/invalid | 3.62 | 643.10 | 177.41× | 0 / 22 |
| required_values/valid | 2.03 | 156.50 | 76.94× | 0 / 3 |
| siblings/invalid | 2.43 | 328.60 | 135.34× | 0 / 11 |
| siblings/valid | 1.87 | 165.40 | 88.50× | 0 / 4 |
| slice_bounds/empty | 2.33 | 263.50 | 113.19× | 0 / 8 |
| slice_bounds/long | 2.30 | 284.50 | 123.53× | 0 / 8 |
| slice_bounds/valid | 1.89 | 108.30 | 57.36× | 0 / 1 |
| string_bounds/empty | 3.54 | 255.40 | 72.07× | 0 / 8 |
| string_bounds/long | 6.59 | 287.30 | 43.56× | 0 / 8 |
| string_bounds/valid | 4.83 | 105.10 | 21.74× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.52 | 440.00 | 67.45× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.55 | 278.60 | 61.27× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.19 | 139.20 | 26.82× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.42 | 136.10 | 30.81× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 119.80 | 2692.00 | 22.47× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 4.91 | 1689.00 | 343.78× | 0 / 49 |
| TestArrayStructNamespace/invalid/AllIssues | 26.33 | 840.70 | 31.93× | 1 / 24 |
| TestArrayStructNamespace/invalid/Check | 4.61 | 550.10 | 119.35× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.53 | 357.70 | 54.77× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.49 | 207.20 | 46.20× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.52 | 68.15 | 12.35× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.53 | 63.20 | 13.97× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.61 | 379.20 | 49.80× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.59 | 226.00 | 40.46× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 6.85 | 96.73 | 14.12× | 0 / 1 |
| TestChangeTag/valid/Check | 5.71 | 92.92 | 16.26× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.42 | 450.00 | 17.70× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 25.00 | 291.60 | 11.66× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.90 | 155.40 | 9.77× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.32 | 148.40 | 10.36× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 8.01 | 435.90 | 54.40× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.49 | 278.60 | 42.91× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.54 | 139.80 | 18.55× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.63 | 134.10 | 20.22× | 0 / 3 |
| TestCustomFieldName/invalid/AllIssues | 8.14 | 1307.00 | 160.64× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.62 | 725.80 | 157.20× | 0 / 24 |
| TestDurationType/valid/AllIssues | 5.84 | 109.20 | 18.71× | 0 / 1 |
| TestDurationType/valid/Check | 4.64 | 100.90 | 21.73× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.64 | 442.80 | 66.70× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.90 | 271.50 | 55.42× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.71 | 140.10 | 24.56× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.72 | 135.50 | 28.73× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.49 | 435.30 | 67.06× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.70 | 271.10 | 57.72× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.70 | 140.10 | 24.57× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.80 | 136.60 | 28.43× | 0 / 3 |
| TestExcludedIf/invalid/AllIssues | 6.60 | 686.70 | 103.98× | 0 / 16 |
| TestExcludedIf/invalid/Check | 4.83 | 484.90 | 100.31× | 0 / 11 |
| TestExcludedIf/valid/AllIssues | 5.82 | 309.30 | 53.17× | 0 / 5 |
| TestExcludedIf/valid/Check | 4.86 | 307.90 | 63.34× | 0 / 5 |
| TestExcludedUnless/invalid/AllIssues | 6.68 | 615.90 | 92.20× | 0 / 15 |
| TestExcludedUnless/invalid/Check | 4.71 | 416.60 | 88.43× | 0 / 10 |
| TestExcludedUnless/valid/AllIssues | 5.84 | 264.40 | 45.26× | 0 / 4 |
| TestExcludedUnless/valid/Check | 4.70 | 260.10 | 55.29× | 0 / 4 |
| TestExcludedWith/invalid/AllIssues | 10.32 | 3170.00 | 307.17× | 0 / 64 |
| TestExcludedWith/invalid/Check | 4.59 | 2949.00 | 642.20× | 0 / 63 |
| TestExcludedWith/valid/AllIssues | 6.26 | 1953.00 | 312.18× | 0 / 30 |
| TestExcludedWith/valid/Check | 4.74 | 1938.00 | 409.21× | 0 / 30 |
| TestExcludedWithAll/invalid/AllIssues | 10.52 | 4129.00 | 392.49× | 0 / 76 |
| TestExcludedWithAll/invalid/Check | 4.50 | 3854.00 | 856.06× | 0 / 75 |
| TestExcludedWithAll/valid/AllIssues | 6.25 | 1986.00 | 317.96× | 0 / 30 |
| TestExcludedWithAll/valid/Check | 4.75 | 2005.00 | 421.75× | 0 / 30 |
| TestExcludedWithout/invalid/AllIssues | 10.74 | 3333.00 | 310.34× | 0 / 67 |
| TestExcludedWithout/invalid/Check | 4.61 | 3036.00 | 658.71× | 0 / 66 |
| TestExcludedWithout/valid/AllIssues | 6.24 | 1763.00 | 282.67× | 0 / 29 |
| TestExcludedWithout/valid/Check | 4.67 | 1761.00 | 377.49× | 0 / 29 |
| TestExcludedWithoutAll/invalid/AllIssues | 11.44 | 4233.00 | 370.02× | 0 / 79 |
| TestExcludedWithoutAll/invalid/Check | 4.50 | 3957.00 | 878.55× | 0 / 78 |
| TestExcludedWithoutAll/valid/AllIssues | 6.26 | 1931.00 | 308.57× | 0 / 32 |
| TestExcludedWithoutAll/valid/Check | 4.64 | 1941.00 | 418.59× | 0 / 32 |
| TestExcludesAllValidation/invalid/AllIssues | 17.09 | 489.70 | 28.65× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.31 | 294.90 | 20.61× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 25.03 | 158.40 | 6.33× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.67 | 155.30 | 6.30× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 8.20 | 479.80 | 58.53× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.62 | 280.00 | 42.29× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.50 | 140.60 | 18.74× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.65 | 136.30 | 20.49× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.36 | 402.60 | 63.32× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.53 | 179.80 | 39.67× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.55 | 90.11 | 16.22× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.59 | 77.24 | 16.82× | 0 / 2 |
| TestGtField/invalid/AllIssues | 6.92 | 519.40 | 75.05× | 0 / 15 |
| TestGtField/invalid/Check | 4.69 | 325.20 | 69.29× | 0 / 10 |
| TestGtField/valid/AllIssues | 6.03 | 188.90 | 31.32× | 0 / 3 |
| TestGtField/valid/Check | 4.73 | 183.70 | 38.85× | 0 / 3 |
| TestGteField/invalid/AllIssues | 6.99 | 518.00 | 74.15× | 0 / 15 |
| TestGteField/invalid/Check | 4.69 | 335.70 | 71.62× | 0 / 10 |
| TestGteField/valid/AllIssues | 5.92 | 182.70 | 30.86× | 0 / 3 |
| TestGteField/valid/Check | 4.65 | 176.10 | 37.85× | 0 / 3 |
| TestInterfaceErrValidation/invalid/AllIssues | 195.20 | 4114.00 | 21.08× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.78 | 2429.00 | 507.95× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.21 | 136.10 | 26.12× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.48 | 130.30 | 29.07× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.75 | 512.00 | 75.90× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 4.65 | 311.80 | 67.01× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.89 | 148.20 | 25.15× | 0 / 3 |
| TestIsEqFieldValidation/valid/Check | 4.66 | 142.60 | 30.58× | 0 / 3 |
| TestIsEqValidation/invalid/AllIssues | 6.70 | 443.90 | 66.26× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.62 | 226.60 | 49.04× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.85 | 88.50 | 15.13× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.65 | 83.03 | 17.84× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 6.74 | 443.90 | 65.83× | 0 / 12 |
| TestIsGt/invalid/Check | 4.65 | 235.30 | 50.61× | 0 / 7 |
| TestIsGt/valid/AllIssues | 5.83 | 88.50 | 15.17× | 0 / 1 |
| TestIsGt/valid/Check | 4.66 | 84.29 | 18.09× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 6.46 | 437.80 | 67.72× | 0 / 12 |
| TestIsGte/invalid/Check | 4.57 | 226.90 | 49.66× | 0 / 7 |
| TestIsGte/valid/AllIssues | 5.71 | 95.29 | 16.68× | 0 / 1 |
| TestIsGte/valid/Check | 4.58 | 91.28 | 19.91× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 6.65 | 456.20 | 68.59× | 0 / 12 |
| TestIsLt/invalid/Check | 4.69 | 235.00 | 50.12× | 0 / 7 |
| TestIsLt/valid/AllIssues | 5.76 | 93.42 | 16.22× | 0 / 1 |
| TestIsLt/valid/Check | 4.81 | 91.40 | 19.02× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 6.53 | 456.40 | 69.95× | 0 / 12 |
| TestIsLte/invalid/Check | 4.52 | 238.80 | 52.82× | 0 / 7 |
| TestIsLte/valid/AllIssues | 5.72 | 103.50 | 18.09× | 0 / 1 |
| TestIsLte/valid/Check | 4.58 | 96.24 | 20.99× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 6.60 | 504.30 | 76.42× | 0 / 15 |
| TestIsNeFieldValidation/invalid/Check | 4.55 | 296.50 | 65.16× | 0 / 10 |
| TestIsNeFieldValidation/valid/AllIssues | 5.74 | 152.40 | 26.54× | 0 / 3 |
| TestIsNeFieldValidation/valid/Check | 4.58 | 150.60 | 32.87× | 0 / 3 |
| TestIsNeValidation/invalid/AllIssues | 6.53 | 443.50 | 67.88× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.58 | 225.90 | 49.32× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.58 | 95.05 | 17.02× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.55 | 93.46 | 20.53× | 0 / 1 |
| TestKeys/invalid/AllIssues | 346.70 | 1617.00 | 4.66× | 14 / 38 |
| TestKeys/invalid/Check | 21.70 | 1474.00 | 67.93× | 0 / 37 |
| TestKeys/valid/AllIssues | 268.30 | 949.90 | 3.54× | 12 / 22 |
| TestKeys/valid/Check | 86.16 | 946.10 | 10.98× | 0 / 22 |
| TestLenValidation/invalid/AllIssues | 6.69 | 442.50 | 66.14× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.59 | 226.90 | 49.39× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.80 | 90.40 | 15.58× | 0 / 1 |
| TestLenValidation/valid/Check | 4.58 | 83.29 | 18.17× | 0 / 1 |
| TestLookup/valid/AllIssues | 5.56 | 338.00 | 60.77× | 0 / 8 |
| TestLookup/valid/Check | 4.60 | 348.50 | 75.79× | 0 / 8 |
| TestLtField/invalid/AllIssues | 6.83 | 504.40 | 73.84× | 0 / 15 |
| TestLtField/invalid/Check | 4.66 | 329.00 | 70.62× | 0 / 10 |
| TestLtField/valid/AllIssues | 6.00 | 185.40 | 30.93× | 0 / 3 |
| TestLtField/valid/Check | 4.66 | 180.60 | 38.80× | 0 / 3 |
| TestLteField/invalid/AllIssues | 6.98 | 519.60 | 74.48× | 0 / 15 |
| TestLteField/invalid/Check | 4.75 | 331.30 | 69.81× | 0 / 10 |
| TestLteField/valid/AllIssues | 5.94 | 180.80 | 30.45× | 0 / 3 |
| TestLteField/valid/Check | 4.63 | 173.50 | 37.46× | 0 / 3 |
| TestMapDiveValidation/invalid/AllIssues | 172.90 | 914.60 | 5.29× | 6 / 20 |
| TestMapDiveValidation/invalid/Check | 38.84 | 860.00 | 22.14× | 0 / 19 |
| TestMapDiveValidation/valid/AllIssues | 146.80 | 882.40 | 6.01× | 6 / 19 |
| TestMapDiveValidation/valid/Check | 41.80 | 865.20 | 20.70× | 0 / 19 |
| TestMapEmptyPointerStructValueNoError/valid/AllIssues | 102.60 | 312.10 | 3.04× | 4 / 6 |
| TestMapEmptyPointerStructValueNoError/valid/Check | 37.11 | 313.40 | 8.45× | 0 / 6 |
| TestMapEmptyStructValueNoError/invalid/AllIssues | 131.60 | 499.40 | 3.79× | 5 / 12 |
| TestMapEmptyStructValueNoError/invalid/Check | 29.92 | 448.90 | 15.00× | 0 / 11 |
| TestMapEmptyStructValueNoError/valid/AllIssues | 102.00 | 323.10 | 3.17× | 4 / 6 |
| TestMapEmptyStructValueNoError/valid/Check | 37.20 | 312.50 | 8.40× | 0 / 6 |
| TestMapEmptyValueMap/valid/AllIssues | 44.61 | 93.81 | 2.10× | 3 / 1 |
| TestMapEmptyValueMap/valid/Check | 7.98 | 88.71 | 11.12× | 0 / 1 |
| TestMapNestedEmptyStructs/invalid/AllIssues | 220.30 | 760.60 | 3.45× | 9 / 17 |
| TestMapNestedEmptyStructs/invalid/Check | 28.00 | 717.00 | 25.61× | 0 / 16 |
| TestMapNestedEmptyStructs/valid/AllIssues | 188.30 | 577.80 | 3.07× | 8 / 10 |
| TestMapNestedEmptyStructs/valid/Check | 66.48 | 585.70 | 8.81× | 0 / 10 |
| TestMapNonStructValueSkipsFallback/invalid/AllIssues | 107.50 | 467.90 | 4.35× | 4 / 12 |
| TestMapNonStructValueSkipsFallback/invalid/Check | 26.83 | 417.60 | 15.56× | 0 / 11 |
| TestMapNonStructValueSkipsFallback/valid/AllIssues | 94.26 | 283.20 | 3.00× | 4 / 6 |
| TestMapNonStructValueSkipsFallback/valid/Check | 30.83 | 280.00 | 9.08× | 0 / 6 |
| TestMapPointerStructFallback/invalid/AllIssues | 132.90 | 579.90 | 4.36× | 5 / 15 |
| TestMapPointerStructFallback/invalid/Check | 32.11 | 518.10 | 16.14× | 0 / 14 |
| TestMapPointerStructFallback/valid/AllIssues | 100.50 | 349.60 | 3.48× | 4 / 7 |
| TestMapPointerStructFallback/valid/Check | 36.83 | 335.50 | 9.11× | 0 / 7 |
| TestMapPointerStructWithNilValue/valid/AllIssues | 100.40 | 252.20 | 2.51× | 4 / 5 |
| TestMapPointerStructWithNilValue/valid/Check | 34.17 | 249.10 | 7.29× | 0 / 5 |
| TestMapSliceValueNoFallback/invalid/AllIssues | 119.00 | 470.90 | 3.96× | 5 / 13 |
| TestMapSliceValueNoFallback/invalid/Check | 27.98 | 421.40 | 15.06× | 0 / 12 |
| TestMapSliceValueNoFallback/valid/AllIssues | 93.98 | 299.80 | 3.19× | 4 / 6 |
| TestMapSliceValueNoFallback/valid/Check | 31.40 | 288.20 | 9.18× | 0 / 6 |
| TestMapStructBasicValidation/invalid/AllIssues | 132.40 | 529.80 | 4.00× | 5 / 13 |
| TestMapStructBasicValidation/invalid/Check | 34.36 | 468.90 | 13.65× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/invalid/AllIssues | 135.20 | 559.30 | 4.14× | 5 / 13 |
| TestMapStructFallbackWithKeysOnly/invalid/Check | 33.06 | 517.60 | 15.66× | 0 / 12 |
| TestMapStructFallbackWithKeysOnly/valid/AllIssues | 102.80 | 364.70 | 3.55× | 4 / 7 |
| TestMapStructFallbackWithKeysOnly/valid/Check | 37.51 | 372.00 | 9.92× | 0 / 7 |
| TestMapStructNamespace/invalid/AllIssues | 137.70 | 827.10 | 6.01× | 6 / 18 |
| TestMapStructNamespace/invalid/Check | 32.38 | 778.30 | 24.04× | 0 / 17 |
| TestMapStructPointerValidation/invalid/AllIssues | 127.80 | 540.10 | 4.23× | 5 / 14 |
| TestMapStructPointerValidation/invalid/Check | 31.17 | 484.90 | 15.56× | 0 / 13 |
| TestMapStructWithKeyAndValueValidation/invalid/AllIssues | 185.10 | 827.10 | 4.47× | 6 / 18 |
| TestMapStructWithKeyAndValueValidation/invalid/Check | 45.56 | 755.20 | 16.58× | 0 / 17 |
| TestMapStructWithKeyValidationOnly/invalid/AllIssues | 128.50 | 557.20 | 4.34× | 5 / 13 |
| TestMapStructWithKeyValidationOnly/invalid/Check | 28.32 | 502.00 | 17.73× | 0 / 12 |
| TestMaxValidation/invalid/AllIssues | 6.42 | 461.60 | 71.88× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.56 | 246.10 | 53.98× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.82 | 102.80 | 17.68× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.64 | 101.00 | 21.78× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.72 | 477.40 | 71.07× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.61 | 253.70 | 55.01× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.93 | 118.70 | 20.02× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.65 | 107.30 | 23.08× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.48 | 444.60 | 68.60× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.50 | 226.30 | 50.30× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.72 | 95.29 | 16.65× | 0 / 1 |
| TestMinValidation/valid/Check | 4.62 | 91.19 | 19.73× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 29.68 | 1032.00 | 34.77× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.76 | 612.90 | 128.71× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.46 | 463.10 | 71.69× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.86 | 478.00 | 98.41× | 0 / 12 |
| TestNestedStructValidation/invalid/AllIssues | 6.68 | 566.60 | 84.81× | 0 / 15 |
| TestNestedStructValidation/invalid/Check | 4.75 | 365.60 | 76.98× | 0 / 10 |
| TestNestedStructValidation/valid/AllIssues | 5.81 | 276.90 | 47.66× | 0 / 5 |
| TestNestedStructValidation/valid/Check | 4.72 | 275.80 | 58.46× | 0 / 5 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.38 | 385.00 | 60.35× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.51 | 181.70 | 40.31× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.50 | 119.10 | 21.65× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.52 | 113.30 | 25.07× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.96 | 504.60 | 56.35× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.91 | 311.80 | 45.14× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.61 | 152.00 | 8.17× | 0 / 1 |
| TestOmitZero/valid/Check | 18.15 | 144.30 | 7.95× | 0 / 1 |
| TestOmitZeroWithMaps/invalid/AllIssues | 6.66 | 279.00 | 41.87× | 0 / 6 |
| TestOmitZeroWithMaps/invalid/Check | 4.79 | 231.80 | 48.37× | 0 / 5 |
| TestOmitZeroWithMaps/valid/AllIssues | 5.74 | 72.94 | 12.70× | 0 / 0 |
| TestOmitZeroWithMaps/valid/Check | 4.72 | 66.46 | 14.08× | 0 / 0 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.75 | 407.40 | 60.33× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.60 | 260.90 | 56.75× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.76 | 107.60 | 18.68× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.60 | 103.10 | 22.41× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.72 | 470.10 | 69.91× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.72 | 281.00 | 59.52× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.57 | 56.80 | 10.20× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.50 | 50.48 | 11.22× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.69 | 118.30 | 20.78× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.55 | 110.70 | 24.32× | 0 / 2 |
| TestRequiredIfDuplicateParams/invalid/AllIssues | 6.73 | 723.50 | 107.47× | 0 / 18 |
| TestRequiredIfDuplicateParams/invalid/Check | 4.58 | 542.20 | 118.33× | 0 / 13 |
| TestRequiredIfWithMaps/invalid/AllIssues | 6.72 | 505.80 | 75.22× | 0 / 11 |
| TestRequiredIfWithMaps/invalid/Check | 4.56 | 459.70 | 100.75× | 0 / 10 |
| TestRequiredIfWithMaps/valid/AllIssues | 5.81 | 341.40 | 58.78× | 0 / 4 |
| TestRequiredIfWithMaps/valid/Check | 4.70 | 335.60 | 71.34× | 0 / 4 |
| TestRequiredPtr/invalid/AllIssues | 6.67 | 376.30 | 56.43× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.65 | 212.60 | 45.73× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.74 | 82.21 | 14.32× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.72 | 81.07 | 17.18× | 0 / 1 |
| TestRequiredUnless/invalid/AllIssues | 6.79 | 763.60 | 112.46× | 0 / 19 |
| TestRequiredUnless/invalid/Check | 4.76 | 558.80 | 117.32× | 0 / 14 |
| TestRequiredUnless/valid/AllIssues | 5.88 | 258.20 | 43.92× | 0 / 5 |
| TestRequiredUnless/valid/Check | 4.80 | 261.60 | 54.50× | 0 / 5 |
| TestRequiredWithAll/valid/AllIssues | 6.43 | 1977.00 | 307.61× | 0 / 31 |
| TestRequiredWithAll/valid/Check | 5.18 | 1990.00 | 384.24× | 0 / 31 |
| TestRequiredWithout/invalid/AllIssues | 8.62 | 1778.00 | 206.24× | 0 / 33 |
| TestRequiredWithout/invalid/Check | 5.47 | 1539.00 | 281.30× | 0 / 30 |
| TestRequiredWithout/valid/AllIssues | 7.12 | 701.60 | 98.53× | 0 / 11 |
| TestRequiredWithout/valid/Check | 5.84 | 679.50 | 116.29× | 0 / 11 |
| TestRequiredWithoutAllPointers/valid/AllIssues | 5.82 | 332.50 | 57.11× | 0 / 8 |
| TestRequiredWithoutAllPointers/valid/Check | 4.67 | 337.00 | 72.22× | 0 / 8 |
| TestRequiredWithoutPointers/valid/AllIssues | 5.82 | 323.90 | 55.68× | 0 / 8 |
| TestRequiredWithoutPointers/valid/Check | 4.71 | 321.60 | 68.35× | 0 / 8 |
| TestSkipUnless/invalid/AllIssues | 6.59 | 660.00 | 100.12× | 0 / 15 |
| TestSkipUnless/invalid/Check | 4.73 | 441.30 | 93.34× | 0 / 10 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.54 | 487.70 | 74.54× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.72 | 282.70 | 59.83× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.58 | 139.20 | 24.93× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.55 | 136.70 | 30.03× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.49 | 479.20 | 73.84× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.54 | 273.10 | 60.21× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.61 | 141.70 | 25.28× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.73 | 134.50 | 28.41× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.28 | 2241.00 | 241.54× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.59 | 1173.00 | 255.78× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.20 | 356.80 | 57.58× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.85 | 348.90 | 71.89× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.61 | 3515.00 | 302.76× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.58 | 1861.00 | 406.42× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.24 | 460.70 | 73.85× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.72 | 457.50 | 96.95× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.19 | 2319.00 | 252.48× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.52 | 1223.00 | 270.58× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.16 | 347.20 | 56.34× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.68 | 341.00 | 72.93× | 0 / 6 |
| TestThreeLevelNestedStructs/invalid/AllIssues | 291.10 | 1103.00 | 3.79× | 10 / 24 |
| TestThreeLevelNestedStructs/invalid/Check | 60.88 | 1042.00 | 17.12× | 0 / 23 |
| TestThreeLevelNestedStructs/valid/AllIssues | 241.40 | 919.00 | 3.81× | 9 / 18 |
| TestThreeLevelNestedStructs/valid/Check | 77.62 | 913.20 | 11.77× | 0 / 18 |
| TestTranslations/invalid/AllIssues | 7.55 | 426.90 | 56.55× | 0 / 12 |
| TestTranslations/invalid/Check | 5.58 | 229.10 | 41.09× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.77 | 538.00 | 79.43× | 0 / 13 |
| TestValuerInterface/invalid/Check | 4.67 | 283.20 | 60.66× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.84 | 219.00 | 37.49× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.73 | 216.50 | 45.73× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.91 | 186.70 | 27.02× | 0 / 3 |
| eq/invalid/Check | 4.65 | 165.30 | 35.55× | 0 / 3 |
| eq/valid/AllIssues | 5.77 | 54.38 | 9.43× | 0 / 0 |
| eq/valid/Check | 4.70 | 49.15 | 10.46× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.61 | 186.50 | 28.24× | 0 / 3 |
| eqfield/invalid/Check | 4.65 | 165.70 | 35.63× | 0 / 3 |
| eqfield/valid/AllIssues | 5.74 | 50.84 | 8.86× | 0 / 0 |
| eqfield/valid/Check | 4.65 | 44.99 | 9.67× | 0 / 0 |
| gt/invalid/AllIssues | 6.66 | 185.20 | 27.80× | 0 / 3 |
| gt/invalid/Check | 4.68 | 167.70 | 35.85× | 0 / 3 |
| gt/valid/AllIssues | 5.75 | 53.32 | 9.27× | 0 / 0 |
| gt/valid/Check | 4.67 | 48.56 | 10.40× | 0 / 0 |
| gte/invalid/AllIssues | 6.69 | 186.50 | 27.89× | 0 / 3 |
| gte/invalid/Check | 4.66 | 167.40 | 35.92× | 0 / 3 |
| gte/valid/AllIssues | 5.80 | 70.83 | 12.20× | 0 / 0 |
| gte/valid/Check | 4.65 | 68.94 | 14.83× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.61 | 182.40 | 27.59× | 0 / 3 |
| gtefield/invalid/Check | 4.68 | 161.20 | 34.44× | 0 / 3 |
| gtefield/valid/AllIssues | 5.77 | 50.80 | 8.80× | 0 / 0 |
| gtefield/valid/Check | 4.71 | 45.55 | 9.67× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.71 | 182.50 | 27.21× | 0 / 3 |
| gtfield/invalid/Check | 4.62 | 160.90 | 34.80× | 0 / 3 |
| gtfield/valid/AllIssues | 5.78 | 51.01 | 8.83× | 0 / 0 |
| gtfield/valid/Check | 4.70 | 45.91 | 9.78× | 0 / 0 |
| len/invalid/AllIssues | 6.65 | 191.20 | 28.77× | 0 / 3 |
| len/invalid/Check | 4.68 | 164.70 | 35.22× | 0 / 3 |
| len/valid/AllIssues | 5.81 | 52.69 | 9.07× | 0 / 0 |
| len/valid/Check | 4.73 | 48.65 | 10.28× | 0 / 0 |
| lt/invalid/AllIssues | 6.72 | 193.80 | 28.85× | 0 / 3 |
| lt/invalid/Check | 4.65 | 172.30 | 37.08× | 0 / 3 |
| lt/valid/AllIssues | 5.80 | 62.55 | 10.78× | 0 / 0 |
| lt/valid/Check | 4.72 | 59.22 | 12.54× | 0 / 0 |
| lte/invalid/AllIssues | 6.68 | 193.50 | 28.96× | 0 / 3 |
| lte/invalid/Check | 4.67 | 170.90 | 36.59× | 0 / 3 |
| lte/valid/AllIssues | 5.74 | 61.30 | 10.67× | 0 / 0 |
| lte/valid/Check | 4.68 | 57.60 | 12.32× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.60 | 183.90 | 27.87× | 0 / 3 |
| ltefield/invalid/Check | 4.65 | 161.30 | 34.67× | 0 / 3 |
| ltefield/valid/AllIssues | 5.76 | 50.18 | 8.72× | 0 / 0 |
| ltefield/valid/Check | 4.67 | 45.13 | 9.67× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.50 | 183.90 | 28.27× | 0 / 3 |
| ltfield/invalid/Check | 4.65 | 162.60 | 34.96× | 0 / 3 |
| ltfield/valid/AllIssues | 5.76 | 50.30 | 8.74× | 0 / 0 |
| ltfield/valid/Check | 4.68 | 46.13 | 9.85× | 0 / 0 |
| max/invalid/AllIssues | 6.62 | 193.80 | 29.26× | 0 / 3 |
| max/invalid/Check | 4.66 | 170.60 | 36.64× | 0 / 3 |
| max/valid/AllIssues | 5.67 | 62.97 | 11.11× | 0 / 0 |
| max/valid/Check | 4.61 | 59.11 | 12.82× | 0 / 0 |
| min/invalid/AllIssues | 6.62 | 194.00 | 29.29× | 0 / 3 |
| min/invalid/Check | 4.59 | 175.20 | 38.18× | 0 / 3 |
| min/valid/AllIssues | 6.38 | 65.59 | 10.28× | 0 / 0 |
| min/valid/Check | 4.60 | 60.92 | 13.23× | 0 / 0 |
| ne/invalid/AllIssues | 6.58 | 182.50 | 27.72× | 0 / 3 |
| ne/invalid/Check | 4.59 | 159.20 | 34.66× | 0 / 3 |
| ne/valid/AllIssues | 5.71 | 53.27 | 9.34× | 0 / 0 |
| ne/valid/Check | 4.66 | 48.83 | 10.47× | 0 / 0 |
| nefield/invalid/AllIssues | 6.64 | 180.30 | 27.17× | 0 / 3 |
| nefield/invalid/Check | 4.61 | 160.30 | 34.76× | 0 / 3 |
| nefield/valid/AllIssues | 5.71 | 50.26 | 8.79× | 0 / 0 |
| nefield/valid/Check | 4.62 | 45.47 | 9.84× | 0 / 0 |
| omitempty/valid/AllIssues | 5.86 | 44.56 | 7.61× | 0 / 0 |
| omitempty/valid/Check | 4.59 | 40.83 | 8.89× | 0 / 0 |

## Conditional required/excluded rules

These rows use derived fields or isolated rules with captured sibling context. Each group retains the full projected tag and is named by its first rule. Complete structs that contain these rules are in the struct table. Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. The peer resolves conditions through its normal struct API.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| excluded_if/invalid/AllIssues | 6.72 | 498.30 | 74.10× | 0 / 12 |
| excluded_if/invalid/Check | 4.83 | 379.30 | 78.60× | 0 / 9 |
| excluded_if/valid/AllIssues | 5.77 | 237.40 | 41.15× | 0 / 3 |
| excluded_if/valid/Check | 4.78 | 234.40 | 49.09× | 0 / 3 |
| excluded_unless/invalid/AllIssues | 6.65 | 471.80 | 70.95× | 0 / 12 |
| excluded_unless/invalid/Check | 4.65 | 355.70 | 76.49× | 0 / 9 |
| excluded_unless/valid/AllIssues | 5.78 | 218.40 | 37.77× | 0 / 3 |
| excluded_unless/valid/Check | 4.71 | 216.50 | 45.92× | 0 / 3 |
| excluded_with/invalid/AllIssues | 6.65 | 504.60 | 75.93× | 0 / 12 |
| excluded_with/invalid/Check | 4.67 | 393.60 | 84.23× | 0 / 9 |
| excluded_with/valid/AllIssues | 5.92 | 234.60 | 39.65× | 0 / 3 |
| excluded_with/valid/Check | 4.67 | 228.60 | 48.96× | 0 / 3 |
| excluded_with_all/invalid/AllIssues | 6.74 | 605.60 | 89.90× | 0 / 14 |
| excluded_with_all/invalid/Check | 4.68 | 484.60 | 103.59× | 0 / 11 |
| excluded_with_all/valid/AllIssues | 5.76 | 282.50 | 49.08× | 0 / 4 |
| excluded_with_all/valid/Check | 4.70 | 276.20 | 58.72× | 0 / 4 |
| excluded_without/invalid/AllIssues | 6.63 | 498.60 | 75.18× | 0 / 12 |
| excluded_without/invalid/Check | 4.67 | 369.20 | 78.99× | 0 / 9 |
| excluded_without/valid/AllIssues | 5.73 | 239.60 | 41.82× | 0 / 3 |
| excluded_without/valid/Check | 4.69 | 239.10 | 50.95× | 0 / 3 |
| excluded_without_all/invalid/AllIssues | 6.73 | 571.30 | 84.88× | 0 / 13 |
| excluded_without_all/invalid/Check | 4.72 | 458.70 | 97.24× | 0 / 10 |
| excluded_without_all/valid/AllIssues | 5.75 | 258.10 | 44.87× | 0 / 3 |
| excluded_without_all/valid/Check | 4.63 | 252.80 | 54.60× | 0 / 3 |
| required_if/invalid/AllIssues | 6.72 | 505.50 | 75.26× | 0 / 12 |
| required_if/invalid/Check | 4.81 | 397.30 | 82.62× | 0 / 9 |
| required_if/valid/AllIssues | 5.79 | 216.60 | 37.41× | 0 / 2 |
| required_if/valid/Check | 4.63 | 213.40 | 46.07× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.61 | 473.30 | 71.61× | 0 / 12 |
| required_unless/invalid/Check | 4.71 | 361.00 | 76.69× | 0 / 9 |
| required_unless/valid/AllIssues | 5.77 | 214.50 | 37.20× | 0 / 3 |
| required_unless/valid/Check | 4.71 | 208.00 | 44.14× | 0 / 3 |
| required_with/invalid/AllIssues | 6.67 | 483.80 | 72.54× | 0 / 12 |
| required_with/invalid/Check | 4.66 | 361.30 | 77.60× | 0 / 9 |
| required_with/valid/AllIssues | 5.74 | 216.60 | 37.74× | 0 / 3 |
| required_with/valid/Check | 4.63 | 211.70 | 45.72× | 0 / 3 |
| required_with_all/invalid/AllIssues | 6.56 | 650.20 | 99.15× | 0 / 15 |
| required_with_all/invalid/Check | 4.80 | 527.70 | 110.03× | 0 / 12 |
| required_with_all/valid/AllIssues | 5.79 | 252.70 | 43.62× | 0 / 3 |
| required_with_all/valid/Check | 4.65 | 252.00 | 54.16× | 0 / 3 |
| required_without/invalid/AllIssues | 6.92 | 476.40 | 68.80× | 0 / 11 |
| required_without/invalid/Check | 4.87 | 353.60 | 72.61× | 0 / 8 |
| required_without/valid/AllIssues | 6.00 | 225.80 | 37.62× | 0 / 3 |
| required_without/valid/Check | 4.89 | 233.60 | 47.76× | 0 / 3 |
| required_without_all/invalid/AllIssues | 6.49 | 439.00 | 67.60× | 0 / 12 |
| required_without_all/invalid/Check | 4.57 | 318.50 | 69.66× | 0 / 9 |
| required_without_all/valid/AllIssues | 5.74 | 201.70 | 35.13× | 0 / 4 |
| required_without_all/valid/Check | 4.59 | 195.20 | 42.49× | 0 / 4 |
| skip_unless/invalid/AllIssues | 6.74 | 461.40 | 68.42× | 0 / 11 |
| skip_unless/invalid/Check | 4.64 | 331.80 | 71.54× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.76 | 202.30 | 35.12× | 0 / 2 |
| skip_unless/valid/Check | 4.62 | 193.90 | 41.95× | 0 / 2 |

## Map rules and traversal

These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. Complete structs that contain maps are in the struct table. Native AllIssues includes sorted key traversal. Peer AllIssues includes normalized issue sorting and conversion. Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid/AllIssues | 160.70 | 629.30 | 3.92× | 5 / 14 |
| dive/invalid/Check | 36.28 | 581.20 | 16.02× | 0 / 13 |
| dive/valid/AllIssues | 118.70 | 364.10 | 3.07× | 4 / 7 |
| dive/valid/Check | 41.34 | 361.10 | 8.73× | 0 / 7 |
| excluded_with/invalid/AllIssues | 6.40 | 334.80 | 52.31× | 0 / 8 |
| excluded_with/invalid/Check | 4.56 | 297.40 | 65.28× | 0 / 7 |
| excluded_with/valid/AllIssues | 5.83 | 170.40 | 29.25× | 0 / 2 |
| excluded_with/valid/Check | 4.64 | 165.50 | 35.70× | 0 / 2 |
| excluded_with_all/invalid/AllIssues | 6.58 | 446.50 | 67.82× | 0 / 10 |
| excluded_with_all/invalid/Check | 4.55 | 401.60 | 88.21× | 0 / 9 |
| excluded_with_all/valid/AllIssues | 5.81 | 234.20 | 40.30× | 0 / 3 |
| excluded_with_all/valid/Check | 4.66 | 231.80 | 49.71× | 0 / 3 |
| excluded_without/invalid/AllIssues | 6.44 | 332.80 | 51.68× | 0 / 8 |
| excluded_without/invalid/Check | 4.53 | 284.30 | 62.75× | 0 / 7 |
| excluded_without/valid/AllIssues | 5.94 | 164.80 | 27.73× | 0 / 2 |
| excluded_without/valid/Check | 4.67 | 162.50 | 34.76× | 0 / 2 |
| excluded_without_all/invalid/AllIssues | 6.51 | 438.90 | 67.39× | 0 / 10 |
| excluded_without_all/invalid/Check | 4.66 | 404.80 | 86.83× | 0 / 9 |
| excluded_without_all/valid/AllIssues | 5.77 | 185.30 | 32.12× | 0 / 2 |
| excluded_without_all/valid/Check | 4.61 | 182.20 | 39.53× | 0 / 2 |
| gt/invalid/AllIssues | 98.68 | 500.90 | 5.08× | 3 / 11 |
| gt/invalid/Check | 16.85 | 452.90 | 26.88× | 0 / 10 |
| gt/valid/AllIssues | 34.01 | 167.80 | 4.93× | 1 / 2 |
| gt/valid/Check | 13.70 | 164.30 | 11.99× | 0 / 2 |
| gte/invalid/AllIssues | 6.57 | 198.10 | 30.14× | 0 / 4 |
| gte/invalid/Check | 4.56 | 153.00 | 33.57× | 0 / 3 |
| gte/valid/AllIssues | 5.54 | 49.26 | 8.89× | 0 / 0 |
| gte/valid/Check | 4.55 | 43.83 | 9.63× | 0 / 0 |
| len/invalid/AllIssues | 61.34 | 399.70 | 6.52× | 2 / 9 |
| len/invalid/Check | 14.76 | 349.90 | 23.71× | 0 / 8 |
| len/valid/AllIssues | 5.78 | 48.75 | 8.43× | 0 / 0 |
| len/valid/Check | 4.65 | 44.08 | 9.48× | 0 / 0 |
| lt/invalid/AllIssues | 6.53 | 199.80 | 30.61× | 0 / 4 |
| lt/invalid/Check | 4.58 | 154.80 | 33.79× | 0 / 3 |
| lte/invalid/AllIssues | 6.60 | 200.30 | 30.35× | 0 / 4 |
| lte/invalid/Check | 4.56 | 154.70 | 33.90× | 0 / 3 |
| min/invalid/AllIssues | 6.65 | 205.70 | 30.95× | 0 / 4 |
| min/invalid/Check | 4.74 | 159.20 | 33.62× | 0 / 3 |
| min/valid/AllIssues | 5.77 | 49.15 | 8.52× | 0 / 0 |
| min/valid/Check | 4.77 | 44.68 | 9.37× | 0 / 0 |
| omitempty/invalid/AllIssues | 6.67 | 224.40 | 33.66× | 0 / 4 |
| omitempty/invalid/Check | 4.73 | 170.10 | 35.98× | 0 / 3 |
| omitempty/valid/AllIssues | 5.80 | 47.57 | 8.21× | 0 / 0 |
| omitempty/valid/Check | 4.69 | 42.61 | 9.09× | 0 / 0 |
| omitzero/invalid/AllIssues | 6.46 | 219.90 | 34.03× | 0 / 4 |
| omitzero/invalid/Check | 4.60 | 171.50 | 37.29× | 0 / 3 |
| omitzero/valid/AllIssues | 5.74 | 45.78 | 7.98× | 0 / 0 |
| omitzero/valid/Check | 4.73 | 40.24 | 8.51× | 0 / 0 |
| required/invalid/AllIssues | 109.60 | 535.50 | 4.89× | 4 / 12 |
| required/invalid/Check | 27.34 | 489.60 | 17.91× | 0 / 11 |
| required/valid/AllIssues | 5.81 | 46.28 | 7.97× | 0 / 0 |
| required/valid/Check | 4.68 | 41.38 | 8.85× | 0 / 0 |
| required_if/invalid/AllIssues | 6.69 | 364.50 | 54.49× | 0 / 8 |
| required_if/invalid/Check | 4.69 | 318.60 | 67.98× | 0 / 7 |
| required_if/valid/AllIssues | 5.76 | 199.70 | 34.67× | 0 / 2 |
| required_if/valid/Check | 4.66 | 195.50 | 41.98× | 0 / 2 |
| required_unless/invalid/AllIssues | 6.57 | 315.90 | 48.10× | 0 / 7 |
| required_unless/invalid/Check | 4.55 | 270.40 | 59.42× | 0 / 6 |
| required_unless/valid/AllIssues | 5.82 | 175.40 | 30.12× | 0 / 2 |
| required_unless/valid/Check | 4.66 | 170.80 | 36.67× | 0 / 2 |
| required_with/invalid/AllIssues | 6.52 | 364.70 | 55.91× | 0 / 9 |
| required_with/invalid/Check | 4.61 | 317.70 | 68.96× | 0 / 8 |
| required_with/valid/AllIssues | 5.74 | 176.90 | 30.84× | 0 / 2 |
| required_with/valid/Check | 4.60 | 172.30 | 37.43× | 0 / 2 |
| required_with_all/invalid/AllIssues | 6.36 | 354.30 | 55.69× | 0 / 9 |
| required_with_all/invalid/Check | 4.56 | 316.10 | 69.30× | 0 / 8 |
| required_with_all/valid/AllIssues | 5.80 | 179.50 | 30.93× | 0 / 2 |
| required_with_all/valid/Check | 4.67 | 175.90 | 37.70× | 0 / 2 |
| required_without/valid/AllIssues | 5.74 | 176.20 | 30.69× | 0 / 2 |
| required_without/valid/Check | 4.64 | 173.90 | 37.49× | 0 / 2 |
| required_without_all/valid/AllIssues | 5.82 | 195.20 | 33.56× | 0 / 2 |
| required_without_all/valid/Check | 4.63 | 191.40 | 41.37× | 0 / 2 |
| skip_unless/invalid/AllIssues | 6.85 | 358.80 | 52.41× | 0 / 9 |
| skip_unless/invalid/Check | 4.52 | 311.50 | 68.98× | 0 / 8 |
| skip_unless/valid/AllIssues | 5.77 | 168.50 | 29.22× | 0 / 1 |
| skip_unless/valid/Check | 4.65 | 162.40 | 34.92× | 0 / 1 |
| unique/invalid/AllIssues | 51.63 | 401.80 | 7.78× | 0 / 8 |
| unique/invalid/Check | 50.05 | 341.50 | 6.82× | 0 / 7 |
| unique/valid/AllIssues | 58.19 | 248.40 | 4.27× | 0 / 4 |
| unique/valid/Check | 57.58 | 241.90 | 4.20× | 0 / 4 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration, conditional and map timings have separate tables above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.54× / — | 3.06× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.88× / 41.83× | 17.17× / 33.62× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.88× / 38.49× | 18.73× / 31.14× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.12× / 12.65× | 7.01× / 13.51× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.58× / 15.94× | 4.63× / 16.23× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.01× / 38.70× | 20.42× / 31.05× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.61× / 5.71× | 6.50× / 5.67× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.86× / 22.43× | 5.72× / 21.63× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.56× / 6.97× | 3.51× / 7.33× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.74× / 40.28× | 7.84× / 32.09× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 26 / 1 | 0 | 54.05× / 78.50× | 40.26× / 19.06× | Slices and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No array or dynamic-value assertions. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.07× / 1.61× | 4.13× / 1.67× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | endkeys | Supported subset | 0 / 1 | 0 | — / — | — / — | Ends map key rules. Value rules follow; key-only struct values still use their own tags. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.17× / 31.06× | 7.69× / 26.04× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.92× / 31.12× | 7.60× / 26.22× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.50× / 34.08× | 8.43× / 26.74× | Supported scalar equality; length for slices and maps. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqfield | eqfield | Supported subset | 11 / 12 | 0 | 10.17× / — | 8.97× / — | Same-type scalar siblings, including scalar pointers. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | excluded_if | Supported subset | 14 / 1 | 0 | 49.09× / 78.60× | 41.15× / 74.10× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_unless | excluded_unless | Supported subset | 10 / 1 | 0 | 45.92× / 76.49× | 37.77× / 70.95× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with | excluded_with | Supported subset | 23 / 1 | 0 | 48.96× / 84.23× | 39.65× / 75.93× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_with_all | excluded_with_all | Supported subset | 23 / 1 | 0 | 58.72× / 103.59× | 49.08× / 89.90× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excluded_without | excluded_without | Supported subset | 21 / 1 | 0 | 50.95× / 78.99× | 41.82× / 75.18× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. One sibling field only. |
| excluded_without_all | excluded_without_all | Supported subset | 21 / 1 | 0 | 54.60× / 97.24× | 44.87× / 84.88× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.03× / 23.04× | 5.86× / 21.09× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.20× / 15.38× | 2.37× / 14.47× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 59 / 37 | 0 | 8.88× / 233.18× | 8.14× / 15.30× | Numeric or rune/slice/map length comparison. |
| gtcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gte | gte | Supported subset | 22 / 14 | 1 | 11.77× / 35.63× | 10.92× / 28.15× | Numeric or rune/slice/map length comparison. |
| gtecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gtefield | gtefield | Supported subset | 13 / 17 | 0 | 10.38× / 35.22× | 9.22× / 28.16× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| gtfield | gtfield | Supported subset | 13 / 18 | 0 | 10.39× / 34.78× | 9.17× / 27.49× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 20.00× / 42.37× | 19.51× / 40.28× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.19× / 3.25× | 3.24× / 3.34× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.40× / 16.90× | 3.62× / 17.83× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.93× / 6.93× | 2.02× / 6.99× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 36 / 16 | 2 | 9.07× / 37.27× | 8.22× / 21.19× | Numeric equality or rune/slice/map length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.82× / 29.24× | 6.61× / 24.45× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 14 / 11 | 0 | 8.31× / 31.37× | 7.69× / 26.33× | Numeric or rune/slice/map length comparison. |
| ltcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lte | lte | Supported subset | 21 / 13 | 1 | 12.73× / 35.49× | 10.83× / 28.47× | Numeric or rune/slice/map length comparison. |
| ltecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ltefield | ltefield | Supported subset | 13 / 17 | 0 | 10.22× / 34.97× | 9.03× / 27.58× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| ltfield | ltfield | Supported subset | 13 / 16 | 0 | 10.31× / 35.61× | 9.08× / 27.61× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 9.85× / 30.72× | 8.66× / 27.03× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 118 / 8 | 11 | 4.73× / 27.40× | 4.62× / 25.54× | Numeric, exact duration, or rune/slice/map length bounds. No time.Time or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.83× / 34.77× | 8.71× / 27.18× | Supported scalar inequality; length for slices and maps. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nefield | nefield | Supported subset | 11 / 10 | 0 | 10.54× / — | 9.56× / — | Same-type scalar siblings, including scalar pointers. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.00× / 38.83× | 12.92× / 30.57× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.23× / 33.89× | 14.80× / 28.78× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 132 / 32 | 0 | 6.78× / 42.94× | 6.86× / 34.25× | Zero scalars or nil slices/maps/pointers skip later checks. Non-nil scalar pointers and empty non-nil slices/maps stay present. No value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.24× / — | 4.44× / — | Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 16 / 0 | 0 | 7.06× / 37.93× | 7.17× / 30.28× | Zero scalars, nil/zero scalar pointers and empty slices/maps skip later checks. No value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.35× / 34.36× | 8.47× / 26.80× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.41× / 40.43× | 18.46× / 31.80× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 171 / 162 | 2 | 14.03× / 35.66× | 11.34× / 28.17× | Supported scalars, slices, maps and pointers. Maps must be non-nil; empty maps pass. Empty-slice policy differs. |
| required_if | required_if | Supported subset | 28 / 26 | 0 | 46.07× / 82.62× | 37.41× / 75.26× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_unless | required_unless | Supported subset | 22 / 4 | 0 | 44.14× / 76.69× | 37.20× / 71.61× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with | required_with | Supported subset | 14 / 2 | 0 | 45.72× / 77.60× | 37.74× / 72.54× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_with_all | required_with_all | Supported subset | 14 / 1 | 0 | 54.16× / 110.03× | 43.62× / 99.15× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without | required_without | Supported subset | 29 / 0 | 0 | 47.76× / 72.61× | 37.62× / 68.80× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| required_without_all | required_without_all | Supported subset | 13 / 4 | 0 | 42.49× / 69.66× | 35.13× / 67.60× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | skip_unless | Supported subset | 18 / 4 | 0 | 41.95× / 71.54× | 35.12× / 68.42× | Conditional presence on supported scalars, pointers, slices, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present. No map index paths, arrays or unsigned types. Same presence check as required_if; later rules still run. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.78× / 32.39× | 7.94× / 26.05× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.24× / 32.23× | 7.60× / 25.84× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 19 / 50 | 0 | 20.21× / 35.55× | 17.45× / 30.48× | Supported scalar slices; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. No dynamic values, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.70× / 29.79× | 6.74× / 24.67× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.89× / 22.38× | 10.84× / 22.07× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.05× / 22.34× | 10.93× / 22.03× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

The rows below have the largest Velo valid AllIssues time in the rule, duration, conditional and map groups. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Timing group / rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| Rules/email | 154.30 | 4.13× | 3 | False |
| Rules/http_url | 120.70 | 3.24× | 0 | False |
| Maps/dive | 118.70 | 3.07× | 4 | False |
| Maps/unique | 58.19 | 4.27× | 0 | False |
| Rules/alphaunicode | 42.50 | 4.63× | 0 | False |
| Rules/ipv6 | 39.27 | 2.02× | 0 | False |
| Maps/gt | 34.01 | 4.93× | 1 | False |
| Rules/alphanumunicode | 28.67 | 7.01× | 0 | False |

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
  --current-label 'Map support' \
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
| TestSliceMapArrayChanFuncPtrInterfaceRequiredValidation | 6 | 0 | 0 | 0 | 11 |
| TestDatePtrValidationIssueValidation | 0 | 0 | 0 | 0 | 1 |
| TestCommaAndPipeObfuscationValidation | 1 | 0 | 0 | 0 | 1 |
| TestBadKeyValidation | 0 | 0 | 0 | 0 | 2 |
| TestInterfaceErrValidation | 2 | 2 | 4 | 8 | 22 |
| TestMapDiveValidation | 2 | 4 | 4 | 7 | 7 |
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
| TestIsGt | 6 | 4 | 4 | 2 | 9 |
| TestIsGte | 6 | 4 | 4 | 2 | 9 |
| TestMinValidation | 4 | 4 | 4 | 2 | 0 |
| TestMaxValidation | 4 | 4 | 4 | 2 | 0 |
| TestMinMaxValidation | 6 | 6 | 6 | 24 | 0 |
| TestLenValidation | 4 | 4 | 4 | 2 | 0 |
| TestIsLt | 6 | 4 | 4 | 2 | 9 |
| TestIsLte | 6 | 4 | 4 | 2 | 9 |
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
| TestTimeRequired | 0 | 0 | 0 | 0 | 2 |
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
