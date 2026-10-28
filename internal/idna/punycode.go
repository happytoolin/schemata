package idna

import "unicode/utf8"

// Punycode parameters of RFC 3492 section 5.
const (
	punyBase        = 36
	punyTMin        = 1
	punyTMax        = 26
	punySkew        = 38
	punyDamp        = 700
	punyInitialBias = 72
	punyInitialN    = 128
	punyMaxDelta    = 1 << 30 // Larger values cannot come from a label.
)

// punycodeDecode appends the code points of the Punycode string s to dst[:0],
// as RFC 3492 section 6.2 describes. Letters in s can have either case; basic
// code points become lower-case. It returns false for an invalid string, a
// decoded surrogate, or when dst is too small.
func punycodeDecode[S ~string | ~[]byte](dst []rune, s S) ([]rune, bool) {
	out, rest, ok := punyDecodeBasic(dst[:0], s)
	if !ok {
		return nil, false
	}
	n, i, bias := punyInitialN, 0, punyInitialBias
	for pos := 0; pos < len(rest); {
		old, w := i, 1
		for k := punyBase; ; k += punyBase {
			if pos == len(rest) {
				return nil, false
			}
			digit := punyDigit(rest[pos])
			pos++
			if digit < 0 || digit*w > punyMaxDelta-i {
				return nil, false
			}
			i += digit * w
			t := min(max(k-bias, punyTMin), punyTMax)
			if digit < t {
				break
			}
			w *= punyBase - t
			if w > punyMaxDelta {
				return nil, false
			}
		}
		count := len(out) + 1
		bias = punyAdapt(i-old, count, old == 0)
		n += i / count
		i %= count
		// n is at least punyInitialN, and at most utf8.MaxRune plus
		// punyMaxDelta, so it fits a rune.
		if !utf8.ValidRune(rune(n)) || len(out) == cap(out) {
			return nil, false
		}
		out = append(out, 0)
		copy(out[i+1:], out[i:])
		out[i] = rune(n)
		i++
	}
	return out, true
}

// punyDecodeBasic appends the basic code points of the Punycode string s to
// dst in lower case, and returns the extended code points after them. The
// basic code points are before the last delimiter. A delimiter at the start
// is part of the extended code points.
func punyDecodeBasic[S ~string | ~[]byte](dst []rune, s S) (out []rune, rest S, ok bool) {
	b := len(s) - 1
	for b >= 0 && s[b] != '-' {
		b--
	}
	if b <= 0 {
		return dst, s, true
	}
	out = dst
	for i := range b {
		if s[i] >= utf8.RuneSelf || len(out) == cap(out) {
			return nil, s, false
		}
		out = append(out, rune(asciiLower(s[i])))
	}
	return out, s[b+1:], true
}

// punycodeEncode writes the Punycode form of src to dst, as RFC 3492 section
// 6.3 describes, with lower-case digits. It returns the length, or false when
// dst is too small.
func punycodeEncode(dst []byte, src []rune) (int, bool) {
	basic, ok := punyEncodeBasic(dst, src)
	if !ok {
		return 0, false
	}
	out := basic
	if basic > 0 {
		if out == len(dst) {
			return 0, false
		}
		dst[out] = '-'
		out++
	}
	n, delta, bias := punyInitialN, 0, punyInitialBias
	for h := basic; h < len(src); {
		m := punyNextCodePoint(src, n)
		if (m-n)*(h+1) > punyMaxDelta-delta {
			return 0, false
		}
		delta += (m - n) * (h + 1)
		n = m
		for _, r := range src {
			if int(r) < n {
				delta++
			}
			if int(r) != n {
				continue
			}
			if out = punyPutDelta(dst, out, delta, bias); out < 0 {
				return 0, false
			}
			bias = punyAdapt(delta, h+1, h == basic)
			delta = 0
			h++
		}
		delta++
		n++
	}
	return out, true
}

// punyPutDelta writes delta to dst[out:] as a generalized variable-length
// integer, and returns the new length of dst. It returns -1 when dst is too
// small.
func punyPutDelta(dst []byte, out, delta, bias int) int {
	for k := punyBase; out < len(dst); k += punyBase {
		t := min(max(k-bias, punyTMin), punyTMax)
		digit := delta
		if delta >= t {
			digit = t + (delta-t)%(punyBase-t)
		}
		dst[out] = punyDigitByte(digit)
		out++
		if delta < t {
			return out
		}
		delta = (delta - t) / (punyBase - t)
	}
	return -1
}

// punyEncodeBasic copies the basic code points of src to the start of dst
// and returns their number. It returns false when dst is too small.
func punyEncodeBasic(dst []byte, src []rune) (int, bool) {
	out := 0
	for _, r := range src {
		if r < utf8.RuneSelf {
			if out == len(dst) {
				return 0, false
			}
			dst[out] = byte(r)
			out++
		}
	}
	return out, true
}

// punyNextCodePoint returns the smallest code point in src that is at least
// n, or utf8.MaxRune+1 when there is none.
func punyNextCodePoint(src []rune, n int) int {
	m := int(utf8.MaxRune) + 1
	for _, r := range src {
		if int(r) >= n {
			m = min(m, int(r))
		}
	}
	return m
}

// punyAdapt is the bias adaptation function of RFC 3492 section 6.1.
func punyAdapt(delta, points int, first bool) int {
	if first {
		delta /= punyDamp
	} else {
		delta /= 2
	}
	delta += delta / points
	k := 0
	for delta > (punyBase-punyTMin)*punyTMax/2 {
		delta /= punyBase - punyTMin
		k += punyBase
	}
	return k + (punyBase-punyTMin+1)*delta/(delta+punySkew)
}

// punyDigit returns the value of a Punycode digit, or -1.
func punyDigit(c byte) int {
	switch c = asciiLower(c); {
	case 'a' <= c && c <= 'z':
		return int(c - 'a')
	case '0' <= c && c <= '9':
		return int(c-'0') + 26
	}
	return -1
}

// punyDigitByte returns the lower-case Punycode digit of the value d.
func punyDigitByte(d int) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}
