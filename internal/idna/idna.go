// Package idna checks the hostname and idn-hostname formats of JSON Schema.
// The checks follow IDNA2008: RFC 5890 to RFC 5893. The tables in tables.go
// give the Unicode properties and the UTS 46 mapping.
package idna

import (
	"slices"
	"strings"
)

const (
	idnaLabelLength  = 63  // Octets of a label in its ASCII form (RFC 1035).
	idnaDomainLength = 253 // Octets of a name in its ASCII form, with no final dot.
	// idnaULabelRunes is the most code points of a U-label: its A-label has
	// "xn--" and at least one octet for each code point.
	idnaULabelRunes = idnaLabelLength - 4
)

// idnaDomain holds the state of a domain name check that spans labels.
type idnaDomain struct {
	length  int  // Octets of the ASCII form so far, with the dots.
	labels  int  // Labels so far.
	rtl     bool // A label has a character of Bidi class R, AL, or AN.
	bidiBad bool // A label fails the Bidi rule.
}

// add records a valid label. length is the length of its ASCII form, bidi
// tells whether it passes the Bidi rule, and rtl whether it is an RTL label.
func (d *idnaDomain) add(length int, bidi, rtl bool) {
	if d.labels > 0 {
		d.length++
	}
	d.length += length
	d.labels++
	d.rtl = d.rtl || rtl
	d.bidiBad = d.bidiBad || !bidi
}

// valid reports whether the labels make a valid name. RFC 5893 section 2
// applies the Bidi rule to each label of a name that has an RTL label.
func (d *idnaDomain) valid() bool {
	return d.length <= idnaDomainLength && !(d.rtl && d.bidiBad)
}

// Hostname checks an RFC 1123 host name with no final dot. A label
// that starts with "xn--", in either letter case, must be an IDNA2008
// A-label.
func Hostname(s string) bool {
	var d idnaDomain
	for label := range strings.SplitSeq(s, ".") {
		if label == "" || len(label) > idnaLabelLength || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if c := asciiLower(label[i]); !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
				return false
			}
		}
		if len(label) >= 4 && label[2] == '-' && label[3] == '-' && asciiLower(label[0]) == 'x' && asciiLower(label[1]) == 'n' {
			if !idnaALabel(&d, label) {
				return false
			}
			continue
		}
		d.add(len(label), idnaLetter(label[0]), false)
	}
	return d.valid()
}

// idnaLabelBuffer is the most code points of a label before NFC. Each code
// point of a valid label comes from at most idnaMaxDecomposition code points.
const idnaLabelBuffer = idnaMaxDecomposition * idnaLabelLength

// IDNHostname checks an internationalized host name with no final
// dot. It applies the nontransitional UTS 46 mapping and NFC, which RFC 5891
// section 5.2 allows for lookup, and then the IDNA2008 checks to each label.
func IDNHostname(s string) bool {
	var d idnaDomain
	var buf [idnaLabelBuffer]rune
	label := buf[:0]
	for _, r := range s {
		var ok bool
		if label, ok = idnaMap(label, r); !ok {
			return false
		}
		if n := len(label); n > 0 && label[n-1] == '.' {
			if !d.mappedLabel(label[:n-1]) {
				return false
			}
			label = buf[:0]
		}
	}
	return d.mappedLabel(label) && d.valid()
}

// mappedLabel checks a label after the UTS 46 mapping and adds it to d.
func (d *idnaDomain) mappedLabel(mapped []rune) bool {
	var scratch, nfc [idnaLabelBuffer]rune
	var classes [idnaLabelBuffer]uint8
	u, ok := idnaNFC(nfc[:0], scratch[:0], classes[:], mapped)
	if !ok || len(u) == 0 {
		return false
	}
	if slices.ContainsFunc(u, func(r rune) bool { return r >= 0x80 }) {
		return d.uLabel(u, 0, false)
	}
	if len(u) > idnaLabelLength {
		return false
	}
	var ascii [idnaLabelLength]byte
	for i, r := range u {
		ascii[i] = byte(r)
	}
	label := ascii[:len(u)]
	if label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for _, c := range label {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
			return false
		}
	}
	if len(label) >= 4 && label[2] == '-' && label[3] == '-' {
		// An A-label, or an R-LDH label, which IDNA2008 does not allow.
		return label[0] == 'x' && label[1] == 'n' && idnaALabel(d, label)
	}
	d.add(len(label), idnaLetter(label[0]), false)
	return true
}

// idnaMap appends the nontransitional UTS 46 mapping of r to dst. It returns
// false when dst is full.
func idnaMap(dst []rune, r rune) ([]rune, bool) {
	i := idnaRange(idnaMappings, 6, r) * 6
	v := idnaCodePoint(idnaMappings, i+3)
	switch v >> 21 {
	case idnaMapIgnore:
		return dst, true
	case idnaMapDelta2:
		if (r-idnaCodePoint(idnaMappings, i))%2 != 0 {
			break
		}
		fallthrough
	case idnaMapDelta:
		r += v << 11 >> 11 // The low 21 bits, sign-extended.
	case idnaMapSequence:
		start := v >> 6 & (1<<15 - 1)
		for _, c := range idnaMappingTargets[start : start+v&(1<<6-1)] {
			if len(dst) == cap(dst) {
				return dst, false
			}
			dst = append(dst, c)
		}
		return dst, true
	}
	if len(dst) == cap(dst) {
		return dst, false
	}
	return append(dst, r), true
}

// idnaALabel checks the A-label label, which starts with "xn--" in either
// letter case, and adds it to d. Its Punycode part must decode to a U-label
// with a non-ASCII character and encode back to the same text, as RFC 5891
// section 5.3 requires.
func idnaALabel[S ~string | ~[]byte](d *idnaDomain, label S) bool {
	var decoded [idnaULabelRunes]rune
	u, ok := punycodeDecode(decoded[:], label[4:])
	if !ok || !slices.ContainsFunc(u, func(r rune) bool { return r >= 0x80 }) {
		return false
	}
	var encoded [idnaULabelRunes]byte
	n, ok := punycodeEncode(encoded[:], u)
	if !ok || n != len(label)-4 {
		return false
	}
	for i := range n {
		if encoded[i] != asciiLower(label[4+i]) {
			return false
		}
	}
	return d.uLabel(u, len(label), true)
}

// uLabel checks the U-label u as RFC 5891 section 5.4 describes and adds it
// to d. length is the length of its A-label, or 0 to compute it. When nfc is
// true, u must be in NFC.
func (d *idnaDomain) uLabel(u []rune, length int, nfc bool) bool {
	n := len(u)
	if n == 0 || n > idnaULabelRunes || u[0] == '-' || u[n-1] == '-' || n >= 4 && u[2] == '-' && u[3] == '-' {
		return false
	}
	var props [idnaULabelRunes]uint16
	for i, r := range u {
		if props[i] = idnaProps(r); props[i]&idnaClassMask == idnaInvalid {
			return false
		}
	}
	p := props[:n]
	// A label must not start with a combining mark (RFC 5891 section 5.4).
	if p[0]&idnaMark != 0 || !idnaContextRules(u, p) || nfc && !idnaIsNFC(u) {
		return false
	}
	if length == 0 {
		var encoded [idnaULabelRunes]byte
		m, ok := punycodeEncode(encoded[:], u)
		if !ok {
			return false
		}
		length = 4 + m
	}
	bidi, rtl := idnaBidi(p)
	d.add(length, bidi, rtl)
	return true
}

// idnaContextRules applies the rules of RFC 5892 Appendix A to each CONTEXTJ
// and CONTEXTO code point of u. props holds the properties of u.
func idnaContextRules(u []rune, props []uint16) bool {
	for i, r := range u {
		switch props[i] & idnaClassMask {
		case idnaContextJ:
			// ZERO WIDTH NON-JOINER and ZERO WIDTH JOINER after a virama.
			if i > 0 && props[i-1]&idnaVirama != 0 {
				continue
			}
			if r != 0x200C || !idnaJoinerContext(props, i) {
				return false
			}
		case idnaContextO:
			if !idnaOtherContext(u, props, i) {
				return false
			}
		}
	}
	return true
}

// idnaJoinerContext reports whether the ZERO WIDTH NON-JOINER at i matches
// (Joining_Type:{L,D})(Joining_Type:T)*U+200C(Joining_Type:T)*(Joining_Type:{R,D}).
func idnaJoinerContext(props []uint16, i int) bool {
	j := i - 1
	for j >= 0 && idnaJoining(props[j]) == idnaJoinT {
		j--
	}
	if j < 0 || idnaJoining(props[j]) != idnaJoinL && idnaJoining(props[j]) != idnaJoinD {
		return false
	}
	k := i + 1
	for k < len(props) && idnaJoining(props[k]) == idnaJoinT {
		k++
	}
	return k < len(props) && (idnaJoining(props[k]) == idnaJoinR || idnaJoining(props[k]) == idnaJoinD)
}

// idnaOtherContext applies the rule of the CONTEXTO code point at i. A
// CONTEXTO code point without a rule is not valid.
func idnaOtherContext(u []rune, props []uint16, i int) bool {
	switch r := u[i]; {
	case r == 0x00B7: // MIDDLE DOT, between two 'l'.
		return i > 0 && i+1 < len(u) && u[i-1] == 'l' && u[i+1] == 'l'
	case r == 0x0375: // GREEK LOWER NUMERAL SIGN, before Greek.
		return i+1 < len(u) && idnaScript(props[i+1]) == idnaScriptGreek
	case r == 0x05F3 || r == 0x05F4: // HEBREW PUNCTUATION GERESH or GERSHAYIM, after Hebrew.
		return i > 0 && idnaScript(props[i-1]) == idnaScriptHebrew
	case r == 0x30FB: // KATAKANA MIDDLE DOT, with Hiragana, Katakana, or Han.
		return slices.ContainsFunc(props, func(p uint16) bool {
			s := idnaScript(p)
			return s == idnaScriptHiragana || s == idnaScriptKatakana || s == idnaScriptHan
		})
	case 0x0660 <= r && r <= 0x0669: // ARABIC-INDIC DIGIT, with no extended digit.
		return !slices.ContainsFunc(u, func(c rune) bool { return 0x06F0 <= c && c <= 0x06F9 })
	case 0x06F0 <= r && r <= 0x06F9: // EXTENDED ARABIC-INDIC DIGIT, with no other digit.
		return !slices.ContainsFunc(u, func(c rune) bool { return 0x0660 <= c && c <= 0x0669 })
	}
	return false
}

// idnaBidi applies the Bidi rule of RFC 5893 section 2 to a label with the
// properties props. rtl reports whether the label is an RTL label: one with a
// character of Bidi class R, AL, or AN.
func idnaBidi(props []uint16) (ok, rtl bool) {
	var en, an bool
	for _, p := range props {
		switch idnaBidiClass(p) {
		case idnaBidiR, idnaBidiAL:
			rtl = true
		case idnaBidiAN:
			rtl, an = true, true
		case idnaBidiEN:
			en = true
		}
	}
	last := len(props) - 1
	for last > 0 && idnaBidiClass(props[last]) == idnaBidiNSM {
		last--
	}
	end := idnaBidiClass(props[last])
	switch idnaBidiClass(props[0]) {
	case idnaBidiR, idnaBidiAL: // Rules 2 to 4.
		for _, p := range props {
			switch idnaBidiClass(p) {
			case idnaBidiR, idnaBidiAL, idnaBidiAN, idnaBidiEN, idnaBidiES, idnaBidiCS, idnaBidiET, idnaBidiON, idnaBidiBN, idnaBidiNSM:
			default:
				return false, rtl
			}
		}
		return !(en && an) && (end == idnaBidiR || end == idnaBidiAL || end == idnaBidiEN || end == idnaBidiAN), rtl
	case idnaBidiL: // Rules 5 and 6.
		for _, p := range props {
			switch idnaBidiClass(p) {
			case idnaBidiL, idnaBidiEN, idnaBidiES, idnaBidiCS, idnaBidiET, idnaBidiON, idnaBidiBN, idnaBidiNSM:
			default:
				return false, rtl
			}
		}
		return end == idnaBidiL || end == idnaBidiEN, rtl
	}
	return false, rtl // Rule 1.
}

// idnaIsNFC reports whether the U-label u, with only valid code points, is
// in NFC.
func idnaIsNFC(u []rune) bool {
	var decomposed, composed [idnaMaxDecomposition * idnaULabelRunes]rune
	var classes [len(decomposed)]uint8
	nfc, ok := idnaNFC(composed[:0], decomposed[:0], classes[:], u)
	return ok && slices.Equal(nfc, u)
}

// idnaNFC appends the NFC form of src to dst, as UAX #15 describes. scratch
// holds the canonical decomposition, and classes its combining classes. src
// must have only code points that the UTS 46 mapping keeps. It returns false
// when a buffer is too small.
func idnaNFC(dst, scratch []rune, classes []uint8, src []rune) ([]rune, bool) {
	d := scratch[:0]
	for _, r := range src {
		var ok bool
		if d, ok = idnaDecompose(d, r); !ok {
			return nil, false
		}
	}
	if len(d) > len(classes) || len(d) > cap(dst)-len(dst) {
		return nil, false
	}
	// Canonical ordering: sort each run of non-starters by class, stably.
	for i, r := range d {
		classes[i] = idnaCombiningClass(r)
		for j := i; j > 0 && classes[j] != 0 && classes[j-1] > classes[j]; j-- {
			d[j-1], d[j] = d[j], d[j-1]
			classes[j-1], classes[j] = classes[j], classes[j-1]
		}
	}
	// Canonical composition: a code point that no code point between it and
	// the last starter blocks composes with that starter.
	out := dst
	starter, last := -1, uint8(0)
	for i, r := range d {
		c := classes[i]
		if starter >= 0 && (len(out)-1 == starter || last != 0 && last < c) {
			if composite, ok := idnaComposite(out[starter], r); ok {
				out[starter] = composite
				continue
			}
		}
		if c == 0 {
			starter = len(out)
		}
		last = c
		out = append(out, r)
	}
	return out, true
}

// Hangul syllable composition of UAX #15 section 3.12.
const (
	hangulS      = 0xAC00
	hangulL      = 0x1100
	hangulV      = 0x1161
	hangulT      = 0x11A7
	hangulLCount = 19
	hangulVCount = 21
	hangulTCount = 28
	hangulN      = hangulVCount * hangulTCount
	hangulSCount = hangulLCount * hangulN
)

// idnaDecompose appends the full canonical decomposition of r to dst. It
// returns false when dst is full.
func idnaDecompose(dst []rune, r rune) ([]rune, bool) {
	if s := r - hangulS; 0 <= s && s < hangulSCount {
		if t := s % hangulTCount; t != 0 {
			if cap(dst)-len(dst) < 3 {
				return dst, false
			}
			return append(dst, hangulL+s/hangulN, hangulV+s%hangulN/hangulTCount, hangulT+t), true
		}
		if cap(dst)-len(dst) < 2 {
			return dst, false
		}
		return append(dst, hangulL+s/hangulN, hangulV+s%hangulN/hangulTCount), true
	}
	i := idnaRange(idnaCompositions, 9, r) * 9
	if idnaCodePoint(idnaCompositions, i) == r {
		dst, ok := idnaDecompose(dst, idnaCodePoint(idnaCompositions, i+3))
		if !ok {
			return dst, false
		}
		return idnaDecompose(dst, idnaCodePoint(idnaCompositions, i+6))
	}
	if len(dst) == cap(dst) {
		return dst, false
	}
	return append(dst, r), true
}

// idnaComposite returns the primary composite of a and b.
func idnaComposite(a, b rune) (rune, bool) {
	if l := a - hangulL; 0 <= l && l < hangulLCount {
		if v := b - hangulV; 0 <= v && v < hangulVCount {
			return hangulS + (l*hangulVCount+v)*hangulTCount, true
		}
		return 0, false
	}
	if s := a - hangulS; 0 <= s && s < hangulSCount && s%hangulTCount == 0 {
		if t := b - hangulT; 0 < t && t < hangulTCount {
			return a + t, true
		}
		return 0, false
	}
	lo, hi := 0, len(idnaCompositionOrder)/2
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		i := idnaCompositionIndex(mid)
		if x, y := idnaCodePoint(idnaCompositions, i+3), idnaCodePoint(idnaCompositions, i+6); x < a || x == a && y < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(idnaCompositionOrder)/2 {
		return 0, false
	}
	i := idnaCompositionIndex(lo)
	if idnaCodePoint(idnaCompositions, i+3) != a || idnaCodePoint(idnaCompositions, i+6) != b {
		return 0, false
	}
	return idnaCodePoint(idnaCompositions, i), true
}

// idnaCompositionIndex returns the offset in idnaCompositions of entry k of
// idnaCompositionOrder.
func idnaCompositionIndex(k int) int {
	return (int(idnaCompositionOrder[2*k])<<8 | int(idnaCompositionOrder[2*k+1])) * 9
}

// idnaProps returns the idnaProperties value of r.
func idnaProps(r rune) uint16 {
	i := idnaRange(idnaProperties, 5, r) * 5
	return uint16(idnaProperties[i+3])<<8 | uint16(idnaProperties[i+4])
}

func idnaBidiClass(p uint16) uint16 { return p >> idnaBidiShift & idnaBidiMask }
func idnaJoining(p uint16) uint16   { return p >> idnaJoinShift & idnaJoinMask }
func idnaScript(p uint16) uint16    { return p >> idnaScriptShift & idnaScriptMask }

// idnaCombiningClass returns the canonical combining class of r, a code point
// that the UTS 46 mapping keeps.
func idnaCombiningClass(r rune) uint8 {
	return idnaCombiningClasses[idnaRange(idnaCombiningClasses, 4, r)*4+3]
}

// idnaRange returns the index of the last entry of table whose code point is
// at most r, or 0. Each entry has size bytes and starts with a 3-byte
// big-endian code point, in increasing order.
func idnaRange(table string, size int, r rune) int {
	lo, hi := 0, len(table)/size
	for hi-lo > 1 {
		mid := int(uint(lo+hi) >> 1)
		if idnaCodePoint(table, mid*size) <= r {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

func idnaCodePoint(table string, i int) rune {
	return rune(table[i])<<16 | rune(table[i+1])<<8 | rune(table[i+2])
}

// idnaLetter reports whether c is an ASCII letter.
func idnaLetter(c byte) bool {
	c = asciiLower(c)
	return 'a' <= c && c <= 'z'
}

// asciiLower returns the lower-case form of an ASCII letter, or c.
func asciiLower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}
