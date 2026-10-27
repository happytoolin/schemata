package jsonschema

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaComposition(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"allOf":[{"properties":{"a":{"type":"string"}}},{"required":["b"]}]}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}, {Path: "/b", Rule: "required"}}},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `1`, []velo.Issue{{Rule: "anyOf"}}},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `"x"`, nil},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `3`, nil},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `1`, nil},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `3`, []velo.Issue{{Rule: "oneOf"}}},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `1.5`, []velo.Issue{{Rule: "oneOf"}}},
		{`{"not":{"type":"null"}}`, `null`, []velo.Issue{{Rule: "not"}}},
		{`{"not":{"type":"null"}}`, `1`, nil},
		{`{"not":false}`, `1`, nil},
		{`{"not":true}`, `1`, []velo.Issue{{Rule: "not"}}},
		// A failed type stops the other rules of the schema, also for a
		// number that is not an integer.
		{`{"type":"string","allOf":[{"minimum":5}]}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"type":"integer","allOf":[{"minimum":5}]}`, `1.5`, []velo.Issue{{Rule: "type"}}},
		{`{"properties":{"x":{"anyOf":[{"type":"string"}],"allOf":[{"maxLength":1}]}}}`, `{"x":"ab"}`, []velo.Issue{{Path: "/x", Rule: "maxLength"}}},
		{`{"properties":{"x":{"anyOf":[{"type":"string"}],"allOf":[{"maxLength":1}]}}}`, `{"x":1}`, []velo.Issue{{Path: "/x", Rule: "anyOf"}}},
		{`{"items":{"not":{"const":2}}}`, `[1,2,[2]]`, []velo.Issue{{Path: "/1", Rule: "not"}}},
		// Local rules come first, then allOf, anyOf, not, and oneOf.
		{`{"type":"object","required":["a"],"oneOf":[{"required":["e"]}],"not":{"required":["d"]},"anyOf":[{"required":["c"]}],"allOf":[{"required":["b"]}]}`, `{"d":1}`, []velo.Issue{{Path: "/a", Rule: "required"}, {Path: "/b", Rule: "required"}, {Rule: "anyOf"}, {Rule: "not"}, {Rule: "oneOf"}}},
		// A failed type stops the remaining rules of the same schema.
		{`{"type":"string","allOf":[{"minimum":1}],"anyOf":[false]}`, `0`, []velo.Issue{{Rule: "type"}}},
		{`{"$ref":"#/$defs/s","allOf":[{"maxLength":2}],"$defs":{"s":{"minLength":3}}}`, `"ab"`, []velo.Issue{{Rule: "minLength"}}},
		{`{"$ref":"#/$defs/s","allOf":[{"maxLength":2}],"$defs":{"s":{"minLength":3}}}`, `"abc"`, []velo.Issue{{Rule: "maxLength"}}},
		{`{"allOf":[{"type":"string"}],"properties":{"x":{"$ref":"#/allOf/0"}}}`, `{"x":1}`, []velo.Issue{{Path: "/x", Rule: "type"}, {Rule: "type"}}},
		{`{"type":"object","properties":{"next":{"allOf":[{"$ref":"#"}]}},"required":["v"]}`, `{"v":1,"next":{"next":{}}}`, []velo.Issue{{Path: "/next/next/v", Rule: "required"}, {Path: "/next/v", Rule: "required"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	for _, raw := range []string{
		`{"allOf":[]}`, `{"anyOf":{}}`, `{"oneOf":[null]}`, `{"not":[]}`, `{"allOf":[{"type":"x"}]}`,
		`{"allOf":[{"$ref":"#"}]}`, `{"not":{"$ref":"#"}}`,
		`{"$defs":{"a":{"anyOf":[{"$ref":"#/$defs/b"}]},"b":{"oneOf":[true,{"$ref":"#/$defs/a"}]}}}`,
	} {
		if s, err := Compile([]byte(raw)); err == nil || s != nil {
			t.Errorf("compiled invalid schema %s", raw)
		}
	}
}
