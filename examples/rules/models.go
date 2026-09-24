// Package rules demonstrates Velo's character, string and comparison rules.
package rules

//go:generate go run github.com/happytoolin/velo/cmd/velogen

// Text uses one assertion per field so diagnostic work can be compared directly.
// The validate tags belong to the separate go-playground benchmark module.
type Text struct {
	Alpha      string `json:"alpha" velo:"alpha" validate:"alpha"`
	Alphanum   string `json:"alphanum" velo:"alphanum" validate:"alphanum"`
	Unicode    string `json:"unicode" velo:"alphaunicode" validate:"alphaunicode"`
	UnicodeNum string `json:"unicode_num" velo:"alphanumunicode" validate:"alphanumunicode"`
	ASCII      string `json:"ascii" velo:"ascii" validate:"ascii"`
	Printable  string `json:"printable" velo:"printascii" validate:"printascii"`
	Digits     string `json:"digits" velo:"number" validate:"number"`
	Decimal    string `json:"decimal" velo:"numeric" validate:"numeric"`
	Boolean    string `json:"boolean" velo:"boolean" validate:"boolean"`
	Lower      string `json:"lower" velo:"lowercase" validate:"lowercase"`
	Upper      string `json:"upper" velo:"uppercase" validate:"uppercase"`
	Code       string `json:"code" velo:"len=8" validate:"len=8"`
}

type Bounds struct {
	Positive    int     `json:"positive" velo:"gt=0" validate:"gt=0"`
	Nonnegative int64   `json:"nonnegative" velo:"gte=0" validate:"gte=0"`
	Below       float64 `json:"below" velo:"lt=100" validate:"lt=100"`
	AtMost      int     `json:"at_most" velo:"lte=64" validate:"lte=64"`
	Exact       int64   `json:"exact" velo:"len=3" validate:"len=3"`
	Mode        string  `json:"mode" velo:"eq=production" validate:"eq=production"`
	Secret      string  `json:"secret" velo:"ne=changeme" validate:"ne=changeme"`
	Enabled     bool    `json:"enabled" velo:"eq=true" validate:"eq=true"`
	Minimum     int     `json:"minimum" velo:"min=1" validate:"min=1"`
	Maximum     int     `json:"maximum" velo:"gtefield=Minimum" validate:"gtefield=Minimum"`
	Different   int     `json:"different" velo:"nefield=Minimum" validate:"nefield=Minimum"`
	StrictBelow int     `json:"strict_below" velo:"ltfield=Maximum" validate:"ltfield=Maximum"`
	Within      int     `json:"within" velo:"ltefield=Maximum" validate:"ltefield=Maximum"`
}

type Content struct {
	Contains    string `json:"contains" velo:"contains=velo" validate:"contains=velo"`
	ContainsAny string `json:"contains_any" velo:"containsany=abc" validate:"containsany=abc"`
	Excludes    string `json:"excludes" velo:"excludes=secret" validate:"excludes=secret"`
	ExcludesAll string `json:"excludes_all" velo:"excludesall=<>" validate:"excludesall=<>"`
	Starts      string `json:"starts" velo:"startswith=api-" validate:"startswith=api-"`
	Ends        string `json:"ends" velo:"endswith=.json" validate:"endswith=.json"`
	StartsNot   string `json:"starts_not" velo:"startsnotwith=tmp-" validate:"startsnotwith=tmp-"`
	EndsNot     string `json:"ends_not" velo:"endsnotwith=.exe" validate:"endsnotwith=.exe"`
}

type Batch struct {
	ID      string    `json:"id" velo:"len=8" validate:"len=8"`
	Entries []Content `json:"entries" velo:"dive" validate:"dive"`
}
