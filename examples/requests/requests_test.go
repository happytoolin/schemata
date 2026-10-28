package requests

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/gen"
	"github.com/happytoolin/velo/internal/velotest"
)

var signupJSON = []byte(`{"name":"User0001","age":30,"email":"user@example.com","password":"long-password-123","confirmation":"long-password-123","role":"member","tags":["go","api"]}`)
var payloadJSON = []byte(`{"id":"550e8400-e29b-41d4-a716-446655440000","users":[{"name":"Kamran","address":{"city":"London","country":"GB"}},{"name":"Emilie","address":{"city":"Paris","country":"US"}}],"callback":{"url":"https://example.com/hook"}}`)
var configJSON = []byte(`{"service":"api-service","timeout_ms":5000,"min_connections":2,"max_connections":20,"sample_rate":0.5,"ports":[8080,8081],"servers":[{"address":"192.0.2.1","weight":50},{"address":"192.0.2.2","weight":50}]}`)

func signup() Signup {
	return Signup{"User0001", 30, "user@example.com", "long-password-123", "long-password-123", "member", []string{"go", "api"}}
}
func TestGeneratedCurrent(t *testing.T) {
	sources := map[string][]byte{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "velo.gen.go" {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		sources[name] = src
	}
	want, err := gen.Generate(gen.Config{Sources: sources, Runtime: "github.com/happytoolin/velo"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("velo.gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("generated file is stale; run go generate ./...")
	}
}
func TestSignupModes(t *testing.T) {
	v := signup()
	velotest.Modes(t, &v, nil)
	v.Name = ""
	v.Age = 17
	v.Email = "invalid"
	v.Confirmation = "different"
	v.Tags = []string{"go", "bad", "go"}
	issues := v.ValidateAll()
	if len(issues) < 6 {
		t.Fatal("invalid signup accepted", issues)
	}
	velotest.Modes(t, &v, issues)
	velotest.Modes(t, (*Signup)(nil), []velo.Issue{{Rule: "required"}})
	v = signup()
	v.Name = strings.Repeat("é", 20) // 20 runes and 40 bytes.
	velotest.Modes(t, &v, []velo.Issue{{Path: "/name", Rule: "ascii_alnum"}})
}
func TestNestedAndConfig(t *testing.T) {
	var p Payload
	if err := json.Unmarshal(payloadJSON, &p, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	velotest.Modes(t, &p, nil)
	p.Users[1].Address.Country = "XX"
	p.Callback.URL = "ftp://example.com"
	issues := p.ValidateAll()
	if len(issues) != 2 || issues[0].Path != "/users/1/address/country" || issues[1].Path != "/callback/url" {
		t.Fatal(issues)
	}
	velotest.Modes(t, &p, issues)
	p.Callback = nil
	p.Users[1].Address.Country = "US"
	velotest.Modes(t, &p, nil)
	var c Config
	if err := json.Unmarshal(configJSON, &c, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	velotest.Modes(t, &c, nil)
	c.MaxConnections = 1
	c.SampleRate = math.NaN()
	c.Ports[1] = c.Ports[0]
	c.Servers[0].Address = "bad"
	issues = c.ValidateAll()
	if len(issues) < 4 {
		t.Fatal("config violations missed", issues)
	}
	velotest.Modes(t, &c, issues)
}

// TestFastDecode checks that the generated scanner, not the standard
// decoder, accepts nested objects, arrays, and null values.
func TestFastDecode(t *testing.T) {
	check := func(name string, body []byte, decode func([]byte) (any, bool), want any) {
		t.Helper()
		got, ok := decode(body)
		if !ok {
			t.Fatalf("%s: scanner rejected %s", name, body)
		}
		if err := json.Unmarshal(body, want, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: scanner %#v, standard %#v", name, got, want)
		}
	}
	signupDecode := func(b []byte) (any, bool) { var v Signup; return &v, veloJSONDecodeSignup(b, &v) }
	payloadDecode := func(b []byte) (any, bool) { var v Payload; return &v, veloJSONDecodePayload(b, &v) }
	configDecode := func(b []byte) (any, bool) { var v Config; return &v, veloJSONDecodeConfig(b, &v) }
	for _, body := range []string{string(signupJSON), `{"tags":[]}`, `{"tags":null}`, `{"tags":["go",null]}`, `{"role":"x","tags":[ "a" , "b" ]}`} {
		check("Signup", []byte(body), signupDecode, new(Signup))
	}
	for _, body := range []string{string(payloadJSON), `{"users":[null,{}],"callback":{}}`, `{"users":[{"address":null}],"callback":null}`, `{"users":[]}`} {
		check("Payload", []byte(body), payloadDecode, new(Payload))
	}
	for _, body := range []string{string(configJSON), `{"ports":[],"servers":[]}`, `{"ports":[null,-1],"servers":[{"weight":null}]}`} {
		check("Config", []byte(body), configDecode, new(Config))
	}
}

func TestJSONBoundary(t *testing.T) {
	// A fresh pointer makes root null distinguishable from a zero-valued object.
	for _, s := range []string{`null`, `[]`, `{"name":"a","name":"b"}`, `{"name":"a","extra":true}`, `{"age":18e0}`, `{} {}`, "{\"name\":\"a\xff\"}"} {
		var v *Signup
		err := json.Unmarshal([]byte(s), &v, json.RejectUnknownMembers(true))
		if err == nil && v.IsValid() {
			t.Fatalf("accepted invalid request %q", s)
		}
	}
	var v *Signup
	if err := json.Unmarshal(signupJSON, &v, json.RejectUnknownMembers(true)); err != nil || !v.IsValid() {
		t.Fatal("valid request failed", err)
	}
}
func TestParallelRead(t *testing.T) {
	v := signup()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				if !v.IsValid() || v.Validate() != nil || v.ValidateAll() != nil {
					t.Error("parallel validation failed")
				}
			}
		})
	}
	wg.Wait()
}
func FuzzSignupParity(f *testing.F) {
	f.Add("User0001", 30, "user@example.com", "long-password-123", "long-password-123", "member", "go")
	f.Add("", -1, "bad", "x", "y", "bad", "bad")
	f.Fuzz(func(t *testing.T, name string, age int, email, password, confirmation, role, tag string) {
		v := Signup{name, age, email, password, confirmation, role, []string{tag}}
		velotest.Modes(t, &v, v.ValidateAll())
	})
}
func ExampleSignup_Validate() {
	request := signup()
	if err := request.Validate(); err != nil {
		panic(err)
	}
	// Output:
}

var sinkBool bool
var sinkErr error
var sinkIssues []velo.Issue

func BenchmarkRequests(b *testing.B) {
	for _, status := range []string{"valid", "invalid", "mixed"} {
		for _, w := range requestWorkloads(b, status) {
			w.check(b, status)
			w.run(b, status)
		}
	}
}

// requestWorkload holds the calls that BenchmarkRequests times for one model.
// Each call takes the index of one of 16 requests.
type requestWorkload struct {
	name        string
	isValid     func(int) bool
	validate    func(int) error
	validateAll func(int) []velo.Issue
	decode      func(int) error
	generated   func(int) error
}

// requestWorkloads returns the workloads of 16 requests of each model.
// status is valid, invalid, or mixed, where every fourth request is invalid.
func requestWorkloads(b *testing.B, status string) []requestWorkload {
	b.Helper()
	var users [16]Signup
	var payloads [16]Payload
	var configs [16]Config
	var userRaw, payloadRaw, configRaw [16][]byte
	for i := range users {
		users[i], payloads[i], configs[i] = requestModels(b, status, i)
		userRaw[i] = marshal(b, users[i])
		payloadRaw[i] = marshal(b, payloads[i])
		configRaw[i] = marshal(b, configs[i])
	}
	return []requestWorkload{
		{"Signup", func(i int) bool { return users[i].IsValid() }, func(i int) error { return users[i].Validate() }, func(i int) []velo.Issue { return users[i].ValidateAll() }, func(i int) error {
			var x *Signup
			if err := json.Unmarshal(userRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
				return err
			}
			return x.Validate()
		}, func(i int) error {
			var x Signup
			if err := x.DecodeJSON(userRaw[i]); err != nil {
				return err
			}
			return x.Validate()
		}},
		{"NestedPayload", func(i int) bool { return payloads[i].IsValid() }, func(i int) error { return payloads[i].Validate() }, func(i int) []velo.Issue { return payloads[i].ValidateAll() }, func(i int) error {
			var x *Payload
			if err := json.Unmarshal(payloadRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
				return err
			}
			return x.Validate()
		}, func(i int) error {
			var x Payload
			if err := x.DecodeJSON(payloadRaw[i]); err != nil {
				return err
			}
			return x.Validate()
		}},
		{"Config", func(i int) bool { return configs[i].IsValid() }, func(i int) error { return configs[i].Validate() }, func(i int) []velo.Issue { return configs[i].ValidateAll() }, func(i int) error {
			var x *Config
			if err := json.Unmarshal(configRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
				return err
			}
			return x.Validate()
		}, func(i int) error {
			var x Config
			if err := x.DecodeJSON(configRaw[i]); err != nil {
				return err
			}
			return x.Validate()
		}},
	}
}

// requestModels returns request i of each model. In an invalid request,
// each model has one invalid value.
func requestModels(b *testing.B, status string, i int) (Signup, Payload, Config) {
	b.Helper()
	user := signup()
	user.Name = fmt.Sprintf("User%04d", i)
	var payload Payload
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		b.Fatal(err)
	}
	var config Config
	if err := json.Unmarshal(configJSON, &config); err != nil {
		b.Fatal(err)
	}
	payload.Users[0].Name = fmt.Sprintf("Person%04d", i)
	config.TimeoutMS += i
	if status == "invalid" || status == "mixed" && i%4 == 0 {
		user.Email = "invalid"
		payload.Users[1].Address.Country = "XX"
		config.Servers[1].Weight = 0
	}
	return user, payload, config
}

// marshal returns the JSON encoding of v.
func marshal(b *testing.B, v any) []byte {
	b.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		b.Fatal(err)
	}
	return data
}

// check fails the benchmark when a call gives a result that status does not
// expect.
func (w requestWorkload) check(b *testing.B, status string) {
	b.Helper()
	for i := range 16 {
		want := status == "valid" || status == "mixed" && i%4 != 0
		if w.isValid(i) != want || (w.validate(i) == nil) != want || (w.decode(i) == nil) != want || (w.generated(i) == nil) != want || (w.validateAll(i) == nil) != want {
			b.Fatalf("bad benchmark result %s/%s", w.name, status)
		}
	}
}

// run times each call of the workload.
func (w requestWorkload) run(b *testing.B, status string) {
	b.Run(w.name+"/"+status+"/IsValid", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			sinkBool = w.isValid(i & 15)
			i++
		}
	})
	b.Run(w.name+"/"+status+"/Validate", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			sinkErr = w.validate(i & 15)
			i++
		}
	})
	b.Run(w.name+"/"+status+"/ValidateAll", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			sinkIssues = w.validateAll(i & 15)
			i++
		}
	})
	b.Run(w.name+"/"+status+"/DecodeAndValidate", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			sinkErr = w.decode(i & 15)
			i++
		}
	})
	b.Run(w.name+"/"+status+"/GeneratedDecodeAndValidate", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			sinkErr = w.generated(i & 15)
			i++
		}
	})
}
