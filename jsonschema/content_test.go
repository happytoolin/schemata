package jsonschema

import (
	"encoding/base64"
	json "encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

var (
	assertContent  = CompileOptions{AssertContent: true}
	assertContent7 = CompileOptions{AssertContent: true, DefaultDialect: "http://json-schema.org/draft-07/schema"}
)

// TestSchemaContentRules checks the draft 7 content keywords, which are
// assertions with AssertContent.
func TestSchemaContentRules(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOi%iYmFyIn0K"`, []velo.Issue{{Rule: "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `""`, nil},
		{`{"contentEncoding":"base64"}`, `"YQ"`, []velo.Issue{{Rule: "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `"YQ=="`, nil},
		{`{"contentEncoding":"base64"}`, `"YQ-="`, []velo.Issue{{Rule: "contentEncoding"}}},
		// Line breaks are allowed, as in MIME. Other spaces are not.
		{`{"contentEncoding":"base64"}`, `"Y\r\nQ==\n"`, nil},
		{`{"contentEncoding":"base64"}`, `"Y Q=="`, []velo.Issue{{Rule: "contentEncoding"}}},
		{`{"contentEncoding":"BASE64"}`, `"YQ"`, []velo.Issue{{Rule: "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `100`, nil},
		{`{"contentMediaType":"application/json"}`, `"{\"foo\": \"bar\"}"`, nil},
		{`{"contentMediaType":"application/json"}`, `"{:}"`, []velo.Issue{{Rule: "contentMediaType"}}},
		{`{"contentMediaType":"Application/JSON"}`, `" 1 "`, nil},
		{`{"contentMediaType":"application/json"}`, `""`, []velo.Issue{{Rule: "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `"1 2"`, []velo.Issue{{Rule: "contentMediaType"}}},
		// The content is strict JSON, as the body is.
		{`{"contentMediaType":"application/json"}`, `"{\"a\":1,\"a\":2}"`, []velo.Issue{{Rule: "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `"\"\\ud800\""`, []velo.Issue{{Rule: "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `null`, nil},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"ezp9Cg=="`, []velo.Issue{{Rule: "contentMediaType"}}},
		// A failed contentEncoding stops contentMediaType.
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"{}"`, []velo.Issue{{Rule: "contentEncoding"}}},
		// The content keywords sort before format and the other string
		// keywords. const and enum come first.
		{`{"const":"x","contentEncoding":"base64","maxLength":2,"pattern":"^x"}`, `"abc"`, []velo.Issue{{Rule: "const"}, {Rule: "contentEncoding"}, {Rule: "maxLength"}, {Rule: "pattern"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `{"p":"x"}`, []velo.Issue{{Path: "/p", Rule: "contentMediaType"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `["YQ==","x","y"]`, []velo.Issue{{Path: "/1", Rule: "contentEncoding"}, {Path: "/2", Rule: "contentEncoding"}}},
		{`{"not":{"contentMediaType":"application/json"}}`, `"1"`, []velo.Issue{{Rule: "not"}}},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{"`, nil},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{{"`, []velo.Issue{{Rule: "anyOf"}}},
	} {
		s, err := assertContent7.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatal(err)
		}
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if content := s.ValidateContent([]byte(tc.body)); content != nil {
			t.Errorf("schema %s body %s: draft 7 content issues %v", tc.schema, tc.body, content)
		}
	}
}

// TestSchemaContentIssues checks the content keywords from 2019-09. They never
// change the instance result, and ValidateContent gives their result.
func TestSchemaContentIssues(t *testing.T) {
	quote := func(s string) string {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	encode := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	type c = ContentIssue
	object := `{"contentMediaType":"application/json","contentSchema":{"required":["a"],"properties":{"a":{"type":"integer"}}}}`
	suite := `{"contentMediaType":"application/json","contentEncoding":"base64","contentSchema":{"type":"object","required":["foo"],"properties":{"foo":{"type":"string"}}}}`
	nested := `{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"$ref":"#"}}`
	slow := strings.Repeat("a", 40)
	for _, tc := range []struct {
		schema, body string
		want         []ContentIssue
	}{
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOi%iYmFyIn0K"`, []c{{"", "", "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `"Y\r\nQ==\n"`, nil},
		{`{"contentEncoding":"BASE64"}`, `"YQ"`, []c{{"", "", "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `100`, nil},
		{`{"contentMediaType":"application/json"}`, `"{:}"`, []c{{"", "", "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `"{\"a\":1,\"a\":2}"`, []c{{"", "", "contentMediaType"}}},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"ezp9Cg=="`, []c{{"", "", "contentMediaType"}}},
		// A failed contentEncoding stops contentMediaType.
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"{}"`, []c{{"", "", "contentEncoding"}}},
		// The issues of contentSchema have paths in the content.
		{object, quote(`{"a":1}`), nil},
		{object, quote(`{"a":"x"}`), []c{{"", "/a", "type"}}},
		{object, quote(`{}`), []c{{"", "/a", "required"}}},
		{object, `"{:}"`, []c{{"", "", "contentMediaType"}}},
		{object, `{}`, nil},
		// The content.json cases of the suite.
		{suite, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{suite, `"eyJib28iOiAyMCwgImZvbyI6ICJiYXoifQ=="`, nil},
		{suite, `"eyJib28iOiAyMH0="`, []c{{"", "/foo", "required"}}},
		{suite, `"e30="`, []c{{"", "/foo", "required"}}},
		{suite, `"W10="`, []c{{"", "", "type"}}},
		{suite, `"ezp9Cg=="`, []c{{"", "", "contentMediaType"}}},
		{suite, `"{}"`, []c{{"", "", "contentEncoding"}}},
		// Velo does not check the string-encoded documents in a content.
		{nested, quote(encode(quote(encode("1")))), nil},
		{nested, quote(encode(quote("YQ"))), nil},
		{nested, quote(encode("{")), []c{{"", "", "contentMediaType"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `{"p":"x"}`, []c{{"/p", "", "contentMediaType"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `["YQ==","x","y"]`, []c{{"/1", "", "contentEncoding"}, {"/2", "", "contentEncoding"}}},
		// A not schema keeps no annotations.
		{`{"not":{"contentMediaType":"application/json","type":"integer"}}`, `"{"`, nil},
		// Each anyOf or oneOf branch that passes keeps its annotations.
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{"`, []c{{"", "", "contentMediaType"}}},
		{`{"anyOf":[{"maxLength":1},{"contentMediaType":"application/json"}]}`, `"{"`, []c{{"", "", "contentMediaType"}}},
		{`{"anyOf":[{"contentMediaType":"application/json","maxLength":1},{"type":"string"}]}`, `"{{"`, nil},
		{`{"oneOf":[{"contentEncoding":"base64","minLength":3},{"maxLength":2}]}`, `"YQ"`, nil},
		{`{"oneOf":[{"contentEncoding":"base64","minLength":3},{"maxLength":2}]}`, `"Y Q"`, []c{{"", "", "contentEncoding"}}},
		// if keeps its annotations when it passes, and then applies.
		// Otherwise, else applies.
		{`{"if":{"maxLength":2,"contentEncoding":"base64"},"then":{"contentMediaType":"application/json"},"else":{"contentEncoding":"base64"}}`, `"YQ"`, []c{{"", "", "contentEncoding"}, {"", "", "contentMediaType"}}},
		{`{"if":{"maxLength":2,"contentEncoding":"base64"},"then":{"contentMediaType":"application/json"},"else":{"contentEncoding":"base64"}}`, `"abc"`, []c{{"", "", "contentEncoding"}}},
		{`{"if":{"maxLength":2},"then":{"contentMediaType":"application/json"}}`, `"abc"`, nil},
		// The schema comes first, then $ref, then allOf.
		{`{"$ref":"#/$defs/j","allOf":[{"contentEncoding":"base64"}],"$defs":{"j":{"contentMediaType":"application/json"}}}`, `"{"`, []c{{"", "", "contentMediaType"}, {"", "", "contentEncoding"}}},
		{`{"$ref":"#/$defs/s","contentMediaType":"application/json","$defs":{"s":{"maxLength":2}}}`, `"{"`, []c{{"", "", "contentMediaType"}}},
		// Two schemas with the same failure give one issue.
		{`{"allOf":[{"contentEncoding":"base64"},{"contentEncoding":"base64"}]}`, `"!"`, []c{{"", "", "contentEncoding"}}},
		{`{"allOf":[{"contentMediaType":"application/json","contentSchema":{"type":"string"}},{"contentMediaType":"application/json","contentSchema":{"type":"string","minimum":1}}]}`, `"[1]"`, []c{{"", "", "type"}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":{"contentMediaType":"application/json"}}}}}`, `{"b":"{"}`, nil},
		{`{"dependentSchemas":{"a":{"properties":{"b":{"contentMediaType":"application/json"}}}}}`, `{"a":1,"b":"{"}`, []c{{"/b", "", "contentMediaType"}}},
		{`{"dependentSchemas":{"a":{"required":["b"]},"c":{"properties":{"d":{"contentEncoding":"base64"}}}}}`, `{"a":1,"b":2,"c":3,"d":"!"}`, []c{{"/d", "", "contentEncoding"}}},
		// dependentSchemas applies only to an object, so an array item equal to
		// a name does not count as a member.
		{`{"dependentSchemas":{"a":{"items":{"contentEncoding":"base64"}}}}`, `["a","!"]`, nil},
		// A recursive schema applies its content keywords at each depth.
		{`{"properties":{"n":{"$ref":"#"}},"contentEncoding":"base64"}`, `{"n":{"n":"!"}}`, []c{{"/n/n", "", "contentEncoding"}}},
		{`{"properties":{"a":true},"patternProperties":{"^x":{"contentEncoding":"base64"}},"additionalProperties":{"contentMediaType":"application/json"}}`, `{"a":"{","xa":"!","b":"{","c":"1"}`, []c{{"/xa", "", "contentEncoding"}, {"/b", "", "contentMediaType"}}},
		{`{"patternProperties":{"^x":true},"additionalProperties":{"contentMediaType":"application/json"}}`, `{"x":"{","y":"{"}`, []c{{"/y", "", "contentMediaType"}}},
		{`{"prefixItems":[{"contentEncoding":"base64"}],"items":{"contentMediaType":"application/json"},"contains":{"type":"string","contentEncoding":"base64"}}`, `["!","{",1]`, []c{{"/0", "", "contentEncoding"}, {"/1", "", "contentMediaType"}, {"/1", "", "contentEncoding"}}},
		{`{"properties":{"a":true},"unevaluatedProperties":{"contentMediaType":"application/json"}}`, `{"a":"{","b":"{"}`, []c{{"/b", "", "contentMediaType"}}},
		{`{"anyOf":[{"properties":{"a":true}}],"unevaluatedProperties":{"contentEncoding":"base64"}}`, `{"a":"!","b":"!"}`, []c{{"/b", "", "contentEncoding"}}},
		{`{"prefixItems":[true],"unevaluatedItems":{"contentEncoding":"base64"}}`, `["!","!"]`, []c{{"/1", "", "contentEncoding"}}},
		// then without if never applies.
		{`{"then":{"contentEncoding":"base64"}}`, `"!"`, nil},
		// The schema that if selects carries the content keywords.
		{`{"if":{"type":"string"},"then":{"contentMediaType":"application/json"}}`, `"{"`, []c{{"", "", "contentMediaType"}}},
		{`{"if":{"type":"integer"},"else":{"contentMediaType":"application/json"}}`, `"{"`, []c{{"", "", "contentMediaType"}}},
		// propertyNames applies to names, which have no instance location.
		{`{"propertyNames":{"contentMediaType":"application/json"}}`, `{"{":1}`, nil},
		// A body that fails the schema has no content issues.
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"required":["q"]}`, `{"p":"{"}`, nil},
		{`{"contentMediaType":"application/json"}`, `"{`, nil},
		// 2019-09 has an array of items schemas, with additionalItems.
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","items":[{"contentEncoding":"base64"}],"additionalItems":{"contentMediaType":"application/json"}}`, `["!","{"]`, []c{{"/0", "", "contentEncoding"}, {"/1", "", "contentMediaType"}}},
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","contentMediaType":"application/json","contentSchema":false}`, `"1"`, []c{{"", "", "false"}}},
		// A $dynamicRef in contentSchema binds in the dynamic scope.
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,2]`), nil},
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,[]]`), []c{{"", "/1", "type"}}},
		// A pattern in contentSchema that reaches the step limit fails the
		// content with patternLimit after the issues before it.
		{`{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `","maxLength":1}}`, quote(quote(slow)), []c{{"", "", "maxLength"}, {"", "", "patternLimit"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `"}}}}`, `{"p":` + quote(quote(slow)) + `}`, []c{{"/p", "", "patternLimit"}}},
		// Such a pattern in the schema fails the body, so the body has no
		// content issues.
		{`{"anyOf":[{"pattern":"` + ecmaCatastrophic + `","contentMediaType":"application/json"},{"type":"string"}]}`, quote(slow), nil},
		{`{"if":{"pattern":"` + ecmaCatastrophic + `"},"then":{"contentMediaType":"application/json"}}`, quote(slow), nil},
		{`{"patternProperties":{"` + ecmaCatastrophic + `":{"contentEncoding":"base64"}}}`, `{"` + slow + `":"!","b":"!"}`, nil},
		// The body check stops anyOf and contains at the first schema or item
		// that passes. The content check tests the others. When such a match
		// decides whether content keywords apply, the result is patternLimit.
		{`{"anyOf":[{"type":"string"},{"pattern":"` + ecmaCatastrophic + `","contentMediaType":"application/json"}]}`, quote(slow), []c{{"", "", "patternLimit"}}},
		{`{"anyOf":[{"type":"object"},{"patternProperties":{"` + ecmaCatastrophic + `":{"contentEncoding":"base64"}}}]}`, `{"` + slow + `":"!"}`, []c{{"", "", "patternLimit"}}},
		{`{"contains":{"pattern":"` + ecmaCatastrophic + `","contentEncoding":"base64"}}`, `["ab",` + quote(slow) + `]`, []c{{"/0", "", "contentEncoding"}, {"/1", "", "patternLimit"}}},
	} {
		s, err := assertContent.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatalf("%s: %v", tc.schema, err)
		}
		plain, err := CompileOptions{}.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatalf("%s: %v", tc.schema, err)
		}
		body := []byte(tc.body)
		// The content keywords never change the instance result.
		if got, want := s.ValidateAll(body), plain.ValidateAll(body); !slices.Equal(got, want) {
			t.Errorf("schema %s body %s: instance issues %v; without AssertContent %v", tc.schema, tc.body, got, want)
		}
		got := s.ValidateContent(body)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if content := plain.ValidateContent(body); content != nil {
			t.Errorf("schema %s body %s: content issues without AssertContent: %v", tc.schema, tc.body, content)
		}
	}
	var none *Schema
	if got := none.ValidateContent([]byte(`"!"`)); got != nil {
		t.Errorf("nil Schema: got %v", got)
	}
}

// TestSchemaContentSuite runs the required content.json files of 2020-12 and
// 2019-09 with AssertContent. The content never changes the instance result.
func TestSchemaContentSuite(t *testing.T) {
	for _, file := range []string{suiteDir + "/content.json", suiteDir + "/draft2019-09/content.json"} {
		for _, group := range readSuiteGroups(t, file) {
			s, err := assertContent.Compile(group.Schema)
			if err != nil {
				t.Fatalf("%s: %s: %v", file, group.Description, err)
			}
			for _, test := range group.Tests {
				assertJSONModes(t, s, test.Data, test.Valid)
			}
		}
	}
}

func TestSchemaContentCompile(t *testing.T) {
	draft7Content := func(string) ([]byte, error) {
		return []byte(`{"$schema":"http://json-schema.org/draft-07/schema#","contentMediaType":"application/json"}`), nil
	}
	for _, tc := range []struct{ schema, want string }{
		{`{"contentEncoding":"base32"}`, `schema /contentEncoding: unknown encoding "base32"`},
		{`{"contentMediaType":"text/plain"}`, `schema /contentMediaType: unknown media type "text/plain"`},
		{`{"contentMediaType":"application/json; charset=utf-8"}`, `schema /contentMediaType: unknown media type "application/json; charset=utf-8"`},
		// An unreachable schema is still compiled.
		{`{"$defs":{"a":{"contentEncoding":"quoted-printable"}}}`, `schema /$defs/a/contentEncoding: unknown encoding "quoted-printable"`},
		{`{"contentEncoding":1}`, `schema /contentEncoding: expected a string`},
		{`{"contentSchema":{"type":"x"}}`, `schema /contentSchema/type: unknown or duplicate type`},
		// Draft 7 has no contentSchema. Draft 6 has no content keywords.
		{`{"$schema":"http://json-schema.org/draft-07/schema#","contentSchema":{}}`, `schema /contentSchema: unsupported keyword`},
		{`{"$schema":"http://json-schema.org/draft-06/schema#","contentMediaType":"application/json"}`, `schema /contentMediaType: unsupported keyword`},
	} {
		if _, err := assertContent.Compile([]byte(tc.schema)); err == nil || err.Error() != tc.want {
			t.Errorf("%s: got %v; want %s", tc.schema, err, tc.want)
		}
	}
	for _, tc := range []struct {
		options      CompileOptions
		schema, body string
		valid        bool
	}{
		// IgnoreUnknown makes an unknown name an annotation.
		{CompileOptions{AssertContent: true, IgnoreUnknown: true}, `{"contentEncoding":"base32","contentMediaType":"text/plain","contentSchema":false}`, `"!"`, true},
		{CompileOptions{AssertContent: true, IgnoreUnknown: true}, `{"$schema":"http://json-schema.org/draft-07/schema#","contentEncoding":"base32","contentMediaType":"application/json"}`, `"{"`, false},
		{CompileOptions{AssertContent: true, IgnoreUnknown: true}, `{"$schema":"http://json-schema.org/draft-06/schema#","contentMediaType":"application/json"}`, `"{"`, true},
		// Without a checked contentMediaType, contentSchema has no effect.
		{assertContent, `{"contentSchema":false}`, `"1"`, true},
		{assertContent, `{"contentEncoding":"base64","contentSchema":false}`, `"MQ=="`, true},
		{assertContent, `{"$schema":"http://json-schema.org/draft-07/schema#","contentMediaType":"application/json"}`, `"{"`, false},
		// From 2019-09, the content result is apart from the instance result.
		{assertContent, `{"$schema":"https://json-schema.org/draft/2019-09/schema","contentMediaType":"application/json","contentSchema":false}`, `"1"`, true},
		{assertContent, `{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":false}`, `"!"`, true},
		// The content keywords add no assertion, so the $ref still applies.
		{assertContent, `{"$ref":"#/$defs/s","contentMediaType":"application/json","$defs":{"s":{"maxLength":1}}}`, `"[]"`, false},
		// A draft 7 schema asserts its content keywords, also from a 2020-12
		// schema.
		{CompileOptions{AssertContent: true, Loader: draft7Content}, `{"$ref":"http://e.com/d7"}`, `"{"`, false},
		// By default, the content keywords are annotations.
		{CompileOptions{}, `{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":false}`, `"!"`, true},
		{CompileOptions{}, `{"$schema":"http://json-schema.org/draft-07/schema#","contentEncoding":"base64"}`, `"!"`, true},
	} {
		s, err := tc.options.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatalf("%s: %v", tc.schema, err)
		}
		assertJSONModes(t, s, []byte(tc.body), tc.valid)
	}
}

func ExampleSchema_ValidateContent() {
	schema, err := CompileOptions{AssertContent: true}.Compile([]byte(`{"properties":{"p":{"contentMediaType":"application/json","contentSchema":{"properties":{"a":{"type":"integer"}}}}}}`))
	if err != nil {
		panic(err)
	}
	body := []byte(`{"p":"{\"a\":\"x\"}"}`)
	fmt.Println(schema.Validate(body))
	fmt.Println(schema.ValidateContent(body))
	// Output:
	// <nil>
	// [{/p /a type}]
}
