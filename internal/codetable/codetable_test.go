package codetable

import "testing"

func TestContains(t *testing.T) {
	const table = "AD AE AF ZW "
	for code, want := range map[string]bool{
		"AD": true, "AE": true, "AF": true, "ZW": true,
		"AA": false, "AG": false, "ZZ": false, "ad": false,
	} {
		if got := Contains(table, code); got != want {
			t.Errorf("Contains(%q) = %t", code, got)
		}
	}
	if Contains("", "AD") {
		t.Error("an empty table contains AD")
	}
}
