package gen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type sourcePackage struct {
	name    string
	models  map[string]model
	methods map[string]bool
	tagged  []string
}

func readPackage(sources map[string][]byte) (*sourcePackage, error) {
	models := map[string]model{}
	methods := map[string]bool{}
	declared := map[string]bool{}
	var tagged []string
	packageName := ""
	fset := token.NewFileSet()
	for _, filename := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filename, sources[filename], 0)
		if err != nil {
			return nil, err
		}
		if packageName != "" && packageName != file.Name.Name {
			return nil, fmt.Errorf("%s: package %s does not match %s", filename, file.Name.Name, packageName)
		}
		packageName = file.Name.Name
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv != nil && len(f.Recv.List) == 1 {
				e := f.Recv.List[0].Type
				if p, ok := e.(*ast.StarExpr); ok {
					e = p.X
				}
				if n, ok := e.(*ast.Ident); ok {
					methods[n.Name+"."+f.Name.Name] = true
				}
			}
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts := spec.(*ast.TypeSpec)
				name := ts.Name.Name
				if declared[name] {
					return nil, fmt.Errorf("duplicate type %s", name)
				}
				declared[name] = true
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				for _, f := range st.Fields.List {
					if f.Tag == nil {
						continue
					}
					raw, err := strconv.Unquote(f.Tag.Value)
					if err != nil {
						return nil, err
					}
					_, found := reflect.StructTag(raw).Lookup("velo")
					if found || strings.Contains(raw, "velo:") {
						tagged = append(tagged, name)
						break
					}
				}
				m, err := readModel(ts, st)
				m.err = err
				m.imports = file.Imports
				models[name] = m
			}
		}
	}
	return &sourcePackage{packageName, models, methods, tagged}, nil
}

func (g *generator) loadPackage(path string) (*sourcePackage, error) {
	if pkg := g.packages[path]; pkg != nil {
		return pkg, nil
	}
	if g.loader == nil {
		return nil, fmt.Errorf("imported model %s needs package discovery", path)
	}
	sources, err := g.loader(path)
	if err != nil {
		return nil, err
	}
	pkg, err := readPackage(sources)
	if err != nil {
		return nil, err
	}
	g.packages[path] = pkg
	for name, m := range pkg.models {
		m.scope = path + "."
		g.models[m.scope+name] = m
	}
	return pkg, nil
}

func scalarKind(k string) bool {
	return k == "string" || integerKind(k) || k == "float64" || k == "bool" || k == "time.Time"
}

// qualify keeps names from different packages distinct. Generated expressions
// only access fields, so the generated file needs no model package imports.
func (g *generator) qualify(t ast.Expr, m model) (ast.Expr, error) {
	switch t := t.(type) {
	case *ast.Ident:
		if scalarKind(t.Name) || t.Name == "any" {
			return t, nil
		}
		return ast.NewIdent(m.scope + t.Name), nil
	case *ast.StarExpr:
		x, err := g.qualify(t.X, m)
		return &ast.StarExpr{X: x}, err
	case *ast.ArrayType:
		x, err := g.qualify(t.Elt, m)
		return &ast.ArrayType{Len: t.Len, Elt: x}, err
	case *ast.MapType:
		key, err := g.qualify(t.Key, m)
		if err != nil {
			return nil, err
		}
		value, err := g.qualify(t.Value, m)
		return &ast.MapType{Key: key, Value: value}, err
	case *ast.SelectorExpr:
		alias, ok := t.X.(*ast.Ident)
		if !ok {
			return nil, fmt.Errorf("unsupported qualified type")
		}
		if t.Sel.Name == "Duration" || t.Sel.Name == "Time" {
			for _, imp := range m.imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					return nil, err
				}
				name := "time"
				if imp.Name != nil {
					name = imp.Name.Name
				}
				if path == "time" && alias.Name == name {
					if t.Sel.Name == "Duration" {
						g.durationJSON = true
					}
					return ast.NewIdent("time." + t.Sel.Name), nil
				}
			}
		}
		for _, imp := range m.imports {
			if imp.Name != nil && imp.Name.Name != alias.Name {
				continue
			}
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return nil, err
			}
			pkg, err := g.loadPackage(path)
			if err != nil {
				return nil, err
			}
			if imp.Name == nil && pkg.name != alias.Name {
				continue
			}
			if !ast.IsExported(t.Sel.Name) {
				return nil, fmt.Errorf("unexported imported type %s", t.Sel.Name)
			}
			return ast.NewIdent(path + "." + t.Sel.Name), nil
		}
		return nil, fmt.Errorf("unknown import %s", alias.Name)
	}
	return t, nil
}

func readModel(ts *ast.TypeSpec, st *ast.StructType) (model, error) {
	if ts.Assign.IsValid() || ts.TypeParams != nil {
		return model{}, fmt.Errorf("%s: aliases and generic structs are not supported", ts.Name.Name)
	}
	var m model
	paths := map[string]bool{}
	for _, f := range st.Fields.List {
		if len(f.Names) != 1 {
			return model{}, fmt.Errorf("%s: use one named field per declaration; embedded fields are not supported", ts.Name.Name)
		}
		name := f.Names[0].Name
		if !ast.IsExported(name) {
			return model{}, fmt.Errorf("%s.%s: unexported fields are not supported", ts.Name.Name, name)
		}
		tag := reflect.StructTag("")
		if f.Tag != nil {
			raw, err := strconv.Unquote(f.Tag.Value)
			if err != nil {
				return model{}, err
			}
			tag = reflect.StructTag(raw)
		}
		vt, found := tag.Lookup("velo")
		if !found && strings.Contains(string(tag), "velo:") {
			return model{}, fmt.Errorf("%s.%s: malformed velo tag", ts.Name.Name, name)
		}
		m.contextFields = append(m.contextFields, field{name: name, typ: f.Type})
		if vt == "-" {
			continue
		}
		jsonParts := strings.Split(tag.Get("json"), ",")
		for _, option := range jsonParts[1:] {
			if option == "inline" || option == "unknown" {
				return model{}, fmt.Errorf("%s.%s: JSON inline/unknown fields are not supported", ts.Name.Name, name)
			}
		}
		jn := jsonParts[0]
		if strings.HasPrefix(jn, "'") {
			return model{}, fmt.Errorf("%s.%s: quoted JSON field names are not supported", ts.Name.Name, name)
		}
		if jn == "" {
			jn = name
		}
		if jn == "-" {
			return model{}, fmt.Errorf("%s.%s: json:- requires velo:-", ts.Name.Name, name)
		}
		if paths[jn] {
			return model{}, fmt.Errorf("%s: duplicate JSON field name %q", ts.Name.Name, jn)
		}
		paths[jn] = true
		m.fields = append(m.fields, field{name: name, jsonName: jn, tag: vt, typ: f.Type, fastJSON: len(jsonParts) == 1})
	}
	return m, nil
}
