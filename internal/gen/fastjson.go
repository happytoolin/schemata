package gen

import (
	_ "embed"
	"go/ast"
	"strconv"
	"strings"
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

// jsonMethods are the methods that encoding/json/v2 calls to decode a value.
var jsonMethods = []string{"UnmarshalJSON", "UnmarshalJSONFrom", "UnmarshalText"}

// fastJSONModel reports whether the scanner can decode model name exactly as
// encoding/json/v2 does.
func (g *generator) fastJSONModel(name string, m model) bool {
	if len(m.fields) == 0 || len(m.fields) > 64 {
		return false
	}
	for _, method := range jsonMethods {
		if _, ok := g.methods[name+"."+method]; ok {
			return false
		}
	}
	// An embedded field can promote a JSON method, even when the model
	// skips its checks.
	for _, f := range m.contextFields {
		if f.embedded {
			return false
		}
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
	fast := g.fastJSONModel(name, m)
	ordered := fast && len(m.fields) >= 5
	g.line("")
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
		options += ", veloJSONOptions.FormatDurationAsNano(true)"
	}
	g.line("if err := veloJSON.Unmarshal(body, v, %s); err != nil { *v = previous; return err }", options)
	g.line("return nil")
	g.line("}")
	if !fast {
		return
	}
	g.fastJSON = true
	g.line("")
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
	g.line("")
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

// scannerFile is the source of the fast JSON scanner. The generator emits the
// code after scannerMarker once per package with at least one fast scalar model.
//
//go:embed fastjson/scanner.go
var scannerFile string

const scannerMarker = "// velogen copies the code after this line.\n"

// fastJSONSource is the scanner code that the generator emits.
var fastJSONSource = func() string {
	_, code, ok := strings.Cut(scannerFile, scannerMarker)
	if !ok {
		panic("fastjson/scanner.go has no copy marker")
	}
	return "\n" + code
}()
