package compare

import (
	"strings"
	"testing"

	"github.com/happytoolin/velo/ext"
)

// urnSeeds cover the prefix, namespace identifier, escape, and component
// edges of the URN rules.
var urnSeeds = []string{
	"urn:isbn:0451450523", "URN:ISBN:0451450523", "uRn:a:b", "urn:a:b", "urn:ab:x?+r?=q#f", "urn:uab:x", "urn:ux:x",
	"urn:urn:x", "urn:urna:x", "urn:urn-1:x", "urn:urn-a:x", "urn:URN-0:x", "urn:urn--a:x", "urn:a-:x", "urn:-a:x",
	"urn:a:%zz", "urn:a:%4", "urn:ab:%41/", "urn:ab:/x", "urn:ab:x?+", "urn:ab:x?+r?+/s", "urn:ab:x?=q?=/s", "urn:ab:x?+a?=?=b",
	"urn:ab:x#a#b", "urn:ab:x~&", "urn:a:x~", "urn::x", "urn:a:", "urn:a", "urn:" + strings.Repeat("a", 32) + ":x",
	"urn:" + strings.Repeat("a", 33) + ":x", "urn:ab:x\n", "urn:ab:x y", "urn:ab:é", "urn:U:0:0", "urn:u:a:b", "urn:ux::b",
}

// TestURNExhaustive compares every short tail made of the characters that
// change the state of the URN rules.
func TestURNExhaustive(t *testing.T) {
	check := func(s string) {
		t.Helper()
		if got, want := ext.URNRFC2141(s), playgroundAccepts(s, "urn_rfc2141"); got != want {
			t.Fatalf("urn_rfc2141(%q): velo=%t playground=%t", s, got, want)
		}
		if got, want := ext.URNRFC8141(s), playgroundAccepts(s, "urn_rfc8141"); got != want {
			t.Fatalf("urn_rfc8141(%q): velo=%t playground=%t", s, got, want)
		}
	}
	tokens := []string{"a", "+", "=", "/", "?", "#", ":", "%41", "%4", "~", " "}
	var walk func(prefix string, n int)
	walk = func(prefix string, n int) {
		check(prefix)
		if n == 0 {
			return
		}
		for _, token := range tokens {
			walk(prefix+token, n-1)
		}
	}
	walk("urn:ab:", 5)
	nids := []string{"", "a", "ab", "u", "U", "ux", "uab", "Uxy", "u-b", "urn", "URN", "urna", "urn-", "urn-a", "urn-Z", "urn-0", "urn-1",
		"urn-1a", "urn--a", "a-", "-a", "a-b", "a_b", strings.Repeat("a", 31) + "-", strings.Repeat("a", 32), strings.Repeat("a", 33)}
	for _, prefix := range []string{"urn:", "URN:", "uRn:", "urn", "urm:", " urn:"} {
		for _, nid := range nids {
			walk(prefix+nid+":", 2)
			check(prefix + nid)
		}
	}
}
