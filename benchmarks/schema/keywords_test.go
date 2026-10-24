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
	"strings"
	"testing"

	"github.com/happytoolin/velo"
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

// load is the Velo Loader.
func (d suiteDocuments) load(uri string) ([]byte, error) {
	if raw, ok := d[uri]; ok {
		return raw, nil
	}
	return nil, fmt.Errorf("no document at %s", uri)
}

// Load implements tekuri.URLLoader.
func (d suiteDocuments) Load(uri string) (any, error) {
	raw, err := d.load(uri)
	if err != nil {
		return nil, err
	}
	return decode(raw)
}

// veloOptions are the Velo compile options of the fuzz target. IgnoreUnknown
// ignores unknown keywords as Tekuri does.
func veloOptions(docs suiteDocuments) velo.CompileOptions {
	return velo.CompileOptions{IgnoreUnknown: true, Loader: docs.load}
}

// suiteSeeds returns the schema and instance of each official suite test whose
// schema Velo compiles, from the required and optional files.
func suiteSeeds(tb testing.TB, docs suiteDocuments) [][2][]byte {
	tb.Helper()
	files, err := filepath.Glob("../../testdata/json-schema-suite/*.json")
	if err != nil {
		tb.Fatal(err)
	}
	optional, err := filepath.Glob("../../testdata/json-schema-suite/optional/*.json")
	if err != nil {
		tb.Fatal(err)
	}
	var seeds [][2][]byte
	for _, file := range append(files, optional...) {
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
			if _, err := veloOptions(docs).Compile(group.Schema); err != nil {
				continue
			}
			for _, test := range group.Tests {
				seeds = append(seeds, [2][]byte{group.Schema, test.Data})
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

// veloBase is the base URI that Velo gives a root schema without $id.
const veloBase = "https://velo.invalid/schema.json"

func compileTekuri(schema any, docs suiteDocuments) (*tekuri.Schema, error) {
	c := tekuri.NewCompiler()
	c.DefaultDraft(tekuri.Draft2020)
	c.UseRegexpEngine(sharedRegexp)
	c.UseLoader(docs)
	if err := c.AddResource(veloBase, schema); err != nil {
		return nil, err
	}
	return c.Compile(veloBase)
}

// FuzzKeywordsWithTekuri changes both the schema and the instance. Each schema
// that Velo compiles must also compile with Tekuri, and both libraries must give
// the same acceptance. The seeds are the official suite tests. Both libraries
// load the remote documents of the suite from the same memory.
func FuzzKeywordsWithTekuri(f *testing.F) {
	docs := readSuiteDocuments(f)
	for _, seed := range suiteSeeds(f, docs) {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, schema, body []byte) {
		if len(schema)+len(body) > 4096 {
			t.Skip()
		}
		v, err := veloOptions(docs).Compile(schema)
		if err != nil {
			return
		}
		// A meta-schema can list the format-assertion vocabulary with false.
		// Velo then asserts formats, as the specification says for a known
		// vocabulary. Tekuri ignores the vocabulary.
		if bytes.Contains(schema, []byte("format-assertion")) {
			t.Skip()
		}
		value, err := decode(schema)
		if err != nil {
			t.Fatalf("Velo compiled malformed schema JSON %q", schema)
		}
		if !boundedNumbers(value) {
			t.Skip()
		}
		reference, err := compileTekuri(value, docs)
		// Tekuri also checks each pattern against the meta-schema "regex"
		// format, and that error does not wrap the engine error.
		if err != nil && strings.Contains(err.Error(), errUnsharedPattern.Error()) {
			t.Skip()
		}
		if err != nil {
			t.Fatalf("Velo compiled schema %s; Tekuri rejects it: %v", schema, err)
		}
		instance, err := decode(body)
		want := v.CheckJSON(body)
		if err != nil {
			if want {
				t.Fatalf("Velo accepted malformed JSON %q", body)
			}
			return
		}
		if !boundedNumbers(instance) {
			t.Skip()
		}
		if got := reference.Validate(instance) == nil; got != want {
			t.Fatalf("schema %s, instance %s: Tekuri valid=%v; Velo valid=%v", schema, body, got, want)
		}
	})
}
