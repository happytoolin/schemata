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
	ID             string
	Function       string
	Line           int
	Rule           string
	Tag            string
	VeloTag        string
	Kind           string
	Expected       bool
	Value          any
	Other          any
	Cross          bool
	Model          Model
	NewString      func(string) Model
}

type Record struct {
	Source         string `json:"source"`
	SourcePath     string `json:"source_path,omitempty"`
	SourceTag      string `json:"source_tag,omitempty"`
	Struct         bool   `json:"struct"`
	Context        bool   `json:"context,omitempty"`
	Maps           bool   `json:"maps,omitzero"`
	Times          bool   `json:"times,omitzero"`
	ClockRebased   bool   `json:"clock_rebased,omitzero"`
	RequiredStruct bool   `json:"required_struct"`
	ID             string `json:"id"`
	Function       string `json:"function"`
	Line           int    `json:"line"`
	Rule           string `json:"rule"`
	Tag            string `json:"tag"`
	VeloTag        string `json:"velo_tag"`
	Kind           string `json:"kind"`
	Value          string `json:"value"`
	Expected       bool   `json:"expected"`
	Imported       bool   `json:"imported"`
	Reason         string `json:"reason"`
}

type Inventory struct {
	Version       string   `json:"version"`
	Rules         []string `json:"rules"`
	TestFunctions []string `json:"test_functions"`
	Records       []Record `json:"records"`
}
