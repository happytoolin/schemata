package gen

import (
	"cmp"
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

// generatedMethods are the methods that Velo generates for a selected struct.
var generatedMethods = []string{"Check", "Validate", "ValidateAll", "AppendIssues", "DecodeJSON"}

// validateFn calls a method of the value without arguments, as go-playground
// does. A bool result passes when true, and an error result passes when nil.
// The error text is not kept. A nil pointer skips the call, as it skips other
// value rules and nested checks.
func (c *ruleContext) validateFn(g *generator, r rule) (string, error) {
	name := cmp.Or(r.value, "Validate")
	typ, receiver, pointer := c.typ, c.valueExpr, false
	if p, ok := typ.(*ast.StarExpr); ok {
		typ, pointer = p.X, true
	}
	if c.pointer != "" {
		receiver = c.pointer
	}
	typeName := g.typeNames[typ]
	if id, ok := typ.(*ast.Ident); ok && typeName == "" {
		if _, ok := g.models[id.Name]; ok {
			typeName = id.Name
		}
	}
	if typeName == "" {
		return "", fmt.Errorf("validateFn needs a declared named type with method %s", name)
	}
	if g.selected[typeName] && slices.Contains(generatedMethods, name) {
		return "", fmt.Errorf("validateFn would call the generated %s.%s method; name another method", typeName, name)
	}
	m, ok := g.methods[typeName+"."+name]
	if !ok {
		return "", fmt.Errorf("validateFn needs method %s on %s", name, typeName)
	}
	// An imported type has a scoped name, and its unexported methods are not visible.
	if strings.Contains(typeName, ".") && !ast.IsExported(name) {
		return "", fmt.Errorf("validateFn cannot call unexported method %s of imported type %s", name, typeName)
	}
	if len(m.params) != 0 || len(m.results) != 1 || !isIdent(m.results[0], "bool") && !isIdent(m.results[0], "error") {
		return "", fmt.Errorf("validateFn needs %s.%s to take no arguments and return one bool or error", typeName, name)
	}
	call := receiver + "." + name + "()"
	if isIdent(m.results[0], "error") {
		call += " == nil"
	}
	if pointer && c.pointer == "" {
		return receiver + " == nil || " + call, nil
	}
	return call, nil
}

func isIdent(t ast.Expr, name string) bool {
	id, ok := t.(*ast.Ident)
	return ok && id.Name == name
}
