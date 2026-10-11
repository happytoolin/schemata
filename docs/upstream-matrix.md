# Upstream validator support and speed matrix

Recorded 2026-10-11. Upstream: go-playground/validator v10.30.5.

The adapter runs **680 cases across 47 upstream tag names** from 71 of the 290 main test functions. All 290 main upstream test functions passed during capture. The capture records 2844 executed validation calls, including expected panics and unsupported APIs. Calls occur in 280 main test functions and two callback helpers. Some tests only check configuration or error metadata and make no validation call.

| Case source | Runnable cases | Tracked entries | Meaning |
|---|---:|---:|---|
| Variable calls | 242 | 2175 | Actual upstream Var/VarWithValue inputs, including context variants. |
| Complete structs | 78 | 669 | All assertions on the captured struct must be transferable. |
| Field groups | 177 | 1052 | Captured field value and full field tag; replayed through the peer field API. |
| Individual rules | 183 | 405 | One rule from a combined tag, with the captured value and source tag retained. |

Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. They do not establish support for the original combined tag, omission directive, or complete struct. Unsupported complete cases remain blocked in the inventory even when their individual rules can run. These counts do not claim complete upstream compatibility.

**658 runnable cases agree on acceptance.** 22 cases have fixed acceptance differences. 1 further case has a fixed error-list difference. A new difference fails the tests. There are also 29 local core cases, outside these counts.

## Method

The source snapshot contains the unmodified upstream module, fixtures and MIT license. The manifest pins the module version, module checksum and file SHA-256 hashes. The capture command copies it to a temporary directory and instruments validation calls in the main test file. The original assertions, input evaluation order and expected panics remain active. The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. The saved capture pins its own checksum, source manifest and recorder code. Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. Reflection is confined to the test-only recorder and the peer library. Velo uses generated typed models.

The importer attempts complete structs, variable calls, field groups and isolated rules. It rejects unsupported types, rules, OR assertions and APIs with a reason. It does not strip unsupported assertions to make a complete struct appear compatible. Partial/filtered struct APIs, custom callbacks, runtime registration and omission directives remain feature gaps. Whole-struct acceptance preserves the recorded required-struct option. Independent field/rule checks use Var or VarWithValue and preserve sibling values. Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.

Complete upstream structs have a separate timing table by source function. Individual rule groups use variable calls and derived field/rule cases. Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. Check compares boolean acceptance; the peer still constructs its normal errors on failure. AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. No JSON decoding, generation, I/O or compilation is timed.

Each result is the median of five serial 100ms samples with one Go execution thread. Engine order alternates by round. The raw log records the CPU, Go version and platform. The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. An empty cell means that this corpus has no equivalent timed case in that state.

## Local core behavior

This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, all Velo result modes, first-error order, issue limits and preservation of existing destination entries. The empty case measures an API call with no field assertions. It cannot predict complete-request speed.

| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| dive/invalid | 21.00 | 505.80 | 24.09× | 1 / 19 |
| dive/valid | 2.80 | 331.90 | 118.54× | 0 / 11 |
| empty | 1.88 | 31.84 | 16.94× | 0 / 0 |
| integer_bounds/high | 2.31 | 249.20 | 108.02× | 0 / 8 |
| integer_bounds/low | 2.29 | 232.30 | 101.26× | 0 / 8 |
| integer_bounds/valid | 1.88 | 90.34 | 48.00× | 0 / 1 |
| length/invalid | 3.81 | 238.20 | 62.47× | 0 / 8 |
| length/valid | 5.22 | 83.80 | 16.07× | 0 / 1 |
| multiple_rules/valid | 4.36 | 143.60 | 32.96× | 0 / 1 |
| nested/invalid | 3.79 | 650.60 | 171.53× | 0 / 21 |
| nested/nil | 2.39 | 188.30 | 78.79× | 0 / 6 |
| nested/valid | 2.28 | 315.20 | 138.19× | 0 / 8 |
| required_pointers/nil | 3.56 | 479.30 | 134.63× | 0 / 16 |
| required_pointers/zero | 2.03 | 197.70 | 97.44× | 0 / 6 |
| required_slice/nil | 2.49 | 235.10 | 94.57× | 0 / 8 |
| required_slice/valid | 1.89 | 80.06 | 42.32× | 0 / 1 |
| required_values/invalid | 3.54 | 585.50 | 165.44× | 0 / 22 |
| required_values/valid | 2.02 | 149.30 | 73.98× | 0 / 3 |
| siblings/invalid | 2.45 | 305.10 | 124.73× | 0 / 11 |
| siblings/valid | 1.90 | 159.90 | 84.29× | 0 / 4 |
| slice_bounds/empty | 2.31 | 248.90 | 107.66× | 0 / 8 |
| slice_bounds/long | 2.31 | 261.40 | 113.06× | 0 / 8 |
| slice_bounds/valid | 1.92 | 103.80 | 53.98× | 0 / 1 |
| string_bounds/empty | 3.54 | 240.40 | 68.01× | 0 / 8 |
| string_bounds/long | 6.56 | 267.00 | 40.68× | 0 / 8 |
| string_bounds/valid | 4.84 | 102.00 | 21.06× | 0 / 1 |

## Complete upstream structs

Each row groups complete captured struct inputs from one source function and acceptance state. All assertions must transfer, and both engines must return the same normalized issue list. The Check result measures acceptance. AllIssues includes peer issue conversion.

| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |
|---|---:|---:|---:|---:|
| TestAnonymousSameStructDifferentTags/invalid/AllIssues | 6.54 | 416.50 | 63.67× | 0 / 14 |
| TestAnonymousSameStructDifferentTags/invalid/Check | 4.55 | 255.90 | 56.25× | 0 / 8 |
| TestArrayDiveValidation/invalid/AllIssues | 108.80 | 2279.00 | 20.95× | 3 / 65 |
| TestArrayDiveValidation/invalid/Check | 4.94 | 1399.00 | 283.26× | 0 / 44 |
| TestArrayStructNamespace/invalid/AllIssues | 25.02 | 810.20 | 32.38× | 1 / 24 |
| TestArrayStructNamespace/invalid/Check | 4.77 | 520.60 | 109.09× | 0 / 16 |
| TestBoolEqual/invalid/AllIssues | 6.51 | 349.50 | 53.69× | 0 / 12 |
| TestBoolEqual/invalid/Check | 4.53 | 196.60 | 43.39× | 0 / 7 |
| TestBoolEqual/valid/AllIssues | 5.61 | 70.50 | 12.56× | 0 / 1 |
| TestBoolEqual/valid/Check | 4.54 | 63.96 | 14.09× | 0 / 1 |
| TestChangeTag/invalid/AllIssues | 7.69 | 367.20 | 47.78× | 0 / 12 |
| TestChangeTag/invalid/Check | 5.56 | 212.50 | 38.21× | 0 / 7 |
| TestChangeTag/valid/AllIssues | 7.06 | 95.65 | 13.54× | 0 / 1 |
| TestChangeTag/valid/Check | 5.65 | 91.14 | 16.13× | 0 / 1 |
| TestContainsAnyValidation/invalid/AllIssues | 25.41 | 427.10 | 16.81× | 0 / 14 |
| TestContainsAnyValidation/invalid/Check | 24.54 | 278.30 | 11.34× | 0 / 9 |
| TestContainsAnyValidation/valid/AllIssues | 15.68 | 155.00 | 9.89× | 0 / 3 |
| TestContainsAnyValidation/valid/Check | 15.00 | 147.60 | 9.84× | 0 / 3 |
| TestContainsValidation/invalid/AllIssues | 7.90 | 408.70 | 51.71× | 0 / 14 |
| TestContainsValidation/invalid/Check | 6.36 | 258.40 | 40.64× | 0 / 9 |
| TestContainsValidation/valid/AllIssues | 7.61 | 139.20 | 18.29× | 0 / 3 |
| TestContainsValidation/valid/Check | 6.65 | 132.40 | 19.92× | 0 / 3 |
| TestCustomFieldName/invalid/AllIssues | 8.11 | 1221.00 | 150.63× | 0 / 44 |
| TestCustomFieldName/invalid/Check | 4.64 | 666.00 | 143.47× | 0 / 24 |
| TestEndsNotWithValidation/invalid/AllIssues | 6.61 | 431.50 | 65.31× | 0 / 14 |
| TestEndsNotWithValidation/invalid/Check | 4.91 | 258.10 | 52.54× | 0 / 9 |
| TestEndsNotWithValidation/valid/AllIssues | 5.69 | 136.10 | 23.91× | 0 / 3 |
| TestEndsNotWithValidation/valid/Check | 4.73 | 132.70 | 28.08× | 0 / 3 |
| TestEndsWithValidation/invalid/AllIssues | 6.50 | 403.60 | 62.14× | 0 / 14 |
| TestEndsWithValidation/invalid/Check | 4.84 | 256.10 | 52.90× | 0 / 9 |
| TestEndsWithValidation/valid/AllIssues | 5.72 | 137.60 | 24.04× | 0 / 3 |
| TestEndsWithValidation/valid/Check | 4.79 | 131.80 | 27.52× | 0 / 3 |
| TestExcludesAllValidation/invalid/AllIssues | 18.01 | 422.70 | 23.47× | 0 / 14 |
| TestExcludesAllValidation/invalid/Check | 14.15 | 274.70 | 19.41× | 0 / 9 |
| TestExcludesAllValidation/valid/AllIssues | 24.75 | 157.70 | 6.37× | 0 / 3 |
| TestExcludesAllValidation/valid/Check | 24.56 | 150.50 | 6.13× | 0 / 3 |
| TestExcludesValidation/invalid/AllIssues | 7.87 | 411.90 | 52.33× | 0 / 14 |
| TestExcludesValidation/invalid/Check | 6.68 | 256.60 | 38.41× | 0 / 9 |
| TestExcludesValidation/valid/AllIssues | 7.65 | 137.90 | 18.03× | 0 / 3 |
| TestExcludesValidation/valid/Check | 6.40 | 132.30 | 20.66× | 0 / 3 |
| TestExistsValidation/invalid/AllIssues | 6.34 | 371.50 | 58.58× | 0 / 10 |
| TestExistsValidation/invalid/Check | 4.47 | 165.10 | 36.95× | 0 / 5 |
| TestExistsValidation/valid/AllIssues | 5.57 | 84.76 | 15.23× | 0 / 2 |
| TestExistsValidation/valid/Check | 4.57 | 80.84 | 17.70× | 0 / 2 |
| TestGtField/invalid/AllIssues | 7.07 | 464.20 | 65.70× | 0 / 15 |
| TestGtField/invalid/Check | 4.67 | 318.70 | 68.17× | 0 / 10 |
| TestGtField/valid/AllIssues | 6.23 | 199.10 | 31.97× | 0 / 4 |
| TestGtField/valid/Check | 4.67 | 190.90 | 40.90× | 0 / 4 |
| TestGteField/invalid/AllIssues | 7.16 | 477.80 | 66.70× | 0 / 15 |
| TestGteField/invalid/Check | 4.67 | 322.50 | 69.06× | 0 / 10 |
| TestGteField/valid/AllIssues | 6.28 | 203.00 | 32.35× | 0 / 4 |
| TestGteField/valid/Check | 4.65 | 192.80 | 41.50× | 0 / 4 |
| TestInterfaceErrValidation/invalid/AllIssues | 190.90 | 3761.00 | 19.70× | 6 / 109 |
| TestInterfaceErrValidation/invalid/Check | 4.75 | 2232.00 | 469.70× | 0 / 73 |
| TestInterfaceErrValidation/valid/AllIssues | 5.21 | 129.50 | 24.87× | 0 / 3 |
| TestInterfaceErrValidation/valid/Check | 4.39 | 125.50 | 28.56× | 0 / 3 |
| TestLtField/invalid/AllIssues | 7.06 | 465.90 | 66.00× | 0 / 15 |
| TestLtField/invalid/Check | 4.76 | 320.70 | 67.33× | 0 / 10 |
| TestLtField/valid/AllIssues | 6.33 | 199.20 | 31.49× | 0 / 4 |
| TestLtField/valid/Check | 4.67 | 196.20 | 41.99× | 0 / 4 |
| TestLteField/invalid/AllIssues | 7.11 | 474.90 | 66.77× | 0 / 15 |
| TestLteField/invalid/Check | 4.72 | 323.40 | 68.50× | 0 / 10 |
| TestLteField/valid/AllIssues | 6.41 | 200.40 | 31.28× | 0 / 4 |
| TestLteField/valid/Check | 4.67 | 192.80 | 41.25× | 0 / 4 |
| TestNameNamespace/invalid/AllIssues | 27.33 | 973.80 | 35.63× | 1 / 27 |
| TestNameNamespace/invalid/Check | 4.78 | 580.60 | 121.39× | 0 / 18 |
| TestNameNamespace/valid/AllIssues | 6.61 | 443.50 | 67.11× | 0 / 12 |
| TestNameNamespace/valid/Check | 4.87 | 436.60 | 89.71× | 0 / 12 |
| TestNilStructPointerValidation/invalid/AllIssues | 6.45 | 361.50 | 56.06× | 0 / 10 |
| TestNilStructPointerValidation/invalid/Check | 4.57 | 170.50 | 37.35× | 0 / 5 |
| TestNilStructPointerValidation/valid/AllIssues | 5.49 | 114.50 | 20.84× | 0 / 1 |
| TestNilStructPointerValidation/valid/Check | 4.63 | 108.70 | 23.50× | 0 / 1 |
| TestRegisterStructValidationMapRules/valid/AllIssues | 5.58 | 115.40 | 20.69× | 0 / 2 |
| TestRegisterStructValidationMapRules/valid/Check | 4.53 | 109.20 | 24.13× | 0 / 2 |
| TestRequiredPtr/invalid/AllIssues | 6.70 | 354.00 | 52.80× | 0 / 11 |
| TestRequiredPtr/invalid/Check | 4.61 | 197.20 | 42.81× | 0 / 6 |
| TestRequiredPtr/valid/AllIssues | 5.85 | 85.20 | 14.57× | 0 / 1 |
| TestRequiredPtr/valid/Check | 4.62 | 77.73 | 16.82× | 0 / 1 |
| TestStartsNotWithValidation/invalid/AllIssues | 6.55 | 452.30 | 69.05× | 0 / 14 |
| TestStartsNotWithValidation/invalid/Check | 4.72 | 256.60 | 54.32× | 0 / 9 |
| TestStartsNotWithValidation/valid/AllIssues | 5.52 | 136.60 | 24.73× | 0 / 3 |
| TestStartsNotWithValidation/valid/Check | 4.54 | 132.00 | 29.11× | 0 / 3 |
| TestStartsWithValidation/invalid/AllIssues | 6.58 | 442.40 | 67.29× | 0 / 14 |
| TestStartsWithValidation/invalid/Check | 4.59 | 260.30 | 56.70× | 0 / 9 |
| TestStartsWithValidation/valid/AllIssues | 5.58 | 137.00 | 24.54× | 0 / 3 |
| TestStartsWithValidation/valid/Check | 4.72 | 134.40 | 28.47× | 0 / 3 |
| TestTranslations/invalid/AllIssues | 7.56 | 404.40 | 53.47× | 0 / 12 |
| TestTranslations/invalid/Check | 5.54 | 215.60 | 38.92× | 0 / 7 |
| TestValuerInterface/invalid/AllIssues | 6.73 | 497.10 | 73.85× | 0 / 13 |
| TestValuerInterface/invalid/Check | 4.68 | 261.60 | 55.89× | 0 / 7 |
| TestValuerInterface/valid/AllIssues | 5.87 | 207.70 | 35.40× | 0 / 3 |
| TestValuerInterface/valid/Check | 4.69 | 206.10 | 43.94× | 0 / 3 |

## Rule matrix

A supported subset describes Velo's model and rule scope. Agreement on replayed values does not prove complete semantic equivalence. Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.

| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |
|---|---|---|---:|---:|---:|---:|---|
| - | - | Supported subset | 1 / 0 | 0 | 2.54× / — | 3.02× / — | Skips a field. No validation work is done for that field. |
| alpha | alpha | Supported subset | 5 / 1 | 0 | 18.43× / 39.31× | 16.58× / 32.81× | Strings and non-nil string pointers. See the Velo contract. |
| alphanum | alphanum | Supported subset | 2 / 1 | 0 | 19.11× / 35.93× | 18.73× / 30.99× | Strings and non-nil string pointers. See the Velo contract. |
| alphanumspace | — | Unsupported | 0 / 14 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphanumunicode | alphanumunicode | Supported subset | 12 / 0 | 0 | 6.91× / 12.69× | 6.81× / 12.90× | Strings and non-nil string pointers. See the Velo contract. |
| alphaspace | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| alphaunicode | alphaunicode | Supported subset | 11 / 0 | 0 | 4.62× / 15.73× | 4.72× / 15.66× | Strings and non-nil string pointers. See the Velo contract. |
| ascii | ascii | Supported subset | 10 / 2 | 0 | 20.57× / 36.77× | 20.51× / 29.65× | Strings and non-nil string pointers. See the Velo contract. |
| ascii_alnum | ascii_alnum | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo ASCII letters/digits rule; empty input passes. |
| base32 | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64 | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64rawurl | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| base64url | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_language_tag | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bcp47_strict_language_tag | — | Unsupported | 0 / 66 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| bic_iso_9362_2014 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| boolean | boolean | Supported subset | 8 / 2 | 0 | 7.11× / 5.64× | 6.51× / 5.58× | Strings and non-nil string pointers. See the Velo contract. |
| btc_addr | — | Unsupported | 0 / 79 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| btc_addr_bech32 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidr | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv4 | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cidrv6 | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cmyk | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| contains | contains | Supported subset | 4 / 0 | 0 | 5.82× / 21.45× | 5.79× / 20.89× | Strings and non-nil string pointers. See the Velo contract. |
| containsany | containsany | Supported subset | 4 / 0 | 0 | 3.70× / 6.53× | 3.38× / 7.21× | Strings and non-nil string pointers. See the Velo contract. |
| containsrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| credit_card | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cron | — | Unsupported | 0 / 17 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| cve | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| datauri | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| date | date | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping. |
| datetime | date / datetime | Mapped subset | 2 / 1 | 0 | 7.76× / 38.62× | 7.36× / 30.55× | Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout. |
| dir | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dirpath | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| dive | dive | Supported subset | 2 / 25 | 0 | 51.42× / 74.98× | 39.36× / 18.62× | Slices, including nested structs and scalar pointers. No map keys or arrays. |
| dns_rfc1035_label | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| e164 | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ein | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| email | email | Supported subset | 17 / 1 | 3 | 4.30× / 1.66× | 4.31× / 1.66× | Velo follows its documented net/mail contract. Three copied cases differ. |
| endkeys | — | Unsupported | 0 / 1 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| endsnotwith | endsnotwith | Supported subset | 4 / 0 | 0 | 8.18× / 29.24× | 7.78× / 25.18× | Strings and non-nil string pointers. See the Velo contract. |
| endswith | endswith | Supported subset | 4 / 0 | 0 | 7.91× / 28.52× | 7.57× / 24.46× | Strings and non-nil string pointers. See the Velo contract. |
| eq | eq | Supported subset | 7 / 27 | 0 | 9.55× / 31.54× | 8.50× / 25.50× | Supported scalar equality; length for slices. |
| eq_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqcsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eqfield | eqfield | Supported subset | 4 / 19 | 0 | 10.05× / — | 9.08× / — | Same-type scalar siblings, including scalar pointers. |
| eth_addr | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eth_addr_checksum | — | Unsupported | 0 / 13 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| eu_country_code | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_if | — | Unsupported | 0 / 15 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_unless | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_with | — | Unsupported | 0 / 24 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_with_all | — | Unsupported | 0 / 24 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_without | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excluded_without_all | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| excludes | excludes | Supported subset | 4 / 0 | 0 | 6.04× / 21.24× | 5.92× / 19.96× | Strings and non-nil string pointers. See the Velo contract. |
| excludesall | excludesall | Supported subset | 5 / 4 | 0 | 2.25× / 14.23× | 2.45× / 13.78× | Strings and non-nil string pointers. See the Velo contract. |
| excludesrune | — | Unsupported | 0 / 4 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldcontains | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| fieldexcludes | — | Unsupported | 0 / 8 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| file | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| filepath | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| finite | finite | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo float64 finiteness rule. |
| fqdn | — | Unsupported | 0 / 25 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gt | gt | Supported subset | 15 / 81 | 0 | 8.86× / 194.93× | 8.11× / 14.54× | Numeric or rune/slice length comparison. |
| gtcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gte | gte | Supported subset | 10 / 26 | 1 | 12.10× / 33.53× | 10.79× / 26.97× | Numeric or rune/slice length comparison. |
| gtecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| gtefield | gtefield | Supported subset | 6 / 24 | 0 | 10.34× / 33.23× | 9.25× / 26.49× | Same-type numeric siblings. No string length or time comparison. |
| gtfield | gtfield | Supported subset | 6 / 25 | 0 | 10.52× / 33.15× | 9.17× / 26.49× | Same-type numeric siblings. No string length or time comparison. |
| hex | hex | Velo rule / different upstream name | 0 / 0 | 0 | — / — | — / — | Velo nonempty ASCII hex digits. Upstream calls this hexadecimal. |
| hexadecimal | hex | Mapped subset | 4 / 1 | 2 | 21.47× / 42.37× | 18.97× / 36.27× | Mapped to hex. Velo rejects 0x and 0X prefixes. |
| hexcolor | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_port | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hostname_rfc1123 | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsl | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| hsla | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| html_encoded | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| http_url | http_url | Supported subset | 42 / 1 | 1 | 3.21× / 3.29× | 3.27× / 3.29× | Velo permits HTTP/HTTPS with a hostname and forbids user credentials. |
| https_url | — | Unsupported | 0 / 43 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| image | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip4_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip6_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ip_addr | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ipv4 | ipv4 | Supported subset | 10 / 0 | 0 | 3.38× / 16.69× | 3.61× / 16.96× | Dotted decimal IPv4 without leading zeros or mapped IPv6. |
| ipv6 | ipv6 | Supported subset | 10 / 0 | 0 | 1.95× / 6.89× | 2.02× / 6.92× | IPv6 without zones or mapped IPv4 addresses. |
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
| len | len | Supported subset | 22 / 30 | 1 | 8.97× / 35.42× | 8.10× / 20.63× | Numeric equality or rune/slice length. Invalid UTF-8 fails. |
| longitude | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lowercase | lowercase | Supported subset | 3 / 1 | 0 | 6.71× / 27.67× | 6.57× / 23.59× | Strings and non-nil string pointers. See the Velo contract. |
| lt | lt | Supported subset | 5 / 20 | 0 | 8.40× / 28.89× | 7.83× / 25.23× | Numeric or rune/slice length comparison. |
| ltcsfield | — | Unsupported | 0 / 22 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| lte | lte | Supported subset | 12 / 22 | 1 | 11.94× / 33.01× | 10.47× / 27.76× | Numeric or rune/slice length comparison. |
| ltecsfield | — | Unsupported | 0 / 28 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ltefield | ltefield | Supported subset | 6 / 24 | 0 | 10.40× / 33.17× | 9.23× / 26.12× | Same-type numeric siblings. No string length or time comparison. |
| ltfield | ltfield | Supported subset | 6 / 23 | 0 | 10.52× / 33.29× | 9.27× / 26.39× | Same-type numeric siblings. No string length or time comparison. |
| luhn_checksum | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mac | — | Unsupported | 0 / 7 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| max | max | Supported subset | 24 / 26 | 0 | 9.80× / 29.71× | 8.73× / 26.00× | Numeric or rune/slice length bounds. No time.Duration, time.Time, maps or unsigned types. |
| md4 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| md5 | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mimetype | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| min | min | Supported subset | 80 / 46 | 11 | 4.60× / 27.10× | 4.41× / 24.24× | Numeric or rune/slice length bounds. No time.Duration, time.Time, maps or unsigned types. |
| mongodb | — | Unsupported | 0 / 6 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| mongodb_connection_string | — | Unsupported | 0 / 23 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| multibyte | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| ne | ne | Supported subset | 5 / 10 | 0 | 9.93× / 33.18× | 8.59× / 26.37× | Supported scalar inequality; length for slices. |
| ne_ignore_case | — | Unsupported | 0 / 3 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| necsfield | — | Unsupported | 0 / 20 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nefield | nefield | Supported subset | 4 / 17 | 0 | 10.73× / — | 9.61× / — | Same-type scalar siblings, including scalar pointers. |
| noneof | — | Unsupported | 0 / 31 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| noneofci | — | Unsupported | 0 / 26 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| nostructlevel | — | Unsupported | 0 / 0 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| number | number | Supported subset | 8 / 1 | 0 | 14.27× / 36.56× | 12.92× / 30.02× | Strings and non-nil string pointers. See the Velo contract. |
| numeric | numeric | Supported subset | 8 / 1 | 0 | 16.51× / 32.52× | 14.26× / 27.79× | Strings and non-nil string pointers. See the Velo contract. |
| omitempty | — | Unsupported | 0 / 164 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| omitnil | — | Unsupported | 0 / 10 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| omitzero | — | Unsupported | 0 / 16 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| oneof | oneof | Supported subset | 7 / 25 | 0 | 9.69× / 32.85× | 8.90× / 25.66× | Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes. |
| oneofci | — | Unsupported | 0 / 32 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| origin | — | Unsupported | 0 / 76 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| port | — | Unsupported | 0 / 30 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2 | — | Unsupported | 0 / 9 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| postcode_iso3166_alpha2_field | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| printascii | printascii | Supported subset | 11 / 2 | 0 | 18.35× / 38.58× | 18.33× / 31.99× | Strings and non-nil string pointers. See the Velo contract. |
| required | required | Supported subset | 165 / 168 | 2 | 14.71× / 34.45× | 11.37× / 25.88× | Supported scalars, slices, scalar pointers and struct pointers. Empty-slice policy differs. |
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
| startsnotwith | startsnotwith | Supported subset | 4 / 0 | 0 | 8.74× / 30.91× | 7.93× / 25.31× | Strings and non-nil string pointers. See the Velo contract. |
| startswith | startswith | Supported subset | 4 / 0 | 0 | 8.24× / 31.22× | 7.60× / 24.45× | Strings and non-nil string pointers. See the Velo contract. |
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
| unique | unique | Supported subset | 4 / 65 | 0 | 20.15× / 34.78× | 17.53× / 29.42× | Slices of string, int, int64 or bool. No maps, arrays or unique=Field. |
| unix_addr | — | Unsupported | 0 / 2 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uppercase | uppercase | Supported subset | 3 / 1 | 0 | 6.75× / 28.98× | 6.73× / 23.42× | Strings and non-nil string pointers. See the Velo contract. |
| uri | — | Unsupported | 0 / 34 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url | — | Unsupported | 0 / 45 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| url_encoded | — | Unsupported | 0 / 11 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc2141 | — | Unsupported | 0 / 42 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| urn_rfc8141 | — | Unsupported | 0 / 44 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid | — | Unsupported | 0 / 12 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid3_rfc4122 | — | Unsupported | 0 / 5 | 0 | — / — | — / — | Velo rejects this assertion or control feature. |
| uuid4 | uuid4 | Supported subset | 6 / 0 | 0 | 10.99× / 21.41× | 10.85× / 20.31× | Canonical version 4 UUID with RFC variant; either hex letter case. |
| uuid4_rfc4122 | uuid4 | Mapped subset | 6 / 0 | 0 | 11.10× / 21.49× | 11.09× / 21.22× | Mapped to uuid4. Only copied canonical test values establish agreement. |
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

Local core tests also fix the empty-slice and invalid UTF-8 length differences. They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.

## Runtime statement coverage

The existing root tests cover **97.04%** of runtime statements. The union with the new upstream and core tests covers **97.04%** (0 additional statements out of 575). Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. New input and contract coverage can add value even when the same statements were already covered.

## Next optimization candidates

The rows below have the largest Velo valid AllIssues time in this corpus. Use them to select a profile target. Confirm the application input mix before changing a helper. Keep the replayed cases, fixed differences and mode parity checks as correctness gates.

| Rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |
|---|---:|---:|---:|---|
| email | 144.90 | 4.31× | 3 | False |
| http_url | 114.50 | 3.27× | 0 | False |
| alphaunicode | 41.37 | 4.72× | 0 | False |
| ipv6 | 39.60 | 2.02× | 0 | False |
| alphanumunicode | 29.30 | 6.81× | 0 | False |
| excludesall | 24.36 | 2.45× | 0 | False |
| uuid4 | 20.71 | 10.85× | 0 | False |
| uuid4_rfc4122 | 20.62 | 11.09× | 0 | False |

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
  --date 2026-10-11
```

The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. CI checks both imported cases and generated validators. Use the JSON matrix for absolute timings, allocations, sample ranges and source hashes. Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.

## Source-function accounting

Imported means replayed input cases from that function. It does not mean the complete function was ported. A zero means no runnable cases were transferred by the current extraction patterns.

| Upstream test function | Var | Struct | Field | Rule | Blocked entries |
|---|---:|---:|---:|---:|---:|
| TestStructLevelInvalidError | 0 | 0 | 0 | 0 | 1 |
| TestNameNamespace | 0 | 2 | 2 | 6 | 0 |
| TestBlankTagNameFuncOmitsNamespace | 0 | 0 | 2 | 0 | 1 |
| TestAnonymous | 0 | 0 | 2 | 0 | 2 |
| TestAnonymousSameStructDifferentTags | 0 | 1 | 1 | 1 | 2 |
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
| TestArrayDiveValidation | 2 | 6 | 6 | 18 | 23 |
| TestNilStructPointerValidation | 0 | 4 | 2 | 0 | 4 |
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
| TestIsNeFieldValidation | 4 | 0 | 0 | 0 | 27 |
| TestIsNeValidation | 5 | 0 | 0 | 0 | 16 |
| TestIsNeIgnoreCaseValidation | 0 | 0 | 0 | 0 | 3 |
| TestIsEqFieldValidation | 4 | 0 | 0 | 0 | 28 |
| TestIsEqFieldValidationWithAliasTime | 0 | 0 | 0 | 0 | 2 |
| TestIsEqValidation | 5 | 0 | 0 | 0 | 16 |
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
| TestGtField | 2 | 4 | 4 | 8 | 62 |
| TestLtField | 2 | 4 | 4 | 8 | 59 |
| TestFieldContains | 0 | 0 | 0 | 0 | 9 |
| TestFieldExcludes | 0 | 0 | 0 | 0 | 9 |
| TestContainsAndExcludes | 0 | 0 | 0 | 0 | 6 |
| TestLteField | 2 | 4 | 4 | 8 | 60 |
| TestGteField | 2 | 4 | 4 | 8 | 60 |
| TestValidateByTagAndValue | 0 | 0 | 0 | 0 | 3 |
| TestAddFunctions | 0 | 0 | 0 | 0 | 0 |
| TestChangeTag | 0 | 2 | 2 | 0 | 0 |
| TestUnexposedStruct | 0 | 0 | 0 | 0 | 1 |
| TestBadParams | 1 | 0 | 0 | 0 | 4 |
| TestLength | 0 | 0 | 0 | 0 | 3 |
| TestIsGt | 1 | 0 | 0 | 0 | 24 |
| TestIsGte | 1 | 0 | 0 | 0 | 24 |
| TestMinValidation | 0 | 0 | 0 | 0 | 14 |
| TestMaxValidation | 0 | 0 | 0 | 0 | 14 |
| TestMinMaxValidation | 0 | 0 | 0 | 0 | 42 |
| TestLenValidation | 0 | 0 | 0 | 0 | 14 |
| TestIsLt | 1 | 0 | 0 | 0 | 24 |
| TestIsLte | 1 | 0 | 0 | 0 | 24 |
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
| TestStructStringValidation | 0 | 0 | 26 | 8 | 4 |
| TestStructInt32Validation | 0 | 0 | 18 | 8 | 4 |
| TestStructUint64Validation | 0 | 0 | 0 | 0 | 22 |
| TestStructFloat64Validation | 0 | 0 | 12 | 8 | 4 |
| TestStructSliceValidation | 0 | 0 | 10 | 8 | 4 |
| TestInvalidStruct | 0 | 0 | 0 | 0 | 4 |
| TestInvalidValidatorFunction | 0 | 0 | 0 | 0 | 1 |
| TestCustomFieldName | 0 | 2 | 8 | 0 | 0 |
| TestMultipleRecursiveExtractStructCache | 0 | 0 | 0 | 0 | 0 |
| TestPointerAndOmitEmpty | 0 | 0 | 0 | 10 | 14 |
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
| TestRequiredIf | 0 | 0 | 0 | 0 | 26 |
| TestRequiredIfDuplicateParams | 0 | 0 | 0 | 0 | 4 |
| TestRequiredUnless | 0 | 0 | 0 | 0 | 39 |
| TestSkipUnless | 0 | 0 | 0 | 0 | 32 |
| TestRequiredWith | 0 | 0 | 0 | 0 | 22 |
| TestExcludedWith | 0 | 0 | 0 | 0 | 33 |
| TestExcludedWithout | 0 | 0 | 0 | 0 | 31 |
| TestExcludedWithAll | 0 | 0 | 0 | 0 | 33 |
| TestExcludedWithoutAll | 0 | 0 | 0 | 0 | 31 |
| TestRequiredWithAll | 0 | 0 | 0 | 0 | 21 |
| TestRequiredWithout | 0 | 0 | 0 | 4 | 29 |
| TestRequiredWithoutAll | 0 | 0 | 0 | 0 | 17 |
| TestExcludedIf | 0 | 0 | 0 | 0 | 37 |
| TestExcludedUnless | 0 | 0 | 0 | 0 | 24 |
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
| TestDurationType | 0 | 0 | 0 | 0 | 4 |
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
| TestOmitNilAndRequired | 0 | 0 | 0 | 40 | 26 |
| TestOmitZero | 0 | 0 | 0 | 16 | 24 |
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
| TestOmitZeroWithSlices | 0 | 0 | 0 | 8 | 16 |
| TestOmitZeroWithMaps | 0 | 0 | 0 | 0 | 24 |
| TestRequiredIfWithNilBytesSlice | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithMaps | 0 | 0 | 0 | 0 | 18 |
| TestRequiredIfWithArrays | 0 | 0 | 0 | 0 | 15 |
| TestValuerInterface | 0 | 13 | 33 | 0 | 24 |

Source inventory: 4301 captured records. Excluded records are available in benchmarks/validator/upstream/inventory.json. The pinned source and license are in benchmarks/validator/testdata/upstream.
