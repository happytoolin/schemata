package jsonschema

import (
	"maps"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/idna"
)

// schemaDraft is one standard dialect: its keywords, vocabularies, and format
// names. Each draft compiles to the same schema nodes.
type schemaDraft struct {
	uri          string                       // Meta-schema URI, without the empty fragment.
	version      int                          // 3, 4, 6, 7, 2019, 2020, or 2026 for v1, for comparisons.
	keywords     map[string]schemaVocab       // Vocabularies of each keyword.
	vocabularies map[string]schemaVocab       // Vocabularies by URI. Nil before 2019-09.
	vocab        schemaVocab                  // Vocabularies of the meta-schema.
	formats      map[string]bool              // Format names that the draft defines.
	checks       map[string]func(string) bool // Format checks that differ from schemaFormatChecks.
}

var draft2020 = &schemaDraft{uri: schemaDialect, version: 2020, keywords: schemaKeywords, vocabularies: schemaVocabularies, vocab: vocabDefault, formats: schemaFormats}

// draft2019 has the 2020-12 keywords, except that $recursiveRef and
// $recursiveAnchor replace $dynamicRef and $dynamicAnchor, and that an array
// of items schemas with additionalItems replaces prefixItems. The applicator
// vocabulary has the unevaluated keywords.
var draft2019 = &schemaDraft{
	uri:     "https://json-schema.org/draft/2019-09/schema",
	version: 2019,
	keywords: keywordsWith(schemaKeywords, []string{"prefixItems", "$dynamicRef", "$dynamicAnchor"}, map[string]schemaVocab{
		"$recursiveRef": vocabCore, "$recursiveAnchor": vocabCore, "additionalItems": vocabApplicator,
	}),
	vocabularies: map[string]schemaVocab{
		"https://json-schema.org/draft/2019-09/vocab/core":       vocabCore,
		"https://json-schema.org/draft/2019-09/vocab/applicator": vocabApplicator | vocabUnevaluated,
		"https://json-schema.org/draft/2019-09/vocab/validation": vocabValidation,
		"https://json-schema.org/draft/2019-09/vocab/meta-data":  vocabMetaData,
		vocab2019Format: vocabFormatAnnotation,
		"https://json-schema.org/draft/2019-09/vocab/content": vocabContent,
	},
	vocab:   vocabDefault,
	formats: schemaFormats,
}

// vocab2019Format is the 2019-09 format vocabulary. With true in $vocabulary,
// format is an assertion. With false, it is an annotation.
const vocab2019Format = "https://json-schema.org/draft/2019-09/vocab/format"

// draft7 has no vocabularies. Its keywords use the bits of the 2020-12
// keywords, and all of them apply. $ref ignores its sibling keywords, and $id
// with only a fragment names an anchor.
var draft7 = &schemaDraft{
	uri:     "http://json-schema.org/draft-07/schema",
	version: 7,
	keywords: keywordsOnly(draft2019.keywords,
		"$id", "$schema", "$ref", "$comment", "title", "description", "default", "readOnly", "writeOnly", "examples",
		"multipleOf", "maximum", "exclusiveMaximum", "minimum", "exclusiveMinimum", "maxLength", "minLength", "pattern",
		"additionalItems", "items", "maxItems", "minItems", "uniqueItems", "contains", "maxProperties", "minProperties",
		"required", "additionalProperties", "definitions", "properties", "patternProperties", "dependencies",
		"propertyNames", "const", "enum", "type", "format", "contentMediaType", "contentEncoding",
		"if", "then", "else", "allOf", "anyOf", "oneOf", "not"),
	vocab: vocabDefault,
	formats: map[string]bool{
		"date-time": true, "date": true, "time": true, "email": true, "idn-email": true, "hostname": true,
		"idn-hostname": true, "ipv4": true, "ipv6": true, "uri": true, "uri-reference": true, "iri": true,
		"iri-reference": true, "uri-template": true, "json-pointer": true, "relative-json-pointer": true, "regex": true,
	},
}

// draft6 has the draft 7 keywords, except readOnly, writeOnly, the content
// keywords, and if, then, and else. $comment stays, because it adds no
// assertion and many draft 6 and draft 4 schemas use it. The draft 6
// meta-schema uses the "regex" format, so it is a known name, as in draft 7.
var draft6 = &schemaDraft{
	uri:      "http://json-schema.org/draft-06/schema",
	version:  6,
	keywords: keywordsWith(draft7.keywords, []string{"readOnly", "writeOnly", "contentMediaType", "contentEncoding", "if", "then", "else"}, nil),
	vocab:    vocabDefault,
	formats: map[string]bool{
		"date-time": true, "email": true, "hostname": true, "ipv4": true, "ipv6": true, "uri": true,
		"uri-reference": true, "uri-template": true, "json-pointer": true, "regex": true,
	},
}

// draft4 has the draft 6 keywords, except const, contains, propertyNames, and
// examples. Its identifier keyword is id. Its exclusiveMaximum and
// exclusiveMinimum are booleans that change maximum and minimum.
var draft4 = &schemaDraft{
	uri:     "http://json-schema.org/draft-04/schema",
	version: 4,
	keywords: keywordsWith(draft6.keywords, []string{"$id", "const", "contains", "propertyNames", "examples"},
		map[string]schemaVocab{"id": vocabCore}),
	vocab: vocabDefault,
	formats: map[string]bool{
		"date-time": true, "email": true, "hostname": true, "ipv4": true, "ipv6": true, "uri": true, "regex": true,
	},
}

// draft3 has the draft 4 keywords, except multipleOf, minProperties,
// maxProperties, allOf, anyOf, oneOf, and not. extends works as allOf, and
// divisibleBy as multipleOf. type can hold schemas, and disallow is its
// opposite. required is a boolean in a property schema, and a dependencies
// value can be one name.
var draft3 = &schemaDraft{
	uri:     "http://json-schema.org/draft-03/schema",
	version: 3,
	keywords: keywordsWith(draft4.keywords, []string{"multipleOf", "minProperties", "maxProperties", "allOf", "anyOf", "oneOf", "not"},
		map[string]schemaVocab{"extends": vocabApplicator, "disallow": vocabApplicator, "divisibleBy": vocabValidation}),
	vocab: vocabDefault,
	formats: map[string]bool{
		"date-time": true, "date": true, "time": true, "utc-millisec": true, "regex": true, "color": true, "style": true,
		"phone": true, "uri": true, "email": true, "ip-address": true, "ipv6": true, "host-name": true,
	},
	// style and phone have no exact grammar, so they have no check.
	checks: map[string]func(string) bool{
		"time":         formatTime3,
		"utc-millisec": formatUTCMillisec,
		"color":        formatColor,
		"ip-address":   velo.IPv4,
		"host-name":    idna.Hostname,
		"style":        nil,
		"phone":        nil,
	},
}

// draftV1 is the unreleased v1 dialect, a preview behind
// CompileOptions.PreviewV1. It has the 2020-12 keywords, except $vocabulary,
// definitions, and dependencies. It has no vocabularies, and format is an
// assertion. Its date-time allows RFC 9557 suffixes, and its time allows no
// leap second. A keyword that starts with "x-" is an annotation. Its version is
// 2026, the year of its first release.
var draftV1 = &schemaDraft{
	uri:      "https://json-schema.org/v1",
	version:  2026,
	keywords: keywordsWith(schemaKeywords, []string{"$vocabulary", "definitions", "dependencies"}, nil),
	vocab:    vocabDefault | vocabFormatAssertion,
	formats:  schemaFormats,
	checks:   map[string]func(string) bool{"date-time": formatDateTimeExt, "time": formatTimeV1},
}

// metaV1 is the URI of the v1 meta-schema. The dialect URI of v1 names the
// latest release of version 1, so a reference to it targets this URI.
const metaV1 = "https://json-schema.org/v1/2026"

// idKeyword returns the keyword that sets the base URI.
func (d *schemaDraft) idKeyword() string {
	if d.version < 6 {
		return "id"
	}
	return "$id"
}

// schemaDrafts has each supported draft by its meta-schema URI. Drafts before
// 2019-09 also have an https URI, which many schemas use.
var schemaDrafts = map[string]*schemaDraft{
	draft2020.uri: draft2020, draft2019.uri: draft2019,
	draft7.uri: draft7, "https://json-schema.org/draft-07/schema": draft7,
	draft6.uri: draft6, "https://json-schema.org/draft-06/schema": draft6,
	draft4.uri: draft4, "https://json-schema.org/draft-04/schema": draft4,
	draft3.uri: draft3, "https://json-schema.org/draft-03/schema": draft3,
	draftV1.uri: draftV1, metaV1: draftV1,
}

// unsupportedDialects has the meta-schema URIs of the drafts that Velo does not
// support.
var unsupportedDialects = map[string]bool{
	"http://json-schema.org/draft-02/schema": true, "http://json-schema.org/draft-01/schema": true, "http://json-schema.org/draft-00/schema": true,
}

// keywordsOnly returns the entries of keywords with the given names.
func keywordsOnly(keywords map[string]schemaVocab, names ...string) map[string]schemaVocab {
	result := make(map[string]schemaVocab, len(names))
	for _, name := range names {
		result[name] = keywords[name]
	}
	return result
}

// keywordsWith returns a copy of keywords without the names in remove and with
// the entries of add.
func keywordsWith(keywords map[string]schemaVocab, remove []string, add map[string]schemaVocab) map[string]schemaVocab {
	result := maps.Clone(keywords)
	for _, name := range remove {
		delete(result, name)
	}
	maps.Copy(result, add)
	return result
}
