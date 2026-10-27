package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"math"
	"slices"
	"strconv"
	"strings"
)

func conditionalRule(name string) bool {
	return slices.Contains([]string{
		"required_if", "required_unless", "required_with", "required_with_all", "required_without", "required_without_all",
		"excluded_if", "excluded_unless", "excluded_with", "excluded_with_all", "excluded_without", "excluded_without_all", "skip_unless",
	}, name)
}

func conditionalParams(text string) ([]string, error) {
	var params []string
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		if text[0] == '\'' {
			end := strings.IndexByte(text[1:], '\'')
			if end < 0 {
				return nil, errors.New("unterminated conditional value")
			}
			params = append(params, text[1:1+end])
			text = text[2+end:]
			if text != "" && !strings.ContainsRune(" \t\r\n", rune(text[0])) {
				return nil, errors.New("conditional values must be separated by whitespace")
			}
		} else {
			end := strings.IndexAny(text, " \t\r\n")
			if end < 0 {
				end = len(text)
			}
			param := text[:end]
			if strings.ContainsRune(param, '\'') {
				return nil, errors.New("conditional quotes must enclose a complete value")
			}
			params = append(params, param)
			text = text[end:]
		}
	}
	if len(params) == 0 {
		return nil, errors.New("conditional rule needs fields or field/value pairs")
	}
	return params, nil
}

func (g *generator) conditionalCondition(r rule, typ ast.Expr, expr string, parent model, parentExpr string) (string, error) {
	params, err := conditionalParams(r.value)
	if err != nil {
		return "", err
	}
	paired := r.name == "required_if" || r.name == "excluded_if" || r.name == "required_unless" || r.name == "excluded_unless" || r.name == "skip_unless"
	if paired && len(params)%2 != 0 {
		return "", fmt.Errorf("%s needs field/value pairs", r.name)
	}
	if r.name == "excluded_without" && len(params) != 1 {
		return "", errors.New("excluded_without supports exactly one field")
	}
	var parts []string
	seen := map[string]bool{}
	for i := 0; i < len(params); i++ {
		name := params[i]
		if r.name == "required_if" && seen[name] {
			return "", fmt.Errorf("duplicate conditional field %s", name)
		}
		seen[name] = true
		fieldType, fieldExpr, guard, err := g.conditionalField(parent, parentExpr, name)
		if err != nil {
			return "", err
		}
		var part string
		if paired {
			i++
			part, err = g.conditionalValue(fieldType, fieldExpr, params[i])
		} else {
			part, err = g.conditionalPresence(fieldType, fieldExpr, nil)
		}
		if err != nil {
			return "", err
		}
		if guard != "" {
			part = "(" + guard + ") && (" + part + ")"
		}
		if r.name == "required_unless" || r.name == "excluded_unless" || strings.Contains(r.name, "without") {
			part = negate(part)
		}
		parts = append(parts, "("+part+")")
	}
	join := " && "
	if r.name == "required_with" || r.name == "excluded_with" || r.name == "required_without" {
		join = " || "
	}
	trigger := strings.Join(parts, join)
	present, err := g.conditionalPresence(typ, expr, nil)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(r.name, "excluded_") {
		present = negate(present)
	}
	return negate(trigger) + " || (" + present + ")", nil
}

func (g *generator) conditionalField(parent model, expr, path string) (ast.Expr, string, string, error) {
	var guards []string
	parts := strings.Split(path, ".")
	var typ ast.Expr
	for i, name := range parts {
		if parent.err != nil {
			return nil, "", "", parent.err
		}
		found, ok, err := g.member(parent, name, func(m model) []field { return m.contextFields })
		if err != nil {
			return nil, "", "", err
		}
		if !ok || name == "" || expr == "" {
			return nil, "", "", fmt.Errorf("unknown conditional field %q", path)
		}
		typ, err = g.qualify(found.typ, found.owner)
		if err != nil {
			return nil, "", "", err
		}
		for _, pointer := range found.pointers {
			guards = append(guards, expr+pointer+" != nil")
		}
		expr += found.selector
		if i == len(parts)-1 {
			break
		}
		if pointer, ok := typ.(*ast.StarExpr); ok {
			guards = append(guards, expr+" != nil")
			typ = pointer.X
		}
		if g.isValuer(typ) {
			return nil, "", "", fmt.Errorf("conditional path %q cannot pass through a valuer; Velo checks only its Value result", path)
		}
		parent, ok = g.models[kind(typ)]
		if !ok {
			return nil, "", "", fmt.Errorf("conditional path %q needs ordinary structs", path)
		}
	}
	return typ, expr, strings.Join(guards, " && "), nil
}

func (g *generator) conditionalPresence(typ ast.Expr, expr string, stack []string) (string, error) {
	if g.isValuer(typ) {
		return valuerPresence(expr), nil
	}
	if p, ok := typ.(*ast.StarExpr); ok && g.isValuer(p.X) {
		return "", fmt.Errorf("a conditional rule cannot refer to a pointer to valuer %s", p.X.(*ast.Ident).Name)
	}
	expr = g.converted(typ, expr)
	switch kind(typ) {
	case "string":
		return expr + ` != ""`, nil
	case "bool":
		return expr, nil
	case "int", "int64", "uint64", "time.Duration", "float64":
		return expr + " != 0", nil
	case "time.Time":
		return expr + " != (time.Time{})", nil
	case kindSlice, kindMap, kindPointer, kindAny:
		return expr + " != nil", nil
	case kindArray:
		// An array is present when any element is present. The loop also
		// supports elements that Go cannot compare with ==.
		index := fmt.Sprintf("veloIndex%d", g.serial)
		g.serial++
		part, err := g.conditionalPresence(typ.(*ast.ArrayType).Elt, expr+"["+index+"]", stack)
		if err != nil {
			return "", err
		}
		return "func() bool { for " + index + " := range " + expr + " { if " + part + " { return true } }; return false }()", nil
	}
	name := kind(typ)
	m, ok := g.models[name]
	if !ok {
		return "", fmt.Errorf("unsupported conditional field type %s", name)
	}
	if m.err != nil {
		return "", m.err
	}
	if slices.Contains(stack, name) {
		return "", fmt.Errorf("recursive conditional value %s", name)
	}
	var parts []string
	for _, f := range m.contextFields {
		fieldType, err := g.qualify(f.typ, m)
		if err != nil {
			return "", err
		}
		part, err := g.conditionalPresence(fieldType, expr+"."+f.name, append(stack, name))
		if err != nil {
			return "", err
		}
		parts = append(parts, "("+part+")")
	}
	if len(parts) == 0 {
		return "false", nil
	}
	return strings.Join(parts, " || "), nil
}

func (g *generator) conditionalValue(typ ast.Expr, expr, text string) (string, error) {
	if p, ok := typ.(*ast.StarExpr); g.isValuer(typ) || ok && g.isValuer(p.X) {
		return "", errors.New("a conditional rule cannot compare a valuer; its Value result has no fixed type")
	}
	guard := ""
	if pointer, ok := typ.(*ast.StarExpr); ok {
		if text == "nil" {
			if kind(pointer.X) == "string" {
				return expr + " == nil || (*" + expr + `) == "nil"`, nil
			}
			if kind(pointer.X) == "bool" {
				return expr + " == nil || !(*" + expr + ")", nil
			}
			return expr + " == nil", nil
		}
		guard = expr + " != nil && "
		expr, typ = "(*"+expr+")", pointer.X
	}
	basic := g.basicType(typ)
	expr = g.converted(typ, expr)
	var literal string
	switch kind(typ) {
	case "string":
		literal = strconv.Quote(text)
	case "bool":
		if text != "true" && text != "false" {
			return "", errors.New("conditional boolean value must be true or false")
		}
		literal = text
	case "int", "int64", "time.Duration", kindSlice, kindArray, kindMap:
		collection := collectionKind(kind(typ))
		if collection && text == "nil" {
			if kind(typ) == kindArray {
				return "", errors.New("an array is never nil")
			}
			return expr + " == nil", nil
		}
		value, err := strconv.ParseInt(text, 0, 64)
		if err != nil || collection && value < 0 {
			return "", fmt.Errorf("invalid conditional integer value %q", text)
		}
		literal = strconv.FormatInt(value, 10)
		if collection {
			expr = "len(" + expr + ")"
		}
	case "uint64":
		value, err := strconv.ParseUint(text, 0, 64)
		if err != nil {
			return "", fmt.Errorf("invalid conditional integer value %q", text)
		}
		literal = strconv.FormatUint(value, 10)
	case "float64":
		bits := 64
		if basic == "float32" {
			bits = 32
		}
		value, err := strconv.ParseFloat(text, bits)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return "", fmt.Errorf("invalid conditional float value %q", text)
		}
		literal = strconv.FormatFloat(value, 'g', -1, 64)
	default:
		return "", errors.New("conditional equality needs a supported scalar, slice, array, map, or nil pointer")
	}
	return guard + expr + " == " + literal, nil
}
