package velo

import (
	"slices"
	"testing"
)

func TestSchemaComposition(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []Issue
	}{
		{`{"allOf":[{"properties":{"a":{"type":"string"}}},{"required":["b"]}]}`, `{"a":1}`, []Issue{{"/a", "type"}, {"/b", "required"}}},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `1`, []Issue{{"", "anyOf"}}},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `"x"`, nil},
		{`{"anyOf":[{"type":"string"},{"minimum":2}]}`, `3`, nil},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `1`, nil},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `3`, []Issue{{"", "oneOf"}}},
		{`{"oneOf":[{"type":"integer"},{"minimum":2}]}`, `1.5`, []Issue{{"", "oneOf"}}},
		{`{"not":{"type":"null"}}`, `null`, []Issue{{"", "not"}}},
		{`{"not":{"type":"null"}}`, `1`, nil},
		{`{"not":false}`, `1`, nil},
		{`{"not":true}`, `1`, []Issue{{"", "not"}}},
		{`{"properties":{"x":{"anyOf":[{"type":"string"}],"allOf":[{"maxLength":1}]}}}`, `{"x":"ab"}`, []Issue{{"/x", "maxLength"}}},
		{`{"properties":{"x":{"anyOf":[{"type":"string"}],"allOf":[{"maxLength":1}]}}}`, `{"x":1}`, []Issue{{"/x", "anyOf"}}},
		{`{"items":{"not":{"const":2}}}`, `[1,2,[2]]`, []Issue{{"/1", "not"}}},
		// Local rules come first, then allOf, anyOf, not, and oneOf.
		{`{"type":"object","required":["a"],"oneOf":[{"required":["e"]}],"not":{"required":["d"]},"anyOf":[{"required":["c"]}],"allOf":[{"required":["b"]}]}`, `{"d":1}`, []Issue{{"/a", "required"}, {"/b", "required"}, {"", "anyOf"}, {"", "not"}, {"", "oneOf"}}},
		// A failed type stops the remaining rules of the same schema.
		{`{"type":"string","allOf":[{"minimum":1}],"anyOf":[false]}`, `0`, []Issue{{"", "type"}}},
		{`{"$ref":"#/$defs/s","allOf":[{"maxLength":2}],"$defs":{"s":{"minLength":3}}}`, `"ab"`, []Issue{{"", "minLength"}}},
		{`{"$ref":"#/$defs/s","allOf":[{"maxLength":2}],"$defs":{"s":{"minLength":3}}}`, `"abc"`, []Issue{{"", "maxLength"}}},
		{`{"allOf":[{"type":"string"}],"properties":{"x":{"$ref":"#/allOf/0"}}}`, `{"x":1}`, []Issue{{"/x", "type"}, {"", "type"}}},
		{`{"type":"object","properties":{"next":{"allOf":[{"$ref":"#"}]}},"required":["v"]}`, `{"v":1,"next":{"next":{}}}`, []Issue{{"/next/next/v", "required"}, {"/next/v", "required"}}},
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
