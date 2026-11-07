package jsonschema

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/happytoolin/velo"
)

func mustCompile(t testing.TB, text string) *Schema {
	t.Helper()
	s, err := Compile([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func assertJSONModes(t testing.TB, s *Schema, body []byte, valid bool) []velo.Issue {
	t.Helper()
	// The decoder reads body directly and must not change it.
	before := string(body)
	issues := s.ValidateAll(body)
	if again := s.ValidateAll(body); !slices.Equal(again, issues) {
		t.Fatalf("ValidateAll is not stable: got %v; want %v", again, issues)
	}
	err := s.Validate(body)
	if s.IsValid(body) != valid || (err == nil) != valid || (issues == nil) != valid {
		t.Fatalf("body %q: want valid=%v; error=%v, issues=%v", body, valid, err, issues)
	}
	if err != nil {
		first, ok := errors.AsType[velo.Issue](err)
		if !ok || first != issues[0] {
			t.Fatalf("first error mismatch: %v vs %v", err, issues)
		}
	}
	if string(body) != before {
		t.Fatalf("validation changed body %q to %q", before, body)
	}
	return issues
}

func TestSchemaSubset(t *testing.T) {
	cases := []struct {
		schema string
		valid  []string
		bad    []string
	}{
		{`true`, []string{`null`, `{}`, `[1,"a",true]`, `1e999999999999999999999999`}, nil},
		{`false`, nil, []string{`null`, `{}`, `1`}},
		{`{}`, []string{`false`, `""`, `[]`}, nil},
		{`{"enum":[]}`, nil, []string{`null`, `0`, `false`, `""`, `[]`, `{}`}},
		{`{"type":"null"}`, []string{`null`}, []string{`false`, `0`, `"null"`}},
		{`{"type":"boolean"}`, []string{`false`, `true`}, []string{`null`, `0`, `"true"`}},
		{`{"type":["null","string"],"minLength":2,"maxLength":3}`, []string{`null`, `"ab"`, `"😀é"`, `"e\u0301"`, `"\ud83d\ude00ab"`}, []string{`true`, `"a"`, `"abcd"`}},
		{`{"type":"number","minimum":0.1,"maximum":1}`, []string{`0.1`, `0.10000000000000000001`, `1e0`}, []string{`0.09999999999999999999`, `1.00000000000000000001`, `"0.1"`}},
		{`{"exclusiveMinimum":-2,"exclusiveMaximum":2}`, []string{`-1.99999999999999`, `0`, `1.99999999999999999`, `null`}, []string{`-2`, `2`}},
		{`{"type":"integer"}`, []string{`0`, `-0`, `-0.0e-9999999999999999999999`, `1.0000`, `12.3e1`, `1e9999999999999999999999`, `9007199254740993`}, []string{`1.000000000000000001`, `1e-9999999999999999999999`, `12.3`, `true`}},
		{`{"type":["integer","number"]}`, []string{`0.1`, `1`}, []string{`null`}},
		{`{"enum":[null,true,"x",9007199254740993,0.1,-0]}`, []string{`null`, `true`, `"\u0078"`, `9007199254740993.0`, `1e-1`, `0.000`}, []string{`false`, `"X"`, `9007199254740992`, `0.100000000000000001`, `[]`, `{}`}},
		{`{"type":"object","properties":{"x":{"type":"integer"}},"required":["x"],"additionalProperties":false}`, []string{`{"x":0}`, `{"\u0078":1.0}`}, []string{`{}`, `{"x":null}`, `{"x":1,"y":2}`, `[]`}},
		{`{"const":null}`, []string{`null`}, []string{`false`, `0`, `""`, `[]`, `{}`}},
		{`{"const":9007199254740993}`, []string{`9007199254740993.0`, `90071992547409930e-1`}, []string{`9007199254740992`, `"9007199254740993"`}},
		{`{"const":{"a":[1,{"b":"x"}],"c":-0}}`, []string{`{"c":0,"a":[1.0,{"\u0062":"\u0078"}]}`, `{"a":[1e0,{"b":"x"}],"c":0.0}`}, []string{`{"a":[1,{"b":"x"}]}`, `{"a":[{"b":"x"},1],"c":0}`, `{"a":[1,{"b":"x"}],"c":0,"d":null}`, `{"a":[true,{"b":"x"}],"c":0}`, `[]`}},
		{`{"enum":[[],{},[null],{"a":[]}]}`, []string{`[]`, `{}`, `[null]`, `{"a":[]}`}, []string{`[[]]`, `[{}]`, `{"a":{}}`, `null`, `[false]`, `{"a":[0]}`}},
		{`{"enum":[1,[1]],"const":[1.0]}`, []string{`[1e0]`}, []string{`1`, `[2]`}},
		// With 16 or more alternatives, an enum uses maps.
		{`{"enum":[null,true,"x",9007199254740993,0.1,-0,[1],{"a":[]},"a","b","c","d","e","f","g","h"]}`, []string{`null`, `true`, `"\u0078"`, `9007199254740993.0`, `1e-1`, `0.000`, `[1.0]`, `{"a":[]}`, `"h"`}, []string{`false`, `"X"`, `9007199254740992`, `0.100000000000000001`, `[]`, `{}`, `[1,1]`, `"z"`}},
		{`{"required":["x"]}`, []string{`{"x":null}`, `{"x":false}`, `{"x":0}`, `{"x":""}`, `null`}, []string{`{}`}},
		{`{"required":["x"],"additionalProperties":false}`, []string{`null`}, []string{`{}`, `{"x":0}`}},
		{`{"properties":{"x":false},"additionalProperties":true}`, []string{`{}`, `{"y":1}`}, []string{`{"x":0}`}},
		{`{"minProperties":1,"maxProperties":2}`, []string{`{"a":0}`, `{"a":0,"b":1}`, `[]`}, []string{`{}`, `{"a":0,"b":1,"c":2}`}},
		{`{"type":"array","minItems":1,"maxItems":2,"items":{"type":"integer","minimum":2}}`, []string{`[2]`, `[2.0,3e1]`}, []string{`[]`, `[2,3,4]`, `[2,null]`, `[2,1]`}},
		{`{"items":false}`, []string{`[]`, `{}`}, []string{`[null]`}},
		// writeOnly sorts after uniqueItems, and an annotation changes nothing.
		{`{"uniqueItems":true,"writeOnly":true}`, []string{`[1,2]`}, []string{`[1,1]`}},
		{`{"minLength":1e100000,"maxItems":1e100000}`, []string{`[]`, `null`}, []string{`"x"`}},
		// Count bounds compare as integers, at most math.MaxInt64.
		{`{"minLength":2.0,"maxLength":10,"maxProperties":1e1}`, []string{`"ab"`, `"abcdefghij"`, `{}`}, []string{`"a"`, `"abcdefghijk"`}},
		{`{"minItems":9223372036854775807,"maxLength":1e99999999999999999999}`, []string{`"x"`, `{}`}, []string{`[]`, `[1]`}},
		{`{"maxItems":9223372036854775808,"minProperties":1e19}`, []string{`[]`, `[1]`}, []string{`{}`, `{"a":1}`}},
		{`{"minimum":1e9223372036854775807}`, []string{`1e9223372036854775807`, `1e9223372036854775808`}, []string{`9e9223372036854775806`}},
		{`{"maximum":1e-9223372036854775809}`, []string{`0`, `1e-9223372036854775809`}, []string{`2e-9223372036854775809`}},
		{`{"minimum":-1e999999999999999999999999}`, []string{`-1e999999999999999999999999`, `-9e999999999999999999999998`}, []string{`-2e999999999999999999999999`}},
		{`{"minimum":2,"maximum":1}`, []string{`null`}, []string{`0`, `1`, `2`, `3`}},
	}
	for _, c := range cases {
		t.Run(c.schema, func(t *testing.T) {
			s := mustCompile(t, c.schema)
			for _, body := range c.valid {
				assertJSONModes(t, s, []byte(body), true)
			}
			for _, body := range c.bad {
				assertJSONModes(t, s, []byte(body), false)
			}
		})
	}
}

func TestSchemaCompileRejects(t *testing.T) {
	for _, raw := range []string{
		``, `null`, `[]`, `"x"`, `1`, `{} true`, "\v{}", "{}\v", `{"type":"string","type":"integer"}`, "{\"title\":\"\xff\"}",
		`{"type":null}`, `{"type":[]}`, `{"type":[null]}`, `{"type":["string","string"]}`, `{"type":"float"}`,
		`{"required":null}`, `{"required":[null]}`, `{"required":["x","x"]}`, `{"required":[1]}`,
		`{"properties":[]}`, `{"properties":{"x":null}}`, `{"properties":{"x":{"pattern":"(?=a"}}}`,
		`{"pattern":1}`, `{"pattern":"("}`, `{"pattern":"\\1"}`, `{"pattern":"a{2,1}"}`, `{"pattern":"(?<n>a)(?<n>b)"}`,
		`{"patternProperties":[]}`, `{"patternProperties":{"a":null}}`, `{"patternProperties":{"(?<=a":true}}`, `{"propertyNames":null}`,
		`{"additionalProperties":{"type":"x"}}`, `{"dependentRequired":[]}`, `{"dependentRequired":{"a":null}}`, `{"dependentRequired":{"a":["b","b"]}}`, `{"dependentRequired":{"a":[1]}}`, `{"dependentSchemas":{"a":null}}`, `{"if":null}`, `{"if":{"$ref":"#"}}`, `{"dependentSchemas":{"a":{"$ref":"#"}}}`, `{"else":{"allOf":[{"$ref":"#"}]}}`, `{"additionalProperties":null}`, `{"items":[]}`, `{"items":{"format":null}}`, `{"format":"emial"}`, `{"format":"velo.Date"}`, `{"contentEncoding":1}`, `{"contentMediaType":null}`, `{"contentSchema":null}`, `{"contentSchema":{"nullable":true}}`,
		`{"enum":null}`, `{"enum":{}}`, `{"const":1,"const":2}`,
		`{"minimum":true}`, `{"maximum":"1"}`, `{"exclusiveMinimum":false}`, `{"minLength":-1}`, `{"maxItems":0.1}`, `{"minProperties":null}`, `{"multipleOf":0}`, `{"multipleOf":-1}`, `{"multipleOf":"1"}`, `{"multipleOf":0e5}`, `{"uniqueItems":1}`, `{"prefixItems":[]}`, `{"prefixItems":{}}`, `{"contains":null}`, `{"minContains":-1}`, `{"maxContains":1.5}`, `{"unevaluatedProperties":null}`, `{"unevaluatedItems":[]}`, `{"unevaluatedProperties":{"unevaluatedItems":{"$ref":"#/x"}}}`,
		`{"$schema":"http://json-schema.org/draft-02/schema#"}`, `{"title":null}`, `{"examples":{}}`, `{"readOnly":"yes"}`,
	} {
		if s, err := Compile([]byte(raw)); err == nil || s != nil {
			t.Errorf("compiled invalid schema %q: %v", raw, s)
		}
	}
	for _, keyword := range []string{"$recursiveAnchor", "$recursiveRef", "nullable", "minLenght"} {
		for _, raw := range []string{fmt.Sprintf(`{%q:false}`, keyword), fmt.Sprintf(`{"items":{%q:false}}`, keyword)} {
			if _, err := Compile([]byte(raw)); err == nil || !strings.Contains(err.Error(), keyword) {
				t.Errorf("unsupported assertion not rejected: %s: %v", raw, err)
			}
		}
	}
	s := mustCompile(t, `{"$schema":"https://json-schema.org/draft/2020-12/schema","title":"x","description":"x","$comment":"x","default":{"arbitrary":true},"examples":[null],"deprecated":false,"readOnly":true,"writeOnly":false}`)
	assertJSONModes(t, s, []byte(`null`), true)
	// Format and content keywords are annotations. They never reject a value.
	s = mustCompile(t, `{"format":"email","contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"type":"object","required":["x"]}}`)
	for _, body := range []string{`"not an email"`, `"%%%"`, `1`, `{}`} {
		assertJSONModes(t, s, []byte(body), true)
	}
	s = mustCompile(t, `{"$ref":"#/contentSchema","contentSchema":{"type":"integer"}}`)
	assertJSONModes(t, s, []byte(`"x"`), false)
	_, err := Compile([]byte(`{"properties":{"a/b~":{"items":{"pattern":"(?!x"}}}}`))
	if err == nil || !strings.Contains(err.Error(), "/properties/a~1b~0/items/pattern") {
		t.Fatal("compile error lacks schema pointer", err)
	}
	_, err = Compile([]byte(`{"patternProperties":{"a/(":true}}`))
	if err == nil || !strings.Contains(err.Error(), "/patternProperties/a~1(: pattern: missing )") {
		t.Fatal("compile error lacks pattern pointer", err)
	}
}

func TestSchemaStrictJSON(t *testing.T) {
	invalid := []string{``, ` `, `nul`, `NaN`, `Infinity`, `01`, `+1`, `.1`, `1.`, `1e`, `[1,]`, `{"x":}`, `{} []`, `true false`, `"\ud800"`, `"\udc00"`, `"\ud800x"`, "\"\xff\"", "{\"\xff\":1}", `{"a":1,"a":2}`, `{"a":1,"\u0061":2}`, `{"a":{"x":1,"x":2}}`, `{"a":0,"tail":[1,]}`, `{"a":0,"tail":{"x":1,"x":2}}`}
	for _, schema := range []string{`true`, `false`, `{"type":"object","properties":{"a":{"minimum":5}},"additionalProperties":false}`} {
		s := mustCompile(t, schema)
		for _, body := range invalid {
			issues := assertJSONModes(t, s, []byte(body), false)
			if len(issues) != 1 || issues[0].Rule != "json" {
				t.Fatalf("syntax did not take precedence for %s: %v", body, issues)
			}
		}
	}
	s := mustCompile(t, `true`)
	for _, body := range []string{`{"a":1,"A":2}`, `{"a":0,"obj":{"a":1}}`, `"\u0000"`, "\"\xef\xbf\xbd\""} {
		assertJSONModes(t, s, []byte(body), true)
	}
}

func TestSchemaPathsOrderAndLimits(t *testing.T) {
	s := mustCompile(t, `{"type":"object","properties":{"a/b~":{"type":"array","items":{"type":"string","enum":["ok"],"minLength":3}},"":{"type":"boolean"}},"required":["missing",""],"additionalProperties":false,"minProperties":5}`)
	body := []byte(`{"extra":0,"a/b~":["x",7]}`)
	want := []velo.Issue{{Path: "/extra", Rule: "additionalProperties"}, {Path: "/a~1b~0/0", Rule: "enum"}, {Path: "/a~1b~0/0", Rule: "minLength"}, {Path: "/a~1b~0/1", Rule: "type"}, {Path: "/missing", Rule: "required"}, {Path: "/", Rule: "required"}, {Rule: "minProperties"}}
	got := assertJSONModes(t, s, body, false)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	// A container const reads the value again; member paths stay exact.
	s2 := mustCompile(t, `{"properties":{"a":{"$ref":"#/$defs/a","const":{"x":"y"},"enum":[1,{"x":"y"}],"properties":{"x":{"type":"string"}}}},"$defs":{"a":{"required":["z"]}}}`)
	got2 := assertJSONModes(t, s2, []byte(`{"a":{"x":2}}`), false)
	want2 := []velo.Issue{{Path: "/a/z", Rule: "required"}, {Path: "/a", Rule: "const"}, {Path: "/a", Rule: "enum"}, {Path: "/a/x", Rule: "type"}}
	if !slices.Equal(got2, want2) {
		t.Fatalf("got %v; want %v", got2, want2)
	}
	// A syntax issue uses the parser's pointer and preserves the caller prefix.
	issues := assertJSONModes(t, s, []byte(`{"a/b~":["x","\ud800"]}`), false)
	if issues[0].Path != "/a~1b~0/1" {
		t.Fatal(issues)
	}
	// Error paths survive changes to either input buffer and later calls.
	clear(body)
	_ = s.Validate([]byte(`{}`))
	if !slices.Equal(got, want) {
		t.Fatal("issues retained input")
	}
	for _, schema := range []*Schema{nil, {}} {
		issues := assertJSONModes(t, schema, []byte(`null`), false)
		if issues[0] != (velo.Issue{Rule: "schema"}) {
			t.Fatal(issues)
		}
	}
}

func TestSchemaOwnershipAndParallel(t *testing.T) {
	raw := []byte(`{"type":"object","properties":{"x":{"type":"integer","minimum":1e999999999999999999999}},"required":["x"],"additionalProperties":false}`)
	s, err := Compile(raw)
	if err != nil {
		t.Fatal(err)
	}
	clear(raw)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				assertJSONModes(t, s, []byte(`{"x":2e999999999999999999999}`), true)
				assertJSONModes(t, s, []byte(`{"x":1}`), false)
			}
		})
	}
	wg.Wait()
}

// TestSchemaValueAllocations checks that IsValid copies no string or number
// that only bounds, types, and enums check. A number with significant digits
// on both sides of the point, such as 2.5, needs one copy.
func TestSchemaValueAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	s := mustCompile(t, `{"properties":{"name":{"type":"string","minLength":1},"age":{"type":"integer","minimum":18},"rate":{"multipleOf":0.25},"role":{"enum":["member",1.5]},"tags":{"maxItems":3,"items":{"type":"string","maxLength":4}}}}`)
	body := []byte(`{"name":"K\u00e4mran","age":30,"rate":0.5,"role":"member","tags":["a","b\u0063"]}`)
	if !s.IsValid(body) {
		t.Fatal("want valid")
	}
	if got := testing.AllocsPerRun(100, func() { s.IsValid(body) }); got != 0 {
		t.Errorf("%v allocations; want 0", got)
	}
}

func TestSchemaDepthAndManyRequired(t *testing.T) {
	s := mustCompile(t, `true`)
	assertJSONModes(t, s, []byte(strings.Repeat("[", 10000)+"0"+strings.Repeat("]", 10000)), true)
	issues := assertJSONModes(t, s, []byte(strings.Repeat("[", 10001)+"0"+strings.Repeat("]", 10001)), false)
	if issues[0].Rule != "json" {
		t.Fatal(issues)
	}
	if _, err := Compile([]byte(strings.Repeat(`{"items":`, 257) + `true` + strings.Repeat("}", 257))); err == nil {
		t.Fatal("schema nesting limit not enforced")
	}
	var names, members []string
	for i := range 80 {
		names = append(names, fmt.Sprintf(`"p%d"`, i))
		members = append(members, fmt.Sprintf(`"p%d":null`, i))
	}
	s = mustCompile(t, `{"required":[`+strings.Join(names, ",")+`]}`)
	assertJSONModes(t, s, []byte("{"+strings.Join(members, ",")+"}"), true)
	assertJSONModes(t, s, []byte("{"+strings.Join(members[:79], ",")+"}"), false)
}

// TestSchemaNestingLimit checks the limit of 256 nested schemas through each
// keyword that holds a schema: 256 levels compile, and 257 do not.
func TestSchemaNestingLimit(t *testing.T) {
	nest := func(wrap string, levels int) []byte {
		schema := "{}"
		for range levels {
			schema = fmt.Sprintf(wrap, schema)
		}
		return []byte(schema)
	}
	for _, tc := range []struct{ dialect, wrap string }{
		{"", `{"properties":{"a":%s}}`},
		{"", `{"patternProperties":{"a":%s}}`},
		{"", `{"additionalProperties":%s}`},
		{"", `{"allOf":[%s]}`},
		{"", `{"dependencies":{"a":%s}}`},
		{"", `{"contentSchema":%s}`},
		{draft3URI, `{"extends":%s}`},
		{draft3URI, `{"extends":[%s]}`},
		{draft3URI, `{"type":[%s]}`},
	} {
		opts := CompileOptions{DefaultDialect: tc.dialect}
		if _, err := opts.Compile(nest(tc.wrap, 256)); err != nil {
			t.Errorf("%s: 256 levels: %v", tc.wrap, err)
		}
		if _, err := opts.Compile(nest(tc.wrap, 257)); err == nil || !strings.Contains(err.Error(), "schema nesting exceeds 256") {
			t.Errorf("%s: 257 levels: error %v", tc.wrap, err)
		}
	}
	// A $ref compiles a part of an unknown keyword one level below the schema
	// that has the keyword.
	ignore := CompileOptions{IgnoreUnknown: true}
	if _, err := ignore.Compile([]byte(`{"x":` + string(nest(`{"not":%s}`, 255)) + `,"$ref":"#/x"}`)); err != nil {
		t.Errorf("255 levels in an unknown keyword: %v", err)
	}
	if _, err := ignore.Compile([]byte(`{"x":` + string(nest(`{"not":%s}`, 256)) + `,"$ref":"#/x"}`)); err == nil || !strings.Contains(err.Error(), "schema nesting exceeds 256") {
		t.Errorf("256 levels in an unknown keyword: error %v", err)
	}
}

func FuzzJSONSchema(f *testing.F) {
	for _, s := range []string{`null`, `{"a":[1.0,2],"b":"😀"}`, `{"a":[0.1],"b":""}`, `{"a":0,"a":1}`, `{"a":[1],"tail":"\ud800"}`} {
		f.Add([]byte(s))
	}
	f.Add([]byte(`{"a1":[2],"tail":"x","Bx":{"b":"","c":"9"}}`))
	schemas := []*Schema{
		mustCompile(f, `{"type":"object","properties":{"a":{"type":"array","items":{"type":"integer","minimum":1}},"b":{"type":"string","minLength":1}},"required":["a"],"additionalProperties":false}`),
		mustCompile(f, `{"propertyNames":{"pattern":"^[a-z]","maxLength":3},"properties":{"a1":{"items":{"maximum":1}}},"patternProperties":{"^a":{"type":"array"},"[0-9]$":{"items":{"type":"integer"}},"^B":{"$ref":"#"},"":{"type":["array","boolean","number","object","string"]}},"additionalProperties":false,"items":{"pattern":"^\\p{Lu}\\d?$"}}`),
		mustCompile(f, `{"uniqueItems":true,"items":{"uniqueItems":true,"multipleOf":0.5,"items":{"$ref":"#"}},"properties":{"a":{"uniqueItems":true,"multipleOf":3}}}`),
		mustCompile(f, `{"prefixItems":[{"type":"integer"},{"contains":{"type":"string"},"maxContains":1}],"items":{"$ref":"#"},"contains":{"minimum":1},"minContains":2,"properties":{"a":{"contains":{"const":null}}}}`),
		mustCompile(f, `{"dependentRequired":{"a":["b","c"],"b":["a"]},"required":["c"],"additionalProperties":{"$ref":"#"},"properties":{"b":{"type":"integer"}}}`),
		mustCompile(f, `{"allOf":[{"properties":{"a":{"type":"integer"}}}],"anyOf":[{"patternProperties":{"^b":true}},{"required":["c"],"properties":{"c":true}}],"unevaluatedProperties":{"prefixItems":[true],"contains":{"type":"string"},"unevaluatedItems":false},"prefixItems":[{"$ref":"#"}],"unevaluatedItems":{"$ref":"#"}}`),
		mustCompile(f, `{"$id":"http://e.com/s","$dynamicAnchor":"n","$ref":"t","unevaluatedProperties":false,"$defs":{"t":{"$id":"t","$dynamicAnchor":"n","properties":{"a1":{"items":{"$dynamicRef":"#n"}},"b":{"type":"string"}}}}}`),
		mustCompile(f, `{"$schema":"https://json-schema.org/draft/2019-09/schema","items":[{"type":"integer"},{"items":{"$recursiveRef":"#"}}],"additionalItems":false,"properties":{"a":{"items":[true],"additionalItems":{"type":"array"}},"Bx":{"items":{"maxLength":1}}}}`),
		mustCompile(f, `{"$schema":"https://json-schema.org/draft/2019-09/schema","$id":"http://e.com/r","$recursiveAnchor":true,"$ref":"t","unevaluatedProperties":false,"$defs":{"t":{"$id":"t","$recursiveAnchor":true,"properties":{"a1":{"items":[{"$recursiveRef":"#"}],"contains":{"type":"integer"},"unevaluatedItems":false},"b":{"type":"string"}}}}}`),
		mustCompile(f, `{"$schema":"http://json-schema.org/draft-07/schema#","$id":"http://e.com/r","properties":{"a1":{"$id":"x","$ref":"#t","type":"string"},"b":{"items":[{"$ref":"#"}],"additionalItems":false}},"dependencies":{"a1":["b"],"Bx":{"enum":[1,"a"]}},"definitions":{"t":{"$id":"#t","type":"integer"}}}`),
		mustCompile(f, `{"$schema":"http://json-schema.org/draft-03/schema#","type":["array",{"properties":{"a":{"required":true,"type":["array",{"$ref":"#"}],"items":{"type":"integer","divisibleBy":2},"disallow":[{"maxItems":0}]},"b":{"type":"string","disallow":["null",{"pattern":"^x"}]}},"dependencies":{"a":"b","Bx":["tail"]},"extends":[{"properties":{"tail":{"type":["string",{"type":"null"}]}}}]}],"items":[],"additionalItems":{"$ref":"#"}}`),
	}
	contentJSON := `{"items":{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"$ref":"#"}},"properties":{"b":{"contentMediaType":"application/json","contentSchema":{"properties":{"c":{"type":"string"}},"required":["c"]}},"tail":{"contentEncoding":"base64"}},"anyOf":[{"properties":{"a":{"items":{"contentMediaType":"application/json"}}}},{"required":["Bx"]}],"if":{"required":["tail"]},"then":{"unevaluatedProperties":{"contentMediaType":"application/json"}},"dependentSchemas":{"Bx":{"properties":{"Bx":{"properties":{"b":{"contentEncoding":"base64"}}}}}}}`
	content, err := assertContent.Compile([]byte(contentJSON))
	if err != nil {
		f.Fatal(err)
	}
	plain := mustCompile(f, contentJSON)
	content7, err := assertContent7.Compile([]byte(`{"items":{"contentEncoding":"base64","contentMediaType":"application/json"},"properties":{"b":{"contentMediaType":"application/json"},"tail":{"contentEncoding":"base64"}}}`))
	if err != nil {
		f.Fatal(err)
	}
	v1Schema, err := CompileOptions{PreviewV1: true}.Compile([]byte(`{"$schema":"https://json-schema.org/v1","$id":"http://e.com/v1","$ref":"list","x-note":{"type":"null"},"$defs":{"s":{"$dynamicAnchor":"item","type":["string","array","object"]},"list":{"$id":"list","type":["object","array"],"items":{"$dynamicRef":"item"},"contains":{"type":"string"},"minContains":1,"maxContains":2,"properties":{"tail":{"format":"date-time"},"b":{"format":"time"}},"additionalProperties":{"$dynamicRef":"#item"}}}}`))
	if err != nil {
		f.Fatal(err)
	}
	schemas = append(schemas, content, content7, v1Schema)
	f.Add([]byte(`{"a":[1],"b":"{\"c\":\"x\"}","tail":"eA=="}`))
	f.Add([]byte(`["WzEsIld6RXNNbDA9Il0=","e30="]`))
	f.Add([]byte(`{"a":["{",1],"Bx":{"b":"!"},"tail":"x","z":"{}"}`))
	anySchema := mustCompile(f, `true`)
	f.Fuzz(func(t *testing.T, body []byte) {
		validJSON := jsontext.Value(body).IsValid()
		assertJSONModes(t, anySchema, body, validJSON)
		for _, s := range schemas {
			assertFuzzBody(t, s, body, validJSON)
		}
		// From 2019-09, the content keywords never change the instance
		// result, and only a valid body has content issues.
		if got, want := content.ValidateAll(body), plain.ValidateAll(body); !slices.Equal(got, want) {
			t.Fatalf("instance issues %v; without AssertContent %v", got, want)
		}
		if all := content.ValidateContent(body); len(all) > 0 && !content.IsValid(body) {
			t.Fatal("content issues for an invalid body", all)
		}
	})
}

// assertFuzzBody checks body with s in each result mode and, when it covers s,
// with the tree reference. Invalid JSON gives one json issue.
func assertFuzzBody(t *testing.T, s *Schema, body []byte, validJSON bool) {
	t.Helper()
	issues := s.ValidateAll(body)
	assertJSONModes(t, s, body, len(issues) == 0)
	if len(body) < 10000 && referenceCovers(s) {
		assertReference(t, s, body, issues)
	}
	if !validJSON && (len(issues) != 1 || issues[0].Rule != "json") {
		t.Fatal("invalid JSON accepted or misreported", issues)
	}
}

func FuzzDecimal(f *testing.F) {
	for _, pair := range [][2]string{{"1", "1.00"}, {"9007199254740993", "9007199254740992"}, {"-0", "0"}, {"0.123", "0.1230001"}, {"1e100", "9e99"}, {"1e-100", "0.0001"}, {"0.0075", "0.0001"}, {"1e30", "0.123456789"}, {"-1234567890123456789012", "123456789012345678901e1"}, {"12.50", "120"}, {"0.05", "5e-2"}, {"10", "1e1"}, {"9223372036854775808", "9223372036854775807"}} {
		f.Add(pair[0], pair[1])
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		// Bound the independent big.Rat oracle's exponent expansion. The
		// production decimal comparison itself does not expand exponents.
		if !smallNumber(a) || !smallNumber(b) {
			return
		}
		x, _ := new(big.Rat).SetString(strings.TrimSpace(a))
		y, _ := new(big.Rat).SetString(strings.TrimSpace(b))
		dx, dy := parseDecimal(strings.TrimSpace(a)), parseDecimal(strings.TrimSpace(b))
		if dx.compare(dy) != x.Cmp(y) || dx.integer() != x.IsInt() {
			t.Fatalf("decimal mismatch: %q, %q", a, b)
		}
		if y.Sign() > 0 && dx.multipleOf(dy) != ratMultipleOf(x, y) {
			t.Fatalf("multipleOf mismatch: %q, %q", a, b)
		}
		if x.Sign() >= 0 && x.IsInt() {
			want := int64(math.MaxInt64)
			if x.Num().IsInt64() {
				want = x.Num().Int64()
			}
			if dx.count() != want {
				t.Fatalf("count mismatch: %q: %d", a, dx.count())
			}
		}
	})
}

// smallNumber reports whether s is a JSON number of at most 100 bytes with an
// exponent from -1000 to 1000.
func smallNumber(s string) bool {
	if len(s) > 100 || !jsontext.Value(s).IsValid() || jsontext.Value(s).Kind() != '0' {
		return false
	}
	i := strings.IndexAny(s, "eE")
	if i < 0 {
		return true
	}
	exp, err := strconv.Atoi(strings.TrimSpace(s[i+1:]))
	return err == nil && exp >= -1000 && exp <= 1000
}

func FuzzCompile(f *testing.F) {
	f.Add([]byte(referenceFixture))
	f.Add([]byte(`{"$ref":"#"}`))
	f.Add([]byte(`{"$defs":{"n":{"type":"integer"}},"$ref":"#/$defs/n"}`))
	f.Add([]byte(`{"$id":"http://e.com/r","$ref":"o#b","$defs":{"o":{"$id":"o","$defs":{"b":{"$anchor":"b","items":{"$ref":"r"}}}}}}`))
	f.Add([]byte(`{"if":{"required":["a"]},"then":{"dependentSchemas":{"b":{"maxProperties":1}}},"else":{"$ref":"#/$defs/n"},"$defs":{"n":{"additionalProperties":{"$ref":"#"}}}}`))
	f.Add([]byte(`{"$id":"http://e.com/s","$dynamicAnchor":"n","$ref":"t","unevaluatedProperties":false,"$defs":{"t":{"$id":"t","$dynamicAnchor":"n","properties":{"x":{"items":{"$dynamicRef":"#n"}}}}}}`))
	f.Add([]byte(`{"$id":"http://e.com/m","properties":{"n":{"$ref":"a"},"s":{"$ref":"b"}},"$defs":{"g":{"$id":"g","items":{"$dynamicRef":"#t"},"$defs":{"d":{"$dynamicAnchor":"t"}}},"a":{"$id":"a","$ref":"g","$defs":{"t":{"$dynamicAnchor":"t","type":"number"}}},"b":{"$id":"b","$ref":"g","$defs":{"t":{"$dynamicAnchor":"t","type":"string"}}}}}`))
	for _, raw := range []string{`true`, `{"type":"integer","minimum":0.1}`, `{"enum":[true,1,"x",null]}`, `{"const":{"x":[1]},"enum":[{"x":[1.0]},[]]}`, `{"anyOf":[{"type":"string"},{"required":["x"]}],"not":{"const":0},"oneOf":[true,{"minimum":1}],"allOf":[{"$ref":"#/anyOf/0"}]}`, `{"required":[null]}`, `{"properties":{"x":false}}`, `{"pattern":"^(?:[\\w-]|\\p{L}){2,}$","propertyNames":{"pattern":"\\s"},"patternProperties":{".":{"$ref":"#"}}}`} {
		f.Add([]byte(raw))
	}
	f.Add([]byte(`{"properties":{"x":{"format":"date"}},"not":{"format":"email"},"items":{"format":"hostname"}}`))
	f.Add([]byte(`{"contentEncoding":"base64","contentMediaType":"application/json","contentSchema":{"$ref":"#"},"properties":{"x":{"contentMediaType":"application/json","contentSchema":{"items":{"type":"integer"}}}}}`))
	f.Add([]byte(`{"x-defs":{"a":{"type":"integer"}},"examples":[{"minimum":1}],"allOf":[{"$ref":"#/x-defs/a"},{"$ref":"#/examples/0"}],"format":"int32"}`))
	f.Add([]byte(`{"definitions":{"a":{"dependencies":{"x":["y"],"y":{"maxProperties":1}}}},"$ref":"#/definitions/a"}`))
	f.Add([]byte(`{"$schema":"https://json-schema.org/draft/2019-09/schema","items":[{"$recursiveRef":"#"}],"additionalItems":false,"contains":{"$anchor":"a:b"},"unevaluatedItems":false}`))
	f.Add([]byte(`{"$schema":"https://json-schema.org/draft/2019-09/schema","$id":"http://e.com/s","$recursiveAnchor":true,"$ref":"t","$defs":{"t":{"$id":"t","$recursiveAnchor":true,"properties":{"x":{"$recursiveRef":"#"}}}}}`))
	f.Add([]byte(`{"$schema":"http://json-schema.org/draft-07/schema#","$id":"http://e.com/s","$ref":"#a","type":"string","definitions":{"a":{"$id":"#a","dependencies":{"x":["y"],"z":{"$ref":"#"}}}}}`))
	f.Add([]byte(`{"$schema":"http://json-schema.org/draft-06/schema#","propertyNames":{"$ref":"#/definitions/a"},"definitions":{"a":{"$id":"#a","const":"x"}},"examples":[1],"contains":true}`))
	f.Add([]byte(`{"$schema":"http://json-schema.org/draft-04/schema#","id":"http://e.com/s","type":["integer","object"],"maximum":3,"exclusiveMaximum":true,"additionalProperties":false,"properties":{"a":{"$ref":"#b"}},"definitions":{"b":{"id":"#b","minimum":0,"exclusiveMinimum":false}}}`))
	f.Add([]byte(`{"$schema":"https://json-schema.org/v1","$id":"http://e.com/r","$ref":"l","x-a":{"$id":"x"},"$defs":{"s":{"$dynamicAnchor":"i","format":"time"},"l":{"$id":"l","items":{"$dynamicRef":"#i"},"contains":{"type":"string"},"minContains":2,"maxContains":1}}}`))
	preview := CompileOptions{PreviewV1: true}
	v1 := CompileOptions{PreviewV1: true, DefaultDialect: draftV1.uri}
	f.Fuzz(func(t *testing.T, raw []byte) {
		s, err := Compile(raw)
		// PreviewV1 changes only the v1 schemas, which Compile rejects.
		previewed, previewErr := preview.Compile(raw)
		if err == nil && previewErr != nil {
			t.Fatalf("Compile: no error; with PreviewV1: %v", previewErr)
		}
		v1Schema, _ := v1.Compile(raw)
		asserted, assertErr := CompileOptions{AssertFormat: true, AssertContent: true}.Compile(raw)
		if err != nil && assertErr == nil {
			t.Fatalf("Compile: %v; with AssertFormat and AssertContent: no error", err)
		}
		// IgnoreUnknown changes only the schemas that Compile rejects.
		ignored, ignoreErr := ignoreUnknown.Compile(raw)
		if err == nil && ignoreErr != nil {
			t.Fatalf("Compile: no error; with IgnoreUnknown: %v", ignoreErr)
		}
		assertCompiledBodies(t, s, asserted, ignored, previewed, v1Schema)
	})
}

// assertCompiledBodies checks each fuzz body with each compiled schema in each
// result mode. A nil schema failed to compile. When Compile gives s, ignored
// and previewed, which IgnoreUnknown and PreviewV1 give, have the same issues.
func assertCompiledBodies(t *testing.T, s, asserted, ignored, previewed, v1Schema *Schema) {
	t.Helper()
	for _, body := range []string{`null`, `0`, `true`, `"x"`, `""`, `"2020-01-01"`, `"e30="`, `"{\"x\":[1]}"`, `{}`, `[]`, `{"x":1}`, `{"x":1,"y":[]}`} {
		for _, compiled := range []*Schema{s, asserted, ignored, previewed, v1Schema} {
			if compiled != nil {
				issues := compiled.ValidateAll([]byte(body))
				assertJSONModes(t, compiled, []byte(body), len(issues) == 0)
			}
		}
		if s != nil && !slices.Equal(s.ValidateAll([]byte(body)), ignored.ValidateAll([]byte(body))) {
			t.Fatalf("body %s: IgnoreUnknown changes the issues", body)
		}
		if s != nil && !slices.Equal(s.ValidateAll([]byte(body)), previewed.ValidateAll([]byte(body))) {
			t.Fatalf("body %s: PreviewV1 changes the issues", body)
		}
	}
}

func ExampleCompile() {
	schema, err := Compile([]byte(`{"type":"object","properties":{"age":{"type":"integer","minimum":18}},"required":["age"],"additionalProperties":false}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(schema.IsValid([]byte(`{"age":18.0}`)))
	fmt.Println(schema.Validate([]byte(`{"age":17}`)))
	fmt.Println(schema.Validate([]byte(`{}`)))
	// Output:
	// true
	// /age: minimum
	// /age: required
}
