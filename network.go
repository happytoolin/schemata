package velo

import (
	"crypto/sha256"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// The checks in this file match go-playground/validator v10.30.5. They use
// no regular expressions and do not perform network lookups.

// Origin accepts a web origin: http or https, a host, and an optional port
// from 1 to 65535. A path, query, fragment, or user information fails. The
// host is an IP address or an RFC 1123 host name.
func Origin(s string) bool {
	// url.Parse drops an empty fragment, so a # always fails.
	if s == "" || strings.Contains(s, "#") {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Path != "" || u.RawQuery != "" ||
		u.ForceQuery || u.Fragment != "" || u.User != nil {
		return false
	}
	if host := u.Hostname(); host == "" || !IP(host) && !HostnameRFC1123(host) {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		return err == nil && n != 0
	}
	return true
}

// HostnamePort accepts host:port, as net.SplitHostPort splits it. The port
// is a number from 1 to 65535 that strconv.ParseInt reads, so a + sign and
// leading zeros pass. An empty host passes. Another host must be an RFC 1123
// host name, so IPv6 addresses fail.
func HostnamePort(s string) bool {
	host, port, ok := splitHostPort(s)
	if !ok {
		return false
	}
	if n, err := strconv.ParseInt(port, 10, 32); err != nil || n < 1 || n > 65535 {
		return false
	}
	return host == "" || HostnameRFC1123(host)
}

// splitHostPort follows net.SplitHostPort.
func splitHostPort(s string) (host, port string, ok bool) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return "", "", false
	}
	j, k := 0, 0
	if s[0] == '[' {
		end := strings.IndexByte(s, ']')
		if end < 0 || end+1 != i {
			return "", "", false
		}
		host, j, k = s[1:end], 1, end+1
	} else if host = s[:i]; strings.IndexByte(host, ':') >= 0 {
		return "", "", false
	}
	if strings.IndexByte(s[j:], '[') >= 0 || strings.IndexByte(s[k:], ']') >= 0 {
		return "", "", false
	}
	return host, s[i+1:], true
}

// DNSRFC1035Label accepts a DNS label of 1 to 63 characters: a lowercase
// ASCII letter, then lowercase letters, digits, or hyphens. The last
// character is not a hyphen.
func DNSRFC1035Label(s string) bool {
	if s == "" || len(s) > 63 || s[0] < 'a' || s[0] > 'z' || s[len(s)-1] == '-' {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

// MongoDBConnectionString accepts the connection strings that go-playground
// accepts: mongodb:// or mongodb+srv://, optional user:password@, one or more
// comma-separated lowercase hosts with optional ports, an optional /database,
// and an optional ?key=value&... query.
func MongoDBConnectionString(s string) bool {
	rest, ok := strings.CutPrefix(s, "mongodb://")
	if !ok {
		if rest, ok = strings.CutPrefix(s, "mongodb+srv://"); !ok {
			return false
		}
	}
	// A password can contain @, and nothing after it can, so the last @ ends
	// the credentials.
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		if !mongoCredentials(rest[:at]) {
			return false
		}
		rest = rest[at+1:]
	}
	hosts, tail := rest, ""
	if i := strings.IndexAny(rest, "/?"); i >= 0 {
		hosts, tail = rest[:i], rest[i:]
	}
	for host := range strings.SplitSeq(hosts, ",") {
		name, port, hasPort := strings.Cut(host, ":")
		if name == "" || !mongoHostName(name) || hasPort && (port == "" || !digits(port)) {
			return false
		}
	}
	if database, ok := strings.CutPrefix(tail, "/"); ok {
		tail = ""
		if i := strings.IndexByte(database, '?'); i >= 0 {
			database, tail = database[:i], database[i:]
		}
		if database == "" || len(database) > 64 || !mongoText(database, false, "-_") {
			return false
		}
	}
	query, ok := strings.CutPrefix(tail, "?")
	if !ok {
		return tail == ""
	}
	return mongoQuery(query)
}

// mongoCredentials reports whether s is user:password, where the user has
// ASCII letters and digits, and the password has ASCII letters, digits, and
// the bytes $:/?#[]@. Neither can be empty.
func mongoCredentials(s string) bool {
	user, password, _ := strings.Cut(s, ":")
	return user != "" && password != "" && ASCIIAlnum(user) && mongoText(password, true, "$:/?#[]@")
}

// mongoHostName reports whether s has only lowercase ASCII letters, digits,
// dots, and hyphens.
func mongoHostName(s string) bool {
	for i := range len(s) {
		if c := s[i]; (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '.' && c != '-' {
			return false
		}
	}
	return true
}

// mongoQuery reports whether s is a list of key=value pairs separated by &.
// Keys and values have ASCII letters and digits, and the first key has only
// letters. After the first pair, each & can stand alone.
func mongoQuery(s string) bool {
	for i := 0; s != "" || i == 0; i++ {
		var pair string
		pair, s, _ = strings.Cut(s, "&")
		if pair == "" && i > 0 {
			continue
		}
		key, value, _ := strings.Cut(pair, "=")
		if key == "" || value == "" || !ASCIIAlnum(key) || !ASCIIAlnum(value) || i == 0 && !Alpha(key) {
			return false
		}
	}
	return true
}

// mongoText reports whether each byte is an ASCII letter, a digit if digits
// is true, or a byte in extra.
func mongoText(s string, digits bool, extra string) bool {
	for i := range len(s) {
		if c := s[i]; !letter(c) && (!digits || c < '0' || c > '9') && strings.IndexByte(extra, c) < 0 {
			return false
		}
	}
	return true
}

// BIC accepts an ISO 9362:2022 business identifier code: 8 or 11 uppercase
// ASCII letters and digits, where characters 5 and 6 are letters.
func BIC(s string) bool {
	if len(s) != 8 && len(s) != 11 {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < 'A' || c > 'Z') && (i == 4 || i == 5 || c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// BIC2014 accepts an ISO 9362:2014 business identifier code: 6 ASCII letters,
// then 2 or 5 ASCII letters or digits, in either case.
func BIC2014(s string) bool {
	if len(s) != 8 && len(s) != 11 {
		return false
	}
	for i := range len(s) {
		if c := s[i]; !letter(c) && (i < 6 || c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// EthereumAddress accepts 0x and 40 hexadecimal digits in either case. It does
// not check the EIP-55 mixed-case checksum.
func EthereumAddress(s string) bool {
	if len(s) != 42 || s[:2] != "0x" {
		return false
	}
	for i := 2; i < len(s); i++ {
		if !hexDigit(s[i]) {
			return false
		}
	}
	return true
}

// EthereumAddressChecksum accepts an address that EthereumAddress accepts and
// that has a valid EIP-55 checksum. Each letter is uppercase exactly when the
// matching digit of the Keccak-256 hash of the lowercase address is 8 or more.
// As in go-playground, an address in one letter case also needs the checksum.
func EthereumAddressChecksum(s string) bool {
	if !EthereumAddress(s) {
		return false
	}
	// The 40 lowercase digits fit in one block. Keccak pads the block with
	// 0x01 after the data and 0x80 in its last byte.
	var state [25]uint64
	for i := range 40 {
		// Digits already have the 0x20 bit, so this only lowercases letters.
		state[i/8] |= uint64(s[2+i]|0x20) << (8 * (i % 8))
	}
	state[5] ^= 0x01
	state[16] ^= 0x80 << 56
	keccakF1600(&state)
	for i := range 40 {
		c := s[2+i]
		if c <= '9' {
			continue
		}
		digit := byte(state[i/16]>>(8*(i/2%8))) >> 4
		if i%2 == 1 {
			digit = byte(state[i/16]>>(8*(i/2%8))) & 0xf
		}
		if (digit >= 8) != (c <= 'F') {
			return false
		}
	}
	return true
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// base58Digits maps each byte to its Base58 digit, or to -1.
var base58Digits = func() (t [256]int8) {
	for i := range t {
		t[i] = -1
	}
	for i := range len(base58Alphabet) {
		t[base58Alphabet[i]] = int8(i)
	}
	return t
}()

// BitcoinAddress accepts a Base58Check P2PKH or P2SH address: 26 to 35
// characters that start with 1 or 3, with a valid double SHA-256 checksum. As
// in go-playground, the decoded number keeps only its last 25 bytes.
func BitcoinAddress(s string) bool {
	if len(s) < 26 || len(s) > 35 || s[0] != '1' && s[0] != '3' {
		return false
	}
	// The number is held in 32-bit limbs, lowest first; 224 bits hold the
	// last 25 bytes. Each pass adds up to five digits, because 58^5 < 2^32.
	var limbs [7]uint32
	for i := 0; i < len(s); {
		mul, carry := uint64(1), uint64(0)
		for end := min(i+5, len(s)); i < end; i++ {
			d := base58Digits[s[i]]
			if d < 0 {
				return false
			}
			mul *= 58
			carry = carry*58 + uint64(d)
		}
		for j := range limbs {
			carry += uint64(limbs[j]) * mul
			limbs[j] = uint32(carry)
			carry >>= 32
		}
	}
	var decoded [25]byte
	for i := range decoded {
		decoded[24-i] = byte(limbs[i/4] >> (8 * (i % 4)))
	}
	first := sha256.Sum256(decoded[:21])
	second := sha256.Sum256(first[:])
	return [4]byte(second[:4]) == [4]byte(decoded[21:])
}

const bech32Alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// BitcoinBech32Address accepts a bc1 segwit address in one letter case, with
// a valid bech32 checksum and a witness program of 2 to 40 bytes. A version 0
// address has 42 or 62 characters. As in go-playground, it uses the bech32
// constant for every version and does not check the padding bits.
func BitcoinBech32Address(s string) bool {
	upper := strings.HasPrefix(s, "BC1")
	if !upper && !strings.HasPrefix(s, "bc1") || !bech32Length(s) {
		return false
	}
	p := 1
	for _, v := range [...]int{3, 3, 0, 2, 3} { // The human-readable part "bc".
		p = bech32Step(p, v)
	}
	for i := 3; i < len(s); i++ {
		c := s[i]
		if upper != (c >= 'A' && c <= 'Z') && (c < '0' || c > '9') {
			return false // Both letter cases appear.
		}
		v := strings.IndexByte(bech32Alphabet, c|0x20)
		if c <= '9' {
			v = strings.IndexByte(bech32Alphabet, c)
		}
		if v < 0 || i == 3 && v > 16 {
			return false
		}
		p = bech32Step(p, v)
	}
	return p == 1
}

// bech32Length reports whether the bc1 address s has a length that
// BitcoinBech32Address accepts: 10 to 79 characters, with a witness program
// of 2 to 40 bytes, and 42 or 62 characters for version 0.
func bech32Length(s string) bool {
	if len(s) < 10 || len(s) > 79 {
		return false
	}
	switch len(s) % 8 {
	case 0, 3, 5:
		return false
	}
	if (s[3] == 'q' || s[3] == 'Q') && len(s) != 42 && len(s) != 62 { // Version 0.
		return false
	}
	program := (len(s) - 10) * 5 / 8
	return program >= 2 && program <= 40
}

func bech32Step(p, v int) int {
	b := p >> 25
	p = (p&0x1ffffff)<<5 ^ v
	for i, g := range [...]int{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3} {
		if b>>i&1 == 1 {
			p ^= g
		}
	}
	return p
}

// SpiceDBID accepts * or one or more ASCII letters, digits, and / _ | - = +.
// The spicedb and spicedb=id tags use it.
func SpiceDBID(s string) bool {
	if s == "*" {
		return true
	}
	for i := range len(s) {
		if c := s[i]; !letter(c) && (c < '0' || c > '9') && !strings.ContainsRune("/_|-=+", rune(c)) {
			return false
		}
	}
	return s != ""
}

// SpiceDBPermission accepts empty text or a SpiceDB permission name: 3 to 64
// lowercase ASCII letters, digits, or underscores that start with a letter and
// do not end with an underscore.
func SpiceDBPermission(s string) bool { return s == "" || spiceDBName(s, 64) }

// SpiceDBType accepts a SpiceDB object type name, with an optional prefix such
// as "tenant/". The prefix name has 3 to 63 characters, and the type name has
// 3 to 64. Both use the SpiceDBPermission character rules.
func SpiceDBType(s string) bool {
	prefix, name, found := strings.Cut(s, "/")
	if !found {
		return spiceDBName(s, 64)
	}
	return spiceDBName(prefix, 63) && spiceDBName(name, 64)
}

func spiceDBName(s string, limit int) bool {
	if len(s) < 3 || len(s) > limit || s[0] < 'a' || s[0] > 'z' || s[len(s)-1] == '_' {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}

// IPv4 accepts dotted decimal IPv4, with no leading zeroes or mapped IPv6.
func IPv4(s string) bool {
	i := 0
	for part := range 4 {
		start := i
		value := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			if i-start == 3 || i > start && s[start] == '0' {
				return false
			}
			value = value*10 + int(s[i]-'0')
			i++
		}
		if i == start || value > 255 {
			return false
		}
		if part == 3 {
			return i == len(s)
		}
		if i >= len(s) || s[i] != '.' {
			return false
		}
		i++
	}
	return false
}

// IPv6 rejects scoped zones and IPv4-mapped addresses.
func IPv6(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is6() && !a.Is4In6() && a.Zone() == ""
}
