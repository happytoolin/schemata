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
	e := mapEntry{
		t: t, expr: expr, path: path, keys: keys, values: values, o: o,
		key:   fmt.Sprintf("veloKey%d", g.serial),
		value: fmt.Sprintf("veloValue%d", g.serial),
		cache: fmt.Sprintf("veloPath%d", g.serial),
		held:  fmt.Sprintf("veloHeld%d", g.serial),
		skip:  keyOnly && g.uncheckedMapValue(t.Value),
	}
	g.serial++
	// The issues of a map are in ascending key order. A bool map visits its
	// two keys in order. For another map, the boolean checks of each entry
	// first find the failing keys in map order, without an issue or an
	// allocation. Then the checks of the mode run only for those entries, in
	// key order. So a valid map sorts and allocates nothing.
	switch {
	case g.mode == modeIsValid:
		return g.mapLoop(e, "range "+expr, nil, nil)
	case kind(t.Key) == "bool":
		return g.mapLoop(e, "range velo.BoolMapEntries("+expr+")", nil, nil)
	case g.mode == modeValidate:
		// Only the least failing key can give the first issue.
		g.line("%s := velo.LeastKeyOf(%s)", e.held, expr)
		if err := g.mapFailingKeys(e); err != nil {
			return err
		}
		g.line("if %s, %sFound := %s.Key(); %sFound {", e.key, e.held, e.held, e.held)
	default:
		g.line("%s := velo.FailedKeysOf(%s)", e.held, expr)
		if err := g.mapFailingKeys(e); err != nil {
			return err
		}
		g.line("for _, %s := range %s.Sorted() {", e.key, e.held)
	}
	if !e.skip {
		g.line("%s := %s[%s]", e.value, expr, e.key)
	}
	if err := g.mapChecks(e); err != nil {
		return err
	}
	g.line("}")
	return nil
}

// mapEntry describes the entries of the map expr of type t that walkMap
// checks.
type mapEntry struct {
	t                       *ast.MapType
	expr                    string
	path                    pointerPath
	keys, values            []rule
	o                       owner
	key, value, cache, held string
	skip                    bool // The value has no checks.
}

// mapLoop emits a loop over the entries with the range clause over. begin
// and end, when set, emit the code before and after the checks of each entry.
func (g *generator) mapLoop(e mapEntry, over string, begin, end func()) error {
	if e.skip {
		g.line("for %s := %s {", e.key, over)
	} else {
		g.line("for %s, %s := %s {", e.key, e.value, over)
	}
	if begin != nil {
		begin()
	}
	if err := g.mapChecks(e); err != nil {
		return err
	}
	if end != nil {
		end()
	}
	g.line("}")
	return nil
}

// mapChecks emits the checks of the key and the value of one entry.
func (g *generator) mapChecks(e mapEntry) error {
	g.line("_ = %s", e.key)
	path := g.entryPath(e.t, e.path, e.key, e.cache, e.keys, e.values)
	if err := g.walk(e.t.Key, e.key, path, e.keys, e.o); err != nil {
		return err
	}
	if e.skip {
		return nil
	}
	g.line("_ = %s", e.value)
	return g.walk(e.t.Value, e.value, path, e.values, e.o)
}

// mapFailingKeys emits a loop that runs the boolean checks of each entry in
// a function literal and adds the key of each failing entry to the holder.
func (g *generator) mapFailingKeys(e mapEntry) error {
	mode := g.mode
	g.mode = modeIsValid
	err := g.mapLoop(e, "range "+e.expr, func() {
		g.line("if !func() bool {")
	}, func() {
		g.line("return true")
		g.line("}() {")
		g.line("%s.Add(%s)", e.held, e.key)
		g.line("}")
	})
	g.mode = mode
	return err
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
	var text, part string
	switch kind(t.Key) {
	case "string":
		text = "velo.EscapePointerToken(" + g.converted(t.Key, key) + ")"
		part = "velo.PathKey(" + g.converted(t.Key, key) + ")"
	case "bool":
		text = "strconv.FormatBool(" + g.converted(t.Key, key) + ")"
		part = "velo.PathBool(" + g.converted(t.Key, key) + ")"
	case "uint64":
		text = "strconv.FormatUint(uint64(" + key + "), 10)"
		part = "velo.PathUint(uint64(" + key + "))"
	default:
		text = "strconv.FormatInt(int64(" + key + "), 10)"
		part = "velo.PathInt(int64(" + key + "))"
	}
	path = path.keyed(text, part)
	if g.mode == modeValidateAll && hasChecksBeforeDive(keys) && hasChecksBeforeDive(values) {
		path.cache = cache
		g.line("var %s string", path.cache)
	}
	return path
}
