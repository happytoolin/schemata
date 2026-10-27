package gen

import "go/ast"

// A kind classifies a checked type for the rules. It is the Go name of a basic
// type, such as "string", "int64", or "time.Time", the name of a model, or one
// of these kinds of an unnamed type.
const (
	kindPointer     = "pointer"
	kindSlice       = "slice"
	kindArray       = "array"
	kindMap         = "map"
	kindAny         = "any"
	kindChan        = "chan"
	kindFunc        = "func"
	kindUnsupported = "unsupported"
)

// kind returns the kind of the type t.
func kind(t ast.Expr) string {
	switch t := t.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return kindPointer
	case *ast.ArrayType:
		if t.Len == nil {
			return kindSlice
		}
		return kindArray
	case *ast.MapType:
		return kindMap
	case *ast.InterfaceType:
		if len(t.Methods.List) == 0 {
			return kindAny
		}
	case *ast.ChanType:
		return kindChan
	case *ast.FuncType:
		return kindFunc
	}
	return kindUnsupported
}

// scalarKind reports whether rules check a value of kind k as one value.
func scalarKind(k string) bool {
	return k == "string" || integerKind(k) || k == "float64" || k == "bool" || k == "time.Time"
}

// integerKind reports whether a value of kind k is an integer.
// time.Duration is an int64.
func integerKind(k string) bool {
	return k == "int" || k == "int64" || k == "uint64" || k == "time.Duration"
}

// collectionKind reports kinds whose bounds compare their length.
func collectionKind(k string) bool {
	return k == kindSlice || k == kindArray || k == kindMap
}
