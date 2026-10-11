package gen

import (
	"fmt"
	"go/ast"
	"strings"
)

func timeComparison(rule, left, right string) string {
	comparison := "(" + left + ").Compare(" + right + ")"
	op := map[string]string{"eq": "==", "ne": "!=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<="}[rule]
	return comparison + " " + op + " 0"
}

func timeStorage(typ ast.Expr) bool {
	switch typ := typ.(type) {
	case *ast.StarExpr:
		return kind(typ.X) == "time.Time"
	case *ast.ArrayType:
		return typ.Len == nil && timeStorage(typ.Elt)
	default:
		return kind(typ) == "time.Time"
	}
}

func (g *generator) timePathCondition(r rule, expr string, parent model, parentExpr string) (string, error) {
	typ, right, guard, err := g.conditionalField(parent, parentExpr, r.value)
	if err != nil {
		return "", err
	}
	if pointer, ok := typ.(*ast.StarExpr); ok {
		if guard != "" {
			guard += " && "
		}
		guard += right + " != nil"
		typ, right = pointer.X, "(*"+right+")"
	}
	if kind(typ) != "time.Time" {
		return "", fmt.Errorf("%s needs a time.Time path", r.name)
	}
	condition := timeComparison(strings.TrimSuffix(r.name, "csfield"), expr, right)
	if guard == "" {
		return condition, nil
	}
	if r.name == "necsfield" {
		return "!(" + guard + ") || " + condition, nil
	}
	return "(" + guard + ") && " + condition, nil
}
