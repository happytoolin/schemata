package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// typeTagMethod is the method that gives the rules of each value of a named
// type: func (Handle) VeloTag() string { return "min=3,alphanum" }.
const typeTagMethod = "VeloTag"

// readTypeTags sets the rules of each named type that has a VeloTag method.
// Velo reads the method at generation time and never calls it, so its body
// must return a string literal or a string constant of the package.
func readTypeTags(decls map[string]*ast.FuncDecl, consts map[string]string, named map[string]namedType) error {
	for _, name := range slices.Sorted(maps.Keys(decls)) {
		n, ok := named[name]
		if !ok {
			return fmt.Errorf("%s.%s: only a named type that is not a struct can have rules of its own; use field tags or %s", name, typeTagMethod, structMethod)
		}
		tag, err := typeTagText(decls[name], consts)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, typeTagMethod, err)
		}
		rules, err := parseRules(tag)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, typeTagMethod, err)
		}
		if len(rules) == 0 {
			return fmt.Errorf("%s.%s returns no rules", name, typeTagMethod)
		}
		for i, r := range rules {
			for _, a := range append([]rule{r}, r.alternatives...) {
				if fieldRule(a.name) {
					return fmt.Errorf("%s.%s: %s applies to a field, not to a type", name, typeTagMethod, a.name)
				}
			}
			rules[i].typeTag = name
		}
		n.rules = rules
		named[name] = n
	}
	return nil
}

// typeTagText returns the text that a VeloTag method returns.
func typeTagText(f *ast.FuncDecl, consts map[string]string) (string, error) {
	results := f.Type.Results
	if len(f.Type.Params.List) != 0 || results == nil || len(results.List) != 1 || len(results.List[0].Names) > 1 || !isIdent(results.List[0].Type, "string") {
		return "", fmt.Errorf("the method needs the signature %s() string", typeTagMethod)
	}
	switch e := returnedExpr(f).(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			return strconv.Unquote(e.Value)
		}
	case *ast.Ident:
		if text, ok := consts[e.Name]; ok {
			return text, nil
		}
	}
	return "", errors.New("the method body must be one return statement with a string literal or a string constant of the package")
}

// returnedExpr returns x when the body of f is the one statement return x,
// or nil.
func returnedExpr(f *ast.FuncDecl) ast.Expr {
	if f.Body == nil || len(f.Body.List) != 1 {
		return nil
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	return ret.Results[0]
}

// readStringConstants adds each package constant of file whose value is a
// string literal.
func readStringConstants(file *ast.File, consts map[string]string) error {
	for _, decl := range file.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST {
			continue
		}
		for _, spec := range d.Specs {
			if err := readStringConstant(spec.(*ast.ValueSpec), consts); err != nil {
				return err
			}
		}
	}
	return nil
}

// readStringConstant adds each constant of s whose value is a string
// literal.
func readStringConstant(s *ast.ValueSpec, consts map[string]string) error {
	if len(s.Values) != len(s.Names) {
		return nil
	}
	for i, v := range s.Values {
		lit, ok := v.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		text, err := strconv.Unquote(lit.Value)
		if err != nil {
			return err
		}
		consts[s.Names[i].Name] = text
	}
	return nil
}

// fieldRule reports whether a rule applies to a field and not to a value:
// presence, omission, and traversal rules, and rules that read another field.
func fieldRule(name string) bool {
	return omissionRule(name) || conditionalRule(name) || strings.HasSuffix(name, "field") ||
		slices.Contains([]string{"required", "isdefault", "dive", "keys", "endkeys", "structonly", "nostructlevel", "fieldcontains", "fieldexcludes"}, name)
}

// typeRulesInside reports whether a value of type t, or a pointer target,
// element, key, or map value inside it, has the rules of a type. It does not
// look into structs, which keep their own rules for map values.
func (g *generator) typeRulesInside(t ast.Expr) bool {
	if len(g.named[g.typeNames[t]].rules) > 0 {
		return true
	}
	switch t := t.(type) {
	case *ast.StarExpr:
		return g.typeRulesInside(t.X)
	case *ast.ArrayType:
		return g.typeRulesInside(t.Elt)
	case *ast.MapType:
		return g.typeRulesInside(t.Key) || g.typeRulesInside(t.Value)
	}
	return false
}

// withTypeRules adds the VeloTag rules of the type of t, or of the type that
// t points to, after the field rules before dive. So an omission rule of the
// field also skips them.
func (g *generator) withTypeRules(t ast.Expr, rules []rule) ([]rule, error) {
	value := t
	if p, ok := t.(*ast.StarExpr); ok {
		value = p.X
	}
	name := g.typeNames[value]
	typeRules := g.named[name].rules
	if len(typeRules) == 0 {
		return rules, nil
	}
	// Generated code imports no model package, so it cannot call the
	// functions of the package of an imported type.
	if g.named[name].scope != "" && slices.ContainsFunc(typeRules, func(r rule) bool {
		return r.name == "func" || slices.ContainsFunc(r.alternatives, func(a rule) bool { return a.name == "func" })
	}) {
		return nil, fmt.Errorf("%s.%s: generated code cannot call a function of an imported package", typeRules[0].typeTag, typeTagMethod)
	}
	i := slices.IndexFunc(rules, func(r rule) bool { return r.name == "dive" })
	if i < 0 {
		i = len(rules)
	}
	combined := slices.Concat(rules[:i], typeRules, rules[i:])
	if err := checkDuplicates(combined); err != nil {
		return nil, fmt.Errorf("%w in the field tag and in %s.%s", err, typeRules[0].typeTag, typeTagMethod)
	}
	return combined, nil
}
