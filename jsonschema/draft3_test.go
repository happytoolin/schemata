package jsonschema

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

const draft3URI = "http://json-schema.org/draft-03/schema"

var draft3Options = CompileOptions{DefaultDialect: draft3URI}

func TestDraft3(t *testing.T) {
	// The draft 3 meta-schema has no definitions. Velo accepts them, as the
	// suite expects, and the draft 7 $comment.
	assertDraftKeywords(t, draft3, "$comment", "definitions")
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// A value passes type with one type name or one schema.
		{`{"type":["integer",{"minimum":1.5}]}`, `1.5`, nil},
		{`{"type":["integer",{"minimum":1.5}]}`, `1`, nil},
		{`{"type":["integer",{"minimum":1.5}]}`, `1.0`, []velo.Issue{{Rule: "type"}}},
		{`{"type":["string",{"type":"object","required":true}]}`, `{}`, nil},
		{`{"type":[{"type":"string"},{"type":"null"}]}`, `null`, nil},
		{`{"type":[{"type":"string"},{"type":"null"}]}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"type":"any"}`, `1.5`, nil},
		{`{"type":["any",{"type":"null"}]}`, `{}`, nil},
		// A type failure stops the other rules of the schema.
		{`{"type":["string",{"type":"object"}],"minimum":10,"enum":[1]}`, `5`, []velo.Issue{{Rule: "type"}}},
		{`{"type":["number",{"type":"object"}],"minimum":10}`, `5`, []velo.Issue{{Rule: "minimum"}}},
		// disallow fails a value with one of its type names or schemas.
		{`{"disallow":"integer"}`, `1`, []velo.Issue{{Rule: "disallow"}}},
		{`{"disallow":"integer"}`, `1.0`, nil},
		{`{"disallow":["string",{"minimum":3}]}`, `2`, nil},
		{`{"disallow":["string",{"minimum":3}]}`, `3`, []velo.Issue{{Rule: "disallow"}}},
		{`{"disallow":"any"}`, `null`, []velo.Issue{{Rule: "disallow"}}},
		// disallow comes last, after extends.
		{`{"disallow":"string","maxLength":1,"extends":{"minLength":3}}`, `"ab"`, []velo.Issue{{Rule: "maxLength"}, {Rule: "minLength"}, {Rule: "disallow"}}},
		// extends holds one schema or an array, as allOf.
		{`{"extends":{"maximum":3}}`, `4`, []velo.Issue{{Rule: "maximum"}}},
		{`{"extends":[{"maximum":3},{"divisibleBy":2}]}`, `5`, []velo.Issue{{Rule: "maximum"}, {Rule: "divisibleBy"}}},
		{`{"extends":[]}`, `5`, nil},
		{`{"divisibleBy":0.5}`, `1.25`, []velo.Issue{{Rule: "divisibleBy"}}},
		{`{"divisibleBy":0.5}`, `1.5`, nil},
		// required true in a property schema makes the name required, also
		// next to $ref. The properties come in name order.
		{`{"properties":{"b":{"required":true},"a":{"required":true},"c":{"required":false}}}`, `{}`, []velo.Issue{{Path: "/a", Rule: "required"}, {Path: "/b", Rule: "required"}}},
		{`{"properties":{"a":{"$ref":"#/definitions/s","required":true}},"definitions":{"s":{"type":"string"}}}`, `{}`, []velo.Issue{{Path: "/a", Rule: "required"}}},
		{`{"properties":{"a":{"$ref":"#/definitions/s","required":true}},"definitions":{"s":{"type":"string"}}}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		// Elsewhere, required has no effect.
		{`{"properties":{"a":{"$ref":"#/definitions/s"}},"definitions":{"s":{"required":true}}}`, `{}`, nil},
		{`{"required":true,"items":{"required":true},"additionalProperties":{"required":true}}`, `[]`, nil},
		// A dependencies value can be one name, or an empty array.
		{`{"dependencies":{"a":"b"}}`, `{"a":1}`, []velo.Issue{{Path: "/b", Rule: "dependencies"}}},
		{`{"dependencies":{"a":"b"}}`, `{"a":1,"b":2}`, nil},
		{`{"dependencies":{"a":[]}}`, `{"a":1}`, nil},
		// items can be an empty array. Then additionalItems applies to each
		// item.
		{`{"items":[],"additionalItems":{"type":"integer"}}`, `[1,"x"]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		{`{"items":[],"additionalItems":false}`, `[1]`, []velo.Issue{{Path: "/0", Rule: "additionalItems"}}},
		// The draft 4 rules of exclusiveMaximum, integers, and $ref apply.
		{`{"maximum":5,"exclusiveMaximum":true}`, `5`, []velo.Issue{{Rule: "maximum"}}},
		{`{"type":"integer"}`, `1e2`, []velo.Issue{{Rule: "type"}}},
		{`{"definitions":{"a":{"type":"integer"}},"items":{"$ref":"#/definitions/a","type":"string"}}`, `[1]`, nil},
	}
	for _, tc := range cases {
		for _, schema := range []string{tc.schema, `{"$schema":"` + draft3URI + `#",` + tc.schema[1:]} {
			opts := draft3Options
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

	errorCases := []struct {
		schema string
		want   string
	}{
		{`{"type":[]}`, "schema /type: expected a type name or nonempty array"},
		{`{"type":["string","string"]}`, "schema /type: unknown or duplicate type"},
		{`{"type":[{"type":"string"},{"type":"string"}]}`, "schema /type: unknown or duplicate type"},
		{`{"type":"text"}`, "schema /type: unknown or duplicate type"},
		{`{"type":{"type":"string"}}`, "schema /type: expected type names and schemas"},
		{`{"type":["string",1]}`, "schema /type: expected type names and schemas"},
		{`{"type":["string",{"type":"x"}]}`, "schema /type/1/type: unknown or duplicate type"},
		{`{"disallow":[]}`, "schema /disallow: expected a type name or nonempty array"},
		{`{"disallow":["null",{"minimum":"x"}]}`, "schema /disallow/1/minimum: expected a number"},
		{`{"extends":1}`, "schema /extends: expected an object or boolean schema"},
		{`{"extends":[true]}`, "schema /extends/0: expected an object schema"},
		{`{"divisibleBy":0}`, "schema /divisibleBy: expected a positive number"},
		{`{"required":["a"]}`, "schema /required: expected a boolean"},
		{`{"properties":{"a":{"required":"yes"}}}`, "schema /properties/a/required: expected a boolean"},
		{`{"dependencies":{"a":1}}`, "schema /dependencies/a: expected an object or boolean schema"},
		{`{"dependencies":{"a":true}}`, "schema /dependencies/a: expected an object schema"},
		// A type or disallow schema applies to the same value, so a cycle
		// never ends.
		{`{"type":[{"$ref":"#"}]}`, "schema : cycle of schemas that apply to the same value"},
		{`{"disallow":[{"$ref":"#"}]}`, "schema : cycle of schemas that apply to the same value"},
		{`{"allOf":[]}`, "schema /allOf: unsupported keyword"},
		{`{"multipleOf":2}`, "schema /multipleOf: unsupported keyword"},
		{`{"not":{}}`, "schema /not: unsupported keyword"},
		{`{"minProperties":1}`, "schema /minProperties: unsupported keyword"},
		{`{"format":"uuid"}`, `schema /format: unknown format "uuid"`},
	}
	for _, tc := range errorCases {
		if _, err := draft3Options.Compile([]byte(tc.schema)); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}
	// The later drafts keep their own rules.
	for _, schema := range []string{`{"type":"any"}`, `{"extends":{}}`, `{"dependencies":{"a":"b"}}`} {
		if _, err := draft4Options.Compile([]byte(schema)); err == nil {
			t.Errorf("draft 4 compiles %s", schema)
		}
	}

	// The embedded meta-schema resolves without a Loader call.
	empty := newTestLoader(nil)
	s := empty.compile(t, `{"$ref":"`+draft3URI+`#"}`)
	if len(empty.calls) != 0 {
		t.Fatalf("Loader calls %v", empty.calls)
	}
	for _, body := range []string{`{"type":["string",{"type":"any"}],"disallow":"null","extends":[{}],"divisibleBy":2}`, `{"properties":{"a":{"required":true}},"dependencies":{"a":"b","c":["d"]}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`true`, `{"type":1}`, `{"required":[]}`, `{"divisibleBy":0}`, `{"exclusiveMaximum":true}`, `{"enum":[]}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}

// TestDraft3Documents checks draft 3 schemas that a schema of a later draft
// refers to.
func TestDraft3Documents(t *testing.T) {
	loader := newTestLoader(map[string]string{
		"http://e.com/d3": `{"$schema":"http://json-schema.org/draft-03/schema#","type":[{"properties":{"a":{}}},{"$ref":"http://e.com/c"}]}`,
		"http://e.com/c":  `{"type":"string","contentMediaType":"application/json"}`,
	})
	s := loader.compile(t, `{"$ref":"http://e.com/d3","unevaluatedProperties":false}`)
	// A type schema that passes evaluates its properties.
	assertJSONModes(t, s, []byte(`{"a":1}`), true)
	if got := assertJSONModes(t, s, []byte(`{"b":1}`), false); !slices.Equal(got, []velo.Issue{{Path: "/b", Rule: "unevaluatedProperties"}}) {
		t.Errorf("got %v", got)
	}
	// A type schema that passes keeps its content annotations.
	loader = newTestLoader(map[string]string{
		"http://e.com/d3": `{"$schema":"http://json-schema.org/draft-03/schema#","type":[{"$ref":"http://e.com/c"}],"disallow":[{"extends":{"$ref":"http://e.com/c"},"maxLength":0}]}`,
		"http://e.com/c":  `{"type":"string","contentMediaType":"application/json"}`,
	})
	s, err := CompileOptions{AssertContent: true, Loader: loader.load}.Compile([]byte(`{"$ref":"http://e.com/d3"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`"{"`), true)
	if got := s.ValidateContent([]byte(`"{"`)); !slices.Equal(got, []ContentIssue{{"", "", "contentMediaType"}}) {
		t.Errorf("content issues %v", got)
	}
}

func TestDraft3Formats(t *testing.T) {
	for _, tc := range []struct {
		format string
		valid  []string
		bad    []string
	}{
		{"color", []string{"red", "RED", "Fuchsia", "orange", "ButtonFace", "#c89", "#CC8899", "rgb(255,0,0)", "rgb( 100% , 0% , 50.5% )", "rgb(-1,+300,0)", "RGB(1,2,3)", "rgb(.5%,0%,0%)"},
			[]string{"", "puce", "transparent", "#cc88", "#cc889", "#gg0000", "rgb(1,2)", "rgb(1,2,3,4)", "rgb(1%,2,3)", "rgb(1.5,2,3)", "rgb(1.%,2%,3%)", "rgb(,2,3)", "rgb (1,2,3)", "rgb(1,2,3", "blacK", "re d"}},
		{"time", []string{"08:30:06", "23:59:60", "00:00:00"}, []string{"8:30:06", "24:00:00", "08:60:00", "08:30:61", "08:30:06Z", "08:30", "08:30:06.5", "8:30 AM", "08:30-06"}},
		{"host-name", []string{"www.example.com", "a"}, []string{"-a", "a_b", ""}},
		{"ip-address", []string{"192.168.0.1"}, []string{"192.168.0", "::1"}},
		{"utc-millisec", []string{"", "not a number"}, nil},
	} {
		s, err := CompileOptions{AssertFormat: true, DefaultDialect: draft3URI}.Compile([]byte(`{"format":"` + tc.format + `"}`))
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range tc.valid {
			assertJSONModes(t, s, []byte(strconv.Quote(value)), true)
		}
		for _, value := range tc.bad {
			assertJSONModes(t, s, []byte(strconv.Quote(value)), false)
		}
		// Each number is a utc-millisec. A format reads only strings.
		assertJSONModes(t, s, []byte(`1.5`), true)
	}
}
