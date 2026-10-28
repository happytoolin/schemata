package gen

import (
	_ "embed"
	"fmt"
	"go/ast"
	"slices"
	"strconv"
	"strings"
)

// jsonType is a field type that the fast JSON scanner decodes: a scalar, a
// struct, a pointer to either, or a slice of either.
type jsonType struct {
	// scalar is the kind of a scalar, or empty.
	scalar string
	// model is the models key of a struct, or empty.
	model   string
	pointer bool
	// elem is the element type of a slice, or nil.
	elem *jsonType
}

// jsonMethods are the methods that encoding/json/v2 calls to decode a value.
var jsonMethods = []string{"UnmarshalJSON", "UnmarshalJSONFrom", "UnmarshalText"}

// fastJSONLimit bounds the fields of a model and its nested models, because
// the generated code expands each nested model in place.
const fastJSONLimit = 256

// fastJSONFields returns the number of fields that the scanner decodes for the
// model with models key name, including its nested models. It returns -1 when
// the scanner cannot decode the model exactly as encoding/json/v2 does.
// visiting holds the enclosing models.
func (g *generator) fastJSONFields(name string, visiting []string) int {
	m, ok := g.models[name]
	if !ok || !g.fastJSONModel(name, m, visiting) {
		return -1
	}
	visiting = append(visiting, name)
	total := 0
	for _, f := range m.fields {
		if !f.fastJSON || f.unexported || !plainJSONName(f.jsonName) {
			return -1
		}
		_, n := g.fastJSONType(f.typ, m, visiting)
		if n < 0 {
			return -1
		}
		total += 1 + n
		if total > fastJSONLimit {
			return -1
		}
	}
	return total
}

// fastJSONModel reports whether the scanner can decode the model m with
// models key name, apart from the types of its fields.
func (g *generator) fastJSONModel(name string, m model, visiting []string) bool {
	if m.err != nil || len(m.fields) == 0 || len(m.fields) > 64 || slices.Contains(visiting, name) {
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
	return true
}

// plainJSONName reports whether a JSON name holds only ASCII letters and
// digits, '_', and '-'.
func plainJSONName(name string) bool {
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// fastJSONType returns the decoding of the field type t of model m and the
// number of fields of its nested models. The number is -1 when the standard
// decoder must handle the type.
func (g *generator) fastJSONType(t ast.Expr, m model, visiting []string) (j jsonType, nestedFields int) {
	if s, ok := t.(*ast.ArrayType); ok {
		if s.Len != nil {
			return j, -1
		}
		elem, n := g.fastJSONType(s.Elt, m, visiting)
		if elem.pointer || elem.elem != nil {
			return j, -1
		}
		return jsonType{elem: &elem}, n
	}
	if p, ok := t.(*ast.StarExpr); ok {
		t, j.pointer = p.X, true
	}
	switch t := t.(type) {
	case *ast.Ident:
		switch t.Name {
		case "string", "bool", "int", "int64", "uint64", "float64":
			j.scalar = t.Name
			return j, 0
		}
		j.model = m.scope + t.Name
	case *ast.SelectorExpr:
		j.model = g.importedModel(t, m)
	}
	if j.model == "" {
		return j, -1
	}
	return j, g.fastJSONFields(j.model, visiting)
}

// importedModel returns the models key of the imported struct t of model m,
// or empty.
func (g *generator) importedModel(t *ast.SelectorExpr, m model) string {
	alias, ok := t.X.(*ast.Ident)
	if !ok {
		return ""
	}
	for _, imp := range m.imports {
		if imp.Name != nil && imp.Name.Name != alias.Name {
			continue
		}
		path, err := strconv.Unquote(imp.Path.Value)
		// The time types have JSON methods.
		if err != nil || path == "time" {
			continue
		}
		pkg, err := g.loadPackage(path)
		if err != nil {
			return ""
		}
		if imp.Name == nil && pkg.name != alias.Name {
			continue
		}
		return path + "." + t.Sel.Name
	}
	return ""
}

func (g *generator) emitDecodeJSON(name string, m model) {
	fast := g.fastJSONFields(name, nil) >= 0
	ordered := fast && len(m.fields) >= 5
	g.line("")
	g.line("// DecodeJSON replaces the model after strict JSON decoding succeeds.")
	g.line("// It rejects unknown members and leaves the model unchanged on error.")
	g.line("func (v *%s) DecodeJSON(body []byte) error {", name)
	g.line("if v == nil { return velo.Issue{Rule: \"required\"} }")
	if fast {
		g.line("if len(body) <= 4096 {")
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
	g.emitFastJSONObject(name, "dst", 0)
	g.line("return p.end()")
	g.line("}")
	if !ordered {
		return
	}
	g.line("")
	g.line("func veloJSONDecodeOrdered%s(p *veloJSONScanner, dst *%s) bool {", name, name)
	g.line("if !p.take('{') { return false }")
	boxes := g.emitFastJSONBox(m, 0)
	for i, f := range m.fields {
		if i > 0 {
			g.line("if !p.take(',') { return false }")
		}
		g.line("if name, ok := p.key(%d); !ok || name != %s { return false }", len(f.jsonName), strconv.Quote(f.jsonName))
		t, _ := g.fastJSONType(f.typ, m, nil)
		g.emitFastJSONValue(t, "dst."+f.name, 0, boxes[i])
	}
	g.line("return p.take('}') && p.end()")
	g.line("}")
}

// emitFastJSONObject emits the code that decodes an object into the struct
// dst of model name. Members can come in any order. depth numbers the
// variables of nested objects and arrays.
func (g *generator) emitFastJSONObject(name, dst string, depth int) {
	m := g.models[name]
	more, seen := numbered("more", depth), numbered("seen", depth)
	g.line("%s, ok := p.open('{', '}')", more)
	g.line("if !ok { return false }")
	g.line("var %s uint64", seen)
	boxes := g.emitFastJSONBox(m, depth)
	g.line("for %s {", more)
	g.line("name, ok := p.name()")
	g.line("if !ok { return false }")
	g.line("switch name {")
	for i, f := range m.fields {
		g.line("case %s:", strconv.Quote(f.jsonName))
		g.line("if %s & (uint64(1) << %d) != 0 { return false }", seen, i)
		g.line("%s |= uint64(1) << %d", seen, i)
		t, _ := g.fastJSONType(f.typ, m, nil)
		g.emitFastJSONValue(t, dst+"."+f.name, depth, boxes[i])
	}
	g.line("default: return false")
	g.line("}")
	g.line("if %s, ok = p.next('}'); !ok { return false }", more)
	g.line("}")
}

// emitFastJSONBox declares one box for the scalar pointer fields of model m
// when it has two or more, so that the fields share one allocation. It
// returns the box field of each such field, or empty.
func (g *generator) emitFastJSONBox(m model, depth int) []string {
	box := numbered("box", depth)
	boxes := make([]string, len(m.fields))
	var fields []string
	for i, f := range m.fields {
		if t, _ := g.fastJSONType(f.typ, m, nil); t.pointer && t.scalar != "" {
			boxes[i] = box + "." + f.name
			fields = append(fields, f.name+" "+t.scalar)
		}
	}
	if len(fields) < 2 {
		return make([]string, len(m.fields))
	}
	g.line("var %s *struct{ %s }", box, strings.Join(fields, "; "))
	return boxes
}

// emitFastJSONValue emits the code that decodes one JSON value into dst. A
// JSON null leaves the zero value. A pointer with a box field points into the
// box.
func (g *generator) emitFastJSONValue(t jsonType, dst string, depth int, box string) {
	g.line("if !p.null() {")
	switch {
	case t.elem != nil:
		depth++
		more, item := numbered("more", depth), numbered("item", depth)
		g.line("%s, ok := p.open('[', ']')", more)
		g.line("if !ok { return false }")
		g.line("if !%s { veloJSONEmpty(&%s) }", more, dst)
		g.line("for %s {", more)
		g.line("%s := veloJSONAppend(&%s)", item, dst)
		if t.elem.model != "" {
			g.emitFastJSONValue(*t.elem, item, depth, "")
		} else {
			g.emitFastJSONValue(*t.elem, "*"+item, depth, "")
		}
		g.line("if %s, ok = p.next(']'); !ok { return false }", more)
		g.line("}")
	case t.model != "":
		if t.pointer {
			g.line("veloJSONNew(&%s)", dst)
		}
		g.emitFastJSONObject(t.model, dst, depth+1)
	default:
		g.emitFastJSONScalar(t.scalar)
		switch {
		case box != "":
			name, field, _ := strings.Cut(box, ".")
			g.line("veloJSONBox(&%s).%s = value", name, field)
			g.line("%s = &%s", dst, box)
		case t.pointer:
			g.line("%s = new(value)", dst)
		default:
			g.line("%s = value", dst)
		}
	}
	g.line("}")
}

// emitFastJSONScalar emits the code that reads a scalar of kind into value.
func (g *generator) emitFastJSONScalar(kind string) {
	switch kind {
	case "string":
		g.line("value, ok := p.string()")
		g.line("if !ok { return false }")
	case "bool":
		g.line("value, ok := p.boolean()")
		g.line("if !ok { return false }")
	case "int", "int64", "uint64", "float64":
		switch kind {
		case "int":
			g.line("parsed, ok := p.int64()")
			g.line("if !ok || int64(int(parsed)) != parsed { return false }")
			g.line("value := int(parsed)")
		case "int64":
			g.line("value, ok := p.int64()")
			g.line("if !ok { return false }")
		case "uint64":
			g.line("value, negative, ok := p.integer()")
			g.line("if !ok || negative { return false }")
		case "float64":
			g.line("raw, ok := p.number()")
			g.line("if !ok { return false }")
			g.line("value, err := strconv.ParseFloat(raw, 64)")
			g.line("if err != nil { return false }")
		}
	}
}

// numbered returns name for the root object and name with depth otherwise.
func numbered(name string, depth int) string {
	if depth == 0 {
		return name
	}
	return fmt.Sprint(name, depth)
}

// scannerFile is the source of the fast JSON scanner. The generator emits the
// code after scannerMarker once per package with at least one fast model.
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
