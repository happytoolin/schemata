package velo

import (
	"strings"
	"testing"

	"github.com/happytoolin/velo/internal/codetable"
)

func TestCodeChecks(t *testing.T) {
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"iso3166_1_alpha2", CountryAlpha2, []string{"AD", "NO", "ZW", "XK"}, []string{"", "no", "N", "NOR", "AA", "ZZ", "NO "}},
		{"iso3166_1_alpha2_eu", EUCountryAlpha2, []string{"AT", "SK", "PL"}, []string{"NO", "GB", "at"}},
		{"iso3166_1_alpha3", CountryAlpha3, []string{"ABW", "NOR", "ZWE"}, []string{"", "nor", "NO", "AAA", "ZZZ"}},
		{"iso3166_1_alpha3_eu", EUCountryAlpha3, []string{"AUT", "POL", "SWE"}, []string{"NOR", "GBR"}},
		{"iso3166_1_alpha_numeric", CountryNumeric, []string{"248", "004", "4", "+4", "1004", "9223372036854775004"}, []string{"", "0", "1", "-4", "4.0", " 4", "9223372036854775808", "1_004", "invalid_int"}},
		{"iso3166_1_alpha_numeric_eu", EUCountryNumeric, []string{"752", "040", "1752"}, []string{"826", "-752"}},
		{"country_code", CountryCode, []string{"NO", "POL", "248"}, []string{"", "1", "0", "pol"}},
		{"eu_country_code", EUCountryCode, []string{"POL", "PL", "724"}, []string{"NO", "1", "826"}},
		{"iso3166_2", CountrySubdivision, []string{"US-CA", "AD-02", "GB-ABE"}, []string{"", "US", "US-", "US-XX", "us-ca", "GB-ABEX"}},
		{"timezone", TimeZone, []string{"UTC", "Europe/Oslo", "America/New_York"}, []string{"", "Local", "LOCAL", "local", "Mars/Base", "../etc/passwd", "/etc/passwd"}},
		{"iso4217", Currency, []string{"EUR", "TRY", "SLE", "XCG"}, []string{"", "USA", "SLL", "eur", "EU"}},
	} {
		t.Run(tc.name, func(t *testing.T) { checkStrings(t, tc.check, tc.valid, tc.invalid) })
	}
	for n, want := range map[uint64]bool{0: false, 1: false, 248: true, 1248: true, 1<<64 - 1: false} {
		if got := CountryNumericUint(n); got != want {
			t.Errorf("CountryNumericUint(%d) = %t", n, got)
		}
	}
	for n, want := range map[uint64]bool{8: true, 13: false, 925: true, 931: false, 1008: false} {
		if got := CurrencyNumericUint(n); got != want {
			t.Errorf("CurrencyNumericUint(%d) = %t", n, got)
		}
	}
	for _, table := range []string{countryAlpha2, euCountryAlpha2, countryAlpha3, euCountryAlpha3, countryNumbers,
		euCountryNumbers, subdivisions4, subdivisions5, subdivisions6, currencies, currencyNumbers} {
		codes := strings.Fields(table)
		for i, code := range codes {
			if i > 0 && codes[i-1] >= code || len(code) != len(codes[0]) || !codetable.Contains(table, code) {
				t.Fatalf("table order or lookup failed at %q", code)
			}
		}
	}
}

// TestCodeSets checks each set against its table for each code of letters or
// digits of the table's length.
func TestCodeSets(t *testing.T) {
	for _, tc := range []struct {
		table string
		set   *codetable.Set
	}{
		{countryAlpha2, &countryAlpha2Set}, {euCountryAlpha2, &euCountryAlpha2Set},
		{countryAlpha3, &countryAlpha3Set}, {euCountryAlpha3, &euCountryAlpha3Set},
		{countryNumbers, &countryNumberSet}, {euCountryNumbers, &euCountryNumberSet},
		{currencies, &currencySet}, {currencyNumbers, &currencyNumberSet},
	} {
		alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		if tc.table[0] <= '9' {
			alphabet = "0123456789"
		}
		size := strings.IndexByte(tc.table, ' ')
		code := make([]byte, size)
		var walk func(int)
		walk = func(i int) {
			if i == size {
				if got, want := tc.set.Contains(string(code)), codetable.Contains(tc.table, string(code)); got != want {
					t.Errorf("Contains(%q) = %t; want %t", code, got, want)
				}
				return
			}
			for j := range len(alphabet) {
				code[i] = alphabet[j]
				walk(i + 1)
			}
		}
		walk(0)
	}
}

func TestPostcode(t *testing.T) {
	for _, tc := range []struct {
		country, value string
		want           bool
	}{
		{"VN", "700000", true}, {"VN", "ABC", false}, {"GB", "EC1A 1BB", true}, {"GB", "CF10 1B1H", false},
		{"GB", "GIR 0AAx", true}, {"VI", "00803", true}, {"VI", "1234567", false}, {"US", "12345-6789", true},
		{"LC", "123456", false}, {"XX", "123456", false}, {"", "", false},
	} {
		if got := Postcode(tc.country, tc.value); got != tc.want {
			t.Errorf("Postcode(%q, %q) = %t", tc.country, tc.value, got)
		}
	}
	if !PostcodeCountry("US") || PostcodeCountry("LC") || PostcodeCountry("us") {
		t.Error("PostcodeCountry is wrong")
	}
	for i := 1; i < len(postcodePatterns); i++ {
		if postcodePatterns[i-1].country >= postcodePatterns[i].country {
			t.Fatalf("postcode patterns are not sorted at %s", postcodePatterns[i].country)
		}
	}
}
