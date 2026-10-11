package requests

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/internal/gen"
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
	want, err := gen.GeneratePackage(sources, nil, "github.com/happytoolin/velo", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("velo.gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("generated file is stale; run go generate ./...")
	}
}
func TestSignupModes(t *testing.T) {
	v := signup()
	if !v.Check() || v.Validate() != nil || len(v.AppendIssues(nil, 0)) != 0 {
		t.Fatal("valid signup rejected")
	}
	v.Name = ""
	v.Age = 17
	v.Email = "invalid"
	v.Confirmation = "different"
	v.Tags = []string{"go", "bad", "go"}
	issues := v.AppendIssues(nil, 0)
	if v.Check() || len(issues) < 6 {
		t.Fatal("invalid signup accepted", issues)
	}
	first, ok := errors.AsType[velo.Issue](v.Validate())
	if !ok || first != issues[0] {
		t.Fatal("first error disagrees", issues)
	}
	prefix := velo.Issue{Path: "/earlier", Rule: "example"}
	for _, limit := range []int{-1, 0, 1, 2, 100} {
		dst := make([]velo.Issue, 1, 40)
		dst[0] = prefix
		got := v.AppendIssues(dst, limit)
		want := len(issues)
		if limit < 0 {
			want = 0
		} else if limit > 0 {
			want = min(want, limit)
		}
		if len(got) != 1+want || got[0] != prefix || !reflect.DeepEqual(got[1:], issues[:want]) {
			t.Fatalf("limit %d: %#v", limit, got)
		}
	}
	var nilValue *Signup
	if nilValue.Check() || nilValue.Validate() == nil || len(nilValue.AppendIssues(nil, 0)) != 1 {
		t.Fatal("nil root mishandled")
	}
	v = signup()
	v.Name = strings.Repeat("é", 20) // 20 runes and 40 bytes.
	if v.Check() || v.Validate() != (velo.Issue{Path: "/name", Rule: "ascii_alnum"}) || !reflect.DeepEqual(v.ValidateAll(), []velo.Issue{{Path: "/name", Rule: "ascii_alnum"}}) {
		t.Fatal("ASCII length check disagrees with diagnostics", v.ValidateAll())
	}
}
func TestNestedAndConfig(t *testing.T) {
	var p Payload
	if err := json.Unmarshal(payloadJSON, &p, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if !p.Check() || p.Validate() != nil {
		t.Fatal("valid nested payload failed")
	}
	p.Users[1].Address.Country = "XX"
	p.Callback.URL = "ftp://example.com"
	issues := p.AppendIssues(nil, 0)
	if len(issues) != 2 || issues[0].Path != "/users/1/address/country" || issues[1].Path != "/callback/url" {
		t.Fatal(issues)
	}
	if p.Check() || p.Validate() == nil {
		t.Fatal("nested violation missed")
	}
	p.Callback = nil
	p.Users[1].Address.Country = "US"
	if !p.Check() {
		t.Fatal("optional pointer failed")
	}
	var c Config
	if err := json.Unmarshal(configJSON, &c, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if !c.Check() || c.Validate() != nil {
		t.Fatal("valid config failed")
	}
	c.MaxConnections = 1
	c.SampleRate = math.NaN()
	c.Ports[1] = c.Ports[0]
	c.Servers[0].Address = "bad"
	issues = c.AppendIssues(nil, 0)
	if len(issues) < 4 || c.Check() || c.Validate() == nil {
		t.Fatal("config violations missed", issues)
	}
}
func TestJSONBoundary(t *testing.T) {
	// A fresh pointer makes root null distinguishable from a zero-valued object.
	for _, s := range []string{`null`, `[]`, `{"name":"a","name":"b"}`, `{"name":"a","extra":true}`, `{"age":18e0}`, `{} {}`, "{\"name\":\"a\xff\"}"} {
		var v *Signup
		err := json.Unmarshal([]byte(s), &v, json.RejectUnknownMembers(true))
		if err == nil && v.Check() {
			t.Fatalf("accepted invalid request %q", s)
		}
	}
	var v *Signup
	if err := json.Unmarshal(signupJSON, &v, json.RejectUnknownMembers(true)); err != nil || !v.Check() {
		t.Fatal("valid request failed", err)
	}
}
func TestParallelRead(t *testing.T) {
	v := signup()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				if !v.Check() || v.Validate() != nil || len(v.AppendIssues(nil, 4)) != 0 {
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
		issues := v.AppendIssues(nil, 0)
		err := v.Validate()
		if v.Check() != (len(issues) == 0) || (err == nil) != (len(issues) == 0) {
			t.Fatal("mode disagreement")
		}
		if err != nil {
			i, ok := errors.AsType[velo.Issue](err)
			if !ok || i != issues[0] {
				t.Fatal("first error disagreement")
			}
		}
		limited := v.AppendIssues(nil, 1)
		if len(limited) > 1 {
			t.Fatal("limit exceeded")
		}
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
		var users [16]Signup
		var payloads [16]Payload
		var configs [16]Config
		var userRaw, payloadRaw, configRaw [16][]byte
		for i := range users {
			users[i] = signup()
			users[i].Name = fmt.Sprintf("User%04d", i)
			if err := json.Unmarshal(payloadJSON, &payloads[i]); err != nil {
				b.Fatal(err)
			}
			if err := json.Unmarshal(configJSON, &configs[i]); err != nil {
				b.Fatal(err)
			}
			payloads[i].Users[0].Name = fmt.Sprintf("Person%04d", i)
			configs[i].TimeoutMS += i
			if status == "invalid" || status == "mixed" && i%4 == 0 {
				users[i].Email = "invalid"
				payloads[i].Users[1].Address.Country = "XX"
				configs[i].Servers[1].Weight = 0
			}
			var err error
			userRaw[i], err = json.Marshal(users[i])
			if err != nil {
				b.Fatal(err)
			}
			payloadRaw[i], err = json.Marshal(payloads[i])
			if err != nil {
				b.Fatal(err)
			}
			configRaw[i], err = json.Marshal(configs[i])
			if err != nil {
				b.Fatal(err)
			}
		}
		for _, w := range []struct {
			name         string
			check        func(int) bool
			validate     func(int) error
			appendIssues func([]velo.Issue, int) []velo.Issue
			decode       func(int) error
		}{
			{"Signup", func(i int) bool { return users[i].Check() }, func(i int) error { return users[i].Validate() }, func(dst []velo.Issue, i int) []velo.Issue { return users[i].AppendIssues(dst, 16) }, func(i int) error {
				var x *Signup
				if err := json.Unmarshal(userRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
					return err
				}
				return x.Validate()
			}},
			{"NestedPayload", func(i int) bool { return payloads[i].Check() }, func(i int) error { return payloads[i].Validate() }, func(dst []velo.Issue, i int) []velo.Issue { return payloads[i].AppendIssues(dst, 16) }, func(i int) error {
				var x *Payload
				if err := json.Unmarshal(payloadRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
					return err
				}
				return x.Validate()
			}},
			{"Config", func(i int) bool { return configs[i].Check() }, func(i int) error { return configs[i].Validate() }, func(dst []velo.Issue, i int) []velo.Issue { return configs[i].AppendIssues(dst, 16) }, func(i int) error {
				var x *Config
				if err := json.Unmarshal(configRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
					return err
				}
				return x.Validate()
			}},
		} {
			for i := range 16 {
				want := status == "valid" || status == "mixed" && i%4 != 0
				if w.check(i) != want || (w.validate(i) == nil) != want || (w.decode(i) == nil) != want || (len(w.appendIssues(nil, i)) == 0) != want {
					b.Fatalf("bad benchmark result %s/%s", w.name, status)
				}
			}
			b.Run(w.name+"/"+status+"/Check", func(b *testing.B) {
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					sinkBool = w.check(i & 15)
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
			b.Run(w.name+"/"+status+"/AppendIssues", func(b *testing.B) {
				dst := make([]velo.Issue, 0, 16)
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					dst = w.appendIssues(dst[:0], i&15)
					i++
				}
				sinkIssues = dst
			})
			b.Run(w.name+"/"+status+"/DecodeAndValidate", func(b *testing.B) {
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					sinkErr = w.decode(i & 15)
					i++
				}
			})
		}
	}
}
