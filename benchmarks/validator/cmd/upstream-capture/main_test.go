package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func TestInstrumentCallsiteAndSingleEvaluation(t *testing.T) {
	source := []byte("package validator\nfunc TestFixture(t *testing.T) {\n err:=validate.Var(next(),\"alpha\")\n Equal(t,err,nil)\n validate.StructPartial(input,fields...)\n}\n")
	got, err := instrument(source)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "fixture.go", got, 0)
	if err != nil {
		t.Fatal(err)
	}
	nextCalls, assertions, wrapped := 0, 0, 0
	ast.Inspect(file, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := c.Fun.(*ast.Ident)
		if !ok {
			return true
		}
		switch id.Name {
		case "next":
			nextCalls++
		case "Equal":
			assertions++
		case "veloCaptureVar", "veloCaptureStructPartial":
			wrapped++
			fn, _ := strconv.Unquote(c.Args[1].(*ast.BasicLit).Value)
			line, _ := strconv.Atoi(c.Args[2].(*ast.BasicLit).Value)
			if fn != "TestFixture" || (line != 3 && line != 5) {
				t.Errorf("lost source location: %s:%d", fn, line)
			}
			if id.Name == "veloCaptureStructPartial" && !c.Ellipsis.IsValid() {
				t.Error("lost variadic fields")
			}
		}
		return true
	})
	if nextCalls != 1 || assertions != 1 || wrapped != 2 {
		t.Fatalf("calls changed: next=%d assertions=%d wrapped=%d", nextCalls, assertions, wrapped)
	}
}
