package velo

import "testing"

func TestIssueError(t *testing.T) {
	if got := (Issue{Rule: "required"}).Error(); got != "required" {
		t.Fatalf("root issue %q", got)
	}
	if got := (Issue{Path: "/name", Rule: "required"}).Error(); got != "/name: required" {
		t.Fatalf("field issue %q", got)
	}
}

func TestPointerIndexPair(t *testing.T) {
	for _, c := range []struct {
		prefix, suffix string
		first, second  int
		want           string
	}{
		{"/value/", "", 0, 9, "/value/0/9"},
		{"/value/", "/Name", 10, 2, "/value/10/2/Name"},
		{"", "", -1, 100, "-1/100"},
	} {
		if got := PointerIndexPair(c.prefix, c.suffix, c.first, c.second); got != c.want {
			t.Fatalf("PointerIndexPair(%q, %q, %d, %d)=%q, want %q", c.prefix, c.suffix, c.first, c.second, got, c.want)
		}
	}
}

func TestEscapePointerToken(t *testing.T) {
	for token, want := range map[string]string{
		"": "", "plain": "plain", "~": "~0", "/": "~1", "~1": "~01", "~/": "~0~1", "a/~.[x]": "a~1~0.[x]", "é/界": "é~1界", "a\xff~": "a\xff~0",
	} {
		if got := EscapePointerToken(token); got != want {
			t.Fatalf("EscapePointerToken(%q)=%q, want %q", token, got, want)
		}
	}
}
