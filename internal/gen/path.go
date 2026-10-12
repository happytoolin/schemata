package gen

import (
	"fmt"
	"strconv"
	"strings"
)

type pointerPart struct {
	literal, expr string
	index         bool
}

type pointerPath struct {
	parts []pointerPart
	cache string
}

func (p pointerPath) field(name string) pointerPath {
	token := strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
	return pointerPath{parts: append(p.parts, pointerPart{literal: "/" + token})}
}

func (p pointerPath) indexed(expr string) pointerPath {
	return pointerPath{parts: append(p.parts, pointerPart{expr: expr, index: true})}
}

func (p pointerPath) keyed(expr string) pointerPath {
	return pointerPath{parts: append(p.parts, pointerPart{literal: "/"}, pointerPart{expr: expr})}
}

func (g *generator) pathExpression(p pointerPath) string {
	var prefix, suffix, literal string
	var indices, terms []string
	paired, trailing, mapPath := true, false, false
	flushLiteral := func() {
		if literal != "" {
			terms = append(terms, strconv.Quote(literal))
			literal = ""
		}
	}
	for _, part := range p.parts {
		switch {
		case part.index:
			paired = paired && !trailing && len(indices) < 2
			indices = append(indices, part.expr)
			literal += "/"
			flushLiteral()
			terms = append(terms, "strconv.Itoa("+part.expr+")")
		case part.expr != "":
			paired = false
			mapPath = true
			flushLiteral()
			terms = append(terms, part.expr)
		default:
			if len(indices) == 0 {
				prefix += part.literal
			} else {
				suffix += part.literal
				trailing = true
			}
			literal += part.literal
		}
	}
	flushLiteral()
	if paired && len(indices) == 2 {
		return fmt.Sprintf("velo.PointerIndexPair(%q, %q, %s, %s)", prefix+"/", suffix, indices[0], indices[1])
	}
	if len(indices) > 0 {
		g.needsIndex = true
	}
	if mapPath {
		return "velo.JoinPointerPath(" + strings.Join(terms, ",") + ")"
	}
	if len(terms) == 0 {
		return `""`
	}
	return strings.Join(terms, "+")
}
