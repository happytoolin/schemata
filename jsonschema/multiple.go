package jsonschema

import (
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// multipleOf reports whether n is an integer multiple of m. M is positive.
//
// Write n as N * 10^a and m as M * 10^b, where the integers N and M are the
// digits. N has no trailing zero digit, so N is not a multiple of 10. When
// a < b, n / m = N / (M * 10^(b-a)) is therefore not an integer. Otherwise n
// is a multiple of m when N * 10^(a-b) is a multiple of M.
func (n decimal) multipleOf(m decimal) bool {
	if n.digits == "" {
		return true
	}
	const limit = 1 << 62
	if n.large == nil && m.large == nil && n.exp > -limit && n.exp < limit && m.exp > -limit && m.exp < limit && len(m.digits) <= 18 {
		k := n.exp - int64(len(n.digits)) - m.exp + int64(len(m.digits))
		if k < 0 {
			return false
		}
		mod, _ := strconv.ParseUint(m.digits, 10, 64)
		var rem uint64
		for i := 0; i < len(n.digits); i++ {
			rem = (rem*10 + uint64(n.digits[i]-'0')) % mod
		}
		// rem * 10^k mod M, by binary exponentiation.
		for base := 10 % mod; k > 0 && rem != 0; k >>= 1 {
			if k&1 == 1 {
				rem = mulMod(rem, base, mod)
			}
			base = mulMod(base, base, mod)
		}
		return rem == 0
	}
	k := n.bigExponent()
	k.Sub(k, big.NewInt(int64(len(n.digits))))
	k.Sub(k, m.bigExponent())
	k.Add(k, big.NewInt(int64(len(m.digits))))
	if k.Sign() < 0 {
		return false
	}
	// The copy keeps n on the stack of the caller in the common path.
	digits, _ := new(big.Int).SetString(strings.Clone(n.digits), 10)
	mod, _ := new(big.Int).SetString(m.digits, 10)
	rem := new(big.Int).Exp(big.NewInt(10), k, mod)
	rem.Mul(rem, digits)
	return rem.Mod(rem, mod).Sign() == 0
}

func (n decimal) bigExponent() *big.Int {
	if n.large != nil {
		return new(big.Int).Set(n.large)
	}
	return big.NewInt(n.exp)
}

func mulMod(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	return bits.Rem64(hi, lo, m)
}
