// Package gen generates native validation methods from Go model declarations.
package gen

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
)

type field struct {
	name, jsonName, tag string
	typ                 ast.Expr
	fastJSON            bool
	// embedded marks a Go embedded field. inline also marks that JSON
	// promotes its members, because the field has no JSON name. unexported
	// marks a tagged unexported field, which JSON does not decode.
	embedded, inline, unexported bool
}
type model struct {
	fields        []field
	contextFields []field
	err           error
	scope         string
	// valuers are the types that the valuer directives of the model's
	// package name.
	valuers map[string]bool
	imports []*ast.ImportSpec
}

// rule is one tag rule. An OR group keeps its text as its name, because
// go-playground reports that text, and holds the alternatives.
type rule struct {
	name, value  string
	alternatives []rule
	// report is the rule name that an issue reports instead of name: the
	// built-in alias that go-playground reports, or the function of a func
	// rule.
	report string
	// typeTag is the named type whose VeloTag method holds the rule, or
	// empty for a rule of the field tag.
	typeTag string
}

// mode is the result mode of a generated validation method.
type mode int

const (
	modeIsValid     mode = iota // IsValid reports a boolean.
	modeValidate                // Validate reports the first issue.
	modeValidateAll             // ValidateAll reports every issue.
)

// modes are the result modes in the order of the generated methods.
var modes = []mode{modeIsValid, modeValidate, modeValidateAll}

// String returns the name of the method of m.
func (m mode) String() string { return [...]string{"IsValid", "Validate", "ValidateAll"}[m] }

// issueRule is the rule name that an issue reports.
func (r rule) issueRule() string {
	if r.report != "" {
		return r.report
	}
	return r.name
}

type generator struct {
	out          bytes.Buffer
	models       map[string]model
	named        map[string]namedType
	conversions  map[*ast.Ident]string
	namedScalars map[*ast.Ident]bool
	typeNames    map[ast.Expr]string
	methods      map[string]method
	funcs        map[string]method
	selected     map[string]bool
	resolving    []string
	mode         mode
	serial       int
	// fastJSON reports whether a model uses the fast JSON scanner.
	fastJSON      bool
	durationJSON  bool
	loader        SourceLoader
	packages      map[string]*sourcePackage
	helpers       []helper
	runtimeImport string
	// valuers marks the qualified identifiers of valuer types.
	valuers map[*ast.Ident]bool
}

// SourceLoader reads active, non-generated source files for an imported package.
type SourceLoader func(importPath string) (map[string][]byte, error)

// GeneratePackage reads active source files and resolves imported structs through loader.
// A nil names slice selects tagged structs in name order. Imported rules are
// expanded into the selected models. No selected structs returns nil source.
func GeneratePackage(sources map[string][]byte, names []string, runtimeImport string, loader SourceLoader) ([]byte, error) {
	if runtimeImport == "" || strings.ContainsAny(runtimeImport, "\n\r\x00") {
		return nil, errors.New("invalid runtime import")
	}
	pkg, err := readPackage(sources)
	if err != nil {
		return nil, err
	}
	models, methods, tagged, packageName := pkg.models, pkg.methods, pkg.tagged, pkg.name
	if names == nil {
		slices.Sort(tagged)
		names = tagged
	}
	if len(names) == 0 {
		return nil, nil
	}
	g := generator{models: models, named: pkg.named, conversions: map[*ast.Ident]string{}, namedScalars: map[*ast.Ident]bool{},
		typeNames: map[ast.Expr]string{}, methods: maps.Clone(methods), funcs: pkg.funcs, selected: map[string]bool{}, loader: loader, packages: map[string]*sourcePackage{},
		runtimeImport: runtimeImport, valuers: map[*ast.Ident]bool{}}
	for _, name := range names {
		g.selected[name] = true
	}
	selected := map[string]bool{}
	for _, name := range names {
		g.durationJSON = false
		if selected[name] {
			return nil, fmt.Errorf("duplicate selected type %s", name)
		}
		selected[name] = true
		if _, ok := models[name]; !ok {
			return nil, fmt.Errorf("%s: struct not found in input package", name)
		}
		// Go rejects a field and a method with the same name.
		for _, f := range models[name].contextFields {
			if slices.Contains(generatedMethods, f.name) {
				return nil, fmt.Errorf("%s.%s: field has the name of a generated method", name, f.name)
			}
		}
		for _, mode := range modes {
			if _, ok := methods[name+"."+mode.String()]; ok {
				return nil, fmt.Errorf("%s.%s already exists", name, mode)
			}
			g.mode = mode
			switch mode {
			case modeIsValid:
				g.line("// IsValid reports whether every rule passes.")
				g.line("func (v *%s) IsValid() bool {", name)
			case modeValidate:
				g.line("// Validate returns the first failed rule, or nil.")
				g.line("func (v *%s) Validate() error {", name)
			case modeValidateAll:
				g.line("// ValidateAll returns every failed rule in validation order, or nil.")
				g.line("func (v *%s) ValidateAll() []velo.Issue {", name)
			}
			g.fail("v == nil", pointerPath{}, "required")
			body := g.out.Len()
			if mode == modeValidateAll {
				g.line("var dst []velo.Issue")
			}
			if err := g.walkStruct(name, "v", true, pointerPath{}, nil); err != nil {
				return nil, err
			}
			// A recursive model has a helper with the same checks, so the
			// method calls it.
			if h := (helper{mode, name}); slices.Contains(g.helpers, h) {
				g.out.Truncate(body)
				g.returnHelper(h)
				g.line("}")
				continue
			}
			switch mode {
			case modeIsValid:
				g.line("return true")
			case modeValidate:
				g.line("return nil")
			case modeValidateAll:
				g.line("return dst")
			}
			g.line("}")
		}
		if _, ok := methods[name+".DecodeJSON"]; ok {
			return nil, fmt.Errorf("%s.DecodeJSON already exists", name)
		}
		g.emitDecodeJSON(name, models[name])
	}
	// A helper can add helpers for other recursive types.
	for i := 0; i < len(g.helpers); i++ {
		if err := g.emitHelper(g.helpers[i]); err != nil {
			return nil, err
		}
	}
	decls := g.out.Bytes()
	if g.fastJSON {
		decls = append(decls, fastJSONSource...)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "// Code generated by velogen; DO NOT EDIT.\npackage %s\nimport velo %q\n", packageName, runtimeImport)
	used := usedPackages(decls)
	for _, p := range generatedImports {
		switch {
		case !used[p.name]:
		case p.name == path.Base(p.path):
			fmt.Fprintf(&out, "import %q\n", p.path)
		default:
			fmt.Fprintf(&out, "import %s %q\n", p.name, p.path)
		}
	}
	out.Write(decls)
	result, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated code: %w", err)
	}
	return result, nil
}

// generatedImports are the packages that generated code can use besides the
// runtime, in the order of their import declarations.
var generatedImports = []struct{ name, path string }{
	{"strconv", "strconv"},
	{"strings", "strings"},
	{"maps", "maps"},
	{"slices", "slices"},
	{"time", "time"},
	{"veloJSON", "encoding/json/v2"},
	{"veloJSONOptions", "encoding/json"},
	{"utf8", "unicode/utf8"},
}

// usedPackages returns the names of generatedImports that the generated
// declarations refer to. Generated code declares no identifier with one of
// these names, so each selector on such a name refers to the package.
func usedPackages(decls []byte) map[string]bool {
	file, err := parser.ParseFile(token.NewFileSet(), "", append([]byte("package p\n"), decls...), parser.SkipObjectResolution)
	if err != nil {
		// format.Source reports the error.
		return nil
	}
	used := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	return used
}

func (g *generator) line(s string, args ...any) { fmt.Fprintf(&g.out, s+"\n", args...) }
func (g *generator) fail(condition string, path pointerPath, keyword string) {
	expr := ""
	if g.mode != modeIsValid {
		expr = g.pathExpression(path)
	}
	g.line("if %s {", condition)
	switch g.mode {
	case modeIsValid:
		g.line("return false")
	case modeValidate:
		g.line("return velo.Issue{Path:%s, Rule:%q}", expr, keyword)
	case modeValidateAll:
		// A nil root cannot be traversed, so its issue is the only one.
		if condition == "v == nil" {
			g.line("return []velo.Issue{{Path:%s, Rule:%q}}", expr, keyword)
			break
		}
		if path.cache != "" {
			g.line("if %s == \"\" { %s = %s }", path.cache, path.cache, expr)
			expr = path.cache
		}
		g.line("dst = append(dst, velo.Issue{Path:%s, Rule:%q})", expr, keyword)
	}
	g.line("}")
}
