package gen

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

// walkStruct checks the fields of the struct at expr. pointer reports whether
// expr is a pointer. A type that is already on the stack is recursive, so the
// generated code calls its helper function instead.
func (g *generator) walkStruct(name, expr string, pointer bool, path pointerPath, stack []string) error {
	if slices.Contains(stack, name) {
		if !pointer {
			expr = "&" + expr
		}
		return g.callHelper(name, expr, path)
	}
	m, ok := g.models[name]
	if !ok {
		return fmt.Errorf("unsupported type %s", name)
	}
	if m.err != nil {
		return m.err
	}
	if slices.ContainsFunc(m.fields, func(f field) bool { return f.inline }) {
		if err := g.checkJSONNames(m, map[string]bool{}, append(stack, name)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	stack = append(stack, name)
	for _, f := range m.fields {
		if f.unexported && m.scope != "" {
			return fmt.Errorf("%s.%s: generated code cannot read an unexported field of an imported type", name, f.name)
		}
		rules, err := parseRules(f.tag)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, f.name, err)
		}
		typ, err := g.qualify(f.typ, m)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, f.name, err)
		}
		// The members of an inline embedded struct share the parent path.
		fieldPath := path
		if !f.inline {
			fieldPath = path.field(f.jsonName)
		}
		if err := g.walk(typ, expr+"."+f.name, fieldPath, rules, m, expr, stack); err != nil {
			return fmt.Errorf("%s.%s: %w", name, f.name, err)
		}
	}
	structRules, err := g.structRules(name)
	if structRules {
		g.callStructRules(expr, path)
	}
	return err
}

// checked reports whether a value of type t holds a struct with rules, so
// that not visiting it would skip checks.
func (g *generator) checked(t ast.Expr, stack []string) bool {
	switch t := t.(type) {
	case *ast.StarExpr:
		return g.checked(t.X, stack)
	case *ast.ArrayType:
		return g.checked(t.Elt, stack)
	case *ast.MapType:
		return g.checked(t.Key, stack) || g.checked(t.Value, stack)
	}
	if g.isValuer(t) {
		return false
	}
	if len(g.named[g.typeNames[t]].rules) > 0 {
		return true
	}
	name := kind(t)
	m, ok := g.models[name]
	if !ok {
		return false
	}
	if _, ok := g.methods[name+"."+structMethod]; ok || m.err != nil {
		return true
	}
	// A recursive reference adds no rules that the first visit does not see.
	if slices.Contains(stack, name) {
		return false
	}
	for _, f := range m.fields {
		typ, err := g.qualify(f.typ, m)
		if f.tag != "" || err != nil || g.checked(typ, append(stack, name)) {
			return true
		}
	}
	return false
}

func kind(t ast.Expr) string {
	switch t := t.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "pointer"
	case *ast.ArrayType:
		if t.Len == nil {
			return "slice"
		}
		return "array"
	case *ast.MapType:
		return "map"
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return "any"
		}
	case *ast.ChanType:
		return "chan"
	case *ast.FuncType:
		return "func"
	}
	return "unsupported"
}
func (g *generator) walk(t ast.Expr, expr string, path pointerPath, rules []rule, parent model, parentExpr string, stack []string) error {
	if g.isValuer(t) {
		return g.walkValuer(t, expr, path, rules, parent, parentExpr, stack)
	}
	if p, ok := t.(*ast.StarExpr); ok && g.isValuer(p.X) {
		// go-playground reads a pointer to a valuer in another way than the
		// valuer, so Velo supports it only without checks.
		if slices.ContainsFunc(rules, func(r rule) bool { return !omissionRule(r.name) }) {
			return fmt.Errorf("a pointer to valuer %s supports no rules", p.X.(*ast.Ident).Name)
		}
		return nil
	}
	rules, err := g.withTypeRules(t, rules)
	if err != nil {
		return err
	}
	valueExpr := expr
	k := kind(t)
	pointer := ""
	scalarType := t
	// walked is the type whose elements or fields the walk visits. A pointer
	// to a scalar or a collection applies the rules to the value it points to.
	walked := t
	if p, ok := t.(*ast.StarExpr); ok && (scalarKind(kind(p.X)) || collectionKind(kind(p.X))) {
		pointer, k, expr, scalarType, walked = expr, kind(p.X), "(*"+expr+")", p.X, p.X
	}
	scalar := scalarKind(k)
	basic := g.basicType(scalarType)
	expr = g.converted(scalarType, expr)
	if k == "map" {
		if err := g.mapTypes(walked.(*ast.MapType), nil); err != nil {
			return err
		}
	}
	if !scalar && k != "slice" && k != "array" && k != "map" && k != "pointer" && k != "any" {
		if _, ok := g.models[k]; !ok {
			return fmt.Errorf("unsupported field type %s", k)
		}
	}
	if k == "any" {
		// Other rules depend on the dynamic type, which only reflection can
		// read. go-playground also visits a struct inside the value.
		for _, r := range rules {
			if !presenceRule(r) {
				return fmt.Errorf("%s needs a concrete type; any supports only presence rules", r.name)
			}
		}
	}
	before, after := rules, []rule(nil)
	dived := false
	for i, r := range rules {
		if r.name == "dive" {
			if r.value != "" || k != "slice" && k != "array" && k != "map" {
				return fmt.Errorf("dive requires a slice, array, or map and no argument")
			}
			before, after, dived = rules[:i], rules[i+1:], true
			break
		}
	}
	length := ""
	if k == "string" {
		lengthFunc := "velo.RuneLength"
		if g.mode == modeIsValid {
			// A separate ASCII-only rule rejects every non-ASCII string.
			// Check needs only a boolean, so byte length is then equivalent
			// to rune length for every value that could pass all rules.
			for _, r := range before {
				if asciiRule(r.name) {
					lengthFunc = "len"
				}

			}
		}
		for _, r := range before {
			if lengthRule(r.name) || slices.ContainsFunc(r.alternatives, func(a rule) bool { return lengthRule(a.name) }) {
				length = fmt.Sprintf("veloLength%d", g.serial)
				g.serial++
				if pointer != "" {
					g.line("var %s int; if %s != nil { %s = %s(%s) }", length, pointer, length, lengthFunc, expr)
				} else {
					g.line("%s := %s(%s)", length, lengthFunc, expr)
				}
				break
			}
		}
	}
	checks := ruleContext{typ: t, kind: k, basic: basic, expr: expr, length: length, pointer: pointer, valueExpr: valueExpr, parent: parent, parentExpr: parentExpr}
	var integerChecks []string
	flushIntegerChecks := func() {
		if len(integerChecks) > 0 {
			g.fail(strings.Join(integerChecks, " || "), path, "")
			integerChecks = nil
		}
	}
	guards, pointerGuarded := 0, false
	// go-playground stops at a failed rule. After isdefault, or required on a
	// value struct, nested values are visited only when the rule passes.
	var nestedGuards []string
	defer func() {
		for range guards {
			g.line("}")
		}
	}()
	for i, r := range before {
		if r.name == "structonly" || r.name == "nostructlevel" {
			// go-playground checks no later rule and no nested field after
			// these tags. structonly still checks the struct-level rules.
			name := k
			if p, ok := t.(*ast.StarExpr); ok {
				name = kind(p.X)
			}
			if _, ok := g.models[name]; !ok || r.value != "" || i != len(rules)-1 {
				return fmt.Errorf("%s must be the last rule of a struct or struct pointer and takes no argument", r.name)
			}
			// go-playground checks only the first rule of a nil pointer. An
			// earlier rule already checks it or skips it.
			if k == "pointer" && i == 0 {
				g.fail(expr+" == nil", path, r.issueRule())
			}
			structRules, err := g.structRules(name)
			if err != nil || !structRules || r.name == "nostructlevel" {
				return err
			}
			if len(nestedGuards) > 0 {
				g.line("if %s {", strings.Join(nestedGuards, " && "))
				guards++
			}
			if k == "pointer" && !pointerGuarded {
				g.line("if %s != nil {", expr)
				guards++
			}
			g.callStructRules(expr, path)
			return nil
		}
		if omissionRule(r.name) {
			if r.value != "" {
				return fmt.Errorf("%s takes no argument", r.name)
			}
			condition, err := g.omissionCondition(r.name, scalarType, k, expr, pointer)
			if err != nil {
				return err
			}
			if k == "time.Time" && r.name != "omitnil" && (pointer == "" || r.name == "omitzero") {
				g.needsTime = true
			}
			flushIntegerChecks()
			if condition != "" {
				g.line("if %s {", condition)
				guards++
			}
			// Every omission condition of a pointer tests it for nil.
			pointerGuarded = pointerGuarded || pointer != "" || k == "pointer"
			continue
		}
		condition, err := checks.condition(g, r)
		if err != nil {
			if r.typeTag != "" {
				err = fmt.Errorf("%s.%s: %w", r.typeTag, typeTagMethod, err)
			}
			return err
		}
		if condition == "true" {
			continue
		}

		_, isStruct := g.models[k]
		if r.name == "func" && (isStruct || k == "pointer") {
			// A failed function also skips the fields of a struct value or
			// pointer, as a failed registered rule does in go-playground.
			// The result is kept, so the function runs once.
			result := fmt.Sprintf("veloFunc%d", g.serial)
			g.serial++
			g.line("%s := %s", result, condition)
			condition = result
		}
		if r.name == "isdefault" || (r.name == "required" || r.name == "func") && isStruct || r.name == "func" && k == "pointer" {
			nestedGuards = append(nestedGuards, condition)
		}
		failure := negate(condition)
		// A function checks a nil pointer itself.
		if pointer != "" && r.name != "required" && r.name != "isdefault" && r.name != "func" && !conditionalRule(r.name) {
			failure = pointer + " != nil && " + failure
		}
		if g.mode == modeIsValid && integerKind(k) {
			integerChecks = append(integerChecks, failure)
		} else {
			g.fail(failure, path, r.issueRule())
		}
	}
	if checks.inconsistentBounds() {
		return fmt.Errorf("min exceeds max")
	}
	flushIntegerChecks()
	if len(nestedGuards) > 0 && !scalar && k != "any" {
		g.line("if %s {", strings.Join(nestedGuards, " && "))
		guards++
	}
	if pointer != "" && !scalar && !pointerGuarded {
		g.line("if %s != nil {", pointer)
		guards++
	}
	switch t := walked.(type) {
	case *ast.StarExpr:
		if scalar {
			return nil
		}
		n, ok := t.X.(*ast.Ident)
		if !ok {
			return fmt.Errorf("only pointers to supported scalars, collections, or ordinary structs are supported")
		}
		if _, ok := g.models[n.Name]; !ok {
			return fmt.Errorf("only pointers to supported scalars, collections, or ordinary structs are supported")
		}
		g.line("if %s != nil {", expr)
		if err := g.walkStruct(n.Name, expr, true, path, stack); err != nil {
			return err
		}
		g.line("}")
	case *ast.ArrayType:
		if !dived {
			// go-playground checks no element without dive. Velo requires dive
			// when an element holds a struct with rules, so they are not
			// skipped silently.
			if g.checked(t.Elt, nil) {
				return fmt.Errorf("nested %s elements require dive", k)
			}
			return nil
		}
		index := fmt.Sprintf("veloIndex%d", g.serial)
		g.serial++
		nextPath := path
		if g.mode != modeIsValid {
			nextPath = path.indexed(index)
		}
		g.line("for %s := range %s {", index, expr)
		g.line("_ = %s", index)
		if err := g.walk(t.Elt, expr+"["+index+"]", nextPath, after, parent, parentExpr, stack); err != nil {
			return err
		}
		g.line("}")
	case *ast.MapType:
		return g.walkMap(t, expr, path, after, dived, parent, parentExpr, stack)
	case *ast.Ident:
		if !scalar && k != "any" {
			return g.walkStruct(t.Name, expr, false, path, stack)
		}
	}
	return nil
}

// presenceRule reports whether a rule checks only whether a value is nil.
// omitzero also checks the zero value that an any value holds.
func presenceRule(r rule) bool {
	return r.name == "required" || r.name == "isdefault" || r.name == "omitempty" || r.name == "omitnil" || conditionalRule(r.name)
}
