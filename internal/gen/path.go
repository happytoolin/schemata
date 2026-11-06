package gen

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type pointerPart struct {
	literal, expr string
	index         bool
	// part is the velo.PathPart expression of the part, for a call to a
	// recursive helper. A map key keeps its value here, so a valid value
	// formats no key.
	part string
}

// pointerPath is the JSON Pointer of a checked value. Each method returns a
// new path and never changes the parts of p, so sibling paths stay apart.
type pointerPath struct {
	parts []pointerPart
	cache string
}

func (p pointerPath) field(name string) pointerPath {
	token := strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
	return pointerPath{parts: append(slices.Clip(p.parts), pointerPart{literal: "/" + token})}
}

func (p pointerPath) indexed(expr string) pointerPath {
	return pointerPath{parts: append(slices.Clip(p.parts), pointerPart{expr: expr, index: true})}
}

func (p pointerPath) keyed(expr, part string) pointerPath {
	return pointerPath{parts: append(slices.Clip(p.parts), pointerPart{literal: "/"}, pointerPart{expr: expr, part: part})}
}

// helperRoot is the first part of a path inside a recursive helper. Its
// expression builds the text of the helper's path parameter.
var helperRoot = pointerPart{expr: helperPath + ".String()"}

// helperArg returns the velo.Path argument of a call to a recursive helper
// at p. Inside a helper, it extends the helper's path. In a method, it fills
// the stack array buf.
func (p pointerPath) helperArg(buf string) (string, error) {
	base, parts := buf+"[:0]", p.parts
	if len(parts) > 0 && parts[0] == helperRoot {
		base, parts = helperPath, parts[1:]
	}
	args := []string{base}
	literal := ""
	for _, part := range parts {
		if part.expr == "" && !part.index {
			literal += part.literal
			continue
		}
		if part.part != "" {
			// A key part writes its own separator, which keyed also adds as
			// a literal.
			literal = strings.TrimSuffix(literal, "/")
		}
		if literal != "" {
			args = append(args, "velo.PathText("+strconv.Quote(literal)+")")
			literal = ""
		}
		switch {
		case part.index:
			args = append(args, "velo.PathIndex("+part.expr+")")
		case part.part != "":
			args = append(args, part.part)
		default:
			return "", fmt.Errorf("path part %s has no velo.PathPart form", part.expr)
		}
	}
	if literal != "" {
		args = append(args, "velo.PathText("+strconv.Quote(literal)+")")
	}
	if len(args) == 1 {
		return base, nil
	}
	return "append(" + strings.Join(args, ", ") + ")", nil
}

type pointerExpression struct {
	prefix, suffix string
	indices, terms []string
	paired         bool
}

func (p pointerPath) expression() pointerExpression {
	x := pointerExpression{paired: true}
	trailing := false
	for _, part := range p.parts {
		switch {
		case part.index:
			x.paired = x.paired && !trailing && len(x.indices) < 2
			x.indices = append(x.indices, part.expr)
			x.terms = append(x.terms, `"/"`, "strconv.Itoa("+part.expr+")")
		case part.expr != "":
			x.paired = false
			x.terms = append(x.terms, part.expr)
		default:
			if len(x.indices) == 0 {
				x.prefix += part.literal
			} else {
				x.suffix += part.literal
				trailing = true
			}
			x.terms = append(x.terms, strconv.Quote(part.literal))
		}
	}
	return x
}

// goExpr returns the Go expression of the JSON Pointer text of p.
func (p pointerPath) goExpr() string {
	x := p.expression()
	if x.paired && len(x.indices) == 2 {
		return fmt.Sprintf("velo.PointerIndexPair(%q, %q, %s, %s)", x.prefix+"/", x.suffix, x.indices[0], x.indices[1])
	}
	if len(x.terms) == 0 {
		return `""`
	}
	return strings.Join(x.terms, "+")
}
