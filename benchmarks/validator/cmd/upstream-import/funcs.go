package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Capture reasons for calls on a validator with registered rules.
const (
	registrationReason = "custom validator registration"
	// metadataReason excludes a custom validator that reads go-playground
	// metadata. A Velo function gets only the value.
	metadataReason = "custom validator reads go-playground metadata"
	// customTypeReason excludes a call that registers a custom type
	// function other than ValidateValuerType.
	customTypeReason = "go-playground custom type functions have no Velo form"
)

// funcPort is the Velo form of a custom validator of an upstream test. The
// capture holds values, not the function, so the importer adds this
// function, and the tags of the model call it with func.
type funcPort struct {
	// tag is the upstream rule. name is the Velo function, which the issues
	// report, so the validate tags of the model also use it.
	tag, name string
	// typ is the upstream named or struct parameter type, or empty. The
	// source names its local type funcType.
	typ    string
	source string
}

const funcType = "VeloFuncType"

// funcPorts maps an upstream test to its custom validator.
var funcPorts = map[string]funcPort{
	"TestNestedStructValidation": {"veggy", "veggy", "validator.veggyBasket", `
func veggy(v VeloFuncType) bool { return v.Root == "potato" }
`},
	"TestKeysCustomValidation": {"lang_code", "lang_code", "validator.LangCode", `
func lang_code(v VeloFuncType) bool { return v == "en" || v == "es" || v == "pt" }
`},
	// The upstream validator runs also on nil, so the function takes the
	// pointer. Go code cannot name a function nil.
	"TestAbilityToValidateNils": {"nil", "isNil", "", `
func isNil(v *string) bool { return v == nil }
`},
}

// metadataFuncs are the upstream tests whose custom validators read the
// field name, the tag, the parent value, or the context.
var metadataFuncs = []string{"TestFieldLevelName", "TestGetTag", "TestValidateByTagAndValue", "TestValidateStructRegisterCtx"}

// customTypeFuncs are the upstream tests that register custom type functions
// other than ValidateValuerType.
var customTypeFuncs = []string{"TestSQLValueValidation", "TestSQLValue2Validation"}

// portedReason returns the reason of a capture of function after the ports,
// and its port.
func portedReason(function, reason string) (string, funcPort) {
	switch {
	case reason == registrationReason && slices.Contains(metadataFuncs, function):
		return metadataReason, funcPort{}
	case reason == structCallbackReason && slices.Contains(customTypeFuncs, function):
		return customTypeReason, funcPort{}
	case reason == registrationReason && funcPorts[function].name != "":
		return "", funcPorts[function]
	}
	return reason, funcPort{}
}

// validateTag returns tag with the rule of the port named as its function.
func (p funcPort) validateTag(tag string) string {
	if p.tag == "" {
		return tag
	}
	rules := strings.Split(tag, ",")
	for i, rule := range rules {
		if rule == p.tag {
			rules[i] = p.name
		}
	}
	return strings.Join(rules, ",")
}

// veloTag returns a translated tag that calls the function of the port.
func (p funcPort) veloTag(tag string) string {
	if p.tag == "" {
		return tag
	}
	rules := strings.Split(tag, ",")
	for i, rule := range rules {
		if rule == p.name {
			rules[i] = "func=" + p.name
		}
	}
	return strings.Join(rules, ",")
}

// addFunc adds the function of the port to the definitions of b. The
// function takes one local type, so all captures share it.
func (b *captureBuilder) addFunc(p funcPort) error {
	source := p.source
	if p.typ != "" {
		local := b.local[p.typ]
		if len(local) != 1 {
			return fmt.Errorf("custom validator %s needs one local type for %s", p.name, p.typ)
		}
		source = strings.ReplaceAll(source, funcType, local[0])
	}
	key := "func:" + p.name
	if old, ok := b.types[key]; ok {
		if old != source {
			return fmt.Errorf("custom validator %s needs one local type for %s", p.name, p.typ)
		}
		return nil
	}
	b.types[key] = source
	b.definitions = append(b.definitions, source)
	return nil
}

// funcsSource declares the Funcs map of the functions in types, which the
// harness registers in go-playground.
func funcsSource(types map[string]string) string {
	var entries []string
	for _, key := range slices.Sorted(maps.Keys(types)) {
		if name, ok := strings.CutPrefix(key, "func:"); ok {
			entries = append(entries, fmt.Sprintf("%q: %s", name, name))
		}
	}
	return "\n// Funcs holds the functions that the func rules of the models call.\nvar Funcs = map[string]any{" + strings.Join(entries, ", ") + "}\n"
}
