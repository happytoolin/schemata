package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
)

// schemaPassive lists the keywords that add no assertion of their own: the
// reference, definitions, and annotations.
var schemaPassive = map[string]bool{"id": true, "$ref": true, "$dynamicRef": true, "$recursiveRef": true, "$recursiveAnchor": true, "$defs": true, "definitions": true, "$id": true, "$anchor": true, "$dynamicAnchor": true, "$schema": true, "$comment": true, "title": true, "description": true, "default": true, "examples": true, "deprecated": true, "readOnly": true, "writeOnly": true, "format": true, "contentEncoding": true, "contentMediaType": true, "contentSchema": true}

// schemaFormats lists the format names that the 2020-12 and 2019-09
// specifications define.
// Format is an annotation, so Velo does not check the value. An unknown name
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
	assertFormat  bool                   // CompileOptions.AssertFormat.
	assertContent bool                   // CompileOptions.AssertContent.
	ignore        bool                   // CompileOptions.IgnoreUnknown.
	documents     *schemaDocuments       // Remote documents of this Compile call.
	document      string                 // Path of the root of the document that compileNode reads.
	dialect       string                 // $schema of that document.
	draft         *schemaDraft           // Draft of that dialect.
	vocab         schemaVocab            // Vocabularies of that dialect.
	boolean       bool                   // The next schema can be a boolean before draft 6.

	// detached holds the keyword values that compileNode does not compile
	// as schemas, by path, when ignore is true.
	detached map[string]schemaDetached
}

// compile compiles raw as the root document, then the remote documents that
// it refers to.
func (c *schemaCompiler) compile(raw []byte) (*Schema, error) {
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
	n := new(schemaNode)
	c.nodes[path] = n
	c.resourceOf[n] = c.base.String()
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
	// Before 2019-09, $ref ignores every sibling keyword, also $id. Velo still
	// checks the siblings, as the meta-schema does, and their subschemas are
	// still reference targets.
	_, oldRef := fields["$ref"]
	oldRef = oldRef && c.draft.version < 2019
	idKey := c.draft.idKeyword()
	if value, ok := fields[idKey]; ok && oldRef {
		var id string
		if value.Kind() != '"' || json.Unmarshal(value, &id) != nil {
			return nil, fmt.Errorf("schema %s/%s: expected a string", path, idKey)
		}
		if !uriReference(id) {
			return nil, fmt.Errorf("schema %s/%s: expected a URI reference", path, idKey)
		}
	}
	// $id sets the base URI for every other keyword of this schema, so it is
	// read next.
	if value, ok := fields[idKey]; ok && !oldRef {
		base, err := c.identify(value, path)
		if err != nil {
			return nil, err
		}
		defer func(outer *url.URL) { c.base = outer }(c.base)
		c.base = base
		c.resourceOf[n] = base.String()
	}
	assertFormat := c.assertFormat || c.vocab&vocabFormatAssertion != 0
	// Sorted keys make compile failures stable. Runtime order is documented below.
	keys := slices.Sorted(maps.Keys(fields))
	assertions := 0
	var dependents []schemaDependent
	hasRef := false
	for _, key := range keys {
		value := fields[key]
		keywordPath := pointerChild(path, key)
		invalid := func(message string) (*schemaNode, error) {
			return nil, fmt.Errorf("schema %s: %s", keywordPath, message)
		}
		// The dialect can leave out the vocabulary of a keyword. The keyword
		// is then unknown, and the specification says to ignore it.
		vocab, known := c.draft.keywords[key]
		// In v1, a keyword that starts with "x-" is an annotation, and the
		// specification reserves each keyword that starts with "$".
		if !known && c.draft == draftV1 && strings.HasPrefix(key, "x-") {
			c.detach(keywordPath, value, depth)
			continue
		}
		if !known && (!c.ignore || c.draft == draftV1 && strings.HasPrefix(key, "$")) {
			return invalid("unsupported keyword")
		}
		if !known || vocab&c.vocab == 0 || schemaValueKeywords[key] {
			c.detach(keywordPath, value, depth)
		}
		if !known || vocab&c.vocab == 0 {
			continue
		}
		if !schemaPassive[key] {
			assertions++
		}
		switch key {
		case "$ref", "$dynamicRef", "$recursiveRef":
			var ref string
			if value.Kind() != '"' || json.Unmarshal(value, &ref) != nil {
				return invalid("expected a string")
			}
			if _, ok := fields["$ref"]; ok && key != "$ref" {
				return invalid(key + " with $ref in the same schema is not supported")
			}
			// The specification defines $recursiveRef only for "#".
			if key == "$recursiveRef" && ref != "#" {
				return invalid(`expected "#"`)
			}
			// In v1, $dynamicRef holds the name of a $dynamicAnchor, not a
			// URI. The test suite writes the name after "#".
			if key == "$dynamicRef" && c.draft == draftV1 {
				name := strings.TrimPrefix(ref, "#")
				if !anchorName(name, c.draft.version) {
					return invalid("expected an anchor name")
				}
				c.dynamicRefs[path] = schemaRef{text: ref, resource: c.base.String(), fragment: name, named: true}
				hasRef = true
				break
			}
			target, err := c.resolveURI(ref)
			if err != nil {
				return invalid(err.Error())
			}
			fragment := target.Fragment
			target.Fragment, target.RawFragment = "", ""
			refs := c.refs
			if key != "$ref" {
				refs = c.dynamicRefs
			}
			resource := target.String()
			if resource == draftV1.uri {
				resource = metaV1
			}
			refs[path] = schemaRef{text: ref, resource: resource, fragment: fragment, recursive: key == "$recursiveRef"}
			hasRef = true
		case "$recursiveAnchor":
			if value.Kind() != 't' && value.Kind() != 'f' {
				return invalid("expected a boolean")
			}
			// A $recursiveRef can target only a resource root. The
			// specification leaves true elsewhere unclear, so Velo rejects it.
			if _, ok := fields["$id"]; value.Kind() == 't' && !ok && path != c.document {
				return invalid("expected true only at the root of a resource")
			}
			if value.Kind() == 't' {
				c.dynamic[c.base.String()+"#"] = path
			}
		case "$id", "id", "$schema": // Read before this loop.
		case "$vocabulary":
			// It has an effect only in a meta-schema. See readDialect.
			if _, ok := fields["$id"]; !ok && path != c.document {
				return invalid("expected only at the root of a resource")
			}
			var vocabularies map[string]jsontext.Value
			if value.Kind() != '{' || json.Unmarshal(value, &vocabularies) != nil {
				return invalid("expected an object of absolute URIs and booleans")
			}
			for uri, required := range vocabularies {
				if scheme, ok := uriText(uri, false); !ok || !scheme || required.Kind() != 't' && required.Kind() != 'f' {
					return invalid("expected an object of absolute URIs and booleans")
				}
			}
		case "$anchor", "$dynamicAnchor":
			var name string
			if value.Kind() != '"' || json.Unmarshal(value, &name) != nil {
				return invalid("expected a string")
			}
			// In v1, a $dynamicAnchor is not a fragment, so only a
			// $dynamicRef finds it.
			if key == "$dynamicAnchor" && c.draft == draftV1 {
				if !anchorName(name, c.draft.version) {
					return invalid("expected a name that starts with a letter or underscore")
				}
				uri := c.base.String() + "#" + name
				if _, ok := c.dynamic[uri]; ok {
					return invalid("duplicate dynamic anchor in the same resource")
				}
				c.dynamic[uri] = path
				break
			}
			uri, err := c.anchor(name, path, keywordPath)
			if err != nil {
				return nil, err
			}
			if key == "$dynamicAnchor" {
				c.dynamic[uri] = path
			}
		case "$defs", "definitions":
			if value.Kind() != '{' {
				return invalid("expected an object of schemas")
			}
			var defs map[string]jsontext.Value
			if err := json.Unmarshal(value, &defs); err != nil {
				return nil, err
			}
			for _, name := range slices.Sorted(maps.Keys(defs)) {
				if _, err := c.compileNode(defs[name], pointerChild(keywordPath, name), depth+1); err != nil {
					return nil, err
				}
			}
		case "$comment", "title", "description", "format", "contentEncoding", "contentMediaType":
			if value.Kind() != '"' {
				return invalid("expected a string")
			}
			var text string
			if err := json.Unmarshal(value, &text); err != nil {
				return nil, err
			}
			if key == "contentEncoding" || key == "contentMediaType" {
				if !c.assertContent {
					break
				}
				// MIME names are case-insensitive.
				switch {
				case key == "contentEncoding" && strings.EqualFold(text, "base64"):
					n.base64 = true
				case key == "contentMediaType" && strings.EqualFold(text, "application/json"):
					n.jsonContent = true
				case c.ignore: // An annotation, as an unknown format name.
				case key == "contentEncoding":
					return invalid(fmt.Sprintf("unknown encoding %q", text))
				default:
					return invalid(fmt.Sprintf("unknown media type %q", text))
				}
				// From 2019-09, the content result is apart from the instance
				// result, so the keywords add no assertion.
				if n.base64 || n.jsonContent {
					if n.apart = c.draft.version >= 2019; !n.apart {
						assertions++
					}
				}
				break
			}
			if key != "format" {
				break
			}
			// The format-assertion vocabulary requires a compile error for an
			// unknown name.
			known := c.draft.formats[text]
			if !known && (!c.ignore || c.vocab&vocabFormatAssertion != 0) {
				return invalid(fmt.Sprintf("unknown format %q", text))
			}
			if known && assertFormat {
				check, own := c.draft.checks[text]
				if !own {
					check = schemaFormatChecks[text]
				}
				switch {
				case check != nil:
					n.format = check
					assertions++
				case !c.ignore:
					return invalid(fmt.Sprintf("format %q has no check", text))
				}
			}
		case "contentSchema":
			child, err := c.compileNode(value, keywordPath, depth+1)
			if err != nil {
				return nil, err
			}
			// Without a checked contentMediaType, contentSchema is an
			// annotation, as the specification says. contentMediaType sorts
			// first, so jsonContent is already set. Only drafts with an apart
			// content result have contentSchema.
			if n.jsonContent {
				n.content = child
			}
		case "default": // Annotation only; never inserts or validates a value.
		case "examples":
			if value.Kind() != '[' {
				return invalid("expected an array")
			}
		case "deprecated", "readOnly", "writeOnly", "uniqueItems":
			if value.Kind() != 't' && value.Kind() != 'f' {
				return invalid("only boolean values are supported")
			}
			if key == "uniqueItems" {
				n.unique = value.Kind() == 't'
			}
		case "additionalProperties":
			c.boolean = true
			child, err := c.compileNode(value, keywordPath, depth+1)
			if err != nil {
				return nil, err
			}
			// False keeps its own rule name. True adds no rule, but it still
			// evaluates the remaining members for unevaluatedProperties.
			n.anyExtra = true
			switch value.Kind() {
			case 'f':
				n.closed = true
			case '{':
				n.additional = child
			}
		case "multipleOf", "divisibleBy":
			if value.Kind() != '0' {
				return invalid("expected a positive number")
			}
			m := parseDecimal(string(value))
			if m.neg || m.digits == "" {
				return invalid("expected a positive number")
			}
			n.bounds = append(n.bounds, schemaBound{rule: key, value: m, kind: numberType, multiple: true})
		case "type", "disallow":
			if c.draft.version == 3 {
				types, schemas, err := c.unionTypes(value, keywordPath, depth)
				if err != nil {
					return nil, err
				}
				if key == "type" {
					n.types, n.typeSchemas, n.wholeInt = types, schemas, types&integerType != 0
				} else {
					n.disallow = &schemaNode{types: types, typeSchemas: schemas, wholeInt: types&integerType != 0, replay: schemas != nil}
				}
				break
			}
			var names []string
			if value.Kind() == '"' {
				var name string
				if err := json.Unmarshal(value, &name); err != nil {
					return nil, err
				}
				names = []string{name}
			} else if value.Kind() == '[' {
				if err := json.Unmarshal(value, &names); err != nil {
					return invalid("expected type names")
				}
			}
			if len(names) == 0 {
				return invalid("expected a type name or nonempty array")
			}
			for _, name := range names {
				bit := schemaTypes[name]
				if bit == 0 || n.types&bit != 0 {
					return invalid("unknown or duplicate type")
				}
				n.types |= bit
			}
			n.wholeInt = n.types&integerType != 0 && c.draft.version < 6
		case "properties":
			if value.Kind() != '{' {
				return invalid("expected an object")
			}
			var props map[string]jsontext.Value
			if err := json.Unmarshal(value, &props); err != nil {
				return nil, err
			}
			n.properties = make(map[string]schemaProperty, len(props))
			propNames := slices.Sorted(maps.Keys(props))
			for _, name := range propNames {
				child, err := c.compileNode(props[name], pointerChild(keywordPath, name), depth+1)
				if err != nil {
					return nil, err
				}
				n.properties[name] = schemaProperty{node: child, seen: -1}
				if c.draft.version == 3 && draft3Required(props[name]) {
					n.required = append(n.required, name)
				}
			}
		case "required":
			// In draft 3, required is a boolean in a property schema, and
			// properties reads it.
			if c.draft.version == 3 {
				if value.Kind() != 't' && value.Kind() != 'f' {
					return invalid("expected a boolean")
				}
				break
			}
			var names []jsontext.Value
			if value.Kind() != '[' || json.Unmarshal(value, &names) != nil {
				return invalid("expected unique property names")
			}
			for _, rawName := range names {
				var name string
				if rawName.Kind() != '"' || json.Unmarshal(rawName, &name) != nil {
					return invalid("expected property names")
				}
				n.required = append(n.required, name)
			}
			// The draft 4 meta-schema requires at least one name.
			if len(names) == 0 && c.draft.version < 6 {
				return invalid("expected a nonempty array of property names")
			}
			if !velo.Unique(n.required) {
				return invalid("expected unique property names")
			}
		case "items", "additionalItems", "not", "propertyNames", "contains", "if", "then", "else", "unevaluatedProperties", "unevaluatedItems":
			// Before 2020-12, an array of items schemas works as prefixItems.
			if key == "items" && value.Kind() == '[' && c.draft.version < 2020 {
				// The draft 3 meta-schema allows an empty array.
				var schemas []jsontext.Value
				if c.draft.version == 3 && json.Unmarshal(value, &schemas) == nil && len(schemas) == 0 {
					break
				}
				prefix, err := c.compileSchemas(value, keywordPath, depth)
				if err != nil {
					return nil, err
				}
				n.prefix = prefix
				break
			}
			c.boolean = key == "additionalItems"
			child, err := c.compileNode(value, keywordPath, depth+1)
			if err != nil {
				return nil, err
			}
			switch key {
			case "items":
				n.items = child
			case "additionalItems":
				// It applies only after an array of items schemas. False
				// reports its own rule, as additionalProperties does.
				if fields["items"].Kind() == '[' {
					n.items = child
					n.closedItems = value.Kind() == 'f'
				}
			case "not":
				n.not = child
			case "contains":
				n.contains = child
				n.oldContains = c.draft.version < 2020
			case "if":
				n.ifNode = child
			case "then":
				n.thenNode = child
			case "else":
				n.elseNode = child
			case "unevaluatedProperties":
				n.unevalObj = child
			case "unevaluatedItems":
				n.unevalArr = child
			default:
				n.names = child
			}
		case "dependentSchemas":
			if value.Kind() != '{' {
				return invalid("expected an object of schemas")
			}
			var schemas map[string]jsontext.Value
			if err := json.Unmarshal(value, &schemas); err != nil {
				return nil, err
			}
			for _, name := range slices.Sorted(maps.Keys(schemas)) {
				child, err := c.compileNode(schemas[name], pointerChild(keywordPath, name), depth+1)
				if err != nil {
					return nil, err
				}
				n.dependents = append(n.dependents, schemaDependentSchema{name: name, node: child})
			}
		case "dependentRequired", "dependencies":
			// In dependencies, an array works as in dependentRequired, and a
			// schema works as in dependentSchemas. This is the draft 7 meaning.
			var deps map[string]jsontext.Value
			if value.Kind() != '{' || json.Unmarshal(value, &deps) != nil {
				return invalid("expected an object of property name arrays")
			}
			for _, name := range slices.Sorted(maps.Keys(deps)) {
				// In draft 3, a value can be one name.
				if c.draft.version == 3 && deps[name].Kind() == '"' {
					deps[name] = jsontext.Value("[" + string(deps[name]) + "]")
				}
				if key == "dependencies" && deps[name].Kind() != '[' {
					child, err := c.compileNode(deps[name], pointerChild(keywordPath, name), depth+1)
					if err != nil {
						return nil, err
					}
					n.dependents = append(n.dependents, schemaDependentSchema{name: name, node: child})
					continue
				}
				var rawNames []jsontext.Value
				if deps[name].Kind() != '[' || json.Unmarshal(deps[name], &rawNames) != nil {
					return invalid("expected an object of property name arrays")
				}
				var targets []string
				for _, rawName := range rawNames {
					var target string
					if rawName.Kind() != '"' || json.Unmarshal(rawName, &target) != nil {
						return invalid("expected property names")
					}
					targets = append(targets, target)
				}
				if len(targets) == 0 && c.draft.version == 4 {
					return invalid("expected nonempty arrays of property names")
				}
				if !velo.Unique(targets) {
					return invalid("expected unique property names")
				}
				dependents = append(dependents, schemaDependent{rule: key, name: name, targets: targets})
			}
		case "pattern":
			var source string
			if value.Kind() != '"' || json.Unmarshal(value, &source) != nil {
				return invalid("expected a string")
			}
			re, err := ecmaregex.Compile(source)
			if err != nil {
				return invalid("pattern: " + err.Error())
			}
			n.pattern = &re
		case "patternProperties":
			if value.Kind() != '{' {
				return invalid("expected an object of schemas")
			}
			var props map[string]jsontext.Value
			if err := json.Unmarshal(value, &props); err != nil {
				return nil, err
			}
			for _, source := range slices.Sorted(maps.Keys(props)) {
				childPath := pointerChild(keywordPath, source)
				re, err := ecmaregex.Compile(source)
				if err != nil {
					return nil, fmt.Errorf("schema %s: pattern: %v", childPath, err)
				}
				child, err := c.compileNode(props[source], childPath, depth+1)
				if err != nil {
					return nil, err
				}
				n.patterns = append(n.patterns, schemaPattern{re: re, node: child})
			}
		case "extends":
			// One schema or an array of schemas, as allOf.
			if value.Kind() != '[' {
				child, err := c.compileNode(value, keywordPath, depth+1)
				if err != nil {
					return nil, err
				}
				n.allOf = []*schemaNode{child}
				break
			}
			var schemas []jsontext.Value
			if err := json.Unmarshal(value, &schemas); err != nil {
				return nil, err
			}
			for i, schema := range schemas {
				child, err := c.compileNode(schema, pointerChild(keywordPath, strconv.Itoa(i)), depth+1)
				if err != nil {
					return nil, err
				}
				n.allOf = append(n.allOf, child)
			}
		case "allOf", "anyOf", "oneOf", "prefixItems":
			children, err := c.compileSchemas(value, keywordPath, depth)
			if err != nil {
				return nil, err
			}
			switch key {
			case "allOf":
				n.allOf = children
			case "anyOf":
				n.anyOf = children
			case "oneOf":
				n.oneOf = children
			default:
				n.prefix = children
			}
		case "const", "enum":
			v := schemaValues{rule: key}
			d := jsontext.NewDecoder(bytes.NewReader(value))
			if key == "const" {
				if err := v.read(d); err != nil {
					return nil, err
				}
			} else {
				if value.Kind() != '[' {
					return invalid("expected an array")
				}
				if _, err := d.ReadToken(); err != nil {
					return nil, err
				}
				count := 0
				for ; d.PeekKind() != ']'; count++ {
					if err := v.read(d); err != nil {
						return nil, err
					}
				}
				// The meta-schemas before 2019-09 require this.
				if c.draft.version < 2019 {
					if unique, err := uniqueItems(value); err != nil || !unique || count == 0 {
						return invalid("expected a nonempty array of unique values")
					}
				}
			}
			n.values = append(n.values, v)
			n.containers = n.containers || len(v.containers) > 0
		case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "minItems", "maxItems", "minProperties", "maxProperties", "minContains", "maxContains":
			// Before draft 6, exclusiveMaximum and exclusiveMinimum are
			// booleans. True makes maximum or minimum exclusive.
			if c.draft.version < 6 && strings.HasPrefix(key, "exclusive") {
				bound := strings.ToLower(key[len("exclusive"):])
				if value.Kind() != 't' && value.Kind() != 'f' {
					return invalid("expected a boolean")
				}
				if _, ok := fields[bound]; !ok {
					return invalid("expected " + bound + " in the same schema")
				}
				break
			}
			if value.Kind() != '0' {
				return invalid("expected a number")
			}
			b := schemaBound{rule: key, value: parseDecimal(string(value)), kind: numberType, lower: strings.Contains(key, "inimum") || strings.HasPrefix(key, "min"), exclusive: strings.HasPrefix(key, "exclusive")}
			switch {
			case strings.HasSuffix(key, "Length"):
				b.kind = stringType
			case strings.HasSuffix(key, "Items"):
				b.kind = arrayType
			case strings.HasSuffix(key, "Properties"):
				b.kind = objectType
			case strings.HasSuffix(key, "Contains"):
				b.kind = containsKind
				n.minContain = n.minContain || b.lower
				n.maxContain = n.maxContain || !b.lower
				n.oneContains = c.draft == draftV1
			}
			if b.kind != numberType && (b.value.neg || !b.value.integer() || c.draft.version < 6 && !wholeInteger(string(value))) {
				return invalid("expected a nonnegative integer")
			}
			if c.draft.version < 6 && (key == "maximum" || key == "minimum") {
				b.exclusive = fields["exclusiveM"+key[1:]].Kind() == 't'
			}
			n.bounds = append(n.bounds, b)
		default:
			return invalid("unsupported keyword")
		}
	}
	if oldRef {
		*n = schemaNode{refOnly: true}
		return n, nil
	}
	n.refOnly = hasRef && assertions == 0
	n.replay = hasRef && assertions > 0 || len(n.allOf)+len(n.anyOf)+len(n.oneOf) > 0 || n.not != nil || n.typeSchemas != nil || n.disallow != nil ||
		n.ifNode != nil && (n.thenNode != nil || n.elseNode != nil) || len(n.dependents) > 0 || n.unevalObj != nil || n.unevalArr != nil
	// Required names come first in the presence list, so their indexes match
	// their positions in n.required.
	for _, name := range n.required {
		n.watch(name)
	}
	for _, dep := range dependents {
		dep.seen = n.watch(dep.name)
		for _, target := range dep.targets {
			dep.targetSeen = append(dep.targetSeen, n.watch(target))
		}
		n.dependent = append(n.dependent, dep)
	}
	return n, nil
}

// schemaTypes has the bit of each type name.
var schemaTypes = map[string]uint8{"object": objectType, "array": arrayType, "string": stringType, "number": numberType, "integer": integerType, "boolean": booleanType, "null": nullType}

// unionTypes reads a draft 3 type or disallow: a type name, or an array of
// unique type names and schemas. "any" names each type.
func (c *schemaCompiler) unionTypes(value jsontext.Value, path string, depth int) (uint8, []*schemaNode, error) {
	items := []jsontext.Value{value}
	if value.Kind() == '[' {
		if json.Unmarshal(value, &items) != nil || len(items) == 0 {
			return 0, nil, fmt.Errorf("schema %s: expected a type name or nonempty array", path)
		}
		if unique, err := uniqueItems(value); err != nil || !unique {
			return 0, nil, fmt.Errorf("schema %s: unknown or duplicate type", path)
		}
	}
	var types uint8
	var schemas []*schemaNode
	for i, item := range items {
		if item.Kind() == '{' && value.Kind() == '[' {
			child, err := c.compileNode(item, pointerChild(path, strconv.Itoa(i)), depth+1)
			if err != nil {
				return 0, nil, err
			}
			schemas = append(schemas, child)
			continue
		}
		var name string
		if item.Kind() != '"' || json.Unmarshal(item, &name) != nil {
			return 0, nil, fmt.Errorf("schema %s: expected type names and schemas", path)
		}
		bit := schemaTypes[name]
		if name == "any" {
			bit = objectType | arrayType | stringType | numberType | integerType | booleanType | nullType
		}
		if bit == 0 {
			return 0, nil, fmt.Errorf("schema %s: unknown or duplicate type", path)
		}
		types |= bit
	}
	return types, schemas, nil
}

// draft3Required reports whether the draft 3 schema raw has required true.
// Velo reads it also next to $ref, as other draft 3 validators do.
func draft3Required(raw jsontext.Value) bool {
	var schema struct {
		Required bool `json:"required"`
	}
	return raw.Kind() == '{' && json.Unmarshal(raw, &schema) == nil && schema.Required
}

// compileSchemas compiles the nonempty array of schemas of the keyword at path.
func (c *schemaCompiler) compileSchemas(value jsontext.Value, path string, depth int) ([]*schemaNode, error) {
	var schemas []jsontext.Value
	if value.Kind() != '[' || json.Unmarshal(value, &schemas) != nil || len(schemas) == 0 {
		return nil, fmt.Errorf("schema %s: expected a nonempty array of schemas", path)
	}
	children := make([]*schemaNode, len(schemas))
	for i, schema := range schemas {
		child, err := c.compileNode(schema, pointerChild(path, strconv.Itoa(i)), depth+1)
		if err != nil {
			return nil, err
		}
		children[i] = child
	}
	return children, nil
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
