package gen

import (
	"fmt"
	"go/ast"
	"path"
	"slices"
	"strconv"
	"strings"
)

// valuerDirective names a type whose Value method gives the value that the
// rules check: //velo:valuer Type or //velo:valuer pkg.Type. It is the Velo
// form of go-playground's RegisterCustomTypeFunc with ValidateValuerType.
const valuerDirective = "//velo:valuer "

// readValuers adds the types that the valuer directives of file name. A type
// of another package gets its import path, so the key matches a qualified
// type name.
func readValuers(file *ast.File, valuers map[string]bool) error {
	for _, group := range file.Comments {
		for _, c := range group.List {
			if err := readValuer(c.Text, file.Imports, valuers); err != nil {
				return err
			}
		}
	}
	return nil
}

// readValuer adds the type that the valuer directive comment names. It
// ignores a comment that is not a directive.
func readValuer(comment string, imports []*ast.ImportSpec, valuers map[string]bool) error {
	text, ok := strings.CutPrefix(comment, valuerDirective)
	if !ok {
		return checkDirective(comment)
	}
	name := strings.TrimSpace(text)
	pkg, typ, qualified := strings.Cut(name, ".")
	if !qualified {
		typ = name
	}
	if !ast.IsExported(typ) && qualified || !isIdentifier(typ) || qualified && !isIdentifier(pkg) {
		return fmt.Errorf("valuer directive needs a type name or an imported type: %q", comment)
	}
	if qualified {
		importPath, err := packagePath(pkg, imports)
		if err != nil {
			return err
		}
		if importPath == "" {
			return fmt.Errorf("valuer directive %q: unknown import %s", comment, pkg)
		}
		name = importPath + "." + typ
	}
	if valuers[name] {
		return fmt.Errorf("duplicate valuer directive for %s", name)
	}
	valuers[name] = true
	return nil
}

// checkDirective rejects a comment that is a malformed valuer directive or
// another Velo directive.
func checkDirective(comment string) error {
	switch {
	case strings.HasPrefix(comment, strings.TrimSpace(valuerDirective)):
		return fmt.Errorf("malformed valuer directive %q", comment)
	case strings.HasPrefix(comment, "//velo:"):
		// The valuer directive is the only one. Another directive would
		// change no rule.
		return fmt.Errorf("unknown directive %q", comment)
	}
	return nil
}

// packagePath returns the path of the last import with the package name
// pkg, or empty text.
func packagePath(pkg string, imports []*ast.ImportSpec) (string, error) {
	importPath := ""
	for _, imp := range imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return "", err
		}
		if imp.Name != nil && imp.Name.Name == pkg || imp.Name == nil && path.Base(p) == pkg {
			importPath = p
		}
	}
	return importPath, nil
}

func isIdentifier(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
	}) && !(s[0] >= '0' && s[0] <= '9')
}

// checkValuers checks that each type of the package that a directive names
// is declared and has the method Value() (driver.Value, error). The compiler
// checks the method of an imported type.
func checkValuers(valuers, declared map[string]bool, methods map[string]method) error {
	for name := range valuers {
		if strings.Contains(name, ".") {
			continue
		}
		if !declared[name] {
			return fmt.Errorf("valuer directive names unknown type %s", name)
		}
		m, ok := methods[name+".Value"]
		if !ok || len(m.params) != 0 || len(m.results) != 2 || !isIdent(m.results[1], "error") || !driverValue(m.results[0], m.imports) {
			return fmt.Errorf("valuer %s needs the method Value() (driver.Value, error) of database/sql/driver", name)
		}
	}
	return nil
}

// driverValue reports whether t is database/sql/driver.Value.
func driverValue(t ast.Expr, imports []*ast.ImportSpec) bool {
	sel, ok := t.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Value" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, imp := range imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "database/sql/driver" {
			continue
		}
		if imp.Name == nil && pkg.Name == "driver" || imp.Name != nil && imp.Name.Name == pkg.Name {
			return true
		}
	}
	return false
}

// valuerType returns the qualified identifier of t when a valuer directive
// of the package of m names it.
func (g *generator) valuerType(t ast.Expr, m model) (*ast.Ident, bool) {
	name := ""
	switch t := t.(type) {
	case *ast.Ident:
		if m.valuers[t.Name] {
			name = m.scope + t.Name
		}
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return nil, false
		}
		for _, imp := range m.imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				continue
			}
			if (imp.Name != nil && imp.Name.Name == pkg.Name || imp.Name == nil && path.Base(p) == pkg.Name) && m.valuers[p+"."+t.Sel.Name] {
				name = p + "." + t.Sel.Name
			}
		}
	}
	if name == "" {
		return nil, false
	}
	id := ast.NewIdent(name)
	g.valuers[id] = true
	return id, true
}

// isValuer reports whether t is a type that a valuer directive names.
func (g *generator) isValuer(t ast.Expr) bool {
	id, ok := t.(*ast.Ident)
	return ok && g.valuers[id]
}

// valuerPresence is the presence of a valuer value: its Value method gives
// a present result.
func valuerPresence(expr string) string {
	return "velo.ValuerPresent(" + expr + ".Value())"
}

// walkValuer checks a value of a valuer type. The rules apply to the result
// of its Value method, as with go-playground's ValidateValuerType. Only the
// rules that check presence are supported, because the other rules depend on
// the dynamic type of the result.
func (g *generator) walkValuer(t ast.Expr, expr string, path pointerPath, rules []rule, o owner) error {
	// go-playground checks the Value result in place of the struct, so the
	// rules of the type would never run.
	name := t.(*ast.Ident).Name
	if g.checked(ast.NewIdent(name), o.stack) {
		return fmt.Errorf("valuer %s cannot have rules of its own, because Velo checks only its Value result", name)
	}
	for _, r := range rules {
		if !valuerRule(r) {
			return fmt.Errorf("%s cannot check a valuer; a valuer supports required, isdefault, omitempty, and the conditional rules", r.name)
		}
	}
	if !slices.ContainsFunc(rules, func(r rule) bool { return r.name != "omitempty" }) {
		return nil
	}
	g.serial++
	value, err := fmt.Sprintf("veloValuer%d", g.serial), fmt.Sprintf("veloValuerErr%d", g.serial)
	g.line("{")
	g.opaqueCall = true
	g.line("%s, %s := %s.Value()", value, err, expr)
	guards := 1
	defer func() {
		for range guards {
			g.line("}")
		}
	}()
	present := "velo.ValuerPresent(" + value + ", " + err + ")"
	// go-playground fails the first rule on a nil result, unless the rule is
	// omitempty or isdefault, and skips the other rules. A conditional rule
	// then fails whatever its condition is.
	if first := rules[0]; first.name != "omitempty" && first.name != "isdefault" {
		g.fail(err+" != nil || "+value+" == nil", path, first.issueRule())
		// IsValid and Validate return after the failure. ValidateAll
		// continues, so it skips the other rules here.
		if g.mode == modeValidateAll {
			g.line("if %s == nil && %s != nil {", err, value)
			guards++
		}
	}
	for _, r := range rules {
		switch r.name {
		case "omitempty":
			g.line("if %s {", present)
			guards++
		case "required":
			g.fail("!"+present, path, r.issueRule())
		case "isdefault":
			g.fail(present, path, r.issueRule())
		default:
			condition, err := g.conditionalCondition(r, t, expr, o.model, o.expr)
			if err != nil {
				return err
			}
			g.fail(negate(condition), path, r.issueRule())
		}
	}
	return nil
}

// valuerRule reports whether a valuer supports the rule r: required,
// isdefault, or omitempty without an argument, or a conditional rule that is
// not an OR group.
func valuerRule(r rule) bool {
	return r.value == "" && (r.name == "omitempty" || r.name == "required" || r.name == "isdefault") || conditionalRule(r.name) && len(r.alternatives) == 0
}
