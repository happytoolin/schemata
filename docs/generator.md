# Generator

The `velogen` command writes the validation methods of tagged structs to `velo.gen.go` in each package. Run it through `go generate`, or run it directly for a package tree.

Run the generator again after you change models, tags, imported models, or the build configuration. Commit the generated files with those changes. Normal builds use the committed code: `go build` does not run generation. Do not edit generated files by hand.

## Select models

Add the directive to one file in each package that owns models:

```go
//go:generate go run github.com/happytoolin/velo/cmd/velogen
```

The directive has no version suffix, so it uses the Velo version that your `go.mod` selects. It scans the current package. Models and nested structs can be in separate files. No file or type list is required.

A package can also declare valuer types with `//velo:valuer` directives; see [valuer types](rules.md#valuer-types). Velo has no other directive, so another `//velo:` comment fails generation. A named type can give its own rules in a `VeloTag` method; see [type rules](rules.md#type-rules).

Every package-level struct with a `velo` field tag is selected, including `velo:""` or `velo:"-"`. A struct with an `AppendStructIssues` method is also selected; see [struct-level rules](rules.md#struct-level-rules). Use an empty tag on a nested field to select a wrapper that has no rules of its own. Untagged nested structs are still validated when reached from a selected model. Unrelated untagged structs can use private fields, maps, and other types outside Velo's model subset. Packages without selected models need no output.

## Generate a package tree

Run the generator directly to process many packages. No directives are needed for this command:

```sh
go run github.com/happytoolin/velo/cmd/velogen ./...
```

This scans packages below the current directory and writes `velo.gen.go` in each package that has tagged structs. For only the current package, omit `./...`. For selected packages, pass paths such as `./internal/account ./internal/config`. Package patterns follow `go list`. Generation is limited to the main module or modules in the active workspace; it does not write into dependencies.

For example, these files can stay separate:

```text
internal/account/
  signup.go       # Signup has velo tags and an Address field.
  address.go      # Address has its own tags.
  handler.go      # Untagged handler types are not selected.
  velo.gen.go     # Generated methods for Signup and Address.
internal/config/
  config.go       # Config has velo tags.
  velo.gen.go     # Generated methods for Config.
```

Only active, non-test source files are scanned. Build selection uses `GOFLAGS`, `GOOS`, and `GOARCH`. The generated file reflects that build configuration. Existing methods in another source file are detected as conflicts. Imported ordinary structs are supported. Their tags are expanded into the caller's checks; they need no generated methods. Build selection also applies to imported sources. A Go type alias can name a field type, such as `type Name = string`. A tagged struct declared as a type alias, generic models, and dot-imported models remain unsupported.

The generator validates all selected packages and output ownership before it writes any files. Unchanged output is left in place. If all tagged models are removed from a package, the generator removes its old output. `-check` reports that obsolete file as stale and does not remove it. Handwritten files are never replaced or removed.

## Options

Place flags before package patterns. With no package pattern, the generator uses the current package.

| Flag | Purpose |
|---|---|
| `-check` | Reports missing, stale, or obsolete output without writing files. |
| `-type Signup,Payload` | Selects named roots explicitly. Each name must exist in each selected package. |
| `-output validation.gen.go` | Sets the output filename in each package. Default: `velo.gen.go`. |
| `-runtime import/path` | Overrides the runtime import for a fork. Default: `github.com/happytoolin/velo`. |

Keep one generated output file per package.

## Check generated files in CI

Commit generated files with their models. Use this command to detect stale output:

```sh
go run github.com/happytoolin/velo/cmd/velogen -check ./...
go test ./...
```

## Typed JSON boundary

Generated methods validate Go values after decoding. For strict JSON input, use Go's `encoding/json/v2` package:

```go
var request *Signup
if err := json.Unmarshal(body, &request, json.RejectUnknownMembers(true)); err != nil {
    return err // Import json from encoding/json/v2.
}
return request.Validate()
```

The fresh pointer preserves a root `null` as nil, which the validator rejects. The explicit option rejects unknown fields. The parser's defaults reject duplicate names and invalid UTF-8.

For a non-null object model, call the generated decoder directly:

```go
var request Signup
if err := request.DecodeJSON(body); err != nil {
    return err
}
return request.Validate()
```

`DecodeJSON` decodes a root `null` into a zero-value model. Use the pointer form above when a root `null` must remain nil.

Native `required` checks a Go value, not JSON property presence. Decoding can map a missing or null scalar to zero. Scalar pointers preserve a supplied zero value, but both missing and null values decode to nil. Integer decoding follows the Go decoder rather than JSON Schema's mathematical integer rules. Use the schema API when these distinctions are part of your input contract.

