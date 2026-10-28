package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"slices"
)

func (g *generator) mapTypes(t *ast.MapType, stack []string) error {
	// A named or sized key has the kind of the type that checks compare.
	key := kind(t.Key)
	if key != "string" && key != "int" && key != "int64" && key != "uint64" && key != "time.Duration" && key != "bool" {
		return fmt.Errorf("unsupported map key type %s", g.basicType(t.Key))
	}
	return g.mapValueType(t.Value, stack)
}

func (g *generator) mapValueType(t ast.Expr, stack []string) error {
	if scalarKind(kind(t)) || kind(t) == kindAny {
		return nil
	}
	switch t := t.(type) {
	case *ast.MapType:
		return g.mapTypes(t, stack)
	case *ast.ArrayType:
		return g.mapValueType(t.Elt, stack)
	case *ast.StarExpr:
		if scalarKind(kind(t.X)) {
			return nil
		}
		if _, ok := t.X.(*ast.Ident); ok || collectionKind(kind(t.X)) {
			return g.mapValueType(t.X, stack)
		}
	case *ast.Ident:
		if m, ok := g.models[t.Name]; ok {
			return g.mapStructValue(t.Name, m, stack)
		}
	}
	return fmt.Errorf("unsupported map value type %s", kind(t))
}

// mapStructValue checks the field types of the struct name, which is a map
// value or is inside one.
func (g *generator) mapStructValue(name string, m model, stack []string) error {
	if m.err != nil {
		return m.err
	}
	// The first visit of a recursive type checks its fields.
	if slices.Contains(stack, name) {
		return nil
	}
	for _, f := range m.fields {
		typ, err := g.qualify(f.typ, m)
		if err != nil {
			return err
		}
		if err := g.mapValueType(typ, append(stack, name)); err != nil {
			return err
		}
	}
	return nil
}

func mapUnique(t *ast.MapType, expr string) (string, error) {
	value, fn := t.Value, "UniqueMapValues"
	if pointer, ok := value.(*ast.StarExpr); ok {
		value, fn = pointer.X, "UniqueMapPointers"
	} else if kind(value) == kindAny {
		return "velo.UniqueMapAny(" + expr + ")", nil
	}
	if !scalarKind(kind(value)) || kind(value) == "time.Time" {
		return "", errors.New("unique requires scalar, scalar-pointer, or any map values")
	}
	return "velo." + fn + "(" + expr + ")", nil
}

func mapRules(after []rule) (keys, values []rule, keyOnly bool, err error) {
	if len(after) == 0 || after[0].name != "keys" {
		return nil, after, false, nil
	}
	if after[0].value != "" {
		return nil, nil, false, errors.New("keys takes no argument")
	}
	for i, r := range after[1:] {
		if r.name == "endkeys" {
			if r.value != "" {
				return nil, nil, false, errors.New("endkeys takes no argument")
			}
			return after[1 : i+1], after[i+2:], i+2 == len(after), nil
		}
	}
	return nil, nil, false, errors.New("keys requires endkeys")
}

func (g *generator) walkMap(t *ast.MapType, expr string, path pointerPath, after []rule, dived bool, o owner) error {
	if !dived {
		// Map values are visited only after dive, as in go-playground. The
		// rules of a type have no go-playground form, so they fail instead
		// of being skipped.
		if g.typeRulesInside(t) {
			return fmt.Errorf("map keys and values with %s rules require dive", typeTagMethod)
		}
		return nil
	}
	keys, values, keyOnly, err := mapRules(after)
	if err != nil {
		return err
	}
	// The sorted key loop names the key type.
	keyType, err := g.typeText(t.Key)
	if err != nil {
		return fmt.Errorf("map key: %w", err)
	}
	key := fmt.Sprintf("veloKey%d", g.serial)
	value := fmt.Sprintf("veloValue%d", g.serial)
	cache := fmt.Sprintf("veloPath%d", g.serial)
	g.serial++
	skipValue := keyOnly && g.uncheckedMapValue(t.Value)
	entries := g.mode != modeIsValid && !skipValue && g.smallMapValue(t.Value)
	switch {
	case g.mode == modeIsValid && !skipValue:
		g.line("for %s, %s := range %s {", key, value, expr)
	case g.mode == modeIsValid:
		g.line("for %s := range %s {", key, expr)
	case entries:
		iterator := "OrderedMapEntries"
		if kind(t.Key) == "bool" {
			iterator = "BoolMapEntries"
		}
		g.line("for %s, %s := range velo.%s(%s) {", key, value, iterator, expr)
	default:
		ordered := g.mapKeys(t, keyType, expr)
		g.line("for _, %s := range %s {", key, ordered)
	}
	g.line("_ = %s", key)
	nextPath := g.entryPath(t, path, key, cache, keys, values)
	if err := g.walk(t.Key, key, nextPath, keys, o); err != nil {
		return err
	}
	if skipValue {
		g.line("}")
		return nil
	}
	if g.mode != modeIsValid && !entries {
		g.line("%s := %s[%s]", value, expr, key)
	}
	g.line("_ = %s", value)
	if err := g.walk(t.Value, value, nextPath, values, o); err != nil {
		return err
	}
	g.line("}")
	return nil
}

// uncheckedMapValue reports whether a map value of type t has no checks
// without value rules: a scalar, a collection, or an any value, without the
// rules of a type.
func (g *generator) uncheckedMapValue(t ast.Expr) bool {
	k := kind(t)
	return (scalarKind(k) || collectionKind(k) || k == kindAny) && !g.typeRulesInside(t)
}

// entryPath returns the path of the entry of the map t with the key variable
// key. In ValidateAll, the variable cache keeps the path when both the keys
// and the values have checks.
func (g *generator) entryPath(t *ast.MapType, path pointerPath, key, cache string, keys, values []rule) pointerPath {
	if g.mode == modeIsValid {
		return path
	}
	var part string
	switch kind(t.Key) {
	case "string":
		part = "velo.EscapePointerToken(" + g.converted(t.Key, key) + ")"
	case "bool":
		part = "strconv.FormatBool(" + g.converted(t.Key, key) + ")"
	case "uint64":
		part = "strconv.FormatUint(uint64(" + key + "), 10)"
	default:
		part = "strconv.FormatInt(int64(" + key + "), 10)"
	}
	path = path.keyed(part)
	if g.mode == modeValidateAll && hasChecksBeforeDive(keys) && hasChecksBeforeDive(values) {
		path.cache = cache
		g.line("var %s string", path.cache)
	}
	return path
}

// smallMapValue allows at most four eight-byte units, including ignored fields.
// Unknown layouts keep value loads in the generated body.
func (g *generator) smallMapValue(t ast.Expr) bool {
	units := func(t ast.Expr) int {
		switch kind(t) {
		case "int", "int64", "uint64", "float64", "bool", "time.Duration", kindMap, kindPointer:
			return 1
		case "string", kindAny:
			return 2
		case kindSlice:
			return 3
		}
		return 0
	}
	if units(t) > 0 {
		return true
	}
	name, ok := t.(*ast.Ident)
	if !ok {
		return false
	}
	m, ok := g.models[name.Name]
	if !ok {
		return false
	}
	total := 0
	for _, field := range m.contextFields {
		size := units(field.typ)
		if size == 0 {
			return false
		}
		total += size
		if total > 4 {
			return false
		}
	}
	return true
}

func (g *generator) mapKeys(t *ast.MapType, keyType, expr string) string {
	buffer := fmt.Sprintf("veloKeyBuffer%d", g.serial)
	keys := fmt.Sprintf("veloKeys%d", g.serial)
	count := fmt.Sprintf("veloKeyCount%d", g.serial)
	index := fmt.Sprintf("veloKeyIndex%d", g.serial)
	g.serial++
	g.line("%s := len(%s)", count, expr)
	g.line("var %s []%s", keys, keyType)
	g.line("if %s > 0 {", count)
	g.line("var %s [8]%s", buffer, keyType)
	g.line("%s = %s[:min(%s, len(%s))]", keys, buffer, count, buffer)
	g.line("if %s > len(%s) { %s = make([]%s, %s) }", count, buffer, keys, keyType, count)
	g.line("%s := 0", index)
	g.line("for key := range maps.Keys(%s) {", expr)
	g.line("%s[%s] = key", keys, index)
	g.line("%s++", index)
	g.line("if %s == %s { break }", index, count)
	g.line("}")
	if kind(t.Key) == "bool" {
		g.line("if len(%s) > 1 { slices.SortFunc(%s, func(a, b %s) int { if a == b { return 0 }; if !a { return -1 }; return 1 }) }", keys, keys, keyType)
	} else {
		g.line("if len(%s) == 2 {", keys)
		g.line("if %s[1] < %s[0] { %s[0], %s[1] = %s[1], %s[0] }", keys, keys, keys, keys, keys, keys)
		g.line("} else if len(%s) > 2 {", keys)
		g.line("slices.Sort(%s)", keys)
		g.line("}")
	}
	g.line("}")
	return keys
}
