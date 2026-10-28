package velo

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/happytoolin/velo/internal/codetable"
)

// The checks in this file match go-playground/validator v10.30.5 and use its
// code tables. Codes are case-sensitive.

// The sets hold the code tables of one length as bits, so that a check reads
// one bit.
var (
	countryAlpha2Set   = codetable.NewSet(countryAlpha2)
	euCountryAlpha2Set = codetable.NewSet(euCountryAlpha2)
	countryAlpha3Set   = codetable.NewSet(countryAlpha3)
	euCountryAlpha3Set = codetable.NewSet(euCountryAlpha3)
	countryNumberSet   = codetable.NewSet(countryNumbers)
	euCountryNumberSet = codetable.NewSet(euCountryNumbers)
	currencySet        = codetable.NewSet(currencies)
	currencyNumberSet  = codetable.NewSet(currencyNumbers)
)

// CountryAlpha2 accepts an ISO 3166-1 alpha-2 country code, such as NO.
func CountryAlpha2(s string) bool { return countryAlpha2Set.Contains(s) }

// EUCountryAlpha2 accepts the alpha-2 code of a European Union member.
func EUCountryAlpha2(s string) bool { return euCountryAlpha2Set.Contains(s) }

// CountryAlpha3 accepts an ISO 3166-1 alpha-3 country code, such as NOR.
func CountryAlpha3(s string) bool { return countryAlpha3Set.Contains(s) }

// EUCountryAlpha3 accepts the alpha-3 code of a European Union member.
func EUCountryAlpha3(s string) bool { return euCountryAlpha3Set.Contains(s) }

// CountryNumeric accepts decimal text that strconv.Atoi reads, where the value
// modulo 1000 is an ISO 3166-1 numeric country code. A + sign and leading zeros
// pass, and 1578 passes as 578.
func CountryNumeric(s string) bool {
	n, err := strconv.Atoi(s)
	return err == nil && n >= 0 && CountryNumericUint(uint64(n))
}

// EUCountryNumeric is CountryNumeric for the European Union members.
func EUCountryNumeric(s string) bool {
	n, err := strconv.Atoi(s)
	return err == nil && n >= 0 && EUCountryNumericUint(uint64(n))
}

// CountryNumericUint reports whether n modulo 1000 is an ISO 3166-1 numeric
// country code.
func CountryNumericUint(n uint64) bool { return countryNumberSet.Has(int(n % 1000)) }

// EUCountryNumericUint reports whether n modulo 1000 is the numeric code of a
// European Union member.
func EUCountryNumericUint(n uint64) bool { return euCountryNumberSet.Has(int(n % 1000)) }

// CountryCode accepts text that CountryAlpha2, CountryAlpha3, or
// CountryNumeric accepts.
func CountryCode(s string) bool { return CountryAlpha2(s) || CountryAlpha3(s) || CountryNumeric(s) }

// EUCountryCode accepts text that EUCountryAlpha2, EUCountryAlpha3, or
// EUCountryNumeric accepts.
func EUCountryCode(s string) bool {
	return EUCountryAlpha2(s) || EUCountryAlpha3(s) || EUCountryNumeric(s)
}

// CountrySubdivision accepts an ISO 3166-2 subdivision code, such as US-CA.
func CountrySubdivision(s string) bool {
	switch len(s) {
	case 4:
		return codetable.Contains(subdivisions4, s)
	case 5:
		return codetable.Contains(subdivisions5, s)
	case 6:
		return codetable.Contains(subdivisions6, s)
	}
	return false
}

// Currency accepts an ISO 4217 currency code, such as EUR.
func Currency(s string) bool { return currencySet.Contains(s) }

// CurrencyNumericUint reports whether n is an ISO 4217 numeric currency code.
func CurrencyNumericUint(n uint64) bool { return n < 1000 && currencyNumberSet.Has(int(n)) }

// TimeZone accepts a name that time.LoadLocation loads, such as Europe/Oslo
// or UTC. Empty text and Local in any letter case fail. The result depends on
// the time zone database of the system, and each call can read it.
func TimeZone(s string) bool {
	if s == "" || strings.EqualFold(s, "local") {
		return false
	}
	_, err := time.LoadLocation(s)
	return err == nil
}

type postcodePattern struct{ country, pattern string }

// postcodeRegexps holds each compiled pattern after its first use.
var postcodeRegexps [len(postcodePatterns)]atomic.Pointer[regexp.Regexp]

// Postcode reports whether s matches the postcode pattern of the country
// with ISO 3166-1 alpha-2 code country. It uses go-playground's regular
// expression for that country, so some patterns are not anchored at both
// ends. A country without a pattern fails.
func Postcode(country, s string) bool {
	i, ok := postcodeIndex(country)
	if !ok {
		return false
	}
	re := postcodeRegexps[i].Load()
	if re == nil {
		re = regexp.MustCompile(postcodePatterns[i].pattern)
		postcodeRegexps[i].Store(re)
	}
	return re.MatchString(s)
}

// PostcodeCountry reports whether Postcode has a pattern for country.
func PostcodeCountry(country string) bool {
	_, ok := postcodeIndex(country)
	return ok
}

func postcodeIndex(country string) (int, bool) {
	return slices.BinarySearchFunc(postcodePatterns[:], country, func(p postcodePattern, c string) int {
		return strings.Compare(p.country, c)
	})
}
