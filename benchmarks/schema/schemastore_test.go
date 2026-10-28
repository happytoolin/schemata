package compare

import (
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo/jsonschema"
)

// schemaStoreDifferences lists the SchemaStore test files where Velo does not
// give the result that SchemaStore expects, with the reason. A key is a test
// file, or a schema file that Velo does not compile. TestSchemaStore fails
// when a listed file gives the expected result, so the list stays current.
var schemaStoreDifferences = map[string]string{
	"src/negative_test/pre-commit-config/local-missing-entry.json": reasonRefSiblings,
}

// reasonRefSiblings is the reason for a draft 7 schema where Ajv, which
// SchemaStore uses, applies the keywords beside a $ref.
const reasonRefSiblings = "In draft 7, a $ref ignores the keywords beside it. Ajv applies them, and the test needs the required list beside the $ref."

// schemaStoreDir is the directory of the schemas in the SchemaStore archive.
const schemaStoreDir = "src/schemas/json/"

// TestSchemaStore runs the JSON test files of famous SchemaStore schemas. Each
// file in src/test must be valid, and each file in src/negative_test must be
// invalid. See testdata/schemastore/README.md.
func TestSchemaStore(t *testing.T) {
	docs, tests := readSchemaStore(t)
	// SchemaStore validates with Ajv: formats from ajv-formats, and the
	// unknown keywords and formats of each schema as annotations.
	o := jsonschema.CompileOptions{Loader: docs.raw, IgnoreUnknown: true, AssertFormat: true}
	differ := map[string]string{}
	count := 0
	for _, name := range slices.Sorted(maps.Keys(tests)) {
		schemaFile := schemaStoreDir + name + ".json"
		s, err := o.Compile(docs["https://json.schemastore.org/"+name+".json"])
		if err != nil {
			differ[schemaFile] = err.Error()
			continue
		}
		for _, f := range tests[name] {
			count++
			want := strings.HasPrefix(f.name, "src/test/")
			got := s.IsValid(f.body)
			if issues := s.ValidateAll(f.body); (len(issues) == 0) != got || (s.Validate(f.body) == nil) != got {
				t.Errorf("%s: the modes disagree: %v", f.name, issues)
			}
			if got != want {
				differ[f.name] = fmt.Sprintf("valid %t", got)
			}
		}
	}
	for key, d := range differ {
		if _, ok := schemaStoreDifferences[key]; !ok {
			t.Errorf("unexpected difference: %q: %s", key, d)
		}
	}
	for key := range schemaStoreDifferences {
		if _, ok := differ[key]; !ok {
			t.Errorf("no difference: %q", key)
		}
	}
	if len(tests) < 30 || count < 500 {
		t.Fatalf("read %d schemas with %d tests", len(tests), count)
	}
}

// readSchemaStore reads the SchemaStore archive. It returns the schemas by
// URI, and the test files of each schema by schema name.
func readSchemaStore(t *testing.T) (docs suiteDocuments, tests map[string][]archiveFile) {
	t.Helper()
	docs = suiteDocuments{}
	tests = map[string][]archiveFile{}
	for _, f := range readArchive(t, "testdata/schemastore/schemastore.tar.gz") {
		if name, ok := strings.CutPrefix(f.name, schemaStoreDir); ok {
			var schema struct {
				ID string `json:"$id"`
			}
			if err := json.Unmarshal(f.body, &schema, json.RejectUnknownMembers(false)); err != nil {
				t.Fatal(f.name, err)
			}
			// SchemaStore schemas refer to each other at both host names.
			for _, host := range []string{"https://json.schemastore.org/", "https://www.schemastore.org/"} {
				docs[host+name] = f.body
			}
			if schema.ID != "" {
				id, _, _ := strings.Cut(schema.ID, "#")
				docs[id] = f.body
			}
			continue
		}
		kind, rest, _ := strings.Cut(strings.TrimPrefix(f.name, "src/"), "/")
		name, _, _ := strings.Cut(rest, "/")
		if kind == "test" || kind == "negative_test" {
			tests[name] = append(tests[name], f)
		}
	}
	return docs, tests
}
