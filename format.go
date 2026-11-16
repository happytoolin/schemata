package schemata

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/happytoolin/schemata/internal/ecmaregex"
	"github.com/happytoolin/schemata/internal/idna"
)

// schemaFormatChecks maps each format that CompileOptions.AssertFormat can
// assert to its check. Each check follows the grammar that the 2020-12
// specification names for the format. A format without an entry causes a
// compile error when AssertFormat is true.
var schemaFormatChecks = map[string]func(string) bool{
	"date-time":             formatDateTime,
	"date":                  formatDate,
	"time":                  formatTime,
	"duration":              formatDuration,
	"email":                 formatEmail,
	"idn-email":             formatIDNEmail,
	"hostname":              idna.Hostname,
	"idn-hostname":          idna.IDNHostname,
	"ipv4":                  formatIPv4,
	"ipv6":                  formatIPv6,
	"uri":                   func(s string) bool { scheme, ok := uriText(s, false); return ok && scheme },
	"uri-reference":         func(s string) bool { _, ok := uriText(s, false); return ok },
	"iri":                   func(s string) bool { scheme, ok := uriText(s, true); return ok && scheme },
	"iri-reference":         func(s string) bool { _, ok := uriText(s, true); return ok },
	"uuid":                  formatUUID,
	"uri-template":          formatURITemplate,
	"json-pointer":          formatJSONPointer,
	"relative-json-pointer": formatRelativeJSONPointer,
	"regex":                 ecmaregex.Valid,
}

// formatDateTime checks an RFC 3339 date-time. T and Z can be lowercase.
func formatDateTime(s string) bool {
	return len(s) > 11 && formatDate(s[:10]) && (s[10] == 'T' || s[10] == 't') && formatTime(s[11:])
}

// formatDate checks an RFC 3339 full-date.
func formatDate(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }

// uuidPattern matches the RFC 9562 text form of a UUID in either case.
var uuidPattern = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
})

// formatUUID checks the text form of a UUID.
func formatUUID(s string) bool { return uuidPattern().MatchString(s) }

// formatTime checks an RFC 3339 full-time. A leap second must be at 23:59:60
// UTC after the offset applies.
func formatTime(s string) bool {
	if len(s) < 9 || s[2] != ':' || s[5] != ':' {
		return false
	}
	hour, minute, second := twoDigits(s[0:2]), twoDigits(s[3:5]), twoDigits(s[6:8])
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || second < 0 || second > 60 {
		return false
	}
	rest := s[8:]
	if strings.HasPrefix(rest, ".") {
		digits := 1
		for digits < len(rest) && '0' <= rest[digits] && rest[digits] <= '9' {
			digits++
		}
		if digits == 1 {
			return false
		}
		rest = rest[digits:]
	}
	// The offset is Z or numeric.
	offset, numeric := timeOffset(rest)
	if !numeric && rest != "Z" && rest != "z" {
		return false
	}
	const day = 24 * 60
	return second < 60 || ((hour*60+minute-offset)%day+day)%day == day-1
}

// timeOffset returns the minutes of s, an RFC 3339 numeric offset such as
// "+05:30", and whether s is one.
func timeOffset(s string) (int, bool) {
	if len(s) != 6 || s[0] != '+' && s[0] != '-' || s[3] != ':' {
		return 0, false
	}
	hour, minute := twoDigits(s[1:3]), twoDigits(s[4:6])
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false
	}
	if s[0] == '-' {
		return -(hour*60 + minute), true
	}
	return hour*60 + minute, true
}

// twoDigits returns the value of two ASCII digits, or -1.
func twoDigits(s string) int {
	if s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return -1
	}
	return int(s[0]-'0')*10 + int(s[1]-'0')
}

// formatDateTimeExt checks the v1 date-time, an RFC 9557 date-time-ext: an
// RFC 3339 date-time, then an optional time zone and suffix tags in brackets.
func formatDateTimeExt(s string) bool {
	date, suffix, ok := strings.Cut(s, "[")
	if !ok {
		return formatDateTime(s)
	}
	if !formatDateTime(date) {
		return false
	}
	for i, tag := range strings.Split(suffix, "[") {
		tag, closed := strings.CutSuffix(tag, "]")
		key, values, isTag := strings.Cut(strings.TrimPrefix(tag, "!"), "=")
		switch {
		case !closed:
			return false
		case isTag:
			if !suffixKey(key) || !suffixValues(values) {
				return false
			}
		case i > 0 || !timeZone(key): // Only the first suffix can be a time zone.
			return false
		}
	}
	return true
}

// timeZone checks an RFC 9557 time zone: a numeric offset, or a time zone name
// of parts separated by "/". A part has at most 14 characters, as the time
// zone database names have and as the v1 test suite requires. RFC 9557 itself
// sets no limit.
func timeZone(s string) bool {
	// A name part cannot start with a sign, so s is then a numeric offset.
	if s != "" && (s[0] == '+' || s[0] == '-') {
		_, ok := timeOffset(s)
		return ok
	}
	for part := range strings.SplitSeq(s, "/") {
		if part == "" || part == "." || part == ".." || len(part) > 14 || '0' <= part[0] && part[0] <= '9' || part[0] == '-' || part[0] == '+' {
			return false
		}
		for i := range len(part) {
			if c := part[i]; !(asciiAlnum(c) || c == '.' || c == '_' || c == '-' || c == '+') {
				return false
			}
		}
	}
	return true
}

// suffixKey checks an RFC 9557 suffix key: a lowercase letter or "_", then
// lowercase letters, digits, "_", and "-".
func suffixKey(s string) bool {
	for i := range len(s) {
		c := s[i]
		if !('a' <= c && c <= 'z' || c == '_' || i > 0 && ('0' <= c && c <= '9' || c == '-')) {
			return false
		}
	}
	return s != ""
}

// suffixValues checks RFC 9557 suffix values: letters and digits in nonempty
// parts separated by "-".
func suffixValues(s string) bool {
	for part := range strings.SplitSeq(s, "-") {
		if part == "" {
			return false
		}
		for i := range len(part) {
			if !asciiAlnum(part[i]) {
				return false
			}
		}
	}
	return true
}

// asciiAlnum reports whether c is an ASCII letter or digit.
func asciiAlnum(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// formatTimeV1 checks the v1 time: an RFC 3339 full-time without a leap
// second, because a time without a date cannot name a leap second.
func formatTimeV1(s string) bool {
	return formatTime(s) && s[6:8] != "60"
}

// formatTime3 checks the draft 3 time, hh:mm:ss. The seconds go to 60 for a
// leap second, as in ISO 8601.
func formatTime3(s string) bool {
	if len(s) != 8 || s[2] != ':' || s[5] != ':' {
		return false
	}
	hour, minute, second := twoDigits(s[0:2]), twoDigits(s[3:5]), twoDigits(s[6:8])
	return hour >= 0 && hour <= 23 && minute >= 0 && minute <= 59 && second >= 0 && second <= 60
}

// formatUTCMillisec is the draft 3 utc-millisec: a number of milliseconds
// since 1970. Each number is one. A format check reads only strings, and a
// format applies only to its own type, so each string passes too.
func formatUTCMillisec(string) bool { return true }

// cssColors has the 17 color keywords and the 28 system colors of CSS 2.1, in
// lowercase.
var cssColors = map[string]bool{
	"aqua": true, "black": true, "blue": true, "fuchsia": true, "gray": true, "green": true, "lime": true,
	"maroon": true, "navy": true, "olive": true, "orange": true, "purple": true, "red": true, "silver": true,
	"teal": true, "white": true, "yellow": true,
	"activeborder": true, "activecaption": true, "appworkspace": true, "background": true, "buttonface": true,
	"buttonhighlight": true, "buttonshadow": true, "buttontext": true, "captiontext": true, "graytext": true,
	"highlight": true, "highlighttext": true, "inactiveborder": true, "inactivecaption": true,
	"inactivecaptiontext": true, "infobackground": true, "infotext": true, "menu": true, "menutext": true,
	"scrollbar": true, "threeddarkshadow": true, "threedface": true, "threedhighlight": true,
	"threedlightshadow": true, "threedshadow": true, "window": true, "windowframe": true, "windowtext": true,
}

// formatColor checks the draft 3 color, a CSS 2.1 color: a keyword, #rgb,
// #rrggbb, or rgb() with three integers or three percentages. Keywords and
// rgb are ASCII case-insensitive.
func formatColor(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	s = strings.ToLower(s)
	if hex, ok := strings.CutPrefix(s, "#"); ok {
		return (len(hex) == 3 || len(hex) == 6) && strings.Trim(hex, "0123456789abcdef") == ""
	}
	args, ok := strings.CutPrefix(s, "rgb(")
	if !ok {
		return cssColors[s]
	}
	return rgbArguments(args)
}

// rgbArguments checks the text after "rgb(" in a CSS 2.1 color: three integers
// or three percentages, separated by commas, then ")". Each can have a sign.
func rgbArguments(args string) bool {
	args, ok := strings.CutSuffix(args, ")")
	values := strings.Split(args, ",")
	if !ok || len(values) != 3 {
		return false
	}
	percents := 0
	for _, value := range values {
		value = strings.Trim(value, " \t\r\n\f")
		value, percent := strings.CutSuffix(value, "%")
		if value != "" && (value[0] == '+' || value[0] == '-') {
			value = value[1:]
		}
		// A number is [0-9]+ or [0-9]*.[0-9]+. An integer has no dot.
		whole, fraction, dot := strings.Cut(value, ".")
		number := digitsOnly(whole) && digitsOnly(fraction) && (dot && fraction != "" || !dot && whole != "")
		if !number || dot && !percent {
			return false
		}
		if percent {
			percents++
		}
	}
	return percents == 0 || percents == 3
}

// digitsOnly reports whether s has only ASCII digits.
func digitsOnly(s string) bool { return strings.Trim(s, "0123456789") == "" }

// formatDuration checks the duration grammar of RFC 3339 Appendix A. Designators
// are uppercase, as in ISO 8601.
func formatDuration(s string) bool {
	rest, ok := strings.CutPrefix(s, "P")
	if !ok {
		return false
	}
	date, clock, hasClock := strings.Cut(rest, "T")
	if !hasClock {
		return durationUnits(date, "YMD") || durationUnits(date, "W")
	}
	return (date == "" || durationUnits(date, "YMD")) && durationUnits(clock, "HMS")
}

// durationUnits reports whether s is one or more numbers, each with a
// designator, and the designators are a substring of order, such as "MD" of
// "YMD".
func durationUnits(s, order string) bool {
	next := -1
	for s != "" {
		digits := 0
		for digits < len(s) && '0' <= s[digits] && s[digits] <= '9' {
			digits++
		}
		if digits == 0 || digits == len(s) {
			return false
		}
		i := strings.IndexByte(order, s[digits])
		if i < 0 || next >= 0 && i != next {
			return false
		}
		next = i + 1
		s = s[digits+1:]
	}
	return next >= 0
}

// formatEmail checks an RFC 5321 Mailbox.
func formatEmail(s string) bool { return emailText(s, false) }

// formatIDNEmail checks an RFC 6531 Mailbox.
func formatIDNEmail(s string) bool { return emailText(s, true) }

// emailText checks the RFC 5321 Mailbox rule. A domain literal holds an IPv4
// address or an IPv6 address after the tag "IPv6:". IANA registers no other
// address literal tag. With idn, it checks the RFC 6531 Mailbox rule: the
// local part can also have non-ASCII characters, and the domain is an
// idn-hostname.
func emailText(s string, idn bool) bool {
	var domain string
	var ok bool
	if strings.HasPrefix(s, `"`) {
		domain, ok = quotedLocal(s, idn)
	} else {
		var local string
		local, domain, ok = strings.Cut(s, "@")
		ok = ok && dotAtom(local, idn)
	}
	return ok && mailDomain(domain, idn)
}

// quotedLocal checks the RFC 5321 Quoted-string at the start of the mailbox s,
// and returns the domain after it and "@". With idn, the string can also have
// non-ASCII characters.
func quotedLocal(s string, idn bool) (domain string, ok bool) {
	i := 1
	for ; i < len(s) && s[i] != '"'; i++ {
		c := s[i]
		if c == '\\' {
			i++
			if i == len(s) || s[i] < 32 || s[i] > 126 {
				return "", false
			}
		} else if (c < 32 || c > 126) && !(idn && c >= utf8.RuneSelf) {
			return "", false
		}
	}
	if i+1 >= len(s) || s[i+1] != '@' {
		return "", false
	}
	return s[i+2:], true
}

// dotAtom checks the RFC 5321 Dot-string local: atoms of atext characters,
// separated by dots. With idn, an atom can also have non-ASCII characters.
func dotAtom(local string, idn bool) bool {
	for atom := range strings.SplitSeq(local, ".") {
		if atom == "" {
			return false
		}
		for i := range len(atom) {
			if c := atom[i]; !(asciiAlnum(c) || strings.IndexByte("!#$%&'*+-/=?^_`{|}~", c) >= 0 || idn && c >= utf8.RuneSelf) {
				return false
			}
		}
	}
	return true
}

// mailDomain checks the domain of a mailbox: an address literal in brackets,
// or else a hostname of letters, digits, and "-". With idn, the hostname is an
// idn-hostname.
func mailDomain(domain string, idn bool) bool {
	if literal, ok := strings.CutPrefix(domain, "["); ok {
		literal, ok = strings.CutSuffix(literal, "]")
		if !ok {
			return false
		}
		if len(literal) >= 5 && strings.EqualFold(literal[:5], "IPv6:") {
			return smtpIPv6(literal[5:])
		}
		return smtpIPv4(literal)
	}
	if idn {
		return idna.IDNHostname(domain)
	}
	for label := range strings.SplitSeq(domain, ".") {
		if label == "" || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if c := label[i]; !(asciiAlnum(c) || c == '-') {
				return false
			}
		}
	}
	return true
}

// formatIPv4 checks a dotted IPv4 address of four decimal parts without
// leading zeros, as RFC 2673 section 3.2 defines it. IPv4-mapped IPv6 fails.
func formatIPv4(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is4()
}

// formatIPv6 checks an IPv6 address in the text form of RFC 4291, without a
// zone.
func formatIPv6(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is6() && a.Zone() == ""
}

// smtpIPv4 checks a dotted IPv4 address in the RFC 5321 form, which allows
// leading zeros in each part of 1 to 3 digits.
func smtpIPv4(s string) bool {
	parts := 0
	for part := range strings.SplitSeq(s, ".") {
		parts++
		value := 0
		for i := range len(part) {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
			value = value*10 + int(part[i]-'0')
		}
		if part == "" || len(part) > 3 || value > 255 {
			return false
		}
	}
	return parts == 4
}

// smtpIPv6 checks an IPv6 address in the RFC 5321 form: "::" stands for at
// least two groups, and the IPv4 part can have leading zeros.
func smtpIPv6(s string) bool {
	head, tail, compressed := strings.Cut(s, "::")
	if compressed && strings.Contains(tail, "::") {
		return false
	}
	if !compressed {
		groups, ok := smtpIPv6Groups(s, true)
		return ok && groups == 8
	}
	before, ok := smtpIPv6Groups(head, false)
	if !ok {
		return false
	}
	after, ok := smtpIPv6Groups(tail, true)
	return ok && before+after <= 6
}

// smtpIPv6Groups checks part, groups of 1 to 4 hexadecimal digits separated
// by ":", and returns the number of groups. With last, the part can end with
// an IPv4 address, which counts as two groups.
func smtpIPv6Groups(part string, last bool) (int, bool) {
	if part == "" {
		return 0, true
	}
	groups := 0
	for {
		field, more, found := strings.Cut(part, ":")
		if last && !found && strings.Contains(field, ".") {
			return groups + 2, smtpIPv4(field)
		}
		if field == "" || len(field) > 4 || strings.Trim(field, "0123456789abcdefABCDEF") != "" {
			return groups, false
		}
		groups++
		if !found {
			return groups, true
		}
		part = more
	}
}

// formatURITemplate checks the RFC 6570 grammar. As in erratum 6937, a literal
// can hold an apostrophe.
func formatURITemplate(s string) bool {
	for s != "" {
		if s[0] == '{' {
			end := strings.IndexByte(s, '}')
			if end < 0 || !uriTemplateExpression(s[1:end]) {
				return false
			}
			s = s[end+1:]
			continue
		}
		r, size := utf8.DecodeRuneInString(s)
		switch {
		case r == '%':
			if len(s) < 3 || !hexDigit(s[1]) || !hexDigit(s[2]) {
				return false
			}
			size = 3
		case r < 0x80:
			if r <= ' ' || r == 0x7f || strings.ContainsRune(`"%<>\^`+"`{|}", r) {
				return false
			}
		case !ucschar(r) && !iprivate(r):
			return false
		}
		s = s[size:]
	}
	return true
}

// uriTemplateExpression checks the text between the braces of an RFC 6570
// expression: an optional operator, then variable specifications separated by
// commas.
func uriTemplateExpression(s string) bool {
	if s != "" && strings.IndexByte("+#./;?&=,!@|", s[0]) >= 0 {
		s = s[1:]
	}
	for spec := range strings.SplitSeq(s, ",") {
		if !varSpec(spec) {
			return false
		}
	}
	return true
}

// varSpec checks an RFC 6570 varspec: a variable name, then an optional prefix
// modifier, such as ":3", or the explode modifier "*".
func varSpec(spec string) bool {
	name, modifier := spec, ""
	if i := strings.IndexAny(spec, ":*"); i >= 0 {
		name, modifier = spec[:i], spec[i:]
	}
	switch {
	case modifier == "" || modifier == "*":
	case len(modifier) >= 2 && len(modifier) <= 5 && modifier[0] == ':' && modifier[1] != '0':
		if strings.Trim(modifier[1:], "0123456789") != "" {
			return false
		}
	default:
		return false
	}
	return varName(name)
}

// varName checks an RFC 6570 varname: letters, digits, "_", and percent
// escapes. A dot separates two variable characters.
func varName(name string) bool {
	if name == "" || name[0] == '.' || name[len(name)-1] == '.' || strings.Contains(name, "..") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '_', c == '.':
		case c == '%' && i+2 < len(name) && hexDigit(name[i+1]) && hexDigit(name[i+2]):
			i += 2
		default:
			return false
		}
	}
	return true
}

// formatJSONPointer checks an RFC 6901 JSON Pointer.
func formatJSONPointer(s string) bool {
	if s != "" && s[0] != '/' {
		return false
	}
	for i := range len(s) {
		if s[i] == '~' && (i+1 == len(s) || s[i+1] != '0' && s[i+1] != '1') {
			return false
		}
	}
	return true
}

// formatRelativeJSONPointer checks a relative JSON Pointer, as in
// draft-handrews-relative-json-pointer-01, which the 2020-12 specification
// cites. That draft has no index manipulation, such as "0+1".
func formatRelativeJSONPointer(s string) bool {
	digits := 0
	for digits < len(s) && '0' <= s[digits] && s[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits > 1 && s[0] == '0' {
		return false
	}
	return s[digits:] == "#" || formatJSONPointer(s[digits:])
}

// ucschar reports whether r is an RFC 3987 ucschar.
func ucschar(r rune) bool {
	switch {
	case r < 0xA0:
		return false
	case r <= 0xD7FF:
		return true
	case r < 0xF900:
		return false
	case r <= 0xFDCF:
		return true
	case r < 0xFDF0:
		return false
	case r <= 0xFFEF:
		return true
	case r < 0x10000, 0xE0000 <= r && r < 0xE1000, r >= 0xF0000:
		return false
	}
	return r&0xFFFF <= 0xFFFD
}

// iprivate reports whether r is an RFC 3987 iprivate character.
func iprivate(r rune) bool {
	return 0xE000 <= r && r <= 0xF8FF || 0xF0000 <= r && r <= 0x10FFFF && r&0xFFFF <= 0xFFFD
}

// hexDigit reports whether c is an ASCII hexadecimal digit.
func hexDigit(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'f' }

// compileFormat reads format. The format-assertion vocabulary requires a
// compile error for an unknown name.
func (c *schemaCompiler) compileFormat(s *nodeState, k schemaKeyword) error {
	name, err := k.text()
	if err != nil {
		return err
	}
	known := c.draft.formats[name]
	if !known && (!c.ignore || c.vocab&vocabFormatAssertion != 0) {
		return k.invalid(fmt.Sprintf("unknown format %q", name))
	}
	if !known || !c.assertFormat && c.vocab&vocabFormatAssertion == 0 {
		return nil
	}
	check, own := c.draft.checks[name]
	if !own {
		check = schemaFormatChecks[name]
	}
	switch {
	case check != nil:
		s.n.format = check
		s.assertions++
	case !c.ignore:
		return k.invalid(fmt.Sprintf("format %q has no check", name))
	}
	return nil
}
