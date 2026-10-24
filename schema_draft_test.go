package velo

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"maps"
	"slices"
	"strings"
	"testing"
)

const draft2019URI = "https://json-schema.org/draft/2019-09/schema"

// draft2019Options compiles a schema without $schema as draft 2019-09.
var draft2019Options = CompileOptions{DefaultDialect: draft2019URI}

// TestDraft2019Keywords checks the 2019-09 keywords and vocabularies against
// the "properties" of each embedded 2019-09 meta-schema.
func TestDraft2019Keywords(t *testing.T) {
	want := map[string]schemaVocab{}
	for _, name := range []string{"core", "applicator", "validation", "meta-data", "format", "content"} {
		uri := "https://json-schema.org/draft/2019-09/meta/" + name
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
		vocabularies := slices.Collect(maps.Keys(meta.Vocabulary))
		if len(vocabularies) != 1 || vocabularies[0] != "https://json-schema.org/draft/2019-09/vocab/"+name {
			t.Fatalf("%s: $vocabulary %v", name, vocabularies)
		}
		vocab := draft2019.vocabularies[vocabularies[0]]
		if vocab == 0 {
			t.Errorf("%s: unknown vocabulary", name)
		}
		for keyword := range meta.Properties {
			want[keyword] = vocab
		}
	}
	raw, _ := metaSchemaFile(draft2019URI)
	var meta struct {
		Vocabulary map[string]bool           `json:"$vocabulary"`
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(meta.Vocabulary)); !slices.Equal(got, slices.Sorted(maps.Keys(draft2019.vocabularies))) {
		t.Errorf("$vocabulary %v", got)
	}
	// The meta-schema itself keeps definitions and dependencies.
	want["definitions"], want["dependencies"] = vocabCore, vocabApplicator
	for keyword, vocab := range want {
		// A keyword of several vocabularies applies with any of them.
		if got, ok := draft2019.keywords[keyword]; !ok || got&vocab == 0 {
			t.Errorf("%s: vocabularies %b; want %b", keyword, got, vocab)
		}
	}
	for keyword := range draft2019.keywords {
		if _, ok := want[keyword]; !ok {
			t.Errorf("%s is in no 2019-09 meta-schema", keyword)
		}
	}
	s := mustCompile(t, string(raw))
	assertJSONModes(t, s, raw, true)
}

func TestDraft2019(t *testing.T) {
	cases := []struct {
		schema string
		body   string
		want   []Issue
	}{
		// An array of items schemas works as prefixItems. additionalItems
		// applies to the other items, and false reports its own rule.
		{`{"items":[{"type":"integer"}],"additionalItems":false}`, `[1,"a",2]`, []Issue{{"/1", "additionalItems"}, {"/2", "additionalItems"}}},
		{`{"items":[{"type":"integer"}],"additionalItems":false}`, `[1]`, nil},
		{`{"items":[{"type":"integer"}],"additionalItems":{"type":"string"}}`, `["a",1]`, []Issue{{"/0", "type"}, {"/1", "type"}}},
		{`{"items":[{}],"additionalItems":false,"contains":{"type":"string"}}`, `[1,2]`, []Issue{{"/1", "additionalItems"}, {"", "contains"}}},
		// Without an array of items schemas, additionalItems has no effect.
		{`{"items":{"type":"integer"},"additionalItems":false}`, `[1,2]`, nil},
		{`{"additionalItems":false}`, `[1,2]`, nil},
		// contains evaluates no items for unevaluatedItems.
		{`{"contains":{"type":"string"},"unevaluatedItems":false}`, `["a"]`, []Issue{{"/0", "unevaluatedItems"}}},
		{`{"items":[true],"additionalItems":{"type":"string"},"unevaluatedItems":false}`, `[1,"a"]`, nil},
		{`{"allOf":[{"items":[true]}],"unevaluatedItems":false}`, `[1,2]`, []Issue{{"/1", "unevaluatedItems"}}},
		// $recursiveRef "#" works like $ref "#" without $recursiveAnchor.
		{`{"properties":{"a":{"$recursiveRef":"#"}},"type":"object"}`, `{"a":{"a":1}}`, []Issue{{"/a/a", "type"}}},
		// With $recursiveAnchor true, it targets the outermost resource with
		// $recursiveAnchor true.
		{
			`{"$id":"http://example.com/strict","$recursiveAnchor":true,"$ref":"tree","unevaluatedProperties":false,"$defs":{"tree":{"$id":"tree","$recursiveAnchor":true,"properties":{"kids":{"items":{"$recursiveRef":"#"}}}}}}`,
			`{"kids":[{"kids":[],"x":1}]}`,
			[]Issue{{"/kids/0/x", "unevaluatedProperties"}},
		},
		{
			`{"$id":"http://example.com/loose","$ref":"tree","unevaluatedProperties":false,"$defs":{"tree":{"$id":"tree","$recursiveAnchor":true,"properties":{"kids":{"items":{"$recursiveRef":"#"}}}}}}`,
			`{"kids":[{"kids":[],"x":1}]}`,
			nil,
		},
		{`{"$recursiveAnchor":false,"properties":{"a":{"$recursiveRef":"#"}},"type":"object"}`, `{"a":1}`, []Issue{{"/a", "type"}}},
		// An anchor can have colons.
		{`{"$defs":{"a":{"$anchor":"a:b","type":"integer"}},"$ref":"#a:b"}`, `"x"`, []Issue{{"", "type"}}},
		// The compatibility keywords work as in 2020-12.
		{`{"definitions":{"a":{"type":"string"}},"dependencies":{"a":["b"]},"$ref":"#/definitions/a"}`, `1`, []Issue{{"", "type"}}},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"` + draft2019URI + `",` + tc.schema[1:]} {
			opts := draft2019Options
			if schema != tc.schema {
				opts = CompileOptions{}
			}
			s, err := opts.Compile([]byte(schema))
			if err != nil {
				t.Errorf("%s: %v", schema, err)
				continue
			}
			if got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil); !slices.Equal(got, tc.want) {
				t.Errorf("%s with %s: %v; want %v", schema, tc.body, got, tc.want)
			}
		}
	}

	// The 2020-12 dialect gives contains its own meaning.
	s := mustCompile(t, `{"contains":{"type":"string"},"unevaluatedItems":false}`)
	assertJSONModes(t, s, []byte(`["a"]`), true)

	errorCases := []struct {
		opts   CompileOptions
		schema string
		want   string
	}{
		{draft2019Options, `{"prefixItems":[{}]}`, "schema /prefixItems: unsupported keyword"},
		{draft2019Options, `{"$dynamicRef":"#a"}`, "schema /$dynamicRef: unsupported keyword"},
		{CompileOptions{}, `{"$recursiveRef":"#"}`, "schema /$recursiveRef: unsupported keyword"},
		{CompileOptions{}, `{"additionalItems":false}`, "schema /additionalItems: unsupported keyword"},
		{draft2019Options, `{"$recursiveRef":"#/$defs/a"}`, `schema /$recursiveRef: expected "#"`},
		{draft2019Options, `{"$recursiveRef":1}`, "schema /$recursiveRef: expected a string"},
		{draft2019Options, `{"$ref":"#","$recursiveRef":"#"}`, "schema /$recursiveRef: $recursiveRef with $ref in the same schema is not supported"},
		{draft2019Options, `{"$recursiveAnchor":"true"}`, "schema /$recursiveAnchor: expected a boolean"},
		{draft2019Options, `{"items":{"$recursiveAnchor":true}}`, "schema /items/$recursiveAnchor: expected true only at the root of a resource"},
		{draft2019Options, `{"items":[]}`, "schema /items: expected a nonempty array of schemas"},
		{draft2019Options, `{"items":[1]}`, "schema /items/0: expected an object or boolean schema"},
		{draft2019Options, `{"$anchor":"_a"}`, "schema /$anchor: expected a name that starts with a letter"},
		{CompileOptions{}, `{"$anchor":"a:b"}`, "schema /$anchor: expected a name that starts with a letter or underscore"},
		{CompileOptions{DefaultDialect: "http://json-schema.org/draft-03/schema#"}, `{}`, `schema: CompileOptions.DefaultDialect "http://json-schema.org/draft-03/schema#" is not a supported dialect`},
		{CompileOptions{DefaultDialect: "http://example.com/meta"}, `{}`, `schema: CompileOptions.DefaultDialect "http://example.com/meta" is not a supported dialect`},
		{CompileOptions{}, `{"$defs":{"a":{"$id":"a","$schema":"` + draft2019URI + `"}}}`, "schema /$defs/a/$schema: an embedded schema must use the dialect of its document"},
	}
	for _, tc := range errorCases {
		if _, err := tc.opts.Compile([]byte(tc.schema)); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}
	for _, dialect := range []string{schemaDialect, schemaDialect + "#", draft2019URI + "#"} {
		if _, err := (CompileOptions{DefaultDialect: dialect}).Compile([]byte(`{}`)); err != nil {
			t.Errorf("%s: %v", dialect, err)
		}
	}
}

// TestDraft2019Documents checks the dialect of loaded documents, meta-schemas,
// and the embedded 2019-09 meta-schemas.
func TestDraft2019Documents(t *testing.T) {
	docs := map[string]string{
		"http://example.com/items.json":  `{"items":[{"type":"integer"}]}`,
		"http://example.com/format-true": `{"$schema":"` + draft2019URI + `","$vocabulary":{"https://json-schema.org/draft/2019-09/vocab/core":true,"https://json-schema.org/draft/2019-09/vocab/format":true}}`,
		"http://example.com/format":      `{"$schema":"` + draft2019URI + `","$vocabulary":{"https://json-schema.org/draft/2019-09/vocab/core":true,"https://json-schema.org/draft/2019-09/vocab/format":false}}`,
		"http://example.com/no-core":     `{"$schema":"` + draft2019URI + `","$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true}}`,
	}
	// A loaded document without $schema uses DefaultDialect.
	s, err := CompileOptions{DefaultDialect: draft2019URI, Loader: newTestLoader(docs).load}.Compile([]byte(`{"$ref":"http://example.com/items.json"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`["a"]`), false)
	if _, err := (CompileOptions{Loader: newTestLoader(docs).load}).Compile([]byte(`{"$ref":"http://example.com/items.json"}`)); err == nil {
		t.Error("2020-12 compiled an array of items schemas")
	}
	// The 2019-09 format vocabulary asserts formats only with true.
	s = newTestLoader(docs).compile(t, `{"$schema":"http://example.com/format-true","format":"ipv4"}`)
	assertJSONModes(t, s, []byte(`"x"`), false)
	s = newTestLoader(docs).compile(t, `{"$schema":"http://example.com/format","format":"ipv4"}`)
	assertJSONModes(t, s, []byte(`"x"`), true)
	if _, err := (CompileOptions{Loader: newTestLoader(docs).load}).Compile([]byte(`{"$schema":"http://example.com/no-core"}`)); err == nil || !strings.Contains(err.Error(), `unknown required vocabulary "https://json-schema.org/draft/2020-12/vocab/core"`) {
		t.Errorf("2020-12 vocabulary in a 2019-09 meta-schema: error %v", err)
	}

	// The embedded meta-schemas resolve without a Loader call.
	empty := newTestLoader(nil)
	s = empty.compile(t, `{"$ref":"`+draft2019URI+`"}`)
	if len(empty.calls) != 0 {
		t.Fatalf("Loader calls %v", empty.calls)
	}
	for _, body := range []string{`true`, `{"items":[{"type":"string"}],"additionalItems":false}`, `{"$recursiveAnchor":true,"$defs":{"a":{"$recursiveRef":"#"}}}`, `{"definitions":{"a":{}}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`{"items":[{"type":1}]}`, `{"$defs":{"a":{"minLength":-1}}}`, `{"$recursiveAnchor":1}`, `{"$anchor":"_a"}`, `{"dependencies":{"a":[1]}}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}

// TestDraft2019Allocations checks that the 2019-09 keywords add no
// allocations to validation.
func TestDraft2019Allocations(t *testing.T) {
	body := []byte(`[1,"a",[2,3],{"b":4}]`)
	for _, pair := range [][2]string{
		{`{"prefixItems":[{"type":"integer"}],"items":{"type":["string","array","object"]}}`, `{"items":[{"type":"integer"}],"additionalItems":{"type":["string","array","object"]}}`},
		{`{"prefixItems":[{"type":"integer"},true,true,true],"items":false}`, `{"items":[{"type":"integer"},true,true,true],"additionalItems":false}`},
		{`{"$id":"http://example.com/a","$dynamicAnchor":"n","items":{"$dynamicRef":"#n"}}`, `{"$id":"http://example.com/a","$recursiveAnchor":true,"items":{"$recursiveRef":"#"}}`},
		{`{"contains":{"type":"integer"},"items":true}`, `{"contains":{"type":"integer"},"items":true}`},
	} {
		plain := mustCompile(t, pair[0])
		s, err := draft2019Options.Compile([]byte(pair[1]))
		if err != nil {
			t.Fatal(err)
		}
		want := testing.AllocsPerRun(100, func() { plain.CheckJSON(body) })
		if got := testing.AllocsPerRun(100, func() { s.CheckJSON(body) }); got != want {
			t.Errorf("%s: %v allocations; want %v", pair[1], got, want)
		}
	}
}
