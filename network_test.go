package velo

import (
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
		{"mongodb_connection_string", MongoDBConnectionString, []string{"mongodb://localhost", "mongodb://localhost:27017", "mongodb+srv://user:p@ss@cluster0.example.com/db?retryWrites=true&w=majority", "mongodb://h1:1,h2:2/admin", "mongodb://h?a=1&", "mongodb://h?a=1&&1b=2", "mongodb://u:$:/?#[]@h/a-b_c"}, []string{"", "mongodb://", "mongodb://h/", "mongodb://h/?", "mongodb://H", "mongodb://h/db1", "mongodb://u@h", "mongodb://h?1a=1", "mongodb://h:", "mongodb://h,/x", "mongodb://h?a=1&b", "mongodb://h?a", "mongodb://u:p!@h", "Mongodb://h"}},
		{"bic", BIC, []string{"DEUTDEFF", "DEUTDEFF500", "1234DEFF"}, []string{"", "DEUT12FF", "deutdeff", "DEUTDEFF5", "DEUTDEFF5000"}},
		{"bic_iso_9362_2014", BIC2014, []string{"deutdeff", "DEUTDE12", "DEUTDEFF500"}, []string{"", "1EUTDEFF", "DEUTDEFF5", "DEUTD1FF"}},
		{"eth_addr", EthereumAddress, []string{eth, strings.ToLower(eth)}, []string{"", "0X" + eth[2:], eth[:41], eth + "0", "0x" + strings.Repeat("g", 40)}},
		{"btc_addr", BitcoinAddress, []string{"1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2", "3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy"}, []string{"", "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN3", "2BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN2", "1BvBMSEYstWetqTFn5Au4m4GFg7xJaNVN0"}},
		{"btc_addr_bech32", BitcoinBech32Address, []string{"bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "BC1QW508D6QEJXTDG4Y5R3ZARVARY0C5XW7KV8F3T4", "bc1qrp33g0q5c5txsp9arysrx4k6zdkfs4nce4xj0gdcccefvpysxf3qccfmv3"}, []string{"", "bc1qW508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t5", "tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx", "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t"}},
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
