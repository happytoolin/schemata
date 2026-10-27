// Package velotest checks that the result modes of a validator agree.
package velotest

import (
	"slices"
	"testing"

	"github.com/happytoolin/velo"
)

// Modes checks that v reports want. IsValid must accept exactly when want is
// empty, ValidateAll must return want, or nil when want is empty, and Validate
// must return the first issue of want.
func Modes(t testing.TB, v velo.Validator, want []velo.Issue) {
	t.Helper()
	got := v.ValidateAll()
	if !slices.Equal(got, want) || (got == nil) != (len(want) == 0) {
		t.Fatalf("ValidateAll: got %#v; want %#v", got, want)
	}
	if v.IsValid() != (len(want) == 0) {
		t.Fatalf("IsValid: got %t; want %t", v.IsValid(), len(want) == 0)
	}
	err := v.Validate()
	switch {
	case len(want) == 0 && err != nil:
		t.Fatalf("Validate: got %v; want nil", err)
	case len(want) > 0 && err != want[0]: //nolint:errorlint // Validate must return the issue itself.
		t.Fatalf("Validate: got %v; want %v", err, want[0])
	}
}
