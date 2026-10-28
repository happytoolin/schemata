package jsonschema

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

type schemaWorkload struct {
	Name    string           `json:"name"`
	Schema  jsontext.Value   `json:"schema"`
	Valid   []jsontext.Value `json:"valid"`
	Invalid []jsontext.Value `json:"invalid"`
}

func schemaWorkloads(t testing.TB) []schemaWorkload {
	t.Helper()
	raw, err := os.ReadFile("../testdata/schema-requests.json")
	if err != nil {
		t.Fatal(err)
	}
	var workloads []schemaWorkload
	if err := json.Unmarshal(raw, &workloads); err != nil {
		t.Fatal(err)
	}
	return workloads
}

func TestSchemaRequestReference(t *testing.T) {
	for _, w := range schemaWorkloads(t) {
		s := mustCompile(t, string(w.Schema))
		for status, inputs := range map[string][]jsontext.Value{"valid": w.Valid, "invalid": w.Invalid} {
			for i, body := range inputs {
				t.Run(fmt.Sprintf("%s/%s/%d", w.Name, status, i), func(t *testing.T) {
					want := assertJSONModes(t, s, body, status == "valid")
					if !referenceCovers(s) {
						return
					}
					r := jsonResult{}
					evaluateReference(s, body, &r)
					if !slices.Equal(want, r.issues) {
						t.Fatalf("reference %v; streaming %v", r.issues, want)
					}
				})
			}
		}
	}
}

var schemaSinkBool bool
var schemaSinkError error
var schemaSinkIssues []velo.Issue
var schemaSinkCompiled *Schema

func BenchmarkJSONSchema(b *testing.B) {
	for _, w := range schemaWorkloads(b) {
		s := mustCompile(b, string(w.Schema))
		for _, status := range []string{"valid", "invalid", "mixed"} {
			inputs := benchmarkInputs(w, status)
			for _, engine := range []string{"Streaming", "TreeReference"} {
				for _, mode := range []string{"IsValid", "Validate", "ValidateAll"} {
					b.Run(w.Name+"/"+status+"/"+engine+"/"+mode, func(b *testing.B) {
						benchmarkSchemaMode(b, s, &inputs, engine, mode)
					})
				}
			}
		}
	}
}

// benchmarkInputs returns 16 bodies of w for status: all valid, all invalid,
// or mixed, where every fourth body is invalid.
func benchmarkInputs(w schemaWorkload, status string) [16][]byte {
	var inputs [16][]byte
	for i := range inputs {
		inputs[i] = w.Valid[i%len(w.Valid)]
		if status == "invalid" || status == "mixed" && i%4 == 0 {
			j := i
			if status == "mixed" {
				j = i / 4
			}
			inputs[i] = w.Invalid[j%len(w.Invalid)]
		}
	}
	return inputs
}

// benchmarkSchemaMode measures one engine and result mode of s on inputs.
func benchmarkSchemaMode(b *testing.B, s *Schema, inputs *[16][]byte, engine, mode string) {
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		body := inputs[i&15]
		if engine == "Streaming" {
			switch mode {
			case "IsValid":
				schemaSinkBool = s.IsValid(body)
			case "Validate":
				schemaSinkError = s.Validate(body)
			case "ValidateAll":
				schemaSinkIssues = s.ValidateAll(body)
			}
		} else {
			var r jsonResult
			switch mode {
			case "IsValid":
				r.check, r.limit = true, 1
			case "Validate":
				r.limit = 1
			}
			evaluateReference(s, body, &r)
			switch mode {
			case "IsValid":
				schemaSinkBool = !r.failed
			case "Validate":
				schemaSinkError = nil
				if len(r.issues) > 0 {
					schemaSinkError = r.issues[0]
				}
			case "ValidateAll":
				schemaSinkIssues = r.issues
			}
		}
		i++
	}
}

func BenchmarkSchemaCompile(b *testing.B) {
	for _, w := range schemaWorkloads(b) {
		b.Run(w.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s, err := Compile(w.Schema)
				if err != nil {
					b.Fatal(err)
				}
				schemaSinkCompiled = s
			}
		})
	}
}
