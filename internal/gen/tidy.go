package gen

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
)

// tidyLoops removes the blank reads that keep loop variables in use. The
// emitter writes `_ = x` after it defines a loop variable x, because it does
// not know yet whether the rules in the loop read x. tidyLoops removes each
// blank read, and then it removes each variable that the loop does not read:
// a range variable becomes the blank identifier or goes away, and a value
// definition such as `x := m[k]` goes away.
func tidyLoops(decls []byte) []byte {
	const header = "package p\n"
	src := append([]byte(header), decls...)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		// format.Source reports the error.
		return decls
	}
	offset := func(p token.Pos) int { return fset.Position(p).Offset }
	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	// removeLine removes the line that holds s.
	removeLine := func(s ast.Stmt) {
		start := bytes.LastIndexByte(src[:offset(s.Pos())], '\n') + 1
		end := offset(s.End())
		if i := bytes.IndexByte(src[end:], '\n'); i >= 0 {
			end += i + 1
		}
		edits = append(edits, edit{start, end, ""})
	}
	ast.Inspect(file, func(n ast.Node) bool {
		loop, ok := n.(*ast.RangeStmt)
		if !ok || loop.Tok != token.DEFINE {
			return true
		}
		removed := map[ast.Stmt]bool{}
		blank := map[string]bool{}
		for _, s := range loop.Body.List {
			if name := blankRead(s); name != "" {
				removed[s] = true
				blank[name] = true
			}
		}
		if len(removed) == 0 {
			return true
		}
		used := func(name string) bool { return readsName(loop.Body.List, removed, name) }
		// A value that the body does not read needs no definition. Removing
		// the definition can leave the key unread, so this runs first.
		for _, s := range loop.Body.List {
			if a, ok := s.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Lhs) == 1 {
				if id, ok := a.Lhs[0].(*ast.Ident); ok && blank[id.Name] && !used(id.Name) {
					removed[s] = true
				}
			}
		}
		for s := range removed {
			removeLine(s)
		}
		key, value := rangeName(loop.Key), rangeName(loop.Value)
		if blank[key] && !used(key) {
			key = "_"
		}
		if blank[value] && !used(value) {
			value = ""
		}
		vars := ""
		switch {
		case value != "":
			vars = key + ", " + value + " := "
		case key != "_":
			vars = key + " := "
		}
		edits = append(edits, edit{offset(loop.Key.Pos()), offset(loop.X.Pos()), vars + "range "})
		return true
	})
	slices.SortFunc(edits, func(a, b edit) int { return b.start - a.start })
	for _, e := range edits {
		src = slices.Concat(src[:e.start], []byte(e.text), src[e.end:])
	}
	return src[len(header):]
}

// readsName reports whether the statements, except the removed ones, read
// name. The names that a definition defines are not reads.
func readsName(list []ast.Stmt, removed map[ast.Stmt]bool, name string) bool {
	found := false
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, r := range n.Rhs {
					ast.Inspect(r, visit)
				}
				return false
			}
		case *ast.Ident:
			found = n.Name == name
		}
		return true
	}
	for _, s := range list {
		if !removed[s] {
			ast.Inspect(s, visit)
		}
	}
	return found
}

// blankRead returns x for the statement `_ = x`, or empty text.
func blankRead(s ast.Stmt) string {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || !isIdent(a.Lhs[0], "_") {
		return ""
	}
	if id, ok := a.Rhs[0].(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// rangeName returns the name of a range variable, or empty text for none.
func rangeName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
