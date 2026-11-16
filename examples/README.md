# Runnable examples

Use Go 1.27.1 or later. Clone the repository and run commands from its root:

```sh
git clone https://github.com/happytoolin/schemata.git
cd schemata
```

| Example | Command | Shows |
|---|---|---|
| [JSON Schema](jsonschema/main.go) | `go run ./examples/jsonschema` | An embedded schema, exact integer semantics, nested paths, and strict parsing. |
| [HTTP handler](http/main.go) | `go run ./examples/http` | Startup compilation, a shared schema, bounded bodies, and JSON error responses. |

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

An executable Go example checks the schema output block. The HTTP test uses `httptest`, so checks do not need a running server or a free port.
