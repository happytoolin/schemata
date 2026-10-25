package rules

import (
	"math"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
)

func validFieldTypes() FieldTypes {
	return FieldTypes{
		Role: "member", Level: 3, Limit: 5, Offset: -100, Total: math.MaxUint64,
		Ratio: 0.1, Weight: 1.5, Timeout: 1000, Roles: Roles{"admin", "member"},
		Scores: map[string]int16{"a": -1000},
	}
}

func TestFieldTypes(t *testing.T) {
	model := validFieldTypes()
	assertDurationModes(t, &model, nil)

	model = FieldTypes{
		Role: "Admin", Backup: new(Role("Admin")), Level: 255, Limit: 1, Offset: -101,
		Ratio: Ratio(math.Nextafter32(0.1, 1)), Weight: float32(math.Inf(1)), Enabled: true,
		Timeout: 1001, Roles: Roles{"admin", "admin", "guest"}, Scores: map[string]int16{"a": -1001},
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/role", Rule: "lowercase"}, {Path: "/role", Rule: "oneof"},
		{Path: "/backup", Rule: "nefield"}, {Path: "/level", Rule: "ltefield"},
		{Path: "/offset", Rule: "min"}, {Path: "/total", Rule: "gte"},
		{Path: "/ratio", Rule: "max"}, {Path: "/weight", Rule: "finite"},
		{Path: "/timeout", Rule: "max"}, {Path: "/roles", Rule: "unique"},
		{Path: "/roles/2", Rule: "oneof"}, {Path: "/scores/a", Rule: "gte"},
	})

	model = validFieldTypes()
	model.Role, model.Level, model.Enabled, model.Ratio = "admin", 0, true, 0
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/seats", Rule: "required_if"}, {Path: "/ratio", Rule: "gt"}, {Path: "/enabled", Rule: "excluded_if"},
	})

	model = validFieldTypes()
	model.Seats = 2
	assertDurationModes(t, &model, []velo.Issue{{Path: "/enabled", Rule: "required_with"}})
}

func TestFieldTypesJSON(t *testing.T) {
	var model FieldTypes
	body := `{"role":"member","level":3,"limit":5,"total":1,"ratio":0.1,"timeout":1000,"roles":["admin"]}`
	if err := model.DecodeJSON([]byte(body)); err != nil || model.Role != "member" || model.Level != 3 || !model.Check() {
		t.Fatal("named type JSON decode", model, err)
	}
	if err := model.DecodeJSON([]byte(`{"level":256}`)); err == nil || model.Level != 3 {
		t.Fatal("out-of-range JSON changed the model", model, err)
	}

	var counter Counter
	if err := counter.DecodeJSON([]byte(`{"total":18446744073709551615}`)); err != nil || counter.Total != math.MaxUint64 || !counter.Check() {
		t.Fatal("uint64 JSON decode", counter, err)
	}
	for _, body := range []string{`{"total":-1}`, `{"total":18446744073709551616}`, `{"total":1.5}`} {
		if err := counter.DecodeJSON([]byte(body)); err == nil || counter.Total != math.MaxUint64 {
			t.Fatal("invalid uint64 JSON changed the model", body, counter, err)
		}
	}
	if err := counter.DecodeJSON([]byte(`{"total":0}`)); err != nil || counter.Check() {
		t.Fatal("zero uint64 passed min", counter, err)
	}
}

func TestArrays(t *testing.T) {
	model := Arrays{Color: [3]uint16{1, 2, 3}}
	assertDurationModes(t, &model, nil)

	model = Arrays{
		Codes: Pair{"ab", "abc"}, Color: [3]uint16{1, 256, 0},
		Points: [2]Point{{X: 1}, {X: -1}}, Backup: [2]*Role{nil, new(Role("guest"))},
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/codes/1", Rule: "len"}, {Path: "/color/1", Rule: "max"},
		{Path: "/points/1/x", Rule: "min"}, {Path: "/backup/1", Rule: "oneof"},
		{Path: "/label", Rule: "required_with"},
	})

	model = Arrays{Codes: Pair{"ab", "ab"}, Label: "set"}
	assertDurationModes(t, &model, []velo.Issue{{Path: "/codes", Rule: "unique"}, {Path: "/color", Rule: "required"}})
}

func TestArraysJSON(t *testing.T) {
	var model Arrays
	if err := model.DecodeJSON([]byte(`{"codes":["ab","cd"],"color":[1,2,3],"label":"set"}`)); err != nil || model.Codes != (Pair{"ab", "cd"}) || !model.Check() {
		t.Fatal("array JSON decode", model, err)
	}
	// encoding/json/v2 requires the exact array length.
	if err := model.DecodeJSON([]byte(`{"codes":["ab"]}`)); err == nil || model.Codes != (Pair{"ab", "cd"}) {
		t.Fatal("short array JSON changed the model", model, err)
	}
}

func TestDynamic(t *testing.T) {
	model := Dynamic{Payload: 0, Tags: []any{"a", 1, int64(1)}, Labels: map[string]any{"a": "x", "b": true}}
	assertDurationModes(t, &model, nil)

	model = Dynamic{Mode: "retry", Tags: []any{"a", nil, "a"}, Labels: map[string]any{"a": []any{}}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/payload", Rule: "required"}, {Path: "/retry", Rule: "required_if"},
		{Path: "/tags", Rule: "unique"}, {Path: "/tags/1", Rule: "required"}, {Path: "/labels", Rule: "unique"},
	})
}

func TestDynamicJSON(t *testing.T) {
	var model Dynamic
	if err := model.DecodeJSON([]byte(`{"payload":{"a":[1]},"tags":["a",1,true],"labels":{"a":"x"}}`)); err != nil || !model.Check() {
		t.Fatal("any JSON decode", model, err)
	}
	if err := model.DecodeJSON([]byte(`{"payload":null,"tags":[1,1]}`)); err != nil || model.Validate() == nil {
		t.Fatal("null payload or duplicate tags accepted", model, err)
	}
}

func TestEmbedded(t *testing.T) {
	model := Embedded{Entity: Entity{ID: "a1", Version: 1}, Title: "t", Next: 2}
	assertDurationModes(t, &model, nil)

	model = Embedded{Audit: &Audit{}, stamps: stamps{Created: -1}, Point: Point{X: -1}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/id", Rule: "required"}, {Path: "/version", Rule: "min"}, {Path: "/by", Rule: "required"},
		{Path: "/created", Rule: "min"}, {Path: "/origin/x", Rule: "min"}, {Path: "/next", Rule: "gtfield"},
	})

	model = Embedded{Entity: Entity{ID: "too-long-id", Version: 3}, Next: 3}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/id", Rule: "max"}, {Path: "/title", Rule: "required_with"}, {Path: "/next", Rule: "gtfield"},
	})
}

func TestEmbeddedJSON(t *testing.T) {
	var model Embedded
	body := `{"id":"a1","version":1,"by":"me","created":3,"origin":{"x":1},"title":"t","next":2}`
	if err := model.DecodeJSON([]byte(body)); err != nil || model.Audit == nil || model.By != "me" || model.Created != 3 || !model.Check() {
		t.Fatal("embedded JSON decode", model, err)
	}
	// JSON allocates an embedded pointer only when one of its members is present.
	if err := model.DecodeJSON([]byte(`{"id":"a1","version":1,"title":"t","next":2}`)); err != nil || model.Audit != nil || !model.Check() {
		t.Fatal("embedded pointer allocated without members", model, err)
	}
	if err := model.DecodeJSON([]byte(`{"Entity":{"id":"b2"}}`)); err == nil || model.ID != "a1" {
		t.Fatal("embedded type name accepted as a JSON member", model, err)
	}
}

func TestPrivate(t *testing.T) {
	model := Private{Name: "a", token: "12345678", limits: limits{burst: 1}}
	assertDurationModes(t, &model, nil)

	model = Private{token: "1234"}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/name", Rule: "required"}, {Path: "/token", Rule: "len"}, {Path: "/limits/burst", Rule: "min"},
	})
}

func TestPrivateJSON(t *testing.T) {
	model := Private{token: "12345678"}
	if err := model.DecodeJSON([]byte(`{"name":"a"}`)); err != nil || model.Name != "a" || model.token != "" {
		t.Fatal("private JSON decode", model, err)
	}
	// JSON cannot set an unexported field, so its name is an unknown member.
	if err := model.DecodeJSON([]byte(`{"name":"b","token":"12345678"}`)); err == nil || model.Name != "a" {
		t.Fatal("unexported field decoded", model, err)
	}
}

func TestTypeRules(t *testing.T) {
	model := TypeRules{Owner: "velo1", Members: []Handle{"abc", "go123"}}
	assertDurationModes(t, &model, nil)

	backup := Handle("a-b")
	model = TypeRules{Backup: &backup, Members: []Handle{"ab", "abc", "x", "abcd"}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/owner", Rule: "required"}, {Path: "/owner", Rule: "min"}, {Path: "/owner", Rule: "alphanum"},
		{Path: "/backup", Rule: "alphanum"}, {Path: "/members", Rule: "max"},
		{Path: "/members/0", Rule: "min"}, {Path: "/members/2", Rule: "min"},
	})
}

func TestFuncRules(t *testing.T) {
	model := FuncRules{Owner: "kit", Crate: Crate{Label: "pear", Count: 1}, Tags: []string{"a", "b"}}
	assertDurationModes(t, &model, nil)

	note := "later"
	model = FuncRules{Owner: "root", Spare: &Crate{}, Note: &note, Tags: []string{"x", "admin"}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/owner", Rule: "unreserved"}, {Path: "/crate", Rule: "fresh"}, {Path: "/spare", Rule: "fresh"},
		{Path: "/note", Rule: "unset"}, {Path: "/tags/1", Rule: "unreserved"},
	})

	model = FuncRules{Crate: Crate{Label: "fig"}, Spare: &Crate{Label: "kiwi"}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/owner", Rule: "required"}, {Path: "/crate/count", Rule: "min"}, {Path: "/spare/count", Rule: "min"},
	})
}

func TestEnums(t *testing.T) {
	model := Enums{Status: 404, Delta: -2, Level: 1, Color: "GrEeN", Name: "bob"}
	assertDurationModes(t, &model, nil)

	model = Enums{Status: 201, Level: 3, Color: "blue", Name: "Admin"}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/status", Rule: "oneof"}, {Path: "/delta", Rule: "noneof"}, {Path: "/level", Rule: "oneof"},
		{Path: "/color", Rule: "oneofci"}, {Path: "/name", Rule: "noneofci"},
	})
}

func TestFormats(t *testing.T) {
	model := Formats{
		Website: "https://example.com", Callback: "https://hooks.example.com/x", ID: "A987FBC9-4BED-3078-CF07-9141BA07C9F3",
		Version: "1.2.3-rc.1", Host: "api-1.example.com", Port: 8080, Phone: "+12025550123", Network: "10.0.0.0/8",
		Lat: -33.8688, Lng: 151, Meta: `{"a":1}`,
	}
	assertDurationModes(t, &model, nil)

	model = Formats{
		Website: "example.com", Callback: "http://example.com", ID: "a987fbc9", Version: "1.2", Host: "-api",
		Phone: "+0123", Network: "10.0.0.0/33", Lat: 90.5, Lng: -181, Meta: "{",
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/website", Rule: "url"}, {Path: "/callback", Rule: "https_url"}, {Path: "/id", Rule: "uuid"},
		{Path: "/version", Rule: "semver"}, {Path: "/host", Rule: "hostname_rfc1123"}, {Path: "/port", Rule: "port"},
		{Path: "/phone", Rule: "e164"}, {Path: "/network", Rule: "cidr"}, {Path: "/lat", Rule: "latitude"},
		{Path: "/lng", Rule: "longitude"}, {Path: "/meta", Rule: "json"},
	})
}

func TestEncodings(t *testing.T) {
	digest := strings.Repeat("ab", 32)
	model := Encodings{
		Token: "eyJhbGci.eyJzdWIi.SflKx-_w", Payload: "dmVsbw==", Key: "dmVsbw", Digest: digest,
		ObjectID: "507f1f77bcf86cd799439011", Query: "a%20b", Image: "data:text/plain;base64,dmVsbw==",
		Name: "Velo Rules", Note: "plain", Mode: "STRICT",
	}
	assertDurationModes(t, &model, nil)

	model = Encodings{
		Token: "a.b", Payload: "dmVsbw", Key: "a", Digest: strings.ToUpper(digest), ObjectID: "507f",
		Query: "100%", Image: "data:,", Name: "Velo 2", Note: "smile ☻", Mode: "lax",
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/token", Rule: "jwt"}, {Path: "/payload", Rule: "base64"}, {Path: "/key", Rule: "base64rawurl"},
		{Path: "/digest", Rule: "sha256"}, {Path: "/object_id", Rule: "mongodb"}, {Path: "/query", Rule: "url_encoded"},
		{Path: "/image", Rule: "datauri"}, {Path: "/name", Rule: "alphaspace"}, {Path: "/note", Rule: "excludesrune"},
		{Path: "/mode", Rule: "eq_ignore_case"},
	})
}

func TestIdentifiers(t *testing.T) {
	model := Identifiers{
		Color: "#1e90ff", Accent: "rgba(30, 144, 255, 0.5)", Device: "00:00:5e:00:53:01", Card: "4111 1111 1111 1111",
		Account: 79927398713, Ref: 18, Book: "978-0-306-40615-7", Journal: "0378-5955", Vuln: "CVE-2021-44228",
		Schedule: "*/5 * * * *",
	}
	assertDurationModes(t, &model, nil)

	model = Identifiers{
		Color: "1e90ff", Accent: "rgba(30,144,255)", Device: "00:00:5e:00:53", Card: "4111111111111112",
		Account: 79927398710, Ref: -18, Book: "9780306406158", Journal: "0378-5956", Vuln: "CVE-2021-0000",
		Schedule: "@every",
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/color", Rule: "hexcolor"}, {Path: "/accent", Rule: "rgba"}, {Path: "/device", Rule: "mac"},
		{Path: "/card", Rule: "credit_card"}, {Path: "/account", Rule: "luhn_checksum"}, {Path: "/ref", Rule: "luhn_checksum"},
		{Path: "/book", Rule: "isbn"}, {Path: "/journal", Rule: "issn"}, {Path: "/vuln", Rule: "cve"},
		{Path: "/schedule", Rule: "cron"},
	})
}

func TestServices(t *testing.T) {
	model := Services{
		Origin: "https://example.com", Upstream: "api.internal:8443", Label: "web-1",
		Database: "mongodb+srv://app:secret@cluster0.example.com/orders?retryWrites=true", Bank: "DEUTDEFF500",
		Wallet: "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2", Segwit: "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4",
		Account: "0x" + strings.Repeat("ab", 20), Relation: "can_view", Resource: "tenant/document",
	}
	assertDurationModes(t, &model, nil)

	model = Services{
		Origin: "https://example.com/", Upstream: "api.internal", Label: "Web", Database: "mongodb://H",
		Bank: "DEUT12FF", Wallet: "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN3", Segwit: "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5",
		Account: "0x12", Relation: "ab", Resource: "a/b",
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/origin", Rule: "origin"}, {Path: "/upstream", Rule: "hostname_port"}, {Path: "/label", Rule: "dns_rfc1035_label"},
		{Path: "/database", Rule: "mongodb_connection_string"}, {Path: "/bank", Rule: "bic"}, {Path: "/wallet", Rule: "btc_addr"},
		{Path: "/segwit", Rule: "btc_addr_bech32"}, {Path: "/account", Rule: "eth_addr"}, {Path: "/relation", Rule: "spicedb"},
		{Path: "/resource", Rule: "spicedb"},
	})
}

func TestLocations(t *testing.T) {
	model := Locations{
		Country: "GB", Origin: "248", Member: 1752, Region: "GB-ABE", Currency: "EUR", CurrencyID: 978,
		Zip: "12345-6789", Postcode: "EC1A 1BB",
	}
	assertDurationModes(t, &model, nil)

	model = Locations{Country: "gb", Origin: "1", Member: 826, Region: "GB-XX", Currency: "USA", CurrencyID: -978, Zip: "1234", Postcode: "EC1A 1BB"}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/country", Rule: "iso3166_1_alpha2"}, {Path: "/origin", Rule: "country_code"}, {Path: "/member", Rule: "eu_country_code"},
		{Path: "/region", Rule: "iso3166_2"}, {Path: "/currency", Rule: "iso4217"}, {Path: "/currency_id", Rule: "iso4217_numeric"},
		{Path: "/zip", Rule: "postcode_iso3166_alpha2"}, {Path: "/postcode", Rule: "postcode_iso3166_alpha2_field"},
	})
}

func TestProfile(t *testing.T) {
	model := Profile{
		Title: "Velo rules", Keyword: "rules", Summary: "public", Secret: "token", Zone: "UTC",
		Wallet: "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed",
	}
	assertDurationModes(t, &model, nil)

	model = Profile{
		Title: "Velo", Keyword: "rules", Summary: "has token", Secret: "token", Legacy: "x", Draft: &Draft{},
		Zone: "Local", Wallet: "0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed",
	}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/title", Rule: "fieldcontains"}, {Path: "/summary", Rule: "fieldexcludes"}, {Path: "/legacy", Rule: "isdefault"},
		{Path: "/draft", Rule: "isdefault"}, {Path: "/zone", Rule: "timezone"}, {Path: "/wallet", Rule: "eth_addr_checksum"},
	})
}

func TestEndpoints(t *testing.T) {
	model := Endpoints{Host: "::1", Listen: "127.0.0.1:8080", Metrics: "10.0.0.1:9125", Socket: "/tmp/velo.sock", Payload: []byte(`{"ok":true}`)}
	assertDurationModes(t, &model, nil)

	model = Endpoints{Host: "localhost", Listen: "localhost:8080", Metrics: "[::1]:9125", Mirror: "127.0.0.1:80", Payload: []byte("{")}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/host", Rule: "ip_addr"}, {Path: "/listen", Rule: "tcp_addr"}, {Path: "/metrics", Rule: "udp4_addr"},
		{Path: "/mirror", Rule: "tcp6_addr"}, {Path: "/payload", Rule: "json"},
	})
}

func TestQuota(t *testing.T) {
	model := Quota{Plan: &Plan{Limit: 3, Name: "pro", Seats: []string{"a", "b"}, Enabled: new(true)}, Used: 3, Name: "team", Members: []string{"a"}, Active: true}
	assertDurationModes(t, &model, nil)

	model = Quota{Plan: &Plan{Limit: 3, Name: "pro", Seats: []string{"a"}}, Used: 4, Name: "pro", Members: []string{"a", "b"}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/used", Rule: "ltecsfield"}, {Path: "/name", Rule: "necsfield"}, {Path: "/members", Rule: "ltecsfield"},
		{Path: "/active", Rule: "eqcsfield"},
	})

	model = Quota{Name: "pro"}
	assertDurationModes(t, &model, []velo.Issue{{Path: "/used", Rule: "ltecsfield"}, {Path: "/members", Rule: "ltecsfield"}, {Path: "/active", Rule: "eqcsfield"}})
}

func TestPalette(t *testing.T) {
	model := Palette{Color: "#fff", Accent: "abcd", Level: 5, Label: "a;b"}
	assertDurationModes(t, &model, nil)

	model = Palette{Color: "red", Accent: "abc", Level: 7, Label: "a,b|c"}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/color", Rule: "rgb|rgba|hexcolor"}, {Path: "/accent", Rule: "hexcolor|len=4"}, {Path: "/level", Rule: "eq=1|lt=7"},
		{Path: "/label", Rule: "excludesall"},
	})
}

func TestGauge(t *testing.T) {
	negative := math.Copysign(0, -1)
	model := Gauge{Offset: math.NaN(), Scale: float32(negative), Bias: negative, Unit: Unit{Name: "kPa"}, Shell: Unit{Code: 1}}
	assertDurationModes(t, &model, nil)

	model = Gauge{Offset: negative, Scale: 0.5, Bias: math.NaN(), Spare: Unit{Code: 1}}
	assertDurationModes(t, &model, []velo.Issue{
		{Path: "/offset", Rule: "required"}, {Path: "/scale", Rule: "gt"}, {Path: "/bias", Rule: "isdefault"},
		{Path: "/unit", Rule: "required"}, {Path: "/spare/name", Rule: "required"},
	})
}
