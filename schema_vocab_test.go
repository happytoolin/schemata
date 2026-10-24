package velo

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestVocabularyKeywords checks schemaKeywords against the "properties" of each
// embedded vocabulary meta-schema.
func TestVocabularyKeywords(t *testing.T) {
	want := map[string]schemaVocab{}
	for name, vocab := range map[string]schemaVocab{
		"core": vocabCore, "applicator": vocabApplicator, "unevaluated": vocabUnevaluated, "validation": vocabValidation,
		"meta-data": vocabMetaData, "format-annotation": vocabFormatAnnotation, "format-assertion": vocabFormatAssertion, "content": vocabContent,
	} {
		uri := "https://json-schema.org/draft/2020-12/meta/" + name
		raw, ok := metaSchemaFile(uri)
		if !ok {
			t.Fatalf("no embedded %s", uri)
		}
		var meta struct {
			Vocabulary map[string]bool           `json:"$vocabulary"`
			Properties map[string]jsontext.Value `json:"properties"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatal(err)
		}
		if got := slices.Collect(maps.Keys(meta.Vocabulary)); len(got) != 1 || schemaVocabularies[got[0]] != vocab {
			t.Errorf("%s: $vocabulary %v", name, got)
		}
		for keyword := range meta.Properties {
			want[keyword] |= vocab
		}
	}
	for keyword, vocab := range want {
		if schemaKeywords[keyword] != vocab {
			t.Errorf("%s: vocabularies %b; want %b", keyword, schemaKeywords[keyword], vocab)
		}
	}
	// The 2020-12 meta-schema itself lists the draft 7 keywords that it keeps
	// for compatibility.
	raw, _ := metaSchemaFile(schemaDialect)
	var meta struct {
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	for keyword := range schemaKeywords {
		if _, ok := want[keyword]; !ok && meta.Properties[keyword] == nil {
			t.Errorf("%s is in no vocabulary meta-schema", keyword)
		}
	}
	s := mustCompile(t, string(raw))
	assertJSONModes(t, s, raw, true)
}

const metaBase = "http://example.com/meta/"

// dialectDocs has custom meta-schemas for TestCustomDialects.
var dialectDocs = map[string]string{
	metaBase + "applicator": `{"$schema":"https://json-schema.org/draft/2020-12/schema","$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true,"https://json-schema.org/draft/2020-12/vocab/applicator":true},"$dynamicAnchor":"meta","allOf":[{"$ref":"https://json-schema.org/draft/2020-12/meta/core"},{"$ref":"https://json-schema.org/draft/2020-12/meta/applicator"}]}`,
	metaBase + "core":       `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true},"$ref":"https://json-schema.org/draft/2020-12/meta/core"}`,
	metaBase + "format":     `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true,"https://json-schema.org/draft/2020-12/vocab/format-assertion":false,"https://example.com/vocab/extra":false}}`,
	metaBase + "default":    `{"$schema":"https://json-schema.org/draft/2020-12/schema#"}`,
	metaBase + "comment":    `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true},"required":["$comment"]}`,
	metaBase + "unknown":    `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true,"https://example.com/vocab/extra":true}}`,
	metaBase + "no-core":    `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":false}}`,
	metaBase + "draft-03":   `{"$schema":"http://json-schema.org/draft-03/schema#"}`,
	metaBase + "custom":     `{"$schema":"http://example.com/meta/core"}`,
	metaBase + "cycle":      `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true},"$ref":"http://example.com/uses-cycle.json"}`,
	metaBase + "array":      `[]`,

	"http://example.com/uses-cycle.json": `{"$schema":"http://example.com/meta/cycle"}`,
}

func TestCustomDialects(t *testing.T) {
	for _, tc := range []struct {
		name, schema   string
		valid, invalid []string
	}{
		{
			name:    "validation vocabulary off",
			schema:  `{"$schema":"http://example.com/meta/applicator","properties":{"a":{"type":"string","minimum":10},"b":false}}`,
			valid:   []string{`{"a":1}`, `{}`, `[]`},
			invalid: []string{`{"b":null}`},
		},
		{
			name:   "only core: other keywords are not checked",
			schema: `{"$schema":"http://example.com/meta/core","$defs":{"n":{"type":"integer"}},"$ref":"#/$defs/n","type":1,"minimum":"x","items":5,"format":"nope","title":3,"contentSchema":null,"unevaluatedItems":7}`,
			valid:  []string{`[]`, `"x"`},
		},
		{
			name:    "core keywords still apply",
			schema:  `{"$schema":"http://example.com/meta/core","$defs":{"n":{"$schema":"http://example.com/meta/core","$id":"n","$ref":"#/$defs/b","$defs":{"b":false}}},"$ref":"n"}`,
			invalid: []string{`1`},
		},
		{
			name:    "format-assertion vocabulary",
			schema:  `{"$schema":"http://example.com/meta/format","format":"ipv4","type":"number"}`,
			valid:   []string{`"1.2.3.4"`, `1`},
			invalid: []string{`"x"`},
		},
		{
			name:    "meta-schema without $vocabulary",
			schema:  `{"$schema":"http://example.com/meta/default","type":"string","format":"ipv4"}`,
			valid:   []string{`"x"`},
			invalid: []string{`1`},
		},
		{
			name:   "document that satisfies its meta-schema",
			schema: `{"$schema":"http://example.com/meta/comment","$comment":"x"}`,
			valid:  []string{`1`},
		},
		{
			name:    "meta-schema also as a reference target",
			schema:  `{"$schema":"http://example.com/meta/applicator","$ref":"http://example.com/meta/applicator"}`,
			valid:   []string{`{"properties":{"a":true}}`},
			invalid: []string{`{"properties":1}`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newTestLoader(dialectDocs)
			s := l.compile(t, tc.schema)
			for _, body := range tc.valid {
				assertJSONModes(t, s, []byte(body), true)
			}
			for _, body := range tc.invalid {
				assertJSONModes(t, s, []byte(body), false)
			}
		})
	}
}

func TestCustomDialectErrors(t *testing.T) {
	for _, tc := range []struct{ schema, want string }{
		{`{"$schema":1}`, `schema /$schema: expected a string`},
		{`{"$schema":"meta.json"}`, `expected an absolute URI without a fragment`},
		{`{"$schema":"http://example.com/meta/core#x"}`, `expected an absolute URI without a fragment`},
		{`{"$schema":"http://json-schema.org/draft-03/schema#"}`, `schema /$schema: the dialect "http://json-schema.org/draft-03/schema" is not supported`},
		{`{"$schema":"http://example.com/meta/missing"}`, `schema /$schema: meta-schema "http://example.com/meta/missing": missing test document`},
		{`{"$schema":"http://example.com/meta/comment"}`, `schema /$schema: the schema does not satisfy the meta-schema "http://example.com/meta/comment": /$comment: required`},
		{`{"$schema":"http://example.com/meta/unknown"}`, `unknown required vocabulary "https://example.com/vocab/extra"`},
		{`{"$schema":"http://example.com/meta/no-core"}`, `the core vocabulary must be required`},
		{`{"$schema":"http://example.com/meta/draft-03"}`, `meta-schema "http://example.com/meta/draft-03": the dialect "http://json-schema.org/draft-03/schema" is not supported`},
		{`{"$schema":"http://example.com/meta/custom"}`, `a meta-schema must use a standard dialect`},
		{`{"$schema":"http://example.com/meta/cycle"}`, `the meta-schema refers to itself through $schema`},
		{`{"$schema":"http://example.com/meta/array"}`, `expected a JSON object`},
		{`{"$defs":{"a":{"$id":"a","$schema":"http://example.com/meta/core"}}}`, `schema /$defs/a/$schema: an embedded schema must use the dialect of its document`},
		{`{"$schema":"http://example.com/meta/core","$defs":{"a":{"$schema":"https://json-schema.org/draft/2020-12/schema"}}}`, `an embedded schema must use the dialect of its document`},
		{`{"$vocabulary":[]}`, `schema /$vocabulary: expected an object of absolute URIs and booleans`},
		{`{"$vocabulary":{"vocab":true}}`, `expected an object of absolute URIs and booleans`},
		{`{"$vocabulary":{"https://example.com/v":1}}`, `expected an object of absolute URIs and booleans`},
		{`{"items":{"$vocabulary":{}}}`, `schema /items/$vocabulary: expected only at the root of a resource`},
	} {
		l := newTestLoader(dialectDocs)
		_, err := CompileOptions{Loader: l.load}.Compile([]byte(tc.schema))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %q", tc.schema, err, tc.want)
		}
		for uri, n := range l.calls {
			if n != 1 {
				t.Errorf("%s: Loader called %d times for %s", tc.schema, n, uri)
			}
		}
	}
	want := `schema /$schema: meta-schema "http://example.com/meta/core" needs CompileOptions.Loader`
	if _, err := Compile([]byte(`{"$schema":"http://example.com/meta/core"}`)); err == nil || err.Error() != want {
		t.Errorf("nil Loader: error %v; want %q", err, want)
	}
	for _, raw := range []string{
		`{"$vocabulary":{"https://example.com/v":true}}`,
		`{"$defs":{"a":{"$id":"a","$vocabulary":{}}}}`,
		`{"$schema":"https://json-schema.org/draft/2020-12/schema#","$defs":{"a":{"$schema":"https://json-schema.org/draft/2020-12/schema"}}}`,
	} {
		mustCompile(t, raw)
	}
}

// TestEmbeddedMetaSchemas checks that the 2020-12 meta-schemas resolve without
// a Loader call, and that a reference to the meta-schema checks schemas.
func TestEmbeddedMetaSchemas(t *testing.T) {
	l := newTestLoader(nil)
	s := l.compile(t, `{"$ref":"https://json-schema.org/draft/2020-12/schema"}`)
	if len(l.calls) != 0 {
		t.Fatalf("Loader calls %v", l.calls)
	}
	for _, body := range []string{`true`, `{}`, `{"type":"string","minLength":1}`, `{"$defs":{"a":{"items":{"$ref":"#"}}}}`, `{"unknown":1}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`1`, `{"type":1}`, `{"minLength":-1}`, `{"$defs":{"a":{"type":"float"}}}`, `{"items":{"properties":{"a":{"required":"a"}}}}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
	s = mustCompile(t, `{"$ref":"https://json-schema.org/draft/2020-12/meta/validation"}`)
	assertJSONModes(t, s, []byte(`{"minimum":"x"}`), false)
	assertJSONModes(t, s, []byte(`{"items":1}`), true)
}

// TestJSONSchemaFormatAssertionSuite runs the optional format-assertion file
// of the suite. Every group compiles, and every test passes.
func TestJSONSchemaFormatAssertionSuite(t *testing.T) {
	raw, err := os.ReadFile(suiteDir + "/optional/format-assertion.json")
	if err != nil {
		t.Fatal(err)
	}
	var groups []suiteGroup
	if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	for _, group := range groups {
		s, err := CompileOptions{Loader: suiteLoader}.Compile(group.Schema)
		if err != nil {
			t.Errorf("%s: %v", group.Description, err)
			continue
		}
		for _, test := range group.Tests {
			t.Run(group.Description+"/"+test.Description, func(t *testing.T) {
				assertJSONModes(t, s, test.Data, test.Valid)
			})
		}
	}
}

// FuzzSchemasSatisfyMetaSchema checks that each schema that Velo compiles with
// a standard dialect satisfies the meta-schema of that dialect. Velo does not
// check such a document against the meta-schema, so its own keyword checks
// must be at least as strict. The seeds are the schemas of the required suite
// files of each draft. Draft selects CompileOptions.DefaultDialect.
func FuzzSchemasSatisfyMetaSchema(f *testing.F) {
	dialects := []string{schemaDialect}
	dirs := []string{suiteDir}
	for _, draft := range suiteDrafts {
		dialects = append(dialects, draft.dialect)
		dirs = append(dirs, suiteDir+"/"+draft.name)
	}
	metas := map[string]*Schema{}
	for i, dir := range dirs {
		files, err := filepath.Glob(dir + "/*.json")
		if err != nil {
			f.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "unsupported.json") {
				continue
			}
			raw, err := os.ReadFile(file)
			if err != nil {
				f.Fatal(err)
			}
			var groups []suiteGroup
			if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
				f.Fatal(err)
			}
			for _, group := range groups {
				f.Add(uint8(i), []byte(group.Schema))
			}
		}
		metas[dialects[i]] = mustCompile(f, `{"$ref":"`+dialects[i]+`"}`)
	}
	f.Fuzz(func(t *testing.T, draft uint8, schema []byte) {
		if len(schema) > 4096 {
			t.Skip()
		}
		dialect := dialects[int(draft)%len(dialects)]
		documents := &schemaDocuments{load: suiteLoader, dialect: schemaDrafts[dialect], done: map[string]schemaDocument{}, metas: map[string]schemaMeta{}}
		c := newSchemaCompiler(documents, schemaBase)
		if _, err := c.compile(schema); err != nil {
			return
		}
		// A custom meta-schema can turn keywords off, and Velo then does
		// not check their values.
		meta := metas[c.dialect]
		if meta == nil {
			return
		}
		if !meta.CheckJSON(schema) {
			t.Fatalf("Velo compiles %s with dialect %s, but the meta-schema rejects it: %v", schema, c.dialect, meta.ValidateAllJSON(schema))
		}
	})
}
