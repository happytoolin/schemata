package velo

import (
	"math"
	"regexp"
	"sync"

	"github.com/happytoolin/velo/internal/regexdfa"
)

// These regular expressions are copied from regexes.go of
// go-playground/validator v10.30.5, under the MIT License; see NOTICE. The
// rules that go-playground checks with a regular expression use the same
// one, so they accept the same text.

const (
	alphaRegexString                 = "^[a-zA-Z]+$"
	alphaSpaceRegexString            = "^[a-zA-Z ]+$"
	alphaNumericRegexString          = "^[a-zA-Z0-9]+$"
	alphaNumericSpaceRegexString     = "^[a-zA-Z0-9 ]+$"
	alphaUnicodeRegexString          = "^[\\p{L}]+$"
	alphaUnicodeNumericRegexString   = "^[\\p{L}\\p{N}]+$"
	numericRegexString               = "^[-+]?[0-9]+(?:\\.[0-9]+)?$"
	numberRegexString                = "^[0-9]+$"
	hexadecimalRegexString           = "^(0[xX])?[0-9a-fA-F]+$"
	hexColorRegexString              = "^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$"
	rgbRegexString                   = "^rgb\\(\\s*(?:(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])|(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%)\\s*\\)$"
	rgbaRegexString                  = "^rgba\\(\\s*(?:(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])|(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%\\s*,\\s*(?:0|[1-9]\\d?|1\\d\\d?|2[0-4]\\d|25[0-5])%)\\s*,\\s*(?:(?:0.[1-9]*)|[01])\\s*\\)$"
	hslRegexString                   = "^hsl\\(\\s*(?:0|[1-9]\\d?|[12]\\d\\d|3[0-5]\\d|360)\\s*,\\s*(?:(?:0|[1-9]\\d?|100)%)\\s*,\\s*(?:(?:0|[1-9]\\d?|100)%)\\s*\\)$"
	hslaRegexString                  = "^hsla\\(\\s*(?:0|[1-9]\\d?|[12]\\d\\d|3[0-5]\\d|360)\\s*,\\s*(?:(?:0|[1-9]\\d?|100)%)\\s*,\\s*(?:(?:0|[1-9]\\d?|100)%)\\s*,\\s*(?:(?:0.[1-9]*)|[01])\\s*\\)$"
	cmykRegexString                  = "^cmyk\\((100|[1-9]?\\d)%\\s*,\\s*(100|[1-9]?\\d)%\\s*,\\s*(100|[1-9]?\\d)%\\s*,\\s*(100|[1-9]?\\d)%\\)$"
	emailRegexString                 = "^(?:(?:(?:(?:[a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+(?:\\.([a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+)*)|(?:(?:\\x22)(?:(?:(?:(?:\\x20|\\x09)*(?:\\x0d\\x0a))?(?:\\x20|\\x09)+)?(?:(?:[\\x01-\\x08\\x0b\\x0c\\x0e-\\x1f\\x7f]|\\x21|[\\x23-\\x5b]|[\\x5d-\\x7e]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(?:(?:[\\x01-\\x09\\x0b\\x0c\\x0d-\\x7f]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}]))))*(?:(?:(?:\\x20|\\x09)*(?:\\x0d\\x0a))?(\\x20|\\x09)+)?(?:\\x22))))@(?:(?:(?:[a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(?:(?:[a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])(?:[a-zA-Z]|\\d|-|\\.|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*(?:[a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.)+(?:(?:[a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(?:(?:[a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])(?:[a-zA-Z]|\\d|-|\\.|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*(?:[a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.?$"
	e164RegexString                  = "^\\+?[1-9]\\d{7,14}$"
	base32RegexString                = "^(?:[A-Z2-7]{8})*(?:[A-Z2-7]{2}={6}|[A-Z2-7]{4}={4}|[A-Z2-7]{5}={3}|[A-Z2-7]{7}=|[A-Z2-7]{8})$"
	base64RegexString                = "^(?:[A-Za-z0-9+\\/]{4})*(?:[A-Za-z0-9+\\/]{2}==|[A-Za-z0-9+\\/]{3}=|[A-Za-z0-9+\\/]{4})$"
	base64URLRegexString             = "^(?:[A-Za-z0-9-_]{4})*(?:[A-Za-z0-9-_]{2}==|[A-Za-z0-9-_]{3}=|[A-Za-z0-9-_]{4})$"
	base64RawURLRegexString          = "^(?:[A-Za-z0-9-_]{4})*(?:[A-Za-z0-9-_]{2,4})$"
	iSBN10RegexString                = "^(?:[0-9]{9}X|[0-9]{10})$"
	iSBN13RegexString                = "^(?:(?:97(?:8|9))[0-9]{10})$"
	iSSNRegexString                  = "^(?:[0-9]{4}-[0-9]{3}[0-9X])$"
	uUID3RegexString                 = "^[0-9a-f]{8}-[0-9a-f]{4}-3[0-9a-f]{3}-[0-9a-f]{4}-[0-9a-f]{12}$"
	uUID4RegexString                 = "^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
	uUID5RegexString                 = "^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
	uUIDRegexString                  = "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"
	uUID3RFC4122RegexString          = "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-3[0-9a-fA-F]{3}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"
	uUID4RFC4122RegexString          = "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$"
	uUID5RFC4122RegexString          = "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-5[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$"
	uLIDRegexString                  = "^(?i)[A-HJKMNP-TV-Z0-9]{26}$"
	aSCIIRegexString                 = "^[\x00-\x7F]*$"
	printableASCIIRegexString        = "^[\x20-\x7E]*$"
	multibyteRegexString             = "[^\x00-\x7F]"
	dataURIRegexString               = `^data:((?:\w+\/(?:([^;]|;[^;]).)+)?)`
	latitudeRegexString              = "^[-+]?([1-8]?\\d(\\.\\d+)?|90(\\.0+)?)$"
	longitudeRegexString             = "^[-+]?(180(\\.0+)?|((1[0-7]\\d)|([1-9]?\\d))(\\.\\d+)?)$"
	sSNRegexString                   = `^[0-9]{3}[ -]?(0[1-9]|[1-9][0-9])[ -]?([1-9][0-9]{3}|[0-9][1-9][0-9]{2}|[0-9]{2}[1-9][0-9]|[0-9]{3}[1-9])$`
	hostnameRegexStringRFC952        = `^[a-zA-Z]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`
	hostnameRegexStringRFC1123       = `^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`
	fqdnRegexStringRFC1123           = `^([a-zA-Z0-9]{1}[a-zA-Z0-9-]{0,62})(\.[a-zA-Z0-9]{1}[a-zA-Z0-9-]{0,62})*?(\.[a-zA-Z]{1}[a-zA-Z0-9-]{0,62})\.?$`
	btcAddressRegexString            = `^[13][a-km-zA-HJ-NP-Z1-9]{25,34}$`
	btcAddressUpperRegexStringBech32 = `^BC1[02-9AC-HJ-NP-Z]{7,76}$`
	btcAddressLowerRegexStringBech32 = `^bc1[02-9ac-hj-np-z]{7,76}$`
	ethAddressRegexString            = `^0x[0-9a-fA-F]{40}$`
	uRLEncodedRegexString            = `^(?:[^%]|%[0-9A-Fa-f]{2})*$`
	hTMLEncodedRegexString           = `&#[x]?([0-9a-fA-F]{2})|(&gt)|(&lt)|(&quot)|(&amp)+[;]?`
	hTMLRegexString                  = `<[/]?([a-zA-Z]+).*?>`
	jWTRegexString                   = "^[A-Za-z0-9-_]+\\.[A-Za-z0-9-_]+\\.[A-Za-z0-9-_]*$"
	bic2014RegexString               = `^[A-Za-z]{6}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$`
	bic2022RegexString               = `^[A-Z0-9]{4}[A-Z]{2}[A-Z0-9]{2}(?:[A-Z0-9]{3})?$`
	semverRegexString                = `^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`
	dnsRegexStringRFC1035Label       = "^[a-z]([-a-z0-9]*[a-z0-9])?$"
	cveRegexString                   = `^CVE-(1999|2\d{3})-(0[^0]\d{2}|0\d[^0]\d{1}|0\d{2}[^0]|[1-9]{1}\d{3,})$`
	mongodbConnStringRegexString     = "^mongodb(\\+srv)?:\\/\\/(([a-zA-Z\\d]+):([a-zA-Z\\d$:\\/?#\\[\\]@]+)@)?(([a-z\\d.-]+)(:[\\d]+)?)((,(([a-z\\d.-]+)(:(\\d+))?))*)?(\\/[a-zA-Z-_]{1,64})?(\\?(([a-zA-Z]+)=([a-zA-Z\\d]+))(&(([a-zA-Z\\d]+)=([a-zA-Z\\d]+))?)*)?$"
	cronRegexString                  = `^((@(annually|yearly|monthly|weekly|daily|hourly|reboot))|(@every (\d+(ns|us|µs|ms|s|m|h))+)|(([A-Za-z0-9*?][A-Za-z0-9*?/,#L-]+|[*?0-9])( +([A-Za-z0-9*?][A-Za-z0-9*?/,#L-]+|[*?0-9])){4,6}))$`
	spicedbIDRegexString             = `^(([a-zA-Z0-9/_|\-=+]{1,})|\*)$`
	spicedbPermissionRegexString     = "^([a-z][a-z0-9_]{1,62}[a-z0-9])?$"
	spicedbTypeRegexString           = "^([a-z][a-z0-9_]{1,61}[a-z0-9]/)?[a-z][a-z0-9_]{1,62}[a-z0-9]$"
	einRegexString                   = "^(\\d{2}-\\d{7})$"
)

// lazyRegexp compiles s at its first use, as go-playground does.
type lazyRegexp struct {
	once sync.Once
	expr string
	dfa  *regexdfa.DFA  // Nil for the few expressions that a DFA cannot express.
	re   *regexp.Regexp // Set only when dfa is nil.
}

// maxRegexStates limits the table of one expression. The largest expression
// in this package needs about 300 states.
const maxRegexStates = 4096

func (r *lazyRegexp) compile() {
	dfa, err := regexdfa.Compile(r.expr, maxRegexStates, math.MaxInt)
	if err != nil {
		r.re = regexp.MustCompile(r.expr)
		return
	}
	r.dfa = dfa
}

// MatchString gives the result of regexp.MatchString.
func (r *lazyRegexp) MatchString(s string) bool {
	r.once.Do(r.compile)
	if r.dfa != nil {
		return r.dfa.MatchString(s)
	}
	return r.re.MatchString(s)
}

var (
	alphaRegex                 = &lazyRegexp{expr: alphaRegexString}
	alphaSpaceRegex            = &lazyRegexp{expr: alphaSpaceRegexString}
	alphaNumericRegex          = &lazyRegexp{expr: alphaNumericRegexString}
	alphanNumericSpaceRegex    = &lazyRegexp{expr: alphaNumericSpaceRegexString}
	alphaUnicodeRegex          = &lazyRegexp{expr: alphaUnicodeRegexString}
	alphaUnicodeNumericRegex   = &lazyRegexp{expr: alphaUnicodeNumericRegexString}
	numericRegex               = &lazyRegexp{expr: numericRegexString}
	numberRegex                = &lazyRegexp{expr: numberRegexString}
	hexadecimalRegex           = &lazyRegexp{expr: hexadecimalRegexString}
	hexColorRegex              = &lazyRegexp{expr: hexColorRegexString}
	rgbRegex                   = &lazyRegexp{expr: rgbRegexString}
	rgbaRegex                  = &lazyRegexp{expr: rgbaRegexString}
	hslRegex                   = &lazyRegexp{expr: hslRegexString}
	hslaRegex                  = &lazyRegexp{expr: hslaRegexString}
	cmykRegex                  = &lazyRegexp{expr: cmykRegexString}
	emailRegex                 = &lazyRegexp{expr: emailRegexString}
	e164Regex                  = &lazyRegexp{expr: e164RegexString}
	base32Regex                = &lazyRegexp{expr: base32RegexString}
	base64Regex                = &lazyRegexp{expr: base64RegexString}
	base64URLRegex             = &lazyRegexp{expr: base64URLRegexString}
	base64RawURLRegex          = &lazyRegexp{expr: base64RawURLRegexString}
	iSBN10Regex                = &lazyRegexp{expr: iSBN10RegexString}
	iSBN13Regex                = &lazyRegexp{expr: iSBN13RegexString}
	iSSNRegex                  = &lazyRegexp{expr: iSSNRegexString}
	uUID3Regex                 = &lazyRegexp{expr: uUID3RegexString}
	uUID4Regex                 = &lazyRegexp{expr: uUID4RegexString}
	uUID5Regex                 = &lazyRegexp{expr: uUID5RegexString}
	uUIDRegex                  = &lazyRegexp{expr: uUIDRegexString}
	uUID3RFC4122Regex          = &lazyRegexp{expr: uUID3RFC4122RegexString}
	uUID4RFC4122Regex          = &lazyRegexp{expr: uUID4RFC4122RegexString}
	uUID5RFC4122Regex          = &lazyRegexp{expr: uUID5RFC4122RegexString}
	uLIDRegex                  = &lazyRegexp{expr: uLIDRegexString}
	aSCIIRegex                 = &lazyRegexp{expr: aSCIIRegexString}
	printableASCIIRegex        = &lazyRegexp{expr: printableASCIIRegexString}
	multibyteRegex             = &lazyRegexp{expr: multibyteRegexString}
	dataURIRegex               = &lazyRegexp{expr: dataURIRegexString}
	latitudeRegex              = &lazyRegexp{expr: latitudeRegexString}
	longitudeRegex             = &lazyRegexp{expr: longitudeRegexString}
	sSNRegex                   = &lazyRegexp{expr: sSNRegexString}
	hostnameRegexRFC952        = &lazyRegexp{expr: hostnameRegexStringRFC952}
	hostnameRegexRFC1123       = &lazyRegexp{expr: hostnameRegexStringRFC1123}
	fqdnRegexRFC1123           = &lazyRegexp{expr: fqdnRegexStringRFC1123}
	btcAddressRegex            = &lazyRegexp{expr: btcAddressRegexString}
	btcUpperAddressRegexBech32 = &lazyRegexp{expr: btcAddressUpperRegexStringBech32}
	btcLowerAddressRegexBech32 = &lazyRegexp{expr: btcAddressLowerRegexStringBech32}
	ethAddressRegex            = &lazyRegexp{expr: ethAddressRegexString}
	uRLEncodedRegex            = &lazyRegexp{expr: uRLEncodedRegexString}
	hTMLEncodedRegex           = &lazyRegexp{expr: hTMLEncodedRegexString}
	hTMLRegex                  = &lazyRegexp{expr: hTMLRegexString}
	jWTRegex                   = &lazyRegexp{expr: jWTRegexString}
	bic2014Regex               = &lazyRegexp{expr: bic2014RegexString}
	bic2022Regex               = &lazyRegexp{expr: bic2022RegexString}
	semverRegex                = &lazyRegexp{expr: semverRegexString}
	dnsRegexRFC1035Label       = &lazyRegexp{expr: dnsRegexStringRFC1035Label}
	cveRegex                   = &lazyRegexp{expr: cveRegexString}
	mongodbConnectionRegex     = &lazyRegexp{expr: mongodbConnStringRegexString}
	cronRegex                  = &lazyRegexp{expr: cronRegexString}
	spicedbIDRegex             = &lazyRegexp{expr: spicedbIDRegexString}
	spicedbPermissionRegex     = &lazyRegexp{expr: spicedbPermissionRegexString}
	spicedbTypeRegex           = &lazyRegexp{expr: spicedbTypeRegexString}
	einRegex                   = &lazyRegexp{expr: einRegexString}
)
