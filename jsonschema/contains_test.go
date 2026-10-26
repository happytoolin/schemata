package jsonschema

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaTupleAndContains(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"prefixItems":[{"type":"integer"},{"type":"string"}]}`, `[1,"a",null]`, nil},
		{`{"prefixItems":[{"type":"integer"},{"type":"string"}]}`, `["a"]`, []velo.Issue{{Path: "/0", Rule: "type"}}},
		{`{"prefixItems":[{"type":"integer"}],"items":false}`, `[1,2,3]`, []velo.Issue{{Path: "/1", Rule: "false"}, {Path: "/2", Rule: "false"}}},
		{`{"prefixItems":[true],"items":{"type":"string"}}`, `[1,"a",2]`, []velo.Issue{{Path: "/2", Rule: "type"}}},
		{`{"contains":{"type":"string"}}`, `[1,"a"]`, nil},
		{`{"contains":{"type":"string"}}`, `[1,2]`, []velo.Issue{{Rule: "contains"}}},
		{`{"contains":{"type":"string"}}`, `[]`, []velo.Issue{{Rule: "contains"}}},
		{`{"contains":{"type":"string"}}`, `{"a":1}`, nil},
		{`{"contains":{"type":"string"},"minContains":0}`, `[1]`, nil},
		{`{"contains":{"type":"string"},"minContains":2}`, `["a",1]`, []velo.Issue{{Rule: "minContains"}}},
		{`{"contains":{"type":"string"},"maxContains":1}`, `["a","b"]`, []velo.Issue{{Rule: "maxContains"}}},
		{`{"contains":{"type":"string"},"maxContains":1}`, `[1]`, []velo.Issue{{Rule: "contains"}}},
		{`{"minContains":5,"maxContains":0}`, `[1]`, nil},
		// Items first, then array bounds, then the contains count.
		{`{"items":{"maximum":1},"contains":{"minimum":5},"maxContains":1,"minContains":3,"minItems":3}`, `[5,6]`, []velo.Issue{{Path: "/0", Rule: "maximum"}, {Path: "/1", Rule: "maximum"}, {Rule: "minItems"}, {Rule: "maxContains"}, {Rule: "minContains"}}},
		{`{"properties":{"a":{"prefixItems":[{"contains":{"const":1}}],"contains":{"type":"array"}}}}`, `{"a":[[2],[1]]}`, []velo.Issue{{Path: "/a/0", Rule: "contains"}}},
		{`{"$defs":{"t":{"prefixItems":[{"$ref":"#/$defs/t"}]}},"$ref":"#/$defs/t"}`, `[[[1]]]`, nil},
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
