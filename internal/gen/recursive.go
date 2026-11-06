package gen

import (
	"fmt"
	"slices"
	"strings"
)

// helper is a generated function that checks one recursive struct type in
// one method mode. Inlined checks cannot visit a value of the same type again.
type helper struct {
	mode mode
	name string
}

// helperPath is the velo.Path parameter that holds the JSON Pointer of the
// checked value. Each nested call appends its parts, and only an issue builds
// the text, so a valid value allocates no path.
const helperPath = "veloPath"

// helperPathBuffer is the stack array of the parts of a path that a method
// passes to a helper. A path with more parts grows on the heap.
const helperPathBuffer = "[16]velo.PathPart"

func helperName(h helper) string { return "velo" + h.mode.String() + h.name }

// callHelper checks the struct pointer expr with the helper for type name.
func (g *generator) callHelper(name, expr string, path pointerPath) error {
	if strings.ContainsAny(name, "./") {
		return fmt.Errorf("recursive type %s from another package is not supported", name)
	}
	h := helper{g.mode, name}
	if !slices.Contains(g.helpers, h) {
		g.helpers = append(g.helpers, h)
	}
	if g.mode == modeIsValid {
		g.line("if !%s(%s) { return false }", helperName(h), expr)
		return nil
	}
	buf := fmt.Sprintf("veloPathBuffer%d", g.serial)
	g.serial++
	arg, err := path.helperArg(buf)
	if err != nil {
		return err
	}
	if strings.Contains(arg, buf) {
		g.line("var %s %s", buf, helperPathBuffer)
	}
	switch g.mode {
	case modeValidate:
		g.line("if veloErr := %s(%s, %s); veloErr != nil { return veloErr }", helperName(h), expr, arg)
	case modeValidateAll:
		g.line("dst = %s(dst, %s, %s)", helperName(h), expr, arg)
	}
	return nil
}

// returnHelper returns the result of the helper for a selected model.
func (g *generator) returnHelper(h helper) {
	switch h.mode {
	case modeIsValid:
		g.line("return %s(v)", helperName(h))
	case modeValidate:
		g.line("var veloPathBuffer %s", helperPathBuffer)
		g.line("return %s(v, veloPathBuffer[:0])", helperName(h))
	case modeValidateAll:
		g.line("var veloPathBuffer %s", helperPathBuffer)
		g.line("return %s(nil, v, veloPathBuffer[:0])", helperName(h))
	}
}

func (g *generator) emitHelper(h helper) error {
	g.mode = h.mode
	g.serial = 0
	g.line("")
	name := helperName(h)
	path := pointerPath{parts: []pointerPart{helperRoot}}
	switch h.mode {
	case modeIsValid:
		g.line("func %s(v *%s) bool {", name, h.name)
	case modeValidate:
		g.line("func %s(v *%s, %s velo.Path) error {", name, h.name, helperPath)
	case modeValidateAll:
		g.line("func %s(dst []velo.Issue, v *%s, %s velo.Path) []velo.Issue {", name, h.name, helperPath)
	}
	if err := g.walkStruct(h.name, "v", true, path, nil); err != nil {
		return err
	}
	g.returnPassed()
	g.line("}")
	return nil
}
