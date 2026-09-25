package velo

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestLocalReferences(t *testing.T) {
	for _, tc := range []struct {
		name, schema   string
		valid, invalid []string
	}{
		{"forward", `{"$ref":"#/$defs/n","$defs":{"n":{"type":"integer","minimum":1}}}`, []string{`1`, `1.0`, `9007199254740993`}, []string{`0`, `1.1`, `null`}},
		{"escaped", `{"$defs":{"a/b~ c":{"type":"string","minLength":2}},"$ref":"#/$defs/a~1b~0%20c"}`, []string{`"ab"`}, []string{`"x"`, `0`}},
		{"empty key", `{"$defs":{"":{"type":"boolean"}},"$ref":"#/$defs/"}`, []string{`false`}, []string{`0`}},
		{"boolean", `{"$defs":{"no":false},"items":{"$ref":"#/$defs/no"}}`, []string{`[]`}, []string{`[null]`}},
		{"properties target", `{"properties":{"a":{"minimum":1},"b":{"$ref":"#/properties/a"}}}`, []string{`{"a":1,"b":2}`}, []string{`{"b":0}`}},
		{"siblings", `{"$defs":{"n":{"minimum":2}},"$ref":"#/$defs/n","maximum":3}`, []string{`2`, `3`}, []string{`1`, `4`}},
		{"recursive", `{"type":"object","properties":{"value":{"type":"integer"},"next":{"$ref":"#"}},"required":["value"],"additionalProperties":false}`, []string{`{"value":1}`, `{"value":1,"next":{"value":2}}`}, []string{`{"value":1,"next":{"value":null}}`, `{"next":{}}`}},
		{"recursive array", `{"type":"array","items":{"$ref":"#"}}`, []string{`[]`, `[[],[[]]]`}, []string{`[0]`, `[[null]]`}},
		{"closure stays local", `{"$defs":{"a":{"properties":{"a":true},"additionalProperties":false}},"$ref":"#/$defs/a","properties":{"b":true}}`, []string{`{"a":1}`}, []string{`{"b":1}`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := mustCompile(t, tc.schema)
			for _, body := range tc.valid {
				assertJSONModes(t, s, []byte(body), true)
			}
			for _, body := range tc.invalid {
				assertJSONModes(t, s, []byte(body), false)
			}
		})
	}
}

func TestReferenceErrors(t *testing.T) {
	for _, raw := range []string{
		`{"$ref":1}`, `{"$ref":""}`, `{"$ref":"other.json"}`, `{"$ref":"https://example.com/a#"}`, `{"$ref":"#anchor"}`,
		`{"$ref":"#/%xx"}`, `{"$ref":"#/$defs/a~2b"}`, `{"$ref":"#/$defs/missing"}`,
		`{"$ref":"#/type","type":"string"}`, `{"$ref":"#/default","default":{}}`,
		`{"$defs":[]}`, `{"$defs":{"n":null}}`, `{"$defs":{"unused":{"unknown":true}}}`,
		`{"$ref":"#"}`, `{"$ref":"#","type":"string"}`,
		`{"$defs":{"a":{"$ref":"#/$defs/b"},"b":{"$ref":"#/$defs/a"}}}`,
		`{"$defs":{"unused":{"$ref":"#/missing"}}}`,
	} {
		if s, err := Compile([]byte(raw)); err == nil || s != nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	var defs []string
	for i := range 258 {
		defs = append(defs, fmt.Sprintf(`"n%d":{"$ref":"#/$defs/n%d"}`, i, i+1))
	}
	defs = append(defs, `"n258":true`)
	if _, err := Compile([]byte(`{"$defs":{` + strings.Join(defs, ",") + `}}`)); err == nil {
		t.Fatal("unbounded reference chain")
	}
}

const referenceFixture = `{"$defs":{"text":{"type":"string","minLength":2},"node":{"type":"object","properties":{"name":{"$ref":"#/$defs/text","maxLength":3},"children":{"type":"array","items":{"$ref":"#/$defs/node","maxProperties":2}}},"required":["name"],"additionalProperties":false}},"$ref":"#/$defs/node","minProperties":1}`

func TestReferencePathsAndSyntax(t *testing.T) {
	s := mustCompile(t, referenceFixture)
	body := []byte(`{"name":"a","children":[{"name":"long","extra":1},{}]}`)
	want := []Issue{{"/name", "minLength"}, {"/children/0/name", "maxLength"}, {"/children/0/extra", "additionalProperties"}, {"/children/1/name", "required"}}
	if got := assertJSONModes(t, s, body, false); !slices.Equal(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	for _, raw := range []string{`{"name":"a","children":[{"name":"a","name":"b"}]}`, `{"name":"a","children":[{"name":"\ud800"}]}`, `{"name":"a"} false`} {
		got := assertJSONModes(t, s, []byte(raw), false)
		if len(got) != 1 || got[0].Rule != "json" {
			t.Fatal(got)
		}
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 20 {
				assertJSONModes(t, s, body, false)
			}
		})
	}
	wg.Wait()
}

func FuzzReferences(f *testing.F) {
	for _, body := range []string{`{}`, `{"name":"ok"}`, `{"name":"a","children":[{"name":"long"}]}`, `{"name":"a","children":[{"name":"\ud800"}]}`} {
		f.Add([]byte(body))
	}
	s := mustCompile(f, referenceFixture)
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > 10000 {
			t.Skip()
		}
		got := s.AppendIssues(nil, body, 0)
		assertJSONModes(t, s, body, len(got) == 0)
		r := jsonResult{}
		evaluateReference(s, body, &r)
		if !slices.Equal(got, r.issues) {
			t.Fatalf("stream=%v tree=%v", got, r.issues)
		}
	})
}

func TestSyntaxPathIndependentOfSchema(t *testing.T) {
	for _, tc := range []struct{ body, path string }{
		{`[,`, ""},
		{`{"a":[,`, "/a"},
		{`{"a":["\ud800"]}`, "/a/0"},
		{`{"a":0,"a":1}`, "/a"},
	} {
		for _, raw := range []string{`true`, `false`, `{"type":"object"}`, `{"type":"array","items":false}`, `{"$defs":{"no":false},"$ref":"#/$defs/no","type":"object"}`} {
			s := mustCompile(t, raw)
			got := assertJSONModes(t, s, []byte(tc.body), false)
			want := []Issue{{Path: tc.path, Rule: "json"}}
			if !slices.Equal(got, want) {
				t.Fatalf("%s %s: got %v; want %v", raw, tc.body, got, want)
			}
		}
	}
}
