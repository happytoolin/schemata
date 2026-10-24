package gen

import (
	"fmt"
	"go/ast"
	"strconv"
	"strings"
)

// structMethod is the model method that holds struct-level rules. It is the
// Velo form of a go-playground struct-level function. It appends issues with
// paths relative to the model.
const structMethod = "AppendStructIssues"

// structRules reports whether the struct type name declares struct-level
// rules.
func (g *generator) structRules(name string) (bool, error) {
	m, ok := g.methods[name+"."+structMethod]
	if !ok {
		return false, nil
	}
	if len(m.params) != 1 || len(m.results) != 1 || !g.issueSlice(m.params[0], m.imports) || !g.issueSlice(m.results[0], m.imports) {
		return false, fmt.Errorf("%s.%s needs the signature func(dst []velo.Issue) []velo.Issue", name, structMethod)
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
	if g.mode != "Check" {
		prefix = g.pathExpression(path)
	}
	issues := fmt.Sprintf("veloStruct%d", g.serial)
	g.serial++
	switch g.mode {
	case "Check":
		g.line("if len(%s(nil)) > 0 { return false }", call)
	case "Validate":
		g.line("if %s := %s(nil); len(%s) > 0 {", issues, call, issues)
		if prefix != `""` {
			g.line("%s[0].Path = %s + %s[0].Path", issues, prefix, issues)
		}
		g.line("return %s[0]", issues)
		g.line("}")
	case "AppendIssues":
		if prefix == `""` {
			g.line("dst = %s(dst)", call)
		} else {
			g.line("%s := len(dst)", issues)
			g.line("dst = %s(dst)", call)
			g.line("for veloI := %s; veloI < len(dst); veloI++ { dst[veloI].Path = %s + dst[veloI].Path }", issues, prefix)
		}
		g.line("if limit > 0 && len(dst)-start >= limit { return dst[:start+limit] }")
	}
}
