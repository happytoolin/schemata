package gen

import (
	"errors"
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
		if err := g.walk(typ, expr+"."+f.name, fieldPath, rules, owner{m, expr, stack}); err != nil {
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

// owner is the struct that holds a checked value. Cross-field and
// conditional rules read its other fields. stack holds the struct types on
// the path to the value, so the walk stops at a recursive type.
type owner struct {
	model model
	expr  string
	stack []string
}

// checkedValue is a value that walk checks.
type checkedValue struct {
	typ       ast.Expr // the declared type
	valueExpr string   // the declared expression
	// kind is the kind that the rules check. A pointer to a scalar or a
	// collection has the kind of the value that it points to, and pointer
	// holds the pointer expression.
	kind, pointer string
	// expr is the checked expression, dereferenced and converted to its
	// basic type.
	expr       string
	scalarType ast.Expr
	// walked is the type whose elements or fields the walk visits. A
	// pointer to a scalar or a collection applies the rules to the value it
	// points to.
	walked ast.Expr
	scalar bool
	basic  string
}

func (g *generator) walk(t ast.Expr, expr string, path pointerPath, rules []rule, o owner) error {
	if g.isValuer(t) {
		return g.walkValuer(t, expr, path, rules, o)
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
	v, err := g.checkedValue(t, expr)
	if err != nil {
		return err
	}
	if v.kind == "any" {
		// Other rules depend on the dynamic type, which only reflection can
		// read. go-playground also visits a struct inside the value.
		for _, r := range rules {
			if !presenceRule(r) {
				return fmt.Errorf("%s needs a concrete type; any supports only presence rules", r.name)
			}
		}
	}
	before, after, dived, err := splitDive(rules, v.kind)
	if err != nil {
		return err
	}
	checks := ruleContext{typ: v.typ, kind: v.kind, basic: v.basic, expr: v.expr, length: g.emitLength(v, before),
		pointer: v.pointer, valueExpr: v.valueExpr, parent: o.model, parentExpr: o.expr}
	state, err := g.emitRules(v, &checks, rules, before, path)
	defer func() {
		for range state.guards {
			g.line("}")
		}
	}()
	if err != nil || state.done {
		return err
	}
	if len(state.nestedGuards) > 0 && !v.scalar && v.kind != "any" {
		g.line("if %s {", strings.Join(state.nestedGuards, " && "))
		state.guards++
	}
	if v.pointer != "" && !v.scalar && !state.pointerGuarded {
		g.line("if %s != nil {", v.pointer)
		state.guards++
	}
	return g.walkInside(v, path, after, dived, o)
}

// checkedValue resolves the kind and the expressions of the value at expr.
func (g *generator) checkedValue(t ast.Expr, expr string) (checkedValue, error) {
	v := checkedValue{typ: t, valueExpr: expr, kind: kind(t), expr: expr, scalarType: t, walked: t}
	if p, ok := t.(*ast.StarExpr); ok && (scalarKind(kind(p.X)) || collectionKind(kind(p.X))) {
		v.pointer, v.kind, v.expr, v.scalarType, v.walked = expr, kind(p.X), "(*"+expr+")", p.X, p.X
	}
	v.scalar = scalarKind(v.kind)
	v.basic = g.basicType(v.scalarType)
	v.expr = g.converted(v.scalarType, v.expr)
	if v.kind == "map" {
		if err := g.mapTypes(v.walked.(*ast.MapType), nil); err != nil {
			return v, err
		}
	}
	if !v.scalar && v.kind != "slice" && v.kind != "array" && v.kind != "map" && v.kind != "pointer" && v.kind != "any" {
		if _, ok := g.models[v.kind]; !ok {
			return v, fmt.Errorf("unsupported field type %s", v.kind)
		}
	}
	return v, nil
}

// splitDive splits rules at dive into the rules of a value and the rules of
// its elements.
func splitDive(rules []rule, kind string) (before, after []rule, dived bool, err error) {
	for i, r := range rules {
		if r.name == "dive" {
			if r.value != "" || kind != "slice" && kind != "array" && kind != "map" {
				return nil, nil, false, errors.New("dive requires a slice, array, or map and no argument")
			}
			return rules[:i], rules[i+1:], true, nil
		}
	}
	return rules, nil, false, nil
}

// emitLength declares the rune length of a string when a length rule needs
// it, and returns the name of the variable.
func (g *generator) emitLength(v checkedValue, rules []rule) string {
	if v.kind != "string" {
		return ""
	}
	lengthFunc := "velo.RuneLength"
	if g.mode == modeIsValid {
		// A separate ASCII-only rule rejects every non-ASCII string.
		// IsValid needs only a boolean, so byte length is then equivalent
		// to rune length for every value that could pass all rules.
		for _, r := range rules {
			if asciiRule(r.name) {
				lengthFunc = "len"
			}
		}
	}
	for _, r := range rules {
		if lengthRule(r.name) || slices.ContainsFunc(r.alternatives, func(a rule) bool { return lengthRule(a.name) }) {
			length := fmt.Sprintf("veloLength%d", g.serial)
			g.serial++
			if v.pointer != "" {
				g.line("var %s int; if %s != nil { %s = %s(%s) }", length, v.pointer, length, lengthFunc, v.expr)
			} else {
				g.line("%s := %s(%s)", length, lengthFunc, v.expr)
			}
			return length
		}
	}
	return ""
}

// ruleState is what the rule checks of a value leave for the nested values.
type ruleState struct {
	// guards is the number of open if statements, which the caller closes.
	guards int
	// pointerGuarded reports whether an omission condition tests the
	// pointer for nil.
	pointerGuarded bool
	// nestedGuards are the conditions that nested values need. go-playground
	// stops at a failed rule. After isdefault, or required on a value
	// struct, nested values are visited only when the rule passes.
	nestedGuards []string
	// done reports that structonly or nostructlevel ended the walk.
	done bool
}

// emitRules emits the checks of rules before dive. all holds every rule of
// the value.
func (g *generator) emitRules(v checkedValue, checks *ruleContext, all, rules []rule, path pointerPath) (ruleState, error) {
	var s ruleState
	var integerChecks []string
	flushIntegerChecks := func() {
		if len(integerChecks) > 0 {
			g.fail(strings.Join(integerChecks, " || "), path, "")
			integerChecks = nil
		}
	}
	for i, r := range rules {
		if r.name == "structonly" || r.name == "nostructlevel" {
			s.done = true
			// go-playground checks no later rule and no nested field after
			// these tags. structonly still checks the struct-level rules.
			name := v.kind
			if p, ok := v.typ.(*ast.StarExpr); ok {
				name = kind(p.X)
			}
			if _, ok := g.models[name]; !ok || r.value != "" || i != len(all)-1 {
				return s, fmt.Errorf("%s must be the last rule of a struct or struct pointer and takes no argument", r.name)
			}
			// go-playground checks only the first rule of a nil pointer. An
			// earlier rule already checks it or skips it.
			if v.kind == "pointer" && i == 0 {
				g.fail(v.expr+" == nil", path, r.issueRule())
			}
			structRules, err := g.structRules(name)
			if err != nil || !structRules || r.name == "nostructlevel" {
				return s, err
			}
			if len(s.nestedGuards) > 0 {
				g.line("if %s {", strings.Join(s.nestedGuards, " && "))
				s.guards++
			}
			if v.kind == "pointer" && !s.pointerGuarded {
				g.line("if %s != nil {", v.expr)
				s.guards++
			}
			g.callStructRules(v.expr, path)
			return s, nil
		}
		if omissionRule(r.name) {
			if r.value != "" {
				return s, fmt.Errorf("%s takes no argument", r.name)
			}
			condition, err := g.omissionCondition(r.name, v.scalarType, v.kind, v.expr, v.pointer)
			if err != nil {
				return s, err
			}
			flushIntegerChecks()
			if condition != "" {
				g.line("if %s {", condition)
				s.guards++
			}
			// Every omission condition of a pointer tests it for nil.
			s.pointerGuarded = s.pointerGuarded || v.pointer != "" || v.kind == "pointer"
			continue
		}
		condition, err := checks.condition(g, r)
		if err != nil {
			if r.typeTag != "" {
				err = fmt.Errorf("%s.%s: %w", r.typeTag, typeTagMethod, err)
			}
			return s, err
		}
		if condition == "true" {
			continue
		}

		_, isStruct := g.models[v.kind]
		if r.name == "func" && (isStruct || v.kind == "pointer") {
			// A failed function also skips the fields of a struct value or
			// pointer, as a failed registered rule does in go-playground.
			// The result is kept, so the function runs once.
			result := fmt.Sprintf("veloFunc%d", g.serial)
			g.serial++
			g.line("%s := %s", result, condition)
			condition = result
		}
		if r.name == "isdefault" || (r.name == "required" || r.name == "func") && isStruct || r.name == "func" && v.kind == "pointer" {
			s.nestedGuards = append(s.nestedGuards, condition)
		}
		failure := negate(condition)
		// A function checks a nil pointer itself.
		if v.pointer != "" && r.name != "required" && r.name != "isdefault" && r.name != "func" && !conditionalRule(r.name) {
			failure = v.pointer + " != nil && " + failure
		}
		if g.mode == modeIsValid && integerKind(v.kind) {
			integerChecks = append(integerChecks, failure)
		} else {
			g.fail(failure, path, r.issueRule())
		}
	}
	if checks.inconsistentBounds() {
		return s, errors.New("min exceeds max")
	}
	flushIntegerChecks()
	return s, nil
}

// walkInside visits the elements, entries, or fields of a value.
func (g *generator) walkInside(v checkedValue, path pointerPath, after []rule, dived bool, o owner) error {
	switch t := v.walked.(type) {
	case *ast.StarExpr:
		if v.scalar {
			return nil
		}
		n, ok := t.X.(*ast.Ident)
		if !ok {
			return errors.New("only pointers to supported scalars, collections, or ordinary structs are supported")
		}
		if _, ok := g.models[n.Name]; !ok {
			return errors.New("only pointers to supported scalars, collections, or ordinary structs are supported")
		}
		g.line("if %s != nil {", v.expr)
		if err := g.walkStruct(n.Name, v.expr, true, path, o.stack); err != nil {
			return err
		}
		g.line("}")
	case *ast.ArrayType:
		if !dived {
			// go-playground checks no element without dive. Velo requires dive
			// when an element holds a struct with rules, so they are not
			// skipped silently.
			if g.checked(t.Elt, nil) {
				return fmt.Errorf("nested %s elements require dive", v.kind)
			}
			return nil
		}
		index := fmt.Sprintf("veloIndex%d", g.serial)
		g.serial++
		nextPath := path
		if g.mode != modeIsValid {
			nextPath = path.indexed(index)
		}
		g.line("for %s := range %s {", index, v.expr)
		g.line("_ = %s", index)
		if err := g.walk(t.Elt, v.expr+"["+index+"]", nextPath, after, o); err != nil {
			return err
		}
		g.line("}")
	case *ast.MapType:
		return g.walkMap(t, v.expr, path, after, dived, o)
	case *ast.Ident:
		if !v.scalar && v.kind != "any" {
			return g.walkStruct(t.Name, v.expr, false, path, o.stack)
		}
	}
	return nil
}

// presenceRule reports whether a rule checks only whether a value is nil.
// omitzero also checks the zero value that an any value holds.
func presenceRule(r rule) bool {
	return r.name == "required" || r.name == "isdefault" || r.name == "omitempty" || r.name == "omitnil" || conditionalRule(r.name)
}
