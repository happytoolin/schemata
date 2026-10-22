package gen

import "go/ast"

func timeComparison(rule, left, right string) string {
	comparison := "(" + left + ").Compare(" + right + ")"
	op := comparisonOperator(rule)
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
