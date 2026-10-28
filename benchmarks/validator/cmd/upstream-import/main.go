// Command upstream-import generates typed cases from a passing upstream capture.
package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/happytoolin/velo/benchmarks/validator/internal/upstreampin"
)

type value struct{ kind, expr string }
type record struct {
	Source         string `json:"source"`
	SourcePath     string `json:"source_path,omitempty"`
	SourceTag      string `json:"source_tag,omitempty"`
	Struct         bool   `json:"struct"`
	Context        bool   `json:"context,omitempty"`
	Maps           bool   `json:"maps,omitzero"`
	Times          bool   `json:"times,omitzero"`
	ClockRebased   bool   `json:"clock_rebased,omitzero"`
	RequiredStruct bool   `json:"required_struct"`
	Private        bool   `json:"private,omitzero"`
	// Aliases are the go-playground aliases of the capture.
	Aliases map[string]string `json:"aliases,omitzero"`
	// StructLevel marks a call with a struct-level function. The local root
	// type has its Velo form.
	StructLevel bool `json:"struct_level,omitzero"`
	// Valuer marks a call that registers ValidateValuerType. The local
	// valuer types have a velogen valuer directive.
	Valuer bool `json:"valuer,omitzero"`
	// Funcs marks a call with a custom validator. The models call its Velo
	// form with func, and the harness registers it in go-playground.
	Funcs bool `json:"funcs,omitzero"`
	// NotApplicable tells why an excluded entry has no Velo form.
	NotApplicable string `json:"not_applicable,omitempty"`
	modelExpr     string
	ID            string `json:"id"`
	Function      string `json:"function"`
	Line          int    `json:"line"`
	Rule          string `json:"rule"`
	Tag           string `json:"tag"`
	VeloTag       string `json:"velo_tag"`
	Kind          string `json:"kind"`
	Value         string `json:"value"`
	Expected      bool   `json:"expected"`
	Imported      bool   `json:"imported"`
	Contract      string `json:"contract,omitempty"`
	Rejected      bool   `json:"rejected,omitzero"`
	VeloError     string `json:"velo_error,omitempty"`
	Reason        string `json:"reason"`
	other         value
	definitions   string
	needsTime     bool
	cross         bool
	model         string
}
type inventory struct {
	Version       string   `json:"version"`
	Rules         []string `json:"rules"`
	TestFunctions []string `json:"test_functions"`
	Records       []record `json:"records"`
}
type importer struct {
	fset        *token.FileSet
	data        inventory
	models      map[string]string
	types       map[string]string
	definitions []string
	needsTime   bool
	// methods holds the methods that upstream tests declare on a captured
	// type, such as the type that validateFn calls. imports holds the
	// packages that those methods use.
	methods map[string]upstreamMethods
	imports map[string]bool
	// valuers are the local valuer types of the imported captures.
	valuers map[string]bool
}

// upstreamMethods is the source of the methods of one upstream test type.
// methodReceiver stands for the name of the local type.
type upstreamMethods struct {
	source  string
	imports []string
	// variant tells apart local types for one upstream type with other
	// methods, such as another struct-level function.
	variant string
}

const methodReceiver = "VeloMethodReceiver"

func main() {
	source := flag.String("source", "../testdata/upstream", "pinned source directory")
	output := flag.String("output", ".", "output package directory")
	check := flag.Bool("check", false, "check imported files without writing")
	flag.Parse()
	if err := run(*source, *output, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run imports the capture in source and writes the generated files to
// output. With check, it returns an error for a stale file instead.
func run(source, output string, check bool) error {
	pin, _, module, err := upstreampin.Load(source)
	if err != nil {
		return err
	}
	i := &importer{fset: token.NewFileSet(), data: inventory{Version: pin.Version}, models: map[string]string{}}
	if i.data.Rules, err = bakedInRules(i.fset, module); err != nil {
		return err
	}
	tests, err := parser.ParseFile(i.fset, filepath.Join(module, "validator_test.go"), nil, 0)
	if err != nil {
		return err
	}
	if i.methods, err = testMethods(i.fset, tests); err != nil {
		return err
	}
	err = i.captured(source)
	if err != nil {
		return err
	}
	i.data.TestFunctions = testFunctions(tests)
	header := ""
	if i.needsTime {
		header = "import \"time\"\n"
	}
	models := i.modelsSource(header)
	cases := casesSource(i.data.Records, header)
	rejections := rejectionsSource(i.data.Records)
	encoded, err := json.Marshal(i.data, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	for _, file := range []struct {
		name string
		data []byte
	}{{"models.go", []byte(models)}, {"cases.go", []byte(cases)}, {"rejections.go", []byte(rejections)}, {"inventory.json", encoded}} {
		if err := writeOutput(output, file.name, file.data, check); err != nil {
			return err
		}
	}
	return nil
}

// bakedInRules returns the rule names of go-playground, from the keys of
// its baked-in validators and aliases, with the tag keywords. The names are
// sorted and distinct.
func bakedInRules(fset *token.FileSet, module string) ([]string, error) {
	baked, err := parser.ParseFile(fset, filepath.Join(module, "baked_in.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	var rules []string
	ast.Inspect(baked, func(n ast.Node) bool {
		lit, ok := bakedInMap(n)
		if !ok {
			return true
		}
		rules = appendStringKeys(rules, lit)
		return false
	})
	rules = append(rules, "-", "dive", "keys", "endkeys", "omitempty", "omitzero", "omitnil", "structonly", "nostructlevel")
	slices.Sort(rules)
	return slices.Compact(rules), nil
}

// bakedInMap returns the map literal of n when n declares bakedInValidators
// or bakedInAliases.
func bakedInMap(n ast.Node) (*ast.CompositeLit, bool) {
	v, ok := n.(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || !slices.Contains([]string{"bakedInValidators", "bakedInAliases"}, v.Names[0].Name) {
		return nil, false
	}
	if len(v.Values) != 1 {
		return nil, false
	}
	lit, ok := v.Values[0].(*ast.CompositeLit)
	return lit, ok
}

// appendStringKeys appends the string keys of the map literal lit to keys.
// It stops at the first key that does not unquote.
func appendStringKeys(keys []string, lit *ast.CompositeLit) []string {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.BasicLit)
		if !ok {
			continue
		}
		s, err := strconv.Unquote(key.Value)
		if err != nil {
			return keys
		}
		keys = append(keys, s)
	}
	return keys
}

// testFunctions returns the names of the test functions in file.
func testFunctions(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Body == nil {
			continue
		}
		names = append(names, fn.Name.Name)
	}
	return names
}

// modelsSource returns the source of models.go. header holds the time
// import when a model needs it.
func (i *importer) modelsSource(header string) string {
	var modelHeader strings.Builder
	modelHeader.WriteString(header)
	for _, path := range slices.Sorted(maps.Keys(i.imports)) {
		fmt.Fprintf(&modelHeader, "import %q\n", path)
	}
	return "// Code generated by upstream-import; DO NOT EDIT.\n// Input cases retain the upstream MIT license in ../testdata/upstream/LICENSE.\n\npackage upstream\n\n" + modelHeader.String() + valuerDirectives(i.valuers) + strings.Join(i.definitions, "\n") + funcsSource(i.types)
}

// casesSource returns the source of cases.go, with one case for each
// imported record. header holds the time import when a case needs it.
func casesSource(records []record, header string) string {
	var cases strings.Builder
	cases.WriteString("// Code generated by upstream-import; DO NOT EDIT.\n// Derived from go-playground/validator tests; see ../testdata/upstream/LICENSE.\n\npackage upstream\n" + header + "import \"github.com/happytoolin/velo\"\n\nvar Cases = []Case{\n")
	for _, r := range records {
		if r.Imported {
			writeCase(&cases, r)
		}
	}
	cases.WriteString("}\n")
	return cases.String()
}

// writeCase writes the Case literal of an imported record.
func writeCase(cases *strings.Builder, r record) {
	model := fmt.Sprintf("&%s{Value: %s}", r.model, r.Value)
	other := "nil"
	if r.cross {
		model = fmt.Sprintf("&%s{Value: %s, Other: %s}", r.model, r.Value, r.other.expr)
		other = "(" + r.other.kind + ")(" + r.other.expr + ")"
	}
	constructor := "nil"
	if r.Kind == "string" && !r.cross && !r.Context {
		constructor = fmt.Sprintf("func(value string) velo.Validator { return &%s{Value:value} }", r.model)
	}
	boxed := "(" + r.Kind + ")(" + r.Value + ")"
	if r.Struct || r.Context {
		model = r.modelExpr
		boxed = model
	}
	fmt.Fprintf(cases, "{ID:%q, Function:%q, Line:%d, Rule:%q, Tag:%q, VeloTag:%q, Kind:%q, Expected:%t, Value:%s, Other:%s, Cross:%t, Model:%s, NewString:%s, Struct:%t, Context:%t, Maps:%t, Times:%t, ClockRebased:%t, Source:%q, SourcePath:%q, SourceTag:%q, RequiredStruct:%t, Private:%t, StructLevel:%t, Valuer:%t, Funcs:%t, Contract:%q},\n", r.ID, r.Function, r.Line, r.Rule, r.Tag, r.VeloTag, r.Kind, r.Expected, boxed, other, r.cross, model, constructor, r.Struct, r.Context, r.Maps, r.Times, r.ClockRebased, r.Source, r.SourcePath, r.SourceTag, r.RequiredStruct, r.Private, r.StructLevel, r.Valuer, r.Funcs, r.Contract)
}

// rejectionsSource returns the source of rejections.go, with one rejection
// for each rejected record.
func rejectionsSource(records []record) string {
	var rejections strings.Builder
	rejections.WriteString("// Code generated by upstream-import; DO NOT EDIT.\n// Derived from go-playground/validator tests; see ../testdata/upstream/LICENSE.\n\npackage upstream\n\nvar Rejections = []Rejection{\n")
	for _, r := range records {
		if r.Rejected {
			fmt.Fprintf(&rejections, "{ID:%q, Function:%q, Line:%d, Rule:%q, Tag:%q, Expected:%t, Model:%q, Definitions:%q, Time:%t, Error:%q, Reason:%q},\n", r.ID, r.Function, r.Line, r.Rule, r.Tag, r.Expected, r.model, r.definitions, r.needsTime, r.VeloError, r.Reason)
		}
	}
	rejections.WriteString("}\n")
	return rejections.String()
}

// writeOutput writes the generated file name to the directory output,
// after it formats Go source. It does not write a file that has not
// changed. With check, it returns an error for a changed file instead.
func writeOutput(output, name string, data []byte, check bool) error {
	if strings.HasSuffix(name, ".go") {
		formatted, err := format.Source(data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		data = formatted
	}
	path := filepath.Join(output, name)
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if bytes.Equal(old, data) {
		return nil
	}
	if check {
		return fmt.Errorf("stale upstream import: %s", path)
	}
	return os.WriteFile(path, data, 0o644)
}

// translate converts a go-playground tag to Velo syntax. With cross, a
// sibling rule without an argument compares with the Other field of the
// model.
func translate(tag string, cross bool) (string, error) {
	if tag == "" {
		return "", errors.New("tag is not a constant")
	}
	var translated []string
	for rule := range strings.SplitSeq(tag, ",") {
		// VarWithValue compares a field rule without an argument with the
		// other value, which the model keeps in its Other field.
		name, _, has := strings.Cut(rule, "=")
		if cross && slices.Contains([]string{"eqfield", "nefield", "gtfield", "gtefield", "ltfield", "ltefield", "eqcsfield", "necsfield", "gtcsfield", "gtecsfield", "ltcsfield", "ltecsfield", "fieldcontains", "fieldexcludes"}, name) {
			if has {
				return "", errors.New("cross-struct or dynamic sibling rule is not supported")
			}
			translated = append(translated, rule+"=Other")
			continue
		}
		if !strings.Contains(rule, "|") {
			text, err := translateRule(rule)
			if err != nil {
				return "", err
			}
			translated = append(translated, text)
			continue
		}
		if err := checkAlternatives(rule); err != nil {
			return "", err
		}
		translated = append(translated, rule)
	}
	return strings.Join(translated, ","), nil
}

// checkAlternatives returns an error when Velo cannot keep the text of each
// alternative of the OR group rule. go-playground reports a failed OR group
// with its text, so Velo must keep each alternative unchanged. An enum
// alternative would read the next alternatives as its values.
func checkAlternatives(rule string) error {
	for alternative := range strings.SplitSeq(rule, "|") {
		name, _, _ := strings.Cut(alternative, "=")
		if slices.Contains([]string{"oneof", "noneof", "oneofci", "noneofci"}, name) {
			return errors.New("an enum OR alternative cannot be encoded")
		}
		text, err := translateRule(alternative)
		if err != nil {
			return err
		}
		if text != alternative {
			return errors.New("the generated tag would change the text of an OR alternative")
		}
	}
	return nil
}

// translateRule converts one go-playground rule without "|" to Velo syntax.
func translateRule(rule string) (string, error) {
	name, param, has := strings.Cut(rule, "=")
	switch name {
	case "datetime":
		// Velo reads a datetime rule without a layout as RFC 3339.
		if !has {
			return "", errors.New("datetime needs a layout")
		}
	case "oneof", "noneof", "oneofci", "noneofci":
		alternatives, err := oneof(param)
		if err != nil {
			return "", err
		}
		param = strings.Join(alternatives, "|")
	}
	if !has {
		return name, nil
	}
	// Velo decodes the 0x2C and 0x7C escapes in the same way.
	return name + "=" + param, nil
}

// oneofParam splits alternatives as go-playground does: a quoted token or a
// run of non-space text, with every quote removed. go-playground decodes the
// comma and pipe escapes first. Decoding adds no space, so the alternatives
// keep the escapes, and Velo decodes each alternative.
var oneofParam = regexp.MustCompile(`'[^']*'|\S+`)

func oneof(param string) ([]string, error) {
	var values []string
	for _, v := range oneofParam.FindAllString(param, -1) {
		v = strings.ReplaceAll(v, "'", "")
		if v == "" {
			return nil, errors.New("oneof alternative cannot be encoded by Velo")
		}
		values = append(values, v)
	}
	if len(values) == 0 {
		return nil, errors.New("oneof has no alternatives")
	}
	return values, nil
}
