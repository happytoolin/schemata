package compare

import (
	"bufio"
	"compress/gzip"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// externalInputs returns the string literals of the tests of other validation
// libraries, by source. See testdata/external/README.md.
func externalInputs(tb testing.TB) map[string][]string {
	tb.Helper()
	names, err := filepath.Glob("testdata/external/*/inputs.txt.gz")
	if err != nil || len(names) == 0 {
		tb.Fatal("no external inputs", err)
	}
	inputs := map[string][]string{}
	for _, name := range names {
		file, err := os.Open(name)
		if err != nil {
			tb.Fatal(err)
		}
		r, err := gzip.NewReader(file)
		if err != nil {
			tb.Fatal(err)
		}
		source := filepath.Base(filepath.Dir(name))
		s := bufio.NewScanner(r)
		s.Buffer(nil, 1<<16)
		for s.Scan() {
			v, err := strconv.Unquote(s.Text())
			if err != nil {
				tb.Fatal(name, err)
			}
			inputs[source] = append(inputs[source], v)
		}
		if err := s.Err(); err != nil {
			tb.Fatal(name, err)
		}
		file.Close()
	}
	return inputs
}

// TestExternalInputs compares each shared rule with go-playground/validator
// for each string literal of the tests of other libraries. The libraries have
// other rules, so their expected results are not used. The literals are real
// inputs that each library chose to test, such as unusual URLs, emails, and
// IP addresses. The test skips with the race detector, which makes it take
// about 40 s.
func TestExternalInputs(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector makes the comparison slow")
	}
	for source, inputs := range externalInputs(t) {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			for _, s := range inputs {
				for _, p := range sharedPredicates {
					if got, want := p.check(s), playgroundAccepts(s, p.tag); got != want {
						t.Errorf("%s(%q): velo=%t playground=%t", p.tag, s, got, want)
					}
				}
			}
		})
	}
}
