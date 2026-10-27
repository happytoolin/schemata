package jsonschema

import (
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

func TestSchemaIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		schema, body string
		want         []velo.Issue
	}{
		// A JSON Pointer fragment is relative to the resource of its URI.
		{`{"$id":"http://example.com/root.json","$defs":{"A":{"$id":"nested.json","$defs":{"B":{"type":"integer"}},"$ref":"#/$defs/B"}},"$ref":"nested.json"}`, `1`, nil},
		{`{"$id":"http://example.com/root.json","$defs":{"A":{"$id":"nested.json","$defs":{"B":{"type":"integer"}},"$ref":"#/$defs/B"}},"$ref":"nested.json"}`, `"x"`, []velo.Issue{{Rule: "type"}}},
		{`{"$ref":"#foo","$defs":{"A":{"$anchor":"foo","type":"string"}}}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"$id":"http://e.com/r","$ref":"other#bar","$defs":{"o":{"$id":"other","$defs":{"b":{"$anchor":"bar","minimum":2}}}}}`, `1`, []velo.Issue{{Rule: "minimum"}}},
		{`{"$id":"urn:uuid:deadbeef-1234-0000-0000-4321feebdaed","properties":{"a":{"$ref":"urn:uuid:deadbeef-1234-0000-0000-4321feebdaed#/$defs/x"}},"$defs":{"x":{"type":"null"}}}`, `{"a":1}`, []velo.Issue{{Path: "/a", Rule: "type"}}},
		// $id applies to the $ref of the same schema.
		{`{"$defs":{"x":{"$id":"http://e.com/x","$ref":"#/$defs/y","$defs":{"y":{"type":"string"}}},"y":{"type":"integer"}},"$ref":"#/$defs/x"}`, `"s"`, nil},
		{`{"$defs":{"x":{"$id":"http://e.com/x","$ref":"#/$defs/y","$defs":{"y":{"type":"string"}}},"y":{"type":"integer"}},"$ref":"#/$defs/x"}`, `1`, []velo.Issue{{Rule: "type"}}},
		{`{"$id":"http://e.com/tree","properties":{"nodes":{"items":{"$ref":"node"}}},"$defs":{"node":{"$id":"node","properties":{"subtree":{"$ref":"tree"},"value":{"type":"number"}}}}}`, `{"nodes":[{"value":1,"subtree":{"nodes":[{"value":"x"}]}}]}`, []velo.Issue{{Path: "/nodes/0/subtree/nodes/0/value", Rule: "type"}}},
		{`{"$id":"http://e.com/root#","$ref":"http://e.com/root#/$defs/a","$defs":{"a":{"type":"null"}}}`, `null`, nil},
	} {
		s := mustCompile(t, tc.schema)
		got := assertJSONModes(t, s, []byte(tc.body), tc.want == nil)
		if !slices.Equal(got, tc.want) {
			t.Errorf("schema %s body %s: got %v; want %v", tc.schema, tc.body, got, tc.want)
		}
	}
	for _, tc := range []struct{ schema, err string }{
		{`{"$ref":"http://example.com/other.json"}`, `remote reference "http://example.com/other.json" needs CompileOptions.Loader`},
		{`{"$ref":"other.json"}`, `remote reference "other.json" needs CompileOptions.Loader`},
		{`{"$ref":"#missing"}`, `anchor in "#missing" not found`},
		{`{"$ref":"%zz"}`, `expected a URI reference`},
		{`{"$ref":"#/a b"}`, `expected a URI reference`},
		{`{"$ref":"1:x"}`, `expected a URI reference`},
		{`{"$ref":"http://h:8x/"}`, `expected a URI reference`},
		{`{"$id":"//::"}`, `expected a URI reference`},
		{`{"$id":"http://[::1/"}`, `expected a URI reference`},
		{`{"$defs":{"a":true},"$ref":"#/$defs/a~2"}`, `invalid JSON Pointer`},
		{`{"$id":1}`, `/$id: expected a string`},
		{`{"$id":"http://e.com/a#frag"}`, `/$id: expected no fragment`},
		{`{"$anchor":"1a"}`, `/$anchor: expected a name`},
		{`{"$anchor":"a b"}`, `/$anchor: expected a name`},
		{`{"$defs":{"a":{"$anchor":"x"},"b":{"$anchor":"x"}}}`, `/$defs/b/$anchor: duplicate anchor`},
		{`{"$defs":{"a":{"$id":"http://e.com/a"},"b":{"$id":"http://e.com/a"}}}`, `/$defs/b/$id: duplicate resource`},
		{`{"$id":"urn:example:a","$defs":{"b":{"$id":"rel.json"}}}`, `/$defs/b/$id: cannot resolve`},
	} {
		if _, err := Compile([]byte(tc.schema)); err == nil || !strings.Contains(err.Error(), tc.err) {
			t.Errorf("schema %s: error %v; want %q", tc.schema, err, tc.err)
		}
	}
	// From 2019-09, the meta-schema allows no fragment in $id, as the pattern
	// ^[^#]*#?$ says. Before, $id can be only a fragment, which names an anchor.
	for _, tc := range []struct{ schema, err string }{
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","$id":"#foo"}`, "schema /$id: expected no fragment"},
		{`{"$schema":"https://json-schema.org/draft/2019-09/schema","$id":"http://e.com/a#frag"}`, "schema /$id: expected no fragment"},
		{`{"$schema":"http://json-schema.org/draft-07/schema#","$id":"http://e.com/a#frag"}`, "schema /$id: expected no fragment, or only a fragment"},
	} {
		if _, err := Compile([]byte(tc.schema)); err == nil || err.Error() != tc.err {
			t.Errorf("schema %s: error %v; want %s", tc.schema, err, tc.err)
		}
	}
}
