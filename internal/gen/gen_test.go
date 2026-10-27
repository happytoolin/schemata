package gen

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	src := []byte("package sample\ntype Item struct { Name string `json:\"a~/b\" velo:\"required,min=1,max=32\"` }\ntype Input struct { Items []*Item `json:\"items\" velo:\"required,dive,required\"`; Empty []string `velo:\"dive\"` }")
	a, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	b, err := generate(src, []string{"Input"}, "velo")
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("generation is not deterministic", err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", a, 0); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"IsValid() bool", "Validate() error", "ValidateAll() []velo.Issue", "var dst []velo.Issue", "DecodeJSON(body []byte) error", "/a~0~1b", "strconv.Itoa", "!= nil"} {
		if !strings.Contains(string(a), s) {
			t.Errorf("missing %s", s)
		}
	}
}

func TestGeneratePointerIndexPairs(t *testing.T) {
	src := []byte("package sample\n" +
		"type Item struct { Name string `json:\"n~/+\" velo:\"required\"` }\n" +
		"type Nested struct { Items []Item `json:\"items\" velo:\"dive\"` }\n" +
		"type Input struct { Pair [][]*Item `json:\"p~/+\" velo:\"dive,dive,required\"`; " +
		"Interleaved []Nested `json:\"interleaved\" velo:\"dive\"`; " +
		"Keys map[string][][]Item `json:\"keys\" velo:\"dive,dive,dive\"`; " +
		"Deep [][][]string `json:\"deep\" velo:\"dive,dive,dive,required\"` }")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", code, 0); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`velo.PointerIndexPair("/p~0~1+/", "",`,
		`velo.PointerIndexPair("/p~0~1+/", "/n~0~1+",`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Fatalf("missing %s", expected)
		}
	}
	for _, prefix := range []string{"/interleaved", "/keys", "/deep"} {
		if strings.Contains(string(code), `velo.PointerIndexPair("`+prefix) {
			t.Fatalf("path %s needs ordinary concatenation", prefix)
		}
	}
}

func TestCheckASCIIOnlyLength(t *testing.T) {
	src := []byte("package sample; type Input struct { ASCII string `velo:\"max=4,slug\"`; Unicode string `velo:\"max=4,alphaunicode\"` }")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(code), "func (v *Input) IsValid() bool {")
	if !ok {
		t.Fatal("missing Check")
	}
	check, _, ok := strings.Cut(after, "func (v *Input) Validate() error {")
	if !ok || !strings.Contains(check, "len(v.ASCII)") || !strings.Contains(check, "velo.RuneLength(v.Unicode)") || strings.Contains(check, "velo.RuneLength(v.ASCII)") {
		t.Fatal("incorrect length checks", check)
	}
}
func TestRejectUnsupported(t *testing.T) {
	cases := []string{
		`type Input struct { N int64 ` + "`" + `velo:"min=9007199254740993,max=9007199254740992"` + "`" + ` }`,
		`type Input struct { Name string ` + "`" + `velo:"min=3` + "`" + ` }`,
		`type Input struct { Name string ` + "`" + `json:",inline"` + "`" + ` }`,
		"type Input struct { Name string `velo:\"unknown\"` }",
		"type Input struct { Name string `velo:\"email=yes\"` }",
		"type Input struct { Name string `velo:\"min=10,max=2\"` }",
		"type Input struct { Name string `velo:\"min=-1\"` }",
		"type Input struct { Name string `velo:\"min=NaN\"` }",
		"type Input struct { Name string `velo:\"min=2,min=3\"` }",
		"type Input struct { Name string `velo:\"dive,email\"` }",
		"type Input struct { Age int `velo:\"email\"` }",
		"type Input struct { Name string `velo:\"eqfield=Missing\"` }",
		"type Input struct { N float64 `velo:\"unique\"` }",
		"type Input struct { N [][]float64 `velo:\"unique\"` }",
		"type Input struct { N map[float64]int }",
		"type Input struct { N **int }",
		"type Input struct { N string `json:\"-\"` }",
		"type Input struct { A string `json:\"x\"`; B string `json:\"x\"` }",
		"type Input struct { A, B string }",
		"type Input struct { Name string };func (*Input) IsValid() bool {return true}",
		"type Input struct { Name string };func (*Input) ValidateAll() []velo.Issue {return nil}",
		"type Input struct { Name string };func (*Input) DecodeJSON([]byte) error {return nil}",
		"type Input[T any] struct { Name string }",
	}
	requireRejected(t, cases...)
	for _, names := range [][]string{{""}, {"Missing"}, {"Input", "Input"}} {
		if _, err := generate([]byte("package sample;type Input struct{}"), names, "velo"); err == nil {
			t.Fatal("accepted invalid selected types")
		}
	}
	if _, err := generate([]byte("package sample;type Input struct{ Data map[string]int `velo:\"-\"` }"), []string{"Input"}, "velo"); err != nil {
		t.Fatal("explicit skip failed", err)
	}
}

func TestGeneratedDecodeSelection(t *testing.T) {
	src := []byte("package sample; type Input struct { Name string `json:\"name\" velo:\"required\"`; Age int `json:\"age\"` }")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(code), "func veloJSONDecodeInput(") || !strings.Contains(string(code), "veloJSON.Unmarshal(body, v") {
		t.Fatal("missing fast and strict fallback decoders")
	}
	withOption := []byte("package sample; type Input struct { Age int `json:\"age,string\" velo:\"min=0\"` }")
	code, err = generate(withOption, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "func veloJSONDecodeInput(") || !strings.Contains(string(code), "veloJSON.Unmarshal(body, v") {
		t.Fatal("JSON tag option must use the standard decoder")
	}
	// encoding/json/v2 calls these methods, and an embedded field can
	// promote them.
	for _, src := range []string{
		"func (*Input) UnmarshalJSON([]byte) error { return nil }",
		"func (*Input) UnmarshalJSONFrom(*jsontext.Decoder) error { return nil }",
		"func (Input) UnmarshalText([]byte) error { return nil }",
	} {
		methods := []byte("package sample; type Input struct { Name string `json:\"name\" velo:\"required\"` }; " + src)
		code, err = generate(methods, []string{"Input"}, "velo")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(code), "func veloJSONDecodeInput(") {
			t.Fatalf("%s: a JSON method must use the standard decoder", src)
		}
	}
	embedded := []byte("package sample; type Base struct{}; func (*Base) UnmarshalJSON([]byte) error { return nil }; type Input struct { Base `velo:\"-\"`; Name string `json:\"name\" velo:\"required\"` }")
	code, err = generate(embedded, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(code), "func veloJSONDecodeInput(") {
		t.Fatal("an embedded field must use the standard decoder")
	}
}

func TestGenerateFiles(t *testing.T) {
	sources := map[string][]byte{
		"signup.go":  []byte("package sample; type Signup struct { Name string `velo:\"required\"`; Address Address }"),
		"address.go": []byte("package sample; type Address struct { City string `json:\"city\" velo:\"required\"` }"),
		"service.go": []byte("package sample; type service struct { private map[string]any }; type Box[T any] struct { value T }"),
	}
	code, err := generateFiles(sources, nil, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"func (v *Address) IsValid()", "func (v *Signup) IsValid()", "v.Address.City", `"/Address"`, `"/city"`} {
		if !strings.Contains(string(code), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(string(code), "*service") || strings.Contains(string(code), "*Box") {
		t.Fatal("selected an unrelated struct")
	}
	if strings.Index(string(code), "*Address") > strings.Index(string(code), "*Signup") {
		t.Fatal("automatic selection is not sorted by type name")
	}
	for range 5 {
		again, err := generateFiles(sources, nil, "velo")
		if err != nil || !bytes.Equal(code, again) {
			t.Fatal("non-deterministic discovery", err)
		}
	}
	selected, err := generateFiles(sources, []string{"Signup"}, "velo")
	if err != nil || strings.Contains(string(selected), "func (v *Address)") || !strings.Contains(string(selected), "v.Address.City") {
		t.Fatal("explicit selection did not retain cross-file nested validation", err)
	}
}

func TestDiscoveryErrors(t *testing.T) {
	root := "package sample; type Input struct { Child Child `velo:\"\"` }"
	for _, tc := range []struct{ name, root, other, want string }{
		{"method conflict", root, "package sample; type Child struct {}; func (*Input) Validate() error { return nil }", "already exists"},
		{"unexported sibling", "package sample; type Input struct { N int `velo:\"eqfield=hidden\"`; hidden int }", "package sample", "unexported"},
		{"nested unknown rule", root, "package sample; type Child struct { N int `velo:\"unknown\"` }", "unknown rule"},
		{"package mismatch", root, "package other; type Child struct {}", "does not match"},
		{"duplicate", root, "package sample; type Input struct {}", "duplicate type"},
		{"tagged generic", "package sample; type Input[T any] struct { N int `velo:\"min=1\"` }", "package sample", "generic"},
		{"malformed tag", "package sample; type Input struct { N int `velo:\"min=1` }", "package sample", "malformed velo tag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := generateFiles(map[string][]byte{"a.go": []byte(tc.root), "b.go": []byte(tc.other)}, nil, "velo")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	code, err := generate([]byte("package sample; type service struct { private map[string]any }"), nil, "velo")
	if err != nil || code != nil {
		t.Fatalf("untagged package should produce no code: %s, %v", code, err)
	}
}

func TestRejectExtraRuleMisuse(t *testing.T) {
	for _, field := range []string{
		`N int ` + "`velo:\"alpha\"`",
		`N string ` + "`velo:\"alpha=yes\"`",
		`N string ` + "`velo:\"contains\"`",
		`N string ` + "`velo:\"contains=\"`",
		`N int ` + "`velo:\"startswith=x\"`",
		`N bool ` + "`velo:\"len=1\"`",
		`N string ` + "`velo:\"len=-1\"`",
		`N []int ` + "`velo:\"gt=-1\"`",
		`N string ` + "`velo:\"lt=1.5\"`",
		`N int ` + "`velo:\"gte=1.5\"`",
		`N float64 ` + "`velo:\"eq=NaN\"`",
		`N float64 ` + "`velo:\"ne=Inf\"`",
		`N bool ` + "`velo:\"eq=yes\"`",
		`N []int ` + "`velo:\"ne=-1\"`",
		`N int ` + "`velo:\"eq=9223372036854775808\"`",
		`N int ` + "`velo:\"nefield=Missing\"`",
		`N string; Other string ` + "`velo:\"ltfield=N\"`",
		`N int; Other int64 ` + "`velo:\"ltefield=N\"`",
	} {
		t.Run(field, func(t *testing.T) {
			_, err := generate([]byte("package sample; type Input struct {"+field+"}"), nil, "velo")
			if err == nil {
				t.Fatal("unsupported rule accepted")
			}
		})
	}
}

func TestScalarPointerRules(t *testing.T) {
	for _, field := range []string{
		`N *int ` + "`velo:\"min=10,max=2\"`",
		`N *int ` + "`velo:\"email\"`",
		`N *bool ` + "`velo:\"min=1\"`",
		`N **string ` + "`velo:\"required\"`",
		`N *string ` + "`velo:\"required=yes\"`",
		`N *int; Other *int64 ` + "`velo:\"eqfield=N\"`",
	} {
		if _, err := generate([]byte("package sample; type Input struct {"+field+"}"), []string{"Input"}, "velo"); err == nil {
			t.Fatal("accepted unsupported pointer rule", field)
		}
	}
}

func generate(src []byte, names []string, runtimeImport string) ([]byte, error) {
	return generateFiles(map[string][]byte{"models.go": src}, names, runtimeImport)
}
func generateFiles(sources map[string][]byte, names []string, runtimeImport string) ([]byte, error) {
	return Generate(Config{Sources: sources, Types: names, Runtime: runtimeImport})
}

func TestFieldTypes(t *testing.T) {
	requireRejected(t,
		"type Input struct { N uint8 `velo:\"min=-1\"` }",
		"type Input struct { N uint64 `velo:\"min=18446744073709551615,max=1\"` }",
		"type Input struct { N uint16 `velo:\"required_if=M -1\"`; M uint }",
		"type Input struct { N float32 `velo:\"max=1e39\"` }",
		"type Input struct { A uint8; B uint16 `velo:\"gtfield=A\"` }",
		"type Input struct { A int8; B int16 `velo:\"eqfield=A\"` }",
		"type Input struct { A float32; B float64 `velo:\"eqfield=A\"` }",
		"type Fn func(); type Input struct { F Fn }",
		"type A B; type B A; type Input struct { N A }",
		"type Pair[T any] []T; type Input struct { N Pair }",
		"type Ptr *int; type Input struct { N Ptr }",
		"type Input struct { N complex128 }",
	)

	for _, src := range []string{
		"type Input struct { B byte `velo:\"max=200\"`; R rune `velo:\"min=-1\"`; P uintptr `velo:\"max=1\"` }",
		"type Name = string; type Input struct { N Name `velo:\"min=1\"` }",
		"type Admin = User; type User struct { Name string `velo:\"min=1\"` }; type Input struct { A Admin }",
		"type Role string; type Input struct { R Role; S string `velo:\"eqfield=R\"`; L uint8; U uint8 `velo:\"gtfield=L\"` }",
		"type Flag bool; type Other bool; type Input struct { A Flag; B Other; C int `velo:\"required_with_all=A B\"` }",
		"type Grid [3]Level; type Level uint8; type Input struct { N Grid `velo:\"required,dive,max=9\"` }",
		"type Key string; type Input struct { K map[Key]int `velo:\"dive,keys,min=1,endkeys\"`; U map[uint8]int `velo:\"dive,keys,max=9,endkeys\"`; L map[uint64][]int `velo:\"dive\"` }",
	} {
		code, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo")
		if err != nil {
			t.Errorf("rejected supported field type: %s: %v", src, err)
		} else if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", code, 0); err != nil {
			t.Error(err)
		}
	}

	src := []byte("package sample\nimport \"example.com/shared\"\n" +
		"type Admin User; type User struct { Name string `velo:\"min=1\"` }\n" +
		"type Input struct { Role shared.Role `velo:\"oneof=admin\"`; Level shared.Level `velo:\"max=300\"`; Admin Admin; Tags shared.Tags `velo:\"dive,min=2\"` }")
	shared := map[string][]byte{"shared.go": []byte("package shared\ntype Role Name; type Name string; type Level uint8; type Tags []Name")}
	code, err := Generate(Config{Sources: map[string][]byte{"models.go": src}, Types: []string{"Input"}, Runtime: "velo", Loader: func(path string) (map[string][]byte, error) {
		if path != "example.com/shared" {
			t.Fatalf("unexpected import %s", path)
		}
		return shared, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{`string(v.Role) != "admin"`, "uint64(v.Level) > 300", "velo.RuneLength(v.Admin.Name)", "velo.RuneLength(string(v.Tags[veloIndex"} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestNegate(t *testing.T) {
	for _, test := range []struct{ expr, want string }{
		{"true", "false"},
		{"false", "true"},
		{"v.N > 1", "!(v.N > 1)"},
		{"len(v.S) > 0", "len(v.S) == 0"},
		{"len(v.S) >= 2", "len(v.S) < 2"},
		{"veloLength0 <= 64", "veloLength0 > 64"},
		{"int64(v.N) < 3", "int64(v.N) >= 3"},
		{"float64(v.N) < 3", "!(float64(v.N) < 3)"},
		{"!strings.Contains(v.S, \"x\")", "strings.Contains(v.S, \"x\")"},
		{"!(v.N > 1)", "v.N > 1"},
		{"(!(v.A != nil))", "v.A != nil"},
		{"!(a || b)", "(a || b)"},
		{"!(a || b) && c == 1", "(a || b || c != 1)"},
		{" !ok ", "ok"},
		{"!!a", "!a"},
		{"a == b", "a != b"},
		{"(a != nil)", "a == nil"},
		{"velo.F(x)", "!velo.F(x)"},
		{"ok", "!ok"},
		// De Morgan's laws apply when they add no negation.
		{"!a || b", "(a && !b)"},
		{"!(x == 1) || (y != nil)", "(x == 1 && y == nil)"},
		{"a == 1 || b == 2 || c == 3", "(a != 1 && b != 2 && c != 3)"},
		{"(a == 1 && b == 2) || c == 3", "((a != 1 || b != 2) && c != 3)"},
		{"a == 1 && (b == 2 || c == 3)", "(a != 1 || b != 2 && c != 3)"},
		{"a || b", "!(a || b)"},
		{"a == 1 || v.N > 1", "!(a == 1 || v.N > 1)"},
	} {
		if got := negate(test.expr); got != test.want {
			t.Errorf("negate(%q) = %q, want %q", test.expr, got, test.want)
		}
	}
	if got, want := negateComparisons("v.N >= 1 && v.N <= 9", true), "(v.N < 1 || v.N > 9)"; got != want {
		t.Errorf("negateComparisons = %q, want %q", got, want)
	}
}

func TestZeroLengthBounds(t *testing.T) {
	src := []byte("package sample\ntype Input struct {\n" +
		"Never []int `velo:\"lt=0\"`\n" +
		"Always []int `velo:\"min=0,gte=0\"`\n" +
		"Short []int `velo:\"lte=0\"`\n" +
		"}")
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if strings.Contains(text, "len(v.Never)") || strings.Contains(text, "len(v.Always)") {
		t.Error("generated a length comparison with zero that cannot change")
	}
	if !strings.Contains(text, "len(v.Short) > 0") || !strings.Contains(text, `Rule: "lt"`) {
		t.Errorf("missing a zero length rule:\n%s", text)
	}
}

// TestStringLengthGuard checks that a length of -1, which velo.RuneLength
// returns for invalid UTF-8, fails each length rule.
func TestStringLengthGuard(t *testing.T) {
	src := []byte("package sample\ntype Input struct {\n" +
		"Name string `velo:\"min=1,max=3,len=2,gt=0,lt=9\"`\n" +
		"}")
	requireGenerated(t, src,
		"if veloLength0 < 1 {", "if veloLength0 < 0 || veloLength0 > 3 {", "if veloLength0 != 2 {",
		"if veloLength0 <= 0 {", "if veloLength0 < 0 || veloLength0 >= 9 {",
	)
}

// requireGenerated generates the model Input of the package source src and
// checks that the generated code contains each fragment.
func requireGenerated(t *testing.T, src []byte, fragments ...string) string {
	t.Helper()
	code, err := generate(src, []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Errorf("missing %s", fragment)
		}
	}
	return text
}

// requireRejected checks that generation of Input fails for each source. A
// source holds the declarations after the package clause. It must parse and
// declare Input, so that a typo cannot pass as a rejected model.
func requireRejected(t *testing.T, sources ...string) {
	t.Helper()
	for _, src := range sources {
		file, err := parser.ParseFile(token.NewFileSet(), "models.go", "package sample\n"+src, 0)
		if err != nil || !declaresType(file, "Input") {
			t.Errorf("invalid test source %s: %v", src, err)
			continue
		}
		if _, err := generate([]byte("package sample\n"+src), []string{"Input"}, "velo"); err == nil {
			t.Errorf("accepted %s", src)
		}
	}
}

func declaresType(file *ast.File, name string) bool {
	for _, decl := range file.Decls {
		if decl, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range decl.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok && spec.Name.Name == name {
					return true
				}
			}
		}
	}
	return false
}
