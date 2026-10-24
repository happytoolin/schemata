package velo

import (
	"slices"
	"testing"
)

func TestSchemaUnevaluatedRules(t *testing.T) {
	const ifThen = `{"if":{"properties":{"a":{"const":1}}},"then":{"properties":{"b":true}},"else":{"properties":{"c":true}},"unevaluatedProperties":false}`
	const anyOf = `{"anyOf":[{"properties":{"a":{"type":"string"}},"required":["a"]},{"properties":{"b":true},"required":["b"]}],"unevaluatedProperties":false}`
	for _, tc := range []struct {
		schema, body string
		want         []Issue
	}{
		{`{"properties":{"a":true},"unevaluatedProperties":false}`, `{"a":1,"b":2,"c":3}`, []Issue{{"/b", "unevaluatedProperties"}, {"/c", "unevaluatedProperties"}}},
		{`{"unevaluatedProperties":false}`, `{"a/b~":1}`, []Issue{{"/a~1b~0", "unevaluatedProperties"}}},
		{`{"unevaluatedProperties":{"type":"integer"}}`, `{"a":"x","b":1}`, []Issue{{"/a", "type"}}},
		{`{"patternProperties":{"^x":true},"unevaluatedProperties":false}`, `{"x1":1,"y":1}`, []Issue{{"/y", "unevaluatedProperties"}}},
		{`{"additionalProperties":{"type":"integer"},"unevaluatedProperties":false}`, `{"a":"x"}`, []Issue{{"/a", "type"}}},
		{`{"allOf":[{"properties":{"a":true}}],"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []Issue{{"/b", "unevaluatedProperties"}}},
		// A failed allOf entry still evaluates its members.
		{`{"allOf":[{"properties":{"a":{"type":"string"}}}],"unevaluatedProperties":false}`, `{"a":1}`, []Issue{{"/a", "type"}}},
		{anyOf, `{"a":1,"b":1}`, []Issue{{"/a", "unevaluatedProperties"}}},
		{anyOf, `{"a":"x","b":1}`, nil},
		{`{"not":{"not":{"properties":{"a":true}}},"unevaluatedProperties":false}`, `{"a":1}`, []Issue{{"/a", "unevaluatedProperties"}}},
		{ifThen, `{"a":1,"b":1,"c":1}`, []Issue{{"/c", "unevaluatedProperties"}}},
		{ifThen, `{"a":2,"c":1}`, []Issue{{"/a", "unevaluatedProperties"}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []Issue{{"/a", "unevaluatedProperties"}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"b":1}`, []Issue{{"/b", "unevaluatedProperties"}}},
		{`{"if":true,"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []Issue{{"/a", "unevaluatedProperties"}}},
		{`{"allOf":[{"unevaluatedProperties":true}],"unevaluatedProperties":false}`, `{"a":1}`, nil},
		{`{"$ref":"#/$defs/a","$defs":{"a":{"properties":{"a":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []Issue{{"/b", "unevaluatedProperties"}}},
		{`{"properties":{"n":{"$ref":"#"}},"unevaluatedProperties":false}`, `{"n":{"x":1}}`, []Issue{{"/n/x", "unevaluatedProperties"}}},
		{`{"prefixItems":[true],"contains":{"type":"string"},"unevaluatedItems":false}`, `[1,2,"x",3]`, []Issue{{"/1", "unevaluatedItems"}, {"/3", "unevaluatedItems"}}},
		{`{"unevaluatedItems":{"type":"string"}}`, `[1]`, []Issue{{"/0", "type"}}},
		{`{"anyOf":[{"items":{"type":"string"}},{"prefixItems":[true]}],"unevaluatedItems":false}`, `[1,2]`, []Issue{{"/1", "unevaluatedItems"}}},
		{`{"properties":{"x":{"unevaluatedItems":false}}}`, `{"x":[1]}`, []Issue{{"/x/0", "unevaluatedItems"}}},
		{`{"unevaluatedProperties":false}`, `[1]`, nil},
		{`{"unevaluatedItems":false}`, `{"a":1}`, nil},
		// Unevaluated rules run last. A failed type stops them.
		{`{"oneOf":[false],"unevaluatedProperties":false}`, `{"a":1}`, []Issue{{"", "oneOf"}, {"/a", "unevaluatedProperties"}}},
		{`{"type":"array","unevaluatedProperties":false}`, `{"a":1}`, []Issue{{"", "type"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
}
