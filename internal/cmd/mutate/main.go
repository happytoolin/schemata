// Mutate runs a mutation test. It changes one operator in a Go source file,
// runs the selected tests against that change, and reports each change that
// every test run accepts. Such a "lived" mutant marks code that no test
// checks, or a change that does not alter behavior.
//
// Usage:
//
//	go run ./internal/cmd/mutate [flags] dir
//
// Mutate changes the non-test, non-generated Go files in dir. It passes each
// changed file to go test with -overlay, so the files on disk do not change,
// and mutants run in parallel. It first runs the tests once without a change
// and stops if they fail. The flags are:
//
//	-test module:pattern
//		Run go test for pattern in the module directory. Repeat the flag
//		to add test runs; a mutant lives only if all runs pass. Mutate
//		stops at the first run that fails. The default is dir:. (the
//		package itself).
//	-files regexp
//		Change only the files whose base name matches.
//	-run regexp
//		Pass -run to each go test.
//	-skip regexp
//		Pass -skip to each go test. Skip a test that cannot run in
//		parallel with itself, such as a test that needs a socket that
//		another test process serves; it fails at random and kills
//		mutants falsely.
//	-workers n
//		Run n mutants at a time (default: half the CPUs).
//	-timeout d
//		Count a test run that takes longer than d as a failure (default 2m).
//	-out file
//		Write one JSON line for each mutant.
//	-lived file
//		Run only the mutants that lived in an earlier -out file. The
//		file can come from another checkout of the same directory.
//
// The changes are: < and <= swap, > and >= swap, == and != swap, && and ||
// swap, + and - swap, ++ and -- swap, ! is removed, and a returned true or
// false is inverted. A change that does not compile is "not viable".
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type testRun struct{ dir, pattern string }

type tests []testRun

func (t *tests) String() string { return fmt.Sprint(*t) }

func (t *tests) Set(s string) error {
	dir, pattern, ok := strings.Cut(s, ":")
	if !ok || dir == "" || pattern == "" {
		return errors.New("want module:pattern")
	}
	*t = append(*t, testRun{dir, pattern})
	return nil
}

// mutant is one changed span of one file.
type mutant struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Change string `json:"change"`
	Source string `json:"source"`
	Status string `json:"status"`
	// Test is the first test that failed, for a killed mutant.
	Test   string `json:"test,omitempty"`
	offset int
	length int
	text   string
}

// options holds the go test settings of each test run.
type options struct {
	run, skip string
	timeout   time.Duration
}

func main() {
	var runs tests
	var opts options
	flag.Var(&runs, "test", "module:pattern to test (repeatable)")
	files := flag.String("files", "", "only change files whose base name matches")
	flag.StringVar(&opts.run, "run", "", "go test -run pattern")
	flag.StringVar(&opts.skip, "skip", "", "go test -skip pattern")
	workers := flag.Int("workers", max(1, runtime.NumCPU()/2), "mutants at a time")
	flag.DurationVar(&opts.timeout, "timeout", 2*time.Minute, "time limit of one test run")
	out := flag.String("out", "", "JSON lines output file")
	lived := flag.String("lived", "", "run only the mutants that lived in this -out file")
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	// The overlay names files by path, and go test resolves the module
	// directory without symbolic links, so the paths here must not have them.
	dir, err := realPath(flag.Arg(0))
	if err != nil {
		fatal(err)
	}
	if runs, err = resolveRuns(runs, dir); err != nil {
		fatal(err)
	}
	mutants, sources, err := selectMutants(dir, *files, *lived)
	if err != nil {
		fatal(err)
	}
	work, err := os.MkdirTemp("", "mutate-")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(work)
	// A test that fails without a change would kill every mutant.
	for _, r := range runs {
		if output, err := goTest(r, "", opts); err != nil {
			fatal(fmt.Errorf("the tests of %s fail without a change: %w\n%s", filepath.Join(r.dir, r.pattern), err, output))
		}
	}
	fmt.Fprintf(os.Stderr, "%d mutants in %s\n", len(mutants), dir)
	testAll(mutants, sources, work, runs, opts, *workers)
	report(mutants, dir, *out)
}

// resolveRuns returns the test runs without symbolic links in their
// directories. With no runs, it returns one run of the package in dir.
func resolveRuns(runs tests, dir string) (tests, error) {
	if len(runs) == 0 {
		runs = tests{{dir, "."}}
	}
	for i := range runs {
		var err error
		if runs[i].dir, err = realPath(runs[i].dir); err != nil {
			return nil, err
		}
	}
	return runs, nil
}

// selectMutants returns the mutants of the files in dir whose base name
// matches the files pattern, and the source of each file. When lived is not
// empty, it keeps only the mutants that lived in that -out file.
func selectMutants(dir, files, lived string) ([]mutant, map[string][]byte, error) {
	var filter *regexp.Regexp
	if files != "" {
		filter = regexp.MustCompile(files)
	}
	mutants, sources, err := find(dir, filter)
	if err != nil {
		return nil, nil, err
	}
	if lived != "" {
		if mutants, err = onlyLived(mutants, lived); err != nil {
			return nil, nil, err
		}
	}
	return mutants, sources, nil
}

// testAll tests the mutants with the given number of workers and records
// the status of each one. It reports each mutant that lives as it finishes.
func testAll(mutants []mutant, sources map[string][]byte, work string, runs tests, opts options, workers int) {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		done int
		next = make(chan int)
	)
	for w := range workers {
		wg.Go(func() {
			for i := range next {
				m := &mutants[i]
				m.Status, m.Test = test(m, sources[m.File], filepath.Join(work, strconv.Itoa(w)), runs, opts)
				mu.Lock()
				done++
				if m.Status == "lived" {
					fmt.Fprintf(os.Stderr, "[%d/%d] lived %s:%d:%d %s\n", done, len(mutants), m.File, m.Line, m.Column, m.Change)
				}
				mu.Unlock()
			}
		})
	}
	for i := range mutants {
		next <- i
	}
	close(next)
	wg.Wait()
}

// report writes one JSON line for each mutant to the file out, when out is
// not empty. It then prints the mutants that lived and the counts.
func report(mutants []mutant, dir, out string) {
	counts := map[string]int{}
	var lines bytes.Buffer
	for _, m := range mutants {
		counts[m.Status]++
		b, err := json.Marshal(m)
		if err != nil {
			fatal(err)
		}
		lines.Write(append(b, '\n'))
	}
	if out != "" {
		if err := os.WriteFile(out, lines.Bytes(), 0o644); err != nil {
			fatal(err)
		}
	}
	for _, m := range mutants {
		if m.Status == "lived" {
			rel, _ := filepath.Rel(dir, m.File)
			fmt.Printf("lived %s:%d:%d %s\t%s\n", rel, m.Line, m.Column, m.Change, m.Source)
		}
	}
	killed := counts["killed"]
	fmt.Printf("killed %d, lived %d, not viable %d (%.1f%% of viable mutants killed)\n",
		killed, counts["lived"], counts["not viable"], 100*float64(killed)/float64(max(1, killed+counts["lived"])))
}

// find returns the mutants of the Go files in dir and the source of each file.
func find(dir string, filter *regexp.Regexp) ([]mutant, map[string][]byte, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, nil, err
	}
	var mutants []mutant
	sources := map[string][]byte{}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") || filter != nil && !filter.MatchString(filepath.Base(name)) {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, nil, err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, nil, err
		}
		if ast.IsGenerated(file) {
			continue
		}
		sources[name] = src
		mutants = append(mutants, fileMutants(fset, file, name, src)...)
	}
	slices.SortFunc(mutants, func(a, b mutant) int {
		return strings.Compare(fmt.Sprintf("%s:%08d", a.File, a.offset), fmt.Sprintf("%s:%08d", b.File, b.offset))
	})
	return mutants, sources, nil
}

// swaps holds the operators that each binary operator changes to.
var swaps = map[token.Token][]token.Token{
	token.LSS: {token.LEQ, token.GEQ}, token.LEQ: {token.LSS, token.GTR},
	token.GTR: {token.GEQ, token.LEQ}, token.GEQ: {token.GTR, token.LSS},
	token.EQL: {token.NEQ}, token.NEQ: {token.EQL},
	token.LAND: {token.LOR}, token.LOR: {token.LAND},
	token.ADD: {token.SUB}, token.SUB: {token.ADD},
}

// fileMutants returns the mutants of file, which fset parsed from the file
// name with the source src.
func fileMutants(fset *token.FileSet, file *ast.File, name string, src []byte) []mutant {
	var mutants []mutant
	add := func(pos token.Pos, length int, text, change string) {
		p := fset.Position(pos)
		line := src[p.Offset-p.Column+1:]
		if i := bytes.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		mutants = append(mutants, mutant{File: name, Line: p.Line, Column: p.Column, Change: change,
			Source: strings.TrimSpace(string(line)), offset: p.Offset, length: length, text: text})
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			for _, to := range swaps[n.Op] {
				add(n.OpPos, len(n.Op.String()), to.String(), n.Op.String()+" → "+to.String())
			}
		case *ast.UnaryExpr:
			if n.Op == token.NOT {
				add(n.OpPos, 1, "", "remove !")
			}
		case *ast.IncDecStmt:
			to := map[token.Token]token.Token{token.INC: token.DEC, token.DEC: token.INC}[n.Tok]
			add(n.TokPos, 2, to.String(), n.Tok.String()+" → "+to.String())
		case *ast.ReturnStmt:
			for _, id := range boolResults(n) {
				to := map[string]string{"true": "false", "false": "true"}[id.Name]
				add(id.Pos(), len(id.Name), to, "return "+id.Name+" → "+to)
			}
		}
		return true
	})
	return mutants
}

// boolResults returns the results of n that are the identifier true or false.
func boolResults(n *ast.ReturnStmt) []*ast.Ident {
	var ids []*ast.Ident
	for _, r := range n.Results {
		if id, ok := r.(*ast.Ident); ok && (id.Name == "true" || id.Name == "false") {
			ids = append(ids, id)
		}
	}
	return ids
}

// onlyLived returns the mutants that have the status "lived" in the JSON lines
// file name.
func onlyLived(mutants []mutant, name string) ([]mutant, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	type key struct {
		file, change string
		line, column int
	}
	keep := map[key]bool{}
	for line := range bytes.Lines(b) {
		var m mutant
		if err := json.Unmarshal(line, &m); err != nil {
			return nil, err
		}
		if m.Status == "lived" {
			keep[key{filepath.Base(m.File), m.Change, m.Line, m.Column}] = true
		}
	}
	return slices.DeleteFunc(mutants, func(m mutant) bool { return !keep[key{filepath.Base(m.File), m.Change, m.Line, m.Column}] }), nil
}

// test runs the test runs against m and returns its status, and the first
// failed test of a killed mutant.
func test(m *mutant, src []byte, work string, runs tests, opts options) (status, failed string) {
	if err := os.MkdirAll(work, 0o755); err != nil {
		fatal(err)
	}
	changed := slices.Concat(src[:m.offset], []byte(m.text), src[m.offset+m.length:])
	file := filepath.Join(work, filepath.Base(m.File))
	overlay := filepath.Join(work, "overlay.json")
	b, err := json.Marshal(map[string]map[string]string{"Replace": {m.File: file}})
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(file, changed, 0o644); err != nil {
		fatal(err)
	}
	if err := os.WriteFile(overlay, b, 0o644); err != nil {
		fatal(err)
	}
	for i, r := range runs {
		output, err := goTest(r, overlay, opts)
		if err == nil {
			continue
		}
		// A change that does not compile fails the first run in the build.
		if i == 0 && buildFailed(output) {
			return "not viable", ""
		}
		return "killed", firstFailure(output)
	}
	return "lived", ""
}

// goTest runs go test for r, with the overlay file when it is not empty.
func goTest(r testRun, overlay string, opts options) ([]byte, error) {
	args := []string{"test", "-count=1", "-failfast", "-timeout=" + opts.timeout.String()}
	if overlay != "" {
		args = append(args, "-overlay="+overlay)
	}
	if opts.run != "" {
		args = append(args, "-run="+opts.run)
	}
	if opts.skip != "" {
		args = append(args, "-skip="+opts.skip)
	}
	ctx, cancel := context.WithTimeout(context.Background(), opts.timeout+30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append(args, r.pattern)...)
	cmd.Dir = r.dir
	// Environ sets PWD to Dir.
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOFLAGS=")
	return cmd.CombinedOutput()
}

// firstFailure returns the name of the first failed test in go test output,
// with its deepest failed subtest. It returns the first output line when no
// test failed, such as after a panic in TestMain.
func firstFailure(output []byte) string {
	failed := ""
	for line := range bytes.Lines(output) {
		name, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("--- FAIL: "))
		if !ok {
			continue
		}
		name, _, _ = bytes.Cut(name, []byte(" "))
		if failed == "" || strings.HasPrefix(string(name), failed+"/") {
			failed = string(name)
		}
	}
	if failed == "" {
		failed, _, _ = strings.Cut(string(output), "\n")
	}
	return failed
}

// buildFailed reports whether go test output shows a compile error.
func buildFailed(output []byte) bool {
	s := bufio.NewScanner(bytes.NewReader(output))
	for s.Scan() {
		line := s.Text()
		if strings.HasPrefix(line, "FAIL") && (strings.Contains(line, "[build failed]") || strings.Contains(line, "[setup failed]")) {
			return true
		}
	}
	return false
}

// realPath returns the absolute path of name without symbolic links.
func realPath(name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "mutate:", err)
	os.Exit(1)
}
