package gen

import (
	"fmt"
	"go/ast"
	"slices"
)

func (g *generator) mapTypes(t *ast.MapType, stack []string) error {
	key := kind(t.Key)
	if key != "string" && key != "int" && key != "int64" && key != "time.Duration" && key != "bool" {
		return fmt.Errorf("unsupported map key type %s", key)
	}
	return g.mapValueType(t.Value, stack)
}

func (g *generator) mapValueType(t ast.Expr, stack []string) error {
	if scalarKind(kind(t)) || kind(t) == "any" {
		return nil
	}
	switch t := t.(type) {
	case *ast.MapType:
		return g.mapTypes(t, stack)
	case *ast.ArrayType:
		if t.Len == nil {
			return g.mapValueType(t.Elt, stack)
		}
	case *ast.StarExpr:
		if scalarKind(kind(t.X)) {
			return nil
		}
		if _, ok := t.X.(*ast.Ident); ok {
			return g.mapValueType(t.X, stack)
		}
	case *ast.Ident:
		m, ok := g.models[t.Name]
		if !ok {
			break
		}
		if m.err != nil {
			return m.err
		}
		if slices.Contains(stack, t.Name) {
			return fmt.Errorf("recursive map value type %s", t.Name)
		}
		for _, f := range m.fields {
			typ, err := g.qualify(f.typ, m)
			if err != nil {
				return err
			}
			if err := g.mapValueType(typ, append(stack, t.Name)); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("unsupported map value type %s", kind(t))
}

func mapUnique(t *ast.MapType, expr string) (string, error) {
	value, fn := t.Value, "UniqueMapValues"
	if pointer, ok := value.(*ast.StarExpr); ok {
		value, fn = pointer.X, "UniqueMapPointers"
	}
	if !scalarKind(kind(value)) || kind(value) == "time.Time" {
		return "", fmt.Errorf("unique requires scalar or scalar-pointer map values")
	}
	return "velo." + fn + "(" + expr + ")", nil
}

func mapRules(after []rule) (keys, values []rule, keyOnly bool, err error) {
	if len(after) == 0 || after[0].name != "keys" {
		return nil, after, false, nil
	}
	if after[0].value != "" {
		return nil, nil, false, fmt.Errorf("keys takes no argument")
	}
	for i, r := range after[1:] {
		if r.name == "endkeys" {
			if r.value != "" {
				return nil, nil, false, fmt.Errorf("endkeys takes no argument")
			}
			return after[1 : i+1], after[i+2:], i+2 == len(after), nil
		}
	}
	return nil, nil, false, fmt.Errorf("keys requires endkeys")
}

func (g *generator) walkMap(t *ast.MapType, expr string, path pointerPath, after []rule, dived bool, parent model, parentExpr string, stack []string) error {
	if !dived {
		return nil
	}
	keys, values, keyOnly, err := mapRules(after)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("veloKey%d", g.serial)
	value := fmt.Sprintf("veloValue%d", g.serial)
	cache := fmt.Sprintf("veloPath%d", g.serial)
	g.serial++
	valueKind := kind(t.Value)
	skipValue := keyOnly && (scalarKind(valueKind) || valueKind == "slice" || valueKind == "map" || valueKind == "any")
	entries := g.mode != "Check" && !skipValue && g.smallMapValue(t.Value)
	fixedKey := len(keys) == 1 && keys[0].name == "eq"
	literal := ""
	if fixedKey {
		literal, err = equalityLiteral(kind(t.Key), keys[0])
		if err != nil {
			return err
		}
	}
	skipValidKeys := g.mode != "Check" && skipValue && fixedKey
	skipEmpty := g.mode == "AppendIssues" && entries
	if skipEmpty {
		g.line("if len(%s) > 0 {", expr)
	}
	if skipValidKeys {
		ok := fmt.Sprintf("veloKeyOK%d", g.serial)
		g.line("if len(%s) > 0 {", expr)
		g.line("var %s bool", ok)
		g.line("if len(%s) == 1 { _, %s = %s[%s] }", expr, ok, expr, literal)
		g.line("if !%s {", ok)
	}
	if g.mode == "Check" && fixedKey {
		found := fmt.Sprintf("veloFound%d", g.serial)
		g.line("if len(%s) > 0 {", expr)
		g.line("if len(%s) > 1 { return false }", expr)
		g.line("const %s = %s", key, literal)
		name := value
		if skipValue {
			name = "_"
		}
		g.line("%s, %s := %s[%s]", name, found, expr, key)
		g.line("if !%s { return false }", found)
		keys = nil
	} else if g.mode == "Check" && !skipValue {
		g.line("for %s, %s := range %s {", key, value, expr)
	} else if g.mode == "Check" {
		g.line("for %s := range %s {", key, expr)
	} else if entries {
		iterator := "OrderedMapEntries"
		if kind(t.Key) == "bool" {
			iterator = "BoolMapEntries"
		}
		if fixedKey && kind(t.Key) != "bool" {
			g.line("for %s, %s := range velo.FixedKeyMapEntries(%s, %s) {", key, value, expr, literal)
		} else {
			g.line("for %s, %s := range velo.%s(%s) {", key, value, iterator, expr)
		}
	} else {
		ordered := g.mapKeys(t, expr)
		g.line("for _, %s := range %s {", key, ordered)
	}
	g.line("_ = %s", key)
	nextPath := path
	if g.mode != "Check" {
		part := key
		switch kind(t.Key) {
		case "string":
			part = "velo.EscapePointerToken(" + key + ")"
		case "bool":
			g.needsIndex = true
			part = "strconv.FormatBool(" + key + ")"
		default:
			g.needsIndex = true
			part = "strconv.FormatInt(int64(" + key + "), 10)"
		}
		nextPath = path.keyed(part)
		if g.mode == "AppendIssues" && hasChecksBeforeDive(keys) && hasChecksBeforeDive(values) {
			nextPath.cache = cache
			g.line("var %s string", nextPath.cache)
		}
	}
	if err := g.walk(t.Key, key, nextPath, keys, parent, parentExpr, stack); err != nil {
		return err
	}
	if skipValue {
		g.line("}")
		if skipValidKeys {
			g.line("}")
			g.line("}")
		}
		return nil
	}
	if g.mode != "Check" && !entries {
		g.line("%s := %s[%s]", value, expr, key)
	}
	g.line("_ = %s", value)
	if err := g.walk(t.Value, value, nextPath, values, parent, parentExpr, stack); err != nil {
		return err
	}
	g.line("}")
	if skipEmpty {
		g.line("}")
	}
	return nil
}

// smallMapValue allows at most four eight-byte units, including ignored fields.
// Unknown layouts keep value loads in the generated body.
func (g *generator) smallMapValue(t ast.Expr) bool {
	units := func(t ast.Expr) int {
		switch kind(t) {
		case "int", "int64", "float64", "bool", "time.Duration", "map", "pointer":
			return 1
		case "string", "any":
			return 2
		case "slice":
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

func (g *generator) mapKeys(t *ast.MapType, expr string) string {
	g.needsMapOrder = true
	keyType := kind(t.Key)
	if keyType == "time.Duration" {
		g.needsTime = true
	}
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
	if keyType == "bool" {
		g.line("if len(%s) > 1 { slices.SortFunc(%s, func(a, b bool) int { if a == b { return 0 }; if !a { return -1 }; return 1 }) }", keys, keys)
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
