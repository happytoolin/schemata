package schemata

// Issue identifies one failed rule. Path is the JSON Pointer of the value in
// the document. Empty Path refers to the root. Rule is stable machine-readable text.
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
