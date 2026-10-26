package gen

import (
	"strings"
	"testing"
)

const valuerSource = "package sample\nimport (\n\"database/sql\"\n\"database/sql/driver\"\n)\n" +
	"//velo:valuer NullName\n//velo:valuer sql.NullString\n" +
	"type NullName struct { Name string }\n" +
	"func (n NullName) Value() (driver.Value, error) { return n.Name, nil }\n"

func TestValuers(t *testing.T) {
	src := valuerSource + "type Input struct {\n" +
		"A NullName `velo:\"required\"`\n" +
		"B NullName `velo:\"omitempty,isdefault\"`\n" +
		"C sql.NullString `velo:\"required\"`\n" +
		"D []NullName `velo:\"dive,required\"`\n" +
		"E string `velo:\"required_with=A\"`\n" +
		"F NullName\n" +
		"G NullName `velo:\"required_without=E\"`\n" +
		"H *NullName `velo:\"omitempty\"`\n" +
		"I *sql.NullString\n" +
		"}"
	// The directive names sql.NullString, so the generator needs no source
	// of database/sql.
	code, err := generate([]byte(src), []string{"Input"}, "velo")
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, expected := range []string{
		// A nil result fails the first rule and skips the others.
		"veloValuer1, veloValuerErr1 := v.A.Value()\n\t\tif veloValuerErr1 != nil || veloValuer1 == nil {\n\t\t\treturn false\n\t\t}\n" +
			"\t\tif !velo.ValuerPresent(veloValuer1, veloValuerErr1) {",
		// ValidateAll continues after the failure, so it skips the other
		// rules.
		"dst = append(dst, velo.Issue{Path: \"/A\", Rule: \"required\"})\n\t\t}\n" +
			"\t\tif veloValuerErr1 == nil && veloValuer1 != nil {\n\t\t\tif !velo.ValuerPresent(veloValuer1, veloValuerErr1) {",
		// omitempty and isdefault pass a nil result.
		"veloValuer2, veloValuerErr2 := v.B.Value()\n\t\tif velo.ValuerPresent(veloValuer2, veloValuerErr2) {\n\t\t\tif velo.ValuerPresent(veloValuer2, veloValuerErr2) {",
		`veloValuer3, veloValuerErr3 := v.C.Value()`,
		`:= v.D[veloIndex`,
		`if velo.ValuerPresent(v.A.Value()) && v.E == "" {`,
		// A conditional rule fails on a nil result whatever its condition is.
		"if veloValuerErr6 != nil || veloValuer6 == nil {\n\t\t\treturn false\n\t\t}\n\t\tif !(v.E != \"\" || (velo.ValuerPresent(v.G.Value()))) {",
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	for _, field := range []string{"v.F.", "v.H.", "v.H ", "v.I.", "v.I "} {
		if strings.Contains(text, field) {
			t.Errorf("%s is checked without rules", field)
		}
	}
}

func TestValuerErrors(t *testing.T) {
	for _, tc := range []struct{ name, directives, decls, field, want string }{
		{"unknown type", "//velo:valuer Missing\n", "", "N string", "unknown type"},
		{"no method", "//velo:valuer Name\n", "type Name struct { S string }\n", "N Name `velo:\"required\"`", "needs the method Value"},
		{"other result", "//velo:valuer Name\n", "type Name struct { S string }\nfunc (n Name) Value() (any, error) { return nil, nil }\n", "N Name", "needs the method Value"},
		{"malformed", "//velo:valuerName\n", "", "N string", "malformed"},
		{"duplicate", "//velo:valuer sql.NullString\n//velo:valuer sql.NullString\n", "", "N string", "duplicate"},
		{"unknown import", "//velo:valuer other.Type\n", "", "N string", "unknown import"},
		{"value rule", "//velo:valuer sql.NullString\n", "", "N sql.NullString `velo:\"min=1\"`", "cannot check a valuer"},
		{"pointer", "//velo:valuer sql.NullString\n", "", "N *sql.NullString `velo:\"required\"`", "pointer to valuer database/sql.NullString supports no rules"},
		{"compared", "//velo:valuer sql.NullString\n", "", "N sql.NullString; M string `velo:\"required_if=N x\"`", "cannot compare a valuer"},
		{"path", "//velo:valuer Name\n", "type Name struct { S string }\nfunc (n Name) Value() (driver.Value, error) { return n.S, nil }\n", "N Name; M string `velo:\"required_with=N.S\"`", "cannot pass through a valuer"},
		{"pointer reference", "//velo:valuer sql.NullString\n", "", "N *sql.NullString; M string `velo:\"required_with=N\"`", "pointer to valuer"},
		{"own rules", "//velo:valuer Name\n", "type Name struct { S string `velo:\"required\"` }\nfunc (n Name) Value() (driver.Value, error) { return n.S, nil }\n", "N Name", "rules of its own"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "package sample\nimport (\n\"database/sql\"\n\"database/sql/driver\"\n)\nvar _ driver.Value\nvar _ sql.NullString\n" + tc.directives + tc.decls + "type Input struct { " + tc.field + " }"
			_, err := generate([]byte(src), []string{"Input"}, "velo")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}
