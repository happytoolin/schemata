package velo

import (
	"crypto/sha256"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestNetworkChecks(t *testing.T) {
	label := strings.Repeat("a", 63)
	eth := "0x" + strings.Repeat("aB", 20)
	for _, tc := range []struct {
		name           string
		check          func(string) bool
		valid, invalid []string
	}{
		{"origin", Origin, []string{"https://example.com", "http://example.com:8080", "http://[::1]:80", "http://1.2.3.4", "HTTP://example.com"}, []string{"", "https://example.com/", "https://example.com#", "ftp://example.com", "https://user@example.com", "https://example.com:0", "https://example.com:65536", "https://exa_mple.com", "https://example.com?", "https://", "http:example.com"}},
		{"hostname_port", HostnamePort, []string{"example.com:80", ":80", "[example.com]:80", "localhost:+80", "localhost:080", "1.2.3.4:65535"}, []string{"", "example.com", "example.com:0", "example.com:65536", "[::1]:80", "a:b:80", "example.com:", "exa mple.com:80", "[a]b:80", "a]:80"}},
		{"dns_rfc1035_label", DNSRFC1035Label, []string{"a", "abc-123", label}, []string{"", "1abc", "abc-", "Abc", label + "a", "a_b"}},
		{"mongodb_connection_string", MongoDBConnectionString, []string{"mongodb://localhost", "mongodb://h/" + strings.Repeat("a", 64), "mongodb://localhost:27017", "mongodb+srv://user:p@ss@cluster0.example.com/db?retryWrites=true&w=majority", "mongodb://h1:1,h2:2/admin", "mongodb://h?a=1&", "mongodb://h?a=1&&1b=2", "mongodb://u:$:/?#[]@h/a-b_c"}, []string{"", "mongodb://", "mongodb://h/", "mongodb://h?a=b&=c", "mongodb://h/" + strings.Repeat("a", 65), "mongodb://h/?", "mongodb://H", "mongodb://h/db1", "mongodb://u@h", "mongodb://h?1a=1", "mongodb://h:", "mongodb://h,/x", "mongodb://h?a=1&b", "mongodb://h?a", "mongodb://u:p!@h", "Mongodb://h"}},
		{"bic", BIC, []string{"DEUTDEFF", "DEUTDEFF500", "1234DEFF"}, []string{"", "DEUT12FF", "deutdeff", "DEUTDEFF5", "DEUTDEFF5000"}},
		{"bic_iso_9362_2014", BIC2014, []string{"deutdeff", "DEUTDE12", "DEUTDEFF500"}, []string{"", "1EUTDEFF", "DEUTDEFF5", "DEUTD1FF"}},
		{"eth_addr", EthereumAddress, []string{eth, strings.ToLower(eth)}, []string{"", "0X" + eth[2:], eth[:41], eth + "0", "0x" + strings.Repeat("g", 40)}},
		{"btc_addr", BitcoinAddress, []string{"1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2", "3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy", "11BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2"}, []string{"", "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN3", "2BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2", "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN0"}},
		{"btc_addr_bech32", BitcoinBech32Address, []string{"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4", "bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3", "BC1QRP33G0Q5C5TXSP9ARYSRX4K6ZDKFS4NCE4XJ0GDCCCEFVPYSXF3QCCFMV3"}, []string{"", "bc1qW508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5", "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t"}},
		{"ip_addr", IPAddr, []string{"1.2.3.4", "::1", "::ffff:1.2.3.4"}, []string{"", "1.2.3", "fe80::1%en0", "localhost", "1.2.3.4:80"}},
		{"ip4_addr", IP4Addr, []string{"1.2.3.4", "0.0.0.0", "::ffff:1.2.3.4"}, []string{"", "::1", "01.2.3.4", "1.2.3.4 "}},
		{"ip6_addr", IP6Addr, []string{"::1", "2001:db8::1"}, []string{"", "1.2.3.4", "::ffff:1.2.3.4", "fe80::1%en0", "[::1]"}},
		{"tcp_addr", TCPAddr, []string{"1.2.3.4:80", "[::1]:80", "1.2.3.4:", "1.2.3.4:+80", "1.2.3.4:http", "[::1]:65535"}, []string{"", "1.2.3.4", "::1:80", "localhost:80", "1.2.3.4:65536", "1.2.3.4:-1", "[1.2.3.4]:80", "]:80", "1.2.3.4:no-such-service"}},
		{"tcp4_addr", TCP4Addr, []string{"1.2.3.4:80", "0.0.0.0:0"}, []string{"", "[::1]:80", "::ffff:1.2.3.4:80", "1.2.3.4"}},
		{"tcp6_addr", TCP6Addr, []string{"[::1]:80", "[2001:db8::1]:443"}, []string{"", "1.2.3.4:80", "[::ffff:1.2.3.4]:80", "]:80", "::1"}},
		{"udp_addr", UDPAddr, []string{"1.2.3.4:53", "[::1]:53", "1.2.3.4:domain"}, []string{"", "1.2.3.4", "]:53", "x:53"}},
		{"udp4_addr", UDP4Addr, []string{"1.2.3.4:53"}, []string{"", "[::1]:53"}},
		{"udp6_addr", UDP6Addr, []string{"[::1]:53"}, []string{"", "1.2.3.4:53"}},
		{"unix_addr", UnixAddr, []string{"", "/tmp/velo.sock", "\x00"}, nil},
		{"spicedb", SpiceDBID, []string{"*", "user_1/a|b-c=d+e"}, []string{"", "a b", "**"}},
		{"spicedb=permission", SpiceDBPermission, []string{"", "read", "can_view2"}, []string{"ab", "read_", "Read", "1read"}},
		{"spicedb=type", SpiceDBType, []string{"document", "tenant/document"}, []string{"", "a/b", "tenant/", "tenant/doc/x", "ab/document"}},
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
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// base58Reference reports whether s is a BitcoinAddress, with math/big.
func base58Reference(s string) bool {
	if len(s) < 26 || len(s) > 35 || s[0] != '1' && s[0] != '3' {
		return false
	}
	n := new(big.Int)
	for i := range len(s) {
		d := strings.IndexByte(base58Alphabet, s[i])
		if d < 0 {
			return false
		}
		n.Mul(n, big.NewInt(58)).Add(n, big.NewInt(int64(d)))
	}
	var decoded [25]byte
	n.Mod(n, new(big.Int).Lsh(big.NewInt(1), 200)).FillBytes(decoded[:])
	first := sha256.Sum256(decoded[:21])
	second := sha256.Sum256(first[:])
	return [4]byte(second[:4]) == [4]byte(decoded[21:])
}

func TestBitcoinAddressNumbers(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	accepted := [2]int{}
	for range 20000 {
		// A number with a valid checksum in its last 25 bytes, and maybe more
		// bytes above them.
		var decoded [25]byte
		for i := range 21 {
			decoded[i] = byte(r.Uint32())
		}
		first := sha256.Sum256(decoded[:21])
		second := sha256.Sum256(first[:])
		copy(decoded[21:], second[:4])
		n := new(big.Int).SetBytes(decoded[:])
		high := r.IntN(2)
		n.Add(n, new(big.Int).Lsh(big.NewInt(int64(high)), 200))
		var digits []byte
		for n.Sign() > 0 {
			m := new(big.Int)
			n.DivMod(n, big.NewInt(58), m)
			digits = append([]byte{base58Alphabet[m.Int64()]}, digits...)
		}
		s := strings.Repeat("1", max(26-len(digits), 0)) + string(digits)
		if s[0] != '1' && s[0] != '3' && len(s) < 35 {
			s = "1" + s
		}
		if want := base58Reference(s); BitcoinAddress(s) != want {
			t.Fatalf("BitcoinAddress(%q) = %t", s, !want)
		} else if want {
			accepted[high]++
		}
		// A changed digit makes the checksum fail in most cases.
		b := []byte(s)
		b[1+r.IntN(len(b)-1)] = base58Alphabet[r.IntN(58)]
		if want := base58Reference(string(b)); BitcoinAddress(string(b)) != want {
			t.Fatalf("BitcoinAddress(%q) = %t", b, !want)
		}
	}
	if accepted[0] < 5000 || accepted[1] < 5000 {
		t.Fatalf("valid addresses: %d without and %d with more bytes", accepted[0], accepted[1])
	}
}
