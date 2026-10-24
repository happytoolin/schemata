package compare

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/happytoolin/velo"
	tekuri "github.com/santhosh-tekuri/jsonschema/v6"
)

// suiteSeeds returns the schema and instance of each official suite test whose
// schema Velo compiles.
func suiteSeeds(tb testing.TB) [][2][]byte {
	tb.Helper()
	files, err := filepath.Glob("../../testdata/json-schema-suite/*.json")
	if err != nil {
		tb.Fatal(err)
	}
	var seeds [][2][]byte
	for _, file := range files {
		if filepath.Base(file) == "unsupported.json" {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			tb.Fatal(err)
		}
		var groups []struct {
			Schema jsontext.Value `json:"schema"`
			Tests  []struct {
				Data jsontext.Value `json:"data"`
			} `json:"tests"`
		}
		if err := json.Unmarshal(raw, &groups); err != nil {
			tb.Fatal(err)
		}
		for _, group := range groups {
			if _, err := velo.Compile(group.Schema); err != nil {
				continue
			}
			for _, test := range group.Tests {
				seeds = append(seeds, [2][]byte{group.Schema, test.Data})
			}
		}
	}
	return seeds
}

func compileTekuri(schema any) (*tekuri.Schema, error) {
	c := tekuri.NewCompiler()
	c.DefaultDraft(tekuri.Draft2020)
	if err := c.AddResource("https://fuzz.example/schema.json", schema); err != nil {
		return nil, err
	}
	return c.Compile("https://fuzz.example/schema.json")
}

// FuzzKeywordsWithTekuri changes both the schema and the instance. Each schema
// that Velo compiles must also compile with Tekuri, and both libraries must give
// the same acceptance. The seeds are the official suite tests.
func FuzzKeywordsWithTekuri(f *testing.F) {
	for _, seed := range suiteSeeds(f) {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, schema, body []byte) {
		if len(schema)+len(body) > 4096 {
			t.Skip()
		}
		v, err := velo.Compile(schema)
		if err != nil {
			return
		}
		value, err := decode(schema)
		if err != nil {
			t.Fatalf("Velo compiled malformed schema JSON %q", schema)
		}
		if !boundedNumbers(value) {
			t.Skip()
		}
		reference, err := compileTekuri(value)
		if err != nil {
			t.Fatalf("Velo compiled schema %s; Tekuri rejects it: %v", schema, err)
		}
		instance, err := decode(body)
		want := v.CheckJSON(body)
		if err != nil {
			if want {
				t.Fatalf("Velo accepted malformed JSON %q", body)
			}
			return
		}
		if !boundedNumbers(instance) {
			t.Skip()
		}
		if got := reference.Validate(instance) == nil; got != want {
			t.Fatalf("schema %s, instance %s: Tekuri valid=%v; Velo valid=%v", schema, body, got, want)
		}
	})
}
