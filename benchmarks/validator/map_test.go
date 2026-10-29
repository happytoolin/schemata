package compare

import (
	"cmp"
	"fmt"
	"math"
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

// mapIssueLocations maps each go-playground struct namespace in the value of
// c to its Velo path and to its place in the walk order of the value.
func mapIssueLocations(c upstream.Case) map[string]mapIssueLocation {
	locations := map[string]mapIssueLocation{}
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
	addLocations(locations, value, namespace, base)
	return locations
}

// addLocations adds the location of namespace, and of each namespace in
// value, to locations. A map adds its entries in key order.
func addLocations(locations map[string]mapIssueLocation, value reflect.Value, namespace, path string) {
	if _, exists := locations[namespace]; !exists {
		locations[namespace] = mapIssueLocation{path, len(locations)}
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.Struct:
		addFieldLocations(locations, value, namespace, path)
	case reflect.Map:
		addEntryLocations(locations, value, namespace, path)
	case reflect.Slice:
		for i := range value.Len() {
			addLocations(locations, value.Index(i), namespace+"["+strconv.Itoa(i)+"]", path+"/"+strconv.Itoa(i))
		}
	}
}

// addFieldLocations adds the locations of the fields of the struct value. A
// field has its JSON name in the path.
func addFieldLocations(locations map[string]mapIssueLocation, value reflect.Value, namespace, path string) {
	for i := range value.NumField() {
		field := value.Type().Field(i)
		if field.Tag.Get("validate") == "-" {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" {
			name = field.Name
		}
		addLocations(locations, value.Field(i), namespace+"."+field.Name, path+"/"+escapePointer(name))
	}
}

// addEntryLocations adds the locations of the entries of the map value, in
// key order.
func addEntryLocations(locations map[string]mapIssueLocation, value reflect.Value, namespace, path string) {
	keys := value.MapKeys()
	slices.SortFunc(keys, compareMapKeys)
	for _, key := range keys {
		// A key in an unexported field has no interface value.
		name := key.String()
		if key.CanInterface() {
			name = fmt.Sprint(key.Interface())
		}
		part := name
		if key.Kind() == reflect.Int || key.Kind() == reflect.Int64 {
			part = strconv.FormatInt(key.Int(), 10)
		}
		addLocations(locations, value.MapIndex(key), namespace+"["+name+"]", path+"/"+escapePointer(part))
	}
}

// compareMapKeys orders two map keys of the same kind: strings as text,
// false before true, and numbers by value.
func compareMapKeys(a, b reflect.Value) int {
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
		if a.CanUint() {
			return cmp.Compare(a.Uint(), b.Uint())
		}
		return cmp.Compare(a.Int(), b.Int())
	}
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

func mapIssues(c upstream.Case, failures playground.ValidationErrors) []velo.Issue {
	locations := cachedMapLocations[c.ID]
	if locations == nil {
		locations = mapIssueLocations(c)
	}
	ordered := slices.Clone(failures)
	slices.SortStableFunc(ordered, func(a, b playground.FieldError) int {
		return cmp.Compare(locations[a.StructNamespace()].order, locations[b.StructNamespace()].order)
	})
	var issues []velo.Issue
	for _, failure := range ordered {
		location, ok := locations[failure.StructNamespace()]
		if !ok {
			panic("unmapped peer map namespace: " + failure.StructNamespace())
		}
		issues = append(issues, velo.Issue{Path: location.path, Rule: failure.Tag()})
	}
	return issues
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
		for _, model := range fuzzMapModels(key, text, mask) {
			c := upstream.Case{Struct: true, Maps: true, RequiredStruct: true, Value: model, Model: model}
			got, peer := verifyModes(t, model), upstreamIssues(c)
			if !slices.Equal(got, peer) {
				t.Fatalf("map issues differ: %T Velo=%v peer=%v", model, got, peer)
			}
		}
	})
}

// fuzzMapModels returns the map models of FuzzUpstreamMaps. Each bit of mask
// adds or changes one map entry or field.
func fuzzMapModels(key, text string, mask uint8) []velo.Validator {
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
	return []velo.Validator{entries, structs, conditional, unique}
}

// Each key fails at most one rule, because go-playground stops at the first.
func TestNamedMapKeyParity(t *testing.T) {
	wide := rules.MapWide{Name: "ok"}
	for _, model := range []*rules.MapNamedKeys{
		{},
		{
			Names: map[rules.MapKey]string{"en": "a"}, Wide: map[rules.MapKey]rules.MapWide{"en": wide},
			Small: map[int8]int{0: 1}, Unsigned: map[uint64]string{math.MaxUint64: "a"},
			Ports: map[uint16]rules.MapWide{443: wide}, Flags: map[rules.MapFlag]int{true: 1},
			Switches: map[rules.MapFlag]rules.MapWide{false: wide},
		},
		{
			Names:    map[rules.MapKey]string{"pt": "", "EN": "a", "xxx": "a"},
			Wide:     map[rules.MapKey]rules.MapWide{"b": {}, "A": wide},
			Small:    map[int8]int{10: 0, -1: 1, 2: 0},
			Unsigned: map[uint64]string{math.MaxUint64: "", 1: ""},
			Ports:    map[uint16]rules.MapWide{8080: {}, 79: wide},
			Flags:    map[rules.MapFlag]int{true: 0, false: 0},
			Switches: map[rules.MapFlag]rules.MapWide{true: {}, false: {}},
		},
	} {
		c := upstream.Case{Struct: true, Maps: true, RequiredStruct: true, Value: model, Model: model}
		if got, peer := verifyModes(t, model), upstreamIssues(c); !slices.Equal(got, peer) {
			t.Fatalf("Velo=%v peer=%v", got, peer)
		}
	}
}
