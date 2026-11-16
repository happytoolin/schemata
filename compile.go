package schemata

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// schemaPassive lists the keywords that add no assertion of their own: the
// reference, definitions, and annotations.
var schemaPassive = map[string]bool{"id": true, "$ref": true, "$dynamicRef": true, "$recursiveRef": true, "$recursiveAnchor": true, "$defs": true, "definitions": true, "$id": true, "$anchor": true, "$dynamicAnchor": true, "$schema": true, "$comment": true, "title": true, "description": true, "default": true, "examples": true, "deprecated": true, "readOnly": true, "writeOnly": true, "format": true, "contentEncoding": true, "contentMediaType": true, "contentSchema": true}

// schemaFormats lists the format names that the 2020-12 and 2019-09
// specifications define.
// Format is an annotation, so Schemata does not check the value. An unknown name
// causes a compile error, which catches misspelled names.
var schemaFormats = map[string]bool{"date-time": true, "date": true, "time": true, "duration": true, "email": true, "idn-email": true, "hostname": true, "idn-hostname": true, "ipv4": true, "ipv6": true, "uri": true, "uri-reference": true, "iri": true, "iri-reference": true, "uuid": true, "uri-template": true, "json-pointer": true, "relative-json-pointer": true, "regex": true}

type schemaCompiler struct {
	nodes         map[string]*schemaNode // By JSON Pointer from the document root.
	refs          map[string]schemaRef   // By the path of the schema with $ref.
	dynamicRefs   map[string]schemaRef   // By the path of the schema with $dynamicRef.
	resources     map[string]string      // Path of each resource, by absolute URI.
	anchors       map[string]string      // Path of each $anchor or $dynamicAnchor, by URI#name.
	dynamic       map[string]string      // Path of each $dynamicAnchor, by URI#name.
	resourceOf    map[*schemaNode]string // Absolute URI of the resource that holds each schema.
	base          *url.URL               // Base URI of the schema that compileNode reads.
	baseOf        *url.URL               // The base whose text baseText holds.
	baseText      string
	assertFormat  bool             // CompileOptions.AssertFormat.
	assertContent bool             // CompileOptions.AssertContent.
	ignore        bool             // CompileOptions.IgnoreUnknown.
	documents     *schemaDocuments // Remote documents of this Compile call.
	document      string           // Path of the root of the document that compileNode reads.
	dialect       string           // $schema of that document.
	draft         *schemaDraft     // Draft of that dialect.
	vocab         schemaVocab      // Vocabularies of that dialect.
	boolean       bool             // The next schema can be a boolean before draft 6.

	// detached holds the keyword values that compileNode does not compile
	// as schemas, by path, when ignore is true.
	detached map[string]schemaDetached
	// parts holds the decoded objects and arrays of detached values, by
	// path, so that each one is decoded once.
	parts map[string]detachedPart
	// pathBytes counts the bytes of the schema and keyword paths that the
	// compiler makes, and pathLimit bounds them.
	pathBytes, pathLimit int
	// added holds the paths of the $ref (0) and $dynamicRef (1) references
	// in the order that compileNode found them. open holds the paths that
	// can still compile a detached part, and missing the paths whose resource
	// is not compiled, in path order. openRead and missingRead are the
	// positions in added that open and missing include.
	added, open, missing  [2][]string
	openRead, missingRead [2]int
}

// compile compiles raw as the root document, then the remote documents that
// it refers to.
func (c *schemaCompiler) compile(raw []byte) (*Schema, error) {
	c.allowPaths(raw)
	n, err := c.compileNode(raw, "", 0)
	if err != nil {
		return nil, err
	}
	// A detached value that a reference compiles can have more references.
	for more := true; more; {
		if err := c.loadRemote(); err != nil {
			return nil, err
		}
		if more, err = c.compileDetached(); err != nil {
			return nil, err
		}
	}
	if err := c.resolve(); err != nil {
		return nil, err
	}
	if n, err = c.bindDynamic(n); err != nil {
		return nil, err
	}
	s := &Schema{root: n}
	if c.assertContent {
		s.content = contentCarriers(n)
	}
	return s, nil
}

func (c *schemaCompiler) compileNode(raw []byte, path string, depth int) (*schemaNode, error) {
	bad := func(message string) (*schemaNode, error) {
		return nil, fmt.Errorf("schema %s: %s", path, message)
	}
	if depth > 256 {
		return bad("schema nesting exceeds 256")
	}
	if !jsontext.Value(raw).IsValid() {
		return bad("invalid JSON")
	}
	raw = bytes.Trim(raw, " \t\r\n")
	// Before draft 6, a boolean is a schema only in additionalItems and
	// additionalProperties. Their cases set c.boolean for this call only.
	boolean := c.boolean
	c.boolean = false
	if err := c.usePath(path); err != nil {
		return nil, err
	}
	n := new(schemaNode)
	c.nodes[path] = n
	c.resourceOf[n] = c.baseString()
	if bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
		if c.draft.version < 6 && !boolean {
			return bad("expected an object schema")
		}
		n.reject = raw[0] == 'f'
		return n, nil
	}
	if raw[0] != '{' {
		return bad("expected an object or boolean schema")
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	// $schema sets the draft and the vocabularies of the document, so it is
	// read first.
	if value, ok := fields["$schema"]; ok {
		_, resource := fields["$id"]
		if err := c.readDialect(value, raw, path, resource); err != nil {
			return nil, err
		}
	}
	// Before 2019-09, $ref ignores every sibling keyword, also $id. Schemata still
	// checks the siblings, as the meta-schema does, and their subschemas are
	// still reference targets.
	_, oldRef := fields["$ref"]
	oldRef = oldRef && c.draft.version < 2019
	// $id sets the base URI for every other keyword of this schema, so it is
	// read next.
	base, err := c.readID(fields, path, oldRef)
	if err != nil {
		return nil, err
	}
	if base != nil {
		defer func(outer *url.URL) { c.base = outer }(c.base)
		c.base = base
		c.resourceOf[n] = base.String()
	}
	s := &nodeState{n: n, fields: fields, path: path, depth: depth}
	if err := c.compileKeywords(s); err != nil {
		return nil, err
	}
	if oldRef {
		*n = schemaNode{refOnly: true}
		return n, nil
	}
	s.finish()
	return n, nil
}

// readID reads the $id of the schema at path, or id before draft 6, and returns
// the base URI that it sets, or nil. With oldRef, $id sets no base URI, but it
// must still be a URI reference.
func (c *schemaCompiler) readID(fields map[string]jsontext.Value, path string, oldRef bool) (*url.URL, error) {
	idKey := c.draft.idKeyword()
	value, ok := fields[idKey]
	switch {
	case !ok:
		return nil, nil
	case !oldRef:
		return c.identify(value, path)
	}
	var id string
	if value.Kind() != '"' || json.Unmarshal(value, &id) != nil {
		return nil, fmt.Errorf("schema %s/%s: expected a string", path, idKey)
	}
	if !uriReference(id) {
		return nil, fmt.Errorf("schema %s/%s: expected a URI reference", path, idKey)
	}
	return nil, nil
}

// compileKeywords compiles each keyword of the schema of s. Sorted keys make
// compile failures stable. docs/json-schema.md documents the runtime order.
func (c *schemaCompiler) compileKeywords(s *nodeState) error {
	for _, key := range slices.Sorted(maps.Keys(s.fields)) {
		k := schemaKeyword{name: key, value: s.fields[key], path: pointerChild(s.path, key)}
		if err := c.usePath(k.path); err != nil {
			return err
		}
		applies, err := c.applies(s, k)
		if err != nil {
			return err
		}
		if !applies {
			continue
		}
		if !schemaPassive[key] {
			s.assertions++
		}
		if err := c.compileKeyword(s, k); err != nil {
			return err
		}
	}
	return nil
}

// applies reports whether the keyword k of the schema of s applies, or returns
// the error for an unsupported keyword.
func (c *schemaCompiler) applies(s *nodeState, k schemaKeyword) (bool, error) {
	// The dialect can leave out the vocabulary of a keyword. The keyword is
	// then unknown, and the specification says to ignore it.
	vocab, known := c.draft.keywords[k.name]
	// In v1, a keyword that starts with "x-" is an annotation, and the
	// specification reserves each keyword that starts with "$".
	if !known && c.draft == draftV1 && strings.HasPrefix(k.name, "x-") {
		c.detach(k.path, k.value, s.depth)
		return false, nil
	}
	if !known && (!c.ignore || c.draft == draftV1 && strings.HasPrefix(k.name, "$")) {
		return false, k.invalid("unsupported keyword")
	}
	applies := known && vocab&c.vocab != 0
	if !applies || schemaValueKeywords[k.name] {
		c.detach(k.path, k.value, s.depth)
	}
	if !applies {
		return false, c.checkRecursive(k)
	}
	return true, nil
}

// checkRecursive checks an ignored $recursiveAnchor or $recursiveRef as the
// 2020-12 meta-schema does. No 2020-12 vocabulary defines them, but the
// meta-schema keeps them from 2019-09 and requires an anchor name and a URI
// reference. A custom meta-schema checks the document itself.
func (c *schemaCompiler) checkRecursive(k schemaKeyword) error {
	if c.dialect != schemaDialect || k.name != "$recursiveAnchor" && k.name != "$recursiveRef" {
		return nil
	}
	text, err := k.text()
	switch {
	case err != nil:
		return err
	case k.name == "$recursiveAnchor" && !anchorName(text, c.draft.version):
		return k.invalid("expected a name that starts with a letter or underscore")
	case k.name == "$recursiveRef" && !uriReference(text):
		return k.invalid("expected a URI reference")
	}
	return nil
}

// nodeState is the state of compileNode for one schema object.
type nodeState struct {
	n          *schemaNode
	fields     map[string]jsontext.Value // The keywords of the schema.
	path       string                    // JSON Pointer of the schema.
	depth      int
	assertions int  // Keywords that are not in schemaPassive.
	hasRef     bool // The schema has $ref, $dynamicRef, or $recursiveRef.
	// dependents are the dependentRequired and dependencies arrays. They get
	// their presence indexes after the required names.
	dependents []schemaDependent
}

// finish sets the walk flags of the schema of s, and gives the required names,
// the names in s.dependents, and the dependentSchemas names their indexes in
// the presence list.
func (s *nodeState) finish() {
	n := s.n
	n.refOnly = s.hasRef && s.assertions == 0
	n.replay = s.hasRef && s.assertions > 0 || len(n.allOf)+len(n.anyOf)+len(n.oneOf) > 0 || n.not != nil || n.typeSchemas != nil || n.disallow != nil ||
		n.ifNode != nil && (n.thenNode != nil || n.elseNode != nil) || len(n.dependents) > 0 || n.unevalObj != nil || n.unevalArr != nil
	// Required names come first in the presence list, so their indexes match
	// their positions in n.required.
	for _, name := range n.required {
		n.watch(name)
	}
	for _, dep := range s.dependents {
		dep.seen = n.watch(dep.name)
		for _, target := range dep.targets {
			dep.targetSeen = append(dep.targetSeen, n.watch(target))
		}
		n.dependent = append(n.dependent, dep)
	}
	for i := range n.dependents {
		n.dependents[i].seen = n.watch(n.dependents[i].name)
	}
}

// schemaKeyword is one keyword of a schema object.
type schemaKeyword struct {
	name  string
	value jsontext.Value
	path  string // JSON Pointer of the keyword.
}

func (k schemaKeyword) invalid(message string) error {
	return fmt.Errorf("schema %s: %s", k.path, message)
}

// text returns the value of a keyword that takes a string.
func (k schemaKeyword) text() (string, error) {
	if k.value.Kind() != '"' {
		return "", k.invalid("expected a string")
	}
	var text string
	err := json.Unmarshal(k.value, &text)
	return text, err
}

// compileKeyword adds the keyword k to the schema of s. Each group of
// keywords has its own method.
func (c *schemaCompiler) compileKeyword(s *nodeState, k schemaKeyword) error {
	switch k.name {
	case "$id", "id", "$schema": // compileNode reads them first.
		return nil
	case "$ref", "$dynamicRef", "$recursiveRef":
		return c.compileRef(s, k)
	case "$anchor", "$dynamicAnchor", "$recursiveAnchor":
		return c.compileAnchor(s, k)
	case "$vocabulary":
		return c.compileVocabulary(s, k)
	case "$comment", "title", "description", "default", "examples", "deprecated", "readOnly", "writeOnly":
		return compileAnnotation(k)
	case "format":
		return c.compileFormat(s, k)
	case "contentEncoding", "contentMediaType", "contentSchema":
		return c.compileContent(s, k)
	case "$defs", "definitions", "properties", "patternProperties", "additionalProperties", "dependentSchemas",
		"items", "additionalItems", "prefixItems", "contains", "propertyNames", "not", "if", "then", "else",
		"unevaluatedProperties", "unevaluatedItems", "allOf", "anyOf", "oneOf", "extends":
		return c.compileApplicator(s, k)
	case "type", "disallow":
		return c.compileType(s, k)
	case "required", "dependentRequired", "dependencies":
		return c.compileRequired(s, k)
	case "const", "enum":
		return c.compileValues(s, k)
	case "pattern":
		return compilePattern(s, k)
	case "uniqueItems":
		return compileUniqueItems(s, k)
	case "multipleOf", "divisibleBy":
		return compileMultipleOf(s, k)
	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "minItems", "maxItems",
		"minProperties", "maxProperties", "minContains", "maxContains":
		return c.compileBound(s, k)
	}
	return k.invalid("unsupported keyword")
}

// compileAnnotation checks the value of an annotation. An annotation adds no
// assertion.
func compileAnnotation(k schemaKeyword) error {
	switch k.name {
	case "$comment", "title", "description":
		_, err := k.text()
		return err
	case "examples":
		if k.value.Kind() != '[' {
			return k.invalid("expected an array")
		}
	case "deprecated", "readOnly", "writeOnly":
		if k.value.Kind() != 't' && k.value.Kind() != 'f' {
			return k.invalid("only boolean values are supported")
		}
	}
	return nil
}

// Path limit. Each schema and each keyword has a path from the document root,
// and the path holds the names of all the members above it. So a long name
// above many schemas can make the paths use memory proportional to the square
// of the schema length. The paths of a compile can use pathBase bytes plus
// pathPerByte for each byte of the documents.
const (
	pathBase    = 1 << 24
	pathPerByte = 64
)

// allowPaths adds the path allowance of the document raw.
func (c *schemaCompiler) allowPaths(raw []byte) {
	if c.pathLimit == 0 {
		c.pathLimit = pathBase
	}
	c.pathLimit += pathPerByte * len(raw)
}

// usePath counts path against the path limit.
func (c *schemaCompiler) usePath(path string) error {
	if c.pathBytes += len(path); c.pathBytes > c.pathLimit {
		return fmt.Errorf("schema: the schema paths need more than %d bytes", c.pathLimit)
	}
	return nil
}

// baseString returns the text of c.base. It makes the text once for each base,
// not once for each schema.
func (c *schemaCompiler) baseString() string {
	if c.baseOf != c.base {
		c.baseOf, c.baseText = c.base, c.base.String()
	}
	return c.baseText
}

// watch adds name to the presence list and returns its index.
func (n *schemaNode) watch(name string) int {
	if n.properties == nil {
		n.properties = map[string]schemaProperty{}
	}
	p, ok := n.properties[name]
	if ok && p.seen >= 0 {
		return p.seen
	}
	p.seen = n.watched
	n.watched++
	n.properties[name] = p
	return p.seen
}
