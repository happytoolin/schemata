package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	put(t, "go.mod", fmt.Sprintf("module example.com/models\n\ngo 1.27.1\n\nrequire github.com/happytoolin/velo v0.0.0\nreplace github.com/happytoolin/velo => %q\n", filepath.ToSlash(root)))
	for name, text := range files {
		put(t, name, text)
	}
	return dir
}

func put(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPackageTree(t *testing.T) {
	fixture(t, map[string]string{
		"domain/signup.go":  "package domain; type Signup struct { Name string `json:\"name\" velo:\"required\"`; Address Address `json:\"address\"` }",
		"domain/address.go": "package domain; type Address struct { City string `json:\"city\" velo:\"required\"` }",
		"domain/service.go": "package domain; type service struct { private map[string]any }; type Box[T any] struct { value T }",
		"domain/ignored.go": "//go:build velo_excluded\n\npackage domain; type Bad struct { N int `velo:\"unknown\"` }",
		"domain/models_test.go": `package domain
import (
    "testing"
    "github.com/happytoolin/velo"
)
// Test-only types must not be selected by the generator.
type Bad struct { N int ` + "`velo:\"unknown\"`" + ` }
func TestGenerated(t *testing.T) {
    value := Signup{Name: "Ada", Address: Address{City: "London"}}
    if !value.Check() || value.Validate() != nil || len(value.AppendIssues(nil, 8)) != 0 {
        t.Fatal("valid input rejected")
    }
    value.Name = ""
    value.Address.City = ""
    first := velo.Issue{Path: "/name", Rule: "required"}
    issues := value.AppendIssues(nil, 8)
    if value.Check() || value.Validate() != first || len(issues) != 2 || issues[0] != first || issues[1].Path != "/address/city" {
        t.Fatal("invalid input or order", issues)
    }
    prefix := velo.Issue{Path: "/existing", Rule: "example"}
    issues = value.AppendIssues([]velo.Issue{prefix}, 1)
    if len(issues) != 2 || issues[0] != prefix || issues[1] != first {
        t.Fatal("issue limit or prefix", issues)
    }
}
`,
		"config/config.go": "package config; type Config struct { Port int `velo:\"min=1,max=65535\"` }",
		"plain/plain.go":   "package plain; type service struct { private map[string]any }",
	})
	if err := run([]string{"-check", "./..."}); err == nil {
		t.Fatal("missing output passed -check")
	}
	if err := run([]string{"./..."}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"domain/velo.gen.go", "config/velo.gen.go"} {
		before := read(t, name)
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"./..."}); err != nil {
			t.Fatal(err)
		}
		after, err := os.Stat(name)
		if err != nil || !bytes.Equal(before, read(t, name)) || info.ModTime() != after.ModTime() {
			t.Fatal("unchanged generation rewrote the output", err)
		}
	}
	if _, err := os.Stat("plain/velo.gen.go"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("untagged package got generated output", err)
	}
	if err := run([]string{"-check", "./..."}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package tests: %v\n%s", err, output)
	}
	// Checking stale output does not write. A subsequent run replaces it.
	put(t, "domain/address.go", "package domain; type Address struct { City string `json:\"city\" velo:\"required,min=2\"` }")
	before := read(t, "domain/velo.gen.go")
	if err := run([]string{"-check", "./..."}); err == nil || !bytes.Equal(before, read(t, "domain/velo.gen.go")) {
		t.Fatal("-check failed to report stale code without changing it", err)
	}
	if err := run([]string{"./..."}); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(before, read(t, "domain/velo.gen.go")) {
		t.Fatal("changed rule was not regenerated")
	}
}

func TestDefaultPackageAndLegacySelection(t *testing.T) {
	fixture(t, map[string]string{
		"models.go": "package sample; type Input struct { N int `velo:\"min=1\"` }; type Plain struct { N int }",
	})
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-check"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(read(t, "velo.gen.go")), "*Plain") {
		t.Fatal("selected untagged type")
	}
	if err := run([]string{"-type", "Plain"}); err != nil {
		t.Fatal(err)
	}
	want := read(t, "velo.gen.go")
	if strings.Contains(string(want), "*Input") || !strings.Contains(string(want), "*Plain") {
		t.Fatal("explicit selection failed")
	}
	if err := run([]string{"-input", "models.go", "-type", "Plain", "-check"}); err != nil {
		t.Fatal("legacy mode changed", err)
	}
	if !bytes.Equal(want, read(t, "velo.gen.go")) {
		t.Fatal("legacy check wrote output")
	}
}

func TestDiscoveryFailuresDoNotWrite(t *testing.T) {
	for _, tc := range []struct{ name, bad, want string }{
		{"unknown rule", "package bad; type Input struct { N int `velo:\"unknown\"` }", "unknown rule"},
		{"method conflict", "package bad; type Input struct { N int `velo:\"min=1\"` }; func (*Input) Check() bool { return true }", "already exists"},
		{"parse error", "package bad; type Input struct {", "bad.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture(t, map[string]string{
				"aaa/models.go": "package aaa; type Input struct { N int `velo:\"min=1\"` }",
				"zzz/bad.go":    tc.bad,
			})
			err := run([]string{"./..."})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
			if _, err := os.Stat("aaa/velo.gen.go"); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("wrote output before all packages passed", err)
			}
		})
	}
}

func TestOutputOwnershipAndRemoval(t *testing.T) {
	fixture(t, map[string]string{
		"aaa/models.go":   "package aaa; type Input struct { N int `velo:\"min=1\"` }",
		"zzz/models.go":   "package zzz; type Input struct { N int `velo:\"min=1\"` }",
		"zzz/velo.gen.go": "package zzz // hand written\n",
	})
	before := read(t, "zzz/velo.gen.go")
	if err := run([]string{"./..."}); err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatal("overwrote user file", err)
	}
	if !bytes.Equal(before, read(t, "zzz/velo.gen.go")) {
		t.Fatal("user file changed")
	}
	if _, err := os.Stat("aaa/velo.gen.go"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote output before checking every destination", err)
	}
	if err := run([]string{"./aaa"}); err != nil {
		t.Fatal(err)
	}
	put(t, "aaa/models.go", "package aaa; type Input struct { N int }")
	if err := run([]string{"-check", "./aaa"}); err == nil {
		t.Fatal("obsolete generated methods passed -check")
	}
	if err := run([]string{"./aaa"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("aaa/velo.gen.go"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("obsolete output remained", err)
	}
	if err := run([]string{"-check", "./aaa"}); err != nil {
		t.Fatal(err)
	}
	put(t, "zzz/models.go", "package zzz; type Input struct { N int }")
	if err := run([]string{"./zzz"}); err != nil || !bytes.Equal(before, read(t, "zzz/velo.gen.go")) {
		t.Fatal("removed a handwritten file in an untagged package", err)
	}
}

func TestBuildTagsAndBadArguments(t *testing.T) {
	fixture(t, map[string]string{
		"models.go": "package sample; type Input struct { N int `velo:\"min=1\"` }",
		"tagged.go": "//go:build velo_extra\n\npackage sample; type Extra struct { N int `velo:\"min=2\"` }",
	})
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(read(t, "velo.gen.go")), "*Extra") {
		t.Fatal("selected an inactive build tag")
	}
	t.Setenv("GOFLAGS", "-tags=velo_extra")
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(read(t, "velo.gen.go")), "*Extra") {
		t.Fatal("ignored active build tag")
	}
	for _, args := range [][]string{
		{"-input", "models.go", "."},
		{"-input", "models.go", "-output", "models.go"},
		{"-output", "../velo.gen.go"},
		{"-output", "velo_test.go"},
		{"-output", "_velo.go"},
		{"-type", "Missing"},
		{"./missing/..."},
		{"fmt"},
	} {
		if err := run(args); err == nil {
			t.Errorf("accepted invalid args %q", args)
		}
	}
}

func TestImportedModels(t *testing.T) {
	fixture(t, map[string]string{
		"domain/model.go":   "package domain; import renamed \"example.com/models/location\"; type Input struct { Addresses []*renamed.Address `json:\"addresses\" velo:\"dive,required\"`; A *int `velo:\"min=0\"` }",
		"location/model.go": "package places; import \"example.com/models/codes\"; type Address struct { City string `json:\"city\" velo:\"min=2\"`; Country codes.Country `json:\"country\"` }",
		"codes/model.go":    "package codes; type Country struct { Code string `json:\"code\" velo:\"len=2\"` }",
		"domain/model_test.go": `package domain
import (
    "testing"
    "example.com/models/location"
    "github.com/happytoolin/velo"
)
func TestImported(t *testing.T) {
    v := Input{Addresses: []*places.Address{{City:"x"}}}
    want := velo.Issue{Path:"/addresses/0/city",Rule:"min"}
    if v.Check() || v.Validate()!=want || len(v.AppendIssues(nil,0))!=2 { t.Fatal(v.AppendIssues(nil,0)) }
}
`,
	})
	if err := run([]string{"./domain"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("location/velo.gen.go"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("wrote to imported package")
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "./...")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated imported models: %v\n%s", err, out)
	}
	put(t, "codes/model.go", "package codes; type Country struct { Code string `json:\"code\" velo:\"len=3\"` }")
	if err := run([]string{"-check", "./domain"}); err == nil {
		t.Fatal("missed imported rule change")
	}
	put(t, "codes/model.go", "package codes; type Country struct { Code string `velo:\"unknown\"` }")
	before := read(t, "domain/velo.gen.go")
	if err := run([]string{"./domain"}); err == nil {
		t.Fatal("skipped unsupported imported assertion")
	}
	if !bytes.Equal(before, read(t, "domain/velo.gen.go")) {
		t.Fatal("wrote after import failure")
	}
}

func TestDefaultImportNameAndBuildTags(t *testing.T) {
	fixture(t, map[string]string{
		"models.go":           "package sample; import \"example.com/models/location\"; type Input struct { Address places.Address `velo:\"\"` }",
		"location/base.go":    "//go:build !special\n\npackage places; type Address struct { City string `velo:\"min=2\"` }",
		"location/special.go": "//go:build special\n\npackage places; type Address struct { City string `velo:\"min=3\"` }",
	})
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	before := read(t, "velo.gen.go")
	t.Setenv("GOFLAGS", "-tags=special")
	if err := run([]string{"-check"}); err == nil {
		t.Fatal("ignored imported build configuration")
	}
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(before, read(t, "velo.gen.go")) {
		t.Fatal("imported build configuration did not change checks")
	}
}
