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

func (g *generator) pathExpression(p pointerPath) string {
	x := p.expression()
	if x.paired && len(x.indices) == 2 {
		return fmt.Sprintf("velo.PointerIndexPair(%q, %q, %s, %s)", x.prefix+"/", x.suffix, x.indices[0], x.indices[1])
	}
	if len(x.indices) > 0 {
		g.needsIndex = true
	}
	if len(x.terms) == 0 {
		return `""`
	}
	return strings.Join(x.terms, "+")
}

func (g *generator) cachedIssuePath(p pointerPath, expr string) string {
	if p.cache != "" {
		return expr
	}
	x := p.expression()
	if x.paired && len(x.indices) == 2 {
		g.line("var veloIssuePath string")
		g.line("if len(dst) < cap(dst) && uint(%s) < 10 && uint(%s) < 10 {", x.indices[0], x.indices[1])
		g.line("veloIssuePath = velo.ReusePointerIndexPair(dst, %q, %q, %s, %s)", x.prefix+"/", x.suffix, x.indices[0], x.indices[1])
		g.line("} else { veloIssuePath = %s }", expr)
		return "veloIssuePath"
	}
	keys := 0
	for _, part := range p.parts {
		if part.index {
			return expr
		}
		if part.expr != "" {
			keys++
		}
	}
	if keys < 2 {
		return expr
	}
	var terms []string
	literal := ""
	key := 0
	for _, part := range p.parts {
		if part.expr == "" {
			literal += part.literal
			continue
		}
		if literal != "" {
			terms = append(terms, strconv.Quote(literal))
			literal = ""
		}
		name := fmt.Sprintf("veloIssuePart%d", key)
		g.line("%s := %s", name, part.expr)
		terms = append(terms, name)
		key++
	}
	if literal != "" {
		terms = append(terms, strconv.Quote(literal))
	}
	g.line("var veloIssuePath string")
	g.line("if len(dst) < cap(dst) { veloIssuePath = velo.CachedIssuePath(dst, %s) }", strings.Join(terms, ", "))
	g.line("if veloIssuePath == \"\" { veloIssuePath = %s }", strings.Join(terms, "+"))
	return "veloIssuePath"
}
