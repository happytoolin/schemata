package velo

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func mustCompile(t testing.TB, text string) *Schema {
	t.Helper()
	s, err := Compile([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func assertJSONModes(t testing.TB, s *Schema, body []byte, valid bool) []Issue {
	t.Helper()
	issues := s.AppendIssues(nil, body, 0)
	if all := s.ValidateAllJSON(body); !slices.Equal(all, issues) {
		t.Fatalf("ValidateAllJSON: got %v; want %v", all, issues)
	}
	err := s.ValidateJSON(body)
	if s.CheckJSON(body) != valid || (err == nil) != valid || (len(issues) == 0) != valid {
		t.Fatalf("body %q: want valid=%v; error=%v, issues=%v", body, valid, err, issues)
	}
	if err != nil {
		first, ok := errors.AsType[Issue](err)
		if !ok || first != issues[0] {
			t.Fatalf("first error mismatch: %v vs %v", err, issues)
		}
	}
	prefix := Issue{Path: "/existing", Rule: "existing"}
	for _, limit := range []int{-1, 0, 1, 2, 100} {
		dst := make([]Issue, 1, 16)
		dst[0] = prefix
		got := s.AppendIssues(dst, body, limit)
		count := len(issues)
		if limit < 0 {
			count = 0
		} else if limit > 0 {
			count = min(count, limit)
		}
		if len(got) != count+1 || got[0] != prefix || !slices.Equal(got[1:], issues[:count]) {
			t.Fatalf("limit %d: %v; unlimited %v", limit, got, issues)
		}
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
		{`{"required":["x"]}`, []string{`{"x":null}`, `{"x":false}`, `{"x":0}`, `{"x":""}`, `null`}, []string{`{}`}},
		{`{"required":["x"],"additionalProperties":false}`, []string{`null`}, []string{`{}`, `{"x":0}`}},
		{`{"properties":{"x":false},"additionalProperties":true}`, []string{`{}`, `{"y":1}`}, []string{`{"x":0}`}},
		{`{"minProperties":1,"maxProperties":2}`, []string{`{"a":0}`, `{"a":0,"b":1}`, `[]`}, []string{`{}`, `{"a":0,"b":1,"c":2}`}},
		{`{"type":"array","minItems":1,"maxItems":2,"items":{"type":"integer","minimum":2}}`, []string{`[2]`, `[2.0,3e1]`}, []string{`[]`, `[2,3,4]`, `[2,null]`, `[2,1]`}},
		{`{"items":false}`, []string{`[]`, `{}`}, []string{`[null]`}},
		{`{"minLength":1e100000,"maxItems":1e100000}`, []string{`[]`, `null`}, []string{`"x"`}},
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
		``, `null`, `[]`, `"x"`, `1`, `{} true`, `{"type":"string","type":"integer"}`, "{\"title\":\"\xff\"}",
		`{"type":null}`, `{"type":[]}`, `{"type":[null]}`, `{"type":["string","string"]}`, `{"type":"float"}`,
		`{"required":null}`, `{"required":[null]}`, `{"required":["x","x"]}`, `{"required":[1]}`,
		`{"properties":[]}`, `{"properties":{"x":null}}`, `{"properties":{"x":{"pattern":"a"}}}`,
		`{"additionalProperties":{}}`, `{"additionalProperties":null}`, `{"items":[]}`, `{"items":{"format":"date"}}`,
		`{"enum":null}`, `{"enum":[{}]}`, `{"enum":[[]]}`,
		`{"minimum":true}`, `{"maximum":"1"}`, `{"exclusiveMinimum":false}`, `{"minLength":-1}`, `{"maxItems":0.1}`, `{"minProperties":null}`,
		`{"$schema":"http://json-schema.org/draft-07/schema#"}`, `{"title":null}`, `{"examples":{}}`, `{"readOnly":"yes"}`,
	} {
		if s, err := Compile([]byte(raw)); err == nil || s != nil {
			t.Errorf("compiled invalid schema %q: %v", raw, s)
		}
	}
	for _, keyword := range []string{"$id", "$anchor", "$dynamicRef", "$vocabulary", "pattern", "patternProperties", "format", "multipleOf", "const", "uniqueItems", "prefixItems", "contains", "minContains", "maxContains", "allOf", "anyOf", "oneOf", "not", "if", "then", "else", "dependentSchemas", "dependentRequired", "unevaluatedProperties", "unevaluatedItems", "propertyNames", "nullable", "minLenght"} {
		for _, raw := range []string{fmt.Sprintf(`{%q:false}`, keyword), fmt.Sprintf(`{"items":{%q:false}}`, keyword)} {
			if _, err := Compile([]byte(raw)); err == nil || !strings.Contains(err.Error(), keyword) {
				t.Errorf("unsupported assertion not rejected: %s: %v", raw, err)
			}
		}
	}
	s := mustCompile(t, `{"$schema":"https://json-schema.org/draft/2020-12/schema","title":"x","description":"x","$comment":"x","default":{"arbitrary":true},"examples":[null],"deprecated":false,"readOnly":true,"writeOnly":false}`)
	assertJSONModes(t, s, []byte(`null`), true)
	_, err := Compile([]byte(`{"properties":{"a/b~":{"items":{"pattern":"x"}}}}`))
	if err == nil || !strings.Contains(err.Error(), "/properties/a~1b~0/items/pattern") {
		t.Fatal("compile error lacks schema pointer", err)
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
	want := []Issue{{"/extra", "additionalProperties"}, {"/a~1b~0/0", "enum"}, {"/a~1b~0/0", "minLength"}, {"/a~1b~0/1", "type"}, {"/missing", "required"}, {"/", "required"}, {"", "minProperties"}}
	got := assertJSONModes(t, s, body, false)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	// A syntax issue uses the parser's pointer and preserves the caller prefix.
	issues := assertJSONModes(t, s, []byte(`{"a/b~":["x","\ud800"]}`), false)
	if issues[0].Path != "/a~1b~0/1" {
		t.Fatal(issues)
	}
	// Error paths survive changes to either input buffer and later calls.
	clear(body)
	s.ValidateJSON([]byte(`{}`))
	if !slices.Equal(got, want) {
		t.Fatal("issues retained input")
	}
	for _, schema := range []*Schema{nil, {}} {
		issues := assertJSONModes(t, schema, []byte(`null`), false)
		if issues[0] != (Issue{Rule: "schema"}) {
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

func FuzzJSONSchema(f *testing.F) {
	for _, s := range []string{`null`, `{"a":[1.0,2],"b":"😀"}`, `{"a":[0.1],"b":""}`, `{"a":0,"a":1}`, `{"a":[1],"tail":"\ud800"}`} {
		f.Add([]byte(s))
	}
	s := mustCompile(f, `{"type":"object","properties":{"a":{"type":"array","items":{"type":"integer","minimum":1}},"b":{"type":"string","minLength":1}},"required":["a"],"additionalProperties":false}`)
	anySchema := mustCompile(f, `true`)
	f.Fuzz(func(t *testing.T, body []byte) {
		validJSON := jsontext.Value(body).IsValid()
		assertJSONModes(t, anySchema, body, validJSON)
		issues := s.AppendIssues(nil, body, 0)
		assertJSONModes(t, s, body, len(issues) == 0)
		if len(body) < 10000 {
			r := jsonResult{}
			evaluateReference(s, body, &r)
			if !slices.Equal(issues, r.issues) {
				t.Fatalf("reference issues %v; streaming %v", r.issues, issues)
			}
		}
		if !validJSON && (len(issues) != 1 || issues[0].Rule != "json") {
			t.Fatal("invalid JSON accepted or misreported", issues)
		}
	})
}

func FuzzDecimal(f *testing.F) {
	for _, pair := range [][2]string{{"1", "1.00"}, {"9007199254740993", "9007199254740992"}, {"-0", "0"}, {"0.123", "0.1230001"}, {"1e100", "9e99"}, {"1e-100", "0.0001"}} {
		f.Add(pair[0], pair[1])
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		// Bound the independent big.Rat oracle's exponent expansion. The
		// production decimal comparison itself does not expand exponents.
		for _, s := range []string{a, b} {
			if len(s) > 100 || !jsontext.Value(s).IsValid() || jsontext.Value(s).Kind() != '0' {
				return
			}
			if i := strings.IndexAny(s, "eE"); i >= 0 {
				exp, err := strconv.Atoi(strings.TrimSpace(s[i+1:]))
				if err != nil || exp < -1000 || exp > 1000 {
					return
				}
			}
		}
		x, _ := new(big.Rat).SetString(strings.TrimSpace(a))
		y, _ := new(big.Rat).SetString(strings.TrimSpace(b))
		dx, dy := parseDecimal(strings.TrimSpace(a)), parseDecimal(strings.TrimSpace(b))
		if dx.compare(dy) != x.Cmp(y) || dx.integer() != x.IsInt() {
			t.Fatalf("decimal mismatch: %q, %q", a, b)
		}
	})
}

func TestJSONSchemaSuite(t *testing.T) {
	raw, err := os.ReadFile("testdata/json-schema-suite/unsupported.json")
	if err != nil {
		t.Fatal(err)
	}
	var unsupported map[string]string
	if err := json.Unmarshal(raw, &unsupported); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("testdata/json-schema-suite/*.json")
	if err != nil {
		t.Fatal(err)
	}
	instances, rejected := 0, 0
	for _, file := range files {
		if filepath.Base(file) == "unsupported.json" {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var groups []struct {
			Description string
			Schema      jsontext.Value
			Tests       []struct {
				Description string
				Data        jsontext.Value
				Valid       bool
			}
		}
		if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		for _, group := range groups {
			name := filepath.Base(file) + "/" + group.Description
			t.Run(name, func(t *testing.T) {
				s, err := Compile(group.Schema)
				if reason, excluded := unsupported[name]; excluded {
					if err == nil {
						t.Fatalf("expected compilation rejection: %s", reason)
					}
					rejected++
					delete(unsupported, name)
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, test := range group.Tests {
					t.Run(test.Description, func(t *testing.T) {
						issues := assertJSONModes(t, s, test.Data, test.Valid)
						r := jsonResult{}
						evaluateReference(s, test.Data, &r)
						if !slices.Equal(issues, r.issues) {
							t.Fatalf("reference issues %v; streaming %v", r.issues, issues)
						}
						instances++
					})
				}
			})
		}
	}
	if len(unsupported) != 0 || instances == 0 {
		t.Fatalf("unused exclusions or no cases: %v", unsupported)
	}
	t.Logf("passed %d official instances; rejected %d explicitly unsupported schema groups", instances, rejected)
}

func FuzzCompile(f *testing.F) {
	f.Add([]byte(referenceFixture))
	f.Add([]byte(`{"$ref":"#"}`))
	f.Add([]byte(`{"$defs":{"n":{"type":"integer"}},"$ref":"#/$defs/n"}`))
	for _, raw := range []string{`true`, `{"type":"integer","minimum":0.1}`, `{"enum":[true,1,"x",null]}`, `{"required":[null]}`, `{"properties":{"x":false}}`} {
		f.Add([]byte(raw))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		s, err := Compile(raw)
		if err != nil {
			return
		}
		for _, body := range []string{`null`, `0`, `true`, `"x"`, `{}`, `[]`, `{"x":1}`} {
			issues := s.AppendIssues(nil, []byte(body), 0)
			assertJSONModes(t, s, []byte(body), len(issues) == 0)
		}
	})
}

func ExampleCompile() {
	schema, err := Compile([]byte(`{"type":"object","properties":{"age":{"type":"integer","minimum":18}},"required":["age"],"additionalProperties":false}`))
	if err != nil {
		panic(err)
	}
	fmt.Println(schema.CheckJSON([]byte(`{"age":18.0}`)))
	fmt.Println(schema.ValidateJSON([]byte(`{"age":17}`)))
	fmt.Println(schema.ValidateJSON([]byte(`{}`)))
	// Output:
	// true
	// /age: minimum
	// /age: required
}
