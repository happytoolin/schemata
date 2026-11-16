module github.com/happytoolin/schemata/benchmarks/schema

go 1.27.1

require (
	github.com/google/jsonschema-go v0.4.3
	github.com/happytoolin/schemata v0.0.0
	github.com/kaptinlin/jsonschema v0.9.9
	github.com/qri-io/jsonschema v0.2.1
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/xeipuuv/gojsonschema v1.2.0
	golang.org/x/net v0.61.0
	golang.org/x/text v0.43.0
)

require (
	github.com/goccy/go-yaml v1.19.2 // indirect
	github.com/kaptinlin/jsonpointer v0.4.28 // indirect
	github.com/qri-io/jsonpointer v0.1.1 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20180127040702-4e3ac2762d5f // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
)

replace github.com/happytoolin/schemata => ../..
