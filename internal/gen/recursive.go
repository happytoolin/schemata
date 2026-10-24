package gen

import (
	"fmt"
	"slices"
	"strings"
)

// helper is a generated function that checks one recursive struct type in
// one method mode. Inlined checks cannot visit a value of the same type again.
type helper struct{ mode, name string }

// helperPrefix is the parameter that holds the JSON Pointer of the checked
// value. The generated code builds it for each nested call.
const helperPrefix = "veloPrefix"

func helperName(h helper) string { return "velo" + h.mode + h.name }

// callHelper checks the struct pointer expr with the helper for type name.
func (g *generator) callHelper(name, expr string, path pointerPath) error {
	if strings.ContainsAny(name, "./") {
		return fmt.Errorf("recursive type %s from another package is not supported", name)
	}
	h := helper{g.mode, name}
	if !slices.Contains(g.helpers, h) {
		g.helpers = append(g.helpers, h)
	}
	switch g.mode {
	case "Check":
		g.line("if !%s(%s) { return false }", helperName(h), expr)
	case "Validate":
		g.line("if veloErr := %s(%s, %s); veloErr != nil { return veloErr }", helperName(h), expr, g.pathExpression(path))
	case "AppendIssues":
		g.line("dst = %s(dst, limit, start, %s, %s)", helperName(h), expr, g.pathExpression(path))
		g.line("if limit > 0 && len(dst)-start >= limit { return dst }")
	}
	return nil
}

// returnHelper returns the result of the helper for a selected model.
func (g *generator) returnHelper(h helper) {
	switch h.mode {
	case "Check":
		g.line("return %s(v)", helperName(h))
	case "Validate":
		g.line(`return %s(v, "")`, helperName(h))
	case "AppendIssues":
		g.line(`return %s(dst, limit, start, v, "")`, helperName(h))
	}
}

func (g *generator) emitHelper(h helper) error {
	g.mode = h.mode
	name := helperName(h)
	path := pointerPath{parts: []pointerPart{{expr: helperPrefix}}}
	switch h.mode {
	case "Check":
		g.line("func %s(v *%s) bool {", name, h.name)
	case "Validate":
		g.line("func %s(v *%s, %s string) error {", name, h.name, helperPrefix)
	case "AppendIssues":
		g.line("func %s(dst []velo.Issue, limit, start int, v *%s, %s string) []velo.Issue {", name, h.name, helperPrefix)
	}
	if err := g.walkStruct(h.name, "v", true, path, nil); err != nil {
		return err
	}
	switch h.mode {
	case "Check":
		g.line("return true")
	case "Validate":
		g.line("return nil")
	case "AppendIssues":
		g.line("return dst")
	}
	g.line("}")
	return nil
}
