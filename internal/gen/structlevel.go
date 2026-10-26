package gen

import (
	"fmt"
	"go/ast"
	"strconv"
	"strings"
)

// structMethod is the model method that holds struct-level rules. It is the
// Velo form of a go-playground struct-level function. It returns issues with
// paths relative to the model, or nil.
const structMethod = "StructIssues"

// structRules reports whether the struct type name declares struct-level
// rules.
func (g *generator) structRules(name string) (bool, error) {
	m, ok := g.methods[name+"."+structMethod]
	if !ok {
		return false, nil
	}
	if len(m.params) != 0 || len(m.results) != 1 || !g.issueSlice(m.results[0], m.imports) {
		return false, fmt.Errorf("%s.%s needs the signature func() []velo.Issue", name, structMethod)
	}
	return true, nil
}

// issueSlice reports whether t is a slice of the Issue type of the runtime
// package.
func (g *generator) issueSlice(t ast.Expr, imports []*ast.ImportSpec) bool {
	slice, ok := t.(*ast.ArrayType)
	if !ok || slice.Len != nil {
		return false
	}
	issue, ok := slice.Elt.(*ast.SelectorExpr)
	if !ok || issue.Sel.Name != "Issue" {
		return false
	}
	pkg, ok := issue.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, imp := range imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != g.runtimeImport {
			continue
		}
		_, name, _ := strings.CutLast(path, "/")
		if name == "" {
			name = path
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == pkg.Name {
			return true
		}
	}
	return false
}

// callStructRules checks the struct-level rules of the struct at expr after
// its fields, as go-playground does. The generated code adds the path of the
// struct to each issue.
func (g *generator) callStructRules(expr string, path pointerPath) {
	call := expr + "." + structMethod
	prefix := `""`
	if g.mode != modeIsValid {
		prefix = g.pathExpression(path)
	}
	issues := fmt.Sprintf("veloStruct%d", g.serial)
	g.serial++
	// The method owns the slice that it returns, so the generated code
	// copies each issue before it adds the path of the struct.
	switch g.mode {
	case modeIsValid:
		g.line("if len(%s()) > 0 { return false }", call)
	case modeValidate:
		g.line("if %s := %s(); len(%s) > 0 {", issues, call, issues)
		if prefix == `""` {
			g.line("return %s[0]", issues)
		} else {
			g.line("return velo.Issue{Path: %s + %s[0].Path, Rule: %s[0].Rule}", prefix, issues, issues)
		}
		g.line("}")
	case modeValidateAll:
		if prefix == `""` {
			g.line("dst = append(dst, %s()...)", call)
		} else {
			g.line("for _, %s := range %s() {", issues, call)
			g.line("%s.Path = %s + %s.Path", issues, prefix, issues)
			g.line("dst = append(dst, %s)", issues)
			g.line("}")
		}
	}
}
