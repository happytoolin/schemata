package compare

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/schemata"
	tekuri "github.com/santhosh-tekuri/jsonschema/v6"
)

// suiteDocuments holds the remote documents of the official suite by URI. Both
// libraries load them from memory.
type suiteDocuments map[string][]byte

func readSuiteDocuments(tb testing.TB) suiteDocuments {
	tb.Helper()
	const dir = "../../testdata/json-schema-suite/remotes"
	docs := suiteDocuments{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		docs["http://localhost:1234/"+filepath.ToSlash(name)] = raw
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	return docs
}

// raw returns the document at uri. It is the Schemata Loader.
func (d suiteDocuments) raw(uri string) ([]byte, error) {
	if raw, ok := d[uri]; ok {
		return raw, nil
	}
	return nil, fmt.Errorf("no document at %s", uri)
}

// Load implements tekuri.URLLoader.
func (d suiteDocuments) Load(uri string) (any, error) {
	raw, err := d.raw(uri)
	if err != nil {
		return nil, err
	}
	return decode(raw)
}

// suiteDraft is one draft of the fuzz target: the directory of its suite
// files, its dialect for Schemata, the same draft in Tekuri, and its year or
// number.
type suiteDraft struct {
	dir     string
	dialect string
	tekuri  *tekuri.Draft
	version int
}

// suiteDrafts has the drafts of the fuzz target. A schema without $schema
// uses the draft that the fuzz input selects.
var suiteDrafts = []suiteDraft{
	{"../../testdata/json-schema-suite", "https://json-schema.org/draft/2020-12/schema", tekuri.Draft2020, 2020},
	{"../../testdata/json-schema-suite/draft2019-09", "https://json-schema.org/draft/2019-09/schema", tekuri.Draft2019, 2019},
	{"../../testdata/json-schema-suite/draft7", "http://json-schema.org/draft-07/schema", tekuri.Draft7, 7},
	{"../../testdata/json-schema-suite/draft6", "http://json-schema.org/draft-06/schema", tekuri.Draft6, 6},
	{"../../testdata/json-schema-suite/draft4", "http://json-schema.org/draft-04/schema", tekuri.Draft4, 4},
}

// schemataOptions are the Schemata compile options of the fuzz target for draft.
// IgnoreUnknown ignores unknown keywords as Tekuri does.
func schemataOptions(docs suiteDocuments, draft suiteDraft) schemata.CompileOptions {
	return schemata.CompileOptions{IgnoreUnknown: true, Loader: docs.raw, DefaultDialect: draft.dialect}
}

// suiteSeed is one fuzz seed: a draft index, a schema, and an instance.
type suiteSeed struct {
	draft          uint8
	schema, values []byte
}

// suiteSeeds returns the schema and instance of each official suite test whose
// schema Schemata compiles, from the required and optional files of each draft.
func suiteSeeds(tb testing.TB, docs suiteDocuments) []suiteSeed {
	tb.Helper()
	var seeds []suiteSeed
	for i, draft := range suiteDrafts {
		files, err := filepath.Glob(draft.dir + "/*.json")
		if err != nil {
			tb.Fatal(err)
		}
		optional, err := filepath.Glob(draft.dir + "/optional/*.json")
		if err != nil {
			tb.Fatal(err)
		}
		seeds = append(seeds, draftSeeds(tb, docs, uint8(i), append(files, optional...))...)
	}
	return seeds
}

func draftSeeds(tb testing.TB, docs suiteDocuments, draft uint8, files []string) []suiteSeed {
	var seeds []suiteSeed
	for _, file := range files {
		if strings.HasSuffix(file, "unsupported.json") {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			tb.Fatal(err)
		}
		var groups []struct {
			Schema jsontext.Value `json:"schema"`
			Tests  []struct {
				Data jsontext.Value `json:"data"`
			} `json:"tests"`
		}
		if err := json.Unmarshal(raw, &groups); err != nil {
			tb.Fatal(err)
		}
		for _, group := range groups {
			if _, err := schemataOptions(docs, suiteDrafts[draft]).Compile(group.Schema); err != nil {
				continue
			}
			for _, test := range group.Tests {
				seeds = append(seeds, suiteSeed{draft, group.Schema, test.Data})
			}
		}
	}
	return seeds
}

// errUnsharedPattern marks a pattern outside the subset where Go and ECMA-262
// syntax have the same meaning. The fuzz target skips schemas with one.
var errUnsharedPattern = errors.New("pattern outside the shared subset")

var leadingZero = regexp.MustCompile(`[{,]0[0-9]`)

// sharedRegexp compiles a pattern with Go regexp only when it uses ASCII
// literals, groups, alternation, quantifiers, anchors, character classes, and
// \d, \D, \w, or \W. These have the same meaning in ECMA-262 with the u flag.
func sharedRegexp(pattern string) (tekuri.Regexp, error) {
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case c == '\\' && i+1 < len(pattern) && strings.IndexByte("dDwW", pattern[i+1]) >= 0:
			i++
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte(" _-,^$|()*+?{}[]", c) >= 0:
		default:
			return nil, errUnsharedPattern
		}
	}
	// An empty class is valid only in ECMA-262. Go reads a count with a
	// leading zero, such as {01}, as literal text.
	if strings.Contains(pattern, "[]") || strings.Contains(pattern, "[^]") || leadingZero.MatchString(pattern) {
		return nil, errUnsharedPattern
	}
	return regexp.Compile(pattern)
}

// schemataBase is the base URI that Schemata gives a root schema without $id.
const schemataBase = "https://schemata.invalid/schema.json"

func compileTekuri(schema any, docs suiteDocuments, draft *tekuri.Draft) (*tekuri.Schema, error) {
	c := tekuri.NewCompiler()
	c.DefaultDraft(draft)
	c.UseRegexpEngine(sharedRegexp)
	c.UseLoader(docs)
	if err := c.AddResource(schemataBase, schema); err != nil {
		return nil, err
	}
	return c.Compile(schemataBase)
}

// tekuriAssertsFormat reports whether Tekuri can assert a format in the
// schema, where Schemata does not. Before 2019-09, Tekuri always asserts formats.
// Old is true when the schema has an earlier draft. The meta-schemas of the
// earlier drafts have formats too.
func tekuriAssertsFormat(value any, old bool) bool {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if old && key == "format" || tekuriAssertsFormat(child, old) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, func(child any) bool { return tekuriAssertsFormat(child, old) })
	case string:
		return strings.Contains(v, "json-schema.org/draft-0")
	}
	return false
}

// hasString reports whether a decoded JSON value has the string s.
func hasString(value any, s string) bool {
	switch v := value.(type) {
	case map[string]any:
		for _, child := range v {
			if hasString(child, s) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, func(child any) bool { return hasString(child, s) })
	case string:
		return v == s
	}
	return false
}

// hasKey reports whether value has an object member named key at any depth.
func hasKey(value any, key string) bool {
	switch v := value.(type) {
	case map[string]any:
		for name, child := range v {
			if name == key || hasKey(child, key) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, func(child any) bool { return hasKey(child, key) })
	}
	return false
}

// FuzzKeywordsWithTekuri changes both the schema and the instance. Each schema
// that Schemata compiles must also compile with Tekuri, and both libraries must give
// the same acceptance. The seeds are the official suite tests of each draft.
// Draft selects the dialect of a schema without $schema. Both libraries load
// the remote documents of the suite from the same memory.
func FuzzKeywordsWithTekuri(f *testing.F) {
	docs := readSuiteDocuments(f)
	for _, seed := range suiteSeeds(f, docs) {
		f.Add(seed.draft, seed.schema, seed.values)
	}
	f.Fuzz(func(t *testing.T, index uint8, schema, body []byte) {
		if len(schema)+len(body) > 4096 {
			t.Skip()
		}
		draft := suiteDrafts[int(index)%len(suiteDrafts)]
		v, err := schemataOptions(docs, draft).Compile(schema)
		if err != nil {
			return
		}
		reference := tekuriReference(t, docs, draft, schema)
		instance, err := decode(body)
		want := v.IsValid(body)
		if err != nil {
			if want {
				t.Fatalf("Schemata accepted malformed JSON %q", body)
			}
			return
		}
		if !boundedNumbers(instance) {
			t.Skip()
		}
		if got := reference.Validate(instance) == nil; got != want {
			t.Fatalf("schema %s, instance %s: Tekuri valid=%v; Schemata valid=%v", schema, body, got, want)
		}
	})
}

// tekuriReference compiles with Tekuri a schema that Schemata compiles. It skips a
// schema where the two libraries differ for a known reason.
func tekuriReference(t *testing.T, docs suiteDocuments, draft suiteDraft, schema []byte) *tekuri.Schema {
	t.Helper()
	// A meta-schema can list the format-assertion vocabulary with false.
	// Schemata then asserts formats, as the specification says for a known
	// vocabulary. Tekuri ignores the vocabulary.
	if bytes.Contains(schema, []byte("format-assertion")) {
		t.Skip()
	}
	value, err := decode(schema)
	if err != nil {
		t.Fatalf("Schemata compiled malformed schema JSON %q", schema)
	}
	// Draft 4 defines an integer without a fraction or exponent part.
	// Tekuri accepts 1.0 as an integer, and skips that suite file.
	if !boundedNumbers(value) || tekuriAssertsFormat(value, draft.version < 2019) || draft.version < 6 && hasString(value, "integer") {
		t.Skip()
	}
	// Tekuri follows $recursiveRef from 2019-09 on, also in 2020-12, where no
	// vocabulary defines it. Schemata ignores it there, as the specification says
	// for unknown keywords.
	if draft.version == 2020 && hasKey(value, "$recursiveRef") {
		t.Skip()
	}
	reference, err := compileTekuri(value, docs, draft.tekuri)
	// Tekuri also checks each pattern against the meta-schema "regex"
	// format, and that error does not wrap the engine error.
	if err != nil && strings.Contains(err.Error(), errUnsharedPattern.Error()) {
		t.Skip()
	}
	if err != nil {
		t.Fatalf("Schemata compiled schema %s; Tekuri rejects it: %v", schema, err)
	}
	return reference
}
