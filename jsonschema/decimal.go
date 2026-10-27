package jsonschema

import (
	"cmp"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// decimal stores sign * 0.digits * 10^exp. Digits have no leading or trailing
// zeroes. A large exponent uses space proportional to its text, not its value.
// Inputs have already passed the JSON parser. No binary floating point is used.
type decimal struct {
	digits string
	neg    bool
	exp    int64
	large  *big.Int
}

// wholeInteger reports whether the JSON number s has no fraction or exponent
// part. Draft 4 defines an integer this way.
func wholeInteger(s string) bool { return !strings.ContainsAny(s, ".eE") }

func parseDecimal(s string) decimal {
	var n decimal
	n.neg = s[0] == '-'
	if n.neg {
		s = s[1:]
	}
	mantissa, exponent, hasExp := strings.Cut(s, "e")
	if !hasExp {
		mantissa, exponent, hasExp = strings.Cut(s, "E")
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits := whole + fraction
	trimmed := strings.TrimLeft(digits, "0")
	if trimmed == "" {
		return decimal{}
	}
	n.digits = strings.TrimRight(trimmed, "0")
	shift := int64(len(whole) - (len(digits) - len(trimmed)))
	if !hasExp {
		n.exp = shift
		return n
	}
	exp, err := strconv.ParseInt(exponent, 10, 64)
	if err == nil && !(shift > 0 && exp > math.MaxInt64-shift || shift < 0 && exp < math.MinInt64-shift) {
		n.exp = exp + shift
		return n
	}
	n.large = new(big.Int)
	n.large.SetString(exponent, 10)
	n.large.Add(n.large, big.NewInt(shift))
	return n
}

func (n decimal) compareExponent(m decimal) int {
	if n.large == nil && m.large == nil {
		return cmp.Compare(n.exp, m.exp)
	}
	a, b := n.large, m.large
	if a == nil {
		a = big.NewInt(n.exp)
	}
	if b == nil {
		b = big.NewInt(m.exp)
	}
	return a.Cmp(b)
}

func (n decimal) integer() bool {
	return n.digits == "" || n.compareExponent(decimal{exp: int64(len(n.digits))}) >= 0
}

func (n decimal) compare(m decimal) int {
	if n.neg != m.neg {
		if n.neg {
			return -1
		}
		return 1
	}
	var c int
	if n.digits == "" || m.digits == "" {
		c = cmp.Compare(len(n.digits), len(m.digits))
	} else {
		c = n.compareExponent(m)
		if c == 0 {
			// Missing suffix digits are zero. Trailing zeroes were removed.
			c = strings.Compare(n.digits, m.digits)
		}
	}
	if n.neg {
		return -c
	}
	return c
}
