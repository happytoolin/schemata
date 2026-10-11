// Command upstream-capture records inputs while the pinned upstream tests run.
package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
)

//go:embed recorder.txt
var recorder []byte

func main() {
	source := flag.String("source", "testdata/upstream", "pinned source directory")
	output := flag.String("output", "testdata/captures.json", "capture file")
	flag.Parse()
	if err := run(*source, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(source, output string) error {
	manifest, err := os.ReadFile(filepath.Join(source, "manifest.json"))
	if err != nil {
		return err
	}
	var pin struct {
		Version string            `json:"version"`
		SHA256  map[string]string `json:"sha256"`
	}
	if err := json.Unmarshal(manifest, &pin); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "velo-upstream-capture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	for _, name := range slices.Sorted(maps.Keys(pin.SHA256)) {
		body, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != pin.SHA256[name] {
			return fmt.Errorf("upstream checksum mismatch: %s", name)
		}
		if name == "validator_test.go" {
			body, err = instrument(body)
			if err != nil {
				return err
			}
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), body, 0644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "velo_capture_test.go"), recorder, 0644); err != nil {
		return err
	}
	result := filepath.Join(dir, "captures.json")
	cmd := exec.Command("go", "test", "-count=1", "-timeout=3m", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "VELO_CAPTURE_OUTPUT="+result, "VELO_CAPTURE_VERSION="+pin.Version)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("upstream suite failed; capture not saved: %w", err)
	}
	data, err := os.ReadFile(result)
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, data, 0644); err != nil {
		return err
	}
	hash := func(body []byte) string { sum := sha256.Sum256(body); return hex.EncodeToString(sum[:]) }
	self, err := os.ReadFile(filepath.Join(source, "..", "..", "cmd", "upstream-capture", "main.go"))
	if err != nil {
		return err
	}
	metadata := struct {
		CaptureSHA256 string            `json:"capture_sha256"`
		SourceSHA256  string            `json:"source_manifest_sha256"`
		Recorder      map[string]string `json:"recorder_sha256"`
		GoVersion     string            `json:"go_version"`
	}{hash(data), hash(manifest), map[string]string{"main.go": hash(self), "recorder.txt": hash(recorder)}, runtime.Version()}
	encoded, err := json.Marshal(metadata, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	return os.WriteFile(output+".manifest.json", append(encoded, '\n'), 0644)
}

var methods = map[string]bool{
	"Var": true, "VarCtx": true, "VarWithValue": true, "VarWithValueCtx": true,
	"Struct": true, "StructCtx": true, "StructPartial": true, "StructPartialCtx": true,
	"StructExcept": true, "StructExceptCtx": true, "StructFiltered": true, "StructFilteredCtx": true,
}

func instrument(source []byte) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "validator_test.go", source, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !methods[sel.Sel.Name] {
				return true
			}
			line := fset.Position(call.Pos()).Line
			call.Fun = ast.NewIdent("veloCapture" + sel.Sel.Name)
			prefix := []ast.Expr{sel.X,
				&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(fn.Name.Name)},
				&ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(line)},
			}
			call.Args = append(prefix, call.Args...)
			return true
		})
	}
	var out bytes.Buffer
	if err := format.Node(&out, fset, file); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
