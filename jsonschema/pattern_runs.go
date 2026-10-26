package jsonschema

import (
	"bytes"
	"encoding/json/jsontext"
	"slices"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
)

// patternRunLimit is the number of runs that one check can make after a match
// reaches the step or memory limit. Past it, the value fails.
const patternRunLimit = 64

// patternMatch is a match of a pattern on a subject. Each keyword with the same
// pattern and subject gets the same outcome.
type patternMatch struct {
	pattern, subject string
}

type patternAssumption struct {
	match   patternMatch
	matched bool
}

// patternRuns holds the state of a check after a match reached the step or
// memory limit. The real result of such an unfinished match is true or false.
// So the check runs again under each combination of outcomes for the
// unfinished matches, and keeps only the result that all runs agree on, as the
// Rust jsonschema crate does. The order of the subschemas then has no effect,
// and an unfinished match never lets an invalid value pass.
type patternRuns struct {
	results map[patternMatch]int8 // 1 for a match, 0 for no match, -1 when unfinished.
	assumed []patternAssumption   // The outcomes that this run assumes.
	met     bool                  // This run met an unfinished match without an outcome.
	next    patternMatch          // The first such match.
	site    string                // The path of the first unfinished match of the first run.
	located bool
}

// match reports whether s contains a match of p. For an unfinished match, it
// returns the outcome that this run assumes. Without an assumed outcome, it
// returns false, and the run only finds the next match to assume.
func (r *jsonResult) match(p *ecmaregex.Pattern, s string) bool {
	if r.runs == nil {
		matched, limited := p.Match(s)
		if !limited {
			return matched
		}
		r.runs = &patternRuns{results: map[patternMatch]int8{{p.Source(), s}: -1}}
	}
	matched := r.runs.outcome(p, s)
	r.locate()
	return matched
}

// outcome returns the result of p on s in this run. It keeps each engine
// result, so that the next runs do not repeat the match.
func (u *patternRuns) outcome(p *ecmaregex.Pattern, s string) bool {
	m := patternMatch{p.Source(), s}
	result, done := u.results[m]
	if !done {
		matched, limited := p.Match(s)
		switch {
		case matched:
			result = 1
		case limited:
			result = -1
		}
		u.results[m] = result
	}
	if result >= 0 {
		return result == 1
	}
	for _, a := range u.assumed {
		if a.match == m {
			return a.matched
		}
	}
	if !u.met {
		u.met, u.next = true, m
	}
	return false
}

// locate records the path of the first unfinished match. A probe has no
// paths, so the result that calls the probe records its own path.
func (r *jsonResult) locate() {
	if u := r.runs; u != nil && u.met && !u.located && !r.check {
		u.site, u.located = r.at(""), true
	}
}

// assume checks body again under each combination of outcomes for the
// unfinished matches, and replaces the result in r:
//
//   - When each run passes, the value passes.
//   - When each run fails, r gets the issues that all runs have, in the order
//     of the first run that fails.
//   - Otherwise, or when the runs have no common issue, r gets patternLimit at
//     the path of the first unfinished match.
//
// The runs try "no match" before "match". After patternRunLimit runs, the
// value fails with patternLimit. An earlier check read all of body, so body is
// valid JSON.
func (s *Schema) assume(body []byte, r *jsonResult) {
	u := r.runs
	u.site, u.located = "", false
	var shared []velo.Issue
	passed, failed := false, false
	pending := [][]patternAssumption{nil}
	for runs := 0; len(pending) > 0; runs++ {
		u.assumed, u.met = pending[len(pending)-1], false
		pending = pending[:len(pending)-1]
		run := jsonResult{check: r.check, runs: u, decoder: jsontext.NewDecoder(bytes.NewReader(body))}
		// The walk of valid JSON returns no error.
		if runs == patternRunLimit || s.root.walk(run.decoder, &run) != nil {
			passed, failed = true, true
			break
		}
		if u.met {
			pending = append(pending, withOutcome(u.assumed, u.next, true), withOutcome(u.assumed, u.next, false))
			continue
		}
		switch {
		case !run.failed:
			passed = true
		case !failed:
			failed, shared = true, run.issues
		default:
			shared = commonIssues(shared, run.issues)
		}
		if failed && (passed || r.check || len(shared) == 0) {
			break
		}
	}
	r.decoder, r.failed, r.issues = nil, false, r.issues[:r.start]
	switch {
	case !failed:
	case passed || len(shared) == 0:
		r.add(u.site, "patternLimit")
	default:
		for _, issue := range shared {
			r.add(issue.Path, issue.Rule)
		}
	}
}

// withOutcome returns a copy of assumed with the outcome matched for m.
func withOutcome(assumed []patternAssumption, m patternMatch, matched bool) []patternAssumption {
	return append(slices.Clip(assumed), patternAssumption{m, matched})
}

// commonIssues returns the issues of shared that issues also has.
func commonIssues(shared, issues []velo.Issue) []velo.Issue {
	has := make(map[velo.Issue]bool, len(issues))
	for _, issue := range issues {
		has[issue] = true
	}
	return slices.DeleteFunc(shared, func(issue velo.Issue) bool { return !has[issue] })
}
