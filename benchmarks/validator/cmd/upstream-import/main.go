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
	// aliases are the aliases of the imported captures in Velo syntax.
	aliases map[string]string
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

func run(source, output string, check bool) error {
	pin, _, module, err := upstreampin.Load(source)
	if err != nil {
		return err
	}
	i := &importer{fset: token.NewFileSet(), data: inventory{Version: pin.Version}, models: map[string]string{}}
	baked, err := parser.ParseFile(i.fset, filepath.Join(module, "baked_in.go"), nil, 0)
	if err != nil {
		return err
	}
	ast.Inspect(baked, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || len(v.Names) != 1 || !slices.Contains([]string{"bakedInValidators", "bakedInAliases"}, v.Names[0].Name) {
			return true
		}
		if len(v.Values) != 1 {
			return true
		}
		lit, ok := v.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range lit.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := kv.Key.(*ast.BasicLit); ok {
				s, err := strconv.Unquote(key.Value)
				if err != nil {
					return false
				}
				i.data.Rules = append(i.data.Rules, s)
			}
		}
		return false
	})
	i.data.Rules = append(i.data.Rules, "-", "dive", "keys", "endkeys", "omitempty", "omitzero", "omitnil", "structonly", "nostructlevel")
	slices.Sort(i.data.Rules)
	i.data.Rules = slices.Compact(i.data.Rules)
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
	for _, decl := range tests.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Body == nil {
			continue
		}
		i.data.TestFunctions = append(i.data.TestFunctions, fn.Name.Name)
	}
	header := ""
	if i.needsTime {
		header = "import \"time\"\n"
	}
	modelHeader := header
	for _, path := range slices.Sorted(maps.Keys(i.imports)) {
		modelHeader += fmt.Sprintf("import %q\n", path)
	}
	models := "// Code generated by upstream-import; DO NOT EDIT.\n// Input cases retain the upstream MIT license in ../testdata/upstream/LICENSE.\npackage upstream\n\n" + modelHeader + aliasDirectives(i.aliases) + valuerDirectives(i.valuers) + strings.Join(i.definitions, "\n")
	var cases strings.Builder
	cases.WriteString("// Code generated by upstream-import; DO NOT EDIT.\n// Derived from go-playground/validator tests; see ../testdata/upstream/LICENSE.\npackage upstream\n" + header + "\nvar Cases = []Case{\n")
	for _, r := range i.data.Records {
		if !r.Imported {
			continue
		}
		model := fmt.Sprintf("&%s{Value: %s}", r.model, r.Value)
		other := "nil"
		if r.cross {
			model = fmt.Sprintf("&%s{Value: %s, Other: %s}", r.model, r.Value, r.other.expr)
			other = "(" + r.other.kind + ")(" + r.other.expr + ")"
		}
		constructor := "nil"
		if r.Kind == "string" && !r.cross && !r.Context {
			constructor = fmt.Sprintf("func(value string) Model { return &%s{Value:value} }", r.model)
		}
		boxed := "(" + r.Kind + ")(" + r.Value + ")"
		if r.Struct || r.Context {
			model = r.modelExpr
			boxed = model
		}
		fmt.Fprintf(&cases, "{ID:%q, Function:%q, Line:%d, Rule:%q, Tag:%q, VeloTag:%q, Kind:%q, Expected:%t, Value:%s, Other:%s, Cross:%t, Model:%s, NewString:%s, Struct:%t, Context:%t, Maps:%t, Times:%t, ClockRebased:%t, Source:%q, SourcePath:%q, SourceTag:%q, RequiredStruct:%t, Private:%t, Aliases:%s, StructLevel:%t, Valuer:%t, Contract:%q},\n", r.ID, r.Function, r.Line, r.Rule, r.Tag, r.VeloTag, r.Kind, r.Expected, boxed, other, r.cross, model, constructor, r.Struct, r.Context, r.Maps, r.Times, r.ClockRebased, r.Source, r.SourcePath, r.SourceTag, r.RequiredStruct, r.Private, aliasMap(r.Aliases), r.StructLevel, r.Valuer, r.Contract)
	}
	cases.WriteString("}\n")
	var rejections strings.Builder
	rejections.WriteString("// Code generated by upstream-import; DO NOT EDIT.\n// Derived from go-playground/validator tests; see ../testdata/upstream/LICENSE.\npackage upstream\n\nvar Rejections = []Rejection{\n")
	for _, r := range i.data.Records {
		if r.Rejected {
			fmt.Fprintf(&rejections, "{ID:%q, Function:%q, Line:%d, Rule:%q, Tag:%q, Expected:%t, Model:%q, Definitions:%q, Time:%t, Error:%q, Reason:%q},\n", r.ID, r.Function, r.Line, r.Rule, r.Tag, r.Expected, r.model, r.definitions, r.needsTime, r.VeloError, r.Reason)
		}
	}
	rejections.WriteString("}\n")
	encoded, err := json.Marshal(i.data, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	for _, file := range []struct {
		name string
		data []byte
	}{{"models.go", []byte(models)}, {"cases.go", []byte(cases.String())}, {"rejections.go", []byte(rejections.String())}, {"inventory.json", encoded}} {
		if strings.HasSuffix(file.name, ".go") {
			file.data, err = format.Source(file.data)
			if err != nil {
				return fmt.Errorf("%s: %w", file.name, err)
			}
		}
		path := filepath.Join(output, file.name)
		old, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if bytes.Equal(old, file.data) {
			continue
		}
		if check {
			return fmt.Errorf("stale upstream import: %s", path)
		}
		if err := os.WriteFile(path, file.data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func translate(tag string, cross bool) (string, error) {
	if tag == "" {
		return "", fmt.Errorf("tag is not a constant")
	}
	var translated []string
	for rule := range strings.SplitSeq(tag, ",") {
		// VarWithValue compares a field rule without an argument with the
		// other value, which the model keeps in its Other field.
		name, _, has := strings.Cut(rule, "=")
		if cross && slices.Contains([]string{"eqfield", "nefield", "gtfield", "gtefield", "ltfield", "ltefield", "eqcsfield", "necsfield", "gtcsfield", "gtecsfield", "ltcsfield", "ltecsfield", "fieldcontains", "fieldexcludes"}, name) {
			if has {
				return "", fmt.Errorf("cross-struct or dynamic sibling rule is not supported")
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
		// go-playground reports a failed OR group with its text, so Velo
		// must keep each alternative unchanged. An enum alternative would
		// read the next alternatives as its values.
		for alternative := range strings.SplitSeq(rule, "|") {
			name, _, _ := strings.Cut(alternative, "=")
			if slices.Contains([]string{"oneof", "noneof", "oneofci", "noneofci"}, name) {
				return "", errors.New("an enum OR alternative cannot be encoded")
			}
			if text, err := translateRule(alternative); err != nil {
				return "", err
			} else if text != alternative {
				return "", errors.New("the generated tag would change the text of an OR alternative")
			}
		}
		translated = append(translated, rule)
	}
	return strings.Join(translated, ","), nil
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
			return nil, fmt.Errorf("oneof alternative cannot be encoded by Velo")
		}
		values = append(values, v)
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("oneof has no alternatives")
	}
	return values, nil
}

// aliasMap writes aliases as a Go map literal, or nil.
func aliasMap(aliases map[string]string) string {
	if len(aliases) == 0 {
		return "nil"
	}
	var entries []string
	for _, name := range slices.Sorted(maps.Keys(aliases)) {
		entries = append(entries, strconv.Quote(name)+":"+strconv.Quote(aliases[name]))
	}
	return "map[string]string{" + strings.Join(entries, ",") + "}"
}
