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
	packages, err := importedPackages(file)
	if err != nil {
		return nil, err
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
		m.imports = appendImports(m.imports, f, packages)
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

// importedPackages maps the name of each package that file imports to its
// import path.
func importedPackages(file *ast.File) (map[string]string, error) {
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
	return packages, nil
}

// appendImports appends to imports the path of each package in packages
// that f uses and that imports does not hold yet.
func appendImports(imports []string, f *ast.FuncDecl, packages map[string]string) []string {
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if x, ok := s.X.(*ast.Ident); ok && packages[x.Name] != "" && !slices.Contains(imports, packages[x.Name]) {
			imports = append(imports, packages[x.Name])
		}
		return true
	})
	return imports
}
