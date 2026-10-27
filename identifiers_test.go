package velo

import "testing"

func TestIdentifierChecks(t *testing.T) {
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"hexcolor", HexColor, []string{"#fff", "#ffff", "#FFFFFF", "#ffffff80"}, []string{"", "#", "fff", "#ff", "#fffff", "#ggg", "#fffffff"}},
		{"rgb", RGB, []string{"rgb(0,0,0)", "rgb( 255 , 255 , 255 )", "rgb(10%,20%,255%)", "rgb(\t1,\n2,3\r)"}, []string{"", "rgb(256,0,0)", "rgb(01,0,0)", "rgb(1%,2,3)", "rgb(1,2)", "rgb(1,2,3", "RGB(1,2,3)", "rgb(1 %,2%,3%)", "rgb(1,2,3)x", "rgb(1,2,3\v)"}},
		{"rgba", RGBA, []string{"rgba(0,0,0,0)", "rgba(0,0,0,1)", "rgba(0,0,0,0.5)", "rgba(0,0,0,0x5)", "rgba(0,0,0,0))", "rgba(0,0,0,0é9 )", "rgba(1%,2%,3%, 0.)"}, []string{"rgba(0,0,0)", "rgba(0,0,0,0.05)", "rgba(0,0,0,1.0)", "rgba(0,0,0,.5)", "rgba(0,0,0,0\n5)", "rgba(0,0,0,2)"}},
		{"hsl", HSL, []string{"hsl(360,100%,100%)", "hsl( 0 , 0% , 0% )"}, []string{"hsl(361,0%,0%)", "hsl(0,101%,0%)", "hsl(0,0,0)", "hsl(0%,0%,0%)", "hsl(0,0%,0%,0)"}},
		{"hsla", HSLA, []string{"hsla(120,50%,50%,0.3)", "hsla(0,0%,0%,1 )"}, []string{"hsla(120,50%,50%)", "hsla(120,50%,50%,0.0)"}},
		{"cmyk", CMYK, []string{"cmyk(0%,50%,100%,10%)", "cmyk(0%, 50% ,100%,10%)"}, []string{"cmyk( 0%,0%,0%,0%)", "cmyk(0%,0%,0%,101%)", "cmyk(0%,0%,0%,0% )", "cmyk(0%,0%,0%)"}},
		{"mac", MAC, []string{"00:00:5e:00:53:01", "00-00-5E-00-53-01", "0000.5e00.5301", "00:00:5e:00:53:01:02:03", "00005e005301", "00005E0053010203"}, []string{"", "00:00:5e-00:53:01", "00:00:5e:00:53", "00:00:5e:00:53:0g", "0000.5e00.530", "0000:5e00:5301", "00005e00530", "00005e00530g", "00005e0053010", "00005e00530102"}},
		{"luhn_checksum", LuhnChecksum, []string{"79927398713", "00", "18"}, []string{"", "0", "79927398710", "7992 7398713", "+18"}},
		{"credit_card", CreditCard, []string{"4111111111111111", "4111 1111 1111 1111", "411 1111111111111"}, []string{"", "41 11111111111111", "4111111111111112", "4111  1111 1111 1111", " 4111111111111111", "41111111111"}},
		{"isbn10", ISBN10, []string{"0306406152", "0-306-40615-2", "080442957X", "0 306 40615 2"}, []string{"", "0306406153", "0-3-0-6-406152", "080442957x", "X306406152"}},
		{"isbn13", ISBN13, []string{"9780306406157", "978-0-306-40615-7", "978 0 306 40615 7"}, []string{"", "9780306406158", "9770306406157", "9-7-8-0-3-06406157"}},
		{"isbn", ISBN, []string{"0306406152", "9780306406157"}, []string{"030640615", "97803064061570"}},
		{"issn", ISSN, []string{"0378-5955", "2434-561X", "0317-8471"}, []string{"", "0378-5956", "03785955", "2434-561x", "0378-595"}},
		{"ssn", SSN, []string{"123-45-6789", "123 45 6789", "123-45 6789", "000-01-0001"}, []string{"", "123456789", "123-00-6789", "123-45-0000", "123_45_6789", "123-45-678a"}},
		{"ein", EIN, []string{"12-3456789"}, []string{"", "123456789", "12-345678", "1a-3456789"}},
		{"cve", CVE, []string{"CVE-2021-44228", "CVE-1999-0001", "CVE-2020-0a12", "CVE-2020-00\n1"}, []string{"", "CVE-2020-0000", "CVE-1998-1234", "CVE-2020-123", "CVE-3000-1234", "cve-2020-1234", "CVE-2020-01234", "CVE-2a20-1234", "CVE-2020", "CVE-2020-01"}},
		{"urn_rfc2141", URNRFC2141, []string{"urn:isbn:0451450523", "URN:a:%zz", "urn:ux:x", "urn:urna:b", "urn:a-:x"}, []string{"", "urn:a:", "urn::x", "urn:urn:x", "urn:uab:x", "urn:u:a:b", "urn:a:%4", "urn:a:~", "urn:-a:x", "urn:ab:x/"}},
		{"urn_rfc8141", URNRFC8141, []string{"urn:ab:x/y?+r?=q#f", "urn:urn:x", "urn:urn-1:x", "urn:ab:x?+r?=", "urn:ab:x?+a?+/b", "urn:ab:x#"}, []string{"urn:a:x", "urn:a-:x", "urn:urn-a:x", "urn:URN-0:x", "urn:ab:/x", "urn:ab:x?+", "urn:ab:x?+a?+b", "urn:ab:x?=a?=b", "urn:ab:x#a#b"}},
		{"cron", Cron, []string{"* * * * *", "0 0 * * 1-5", "*/5 * * * * *", "*  * * * *", "MON * * * * * 2024", "@daily", "@every 1h30m", "@every 1µs", "@every 1ms5s"}, []string{"", "@every ", "@every 1", "@every 5x", "* * * *", "* * * * * * * *", " * * * * *", "* * * * * ", "* * * * *\t", "a * * * *", "-5 * * * *", "@Daily", "@every  1s"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, s := range tc.valid {
				if !tc.check(s) {
					t.Errorf("rejected %q", s)
				}
			}
			for _, s := range tc.invalid {
				if tc.check(s) {
					t.Errorf("accepted %q", s)
				}
			}
		})
	}
	for n, want := range map[uint64]bool{0: false, 9: false, 18: true, 79927398713: true, 79927398710: false, 1<<64 - 1: false} {
		if got := LuhnChecksumUint(n); got != want {
			t.Errorf("LuhnChecksumUint(%d) = %t", n, got)
		}
	}
}
