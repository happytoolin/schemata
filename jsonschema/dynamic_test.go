package jsonschema

import (
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaDynamicReferences(t *testing.T) {
	const list = `{"$id":"http://e.com/root","$ref":"list","$defs":{"item":{"$dynamicAnchor":"item","type":"string"},"list":{"$id":"list","type":"array","items":{"$dynamicRef":"#item"},"$defs":{"default":{"$dynamicAnchor":"item"}}}}}`
	const paths = `{"$id":"http://e.com/m","properties":{"n":{"$ref":"numbers"},"s":{"$ref":"strings"}},"$defs":{"generic":{"$id":"generic","items":{"$dynamicRef":"#t"},"$defs":{"d":{"$dynamicAnchor":"t"}}},"numbers":{"$id":"numbers","$ref":"generic","$defs":{"t":{"$dynamicAnchor":"t","type":"number"}}},"strings":{"$id":"strings","$ref":"generic","$defs":{"t":{"$dynamicAnchor":"t","type":"string"}}}}}`
	const strict = `{"$id":"http://e.com/strict","$dynamicAnchor":"node","$ref":"tree","unevaluatedProperties":false,"$defs":{"tree":{"$id":"tree","$dynamicAnchor":"node","type":"object","properties":{"data":true,"children":{"type":"array","items":{"$dynamicRef":"#node"}}}}}}`
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		// The outermost resource with the anchor wins.
		{list, `["a"]`, nil},
		{list, `["a",1]`, []velo.Issue{{Path: "/1", Rule: "type"}}},
		// Without an outer binding, the initial target applies.
		{`{"$id":"http://e.com/root","properties":{"x":{"$ref":"list"}},"$defs":{"list":{"$id":"list","items":{"$dynamicRef":"#item"},"$defs":{"default":{"$dynamicAnchor":"item","type":"integer"}}}}}`, `{"x":["a"]}`, []velo.Issue{{Path: "/x/0", Rule: "type"}}},
		// One schema, two scopes.
		{paths, `{"n":[1,"x"],"s":["y",2]}`, []velo.Issue{{Path: "/n/1", Rule: "type"}, {Path: "/s/1", Rule: "type"}}},
		// The extension also applies to recursive children.
		{strict, `{"children":[{"data":1}]}`, nil},
		{strict, `{"children":[{"daat":1}]}`, []velo.Issue{{Path: "/children/0/daat", Rule: "unevaluatedProperties"}}},
		// A JSON Pointer fragment or a plain $anchor target does not rebind.
		{`{"$dynamicRef":"#/$defs/a","$defs":{"a":{"type":"integer"}}}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		{`{"$id":"http://e.com/r","$dynamicAnchor":"a","type":"object","$ref":"o","$defs":{"o":{"$id":"o","properties":{"x":{"$dynamicRef":"#a"}},"$defs":{"t":{"$anchor":"a","type":"null"}}}}}`, `{"x":{}}`, []velo.Issue{{Path: "/x", Rule: "type"}}},
		{`{"$ref":"#a","$defs":{"x":{"$dynamicAnchor":"a","type":"null"}}}`, `1`, []velo.Issue{{Rule: "type"}}},
		// The anchor is only in the resource of the target, so the initial
		// target applies.
		{`{"$id":"http://e.com/root","$dynamicRef":"t#x","$defs":{"t":{"$id":"t","$dynamicAnchor":"x","type":"integer"}}}`, `"a"`, []velo.Issue{{Rule: "type"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	for _, tc := range []struct{ schema, err string }{
		{`{"$dynamicRef":1}`, `/$dynamicRef: expected a string`},
		{`{"$dynamicAnchor":"1a"}`, `/$dynamicAnchor: expected a name`},
		{`{"$dynamicRef":"#nope"}`, `/$dynamicRef: anchor in "#nope" not found`},
		{`{"$dynamicRef":"http://e.com/x#a"}`, `/$dynamicRef: remote reference`},
		{`{"$defs":{"a":true},"$ref":"#/$defs/a","$dynamicRef":"#/$defs/a"}`, `$dynamicRef with $ref in the same schema is not supported`},
		{`{"$anchor":"a","$dynamicAnchor":"a"}`, `/$dynamicAnchor: duplicate anchor`},
		{`{"$dynamicAnchor":"a","$dynamicRef":"#a"}`, `cycle of schemas`},
		// The cycle exists only after the $dynamicRef rebinds.
		{`{"$id":"http://e.com/r","$dynamicAnchor":"x","allOf":[{"$ref":"inner"}],"$defs":{"inner":{"$id":"inner","$dynamicRef":"#x","$defs":{"d":{"$dynamicAnchor":"x"}}}}}`, `cycle of schemas`},
	} {
		if _, err := Compile([]byte(tc.schema)); err == nil || !strings.Contains(err.Error(), tc.err) {
			t.Errorf("schema %s: error %v; want %q", tc.schema, err, tc.err)
		}
	}
	// A $dynamicRef without a fragment does not rebind, also when its target
	// has the $recursiveAnchor of 2019-09.
	l := newTestLoader(map[string]string{
		"http://e.com/inner": `{"$schema":"https://json-schema.org/draft/2020-12/schema","$dynamicRef":"r"}`,
		"http://e.com/r":     `{"$schema":"https://json-schema.org/draft/2019-09/schema","$recursiveAnchor":true,"type":"integer"}`,
	})
	s := l.compile(t, `{"$schema":"https://json-schema.org/draft/2019-09/schema","$id":"http://e.com/outer","$recursiveAnchor":true,"type":"object","properties":{"x":{"$ref":"inner"}}}`)
	assertJSONModes(t, s, []byte(`{"x":1}`), true)
	assertJSONModes(t, s, []byte(`{"x":{}}`), false)
}

// TestDynamicCopyLimit checks the limit of 65,536 schema copies: the root and
// 65,535 allOf entries compile, and one more entry does not.
func TestDynamicCopyLimit(t *testing.T) {
	schema := func(entries int) []byte {
		return []byte(`{"$id":"http://e.com/r","$dynamicAnchor":"a","$defs":{"d":{"$dynamicRef":"#a"}},"allOf":[` + strings.Repeat("true,", entries-1) + `true]}`)
	}
	if _, err := Compile(schema(maxDynamicSchemas - 1)); err != nil {
		t.Error(err)
	}
	if _, err := Compile(schema(maxDynamicSchemas)); err == nil || !strings.Contains(err.Error(), "need more than 65536 schema copies") {
		t.Errorf("error %v", err)
	}
}
