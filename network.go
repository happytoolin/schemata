package velo

import (
	"crypto/sha256"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// The checks in this file follow go-playground/validator v10.30.5. They do
// not perform network lookups.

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
	host := u.Hostname()
	if host == "" || net.ParseIP(host) == nil && !hostnameRegexRFC1123().MatchString(host) {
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
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		return false
	}
	if n, err := strconv.ParseInt(port, 10, 32); err != nil || n < 1 || n > 65535 {
		return false
	}
	return host == "" || hostnameRegexRFC1123().MatchString(host)
}

// DNSRFC1035Label accepts a DNS label of 1 to 63 characters: a lowercase
// ASCII letter, then lowercase letters, digits, or hyphens. The last
// character is not a hyphen.
func DNSRFC1035Label(s string) bool { return len(s) <= 63 && dnsRegexRFC1035Label().MatchString(s) }

// MongoDBConnectionString accepts the connection strings that go-playground's
// pattern accepts: mongodb:// or mongodb+srv://, optional user:password@,
// hosts with optional ports, an optional /database, and an optional query.
func MongoDBConnectionString(s string) bool { return mongodbConnectionRegex().MatchString(s) }

// BIC accepts an ISO 9362:2022 business identifier code: 8 or 11 uppercase
// ASCII letters and digits, where characters 5 and 6 are letters.
func BIC(s string) bool { return bic2022Regex().MatchString(s) }

// BIC2014 accepts an ISO 9362:2014 business identifier code: 6 ASCII letters,
// then 2 or 5 ASCII letters or digits, in either case.
func BIC2014(s string) bool { return bic2014Regex().MatchString(s) }

// EthereumAddress accepts 0x and 40 hexadecimal digits in either case. It does
// not check the EIP-55 mixed-case checksum.
func EthereumAddress(s string) bool { return ethAddressRegex().MatchString(s) }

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

// BitcoinAddress accepts a Base58Check P2PKH or P2SH address: 26 to 35
// characters that start with 1 or 3, with a valid double SHA-256 checksum. As
// in go-playground, the decoded number keeps only its last 25 bytes.
func BitcoinAddress(s string) bool {
	if !btcAddressRegex().MatchString(s) {
		return false
	}
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	var decoded [25]byte
	for i := range len(s) {
		d := strings.IndexByte(alphabet, s[i])
		for j := len(decoded) - 1; j >= 0; j-- {
			d += 58 * int(decoded[j])
			decoded[j] = byte(d % 256)
			d /= 256
		}
	}
	first := sha256.Sum256(decoded[:21])
	second := sha256.Sum256(first[:])
	return [4]byte(second[:4]) == [4]byte(decoded[21:])
}

// BitcoinBech32Address accepts a bc1 segwit address in one letter case, with
// a valid bech32 checksum and a witness program of 2 to 40 bytes. A version 0
// address has 42 or 62 characters. As in go-playground, it uses the bech32
// constant for every version and does not check the padding bits.
func BitcoinBech32Address(s string) bool {
	if !btcLowerAddressRegexBech32().MatchString(s) && !btcUpperAddressRegexBech32().MatchString(s) {
		return false
	}
	switch len(s) % 8 {
	case 0, 3, 5:
		return false
	}
	s = strings.ToLower(s)
	const alphabet = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	data := make([]int, 0, len(s)-3)
	for _, c := range s[3:] {
		data = append(data, strings.IndexRune(alphabet, c))
	}
	version := data[0]
	if version < 0 || version > 16 || version == 0 && len(s) != 42 && len(s) != 62 {
		return false
	}
	// The human-readable part is always "bc".
	p := 1
	for _, v := range append([]int{3, 3, 0, 2, 3}, data...) {
		b := p >> 25
		p = (p&0x1ffffff)<<5 ^ v
		for i, g := range [...]int{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3} {
			if b>>i&1 == 1 {
				p ^= g
			}
		}
	}
	if p != 1 {
		return false
	}
	// The program has 5 bits for each character between the version and the
	// six checksum characters.
	program := len(data[1:len(data)-6]) * 5 / 8
	return program >= 2 && program <= 40
}

// SpiceDBID accepts * or one or more ASCII letters, digits, and / _ | - = +.
// The spicedb and spicedb=id tags use it.
func SpiceDBID(s string) bool { return spicedbIDRegex().MatchString(s) }

// SpiceDBPermission accepts empty text or a SpiceDB permission name: 3 to 64
// lowercase ASCII letters, digits, or underscores that start with a letter and
// do not end with an underscore.
func SpiceDBPermission(s string) bool { return spicedbPermissionRegex().MatchString(s) }

// SpiceDBType accepts a SpiceDB object type name, with an optional prefix such
// as "tenant/". The prefix name has 3 to 63 characters, and the type name has
// 3 to 64. Both use the SpiceDBPermission character rules.
func SpiceDBType(s string) bool { return spicedbTypeRegex().MatchString(s) }
