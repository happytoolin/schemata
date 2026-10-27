package jsonschema

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaUnevaluatedRules(t *testing.T) {
	const ifThen = `{"if":{"properties":{"a":{"const":1}}},"then":{"properties":{"b":true}},"else":{"properties":{"c":true}},"unevaluatedProperties":false}`
	const anyOf = `{"anyOf":[{"properties":{"a":{"type":"string"}},"required":["a"]},{"properties":{"b":true},"required":["b"]}],"unevaluatedProperties":false}`
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"properties":{"a":true},"unevaluatedProperties":false}`, `{"a":1,"b":2,"c":3}`, []velo.Issue{{Path: "/b", Rule: "unevaluatedProperties"}, {Path: "/c", Rule: "unevaluatedProperties"}}},
		{`{"unevaluatedProperties":false}`, `{"a/b~":1}`, []velo.Issue{{Path: "/a~1b~0", Rule: "unevaluatedProperties"}}},
		{`{"unevaluatedProperties":{"type":"integer"}}`, `{"a":"x","b":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		{`{"patternProperties":{"^x":true},"unevaluatedProperties":false}`, `{"x1":1,"y":1}`, []velo.Issue{{Path: "/y", Rule: "unevaluatedProperties"}}},
		{`{"additionalProperties":{"type":"integer"},"unevaluatedProperties":false}`, `{"a":"x"}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		{`{"allOf":[{"properties":{"a":true}}],"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []velo.Issue{{Path: "/b", Rule: "unevaluatedProperties"}}},
		// A failed allOf entry still evaluates its members.
		{`{"allOf":[{"properties":{"a":{"type":"string"}}}],"unevaluatedProperties":false}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		{anyOf, `{"a":1,"b":1}`, []velo.Issue{{Path: "/a", Rule: "unevaluatedProperties"}}},
		{anyOf, `{"a":"x","b":1}`, nil},
		{`{"not":{"not":{"properties":{"a":true}}},"unevaluatedProperties":false}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "unevaluatedProperties"}}},
		{ifThen, `{"a":1,"b":1,"c":1}`, []velo.Issue{{Path: "/c", Rule: "unevaluatedProperties"}}},
		{ifThen, `{"a":2,"c":1}`, []velo.Issue{{Path: "/a", Rule: "unevaluatedProperties"}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []velo.Issue{{Path: "/a", Rule: "unevaluatedProperties"}}},
		// contains and allOf both evaluate items.
		{`{"contains":{"type":"string"},"allOf":[{"prefixItems":[true]}],"unevaluatedItems":false}`, `[1,"a",2]`, []velo.Issue{{Path: "/2", Rule: "unevaluatedItems"}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"b":1}`, []velo.Issue{{Path: "/b", Rule: "unevaluatedProperties"}}},
		{`{"if":true,"dependentSchemas":{"a":{"properties":{"b":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []velo.Issue{{Path: "/a", Rule: "unevaluatedProperties"}}},
		{`{"allOf":[{"unevaluatedProperties":true}],"unevaluatedProperties":false}`, `{"a":1}`, nil},
		{`{"$ref":"#/$defs/a","$defs":{"a":{"properties":{"a":true}}},"unevaluatedProperties":false}`, `{"a":1,"b":1}`, []velo.Issue{{Path: "/b", Rule: "unevaluatedProperties"}}},
		{`{"properties":{"n":{"$ref":"#"}},"unevaluatedProperties":false}`, `{"n":{"x":1}}`, []velo.Issue{{Path: "/n/x", Rule: "unevaluatedProperties"}}},
		{`{"prefixItems":[true],"contains":{"type":"string"},"unevaluatedItems":false}`, `[1,2,"x",3]`, []velo.Issue{{Path: "/1", Rule: "unevaluatedItems"}, {Path: "/3", Rule: "unevaluatedItems"}}},
		{`{"unevaluatedItems":{"type":"string"}}`, `[1]`, []velo.Issue{{Path: "/0", Rule: "type"}}},
		{`{"anyOf":[{"items":{"type":"string"}},{"prefixItems":[true]}],"unevaluatedItems":false}`, `[1,2]`, []velo.Issue{{Path: "/1", Rule: "unevaluatedItems"}}},
		{`{"properties":{"x":{"unevaluatedItems":false}}}`, `{"x":[1]}`, []velo.Issue{{Path: "/x/0", Rule: "unevaluatedItems"}}},
		{`{"unevaluatedProperties":false}`, `[1]`, nil},
		{`{"unevaluatedItems":false}`, `{"a":1}`, nil},
		// Unevaluated rules run last. A failed type stops them.
		{`{"oneOf":[false],"unevaluatedProperties":false}`, `{"a":1}`, []velo.Issue{{Rule: "oneOf"}, {Path: "/a", Rule: "unevaluatedProperties"}}},
		{`{"type":"array","unevaluatedProperties":false}`, `{"a":1}`, []velo.Issue{{Rule: "type"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
}
