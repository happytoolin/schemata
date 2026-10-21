# Runnable examples

Use Go 1.27.1 or later. The repository is currently private; your Git credentials must have access. Clone the repository and run commands from its root:

```sh
git clone https://github.com/happytoolin/velo.git
cd velo
```

| Example | Command | Shows |
|---|---|---|
| [Native structs](native/main.go) | `go run ./examples/native` | Generated methods, typed first errors, cross-field checks, and issue collection. |
| [JSON Schema](jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact integer semantics, nested paths, and strict parsing. |
| [HTTP handler](http/main.go) | `go run ./examples/http` | Startup compilation, a shared schema, bounded bodies, and JSON error responses. |
| [Rule catalog](rules/models.go) | `go test -v ./examples/rules` | Character sets, string matching, comparisons, nested issues, and limits. |
| [Consumer requests](consumer) | `go test -v ./examples/consumer` | Checkout, partial updates, scalar pointers, imported addresses, and both validation APIs. |
| [Application models](requests) | `go test -v ./examples/requests` | Signup, nested payloads, configuration, and generation checks. |

The application models span [models.go](requests/models.go), [people.go](requests/people.go), and [config.go](requests/config.go). One short directive discovers the tagged structs in that package. Generated files are committed. To rebuild them after a model change, run `go generate ./...`. To scan all packages directly, run `go run ./cmd/velogen ./...`. For a new application, use the [usage guide](../docs/usage.md).

## Native structs

```sh
go run ./examples/native
```

```text
valid: true
first: path=/age rule=min
/age: min
/confirmation: eqfield
```

The example uses the existing `Signup` model from [requests/models.go](requests/models.go). It first checks valid data, then changes two fields. It shows all three result modes so you can compare them. Use one mode per validation call in an application.

## JSON Schema

```sh
go run ./examples/jsonschema
```

```text
valid: true
first: /name: minLength
/name: minLength
/age: minimum
/tags/1: enum
duplicate accepted: false
```

The schema is in [signup.schema.json](jsonschema/signup.schema.json). It loads through `go:embed` and compiles once. JSON Schema accepts `18.0` as an integer. The invalid body has three issues, including an array element path.

## HTTP handler

```sh
go run ./examples/http
```

Send requests from another terminal:

```sh
# 204: valid
curl -i http://127.0.0.1:8080/signup \
  -H 'Content-Type: application/json' -d '{"name":"Ada","age":18}'

# 422: schema issue
curl -i http://127.0.0.1:8080/signup \
  -H 'Content-Type: application/json' -d '{"name":"Ada","age":17}'

# 400: duplicate property
curl -i http://127.0.0.1:8080/signup \
  -H 'Content-Type: application/json' -d '{"name":"Ada","age":17,"age":18}'
```

The `422` response body is:

```json
[{"path":"/age","rule":"minimum"}]
```

The example listens only on `127.0.0.1:8080`. Stop it with Ctrl+C. It validates requests without creating accounts. It uses the standard HTTP server; no router or middleware package is required.

## Check the examples

```sh
go test ./examples/...
go test -race ./examples/...
```

The native and schema output blocks are checked by executable Go examples. The HTTP test uses `httptest`, so checks do not need a running server or a free port.

## Compare with go-playground/validator

The optional [benchmark module](../benchmarks/validator) pins the comparison dependency separately from Velo. Its tests compare acceptance and complete issue lists before timing. See the [request comparison](../docs/current-comparison-2026-09-26.md) for results and reproduction commands.
