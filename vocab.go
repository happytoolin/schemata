package schemata

import (
	"embed"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// schemaDialect is the URI of the 2020-12 meta-schema. A document without
// $schema uses this dialect, unless CompileOptions.DefaultDialect names
// another.
const schemaDialect = "https://json-schema.org/draft/2020-12/schema"

// schemaVocab is a set of 2020-12 vocabularies.
type schemaVocab uint8

const (
	vocabCore schemaVocab = 1 << iota
	vocabApplicator
	vocabUnevaluated
	vocabValidation
	vocabMetaData
	vocabFormatAnnotation
	vocabFormatAssertion
	vocabContent

	// vocabDefault is the set of the 2020-12 meta-schema.
	vocabDefault = vocabCore | vocabApplicator | vocabUnevaluated | vocabValidation | vocabMetaData | vocabFormatAnnotation | vocabContent
)

// schemaVocabularies has the URI of each vocabulary that Schemata knows.
var schemaVocabularies = map[string]schemaVocab{
	"https://json-schema.org/draft/2020-12/vocab/core":              vocabCore,
	"https://json-schema.org/draft/2020-12/vocab/applicator":        vocabApplicator,
	"https://json-schema.org/draft/2020-12/vocab/unevaluated":       vocabUnevaluated,
	"https://json-schema.org/draft/2020-12/vocab/validation":        vocabValidation,
	"https://json-schema.org/draft/2020-12/vocab/meta-data":         vocabMetaData,
	"https://json-schema.org/draft/2020-12/vocab/format-annotation": vocabFormatAnnotation,
	"https://json-schema.org/draft/2020-12/vocab/format-assertion":  vocabFormatAssertion,
	"https://json-schema.org/draft/2020-12/vocab/content":           vocabContent,
}

// schemaKeywords has the vocabularies of each supported keyword. A keyword
// applies only when the dialect of its document has one of them. Otherwise
// compileNode ignores it, as the specification says for unknown keywords.
var schemaKeywords = map[string]schemaVocab{
	"$id": vocabCore, "$schema": vocabCore, "$ref": vocabCore, "$anchor": vocabCore, "$dynamicRef": vocabCore,
	"$dynamicAnchor": vocabCore, "$vocabulary": vocabCore, "$comment": vocabCore, "$defs": vocabCore,

	"prefixItems": vocabApplicator, "items": vocabApplicator, "contains": vocabApplicator,
	"additionalProperties": vocabApplicator, "properties": vocabApplicator, "patternProperties": vocabApplicator,
	"dependentSchemas": vocabApplicator, "propertyNames": vocabApplicator, "if": vocabApplicator,
	"then": vocabApplicator, "else": vocabApplicator, "allOf": vocabApplicator, "anyOf": vocabApplicator,
	"oneOf": vocabApplicator, "not": vocabApplicator,

	// The 2020-12 meta-schema keeps these draft 7 keywords for compatibility.
	// No vocabulary defines them, so they go with the nearest one.
	"definitions": vocabCore, "dependencies": vocabApplicator,

	"unevaluatedItems": vocabUnevaluated, "unevaluatedProperties": vocabUnevaluated,

	"type": vocabValidation, "const": vocabValidation, "enum": vocabValidation, "multipleOf": vocabValidation,
	"maximum": vocabValidation, "exclusiveMaximum": vocabValidation, "minimum": vocabValidation,
	"exclusiveMinimum": vocabValidation, "maxLength": vocabValidation, "minLength": vocabValidation,
	"pattern": vocabValidation, "maxItems": vocabValidation, "minItems": vocabValidation,
	"uniqueItems": vocabValidation, "maxContains": vocabValidation, "minContains": vocabValidation,
	"maxProperties": vocabValidation, "minProperties": vocabValidation, "required": vocabValidation,
	"dependentRequired": vocabValidation,

	"title": vocabMetaData, "description": vocabMetaData, "default": vocabMetaData, "deprecated": vocabMetaData,
	"readOnly": vocabMetaData, "writeOnly": vocabMetaData, "examples": vocabMetaData,

	"format": vocabFormatAnnotation | vocabFormatAssertion,

	"contentEncoding": vocabContent, "contentMediaType": vocabContent, "contentSchema": vocabContent,
}

// metaSchemaFiles has unmodified copies of the 2020-12 and 2019-09
// meta-schemas and of their vocabulary meta-schemas, and of the meta-schemas of
// earlier drafts. See metaschema/README.md.
//
//go:embed metaschema/schema.json metaschema/meta/*.json metaschema/2019-09/schema.json metaschema/2019-09/meta/*.json metaschema/draft-*/schema.json metaschema/v1/schema.json
var metaSchemaFiles embed.FS

// metaSchemaPaths has the file of each meta-schema with one file, by its URI.
var metaSchemaPaths = map[string]string{
	metaV1:                                   "metaschema/v1/schema.json",
	"http://json-schema.org/draft-07/schema": "metaschema/draft-07/schema.json",
	"http://json-schema.org/draft-06/schema": "metaschema/draft-06/schema.json",
	"http://json-schema.org/draft-04/schema": "metaschema/draft-04/schema.json",
	"http://json-schema.org/draft-03/schema": "metaschema/draft-03/schema.json",
}

// metaSchemaFile returns the embedded document at uri, if Schemata has one.
func metaSchemaFile(uri string) ([]byte, bool) {
	if file, ok := metaSchemaPaths[uri]; ok {
		raw, err := metaSchemaFiles.ReadFile(file)
		return raw, err == nil
	}
	dir := "metaschema/"
	name, ok := strings.CutPrefix(uri, "https://json-schema.org/draft/2020-12/")
	if !ok {
		dir = "metaschema/2019-09/"
		name, ok = strings.CutPrefix(uri, "https://json-schema.org/draft/2019-09/")
	}
	if !ok || !fs.ValidPath(name) || strings.Contains(name, ".") {
		return nil, false
	}
	raw, err := metaSchemaFiles.ReadFile(dir + name + ".json")
	return raw, err == nil
}

// schemaMeta is a custom meta-schema: its draft, the vocabularies that it
// enables, and the compiled meta-schema that checks each schema of its dialect.
type schemaMeta struct {
	draft  *schemaDraft
	vocab  schemaVocab
	schema *Schema
	err    error
}

// errPreviewV1 marks the v1 dialect without CompileOptions.PreviewV1.
var errPreviewV1 = errors.New("the v1 dialect is a preview and needs CompileOptions.PreviewV1")

// readDialect reads $schema at the root of a document, sets the vocabularies of
// the document, and checks raw against a custom meta-schema. Resource reports
// whether the schema at path has $id.
func (c *schemaCompiler) readDialect(value jsontext.Value, raw []byte, path string, resource bool) error {
	uri, err := dialectURI(value)
	if err != nil {
		return fmt.Errorf("schema %s/$schema: %w", path, err)
	}
	draft := schemaDrafts[uri]
	if draft != nil {
		uri = draft.uri
	}
	if draft == draftV1 && !c.documents.previewV1 {
		return fmt.Errorf("schema %s/$schema: %w", path, errPreviewV1)
	}
	if path != c.document {
		// An embedded resource or subschema uses the dialect of its document.
		// The specification allows another dialect in an embedded resource, but
		// one meta-schema then checks the whole document.
		if uri != c.dialect {
			return fmt.Errorf("schema %s/$schema: an embedded schema must use the dialect of its document, %q", path, c.dialect)
		}
		// v1 requires this rule of the earlier drafts.
		if c.draft == draftV1 && !resource {
			return fmt.Errorf("schema %s/$schema: expected only at the root of a resource", path)
		}
		return nil
	}
	c.dialect = uri
	if draft != nil {
		c.draft, c.vocab = draft, draft.vocab
		return nil
	}
	m := c.meta(uri)
	if m.err != nil {
		return fmt.Errorf("schema %s/$schema: %w", path, m.err)
	}
	if err := m.schema.Validate(raw); err != nil {
		return fmt.Errorf("schema %s/$schema: the schema does not satisfy the meta-schema %q: %w", path, uri, err)
	}
	c.draft, c.vocab = m.draft, m.vocab
	return nil
}

// dialectURI returns the $schema value: an absolute URI. An empty fragment is
// dropped.
func dialectURI(value jsontext.Value) (string, error) {
	var uri string
	if value.Kind() != '"' || json.Unmarshal(value, &uri) != nil {
		return "", errors.New("expected a string")
	}
	return dialectText(uri)
}

// dialectText checks a dialect URI and drops an empty fragment. v1 allows no
// fragment, also no empty one.
func dialectText(uri string) (string, error) {
	text := uri
	uri = strings.TrimSuffix(uri, "#")
	if scheme, ok := uriText(uri, false); !ok || !scheme || strings.Contains(uri, "#") || uri != text && schemaDrafts[uri] == draftV1 {
		return "", errors.New("expected an absolute URI without a fragment")
	}
	if unsupportedDialects[uri] {
		return "", fmt.Errorf("the dialect %q is not supported", uri)
	}
	return uri, nil
}

// errMetaCycle marks a meta-schema that Compile is reading, when a document
// that it loads names it again.
var errMetaCycle = errors.New("the meta-schema refers to itself through $schema")

// meta returns the custom meta-schema at uri. It reads each URI once for one
// Compile call.
func (c *schemaCompiler) meta(uri string) schemaMeta {
	if m, ok := c.documents.metas[uri]; ok {
		return m
	}
	c.documents.metas[uri] = schemaMeta{err: errMetaCycle}
	m := c.loadMeta(uri)
	c.documents.metas[uri] = m
	return m
}

func (c *schemaCompiler) loadMeta(uri string) schemaMeta {
	fail := func(err error) schemaMeta { return schemaMeta{err: fmt.Errorf("meta-schema %q: %w", uri, err)} }
	raw, err := c.documents.get(uri)
	if errors.Is(err, errNoLoader) {
		return schemaMeta{err: fmt.Errorf("meta-schema %q needs CompileOptions.Loader", uri)}
	}
	if err != nil {
		return fail(err)
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fail(errors.New("expected a JSON object"))
	}
	// A meta-schema of another custom dialect would need its own meta-schema.
	draft := c.documents.dialect
	if value, ok := fields["$schema"]; ok {
		dialect, err := dialectURI(value)
		if err != nil {
			return fail(err)
		}
		if draft = schemaDrafts[dialect]; draft == nil {
			return fail(errors.New("a meta-schema must use a standard dialect"))
		}
		if draft == draftV1 && !c.documents.previewV1 {
			return fail(errPreviewV1)
		}
	}
	// The meta-schema compiles with format as an annotation.
	sub := newSchemaCompiler(c.documents, uri)
	s, err := sub.compile(raw)
	if err != nil {
		return fail(err)
	}
	vocab, err := metaVocabularies(fields["$vocabulary"], draft)
	if err != nil {
		return fail(err)
	}
	return schemaMeta{draft: draft, vocab: vocab, schema: s}
}

// metaVocabularies returns the vocabularies that a meta-schema of draft enables.
// A known vocabulary applies, also when its value is false, as the
// specification says. Only the 2019-09 format vocabulary depends on the value.
// An unknown required vocabulary causes an error. Without $vocabulary, a
// meta-schema enables the vocabularies of the standard meta-schema, as the
// specification recommends for a validator.
func metaVocabularies(value jsontext.Value, draft *schemaDraft) (schemaVocab, error) {
	// Before 2019-09, $vocabulary is not a keyword.
	if value == nil || draft.vocabularies == nil {
		return draft.vocab, nil
	}
	var entries map[string]bool
	if err := json.Unmarshal(value, &entries); err != nil {
		return 0, err
	}
	var vocab schemaVocab
	for _, uri := range slices.Sorted(maps.Keys(entries)) {
		bit, ok := draft.vocabularies[uri]
		if !ok && entries[uri] {
			return 0, fmt.Errorf("unknown required vocabulary %q", uri)
		}
		if uri == vocab2019Format && entries[uri] {
			bit = vocabFormatAssertion
		}
		vocab |= bit
	}
	if !entries[strings.TrimSuffix(draft.uri, "schema")+"vocab/core"] {
		return 0, errors.New("the core vocabulary must be required")
	}
	return vocab, nil
}

// compileVocabulary checks $vocabulary. It has an effect only in a
// meta-schema; see readDialect.
func (c *schemaCompiler) compileVocabulary(s *nodeState, k schemaKeyword) error {
	if _, ok := s.fields["$id"]; !ok && s.path != c.document {
		return k.invalid("expected only at the root of a resource")
	}
	var vocabularies map[string]jsontext.Value
	if k.value.Kind() != '{' || json.Unmarshal(k.value, &vocabularies) != nil {
		return k.invalid("expected an object of absolute URIs and booleans")
	}
	for uri, required := range vocabularies {
		if scheme, ok := uriText(uri, false); !ok || !scheme || required.Kind() != 't' && required.Kind() != 'f' {
			return k.invalid("expected an object of absolute URIs and booleans")
		}
	}
	return nil
}
