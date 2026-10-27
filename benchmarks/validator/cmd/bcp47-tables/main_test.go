package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestTablesCurrent checks that the committed tables match x/text and the
// pinned go-playground source.
func TestTablesCurrent(t *testing.T) {
	want, err := generate(filepath.Join("..", "..", "testdata", "upstream"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "internal", "bcp47", "tables.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/bcp47/tables.go is stale; run go generate ./... in benchmarks/validator")
	}
}
