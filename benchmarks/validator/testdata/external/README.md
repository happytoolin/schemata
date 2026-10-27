# Inputs from other validation libraries

Each directory holds the string literals of the tests of one library, in `inputs.txt.gz`, and the license of that library. `cmd/external-inputs` writes the files. It scans the test files and does not run them. A file has one Go string literal on each line.

`TestExternalInputs` compares each shared rule with go-playground/validator for each literal. The libraries have other rules than go-playground/validator, so the test does not use their expected results. The literals are inputs that each library chose to test: unusual URLs, email addresses, IP addresses, MAC addresses, ISBNs, card numbers, dates, and more. Names and messages of the tests are literals too, and are harmless inputs.

| Directory | Source | Language | Literals | License |
|---|---|---|---:|---|
| `validatorjs` | [validator.js](https://github.com/validatorjs/validator.js) `9ff342479591ca5a43cb30000195bcf55c1bbed9`: `test/validators.test.js`, `test/validators/*.test.js` | JavaScript | 7,141 | MIT |
| `commons-validator` | [Apache Commons Validator](https://github.com/apache/commons-validator) `9dd9cb85aff3cf5ec9c2218e06c847f2107ba990`: `src/test/**/*.java` | Java | 3,829 | Apache-2.0, with NOTICE |
| `go` | Go 1.27.1: `src/net/ip_test.go`, `src/net/mac_test.go`, `src/net/netip/netip_test.go`, `src/net/url/url_test.go`, `src/net/mail/message_test.go` | Go | 1,730 | BSD-3-Clause |
| `govalidator` | [govalidator](https://github.com/asaskevich/govalidator) `3dd3875e2b081a20d6eed935913a482fea14ecd0`: `*_test.go` | Go | 1,247 | MIT |
| `python-validators` | [validators](https://github.com/python-validators/validators) `22786cc6e7283a0fa452c179797e447f798db9f0`: `tests/**/*.py` | Python | 1,225 | MIT |
| `joi` | [Joi](https://github.com/hapijs/joi) `b3973e5e6d72a9b0d15b697dd3079bc40e0b1353`: `test/types/{boolean,date,number,string}.js` | JavaScript | 1,517 | BSD-3-Clause |
| `hibernate-validator` | [Hibernate Validator](https://github.com/hibernate/hibernate-validator) `d2a4d96c7878b25cde02f6773b158ee0f8f68ad2`: `engine/src/test/java/org/hibernate/validator/test/internal/constraintvalidators/**/*Test.java` | Java | 1,427 | Apache-2.0 |
| `zod` | [Zod](https://github.com/colinhacks/zod) `afdac65e0f80c0ccf9e8909da97c411567908b57`: the string, format, URL, date, number, card, IBAN, and hash tests of `packages/zod/src/v4/classic/tests`, and `packages/zod/src/v3/tests/string.test.ts` | TypeScript | 1,045 | MIT |
| `pydantic` | [Pydantic](https://github.com/pydantic/pydantic) `4c65dbda9970a488e2ff21c8693fc6f6d70a3358`: `tests/test_networks.py`, `tests/test_networks_ipaddress.py` | Python | 544 | MIT |
| `python-email-validator` | [email-validator](https://github.com/JoshData/python-email-validator) `4f3293942e624a7630083c66930127102433ccb1`: `tests/test_syntax.py`, `tests/test_main.py` | Python | 529 | Unlicense |
| `rust-validator` | [validator](https://github.com/Keats/validator) `68f2e33d236f579ae7bf42c82cf2ca7986f176f6`: `validator/src/validation/*.rs` except `mod.rs`, with the tests in each file | Rust | 101 | MIT |

A JavaScript lone surrogate, such as `"\uD800"`, has no UTF-8 form. The file has its three-byte form, as in WTF-8, so the literal is an input that is not valid UTF-8.

To write the files again, clone each library at its commit and run these commands in `benchmarks/validator`. `$JS`, `$COMMONS`, `$GOVALIDATOR`, `$PYVALIDATORS`, `$JOI`, `$HIBERNATE`, `$ZOD`, `$PYDANTIC`, `$EMAILVALIDATOR`, and `$RUSTVALIDATOR` are the clone directories. The TypeScript mode is the JavaScript mode. The Rust mode reads `"..."` strings, raw strings such as `r#"..."#`, and byte strings, and it skips character literals and nested block comments.

```sh
go run ./cmd/external-inputs -lang js -output testdata/external/validatorjs/inputs.txt.gz \
  "$JS"/test/validators.test.js "$JS"/test/validators/*.test.js
go run ./cmd/external-inputs -lang java -output testdata/external/commons-validator/inputs.txt.gz \
  $(find "$COMMONS"/src/test -name '*.java' | sort)
go run ./cmd/external-inputs -lang go -output testdata/external/go/inputs.txt.gz \
  "$(go env GOROOT)"/src/net/ip_test.go "$(go env GOROOT)"/src/net/mac_test.go \
  "$(go env GOROOT)"/src/net/netip/netip_test.go "$(go env GOROOT)"/src/net/url/url_test.go \
  "$(go env GOROOT)"/src/net/mail/message_test.go
go run ./cmd/external-inputs -lang go -output testdata/external/govalidator/inputs.txt.gz \
  "$GOVALIDATOR"/*_test.go
go run ./cmd/external-inputs -lang python -output testdata/external/python-validators/inputs.txt.gz \
  $(find "$PYVALIDATORS"/tests -name '*.py' | sort)
go run ./cmd/external-inputs -lang js -output testdata/external/joi/inputs.txt.gz \
  "$JOI"/test/types/boolean.js "$JOI"/test/types/date.js "$JOI"/test/types/number.js "$JOI"/test/types/string.js
go run ./cmd/external-inputs -lang java -output testdata/external/hibernate-validator/inputs.txt.gz \
  $(find "$HIBERNATE"/engine/src/test/java/org/hibernate/validator/test/internal/constraintvalidators -name '*Test.java' | sort)
Z="$ZOD"/packages/zod/src
go run ./cmd/external-inputs -lang ts -output testdata/external/zod/inputs.txt.gz \
  "$Z"/v4/classic/tests/string.test.ts "$Z"/v4/classic/tests/string-formats.test.ts \
  "$Z"/v4/classic/tests/url.test.ts "$Z"/v4/classic/tests/datetime.test.ts \
  "$Z"/v4/classic/tests/credit-card.test.ts "$Z"/v4/classic/tests/iban.test.ts \
  "$Z"/v4/classic/tests/hash.test.ts "$Z"/v4/classic/tests/stringbool.test.ts \
  "$Z"/v4/classic/tests/number.test.ts "$Z"/v4/classic/tests/date.test.ts "$Z"/v3/tests/string.test.ts
go run ./cmd/external-inputs -lang python -output testdata/external/pydantic/inputs.txt.gz \
  "$PYDANTIC"/tests/test_networks.py "$PYDANTIC"/tests/test_networks_ipaddress.py
go run ./cmd/external-inputs -lang python -output testdata/external/python-email-validator/inputs.txt.gz \
  "$EMAILVALIDATOR"/tests/test_syntax.py "$EMAILVALIDATOR"/tests/test_main.py
go run ./cmd/external-inputs -lang rust -output testdata/external/rust-validator/inputs.txt.gz \
  $(ls "$RUSTVALIDATOR"/validator/src/validation/*.rs | grep -v '/mod.rs$' | sort)
```
