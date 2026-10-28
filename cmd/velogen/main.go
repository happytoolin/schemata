// Velogen generates typed validation methods from velo struct tags.
//
// Usage:
//
//	velogen [flags] [packages]
//
// Velogen writes velo.gen.go in each selected package that has a struct with a
// velo field tag. The file adds IsValid, Validate, ValidateAll, and DecodeJSON
// methods to each tagged struct. With no package pattern, velogen
// uses the current package. Use ./... for a package tree.
//
// The flags are:
//
//	-check
//		Report missing, stale, or obsolete output without writing files.
//	-type Signup,Payload
//		Select named structs instead of the structs with velo tags.
//	-output name
//		Set the generated file name in each package (default velo.gen.go).
//	-runtime path
//		Set the import path of the Velo runtime, for a fork.
//
// Velogen checks every selected package before it writes a file. An
// unsupported rule or field type stops generation with an error.
//
// Add this directive to one file of each package that owns models:
//
//	//go:generate go run github.com/happytoolin/velo/cmd/velogen
package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/happytoolin/velo/internal/gen"
)

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "velogen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("velogen", flag.ContinueOnError)
	types := flags.String("type", "", "optional comma-separated struct names; default: structs with velo tags")
	output := flags.String("output", "velo.gen.go", "generated filename in each package")
	runtimeImport := flags.String("runtime", "github.com/happytoolin/velo", "import path of the Velo runtime")
	check := flags.Bool("check", false, "verify output without writing it")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: velogen [flags] [packages]\n\nDefault package: .; use ./... for a package tree.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	var names []string
	if *types != "" {
		for name := range strings.SplitSeq(*types, ",") {
			names = append(names, strings.TrimSpace(name))
		}
	}
	if !outputName(*output) {
		return errors.New("-output must be a non-test Go filename")
	}
	patterns := flags.Args()
	if len(patterns) == 0 {
		patterns = []string{"."}
	}
	packages, err := listPackages(patterns)
	if err != nil {
		return err
	}
	cache := sourceCache{}
	changes, err := generate(packages, *output, gen.Config{Types: names, Runtime: *runtimeImport, Loader: cache.load})
	if err != nil {
		return err
	}
	// Check every package and destination before changing any generated file.
	pending, err := pendingChanges(changes, *check)
	if err != nil {
		return err
	}
	for _, c := range pending {
		if err := c.write(); err != nil {
			return err
		}
	}
	return nil
}

// outputName reports whether name can be the name of the generated file: a
// Go file that is not a test and that the go command does not ignore.
func outputName(name string) bool {
	return filepath.Base(name) == name && strings.HasSuffix(name, ".go") &&
		!strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
}

// sourceCache holds the sources of the imported packages that the generator
// reads, by import path.
type sourceCache map[string]map[string][]byte

// load returns the sources of the imported package path.
func (c sourceCache) load(path string) (map[string][]byte, error) {
	if src, ok := c[path]; ok {
		return src, nil
	}
	deps, err := listPackages([]string{path})
	if err != nil {
		return nil, err
	}
	if len(deps) != 1 {
		return nil, fmt.Errorf("expected one imported package: %s", path)
	}
	src, err := packageSources(deps[0], "")
	if err == nil {
		c[path] = src
	}
	return src, err
}

// generate returns the generated file output of each package. config holds
// the settings that every package shares.
func generate(packages []goPackage, output string, config gen.Config) ([]change, error) {
	var changes []change
	for _, pkg := range packages {
		if pkg.Module == nil || !pkg.Module.Main {
			return nil, fmt.Errorf("%s: generation is restricted to the main module or workspace modules", pkg.ImportPath)
		}
		out := filepath.Join(pkg.Dir, output)
		sources, err := packageSources(pkg, out)
		if err != nil {
			return nil, err
		}
		config.Sources = sources
		code, err := gen.Generate(config)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", pkg.ImportPath, err)
		}
		changes = append(changes, change{out, code})
	}
	return changes, nil
}

// pendingChanges returns the changes that differ from the files on disk. It
// fails for a file that velogen does not own, and in check mode for any
// change.
func pendingChanges(changes []change, check bool) ([]change, error) {
	var pending []change
	for _, c := range changes {
		previous, err := os.ReadFile(c.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		owned := bytes.HasPrefix(previous, []byte(gen.Header))
		if c.code == nil && !owned || bytes.Equal(previous, c.code) {
			continue
		}
		if err == nil && !owned {
			return nil, fmt.Errorf("refusing to overwrite a file not generated by velogen: %s", c.path)
		}
		if check {
			return nil, fmt.Errorf("%s is missing or stale; run velogen or go generate", c.path)
		}
		pending = append(pending, c)
	}
	return pending, nil
}

type goPackage struct {
	Dir, ImportPath   string
	GoFiles, CgoFiles []string
	Module            *struct{ Main bool }
}

func packageSources(pkg goPackage, output string) (map[string][]byte, error) {
	sources := map[string][]byte{}
	for _, name := range append(pkg.GoFiles, pkg.CgoFiles...) {
		path := filepath.Join(pkg.Dir, name)
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if (output == "" || path == output) && bytes.HasPrefix(src, []byte(gen.Header)) {
			continue
		}
		sources[path] = src
	}
	return sources, nil
}

func listPackages(patterns []string) ([]goPackage, error) {
	// -find selects source files without loading dependencies or type-checking.
	// This works before the generated methods exist and respects GOFLAGS/GOOS/GOARCH.
	args := append([]string{"list", "-find", "-json=Dir,ImportPath,GoFiles,CgoFiles,Module"}, patterns...)
	cmd := exec.Command("go", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(data))
	var packages []goPackage
	for {
		var pkg goPackage
		err := json.UnmarshalDecode(decoder, &pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("decode go list: %w", err)
		}
		packages = append(packages, pkg)
	}
	if len(packages) == 0 {
		return nil, fmt.Errorf("no packages matched %s", strings.Join(patterns, " "))
	}
	return packages, nil
}

type change struct {
	path string
	code []byte // nil removes an obsolete file owned by velogen.
}

func (c change) write() error {
	if c.code == nil {
		return os.Remove(c.path)
	}
	temp, err := os.CreateTemp(filepath.Dir(c.path), ".velo-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(c.code); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Chmod(0o644); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), c.path)
}
