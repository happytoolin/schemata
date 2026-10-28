package compare

import (
	"strings"
	"testing"
)

// boundaryBytes are the bytes at the edges of the character classes that the
// shared rules use: digits, letters, hexadecimal letters, base32 digits,
// punctuation, control bytes, DEL, and a byte that is not valid UTF-8.
const boundaryBytes = "\x00\x1f !+-./01789:@AFGZ[_`afgz{~\x7f\x80"

// TestSharedChecksBoundaryBytes changes one byte of each accepted seed to each
// boundary byte, and compares each shared rule with go-playground/validator.
// A rule that tests a range with < where it needs <= accepts or rejects a
// boundary byte that go-playground/validator does not.
//
// A rule that accepts most seeds, such as filepath, uses only its first ten
// accepted seeds. The address rules skip text with a port that is not all
// digits, because each such check makes both libraries look up a service name.
func TestSharedChecksBoundaryBytes(t *testing.T) {
	seeds := sharedSeeds()
	for _, p := range sharedPredicates {
		address := strings.HasSuffix(p.tag, "_addr")
		accepted := acceptedSeeds(seeds, p, address)
		if len(accepted) > len(seeds)/4 {
			accepted = accepted[:10]
		}
		checked := map[string]bool{}
		for _, seed := range accepted {
			checkBoundaryBytes(t, p, seed, address, checked)
		}
	}
}

// acceptedSeeds returns the seeds that both Velo and go-playground/validator
// accept for p. For an address rule, it skips the seeds with a named port.
func acceptedSeeds(seeds []string, p sharedPredicate, address bool) []string {
	var accepted []string
	for _, seed := range seeds {
		if address && namedPort(seed) {
			continue
		}
		if p.check(seed) && playgroundAccepts(seed, p.tag) {
			accepted = append(accepted, seed)
		}
	}
	return accepted
}

// checkBoundaryBytes changes each byte of seed to each boundary byte, and
// compares p with go-playground/validator on the result. checked holds the
// texts that p already compared.
func checkBoundaryBytes(t *testing.T, p sharedPredicate, seed string, address bool, checked map[string]bool) {
	t.Helper()
	for i := range len(seed) {
		for j := range len(boundaryBytes) {
			s := seed[:i] + boundaryBytes[j:j+1] + seed[i+1:]
			if checked[s] || address && namedPort(s) {
				continue
			}
			checked[s] = true
			if got, want := p.check(s), playgroundAccepts(s, p.tag); got != want {
				t.Errorf("%s(%q): velo=%t playground=%t", p.tag, s, got, want)
			}
		}
	}
}

// namedPort reports whether the text after the last colon of s has a byte that
// is not a digit.
func namedPort(s string) bool {
	return strings.ContainsFunc(s[strings.LastIndexByte(s, ':')+1:], func(r rune) bool { return r < '0' || r > '9' })
}
