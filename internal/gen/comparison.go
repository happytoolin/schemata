package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"math"
	"strconv"
	"strings"
)

var comparisonOperators = map[string]string{
	"min": ">=", "max": "<=", "len": "==",
	"eq": "==", "ne": "!=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<=",
}

func comparisonOperator(name string) string {
	return comparisonOperators[strings.TrimSuffix(strings.TrimSuffix(name, "csfield"), "field")]
}

func lengthRule(name string) bool {
	return name != "eq" && name != "ne" && comparisonOperators[name] != ""
}

type numberBound struct {
	literal  string
	integer  int64
	unsigned uint64
	float    float64
}

func parseBound(k, basic, text string) (numberBound, error) {
	var b numberBound
	var err error
	if k == "time.Duration" {
		text, err = durationBound(text)
		if err != nil {
			return b, err
		}
	}
	switch k {
	case "float64":
		bits := 64
		if basic == "float32" {
			// go-playground rounds float32 bounds to float32 precision.
			bits = 32
		}
		b.float, err = strconv.ParseFloat(text, bits)
		if err == nil && (math.IsNaN(b.float) || math.IsInf(b.float, 0)) {
			err = errors.New("bound must be finite")
		}
		b.literal = strconv.FormatFloat(b.float, 'g', -1, 64)
	case "uint64":
		b.unsigned, err = strconv.ParseUint(text, 10, 64)
		b.literal = strconv.FormatUint(b.unsigned, 10)
	default:
		b.integer, err = strconv.ParseInt(text, 10, 64)
		b.literal = strconv.FormatInt(b.integer, 10)
		if (k == "string" || collectionKind(k)) && b.integer < 0 {
			err = errors.New("length bounds must be nonnegative")
		}
	}
	if err != nil {
		return b, fmt.Errorf("invalid bound %q: %w", text, err)
	}
	return b, nil
}

func (c *ruleContext) bound(r rule) (string, error) {
	if c.kind == "time.Time" {
		return c.timeBound(r)
	}
	if c.kind != "string" && !collectionKind(c.kind) && !integerKind(c.kind) && c.kind != "float64" {
		return "", fmt.Errorf("%s not supported on %s", r.name, c.kind)
	}
	b, err := parseBound(c.kind, c.basic, r.value)
	if err != nil {
		return "", err
	}
	if r.name == "min" {
		c.lower = new(b)
	}
	if r.name == "max" {
		c.upper = new(b)
	}
	left, guard := c.expr, ""
	switch c.kind {
	case "string":
		// velo.RuneLength returns -1 for invalid UTF-8, which fails every
		// length rule. Length bounds are not negative, so only an upper
		// bound needs a guard.
		left = c.length
		if op := comparisonOperator(r.name); op == "<" || op == "<=" {
			guard = c.length + " >= 0 && "
		}
	case kindSlice, kindArray, kindMap:
		// A length is never negative, so a zero bound decides some rules.
		// staticcheck reports such a comparison in generated code.
		switch {
		case b.literal == "0" && r.name == "lt":
			return "false", nil
		case b.literal == "0" && (r.name == "min" || r.name == "gte"):
			return "true", nil
		}
		// An array length is a constant, so the compiler folds this check.
		left = "len(" + left + ")"
	}
	return guard + left + " " + comparisonOperator(r.name) + " " + b.literal, nil
}

// timeBound compares a time with the current time. A time rule takes no
// bound.
func (c *ruleContext) timeBound(r rule) (string, error) {
	if r.value != "" || r.name == "min" || r.name == "max" || r.name == "len" {
		return "", errors.New("time.Time supports only gt/gte/lt/lte without a bound")
	}
	return timeComparison(r.name, c.expr, "time.Now().UTC()"), nil
}

func (c *ruleContext) equality(r rule) (string, error) {
	left := c.expr
	var right string
	switch c.kind {
	case "string":
		right = strconv.Quote(r.value)
	case "bool":
		v, err := strconv.ParseBool(r.value)
		if err != nil {
			return "", fmt.Errorf("%s needs a boolean value", r.name)
		}
		right = strconv.FormatBool(v)
	case "int", "int64", "uint64", "time.Duration", "float64", kindSlice, kindArray, kindMap:
		b, err := parseBound(c.kind, c.basic, r.value)
		if err != nil {
			return "", err
		}
		right = b.literal
		if collectionKind(c.kind) {
			left = "len(" + left + ")"
		}
	default:
		return "", fmt.Errorf("%s not supported on %s", r.name, c.kind)
	}
	return left + " " + comparisonOperator(r.name) + " " + right, nil
}

func (c *ruleContext) sibling(g *generator, r rule) (string, error) {
	// As in go-playground, the sibling can be any field, also one with velo:"-".
	found, ok, err := g.member(c.parent, r.value, func(m model) []field { return m.contextFields })
	if err != nil {
		return "", err
	}
	var other ast.Expr
	right, guard := c.parentExpr+"."+r.value, ""
	if ok {
		if other, err = g.qualify(found.typ, found.owner); err != nil {
			return "", err
		}
		right = c.parentExpr + found.selector
		for _, pointer := range found.pointers {
			guard += c.parentExpr + pointer + " != nil && "
		}
	}
	if p, ok := other.(*ast.StarExpr); ok {
		other = p.X
		guard += right + " != nil && "
		right = "(*" + right + ")"
	}
	if kind(other) != c.kind || g.basicType(other) != c.basic || !scalarKind(c.kind) ||
		(r.name != "eqfield" && r.name != "nefield" && !integerKind(c.kind) && c.kind != "float64" && c.kind != "time.Time") {
		return "", fmt.Errorf("%s needs a compatible sibling field", r.name)
	}
	right = g.converted(other, right)
	if c.kind == "time.Time" {
		return guard + timeComparison(r.name, c.expr, right), nil
	}
	return guard + c.expr + " " + comparisonOperator(r.name) + " " + right, nil
}

// crossField compares the value with the field at a struct path, as
// go-playground's cross-struct rules do. Both values must have the same Go
// basic type. Times compare instants; slices, arrays, and maps compare
// lengths. A nil pointer on the path fails, except for necsfield.
func (c *ruleContext) crossField(g *generator, r rule) (string, error) {
	typ, right, guard, err := g.conditionalField(c.parent, c.parentExpr, r.value)
	if err != nil {
		return "", err
	}
	if pointer, ok := typ.(*ast.StarExpr); ok {
		if guard != "" {
			guard += " && "
		}
		guard += right + " != nil"
		typ, right = pointer.X, "(*"+right+")"
	}
	operator := comparisonOperator(r.name)
	var condition string
	switch {
	case kind(typ) != c.kind:
		return "", fmt.Errorf("%s needs a path to a field of the same kind", r.name)
	case c.kind == "time.Time":
		condition = timeComparison(r.name, c.expr, g.converted(typ, right))
	case collectionKind(c.kind):
		condition = "len(" + c.expr + ") " + operator + " len(" + right + ")"
	// go-playground orders bools by their reflect text, so only eq and ne are
	// meaningful.
	case scalarKind(c.kind) && g.basicType(typ) == c.basic && (c.kind != "bool" || r.name == "eqcsfield" || r.name == "necsfield"):
		condition = c.expr + " " + operator + " " + g.converted(typ, right)
	default:
		return "", fmt.Errorf("%s needs a path to a field of the same kind", r.name)
	}
	if guard == "" {
		return condition, nil
	}
	if r.name == "necsfield" {
		return negate(guard) + " || " + condition, nil
	}
	return "(" + guard + ") && " + condition, nil
}

func (c *ruleContext) inconsistentBounds() bool {
	if c.lower == nil || c.upper == nil {
		return false
	}
	switch c.kind {
	case "float64":
		return c.lower.float > c.upper.float
	case "uint64":
		return c.lower.unsigned > c.upper.unsigned
	}
	return c.lower.integer > c.upper.integer
}

func timeComparison(rule, left, right string) string {
	comparison := "(" + left + ").Compare(" + right + ")"
	op := comparisonOperator(rule)
	return comparison + " " + op + " 0"
}
