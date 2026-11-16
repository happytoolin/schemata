package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"unicode"
)

// TestTablesCurrent checks that the committed tables match the files in
// testdata.
func TestTablesCurrent(t *testing.T) {
	want, err := generate("testdata")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "ecmaregex", "tables.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/ecmaregex/tables.go is stale; run go generate ./... in benchmarks/schema")
	}
}

// TestPropertiesMatchUnicode checks that each property of package unicode has
// the code points of the binary property files.
func TestPropertiesMatchUnicode(t *testing.T) {
	properties, err := binaryProperties("testdata", unicode.Version)
	if err != nil {
		t.Fatal(err)
	}
	for name, table := range unicode.Properties {
		var want []codeRange
		for _, r := range table.R16 {
			for c := uint32(r.Lo); c <= uint32(r.Hi); c += uint32(r.Stride) {
				want = append(want, codeRange{rune(c), rune(c)})
			}
		}
		for _, r := range table.R32 {
			for c := r.Lo; c <= r.Hi; c += r.Stride {
				want = append(want, codeRange{rune(c), rune(c)})
			}
		}
		// Package unicode keeps STerm, the old name of Sentence_Terminal.
		if name == "STerm" {
			name = "Sentence_Terminal"
		}
		if !slices.Equal(properties[name], normalize(want)) {
			t.Errorf("property %s differs from package unicode", name)
		}
	}
}

// TestCaseFoldingMatchesSimpleFold checks that the C and S mappings of
// CaseFolding.txt make the same classes as the orbits of unicode.SimpleFold.
// Canonicalize of ECMA-262 uses these mappings with the u flag, and Schemata
// translates a pattern under i to Go regexp, which folds with SimpleFold.
func TestCaseFoldingMatchesSimpleFold(t *testing.T) {
	lines, err := readUCD("testdata", "CaseFolding.txt", unicode.Version)
	if err != nil {
		t.Fatal(err)
	}
	fold := map[rune]rune{}
	for _, line := range lines {
		if status := line.fields[0]; status != "C" && status != "S" {
			continue
		}
		to, err := strconv.ParseUint(line.fields[1], 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		fold[line.r.lo] = rune(to)
	}
	canonical := func(c rune) rune {
		if to, ok := fold[c]; ok {
			return to
		}
		return c
	}
	// The class of c is the code points with the canonical code point of c.
	classes := map[rune]int{}
	for c := rune(0); c <= unicode.MaxRune; c++ {
		classes[canonical(c)]++
	}
	// An orbit inside the class of c, with the size of the class, is the
	// class.
	for c := rune(0); c <= unicode.MaxRune; c++ {
		size := 1
		for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
			if canonical(f) != canonical(c) {
				t.Fatalf("%U and %U: SimpleFold joins them; CaseFolding.txt does not", c, f)
			}
			size++
		}
		if size != classes[canonical(c)] {
			t.Fatalf("%U: the SimpleFold orbit has %d code points; the CaseFolding.txt class has %d", c, size, classes[canonical(c)])
		}
	}
}
