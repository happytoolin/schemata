// Package velo provides generated Go validators and a compiled JSON Schema
// subset. The velogen command creates Check, Validate, and AppendIssues methods.
// Compile creates a concurrent-safe validator for raw JSON documents.
package velo

// Issue identifies one failed rule. Path is a JSON Pointer using json field
// names. Empty Path refers to the root. Rule is stable machine-readable text.
// Issues do not contain the rejected value.
type Issue struct {
	Path string `json:"path"`
	Rule string `json:"rule"`
}

// Error formats an issue only when a caller requests a message.
func (i Issue) Error() string {
	if i.Path == "" {
		return i.Rule
	}
	return i.Path + ": " + i.Rule
}
