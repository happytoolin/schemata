package jsonschema

import (
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
)

// unfinishedWalk records a walk that stopped at a limit before its result was
// known: a pattern match that reached the step or memory limit of the
// backtracking engine (rule patternLimit), or a walk that used its work budget
// (rule evaluationLimit). The value then fails with the rule, and the walk
// stops. A result and its probes share it.
type unfinishedWalk struct {
	rule    string
	located bool // The result with paths added the rule.
}

// Work budget. Each schema that reads a value again, such as an allOf, anyOf,
// or oneOf subschema or a $ref beside other keywords, spends the length of the
// value. Each step of a backtracking pattern match spends one, and each object
// spends the length of the list of names whose presence the schema checks
// (required, dependentRequired, dependentSchemas). Nested composition can read
// a value once for each level, and composition with references can apply
// exponentially many schemas, so the budget makes the work of one call linear
// in the length of the body: about workPerByte reads of each byte.
const (
	workBase    = 1 << 20
	workPerByte = 256
)

// startWork gives r the work budget of a body of length n.
func (r *jsonResult) startWork(n int) { r.work = workBase + workPerByte*n }

// spend charges a read of n bytes to the budget of r. When the budget runs
// out, r fails with evaluationLimit and stops.
func (r *jsonResult) spend(n int) {
	if r.unfinished != nil {
		return
	}
	if r.work -= n + 1; r.work < 0 {
		r.unfinished = &unfinishedWalk{rule: "evaluationLimit"}
		r.stopAtLimit()
	}
}

// match reports whether s contains a match of p. The steps of a backtracking
// match are work, so many matches that each stay under the step limit still
// stop at the budget. After an unfinished match, it returns false and runs no
// other match.
func (r *jsonResult) match(p *ecmaregex.Pattern, s string) bool {
	if r.unfinished != nil {
		return false
	}
	budget := max(r.work, 0)
	matched, steps, limited := p.MatchSteps(s, budget)
	r.work -= steps
	if limited {
		rule := "patternLimit"
		if budget < ecmaregex.StepLimit && steps > budget {
			rule = "evaluationLimit"
		}
		r.unfinished = &unfinishedWalk{rule: rule}
		r.stopAtLimit()
	}
	return matched
}

// stopAtLimit makes r fail after an unfinished walk. The result with paths
// adds patternLimit once, at the path of the value that it reads: the string
// or member of the match, or the value of the probe that has the match. The
// issues before it remain.
func (r *jsonResult) stopAtLimit() {
	u := r.unfinished
	if u == nil || u.located {
		return
	}
	r.failed = true
	if r.check {
		return
	}
	u.located = true
	if r.limit == 0 || len(r.issues) < r.limit {
		r.issues = append(r.issues, velo.Issue{Path: r.at(""), Rule: u.rule})
	}
}
