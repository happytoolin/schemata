package rules

import "time"

// Role is a named string. Rules check its string value.
type Role string

// Level is a named small integer. Bounds compare it as uint64.
type Level uint8

// Ratio is a named float32. Bounds round to float32 precision.
type Ratio float32

// Enabled is a named bool.
type Enabled bool

// Timeout is a named time.Duration. Its bounds are integer nanoseconds.
type Timeout time.Duration

// Roles is a named slice with named elements.
type Roles []Role

// FieldTypes shows rules on named types and sized numbers.
type FieldTypes struct {
	Role    Role             `json:"role" velo:"required,lowercase,oneof=admin|member"`
	Backup  *Role            `json:"backup" velo:"omitnil,min=3,nefield=Role"`
	Level   Level            `json:"level" velo:"max=300,ltefield=Limit"`
	Limit   uint8            `json:"limit" velo:"min=1"`
	Offset  int8             `json:"offset" velo:"min=-100,max=100"`
	Seats   uint             `json:"seats" velo:"required_if=Role admin"`
	Total   uint64           `json:"total" velo:"gte=1,lte=18446744073709551615"`
	Ratio   Ratio            `json:"ratio" velo:"gt=0,max=0.1"`
	Weight  float32          `json:"weight" velo:"finite"`
	Enabled Enabled          `json:"enabled" velo:"required_with=Seats,excluded_if=Level 0"`
	Timeout Timeout          `json:"timeout" velo:"max=1000"`
	Roles   Roles            `json:"roles" velo:"unique,dive,oneof=admin|member"`
	Scores  map[string]int16 `json:"scores" velo:"dive,gte=-1000"`
}

// Counter uses the generated JSON decoder for a plain uint64.
type Counter struct {
	Total uint64 `json:"total" velo:"min=1"`
}

// Pair is a named fixed array. Length rules compare its fixed length.
type Pair [2]string

// Point is an array element with its own rules.
type Point struct {
	X int16 `json:"x" velo:"min=0" validate:"min=0"`
}

// Arrays shows rules on fixed arrays. An array is present when any element
// is nonzero.
type Arrays struct {
	Codes  Pair      `json:"codes" velo:"omitempty,unique,dive,len=2"`
	Color  [3]uint16 `json:"color" velo:"required,len=3,dive,max=255"`
	Points [2]Point  `json:"points" velo:"dive"`
	Backup [2]*Role  `json:"backup" velo:"dive,omitnil,oneof=admin|member"`
	Label  string    `json:"label" velo:"required_with=Codes"`
}

// Dynamic shows rules on any values. They check only whether a value is nil.
// unique compares dynamic values with ==, and a value that Go cannot compare
// fails it.
type Dynamic struct {
	Mode    string         `json:"mode"`
	Payload any            `json:"payload" velo:"required" validate:"required"`
	Retry   any            `json:"retry" velo:"required_if=Mode retry" validate:"required_if=Mode retry"`
	Tags    []any          `json:"tags" velo:"unique,dive,required" validate:"unique,dive,required"`
	Labels  map[string]any `json:"labels" velo:"omitempty,unique" validate:"omitempty,unique"`
}

// Entity holds fields that many requests share.
type Entity struct {
	ID      string `json:"id" velo:"required,max=8" validate:"required,max=8"`
	Version int    `json:"version" velo:"min=1" validate:"min=1"`
}

// Audit is embedded through a pointer. A nil pointer skips its rules.
type Audit struct {
	By string `json:"by" velo:"required" validate:"required"`
}

// stamps is an unexported embedded struct. Its exported fields still decode.
type stamps struct {
	Created int64 `json:"created" velo:"min=0" validate:"min=0"`
}

// Embedded shows embedded structs. An embedded struct without a JSON name
// promotes its members, so their issue paths use the parent path. Point has a
// JSON name, so it stays a nested object. Sibling and conditional rules find
// promoted fields, such as ID and Version.
type Embedded struct {
	Entity
	*Audit
	stamps
	Point `json:"origin"`
	Title string `json:"title" velo:"required_with=ID" validate:"required_with=ID"`
	Next  int    `json:"next" velo:"gtfield=Version" validate:"gtfield=Version"`
}

// Private has unexported fields. JSON does not decode them, but a velo tag
// selects them for checks, as go-playground's WithPrivateFieldValidation
// does. Their issue paths use the Go name. An empty tag checks the struct in
// an unexported field.
type Private struct {
	Name   string `json:"name" velo:"required" validate:"required"`
	token  string `velo:"len=8" validate:"len=8"`
	limits limits `velo:""`
}

type limits struct {
	burst int `velo:"min=1" validate:"min=1"`
}

// Handle is a user name. Its VeloTag method gives the rules of each Handle
// value, so every field of this type has them.
type Handle string

// VeloTag gives the rules of each Handle value. Velo reads the text at
// generation time.
func (Handle) VeloTag() string { return "min=3,max=20,alphanum" }

// TypeRules uses the rules of Handle. The rules of a field come first, so
// omitnil also skips the rules of the type. The validate tags hold the same
// rules for go-playground.
type TypeRules struct {
	Owner   Handle   `json:"owner" velo:"required" validate:"required,min=3,max=20,alphanum"`
	Backup  *Handle  `json:"backup" velo:"omitnil" validate:"omitnil,min=3,max=20,alphanum"`
	Members []Handle `json:"members" velo:"max=3,dive" validate:"max=3,dive,min=3,max=20,alphanum"`
}

// unreserved reports whether a name is free to use.
func unreserved(name string) bool { return name != "admin" && name != "root" }

// Crate is a box of produce.
type Crate struct {
	Label string `json:"label"`
	Count int    `json:"count" velo:"min=1" validate:"min=1"`
}

// fresh reports whether a crate has a label.
func fresh(c Crate) bool { return c.Label != "" }

// unset takes a pointer, so it also gets a nil pointer.
func unset(note *string) bool { return note == nil }

// FuncRules calls package functions. An issue reports the function name. A
// failed function skips the fields of a struct. The validate tags name the
// same functions, which the parity test registers in go-playground.
type FuncRules struct {
	Owner string   `json:"owner" velo:"required,func=unreserved" validate:"required,unreserved"`
	Crate Crate    `json:"crate" velo:"func=fresh" validate:"fresh"`
	Spare *Crate   `json:"spare" velo:"omitnil,func=fresh" validate:"omitnil,fresh"`
	Note  *string  `json:"note" velo:"func=unset" validate:"unset"`
	Tags  []string `json:"tags" velo:"dive,func=unreserved" validate:"dive,unreserved"`
}

// Enums shows oneof and noneof on strings and integers. An integer
// alternative is decimal text, and the ci rules ignore letter case.
type Enums struct {
	Status uint16 `json:"status" velo:"oneof=200|404" validate:"oneof=200 404"`
	Delta  int8   `json:"delta" velo:"noneof=-1|0" validate:"noneof=-1 0"`
	Level  Level  `json:"level" velo:"oneof=1|2" validate:"oneof=1 2"`
	Color  string `json:"color" velo:"oneofci=red|green" validate:"oneofci=red green"`
	Name   string `json:"name" velo:"noneofci=admin|root" validate:"noneofci=admin root"`
}

// Formats shows common format rules. Each rule accepts the same text as
// go-playground. latitude, longitude, and port also accept numbers.
type Formats struct {
	Website  string  `json:"website" velo:"omitempty,url" validate:"omitempty,url"`
	Callback string  `json:"callback" velo:"omitempty,https_url" validate:"omitempty,https_url"`
	ID       string  `json:"id" velo:"uuid" validate:"uuid"`
	Version  string  `json:"version" velo:"semver" validate:"semver"`
	Host     string  `json:"host" velo:"hostname_rfc1123" validate:"hostname_rfc1123"`
	Port     uint16  `json:"port" velo:"port" validate:"port"`
	Phone    string  `json:"phone" velo:"omitempty,e164" validate:"omitempty,e164"`
	Network  string  `json:"network" velo:"omitempty,cidr" validate:"omitempty,cidr"`
	Lat      float64 `json:"lat" velo:"latitude" validate:"latitude"`
	Lng      int32   `json:"lng" velo:"longitude" validate:"longitude"`
	Meta     string  `json:"meta" velo:"omitempty,json" validate:"omitempty,json"`
}

// Encodings shows text and encoding rules. Each rule accepts the same text as
// go-playground.
type Encodings struct {
	Token    string `json:"token" velo:"jwt" validate:"jwt"`
	Payload  string `json:"payload" velo:"omitempty,base64" validate:"omitempty,base64"`
	Key      string `json:"key" velo:"base64rawurl" validate:"base64rawurl"`
	Digest   string `json:"digest" velo:"sha256" validate:"sha256"`
	ObjectID string `json:"object_id" velo:"omitempty,mongodb" validate:"omitempty,mongodb"`
	Query    string `json:"query" velo:"url_encoded" validate:"url_encoded"`
	Image    string `json:"image" velo:"omitempty,datauri" validate:"omitempty,datauri"`
	Name     string `json:"name" velo:"alphaspace,max=20" validate:"alphaspace,max=20"`
	Note     string `json:"note" velo:"excludesrune=☻" validate:"excludesrune=☻"`
	Mode     string `json:"mode" velo:"eq_ignore_case=strict" validate:"eq_ignore_case=strict"`
}

// Identifiers shows color, checksum, and identifier rules. Each rule accepts
// the same text as go-playground. luhn_checksum also accepts integers.
type Identifiers struct {
	Color    string `json:"color" velo:"hexcolor" validate:"hexcolor"`
	Accent   string `json:"accent" velo:"omitempty,rgba" validate:"omitempty,rgba"`
	Device   string `json:"device" velo:"omitempty,mac" validate:"omitempty,mac"`
	Card     string `json:"card" velo:"omitempty,credit_card" validate:"omitempty,credit_card"`
	Account  uint64 `json:"account" velo:"luhn_checksum" validate:"luhn_checksum"`
	Ref      int32  `json:"ref" velo:"omitempty,luhn_checksum" validate:"omitempty,luhn_checksum"`
	Book     string `json:"book" velo:"omitempty,isbn" validate:"omitempty,isbn"`
	Journal  string `json:"journal" velo:"omitempty,issn" validate:"omitempty,issn"`
	Vuln     string `json:"vuln" velo:"omitempty,cve" validate:"omitempty,cve"`
	Schedule string `json:"schedule" velo:"cron" validate:"cron"`
}

// Services shows network, banking, wallet, and SpiceDB rules. Each rule
// accepts the same text as go-playground.
type Services struct {
	Origin   string `json:"origin" velo:"origin" validate:"origin"`
	Upstream string `json:"upstream" velo:"hostname_port" validate:"hostname_port"`
	Label    string `json:"label" velo:"dns_rfc1035_label" validate:"dns_rfc1035_label"`
	Database string `json:"database" velo:"omitempty,mongodb_connection_string" validate:"omitempty,mongodb_connection_string"`
	Bank     string `json:"bank" velo:"omitempty,bic" validate:"omitempty,bic"`
	Wallet   string `json:"wallet" velo:"omitempty,btc_addr" validate:"omitempty,btc_addr"`
	Segwit   string `json:"segwit" velo:"omitempty,btc_addr_bech32" validate:"omitempty,btc_addr_bech32"`
	Account  string `json:"account" velo:"omitempty,eth_addr" validate:"omitempty,eth_addr"`
	Relation string `json:"relation" velo:"spicedb=permission" validate:"spicedb=permission"`
	Resource string `json:"resource" velo:"spicedb=type" validate:"spicedb=type"`
}

// Locations shows ISO 3166 and ISO 4217 code rules and postcode patterns. Each
// rule accepts the same values as go-playground.
type Locations struct {
	Country    string `json:"country" velo:"iso3166_1_alpha2" validate:"iso3166_1_alpha2"`
	Origin     string `json:"origin" velo:"country_code" validate:"country_code"`
	Member     uint16 `json:"member" velo:"omitempty,eu_country_code" validate:"omitempty,eu_country_code"`
	Region     string `json:"region" velo:"omitempty,iso3166_2" validate:"omitempty,iso3166_2"`
	Currency   string `json:"currency" velo:"iso4217" validate:"iso4217"`
	CurrencyID int    `json:"currency_id" velo:"iso4217_numeric" validate:"iso4217_numeric"`
	Zip        string `json:"zip" velo:"omitempty,postcode_iso3166_alpha2=US" validate:"omitempty,postcode_iso3166_alpha2=US"`
	Postcode   string `json:"postcode" velo:"postcode_iso3166_alpha2_field=Country" validate:"postcode_iso3166_alpha2_field=Country"`
}

// Draft is a nested value that Profile requires to stay empty.
type Draft struct {
	Body string `json:"body" velo:"required" validate:"required"`
}

// Profile shows rules that compare with another field, require a default
// value, check an EIP-55 checksum, or load a time zone.
type Profile struct {
	Title   string `json:"title" velo:"fieldcontains=Keyword" validate:"fieldcontains=Keyword"`
	Keyword string `json:"keyword"`
	Summary string `json:"summary" velo:"fieldexcludes=Secret" validate:"fieldexcludes=Secret"`
	Secret  string `json:"-" velo:"-" validate:"-"`
	Legacy  string `json:"legacy" velo:"isdefault" validate:"isdefault"`
	Draft   *Draft `json:"draft" velo:"isdefault" validate:"isdefault"`
	Zone    string `json:"zone" velo:"timezone" validate:"timezone"`
	Wallet  string `json:"wallet" velo:"omitempty,eth_addr_checksum" validate:"omitempty,eth_addr_checksum"`
}

// Endpoints shows IP, TCP, UDP, and Unix address rules and JSON in a byte
// slice. Each rule accepts the same values as go-playground.
type Endpoints struct {
	Host    string `json:"host" velo:"ip_addr" validate:"ip_addr"`
	Listen  string `json:"listen" velo:"tcp_addr" validate:"tcp_addr"`
	Metrics string `json:"metrics" velo:"omitempty,udp4_addr" validate:"omitempty,udp4_addr"`
	Mirror  string `json:"mirror" velo:"omitempty,tcp6_addr" validate:"omitempty,tcp6_addr"`
	Socket  string `json:"socket" velo:"unix_addr" validate:"unix_addr"`
	Payload []byte `json:"payload" velo:"json" validate:"json"`
}

// Palette shows OR rules and argument escapes. A failed OR group reports
// its text, such as "eq=1|gte=5", as go-playground does.
type Palette struct {
	Color  string `json:"color" velo:"rgb|rgba|hexcolor" validate:"rgb|rgba|hexcolor"`
	Accent string `json:"accent" velo:"omitempty,hexcolor|len=4" validate:"omitempty,hexcolor|len=4"`
	Level  int    `json:"level" velo:"eq=1|gte=5,eq=1|lt=7" validate:"eq=1|gte=5,eq=1|lt=7"`
	Label  string `json:"label" velo:"excludesall=0x2C0x7C" validate:"excludesall=0x2C0x7C"`
}

// Gauge shows presence rules on floats and value structs. Float -0 is zero,
// NaN is a value, and a value struct is present when one of its fields is.
type Gauge struct {
	Offset float64 `json:"offset" velo:"required" validate:"required"`
	Scale  float32 `json:"scale" velo:"omitempty,gt=1" validate:"omitempty,gt=1"`
	Bias   float64 `json:"bias" velo:"isdefault" validate:"isdefault"`
	Unit   Unit    `json:"unit" velo:"required" validate:"required"`
	Spare  Unit    `json:"spare" velo:"omitempty" validate:"omitempty"`
	Shell  Unit    `json:"shell" velo:"structonly" validate:"structonly"`
}

// Unit is a nested value struct of Gauge.
type Unit struct {
	Name string `json:"name" velo:"required" validate:"required"`
	Code int    `json:"code"`
}

// Plan supplies the values that Quota compares with.
type Plan struct {
	Limit   int
	Name    string
	Seats   []string
	Enabled *bool
}

// Quota shows cross-struct rules on numbers, text, bools, and collections. A
// nil plan fails each rule except necsfield.
type Quota struct {
	Plan    *Plan    `json:"plan" velo:"-" validate:"-"`
	Used    int      `json:"used" velo:"ltecsfield=Plan.Limit" validate:"ltecsfield=Plan.Limit"`
	Name    string   `json:"name" velo:"necsfield=Plan.Name" validate:"necsfield=Plan.Name"`
	Members []string `json:"members" velo:"ltecsfield=Plan.Seats" validate:"ltecsfield=Plan.Seats"`
	Active  bool     `json:"active" velo:"eqcsfield=Plan.Enabled" validate:"eqcsfield=Plan.Enabled"`
}
