package schemata

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/happytoolin/schemata/internal/ecmaregex"
)

// schemaTypes has the bit of each type name.
var schemaTypes = map[string]uint8{"object": objectType, "array": arrayType, "string": stringType, "number": numberType, "integer": integerType, "boolean": booleanType, "null": nullType}

// compileType reads type, or the draft 3 disallow.
func (c *schemaCompiler) compileType(s *nodeState, k schemaKeyword) error {
	n := s.n
	if c.draft.version == 3 {
		types, schemas, err := c.unionTypes(k.value, k.path, s.depth)
		if err != nil {
			return err
		}
		if k.name == "type" {
			n.types, n.typeSchemas, n.wholeInt = types, schemas, types&integerType != 0
		} else {
			n.disallow = &schemaNode{types: types, typeSchemas: schemas, wholeInt: types&integerType != 0, replay: schemas != nil}
		}
		return nil
	}
	var names []string
	if k.value.Kind() == '"' {
		var name string
		if err := json.Unmarshal(k.value, &name); err != nil {
			return err
		}
		names = []string{name}
	} else if k.value.Kind() == '[' {
		if err := json.Unmarshal(k.value, &names); err != nil {
			return k.invalid("expected type names")
		}
	}
	if len(names) == 0 {
		return k.invalid("expected a type name or nonempty array")
	}
	for _, name := range names {
		bit := schemaTypes[name]
		if bit == 0 || n.types&bit != 0 {
			return k.invalid("unknown or duplicate type")
		}
		n.types |= bit
	}
	n.wholeInt = n.types&integerType != 0 && c.draft.version < 6
	return nil
}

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
		bit, err := unionTypeName(item, path)
		if err != nil {
			return 0, nil, err
		}
		types |= bit
	}
	return types, schemas, nil
}

// unionTypeName returns the type bits of item, a type name in the draft 3
// type or disallow at path. "any" names each type.
func unionTypeName(item jsontext.Value, path string) (uint8, error) {
	var name string
	if item.Kind() != '"' || json.Unmarshal(item, &name) != nil {
		return 0, fmt.Errorf("schema %s: expected type names and schemas", path)
	}
	bit := schemaTypes[name]
	if name == "any" {
		bit = objectType | arrayType | stringType | numberType | integerType | booleanType | nullType
	}
	if bit == 0 {
		return 0, fmt.Errorf("schema %s: unknown or duplicate type", path)
	}
	return bit, nil
}

// compileRequired reads required, dependentRequired, or dependencies.
func (c *schemaCompiler) compileRequired(s *nodeState, k schemaKeyword) error {
	n := s.n
	if k.name != "required" {
		return c.compileDependencies(s, k)
	}
	// In draft 3, required is a boolean in a property schema, and properties
	// reads it.
	if c.draft.version == 3 {
		if k.value.Kind() != 't' && k.value.Kind() != 'f' {
			return k.invalid("expected a boolean")
		}
		return nil
	}
	var names []jsontext.Value
	if k.value.Kind() != '[' || json.Unmarshal(k.value, &names) != nil {
		return k.invalid("expected unique property names")
	}
	for _, rawName := range names {
		var name string
		if rawName.Kind() != '"' || json.Unmarshal(rawName, &name) != nil {
			return k.invalid("expected property names")
		}
		n.required = append(n.required, name)
	}
	// The draft 4 meta-schema requires at least one name.
	if len(names) == 0 && c.draft.version < 6 {
		return k.invalid("expected a nonempty array of property names")
	}
	if !distinct(n.required) {
		return k.invalid("expected unique property names")
	}
	return nil
}

// compileDependencies reads dependentRequired or dependencies. In
// dependencies, an array works as in dependentRequired, and a schema works as
// in dependentSchemas. This is the draft 7 meaning.
func (c *schemaCompiler) compileDependencies(s *nodeState, k schemaKeyword) error {
	var deps map[string]jsontext.Value
	if k.value.Kind() != '{' || json.Unmarshal(k.value, &deps) != nil {
		return k.invalid("expected an object of property name arrays")
	}
	for _, name := range slices.Sorted(maps.Keys(deps)) {
		// In draft 3, a value can be one name.
		if c.draft.version == 3 && deps[name].Kind() == '"' {
			deps[name] = jsontext.Value("[" + string(deps[name]) + "]")
		}
		if k.name == "dependencies" && deps[name].Kind() != '[' {
			child, err := c.compileNode(deps[name], pointerChild(k.path, name), s.depth+1)
			if err != nil {
				return err
			}
			s.n.dependents = append(s.n.dependents, schemaDependentSchema{name: name, node: child})
			continue
		}
		targets, err := c.dependencyNames(k, deps[name])
		if err != nil {
			return err
		}
		s.dependents = append(s.dependents, schemaDependent{rule: k.name, name: name, targets: targets})
	}
	return nil
}

// dependencyNames reads value, an array of unique property names in the
// dependentRequired or dependencies keyword k.
func (c *schemaCompiler) dependencyNames(k schemaKeyword, value jsontext.Value) ([]string, error) {
	var rawNames []jsontext.Value
	if value.Kind() != '[' || json.Unmarshal(value, &rawNames) != nil {
		return nil, k.invalid("expected an object of property name arrays")
	}
	var targets []string
	for _, rawName := range rawNames {
		var target string
		if rawName.Kind() != '"' || json.Unmarshal(rawName, &target) != nil {
			return nil, k.invalid("expected property names")
		}
		targets = append(targets, target)
	}
	if len(targets) == 0 && c.draft.version == 4 {
		return nil, k.invalid("expected nonempty arrays of property names")
	}
	if !distinct(targets) {
		return nil, k.invalid("expected unique property names")
	}
	return targets, nil
}

// compileValues reads const or enum.
func (c *schemaCompiler) compileValues(s *nodeState, k schemaKeyword) error {
	v := schemaValues{rule: k.name}
	d := jsontext.NewDecoder(bytes.NewReader(k.value))
	var err error
	if k.name == "const" {
		err = v.read(d)
	} else {
		err = c.readEnum(&v, d, k)
	}
	if err != nil {
		return err
	}
	v.buildIndex()
	s.n.values = append(s.n.values, v)
	s.n.containers = s.n.containers || len(v.containers) > 0
	return nil
}

// readEnum reads the values of the enum keyword k from d into v.
func (c *schemaCompiler) readEnum(v *schemaValues, d *jsontext.Decoder, k schemaKeyword) error {
	if k.value.Kind() != '[' {
		return k.invalid("expected an array")
	}
	if _, err := d.ReadToken(); err != nil {
		return err
	}
	count := 0
	for ; d.PeekKind() != ']'; count++ {
		if err := v.read(d); err != nil {
			return err
		}
	}
	// The meta-schemas before 2019-09 require this.
	if c.draft.version < 2019 {
		if unique, err := uniqueItems(k.value); err != nil || !unique || count == 0 {
			return k.invalid("expected a nonempty array of unique values")
		}
	}
	return nil
}

// compilePattern reads pattern.
func compilePattern(s *nodeState, k schemaKeyword) error {
	var source string
	if k.value.Kind() != '"' || json.Unmarshal(k.value, &source) != nil {
		return k.invalid("expected a string")
	}
	re, err := ecmaregex.Compile(source)
	if err != nil {
		return k.invalid("pattern: " + err.Error())
	}
	s.n.pattern = &re
	return nil
}

// compileBound reads a numeric or count bound.
func (c *schemaCompiler) compileBound(s *nodeState, k schemaKeyword) error {
	n, key, value := s.n, k.name, k.value
	// Before draft 6, exclusiveMaximum and exclusiveMinimum are booleans.
	// True makes maximum or minimum exclusive.
	if c.draft.version < 6 && strings.HasPrefix(key, "exclusive") {
		return compileExclusiveFlag(s, k)
	}
	if value.Kind() != '0' {
		return k.invalid("expected a number")
	}
	b := schemaBound{rule: key, value: parseDecimal(string(value)), kind: boundKind(key), lower: strings.Contains(key, "inimum") || strings.HasPrefix(key, "min"), exclusive: strings.HasPrefix(key, "exclusive")}
	if b.kind == containsKind {
		n.minContain = n.minContain || b.lower
		n.maxContain = n.maxContain || !b.lower
		n.oneContains = c.draft == draftV1
	}
	if b.kind != numberType && (b.value.neg || !b.value.integer() || c.draft.version < 6 && !wholeInteger(string(value))) {
		return k.invalid("expected a nonnegative integer")
	}
	if b.kind != numberType {
		b.count = b.value.count()
	}
	if c.draft.version < 6 && (key == "maximum" || key == "minimum") {
		b.exclusive = s.fields["exclusiveM"+key[1:]].Kind() == 't'
	}
	n.bounds = append(n.bounds, b)
	return nil
}

// boundKind returns the kind of value that the bound keyword key limits: a
// type bit, or containsKind for the number of items that satisfy contains.
func boundKind(key string) uint8 {
	switch {
	case strings.HasSuffix(key, "Length"):
		return stringType
	case strings.HasSuffix(key, "Items"):
		return arrayType
	case strings.HasSuffix(key, "Properties"):
		return objectType
	case strings.HasSuffix(key, "Contains"):
		return containsKind
	}
	return numberType
}

// compileUniqueItems reads uniqueItems.
func compileUniqueItems(s *nodeState, k schemaKeyword) error {
	if k.value.Kind() != 't' && k.value.Kind() != 'f' {
		return k.invalid("only boolean values are supported")
	}
	s.n.unique = k.value.Kind() == 't'
	return nil
}

// compileMultipleOf reads multipleOf, or the draft 3 divisibleBy.
func compileMultipleOf(s *nodeState, k schemaKeyword) error {
	if k.value.Kind() != '0' {
		return k.invalid("expected a positive number")
	}
	m := parseDecimal(string(k.value))
	if m.neg || m.digits == "" {
		return k.invalid("expected a positive number")
	}
	s.n.bounds = append(s.n.bounds, schemaBound{rule: k.name, value: m, kind: numberType, multiple: true})
	return nil
}

// compileExclusiveFlag reads exclusiveMaximum or exclusiveMinimum before draft
// 6: a boolean next to maximum or minimum. compileBound reads its value with
// that bound.
func compileExclusiveFlag(s *nodeState, k schemaKeyword) error {
	bound := strings.ToLower(k.name[len("exclusive"):])
	if k.value.Kind() != 't' && k.value.Kind() != 'f' {
		return k.invalid("expected a boolean")
	}
	if _, ok := s.fields[bound]; !ok {
		return k.invalid("expected " + bound + " in the same schema")
	}
	return nil
}

// distinct reports whether all names differ.
func distinct(names []string) bool {
	sorted := slices.Sorted(slices.Values(names))
	return len(slices.Compact(sorted)) == len(names)
}
