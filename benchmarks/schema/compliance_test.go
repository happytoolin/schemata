package compare

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	stdjson "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	google "github.com/google/jsonschema-go/jsonschema"
	"github.com/happytoolin/velo/jsonschema"
	kaptinlin "github.com/kaptinlin/jsonschema"
	qri "github.com/qri-io/jsonschema"
	tekuri "github.com/santhosh-tekuri/jsonschema/v6"
	xeipuuv "github.com/xeipuuv/gojsonschema"
)

// complianceOut names the results file of TestCompliance. The test runs only
// with this flag.
var complianceOut = flag.String("compliance", "", "run the official JSON Schema suite on each library and write the results to this JSON file")

// complianceWorker is the environment variable of a worker process. It holds a
// complianceJob as JSON.
const complianceWorker = "VELO_COMPLIANCE_WORKER"

// groupTimeout limits the compile and validation time of one schema group.
const groupTimeout = 30 * time.Second

// A library can give different results in different runs, for example when its
// result depends on the order of a map. Thus each job runs in workerRounds
// separate rounds of worker processes, and a worker compiles and validates each
// schema group groupRuns times.
const (
	workerRounds = 3
	groupRuns    = 20
)

// Each test of a group has one outcome.
const (
	passed   = 'p' // The library gives the expected result.
	failed   = 'f' // The library gives the other result.
	rejected = 'r' // The library returns an error for the schema or the instance.
	crashed  = 'c' // The library panics, stops the process, or passes the time limit.
	unstable = 'u' // The runs of the group give different outcomes. It counts as failed.
)

// complianceDraft is a draft directory of the suite copy.
type complianceDraft struct {
	name, dir, uri string
}

var complianceDrafts = []complianceDraft{
	{"2020-12", "../../jsonschema/testdata/json-schema-suite", "https://json-schema.org/draft/2020-12/schema"},
	{"2019-09", "../../jsonschema/testdata/json-schema-suite/draft2019-09", "https://json-schema.org/draft/2019-09/schema"},
	{"7", "../../jsonschema/testdata/json-schema-suite/draft7", "http://json-schema.org/draft-07/schema"},
	{"6", "../../jsonschema/testdata/json-schema-suite/draft6", "http://json-schema.org/draft-06/schema"},
	{"4", "../../jsonschema/testdata/json-schema-suite/draft4", "http://json-schema.org/draft-04/schema"},
	{"3", "../../jsonschema/testdata/json-schema-suite/draft3", "http://json-schema.org/draft-03/schema"},
	{"v1", "../../jsonschema/testdata/json-schema-suite/v1", "https://json-schema.org/v1"},
}

var complianceKinds = []string{"required", "optional", "format"}

// files returns the suite files of one kind, without the files of Velo.
func (d complianceDraft) files(kind string) ([]string, error) {
	pattern := map[string]string{"required": "/*.json", "optional": "/optional/*.json", "format": "/optional/format/*.json"}[kind]
	if d.name == "v1" && kind == "format" {
		pattern = "/format/*.json"
	}
	files, err := filepath.Glob(d.dir + pattern)
	return slices.DeleteFunc(files, func(file string) bool {
		return strings.HasSuffix(file, "unsupported.json")
	}), err
}

// complianceRun is the input of one compile: the draft, the suite part, and
// the documents that each library loads from memory.
type complianceRun struct {
	draft complianceDraft
	kind  string
	docs  suiteDocuments
}

// validator reports whether instance is valid. An error means that the
// library could not decide.
type validator func(instance []byte) (bool, error)

// complianceLibrary is one library of the comparison. Compile uses the options
// of the library that give the most correct results for the suite part.
type complianceLibrary struct {
	name, module string
	drafts       []string
	settings     map[string]string // Options by suite part, for the report.
	compile      func(schema []byte, r complianceRun) (validator, error)
}

var complianceLibraries = []complianceLibrary{
	{
		name: "Velo", module: "github.com/happytoolin/velo",
		drafts: []string{"2020-12", "2019-09", "7", "6", "4", "3", "v1"},
		settings: map[string]string{
			"required": "DefaultDialect and Loader. v1 adds PreviewV1.",
			"optional": "Adds AssertContent and IgnoreUnknown. v1 adds only AssertContent.",
			"format":   "Adds AssertFormat and IgnoreUnknown. v1 asserts format without options.",
		},
		compile: compileVeloRun,
	},
	{
		name: "santhosh-tekuri/jsonschema", module: "github.com/santhosh-tekuri/jsonschema/v6",
		drafts: []string{"2020-12", "2019-09", "7", "6", "4"},
		settings: map[string]string{
			"required": "DefaultDraft and UseLoader.",
			"optional": "Adds AssertContent.",
			"format":   "Adds AssertFormat.",
		},
		compile: compileTekuriRun,
	},
	{
		name: "kaptinlin/jsonschema", module: "github.com/kaptinlin/jsonschema",
		drafts: []string{"2020-12", "2019-09", "7", "6", "4"},
		settings: map[string]string{
			"required": "SetDefaultDialect and RegisterLoader. ValidateJSON gets the instance bytes.",
			"optional": "The same options.",
			"format":   "Adds SetAssertFormat(true).",
		},
		compile: compileKaptinlinRun,
	},
	{
		name: "google/jsonschema-go", module: "github.com/google/jsonschema-go",
		drafts: []string{"2020-12", "7"},
		settings: map[string]string{
			"required": "The draft URI as $schema when the schema has none, and ResolveOptions.Loader. encoding/json decodes the schema and the instance.",
			"optional": "The same options.",
			"format":   "The same options. The library has no format assertion.",
		},
		compile: compileGoogleRun,
	},
	{
		name: "xeipuuv/gojsonschema", module: "github.com/xeipuuv/gojsonschema",
		drafts: []string{"7", "6", "4"},
		settings: map[string]string{
			"required": "SchemaLoader.Draft. It loads remote documents over HTTP, which the test serves from memory.",
			"optional": "The same options.",
			"format":   "The same options. The library always asserts format.",
		},
		compile: compileXeipuuvRun,
	},
	{
		name: "qri-io/jsonschema", module: "github.com/qri-io/jsonschema",
		drafts: []string{"2019-09"},
		settings: map[string]string{
			"required": "Default options. It loads remote documents over HTTP, which the test serves from memory. encoding/json decodes the schema and the instance.",
			"optional": "The same options.",
			"format":   "The same options. The library always asserts format.",
		},
		compile: compileQriRun,
	},
}

// complianceBase is the base URI of a root schema without $id, for the
// libraries that need one.
const complianceBase = "https://velo.invalid/schema.json"

func compileVeloRun(schema []byte, r complianceRun) (validator, error) {
	o := jsonschema.CompileOptions{DefaultDialect: r.draft.uri, Loader: r.docs.raw, PreviewV1: r.draft.name == "v1"}
	switch r.kind {
	case "optional":
		o.AssertContent = true
		o.IgnoreUnknown = r.draft.name != "v1"
	case "format":
		o.AssertFormat = true
		o.IgnoreUnknown = r.draft.name != "v1"
	}
	s, err := o.Compile(schema)
	if err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) { return s.IsValid(instance), nil }, nil
}

func compileTekuriRun(schema []byte, r complianceRun) (validator, error) {
	drafts := map[string]*tekuri.Draft{"2020-12": tekuri.Draft2020, "2019-09": tekuri.Draft2019, "7": tekuri.Draft7, "6": tekuri.Draft6, "4": tekuri.Draft4}
	c := tekuri.NewCompiler()
	c.DefaultDraft(drafts[r.draft.name])
	c.UseLoader(r.docs)
	switch r.kind {
	case "optional":
		c.AssertContent()
	case "format":
		c.AssertFormat()
	}
	doc, err := tekuri.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		return nil, err
	}
	if err := c.AddResource(complianceBase, doc); err != nil {
		return nil, err
	}
	s, err := c.Compile(complianceBase)
	if err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) {
		value, err := tekuri.UnmarshalJSON(bytes.NewReader(instance))
		if err != nil {
			return false, err
		}
		err = s.Validate(value)
		if _, ok := errors.AsType[*tekuri.ValidationError](err); ok {
			return false, nil
		}
		return err == nil, err
	}, nil
}

func compileKaptinlinRun(schema []byte, r complianceRun) (validator, error) {
	dialects := map[string]kaptinlin.Dialect{"2020-12": kaptinlin.Draft202012, "2019-09": kaptinlin.Draft201909, "7": kaptinlin.Draft7, "6": kaptinlin.Draft6, "4": kaptinlin.Draft4}
	load := func(uri string) (io.ReadCloser, error) {
		uri, _, _ = strings.Cut(uri, "#")
		raw, err := r.docs.raw(uri)
		if err != nil {
			return nil, err
		}
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
	c := kaptinlin.NewCompiler().SetDefaultDialect(dialects[r.draft.name])
	c.RegisterLoader("http", load)
	c.RegisterLoader("https", load)
	if r.kind == "format" {
		c.SetAssertFormat(true)
	}
	s, err := c.Compile(schema)
	if err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) { return s.ValidateJSON(instance).IsValid(), nil }, nil
}

func compileGoogleRun(schema []byte, r complianceRun) (validator, error) {
	var s google.Schema
	if err := stdjson.Unmarshal(schema, &s); err != nil {
		return nil, err
	}
	if s.Schema == "" && r.draft.name != "2020-12" {
		s.Schema = r.draft.uri + "#"
	}
	load := func(uri *url.URL) (*google.Schema, error) {
		u := *uri
		u.Fragment = ""
		raw, err := r.docs.raw(u.String())
		if err != nil {
			return nil, err
		}
		var s google.Schema
		return &s, stdjson.Unmarshal(raw, &s)
	}
	resolved, err := s.Resolve(&google.ResolveOptions{Loader: load})
	if err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) {
		var value any
		if err := stdjson.Unmarshal(instance, &value); err != nil {
			return false, err
		}
		return resolved.Validate(value) == nil, nil
	}, nil
}

func compileXeipuuvRun(schema []byte, r complianceRun) (validator, error) {
	drafts := map[string]xeipuuv.Draft{"7": xeipuuv.Draft7, "6": xeipuuv.Draft6, "4": xeipuuv.Draft4}
	l := xeipuuv.NewSchemaLoader()
	l.Draft = drafts[r.draft.name]
	s, err := l.Compile(xeipuuv.NewBytesLoader(schema))
	if err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) {
		result, err := s.Validate(xeipuuv.NewBytesLoader(instance))
		if err != nil {
			return false, err
		}
		return result.Valid(), nil
	}, nil
}

func compileQriRun(schema []byte, _ complianceRun) (validator, error) {
	qri.ResetSchemaRegistry()
	s := new(qri.Schema)
	if err := stdjson.Unmarshal(schema, s); err != nil {
		return nil, err
	}
	return func(instance []byte) (bool, error) {
		var value any
		if err := stdjson.Unmarshal(instance, &value); err != nil {
			return false, err
		}
		return s.Validate(context.Background(), value).IsValid(), nil
	}, nil
}

// complianceDocuments returns the remote documents of the suite and the
// meta-schemas that Velo embeds, by URI. Velo and Tekuri embed the
// meta-schemas, but other libraries load them.
func complianceDocuments(tb testing.TB) suiteDocuments {
	docs := readSuiteDocuments(tb)
	const dir = "../../jsonschema/metaschema"
	metas := map[string]string{
		"schema.json":          "https://json-schema.org/draft/2020-12/schema",
		"2019-09/schema.json":  "https://json-schema.org/draft/2019-09/schema",
		"draft-07/schema.json": "http://json-schema.org/draft-07/schema",
		"draft-06/schema.json": "http://json-schema.org/draft-06/schema",
		"draft-04/schema.json": "http://json-schema.org/draft-04/schema",
		"draft-03/schema.json": "http://json-schema.org/draft-03/schema",
		"v1/schema.json":       "https://json-schema.org/v1/2026",
	}
	for _, sub := range []string{"meta", "2019-09/meta"} {
		files, err := filepath.Glob(dir + "/" + sub + "/*.json")
		if err != nil {
			tb.Fatal(err)
		}
		draft := map[string]string{"meta": "2020-12", "2019-09/meta": "2019-09"}[sub]
		for _, file := range files {
			metas[sub+"/"+filepath.Base(file)] = "https://json-schema.org/draft/" + draft + "/meta/" + strings.TrimSuffix(filepath.Base(file), ".json")
		}
	}
	for file, uri := range metas {
		raw, err := os.ReadFile(dir + "/" + file)
		if err != nil {
			tb.Fatal(err)
		}
		docs[uri] = raw
		// The libraries can name a meta-schema with the other scheme.
		if other, ok := strings.CutPrefix(uri, "http://"); ok {
			docs["https://"+other] = raw
		} else {
			docs["http://"+strings.TrimPrefix(uri, "https://")] = raw
		}
	}
	docs["https://json-schema.org/v1"] = docs["https://json-schema.org/v1/2026"]
	return docs
}

// RoundTrip serves the documents to the libraries that load over HTTP. Other
// URIs get status 404, so no request reaches the network.
func (d suiteDocuments) RoundTrip(req *http.Request) (*http.Response, error) {
	u := *req.URL
	u.Fragment = ""
	raw, ok := d[u.String()]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
	}
	return &http.Response{
		Status: strconv.Itoa(status) + " " + http.StatusText(status), StatusCode: status,
		Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header:  http.Header{"Content-Type": {"application/json"}},
		Body:    io.NopCloser(bytes.NewReader(raw)),
		Request: req,
	}, nil
}

// complianceGroup is one schema group of a suite file, with the exact bytes of
// each JSON value.
type complianceGroup struct {
	Description string           `json:"description"`
	Schema      jsontext.Value   `json:"schema"`
	Tests       []complianceTest `json:"tests"`
}

type complianceTest struct {
	Data  jsontext.Value `json:"data"`
	Valid bool           `json:"valid"`
}

func readGroups(file string) ([]complianceGroup, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var groups []complianceGroup
	err = json.Unmarshal(raw, &groups)
	return groups, err
}

// complianceJob is the work of one worker process: one library, draft, and
// suite part, from a start position.
type complianceJob struct {
	Library, Draft, Kind string
	File, Group          int
}

// TestComplianceWorker runs a job in a worker process. It writes one line for
// each group: "RESULT", the file index, the group index, and "=" with one
// outcome for each test.
func TestComplianceWorker(t *testing.T) {
	spec := os.Getenv(complianceWorker)
	if spec == "" {
		t.Skip("runs only in a worker process of TestCompliance")
	}
	var job complianceJob
	if err := json.Unmarshal([]byte(spec), &job); err != nil {
		t.Fatal(err)
	}
	lib := complianceLibraries[slices.IndexFunc(complianceLibraries, func(l complianceLibrary) bool { return l.name == job.Library })]
	draft := complianceDrafts[slices.IndexFunc(complianceDrafts, func(d complianceDraft) bool { return d.name == job.Draft })]
	docs := complianceDocuments(t)
	http.DefaultTransport = docs
	run := complianceRun{draft, job.Kind, docs}
	files, err := draft.files(job.Kind)
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(os.Stdout)
	for i := job.File; i < len(files); i++ {
		groups, err := readGroups(files[i])
		if err != nil {
			t.Fatal(err)
		}
		start := 0
		if i == job.File {
			start = job.Group
		}
		for j := start; j < len(groups); j++ {
			fmt.Fprintf(out, "RESULT %d %d =%s\n", i, j, runGroupStable(lib, run, groups[j]))
			if err := out.Flush(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// runGroupStable runs g groupRuns times. A test with different outcomes in
// different runs is unstable.
func runGroupStable(lib complianceLibrary, run complianceRun, g complianceGroup) string {
	result := []byte(runGroup(lib, run, g))
	for range groupRuns - 1 {
		for i, outcome := range []byte(runGroup(lib, run, g)) {
			if outcome != result[i] {
				result[i] = unstable
			}
		}
	}
	return string(result)
}

// runGroup compiles the schema of g and validates each test instance.
func runGroup(lib complianceLibrary, run complianceRun, g complianceGroup) string {
	result := bytes.Repeat([]byte{crashed}, len(g.Tests))
	setOutcomes(lib, run, g, result)
	return string(result)
}

// setOutcomes sets result[i] to the outcome of test i of g. A panic stops it
// and leaves the outcome of each remaining test as crashed.
func setOutcomes(lib complianceLibrary, run complianceRun, g complianceGroup, result []byte) {
	defer func() {
		_ = recover()
	}()
	valid, err := lib.compile(g.Schema, run)
	if err != nil {
		for i := range result {
			result[i] = rejected
		}
		return
	}
	for i, test := range g.Tests {
		ok, err := valid(test.Data)
		switch {
		case err != nil:
			result[i] = rejected
		case ok == test.Valid:
			result[i] = passed
		default:
			result[i] = failed
		}
	}
}

// complianceCount counts the outcomes of some tests.
type complianceCount struct {
	Total    int `json:"total"`
	Passed   int `json:"passed"`
	Failed   int `json:"failed"`
	Rejected int `json:"rejected"`
	Crashed  int `json:"crashed"`
	// Unstable counts the failed tests whose outcome changed between runs.
	Unstable int `json:"unstable,omitzero"`
}

func (c *complianceCount) add(outcomes string) {
	c.Total += len(outcomes)
	c.Passed += strings.Count(outcomes, string(passed))
	c.Unstable += strings.Count(outcomes, string(unstable))
	c.Failed += strings.Count(outcomes, string(failed)) + strings.Count(outcomes, string(unstable))
	c.Rejected += strings.Count(outcomes, string(rejected))
	c.Crashed += strings.Count(outcomes, string(crashed))
}

type complianceFile struct {
	File string `json:"file"`
	complianceCount
}

// complianceCrash is a group that stopped a worker process.
type complianceCrash struct {
	File        string `json:"file"`
	Group       int    `json:"group"`
	Description string `json:"description"`
	Reason      string `json:"reason"`
}

type complianceResult struct {
	Library string `json:"library"`
	Draft   string `json:"draft"`
	Kind    string `json:"kind"`
	complianceCount
	// Files has each file with a test that did not pass.
	Files   []complianceFile  `json:"files,omitempty"`
	Crashes []complianceCrash `json:"crashes,omitempty"`
}

type complianceReport struct {
	Suite     string             `json:"suite"`
	Go        string             `json:"go"`
	Libraries []complianceInfo   `json:"libraries"`
	Results   []complianceResult `json:"results"`
}

type complianceInfo struct {
	Name     string            `json:"name"`
	Module   string            `json:"module"`
	Version  string            `json:"version"`
	Drafts   []string          `json:"drafts"`
	Settings map[string]string `json:"settings"`
}

// TestCompliance runs every file of the official suite copy on each library
// for each draft that the library supports. Each library, draft, and suite
// part runs in worker processes, so a crash or an endless loop stops only one
// group.
func TestCompliance(t *testing.T) {
	if *complianceOut == "" {
		t.Skip("runs only with -compliance")
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("no build information")
	}
	versions := map[string]string{"github.com/happytoolin/velo": "this repository"}
	for _, dep := range info.Deps {
		if dep.Replace == nil {
			versions[dep.Path] = dep.Version
		}
	}
	report := complianceReport{Suite: "89e83a74014617ffbe79a56d83d14d054cd11417", Go: runtime.Version()}
	var jobs []complianceJob
	for _, lib := range complianceLibraries {
		report.Libraries = append(report.Libraries, complianceInfo{lib.name, lib.module, versions[lib.module], lib.drafts, lib.settings})
		for _, draft := range complianceDrafts {
			if !slices.Contains(lib.drafts, draft.name) {
				continue
			}
			for _, kind := range complianceKinds {
				jobs = append(jobs, complianceJob{Library: lib.name, Draft: draft.name, Kind: kind})
			}
		}
	}
	results := make([]complianceResult, len(jobs))
	var wg sync.WaitGroup
	limit := make(chan struct{}, max(1, runtime.NumCPU()/2))
	for i, job := range jobs {
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()
			result, err := runJob(job)
			if err != nil {
				t.Errorf("%s draft %s %s: %v", job.Library, job.Draft, job.Kind, err)
			}
			results[i] = result
		})
	}
	wg.Wait()
	report.Results = results
	raw, err := json.Marshal(report, jsontext.Multiline(true), json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(*complianceOut, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runJob runs the worker processes of job until each group has outcomes.
func runJob(job complianceJob) (complianceResult, error) {
	result := complianceResult{Library: job.Library, Draft: job.Draft, Kind: job.Kind}
	r, err := newJobRun(job)
	if err != nil {
		return result, err
	}
	var merged [][]string
	for round := range workerRounds {
		outcomes, err := r.round()
		if err != nil {
			return result, err
		}
		if round == 0 {
			merged = outcomes
			continue
		}
		mergeOutcomes(merged, outcomes)
	}
	for _, key := range slices.SortedFunc(maps.Keys(r.crashes), func(a, b [2]int) int { return cmp.Or(a[0]-b[0], a[1]-b[1]) }) {
		result.Crashes = append(result.Crashes, r.crashes[key])
	}
	for fi := range r.files {
		f := complianceFile{File: r.name(fi)}
		for _, o := range merged[fi] {
			f.add(o)
		}
		if f.Passed < f.Total {
			result.Files = append(result.Files, f)
		}
		result.Total += f.Total
		result.Passed += f.Passed
		result.Failed += f.Failed
		result.Rejected += f.Rejected
		result.Crashed += f.Crashed
		result.Unstable += f.Unstable
	}
	return result, nil
}

// jobRun holds the groups of the files of a job, and the first crash of each
// group by file and group index.
type jobRun struct {
	job     complianceJob
	dir     string // The directory of the draft.
	files   []string
	groups  [][]complianceGroup
	crashes map[[2]int]complianceCrash
}

// newJobRun reads the groups of each file of job.
func newJobRun(job complianceJob) (*jobRun, error) {
	draft := complianceDrafts[slices.IndexFunc(complianceDrafts, func(d complianceDraft) bool { return d.name == job.Draft })]
	files, err := draft.files(job.Kind)
	if err != nil {
		return nil, err
	}
	r := &jobRun{job: job, dir: draft.dir, files: files, crashes: map[[2]int]complianceCrash{}}
	for _, file := range files {
		g, err := readGroups(file)
		if err != nil {
			return nil, err
		}
		r.groups = append(r.groups, g)
	}
	return r, nil
}

// next returns the position after file i, group j.
func (r *jobRun) next(i, j int) (file, group int) {
	file, group = i, j+1
	for file < len(r.files) && group >= len(r.groups[file]) {
		file, group = file+1, 0
	}
	return file, group
}

// name returns the name of file i in the draft directory.
func (r *jobRun) name(i int) string {
	return strings.TrimPrefix(filepath.ToSlash(r.files[i]), r.dir+"/")
}

// round runs worker processes until each group has outcomes, and returns the
// outcomes by file and group. A group that stops a worker gets the crashed
// outcome for each test, and crashes keeps the first such crash.
func (r *jobRun) round() ([][]string, error) {
	outcomes := make([][]string, len(r.files))
	for i := range r.files {
		outcomes[i] = make([]string, len(r.groups[i]))
	}
	i, j := r.next(0, -1)
	for i < len(r.files) {
		last, reason, err := runWorker(r.job, i, j, func(fi, gi int, o string) { outcomes[fi][gi] = o })
		if err != nil {
			return nil, err
		}
		if last != [2]int{-1, -1} {
			i, j = r.next(last[0], last[1])
		}
		if i >= len(r.files) {
			break
		}
		// The worker stopped before the group at i, j finished.
		outcomes[i][j] = strings.Repeat(string(crashed), len(r.groups[i][j].Tests))
		if _, ok := r.crashes[[2]int{i, j}]; !ok {
			r.crashes[[2]int{i, j}] = complianceCrash{r.name(i), j, r.groups[i][j].Description, reason}
		}
		i, j = r.next(i, j)
	}
	return outcomes, nil
}

// mergeOutcomes merges the outcomes of a later round into merged. A test with
// another outcome in this round becomes unstable.
func mergeOutcomes(merged, outcomes [][]string) {
	for fi := range merged {
		for gi, o := range outcomes[fi] {
			m := []byte(merged[fi][gi])
			for k := range m {
				if m[k] != o[k] {
					m[k] = unstable
				}
			}
			merged[fi][gi] = string(m)
		}
	}
}

// runWorker starts a worker at file i, group j, and reports each group result.
// It returns the position of the last result, or -1, -1 for none, and the
// reason when the worker stops early. It stops the worker when one group takes
// longer than groupTimeout.
func runWorker(job complianceJob, i, j int, report func(file, group int, outcomes string)) (last [2]int, reason string, err error) {
	job.File, job.Group = i, j
	spec, err := json.Marshal(job)
	if err != nil {
		return [2]int{}, "", err
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestComplianceWorker$", "-test.count=1")
	cmd.Env = append(os.Environ(), complianceWorker+"="+string(spec))
	var stderr limitedBuffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return [2]int{}, "", err
	}
	if err := cmd.Start(); err != nil {
		return [2]int{}, "", err
	}
	lines := scanLines(stdout)
	last = [2]int{-1, -1}
	timer := time.NewTimer(groupTimeout)
	defer timer.Stop()
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				err := cmd.Wait()
				return last, stderr.reason(err), nil
			}
			fields := strings.Fields(line)
			if len(fields) != 4 || fields[0] != "RESULT" || !strings.HasPrefix(fields[3], "=") {
				continue
			}
			fi, err1 := strconv.Atoi(fields[1])
			gi, err2 := strconv.Atoi(fields[2])
			if err := errors.Join(err1, err2); err != nil {
				return last, "", err
			}
			report(fi, gi, fields[3][1:])
			last = [2]int{fi, gi}
			timer.Reset(groupTimeout)
		case <-timer.C:
			killWorker(cmd, lines)
			return last, fmt.Sprintf("no result in %v", groupTimeout), nil
		}
	}
}

// scanLines sends each line of r on the returned channel, and closes the
// channel at the end of r.
func scanLines(r io.Reader) <-chan string {
	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(r)
		scanner.Buffer(nil, 1<<20)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return lines
}

// killWorker stops a stuck worker. It reads the rest of the output lines, so
// that the scanLines goroutine ends.
func killWorker(cmd *exec.Cmd, lines <-chan string) {
	// The worker is stuck, so its exit status does not matter.
	_ = cmd.Process.Kill()
	for range lines {
	}
	_ = cmd.Wait()
}

// limitedBuffer keeps the first 64 KiB of the error output of a worker.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := 64<<10 - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

// reason returns the first panic or fatal error line of the output, or else
// the exit status.
func (b *limitedBuffer) reason(err error) string {
	for line := range strings.Lines(b.String()) {
		if strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") || strings.HasPrefix(line, "runtime: ") {
			return strings.TrimSpace(line)
		}
	}
	if err != nil {
		return err.Error()
	}
	return "the worker stopped"
}
