package compare

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/internal/upstreampin"
	"github.com/happytoolin/velo/examples/rules"
)

// literalKeys returns the keys of each composite literal that a package-level
// variable holds, and the values of string-to-string literals.
func literalKeys(t *testing.T, path string) (map[string][]string, map[string]map[string]string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	keys, values := map[string][]string{}, map[string]map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Values) != 1 {
				continue
			}
			name := vs.Names[0].Name
			switch value := vs.Values[0].(type) {
			case *ast.BinaryExpr, *ast.BasicLit:
				// A constant table is a concatenation of string literals.
				var text strings.Builder
				ast.Inspect(value, func(n ast.Node) bool {
					if lit, ok := n.(*ast.BasicLit); ok {
						s, err := strconv.Unquote(lit.Value)
						if err != nil {
							t.Fatal(err)
						}
						text.WriteString(s)
					}
					return true
				})
				keys[name] = strings.Fields(text.String())
			case *ast.CompositeLit:
				values[name] = map[string]string{}
				for _, element := range value.Elts {
					var key, text ast.Expr
					switch e := element.(type) {
					case *ast.KeyValueExpr:
						key, text = e.Key, e.Value
					case *ast.CompositeLit: // {"country", `pattern`}
						key, text = e.Elts[0], e.Elts[1]
					}
					k := key.(*ast.BasicLit).Value
					if s, err := strconv.Unquote(k); err == nil {
						k = s
					} else if n, err := strconv.Atoi(k); err == nil {
						k = fmt.Sprintf("%03d", n)
					}
					keys[name] = append(keys[name], k)
					if lit, ok := text.(*ast.BasicLit); ok {
						values[name][k], _ = strconv.Unquote(lit.Value)
					}
				}
			}
		}
	}
	return keys, values
}

// TestCodeTablesMatchUpstream compares Velo's copied tables with the maps in
// the pinned go-playground source.
func TestCodeTablesMatchUpstream(t *testing.T) {
	_, _, dir, err := upstreampin.Load("testdata/upstream")
	if err != nil {
		t.Fatal(err)
	}
	upstream, upstreamValues := map[string][]string{}, map[string]map[string]string{}
	for _, name := range []string{"country_codes.go", "currency_codes.go", "postcode_regexes.go"} {
		keys, values := literalKeys(t, filepath.Join(dir, name))
		maps.Copy(upstream, keys)
		maps.Copy(upstreamValues, values)
	}
	local, localValues := literalKeys(t, filepath.Join("..", "..", "codes_tables.go"))
	for velo, peer := range map[string]string{
		"countryAlpha2": "iso3166_1_alpha2", "euCountryAlpha2": "iso3166_1_alpha2_eu",
		"countryAlpha3": "iso3166_1_alpha3", "euCountryAlpha3": "iso3166_1_alpha3_eu",
		"countryNumbers": "iso3166_1_alpha_numeric", "euCountryNumbers": "iso3166_1_alpha_numeric_eu",
		"subdivisions": "iso3166_2", "currencies": "iso4217", "currencyNumbers": "iso4217_numeric",
		"postcodePatterns": "postCodePatternDict",
	} {
		got := local[velo]
		if velo == "subdivisions" {
			got = slices.Concat(local["subdivisions4"], local["subdivisions5"], local["subdivisions6"])
		}
		want := slices.Clone(upstream[peer])
		slices.Sort(want)
		if len(want) == 0 || !slices.Equal(slices.Sorted(slices.Values(got)), want) {
			t.Errorf("%s differs from go-playground %s: %d and %d codes", velo, peer, len(got), len(want))
		}
	}
	if !maps.Equal(localValues["postcodePatterns"], upstreamValues["postCodePatternDict"]) {
		t.Error("postcode patterns differ from go-playground")
	}
	for country := range upstreamValues["postCodePatternDict"] {
		for _, s := range postcodeSeeds {
			want := validate.Var(s, "postcode_iso3166_alpha2="+country) == nil
			if got := velo.Postcode(country, s); got != want {
				t.Fatalf("postcode %s %q: velo=%t playground=%t", country, s, got, want)
			}
		}
	}
}

// codeSeeds cover the edges of the ISO code rules.
var codeSeeds = []string{
	"NO", "no", "NOR", "POL", "PL", "XK", "ZZ", "248", "004", "4", "+4", "-4", "1004", "0", "1", "752", "826", " 4", "4 ",
	"9223372036854775807", "9223372036854775808", "1_004", "0x10", "US-CA", "US-XX", "GB-ABE", "AD-02", "us-ca",
	"EUR", "USA", "SLE", "SLL", "XCG", "ZWL",
}

// postcodeSeeds cover the shapes of the postcode patterns.
var postcodeSeeds = []string{
	"", "700000", "ABC", "A1", "EC1A 1BB", "CF10 1B1H", "GIR 0AA", "GIR 0AAx", "xBFPO 12", "BFPO1", "00803", "1234567",
	"12345", "12345-6789", "12345 6789", "1234", "123", "123456", "1234 AB", "1234AB", "123-4567", "K1A 0B1", "K1A0B1",
	"75 001", "AD100", "AZ 1000", "BB12345", "JE2 3AB", "GY1 1AA", "IM1 1AA", "SW1A 1AA", "ASCN 1ZZ", "TKCA 1ZZ", "98600",
	"97600", "H123", "1000-001", "LV-1010", "LT-01100", "12-345", "001 00", "AB12", "6000", "999077", "12345\n",
}

func TestCodeParity(t *testing.T) {
	for _, s := range slices.Concat(codeSeeds, postcodeSeeds) {
		checkPredicates(t, s)
	}
	for n := int64(-2000); n <= 2000; n++ {
		checkCodeIntegers(t, n)
	}
	for _, n := range []int64{math.MaxInt64, math.MinInt64, math.MaxInt64 - 999, -1000 + 4} {
		checkCodeIntegers(t, n)
	}
	for i, model := range []rules.Locations{
		{Country: "NO", Origin: "NO", Currency: "TRY", CurrencyID: 8, Postcode: "0150"},
		{Country: "US", Origin: "+004", Member: 1752, Region: "us-ca", Currency: "ZWL", CurrencyID: 1008, Zip: "12345 6789", Postcode: "12345-"},
		{Country: "LC", Origin: "9223372036854775808", Member: 40, Region: "AD-02", Currency: "XCG", CurrencyID: 0, Zip: "12345", Postcode: "123456"},
		{Country: "GB", Postcode: "GIR 0AAx", Zip: "123456789"},
	} {
		if got, want := model.ValidateAll(), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

// checkCodeIntegers compares the expressions that the generator emits for the
// integer code rules on signed and unsigned integers.
func checkCodeIntegers(t *testing.T, n int64) {
	t.Helper()
	for tag, check := range map[string]func(uint64) bool{
		"iso3166_1_alpha_numeric": velo.CountryNumericUint, "iso3166_1_alpha_numeric_eu": velo.EUCountryNumericUint,
		"country_code": velo.CountryNumericUint, "eu_country_code": velo.EUCountryNumericUint, "iso4217_numeric": velo.CurrencyNumericUint,
	} {
		if got, want := n >= 0 && check(uint64(n)), validate.Var(n, tag) == nil; got != want {
			t.Fatalf("%s int64 %d: velo=%t playground=%t", tag, n, got, want)
		}
		if got, want := check(uint64(n)), validate.Var(uint64(n), tag) == nil; got != want {
			t.Fatalf("%s uint64 %d: velo=%t playground=%t", tag, uint64(n), got, want)
		}
	}
}

func FuzzCodeIntegers(f *testing.F) {
	for _, n := range []int64{0, 4, 248, 1248, -248, 978, math.MaxInt64, math.MinInt64} {
		f.Add(n)
	}
	f.Fuzz(checkCodeIntegers)
}
