package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type captureBuilder struct {
	types       map[string]string
	models      map[string]string
	methods     map[string]upstreamMethods
	imports     map[string]bool
	prefix      string
	definitions []string
	needsTime   bool
	maps        bool
	times       bool
	timeOrigin  string
	// private keeps the rules of unexported fields.
	private bool
	// valuerTypes are the upstream types that the capture registers with
	// ValidateValuerType. valuers are their local types.
	valuerTypes []string
	valuers     map[string]bool
	// port is the custom validator of the capture. local holds the local
	// names of each upstream struct type, for the parameter of its function.
	port  funcPort
	local map[string][]string
}

// testTempDir matches the start of a quoted path in a directory that
// t.TempDir created: the test name with a random number, then 001.
var testTempDir = regexp.MustCompile(`^"[^"]*/Test[^/"]*/\d{3}/`)

// typeRef stands for the name of a recursive struct type until its
// definition is complete. Go source never contains the NUL byte.
func typeRef(goType string) string { return "\x00" + goType + "\x00" }

// addLocal records name as a local type of the upstream type typ.
func (b *captureBuilder) addLocal(typ, name string) {
	if b.local == nil {
		b.local = map[string][]string{}
	}
	if !slices.Contains(b.local[typ], name) {
		b.local[typ] = append(b.local[typ], name)
	}
}

func (b *captureBuilder) render(n capturedNode) (value, error) {
	if n.Reason != "" {
		return value{}, fmt.Errorf("%s: %s", n.Type, n.Reason)
	}
	if n.Ref {
		return value{kind: typeRef(n.Type)}, nil
	}
	if n.Named {
		// go-playground checks the kind of a named type, so a local type with
		// the same underlying type behaves the same.
		u := n
		u.Named = false
		if u.Kind == "time" {
			u.Type = "time.Time"
		}
		v, err := b.render(u)
		if err != nil {
			return value{}, err
		}
		key := "named:" + n.Type + "=" + v.kind
		name, exists := b.types[key]
		if !exists {
			name = b.prefix + strconv.Itoa(len(b.types))
			b.types[key] = name
			b.definitions = append(b.definitions, "type "+name+" "+v.kind+"\n")
		}
		b.addLocal(n.Type, name)
		return value{name, name + "(" + v.expr + ")"}, nil
	}
	if n.Type == "time.Duration" {
		b.needsTime = true
		return value{"time.Duration", "time.Duration(" + n.Literal + ")"}, nil
	}
	if n.Kind == "time" && n.Type == "time.Time" {
		b.needsTime, b.times = true, true
		expr := n.Literal
		if b.timeOrigin != "" {
			expr = "replayTime(" + expr + "," + b.timeOrigin + ")"
		}
		return value{"time.Time", expr}, nil
	}
	switch n.Kind {
	case "interface":
		// The capture records a non-nil interface as its dynamic value.
		if n.Type != "interface {}" || !n.Nil {
			return value{}, fmt.Errorf("unsupported interface type %s", n.Type)
		}
		return value{"any", "nil"}, nil
	case "string":
		// The upstream tests create files in t.TempDir. The replay creates
		// the same files in testdata/tmp.
		literal := testTempDir.ReplaceAllString(n.Literal, `"testdata/tmp/`)
		return value{"string", "string(" + literal + ")"}, nil
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "bool":
		return value{n.Kind, n.Kind + "(" + n.Literal + ")"}, nil
	case "complex64", "complex128":
		// Velo rejects complex fields, so the value only needs to compile.
		return value{n.Kind, n.Kind + n.Literal}, nil
	case "ptr", "pointer", "slice", "array":
		if n.Element == nil {
			return value{}, errors.New("missing element type")
		}
		e, err := b.render(*n.Element)
		if err != nil {
			return value{}, err
		}
		kind := "*" + e.kind
		switch n.Kind {
		case "slice":
			kind = "[]" + e.kind
		case "array":
			// The capture records every element, so its count is the length.
			kind = "[" + strconv.Itoa(len(n.Elements)) + "]" + e.kind
		}
		if n.Nil {
			return value{kind, "(" + kind + ")(nil)"}, nil
		}
		if n.Kind == "ptr" || n.Kind == "pointer" {
			return value{kind, "new(" + e.expr + ")"}, nil
		}
		var values []string
		for _, child := range n.Elements {
			v, err := b.render(child)
			if err != nil {
				return value{}, err
			}
			if e.kind != "any" && v.kind != e.kind {
				return value{}, errors.New("heterogeneous slice")
			}
			values = append(values, v.expr)
		}
		return value{kind, kind + "{" + strings.Join(values, ",") + "}"}, nil
	case "struct":
		var fields, values []string
		for _, f := range n.Fields {
			if f.Embedded {
				return value{}, errors.New("embedded fields are not supported")
			}
			if f.Tag == "-" && !f.KeepType {
				fields = append(fields, f.Name+" any `velo:\"-\" validate:\"-\"`")
				continue
			}
			v, err := b.render(f.Value)
			if err != nil {
				return value{}, err
			}
			validate := b.port.validateTag(f.Tag)
			if f.Unexported && !b.private {
				// go-playground and JSON ignore the field, so it has no Velo rules.
				fields = append(fields, fmt.Sprintf("%s %s `validate:%q velo:\"-\"`", f.Name, v.kind, validate))
				values = append(values, f.Name+":"+v.expr)
				continue
			}
			tag := ""
			if f.Tag != "" {
				tag, err = translate(validate, false)
				if err != nil {
					return value{}, err
				}
				tag = b.port.veloTag(tag)
			}
			if f.Unexported {
				// A velo tag, even an empty one, selects the field for checks.
				// JSON ignores the field, so it has no JSON name.
				fields = append(fields, fmt.Sprintf("%s %s `validate:%q velo:%q`", f.Name, v.kind, validate, tag))
				values = append(values, f.Name+":"+v.expr)
				continue
			}
			jsonName, _, _ := strings.Cut(f.JSON, ",")
			if jsonName == "" {
				jsonName = f.Name
			}
			if _, ok := b.methods[n.Type]; ok && f.Tag == "" {
				// Without a velo tag, velogen does not select the type, so its
				// copied methods cannot collide with generated methods.
				fields = append(fields, fmt.Sprintf("%s %s `json:%q validate:%q`", f.Name, v.kind, jsonName, validate))
			} else {
				fields = append(fields, fmt.Sprintf("%s %s `json:%q validate:%q velo:%q`", f.Name, v.kind, jsonName, validate, tag))
			}
			values = append(values, f.Name+":"+v.expr)
		}
		body := strings.Join(fields, ";")
		key := body
		methods, hasMethods := b.methods[n.Type]
		if hasMethods {
			// The methods belong to this type, so it stays distinct.
			key = n.Type + methods.variant + "|" + key
		}
		name, exists := b.types[key]
		if !exists {
			name = b.prefix + strconv.Itoa(len(b.types))
			b.types[key] = name
			b.definitions = append(b.definitions, "type "+name+" struct {"+body+"}\n")
			if slices.Contains(b.valuerTypes, n.Type) {
				b.valuers[name] = true
			}
			if hasMethods {
				b.definitions = append(b.definitions, strings.ReplaceAll(methods.source, methodReceiver, name))
				for _, path := range methods.imports {
					if b.imports == nil {
						b.imports = map[string]bool{}
					}
					b.imports[path] = true
				}
			}
		}
		b.addLocal(n.Type, name)
		// The fields can refer to this type before it has a name.
		ref := typeRef(n.Type)
		for i := range b.definitions {
			b.definitions[i] = strings.ReplaceAll(b.definitions[i], ref, name)
		}
		return value{name, strings.ReplaceAll(name+"{"+strings.Join(values, ",")+"}", ref, name)}, nil
	case "map":
		b.maps = true
		if n.Key == nil || n.Element == nil {
			return value{}, errors.New("missing map key or value type")
		}
		key, err := b.render(*n.Key)
		if err != nil {
			return value{}, err
		}
		element, err := b.render(*n.Element)
		if err != nil {
			return value{}, err
		}
		kind := "map[" + key.kind + "]" + element.kind
		if n.Nil {
			return value{kind, "(" + kind + ")(nil)"}, nil
		}
		var entries []string
		for _, entry := range n.Entries {
			k, err := b.render(entry.Key)
			if err != nil {
				return value{}, err
			}
			v, err := b.render(entry.Value)
			if err != nil {
				return value{}, err
			}
			if k.kind != key.kind || element.kind != "any" && v.kind != element.kind {
				return value{}, errors.New("map entries must preserve their declared key and value types")
			}
			entries = append(entries, k.expr+":"+v.expr)
		}
		return value{kind, kind + "{" + strings.Join(entries, ",") + "}"}, nil
	case "chan", "func":
		// Velo rejects these types, so the value is only a placeholder.
		if n.Kind == "chan" && !n.Nil {
			return value{n.Type, "make(" + n.Type + ")"}, nil
		}
		return value{n.Type, "(" + n.Type + ")(nil)"}, nil
	default:
		return value{}, fmt.Errorf("unsupported captured type %s", n.Type)
	}
}
