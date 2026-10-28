package jsonschema

import (
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

// ecmaCatastrophic takes exponential time on a run of a without a b, so a
// match reaches the step limit of the backtracking engine.
const ecmaCatastrophic = `^(?:a+)+(?=b)`

func TestSchemaPatternKeywords(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"pattern":"^a+$"}`, `"aa"`, nil},
		{`{"pattern":"^a+$"}`, `"ab"`, []velo.Issue{{Rule: "pattern"}}},
		{`{"pattern":"^a+$"}`, `1`, nil},
		{`{"pattern":"b"}`, `"abc"`, nil},
		// Scalar rules are in keyword name order: bounds, then pattern.
		{`{"pattern":"^a","minLength":3,"enum":["c"]}`, `"b"`, []velo.Issue{{Rule: "enum"}, {Rule: "minLength"}, {Rule: "pattern"}}},
		{`{"properties":{"x":{"pattern":"^\\d$"}}}`, `{"x":"٣"}`, []velo.Issue{{Path: "/x", Rule: "pattern"}}},
		{`{"patternProperties":{"^a":{"type":"integer"}}}`, `{"ab":"x","b":"x"}`, []velo.Issue{{Path: "/ab", Rule: "type"}}},
		{`{"patternProperties":{"^a":{"type":"integer"}},"additionalProperties":false}`, `{"ab":1,"b":1}`, []velo.Issue{{Path: "/b", Rule: "additionalProperties"}}},
		// A member that matches more than one schema gets the properties
		// schema first, then each pattern in byte order of the pattern.
		{`{"properties":{"ab":{"maximum":1}},"patternProperties":{"b$":{"minimum":5},"^a":{"type":"string"}}}`, `{"ab":3}`, []velo.Issue{{Path: "/ab", Rule: "maximum"}, {Path: "/ab", Rule: "type"}, {Path: "/ab", Rule: "minimum"}}},
		{`{"patternProperties":{"^a":{"type":"string"},"b$":{"minimum":5}}}`, `{"x":{"ab":3}}`, nil},
		{`{"properties":{"x":{"patternProperties":{"^a":{"type":"string"},"b":{"minimum":5}}}}}`, `{"x":{"ab":3}}`, []velo.Issue{{Path: "/x/ab", Rule: "type"}, {Path: "/x/ab", Rule: "minimum"}}},
		{`{"patternProperties":{"":{"required":["v"]},"x":{"$ref":"#"}}}`, `{"x":{"x":{}}}`, []velo.Issue{{Path: "/x/v", Rule: "required"}, {Path: "/x/x/v", Rule: "required"}}},
		// propertyNames comes before additionalProperties and the member value.
		{`{"propertyNames":{"maxLength":2},"additionalProperties":false,"properties":{"abc":{"type":"string"}}}`, `{"abc":1,"de":2}`, []velo.Issue{{Path: "/abc", Rule: "propertyNames"}, {Path: "/abc", Rule: "type"}, {Path: "/de", Rule: "additionalProperties"}}},
		{`{"propertyNames":false}`, `{}`, nil},
		{`{"propertyNames":false}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "propertyNames"}}},
		{`{"propertyNames":{"pattern":"^[a-z]+$"}}`, `{"a\"b":1,"ok":2,"a/b":3}`, []velo.Issue{{Path: "/a\"b", Rule: "propertyNames"}, {Path: "/a~1b", Rule: "propertyNames"}}},
		{`{"propertyNames":{"const":"a"}}`, `["b"]`, nil},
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

// TestSchemaPatternLimit checks the result of a value when a match reaches the
// step limit. The value fails with patternLimit after the issues before the
// match, and the check stops.
func TestSchemaPatternLimit(t *testing.T) {
	slow := strings.Repeat("a", 40) + "!"
	quoted := `"` + slow + `"`
	member := "/" + slow
	var many []string
	for i := range 7 {
		many = append(many, `"`+strings.Repeat("a", 40+i)+`!"`)
	}
	slows := "[" + strings.Join(many, ",") + "]"
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"pattern":"E"}`, quoted, []velo.Issue{{Rule: "patternLimit"}}},
		{`{"pattern":"E"}`, `"aab"`, nil},
		{`{"pattern":"E"}`, `"b"`, []velo.Issue{{Rule: "pattern"}}},
		{`{"items":{"pattern":"E"}}`, `[1,` + quoted + `]`, []velo.Issue{{Path: "/1", Rule: "patternLimit"}}},
		// A match in a probe gives the path of the value that the probe tests.
		{`{"not":{"pattern":"E"}}`, quoted, []velo.Issue{{Rule: "patternLimit"}}},
		{`{"if":{"pattern":"E"},"else":{"maxLength":1}}`, quoted, []velo.Issue{{Rule: "patternLimit"}}},
		{`{"oneOf":[{"pattern":"E"},{"pattern":"E"}]}`, quoted, []velo.Issue{{Rule: "patternLimit"}}},
		{`{"contains":{"pattern":"E"}}`, `[` + quoted + `]`, []velo.Issue{{Path: "/0", Rule: "patternLimit"}}},
		{`{"anyOf":[{"patternProperties":{"E":false}}],"unevaluatedProperties":false}`, `{"` + slow + `":1}`, []velo.Issue{{Rule: "patternLimit"}}},
		// anyOf stops at the first schema that passes, so the order of its
		// schemas decides whether the match runs.
		{`{"anyOf":[{"pattern":"E"},{"type":"string"}]}`, quoted, []velo.Issue{{Rule: "patternLimit"}}},
		{`{"anyOf":[{"type":"string"},{"pattern":"E"}]}`, quoted, nil},
		{`{"contains":{"pattern":"E"}}`, `["ab",` + quoted + `]`, nil},
		// The issues before the match remain.
		{`{"pattern":"E","maxLength":1}`, quoted, []velo.Issue{{Rule: "maxLength"}, {Rule: "patternLimit"}}},
		{`{"propertyNames":{"pattern":"E"}}`, `{"` + slow + `":1}`, []velo.Issue{{Path: member, Rule: "patternLimit"}}},
		{`{"patternProperties":{"E":true},"additionalProperties":false}`, `{"` + slow + `":1}`, []velo.Issue{{Path: member, Rule: "patternLimit"}}},
		{`{"patternProperties":{"E":true,"a":{"type":"string"}}}`, `{"` + slow + `":1}`, []velo.Issue{{Path: member, Rule: "patternLimit"}}},
		{`{"patternProperties":{"E":true},"unevaluatedProperties":false}`, `{"` + slow + `":1}`, []velo.Issue{{Path: member, Rule: "patternLimit"}}},
		// The check stops at the first unfinished match, so the other items
		// and maxItems add nothing.
		{`{"items":{"pattern":"E"}}`, slows, []velo.Issue{{Path: "/0", Rule: "patternLimit"}}},
		{`{"items":{"pattern":"E"},"maxItems":1}`, slows, []velo.Issue{{Path: "/0", Rule: "patternLimit"}}},
		{`{"anyOf":[{"items":{"pattern":"E"}},{"type":"array"}]}`, slows, []velo.Issue{{Rule: "patternLimit"}}},
		// A syntax error after the match replaces the result.
		{`{"items":{"pattern":"E"}}`, `[` + quoted + `,{`, []velo.Issue{{Path: "/1", Rule: "json"}}},
	} {
		schema := strings.ReplaceAll(tc.schema, `"E"`, `"`+ecmaCatastrophic+`"`)
		s := mustCompile(t, schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s: got %v; want %v", tc.schema, got, tc.want)
		}
	}
}

// TestSchemaPatternAllocations checks that a backtracking pattern adds no
// allocation to validation, as an RE2 pattern does not.
func TestSchemaPatternAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	for _, tc := range [][3]string{
		{`{"type":"string","pattern":"^a+$"}`, `{"type":"string","pattern":"^a+(?!b)$"}`, `"aaa"`},
		{`{"type":"string","pattern":"^a+$"}`, `{"type":"string","pattern":"^a+(?!b)$"}`, `"b"`},
		{`{"patternProperties":{"^a":{"type":"integer"}}}`, `{"patternProperties":{"^(?=a)":{"type":"integer"}}}`, `{"ab":"x","c":2}`},
		{`{"propertyNames":{"pattern":"^[a-z]+$"}}`, `{"propertyNames":{"pattern":"^(?![A-Z])[a-z]+$"}}`, `{"a":1,"B":2}`},
		{`{"unevaluatedProperties":false,"patternProperties":{"^a":true}}`, `{"unevaluatedProperties":false,"patternProperties":{"^(?=a)":true}}`, `{"ab":1,"b":2}`},
	} {
		re2, engine, body := mustCompile(t, tc[0]), mustCompile(t, tc[1]), []byte(tc[2])
		for _, mode := range []func(s *Schema){
			func(s *Schema) { s.IsValid(body) },
			func(s *Schema) { _ = s.Validate(body) },
			func(s *Schema) { _ = s.ValidateAll(body) },
		} {
			want := testing.AllocsPerRun(100, func() { mode(re2) })
			if got := testing.AllocsPerRun(100, func() { mode(engine) }); got != want {
				t.Errorf("%s: %v allocations; want %v", tc[1], got, want)
			}
		}
	}
	// An RE2 pattern needs no allocation after the copy of the string.
	plain, re2, body := mustCompile(t, `{"type":"string","minLength":1}`), mustCompile(t, `{"type":"string","pattern":"^a+$"}`), []byte(`"aaa"`)
	if want, got := testing.AllocsPerRun(100, func() { plain.IsValid(body) })+1, testing.AllocsPerRun(100, func() { re2.IsValid(body) }); got != want {
		t.Errorf("pattern: %v allocations; want %v", got, want)
	}
}

// TestECMARegexMetaSchema checks the regex format of the 2020-12 meta-schema
// on pattern and on the names in patternProperties.
func TestECMARegexMetaSchema(t *testing.T) {
	s, err := assertFormat.Compile([]byte(`{"$ref":"https://json-schema.org/draft/2020-12/schema"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"pattern":"(?<=a)\\1(b)"}`, `{"patternProperties":{"^\\p{sc=Hrkt}":{}}}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	for _, body := range []string{`{"pattern":"(a"}`, `{"patternProperties":{"\\a":{}}}`, `{"properties":{"a":{"pattern":"(?i)a"}}}`} {
		assertJSONModes(t, s, []byte(body), false)
	}
}
