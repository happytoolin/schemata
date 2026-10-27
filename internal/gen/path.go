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

func (p pointerPath) keyed(expr string) pointerPath {
	return pointerPath{parts: append(slices.Clip(p.parts), pointerPart{literal: "/"}, pointerPart{expr: expr})}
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
