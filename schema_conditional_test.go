package velo

import (
	"slices"
	"testing"
)

func TestSchemaConditionalRules(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []Issue
	}{
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `6`, nil},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `7`, []Issue{{"", "multipleOf"}}},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `3`, []Issue{{"", "maximum"}}},
		{`{"if":{"minimum":5},"then":{"multipleOf":2},"else":{"maximum":0}}`, `"x"`, nil},
		{`{"if":false,"then":false}`, `1`, nil},
		{`{"then":false,"else":false}`, `1`, nil},
		{`{"if":true}`, `1`, nil},
		{`{"dependentRequired":{"b":["c"],"a":["c","b","d"]},"required":["z"]}`, `{"a":1,"b":2}`, []Issue{{"/z", "required"}, {"/c", "dependentRequired"}, {"/d", "dependentRequired"}, {"/c", "dependentRequired"}}},
		{`{"dependentRequired":{"a":["b"]}}`, `["a"]`, nil},
		{`{"dependentRequired":{"a":["a"]},"properties":{"a":{"type":"string"}}}`, `{"a":1}`, []Issue{{"/a", "type"}}},
		{`{"dependentSchemas":{"a":false}}`, `["a"]`, nil},
		{`{"dependentSchemas":{"a":false}}`, `{"b":1}`, nil},
		{`{"dependentSchemas":{"a":false}}`, `{"b":1,"a":1}`, []Issue{{"", "false"}}},
		{`{"properties":{"a":true},"patternProperties":{"^x":true},"additionalProperties":{"type":"integer"}}`, `{"a":"s","x1":"s","b":"s","c":2}`, []Issue{{"/b", "type"}}},
		{`{"additionalProperties":{"type":"integer"},"propertyNames":{"maxLength":1}}`, `{"bb":"s"}`, []Issue{{"/bb", "propertyNames"}, {"/bb", "type"}}},
		{`{"additionalProperties":{"additionalProperties":false}}`, `{"a":{"b":1}}`, []Issue{{"/a/b", "additionalProperties"}}},
		// Local rules, allOf, if, dependentSchemas, then anyOf, not, and oneOf.
		{`{"type":"object","required":["a"],"allOf":[{"required":["b"]}],"if":true,"then":{"required":["c"]},"dependentSchemas":{"x":{"required":["d"]}},"anyOf":[{"required":["e"]}]}`, `{"x":1}`, []Issue{{"/a", "required"}, {"/b", "required"}, {"/c", "required"}, {"/d", "required"}, {"", "anyOf"}}},
		{`{"properties":{"n":{"$ref":"#"}},"if":{"required":["n"]},"then":{"required":["v"]}}`, `{"n":{"n":{}},"v":1}`, []Issue{{"/n/v", "required"}}},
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
