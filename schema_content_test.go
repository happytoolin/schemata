package velo

import (
	"encoding/base64"
	json "encoding/json/v2"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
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
		want         []Issue
	}{
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOi%iYmFyIn0K"`, []Issue{{"", "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `""`, nil},
		{`{"contentEncoding":"base64"}`, `"YQ"`, []Issue{{"", "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `"YQ=="`, nil},
		{`{"contentEncoding":"base64"}`, `"YQ-="`, []Issue{{"", "contentEncoding"}}},
		// Line breaks are allowed, as in MIME. Other spaces are not.
		{`{"contentEncoding":"base64"}`, `"Y\r\nQ==\n"`, nil},
		{`{"contentEncoding":"base64"}`, `"Y Q=="`, []Issue{{"", "contentEncoding"}}},
		{`{"contentEncoding":"BASE64"}`, `"YQ"`, []Issue{{"", "contentEncoding"}}},
		{`{"contentEncoding":"base64"}`, `100`, nil},
		{`{"contentMediaType":"application/json"}`, `"{\"foo\": \"bar\"}"`, nil},
		{`{"contentMediaType":"application/json"}`, `"{:}"`, []Issue{{"", "contentMediaType"}}},
		{`{"contentMediaType":"Application/JSON"}`, `" 1 "`, nil},
		{`{"contentMediaType":"application/json"}`, `""`, []Issue{{"", "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `"1 2"`, []Issue{{"", "contentMediaType"}}},
		// The content is strict JSON, as the body is.
		{`{"contentMediaType":"application/json"}`, `"{\"a\":1,\"a\":2}"`, []Issue{{"", "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `"\"\\ud800\""`, []Issue{{"", "contentMediaType"}}},
		{`{"contentMediaType":"application/json"}`, `null`, nil},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"ezp9Cg=="`, []Issue{{"", "contentMediaType"}}},
		// A failed contentEncoding stops contentMediaType.
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"{}"`, []Issue{{"", "contentEncoding"}}},
		// The content keywords sort before format and the other string
		// keywords. const and enum come first.
		{`{"const":"x","contentEncoding":"base64","maxLength":2,"pattern":"^x"}`, `"abc"`, []Issue{{"", "const"}, {"", "contentEncoding"}, {"", "maxLength"}, {"", "pattern"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `{"p":"x"}`, []Issue{{"/p", "contentMediaType"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `["YQ==","x","y"]`, []Issue{{"/1", "contentEncoding"}, {"/2", "contentEncoding"}}},
		{`{"not":{"contentMediaType":"application/json"}}`, `"1"`, []Issue{{"", "not"}}},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{"`, nil},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{{"`, []Issue{{"", "anyOf"}}},
	} {
		s, err := assertContent7.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatal(err)
		}
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if content := s.AppendContentIssues(nil, []byte(tc.body), 0); content != nil {
			t.Errorf("schema %s body %s: draft 7 content issues %v", tc.schema, tc.body, content)
		}
	}
}

// TestSchemaContentIssues checks the content keywords from 2019-09. They never
// change the instance result, and AppendContentIssues gives their result.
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
		{`{"contentEncoding":"base64"}`, `"eyJmb28iOi%iYmFyIn0K"`, []c{{"", Issue{"", "contentEncoding"}}}},
		{`{"contentEncoding":"base64"}`, `"Y\r\nQ==\n"`, nil},
		{`{"contentEncoding":"BASE64"}`, `"YQ"`, []c{{"", Issue{"", "contentEncoding"}}}},
		{`{"contentEncoding":"base64"}`, `100`, nil},
		{`{"contentMediaType":"application/json"}`, `"{:}"`, []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"contentMediaType":"application/json"}`, `"{\"a\":1,\"a\":2}"`, []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"ezp9Cg=="`, []c{{"", Issue{"", "contentMediaType"}}}},
		// A failed contentEncoding stops contentMediaType.
		{`{"contentEncoding":"base64","contentMediaType":"application/json"}`, `"{}"`, []c{{"", Issue{"", "contentEncoding"}}}},
		// The issues of contentSchema have paths in the content.
		{object, quote(`{"a":1}`), nil},
		{object, quote(`{"a":"x"}`), []c{{"", Issue{"/a", "type"}}}},
		{object, quote(`{}`), []c{{"", Issue{"/a", "required"}}}},
		{object, `"{:}"`, []c{{"", Issue{"", "contentMediaType"}}}},
		{object, `{}`, nil},
		// The content.json cases of the suite.
		{suite, `"eyJmb28iOiAiYmFyIn0K"`, nil},
		{suite, `"eyJib28iOiAyMCwgImZvbyI6ICJiYXoifQ=="`, nil},
		{suite, `"eyJib28iOiAyMH0="`, []c{{"", Issue{"/foo", "required"}}}},
		{suite, `"e30="`, []c{{"", Issue{"/foo", "required"}}}},
		{suite, `"W10="`, []c{{"", Issue{"", "type"}}}},
		{suite, `"ezp9Cg=="`, []c{{"", Issue{"", "contentMediaType"}}}},
		{suite, `"{}"`, []c{{"", Issue{"", "contentEncoding"}}}},
		// Velo does not check the string-encoded documents in a content.
		{nested, quote(encode(quote(encode("1")))), nil},
		{nested, quote(encode(quote("YQ"))), nil},
		{nested, quote(encode("{")), []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `{"p":"x"}`, []c{{"/p", Issue{"", "contentMediaType"}}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `["YQ==","x","y"]`, []c{{"/1", Issue{"", "contentEncoding"}}, {"/2", Issue{"", "contentEncoding"}}}},
		// A not schema keeps no annotations.
		{`{"not":{"contentMediaType":"application/json","type":"integer"}}`, `"{"`, nil},
		// Each anyOf or oneOf branch that passes keeps its annotations.
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{"`, []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"anyOf":[{"maxLength":1},{"contentMediaType":"application/json"}]}`, `"{"`, []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"anyOf":[{"contentMediaType":"application/json","maxLength":1},{"type":"string"}]}`, `"{{"`, nil},
		{`{"oneOf":[{"contentEncoding":"base64","minLength":3},{"maxLength":2}]}`, `"YQ"`, nil},
		{`{"oneOf":[{"contentEncoding":"base64","minLength":3},{"maxLength":2}]}`, `"Y Q"`, []c{{"", Issue{"", "contentEncoding"}}}},
		// if keeps its annotations when it passes, and then applies.
		// Otherwise, else applies.
		{`{"if":{"maxLength":2,"contentEncoding":"base64"},"then":{"contentMediaType":"application/json"},"else":{"contentEncoding":"base64"}}`, `"YQ"`, []c{{"", Issue{"", "contentEncoding"}}, {"", Issue{"", "contentMediaType"}}}},
		{`{"if":{"maxLength":2,"contentEncoding":"base64"},"then":{"contentMediaType":"application/json"},"else":{"contentEncoding":"base64"}}`, `"abc"`, []c{{"", Issue{"", "contentEncoding"}}}},
		{`{"if":{"maxLength":2},"then":{"contentMediaType":"application/json"}}`, `"abc"`, nil},
		// The schema comes first, then $ref, then allOf.
		{`{"$ref":"#/$defs/j","allOf":[{"contentEncoding":"base64"}],"$defs":{"j":{"contentMediaType":"application/json"}}}`, `"{"`, []c{{"", Issue{"", "contentMediaType"}}, {"", Issue{"", "contentEncoding"}}}},
		{`{"$ref":"#/$defs/s","contentMediaType":"application/json","$defs":{"s":{"maxLength":2}}}`, `"{"`, []c{{"", Issue{"", "contentMediaType"}}}},
		// Two schemas with the same failure give one issue.
		{`{"allOf":[{"contentEncoding":"base64"},{"contentEncoding":"base64"}]}`, `"!"`, []c{{"", Issue{"", "contentEncoding"}}}},
		{`{"allOf":[{"contentMediaType":"application/json","contentSchema":{"type":"string"}},{"contentMediaType":"application/json","contentSchema":{"type":"string","minimum":1}}]}`, `"[1]"`, []c{{"", Issue{"", "type"}}}},
		{`{"dependentSchemas":{"a":{"properties":{"b":{"contentMediaType":"application/json"}}}}}`, `{"b":"{"}`, nil},
		{`{"dependentSchemas":{"a":{"properties":{"b":{"contentMediaType":"application/json"}}}}}`, `{"a":1,"b":"{"}`, []c{{"/b", Issue{"", "contentMediaType"}}}},
		{`{"dependentSchemas":{"a":{"required":["b"]},"c":{"properties":{"d":{"contentEncoding":"base64"}}}}}`, `{"a":1,"b":2,"c":3,"d":"!"}`, []c{{"/d", Issue{"", "contentEncoding"}}}},
		// A recursive schema applies its content keywords at each depth.
		{`{"properties":{"n":{"$ref":"#"}},"contentEncoding":"base64"}`, `{"n":{"n":"!"}}`, []c{{"/n/n", Issue{"", "contentEncoding"}}}},
		{`{"properties":{"a":true},"patternProperties":{"^x":{"contentEncoding":"base64"}},"additionalProperties":{"contentMediaType":"application/json"}}`, `{"a":"{","xa":"!","b":"{","c":"1"}`, []c{{"/xa", Issue{"", "contentEncoding"}}, {"/b", Issue{"", "contentMediaType"}}}},
		{`{"patternProperties":{"^x":true},"additionalProperties":{"contentMediaType":"application/json"}}`, `{"x":"{","y":"{"}`, []c{{"/y", Issue{"", "contentMediaType"}}}},
		{`{"prefixItems":[{"contentEncoding":"base64"}],"items":{"contentMediaType":"application/json"},"contains":{"type":"string","contentEncoding":"base64"}}`, `["!","{",1]`, []c{{"/0", Issue{"", "contentEncoding"}}, {"/1", Issue{"", "contentMediaType"}}, {"/1", Issue{"", "contentEncoding"}}}},
		{`{"properties":{"a":true},"unevaluatedProperties":{"contentMediaType":"application/json"}}`, `{"a":"{","b":"{"}`, []c{{"/b", Issue{"", "contentMediaType"}}}},
		{`{"anyOf":[{"properties":{"a":true}}],"unevaluatedProperties":{"contentEncoding":"base64"}}`, `{"a":"!","b":"!"}`, []c{{"/b", Issue{"", "contentEncoding"}}}},
		{`{"prefixItems":[true],"unevaluatedItems":{"contentEncoding":"base64"}}`, `["!","!"]`, []c{{"/1", Issue{"", "contentEncoding"}}}},
		// propertyNames applies to names, which have no instance location.
		{`{"propertyNames":{"contentMediaType":"application/json"}}`, `{"{":1}`, nil},
		// A body that fails the schema has no content issues.
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"required":["q"]}`, `{"p":"{"}`, nil},
		{`{"contentMediaType":"application/json"}`, `"{`, nil},
		// 2019-09 has an array of items schemas, with additionalItems.
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","items":[{"contentEncoding":"base64"}],"additionalItems":{"contentMediaType":"application/json"}}`, `["!","{"]`, []c{{"/0", Issue{"", "contentEncoding"}}, {"/1", Issue{"", "contentMediaType"}}}},
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","contentMediaType":"application/json","contentSchema":false}`, `"1"`, []c{{"", Issue{"", "false"}}}},
		// A $dynamicRef in contentSchema binds in the dynamic scope.
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,2]`), nil},
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,[]]`), []c{{"", Issue{"/1", "type"}}}},
		// A pattern in contentSchema that reaches the step limit runs again
		// under each outcome.
		{`{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `","maxLength":1}}`, quote(quote(slow)), []c{{"", Issue{"", "maxLength"}}}},
		{`{"properties":{"p":{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `"}}}}`, `{"p":` + quote(quote(slow)) + `}`, []c{{"/p", Issue{"", "patternLimit"}}}},
		// When such a pattern decides whether content keywords apply, the
		// result is patternLimit.
		{`{"anyOf":[{"pattern":"` + ecmaCatastrophic + `","contentMediaType":"application/json"},{"type":"string"}]}`, quote(slow), []c{{"", Issue{"", "patternLimit"}}}},
		{`{"anyOf":[{"pattern":"` + ecmaCatastrophic + `"},{"contentMediaType":"application/json"}]}`, quote(slow), []c{{"", Issue{"", "contentMediaType"}}}},
		{`{"if":{"pattern":"` + ecmaCatastrophic + `"},"then":{"contentMediaType":"application/json"}}`, quote(slow), []c{{"", Issue{"", "patternLimit"}}}},
		{`{"items":{"contains":{"pattern":"` + ecmaCatastrophic + `","contentEncoding":"base64"},"minContains":0}}`, `[[` + quote(slow) + `,"b"]]`, []c{{"/0/0", Issue{"", "patternLimit"}}}},
		{`{"patternProperties":{"` + ecmaCatastrophic + `":{"contentEncoding":"base64"}}}`, `{"` + slow + `":"!","b":"!"}`, []c{{"/" + slow, Issue{"", "patternLimit"}}}},
		{`{"patternProperties":{"` + ecmaCatastrophic + `":true},"properties":{"b":{"contentEncoding":"base64"}}}`, `{"` + slow + `":"!","b":"!"}`, []c{{"/b", Issue{"", "contentEncoding"}}}},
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
		if got, want := s.AppendIssues(nil, body, 0), plain.AppendIssues(nil, body, 0); !slices.Equal(got, want) {
			t.Errorf("schema %s body %s: instance issues %v; without AssertContent %v", tc.schema, tc.body, got, want)
		}
		got := assertContentLimits(t, s, body)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
		if content := plain.AppendContentIssues(nil, body, 0); content != nil {
			t.Errorf("schema %s body %s: content issues without AssertContent: %v", tc.schema, tc.body, content)
		}
	}
	var none *Schema
	if got := none.AppendContentIssues(nil, []byte(`"!"`), 0); got != nil {
		t.Errorf("nil Schema: got %v", got)
	}
}

// assertContentLimits returns the content issues of body, and checks that
// each limit gives the same first issues and keeps dst.
func assertContentLimits(t *testing.T, s *Schema, body []byte) []ContentIssue {
	t.Helper()
	all := s.AppendContentIssues(nil, body, 0)
	prefix := ContentIssue{"/existing", Issue{"", "existing"}}
	for _, limit := range []int{-1, 1, 2, 100} {
		got := s.AppendContentIssues([]ContentIssue{prefix}, body, limit)
		count := min(len(all), max(limit, 0))
		if len(got) != count+1 || got[0] != prefix || !slices.Equal(got[1:], all[:count]) {
			t.Fatalf("limit %d: got %v; want %v after %v", limit, got, all[:count], prefix)
		}
	}
	return all
}

// TestSchemaContentSuite runs the required content.json files of 2020-12 and
// 2019-09 with AssertContent. The content never changes the instance result.
func TestSchemaContentSuite(t *testing.T) {
	for _, file := range []string{suiteDir + "/content.json", suiteDir + "/draft2019-09/content.json"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var groups []suiteGroup
		if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		for _, group := range groups {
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

func ExampleSchema_AppendContentIssues() {
	schema, err := CompileOptions{AssertContent: true}.Compile([]byte(`{"properties":{"p":{"contentMediaType":"application/json","contentSchema":{"properties":{"a":{"type":"integer"}}}}}}`))
	if err != nil {
		panic(err)
	}
	body := []byte(`{"p":"{\"a\":\"x\"}"}`)
	fmt.Println(schema.ValidateJSON(body))
	fmt.Println(schema.AppendContentIssues(nil, body, 0))
	// Output:
	// <nil>
	// [{/p /a: type}]
}
