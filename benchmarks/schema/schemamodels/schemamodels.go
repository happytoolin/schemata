// Package schemamodels holds a Go model with velo tags for each group of the
// JSON Schema Test Suite that has an exact translation. cmd/schema-models
// writes models.go and cases.go, and velogen writes velo.gen.go. Git ignores
// the three files.
package schemamodels

import "github.com/happytoolin/velo"

//go:generate go run ../cmd/schema-models -suite ../../../jsonschema/testdata/json-schema-suite
//go:generate go run github.com/happytoolin/velo/cmd/velogen

// Model is a generated model. Its field V holds the instance under the JSON
// name "v".
type Model interface {
	velo.Validator
	DecodeJSON(data []byte) error
}

// Group is a suite group and its model.
type Group struct {
	File, Description string
	Dialect           string // The URI of the draft.
	Schema            string
	New               func() Model
	Tests             []Test
}

// Test is a suite test.
type Test struct {
	Description, Data string
	Valid             bool
}

// Skip counts the groups without an exact model for one reason.
type Skip struct {
	Reason        string
	Groups, Tests int
}
