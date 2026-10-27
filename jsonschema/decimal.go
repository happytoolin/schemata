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
	i := digitsEnd(s, 0)
	whole, fraction := s[:i], ""
	if i < len(s) && s[i] == '.' {
		j := digitsEnd(s, i+1)
		fraction, i = s[i+1:j], j
	}
	exponent, hasExp := "", i < len(s)
	if hasExp {
		exponent = s[i+1:]
	}
	// Join the digits only when both parts have significant digits.
	var trimmed string
	var shift int64
	if w := strings.TrimLeft(whole, "0"); w != "" {
		trimmed, shift = w, int64(len(w))
		if strings.TrimRight(fraction, "0") != "" {
			trimmed += fraction
		}
	} else {
		trimmed = strings.TrimLeft(fraction, "0")
		shift = -int64(len(fraction) - len(trimmed))
	}
	if trimmed == "" {
		return decimal{}
	}
	n.digits = strings.TrimRight(trimmed, "0")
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
	// The copy keeps s on the stack of the caller in the common path.
	n.large.SetString(strings.Clone(exponent), 10)
	n.large.Add(n.large, big.NewInt(shift))
	return n
}

// count returns the nonnegative integer n, or math.MaxInt64 when n is larger.
func (n decimal) count() int64 {
	if n.digits == "" {
		return 0
	}
	// 19 digits fit in a uint64.
	if n.large != nil || n.exp > 19 {
		return math.MaxInt64
	}
	var v uint64
	for i := range n.exp {
		v *= 10
		if i < int64(len(n.digits)) {
			v += uint64(n.digits[i] - '0')
		}
	}
	return int64(min(v, math.MaxInt64))
}

// digitsEnd returns the index of the first byte at or after i in s that is
// not a decimal digit.
func digitsEnd(s string, i int) int {
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	return i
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
			// strings.Compare would move the digits to the heap.
			c = cmp.Compare(n.digits, m.digits)
		}
	}
	if n.neg {
		return -c
	}
	return c
}
