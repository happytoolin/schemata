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

// Validator is the method set that velogen generates for each model. The
// three methods accept the same values and report the same first issue.
type Validator interface {
	// IsValid reports whether every rule passes.
	IsValid() bool
	// Validate returns the first failed rule as an Issue, or nil.
	Validate() error
	// ValidateAll returns every failed rule in validation order, or nil.
	ValidateAll() []Issue
}
