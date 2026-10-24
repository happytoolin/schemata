package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestTablesCurrent checks that the committed tables match the files in
// testdata.
func TestTablesCurrent(t *testing.T) {
	want, err := generate("testdata")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "schema_ecmaregex_tables.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("schema_ecmaregex_tables.go is stale; run go generate ./... in benchmarks/schema")
	}
}
