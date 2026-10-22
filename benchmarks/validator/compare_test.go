package compare

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	playground "github.com/go-playground/validator/v10"
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

var validate = func() *playground.Validate {
	v := playground.New(playground.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return name
	})
	return v
}()

// The corpus has plain JSON field names, without dots, brackets, slashes or
// tildes. This adapter is for those fixtures, not a general namespace parser.
var pointerParts = strings.NewReplacer(".", "/", "[", "/", "]", "")

func playgroundIssues(dst []velo.Issue, value any) []velo.Issue {
	err := validate.Struct(value)
	if err == nil {
		return dst
	}
	failures, ok := errors.AsType[playground.ValidationErrors](err)
	if !ok {
		panic(err)
	}
	for _, failure := range failures {
		_, path, _ := strings.Cut(failure.Namespace(), ".")
		dst = append(dst, velo.Issue{Path: "/" + pointerParts.Replace(path), Rule: failure.Tag()})
	}
	return dst
}

type workload struct {
	Name    string           `json:"name"`
	Valid   jsontext.Value   `json:"valid"`
	Invalid []jsontext.Value `json:"invalid"`
}

func corpus(tb testing.TB) []workload {
	tb.Helper()
	data, err := os.ReadFile("../../testdata/validator-requests.json")
	if err != nil {
		tb.Fatal(err)
	}
	var result []workload
	if err := json.Unmarshal(data, &result); err != nil {
		tb.Fatal(err)
	}
	return result
}

type native[T any] interface {
	*T
	Check() bool
	Validate() error
	AppendIssues([]velo.Issue, int) []velo.Issue
	DecodeJSON([]byte) error
}

func compareCorpus[T any, P native[T]](t *testing.T, w workload) {
	for i, body := range append([]jsontext.Value{w.Valid}, w.Invalid...) {
		value := P(new(T))
		if err := json.Unmarshal(body, value, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		decoded := P(new(T))
		if err := decoded.DecodeJSON(body); err != nil || !reflect.DeepEqual(decoded, value) {
			t.Fatalf("%s/%d: generated decode mismatch: %v", w.Name, i, err)
		}
		got := value.AppendIssues(nil, 0)
		want := playgroundIssues(nil, value)
		if !slices.Equal(got, want) {
			t.Fatalf("%s/%d: velo=%v playground=%v", w.Name, i, got, want)
		}
		if value.Check() != (i == 0) || (value.Validate() == nil) != (i == 0) {
			t.Fatal("mode acceptance", i)
		}
		if i > 0 && value.Validate() != got[0] {
			t.Fatal("first error order", i)
		}
	}
}

func TestEquivalentCorpus(t *testing.T) {
	for _, w := range corpus(t) {
		t.Run(w.Name, func(t *testing.T) {
			switch w.Name {
			case "Text":
				compareCorpus[rules.Text, *rules.Text](t, w)
			case "Bounds":
				compareCorpus[rules.Bounds, *rules.Bounds](t, w)
			case "Batch":
				compareCorpus[rules.Batch, *rules.Batch](t, w)
			default:
				t.Fatal(w.Name)
			}
		})
	}
}

// go-playground names an embedded struct without a JSON name in the
// namespace. JSON promotes its members, so Velo paths omit that segment.
var embeddedSegments = strings.NewReplacer("/Entity/", "/", "/Audit/", "/", "/stamps/", "/")

func TestEmbeddedParity(t *testing.T) {
	for i, model := range []rules.Embedded{
		{Entity: rules.Entity{ID: "a1", Version: 1}, Title: "t", Next: 2},
		{Entity: rules.Entity{ID: "a1", Version: 1}, Audit: &rules.Audit{By: "me"}, Title: "t", Next: 2},
		{Audit: &rules.Audit{}, Point: rules.Point{X: -1}, Next: -1},
		{Entity: rules.Entity{ID: "too-long-id", Version: 3}, Next: 3},
		{Entity: rules.Entity{ID: "a1"}, Audit: &rules.Audit{}, Title: "t"},
	} {
		got := model.AppendIssues(nil, 0)
		want := playgroundIssues(nil, &model)
		for j := range want {
			want[j].Path = embeddedSegments.Replace(want[j].Path)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

func TestEnumParity(t *testing.T) {
	for i, model := range []rules.Enums{
		{Status: 200, Delta: 1, Level: 2, Color: "RED", Name: "bob"},
		{Status: 0, Delta: -1, Level: 0, Color: "", Name: "ROOT"},
		{Status: 65535, Delta: 0, Level: 255, Color: "redd", Name: "admins"},
		{Status: 404, Delta: -128, Level: 1, Color: "gReEn", Name: "AdMiN"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
}

var sharedPredicates = []struct {
	tag   string
	check func(string) bool
}{
	{"alpha", velo.Alpha}, {"alphanum", velo.Alphanum},
	{"alphaunicode", velo.AlphaUnicode}, {"alphanumunicode", velo.AlphanumUnicode},
	{"ascii", velo.ASCII}, {"printascii", velo.PrintASCII},
	{"number", velo.Number}, {"numeric", velo.Numeric}, {"boolean", velo.Boolean},
	{"lowercase", velo.Lowercase}, {"uppercase", velo.Uppercase},
}

func checkPredicates(t *testing.T, s string) {
	t.Helper()
	for _, p := range sharedPredicates {
		if got, want := p.check(s), validate.Var(s, p.tag) == nil; got != want {
			t.Fatalf("%s(%q): velo=%t playground=%t", p.tag, s, got, want)
		}
	}
	content := rules.Content{Contains: s, ContainsAny: s, Excludes: s, ExcludesAll: s, Starts: s, Ends: s, StartsNot: s, EndsNot: s}
	if got, want := content.AppendIssues(nil, 0), playgroundIssues(nil, &content); !slices.Equal(got, want) {
		t.Fatalf("string rules %q: velo=%v playground=%v", s, got, want)
	}
}

func TestPredicateParity(t *testing.T) {
	for _, s := range []string{"", "Ab09", "a", "é", "東京Ⅷ", "e\u0301", "-01.50", ".5", "1.", "1e5", "TRUE", "TrUe", "true\n", "api-velo.json", "secret<>.exe", "\xff", "a\x00", strings.Repeat("a", 1024)} {
		checkPredicates(t, s)
	}
	for c := range 256 {
		checkPredicates(t, string([]byte{byte(c)}))
	}
}

func FuzzSharedChecks(f *testing.F) {
	for _, s := range []string{"", "abc123", "Émilie", "東京Ⅷ", "e\u0301", "+12.5", "True", "\xff", "api-velo.json", "secret<>.exe"} {
		f.Add(s)
	}
	f.Fuzz(checkPredicates)
}

func TestKnownContractDifferences(t *testing.T) {
	// Do not hide differences by replacing go-playground rules with Velo callbacks.
	if !velo.ASCIIAlnum("") || validate.Var("", "alphanum") == nil {
		t.Fatal("empty ASCII alphanumeric policy")
	}
	if !velo.Email("a@localhost") || validate.Var("a@localhost", "email") == nil {
		t.Fatal("local email policy")
	}
	if velo.HTTPURL("https://user@example.com") || validate.Var("https://user@example.com", "http_url") != nil {
		t.Fatal("URL credentials policy")
	}
	value := rules.Text{Code: strings.Repeat("\xff", 8)}
	found := false
	for _, issue := range value.AppendIssues(nil, 0) {
		if issue.Path == "/code" && issue.Rule == "len" {
			found = true
		}
	}
	if !found || validate.Var(value.Code, "len=8") != nil {
		t.Fatal("invalid UTF-8 length policy")
	}
	value2 := struct {
		N int `validate:"min=10,max=2"`
	}{N: 5}
	failures, ok := errors.AsType[playground.ValidationErrors](validate.Struct(value2))
	if !ok || len(failures) != 1 {
		t.Fatal("go-playground must stop at first failed field rule")
	}
}

var sinkIssues []velo.Issue
var sinkError error

func benchmarkWorkload[T any, P native[T]](b *testing.B, w workload) {
	for _, state := range []string{"valid", "invalid", "mixed"} {
		values := make([]P, 16)
		raw := make([][]byte, 16)
		for i := range 16 {
			body := w.Valid
			if state == "invalid" {
				body = w.Invalid[i%len(w.Invalid)]
			}
			if state == "mixed" && i%4 == 0 {
				body = w.Invalid[(i/4)%len(w.Invalid)]
			}
			raw[i] = slices.Clone(body)
			values[i] = P(new(T))
			if err := json.Unmarshal(body, values[i], json.RejectUnknownMembers(true)); err != nil {
				b.Fatal(err)
			}
			// Warm caches and verify complete diagnostics before the timed loop.
			if a, c := values[i].AppendIssues(nil, 0), playgroundIssues(nil, values[i]); !slices.Equal(a, c) {
				b.Fatal("different diagnostic work", a, c)
			}
		}
		for _, engine := range []string{"Velo", "GoPlayground"} {
			modes := []string{"AllIssues", "DecodeAllIssues"}
			if engine == "Velo" {
				modes = append(modes, "GeneratedDecodeAllIssues")
			}
			for _, mode := range modes {
				b.Run(w.Name+"/"+state+"/"+engine+"/"+mode, func(b *testing.B) {
					dst := make([]velo.Issue, 0, 32)
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						value := values[i&15]
						if mode == "DecodeAllIssues" || mode == "GeneratedDecodeAllIssues" {
							value = P(new(T))
							if mode == "GeneratedDecodeAllIssues" {
								if err := value.DecodeJSON(raw[i&15]); err != nil {
									b.Fatal(err)
								}
							} else {
								if err := json.Unmarshal(raw[i&15], value, json.RejectUnknownMembers(true)); err != nil {
									b.Fatal(err)
								}
							}
						}
						if engine == "Velo" {
							dst = value.AppendIssues(dst[:0], 0)
						} else {
							dst = playgroundIssues(dst[:0], value)
						}
						i++
					}
					sinkIssues = dst
				})
			}
		}
		// Raw errors show go-playground's public cost before the Issue adapter.
		b.Run(w.Name+"/"+state+"/GoPlayground/RawStruct", func(b *testing.B) {
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				sinkError = validate.Struct(values[i&15])
				i++
			}
		})
	}
}

func BenchmarkValidator(b *testing.B) {
	for _, w := range corpus(b) {
		switch w.Name {
		case "Text":
			benchmarkWorkload[rules.Text, *rules.Text](b, w)
		case "Bounds":
			benchmarkWorkload[rules.Bounds, *rules.Bounds](b, w)
		case "Batch":
			benchmarkWorkload[rules.Batch, *rules.Batch](b, w)
		default:
			b.Fatal("unknown workload", w.Name)
		}
	}
}
