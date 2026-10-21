package approaches

import (
	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/benchmarks/approaches/models"
)

// Explicit direct checks form the manually maintained comparison.
// No generator or runtime plan is needed to compile these functions.

func manualBoundsCheck(v *models.Bounds) bool {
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

func manualBoundsAppend(v *models.Bounds, dst []velo.Issue, limit int) []velo.Issue {
	if limit < 0 {
		return dst
	}
	if v == nil {
		return append(dst, velo.Issue{Rule: "required"})
	}
	start := len(dst)
	n0 := v.A
	if n0 < 1 {
		dst = append(dst, velo.Issue{Path: "/a", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n0 > 1000 {
		dst = append(dst, velo.Issue{Path: "/a", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n1 := v.B
	if n1 < 1 {
		dst = append(dst, velo.Issue{Path: "/b", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n1 > 1000 {
		dst = append(dst, velo.Issue{Path: "/b", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n2 := v.C
	if n2 < 1 {
		dst = append(dst, velo.Issue{Path: "/c", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n2 > 1000 {
		dst = append(dst, velo.Issue{Path: "/c", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n3 := v.D
	if n3 < 1 {
		dst = append(dst, velo.Issue{Path: "/d", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n3 > 1000 {
		dst = append(dst, velo.Issue{Path: "/d", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n4 := v.E
	if n4 < 1 {
		dst = append(dst, velo.Issue{Path: "/e", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n4 > 1000 {
		dst = append(dst, velo.Issue{Path: "/e", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n5 := v.F
	if n5 < 1 {
		dst = append(dst, velo.Issue{Path: "/f", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n5 > 1000 {
		dst = append(dst, velo.Issue{Path: "/f", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n6 := v.G
	if n6 < 1 {
		dst = append(dst, velo.Issue{Path: "/g", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n6 > 1000 {
		dst = append(dst, velo.Issue{Path: "/g", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n7 := v.H
	if n7 < 1 {
		dst = append(dst, velo.Issue{Path: "/h", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n7 > 1000 {
		dst = append(dst, velo.Issue{Path: "/h", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	return dst
}

func manualTextCheck(v *models.Text) bool {
	if v == nil {
		return false
	}
	n0 := velo.RuneLength(v.Name)
	if n0 < 3 || n0 > 32 {
		return false
	}
	n1 := velo.RuneLength(v.City)
	if n1 < 3 || n1 > 32 {
		return false
	}
	n2 := velo.RuneLength(v.Team)
	if n2 < 3 || n2 > 32 {
		return false
	}
	n3 := velo.RuneLength(v.Note)
	if n3 < 3 || n3 > 32 {
		return false
	}
	return true
}

func manualTextAppend(v *models.Text, dst []velo.Issue, limit int) []velo.Issue {
	if limit < 0 {
		return dst
	}
	if v == nil {
		return append(dst, velo.Issue{Rule: "required"})
	}
	start := len(dst)
	n0 := velo.RuneLength(v.Name)
	if n0 < 3 {
		dst = append(dst, velo.Issue{Path: "/name", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n0 < 0 || n0 > 32 {
		dst = append(dst, velo.Issue{Path: "/name", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n1 := velo.RuneLength(v.City)
	if n1 < 3 {
		dst = append(dst, velo.Issue{Path: "/city", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n1 < 0 || n1 > 32 {
		dst = append(dst, velo.Issue{Path: "/city", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n2 := velo.RuneLength(v.Team)
	if n2 < 3 {
		dst = append(dst, velo.Issue{Path: "/team", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n2 < 0 || n2 > 32 {
		dst = append(dst, velo.Issue{Path: "/team", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n3 := velo.RuneLength(v.Note)
	if n3 < 3 {
		dst = append(dst, velo.Issue{Path: "/note", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n3 < 0 || n3 > 32 {
		dst = append(dst, velo.Issue{Path: "/note", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	return dst
}

func manualNestedCheck(v *models.Nested) bool {
	if v == nil {
		return false
	}
	n0 := velo.RuneLength(v.Shipping.Name)
	if n0 < 3 || n0 > 32 {
		return false
	}
	n1 := v.Shipping.Count
	if n1 < 1 || n1 > 1000 {
		return false
	}
	n2 := velo.RuneLength(v.Billing.Name)
	if n2 < 3 || n2 > 32 {
		return false
	}
	n3 := v.Billing.Count
	if n3 < 1 || n3 > 1000 {
		return false
	}
	return true
}

func manualNestedAppend(v *models.Nested, dst []velo.Issue, limit int) []velo.Issue {
	if limit < 0 {
		return dst
	}
	if v == nil {
		return append(dst, velo.Issue{Rule: "required"})
	}
	start := len(dst)
	n0 := velo.RuneLength(v.Shipping.Name)
	if n0 < 3 {
		dst = append(dst, velo.Issue{Path: "/shipping/name", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n0 < 0 || n0 > 32 {
		dst = append(dst, velo.Issue{Path: "/shipping/name", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n1 := v.Shipping.Count
	if n1 < 1 {
		dst = append(dst, velo.Issue{Path: "/shipping/count", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n1 > 1000 {
		dst = append(dst, velo.Issue{Path: "/shipping/count", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n2 := velo.RuneLength(v.Billing.Name)
	if n2 < 3 {
		dst = append(dst, velo.Issue{Path: "/billing/name", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n2 < 0 || n2 > 32 {
		dst = append(dst, velo.Issue{Path: "/billing/name", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	n3 := v.Billing.Count
	if n3 < 1 {
		dst = append(dst, velo.Issue{Path: "/billing/count", Rule: "min"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	if n3 > 1000 {
		dst = append(dst, velo.Issue{Path: "/billing/count", Rule: "max"})
		if limit > 0 && len(dst)-start >= limit {
			return dst
		}
	}
	return dst
}
