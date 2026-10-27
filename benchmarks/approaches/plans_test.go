package approaches

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/approaches/models"
)

// These are benchmark prototypes, not public Velo APIs. They implement only
// min/max on int and string fields, plus nested value structs. Unsupported
// reflection-plan input is an error; no rule is silently ignored.
type typedField[T any] struct {
	get          func(*T) int
	path         string
	lower, upper int
	isString     bool
}

type typedPlan[T any] []typedField[T]

func (p typedPlan[T]) IsValid(v *T) bool {
	if v == nil {
		return false
	}
	for _, f := range p {
		n := f.get(v)
		if n < f.lower || n > f.upper {
			return false
		}
	}
	return true
}

func (p typedPlan[T]) Validate(v *T) error {
	if v == nil {
		return velo.Issue{Rule: "required"}
	}
	for _, f := range p {
		if issue, ok := boundIssue(f.get(v), f.lower, f.upper, f.isString, f.path); ok {
			return issue
		}
	}
	return nil
}

func (p typedPlan[T]) ValidateAll(v *T) []velo.Issue {
	if v == nil {
		return []velo.Issue{{Rule: "required"}}
	}
	var dst []velo.Issue
	for _, f := range p {
		dst = boundIssues(f.get(v), f.lower, f.upper, f.isString, f.path, dst)
	}
	return dst
}

// boundIssue returns the first min or max issue of n. -1 denotes invalid
// UTF-8, which fails both native length rules.
func boundIssue(n, lower, upper int, isString bool, path string) (velo.Issue, bool) {
	if n < lower {
		return velo.Issue{Path: path, Rule: "min"}, true
	}
	if isString && n < 0 || n > upper {
		return velo.Issue{Path: path, Rule: "max"}, true
	}
	return velo.Issue{}, false
}

// boundIssues appends the min and max issues of n to dst.
func boundIssues(n, lower, upper int, isString bool, path string, dst []velo.Issue) []velo.Issue {
	if n < lower {
		dst = append(dst, velo.Issue{Path: path, Rule: "min"})
	}
	if isString && n < 0 || n > upper {
		dst = append(dst, velo.Issue{Path: path, Rule: "max"})
	}
	return dst
}

func boundsPlan() typedPlan[models.Bounds] {
	return typedPlan[models.Bounds]{
		{func(v *models.Bounds) int { return v.A }, "/a", 1, 1000, false},
		{func(v *models.Bounds) int { return v.B }, "/b", 1, 1000, false},
		{func(v *models.Bounds) int { return v.C }, "/c", 1, 1000, false},
		{func(v *models.Bounds) int { return v.D }, "/d", 1, 1000, false},
		{func(v *models.Bounds) int { return v.E }, "/e", 1, 1000, false},
		{func(v *models.Bounds) int { return v.F }, "/f", 1, 1000, false},
		{func(v *models.Bounds) int { return v.G }, "/g", 1, 1000, false},
		{func(v *models.Bounds) int { return v.H }, "/h", 1, 1000, false},
	}
}

func textPlan() typedPlan[models.Text] {
	return typedPlan[models.Text]{
		{func(v *models.Text) int { return velo.RuneLength(v.Name) }, "/name", 3, 32, true},
		{func(v *models.Text) int { return velo.RuneLength(v.City) }, "/city", 3, 32, true},
		{func(v *models.Text) int { return velo.RuneLength(v.Team) }, "/team", 3, 32, true},
		{func(v *models.Text) int { return velo.RuneLength(v.Note) }, "/note", 3, 32, true},
	}
}

func nestedPlan() typedPlan[models.Nested] {
	return typedPlan[models.Nested]{
		{func(v *models.Nested) int { return velo.RuneLength(v.Shipping.Name) }, "/shipping/name", 3, 32, true},
		{func(v *models.Nested) int { return v.Shipping.Count }, "/shipping/count", 1, 1000, false},
		{func(v *models.Nested) int { return velo.RuneLength(v.Billing.Name) }, "/billing/name", 3, 32, true},
		{func(v *models.Nested) int { return v.Billing.Count }, "/billing/count", 1, 1000, false},
	}
}

type reflectField struct {
	index        []int
	path         string
	isString     bool
	lower, upper int
}

type reflectPlan[T any] []reflectField

func compileReflect[T any]() (reflectPlan[T], error) {
	var plan reflectPlan[T]
	var walk func(reflect.Type, []int, string) error
	walk = func(t reflect.Type, prefix []int, path string) error {
		if t.Kind() != reflect.Struct {
			return fmt.Errorf("expected struct, got %v", t)
		}
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() {
				return fmt.Errorf("unexported field %s", f.Name)
			}
			name := f.Tag.Get("json")
			if name == "" || strings.ContainsAny(name, ",~/") {
				return fmt.Errorf("unsupported JSON name %q", name)
			}
			index := append(append([]int(nil), prefix...), i)
			childPath := path + "/" + name
			if f.Type.Kind() == reflect.Struct {
				if f.Tag.Get("velo") != "" {
					return fmt.Errorf("rules on struct %s", childPath)
				}
				if err := walk(f.Type, index, childPath); err != nil {
					return err
				}
				continue
			}
			if f.Type.Kind() != reflect.Int && f.Type.Kind() != reflect.String {
				return fmt.Errorf("unsupported type %v", f.Type)
			}
			parts := strings.Split(f.Tag.Get("velo"), ",")
			if len(parts) != 2 {
				return fmt.Errorf("expected min,max on %s", childPath)
			}
			lo, okLo := strings.CutPrefix(parts[0], "min=")
			hi, okHi := strings.CutPrefix(parts[1], "max=")
			lower, errLo := strconv.Atoi(lo)
			upper, errHi := strconv.Atoi(hi)
			if !okLo || !okHi || errLo != nil || errHi != nil || lower < 0 || lower > upper {
				return fmt.Errorf("unsupported bounds on %s", childPath)
			}
			plan = append(plan, reflectField{index, childPath, f.Type.Kind() == reflect.String, lower, upper})
		}
		return nil
	}
	err := walk(reflect.TypeFor[T](), nil, "")
	return plan, err
}

func (p reflectPlan[T]) IsValid(v *T) bool {
	if v == nil {
		return false
	}
	value := reflect.ValueOf(v).Elem()
	for _, f := range p {
		n := f.get(value)
		if n < f.lower || n > f.upper {
			return false
		}
	}
	return true
}

func (p reflectPlan[T]) Validate(v *T) error {
	if v == nil {
		return velo.Issue{Rule: "required"}
	}
	value := reflect.ValueOf(v).Elem()
	for _, f := range p {
		if issue, ok := boundIssue(f.get(value), f.lower, f.upper, f.isString, f.path); ok {
			return issue
		}
	}
	return nil
}

func (p reflectPlan[T]) ValidateAll(v *T) []velo.Issue {
	if v == nil {
		return []velo.Issue{{Rule: "required"}}
	}
	value := reflect.ValueOf(v).Elem()
	var dst []velo.Issue
	for _, f := range p {
		dst = boundIssues(f.get(value), f.lower, f.upper, f.isString, f.path, dst)
	}
	return dst
}

// get returns the rune length of a string field or the value of an int field.
func (f reflectField) get(value reflect.Value) int {
	field := value.FieldByIndex(f.index)
	if f.isString {
		return velo.RuneLength(field.String())
	}
	return int(field.Int())
}
