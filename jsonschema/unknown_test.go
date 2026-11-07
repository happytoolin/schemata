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
	const refOrder = `{"$defs":{"m":{"$ref":"#/a/s"},"str":{"type":"string"}},"a":{"s":{"$ref":"#/y/t/u"}},` +
		`"properties":{"m":{"$ref":"#/$defs/m"},"r":{"$ref":"#/y/t"}},` +
		`"y":{"t":{"$id":"http://other.example/","$defs":{"str":{"type":"integer"}},"u":{"$ref":"#/$defs/str"}}}}`
	cases := []struct {
		schema string
		body   string
		want   []velo.Issue
	}{
		// An unknown keyword adds no assertion, also when it is misspelled.
		{`{"nullable":true,"type":"string"}`, `null`, []velo.Issue{{Rule: "type"}}},
		{`{"maxLenght":2}`, `"abc"`, nil},
		{`{"x-extension":{"not":"a schema"}}`, `1`, nil},
		// Before v1, a keyword that starts with "$" can be unknown too.
		{`{"$custom":1,"type":"string"}`, `1`, []velo.Issue{{Rule: "type"}}},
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
		// A chain of parts compiles in one pass, also when a link comes before
		// the reference to it in path order.
		{`{"x":{"a":{"$ref":"#/x/c"},"b":{"type":"null"},"c":{"properties":{"n":{"$ref":"#/x/b"}}}},"$ref":"#/x/a"}`, `{"n":1}`, []velo.Issue{{Path: "/n", Rule: "type"}}},
		{`{"x":[{"$ref":"#/x/1"},{"$ref":"#/x/2"},{"minimum":3}],"$ref":"#/x/0"}`, `2`, []velo.Issue{{Rule: "minimum"}}},
		// A reference that a part adds waits for the next round. So #/y/t,
		// which has an $id, compiles before #/y/t/u, and #/y/t/u has the base
		// URI of #/y/t.
		{refOrder, `{"m":5}`, nil},
		{refOrder, `{"m":"x"}`, []velo.Issue{{Path: "/m", Rule: "type"}}},
		// The 2020-12 meta-schema allows these values of the 2019-09 keywords,
		// which add no assertion.
		{`{"$recursiveAnchor":"a","items":{"$recursiveRef":"#/$defs/x"}}`, `[1]`, nil},
		// A custom meta-schema decides about them itself.
		{`{"$schema":"http://example.com/assert","$recursiveAnchor":[]}`, `1`, nil},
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
	// A $ref can compile a part of a keyword whose vocabulary is off.
	s, err = CompileOptions{IgnoreUnknown: true, Loader: newTestLoader(dialectDocs).load}.Compile([]byte(`{"$schema":"http://example.com/meta/core","properties":{"a":false},"$ref":"#/properties/a"}`))
	if err != nil {
		t.Fatal(err)
	}
	assertJSONModes(t, s, []byte(`1`), false)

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
		{opts, `{"x":[true,true],"$ref":"#/x/01"}`, `schema /$ref: target "#/x/01" is not a supported schema location`},
		{opts, `{"x":[true],"$ref":"#/x/-1"}`, `schema /$ref: target "#/x/-1" is not a supported schema location`},
		{opts, `{"x":[true],"$ref":"#/x/1"}`, `schema /$ref: target "#/x/1" is not a supported schema location`},
		{opts, `{"x":1,"$ref":"#/x/a"}`, `schema /$ref: target "#/x/a" is not a supported schema location`},
		{opts, `{"x":{"~2":{"type":1}},"$ref":"#/x/~2"}`, `schema /$ref: invalid JSON Pointer in "#/x/~2"`},
		// The pointer of a remote reference names a part of that document.
		{opts, `{"x":{"a":{"type":1}},"$ref":"http://example.com/missing.json#/x/a"}`, `schema /$ref: load "http://example.com/missing.json": missing test document`},
		// A part of a known keyword whose value is not a schema compiles only
		// as the schemas in it.
		{opts, `{"properties":{"a":true},"$ref":"#/properties"}`, `schema /$ref: target "#/properties" is not a supported schema location`},
		// The part must be a supported schema.
		{opts, `{"x":{"a":{"type":1}},"$ref":"#/x/a"}`, "schema /x/a/type: expected a type name or nonempty array"},
		{opts, `{"x":["text"],"$ref":"#/x/0"}`, "schema /x/0: expected an object or boolean schema"},
		// The 2020-12 meta-schema gives the 2019-09 keywords an anchor name
		// and a URI reference.
		{opts, `{"$recursiveAnchor":[]}`, "schema /$recursiveAnchor: expected a string"},
		{opts, `{"items":{"$recursiveAnchor":true}}`, "schema /items/$recursiveAnchor: expected a string"},
		{opts, `{"$recursiveAnchor":"1a"}`, "schema /$recursiveAnchor: expected a name that starts with a letter or underscore"},
		{opts, `{"$recursiveRef":1}`, "schema /$recursiveRef: expected a string"},
		{opts, `{"$recursiveRef":"a b"}`, "schema /$recursiveRef: expected a URI reference"},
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
