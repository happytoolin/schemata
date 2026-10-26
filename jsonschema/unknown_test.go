package jsonschema

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

var ignoreUnknown = CompileOptions{IgnoreUnknown: true}

func TestIgnoreUnknown(t *testing.T) {
	loader := newTestLoader(map[string]string{
		"http://example.com/other.json": `{"type":"integer"}`,
		"http://example.com/assert":     `{"$vocabulary":{"https://json-schema.org/draft/2020-12/vocab/core":true,"https://json-schema.org/draft/2020-12/vocab/format-assertion":true}}`,
	})
	opts := CompileOptions{IgnoreUnknown: true, Loader: loader.load}
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// An unknown keyword adds no assertion, also when it is misspelled.
		{`{"nullable":true,"type":"string"}`, `null`, []velo.Issue{{Rule: "type"}}},
		{`{"maxLenght":2}`, `"abc"`, nil},
		{`{"x-extension":{"not":"a schema"}}`, `1`, nil},
		// An unknown format name is an annotation.
		{`{"format":"int32"}`, `"x"`, nil},
		// A $ref can compile a part of an unknown keyword or of examples.
		{`{"x-defs":{"a":{"type":"integer"}},"$ref":"#/x-defs/a"}`, `"a"`, []velo.Issue{{Rule: "type"}}},
		{`{"x-defs":{"a~b/c":{"type":"integer"}},"$ref":"#/x-defs/a~0b~1c"}`, `"a"`, []velo.Issue{{Rule: "type"}}},
		{`{"x-list":[true,{"minimum":3}],"$ref":"#/x-list/1"}`, `2`, []velo.Issue{{Rule: "minimum"}}},
		{`{"examples":[{"type":"string"}],"$ref":"#/examples/0"}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"properties":{"a":{"x":{"type":"string"}},"b":{"$ref":"#/properties/a/x"}}}`, `{"b":1}`, []velo.Issue{{Path: "/b", Rule: "type"}}},
		{`{"enum":[{"type":"string"}],"properties":{"a":{"$ref":"#/enum/0"}}}`, `{"type":"string"}`, nil},
		// The part has the base URI of the schema with the keyword, and its
		// references load more documents.
		{`{"$id":"http://example.com/root.json","x":{"a":{"$ref":"other.json"}},"$ref":"#/x/a"}`, `"a"`, []velo.Issue{{Rule: "type"}}},
		// The part of a detached value can refer to another part.
		{`{"x":{"a":{"$ref":"#/y/b"}},"y":{"b":{"type":"null"}},"$ref":"#/x/a"}`, `1`, []velo.Issue{{Rule: "type"}}},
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
	s, err := CompileOptions{IgnoreUnknown: true, AssertFormat: true}.Compile([]byte(`{"format":"int32","type":"string"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`"x"`), true)

	errorCases := []struct {
		opts   CompileOptions
		schema string
		want   string
	}{
		{CompileOptions{}, `{"nullable":true}`, "schema /nullable: unsupported keyword"},
		{CompileOptions{}, `{"format":"int32"}`, `schema /format: unknown format "int32"`},
		{CompileOptions{}, `{"examples":[{"type":"string"}],"$ref":"#/examples/0"}`, `schema /$ref: target "#/examples/0" is not a supported schema location`},
		// A format-assertion meta-schema needs a known format name.
		{opts, `{"$schema":"http://example.com/assert","format":"int32"}`, `schema /format: unknown format "int32"`},
		// A $id or $anchor in an unknown keyword or in enum defines nothing.
		{opts, `{"x":{"$id":"http://example.com/x.json"},"$ref":"http://example.com/x.json"}`, `schema /$ref: load "http://example.com/x.json": missing test document`},
		{opts, `{"x":{"$anchor":"a"},"$ref":"#a"}`, `schema /$ref: anchor in "#a" not found`},
		{opts, `{"enum":[{"$anchor":"a"}],"$ref":"#a"}`, `schema /$ref: anchor in "#a" not found`},
		// The pointer must name a part of the value.
		{opts, `{"x":{},"$ref":"#/x/y"}`, `schema /$ref: target "#/x/y" is not a supported schema location`},
		{opts, `{"x":[true],"$ref":"#/x/01"}`, `schema /$ref: target "#/x/01" is not a supported schema location`},
		// The part must be a supported schema.
		{opts, `{"x":{"a":{"type":1}},"$ref":"#/x/a"}`, "schema /x/a/type: expected a type name or nonempty array"},
		{opts, `{"x":["text"],"$ref":"#/x/0"}`, "schema /x/0: expected an object or boolean schema"},
	}
	for _, tc := range errorCases {
		if _, err := tc.opts.Compile([]byte(tc.schema)); err == nil || err.Error() != tc.want {
			t.Errorf("%s: error %v; want %s", tc.schema, err, tc.want)
		}
	}
}

// TestCompatibilityKeywords checks definitions and dependencies, which the
// 2020-12 meta-schema keeps from draft 7.
func TestCompatibilityKeywords(t *testing.T) {
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		{`{"definitions":{"a":{"type":"string"}},"$ref":"#/definitions/a"}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"dependencies":{"a":["b","c"]}}`, `{"a":1,"c":2}`, []velo.Issue{{Path: "/b", Rule: "dependencies"}}},
		{`{"dependencies":{"a":[]}}`, `{"a":1}`, nil},
		{`{"dependencies":{"a":{"required":["b"]},"b":false}}`, `{"a":1}`, []velo.Issue{{Path: "/b", Rule: "required"}}},
		{`{"dependencies":{"a":{"required":["b"]},"b":false}}`, `{"b":1}`, []velo.Issue{{Rule: "false"}}},
		{`{"dependencies":{"a":["b"]}}`, `["a"]`, nil},
		// dependencies comes before dependentRequired and dependentSchemas,
		// in keyword name order.
		{
			`{"dependentRequired":{"a":["e"]},"dependencies":{"a":["b"],"c":{"required":["d"]}},"dependentSchemas":{"a":{"required":["f"]}},"required":["z"]}`,
			`{"a":1,"c":2}`,
			[]velo.Issue{{Path: "/z", Rule: "required"}, {Path: "/b", Rule: "dependencies"}, {Path: "/e", Rule: "dependentRequired"}, {Path: "/d", Rule: "required"}, {Path: "/f", Rule: "required"}},
		},
	}
	for _, tc := range cases {
		s := mustCompile(t, tc.schema)
		if got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil); !slices.Equal(got, tc.want) {
			t.Errorf("%s with %s: %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	for schema, want := range map[string]string{
		`{"definitions":[]}`:               "schema /definitions: expected an object of schemas",
		`{"definitions":{"a":1}}`:          "schema /definitions/a: expected an object or boolean schema",
		`{"dependencies":[]}`:              "schema /dependencies: expected an object of property name arrays",
		`{"dependencies":{"a":1}}`:         "schema /dependencies/a: expected an object or boolean schema",
		`{"dependencies":{"a":["b","b"]}}`: "schema /dependencies: expected unique property names",
		`{"dependencies":{"a":[1]}}`:       "schema /dependencies: expected property names",
	} {
		if _, err := Compile([]byte(schema)); err == nil || err.Error() != want {
			t.Errorf("%s: error %v; want %s", schema, err, want)
		}
	}
}

// TestIgnoreUnknownAllocations checks that IgnoreUnknown and the
// compatibility keywords add no allocations to validation.
func TestIgnoreUnknownAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	body := []byte(`{"a":1,"b":[1,2,3],"c":"text"}`)
	for _, pair := range [][2]string{
		{`{"properties":{"b":{"items":{"type":"integer"}}},"dependentRequired":{"a":["b"]}}`, `{"properties":{"b":{"items":{"type":"integer"}}},"dependencies":{"a":["b"]},"x-unknown":{"type":"null"}}`},
		{`{"$defs":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/$defs/n"}}}`, `{"definitions":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/definitions/n"}}}`},
		{`{"$defs":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/$defs/n"}}}`, `{"x-defs":{"n":{"type":"integer"}},"properties":{"a":{"$ref":"#/x-defs/n"}}}`},
	} {
		plain := mustCompile(t, pair[0])
		s, err := ignoreUnknown.Compile([]byte(pair[1]))
		if err != nil {
			t.Fatal(err)
		}
		want := testing.AllocsPerRun(100, func() { plain.IsValid(body) })
		if got := testing.AllocsPerRun(100, func() { s.IsValid(body) }); got != want {
			t.Errorf("%s: %v allocations; want %v", pair[1], got, want)
		}
	}
}
