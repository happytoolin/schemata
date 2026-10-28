package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"flag"
	"fmt"
	"io/fs"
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
	suiteDoc      = "../docs/json-schema.md"
	suiteDraftDoc = "../docs/json-schema-drafts.md"
)

// suiteRun is one set of suite files with its recorded compile errors and its
// results table in the docs.
type suiteRun struct {
	files    string // Glob.
	rejected string // Path of the recorded compile errors.
	doc      string // Path of the page with the results table.
	header   string // First line of the results table.
	compile  func([]byte) (*Schema, error)
}

var (
	requiredSuite = suiteRun{suiteDir + "/*.json", suiteDir + "/unsupported.json", suiteDoc, "| File | Tests | Passed | Rejected |", CompileOptions{Loader: suiteLoader}.Compile}
	optionalSuite = suiteRun{suiteDir + "/optional/*.json", suiteDir + "/optional/unsupported.json", suiteDoc, "| Optional file | Tests | Passed | Rejected |", CompileOptions{AssertContent: true, IgnoreUnknown: true, Loader: suiteLoader}.Compile}
	formatSuite   = suiteRun{suiteDir + "/optional/format/*.json", suiteDir + "/optional/format-unsupported.json", suiteDoc, "| Format file | Tests | Passed | Rejected |", CompileOptions{AssertFormat: true, IgnoreUnknown: true, Loader: suiteLoader}.Compile}
)

// suiteDrafts has the directory of the suite files of each earlier draft, and
// its dialect.
var suiteDrafts = []struct{ name, dialect string }{
	{"draft2019-09", "https://json-schema.org/draft/2019-09/schema"},
	{"draft7", "http://json-schema.org/draft-07/schema"},
	{"draft6", "http://json-schema.org/draft-06/schema"},
	{"draft4", "http://json-schema.org/draft-04/schema"},
	{"draft3", "http://json-schema.org/draft-03/schema"},
}

// draftSuites returns the required, optional, and format runs of the suite
// files in dir. Each run gives the dialect as CompileOptions.DefaultDialect,
// as the suite expects for drafts that define no default.
func draftSuites(name, dialect string) []suiteRun {
	dir := suiteDir + "/" + name
	return []suiteRun{
		{dir + "/*.json", dir + "/unsupported.json", suiteDraftDoc, "| " + name + " file | Tests | Passed | Rejected |", CompileOptions{DefaultDialect: dialect, Loader: suiteLoader}.Compile},
		{dir + "/optional/*.json", dir + "/optional/unsupported.json", suiteDraftDoc, "| " + name + " optional file | Tests | Passed | Rejected |", CompileOptions{DefaultDialect: dialect, AssertContent: true, IgnoreUnknown: true, Loader: suiteLoader}.Compile},
		{dir + "/optional/format/*.json", dir + "/optional/format-unsupported.json", suiteDraftDoc, "| " + name + " format file | Tests | Passed | Rejected |", CompileOptions{DefaultDialect: dialect, AssertFormat: true, IgnoreUnknown: true, Loader: suiteLoader}.Compile},
	}
}

// v1Suites returns the required, optional, and format runs of the v1 files,
// with CompileOptions.PreviewV1. v1 asserts format, so its format files are
// required files, in the format directory. Velo leaves out
// optional/format-annotation.json, which expects format as an annotation.
func v1Suites() []suiteRun {
	dir := suiteDir + "/v1"
	required := CompileOptions{DefaultDialect: draftV1.uri, PreviewV1: true, Loader: suiteLoader}
	// v1 refuses unknown keywords, so the optional run has no IgnoreUnknown.
	optional := required
	optional.AssertContent = true
	return []suiteRun{
		{dir + "/*.json", dir + "/unsupported.json", suiteDraftDoc, "| v1 file | Tests | Passed | Rejected |", required.Compile},
		{dir + "/optional/*.json", dir + "/optional/unsupported.json", suiteDraftDoc, "| v1 optional file | Tests | Passed | Rejected |", optional.Compile},
		{dir + "/format/*.json", dir + "/format-unsupported.json", suiteDraftDoc, "| v1 format file | Tests | Passed | Rejected |", required.Compile},
	}
}

// suiteLoader reads the remote documents of the suite from the remotes
// directory. The suite serves them at http://localhost:1234/.
func suiteLoader(uri string) ([]byte, error) {
	name, ok := strings.CutPrefix(uri, "http://localhost:1234/")
	if !ok || !fs.ValidPath(name) {
		return nil, fmt.Errorf("no suite document at %s", uri)
	}
	return os.ReadFile(filepath.Join(suiteDir, "remotes", filepath.FromSlash(name)))
}

type suiteGroup struct {
	Description string
	Schema      jsontext.Value
	Tests       []struct {
		Description string
		Data        jsontext.Value
		Valid       bool
	}
}

// readSuiteGroups reads the test groups of a suite file. The file has
// lowercase member names, so they match the fields without regard to case.
func readSuiteGroups(t testing.TB, file string) []suiteGroup {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var groups []suiteGroup
	if err := json.Unmarshal(raw, &groups, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	return groups
}

type suiteCount struct{ tests, passed, rejected int }

// TestJSONSchemaSuite runs every required draft 2020-12 file of the official
// suite. Each test passes, or its group fails compilation with the error that
// unsupported.json records. A compiled schema with a wrong result fails. Run
// with -update-suite to rewrite unsupported.json and the table in the docs.
func TestJSONSchemaSuite(t *testing.T) { requiredSuite.run(t) }

// TestJSONSchemaOptionalSuite runs the other optional files of the suite with
// CompileOptions.AssertContent and IgnoreUnknown, as TestJSONSchemaSuite runs
// the required files.
func TestJSONSchemaOptionalSuite(t *testing.T) { optionalSuite.run(t) }

// TestJSONSchemaFormatSuite runs the optional format files of the suite with
// CompileOptions.AssertFormat and IgnoreUnknown, as TestJSONSchemaSuite runs
// the required files.
func TestJSONSchemaFormatSuite(t *testing.T) { formatSuite.run(t) }

// TestJSONSchemaDraftSuites runs the required, optional, and format files of
// each earlier draft, as the 2020-12 tests run them.
func TestJSONSchemaDraftSuites(t *testing.T) {
	for _, draft := range suiteDrafts {
		for _, run := range draftSuites(draft.name, draft.dialect) {
			t.Run(strings.TrimPrefix(run.files, suiteDir+"/"), run.run)
		}
	}
}

// TestJSONSchemaV1Suite runs the v1 files in the same way.
func TestJSONSchemaV1Suite(t *testing.T) {
	for _, run := range v1Suites() {
		t.Run(strings.TrimPrefix(run.files, suiteDir+"/"), run.run)
	}
}

func (run suiteRun) run(t *testing.T) {
	files, err := filepath.Glob(run.files)
	if err != nil {
		t.Fatal(err)
	}
	rejected := map[string]string{}
	var counts []suiteCount
	var names []string
	for _, file := range files {
		// The recorded compile errors are Velo files.
		if strings.HasSuffix(file, "unsupported.json") {
			continue
		}
		counts = append(counts, run.runFile(t, file, rejected))
		names = append(names, filepath.Base(file))
	}
	table := suiteTable(run.header, names, counts)
	if *updateSuite {
		run.write(t, rejected, table)
		return
	}
	raw, err := os.ReadFile(run.rejected)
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
			t.Errorf("%s: compiles, but %s records %q", name, run.rejected, want[name])
		}
	}
	doc, err := os.ReadFile(run.doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(doc, []byte(table)) {
		t.Errorf("%s has stale suite counts; run go test -run 'TestJSONSchema.*Suite' -update-suite. Current table:\n%s", run.doc, table)
	}
}

// runFile runs each test of the suite file as a subtest, and returns the
// counts of the file. It adds the compile error of each rejected group to
// rejected.
func (run suiteRun) runFile(t *testing.T, file string, rejected map[string]string) suiteCount {
	c := suiteCount{}
	for _, group := range readSuiteGroups(t, file) {
		name := filepath.Base(file) + "/" + group.Description
		c.tests += len(group.Tests)
		s, err := run.compile(group.Schema)
		if err != nil {
			rejected[name] = err.Error()
			c.rejected += len(group.Tests)
			continue
		}
		for _, test := range group.Tests {
			if t.Run(name+"/"+test.Description, func(t *testing.T) {
				issues := assertJSONModes(t, s, test.Data, test.Valid)
				if referenceCovers(s) {
					assertReference(t, s, test.Data, issues)
				}
			}) {
				c.passed++
			}
		}
	}
	return c
}

// TestJSONSchemaRegexSuite runs the optional regex files of the suite. Every
// group compiles, and every test passes.
func TestJSONSchemaRegexSuite(t *testing.T) {
	for _, file := range []string{"ecmascript-regex.json", "non-bmp-regex.json"} {
		for _, group := range readSuiteGroups(t, suiteDir+"/optional/"+file) {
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

func suiteTable(header string, names []string, counts []suiteCount) string {
	var b strings.Builder
	b.WriteString(header + "\n|---|---:|---:|---:|\n")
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

func (run suiteRun) write(t *testing.T, rejected map[string]string, table string) {
	raw, err := json.Marshal(rejected, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(run.rejected, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(run.doc)
	if err != nil {
		t.Fatal(err)
	}
	start := bytes.Index(doc, []byte(run.header))
	if start < 0 {
		t.Fatalf("%s has no line %q", run.doc, run.header)
	}
	end := bytes.Index(doc[start:], []byte("\n\n"))
	if end < 0 {
		end = len(doc) - start
	} else {
		end++
	}
	doc = slices.Concat(doc[:start], []byte(table), doc[start+end:])
	if err := os.WriteFile(run.doc, doc, 0o644); err != nil {
		t.Fatal(err)
	}
}

// referenceCovers reports whether the test-only tree reference implements every
// keyword that s uses. The reference runs only RE2 patterns, which have no
// step limit.
func referenceCovers(s *Schema) bool {
	return referenceCoversNode(s.root, map[*schemaNode]bool{})
}

// referenceCoversNode reports whether the reference implements every keyword
// of n and of the schemas below it. Seen holds the schemas that an earlier
// call checks.
func referenceCoversNode(n *schemaNode, seen map[*schemaNode]bool) bool {
	if n == nil || seen[n] {
		return true
	}
	seen[n] = true
	if referenceLacks(n) {
		return false
	}
	for _, p := range n.properties {
		if !referenceCoversNode(p.node, seen) {
			return false
		}
	}
	for _, p := range n.patterns {
		if p.re.Backtracking() || !referenceCoversNode(p.node, seen) {
			return false
		}
	}
	for _, item := range n.prefix {
		if !referenceCoversNode(item, seen) {
			return false
		}
	}
	return referenceCoversNode(n.ref, seen) && referenceCoversNode(n.items, seen) && referenceCoversNode(n.names, seen) &&
		referenceCoversNode(n.contains, seen) && referenceCoversNode(n.additional, seen)
}

// referenceLacks reports whether n itself has a keyword that the reference
// does not implement.
func referenceLacks(n *schemaNode) bool {
	return n.containers || n.format != nil || (n.base64 || n.jsonContent) && !n.apart || n.pattern != nil && n.pattern.Backtracking() ||
		n.unevalObj != nil || n.unevalArr != nil || n.typeSchemas != nil || n.disallow != nil || len(n.inPlace(nil)) > 0 && !n.refOnly && n.ref == nil
}
