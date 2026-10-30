package velo

import (
	"math/rand/v2"
	"net/mail"
	"testing"
)

// A plain address skips mail.ParseAddress, so the parser must accept it. A
// failure here means that net/mail became stricter.
func TestPlainAddressParses(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	seeds := []string{"alice@example.com", "a.b+c@d-e.f.org", "x@y", "o'neil@ex.co", "!#$%&'*+-/=?^_`{|}~@a", "a@b.", "\"q\"@x.y", "a b@c.d", "<a@b.c>", "n <a@b.c>", "a@[1.2.3.4]", "a@b(c)"}
	parts := []string{"a", "Z", "9", "!", "#", "%", "'", "*", "+", "/", "=", "?", "^", "_", "`", "{", "|", "}", "~", "-", ".", ".", "@", "@", "\"", "(", ")", " ", "<", ">", "\\", ",", ";", ":", "[", "]", "é", "\xff", "\x00", "\n"}
	accepted := 0
	for range 400_000 {
		s := seeds[rng.IntN(len(seeds))]
		for range rng.IntN(3) {
			i := rng.IntN(len(s) + 1)
			s = s[:i] + parts[rng.IntN(len(parts))] + s[min(i+rng.IntN(2), len(s)):]
		}
		if !plainAddressRegex.MatchString(s) {
			continue
		}
		accepted++
		if _, err := mail.ParseAddress(s); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
	}
	if accepted < 1000 {
		t.Fatalf("only %d inputs were plain addresses", accepted)
	}
}

func TestEmailMatchesRegexAndParser(t *testing.T) {
	for _, s := range []string{
		"alice@example.com", "a@b.c", "x@y", "x@y.", "a@b.Z1", "a..b@c.de", ".a@c.de", "a.@c.de", "a@b..cd", "a@-b.cd", "a@b-.cd",
		"\"q\"@x.yz", "a b@c.de", "<a@b.cd>", "n <a@b.cd>", "a@[1.2.3.4]", "é@é.fr", "a@b.cd ", " a@b.cd", "", "@", "a@", "@b.cd", "a@b@c.de",
	} {
		_, err := mail.ParseAddress(s)
		if got, want := Email(s), err == nil && emailRegex.MatchString(s); got != want {
			t.Errorf("Email(%q) = %v, want %v", s, got, want)
		}
	}
}
