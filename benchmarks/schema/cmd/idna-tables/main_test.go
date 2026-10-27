package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const data = "../../testdata/unicode"

var loaded = sync.OnceValues(func() (*ucd, error) { return load(data) })

func derivedProperties(t *testing.T) []property {
	t.Helper()
	u, err := loaded()
	if err != nil {
		t.Fatal(err)
	}
	p, err := u.derived()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestTablesCurrent checks that the committed tables match the Unicode data
// files.
func TestTablesCurrent(t *testing.T) {
	u, err := loaded()
	if err != nil {
		t.Fatal(err)
	}
	want, err := generate(u)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "idna", "tables.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/idna/tables.go is stale; run go generate ./... in benchmarks/schema")
	}
}

// TestDerivedPropertyIANA compares the derived property with the newest
// table that IANA publishes, for Unicode 12.0.0. A code point that is
// UNASSIGNED in that table can have any property; every other code point
// must have the same property.
func TestDerivedPropertyIANA(t *testing.T) {
	derived := derivedProperties(t)
	names := map[string]property{"UNASSIGNED": unassigned, "DISALLOWED": disallowed, "PVALID": pValid, "CONTEXTJ": contextJ, "CONTEXTO": contextO}
	newer := map[property]int{}
	seen := 0
	readLines(t, "../../testdata/idna/idna-tables-properties-12.0.0.csv.gz", func(line string) {
		if strings.HasPrefix(line, "Codepoint,") {
			return
		}
		fields := strings.Split(line, ",")
		lo, hi := codeRange(t, strings.ReplaceAll(fields[0], "-", ".."))
		want, ok := names[fields[1]]
		if !ok {
			t.Fatalf("unknown property in %q", line)
		}
		for r := lo; r <= hi; r++ {
			seen++
			switch {
			case want == unassigned:
				newer[derived[r]]++
			case derived[r] != want:
				t.Errorf("%04X: %s; IANA 12.0.0 has %s", r, derived[r], want)
			}
		}
	})
	if seen != maxRune+1 {
		t.Fatalf("the IANA table has %d code points", seen)
	}
	t.Logf("UNASSIGNED in Unicode 12.0.0: %d PVALID, %d DISALLOWED, %d UNASSIGNED in %s", newer[pValid], newer[disallowed], newer[unassigned], unicodeVersion)
}

// TestDerivedPropertyPython compares the valid code points with the classes of
// Python idna in classes.txt.
func TestDerivedPropertyPython(t *testing.T) {
	derived := derivedProperties(t)
	want := make([]property, maxRune+1)
	names := map[string]property{"PVALID": pValid, "CONTEXTJ": contextJ, "CONTEXTO": contextO}
	readLines(t, "../../testdata/idna/classes.txt", func(line string) {
		if strings.HasPrefix(line, "#") {
			return
		}
		cps, name, _ := strings.Cut(line, ";")
		lo, hi := codeRange(t, cps)
		for r := lo; r <= hi; r++ {
			want[r] = names[name]
		}
	})
	for r, p := range derived {
		if p == disallowed {
			p = unassigned
		}
		if p != want[r] {
			t.Errorf("%04X: %s; Python idna has %s", r, p, want[r])
		}
	}
}

func readLines(t *testing.T, name string, fn func(string)) {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(name, ".gz") {
		zr, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if _, err := b.ReadFrom(zr); err != nil {
			t.Fatal(err)
		}
		raw = b.Bytes()
	}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			fn(line)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}

func codeRange(t *testing.T, s string) (rune, rune) {
	t.Helper()
	first, last, ok := strings.Cut(s, "..")
	if !ok {
		last = first
	}
	lo, err := strconv.ParseUint(first, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	hi, err := strconv.ParseUint(last, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	return rune(lo), rune(hi)
}
