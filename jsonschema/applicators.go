package jsonschema

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/happytoolin/velo/internal/ecmaregex"
)

// compileApplicator reads a keyword whose value holds subschemas.
func (c *schemaCompiler) compileApplicator(s *nodeState, k schemaKeyword) error {
	n := s.n
	switch k.name {
	case "$defs", "definitions":
		_, err := c.compileSchemaMap(s, k)
		return err
	case "properties":
		children, err := c.compileSchemaMap(s, k)
		if err != nil {
			return err
		}
		n.properties = make(map[string]schemaProperty, len(children))
		for _, child := range children {
			n.properties[child.name] = schemaProperty{node: child.node, seen: -1}
			// In draft 3, required is a boolean in a property schema.
			if c.draft.version == 3 && draft3Required(child.raw) {
				n.required = append(n.required, child.name)
			}
		}
	case "dependentSchemas":
		children, err := c.compileSchemaMap(s, k)
		if err != nil {
			return err
		}
		for _, child := range children {
			n.dependents = append(n.dependents, schemaDependentSchema{name: child.name, node: child.node})
		}
	case "patternProperties":
		return c.compilePatternProperties(s, k)
	case "additionalProperties":
		c.boolean = true
		child, err := c.compileNode(k.value, k.path, s.depth+1)
		if err != nil {
			return err
		}
		// False keeps its own rule name. True adds no rule, but it still
		// evaluates the remaining members for unevaluatedProperties.
		n.anyExtra = true
		switch k.value.Kind() {
		case 'f':
			n.closed = true
		case '{':
			n.additional = child
		}
	case "allOf", "anyOf", "oneOf", "prefixItems":
		children, err := c.compileSchemas(k.value, k.path, s.depth)
		if err != nil {
			return err
		}
		switch k.name {
		case "allOf":
			n.allOf = children
		case "anyOf":
			n.anyOf = children
		case "oneOf":
			n.oneOf = children
		default:
			n.prefix = children
		}
	case "extends":
		// One schema or an array of schemas, as allOf.
		if k.value.Kind() != '[' {
			child, err := c.compileNode(k.value, k.path, s.depth+1)
			if err != nil {
				return err
			}
			n.allOf = []*schemaNode{child}
			return nil
		}
		var schemas []jsontext.Value
		if err := json.Unmarshal(k.value, &schemas); err != nil {
			return err
		}
		for i, schema := range schemas {
			child, err := c.compileNode(schema, pointerChild(k.path, strconv.Itoa(i)), s.depth+1)
			if err != nil {
				return err
			}
			n.allOf = append(n.allOf, child)
		}
	default:
		return c.compileSubschema(s, k)
	}
	return nil
}

// compilePatternProperties reads patternProperties. Each name is a regular
// expression.
func (c *schemaCompiler) compilePatternProperties(s *nodeState, k schemaKeyword) error {
	if k.value.Kind() != '{' {
		return k.invalid("expected an object of schemas")
	}
	var props map[string]jsontext.Value
	if err := json.Unmarshal(k.value, &props); err != nil {
		return err
	}
	for _, source := range slices.Sorted(maps.Keys(props)) {
		childPath := pointerChild(k.path, source)
		re, err := ecmaregex.Compile(source)
		if err != nil {
			return fmt.Errorf("schema %s: pattern: %v", childPath, err)
		}
		child, err := c.compileNode(props[source], childPath, s.depth+1)
		if err != nil {
			return err
		}
		s.n.patterns = append(s.n.patterns, schemaPattern{re: re, node: child})
	}
	return nil
}

// compileSubschema reads a keyword whose value is one schema: items,
// additionalItems, contains, propertyNames, not, if, then, else,
// unevaluatedProperties, or unevaluatedItems.
func (c *schemaCompiler) compileSubschema(s *nodeState, k schemaKeyword) error {
	n := s.n
	// Before 2020-12, an array of items schemas works as prefixItems.
	if k.name == "items" && k.value.Kind() == '[' && c.draft.version < 2020 {
		// The draft 3 meta-schema allows an empty array.
		var schemas []jsontext.Value
		if c.draft.version == 3 && json.Unmarshal(k.value, &schemas) == nil && len(schemas) == 0 {
			return nil
		}
		prefix, err := c.compileSchemas(k.value, k.path, s.depth)
		if err != nil {
			return err
		}
		n.prefix = prefix
		return nil
	}
	c.boolean = k.name == "additionalItems"
	child, err := c.compileNode(k.value, k.path, s.depth+1)
	if err != nil {
		return err
	}
	switch k.name {
	case "items":
		n.items = child
	case "additionalItems":
		// It applies only after an array of items schemas. False reports its
		// own rule, as additionalProperties does.
		if s.fields["items"].Kind() == '[' {
			n.items = child
			n.closedItems = k.value.Kind() == 'f'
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
	return nil
}

// namedSchema is one member of a keyword value that maps names to schemas.
type namedSchema struct {
	name string
	raw  jsontext.Value
	node *schemaNode
}

// compileSchemaMap compiles the object of schemas of the keyword k, in name
// order.
func (c *schemaCompiler) compileSchemaMap(s *nodeState, k schemaKeyword) ([]namedSchema, error) {
	if k.value.Kind() != '{' {
		if k.name == "properties" {
			return nil, k.invalid("expected an object")
		}
		return nil, k.invalid("expected an object of schemas")
	}
	var schemas map[string]jsontext.Value
	if err := json.Unmarshal(k.value, &schemas); err != nil {
		return nil, err
	}
	children := make([]namedSchema, 0, len(schemas))
	for _, name := range slices.Sorted(maps.Keys(schemas)) {
		child, err := c.compileNode(schemas[name], pointerChild(k.path, name), s.depth+1)
		if err != nil {
			return nil, err
		}
		children = append(children, namedSchema{name: name, raw: schemas[name], node: child})
	}
	return children, nil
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

// draft3Required reports whether the draft 3 schema raw has required true.
// Velo reads it also next to $ref, as other draft 3 validators do.
func draft3Required(raw jsontext.Value) bool {
	var schema struct {
		Required bool `json:"required"`
	}
	return raw.Kind() == '{' && json.Unmarshal(raw, &schema) == nil && schema.Required
}
