package jsonschema

import (
	"math/big"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

func TestDecimalMultipleOf(t *testing.T) {
	for _, tc := range []struct {
		value, divisor string
		want           bool
	}{
		{"0", "7", true},
		{"-0.0", "0.3", true},
		{"0.0075", "0.0001", true},
		{"0.00751", "0.0001", false},
		{"12391239123", "1e-8", true},
		{"4.5", "1.5", true},
		{"-4.5", "1.5", true},
		{"4.6", "1.5", false},
		{"10", "1e1", true},
		{"10", "1e2", false},
		{"1e308", "0.123456789", false},
		{"123456789012345678901234567890", "3", true},
		{"123456789012345678901234567890", "1234567890123456789012345678900e-1", true},
		{"123456789012345678901234567891", "1234567890123456789", false},
		{"1e999999999999999999999", "1", true},
		{"1e999999999999999999999", "2.5", true},
		{"1e999999999999999999999", "3", false},
		{"1e-999999999999999999999", "1", false},
		{"7", "1e-999999999999999999999", true},
		{"7e9223372036854775807", "7e9223372036854775806", true},
		{"7e-9223372036854775807", "1e-9223372036854775807", true},
	} {
		if got := parseDecimal(tc.value).multipleOf(parseDecimal(tc.divisor)); got != tc.want {
			t.Errorf("%s multipleOf %s = %v; want %v", tc.value, tc.divisor, got, tc.want)
		}
	}
}

func TestSchemaMultipleAndUnique(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"multipleOf":2}`, `4.0`, nil},
		{`{"multipleOf":2}`, `"3"`, nil},
		// Number rules are in keyword name order.
		{`{"multipleOf":2,"minimum":5,"maximum":0}`, `3`, []velo.Issue{{Rule: "maximum"}, {Rule: "minimum"}, {Rule: "multipleOf"}}},
		{`{"type":"integer","multipleOf":0.5}`, `1.5`, []velo.Issue{{Rule: "type"}}},
		{`{"uniqueItems":true}`, `[1,true,"1",null,{},[]]`, nil},
		{`{"uniqueItems":true}`, `[1,2,1.0]`, []velo.Issue{{Rule: "uniqueItems"}}},
		{`{"uniqueItems":true}`, `[{"a":1,"b":[2]},{"b":[2.0],"a":1}]`, []velo.Issue{{Rule: "uniqueItems"}}},
		{`{"uniqueItems":true}`, `["a","a"]`, []velo.Issue{{Rule: "uniqueItems"}}},
		{`{"uniqueItems":true}`, `{"a":1,"b":1}`, nil},
		{`{"uniqueItems":false}`, `[1,1]`, nil},
		// Item issues come first, then array bounds, then uniqueItems.
		{`{"items":{"type":"integer"},"maxItems":1,"uniqueItems":true}`, `["x","x"]`, []velo.Issue{{Path: "/0", Rule: "type"}, {Path: "/1", Rule: "type"}, {Rule: "maxItems"}, {Rule: "uniqueItems"}}},
		{`{"properties":{"a":{"uniqueItems":true,"items":{"multipleOf":3}}}}`, `{"a":[[1],[1],3,4]}`, []velo.Issue{{Path: "/a/3", Rule: "multipleOf"}, {Path: "/a", Rule: "uniqueItems"}}},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		r := jsonResult{}
		evaluateReference(s, []byte(tc.body), &r)
		if !slices.Equal(got, r.issues) {
			t.Errorf("schema %s body %s: reference %v; streaming %v", tc.schema, tc.body, r.issues, got)
		}
	}
}

// ratMultipleOf is the independent oracle for FuzzDecimal.
func ratMultipleOf(x, m *big.Rat) bool {
	return new(big.Rat).Quo(x, m).IsInt()
}
