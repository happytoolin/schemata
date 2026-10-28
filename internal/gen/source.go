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

// packageReader collects the declarations of the files of one package.
type packageReader struct {
	pkg sourcePackage
	// declared holds the names of the declared types.
	declared map[string]bool
	// valuers holds the types that the valuer directives name.
	valuers map[string]bool
	// tagDecls holds the VeloTag method of each type that has one.
	tagDecls map[string]*ast.FuncDecl
	// consts holds the string constants of the package.
	consts map[string]string
}

func readPackage(sources map[string][]byte) (*sourcePackage, error) {
	r := packageReader{
		pkg:      sourcePackage{models: map[string]model{}, named: map[string]namedType{}, methods: map[string]method{}, funcs: map[string]method{}},
		declared: map[string]bool{},
		valuers:  map[string]bool{},
		tagDecls: map[string]*ast.FuncDecl{},
		consts:   map[string]string{},
	}
	fset := token.NewFileSet()
	for _, filename := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, filename, sources[filename], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if err := r.readFile(filename, file); err != nil {
			return nil, err
		}
	}
	return r.finish()
}

// readFile reads the declarations of one file of the package.
func (r *packageReader) readFile(filename string, file *ast.File) error {
	if err := readStringConstants(file, r.consts); err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	if err := readValuers(file, r.valuers); err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	if r.pkg.name != "" && r.pkg.name != file.Name.Name {
		return fmt.Errorf("%s: package %s does not match %s", filename, file.Name.Name, r.pkg.name)
	}
	r.pkg.name = file.Name.Name
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			r.readFunc(d, file)
		case *ast.GenDecl:
			if err := r.readTypes(d, file); err != nil {
				return err
			}
		}
	}
	return nil
}

// readFunc records the signature of a function without type parameters, or
// of a method.
func (r *packageReader) readFunc(f *ast.FuncDecl, file *ast.File) {
	if f.Recv == nil {
		if f.Type.TypeParams == nil {
			r.pkg.funcs[f.Name.Name] = signature(f, file)
		}
		return
	}
	if len(f.Recv.List) != 1 {
		return
	}
	e := f.Recv.List[0].Type
	if p, ok := e.(*ast.StarExpr); ok {
		e = p.X
	}
	n, ok := e.(*ast.Ident)
	if !ok {
		return
	}
	r.pkg.methods[n.Name+"."+f.Name.Name] = signature(f, file)
	if f.Name.Name == typeTagMethod {
		r.tagDecls[n.Name] = f
	}
}

// readTypes records the type declarations of d. A struct becomes a model,
// and another type becomes a named type.
func (r *packageReader) readTypes(d *ast.GenDecl, file *ast.File) error {
	if d.Tok != token.TYPE {
		return nil
	}
	for _, spec := range d.Specs {
		ts := spec.(*ast.TypeSpec)
		name := ts.Name.Name
		if r.declared[name] {
			return fmt.Errorf("duplicate type %s", name)
		}
		r.declared[name] = true
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			r.pkg.named[name] = namedType{typ: ts.Type, imports: file.Imports, generic: ts.TypeParams != nil}
			continue
		}
		tagged, err := hasVeloTag(st)
		if err != nil {
			return err
		}
		if tagged {
			r.pkg.tagged = append(r.pkg.tagged, name)
		}
		m, err := readModel(ts, st)
		m.err = err
		m.imports = file.Imports
		r.pkg.models[name] = m
	}
	return nil
}

// hasVeloTag reports whether a field of st has a velo tag.
func hasVeloTag(st *ast.StructType) (bool, error) {
	for _, f := range st.Fields.List {
		if f.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(f.Tag.Value)
		if err != nil {
			return false, err
		}
		if _, found := reflect.StructTag(raw).Lookup("velo"); found || strings.Contains(raw, "velo:") {
			return true, nil
		}
	}
	return false, nil
}

// finish reads the rules of the VeloTag methods and checks the valuers,
// after every file is read.
func (r *packageReader) finish() (*sourcePackage, error) {
	if err := readTypeTags(r.tagDecls, r.consts, r.pkg.named); err != nil {
		return nil, err
	}
	if err := checkValuers(r.valuers, r.declared, r.pkg.methods); err != nil {
		return nil, err
	}
	for name := range r.valuers {
		if r.pkg.named[name].rules != nil {
			return nil, fmt.Errorf("valuer %s cannot have a %s method; Velo checks the result of its Value method", name, typeTagMethod)
		}
	}
	for name, m := range r.pkg.models {
		m.valuers = r.valuers
		r.pkg.models[name] = m
		// Struct-level rules also select a model without tagged fields.
		if _, ok := r.pkg.methods[name+"."+structMethod]; ok && !slices.Contains(r.pkg.tagged, name) {
			r.pkg.tagged = append(r.pkg.tagged, name)
		}
	}
	return &r.pkg, nil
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
		return g.qualifyIdent(t, m)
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
		return g.qualifySelector(t, m)
	}
	return t, nil
}

// qualifyIdent qualifies a type name of the package of m. It resolves a named
// type, and it converts a sized basic type to the type that checks compare.
func (g *generator) qualifyIdent(t *ast.Ident, m model) (ast.Expr, error) {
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
}

// qualifySelector qualifies a type of an imported package: time.Duration,
// time.Time, or a type of a package that the loader reads.
func (g *generator) qualifySelector(t *ast.SelectorExpr, m model) (ast.Expr, error) {
	alias, ok := t.X.(*ast.Ident)
	if !ok {
		return nil, errors.New("unsupported qualified type")
	}
	timeType, err := isTimeType(t, alias.Name, m.imports)
	if err != nil {
		return nil, err
	}
	if timeType {
		if t.Sel.Name == "Duration" {
			g.durationJSON = true
		}
		return ast.NewIdent("time." + t.Sel.Name), nil
	}
	return g.importedType(t, alias.Name, m.imports)
}

// isTimeType reports whether t is time.Duration or time.Time, where alias is
// the name of the package in the imports of the file.
func isTimeType(t *ast.SelectorExpr, alias string, imports []*ast.ImportSpec) (bool, error) {
	if t.Sel.Name != "Duration" && t.Sel.Name != "Time" {
		return false, nil
	}
	for _, imp := range imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return false, err
		}
		name := "time"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if path == "time" && alias == name {
			return true, nil
		}
	}
	return false, nil
}

// importedType qualifies the type t of the imported package with the name
// alias. The loader reads the package.
func (g *generator) importedType(t *ast.SelectorExpr, alias string, imports []*ast.ImportSpec) (ast.Expr, error) {
	for _, imp := range imports {
		if imp.Name != nil && imp.Name.Name != alias {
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
		if imp.Name == nil && pkg.name != alias {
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
	return nil, fmt.Errorf("unknown import %s", alias)
}

func readModel(ts *ast.TypeSpec, st *ast.StructType) (model, error) {
	if ts.Assign.IsValid() || ts.TypeParams != nil {
		return model{}, fmt.Errorf("%s: aliases and generic structs are not supported", ts.Name.Name)
	}
	r := modelReader{name: ts.Name.Name, paths: map[string]bool{}}
	for _, f := range st.Fields.List {
		if err := r.readField(f); err != nil {
			return model{}, err
		}
	}
	return r.model, nil
}

// modelReader reads the fields of the struct declaration name into a model.
type modelReader struct {
	name  string
	model model
	// paths holds the field paths of the model, which must be distinct.
	paths map[string]bool
}

// readField adds one field declaration to the model.
func (r *modelReader) readField(f *ast.Field) error {
	name, embedded, err := fieldName(f)
	if err != nil {
		return fmt.Errorf("%s: %w", r.name, err)
	}
	tag, err := fieldTag(f)
	if err != nil {
		return err
	}
	vt, found := tag.Lookup("velo")
	if !found && strings.Contains(string(tag), "velo:") {
		return fmt.Errorf("%s.%s: malformed velo tag", r.name, name)
	}
	r.model.contextFields = append(r.model.contextFields, field{name: name, typ: f.Type, embedded: embedded})
	switch {
	case vt == "-":
		return nil
	case !embedded && !ast.IsExported(name):
		// JSON ignores an unexported field, but it counts for the presence
		// of its struct. A velo tag selects it for checks, as go-playground's
		// WithPrivateFieldValidation does. Its path uses the Go name.
		if !found {
			return nil
		}
		if r.paths[name] {
			return fmt.Errorf("%s: duplicate field path %q", r.name, name)
		}
		r.paths[name] = true
		r.model.fields = append(r.model.fields, field{name: name, jsonName: name, tag: vt, typ: f.Type, unexported: true})
		return nil
	}
	return r.readJSONField(field{name: name, tag: vt, typ: f.Type, embedded: embedded}, tag)
}

// readJSONField adds a field that JSON decodes. f holds the Go name, the
// velo tag, the type, and whether the field is embedded.
func (r *modelReader) readJSONField(f field, tag reflect.StructTag) error {
	jn, plain, err := jsonName(tag)
	if err != nil {
		return fmt.Errorf("%s.%s: %w", r.name, f.name, err)
	}
	if f.embedded && jn == "" {
		// JSON promotes the members, so the field has no path of its own.
		if f.tag != "" {
			return fmt.Errorf("%s.%s: rules on an embedded field need a JSON name", r.name, f.name)
		}
		f.inline = true
		r.model.fields = append(r.model.fields, f)
		return nil
	}
	if jn == "" {
		jn = f.name
	}
	if jn == "-" {
		return fmt.Errorf("%s.%s: json:- requires velo:-", r.name, f.name)
	}
	if r.paths[jn] {
		return fmt.Errorf("%s: duplicate JSON field name %q", r.name, jn)
	}
	r.paths[jn] = true
	f.jsonName, f.fastJSON = jn, plain
	r.model.fields = append(r.model.fields, f)
	return nil
}

// fieldName returns the Go name of a field declaration, and whether the field
// is embedded.
func fieldName(f *ast.Field) (name string, embedded bool, err error) {
	switch len(f.Names) {
	case 0:
		name, err = embeddedName(f.Type)
		return name, true, err
	case 1:
		return f.Names[0].Name, false, nil
	}
	return "", false, errors.New("use one named field per declaration")
}

// fieldTag returns the struct tag of a field declaration.
func fieldTag(f *ast.Field) (reflect.StructTag, error) {
	if f.Tag == nil {
		return "", nil
	}
	raw, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		return "", err
	}
	return reflect.StructTag(raw), nil
}

// jsonName returns the name in the json tag of a field. plain reports whether
// the tag has no options. jsonName rejects the options and names that Velo
// does not support.
func jsonName(tag reflect.StructTag) (name string, plain bool, err error) {
	parts := strings.Split(tag.Get("json"), ",")
	for _, option := range parts[1:] {
		if option == "inline" || option == "unknown" {
			return "", false, errors.New("JSON inline/unknown fields are not supported")
		}
	}
	if strings.HasPrefix(parts[0], "'") {
		return "", false, errors.New("quoted JSON field names are not supported")
	}
	return parts[0], len(parts) == 1, nil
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
