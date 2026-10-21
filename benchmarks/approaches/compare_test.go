package approaches

import (
	json "encoding/json/v2"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/approaches/models"
)

type engine[T any] struct {
	name   string
	check  func(*T) bool
	append func(*T, []velo.Issue, int) []velo.Issue
}

type fixture[T any] struct {
	name              string
	valid             T
	typed             typedPlan[T]
	manual, generated engine[T]
}

func boundsFixture() fixture[models.Bounds] {
	return fixture[models.Bounds]{"Bounds", models.Bounds{A: 2, B: 8, C: 32, D: 64, E: 100, F: 250, G: 500, H: 999}, boundsPlan(),
		engine[models.Bounds]{"ManualDirect", manualBoundsCheck, manualBoundsAppend},
		engine[models.Bounds]{"Generated", (*models.Bounds).Check, (*models.Bounds).AppendIssues}}
}

func textFixture() fixture[models.Text] {
	return fixture[models.Text]{"Text", models.Text{Name: "Ada Lovelace", City: "Bengaluru", Team: "東京チーム", Note: "A small request with text"}, textPlan(),
		engine[models.Text]{"ManualDirect", manualTextCheck, manualTextAppend},
		engine[models.Text]{"Generated", (*models.Text).Check, (*models.Text).AppendIssues}}
}

func nestedFixture() fixture[models.Nested] {
	return fixture[models.Nested]{"Nested", models.Nested{Shipping: models.Contact{Name: "Ada Lovelace", Count: 25}, Billing: models.Contact{Name: "Grace Hopper", Count: 500}}, nestedPlan(),
		engine[models.Nested]{"ManualDirect", manualNestedCheck, manualNestedAppend},
		engine[models.Nested]{"Generated", (*models.Nested).Check, (*models.Nested).AppendIssues}}
}

func (f fixture[T]) engines(tb testing.TB) ([]engine[T], reflectPlan[T]) {
	tb.Helper()
	p, err := compileReflect[T]()
	if err != nil {
		tb.Fatal(err)
	}
	return []engine[T]{f.generated, f.manual,
		{"TypedGetters", f.typed.Check, f.typed.AppendIssues},
		{"CachedReflect", p.Check, p.AppendIssues}}, p
}

func (f fixture[T]) samples(tb testing.TB, state string) ([16]T, [16][]byte) {
	tb.Helper()
	_, p := f.engines(tb)
	var values [16]T
	var bodies [16][]byte
	for i := range values {
		values[i] = f.valid
		if state == "invalid" || state == "mixed" && i%4 == 0 {
			variant := i % 4
			if state == "mixed" {
				variant = i / 4
			}
			v := reflect.ValueOf(&values[i]).Elem()
			for j, field := range p {
				selected := variant == 3 || variant == 0 && j == 0 || variant == 1 && j == len(p)-1 || variant == 2 && j == len(p)/2
				if !selected {
					continue
				}
				value := v.FieldByIndex(field.index)
				high := variant == 1 || variant == 3 && j%2 == 1
				if field.isString {
					if high {
						value.SetString(strings.Repeat("x", field.upper+1))
					} else {
						value.SetString("")
					}
				} else {
					if high {
						value.SetInt(int64(field.upper + 1))
					} else {
						value.SetInt(-1)
					}
				}
			}
		}
		var err error
		bodies[i], err = json.Marshal(values[i])
		if err != nil {
			tb.Fatal(err)
		}
	}
	return values, bodies
}

// The JSON corpus uses complete objects in declaration order, integer number
// spellings, and valid Unicode. Outside that domain, native decoding and schema
// validation have different contracts; this is not a general equivalence claim.
func schemaSource(t reflect.Type) ([]byte, error) {
	var makeNode func(reflect.Type) (map[string]any, error)
	makeNode = func(t reflect.Type) (map[string]any, error) {
		props := map[string]any{}
		var required []string
		for i := range t.NumField() {
			field := t.Field(i)
			name := field.Tag.Get("json")
			if field.Type.Kind() == reflect.Struct {
				node, err := makeNode(field.Type)
				if err != nil {
					return nil, err
				}
				props[name] = node
			} else {
				var lo, hi int
				if n, err := fmt.Sscanf(field.Tag.Get("velo"), "min=%d,max=%d", &lo, &hi); err != nil || n != 2 {
					return nil, fmt.Errorf("unsupported tag on %s", name)
				}
				switch field.Type.Kind() {
				case reflect.Int:
					props[name] = map[string]any{"type": "integer", "minimum": lo, "maximum": hi}
				case reflect.String:
					props[name] = map[string]any{"type": "string", "minLength": lo, "maxLength": hi}
				default:
					return nil, fmt.Errorf("unsupported type %v", field.Type)
				}
			}
			required = append(required, name)
		}
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}, nil
	}
	node, err := makeNode(t)
	if err != nil {
		return nil, err
	}
	return json.Marshal(node, json.Deterministic(true))
}

func (f fixture[T]) schema(tb testing.TB) (*velo.Schema, []byte) {
	tb.Helper()
	src, err := schemaSource(reflect.TypeFor[T]())
	if err != nil {
		tb.Fatal(err)
	}
	s, err := velo.Compile(src)
	if err != nil {
		tb.Fatal(err)
	}
	return s, src
}

func normalize(issues []velo.Issue) []velo.Issue {
	for i := range issues {
		switch issues[i].Rule {
		case "minimum", "minLength":
			issues[i].Rule = "min"
		case "maximum", "maxLength":
			issues[i].Rule = "max"
		}
	}
	return issues
}

func verify[T any](t *testing.T, engines []engine[T], value *T) {
	t.Helper()
	want := engines[0].append(value, nil, 0)
	for _, e := range engines {
		if e.check(value) != (len(want) == 0) {
			t.Fatalf("%s acceptance: %v", e.name, want)
		}
		for _, limit := range []int{-1, 0, 1, 2, 100} {
			prefix := velo.Issue{Path: "/existing", Rule: "existing"}
			got := e.append(value, []velo.Issue{prefix}, limit)
			n := len(want)
			if limit < 0 {
				n = 0
			} else if limit > 0 {
				n = min(n, limit)
			}
			expected := append([]velo.Issue{prefix}, want[:n]...)
			if !slices.Equal(got, expected) {
				t.Fatalf("%s limit=%d got=%v want=%v", e.name, limit, got, expected)
			}
		}
	}
}

func (f fixture[T]) test(t *testing.T) {
	es, p := f.engines(t)
	schema, _ := f.schema(t)
	verify(t, es, nil)
	for _, state := range []string{"valid", "invalid", "mixed"} {
		values, bodies := f.samples(t, state)
		for i := range values {
			verify(t, es, &values[i])
			want := es[0].append(&values[i], nil, 0)
			if got := normalize(schema.AppendIssues(nil, bodies[i], 0)); !slices.Equal(got, want) {
				t.Fatalf("schema %s/%d: got=%v want=%v", state, i, got, want)
			}
			if schema.CheckJSON(bodies[i]) != es[0].check(&values[i]) {
				t.Fatal("schema acceptance")
			}
		}
	}
	for _, field := range p {
		for _, n := range []int{-1, 0, field.lower - 1, field.lower, field.upper, field.upper + 1} {
			value := f.valid
			v := reflect.ValueOf(&value).Elem().FieldByIndex(field.index)
			if field.isString {
				if n < 0 {
					v.SetString("\xff")
				} else {
					v.SetString(strings.Repeat("界", n))
				}
			} else {
				v.SetInt(int64(n))
			}
			verify(t, es, &value)
		}
	}
}

func TestEquivalence(t *testing.T) {
	t.Run("Bounds", boundsFixture().test)
	t.Run("Text", textFixture().test)
	t.Run("Nested", nestedFixture().test)
}

func TestReflectionRejectsUnsupported(t *testing.T) {
	if _, err := compileReflect[struct {
		X bool `json:"x" velo:"min=1,max=1000"`
	}](); err == nil {
		t.Fatal("accepted unsupported bool")
	}
	if _, err := compileReflect[struct {
		X int `json:"x" velo:"required"`
	}](); err == nil {
		t.Fatal("accepted unsupported rule")
	}
}

func FuzzEquivalence(f *testing.F) {
	f.Add(int64(25), "Ada Lovelace", uint8(0))
	f.Add(int64(-1), "\xff", uint8(3))
	f.Add(int64(1001), "東京チーム", uint8(7))
	bf, tf, nf := boundsFixture(), textFixture(), nestedFixture()
	be, bp := bf.engines(f)
	te, tp := tf.engines(f)
	ne, np := nf.engines(f)
	bs, _ := bf.schema(f)
	ts, _ := tf.schema(f)
	ns, _ := nf.schema(f)
	f.Fuzz(func(t *testing.T, number int64, text string, selector uint8) {
		// Bound integer magnitude so the JSON domain stays within exact integers
		// and all supported host int widths. Unicode and invalid UTF-8 remain.
		number %= 100000
		fuzzValue(t, bf, be, bp, bs, number, text, selector)
		fuzzValue(t, tf, te, tp, ts, number, text, selector)
		fuzzValue(t, nf, ne, np, ns, number, text, selector)
	})
}

func fuzzValue[T any](t *testing.T, f fixture[T], es []engine[T], p reflectPlan[T], schema *velo.Schema, number int64, text string, selector uint8) {
	value := f.valid
	field := p[int(selector)%len(p)]
	v := reflect.ValueOf(&value).Elem().FieldByIndex(field.index)
	if field.isString {
		v.SetString(text)
	} else {
		v.SetInt(number)
	}
	verify(t, es, &value)
	if field.isString && !utf8.ValidString(text) {
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	want := es[0].append(&value, nil, 0)
	if got := normalize(schema.AppendIssues(nil, body, 0)); !slices.Equal(got, want) {
		t.Fatalf("schema got=%v want=%v", got, want)
	}
}

var sinkBool bool
var sinkIssues []velo.Issue
var sinkPlan any
var sinkSchema *velo.Schema

func (f fixture[T]) benchmark(b *testing.B) {
	es, _ := f.engines(b)
	schema, _ := f.schema(b)
	for _, state := range []string{"valid", "invalid", "mixed"} {
		values, bodies := f.samples(b, state)
		// Warm decoding and validation before the timed sub-benchmarks.
		for i := range values {
			var decoded T
			if err := json.Unmarshal(bodies[i], &decoded, json.RejectUnknownMembers(true)); err != nil {
				b.Fatal(err)
			}
			for _, e := range es {
				sinkBool = e.check(&values[i])
				sinkIssues = e.append(&values[i], nil, 0)
			}
			sinkIssues = schema.AppendIssues(nil, bodies[i], 0)
		}
		for _, e := range es {
			for _, mode := range []string{"Check", "FirstIssue", "AllIssues", "DecodeAllIssues"} {
				b.Run(f.name+"/"+state+"/"+e.name+"/"+mode, func(b *testing.B) {
					dst := make([]velo.Issue, 0, 32)
					i := 0
					b.ReportAllocs()
					for b.Loop() {
						index := i & 15
						switch mode {
						case "Check":
							sinkBool = e.check(&values[index])
						case "FirstIssue":
							dst = e.append(&values[index], dst[:0], 1)
							sinkIssues = dst
						case "AllIssues":
							dst = e.append(&values[index], dst[:0], 0)
							sinkIssues = dst
						case "DecodeAllIssues":
							var value T
							if err := json.Unmarshal(bodies[index], &value, json.RejectUnknownMembers(true)); err != nil {
								b.Fatal(err)
							}
							dst = e.append(&value, dst[:0], 0)
							sinkIssues = dst
						}
						i++
					}
				})
			}
		}
		b.Run(f.name+"/"+state+"/JSONSchema/DecodeAllIssues", func(b *testing.B) {
			dst := make([]velo.Issue, 0, 32)
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				dst = normalize(schema.AppendIssues(dst[:0], bodies[i&15], 0))
				sinkIssues = dst
				i++
			}
		})
	}
}

func BenchmarkApproaches(b *testing.B) {
	boundsFixture().benchmark(b)
	textFixture().benchmark(b)
	nestedFixture().benchmark(b)
}

func (f fixture[T]) benchmarkSetup(b *testing.B) {
	_, src := f.schema(b)
	b.Run(f.name+"/CachedReflect", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			plan, err := compileReflect[T]()
			if err != nil {
				b.Fatal(err)
			}
			sinkPlan = plan
		}
	})
	b.Run(f.name+"/JSONSchema", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			schema, err := velo.Compile(src)
			if err != nil {
				b.Fatal(err)
			}
			sinkSchema = schema
		}
	})
}

func BenchmarkSetup(b *testing.B) {
	boundsFixture().benchmarkSetup(b)
	textFixture().benchmarkSetup(b)
	nestedFixture().benchmarkSetup(b)
	b.Run("Bounds/TypedGetters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkPlan = boundsPlan()
		}
	})
	b.Run("Text/TypedGetters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkPlan = textPlan()
		}
	})
	b.Run("Nested/TypedGetters", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			sinkPlan = nestedPlan()
		}
	})
}
