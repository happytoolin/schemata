// Package upstream holds test cases copied from the pinned validator suite.
package upstream

import "github.com/happytoolin/velo"

type Model interface {
	Check() bool
	Validate() error
	ValidateAll() []velo.Issue
	AppendIssues([]velo.Issue, int) []velo.Issue
}

type Case struct {
	Struct         bool
	Context        bool
	Maps           bool
	Times          bool
	ClockRebased   bool
	Source         string
	SourceTag      string
	SourcePath     string
	RequiredStruct bool
	// Private marks a case that go-playground checks with
	// WithPrivateFieldValidation.
	Private bool
	// StructLevel marks a case with a struct-level function. go-playground
	// reports the issues of the AppendStructIssues method of the model.
	StructLevel bool
	// Valuer marks a case that registers a driver.Valuer type function.
	// go-playground checks the result of the Value method of a valuer type.
	Valuer bool
	// Funcs marks a case with a custom validator. Its Velo form is in
	// Funcs, and the case registers it in go-playground.
	Funcs     bool
	ID        string
	Function  string
	Line      int
	Rule      string
	Tag       string
	VeloTag   string
	Kind      string
	Expected  bool
	Value     any
	Other     any
	Cross     bool
	Model     Model
	NewString func(string) Model
	// Contract names a fixed contract class. The case then compares Velo
	// with go-playground in the configuration that matches the Velo contract.
	Contract string
}

// Rejection is an upstream input that Velo rejects when it generates the
// model. Definitions holds the new types, to add to the imported models.
type Rejection struct {
	ID, Function  string
	Line          int
	Rule, Tag     string
	Expected      bool
	Model         string
	Definitions   string
	Time          bool
	Error, Reason string
}

type Record struct {
	Source         string            `json:"source"`
	SourcePath     string            `json:"source_path,omitempty"`
	SourceTag      string            `json:"source_tag,omitempty"`
	Struct         bool              `json:"struct"`
	Context        bool              `json:"context,omitempty"`
	Maps           bool              `json:"maps,omitzero"`
	Times          bool              `json:"times,omitzero"`
	ClockRebased   bool              `json:"clock_rebased,omitzero"`
	RequiredStruct bool              `json:"required_struct"`
	Private        bool              `json:"private,omitzero"`
	Aliases        map[string]string `json:"aliases,omitzero"`
	StructLevel    bool              `json:"struct_level,omitzero"`
	Valuer         bool              `json:"valuer,omitzero"`
	NotApplicable  string            `json:"not_applicable,omitempty"`
	ID             string            `json:"id"`
	Function       string            `json:"function"`
	Line           int               `json:"line"`
	Rule           string            `json:"rule"`
	Tag            string            `json:"tag"`
	VeloTag        string            `json:"velo_tag"`
	Kind           string            `json:"kind"`
	Value          string            `json:"value"`
	Expected       bool              `json:"expected"`
	Imported       bool              `json:"imported"`
	Contract       string            `json:"contract,omitempty"`
	Rejected       bool              `json:"rejected,omitzero"`
	VeloError      string            `json:"velo_error,omitempty"`
	Reason         string            `json:"reason"`
}

type Inventory struct {
	Version       string   `json:"version"`
	Rules         []string `json:"rules"`
	TestFunctions []string `json:"test_functions"`
	Records       []Record `json:"records"`
}
