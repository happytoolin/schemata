package compare

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	playground "github.com/go-playground/validator/v10"
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/validator/upstream"
	"github.com/happytoolin/velo/examples/rules"
)

type mapIssueLocation struct {
	path  string
	order int
}

func mapIssueLocations(c upstream.Case) map[string]mapIssueLocation {
	locations := map[string]mapIssueLocation{}
	var walk func(reflect.Value, string, string)
	walk = func(value reflect.Value, namespace, path string) {
		if _, exists := locations[namespace]; !exists {
			locations[namespace] = mapIssueLocation{path, len(locations)}
		}
		for value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return
			}
			value = value.Elem()
		}
		switch value.Kind() {
		case reflect.Struct:
			for i := range value.NumField() {
				field := value.Type().Field(i)
				if field.Tag.Get("validate") == "-" {
					continue
				}
				name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
				if name == "" {
					name = field.Name
				}
				walk(value.Field(i), namespace+"."+field.Name, path+"/"+escapePointer(name))
			}
		case reflect.Map:
			keys := value.MapKeys()
			slices.SortFunc(keys, func(a, b reflect.Value) int {
				switch a.Kind() {
				case reflect.String:
					return strings.Compare(a.String(), b.String())
				case reflect.Bool:
					if a.Bool() == b.Bool() {
						return 0
					}
					if !a.Bool() {
						return -1
					}
					return 1
				default:
					return cmp.Compare(a.Int(), b.Int())
				}
			})
			for _, key := range keys {
				name := fmt.Sprint(key.Interface())
				part := name
				if key.Kind() == reflect.Int || key.Kind() == reflect.Int64 {
					part = strconv.FormatInt(key.Int(), 10)
				}
				walk(value.MapIndex(key), namespace+"["+name+"]", path+"/"+escapePointer(part))
			}
		case reflect.Slice:
			for i := range value.Len() {
				walk(value.Index(i), namespace+"["+strconv.Itoa(i)+"]", path+"/"+strconv.Itoa(i))
			}
		}
	}
	value := reflect.ValueOf(c.Value)
	base, namespace := "/value", ""
	typ := value.Type()
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.Kind() == reflect.Struct {
		namespace = typ.Name()
	}
	if c.Struct || c.Context {
		base = ""
	}
	walk(value, namespace, base)
	return locations
}

func escapePointer(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "~", "~0"), "/", "~1")
}

var cachedMapLocations = func() map[string]map[string]mapIssueLocation {
	result := map[string]map[string]mapIssueLocation{}
	for _, c := range upstream.Cases {
		if c.Maps {
			result[c.ID] = mapIssueLocations(c)
		}
	}
	return result
}()

func appendMapIssues(dst []velo.Issue, c upstream.Case, failures playground.ValidationErrors) []velo.Issue {
	locations := cachedMapLocations[c.ID]
	if locations == nil {
		locations = mapIssueLocations(c)
	}
	ordered := slices.Clone(failures)
	slices.SortStableFunc(ordered, func(a, b playground.FieldError) int {
		return cmp.Compare(locations[a.StructNamespace()].order, locations[b.StructNamespace()].order)
	})
	for _, failure := range ordered {
		location, ok := locations[failure.StructNamespace()]
		if !ok {
			panic("unmapped peer map namespace: " + failure.StructNamespace())
		}
		rule := failure.Tag()
		if rule == "hexadecimal" {
			rule = "hex"
		}
		if rule == "uuid4_rfc4122" {
			rule = "uuid4"
		}
		if rule == "datetime" && failure.Param() == "2006-01-02" {
			rule = "date"
		}
		dst = append(dst, velo.Issue{Path: location.path, Rule: rule})
	}
	return dst
}

func FuzzUpstreamMaps(f *testing.F) {
	for _, key := range []string{"", "a", "a/~.[x]", "é", "z"} {
		for _, mask := range []uint8{0, 1, 2, 3, 7, 255} {
			f.Add(key, "", mask)
			f.Add(key, "valid", mask)
		}
	}
	f.Fuzz(func(t *testing.T, key, text string, mask uint8) {
		if len(key) > 512 || len(text) > 512 || !utf8.ValidString(key) {
			t.Skip()
		}
		entries := &rules.MapEntries{Tail: text}
		if mask&1 != 0 {
			entries.Values = map[string]string{key: text, "other": ""}
		}
		structs := &rules.MapStructValues{}
		if mask&2 != 0 {
			structs.Values = map[string]*rules.MapChild{key: {Name: text}, "nil": nil}
		}
		conditional := &rules.MapConditional{Text: text}
		if mask&4 != 0 {
			conditional.Mode = "active"
		}
		if mask&8 != 0 {
			conditional.Data = map[string]any{}
		}
		if mask&16 != 0 {
			conditional.Data = map[string]any{key: text}
		}
		unique := &rules.MapUnique{Pointers: map[int]*int{0: nil}}
		if mask&32 != 0 {
			unique.Pointers[1] = new(0)
		}
		if mask&64 != 0 {
			unique.Pointers[2] = new(0)
		}
		if mask&128 != 0 {
			unique.Pointers[3] = nil
		}
		for _, model := range []upstream.Model{entries, structs, conditional, unique} {
			c := upstream.Case{Struct: true, Maps: true, RequiredStruct: true, Value: model, Model: model}
			got, peer := verifyModes(t, model), upstreamIssues(nil, c)
			if !slices.Equal(got, peer) {
				t.Fatalf("map issues differ: %T Velo=%v peer=%v", model, got, peer)
			}
		}
	})
}
