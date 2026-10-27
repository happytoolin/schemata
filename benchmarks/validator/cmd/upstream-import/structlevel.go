package main

import (
	"maps"
	"slices"
)

// structCallbackReason is the capture reason for a call on a validator with
// custom types, struct-level functions, or map rules.
const structCallbackReason = "custom type, struct callback, or registered struct rule"

// structLevelPort is the Velo form of a go-playground struct-level function
// of the upstream tests. The capture holds values, not the function, so the
// importer adds this StructIssues method to the local root type.
type structLevelPort struct {
	function string
	source   string
}

// structLevelPorts maps an upstream call to the struct-level function that
// its validator applies to the value. A port without a function marks a
// call whose registered function applies to no type of the value.
var structLevelPorts = map[string]structLevelPort{
	"StructValidationTestStructReturnValidationErrors:298":  {},
	"StructValidationTestStructReturnValidationErrors2:309": {},
	"TestStructLevelInvalidError:360":                       structLevelInvalidError,
	"TestStructLevelReturnValidationErrors:595":             returnValidationErrors,
	"TestStructLevelReturnValidationErrors:600":             returnValidationErrors,
	"TestStructLevelReturnValidationErrorsWithJSON:633":     returnValidationErrors2,
	"TestStructLevelReturnValidationErrorsWithJSON:638":     returnValidationErrors2,
	"TestStructLevelValidations:672":                        badValue,
	"TestStructLevelValidations:679":                        noCustomName,
	"TestStructLevelValidations:686":                        badValueInvalid,
	"TestStructLevelValidations:693":                        goodValue,
	"TestStructLevelValidationsPointerPassing:12062":        badValue,
}

var (
	badValue = structLevelPort{"StructValidationTestStruct", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	if v.String != "bad value" {
		return []velo.Issue{{Path: "/StringVal", Rule: "badvalueteststruct"}}
	}
	return nil
}
`}
	noCustomName = structLevelPort{"StructValidationNoTestStructCustomName", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	if v.String != "bad value" {
		return []velo.Issue{{Path: "/String", Rule: "badvalueteststruct"}}
	}
	return nil
}
`}
	// The upstream function reports a nil value, which changes only the
	// kind of the go-playground error.
	badValueInvalid = structLevelPort{"StructValidationTestStructInvalid", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	if v.String != "bad value" {
		return []velo.Issue{{Path: "/StringVal", Rule: "badvalueteststruct"}}
	}
	return nil
}
`}
	goodValue = structLevelPort{"StructValidationTestStructSuccess", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	if v.String != "good value" {
		return []velo.Issue{{Path: "/StringVal", Rule: "badvalueteststruct"}}
	}
	return nil
}
`}
	// The upstream function compares the value with the top-level value,
	// which is the same struct in this test.
	structLevelInvalidError = structLevelPort{"StructLevelInvalidError", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	return []velo.Issue{{Path: "/Value", Rule: "required"}}
}
`}
	// The upstream functions check Inner1.Inner2 again and report its
	// issues under a relative namespace that holds the type name.
	returnValidationErrors = structLevelPort{"StructValidationTestStructReturnValidationErrors", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	issues := v.Inner1.Inner2.ValidateAll()
	for i := range issues {
		issues[i].Path = "/Inner1/TestStructReturnValidationErrorsInner2" + issues[i].Path
	}
	return issues
}
`}
	returnValidationErrors2 = structLevelPort{"StructValidationTestStructReturnValidationErrors2", `
func (v *VeloMethodReceiver) StructIssues() []velo.Issue {
	issues := v.Inner1.Inner2.ValidateAll()
	for i := range issues {
		issues[i].Path = "/Inner1JSON/TestStructReturnValidationErrorsInner2" + issues[i].Path
	}
	return issues
}
`}
)

// withStructLevel returns methods with the port added to the methods of
// typ. The port names a variant of the type, so values of the type with
// another struct-level function get another local type.
func withStructLevel(methods map[string]upstreamMethods, typ string, port structLevelPort) map[string]upstreamMethods {
	out := maps.Clone(methods)
	if out == nil {
		out = map[string]upstreamMethods{}
	}
	m := out[typ]
	m.source += port.source
	m.variant = "#" + port.function
	if !slices.Contains(m.imports, veloImport) {
		m.imports = append(slices.Clone(m.imports), veloImport)
	}
	out[typ] = m
	return out
}

const veloImport = "github.com/happytoolin/velo"
