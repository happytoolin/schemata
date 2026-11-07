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
	t := loopTidier{src: src, fset: fset}
	ast.Inspect(file, func(n ast.Node) bool {
		if loop, ok := n.(*ast.RangeStmt); ok && loop.Tok == token.DEFINE {
			t.tidy(loop)
		}
		return true
	})
	slices.SortFunc(t.edits, func(a, b edit) int { return a.start - b.start })
	var out bytes.Buffer
	out.Grow(len(src))
	at := len(header)
	for _, e := range t.edits {
		out.Write(src[at:e.start])
		out.WriteString(e.text)
		at = e.end
	}
	out.Write(src[at:])
	return out.Bytes()
}

// edit replaces the bytes from start to end with text.
type edit struct {
	start, end int
	text       string
}

// loopTidier collects the edits that tidyLoops makes to the source src.
type loopTidier struct {
	src   []byte
	fset  *token.FileSet
	edits []edit
}

// offset returns the byte offset of p in the source.
func (t *loopTidier) offset(p token.Pos) int { return t.fset.Position(p).Offset }

// removeLine removes the line that holds s.
func (t *loopTidier) removeLine(s ast.Stmt) {
	start := bytes.LastIndexByte(t.src[:t.offset(s.Pos())], '\n') + 1
	end := t.offset(s.End())
	if i := bytes.IndexByte(t.src[end:], '\n'); i >= 0 {
		end += i + 1
	}
	t.edits = append(t.edits, edit{start, end, ""})
}

// tidy removes the blank reads in the body of loop, and the variables that
// the loop then does not read.
func (t *loopTidier) tidy(loop *ast.RangeStmt) {
	removed := map[ast.Stmt]bool{}
	blank := map[string]bool{}
	for _, s := range loop.Body.List {
		if name := blankRead(s); name != "" {
			removed[s] = true
			blank[name] = true
		}
	}
	if len(removed) == 0 {
		return
	}
	used := func(name string) bool { return readsName(loop.Body.List, removed, name) }
	// A value that the body does not read needs no definition. Removing
	// the definition can leave the key unread, so this runs first.
	for _, s := range loop.Body.List {
		if name := definedName(s); blank[name] && !used(name) {
			removed[s] = true
		}
	}
	for s := range removed {
		t.removeLine(s)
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
	t.edits = append(t.edits, edit{t.offset(loop.Key.Pos()), t.offset(loop.X.Pos()), vars + "range "})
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

// definedName returns x for the statement `x := y`, or empty text.
func definedName(s ast.Stmt) string {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 {
		return ""
	}
	if id, ok := a.Lhs[0].(*ast.Ident); ok {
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
