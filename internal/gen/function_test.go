package gen

import (
	"strings"
	"testing"
)

func TestFunctions(t *testing.T) {
	src := []byte("package sample\n" +
		"import \"time\"\n" +
		"type Handle string\n" +
		"func valid(h Handle) bool { return h != \"\" }\n" +
		"func short(s string) bool { return len(s) < 5 }\n" +
		"func isNil(p *string) bool { return p == nil }\n" +
		"func few(v []Handle) bool { return len(v) < 3 }\n" +
		"func small(b byte) bool { return b < 9 }\n" +
		"func early(t time.Time) bool { return t.Year() < 2000 }\n" +
		"type Basket struct { Root string; Squash string `velo:\"required\"` }\n" +
		"func veggy(b Basket) bool { return b.Root == \"potato\" }\n" +
		"type Input struct {\n" +
		"H Handle `velo:\"func=valid\"`\n" +
		"S *string `velo:\"func=short\"`\n" +
		"P *string `velo:\"func=isNil\"`\n" +
		"L []Handle `velo:\"func=few,dive,func=valid\"`\n" +
		"B byte `velo:\"func=small\"`\n" +
		"T time.Time `velo:\"func=early\"`\n" +
		"Two string `velo:\"func=short,func=valid2\"`\n" +
		"Basket Basket `velo:\"func=veggy\"`\n" +
		"Ptr *Basket `velo:\"func=veggy\"`\n" +
		"M map[string]int `velo:\"dive,keys,func=short,endkeys,func=odd\"`\n" +
		"Or string `velo:\"func=short|len=9\"`\n" +
		"}\n" +
		"func valid2(s string) bool { return s != \"\" }\n" +
		"func odd(n int) bool { return n%2 == 1 }\n")
	text := requireGenerated(t, src,
		"if !valid(v.H) {",
		// A function of the value type gets a nil pointer. A function of
		// the pointed-to type is not called for a nil pointer, which fails
		// the first rule.
		"if v.S == nil {\n\t\treturn false\n\t}\n\tif v.S != nil {\n\t\tif !(v.S == nil || short(*v.S)) {",
		"if !isNil(v.P) {",
		"if !few(v.L) {", "if !valid(v.L[veloIndex",
		"if !small(v.B) {",
		"if !early(v.T) {",
		"if !short(v.Two) {", "if !valid2(v.Two) {",
		// Map keys and values, and an OR alternative.
		"if !short(veloKey", "if !odd(veloValue",
		"if !((short(v.Or)) || (",
		`Rule: "func=short|len=9"`,
		// A failed function skips the fields of a struct, and the
		// function runs once.
		"veloFunc1 := veggy(v.Basket)\n\tif !veloFunc1 {\n\t\treturn false\n\t}\n\tif veloFunc1 {\n\t\tif len(v.Basket.Squash) == 0 {",
		"if v.Ptr == nil {\n\t\treturn false\n\t}\n\tif v.Ptr != nil {\n\t\tveloFunc2 := v.Ptr == nil || veggy(*v.Ptr)\n\t\tif !veloFunc2 {\n\t\t\treturn false\n\t\t}\n\t\tif veloFunc2 {\n\t\t\tif v.Ptr != nil {",
	)
	// An issue reports the function name.
	if !strings.Contains(text, `Rule: "veggy"`) || strings.Contains(text, `Rule: "func"`) {
		t.Error("an issue must report the function name")
	}
}

func TestFunctionTypeRules(t *testing.T) {
	src := []byte("package sample\n" +
		"type Handle string\n" +
		"func (Handle) VeloTag() string { return \"min=3,func=known\" }\n" +
		"func known(h Handle) bool { return h != \"root\" }\n" +
		"type Input struct { H Handle }\n")
	requireGenerated(t, src, "if !known(v.H) {")
}

func TestFunctionErrors(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"name", "type Input struct { A string `velo:\"func=a.b\"` }", "func needs the name of a function"},
		{"missing", "type Input struct { A string `velo:\"func=nope\"` }", "func=nope needs function nope of the package with the signature func(string) bool"},
		{"method", "type T string; func (T) ok(s string) bool { return true }; type Input struct { A string `velo:\"func=ok\"` }", "needs function ok"},
		{"generic", "func ok[T any](v T) bool { return true }; type Input struct { A string `velo:\"func=ok\"` }", "needs function ok"},
		{"parameter", "func ok(v int) bool { return true }; type Input struct { A string `velo:\"func=ok\"` }", "func=ok needs the signature func(string) bool"},
		{"named", "type H string; func ok(v string) bool { return true }; type Input struct { A H `velo:\"func=ok\"` }", "func=ok needs the signature func(H) bool"},
		{"pointer", "func ok(v int) bool { return true }; type Input struct { A *string `velo:\"func=ok\"` }", "func(*string) bool or func(string) bool"},
		{"parameters", "func ok(a, b string) bool { return true }; type Input struct { A string `velo:\"func=ok\"` }", "needs the signature"},
		{"result", "func ok(v string) error { return nil }; type Input struct { A string `velo:\"func=ok\"` }", "needs the signature"},
		{"results", "func ok(v string) (bool, error) { return true, nil }; type Input struct { A string `velo:\"func=ok\"` }", "needs the signature"},
		{"duplicate", "func ok(v string) bool { return true }; type Input struct { A string `velo:\"func=ok,func=ok\"` }", "duplicate rule func=ok"},
		{"any", "func ok(v any) bool { return true }; type Input struct { A any `velo:\"func=ok\"` }", "any supports only presence rules"},
	} {
		_, err := generateSource([]byte("package sample\n"+tc.src), []string{"Input"})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestFunctionImported(t *testing.T) {
	loader := func(string) (map[string][]byte, error) {
		return map[string][]byte{"shared.go": []byte("package shared\n" +
			"type Code string\n" +
			"func (Code) VeloTag() string { return \"func=known\" }\n" +
			"func known(c Code) bool { return true }\n" +
			"type Inner struct { A string `velo:\"func=known2\"` }\n" +
			"func known2(s string) bool { return true }\n")}, nil
	}
	for _, tc := range []struct{ field, want string }{
		{"C shared.Code", "Code.VeloTag: generated code cannot call a function of an imported package"},
		{"I shared.Inner", "func=known2: generated code cannot call a function of an imported package"},
		{"C shared.Code `velo:\"-\"`; D string `velo:\"func=local\"`", "func=local needs function local"},
	} {
		src := "package sample\nimport \"example.com/shared\"\ntype Input struct { " + tc.field + " }\n"
		_, err := Generate(Config{Sources: map[string][]byte{"models.go": []byte(src)}, Types: []string{"Input"}, Runtime: "velo", Loader: loader})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.field, err, tc.want)
		}
	}
}
