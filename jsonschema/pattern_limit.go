package jsonschema

import (
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/ecmaregex"
)

// unfinishedMatch records a pattern match that reached the step or memory
// limit of the backtracking engine. The result of such a match is not known,
// so the value fails with patternLimit, and the walk stops. A result and its
// probes share it.
type unfinishedMatch struct {
	located bool // The result with paths added patternLimit.
}

// match reports whether s contains a match of p. After an unfinished match, it
// returns false and runs no other match.
func (r *jsonResult) match(p *ecmaregex.Pattern, s string) bool {
	if r.unfinished != nil {
		return false
	}
	matched, limited := p.Match(s)
	if limited {
		r.unfinished = &unfinishedMatch{}
		r.stopAtLimit()
	}
	return matched
}

// stopAtLimit makes r fail after an unfinished match. The result with paths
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
	if r.limit == 0 || len(r.issues)-r.start < r.limit {
		r.issues = append(r.issues, velo.Issue{Path: r.at(""), Rule: "patternLimit"})
	}
}
