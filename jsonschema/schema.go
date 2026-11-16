package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
)

// Schema is an immutable compiled JSON Schema. It is safe for concurrent
// calls. Compile must create it; a nil or zero Schema fails with rule "schema".
type Schema struct {
	root    *schemaNode
	content map[*schemaNode]bool // Schemas that carry apart content keywords. Nil without them.
}

const (
	objectType uint8 = 1 << iota
	arrayType
	stringType
	numberType
	integerType
	booleanType
	nullType
	containsKind // minContains and maxContains bounds; not a type.
)

type schemaNode struct {
	ref         *schemaNode
	refOnly     bool // ref is the only keyword.
	replay      bool // Some keyword reads the value more than once.
	allOf       []*schemaNode
	anyOf       []*schemaNode
	oneOf       []*schemaNode
	not         *schemaNode
	types       uint8
	typeSchemas []*schemaNode // Draft 3: the schemas in type.
	disallow    *schemaNode   // Draft 3: the type names and schemas of disallow, as type.
	reject      bool
	wholeInt    bool           // Draft 4: an integer has no fraction or exponent part.
	values      []schemaValues // const, then enum.
	containers  bool           // values has object or array alternatives.
	bounds      []schemaBound
	pattern     *ecmaregex.Pattern // Nil when pattern is absent.
	format      func(string) bool  // Asserted format, or nil.
	base64      bool               // contentEncoding is base64.
	jsonContent bool               // contentMediaType is application/json.
	content     *schemaNode        // contentSchema, when jsonContent is true.
	apart       bool               // From 2019-09, the content result is apart from the instance result.
	properties  map[string]schemaProperty
	patterns    []schemaPattern         // patternProperties in byte order of the pattern.
	names       *schemaNode             // propertyNames.
	required    []string                // Presence list indexes 0 to len(required)-1, in order.
	watched     int                     // Length of the presence list.
	dependent   []schemaDependent       // dependentRequired in name order.
	dependents  []schemaDependentSchema // dependentSchemas in name order.
	ifNode      *schemaNode
	thenNode    *schemaNode
	elseNode    *schemaNode
	closed      bool          // additionalProperties is false.
	additional  *schemaNode   // Schema-valued additionalProperties.
	anyExtra    bool          // additionalProperties is present.
	unevalObj   *schemaNode   // unevaluatedProperties.
	unevalArr   *schemaNode   // unevaluatedItems.
	prefix      []*schemaNode // prefixItems, or an array of items schemas before 2020-12.
	items       *schemaNode   // Items after the prefixItems.
	closedItems bool          // additionalItems is false.
	contains    *schemaNode
	oldContains bool // contains evaluates no items for unevaluatedItems, as before 2020-12.
	minContain  bool // minContains is present; otherwise the minimum is 1.
	maxContain  bool // maxContains is present.
	oneContains bool // v1: a minContains or maxContains failure reports contains.
	unique      bool // uniqueItems is true.
}

type schemaPattern struct {
	re   ecmaregex.Pattern
	node *schemaNode
}

type schemaProperty struct {
	node *schemaNode // Nil when the name is not declared in properties.
	seen int         // Index in the presence list, or -1 when presence does not matter.
}

// schemaDependent is one dependentRequired entry, or one dependencies entry
// with an array. Seen values index the presence list.
type schemaDependent struct {
	rule       string // The keyword.
	name       string
	seen       int
	targets    []string
	targetSeen []int
}

type schemaDependentSchema struct {
	name string
	node *schemaNode
	seen int // Index of name in the presence list.
}

type schemaBound struct {
	rule      string
	kind      uint8
	value     decimal
	count     int64 // Value of a count bound, at most math.MaxInt64.
	lower     bool
	exclusive bool
	multiple  bool // multipleOf; lower and exclusive do not apply.
}

// Compile prepares a JSON Schema document. Its $schema selects the draft:
// 2020-12, 2019-09, 7, 6, 4, or 3. CompileOptions.PreviewV1 also accepts v1. A
// document without $schema uses 2020-12.
// Unknown keywords and invalid keyword values return an error. See
// docs/json-schema.md. The result retains no schemaJSON bytes owned by the
// caller.
func Compile(schemaJSON []byte) (*Schema, error) {
	return CompileOptions{}.Compile(schemaJSON)
}

// CompileOptions changes how Compile reads a schema. The zero value gives the
// behavior of Compile.
type CompileOptions struct {
	// AssertFormat makes format an assertion that reports rule "format". By
	// default, format is an annotation, as in the 2020-12 format-annotation
	// vocabulary. Velo checks each format that the specification of the
	// draft defines. The draft 3 formats style and phone have no exact
	// grammar, so they cause a compile error, unless IgnoreUnknown is true.
	// In v1, format is always an assertion. See docs/json-schema.md.
	AssertFormat bool

	// AssertContent makes Velo check the content keywords. By default, they
	// are annotations. A string that is not base64 fails contentEncoding
	// "base64". A string whose decoded content is not JSON fails
	// contentMediaType "application/json". The JSON value of the content
	// must satisfy contentSchema. Another encoding or media type causes a
	// compile error, unless IgnoreUnknown is true.
	//
	// In draft 7, the content keywords are then assertions. From 2019-09,
	// the specification keeps their result apart from the instance result:
	// they never change IsValid, Validate, or ValidateAll, and
	// Schema.ValidateContent gives their result. See docs/json-schema.md.
	AssertContent bool

	// Loader returns the schema document at uri, an absolute URI without a
	// fragment. Compile calls it for a reference to a URI that no $id in the
	// compiled documents defines, and for a custom $schema, at most once for
	// each URI. It never calls it for the meta-schemas of the supported
	// drafts, because Velo embeds them. The document can refer to more
	// documents. A nil Loader makes such a reference a compile error. Velo
	// itself never reads files or uses the network. See docs/json-schema.md.
	Loader func(uri string) ([]byte, error)

	// IgnoreUnknown makes Compile ignore unknown keywords and unknown format
	// names, as the specification says. By default, they cause a compile
	// error, which catches misspellings. An ignored keyword adds no assertion,
	// and Velo does not check its value. The exceptions are $recursiveAnchor
	// and $recursiveRef in a 2020-12 document: its meta-schema requires an
	// anchor name and a URI reference. A $ref with a JSON Pointer into the
	// value of an ignored keyword, or of a keyword such as examples whose
	// value is not a schema, compiles that part as a schema. A format-assertion
	// meta-schema still makes an unknown format name a compile error. See
	// docs/json-schema.md.
	IgnoreUnknown bool

	// DefaultDialect is the dialect of each schema document without $schema:
	// the root, each document that the Loader returns, and each custom
	// meta-schema. It is a $schema URI, such as
	// "https://json-schema.org/draft/2019-09/schema". The empty string means
	// the 2020-12 dialect. Another URI causes a compile error. The JSON Schema
	// Test Suite needs this option for drafts that define no default. See
	// docs/json-schema-drafts.md.
	DefaultDialect string

	// PreviewV1 accepts the v1 dialect, https://json-schema.org/v1. The v1
	// specification is not released, so its rules can still change, and
	// Velo can then change its v1 results without notice. Without this
	// option, the v1 dialect causes a compile error. See
	// docs/json-schema-drafts.md.
	PreviewV1 bool
}

// Compile prepares schemaJSON as the package function Compile does, with the
// options in o.
func (o CompileOptions) Compile(schemaJSON []byte) (*Schema, error) {
	dialect := draft2020
	if o.DefaultDialect != "" {
		uri, err := dialectText(o.DefaultDialect)
		if dialect = schemaDrafts[uri]; err != nil || dialect == nil {
			return nil, fmt.Errorf("schema: CompileOptions.DefaultDialect %q is not a supported dialect", o.DefaultDialect)
		}
		if dialect == draftV1 && !o.PreviewV1 {
			return nil, fmt.Errorf("schema: CompileOptions.DefaultDialect %q: %w", o.DefaultDialect, errPreviewV1)
		}
	}
	c := newSchemaCompiler(&schemaDocuments{load: o.Loader, dialect: dialect, previewV1: o.PreviewV1, done: map[string]schemaDocument{}, metas: map[string]schemaMeta{}}, schemaBase)
	c.assertFormat = o.AssertFormat
	c.assertContent = o.AssertContent
	c.ignore = o.IgnoreUnknown
	return c.compile(schemaJSON)
}

// IsValid reports whether body is strict JSON and satisfies the schema.
func (s *Schema) IsValid(body []byte) bool {
	r := jsonResult{limit: 1, check: true}
	s.evaluate(body, &r)
	return !r.failed
}

// Validate returns the first velo.Issue, or nil. Syntax errors take precedence
// over schema issues, including syntax errors after the first failed assertion.
func (s *Schema) Validate(body []byte) error {
	r := jsonResult{limit: 1}
	s.evaluate(body, &r)
	if len(r.issues) > 0 {
		return r.issues[0]
	}
	return nil
}

// ValidateAll returns every issue for body in validation order, or nil. Paths
// are JSON Pointers. Rules are schema keywords, "false", "json", or "schema".
func (s *Schema) ValidateAll(body []byte) []velo.Issue {
	var r jsonResult
	s.evaluate(body, &r)
	return r.issues
}

func (s *Schema) evaluate(body []byte, r *jsonResult) {
	if s == nil || s.root == nil {
		r.add("", "schema")
		return
	}
	pooled := borrowDecoder(body)
	defer pooled.release()
	d := pooled.decoder
	r.decoder = d
	r.startWork(len(body))
	err := s.root.walk(d, r)
	if err == nil {
		_, err = d.ReadToken()
		if errors.Is(err, io.EOF) {
			return
		}
	}
	// A malformed document produces one syntax issue, never partial schema
	// diagnostics.
	r.issues = r.issues[:0]
	r.decoder, r.unfinished = nil, nil
	r.add(jsonErrorPath(body), "json")
}

// Token reads and bulk value reads can place the same malformed delimiter at
// different pointers. Use token traversal for stable syntax paths, regardless
// of the schema, result mode, or the point where schema diagnostics stopped.
func jsonErrorPath(body []byte) string {
	d := jsontext.NewDecoder(bytes.NewReader(body))
	for {
		_, err := d.ReadToken()
		if err == nil {
			continue
		}
		if e, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
			return string(e.JSONPointer)
		}
		return ""
	}
}

// tokenEscaper escapes a JSON Pointer token.
var tokenEscaper = strings.NewReplacer("~", "~0", "/", "~1")

// escapeToken escapes a JSON Pointer token and keeps the other bytes.
func escapeToken(token string) string { return tokenEscaper.Replace(token) }

func pointerChild(path, name string) string {
	return path + "/" + escapeToken(name)
}
