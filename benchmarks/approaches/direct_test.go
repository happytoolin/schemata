package approaches

import (
	"unicode/utf8"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/approaches/models"
)

// Explicit direct checks form the manually maintained comparison.
// No generator or runtime plan is needed to compile these functions.

func manualBoundsIsValid(v *models.Bounds) bool {
	if v == nil {
		return false
	}
	n0 := v.A
	if n0 < 1 || n0 > 1000 {
		return false
	}
	n1 := v.B
	if n1 < 1 || n1 > 1000 {
		return false
	}
	n2 := v.C
	if n2 < 1 || n2 > 1000 {
		return false
	}
	n3 := v.D
	if n3 < 1 || n3 > 1000 {
		return false
	}
	n4 := v.E
	if n4 < 1 || n4 > 1000 {
		return false
	}
	n5 := v.F
	if n5 < 1 || n5 > 1000 {
		return false
	}
	n6 := v.G
	if n6 < 1 || n6 > 1000 {
		return false
	}
	n7 := v.H
	if n7 < 1 || n7 > 1000 {
		return false
	}
	return true
}

func manualBoundsValidate(v *models.Bounds) error {
	if v == nil {
		return velo.Issue{Rule: "required"}
	}
	n0 := v.A
	if n0 < 1 {
		return velo.Issue{Path: "/a", Rule: "min"}
	}
	if n0 > 1000 {
		return velo.Issue{Path: "/a", Rule: "max"}
	}
	n1 := v.B
	if n1 < 1 {
		return velo.Issue{Path: "/b", Rule: "min"}
	}
	if n1 > 1000 {
		return velo.Issue{Path: "/b", Rule: "max"}
	}
	n2 := v.C
	if n2 < 1 {
		return velo.Issue{Path: "/c", Rule: "min"}
	}
	if n2 > 1000 {
		return velo.Issue{Path: "/c", Rule: "max"}
	}
	n3 := v.D
	if n3 < 1 {
		return velo.Issue{Path: "/d", Rule: "min"}
	}
	if n3 > 1000 {
		return velo.Issue{Path: "/d", Rule: "max"}
	}
	n4 := v.E
	if n4 < 1 {
		return velo.Issue{Path: "/e", Rule: "min"}
	}
	if n4 > 1000 {
		return velo.Issue{Path: "/e", Rule: "max"}
	}
	n5 := v.F
	if n5 < 1 {
		return velo.Issue{Path: "/f", Rule: "min"}
	}
	if n5 > 1000 {
		return velo.Issue{Path: "/f", Rule: "max"}
	}
	n6 := v.G
	if n6 < 1 {
		return velo.Issue{Path: "/g", Rule: "min"}
	}
	if n6 > 1000 {
		return velo.Issue{Path: "/g", Rule: "max"}
	}
	n7 := v.H
	if n7 < 1 {
		return velo.Issue{Path: "/h", Rule: "min"}
	}
	if n7 > 1000 {
		return velo.Issue{Path: "/h", Rule: "max"}
	}
	return nil
}

func manualBoundsValidateAll(v *models.Bounds) []velo.Issue {
	if v == nil {
		return []velo.Issue{{Rule: "required"}}
	}
	var dst []velo.Issue
	n0 := v.A
	if n0 < 1 {
		dst = append(dst, velo.Issue{Path: "/a", Rule: "min"})
	}
	if n0 > 1000 {
		dst = append(dst, velo.Issue{Path: "/a", Rule: "max"})
	}
	n1 := v.B
	if n1 < 1 {
		dst = append(dst, velo.Issue{Path: "/b", Rule: "min"})
	}
	if n1 > 1000 {
		dst = append(dst, velo.Issue{Path: "/b", Rule: "max"})
	}
	n2 := v.C
	if n2 < 1 {
		dst = append(dst, velo.Issue{Path: "/c", Rule: "min"})
	}
	if n2 > 1000 {
		dst = append(dst, velo.Issue{Path: "/c", Rule: "max"})
	}
	n3 := v.D
	if n3 < 1 {
		dst = append(dst, velo.Issue{Path: "/d", Rule: "min"})
	}
	if n3 > 1000 {
		dst = append(dst, velo.Issue{Path: "/d", Rule: "max"})
	}
	n4 := v.E
	if n4 < 1 {
		dst = append(dst, velo.Issue{Path: "/e", Rule: "min"})
	}
	if n4 > 1000 {
		dst = append(dst, velo.Issue{Path: "/e", Rule: "max"})
	}
	n5 := v.F
	if n5 < 1 {
		dst = append(dst, velo.Issue{Path: "/f", Rule: "min"})
	}
	if n5 > 1000 {
		dst = append(dst, velo.Issue{Path: "/f", Rule: "max"})
	}
	n6 := v.G
	if n6 < 1 {
		dst = append(dst, velo.Issue{Path: "/g", Rule: "min"})
	}
	if n6 > 1000 {
		dst = append(dst, velo.Issue{Path: "/g", Rule: "max"})
	}
	n7 := v.H
	if n7 < 1 {
		dst = append(dst, velo.Issue{Path: "/h", Rule: "min"})
	}
	if n7 > 1000 {
		dst = append(dst, velo.Issue{Path: "/h", Rule: "max"})
	}
	return dst
}

func manualTextIsValid(v *models.Text) bool {
	if v == nil {
		return false
	}
	n0 := utf8.RuneCountInString(v.Name)
	if n0 < 3 || n0 > 32 {
		return false
	}
	n1 := utf8.RuneCountInString(v.City)
	if n1 < 3 || n1 > 32 {
		return false
	}
	n2 := utf8.RuneCountInString(v.Team)
	if n2 < 3 || n2 > 32 {
		return false
	}
	n3 := utf8.RuneCountInString(v.Note)
	if n3 < 3 || n3 > 32 {
		return false
	}
	return true
}

func manualTextValidate(v *models.Text) error {
	if v == nil {
		return velo.Issue{Rule: "required"}
	}
	n0 := utf8.RuneCountInString(v.Name)
	if n0 < 3 {
		return velo.Issue{Path: "/name", Rule: "min"}
	}
	if n0 > 32 {
		return velo.Issue{Path: "/name", Rule: "max"}
	}
	n1 := utf8.RuneCountInString(v.City)
	if n1 < 3 {
		return velo.Issue{Path: "/city", Rule: "min"}
	}
	if n1 > 32 {
		return velo.Issue{Path: "/city", Rule: "max"}
	}
	n2 := utf8.RuneCountInString(v.Team)
	if n2 < 3 {
		return velo.Issue{Path: "/team", Rule: "min"}
	}
	if n2 > 32 {
		return velo.Issue{Path: "/team", Rule: "max"}
	}
	n3 := utf8.RuneCountInString(v.Note)
	if n3 < 3 {
		return velo.Issue{Path: "/note", Rule: "min"}
	}
	if n3 > 32 {
		return velo.Issue{Path: "/note", Rule: "max"}
	}
	return nil
}

func manualTextValidateAll(v *models.Text) []velo.Issue {
	if v == nil {
		return []velo.Issue{{Rule: "required"}}
	}
	var dst []velo.Issue
	n0 := utf8.RuneCountInString(v.Name)
	if n0 < 3 {
		dst = append(dst, velo.Issue{Path: "/name", Rule: "min"})
	}
	if n0 > 32 {
		dst = append(dst, velo.Issue{Path: "/name", Rule: "max"})
	}
	n1 := utf8.RuneCountInString(v.City)
	if n1 < 3 {
		dst = append(dst, velo.Issue{Path: "/city", Rule: "min"})
	}
	if n1 > 32 {
		dst = append(dst, velo.Issue{Path: "/city", Rule: "max"})
	}
	n2 := utf8.RuneCountInString(v.Team)
	if n2 < 3 {
		dst = append(dst, velo.Issue{Path: "/team", Rule: "min"})
	}
	if n2 > 32 {
		dst = append(dst, velo.Issue{Path: "/team", Rule: "max"})
	}
	n3 := utf8.RuneCountInString(v.Note)
	if n3 < 3 {
		dst = append(dst, velo.Issue{Path: "/note", Rule: "min"})
	}
	if n3 > 32 {
		dst = append(dst, velo.Issue{Path: "/note", Rule: "max"})
	}
	return dst
}

func manualNestedIsValid(v *models.Nested) bool {
	if v == nil {
		return false
	}
	n0 := utf8.RuneCountInString(v.Shipping.Name)
	if n0 < 3 || n0 > 32 {
		return false
	}
	n1 := v.Shipping.Count
	if n1 < 1 || n1 > 1000 {
		return false
	}
	n2 := utf8.RuneCountInString(v.Billing.Name)
	if n2 < 3 || n2 > 32 {
		return false
	}
	n3 := v.Billing.Count
	if n3 < 1 || n3 > 1000 {
		return false
	}
	return true
}

func manualNestedValidate(v *models.Nested) error {
	if v == nil {
		return velo.Issue{Rule: "required"}
	}
	n0 := utf8.RuneCountInString(v.Shipping.Name)
	if n0 < 3 {
		return velo.Issue{Path: "/shipping/name", Rule: "min"}
	}
	if n0 > 32 {
		return velo.Issue{Path: "/shipping/name", Rule: "max"}
	}
	n1 := v.Shipping.Count
	if n1 < 1 {
		return velo.Issue{Path: "/shipping/count", Rule: "min"}
	}
	if n1 > 1000 {
		return velo.Issue{Path: "/shipping/count", Rule: "max"}
	}
	n2 := utf8.RuneCountInString(v.Billing.Name)
	if n2 < 3 {
		return velo.Issue{Path: "/billing/name", Rule: "min"}
	}
	if n2 > 32 {
		return velo.Issue{Path: "/billing/name", Rule: "max"}
	}
	n3 := v.Billing.Count
	if n3 < 1 {
		return velo.Issue{Path: "/billing/count", Rule: "min"}
	}
	if n3 > 1000 {
		return velo.Issue{Path: "/billing/count", Rule: "max"}
	}
	return nil
}

func manualNestedValidateAll(v *models.Nested) []velo.Issue {
	if v == nil {
		return []velo.Issue{{Rule: "required"}}
	}
	var dst []velo.Issue
	n0 := utf8.RuneCountInString(v.Shipping.Name)
	if n0 < 3 {
		dst = append(dst, velo.Issue{Path: "/shipping/name", Rule: "min"})
	}
	if n0 > 32 {
		dst = append(dst, velo.Issue{Path: "/shipping/name", Rule: "max"})
	}
	n1 := v.Shipping.Count
	if n1 < 1 {
		dst = append(dst, velo.Issue{Path: "/shipping/count", Rule: "min"})
	}
	if n1 > 1000 {
		dst = append(dst, velo.Issue{Path: "/shipping/count", Rule: "max"})
	}
	n2 := utf8.RuneCountInString(v.Billing.Name)
	if n2 < 3 {
		dst = append(dst, velo.Issue{Path: "/billing/name", Rule: "min"})
	}
	if n2 > 32 {
		dst = append(dst, velo.Issue{Path: "/billing/name", Rule: "max"})
	}
	n3 := v.Billing.Count
	if n3 < 1 {
		dst = append(dst, velo.Issue{Path: "/billing/count", Rule: "min"})
	}
	if n3 > 1000 {
		dst = append(dst, velo.Issue{Path: "/billing/count", Rule: "max"})
	}
	return dst
}
