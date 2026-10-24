package velo

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// schemaPassive lists the keywords that add no assertion of their own: the
// reference, definitions, and annotations.
var schemaPassive = map[string]bool{"$ref": true, "$defs": true, "$schema": true, "$comment": true, "title": true, "description": true, "default": true, "examples": true, "deprecated": true, "readOnly": true, "writeOnly": true}

type schemaCompiler struct {
	nodes map[string]*schemaNode
	refs  map[string]string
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
	n := new(schemaNode)
	c.nodes[path] = n
	if bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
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
	// Sorted keys make compile failures stable. Runtime order is documented below.
	keys := slices.Sorted(maps.Keys(fields))
	assertions := 0
	for _, key := range keys {
		if !schemaPassive[key] {
			assertions++
		}
		value := fields[key]
		keywordPath := pointerChild(path, key)
		invalid := func(message string) (*schemaNode, error) {
			return nil, fmt.Errorf("schema %s: %s", keywordPath, message)
		}
		switch key {
		case "$ref":
			var ref string
			if value.Kind() != '"' || json.Unmarshal(value, &ref) != nil {
				return invalid("expected a string")
			}
			c.refs[path] = ref
		case "$defs":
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
		case "$schema", "$comment", "title", "description":
			if value.Kind() != '"' {
				return invalid("expected a string")
			}
			var text string
			if err := json.Unmarshal(value, &text); err != nil {
				return nil, err
			}
			if key == "$schema" && text != "https://json-schema.org/draft/2020-12/schema" {
				return invalid("only the 2020-12 subset is supported")
			}
		case "default": // Annotation only; never inserts or validates a value.
		case "examples":
			if value.Kind() != '[' {
				return invalid("expected an array")
			}
		case "deprecated", "readOnly", "writeOnly", "additionalProperties", "uniqueItems":
			if value.Kind() != 't' && value.Kind() != 'f' {
				return invalid("only boolean values are supported")
			}
			switch key {
			case "additionalProperties":
				n.closed = value.Kind() == 'f'
			case "uniqueItems":
				n.unique = value.Kind() == 't'
			}
		case "multipleOf":
			if value.Kind() != '0' {
				return invalid("expected a positive number")
			}
			m := parseDecimal(string(value))
			if m.neg || m.digits == "" {
				return invalid("expected a positive number")
			}
			n.bounds = append(n.bounds, schemaBound{rule: key, value: m, kind: numberType, multiple: true})
		case "type":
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
				bit := map[string]uint8{"object": objectType, "array": arrayType, "string": stringType, "number": numberType, "integer": integerType, "boolean": booleanType, "null": nullType}[name]
				if bit == 0 || n.types&bit != 0 {
					return invalid("unknown or duplicate type")
				}
				n.types |= bit
			}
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
				n.properties[name] = schemaProperty{node: child, required: -1}
			}
		case "required":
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
			if !Unique(n.required) {
				return invalid("expected unique property names")
			}
		case "items", "not", "propertyNames", "contains":
			child, err := c.compileNode(value, keywordPath, depth+1)
			if err != nil {
				return nil, err
			}
			switch key {
			case "items":
				n.items = child
			case "not":
				n.not = child
			case "contains":
				n.contains = child
			default:
				n.names = child
			}
		case "pattern":
			var source string
			if value.Kind() != '"' || json.Unmarshal(value, &source) != nil {
				return invalid("expected a string")
			}
			re, err := compileECMA(source)
			if err != nil {
				return invalid("pattern: " + err.Error())
			}
			n.pattern = re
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
				re, err := compileECMA(source)
				if err != nil {
					return nil, fmt.Errorf("schema %s: pattern: %v", childPath, err)
				}
				child, err := c.compileNode(props[source], childPath, depth+1)
				if err != nil {
					return nil, err
				}
				n.patterns = append(n.patterns, schemaPattern{re: re, node: child})
			}
		case "allOf", "anyOf", "oneOf", "prefixItems":
			var schemas []jsontext.Value
			if value.Kind() != '[' || json.Unmarshal(value, &schemas) != nil || len(schemas) == 0 {
				return invalid("expected a nonempty array of schemas")
			}
			children := make([]*schemaNode, len(schemas))
			for i, schema := range schemas {
				child, err := c.compileNode(schema, pointerChild(keywordPath, strconv.Itoa(i)), depth+1)
				if err != nil {
					return nil, err
				}
				children[i] = child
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
				for d.PeekKind() != ']' {
					if err := v.read(d); err != nil {
						return nil, err
					}
				}
			}
			n.values = append(n.values, v)
			n.containers = n.containers || len(v.containers) > 0
		case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "minItems", "maxItems", "minProperties", "maxProperties", "minContains", "maxContains":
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
			}
			if b.kind != numberType && (b.value.neg || !b.value.integer()) {
				return invalid("expected a nonnegative integer")
			}
			n.bounds = append(n.bounds, b)
		default:
			return invalid("unsupported keyword")
		}
	}
	_, hasRef := fields["$ref"]
	n.refOnly = hasRef && assertions == 0
	n.replay = hasRef && assertions > 0 || len(n.allOf)+len(n.anyOf)+len(n.oneOf) > 0 || n.not != nil
	if len(n.required) > 0 && n.properties == nil {
		n.properties = make(map[string]schemaProperty, len(n.required))
	}
	for i, name := range n.required {
		p := n.properties[name]
		p.required = i
		n.properties[name] = p
	}
	return n, nil
}
