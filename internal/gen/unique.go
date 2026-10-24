package gen

import (
	"fmt"
	"go/ast"
	"strings"
)

// unique checks distinct values as go-playground does. Without an argument,
// a slice or array compares its elements and a map compares its values. With
// a field name, a slice or array of structs compares that field of each
// element, and a scalar compares its value with that sibling field.
func (c *ruleContext) unique(g *generator, r rule) (string, error) {
	collection := c.typ
	if p, ok := collection.(*ast.StarExpr); ok {
		collection = p.X
	}
	switch {
	case c.kind == "map" && r.value == "":
		return mapUnique(collection.(*ast.MapType), c.expr)
	case c.kind != "slice" && c.kind != "array":
		return c.uniqueSibling(g, r)
	}
	element, pointer := collection.(*ast.ArrayType).Elt, false
	if p, ok := element.(*ast.StarExpr); ok {
		element, pointer = p.X, true
	}
	if r.value != "" {
		return c.uniqueField(g, r, element, pointer)
	}
	values := c.expr
	if c.kind == "array" {
		values += "[:]"
	}
	ek := kind(element)
	_, model := g.models[ek]
	switch {
	case ek == "any" && !pointer:
		return "velo.UniqueAny(" + values + ")", nil
	case model && !g.comparable(element):
		// go-playground panics when it hashes such an element.
		return "", fmt.Errorf("unique needs struct elements that Go can compare")
	case !model && ek != "string" && !integerKind(ek) && ek != "float64" && ek != "bool":
		return "", fmt.Errorf("unique supports slices or arrays of strings, numbers, bools, any values, or structs, or pointers to them")
	case pointer:
		return "velo.UniquePointers(" + values + ")", nil
	}
	return "velo.Unique(" + values + ")", nil
}

// uniqueField compares one field of each struct element. As in go-playground,
// a nil element and a nil field pointer give the same key.
func (c *ruleContext) uniqueField(g *generator, r rule, element ast.Expr, pointer bool) (string, error) {
	m, ok := g.models[kind(element)]
	if !ok {
		return "", fmt.Errorf("unique=%s needs a slice or array of structs or struct pointers", r.value)
	}
	found, ok, err := g.member(m, r.value, func(m model) []field { return m.contextFields })
	if err != nil {
		return "", err
	}
	if !ok || strings.Contains(r.value, ".") || len(found.pointers) > 0 {
		return "", fmt.Errorf("unique=%s needs a field of the element struct", r.value)
	}
	typ, err := g.qualify(found.typ, found.owner)
	if err != nil {
		return "", err
	}
	index := fmt.Sprintf("veloIndex%d", g.serial)
	g.serial++
	value := c.expr + "[" + index + "]"
	var guards []string
	if pointer {
		guards = append(guards, value+" != nil")
	}
	key := value + found.selector
	if p, ok := typ.(*ast.StarExpr); ok {
		guards = append(guards, key+" != nil")
		typ, key = p.X, "(*"+key+")"
	}
	id, ok := typ.(*ast.Ident)
	if !ok || !scalarKind(kind(typ)) {
		return "", fmt.Errorf("unique=%s needs a scalar or scalar-pointer field", r.value)
	}
	if strings.HasPrefix(id.Name, "time.") {
		g.needsTime = true
	}
	key = g.converted(typ, key)
	if len(guards) == 0 {
		return fmt.Sprintf("velo.UniqueBy(len(%s), func(%s int) (%s, bool) { return %s, true })", c.expr, index, id.Name, key), nil
	}
	return fmt.Sprintf("velo.UniqueBy(len(%s), func(%s int) (key %s, ok bool) { if %s { key, ok = %s, true }; return })",
		c.expr, index, id.Name, strings.Join(guards, " && "), key), nil
}

// uniqueSibling compares a scalar with a sibling field. go-playground
// compares the two values as interfaces, so values of different types are
// always distinct. Velo requires the same unnamed type.
func (c *ruleContext) uniqueSibling(g *generator, r rule) (string, error) {
	this := c.typ
	if p, ok := this.(*ast.StarExpr); ok {
		this = p.X
	}
	if r.value == "" || strings.Contains(r.value, ".") || !scalarKind(c.kind) || c.parentExpr == "" {
		return "", fmt.Errorf("unique requires a slice, array, or map, or a sibling field name on a scalar")
	}
	found, ok, err := g.member(c.parent, r.value, func(m model) []field { return m.contextFields })
	if err != nil {
		return "", err
	}
	var other ast.Expr
	if ok && len(found.pointers) == 0 {
		if other, err = g.qualify(found.typ, found.owner); err != nil {
			return "", err
		}
	}
	a, aok := this.(*ast.Ident)
	b, bok := other.(*ast.Ident)
	if !aok || !bok || kind(a) != kind(b) || g.basicType(a) != g.basicType(b) || g.namedScalars[a] || g.namedScalars[b] {
		return "", fmt.Errorf("unique=%s needs a sibling field of the same unnamed type", r.value)
	}
	return c.expr + " != " + g.converted(b, c.parentExpr+found.selector), nil
}

// comparable reports whether Go compares values of type t without a run-time
// panic. An interface can hold a value that Go cannot compare.
func (g *generator) comparable(t ast.Expr) bool {
	switch t := t.(type) {
	case *ast.StarExpr:
		return true
	case *ast.ArrayType:
		return t.Len != nil && g.comparable(t.Elt)
	case *ast.Ident:
		if scalarKind(kind(t)) {
			return true
		}
		inner, ok := g.models[t.Name]
		if !ok {
			return false
		}
		for _, f := range inner.contextFields {
			typ, err := g.qualify(f.typ, inner)
			if err != nil || !g.comparable(typ) {
				return false
			}
		}
		return true
	}
	return false
}
