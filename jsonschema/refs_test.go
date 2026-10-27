package jsonschema

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/happytoolin/velo"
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

// TestAnchorNames checks anchor names against the $anchor pattern of each
// meta-schema: ^[A-Za-z][-A-Za-z0-9.:_]*$ before 2020-12, and
// ^[A-Za-z_][-A-Za-z0-9._]*$ in 2020-12. In v1, a name is an XML NCName.
func TestAnchorNames(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version int
		want    bool
	}{
		{"zAZ", 2019, true},
		{"a-.:_09", 2019, true},
		{"_a", 2019, false},
		{"zAZ", 2020, true},
		{"_a-._09", 2020, true},
		{"a:", 2020, false},
		{"", 2020, false},
		{"é", 2020, false},
		{"a b", 2020, false},
		// v1 adds the non-ASCII characters of an NCName.
		{"é", 2026, true},
		{"a\u00b7\u0300\u036f\u203f\u2040", 2026, true},
		{"\u00b7", 2026, false},
		{"\u0300", 2026, false},
		{"a\u00d7", 2026, false},
		{"a\u037e", 2026, false},
		{"a\u2041", 2026, false},
		{"a b", 2026, false},
		{"a\xff", 2026, false},
		{"", 2026, false},
	} {
		if got := anchorName(tc.name, tc.version); got != tc.want {
			t.Errorf("anchorName(%q, %d) = %v", tc.name, tc.version, got)
		}
	}
}

func TestReferencePathsAndSyntax(t *testing.T) {
	s := mustCompile(t, referenceFixture)
	body := []byte(`{"name":"a","children":[{"name":"long","extra":1},{}]}`)
	want := []velo.Issue{{Path: "/name", Rule: "minLength"}, {Path: "/children/0/name", Rule: "maxLength"}, {Path: "/children/0/extra", Rule: "additionalProperties"}, {Path: "/children/1/name", Rule: "required"}}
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
		got := s.ValidateAll(body)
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
			want := []velo.Issue{{Path: tc.path, Rule: "json"}}
			if !slices.Equal(got, want) {
				t.Fatalf("%s %s: got %v; want %v", raw, tc.body, got, want)
			}
		}
	}
}

// testLoader serves documents from a map and counts the calls for each URI.
type testLoader struct {
	docs  map[string]string
	calls map[string]int
}

func newTestLoader(docs map[string]string) *testLoader {
	return &testLoader{docs: docs, calls: map[string]int{}}
}

var errTestMissing = errors.New("missing test document")

func (l *testLoader) load(uri string) ([]byte, error) {
	l.calls[uri]++
	doc, ok := l.docs[uri]
	if !ok {
		return nil, errTestMissing
	}
	return []byte(doc), nil
}

func (l *testLoader) compile(t testing.TB, schema string) *Schema {
	t.Helper()
	s, err := CompileOptions{Loader: l.load}.Compile([]byte(schema))
	if err != nil {
		t.Fatal(err)
	}
	for uri, n := range l.calls {
		if n != 1 {
			t.Fatalf("Loader called %d times for %s", n, uri)
		}
	}
	return s
}

func TestRemoteReferences(t *testing.T) {
	docs := map[string]string{
		"http://example.com/a.json":       `{"$defs":{"name":{"$ref":"b.json#text","maxLength":3}},"$ref":"other/c.json"}`,
		"http://example.com/b.json":       `{"$defs":{"t":{"$anchor":"text","type":"string","minLength":2}}}`,
		"http://example.com/other/c.json": `{"$id":"https://ids.example/c","type":"object"}`,
		"http://example.com/tree.json":    `{"type":"object","properties":{"next":{"$ref":"#"},"name":{"$ref":"a.json#/$defs/name"}}}`,
	}
	for _, tc := range []struct {
		name, schema   string
		calls          []string
		valid, invalid []string
	}{
		{
			name:    "pointer and anchor in loaded documents",
			schema:  `{"properties":{"name":{"$ref":"http://example.com/a.json#/$defs/name"}}}`,
			calls:   []string{"http://example.com/a.json", "http://example.com/b.json", "http://example.com/other/c.json"},
			valid:   []string{`{"name":"ab"}`, `{}`},
			invalid: []string{`{"name":"a"}`, `{"name":"abcd"}`, `{"name":1}`},
		},
		{
			name:    "retrieval URI and $id of the same document",
			schema:  `{"allOf":[{"$ref":"http://example.com/other/c.json"},{"$ref":"https://ids.example/c"}]}`,
			calls:   []string{"http://example.com/other/c.json"},
			valid:   []string{`{}`},
			invalid: []string{`[]`},
		},
		{
			name:    "recursive data schema across documents",
			schema:  `{"$id":"http://example.com/root.json","$ref":"tree.json"}`,
			calls:   []string{"http://example.com/tree.json", "http://example.com/a.json", "http://example.com/b.json", "http://example.com/other/c.json"},
			valid:   []string{`{"next":{"next":{"name":"ab"}}}`},
			invalid: []string{`{"next":{"next":{"name":"a"}}}`, `{"next":[]}`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newTestLoader(docs)
			s := l.compile(t, tc.schema)
			if got := slices.Sorted(maps.Keys(l.calls)); !slices.Equal(got, slices.Sorted(slices.Values(tc.calls))) {
				t.Fatalf("loaded %v; want %v", got, tc.calls)
			}
			for _, body := range tc.valid {
				assertJSONModes(t, s, []byte(body), true)
			}
			for _, body := range tc.invalid {
				assertJSONModes(t, s, []byte(body), false)
			}
		})
	}
}

// TestRemoteLoadOrder checks that a reference to a URI that a later document
// defines compiles, although the Loader cannot load that URI.
func TestRemoteLoadOrder(t *testing.T) {
	l := newTestLoader(map[string]string{
		"http://example.com/doc.json": `{"$defs":{"inner":{"$id":"http://example.com/inner","type":"integer"}}}`,
	})
	s := l.compile(t, `{"properties":{"a":{"$ref":"http://example.com/inner"},"b":{"$ref":"http://example.com/doc.json"}}}`)
	assertJSONModes(t, s, []byte(`{"a":1}`), true)
	assertJSONModes(t, s, []byte(`{"a":"x"}`), false)
	if l.calls["http://example.com/inner"] != 1 {
		t.Fatalf("calls %v", l.calls)
	}
}

func TestRemoteReferenceErrors(t *testing.T) {
	docs := map[string]string{
		"http://example.com/bad.json":       `{"type":`,
		"http://example.com/unknown.json":   `{"unknown":true}`,
		"http://example.com/cycle-a.json":   `{"$ref":"cycle-b.json"}`,
		"http://example.com/cycle-b.json":   `{"allOf":[{"$ref":"cycle-a.json"}]}`,
		"http://example.com/dup.json":       `{"$defs":{"a":{"$id":"http://example.com/root.json"}}}`,
		"http://example.com/no-anchor.json": `{}`,
	}
	for _, tc := range []struct{ schema, want string }{
		{`{"$ref":"http://example.com/missing.json"}`, `schema /$ref: load "http://example.com/missing.json": missing test document`},
		{`{"$ref":"http://example.com/bad.json"}`, `schema http://example.com/bad.json#: invalid JSON`},
		{`{"$ref":"http://example.com/unknown.json"}`, `schema http://example.com/unknown.json#/unknown: unsupported keyword`},
		{`{"$ref":"http://example.com/cycle-a.json"}`, `cycle of schemas that apply to the same value`},
		{`{"$id":"http://example.com/root.json","$ref":"dup.json"}`, `schema http://example.com/dup.json#/$defs/a/$id: duplicate resource "http://example.com/root.json"`},
		{`{"$ref":"http://example.com/no-anchor.json#a"}`, `schema /$ref: anchor in "http://example.com/no-anchor.json#a" not found`},
		{`{"$ref":"http://example.com/no-anchor.json#/$defs/a"}`, `schema /$ref: target "http://example.com/no-anchor.json#/$defs/a" is not a supported schema location`},
	} {
		l := newTestLoader(docs)
		_, err := CompileOptions{Loader: l.load}.Compile([]byte(tc.schema))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v; want %q", tc.schema, err, tc.want)
		}
	}
	l := newTestLoader(nil)
	if _, err := (CompileOptions{Loader: l.load}).Compile([]byte(`{"$ref":"http://example.com/missing.json"}`)); !errors.Is(err, errTestMissing) {
		t.Errorf("Loader error is not wrapped: %v", err)
	}
	want := `schema /$ref: remote reference "a.json" needs CompileOptions.Loader`
	if _, err := Compile([]byte(`{"$ref":"a.json"}`)); err == nil || err.Error() != want {
		t.Errorf("nil Loader: error %v; want %q", err, want)
	}
}

func TestRemoteReferenceAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector changes allocation counts")
	}
	local := mustCompile(t, `{"$defs":{"n":{"type":"integer","minimum":1}},"type":"array","items":{"$ref":"#/$defs/n"}}`)
	l := newTestLoader(map[string]string{"http://example.com/n.json": `{"type":"integer","minimum":1}`})
	remote := l.compile(t, `{"type":"array","items":{"$ref":"http://example.com/n.json"}}`)
	body := []byte(`[1,2,3,4]`)
	want := testing.AllocsPerRun(100, func() { local.IsValid(body) })
	if got := testing.AllocsPerRun(100, func() { remote.IsValid(body) }); got != want {
		t.Fatalf("%v allocations; want %v", got, want)
	}
}
