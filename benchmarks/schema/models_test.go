package compare

import (
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/happytoolin/velo/benchmarks/schema/internal/schemamodel"
	"github.com/happytoolin/velo/benchmarks/schema/schemamodels"
	"github.com/happytoolin/velo/jsonschema"
)

// modelDifferences are the suite tests where a generated model gives another
// result than the suite or the jsonschema package. The key is "file/group/test",
// and the value is the reason.
var modelDifferences = map[string]string{}

// schemaModel is a generated model with its schema.
type schemaModel struct {
	group  schemamodels.Group
	node   *schemamodel.Node
	schema *jsonschema.Schema
}

func compileSchemaModels(tb testing.TB) []schemaModel {
	var models []schemaModel
	for _, g := range schemamodels.Groups {
		node, err := schemamodel.Translate([]byte(g.Schema), g.Dialect)
		if err != nil {
			tb.Fatalf("%s/%s: %v", g.File, g.Description, err)
		}
		s, err := jsonschema.CompileOptions{DefaultDialect: g.Dialect}.Compile([]byte(g.Schema))
		if err != nil {
			tb.Fatalf("%s/%s: %v", g.File, g.Description, err)
		}
		models = append(models, schemaModel{g, node, s})
	}
	return models
}

// modelResult decodes {"v": instance} into a new model. The result is false
// for a decode error. Otherwise IsValid, Validate, and ValidateAll must give
// the same result and the same first issue.
func modelResult(m schemamodels.Model, instance []byte) (bool, error) {
	if err := m.DecodeJSON(fmt.Appendf(nil, `{"v":%s}`, instance)); err != nil {
		return false, nil //nolint:nilerr // The model rejects the instance.
	}
	valid, first, all := m.IsValid(), m.Validate(), m.ValidateAll()
	if valid != (first == nil) || valid != (len(all) == 0) || first != nil && first.Error() != all[0].Error() {
		return false, fmt.Errorf("IsValid %t, Validate %v, ValidateAll %v", valid, first, all)
	}
	return valid, nil
}

// TestSchemaModels runs the suite tests through the generated models. A test
// counts when the model can read the instance as the schema does. The model
// result must then equal the suite result and the jsonschema result.
func TestSchemaModels(t *testing.T) {
	models := compileSchemaModels(t)
	excluded := map[string]int{}
	compared, used := 0, map[string]bool{}
	for _, m := range models {
		compared += compareModel(t, m, excluded, used)
	}
	for key := range modelDifferences {
		if !used[key] {
			t.Errorf("stale modelDifferences entry %q", key)
		}
	}
	t.Logf("%d groups: %d tests compared", len(models), compared)
	for _, reason := range slices.Sorted(maps.Keys(excluded)) {
		t.Logf("  excluded: %s: %d tests", reason, excluded[reason])
	}
	for _, s := range schemamodels.Skips {
		t.Logf("  skipped: %s: %d groups, %d tests", s.Reason, s.Groups, s.Tests)
	}
}

// compareModel runs the suite tests of one group through its model. It counts
// the excluded tests by problem in excluded, and marks each modelDifferences
// entry that it uses in used. It returns the number of compared tests.
func compareModel(t *testing.T, m schemaModel, excluded map[string]int, used map[string]bool) int {
	t.Helper()
	compared := 0
	for _, test := range m.group.Tests {
		key := m.group.File + "/" + m.group.Description + "/" + test.Description
		data := []byte(test.Data)
		model, err := modelResult(m.group.New(), data)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		problem, err := m.node.Problem(data)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if problem != "" {
			excluded[problem]++
			continue
		}
		compared++
		schema := m.schema.IsValid(data)
		if model == test.Valid && test.Valid == schema {
			continue
		}
		if _, ok := modelDifferences[key]; ok {
			used[key] = true
			continue
		}
		t.Errorf("%s: model %t, suite %t, jsonschema %t\nschema %s\ninstance %s", key, model, test.Valid, schema, m.group.Schema, test.Data)
	}
	return compared
}

// FuzzSchemaModels checks each generated model with fuzzed instances. For a
// valid JSON instance that the model can read as the schema does, the model
// and the jsonschema package must give the same result. The three methods of
// the model must agree for each valid JSON instance.
func FuzzSchemaModels(f *testing.F) {
	models := compileSchemaModels(f)
	for i, m := range models {
		for _, test := range m.group.Tests {
			f.Add(uint(i), []byte(test.Data))
		}
	}
	f.Fuzz(func(t *testing.T, i uint, instance []byte) {
		if !jsontext.Value(instance).IsValid() {
			return
		}
		m := models[i%uint(len(models))]
		model, err := modelResult(m.group.New(), instance)
		if err != nil {
			t.Fatalf("%s/%s: %v", m.group.File, m.group.Description, err)
		}
		problem, err := m.node.Problem(instance)
		if err != nil {
			t.Fatal(err)
		}
		if problem != "" {
			return
		}
		if schema := m.schema.IsValid(instance); model != schema {
			t.Fatalf("%s/%s: model %t, jsonschema %t\nschema %s\ninstance %s", m.group.File, m.group.Description, model, schema, m.group.Schema, instance)
		}
	})
}
