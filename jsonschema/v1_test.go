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

var v1Options = CompileOptions{PreviewV1: true}

// compileV1 compiles schema in the v1 dialect with the documents in docs.
func compileV1(t *testing.T, schema string, docs map[string]string) *Schema {
	t.Helper()
	loader := newTestLoader(docs)
	s, err := CompileOptions{PreviewV1: true, DefaultDialect: draftV1.uri, Loader: loader.load}.Compile([]byte(schema))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestDraftV1(t *testing.T) {
	// The keywords are the properties of the meta-schema, without the
	// proposed keywords, which have no rules yet.
	raw, ok := metaSchemaFile(metaV1)
	if !ok {
		t.Fatal("no embedded v1 meta-schema")
	}
	var meta struct {
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatal(err)
	}
	delete(meta.Properties, "$vocabulary")
	delete(meta.Properties, "propertyDependencies")
	if got, want := slices.Sorted(maps.Keys(draftV1.keywords)), slices.Sorted(maps.Keys(meta.Properties)); !slices.Equal(got, want) {
		t.Errorf("keywords %v; want %v", got, want)
	}
	assertJSONModes(t, compileV1(t, string(raw), nil), raw, true)

	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// A keyword that starts with "x-" is an annotation with any value.
		{`{"x-note":{"type":"string"},"x-":1,"type":"integer"}`, `1`, nil},
		// format is an assertion.
		{`{"format":"email"}`, `"x"`, []velo.Issue{{Rule: "format"}}},
		{`{"format":"email"}`, `1`, nil},
		{`{"format":"date-time"}`, `"2022-07-08T00:14:07Z[Europe/London][u-ca=chinese]"`, nil},
		{`{"format":"time"}`, `"23:59:60Z"`, []velo.Issue{{Rule: "format"}}},
		// A minContains or maxContains failure reports contains, once.
		{`{"contains":{"type":"string"},"minContains":2}`, `["a",1]`, []velo.Issue{{Rule: "contains"}}},
		{`{"contains":{"type":"string"},"maxContains":1}`, `["a","b"]`, []velo.Issue{{Rule: "contains"}}},
		{`{"contains":{"type":"string"},"minContains":0}`, `[1]`, nil},
		{`{"contains":{"type":"string"},"minContains":3,"maxContains":1}`, `["a","b"]`, []velo.Issue{{Rule: "contains"}}},
		{`{"contains":{"type":"string"}}`, `[1]`, []velo.Issue{{Rule: "contains"}}},
		{`{"items":{"maximum":1},"contains":{"minimum":5},"maxContains":1,"minContains":3,"minItems":3}`, `[5,6]`, []velo.Issue{{Path: "/0", Rule: "maximum"}, {Path: "/1", Rule: "maximum"}, {Rule: "minItems"}, {Rule: "contains"}}},
		// $dynamicRef holds an anchor name, with or without "#". It targets
		// the outermost $dynamicAnchor of the dynamic scope, without the
		// bookending of 2020-12.
		{`{"$id":"http://e.com/r","$ref":"list","$defs":{"s":{"$dynamicAnchor":"item","type":"string"},"list":{"$id":"list","items":{"$dynamicRef":"item"},"$defs":{"d":{"$dynamicAnchor":"item"}}}}}`, `["a",1]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		{`{"$id":"http://e.com/r","$ref":"list","$defs":{"s":{"$dynamicAnchor":"item","type":"string"},"list":{"$id":"list","items":{"$dynamicRef":"#item"}}}}`, `["a",1]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		{`{"$id":"http://e.com/r","$ref":"list","$defs":{"list":{"$id":"list","items":{"$dynamicRef":"#item"},"$defs":{"d":{"$dynamicAnchor":"item","type":"integer"}}}}}`, `[1,"a"]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		// An $anchor is not a dynamic anchor, and can have the same name.
		{`{"$id":"http://e.com/r","$ref":"list","$defs":{"s":{"$anchor":"item","type":"string"},"list":{"$id":"list","items":{"$dynamicRef":"#item"},"$defs":{"d":{"$anchor":"item","$dynamicAnchor":"item"}}}}}`, `[1]`, nil},
		// Anchor names are XML NCNames, so they can have non-ASCII letters.
		{`{"$ref":"#größe","$defs":{"a":{"$anchor":"größe","type":"integer"}}}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		{`{"items":{"$dynamicRef":"élément"},"$dynamicAnchor":"élément","type":"array"}`, `[[[]],1]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		// $id and $ref are IRIs.
		{`{"$id":"http://e.com/ä/s","$ref":"t#a","$defs":{"t":{"$id":"t","$defs":{"x":{"$anchor":"a","type":"null"}}}}}`, `1`, []velo.Issue{{Rule: "type"}}},
		// An embedded resource can repeat $schema.
		{`{"$defs":{"a":{"$id":"http://e.com/a","$schema":"https://json-schema.org/v1","type":"null"}},"$ref":"http://e.com/a"}`, `1`, []velo.Issue{{Rule: "type"}}},
		// The content keywords keep their result apart.
		{`{"contentMediaType":"application/json"}`, `"{"`, nil},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"https://json-schema.org/v1",` + tc.schema[1:], `{"$schema":"https://json-schema.org/v1/2026",` + tc.schema[1:]} {
			opts := CompileOptions{PreviewV1: true, AssertContent: true}
			if schema == tc.schema {
				opts.DefaultDialect = draftV1.uri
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

	errorCases := []struct {
		options CompileOptions
		schema  string
		want    string
	}{
		// v1 is a preview.
		{CompileOptions{}, `{"$schema":"https://json-schema.org/v1"}`, "schema /$schema: the v1 dialect is a preview and needs CompileOptions.PreviewV1"},
		{CompileOptions{}, `{"$schema":"https://json-schema.org/v1/2026"}`, "schema /$schema: the v1 dialect is a preview and needs CompileOptions.PreviewV1"},
		{CompileOptions{DefaultDialect: "https://json-schema.org/v1"}, `{}`, `schema: CompileOptions.DefaultDialect "https://json-schema.org/v1": the v1 dialect is a preview and needs CompileOptions.PreviewV1`},
		{CompileOptions{}, `{"$ref":"https://json-schema.org/v1"}`, `schema https://json-schema.org/v1/2026#/$schema: the v1 dialect is a preview and needs CompileOptions.PreviewV1`},
		// $schema and $id have no fragment, also no empty one.
		{v1Options, `{"$schema":"https://json-schema.org/v1#"}`, "schema /$schema: expected an absolute URI without a fragment"},
		{CompileOptions{PreviewV1: true, DefaultDialect: "https://json-schema.org/v1#"}, `{}`, `schema: CompileOptions.DefaultDialect "https://json-schema.org/v1#" is not a supported dialect`},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$id":"http://e.com/a#"}`, "schema /$id: expected no fragment"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$id":"http://e.com/a b"}`, `schema /$id: expected an IRI reference`},
		// $schema is allowed only at the root of a resource.
		{v1Options, `{"$schema":"https://json-schema.org/v1","items":{"$schema":"https://json-schema.org/v1"}}`, "schema /items/$schema: expected only at the root of a resource"},
		// Unknown keywords are refused. IgnoreUnknown still ignores them,
		// but not the keywords that start with "$".
		{v1Options, `{"$schema":"https://json-schema.org/v1","foo":1}`, "schema /foo: unsupported keyword"},
		{CompileOptions{PreviewV1: true, IgnoreUnknown: true}, `{"$schema":"https://json-schema.org/v1","$foo":1}`, "schema /$foo: unsupported keyword"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$vocabulary":{}}`, "schema /$vocabulary: unsupported keyword"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","definitions":{}}`, "schema /definitions: unsupported keyword"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","dependencies":{}}`, "schema /dependencies: unsupported keyword"},
		// An unknown format is refused, also with IgnoreUnknown.
		{CompileOptions{PreviewV1: true, IgnoreUnknown: true}, `{"$schema":"https://json-schema.org/v1","format":"int8"}`, `schema /format: unknown format "int8"`},
		// $dynamicRef needs a $dynamicAnchor in its dynamic scope.
		{v1Options, `{"$schema":"https://json-schema.org/v1","items":{"$dynamicRef":"#a"}}`, `schema /items/$dynamicRef: no $dynamicAnchor "a" in the dynamic scope`},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$id":"http://e.com/r","$ref":"b","$defs":{"b":{"$id":"b","$dynamicRef":"a"},"c":{"$id":"c","$dynamicAnchor":"a"}}}`, `schema /$defs/b/$dynamicRef: no $dynamicAnchor "a" in the dynamic scope`},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$dynamicRef":"#/$defs/a","$defs":{"a":true}}`, "schema /$dynamicRef: expected an anchor name"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$dynamicRef":"1a"}`, "schema /$dynamicRef: expected an anchor name"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$dynamicAnchor":"a","$dynamicRef":"a"}`, "cycle of schemas"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$dynamicAnchor":"a","$ref":"#","$dynamicRef":"a"}`, "schema /$dynamicRef: $dynamicRef with $ref in the same schema is not supported"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$defs":{"a":{"$dynamicAnchor":"x"},"b":{"$dynamicAnchor":"x"}}}`, "schema /$defs/b/$dynamicAnchor: duplicate dynamic anchor in the same resource"},
		{v1Options, `{"$schema":"https://json-schema.org/v1","$dynamicAnchor":"1a"}`, "schema /$dynamicAnchor: expected a name that starts with a letter or underscore"},
		// A $ref cannot target a $dynamicAnchor.
		{v1Options, `{"$schema":"https://json-schema.org/v1","$ref":"#a","$defs":{"x":{"$dynamicAnchor":"a"}}}`, `schema /$ref: anchor in "#a" not found`},
	}
	for _, tc := range errorCases {
		if _, err := tc.options.Compile([]byte(tc.schema)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}

	// The earlier drafts keep their rules.
	for _, schema := range []string{`{"x-note":1}`, `{"$dynamicRef":"a"}`} {
		if _, err := (CompileOptions{PreviewV1: true}).Compile([]byte(schema)); err == nil {
			t.Errorf("2020-12 compiles %s", schema)
		}
	}
}

// TestDraftV1MetaSchema checks the embedded meta-schema at both of its URIs.
func TestDraftV1MetaSchema(t *testing.T) {
	loader := newTestLoader(map[string]string{
		"http://e.com/meta": `{"$schema":"https://json-schema.org/v1","$id":"http://e.com/meta","$ref":"https://json-schema.org/v1","required":["type"]}`,
	})
	for _, schema := range []string{`{"$ref":"https://json-schema.org/v1"}`, `{"$ref":"https://json-schema.org/v1/2026"}`, `{"allOf":[{"$ref":"https://json-schema.org/v1/2026"},{"$ref":"https://json-schema.org/v1"}]}`} {
		s, err := CompileOptions{PreviewV1: true, Loader: loader.load}.Compile([]byte(schema))
		if err != nil {
			t.Fatalf("%s: %v", schema, err)
		}
		for _, body := range []string{`true`, `{}`, `{"type":"string","x-a":1,"$comment":"c"}`, `{"$dynamicRef":"meta","$defs":{"a":{"$dynamicAnchor":"meta"}}}`} {
			assertJSONModes(t, s, []byte(body), true)
		}
		for _, body := range []string{`1`, `{"type":1}`, `{"foo":1}`, `{"$foo":1}`, `{"$id":"http://e.com/a#"}`, `{"$schema":"https://json-schema.org/v1#"}`, `{"$anchor":"1a"}`, `{"pattern":"("}`} {
			assertJSONModes(t, s, []byte(body), false)
		}
	}
	if len(loader.calls) != 0 {
		t.Errorf("Loader calls %v", loader.calls)
	}
	// A custom meta-schema of the v1 dialect checks each schema.
	if _, err := (CompileOptions{PreviewV1: true, Loader: loader.load}).Compile([]byte(`{"$schema":"http://e.com/meta","type":"string"}`)); err != nil {
		t.Error(err)
	}
	if _, err := (CompileOptions{PreviewV1: true, Loader: loader.load}).Compile([]byte(`{"$schema":"http://e.com/meta"}`)); err == nil || !strings.Contains(err.Error(), "does not satisfy the meta-schema") {
		t.Errorf("error %v", err)
	}
	if _, err := (CompileOptions{Loader: loader.load}).Compile([]byte(`{"$schema":"http://e.com/meta"}`)); err == nil || !strings.Contains(err.Error(), "needs CompileOptions.PreviewV1") {
		t.Errorf("error %v", err)
	}
}

// TestDraftV1Documents checks v1 documents together with 2020-12 documents.
func TestDraftV1Documents(t *testing.T) {
	docs := map[string]string{
		"http://e.com/v1":   `{"$schema":"https://json-schema.org/v1","type":"object","properties":{"a":{"format":"email"}},"x-owner":"me"}`,
		"http://e.com/2020": `{"$schema":"https://json-schema.org/draft/2020-12/schema","items":{"$ref":"http://e.com/v1"}}`,
	}
	s := compileV1(t, `{"$ref":"http://e.com/2020","unevaluatedItems":false}`, docs)
	assertJSONModes(t, s, []byte(`[{"a":"a@e.com"}]`), true)
	if got := assertJSONModes(t, s, []byte(`[{"a":"x"}]`), false); !slices.Equal(got, []velo.Issue{{Path: "/0/a", Rule: "format"}}) {
		t.Errorf("got %v", got)
	}
	// ValidateContent works for v1.
	loader := newTestLoader(nil)
	s, err := CompileOptions{PreviewV1: true, AssertContent: true, Loader: loader.load}.Compile([]byte(`{"$schema":"https://json-schema.org/v1","items":{"contentMediaType":"application/json"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.ValidateContent([]byte(`["{}","{"]`)); !slices.Equal(got, []ContentIssue{{"/1", "", "contentMediaType"}}) {
		t.Errorf("content issues %v", got)
	}
}

func TestDraftV1Formats(t *testing.T) {
	for _, tc := range []struct {
		check func(string) bool
		valid []string
		bad   []string
	}{
		{formatDateTimeExt, []string{
			"2022-07-08T00:14:07Z", "2022-07-08T00:14:07Z[Europe/London]", "2022-07-08T00:14:07Z[!Europe/London]",
			"2022-07-08T00:14:07Z[+01:00]", "2022-07-08T00:14:07Z[-23:59]", "2022-07-08T00:14:07Z[Etc/GMT+1]",
			"2022-07-08T00:14:07Z[.a/_b/c-d]", "2022-07-08T00:14:07Z[u-ca=chinese]", "2022-07-08T00:14:07Z[!u-ca=chinese]",
			"2022-07-08T00:14:07Z[_a=B1-c2]", "2022-07-08T00:14:07Z[UTC][a=b][c-1=d]", "1998-12-31T23:59:60Z[UTC]",
			"2022-07-08T00:14:07Z[+00:30]", "2022-07-08T00:14:07Z[A09Z]", "2022-07-08T00:14:07Z[z=a]", "2022-07-08T00:14:07Z[a09-=b]",
		}, []string{
			"2022-07-08T00:14:07Z[]", "2022-07-08T00:14:07Z[!]", "2022-07-08T00:14:07Z[UTC", "2022-07-08T00:14:07ZUTC]",
			"2022-07-08T00:14:07Z[UTC]x", "2022-07-08T00:14:07Z[UTC]]", "2022-07-08T00:14:07Z[UTC][",
			"2022-07-08T00:14:07Z[Europe//London]", "2022-07-08T00:14:07Z[/Europe]", "2022-07-08T00:14:07Z[Europe/]",
			"2022-07-08T00:14:07Z[1Europe]", "2022-07-08T00:14:07Z[-Europe]", "2022-07-08T00:14:07Z[..]",
			"2022-07-08T00:14:07Z[Europe/Lond on]", "2022-07-08T00:14:07Z[+01:60]", "2022-07-08T00:14:07Z[+24:00]",
			"2022-07-08T00:14:07Z[+0100]", "2022-07-08T00:14:07Z[!!UTC]", "2022-07-08T00:14:07Z[u-ca=]",
			"2022-07-08T00:14:07Z[u-ca=a--b]", "2022-07-08T00:14:07Z[u-ca=-a]", "2022-07-08T00:14:07Z[u-ca=a-]",
			"2022-07-08T00:14:07Z[u-ca=a_b]", "2022-07-08T00:14:07Z[=a]", "2022-07-08T00:14:07Z[1a=b]",
			"2022-07-08T00:14:07Z[a=b=c]", "2022-07-08T00:14:07Z[a=b][UTC]", "2022-07-08T00:14:07[UTC]",
			"2022-07-08T00:14:07Z[0abc]", "2022-07-08T00:14:07Z[9abc]", "2022-07-08T00:14:07Z[aA=b]",
		}},
		{formatTimeV1, []string{"23:59:59Z", "12:00:00.5+01:00", "00:00:00z"}, []string{"23:59:60Z", "15:59:60-08:00", "24:00:00Z", "12:00:00"}},
	} {
		for _, s := range tc.valid {
			if !tc.check(s) {
				t.Errorf("%q fails", s)
			}
		}
		for _, s := range tc.bad {
			if tc.check(s) {
				t.Errorf("%q passes", s)
			}
		}
	}
}
