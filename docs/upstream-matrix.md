# Upstream validator support and speed matrix

Recorded 2026-10-11. Upstream: go-playground/validator v10.30.5.

The adapter runs **1080 cases across 50 upstream tag names** from 88 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 302 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 177 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 370 | 1052 | Captured field value and full field tag; replayed through the peer field API. |
| Individual rules | 231 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.

**1058 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 3 further cases have fixed error-list differences. A new difference fails the tests. There are also 29 local core cases, outside these counts.

## Feature progress

Added counts compare stable case IDs with the previous saved report. Original calls are Var/VarWithValue or complete Struct calls. Field/rule projections stay separate.

| Stage | Runnable | Var / struct / field / rule | Added | Added original calls | Added complete structs |
|---|---:|---|---:|---:|---:|
| Expanded capture baseline | 680 | 242 / 78 / 177 / 183 | 0 | 0 | 0 |
| Duration support | 882 | 292 / 130 / 229 / 231 | 202 | 102 | 52 |
| Omission controls | 1080 | 302 / 177 / 370 / 231 | 198 | 57 | 47 |

## Missing-feature priorities

This table counts the first recorded blocker for each entry. Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. Families such as conditional rules contain several validations. The table ranks by blocked entries and shows original calls and complete structs separately. Expected panics, custom configuration, and unsupported capture shapes are outside this feature ranking. The inventory retains their reasons. Native implementations must keep generation errors for unsupported assertions.

| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |
|---|---:|---:|---:|---:|---:|
| Conditional required/excluded rules | 275 | 40 | 40 | 235 | 21 |
| Maps and map traversal | 210 | 112 | 82 | 98 | 39 |
| time.Time | 201 | 85 | 55 | 116 | 19 |
| Unsigned integers | 163 | 87 | 29 | 76 | 32 |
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

## Method

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection is confined to the test-only recorder and the peer library. Velo uses generated typed models.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks and runtime registration remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Duration rule timings use a separate table; they are excluded from the other rule groups. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.
The JSON matrix records the case IDs in each timing group. Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 20.97 | 512.70 | 24.45× | 1 / 19 |
| dive/valid | 2.82 | 338.50 | 119.87× | 0 / 11 |
| empty | 1.91 | 31.24 | 16.36× | 0 / 0 |
| integer_bounds/high | 2.35 | 263.60 | 112.22× | 0 / 8 |
| integer_bounds/low | 2.38 | 234.90 | 98.86× | 0 / 8 |
| integer_bounds/valid | 1.91 | 101.90 | 53.43× | 0 / 1 |
| length/invalid | 3.75 | 246.10 | 65.70× | 0 / 8 |
| length/valid | 5.22 | 85.80 | 16.44× | 0 / 1 |
| multiple_rules/valid | 4.44 | 144.50 | 32.56× | 0 / 1 |
| nested/invalid | 3.81 | 674.50 | 176.89× | 0 / 21 |
| nested/nil | 2.59 | 197.70 | 76.21× | 0 / 6 |
| nested/valid | 2.31 | 306.30 | 132.60× | 0 / 8 |
| required_pointers/nil | 3.60 | 497.30 | 138.25× | 0 / 16 |
| required_pointers/zero | 2.02 | 203.50 | 100.64× | 0 / 6 |
| required_slice/nil | 2.43 | 244.20 | 100.41× | 0 / 8 |
| required_slice/valid | 1.90 | 81.63 | 42.92× | 0 / 1 |
| required_values/invalid | 3.71 | 618.90 | 166.59× | 0 / 22 |
| required_values/valid | 2.07 | 149.40 | 72.24× | 0 / 3 |
| siblings/invalid | 2.41 | 317.50 | 131.85× | 0 / 11 |
| siblings/valid | 1.88 | 160.10 | 85.34× | 0 / 4 |
| slice_bounds/empty | 2.35 | 251.70 | 107.33× | 0 / 8 |
| slice_bounds/long | 2.37 | 272.70 | 115.21× | 0 / 8 |
| slice_bounds/valid | 1.91 | 104.80 | 54.81× | 0 / 1 |
| string_bounds/empty | 3.53 | 248.60 | 70.44× | 0 / 8 |
| string_bounds/long | 6.58 | 274.80 | 41.75× | 0 / 8 |
| string_bounds/valid | 4.86 | 104.70 | 21.53× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.41 | 431.00 | 67.24× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.50 | 265.50 | 59.04× | 0 / 8 |
| TestAnonymousSameStructDifferentTags/valid/AllIssues | 5.17 | 139.40 | 26.94× | 0 / 2 |
| TestAnonymousSameStructDifferentTags/valid/Check | 4.41 | 133.80 | 30.33× | 0 / 2 |
| TestArrayDiveValidation/invalid/AllIssues | 116.40 | 2546.00 | 21.87× | 3 / 71 |
| TestArrayDiveValidation/invalid/Check | 4.93 | 1631.00 | 330.56× | 0 / 49 |
| TestArrayStructNamespace/invalid/AllIssues | 25.57 | 793.40 | 31.03× | 1 / 24 |
| TestArrayStructNamespace/invalid/Check | 4.70 | 528.60 | 112.42× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.55 | 354.00 | 54.02× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.48 | 201.10 | 44.88× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.56 | 69.83 | 12.57× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.50 | 64.74 | 14.38× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.67 | 369.30 | 48.13× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.57 | 218.70 | 39.29× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.05 | 95.69 | 13.58× | 0 / 1 |
| TestChangeTag/valid/Check | 5.65 | 92.00 | 16.27× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.13 | 437.20 | 17.40× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.45 | 284.00 | 11.62× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.77 | 155.60 | 9.87× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 14.23 | 152.60 | 10.72× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.91 | 414.40 | 52.42× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.41 | 264.60 | 41.31× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.41 | 140.00 | 18.90× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.71 | 133.70 | 19.93× | 0 / 3 |
| TestCustomFieldName/invalid/AllIssues | 8.16 | 1277.00 | 156.44× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.60 | 697.70 | 151.74× | 0 / 24 |
| TestDurationType/valid/AllIssues | 5.86 | 110.20 | 18.80× | 0 / 1 |
| TestDurationType/valid/Check | 4.62 | 101.00 | 21.84× | 0 / 1 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.56 | 415.30 | 63.32× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.88 | 266.80 | 54.73× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.72 | 139.50 | 24.38× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.70 | 132.90 | 28.28× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.42 | 418.30 | 65.19× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.84 | 271.50 | 56.04× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.71 | 138.70 | 24.29× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.79 | 134.00 | 27.99× | 0 / 3 |
| TestExcludesAllValidation/invalid/AllIssues | 17.61 | 441.30 | 25.06× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.28 | 282.70 | 19.80× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.32 | 161.00 | 6.62× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.60 | 155.80 | 6.33× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.81 | 430.70 | 55.15× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.64 | 266.60 | 40.12× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.69 | 140.60 | 18.28× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.57 | 134.90 | 20.54× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.55 | 384.20 | 58.68× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.51 | 175.70 | 38.96× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.63 | 84.90 | 15.07× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.51 | 82.17 | 18.21× | 0 / 2 |
| TestGtField/invalid/AllIssues | 6.94 | 472.40 | 68.08× | 0 / 15 |
| TestGtField/invalid/Check | 4.82 | 324.10 | 67.30× | 0 / 10 |
| TestGtField/valid/AllIssues | 5.99 | 184.10 | 30.76× | 0 / 3 |
| TestGtField/valid/Check | 4.65 | 178.70 | 38.45× | 0 / 3 |
| TestGteField/invalid/AllIssues | 6.93 | 482.60 | 69.64× | 0 / 15 |
| TestGteField/invalid/Check | 4.66 | 321.30 | 68.89× | 0 / 10 |
| TestGteField/valid/AllIssues | 5.92 | 179.10 | 30.23× | 0 / 3 |
| TestGteField/valid/Check | 4.67 | 172.80 | 37.04× | 0 / 3 |
| TestInterfaceErrValidation/invalid/AllIssues | 192.00 | 3749.00 | 19.53× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.74 | 2327.00 | 491.14× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.18 | 131.70 | 25.42× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.43 | 126.50 | 28.56× | 0 / 3 |
| TestIsEqFieldValidation/invalid/AllIssues | 6.59 | 489.70 | 74.26× | 0 / 15 |
| TestIsEqFieldValidation/invalid/Check | 4.60 | 297.60 | 64.64× | 0 / 10 |
| TestIsEqFieldValidation/valid/AllIssues | 5.77 | 144.20 | 25.00× | 0 / 3 |
| TestIsEqFieldValidation/valid/Check | 4.62 | 140.90 | 30.49× | 0 / 3 |
| TestIsEqValidation/invalid/AllIssues | 6.68 | 427.20 | 63.98× | 0 / 12 |
| TestIsEqValidation/invalid/Check | 4.61 | 218.80 | 47.47× | 0 / 7 |
| TestIsEqValidation/valid/AllIssues | 5.84 | 87.37 | 14.96× | 0 / 1 |
| TestIsEqValidation/valid/Check | 4.60 | 82.19 | 17.86× | 0 / 1 |
| TestIsGt/invalid/AllIssues | 6.77 | 430.70 | 63.59× | 0 / 12 |
| TestIsGt/invalid/Check | 4.63 | 216.60 | 46.80× | 0 / 7 |
| TestIsGt/valid/AllIssues | 5.81 | 91.02 | 15.66× | 0 / 1 |
| TestIsGt/valid/Check | 4.56 | 82.75 | 18.16× | 0 / 1 |
| TestIsGte/invalid/AllIssues | 6.47 | 427.50 | 66.05× | 0 / 12 |
| TestIsGte/invalid/Check | 4.56 | 217.60 | 47.74× | 0 / 7 |
| TestIsGte/valid/AllIssues | 5.77 | 97.03 | 16.83× | 0 / 1 |
| TestIsGte/valid/Check | 4.59 | 92.91 | 20.24× | 0 / 1 |
| TestIsLt/invalid/AllIssues | 6.67 | 437.30 | 65.55× | 0 / 12 |
| TestIsLt/invalid/Check | 4.63 | 230.30 | 49.73× | 0 / 7 |
| TestIsLt/valid/AllIssues | 5.83 | 95.00 | 16.30× | 0 / 1 |
| TestIsLt/valid/Check | 4.62 | 91.29 | 19.77× | 0 / 1 |
| TestIsLte/invalid/AllIssues | 6.54 | 438.60 | 67.02× | 0 / 12 |
| TestIsLte/invalid/Check | 4.54 | 231.30 | 51.00× | 0 / 7 |
| TestIsLte/valid/AllIssues | 5.75 | 99.41 | 17.30× | 0 / 1 |
| TestIsLte/valid/Check | 4.59 | 101.00 | 22.00× | 0 / 1 |
| TestIsNeFieldValidation/invalid/AllIssues | 6.47 | 493.40 | 76.26× | 0 / 15 |
| TestIsNeFieldValidation/invalid/Check | 4.58 | 292.80 | 63.97× | 0 / 10 |
| TestIsNeFieldValidation/valid/AllIssues | 5.74 | 152.90 | 26.64× | 0 / 3 |
| TestIsNeFieldValidation/valid/Check | 4.61 | 149.60 | 32.44× | 0 / 3 |
| TestIsNeValidation/invalid/AllIssues | 6.42 | 429.10 | 66.85× | 0 / 12 |
| TestIsNeValidation/invalid/Check | 4.56 | 218.00 | 47.82× | 0 / 7 |
| TestIsNeValidation/valid/AllIssues | 5.62 | 95.48 | 16.98× | 0 / 1 |
| TestIsNeValidation/valid/Check | 4.61 | 93.85 | 20.35× | 0 / 1 |
| TestLenValidation/invalid/AllIssues | 6.74 | 429.20 | 63.73× | 0 / 12 |
| TestLenValidation/invalid/Check | 4.64 | 218.70 | 47.13× | 0 / 7 |
| TestLenValidation/valid/AllIssues | 5.80 | 91.73 | 15.80× | 0 / 1 |
| TestLenValidation/valid/Check | 4.61 | 81.53 | 17.69× | 0 / 1 |
| TestLtField/invalid/AllIssues | 6.86 | 496.20 | 72.35× | 0 / 15 |
| TestLtField/invalid/Check | 4.65 | 318.90 | 68.54× | 0 / 10 |
| TestLtField/valid/AllIssues | 5.96 | 185.10 | 31.04× | 0 / 3 |
| TestLtField/valid/Check | 4.63 | 182.80 | 39.46× | 0 / 3 |
| TestLteField/invalid/AllIssues | 6.96 | 508.20 | 73.01× | 0 / 15 |
| TestLteField/invalid/Check | 4.71 | 324.60 | 68.95× | 0 / 10 |
| TestLteField/valid/AllIssues | 5.93 | 181.00 | 30.54× | 0 / 3 |
| TestLteField/valid/Check | 4.62 | 174.50 | 37.76× | 0 / 3 |
| TestMaxValidation/invalid/AllIssues | 6.64 | 451.30 | 67.99× | 0 / 12 |
| TestMaxValidation/invalid/Check | 4.56 | 230.70 | 50.61× | 0 / 7 |
| TestMaxValidation/valid/AllIssues | 5.75 | 104.80 | 18.22× | 0 / 1 |
| TestMaxValidation/valid/Check | 4.61 | 93.09 | 20.21× | 0 / 1 |
| TestMinMaxValidation/invalid/AllIssues | 6.78 | 464.70 | 68.56× | 0 / 12 |
| TestMinMaxValidation/invalid/Check | 4.66 | 243.90 | 52.36× | 0 / 7 |
| TestMinMaxValidation/valid/AllIssues | 5.87 | 121.30 | 20.67× | 0 / 1 |
| TestMinMaxValidation/valid/Check | 4.65 | 117.80 | 25.34× | 0 / 1 |
| TestMinValidation/invalid/AllIssues | 6.55 | 430.50 | 65.73× | 0 / 12 |
| TestMinValidation/invalid/Check | 4.60 | 220.10 | 47.85× | 0 / 7 |
| TestMinValidation/valid/AllIssues | 5.83 | 97.46 | 16.73× | 0 / 1 |
| TestMinValidation/valid/Check | 4.62 | 94.40 | 20.42× | 0 / 1 |
| TestNameNamespace/invalid/AllIssues | 28.28 | 1017.00 | 35.96× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.75 | 600.70 | 126.41× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.47 | 449.50 | 69.47× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.76 | 442.20 | 92.86× | 0 / 12 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.52 | 374.20 | 57.36× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.51 | 177.00 | 39.25× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.47 | 119.00 | 21.74× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.54 | 113.90 | 25.09× | 0 / 1 |
| TestOmitZero/invalid/AllIssues | 8.78 | 498.50 | 56.79× | 0 / 14 |
| TestOmitZero/invalid/Check | 6.91 | 297.00 | 42.98× | 0 / 9 |
| TestOmitZero/valid/AllIssues | 18.71 | 150.70 | 8.05× | 0 / 1 |
| TestOmitZero/valid/Check | 17.79 | 145.80 | 8.20× | 0 / 1 |
| TestOmitZeroWithSlices/invalid/AllIssues | 6.64 | 395.30 | 59.54× | 0 / 12 |
| TestOmitZeroWithSlices/invalid/Check | 4.60 | 244.10 | 53.07× | 0 / 7 |
| TestOmitZeroWithSlices/valid/AllIssues | 5.77 | 107.20 | 18.59× | 0 / 1 |
| TestOmitZeroWithSlices/valid/Check | 4.60 | 103.00 | 22.41× | 0 / 1 |
| TestPointerAndOmitEmpty/invalid/AllIssues | 6.67 | 464.50 | 69.66× | 0 / 13 |
| TestPointerAndOmitEmpty/invalid/Check | 4.74 | 263.50 | 55.59× | 0 / 8 |
| TestPointerAndOmitEmpty/valid/AllIssues | 5.53 | 56.17 | 10.16× | 0 / 0 |
| TestPointerAndOmitEmpty/valid/Check | 4.50 | 49.75 | 11.04× | 0 / 0 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.55 | 115.00 | 20.72× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.51 | 111.10 | 24.61× | 0 / 2 |
| TestRequiredPtr/invalid/AllIssues | 6.65 | 357.90 | 53.80× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.63 | 205.60 | 44.39× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.74 | 86.71 | 15.10× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.61 | 80.07 | 17.37× | 0 / 1 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.58 | 459.00 | 69.81× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.74 | 268.50 | 56.66× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.53 | 137.80 | 24.91× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.56 | 134.50 | 29.50× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.36 | 460.00 | 72.28× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.51 | 260.20 | 57.69× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.65 | 139.80 | 24.75× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.65 | 134.20 | 28.87× | 0 / 3 |
| TestStructFloat64Validation/invalid/AllIssues | 9.37 | 2203.00 | 235.09× | 0 / 66 |
| TestStructFloat64Validation/invalid/Check | 4.53 | 1123.00 | 247.90× | 0 / 36 |
| TestStructFloat64Validation/valid/AllIssues | 6.21 | 360.60 | 58.03× | 0 / 7 |
| TestStructFloat64Validation/valid/Check | 4.84 | 353.90 | 73.06× | 0 / 7 |
| TestStructInt32Validation/invalid/AllIssues | 11.58 | 3419.00 | 295.25× | 0 / 106 |
| TestStructInt32Validation/invalid/Check | 4.53 | 1719.00 | 379.81× | 0 / 56 |
| TestStructInt32Validation/valid/AllIssues | 6.26 | 458.90 | 73.33× | 0 / 10 |
| TestStructInt32Validation/valid/Check | 4.72 | 456.80 | 96.80× | 0 / 10 |
| TestStructSliceValidation/invalid/AllIssues | 9.17 | 2245.00 | 244.79× | 0 / 65 |
| TestStructSliceValidation/invalid/Check | 4.49 | 1160.00 | 258.29× | 0 / 35 |
| TestStructSliceValidation/valid/AllIssues | 6.11 | 343.50 | 56.24× | 0 / 6 |
| TestStructSliceValidation/valid/Check | 4.69 | 342.70 | 73.02× | 0 / 6 |
| TestTranslations/invalid/AllIssues | 7.68 | 419.00 | 54.55× | 0 / 12 |
| TestTranslations/invalid/Check | 5.51 | 220.60 | 40.07× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.67 | 511.80 | 76.73× | 0 / 13 |
| TestValuerInterface/invalid/Check | 4.68 | 271.50 | 57.95× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.84 | 216.30 | 37.06× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.70 | 213.20 | 45.37× | 0 / 3 |

## Duration rules

These rows contain only scalar or scalar-pointer time.Duration inputs. Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. Preparation, duration parsing and generation are outside timing.

| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| eq/invalid/AllIssues | 6.68 | 179.80 | 26.93× | 0 / 3 |
| eq/invalid/Check | 4.68 | 160.90 | 34.37× | 0 / 3 |
| eq/valid/AllIssues | 5.73 | 54.30 | 9.48× | 0 / 0 |
| eq/valid/Check | 4.65 | 50.05 | 10.77× | 0 / 0 |
| eqfield/invalid/AllIssues | 6.71 | 174.60 | 26.03× | 0 / 3 |
| eqfield/invalid/Check | 4.61 | 156.60 | 33.98× | 0 / 3 |
| eqfield/valid/AllIssues | 5.78 | 52.09 | 9.02× | 0 / 0 |
| eqfield/valid/Check | 4.66 | 47.06 | 10.09× | 0 / 0 |
| gt/invalid/AllIssues | 6.60 | 178.50 | 27.04× | 0 / 3 |
| gt/invalid/Check | 4.67 | 159.50 | 34.18× | 0 / 3 |
| gt/valid/AllIssues | 6.00 | 53.93 | 8.98× | 0 / 0 |
| gt/valid/Check | 4.75 | 49.60 | 10.44× | 0 / 0 |
| gte/invalid/AllIssues | 6.64 | 180.20 | 27.15× | 0 / 3 |
| gte/invalid/Check | 4.63 | 162.80 | 35.12× | 0 / 3 |
| gte/valid/AllIssues | 5.76 | 72.57 | 12.59× | 0 / 0 |
| gte/valid/Check | 4.62 | 68.18 | 14.77× | 0 / 0 |
| gtefield/invalid/AllIssues | 6.48 | 175.30 | 27.04× | 0 / 3 |
| gtefield/invalid/Check | 4.61 | 154.90 | 33.57× | 0 / 3 |
| gtefield/valid/AllIssues | 5.73 | 51.48 | 8.99× | 0 / 0 |
| gtefield/valid/Check | 4.63 | 46.73 | 10.08× | 0 / 0 |
| gtfield/invalid/AllIssues | 6.59 | 177.40 | 26.92× | 0 / 3 |
| gtfield/invalid/Check | 4.62 | 153.90 | 33.34× | 0 / 3 |
| gtfield/valid/AllIssues | 5.75 | 51.67 | 8.98× | 0 / 0 |
| gtfield/valid/Check | 4.65 | 47.19 | 10.16× | 0 / 0 |
| len/invalid/AllIssues | 6.60 | 181.30 | 27.47× | 0 / 3 |
| len/invalid/Check | 4.62 | 157.00 | 33.98× | 0 / 3 |
| len/valid/AllIssues | 5.74 | 53.90 | 9.39× | 0 / 0 |
| len/valid/Check | 4.66 | 49.25 | 10.56× | 0 / 0 |
| lt/invalid/AllIssues | 6.69 | 184.90 | 27.64× | 0 / 3 |
| lt/invalid/Check | 4.66 | 166.60 | 35.75× | 0 / 3 |
| lt/valid/AllIssues | 5.74 | 62.70 | 10.93× | 0 / 0 |
| lt/valid/Check | 4.65 | 58.45 | 12.58× | 0 / 0 |
| lte/invalid/AllIssues | 6.71 | 186.60 | 27.81× | 0 / 3 |
| lte/invalid/Check | 4.63 | 167.20 | 36.08× | 0 / 3 |
| lte/valid/AllIssues | 5.75 | 63.80 | 11.10× | 0 / 0 |
| lte/valid/Check | 4.63 | 58.74 | 12.67× | 0 / 0 |
| ltefield/invalid/AllIssues | 6.59 | 176.10 | 26.72× | 0 / 3 |
| ltefield/invalid/Check | 4.62 | 157.00 | 33.96× | 0 / 3 |
| ltefield/valid/AllIssues | 5.75 | 50.96 | 8.87× | 0 / 0 |
| ltefield/valid/Check | 4.65 | 46.81 | 10.07× | 0 / 0 |
| ltfield/invalid/AllIssues | 6.62 | 178.20 | 26.90× | 0 / 3 |
| ltfield/invalid/Check | 4.62 | 155.30 | 33.61× | 0 / 3 |
| ltfield/valid/AllIssues | 5.83 | 51.51 | 8.83× | 0 / 0 |
| ltfield/valid/Check | 4.66 | 46.72 | 10.02× | 0 / 0 |
| max/invalid/AllIssues | 6.68 | 191.50 | 28.66× | 0 / 3 |
| max/invalid/Check | 4.62 | 169.40 | 36.65× | 0 / 3 |
| max/valid/AllIssues | 5.68 | 64.98 | 11.44× | 0 / 0 |
| max/valid/Check | 4.63 | 61.32 | 13.24× | 0 / 0 |
| min/invalid/AllIssues | 6.65 | 192.00 | 28.88× | 0 / 3 |
| min/invalid/Check | 4.62 | 170.50 | 36.90× | 0 / 3 |
| min/valid/AllIssues | 6.33 | 65.97 | 10.41× | 0 / 0 |
| min/valid/Check | 4.62 | 62.44 | 13.51× | 0 / 0 |
| ne/invalid/AllIssues | 6.65 | 176.60 | 26.55× | 0 / 3 |
| ne/invalid/Check | 4.59 | 157.00 | 34.19× | 0 / 3 |
| ne/valid/AllIssues | 5.73 | 54.71 | 9.54× | 0 / 0 |
| ne/valid/Check | 4.64 | 50.48 | 10.88× | 0 / 0 |
| nefield/invalid/AllIssues | 6.57 | 175.70 | 26.74× | 0 / 3 |
| nefield/invalid/Check | 4.63 | 155.00 | 33.47× | 0 / 3 |
| nefield/valid/AllIssues | 5.76 | 52.26 | 9.07× | 0 / 0 |
| nefield/valid/Check | 4.64 | 48.07 | 10.36× | 0 / 0 |
| omitempty/valid/AllIssues | 5.80 | 45.94 | 7.92× | 0 / 0 |
| omitempty/valid/Check | 4.62 | 41.32 | 8.95× | 0 / 0 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Duration timings are in the separate table above. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.49× / — | 3.07× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 19.11× / 41.41× | 17.25× / 33.73× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 18.97× / 37.68× | 19.25× / 31.24× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 7.01× / 12.53× | 6.84× / 12.98× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.60× / 15.88× | 4.75× / 15.48× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 21.17× / 37.76× | 20.70× / 29.81× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.25× / 5.57× | 6.62× / 5.63× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.87× / 21.67× | 5.72× / 20.81× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.75× / 6.68× | 3.52× / 7.53× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.95× / 39.70× | 7.99× / 31.30× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 2 / 25 | 0 | 52.03× / 78.14× | 40.27× / 18.80× | Slices, including nested structs and scalar pointers. No map keys or arrays. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.13× / 1.63× | 4.16× / 1.66× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.27× / 30.35× | 7.68× / 25.77× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 8.08× / 30.07× | 7.80× / 24.90× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 15 / 19 | 0 | 9.61× / 32.53× | 8.61× / 25.83× | Supported scalar equality; length for slices. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqfield | eqfield | Supported subset | 11 / 12 | 0 | 10.35× / — | 9.23× / — | Same-type scalar siblings, including scalar pointers. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | — | Unsupported | 0 / 15 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_unless | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_with | — | Unsupported | 0 / 24 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_with_all | — | Unsupported | 0 / 24 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_without | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_without_all | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.07× / 22.02× | 5.88× / 20.32× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.21× / 14.94× | 2.40× / 13.89× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 24 / 72 | 0 | 8.94× / 228.14× | 8.15× / 14.65× | Numeric or rune/slice length comparison. |
| gtcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gte | gte | Supported subset | 20 / 16 | 1 | 12.60× / 34.47× | 11.01× / 27.52× | Numeric or rune/slice length comparison. |
| gtecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gtefield | gtefield | Supported subset | 13 / 17 | 0 | 10.44× / 34.13× | 9.28× / 26.91× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| gtfield | gtfield | Supported subset | 13 / 18 | 0 | 10.60× / 34.50× | 9.39× / 26.99× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.39× / 43.89× | 19.39× / 41.24× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.26× / 3.23× | 3.28× / 3.33× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.31× / 17.01× | 3.61× / 17.45× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.85× / 6.91× | 1.93× / 6.88× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 30 / 22 | 1 | 9.47× / 36.60× | 8.43× / 20.92× | Numeric equality or rune/slice length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.95× / 28.45× | 6.61× / 23.80× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 13 / 12 | 0 | 8.50× / 30.76× | 7.82× / 25.17× | Numeric or rune/slice length comparison. |
| ltcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lte | lte | Supported subset | 20 / 14 | 1 | 12.08× / 33.98× | 10.43× / 27.38× | Numeric or rune/slice length comparison. |
| ltecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ltefield | ltefield | Supported subset | 13 / 17 | 0 | 10.54× / 33.60× | 9.23× / 27.04× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| ltfield | ltfield | Supported subset | 13 / 16 | 0 | 10.58× / 34.97× | 9.39× / 27.06× | Same-type numeric or duration siblings. No string length or time.Time comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 44 / 6 | 0 | 10.08× / 30.64× | 9.02× / 26.83× | Numeric, exact duration, or rune/slice length bounds. No time.Time, maps or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 110 / 16 | 11 | 4.55× / 27.72× | 4.54× / 24.01× | Numeric, exact duration, or rune/slice length bounds. No time.Time, maps or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 13 / 2 | 0 | 9.96× / 34.05× | 8.66× / 26.61× | Supported scalar inequality; length for slices. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nefield | nefield | Supported subset | 11 / 10 | 0 | 10.68× / — | 9.69× / — | Same-type scalar siblings, including scalar pointers. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.30× / 38.15× | 12.84× / 30.46× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.55× / 33.96× | 14.52× / 28.87× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | omitempty | Supported subset | 128 / 36 | 0 | 7.22× / 40.92× | 6.64× / 33.11× | Zero scalars or nil slices/pointers skip later checks. Non-nil scalar pointers and empty non-nil slices stay present. No value structs. |
| omitnil | omitnil | Supported subset | 10 / 0 | 2 | 4.21× / — | 4.48× / — | Nil slices/pointers skip later checks. Value scalars and value structs are unchanged. |
| omitzero | omitzero | Supported subset | 12 / 4 | 0 | 6.79× / 37.05× | 7.08× / 29.33× | Zero scalars, nil/zero scalar pointers and empty slices skip later checks. No value structs or struct pointers. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.90× / 33.63× | 8.86× / 26.34× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.57× / 39.87× | 18.71× / 32.07× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 165 / 168 | 2 | 14.19× / 35.43× | 11.77× / 27.51× | Supported scalars, slices, scalar pointers and struct pointers. Empty-slice policy differs. |
| required_if | — | Unsupported | 0 / 54 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| required_unless | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| required_with | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| required_with_all | — | Unsupported | 0 / 15 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| required_without | — | Unsupported | 0 / 29 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| required_without_all | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgb | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| rgba | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd128 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ripemd160 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| semver | — | Unsupported | 0 / 47 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha256 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha384 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| sha512 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| skip_unless | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| slug | slug | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo lowercase ASCII letters/digits with single internal hyphens. |
| spicedb | — | Unsupported | 0 / 37 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ssn | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.81× / 31.87× | 8.02× / 25.60× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.27× / 31.59× | 7.64× / 25.74× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 4 / 65 | 0 | 20.20× / 36.31× | 17.42× / 29.74× | Slices of string, int, int64, time.Duration or bool. No maps, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.87× / 28.65× | 6.76× / 24.07× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.93× / 22.28× | 10.89× / 21.63× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.06× / 21.91× | 11.07× / 21.70× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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
| email | 152.70 | 4.16× | 3 | False |
| http_url | 116.20 | 3.28× | 0 | False |
| alphaunicode | 41.43 | 4.75× | 0 | False |
| ipv6 | 39.78 | 1.93× | 0 | False |
| alphanumunicode | 29.22 | 6.84× | 0 | False |
| excludesall | 24.52 | 2.40× | 0 | False |
| omitnil | 20.70 | 4.48× | 0 | False |
| uuid4_rfc4122 | 20.70 | 11.07× | 0 | False |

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
  --current-label 'Omission controls' \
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
| TestRequiredIf | 0 | 0 | 4 | 0 | 22 |
| TestRequiredIfDuplicateParams | 0 | 0 | 0 | 0 | 4 |
| TestRequiredUnless | 0 | 0 | 6 | 0 | 33 |
| TestSkipUnless | 0 | 0 | 6 | 0 | 26 |
| TestRequiredWith | 0 | 0 | 4 | 0 | 18 |
| TestExcludedWith | 0 | 0 | 6 | 0 | 27 |
| TestExcludedWithout | 0 | 0 | 6 | 0 | 25 |
| TestExcludedWithAll | 0 | 0 | 6 | 0 | 27 |
| TestExcludedWithoutAll | 0 | 0 | 6 | 0 | 25 |
| TestRequiredWithAll | 0 | 0 | 4 | 0 | 17 |
| TestRequiredWithout | 0 | 0 | 1 | 4 | 28 |
| TestRequiredWithoutAll | 0 | 0 | 2 | 0 | 15 |
| TestExcludedIf | 0 | 0 | 12 | 0 | 25 |
| TestExcludedUnless | 0 | 0 | 7 | 0 | 17 |
| TestLookup | 0 | 0 | 0 | 0 | 3 |
| TestAbilityToValidateNils | 0 | 0 | 0 | 0 | 2 |
| TestRequiredWithoutPointers | 0 | 0 | 0 | 0 | 6 |
| TestRequiredWithoutAllPointers | 0 | 0 | 0 | 0 | 6 |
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
| TestNestedStructValidation | 0 | 0 | 0 | 0 | 29 |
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
