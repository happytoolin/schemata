package jsonschema

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaConditionalRules(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `6`, nil},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `7`, []velo.Issue{{Rule: "multipleOf"}}},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `3`, []velo.Issue{{Rule: "maximum"}}},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `"x"`, nil},
		{`{"if":false,"then":false}`, `1`, nil},
		{`{"then":false,"else":false}`, `1`, nil},
		{`{"if":true}`, `1`, nil},
		{`{"dependentRequired":{"b":["c"],"a":["c","b","d"]},"required":["z"]}`, `{"a":1,"b":2}`, []velo.Issue{{Path: "/z", Rule: "required"}, {Path: "/c", Rule: "dependentRequired"}, {Path: "/d", Rule: "dependentRequired"}, {Path: "/c", Rule: "dependentRequired"}}},
		{`{"dependentRequired":{"a":["b"]}}`, `["a"]`, nil},
		{`{"dependentRequired":{"a":["a"]},"properties":{"a":{"type":"string"}}}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		{`{"dependentSchemas":{"a":false}}`, `["a"]`, nil},
		{`{"dependentSchemas":{"a":false}}`, `{"b":1}`, nil},
		{`{"dependentSchemas":{"a":false}}`, `{"b":1,"a":1}`, []velo.Issue{{Rule: "false"}}},
		{`{"properties":{"a":true},"patternProperties":{"^x":true},"additionalProperties":{"type":"integer"}}`, `{"a":"s","x1":"s","b":"s","c":2}`, []velo.Issue{{Path: "/b", Rule: "type"}}},
		{`{"additionalProperties":{"type":"integer"},"propertyNames":{"maxLength":1}}`, `{"bb":"s"}`, []velo.Issue{{Path: "/bb", Rule: "propertyNames"}, {Path: "/bb", Rule: "type"}}},
		{`{"additionalProperties":{"additionalProperties":false}}`, `{"a":{"b":1}}`, []velo.Issue{{Path: "/a/b", Rule: "additionalProperties"}}},
		// Local rules, allOf, if, dependentSchemas, then anyOf, not, and oneOf.
		{`{"type":"object","required":["a"],"allOf":[{"required":["b"]}],"if":true,"then":{"required":["c"]},"dependentSchemas":{"x":{"required":["d"]}},"anyOf":[{"required":["e"]}]}`, `{"x":1}`, []velo.Issue{{Path: "/a", Rule: "required"}, {Path: "/b", Rule: "required"}, {Path: "/c", Rule: "required"}, {Path: "/d", Rule: "required"}, {Rule: "anyOf"}}},
		{`{"properties":{"n":{"$ref":"#"}},"if":{"required":["n"]},"then":{"required":["v"]}}`, `{"n":{"n":{}},"v":1}`, []velo.Issue{{Path: "/n/v", Rule: "required"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if referenceCovers(s) {
			r := jsonResult{}
			evaluateReference(s, []byte(tc.body), &r)
			if !slices.Equal(got, r.issues) {
				t.Errorf("schema %s body %s: reference %v; streaming %v", tc.schema, tc.body, r.issues, got)
			}
		}
	}
}
