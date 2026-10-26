package gen

import (
	"errors"
	"go/ast"
)

func omissionRule(name string) bool {
	return name == "omitempty" || name == "omitzero" || name == "omitnil"
}

// omissionCondition returns the condition that keeps the later rules active.
// For a pointer, typ, kind, and expr describe the value that it points to.
func (g *generator) omissionCondition(rule string, typ ast.Expr, kind, expr, pointer string) (string, error) {
	if pointer != "" {
		if rule != "omitzero" {
			return pointer + " != nil", nil
		}
		condition, err := g.omissionCondition(rule, typ, kind, expr, "")
		if err != nil || condition == "" {
			return pointer + " != nil", err
		}
		return pointer + " != nil && " + condition, nil
	}
	// An array is never nil. go-playground skips it when every element is zero.
	if kind == "array" && rule != "omitnil" {
		return g.conditionalPresence(typ, expr, nil)
	}
	if kind == "slice" || kind == "map" {
		if rule == "omitzero" {
			return "len(" + expr + ") > 0", nil
		}
		return expr + " != nil", nil
	}
	if kind == "pointer" || kind == "any" {
		if rule == "omitzero" {
			return "", errors.New("omitzero is not supported on struct pointers")
		}
		return expr + " != nil", nil
	}
	if rule == "omitnil" {
		return "", nil
	}
	condition := ""
	switch kind {
	case "string":
		condition = expr + ` != ""`
	case "bool":
		condition = expr
	case "int", "int64", "uint64", "time.Duration", "float64":
		condition = expr + " != 0"
	case "time.Time":
		condition = expr + " != (time.Time{})"
	default:
		// go-playground skips a value struct when all of its fields are zero.
		return g.conditionalPresence(typ, expr, nil)
	}
	return condition, nil
}
