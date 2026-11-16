package compare

import (
	"cmp"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"path"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/schemata"
)

// foreignGroup is one schema of a test group of another library, with the
// options that the group needs.
type foreignGroup struct {
	key     string // The archive file and the group description.
	options schemata.CompileOptions
	schema  jsontext.Value
	tests   []foreignTest
	// equal is a schema that the library says has the same meaning as schema.
	// Schemata must give both schemas the same result for each test value.
	equal jsontext.Value
}

// foreignTest is one test value. Valid is nil for a value without a label.
type foreignTest struct {
	data  jsontext.Value
	valid *bool
}

// Reasons for the groups in foreignDifferences.
const (
	reasonCycle        = "Schemata rejects a cycle of schemas that apply to the same value."
	reasonDialect      = "Schemata checks a whole document against one meta-schema, so an embedded resource cannot change the dialect."
	reasonRef          = "Schemata resolves each reference when it compiles, also a reference that validation does not reach."
	reasonContent      = "Content keywords do not change the instance result. Only draft 7 with AssertContent asserts them."
	reasonFormat       = "The format is not a JSON Schema format, and IgnoreUnknown makes Schemata ignore it."
	reasonEmail        = "Schemata follows the RFC 5321 Mailbox rule: a quoted string can have a quoted pair, such as \\b, but not a tab."
	reasonUniqueEnum   = "The draft 4 and draft 6 meta-schemas require unique enum values, and 2 equals 2.0."
	reasonItems        = "In 2020-12, items must be one schema. The specification does not define an array value."
	reasonRecursiveRef = "In 2019-09, the value of $recursiveRef must be \"#\"."
	reasonContains     = "In 2019-09, unevaluatedItems uses the results of items and additionalItems, not of contains."
	reasonRefTarget    = "The specification does not define a reference to the properties object, which is not a schema."
	reasonRefQuote     = "A quote is not a URI character, so the $ref value is not a URI reference."
	reasonLatestSchema = "http://json-schema.org/schema names no meta-schema that Schemata embeds, and the test gives no document for it."
	reasonEmbeddedID   = "Ajv also finds a schema by an $id inside another document that the test adds. Schemata loads a document only at its own URI."
)

// foreignDifferences lists the groups where Schemata does not give the result
// that the other library expects, with the reason. TestForeignSuites fails
// when a listed group gives the expected result, so the list stays current.
var foreignDifferences = map[string]string{
	"ajv/tests/issues/311_quotes_in_refs.json: quotes in refs (#311)":                                                                                                    reasonRefQuote,
	"ajv/tests/issues/33_json_schema_latest.json: use latest json schema as v4 (#33)":                                                                                    reasonLatestSchema,
	"ajv/tests/issues/62_resolution_scope_change.json: change resolution scope - change filename (#62)":                                                                  reasonEmbeddedID,
	"tekuri/draft2020-12/infinite-loop-detection.json: guard against infinite recursion":                                                                                 reasonCycle,
	"tekuri/draft2020-12/mixed-dialects.json: draft4":                                                                                                                    reasonDialect,
	"tekuri/draft2020-12/mixed-dialects.json: subschema without applicator":                                                                                              reasonDialect,
	"tekuri/draft2020-12/optional/contentSchema.json: validation of binary-encoded media type documents with schema":                                                     reasonContent,
	"tekuri/draft2020-12/optional/contentSchema.json: contentSchema without contentMediaType":                                                                            reasonContent,
	"tekuri/draft2020-12/optional/contentSchema.json: contentSchema without contentEncoding":                                                                             reasonContent,
	"tekuri/draft2020-12/optional/format/email.json: validation of duration strings":                                                                                     reasonEmail,
	"tekuri/draft4/mixed-dialects.json: draft2012":                                                                                                                       reasonDialect,
	"tekuri/draft7/if-then-else.json: skip then when if is false":                                                                                                        reasonRef,
	"tekuri/draft7/if-then-else.json: skip else when if is true":                                                                                                         reasonRef,
	"tekuri/draft7/optional/format/period.json: validation of period":                                                                                                    reasonFormat,
	"tekuri/draft7/optional/format/semver.json: validation of semver":                                                                                                    reasonFormat,
	"jsonschema-rs/algebra.json: draft4_union_keeps_integer_guard_branch":                                                                                                reasonUniqueEnum,
	"jsonschema-rs/array_tuple.json: raw: a 2020-12 array-form items tuple the metaschema never reaches keeps the document raw":                                          reasonItems,
	"jsonschema-rs/content.json: draft 7 models a known contentMediaType as a string facet":                                                                              reasonContent,
	"jsonschema-rs/content.json: draft 7 models a known contentEncoding as a string facet":                                                                               reasonContent,
	"jsonschema-rs/content.json: draft 6 models a known contentEncoding the same way draft 7 does":                                                                       reasonContent,
	"jsonschema-rs/content.json: contentEncoding and contentMediaType together in the same schema decode-then-check, which the leaf's independent facets cannot express": reasonContent,
	"jsonschema-rs/content.json: contentEncoding and contentMediaType from separate allOf branches check the raw string independently, not decode-then-check":            reasonContent,
	"jsonschema-rs/content.json: a known content encoding absorbs a constant string it admits":                                                                           reasonContent,
	"jsonschema-rs/content.json: a known content media type absorbs a constant string it admits":                                                                         reasonContent,
	"jsonschema-rs/dynamic_references.json: a $recursiveRef naming anything but `#` is not a recursive reference":                                                        reasonRecursiveRef,
	"jsonschema-rs/negation.json: ir: a floor of one beside a demand that some key break a rule says nothing, even where a reference keeps the allOf":                    reasonCycle,
	"jsonschema-rs/oneof.json: a pointer chain closing on itself admits every value inside a choice":                                                                     reasonCycle,
	"jsonschema-rs/oneof.json: a branch naming the document keeps the choice":                                                                                            reasonCycle,
	"jsonschema-rs/references.json: a direct reference to a map-valued root keyword resolves as a schema":                                                                reasonRefTarget,
	"jsonschema-rs/references.json: a recursive branch beside a terminating one leaves the schema satisfiable":                                                           reasonCycle,
	"jsonschema-rs/references.json: mutual recursion with a terminating arm leaves the schema satisfiable":                                                               reasonCycle,
	"jsonschema-rs/references.json: an ill-founded in-place cycle stays satisfiable":                                                                                     reasonCycle,
	"jsonschema-rs/references.json: a target reached both in place and through a property keeps its in-place edge":                                                       reasonCycle,
	"jsonschema-rs/references.json: a well-founded member stays provable when an ill-founded one shares its component":                                                   reasonCycle,
	"jsonschema-rs/references.json: a three-round emptiness cascade does not exceed its round bound":                                                                     reasonCycle,
	"jsonschema-rs/references.json: a cycle exposed by an earlier round's fold is proven in the next round":                                                              reasonCycle,
	"jsonschema-rs/references.json: a definition folded to false is substituted whichever branch order registers it":                                                     reasonCycle,
	"jsonschema-rs/references.json: a bare self-reference admits every value":                                                                                            reasonCycle,
	"jsonschema-rs/references.json: a self-reference wrapped in allOf admits every value":                                                                                reasonCycle,
	"jsonschema-rs/references.json: a definition pointing back at the root admits every value":                                                                           reasonCycle,
	"jsonschema-rs/references.json: two definitions pointing at each other admit every value":                                                                            reasonCycle,
	"jsonschema-rs/references.json: an allOf of references that all cycle admits every value":                                                                            reasonCycle,
	"jsonschema-rs/references.json: an anyOf of references that all cycle admits every value":                                                                            reasonCycle,
	"jsonschema-rs/references.json: a required key naming a self-referencing definition demands only the key":                                                            reasonCycle,
	"jsonschema-rs/references.json: not over a self-referencing definition admits nothing":                                                                               reasonCycle,
	"jsonschema-rs/references.json: not over two definitions pointing at each other admits nothing":                                                                      reasonCycle,
	"jsonschema-rs/references.json: not over a self-referencing definition beside other keywords admits nothing":                                                         reasonCycle,
	"jsonschema-rs/references.json: draft4: not over a self-referencing definition admits nothing":                                                                       reasonCycle,
	"jsonschema-rs/references.json: a dynamic reference closing on its own anchor admits every value":                                                                    reasonCycle,
	"jsonschema-rs/references.json: a cycle closed across two resources admits every value":                                                                              reasonCycle,
	"jsonschema-rs/references.json: a cycle sharing an allOf with a well-founded reference stays symbolic":                                                               reasonCycle,
	"jsonschema-rs/references.json: a cycle referenced from inside a oneOf keeps its reference symbolic":                                                                 reasonCycle,
	"jsonschema-rs/references.json: a recursive reference closing on the root admits every value":                                                                        reasonCycle,
	"jsonschema-rs/references.json: a choice inside a reference cycle settles the same way on either pass":                                                               reasonCycle,
	"jsonschema-rs/unevaluated.json: ir: 2019-09 writes the contains tail additionalItems":                                                                               reasonContains,
	"jsonschema-rs/unevaluated.json: raw: a dependency consequent referencing a target of another draft keeps the document raw":                                          reasonDialect,
	"jsonschema-rs/unevaluated.json: raw: a then referencing a target of another draft keeps the document raw":                                                           reasonDialect,
	"jsonschema-rs/unevaluated.json: raw: an else referencing a target of another draft keeps the document raw":                                                          reasonDialect,
	"jsonschema-rs/unevaluated.json: raw: a then in an exclusive group referencing a target of another draft keeps the document raw":                                     reasonDialect,
	"jsonschema-rs/unevaluated.json: raw: an else in an exclusive group referencing a target of another draft keeps the document raw":                                    reasonDialect,
	"jsonschema-rs/unevaluated.json: raw: a body referring back to its own conditional keeps the document raw":                                                           reasonCycle,
	"jsonschema-rs/unevaluated.json: raw: a split branch referencing a target of another draft keeps the document raw":                                                   reasonDialect,
	"jsonschema-rs/unevaluated.json: ir: an unevaluatedProperties beside a local additionalProperties ignores a branch referring back to itself":                         reasonCycle,
	"jsonschema-rs/valueset.json: ir: draft 4 integer beside another type keeps the numeric-form guard on the integer members: schema 0":                                 reasonUniqueEnum,
	"jsonschema-rs/valueset.json: ir: draft 4 integer beside another type keeps the numeric-form guard on the integer members: schema 1":                                 reasonUniqueEnum,
	"jsonschema-rs/valueset.json: ir: draft 4 a number beside integer admits every numeric form, so the value set needs no guard: schema 0":                              reasonUniqueEnum,
	"jsonschema-rs/valueset.json: ir: draft 4 integer beside null splits the value set across the two type guards":                                                       reasonUniqueEnum,
	"jsonschema-rs/valueset.json: ir: draft 6 folds the same type list into a plain value set, where 2.0 is an integer":                                                  reasonUniqueEnum,
}

// TestForeignSuites runs the JSON Schema tests of other libraries. See
// testdata/tekuri-extra/README.md, testdata/jsonschema-rs/README.md, and
// testdata/ajv/README.md.
func TestForeignSuites(t *testing.T) {
	docs := complianceDocuments(t)
	var groups []foreignGroup
	groups = append(groups, tekuriExtraGroups(t, docs)...)
	groups = append(groups, canonicalSuiteGroups(t, docs)...)
	groups = append(groups, ajvGroups(t, docs)...)
	differ := map[string]bool{}
	for _, g := range groups {
		if d := difference(g); d != "" {
			differ[g.key] = true
			if _, ok := foreignDifferences[g.key]; !ok {
				t.Errorf("unexpected difference: %q: %s", g.key, d)
			}
		}
	}
	for key := range foreignDifferences {
		if !differ[key] {
			t.Errorf("no difference: %q", key)
		}
	}
	if len(groups) < 1000 {
		t.Fatalf("read %d groups", len(groups))
	}
}

// difference describes how Schemata differs from the tests of g: it rejects the
// schema, or gives another result for a test value. It is empty when Schemata
// passes each test.
func difference(g foreignGroup) string {
	s, err := g.options.Compile(g.schema)
	if err != nil {
		return err.Error()
	}
	var equal *schemata.Schema
	if g.equal != nil {
		if equal, err = g.options.Compile(g.equal); err != nil {
			return "equal schema: " + err.Error()
		}
	}
	for _, test := range g.tests {
		got := s.IsValid(test.data)
		if issues := s.ValidateAll(test.data); (len(issues) == 0) != got || (s.Validate(test.data) == nil) != got {
			return fmt.Sprintf("%s: the modes disagree: %v", test.data, issues)
		}
		if test.valid != nil && got != *test.valid {
			return fmt.Sprintf("%s: valid %t", test.data, got)
		}
		if equal != nil && got != equal.IsValid(test.data) {
			return fmt.Sprintf("%s: valid %t, equal schema %t", test.data, got, !got)
		}
	}
	return ""
}

// draftURIs gives the dialect URI of each draft name of the suite layout.
var draftURIs = map[string]string{
	"draft2020-12": "https://json-schema.org/draft/2020-12/schema",
	"draft2019-09": "https://json-schema.org/draft/2019-09/schema",
	"draft7":       "http://json-schema.org/draft-07/schema",
	"draft6":       "http://json-schema.org/draft-06/schema",
	"draft4":       "http://json-schema.org/draft-04/schema",
}

// tekuriExtraGroups reads the Extra-Test-Suite of santhosh-tekuri/jsonschema.
// It has the layout of the official suite. Its remote documents are at
// http://localhost:1234/, as in the official suite.
func tekuriExtraGroups(tb testing.TB, docs suiteDocuments) []foreignGroup {
	const prefix = "testdata/Extra-Test-Suite/"
	files := readArchive(tb, "testdata/tekuri-extra/Extra-Test-Suite.tar.gz")
	docs = maps.Clone(docs)
	for _, f := range files {
		if remote, ok := strings.CutPrefix(f.name, prefix+"remotes/"); ok {
			docs["http://localhost:1234/"+remote] = f.body
		}
	}
	var groups []foreignGroup
	for _, f := range files {
		name, ok := strings.CutPrefix(f.name, prefix+"tests/")
		if !ok {
			continue
		}
		draft, _, _ := strings.Cut(name, "/")
		o := schemata.CompileOptions{DefaultDialect: draftURIs[draft], Loader: docs.raw, IgnoreUnknown: true}
		switch {
		case strings.Contains(name, "/optional/format/"):
			o.AssertFormat = true
		case strings.Contains(name, "/optional/"):
			o.AssertContent = true
		}
		var suite []complianceGroup
		if err := json.Unmarshal(f.body, &suite); err != nil {
			tb.Fatal(f.name, err)
		}
		for _, g := range suite {
			fg := foreignGroup{key: "tekuri/" + name + ": " + g.Description, options: o, schema: g.Schema}
			for _, test := range g.Tests {
				fg.tests = append(fg.tests, foreignTest{test.Data, &test.Valid})
			}
			groups = append(groups, fg)
		}
	}
	return groups
}

// canonicalCase is one case of the canonical suite of jsonschema-rs. A case
// has one schema or a list of schemas with the same meaning, and the schema
// that jsonschema-rs gives as their canonical form. A test is a value with or
// without a label.
type canonicalCase struct {
	Description string           `json:"description"`
	Schema      jsontext.Value   `json:"schema"`
	Schemas     []jsontext.Value `json:"schemas"`
	Draft       string           `json:"draft"`
	Expected    jsontext.Value   `json:"expected"`
	// ExpectedArbitraryPrecision replaces Expected when numbers keep all
	// their digits, as in Schemata.
	ExpectedArbitraryPrecision jsontext.Value   `json:"expected_arbitrary_precision"`
	ValidateFormats            *bool            `json:"validate_formats"`
	Tests                      []jsontext.Value `json:"tests"`
}

// canonicalSuiteGroups reads the canonical suite of jsonschema-rs. Each schema
// of a case is one group. Cases without tests check only the canonical form,
// and are skipped.
func canonicalSuiteGroups(tb testing.TB, docs suiteDocuments) []foreignGroup {
	var groups []foreignGroup
	for _, f := range readArchive(tb, "testdata/jsonschema-rs/canonical-suite.tar.gz") {
		var cases []canonicalCase
		if err := json.Unmarshal(f.body, &cases, json.RejectUnknownMembers(false)); err != nil {
			tb.Fatal(f.name, err)
		}
		for _, c := range cases {
			if len(c.Tests) == 0 {
				continue
			}
			groups = append(groups, c.groups(path.Base(f.name), docs)...)
		}
	}
	return groups
}

// groups returns one group for each schema of the case. file is the name of
// the suite file.
func (c canonicalCase) groups(file string, docs suiteDocuments) []foreignGroup {
	draft := cmp.Or(c.Draft, "draft2020-12")
	o := schemata.CompileOptions{DefaultDialect: draftURIs[draft], Loader: docs.raw, IgnoreUnknown: true}
	if c.ValidateFormats != nil {
		o.AssertFormat = *c.ValidateFormats
	}
	tests := canonicalTests(c.Tests)
	schemas := c.Schemas
	if c.Schema != nil {
		schemas = []jsontext.Value{c.Schema}
	}
	equal := c.Expected
	if c.ExpectedArbitraryPrecision != nil {
		equal = c.ExpectedArbitraryPrecision
	}
	var groups []foreignGroup
	for i, s := range schemas {
		key := "jsonschema-rs/" + file + ": " + c.Description
		if len(schemas) > 1 {
			key += ": schema " + strconv.Itoa(i)
		}
		groups = append(groups, foreignGroup{key: key, options: o, schema: s, tests: tests, equal: equal})
	}
	return groups
}

// canonicalTests returns the test values of a case.
func canonicalTests(values []jsontext.Value) []foreignTest {
	var tests []foreignTest
	for _, raw := range values {
		var labeled struct {
			Data  jsontext.Value `json:"data"`
			Valid *bool          `json:"valid"`
		}
		// A test object has the member "data"; any other value is
		// a test value without a label.
		if raw.Kind() == '{' && json.Unmarshal(raw, &labeled, json.RejectUnknownMembers(true)) == nil && labeled.Data != nil {
			tests = append(tests, foreignTest{labeled.Data, labeled.Valid})
		} else {
			tests = append(tests, foreignTest{data: raw})
		}
	}
	return tests
}

// ajvGroups reads the JSON tests of Ajv. Ajv runs them as draft 7, with the
// formats of ajv-formats, without strict mode, and with the remote documents
// of spec/remotes. Its format allowedUnknown accepts each value, as an unknown
// format does with IgnoreUnknown.
func ajvGroups(tb testing.TB, docs suiteDocuments) []foreignGroup {
	files := readArchive(tb, "testdata/ajv/ajv-tests.tar.gz")
	docs = maps.Clone(docs)
	// Ajv serves a remote document of the official suite at another URI.
	docs["http://localhost:1234/folder/folderInteger.json"] = docs["http://localhost:1234/baseUriChange/folderInteger.json"]
	for _, f := range files {
		remote, ok := strings.CutPrefix(f.name, "spec/remotes/")
		if !ok {
			continue
		}
		var doc struct {
			ID string `json:"$id"`
		}
		if err := json.Unmarshal(f.body, &doc, json.RejectUnknownMembers(false)); err != nil {
			tb.Fatal(f.name, err)
		}
		// Ajv adds a document with $id at its $id, and the others at a
		// localhost URI.
		uri, _, _ := strings.Cut(cmp.Or(doc.ID, "http://localhost:1234/"+remote), "#")
		docs[uri] = f.body
	}
	o := schemata.CompileOptions{DefaultDialect: draftURIs["draft7"], Loader: docs.raw, IgnoreUnknown: true, AssertFormat: true}
	var groups []foreignGroup
	for _, f := range files {
		if !strings.HasPrefix(f.name, "spec/tests/") && !strings.HasPrefix(f.name, "spec/extras/") {
			continue
		}
		var suite []ajvGroup
		if err := json.Unmarshal(f.body, &suite); err != nil {
			tb.Fatal(f.name, err)
		}
		for _, g := range suite {
			groups = append(groups, g.groups(strings.TrimPrefix(f.name, "spec/"), o)...)
		}
	}
	return groups
}

// ajvGroup is one test group of Ajv. It has one schema or a list of schemas.
type ajvGroup struct {
	Description string           `json:"description"`
	Schema      jsontext.Value   `json:"schema"`
	Schemas     []jsontext.Value `json:"schemas"`
	Tests       []struct {
		Description string         `json:"description"`
		Data        jsontext.Value `json:"data"`
		Valid       bool           `json:"valid"`
		Skip        bool           `json:"skip"`
	} `json:"tests"`
}

// groups returns one group with the options o for each schema of g. file is
// the path of the test file in spec.
func (g ajvGroup) groups(file string, o schemata.CompileOptions) []foreignGroup {
	var tests []foreignTest
	for _, test := range g.Tests {
		if !test.Skip {
			tests = append(tests, foreignTest{test.Data, &test.Valid})
		}
	}
	schemas := g.Schemas
	if g.Schema != nil {
		schemas = []jsontext.Value{g.Schema}
	}
	var groups []foreignGroup
	for i, s := range schemas {
		// A string names a remote document, which the test checks.
		if s.Kind() == '"' {
			s = jsontext.Value(`{"$ref":` + string(s) + `}`)
		}
		key := "ajv/" + file + ": " + g.Description
		if len(schemas) > 1 {
			key += ": schema " + strconv.Itoa(i)
		}
		groups = append(groups, foreignGroup{key: key, options: o, schema: s, tests: tests})
	}
	return groups
}
