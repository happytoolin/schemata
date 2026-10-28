package velo

import (
	"maps"
	"os/exec"
	"regexp"
	"slices"
	"testing"
)

// TestIntendedInlining checks that the compiler inlines the helpers that hot
// loops call. A helper that grows past the inlining budget becomes a call. The
// callers then get slower, but no other test fails.
func TestIntendedInlining(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the compiler")
	}
	want := map[string][]string{
		".": {"alnum", "keccakTheta", "mongoHostName"},
		// Each range loop inlines the closure, so the closure calls yield
		// directly.
		"./examples/rules": {
			"velo.OrderedMapEntries[go.shape.string,go.shape.string].func1",
			"velo.copyMapEntries[go.shape.string,go.shape.string]",
			"velo.sortMapEntries[go.shape.string,go.shape.string]",
		},
		"./internal/codetable":    {"(*Set).Has", "(*Set).index"},
		"./internal/gen/fastjson": {"veloJSONDigits"},
		"./internal/idna":         {"blockEntry", "codePoint", "quickNFC"},
	}
	args := append([]string{"build", "-gcflags=-m"}, slices.Sorted(maps.Keys(want))...)
	out, err := exec.Command("go", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	for _, pkg := range slices.Sorted(maps.Keys(want)) {
		for _, name := range want[pkg] {
			if !regexp.MustCompile(`(?m): can inline ` + regexp.QuoteMeta(name) + `( |$)`).Match(out) {
				t.Errorf("%s: the compiler does not inline %s", pkg, name)
			}
		}
	}
}
