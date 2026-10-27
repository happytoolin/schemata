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
	want, err := gen.Generate(gen.Config{Sources: sources, Runtime: "github.com/happytoolin/velo"})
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
	if !v.IsValid() || v.Validate() != nil || v.ValidateAll() != nil {
		t.Fatal("valid signup rejected")
	}
	v.Name = ""
	v.Age = 17
	v.Email = "invalid"
	v.Confirmation = "different"
	v.Tags = []string{"go", "bad", "go"}
	issues := v.ValidateAll()
	if v.IsValid() || len(issues) < 6 {
		t.Fatal("invalid signup accepted", issues)
	}
	first, ok := errors.AsType[velo.Issue](v.Validate())
	if !ok || first != issues[0] {
		t.Fatal("first error disagrees", issues)
	}
	var nilValue *Signup
	if nilValue.IsValid() || nilValue.Validate() == nil || len(nilValue.ValidateAll()) != 1 {
		t.Fatal("nil root mishandled")
	}
	v = signup()
	v.Name = strings.Repeat("é", 20) // 20 runes and 40 bytes.
	if v.IsValid() || v.Validate() != (velo.Issue{Path: "/name", Rule: "ascii_alnum"}) || !reflect.DeepEqual(v.ValidateAll(), []velo.Issue{{Path: "/name", Rule: "ascii_alnum"}}) {
		t.Fatal("ASCII length check disagrees with diagnostics", v.ValidateAll())
	}
}
func TestNestedAndConfig(t *testing.T) {
	var p Payload
	if err := json.Unmarshal(payloadJSON, &p, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if !p.IsValid() || p.Validate() != nil {
		t.Fatal("valid nested payload failed")
	}
	p.Users[1].Address.Country = "XX"
	p.Callback.URL = "ftp://example.com"
	issues := p.ValidateAll()
	if len(issues) != 2 || issues[0].Path != "/users/1/address/country" || issues[1].Path != "/callback/url" {
		t.Fatal(issues)
	}
	if p.IsValid() || p.Validate() == nil {
		t.Fatal("nested violation missed")
	}
	p.Callback = nil
	p.Users[1].Address.Country = "US"
	if !p.IsValid() {
		t.Fatal("optional pointer failed")
	}
	var c Config
	if err := json.Unmarshal(configJSON, &c, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if !c.IsValid() || c.Validate() != nil {
		t.Fatal("valid config failed")
	}
	c.MaxConnections = 1
	c.SampleRate = math.NaN()
	c.Ports[1] = c.Ports[0]
	c.Servers[0].Address = "bad"
	issues = c.ValidateAll()
	if len(issues) < 4 || c.IsValid() || c.Validate() == nil {
		t.Fatal("config violations missed", issues)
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
		issues := v.ValidateAll()
		err := v.Validate()
		if v.IsValid() != (len(issues) == 0) || (err == nil) != (len(issues) == 0) {
			t.Fatal("mode disagreement")
		}
		if err != nil {
			i, ok := errors.AsType[velo.Issue](err)
			if !ok || i != issues[0] {
				t.Fatal("first error disagreement")
			}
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
			name        string
			isValid     func(int) bool
			validate    func(int) error
			validateAll func(int) []velo.Issue
			decode      func(int) error
		}{
			{"Signup", func(i int) bool { return users[i].IsValid() }, func(i int) error { return users[i].Validate() }, func(i int) []velo.Issue { return users[i].ValidateAll() }, func(i int) error {
				var x *Signup
				if err := json.Unmarshal(userRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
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
			}},
			{"Config", func(i int) bool { return configs[i].IsValid() }, func(i int) error { return configs[i].Validate() }, func(i int) []velo.Issue { return configs[i].ValidateAll() }, func(i int) error {
				var x *Config
				if err := json.Unmarshal(configRaw[i], &x, json.RejectUnknownMembers(true)); err != nil {
					return err
				}
				return x.Validate()
			}},
		} {
			for i := range 16 {
				want := status == "valid" || status == "mixed" && i%4 != 0
				if w.isValid(i) != want || (w.validate(i) == nil) != want || (w.decode(i) == nil) != want || (w.validateAll(i) == nil) != want {
					b.Fatalf("bad benchmark result %s/%s", w.name, status)
				}
			}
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
		}
	}
}
