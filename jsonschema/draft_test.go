package jsonschema

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

const draft2019URI = "https://json-schema.org/draft/2019-09/schema"

// draft2019Options compiles a schema without $schema as draft 2019-09.
var draft2019Options = CompileOptions{DefaultDialect: draft2019URI}

// TestDraft2019Keywords checks the 2019-09 keywords and vocabularies against
// the "properties" of each embedded 2019-09 meta-schema.
func TestDraft2019Keywords(t *testing.T) {
	want := map[string]schemaVocab{}
	for _, name := range []string{"core", "applicator", "validation", "meta-data", "format", "content"} {
		vocab, properties := draft2019Vocabulary(t, name)
		for keyword := range properties {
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

// draft2019Vocabulary returns the vocabulary of the embedded 2019-09
// vocabulary meta-schema of name, and the "properties" of that meta-schema.
func draft2019Vocabulary(t *testing.T, name string) (vocab schemaVocab, properties map[string]jsontext.Value) {
	t.Helper()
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
	vocab = draft2019.vocabularies[vocabularies[0]]
	if vocab == 0 {
		t.Errorf("%s: unknown vocabulary", name)
	}
	return vocab, meta.Properties
}

func TestDraft2019(t *testing.T) {
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// An array of items schemas works as prefixItems. additionalItems
		// applies to the other items, and false reports its own rule.
		{`{"items":[{"type":"integer"}],"additionalItems":false}`, `[1,"a",2]`, []velo.Issue{{Path: "/1", Rule: "additionalItems"}, {Path: "/2", Rule: "additionalItems"}}},
		{`{"items":[{"type":"integer"}],"additionalItems":false}`, `[1]`, nil},
		{`{"items":[{"type":"integer"}],"additionalItems":{"type":"string"}}`, `["a",1]`, []velo.Issue{{Path: "/0", Rule: "type"}, {Path: "/1", Rule: "type"}}},
		{`{"items":[{}],"additionalItems":false,"contains":{"type":"string"}}`, `[1,2]`, []velo.Issue{{Path: "/1", Rule: "additionalItems"}, {Rule: "contains"}}},
		// Without an array of items schemas, additionalItems has no effect.
		{`{"items":{"type":"integer"},"additionalItems":false}`, `[1,2]`, nil},
		{`{"additionalItems":false}`, `[1,2]`, nil},
		// contains evaluates no items for unevaluatedItems.
		{`{"contains":{"type":"string"},"unevaluatedItems":false}`, `["a"]`, []velo.Issue{{Path: "/0", Rule: "unevaluatedItems"}}},
		{`{"items":[true],"additionalItems":{"type":"string"},"unevaluatedItems":false}`, `[1,"a"]`, nil},
		{`{"allOf":[{"items":[true]}],"unevaluatedItems":false}`, `[1,2]`, []velo.Issue{{Path: "/1", Rule: "unevaluatedItems"}}},
		// $recursiveRef "#" works like $ref "#" without $recursiveAnchor.
		{`{"properties":{"a":{"$recursiveRef":"#"}},"type":"object"}`, `{"a":{"a":1}}`, []velo.Issue{{Path: "/a/a", Rule: "type"}}},
		// With $recursiveAnchor true, it targets the outermost resource with
		// $recursiveAnchor true.
		{
			`{"$id":"http://example.com/strict","$recursiveAnchor":true,"$ref":"tree","unevaluatedProperties":false,"$defs":{"tree":{"$id":"tree","$recursiveAnchor":true,"properties":{"kids":{"items":{"$recursiveRef":"#"}}}}}}`,
			`{"kids":[{"kids":[],"x":1}]}`,
			[]velo.Issue{{Path: "/kids/0/x", Rule: "unevaluatedProperties"}},
		},
		{
			`{"$id":"http://example.com/loose","$ref":"tree","unevaluatedProperties":false,"$defs":{"tree":{"$id":"tree","$recursiveAnchor":true,"properties":{"kids":{"items":{"$recursiveRef":"#"}}}}}}`,
			`{"kids":[{"kids":[],"x":1}]}`,
			nil,
		},
		{`{"$recursiveAnchor":false,"properties":{"a":{"$recursiveRef":"#"}},"type":"object"}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		// An anchor can have colons.
		{`{"$defs":{"a":{"$anchor":"a:b","type":"integer"}},"$ref":"#a:b"}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		// The compatibility keywords work as in 2020-12.
		{`{"definitions":{"a":{"type":"string"}},"dependencies":{"a":["b"]},"$ref":"#/definitions/a"}`, `1`, []velo.Issue{{Rule: "type"}}},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"` + draft2019URI + `",` + tc.schema[1:]} {
			opts := draft2019Options
			if schema != tc.schema {
				opts = CompileOptions{}
			}
			assertSchemaIssues(t, opts, schema, tc.body, tc.want)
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
		{CompileOptions{DefaultDialect: "http://json-schema.org/draft-02/schema#"}, `{}`, `schema: CompileOptions.DefaultDialect "http://json-schema.org/draft-02/schema#" is not a supported dialect`},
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
	assertDraftAllocations(t, draft2019Options, [][2]string{
		{`{"prefixItems":[{"type":"integer"}],"items":{"type":["string","array","object"]}}`, `{"items":[{"type":"integer"}],"additionalItems":{"type":["string","array","object"]}}`},
		{`{"prefixItems":[{"type":"integer"},true,true,true],"items":false}`, `{"items":[{"type":"integer"},true,true,true],"additionalItems":false}`},
		{`{"$id":"http://example.com/a","$dynamicAnchor":"n","items":{"$dynamicRef":"#n"}}`, `{"$id":"http://example.com/a","$recursiveAnchor":true,"items":{"$recursiveRef":"#"}}`},
		{`{"contains":{"type":"integer"},"items":true}`, `{"contains":{"type":"integer"},"items":true}`},
	})
}

// assertDraftAllocations checks that each pair of a 2020-12 schema and a
// schema that opts compiles has the same validation allocations.
func assertDraftAllocations(t *testing.T, opts CompileOptions, pairs [][2]string) {
	t.Helper()
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	body := []byte(`[1,"a",[2,3],{"b":4}]`)
	for _, pair := range pairs {
		plain := mustCompile(t, pair[0])
		s, err := opts.Compile([]byte(pair[1]))
		if err != nil {
			t.Fatal(err)
		}
		want := testing.AllocsPerRun(100, func() { plain.IsValid(body) })
		if got := testing.AllocsPerRun(100, func() { s.IsValid(body) }); got != want {
			t.Errorf("%s: %v allocations; want %v", pair[1], got, want)
		}
	}
}

const draft7URI = "http://json-schema.org/draft-07/schema"

// draft7Options compiles a schema without $schema as draft 7.
var draft7Options = CompileOptions{DefaultDialect: draft7URI}

// TestDraft7Keywords checks the draft 7 keywords against the "properties" of
// the embedded draft 7 meta-schema.
func TestDraft7Keywords(t *testing.T) { assertDraftKeywords(t, draft7) }

// assertSchemaIssues compiles schema with opts and checks that body gives the
// issues want in each result mode.
func assertSchemaIssues(t *testing.T, opts CompileOptions, schema, body string, want []velo.Issue) {
	t.Helper()
	s, err := opts.Compile([]byte(schema))
	if err != nil {
		t.Errorf("%s: %v", schema, err)
		return
	}
	if got := assertJSONModes(t, s, []byte(body), want == nil); !slices.Equal(got, want) {
		t.Errorf("%s with %s: %v; want %v", schema, body, got, want)
	}
}

// assertDraftKeywords checks the keywords of a draft without vocabularies
// against the "properties" of its embedded meta-schema and the extra names.
// The meta-schema must satisfy itself.
func assertDraftKeywords(t *testing.T, draft *schemaDraft, extra ...string) {
	t.Helper()
	raw, ok := metaSchemaFile(draft.uri)
	if !ok {
		t.Fatalf("no embedded %s", draft.uri)
	}
	var meta struct {
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	for _, name := range extra {
		meta.Properties[name] = nil
	}
	if got, want := slices.Sorted(maps.Keys(draft.keywords)), slices.Sorted(maps.Keys(meta.Properties)); !slices.Equal(got, want) {
		t.Errorf("keywords %v; want %v", got, want)
	}
	for keyword, vocab := range draft.keywords {
		if vocab == 0 {
			t.Errorf("%s: no vocabulary", keyword)
		}
	}
	s := mustCompile(t, string(raw))
	assertJSONModes(t, s, raw, true)
}

func TestDraft7(t *testing.T) {
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// $ref ignores its sibling keywords.
		{`{"definitions":{"a":{"type":"integer"}},"$ref":"#/definitions/a","type":"string"}`, `1`, nil},
		{`{"definitions":{"a":{"type":"integer"}},"$ref":"#/definitions/a","type":"string"}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		// A sibling $id does not change the base URI of $ref.
		{
			`{"$id":"http://example.com/a/b.json","definitions":{"c":{"$id":"c.json","type":"integer"}},"properties":{"p":{"$id":"http://example.com/other/x.json","$ref":"c.json"}}}`,
			`{"p":"x"}`,
			[]velo.Issue{{Path: "/p", Rule: "type"}},
		},
		// A $id with only a fragment names an anchor in its resource.
		{`{"definitions":{"a":{"$id":"#foo","type":"integer"}},"$ref":"#foo"}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		{
			`{"$id":"http://example.com/root.json","definitions":{"b":{"$id":"other.json","definitions":{"x":{"$id":"#bar","type":"string"}}}},"items":{"$ref":"other.json#bar"}}`,
			`["a",1]`,
			[]velo.Issue{{Path: "/1", Rule: "type"}},
		},
		// items and additionalItems work as in 2019-09.
		{`{"items":[{"type":"integer"}],"additionalItems":false}`, `[1,"a"]`, []velo.Issue{{Path: "/1", Rule: "additionalItems"}}},
		// dependencies takes property names and schemas.
		{`{"dependencies":{"a":["b"],"c":{"required":["d"]}}}`, `{"a":1,"b":2,"c":3,"d":4}`, nil},
		{`{"dependencies":{"a":["b"]}}`, `{"a":1}`, []velo.Issue{{Path: "/b", Rule: "dependencies"}}},
		{`{"dependencies":{"c":{"required":["d"]}}}`, `{"c":1}`, []velo.Issue{{Path: "/d", Rule: "required"}}},
		// The content keywords are annotations.
		{`{"contentMediaType":"application/json","contentEncoding":"base64"}`, `"not base64"`, nil},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"` + draft7URI + `#",` + tc.schema[1:], `{"$schema":"https://json-schema.org/draft-07/schema",` + tc.schema[1:]} {
			opts := draft7Options
			if schema != tc.schema {
				opts = CompileOptions{}
			}
			assertSchemaIssues(t, opts, schema, tc.body, tc.want)
		}
	}

	// The 2020-12 dialect allows an empty enum and repeated values.
	for _, schema := range []string{`{"enum":[]}`, `{"enum":[1,1]}`} {
		mustCompile(t, schema)
	}

	errorCases := []struct {
		schema string
		want   string
	}{
		{`{"$defs":{}}`, "schema /$defs: unsupported keyword"},
		{`{"$anchor":"a"}`, "schema /$anchor: unsupported keyword"},
		{`{"dependentRequired":{}}`, "schema /dependentRequired: unsupported keyword"},
		{`{"unevaluatedProperties":false}`, "schema /unevaluatedProperties: unsupported keyword"},
		{`{"$recursiveRef":"#"}`, "schema /$recursiveRef: unsupported keyword"},
		{`{"format":"duration"}`, `schema /format: unknown format "duration"`},
		{`{"$id":"#/definitions/a"}`, "schema /$id: expected a name that starts with a letter"},
		{`{"$id":"other.json#foo"}`, "schema /$id: expected no fragment, or only a fragment"},
		{`{"definitions":{"a":{"$id":"#x"},"b":{"$id":"#x"}}}`, "schema /definitions/b/$id: duplicate anchor in the same resource"},
		{`{"$ref":"#","$id":1}`, "schema /$id: expected a string"},
		{`{"$ref":"#","$id":"a b"}`, "schema /$id: expected a URI reference"},
		{`{"$ref":"#","minLength":-1}`, "schema /minLength: "},
		{`{"enum":[]}`, "schema /enum: expected a nonempty array of unique values"},
		{`{"enum":[1,1]}`, "schema /enum: expected a nonempty array of unique values"},
		{`{"enum":[{"a":1},{"a":1}]}`, "schema /enum: expected a nonempty array of unique values"},
	}
	for _, tc := range errorCases {
		if _, err := draft7Options.Compile([]byte(tc.schema)); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}
}

// TestDraft7Documents checks the dialect of loaded documents, custom
// meta-schemas, and the embedded draft 7 meta-schema.
func TestDraft7Documents(t *testing.T) {
	docs := map[string]string{
		"http://example.com/ref.json": `{"definitions":{"a":{"type":"integer"}},"$ref":"#/definitions/a","type":"string"}`,
		"http://example.com/meta":     `{"$schema":"` + draft7URI + `#","properties":{"minimum":{"type":"integer"}}}`,
	}
	// A loaded document without $schema uses DefaultDialect.
	s, err := CompileOptions{DefaultDialect: draft7URI, Loader: newTestLoader(docs).load}.Compile([]byte(`{"$ref":"http://example.com/ref.json"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`1`), true)
	s = newTestLoader(docs).compile(t, `{"$ref":"http://example.com/ref.json"}`)
	assertJSONModes(t, s, []byte(`1`), false)
	// A custom meta-schema with the draft 7 dialect gives draft 7 rules.
	s = newTestLoader(docs).compile(t, `{"$schema":"http://example.com/meta","definitions":{"a":{"type":"integer"}},"$ref":"#/definitions/a","type":"string"}`)
	assertJSONModes(t, s, []byte(`1`), true)
	if _, err := (CompileOptions{Loader: newTestLoader(docs).load}).Compile([]byte(`{"$schema":"http://example.com/meta","minimum":1.5}`)); err == nil {
		t.Error("compiled a schema that its meta-schema rejects")
	}

	// The embedded meta-schema resolves without a Loader call.
	empty := newTestLoader(nil)
	s = empty.compile(t, `{"$ref":"`+draft7URI+`#"}`)
	if len(empty.calls) != 0 {
		t.Fatalf("Loader calls %v", empty.calls)
	}
	for _, body := range []string{`true`, `{"$id":"#a","items":[{"type":"string"}],"additionalItems":false}`, `{"enum":[1]}`, `{"dependencies":{"a":["b"],"c":{}}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`{"enum":[]}`, `{"enum":[1,1]}`, `{"type":"x"}`, `{"definitions":{"a":{"minLength":-1}}}`, `{"dependencies":{"a":[1]}}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}

// TestDraft7Allocations checks that the draft 7 rules add no allocations to
// validation.
func TestDraft7Allocations(t *testing.T) {
	assertDraftAllocations(t, draft7Options, [][2]string{
		{`{"$ref":"#/$defs/a","$defs":{"a":{"items":{"type":["integer","string","array","object"]}}}}`, `{"$ref":"#/definitions/a","definitions":{"a":{"items":{"type":["integer","string","array","object"]}}},"type":"string"}`},
		{`{"$defs":{"a":{"$anchor":"x","type":["integer","string","array","object"]}},"items":{"$ref":"#x"}}`, `{"definitions":{"a":{"$id":"#x","type":["integer","string","array","object"]}},"items":{"$ref":"#x"}}`},
		{`{"dependentRequired":{"b":["c"]},"dependentSchemas":{"d":false},"items":true}`, `{"dependencies":{"b":["c"],"d":false},"items":true}`},
	})
}

const draft6URI = "http://json-schema.org/draft-06/schema"

// TestDraft6 checks the keywords and formats that draft 6 does not have. The
// other rules are the draft 7 rules.
func TestDraft6(t *testing.T) {
	// Velo also accepts the draft 7 $comment.
	assertDraftKeywords(t, draft6, "$comment")
	opts := CompileOptions{DefaultDialect: draft6URI}
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		{`{"definitions":{"a":{"$id":"#a","type":"integer"}},"$ref":"#a","type":"string"}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		{`{"items":[{"const":1}],"additionalItems":false,"contains":{"const":1}}`, `[1,1]`, []velo.Issue{{Path: "/1", Rule: "additionalItems"}}},
		{`{"propertyNames":{"maxLength":1},"dependencies":{"a":false}}`, `{"a":1,"bc":2}`, []velo.Issue{{Path: "/bc", Rule: "propertyNames"}, {Rule: "false"}}},
		{`{"examples":[1],"format":"regex"}`, `"("`, nil},
	}
	for _, tc := range cases {
		s, err := opts.Compile([]byte(tc.schema))
		if err != nil {
			t.Errorf("%s: %v", tc.schema, err)
			continue
		}
		if got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil); !slices.Equal(got, tc.want) {
			t.Errorf("%s with %s: %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	// The draft 6 meta-schema uses the regex format.
	s, err := CompileOptions{DefaultDialect: draft6URI, AssertFormat: true}.Compile([]byte(`{"format":"regex"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`"("`), false)

	for _, uri := range []string{draft6URI, draft4URI} {
		if _, err := (CompileOptions{DefaultDialect: uri}).Compile([]byte(`{"$comment":"x"}`)); err != nil {
			t.Errorf("$comment in %s: %v", uri, err)
		}
	}
	for _, schema := range []string{`{"if":true}`, `{"readOnly":true}`, `{"contentMediaType":"text/plain"}`, `{"format":"date"}`, `{"format":"idn-email"}`} {
		if _, err := opts.Compile([]byte(schema)); err == nil {
			t.Errorf("%s compiled", schema)
		}
		if _, err := (CompileOptions{DefaultDialect: draft6URI, IgnoreUnknown: true}).Compile([]byte(schema)); err != nil {
			t.Errorf("%s with IgnoreUnknown: %v", schema, err)
		}
	}
	empty := newTestLoader(nil)
	s = empty.compile(t, `{"$ref":"`+draft6URI+`#"}`)
	if len(empty.calls) != 0 {
		t.Fatalf("Loader calls %v", empty.calls)
	}
	assertJSONModes(t, s, []byte(`{"examples":[1],"const":null}`), true)
	assertJSONModes(t, s, []byte(`{"examples":1}`), false)
}

const draft4URI = "http://json-schema.org/draft-04/schema"

// draft4Options compiles a schema without $schema as draft 4.
var draft4Options = CompileOptions{DefaultDialect: draft4URI}

func TestDraft4(t *testing.T) {
	// The draft 4 meta-schema has no $ref property. JSON Reference defines
	// $ref. Velo also accepts the draft 7 $comment.
	assertDraftKeywords(t, draft4, "$ref", "$comment")
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// exclusiveMaximum and exclusiveMinimum change maximum and minimum.
		{`{"maximum":5,"exclusiveMaximum":true}`, `5`, []velo.Issue{{Rule: "maximum"}}},
		{`{"maximum":5,"exclusiveMaximum":true}`, `4.9`, nil},
		{`{"maximum":5,"exclusiveMaximum":false}`, `5`, nil},
		{`{"minimum":5,"exclusiveMinimum":true}`, `5`, []velo.Issue{{Rule: "minimum"}}},
		{`{"minimum":5}`, `5`, nil},
		// An integer has no fraction or exponent part.
		{`{"type":"integer"}`, `1.0`, []velo.Issue{{Rule: "type"}}},
		{`{"type":"integer"}`, `1e2`, []velo.Issue{{Rule: "type"}}},
		{`{"type":"integer"}`, `-0`, nil},
		{`{"type":["integer","string"]}`, `2.0`, []velo.Issue{{Rule: "type"}}},
		{`{"type":["integer","number"]}`, `2.0`, nil},
		{`{"type":"number"}`, `2.0`, nil},
		// id sets the base URI. id with only a fragment names an anchor.
		{
			`{"id":"http://example.com/a.json","definitions":{"b":{"id":"#b","type":"string"},"c":{"id":"c.json","type":"integer"}},"items":[{"$ref":"#b"},{"$ref":"c.json"}]}`,
			`[1,"x"]`,
			[]velo.Issue{{Path: "/0", Rule: "type"}, {Path: "/1", Rule: "type"}},
		},
		// $ref ignores its sibling keywords, also id.
		{`{"id":"http://example.com/a.json","definitions":{"a":{"type":"integer"}},"items":{"id":"http://example.com/b/","$ref":"#/definitions/a","type":"string"}}`, `[1]`, nil},
		// A boolean is a schema in additionalItems and additionalProperties.
		{`{"properties":{"a":{}},"additionalProperties":false}`, `{"b":1}`, []velo.Issue{{Path: "/b", Rule: "additionalProperties"}}},
		{`{"items":[{}],"additionalItems":false}`, `[1,2]`, []velo.Issue{{Path: "/1", Rule: "additionalItems"}}},
		{`{"additionalProperties":true,"additionalItems":true}`, `{"b":1}`, nil},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"` + draft4URI + `#",` + tc.schema[1:]} {
			opts := draft4Options
			if schema != tc.schema {
				opts = CompileOptions{}
			}
			assertSchemaIssues(t, opts, schema, tc.body, tc.want)
		}
	}

	errorCases := []struct {
		schema string
		want   string
	}{
		{`true`, "schema : expected an object schema"},
		{`{"items":true}`, "schema /items: expected an object schema"},
		{`{"not":false}`, "schema /not: expected an object schema"},
		{`{"definitions":{"a":true}}`, "schema /definitions/a: expected an object schema"},
		{`{"properties":{"additionalProperties":true}}`, "schema /properties/additionalProperties: expected an object schema"},
		{`{"additionalProperties":{"items":true}}`, "schema /additionalProperties/items: expected an object schema"},
		{`{"dependencies":{"a":true}}`, "schema /dependencies/a: expected an object schema"},
		{`{"exclusiveMaximum":true}`, "schema /exclusiveMaximum: expected maximum in the same schema"},
		{`{"minimum":1,"exclusiveMinimum":1}`, "schema /exclusiveMinimum: expected a boolean"},
		{`{"required":[]}`, "schema /required: expected a nonempty array of property names"},
		{`{"dependencies":{"a":[]}}`, "schema /dependencies: expected nonempty arrays of property names"},
		{`{"minLength":1.0}`, "schema /minLength: expected a nonnegative integer"},
		{`{"maxItems":1e1}`, "schema /maxItems: expected a nonnegative integer"},
		{`{"id":1}`, "schema /id: expected a string"},
		{`{"id":"#/a"}`, "schema /id: expected a name that starts with a letter"},
		{`{"id":"a.json#b"}`, "schema /id: expected no fragment, or only a fragment"},
		{`{"$ref":"#","id":1}`, "schema /id: expected a string"},
		{`{"$id":"a.json"}`, "schema /$id: unsupported keyword"},
		{`{"const":1}`, "schema /const: unsupported keyword"},
		{`{"contains":{}}`, "schema /contains: unsupported keyword"},
		{`{"propertyNames":{}}`, "schema /propertyNames: unsupported keyword"},
		{`{"examples":[]}`, "schema /examples: unsupported keyword"},
		{`{"format":"uri-reference"}`, `schema /format: unknown format "uri-reference"`},
	}
	for _, tc := range errorCases {
		if _, err := draft4Options.Compile([]byte(tc.schema)); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}
	// The later drafts keep their own rules.
	for _, schema := range []string{`{"items":true}`, `{"required":[]}`, `{"minLength":1.0}`} {
		mustCompile(t, schema)
	}
	s := mustCompile(t, `{"type":"integer"}`)
	assertJSONModes(t, s, []byte(`1.0`), true)

	// The embedded meta-schema resolves without a Loader call.
	empty := newTestLoader(nil)
	s = empty.compile(t, `{"$ref":"`+draft4URI+`#"}`)
	if len(empty.calls) != 0 {
		t.Fatalf("Loader calls %v", empty.calls)
	}
	for _, body := range []string{`{"id":"#a","maximum":1,"exclusiveMaximum":true,"additionalProperties":false}`, `{"required":["a"],"dependencies":{"a":["b"],"c":{}}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`true`, `{"exclusiveMaximum":true}`, `{"items":true}`, `{"required":[]}`, `{"maxLength":1.0}`, `{"enum":[1,1]}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}

// TestDraft4Allocations checks that the draft 4 rules add no allocations to
// validation.
func TestDraft4Allocations(t *testing.T) {
	assertDraftAllocations(t, draft4Options, [][2]string{
		{`{"items":{"type":["integer","string","array","object"],"exclusiveMaximum":5}}`, `{"items":{"type":["integer","string","array","object"],"maximum":5,"exclusiveMaximum":true}}`},
		{`{"$defs":{"a":{"$anchor":"x","type":["integer","string","array","object"]}},"items":{"$ref":"#x"}}`, `{"definitions":{"a":{"id":"#x","type":["integer","string","array","object"]}},"items":{"$ref":"#x"}}`},
	})
}
