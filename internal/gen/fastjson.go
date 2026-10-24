package gen

import (
	"go/ast"
	"strconv"
)

// fastJSONKind limits the specialized decoder to plain scalar fields. The
// standard decoder handles every other supported model and JSON tag option.
func fastJSONKind(t ast.Expr) (name string, pointer, ok bool) {
	if p, isPointer := t.(*ast.StarExpr); isPointer {
		t, pointer = p.X, true
	}
	id, ok := t.(*ast.Ident)
	if !ok || !scalarKind(id.Name) {
		return "", false, false
	}
	return id.Name, pointer, true
}

func fastJSONModel(m model) bool {
	if len(m.fields) == 0 || len(m.fields) > 64 {
		return false
	}
	for _, f := range m.fields {
		if !f.fastJSON || f.unexported {
			return false
		}
		for _, c := range f.jsonName {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
				return false
			}
		}
		if _, _, ok := fastJSONKind(f.typ); !ok {
			return false
		}
	}
	return true
}

func (g *generator) emitDecodeJSON(name string, m model) {
	fast := fastJSONModel(m)
	ordered := fast && len(m.fields) >= 5
	g.line("// DecodeJSON replaces the model after strict JSON decoding succeeds.")
	g.line("// It rejects unknown members and leaves the model unchanged on error.")
	g.line("func (v *%s) DecodeJSON(body []byte) error {", name)
	g.line("if v == nil { return velo.Issue{Rule: \"required\"} }")
	if fast {
		g.line("if len(body) <= 1024 {")
		g.line("var decoded %s", name)
		g.line("if veloJSONDecode%s(body, &decoded) { *v = decoded; return nil }", name)
		g.line("}")
	}
	g.line("previous := *v")
	g.line("*v = %s{}", name)
	options := "veloJSON.RejectUnknownMembers(true)"
	if g.durationJSON {
		g.needsDurationJSON = true
		options += ", veloJSONOptions.FormatDurationAsNano(true)"
	}
	g.line("if err := veloJSON.Unmarshal(body, v, %s); err != nil { *v = previous; return err }", options)
	g.line("return nil")
	g.line("}")
	if !fast {
		return
	}
	g.needsFastJSON = true
	g.line("func veloJSONDecode%s(body []byte, dst *%s) bool {", name, name)
	g.line("p := veloJSONScanner{src: string(body)}")
	if ordered {
		g.line("if veloJSONDecodeOrdered%s(&p, dst) { return true }", name)
		g.line("p.pos = 0")
		g.line("*dst = %s{}", name)
	}
	g.line("if !p.take('{') { return false }")
	g.line("if p.take('}') { return p.end() }")
	g.line("var seen uint64")
	g.line("for {")
	g.line("name, ok := p.name()")
	g.line("if !ok { return false }")
	g.line("switch name {")
	for i, f := range m.fields {
		g.line("case %s:", strconv.Quote(f.jsonName))
		g.line("if seen & (uint64(1) << %d) != 0 { return false }", i)
		g.line("seen |= uint64(1) << %d", i)
		g.emitFastJSONValue(f)
	}
	g.line("default: return false")
	g.line("}")
	g.line("switch p.separator() {")
	g.line("case ',': continue")
	g.line("case '}': return p.end()")
	g.line("default: return false")
	g.line("}")
	g.line("}")
	g.line("}")
	if !ordered {
		return
	}
	g.line("func veloJSONDecodeOrdered%s(p *veloJSONScanner, dst *%s) bool {", name, name)
	g.line("if !p.take('{') { return false }")
	for i, f := range m.fields {
		if i > 0 {
			g.line("if !p.take(',') { return false }")
		}
		g.line("if !p.field(%s) { return false }", strconv.Quote(f.jsonName))
		g.emitFastJSONValue(f)
	}
	g.line("return p.take('}') && p.end()")
	g.line("}")
}

func (g *generator) emitFastJSONValue(f field) {
	kind, pointer, _ := fastJSONKind(f.typ)
	g.line("if !p.null() {")
	switch kind {
	case "string":
		g.line("value, ok := p.string()")
		g.line("if !ok { return false }")
	case "bool":
		g.line("value, ok := p.boolean()")
		g.line("if !ok { return false }")
	case "int", "int64", "uint64", "float64":
		g.needsFastNumber = true
		g.line("raw, ok := p.number()")
		g.line("if !ok { return false }")
		switch kind {
		case "int":
			g.line("parsed, err := strconv.ParseInt(raw, 10, 0)")
			g.line("if err != nil { return false }")
			g.line("value := int(parsed)")
		case "int64":
			g.line("value, err := strconv.ParseInt(raw, 10, 64)")
			g.line("if err != nil { return false }")
		case "uint64":
			g.line("value, err := strconv.ParseUint(raw, 10, 64)")
			g.line("if err != nil { return false }")
		case "float64":
			g.line("value, err := strconv.ParseFloat(raw, 64)")
			g.line("if err != nil { return false }")
		}
	}
	if pointer {
		g.line("dst.%s = new(value)", f.name)
	} else {
		g.line("dst.%s = value", f.name)
	}
	g.line("}")
}

// This code is emitted once per package with at least one fast scalar model.
// It accepts only a simple, exact JSON form. The generated method calls
// encoding/json/v2 for every other input, including escaped strings and names.
const fastJSONSource = `
type veloJSONScanner struct {
	src string
	pos int
}

func (p *veloJSONScanner) space() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\n', '\r', '\t':
			p.pos++
		default:
			return
		}
	}
}

func (p *veloJSONScanner) take(c byte) bool {
	p.space()
	if p.pos >= len(p.src) || p.src[p.pos] != c { return false }
	p.pos++
	return true
}

func (p *veloJSONScanner) end() bool {
	p.space()
	return p.pos == len(p.src)
}

func (p *veloJSONScanner) string() (string, bool) {
	if p.pos >= len(p.src) || p.src[p.pos] != '"' { return "", false }
	p.pos++
	start := p.pos
	end := strings.IndexByte(p.src[start:], '"')
	if end < 0 { return "", false }
	end += start
	ASCII := true
	for i := start; i < end; i++ {
		c := p.src[i]
		if c == '\\' || c < 0x20 { return "", false }
		if c >= 0x80 { ASCII = false }
	}
	p.pos = end + 1
	value := p.src[start:end]
	return value, ASCII || utf8.ValidString(value)
}

func (p *veloJSONScanner) name() (string, bool) {
	p.space()
	name, ok := p.string()
	return name, ok && p.take(':')
}

func (p *veloJSONScanner) field(name string) bool {
	p.space()
	if len(p.src)-p.pos < len(name)+2 || p.src[p.pos] != '"' { return false }
	start := p.pos + 1
	if p.src[start:start+len(name)] != name || p.src[start+len(name)] != '"' { return false }
	p.pos = start + len(name) + 1
	return p.take(':')
}

func (p *veloJSONScanner) separator() byte {
	p.space()
	if p.pos >= len(p.src) { return 0 }
	c := p.src[p.pos]
	if c != ',' && c != '}' { return 0 }
	p.pos++
	return c
}

func (p *veloJSONScanner) null() bool {
	p.space()
	if len(p.src)-p.pos < 4 || p.src[p.pos:p.pos+4] != "null" { return false }
	p.pos += 4
	return true
}

func (p *veloJSONScanner) boolean() (bool, bool) {
	if len(p.src)-p.pos >= 4 && p.src[p.pos:p.pos+4] == "true" {
		p.pos += 4
		return true, true
	}
	if len(p.src)-p.pos >= 5 && p.src[p.pos:p.pos+5] == "false" {
		p.pos += 5
		return false, true
	}
	return false, false
}

func (p *veloJSONScanner) number() (string, bool) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' { p.pos++ }
	if p.pos >= len(p.src) { return "", false }
	if p.src[p.pos] == '0' {
		p.pos++
		if p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' { return "", false }
	} else {
		if p.src[p.pos] < '1' || p.src[p.pos] > '9' { return "", false }
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' { p.pos++ }
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		digits := p.pos
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' { p.pos++ }
		if p.pos == digits { return "", false }
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') { p.pos++ }
		digits := p.pos
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' { p.pos++ }
		if p.pos == digits { return "", false }
	}
	return p.src[start:p.pos], true
}
`
