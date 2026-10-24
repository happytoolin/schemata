package main

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"path"
	"slices"
	"strconv"
)

// testMethods collects the methods that the upstream test file declares on
// each type. A capture holds values, not code, so the importer copies the
// methods to the local type that replaces the upstream type.
func testMethods(fset *token.FileSet, file *ast.File) (map[string]upstreamMethods, error) {
	packages := map[string]string{}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		name := path.Base(importPath)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		packages[name] = importPath
	}
	methods := map[string]upstreamMethods{}
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || f.Recv == nil || len(f.Recv.List) != 1 {
			continue
		}
		receiver := &f.Recv.List[0].Type
		if p, ok := (*receiver).(*ast.StarExpr); ok {
			receiver = &p.X
		}
		id, ok := (*receiver).(*ast.Ident)
		if !ok {
			continue
		}
		key := file.Name.Name + "." + id.Name
		m := methods[key]
		// The signature can also use a package, such as driver.Value.
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := s.X.(*ast.Ident); ok && packages[x.Name] != "" && !slices.Contains(m.imports, packages[x.Name]) {
					m.imports = append(m.imports, packages[x.Name])
				}
			}
			return true
		})
		*receiver = ast.NewIdent(methodReceiver)
		var out bytes.Buffer
		if err := printer.Fprint(&out, fset, f); err != nil {
			return nil, err
		}
		*receiver = id
		m.source += out.String() + "\n"
		methods[key] = m
	}
	return methods, nil
}
