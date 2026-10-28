// Package schemamodel translates a JSON Schema into Go types with velo tags.
// It translates a schema only when each keyword has an exact rule, and it
// finds the instances that the model cannot read as the schema does.
// TestSchemaModels and FuzzSchemaModels use it to compare the generated code
// with the jsonschema package.
package schemamodel

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// Kind is the JSON type of a position.
type Kind int

const (
	Any Kind = iota
	String
	Integer
	Number
	Bool
	Array
	Struct
	Map
)

// Node is one position of a translated schema.
type Node struct {
	Kind Kind
	// Strict is true when the schema rejects each instance of another type:
	// it has "type", "enum", or "const". Otherwise the schema accepts each
	// instance of another type, which the model cannot decode.
	Strict bool
	Rules  []string
	// Bounds are the exact numeric bounds of a Number. The model compares
	// float64 values.
	Bounds []*big.Rat
	Unique bool
	Items  *Node // The elements of an Array.
	Values *Node // The member values of a Map.
	Fields []Field
	Open   bool // A Struct that allows other members.
}

// Field is one member of a Struct.
type Field struct {
	Name     string
	Required bool
	Node     *Node
}

// SkipError tells why a schema has no exact model.
type SkipError struct{ Reason string }

func (e SkipError) Error() string { return e.Reason }

func skip(format string, args ...any) error { return SkipError{fmt.Sprintf(format, args...)} }

// The dialects that Translate accepts.
const (
	Draft2020 = "https://json-schema.org/draft/2020-12/schema"
	Draft7    = "http://json-schema.org/draft-07/schema"
)

// annotations have no effect on the result.
var annotations = map[string]bool{
	"title": true, "description": true, "default": true, "examples": true,
	"$comment": true, "deprecated": true, "readOnly": true, "writeOnly": true,
}

// keywordKinds are the assertions of one type. The other types ignore them.
var keywordKinds = map[string]Kind{
	"minLength": String, "maxLength": String,
	"minimum": Number, "maximum": Number, "exclusiveMinimum": Number, "exclusiveMaximum": Number,
	"items": Array, "minItems": Array, "maxItems": Array, "uniqueItems": Array,
	"properties": Struct, "required": Struct, "additionalProperties": Struct,
	"minProperties": Struct, "maxProperties": Struct,
}

// Translate returns the model of schema, or a SkipError.
func Translate(schema []byte, dialect string) (*Node, error) {
	if dialect != Draft2020 && dialect != Draft7 {
		return nil, fmt.Errorf("unknown dialect %q", dialect)
	}
	v := jsontext.Value(bytes.Clone(schema))
	if err := v.Compact(); err != nil {
		return nil, err
	}
	return translateValue(v, dialect, true)
}

func translateValue(raw jsontext.Value, dialect string, root bool) (*Node, error) {
	switch raw.Kind() {
	case 't':
		return &Node{}, nil
	case 'f':
		return nil, skip("false schema")
	case '{':
	default:
		return nil, errors.New("schema is not an object")
	}
	var keywords map[string]jsontext.Value
	if err := json.Unmarshal(raw, &keywords); err != nil {
		return nil, err
	}
	if err := checkKeywords(keywords, dialect, root); err != nil {
		return nil, err
	}
	n := &Node{}
	if err := n.setKind(keywords); err != nil || n.Kind == Any {
		return n, err
	}
	if err := n.values(keywords); err != nil {
		return nil, err
	}
	var err error
	switch n.Kind {
	case String:
		err = n.counts(keywords, "minLength", "maxLength")
	case Integer, Number:
		err = n.bounds(keywords)
	case Array:
		err = n.array(keywords, dialect)
	case Struct:
		err = n.object(keywords, dialect)
	}
	return n, err
}

// checkKeywords returns a SkipError when a keyword has no exact rule. The
// first such keyword in sorted order gives the reason of the skip. root is
// true for the root schema, which can have "$schema".
func checkKeywords(keywords map[string]jsontext.Value, dialect string, root bool) error {
	for _, name := range slices.Sorted(maps.Keys(keywords)) {
		v := keywords[name]
		_, typed := keywordKinds[name]
		switch {
		case typed || annotations[name] || name == "type" || name == "enum" || name == "const":
		case name == "format" && dialect == Draft2020:
			// In 2020-12, format is an annotation by default.
		case name == "$schema" && root:
			var uri string
			if json.Unmarshal(v, &uri) != nil || strings.TrimSuffix(uri, "#") != dialect {
				return skip("$schema of another dialect")
			}
		default:
			return skip("keyword %s", name)
		}
	}
	return nil
}

// setKind finds the type of the position: from "type", from the values of
// "enum" and "const", or from the other keywords.
func (n *Node) setKind(keywords map[string]jsontext.Value) error {
	if t, ok := keywords["type"]; ok {
		var name string
		if json.Unmarshal(t, &name) != nil {
			return skip("type list")
		}
		kind, ok := map[string]Kind{"string": String, "integer": Integer, "number": Number, "boolean": Bool, "array": Array, "object": Struct}[name]
		if !ok {
			return skip("type %s", name)
		}
		n.Kind, n.Strict = kind, true
		return nil
	}
	values, err := enumValues(keywords)
	if err != nil {
		return err
	}
	if len(values) > 0 {
		// A value of another type fails "enum" and "const".
		kind, err := enumKind(values)
		if err != nil {
			return err
		}
		n.Kind, n.Strict = kind, true
		return nil
	}
	found := false
	for name := range keywords {
		if kind, ok := keywordKinds[name]; ok {
			if found && kind != n.Kind {
				return skip("keywords of two types")
			}
			n.Kind, found = kind, true
		}
	}
	return nil
}

// enumKind returns the one kind of the values of "enum" and "const". An
// integer and another number give Number.
func enumKind(values []jsontext.Value) (Kind, error) {
	kind := valueKind(values[0])
	for _, v := range values[1:] {
		switch k := valueKind(v); {
		case k == kind:
		case k == Number && kind == Integer, k == Integer && kind == Number:
			kind = Number
		default:
			return Any, skip("enum of two types")
		}
	}
	if kind == Any {
		return Any, skip("enum of null, arrays, or objects")
	}
	return kind, nil
}

// enumValues returns the values of "enum" and "const".
func enumValues(keywords map[string]jsontext.Value) ([]jsontext.Value, error) {
	var values []jsontext.Value
	if v, ok := keywords["enum"]; ok {
		if json.Unmarshal(v, &values) != nil {
			return nil, skip("enum that is not a list")
		}
		if len(values) == 0 {
			return nil, skip("empty enum")
		}
	}
	if v, ok := keywords["const"]; ok {
		values = append(values, v)
	}
	return values, nil
}

// valueKind returns the kind of a JSON value, Integer for an integral number,
// and Any for null, arrays, and objects.
func valueKind(v jsontext.Value) Kind {
	switch v.Kind() {
	case '"':
		return String
	case 't', 'f':
		return Bool
	case '0':
		if r, ok := rat(string(v)); ok && r.IsInt() {
			return Integer
		}
		return Number
	}
	return Any
}

// values translates "enum" and "const" to eq and oneof.
func (n *Node) values(keywords map[string]jsontext.Value) error {
	_, hasEnum := keywords["enum"]
	_, hasConst := keywords["const"]
	if hasEnum && hasConst {
		return skip("enum and const")
	}
	values, err := enumValues(keywords)
	if err != nil || len(values) == 0 {
		return err
	}
	// A value of another type never matches.
	values = slices.DeleteFunc(values, func(v jsontext.Value) bool {
		k := valueKind(v)
		return k != n.Kind && !(n.Kind == Number && k == Integer)
	})
	if len(values) == 0 {
		return skip("enum without a value of the type")
	}
	var texts []string
	for _, v := range values {
		text, err := n.text(v)
		if err != nil {
			return err
		}
		if !slices.Contains(texts, text) {
			texts = append(texts, text)
		}
	}
	switch {
	case len(texts) == 1:
		n.Rules = append(n.Rules, "eq="+texts[0])
	case n.Kind == Bool:
		// true and false: each boolean matches.
	case n.Kind == Number:
		return skip("enum of numbers")
	default:
		n.Rules = append(n.Rules, "oneof="+strings.Join(texts, "|"))
	}
	return nil
}

// tagEscapes are the escapes that velo decodes in a rule argument.
var tagEscapes = strings.NewReplacer(",", "0x2C", "|", "0x7C")

// text returns a value as a rule argument.
func (n *Node) text(v jsontext.Value) (string, error) {
	switch n.Kind {
	case Bool:
		return string(v), nil
	case Number:
		r, f, err := float(string(v))
		if err != nil {
			return "", err
		}
		n.Bounds = append(n.Bounds, r)
		return strconv.FormatFloat(f, 'g', -1, 64), nil
	case Integer:
		r, _ := rat(string(v)) // valueKind read it.
		if !r.Num().IsInt64() {
			return "", skip("integer outside int64")
		}
		return r.Num().String(), nil
	}
	var s string
	if err := json.Unmarshal(v, &s); err != nil {
		return "", err
	}
	if s == "" || strings.Contains(s, "0x2C") || strings.Contains(s, "0x7C") {
		return "", skip("string that a tag cannot hold")
	}
	return tagEscapes.Replace(s), nil
}

// counts translates a pair of count keywords to min and max.
func (n *Node) counts(keywords map[string]jsontext.Value, minimum, maximum string) error {
	for _, name := range []string{minimum, maximum} {
		v, ok := keywords[name]
		if !ok {
			continue
		}
		r, ok := rat(string(v))
		if v.Kind() != '0' || !ok || !r.IsInt() || r.Sign() < 0 || !r.Num().IsInt64() {
			return skip("%s that is not a count", name)
		}
		rule := map[string]string{minimum: "min", maximum: "max"}[name]
		n.Rules = append(n.Rules, rule+"="+r.Num().String())
	}
	return nil
}

// bounds translates the numeric bounds. An Integer gets the nearest integer
// bounds, which give the same result for each integer, and one bound of each
// side, because velo rejects a rule that occurs twice.
func (n *Node) bounds(keywords map[string]jsontext.Value) error {
	var lower, upper *big.Int
	for _, name := range []string{"minimum", "exclusiveMinimum", "maximum", "exclusiveMaximum"} {
		v, ok := keywords[name]
		if !ok {
			continue
		}
		if v.Kind() != '0' {
			return skip("%s that is not a number", name)
		}
		if n.Kind == Number {
			r, f, err := float(string(v))
			if err != nil {
				return err
			}
			n.Bounds = append(n.Bounds, r)
			rule := map[string]string{"minimum": "gte", "exclusiveMinimum": "gt", "maximum": "lte", "exclusiveMaximum": "lt"}[name]
			n.Rules = append(n.Rules, rule+"="+strconv.FormatFloat(f, 'g', -1, 64))
			continue
		}
		r, ok := rat(string(v))
		if !ok {
			return skip("%s with a long exponent", name)
		}
		floor := new(big.Int).Div(r.Num(), r.Denom()) // Div rounds down for a positive divisor.
		ceil := new(big.Int).Neg(new(big.Int).Div(new(big.Int).Neg(r.Num()), r.Denom()))
		one := big.NewInt(1)
		switch name {
		case "minimum":
			lower = tighter(lower, ceil, 1)
		case "exclusiveMinimum":
			lower = tighter(lower, floor.Add(floor, one), 1)
		case "maximum":
			upper = tighter(upper, floor, -1)
		case "exclusiveMaximum":
			upper = tighter(upper, ceil.Sub(ceil, one), -1)
		}
	}
	for _, b := range []struct {
		rule  string
		value *big.Int
	}{{"gte", lower}, {"lte", upper}} {
		if b.value == nil {
			continue
		}
		if !b.value.IsInt64() {
			return skip("integer bound outside int64")
		}
		n.Rules = append(n.Rules, b.rule+"="+b.value.String())
	}
	return nil
}

// tighter returns the tighter of two bounds. sign is 1 for a lower bound.
func tighter(old, b *big.Int, sign int) *big.Int {
	if old == nil || b.Cmp(old) == sign {
		return b
	}
	return old
}

// rat reads a JSON number exactly. It fails for an exponent beyond ±1000, so
// that a long exponent stays fast. No int64 or float64 bound needs one.
func rat(text string) (*big.Rat, bool) {
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		e, err := strconv.Atoi(text[i+1:])
		if err != nil || e < -1000 || e > 1000 {
			return nil, false
		}
	}
	return new(big.Rat).SetString(text)
}

// float reads a number of a float64 position.
func float(text string) (*big.Rat, float64, error) {
	r, ok := rat(text)
	f, err := strconv.ParseFloat(text, 64)
	if !ok || err != nil {
		return nil, 0, skip("number outside float64")
	}
	return r, f, nil
}

func (n *Node) array(keywords map[string]jsontext.Value, dialect string) error {
	n.Items = &Node{}
	if items, ok := keywords["items"]; ok {
		if items.Kind() == '[' {
			return skip("items list")
		}
		var err error
		if n.Items, err = translateValue(items, dialect, false); err != nil {
			return err
		}
	}
	if err := n.counts(keywords, "minItems", "maxItems"); err != nil {
		return err
	}
	switch v := string(keywords["uniqueItems"]); {
	case v == "" || v == "false":
	case v != "true":
		return skip("uniqueItems that is not a boolean")
	case n.Items.Kind == Any || n.Items.Kind == Array || n.Items.Kind == Struct || n.Items.Kind == Map:
		return skip("uniqueItems of items that are not scalars")
	default:
		n.Unique = true
		n.Rules = append(n.Rules, "unique")
	}
	return nil
}

func (n *Node) object(keywords map[string]jsontext.Value, dialect string) error {
	properties, hasProperties := keywords["properties"]
	required, hasRequired := keywords["required"]
	additional, hasAdditional := keywords["additionalProperties"]
	closed := string(additional) == "false"
	if !hasProperties && !hasRequired && !closed {
		// The members have one schema, so the model is a map.
		n.Kind, n.Values = Map, &Node{}
		if hasAdditional {
			var err error
			if n.Values, err = translateValue(additional, dialect, false); err != nil {
				return err
			}
		}
		return n.counts(keywords, "minProperties", "maxProperties")
	}
	for _, name := range []string{"minProperties", "maxProperties"} {
		if _, ok := keywords[name]; ok {
			return skip("%s with properties", name)
		}
	}
	if hasAdditional && !closed && string(additional) != "true" {
		return skip("additionalProperties schema with properties")
	}
	n.Open = !closed
	var schemas map[string]jsontext.Value
	if hasProperties {
		if err := json.Unmarshal(properties, &schemas); err != nil {
			return err
		}
	}
	var names []string
	if hasRequired {
		if err := json.Unmarshal(required, &names); err != nil {
			return err
		}
	}
	return n.setFields(schemas, names, dialect)
}

// setFields translates the members of a Struct: the members of "properties"
// in sorted order, then the other members of "required". schemas holds the
// schemas of "properties", and names holds the members of "required".
func (n *Node) setFields(schemas map[string]jsontext.Value, names []string, dialect string) error {
	all := slices.Sorted(maps.Keys(schemas))
	for _, name := range names {
		if !slices.Contains(all, name) {
			all = append(all, name)
		}
	}
	for _, name := range all {
		if !plainName(name) {
			return skip("member name that a tag cannot hold")
		}
		field := Field{Name: name, Required: slices.Contains(names, name), Node: &Node{}}
		if s, ok := schemas[name]; ok {
			var err error
			if field.Node, err = translateValue(s, dialect, false); err != nil {
				return err
			}
		}
		n.Fields = append(n.Fields, field)
	}
	return nil
}

// plainName reports whether a JSON tag can hold name.
func plainName(name string) bool {
	if name == "" || name[0] >= '0' && name[0] <= '9' {
		return false
	}
	for _, c := range []byte(name) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// Source returns the Go declarations of the model name. Its field V holds
// the root position under the JSON name "v". The nested structs get the names
// name + "S" + number.
func (n *Node) Source(name string) string {
	w := &writer{name: name}
	w.declare(name, []Field{{Name: "v", Required: n.Kind != Any, Node: n}})
	return strings.Join(w.decls, "\n")
}

type writer struct {
	name    string
	structs int
	decls   []string
}

func (w *writer) declare(name string, fields []Field) {
	var b strings.Builder
	fmt.Fprintf(&b, "type %s struct {\n", name)
	for i, f := range fields {
		goName := fmt.Sprint("F", i)
		if name == w.name {
			goName = "V"
		}
		tag := `json:"` + f.Name + `" velo:` + strconv.Quote(rules(f.Node, f.Required))
		fmt.Fprintf(&b, "\t%s %s %s\n", goName, w.typ(f.Node), strconv.Quote(tag))
	}
	b.WriteString("}\n")
	w.decls = append(w.decls, b.String())
}

func (w *writer) typ(n *Node) string {
	switch n.Kind {
	case String:
		return "*string"
	case Integer:
		return "*int64"
	case Number:
		return "*float64"
	case Bool:
		return "*bool"
	case Array:
		return "*[]" + w.typ(n.Items)
	case Map:
		return "*map[string]" + w.typ(n.Values)
	case Struct:
		w.structs++
		name := fmt.Sprint(w.name, "S", w.structs)
		w.declare(name, n.Fields)
		return "*" + name
	}
	return "any"
}

// rules returns the velo tag of a position. Elements and map values are
// required, because the model reads null as a nil pointer. The rules of an
// optional member follow omitnil, because a nil pointer fails its first rule.
func rules(n *Node, required bool) string {
	list := slices.Clone(n.Rules)
	switch {
	case n.Kind == Array && n.Items.Kind != Any:
		list = append(list, "dive", rules(n.Items, true))
	case n.Kind == Map && n.Values.Kind != Any:
		list = append(list, "dive", rules(n.Values, true))
	}
	switch {
	case required:
		list = slices.Insert(list, 0, "required")
	case len(list) > 0:
		list = slices.Insert(list, 0, "omitnil")
	}
	return strings.Join(list, ",")
}

// Problem tells why the model cannot read instance as the schema does, or
// returns "" when it can. instance is the root value, without the wrapper.
func (n *Node) Problem(instance []byte) (string, error) {
	v := jsontext.Value(bytes.Clone(instance))
	if err := v.Compact(); err != nil {
		return "", err
	}
	return n.valueProblem(v, n.Kind != Any), nil
}

// valueProblem checks one position. required is true when the model has the
// required rule there.
func (n *Node) valueProblem(v jsontext.Value, required bool) string {
	if v.Kind() == 'n' {
		return n.nullProblem(required)
	}
	if !n.accepts(v.Kind()) {
		if n.Strict {
			return "" // The schema and the model reject the instance.
		}
		return "instance of another type than the keywords"
	}
	switch n.Kind {
	case Any:
		return n.anyProblem(v)
	case Integer:
		return integerProblem(v)
	case Number:
		return n.numberProblem(v)
	case Array:
		return n.arrayProblem(v)
	case Map:
		return n.mapProblem(v)
	case Struct:
		return n.structProblem(v)
	}
	return ""
}

// nullProblem checks a null at the position.
func (n *Node) nullProblem(required bool) string {
	switch {
	case n.Kind == Any && required:
		return "null for a required member without a schema"
	case n.Kind == Any:
		return ""
	case required && !n.Strict:
		return "null for a required position without a type"
	case !required && n.Strict:
		// The model reads null as an absent member.
		return "null for an optional member"
	}
	return ""
}

// anyProblem checks a value at an Any position. The model decodes the value
// into any, which reads a number as a float64.
func (n *Node) anyProblem(v jsontext.Value) string {
	var values []jsontext.Value
	switch v.Kind() {
	case '0':
		if _, _, err := float(string(v)); err != nil {
			return "number outside float64"
		}
	case '[':
		if json.Unmarshal(v, &values) != nil {
			return "invalid array"
		}
	case '{':
		var members map[string]jsontext.Value
		if json.Unmarshal(v, &members) != nil {
			return "invalid object"
		}
		values = slices.Collect(maps.Values(members))
	}
	for _, value := range values {
		if p := n.valueProblem(value, false); p != "" {
			return p
		}
	}
	return ""
}

// integerProblem checks a number at an Integer position.
func integerProblem(v jsontext.Value) string {
	r, ok := rat(string(v))
	var i int64
	switch {
	case !ok:
		return "number with a long exponent"
	case r.IsInt() && json.Unmarshal(v, &i) != nil:
		return "integer that int64 cannot read"
	}
	return ""
}

// numberProblem checks a number at a Number position. The model compares its
// float64 value with the bounds.
func (n *Node) numberProblem(v jsontext.Value) string {
	r, f, err := float(string(v))
	if err != nil {
		return "number outside float64"
	}
	for _, b := range n.Bounds {
		bf, _ := b.Float64()
		if r.Cmp(b) != compare(f, bf) {
			return "float64 rounding at a bound"
		}
	}
	return ""
}

// arrayProblem checks the elements of an Array.
func (n *Node) arrayProblem(v jsontext.Value) string {
	var items []jsontext.Value
	if json.Unmarshal(v, &items) != nil {
		return "invalid array"
	}
	for _, item := range items {
		if p := n.Items.valueProblem(item, n.Items.Kind != Any); p != "" {
			return p
		}
		if n.Unique && n.Items.Kind == Number && item.Kind() == '0' {
			r, f, _ := float(string(item))
			if new(big.Rat).SetFloat64(f).Cmp(r) != 0 {
				return "inexact number in unique items"
			}
		}
	}
	return ""
}

// mapProblem checks the member values of a Map, in name order.
func (n *Node) mapProblem(v jsontext.Value) string {
	var members map[string]jsontext.Value
	if json.Unmarshal(v, &members) != nil {
		return "invalid object"
	}
	for _, name := range slices.Sorted(maps.Keys(members)) {
		if p := n.Values.valueProblem(members[name], n.Values.Kind != Any); p != "" {
			return p
		}
	}
	return ""
}

// structProblem checks the members of a Struct, in name order.
func (n *Node) structProblem(v jsontext.Value) string {
	var members map[string]jsontext.Value
	if json.Unmarshal(v, &members) != nil {
		return "invalid object"
	}
	for _, name := range slices.Sorted(maps.Keys(members)) {
		i := slices.IndexFunc(n.Fields, func(f Field) bool { return f.Name == name })
		if i < 0 {
			if n.Open {
				return "member outside the properties of an open object"
			}
			continue // The schema and the model reject the member.
		}
		if p := n.Fields[i].Node.valueProblem(members[name], n.Fields[i].Required); p != "" {
			return p
		}
	}
	return ""
}

func compare(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// accepts reports whether the model can decode a JSON value of kind.
func (n *Node) accepts(kind jsontext.Kind) bool {
	switch n.Kind {
	case String:
		return kind == '"'
	case Integer, Number:
		return kind == '0'
	case Bool:
		return kind == 't' || kind == 'f'
	case Array:
		return kind == '['
	case Struct, Map:
		return kind == '{'
	}
	return true
}
