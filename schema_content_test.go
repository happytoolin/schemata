package velo

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

var assertContent = CompileOptions{AssertContent: true}

func TestSchemaContentRules(t *testing.T) {
	quote := func(s string) string {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	encode := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	object := `{"contentMediaType":"application/json","contentSchema":{"required":["a"],"properties":{"a":{"type":"integer"}}}}`
	slow := quote(quote(strings.Repeat("a", 40)))
	nested := `{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"$ref":"#"}}`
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
		{object, quote(`{"a":1}`), nil},
		{object, quote(`{"a":"x"}`), []Issue{{"", "contentSchema"}}},
		{object, quote(`{}`), []Issue{{"", "contentSchema"}}},
		{object, `"{:}"`, []Issue{{"", "contentMediaType"}}},
		{object, `{}`, nil},
		// contentSchema applies to the decoded content.
		{nested, quote(encode(quote(encode("1")))), nil},
		{nested, quote(encode(quote(encode("{")))), []Issue{{"", "contentSchema"}}},
		{nested, quote(encode(quote("YQ"))), []Issue{{"", "contentSchema"}}},
		// The content keywords sort before format and the other string
		// keywords. const and enum come first.
		{`{"const":"x","contentEncoding":"base64","maxLength":2,"pattern":"^x"}`, `"abc"`, []Issue{{"", "const"}, {"", "contentEncoding"}, {"", "maxLength"}, {"", "pattern"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `{"p":"x"}`, []Issue{{"/p", "contentMediaType"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json"}},"items":{"contentEncoding":"base64"}}`, `["YQ==","x","y"]`, []Issue{{"/1", "contentEncoding"}, {"/2", "contentEncoding"}}},
		{`{"not":{"contentMediaType":"application/json"}}`, `"1"`, []Issue{{"", "not"}}},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{"`, nil},
		{`{"anyOf":[{"contentMediaType":"application/json"},{"maxLength":1}]}`, `"{{"`, []Issue{{"", "anyOf"}}},
		// A $dynamicRef in contentSchema binds in the dynamic scope.
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,2]`), nil},
		{`{"$id":"http://e.com/root","$ref":"list","$defs":{"list":{"$id":"list","$dynamicAnchor":"item","contentMediaType":"application/json","contentSchema":{"items":{"$dynamicRef":"#item"}}},"int":{"$dynamicAnchor":"item","type":"integer"}}}`, quote(`[1,[]]`), []Issue{{"", "contentSchema"}}},
		// A pattern in contentSchema that reaches the step limit runs again
		// under each outcome.
		{`{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `","maxLength":1}}`, slow, []Issue{{"", "contentSchema"}}},
		{`{"properties":{"p":{"contentMediaType":"application/json","contentSchema":{"pattern":"` + ecmaCatastrophic + `"}}}}`, `{"p":` + slow + `}`, []Issue{{"/p", "patternLimit"}}},
	} {
		s, err := assertContent.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatal(err)
		}
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
}

func TestSchemaContentCompile(t *testing.T) {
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
		{CompileOptions{AssertContent: true, IgnoreUnknown: true}, `{"contentEncoding":"base32","contentMediaType":"application/json"}`, `"{"`, false},
		{CompileOptions{AssertContent: true, IgnoreUnknown: true}, `{"$schema":"http://json-schema.org/draft-06/schema#","contentMediaType":"application/json"}`, `"{"`, true},
		// Without an asserted contentMediaType, contentSchema has no effect.
		{assertContent, `{"contentSchema":false}`, `"1"`, true},
		{assertContent, `{"contentEncoding":"base64","contentSchema":false}`, `"MQ=="`, true},
		{assertContent, `{"$schema":"http://json-schema.org/draft-07/schema#","contentMediaType":"application/json"}`, `"{"`, false},
		{assertContent, `{"$schema":"https://json-schema.org/draft/2019-09/schema","contentMediaType":"application/json","contentSchema":false}`, `"1"`, false},
		// A $ref with an asserted content keyword checks both.
		{assertContent, `{"$ref":"#/$defs/s","contentMediaType":"application/json","$defs":{"s":{"maxLength":1}}}`, `"[]"`, false},
		// By default, the content keywords are annotations.
		{CompileOptions{}, `{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":false}`, `"!"`, true},
	} {
		s, err := tc.options.Compile([]byte(tc.schema))
		if err != nil {
			t.Fatalf("%s: %v", tc.schema, err)
		}
		assertJSONModes(t, s, []byte(tc.body), tc.valid)
	}
}
