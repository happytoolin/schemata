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
	var prefix, suffix string
	var indices, terms []string
	keys := 0
	paired, trailing := true, false
	for _, part := range p.parts {
		switch {
		case part.index:
			paired = paired && !trailing && len(indices) < 2
			indices = append(indices, part.expr)
			terms = append(terms, `"/"`, "strconv.Itoa("+part.expr+")")
		case part.expr != "":
			paired = false
			keys++
			terms = append(terms, part.expr)
		default:
			if len(indices) == 0 {
				prefix += part.literal
			} else {
				suffix += part.literal
				trailing = true
			}
			terms = append(terms, strconv.Quote(part.literal))
		}
	}
	if paired && len(indices) == 2 {
		return fmt.Sprintf("velo.PointerIndexPair(%q, %q, %s, %s)", prefix+"/", suffix, indices[0], indices[1])
	}
	if len(indices) > 0 {
		g.needsIndex = true
	}
	if g.mode == "AppendIssues" && keys >= 2 && len(indices) == 0 && p.cache == "" {
		return "velo.ReuseIssuePath(dst, " + strings.Join(terms, ", ") + ")"
	}
	if len(terms) == 0 {
		return `""`
	}
	return strings.Join(terms, "+")
}
