package compare

import (
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/examples/rules"
)

func TestProfileParity(t *testing.T) {
	for i, model := range []rules.Profile{
		{Zone: "UTC"},
		{Title: "abc", Keyword: "", Summary: "", Secret: "", Zone: "Europe/Oslo"},
		{Title: "Velo", Keyword: "velo", Summary: "a token b", Secret: "token", Legacy: " ", Draft: &rules.Draft{}, Zone: ""},
		{Title: "東京Ⅷ", Keyword: "京", Summary: "x", Secret: "y", Draft: &rules.Draft{Body: "text"}, Zone: "local", Wallet: "0x52908400098527886E0F7030069857D2E4169EE7"},
		{Zone: "Mars/Base", Wallet: "0x52908400098527886e0F7030069857D2E4169EE7"},
	} {
		if got, want := model.AppendIssues(nil, 0), playgroundIssues(nil, &model); !slices.Equal(got, want) {
			t.Fatalf("%d: velo=%v playground=%v", i, got, want)
		}
	}
	for _, s := range []string{"", "UTC", "utc", "Local", "LOCAL", "lOcAl", "Europe/Oslo", "America/New_York", "Etc/GMT+5", "../etc/passwd", "/etc/passwd", "Mars/Base", "\x00"} {
		if got, want := velo.TimeZone(s), validate.Var(s, "timezone") == nil; got != want {
			t.Fatalf("timezone %q: velo=%t playground=%t", s, got, want)
		}
	}
	for _, pair := range [][2]string{{"", ""}, {"abc", ""}, {"", "a"}, {"abc", "b"}, {"abc", "B"}, {"東京", "京"}, {"\xff", "\xff"}} {
		for _, tag := range []string{"fieldcontains", "fieldexcludes"} {
			got := strings.Contains(pair[0], pair[1]) == (tag == "fieldcontains")
			if want := validate.VarWithValue(pair[0], pair[1], tag) == nil; got != want {
				t.Fatalf("%s %q %q: velo=%t playground=%t", tag, pair[0], pair[1], got, want)
			}
		}
	}
}

// FuzzEthereumChecksum builds hexadecimal addresses with mixed letter case, so
// most inputs reach the checksum comparison.
func FuzzEthereumChecksum(f *testing.F) {
	for _, s := range []string{"5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", "52908400098527886E0F7030069857D2E4169EE7", "000000000000000000000000000000000000dEaD"} {
		address, _ := hex.DecodeString(s)
		f.Add(address, []byte{0, 0, 0, 0, 0})
	}
	f.Fuzz(func(t *testing.T, address, upper []byte) {
		text := []byte("0x" + hex.EncodeToString(address))
		for i := 2; i < len(text); i++ {
			if j := (i - 2) / 8; j < len(upper) && upper[j]>>((i-2)%8)&1 == 1 && text[i] >= 'a' {
				text[i] -= 'a' - 'A'
			}
		}
		s := string(text)
		if got, want := velo.EthereumAddressChecksum(s), validate.Var(s, "eth_addr_checksum") == nil; got != want {
			t.Fatalf("eth_addr_checksum(%q): velo=%t playground=%t", s, got, want)
		}
	})
}
