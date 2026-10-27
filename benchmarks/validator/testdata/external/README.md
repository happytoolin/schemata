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

A JavaScript lone surrogate, such as `"\uD800"`, has no UTF-8 form. The file has its three-byte form, as in WTF-8, so the literal is an input that is not valid UTF-8.

To write the files again, clone each library at its commit and run these commands in `benchmarks/validator`. `$JS`, `$COMMONS`, `$GOVALIDATOR`, and `$PYVALIDATORS` are the clone directories.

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
```
