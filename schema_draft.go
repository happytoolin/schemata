package velo

import "maps"

// schemaDraft is one standard dialect: its keywords, vocabularies, and format
// names. Each draft compiles to the same schema nodes.
type schemaDraft struct {
	uri          string                 // Meta-schema URI, without the empty fragment.
	version      int                    // 2019 or 2020, for comparisons.
	keywords     map[string]schemaVocab // Vocabularies of each keyword.
	vocabularies map[string]schemaVocab // Vocabularies by URI.
	vocab        schemaVocab            // Vocabularies of the meta-schema.
	formats      map[string]bool        // Format names that the draft defines.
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

// schemaDrafts has each supported draft by its meta-schema URI.
var schemaDrafts = map[string]*schemaDraft{draft2020.uri: draft2020, draft2019.uri: draft2019}

// unsupportedDialects has the meta-schema URIs of the drafts that Velo does not
// support.
var unsupportedDialects = map[string]bool{
	"http://json-schema.org/draft-03/schema": true, "http://json-schema.org/draft-04/schema": true,
	"http://json-schema.org/draft-06/schema": true, "http://json-schema.org/draft-07/schema": true,
	"https://json-schema.org/draft-03/schema": true, "https://json-schema.org/draft-04/schema": true,
	"https://json-schema.org/draft-06/schema": true, "https://json-schema.org/draft-07/schema": true,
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
