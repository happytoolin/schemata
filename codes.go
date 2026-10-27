package velo

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// The checks in this file match go-playground/validator v10.30.5 and use its
// code tables. Codes are case-sensitive.

// CountryAlpha2 accepts an ISO 3166-1 alpha-2 country code, such as NO.
func CountryAlpha2(s string) bool { return len(s) == 2 && tableCode(countryAlpha2, s) }

// EUCountryAlpha2 accepts the alpha-2 code of a European Union member.
func EUCountryAlpha2(s string) bool { return len(s) == 2 && tableCode(euCountryAlpha2, s) }

// CountryAlpha3 accepts an ISO 3166-1 alpha-3 country code, such as NOR.
func CountryAlpha3(s string) bool { return len(s) == 3 && tableCode(countryAlpha3, s) }

// EUCountryAlpha3 accepts the alpha-3 code of a European Union member.
func EUCountryAlpha3(s string) bool { return len(s) == 3 && tableCode(euCountryAlpha3, s) }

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
func CountryNumericUint(n uint64) bool { return numberCode(countryNumbers, n%1000) }

// EUCountryNumericUint reports whether n modulo 1000 is the numeric code of a
// European Union member.
func EUCountryNumericUint(n uint64) bool { return numberCode(euCountryNumbers, n%1000) }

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
		return tableCode(subdivisions4, s)
	case 5:
		return tableCode(subdivisions5, s)
	case 6:
		return tableCode(subdivisions6, s)
	}
	return false
}

// Currency accepts an ISO 4217 currency code, such as EUR.
func Currency(s string) bool { return len(s) == 3 && tableCode(currencies, s) }

// CurrencyNumericUint reports whether n is an ISO 4217 numeric currency code.
func CurrencyNumericUint(n uint64) bool { return n < 1000 && numberCode(currencyNumbers, n) }

// TimeZone accepts a name that time.LoadLocation loads, such as Europe/Oslo
// or UTC. Empty text and Local in any letter case fail. The result depends on
// the time zone database of the system, and each call can read it.
func TimeZone(s string) bool {
	if s == "" || strings.ToLower(s) == "local" {
		return false
	}
	_, err := time.LoadLocation(s)
	return err == nil
}

// tableCode reports whether s is in table, which holds sorted codes of len(s)
// bytes, each followed by a space.
func tableCode(table, s string) bool {
	w := len(s) + 1
	i, j := 0, len(table)/w
	for i < j {
		h := int(uint(i+j) >> 1)
		if table[h*w:h*w+w-1] < s {
			i = h + 1
		} else {
			j = h
		}
	}
	return i < len(table)/w && table[i*w:i*w+w-1] == s
}

// numberCode reports whether n, which is less than 1000, is in a table of
// three-digit codes.
func numberCode(table string, n uint64) bool {
	code := [3]byte{byte('0' + n/100), byte('0' + n/10%10), byte('0' + n%10)}
	return tableCode(table, string(code[:]))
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
