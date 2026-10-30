package gen

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// generatedMethods are the methods that Velo generates for a selected struct.
var generatedMethods = []string{"IsValid", "Validate", "ValidateAll", "DecodeJSON"}

// validateFn calls a method of the value without arguments, as go-playground
// does. A bool result passes when true, and an error result passes when nil.
// The error text is not kept. A nil pointer fails as the first rule and skips
// the call as a later rule.
func (c *ruleContext) validateFn(g *generator, r rule) (string, error) {
	g.opaqueCall = true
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

// function calls the package function of a func rule with the value. The
// function takes the value type, and then also gets a nil pointer, or the
// type that a pointer points to, and then a nil pointer fails as the first
// rule and skips the call as a later rule.
func (c *ruleContext) function(g *generator, r rule) (string, error) {
	name := r.value
	if !token.IsIdentifier(name) {
		return "", errors.New("func needs the name of a function of the package")
	}
	// Generated code imports no model package, so it can call only the
	// functions of its own package.
	if c.parent.scope != "" {
		return "", fmt.Errorf("func=%s: generated code cannot call a function of an imported package", name)
	}
	value, err := g.typeText(c.typ)
	if err != nil {
		return "", fmt.Errorf("func=%s: %w", name, err)
	}
	want := "func(" + value + ") bool"
	pointed, pointer := strings.CutPrefix(value, "*")
	if pointer {
		want += " or func(" + pointed + ") bool"
	}
	f, ok := g.funcs[name]
	if !ok {
		return "", fmt.Errorf("func=%s needs function %s of the package with the signature %s", name, name, want)
	}
	param := ""
	if len(f.params) == 1 {
		param = parameterText(f.params[0], f.imports)
	}
	if len(f.results) != 1 || !isIdent(f.results[0], "bool") || param != value && (!pointer || param != pointed) {
		return "", fmt.Errorf("func=%s needs the signature %s", name, want)
	}
	if param == value {
		return name + "(" + c.valueExpr + ")", nil
	}
	return c.valueExpr + " == nil || " + name + "(*" + c.valueExpr + ")", nil
}

// checksNil reports whether rule r checks a nil pointer itself. go-playground
// runs the omission rules, required, isdefault, and the conditional rules for
// nil, and a function registered with callValidationEvenIfNull, as a func
// rule of the pointer type.
func (c *ruleContext) checksNil(g *generator, r rule) bool {
	if omissionRule(r.name) || conditionalRule(r.name) || r.name == "required" || r.name == "isdefault" {
		return true
	}
	if r.name != "func" {
		return false
	}
	f, ok := g.funcs[r.value]
	value, err := g.typeText(c.typ)
	return ok && err == nil && len(f.params) == 1 && parameterText(f.params[0], f.imports) == value
}

// typeText returns the Go form of a value type of the walk, with the names of
// its named types.
func (g *generator) typeText(t ast.Expr) (string, error) {
	text := g.typeNames[t]
	switch t := t.(type) {
	case *ast.Ident:
		if text == "" {
			text = cmp.Or(g.conversions[t], t.Name)
		}
		// A scoped name holds the package path.
		if strings.Contains(text, ".") && text != "time.Time" && text != "time.Duration" {
			return "", fmt.Errorf("generated code cannot name type %s of an imported package", text)
		}
		return text, nil
	case *ast.StarExpr:
		x, err := g.typeText(t.X)
		return "*" + x, err
	case *ast.ArrayType:
		if text != "" {
			return text, nil
		}
		elt, err := g.typeText(t.Elt)
		if t.Len != nil {
			return "[" + types.ExprString(t.Len) + "]" + elt, err
		}
		return "[]" + elt, err
	case *ast.MapType:
		if text != "" {
			return text, nil
		}
		key, err := g.typeText(t.Key)
		if err != nil {
			return "", err
		}
		value, err := g.typeText(t.Value)
		return "map[" + key + "]" + value, err
	case *ast.InterfaceType:
		return "any", nil
	}
	return "", errors.New("unsupported function parameter type")
}

// parameterText returns the Go form of a parameter type, in the form of
// typeText.
func parameterText(t ast.Expr, imports []*ast.ImportSpec) string {
	switch t := t.(type) {
	case *ast.Ident:
		return cmp.Or(basicAliases[t.Name], t.Name)
	case *ast.StarExpr:
		return "*" + parameterText(t.X, imports)
	case *ast.ArrayType:
		if t.Len != nil {
			return "[" + types.ExprString(t.Len) + "]" + parameterText(t.Elt, imports)
		}
		return "[]" + parameterText(t.Elt, imports)
	case *ast.MapType:
		return "map[" + parameterText(t.Key, imports) + "]" + parameterText(t.Value, imports)
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return "any"
		}
	case *ast.SelectorExpr:
		// The time package can have another name in the file.
		for _, imp := range imports {
			if x, ok := t.X.(*ast.Ident); ok && imp.Path.Value == strconv.Quote("time") && (imp.Name == nil && x.Name == "time" || imp.Name != nil && imp.Name.Name == x.Name) {
				return "time." + t.Sel.Name
			}
		}
	}
	return types.ExprString(t)
}

func isIdent(t ast.Expr, name string) bool {
	id, ok := t.(*ast.Ident)
	return ok && id.Name == name
}
