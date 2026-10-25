package main

import "strings"

// aliasReason excludes a capture that registers a go-playground alias.
const aliasReason = "go-playground aliases have no Velo form"

// notApplicableClasses name the excluded entries that have no Velo form.
// Velo checks a typed struct model with generated methods, so an API that
// checks a part of a struct, an untyped value, or a value that is not a
// struct does not apply. go-playground panics on the other inputs.
var notApplicableClasses = []struct{ pattern, reason string }{
	{"partial, excluded, and filtered struct APIs", "StructPartial, StructExcept, and StructFiltered check a part of a struct. A Velo model checks all of its rules; declare a model with only the fields to check."},
	{"untyped nil", "Var with an untyped nil has no type. Each Velo field has a type, and Velo checks typed nil pointers, slices, maps, and any values."},
	{"upstream call returns InvalidValidationError", "go-playground rejects a value that is not a struct at run time. Velo generates methods only on struct types."},
	{"upstream call expects a panic", "go-playground panics on this input."},
	{aliasReason, "RegisterAlias names a list of rules for every tag of a validator. Velo has no aliases. A VeloTag method gives the rules of each value of a named type."},
	{metadataReason, "The custom validator reads the field name, the tag, the parent value, or the context from go-playground. A Velo func rule calls a function with only the value."},
	{customTypeReason, "RegisterCustomTypeFunc replaces each value of a type before the checks. Velo checks the declared value. A valuer type gives the driver.Valuer form."},
}

// notApplicable returns why an excluded entry with reason has no Velo form,
// or empty text.
func notApplicable(reason string) string {
	for _, class := range notApplicableClasses {
		if strings.Contains(reason, class.pattern) {
			return class.reason
		}
	}
	return ""
}
