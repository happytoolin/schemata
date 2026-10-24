package gen

import (
	"strings"
	"testing"
)

func TestAliases(t *testing.T) {
	src := "package sample\n" +
		"//velo:alias iscoloralias hexcolor|rgb|rgba|hsl|hsla|cmyk\n" +
		"//velo:alias req required,dive,iscoloralias\n" +
		"//velo:alias customalpha alpha\n" +
		"//velo:alias hostname hostname_rfc1123\n" +
		"type Input struct {\n" +
		"Color string `velo:\"iscoloralias\"`\n" +
		"Colors []string `velo:\"req\"`\n" +
		"A string `velo:\"numeric|customalpha\"`\n" +
		"B string `velo:\"customalpha|numeric\"`\n" +
		"C string `velo:\"numeric|iscolor\"`\n" +
		"H string `velo:\"hostname\"`\n" +
		"I string `velo:\"hostname|ip\"`\n" +
		"}"
	code, err := generate([]byte(src), []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		// A rule from an alias reports the innermost alias.
		`(velo.HexColor(v.Color)) || (velo.RGB(v.Color))`, `Path: "/Color", Rule: "iscoloralias"}`,
		`Path: "/Colors", Rule: "req"}`, `strconv.Itoa(veloIndex1), Rule: "iscoloralias"}`,
		// An OR group reports its last alias, or else its expanded rules.
		`(velo.Numeric(v.A)) || (velo.Alpha(v.A))`, `Path: "/A", Rule: "customalpha"}`,
		`Path: "/B", Rule: "alpha|numeric"}`, `(velo.Numeric(v.C)) || (velo.HexColor(v.C))`, `Path: "/C", Rule: "iscolor"}`,
		// An alias replaces a rule, but a rule wins in an OR group.
		`velo.HostnameRFC1123(v.H)`, `Path: "/H", Rule: "hostname"}`, `(velo.Hostname(v.I)) || (velo.IP(v.I))`,
	} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}

func TestAliasErrors(t *testing.T) {
	for _, tc := range []struct{ name, directives, tag, want string }{
		{"cycle", "//velo:alias a b\n//velo:alias b a\n", "a", "refers to itself"},
		{"duplicate", "//velo:alias a alpha\n//velo:alias a numeric\n", "a", "duplicate alias"},
		{"no rules", "//velo:alias a\n", "a", "needs a name"},
		{"bad name", "//velo:alias a! alpha\n", "alpha", "needs a name"},
		{"malformed", "//velo:aliasa alpha\n", "alpha", "malformed"},
		{"structural", "//velo:alias required min=1\n", "alpha", "changes how a tag is read"},
		{"argument in OR", "//velo:alias a alpha\n", "numeric|a=1", "takes no argument"},
		{"list in OR", "//velo:alias a alpha,min=1\n", "numeric|a", "one rule or one OR group"},
		{"unused syntax error", "//velo:alias a min=\n", "alpha", "invalid rule"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "package sample\n" + tc.directives + "type Input struct { N string `velo:\"" + tc.tag + "\"` }"
			_, err := generate([]byte(src), []string{"Input"}, "velo")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

// TestAliasPackageScope checks that a model from another package uses the
// aliases of its own package.
func TestAliasPackageScope(t *testing.T) {
	loader := func(path string) (map[string][]byte, error) {
		return map[string][]byte{"a.go": []byte("package shared\n//velo:alias code alpha\ntype Child struct { Code string `velo:\"code\"` }")}, nil
	}
	src := "package sample\nimport \"example.com/shared\"\n//velo:alias code numeric\ntype Input struct { C shared.Child `velo:\"\"`; D string `velo:\"code\"` }"
	code, err := GeneratePackage(map[string][]byte{"models.go": []byte(src)}, []string{"Input"}, "velo", loader)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"velo.Alpha(v.C.Code)", "velo.Numeric(v.D)"} {
		if !strings.Contains(string(code), expected) {
			t.Errorf("missing %s", expected)
		}
	}
}
