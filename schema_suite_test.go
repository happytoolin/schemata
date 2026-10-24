package velo

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateSuite = flag.Bool("update-suite", false, "rewrite the recorded JSON Schema Test Suite results")

const (
	suiteDir      = "testdata/json-schema-suite"
	suiteRejected = suiteDir + "/unsupported.json"
	suiteDoc      = "docs/json-schema.md"
	suiteHeader   = "| File | Tests | Passed | Rejected |"
)

type suiteGroup struct {
	Description string
	Schema      jsontext.Value
	Tests       []struct {
		Description string
		Data        jsontext.Value
		Valid       bool
	}
}

type suiteCount struct{ tests, passed, rejected int }

// TestJSONSchemaSuite runs every required draft 2020-12 file of the official
// suite. Each test passes, or its group fails compilation with the error that
// unsupported.json records. A compiled schema with a wrong result fails. Run
// with -update-suite to rewrite unsupported.json and the table in the docs.
func TestJSONSchemaSuite(t *testing.T) {
	files, err := filepath.Glob(suiteDir + "/*.json")
	if err != nil {
		t.Fatal(err)
	}
	rejected := map[string]string{}
	var counts []suiteCount
	var names []string
	for _, file := range files {
		if file == suiteRejected {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var groups []suiteGroup
		if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		c := suiteCount{}
		for _, group := range groups {
			name := filepath.Base(file) + "/" + group.Description
			c.tests += len(group.Tests)
			s, err := Compile(group.Schema)
			if err != nil {
				rejected[name] = err.Error()
				c.rejected += len(group.Tests)
				continue
			}
			for _, test := range group.Tests {
				if t.Run(name+"/"+test.Description, func(t *testing.T) {
					issues := assertJSONModes(t, s, test.Data, test.Valid)
					if referenceCovers(s) {
						r := jsonResult{}
						evaluateReference(s, test.Data, &r)
						if !slices.Equal(issues, r.issues) {
							t.Fatalf("reference issues %v; streaming %v", r.issues, issues)
						}
					}
				}) {
					c.passed++
				}
			}
		}
		counts = append(counts, c)
		names = append(names, filepath.Base(file))
	}
	table := suiteTable(names, counts)
	if *updateSuite {
		writeSuiteResults(t, rejected, table)
		return
	}
	raw, err := os.ReadFile(suiteRejected)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for _, name := range slices.Sorted(maps.Keys(rejected)) {
		if want[name] != rejected[name] {
			t.Errorf("%s: compile error %q; recorded %q", name, rejected[name], want[name])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if _, ok := rejected[name]; !ok {
			t.Errorf("%s: compiles, but unsupported.json records %q", name, want[name])
		}
	}
	doc, err := os.ReadFile(suiteDoc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(doc, []byte(table)) {
		t.Errorf("%s has stale suite counts; run go test -run TestJSONSchemaSuite -update-suite. Current table:\n%s", suiteDoc, table)
	}
}

// TestJSONSchemaRegexSuite runs the optional regex files of the suite. Every
// group compiles, and every test passes.
func TestJSONSchemaRegexSuite(t *testing.T) {
	for _, file := range []string{"ecmascript-regex.json", "non-bmp-regex.json"} {
		raw, err := os.ReadFile(suiteDir + "/optional/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var groups []suiteGroup
		if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		for _, group := range groups {
			s, err := Compile(group.Schema)
			if err != nil {
				t.Errorf("%s/%s: %v", file, group.Description, err)
				continue
			}
			for _, test := range group.Tests {
				t.Run(file+"/"+group.Description+"/"+test.Description, func(t *testing.T) {
					assertJSONModes(t, s, test.Data, test.Valid)
				})
			}
		}
	}
}

func suiteTable(names []string, counts []suiteCount) string {
	var b strings.Builder
	b.WriteString(suiteHeader + "\n|---|---:|---:|---:|\n")
	var total suiteCount
	for i, c := range counts {
		fmt.Fprintf(&b, "| `%s` | %d | %d | %d |\n", names[i], c.tests, c.passed, c.rejected)
		total.tests += c.tests
		total.passed += c.passed
		total.rejected += c.rejected
	}
	fmt.Fprintf(&b, "| **Total** | %d | %d | %d |\n", total.tests, total.passed, total.rejected)
	return b.String()
}

func writeSuiteResults(t *testing.T, rejected map[string]string, table string) {
	raw, err := json.Marshal(rejected, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(suiteRejected, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(suiteDoc)
	if err != nil {
		t.Fatal(err)
	}
	start := bytes.Index(doc, []byte(suiteHeader))
	if start < 0 {
		t.Fatalf("%s has no line %q", suiteDoc, suiteHeader)
	}
	end := bytes.Index(doc[start:], []byte("\n\n"))
	if end < 0 {
		end = len(doc) - start
	} else {
		end++
	}
	doc = slices.Concat(doc[:start], []byte(table), doc[start+end:])
	if err := os.WriteFile(suiteDoc, doc, 0o644); err != nil {
		t.Fatal(err)
	}
}

// referenceCovers reports whether the test-only tree reference implements every
// keyword that s uses.
func referenceCovers(s *Schema) bool {
	seen := map[*schemaNode]bool{}
	var covers func(n *schemaNode) bool
	covers = func(n *schemaNode) bool {
		if n == nil || seen[n] {
			return true
		}
		seen[n] = true
		if n.containers || n.unevalObj != nil || n.unevalArr != nil || len(n.inPlace(nil)) > 0 && !n.refOnly && n.ref == nil {
			return false
		}
		for _, p := range n.properties {
			if !covers(p.node) {
				return false
			}
		}
		for _, p := range n.patterns {
			if !covers(p.node) {
				return false
			}
		}
		for _, item := range n.prefix {
			if !covers(item) {
				return false
			}
		}
		return covers(n.ref) && covers(n.items) && covers(n.names) && covers(n.contains) && covers(n.additional)
	}
	return covers(s.root)
}
