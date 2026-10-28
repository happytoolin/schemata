package compare

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// bcp47Seeds cover the edges of the two BCP 47 rules.
var bcp47Seeds = []string{
	"en", "EN", "en-US", "en_us", "en-us-", "-en", "en--us", "e1", "eng", "deu", "und", "zz", "abcd", "abcdefghi",
	"zh-yue", "zh-yue-hk", "ar-aao", "arb-aao", "en-aao", "sgn-ase", "sgn-ase-asf-bfi-bzs", "zh-cmn-hans-cn",
	"en-Latn", "en-latn-latn", "en-a123", "en-Latn-US", "en-USA", "en-latn-usa", "en-419", "en-840", "en-001", "en-000",
	"en-a1", "en-1a2", "sl-rozaj-biske-1994", "de-1901-1901", "de-1996-1901", "en-abcde", "en-1234",
	"en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku",
	"en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-alalc97",
	"en-u-ca-gregory", "en-u-ca-gregory-ca-gregory", "en-u-ca-gregory-ca-buddhist", "en-u-ca-gregory-CA_GREGORY",
	"en-u-cu-usd-ca-gregory", "en-u-attr-ca", "en-u-bcd-abc-ca", "en-u", "en-u-x-a", "en-u-ca-gregory-nu-latn-ca-gregory-nu-arab",
	"en-t-en-us-ab-!!", "en-t-en-us-ab-", "en-t-zz", "en-t-deu", "en-t-de-k0-abc", "en-t-de-840", "en-t-de-usa",
	"en-t-de-latn-usa", "en-t-1a", "en-t-und", "en-t-k0", "en-t-k0-abc-def", "en-t-abcd", "en-t", "en-t-de-abcd",
	"en-t-de-1901-1901", "en-t-de-1996-1901", "en-t-en-latn-us-1901-h0-hybrid",
	"en-t-en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku",
	"en-t-en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku-abc",
	"en-t-en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-aluku-!!",
	"en-t-en-1606nict-1694acad-1901-1959acad-1996-abl1943-akuapem-ao1990-1694acad",
	"en-a-bc", "en-a-bc-a-de", "en-a", "en-a-b", "en-0-ab", "en-u-ca-t-en", "en-x-a", "en-x", "en-x-abcdefghi",
	"x", "x-a", "X-A", "x-abc-def", "x-abcdefgh", "x-abcdefghi", "a-bc", "root", "ROOT", "en-US-POSIX", "en_us_posix",
	"i-klingon", "I-KLINGON", "i-klingon-x", "zh-min-nan", "cel-gaulish", "en-gb-oed", "art-lojba\u016e", "i-ami\x00",
	"\u212ao", "\u212ao-KR", "\u0130", "t\u0130", "en-\u0130", "\xff", "en-\xff", "\u017f",
}

func TestBCP47Seeds(t *testing.T) {
	for _, s := range bcp47Seeds {
		checkBCP47(t, s)
	}
}

func checkBCP47(t *testing.T, s string) {
	t.Helper()
	for _, p := range sharedPredicates {
		if strings.HasPrefix(p.tag, "bcp47") {
			if got, want := p.check(s), playgroundAccepts(s, p.tag); got != want {
				t.Fatalf("%s(%q): velo=%t playground=%t", p.tag, s, got, want)
			}
		}
	}
}

// bcp47Subtags hold known, unknown, and malformed subtags of each kind.
var bcp47Subtags = []string{
	"en", "de", "deu", "und", "zz", "arb", "ar", "sgn", "zh", "yue", "cmn", "ms", "zsm", "sl", "kok", "lv", "ltg",
	"aao", "ase", "abc", "a12", "e1", "123", "abcd", "root", "i", "x", "u", "t", "a", "b", "0", "9", "y", "z",
	"Latn", "Hant", "Zzzz", "Qaaa", "a123", "US", "GB", "UK", "EU", "XK", "AA", "ZZ", "419", "001", "840", "999",
	"USA", "1a2", "a1", "k0", "1606nict", "1694acad", "1901", "1959acad", "1994", "1996", "abl1943", "akuapem",
	"alalc97", "aluku", "ao1990", "rozaj", "biske", "njiva", "osojs", "solba", "fonipa", "fonupa", "pinyin",
	"wadegile", "xsistemo", "valencia", "hepburn", "heploc", "abcde", "1234", "12345678", "ca", "gregory", "buddhist",
	"nu", "co", "phonebk", "attr", "cu", "usd", "ka", "h0", "m0", "d0", "s0", "hybrid", "ungegn", "t0", "i0",
	"", "!", "abcdefghi", "é", "\u212a", "_",
}

// FuzzBCP47 builds tags from bcp47Subtags and compares both rules with
// go-playground. Each byte picks a subtag, its separator, and its case.
func FuzzBCP47(f *testing.F) {
	f.Add([]byte{0, 1, 2})
	f.Add([]byte{0, 32, 60, 102})
	f.Add([]byte{0, 98, 0, 52, 64})
	f.Add([]byte{1, 30, 0, 59, 60, 61, 62, 63, 64, 65, 69, 67})
	f.Fuzz(func(t *testing.T, data []byte) {
		var b strings.Builder
		for i, c := range data {
			sub := bcp47Subtags[int(c)%len(bcp47Subtags)]
			if c/128 == 1 {
				sub = strings.ToUpper(sub)
			}
			if i > 0 {
				if data[i-1]%7 == 3 {
					b.WriteByte('_')
				} else {
					b.WriteByte('-')
				}
			}
			b.WriteString(sub)
		}
		checkBCP47(t, b.String())
	})
}

// TestBCP47Subtags compares both rules with go-playground for every
// language, script, region, and variant subtag of x/text and for every
// extended language of the IANA registry copy.
func TestBCP47Subtags(t *testing.T) {
	letters := func(n int) []string {
		codes := []string{""}
		for range n {
			var next []string
			for _, code := range codes {
				for c := 'a'; c <= 'z'; c++ {
					next = append(next, code+string(c))
				}
			}
			codes = next
		}
		return codes
	}
	var tags []string
	for _, code := range slices.Concat(letters(2), letters(3)) {
		tags = append(tags, code, code+"-US", "en-"+code, "en-latn-"+code, "en-t-"+code, "en-t-en-latn-"+code)
	}
	for _, code := range letters(4) {
		if code[0] == 'l' || code[0] == 'h' || code[0] == 'z' || code[0] == 'q' {
			tags = append(tags, "en-"+code, "en-t-en-"+code)
		}
	}
	for n := range 1000 {
		code := fmt.Sprintf("%03d", n)
		tags = append(tags, "en-"+code, "en-t-en-"+code)
	}
	for _, name := range generatedStrings(t, "variantNames") {
		tags = append(tags, "en-"+name, "sl-rozaj-"+name, "en-1901-"+name, "en-t-en-1901-"+name, "en-"+name+"-"+name)
	}
	for prefix, extlangs := range extlangPrefixes(t) {
		for _, ext := range extlangs {
			tags = append(tags, prefix+"-"+ext, "en-"+ext, prefix+"x-"+ext, prefix+"-"+ext+"-"+ext, prefix+"-aao-"+ext+"-"+ext+"-"+ext)
		}
	}
	for _, tag := range tags {
		checkBCP47(t, tag)
	}
}

// extlangPrefixes reads the cases of extlangPrefix in the generated
// tables file: the extended languages of each prefix.
func extlangPrefixes(t *testing.T) map[string][]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", "internal", "bcp47", "tables.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	unquote := func(e ast.Expr) string {
		s, err := strconv.Unquote(e.(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "extlangPrefix" {
			ast.Inspect(fn, func(n ast.Node) bool {
				if c, ok := n.(*ast.CaseClause); ok {
					prefix := unquote(c.Body[0].(*ast.ReturnStmt).Results[0])
					for _, e := range c.List {
						out[prefix] = append(out[prefix], unquote(e))
					}
				}
				return true
			})
		}
	}
	if len(out) == 0 {
		t.Fatal("no extended languages")
	}
	return out
}

// generatedStrings returns the string literals in the declaration of name in
// the generated tables file of the Velo runtime.
func generatedStrings(t *testing.T, name string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", "internal", "bcp47", "tables.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, decl := range file.Decls {
		if !declares(decl, name) {
			continue
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, s)
			}
			return true
		})
	}
	if len(out) == 0 {
		t.Fatalf("no strings in %s", name)
	}
	return out
}

// declares reports whether decl declares the function name, or name as the
// first name of its first value spec.
func declares(decl ast.Decl, name string) bool {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name == name
	case *ast.GenDecl:
		spec, ok := d.Specs[0].(*ast.ValueSpec)
		return ok && spec.Names[0].Name == name
	}
	return false
}
