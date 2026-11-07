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
	// A large nested type gets a helper, so that a type that many fields
	// share is not copied into each of them.
	if len(stack) > 0 && !strings.ContainsAny(name, "./") && g.inlineSize(name, nil) > inlineBudget {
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
		if err := g.walkField(f, owner{m, expr, stack}, path); err != nil {
			return fmt.Errorf("%s.%s: %w", name, f.name, err)
		}
	}
	structRules, err := g.structRules(name)
	if structRules {
		g.callStructRules(expr, path)
	}
	return err
}

// inlineBudget is the number of fields above which a nested struct type gets a
// helper function instead of inline checks. Inline checks copy the checks of
// a nested type into each place that holds it. When types share types at many
// levels, the copies grow exponentially with the depth. With the budget, each
// method or helper inlines at most inlineBudget fields for each of its own
// fields, so the output is linear in the source.
const inlineBudget = 128

// inlineSize returns the number of fields that inline checks of the struct
// type name visit, or inlineBudget+1 when they visit more. stack holds the
// types on the path, as in walkStruct. A type on the stack has a helper, so it
// counts as one.
func (g *generator) inlineSize(name string, stack []string) int {
	if size, ok := g.inlineSizes[name]; ok {
		return size
	}
	m, ok := g.models[name]
	if !ok || slices.Contains(stack, name) {
		return 1
	}
	stack = append(stack, name)
	size := 0
	for _, f := range m.fields {
		size++
		typ, err := g.qualify(f.typ, m)
		if err != nil {
			continue
		}
		for _, inner := range structNames(typ) {
			size += g.inlineSize(inner, stack)
		}
		if size > inlineBudget {
			size = inlineBudget + 1
			break
		}
	}
	if g.inlineSizes == nil {
		g.inlineSizes = map[string]int{}
	}
	g.inlineSizes[name] = size
	return size
}

// structNames returns the type names that t holds through pointers, arrays,
// slices, and maps.
func structNames(t ast.Expr) []string {
	switch t := t.(type) {
	case *ast.StarExpr:
		return structNames(t.X)
	case *ast.ArrayType:
		return structNames(t.Elt)
	case *ast.MapType:
		return append(structNames(t.Key), structNames(t.Value)...)
	}
	return []string{kind(t)}
}

// walkField checks the field f of the struct o at path.
func (g *generator) walkField(f field, o owner, path pointerPath) error {
	if f.unexported && o.model.scope != "" {
		return errors.New("generated code cannot read an unexported field of an imported type")
	}
	rules, err := parseRules(f.tag)
	if err != nil {
		return err
	}
	typ, err := g.qualify(f.typ, o.model)
	if err != nil {
		return err
	}
	// The members of an inline embedded struct share the parent path.
	if !f.inline {
		path = path.field(f.jsonName)
	}
	return g.walk(typ, o.expr+"."+f.name, path, rules, o)
}

// checked reports whether a value of type t holds a struct with rules, so
// that not visiting it would skip checks. A type in stack is recursive, and
// its first visit sees its rules.
func (g *generator) checked(t ast.Expr, stack []string) bool {
	visited := map[string]bool{}
	for _, name := range stack {
		visited[name] = true
	}
	return g.checkedType(t, visited)
}

// checkedType is checked with the set of the types that the query has
// visited. A visited type adds no rules that its first visit does not see, so
// each type is read once and the query is linear in the types.
func (g *generator) checkedType(t ast.Expr, visited map[string]bool) bool {
	switch t := t.(type) {
	case *ast.StarExpr:
		return g.checkedType(t.X, visited)
	case *ast.ArrayType:
		return g.checkedType(t.Elt, visited)
	case *ast.MapType:
		return g.checkedType(t.Key, visited) || g.checkedType(t.Value, visited)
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
	if _, ok := g.methods[name+"."+structMethod]; ok || m.err != nil || g.hasChecks[name] {
		return true
	}
	if visited[name] {
		return false
	}
	visited[name] = true
	for _, f := range m.fields {
		typ, err := g.qualify(f.typ, m)
		if f.tag != "" || err != nil || g.checkedType(typ, visited) {
			// A type with checks has them on every path.
			if g.hasChecks == nil {
				g.hasChecks = map[string]bool{}
			}
			g.hasChecks[name] = true
			return true
		}
	}
	return false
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
	if v.kind == kindAny {
		if err := checkAnyRules(rules); err != nil {
			return err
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
	if len(state.nestedGuards) > 0 && !v.scalar && v.kind != kindAny {
		g.line("if %s {", strings.Join(state.nestedGuards, " && "))
		state.guards++
	}
	if v.pointer != "" && !v.scalar && !state.pointerGuarded {
		g.line("if %s != nil {", v.pointer)
		state.guards++
	}
	return g.walkInside(v, path, after, dived, o)
}

// checkAnyRules rejects each rule of an any value that is not a presence
// rule. The other rules depend on the dynamic type, which only reflection
// can read. go-playground also visits a struct inside the value.
func checkAnyRules(rules []rule) error {
	for _, r := range rules {
		if !presenceRule(r) {
			return fmt.Errorf("%s needs a concrete type; any supports only presence rules", r.name)
		}
	}
	return nil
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
	if v.kind == kindMap {
		if err := g.mapTypes(v.walked.(*ast.MapType), nil); err != nil {
			return v, err
		}
	}
	if !v.scalar && v.kind != kindSlice && v.kind != kindArray && v.kind != kindMap && v.kind != kindPointer && v.kind != kindAny {
		if _, ok := g.models[v.kind]; !ok {
			return v, fmt.Errorf("unsupported field type %s", v.kind)
		}
	}
	return v, nil
}

// splitDive splits rules at dive into the rules of a value and the rules of
// its elements.
func splitDive(rules []rule, k string) (before, after []rule, dived bool, err error) {
	for i, r := range rules {
		if r.name == "dive" {
			if r.value != "" || !collectionKind(k) {
				return nil, nil, false, errors.New("dive requires a slice, array, or map and no argument")
			}
			return rules[:i], rules[i+1:], true, nil
		}
	}
	return rules, nil, false, nil
}

// emitLength declares the rune length of a string when a length rule needs
// it, and returns the name of the variable. As in go-playground, each byte of
// invalid UTF-8 counts as one rune.
func (g *generator) emitLength(v checkedValue, rules []rule) string {
	if v.kind != "string" {
		return ""
	}
	for _, r := range rules {
		if lengthRule(r.name) || slices.ContainsFunc(r.alternatives, func(a rule) bool { return lengthRule(a.name) }) {
			length := fmt.Sprintf("veloLength%d", g.serial)
			g.serial++
			if v.pointer != "" {
				g.line("var %s int; if %s != nil { %s = utf8.RuneCountInString(%s) }", length, v.pointer, length, v.expr)
			} else {
				g.line("%s := utf8.RuneCountInString(%s)", length, v.expr)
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

// ruleEmitter emits the checks of the rules of one value before dive.
type ruleEmitter struct {
	g      *generator
	v      checkedValue
	checks *ruleContext
	path   pointerPath
	state  ruleState
	// integerChecks are the failure conditions of an integer that IsValid
	// joins into one check.
	integerChecks []string
}

// emitRules emits the checks of rules before dive. all holds every rule of
// the value.
func (g *generator) emitRules(v checkedValue, checks *ruleContext, all, rules []rule, path pointerPath) (ruleState, error) {
	e := ruleEmitter{g: g, v: v, checks: checks, path: path}
	e.nilPointer(all)
	for i, r := range rules {
		var err error
		switch {
		case r.name == "structonly" || r.name == "nostructlevel":
			err = e.structOnly(r, i, len(all))
			return e.state, err
		case omissionRule(r.name):
			err = e.omission(r)
		default:
			err = e.rule(r)
		}
		if err != nil {
			return e.state, err
		}
	}
	if checks.inconsistentBounds() {
		return e.state, errors.New("min exceeds max")
	}
	e.flushIntegerChecks()
	return e.state, nil
}

// nilPointer emits the check of a nil pointer. go-playground fails the first
// rule of a nil pointer and checks no other rule or nested value, unless the
// first rule checks nil itself.
func (e *ruleEmitter) nilPointer(all []rule) {
	pointer := e.v.pointer
	if e.v.kind == kindPointer {
		pointer = e.v.expr
	}
	if pointer == "" || len(all) == 0 || e.checks.checksNil(e.g, all[0]) {
		return
	}
	e.g.fail(pointer+" == nil", e.path, all[0].issueRule())
	e.g.line("if %s != nil {", pointer)
	e.state.guards++
	e.state.pointerGuarded = true
}

// flushIntegerChecks emits the joined integer checks.
func (e *ruleEmitter) flushIntegerChecks() {
	if len(e.integerChecks) > 0 {
		e.g.fail(strings.Join(e.integerChecks, " || "), e.path, "")
		e.integerChecks = nil
	}
}

// structOnly emits the checks of structonly or nostructlevel, the rule i of
// count rules. go-playground checks no later rule and no nested field after
// these tags. structonly still checks the struct-level rules.
func (e *ruleEmitter) structOnly(r rule, i, count int) error {
	e.state.done = true
	name := e.v.kind
	if p, ok := e.v.typ.(*ast.StarExpr); ok {
		name = kind(p.X)
	}
	if _, ok := e.g.models[name]; !ok || r.value != "" || i != count-1 {
		return fmt.Errorf("%s must be the last rule of a struct or struct pointer and takes no argument", r.name)
	}
	structRules, err := e.g.structRules(name)
	if err != nil || !structRules || r.name == "nostructlevel" {
		return err
	}
	if len(e.state.nestedGuards) > 0 {
		e.g.line("if %s {", strings.Join(e.state.nestedGuards, " && "))
		e.state.guards++
	}
	if e.v.kind == kindPointer && !e.state.pointerGuarded {
		e.g.line("if %s != nil {", e.v.expr)
		e.state.guards++
	}
	e.g.callStructRules(e.v.expr, e.path)
	return nil
}

// omission emits the guard of an omission rule, which skips the later checks.
func (e *ruleEmitter) omission(r rule) error {
	if r.value != "" {
		return fmt.Errorf("%s takes no argument", r.name)
	}
	condition, err := e.g.omissionCondition(r.name, e.v.scalarType, e.v.kind, e.v.expr, e.v.pointer)
	if err != nil {
		return err
	}
	e.flushIntegerChecks()
	if condition != "" {
		e.g.line("if %s {", condition)
		e.state.guards++
	}
	// Every omission condition of a pointer tests it for nil.
	e.state.pointerGuarded = e.state.pointerGuarded || e.v.pointer != "" || e.v.kind == kindPointer
	return nil
}

// rule emits the check of a rule that is not an omission rule.
func (e *ruleEmitter) rule(r rule) error {
	condition, err := e.checks.condition(e.g, r)
	if err != nil {
		if r.typeTag != "" {
			err = fmt.Errorf("%s.%s: %w", r.typeTag, typeTagMethod, err)
		}
		return err
	}
	if condition == "true" {
		return nil
	}
	condition = e.guardNested(r, condition)
	// The rules of an integer compare it only with integers. A
	// conditional rule can compare another field.
	failure := negateComparisons(condition, integerKind(e.v.kind) && !conditionalRule(r.name))
	// A later value rule skips a nil pointer, which go-playground cannot
	// check. After an omission guard, the pointer is not nil.
	if e.v.pointer != "" && !e.state.pointerGuarded && !e.checks.checksNil(e.g, r) {
		failure = e.v.pointer + " != nil && " + failure
	}
	if e.g.mode == modeIsValid && integerKind(e.v.kind) {
		e.integerChecks = append(e.integerChecks, failure)
		return nil
	}
	e.g.fail(failure, e.path, r.issueRule())
	return nil
}

// guardNested keeps the condition of a rule that the nested values need, and
// returns the condition to check.
func (e *ruleEmitter) guardNested(r rule, condition string) string {
	_, isStruct := e.g.models[e.v.kind]
	if r.name == "func" && (isStruct || e.v.kind == kindPointer) {
		// A failed function also skips the fields of a struct value or
		// pointer, as a failed registered rule does in go-playground.
		// The result is kept, so the function runs once.
		result := fmt.Sprintf("veloFunc%d", e.g.serial)
		e.g.serial++
		e.g.line("%s := %s", result, condition)
		condition = result
	}
	if r.name == "isdefault" || (r.name == "required" || r.name == "func") && isStruct || r.name == "func" && e.v.kind == kindPointer {
		e.state.nestedGuards = append(e.state.nestedGuards, condition)
	}
	return condition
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
		return g.walkArray(t, v, path, after, dived, o)
	case *ast.MapType:
		return g.walkMap(t, v.expr, path, after, dived, o)
	case *ast.Ident:
		if !v.scalar && v.kind != kindAny {
			return g.walkStruct(t.Name, v.expr, false, path, o.stack)
		}
	}
	return nil
}

// walkArray visits the elements of a slice or an array after dive.
func (g *generator) walkArray(t *ast.ArrayType, v checkedValue, path pointerPath, after []rule, dived bool, o owner) error {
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
	return nil
}

// presenceRule reports whether a rule checks only whether a value is nil.
// omitzero also checks the zero value that an any value holds.
func presenceRule(r rule) bool {
	return r.name == "required" || r.name == "isdefault" || r.name == "omitempty" || r.name == "omitnil" || conditionalRule(r.name)
}
