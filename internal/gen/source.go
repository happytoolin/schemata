package gen

import (
	"errors"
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
	named   map[string]namedType
	methods map[string]method
	// funcs are the functions of the package that have no type parameters.
	funcs  map[string]method
	tagged []string
}

// method is the signature of a declared method or function. imports are the
// imports of its file.
type method struct {
	params, results []ast.Expr
	imports         []*ast.ImportSpec
}

// namedType is a non-struct type declaration, such as type Role string.
type namedType struct {
	typ     ast.Expr
	scope   string
	imports []*ast.ImportSpec
	generic bool
	// rules are the rules of the VeloTag method of the type.
	rules []rule
}

func readPackage(sources map[string][]byte) (*sourcePackage, error) {
	models := map[string]model{}
	named := map[string]namedType{}
	methods := map[string]method{}
	funcs := map[string]method{}
	declared := map[string]bool{}
	valuers := map[string]bool{}
	tagDecls := map[string]*ast.FuncDecl{}
	consts := map[string]string{}
	var tagged []string
	packageName := ""
	fset := token.NewFileSet()
	for _, filename := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filename, sources[filename], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if err := readStringConstants(file, consts); err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		if err := readValuers(file, valuers); err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		if packageName != "" && packageName != file.Name.Name {
			return nil, fmt.Errorf("%s: package %s does not match %s", filename, file.Name.Name, packageName)
		}
		packageName = file.Name.Name
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil && f.Type.TypeParams == nil {
				funcs[f.Name.Name] = signature(f, file)
			}
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv != nil && len(f.Recv.List) == 1 {
				e := f.Recv.List[0].Type
				if p, ok := e.(*ast.StarExpr); ok {
					e = p.X
				}
				if n, ok := e.(*ast.Ident); ok {
					methods[n.Name+"."+f.Name.Name] = signature(f, file)
					if f.Name.Name == typeTagMethod {
						tagDecls[n.Name] = f
					}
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
					named[name] = namedType{typ: ts.Type, imports: file.Imports, generic: ts.TypeParams != nil}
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
	if err := readTypeTags(tagDecls, consts, named); err != nil {
		return nil, err
	}
	if err := checkValuers(valuers, declared, methods); err != nil {
		return nil, err
	}
	for name := range valuers {
		if named[name].rules != nil {
			return nil, fmt.Errorf("valuer %s cannot have a %s method; Velo checks the result of its Value method", name, typeTagMethod)
		}
	}
	for name, m := range models {
		m.valuers = valuers
		models[name] = m
		// Struct-level rules also select a model without tagged fields.
		if _, ok := methods[name+"."+structMethod]; ok && !slices.Contains(tagged, name) {
			tagged = append(tagged, name)
		}
	}
	return &sourcePackage{packageName, models, named, methods, funcs, tagged}, nil
}

// signature returns the parameter and result types of f.
func signature(f *ast.FuncDecl, file *ast.File) method {
	m := method{imports: file.Imports}
	for _, p := range f.Type.Params.List {
		for range max(1, len(p.Names)) {
			m.params = append(m.params, p.Type)
		}
	}
	if f.Type.Results != nil {
		for _, r := range f.Type.Results.List {
			for range max(1, len(r.Names)) {
				m.results = append(m.results, r.Type)
			}
		}
	}
	return m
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
	for name, m := range pkg.methods {
		g.methods[path+"."+name] = m
	}
	for name, m := range pkg.models {
		m.scope = path + "."
		g.models[m.scope+name] = m
	}
	for name, n := range pkg.named {
		n.scope = path + "."
		g.named[n.scope+name] = n
	}
	return pkg, nil
}

func scalarKind(k string) bool {
	return k == "string" || integerKind(k) || k == "float64" || k == "bool" || k == "time.Time"
}

// convertedTypes maps sized basic types to the type that checks compare.
// The conversion keeps bounds outside the field range valid Go.
var convertedTypes = map[string]string{
	"int8": "int64", "int16": "int64", "int32": "int64",
	"uint": "uint64", "uint8": "uint64", "uint16": "uint64", "uint32": "uint64", "uintptr": "uint64",
	"float32": "float64",
}

var basicAliases = map[string]string{"byte": "uint8", "rune": "int32"}

// converted returns expr as the compared type of a named or sized scalar.
func (g *generator) converted(t ast.Expr, expr string) string {
	if id, ok := t.(*ast.Ident); ok && g.conversions[id] != "" {
		return id.Name + "(" + expr + ")"
	}
	return expr
}

// basicType returns the Go basic type behind a named or sized scalar.
func (g *generator) basicType(t ast.Expr) string {
	if id, ok := t.(*ast.Ident); ok && g.conversions[id] != "" {
		return g.conversions[id]
	}
	return kind(t)
}

func (g *generator) convert(compared, basic string) *ast.Ident {
	id := ast.NewIdent(compared)
	g.conversions[id] = basic
	return id
}

// resolve replaces a named type with its underlying type. Generated code
// converts named scalars, so it never names the type.
func (g *generator) resolve(name string) (ast.Expr, error) {
	n := g.named[name]
	if n.generic || slices.Contains(g.resolving, name) {
		return nil, fmt.Errorf("named type %s is not supported", name)
	}
	g.resolving = append(g.resolving, name)
	t, err := g.qualify(n.typ, model{scope: n.scope, imports: n.imports})
	g.resolving = g.resolving[:len(g.resolving)-1]
	if err != nil {
		return nil, err
	}
	// typeNames keeps the name for method lookups, such as validateFn.
	switch u := t.(type) {
	case *ast.Ident:
		if g.conversions[u] != "" {
			g.namedScalars[u] = true
			g.typeNames[u] = name
			return u, nil
		}
		// go-playground parses duration bounds only for time.Duration itself.
		if u.Name == "time.Duration" {
			id := g.convert("int64", "int64")
			g.typeNames[id] = name
			return id, nil
		}
		// Generated code converts a named time to time.Time, so it can call
		// the methods of time.Time.
		if scalarKind(u.Name) {
			id := g.convert(u.Name, u.Name)
			g.namedScalars[id] = true
			g.typeNames[id] = name
			return id, nil
		}
		if _, ok := g.models[u.Name]; ok {
			g.typeNames[u] = name
			return u, nil
		}
	case *ast.ArrayType, *ast.MapType:
		g.typeNames[u] = name
		return u, nil
	}
	return nil, fmt.Errorf("named type %s has an unsupported underlying type", name)
}

// qualify keeps names from different packages distinct. Generated expressions
// only access fields, so the generated file needs no model package imports.
func (g *generator) qualify(t ast.Expr, m model) (ast.Expr, error) {
	if id, ok := g.valuerType(t, m); ok {
		return id, nil
	}
	switch t := t.(type) {
	case *ast.Ident:
		if scalarKind(t.Name) || t.Name == "any" {
			return t, nil
		}
		if _, ok := g.named[m.scope+t.Name]; ok {
			return g.resolve(m.scope + t.Name)
		}
		basic := t.Name
		if alias, ok := basicAliases[basic]; ok {
			basic = alias
		}
		if compared, ok := convertedTypes[basic]; ok {
			return g.convert(compared, basic), nil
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
			return nil, errors.New("unsupported qualified type")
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
			if _, ok := g.named[path+"."+t.Sel.Name]; ok {
				return g.resolve(path + "." + t.Sel.Name)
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
		embedded := len(f.Names) == 0
		var name string
		switch {
		case embedded:
			var err error
			if name, err = embeddedName(f.Type); err != nil {
				return model{}, fmt.Errorf("%s: %w", ts.Name.Name, err)
			}
		case len(f.Names) == 1:
			name = f.Names[0].Name
		default:
			return model{}, fmt.Errorf("%s: use one named field per declaration", ts.Name.Name)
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
		m.contextFields = append(m.contextFields, field{name: name, typ: f.Type, embedded: embedded})
		if vt == "-" {
			continue
		}
		if !embedded && !ast.IsExported(name) {
			// JSON ignores an unexported field, but it counts for the presence
			// of its struct. A velo tag selects it for checks, as go-playground's
			// WithPrivateFieldValidation does. Its path uses the Go name.
			if !found {
				continue
			}
			if paths[name] {
				return model{}, fmt.Errorf("%s: duplicate field path %q", ts.Name.Name, name)
			}
			paths[name] = true
			m.fields = append(m.fields, field{name: name, jsonName: name, tag: vt, typ: f.Type, unexported: true})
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
		if embedded && jn == "" {
			// JSON promotes the members, so the field has no path of its own.
			if vt != "" {
				return model{}, fmt.Errorf("%s.%s: rules on an embedded field need a JSON name", ts.Name.Name, name)
			}
			m.fields = append(m.fields, field{name: name, typ: f.Type, embedded: true, inline: true})
			continue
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
		m.fields = append(m.fields, field{name: name, jsonName: jn, tag: vt, typ: f.Type, fastJSON: len(jsonParts) == 1, embedded: embedded})
	}
	return m, nil
}

// embeddedName returns the Go field name of an embedded type. Generated code
// is in the model package, so it can select an unexported embedded struct.
// JSON cannot allocate a pointer to one.
func embeddedName(t ast.Expr) (string, error) {
	pointer := false
	if p, ok := t.(*ast.StarExpr); ok {
		t, pointer = p.X, true
	}
	var name string
	switch t := t.(type) {
	case *ast.Ident:
		name = t.Name
	case *ast.SelectorExpr:
		name = t.Sel.Name
	default:
		// Go allows only a type name or a generic instance here.
		return "", errors.New("embedded generic types are not supported")
	}
	if pointer && !ast.IsExported(name) {
		return "", fmt.Errorf("embedded pointer to unexported type %s is not supported", name)
	}
	return name, nil
}
