// Package idna checks the hostname and idn-hostname formats of JSON Schema.
// The checks follow IDNA2008: RFC 5890 to RFC 5893. The tables in tables.go
// give the Unicode properties and the UTS 46 mapping.
package idna

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	labelLength  = 63  // Octets of a label in its ASCII form (RFC 1035).
	domainLength = 253 // Octets of a name in its ASCII form, with no final dot.
	// uLabelRunes is the most code points of a U-label: its A-label has
	// "xn--" and at least one octet for each code point.
	uLabelRunes = labelLength - 4
)

// domain holds the state of a domain name check that spans labels.
type domain struct {
	length  int  // Octets of the ASCII form so far, with the dots.
	labels  int  // Labels so far.
	rtl     bool // A label has a character of Bidi class R, AL, or AN.
	bidiBad bool // A label fails the Bidi rule.
}

// add records a valid label. length is the length of its ASCII form, bidi
// tells whether it passes the Bidi rule, and rtl whether it is an RTL label.
func (d *domain) add(length int, bidi, rtl bool) {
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
func (d *domain) valid() bool {
	return d.length <= domainLength && !(d.rtl && d.bidiBad)
}

// Hostname checks an RFC 1123 host name with no final dot. A label
// that starts with "xn--", in either letter case, must be an IDNA2008
// A-label.
func Hostname(s string) bool {
	var d domain
	for label := range strings.SplitSeq(s, ".") {
		if label == "" || len(label) > labelLength || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if c := asciiLower(label[i]); !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
				return false
			}
		}
		if len(label) >= 4 && label[2] == '-' && label[3] == '-' && asciiLower(label[0]) == 'x' && asciiLower(label[1]) == 'n' {
			if !aLabel(&d, label) {
				return false
			}
			continue
		}
		d.add(len(label), letter(label[0]), false)
	}
	return d.valid()
}

// labelBuffer is the most code points of a label before NFC. Each code
// point of a valid label comes from at most maxDecomposition code points.
const labelBuffer = maxDecomposition * labelLength

// IDNHostname checks an internationalized host name with no final
// dot. It applies the nontransitional UTS 46 mapping and NFC, which RFC 5891
// section 5.2 allows for lookup, and then the IDNA2008 checks to each label.
func IDNHostname(s string) bool {
	var d domain
	var buf [labelBuffer]rune
	label := buf[:0]
	for _, r := range s {
		var ok bool
		if label, ok = mapRune(label, r); !ok {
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
func (d *domain) mappedLabel(mapped []rune) bool {
	u := mapped
	if !quickNFC(mapped) {
		var scratch, nfc [labelBuffer]rune
		var classes [labelBuffer]uint8
		var ok bool
		if u, ok = toNFC(nfc[:0], scratch[:0], classes[:], mapped); !ok {
			return false
		}
	}
	if len(u) == 0 {
		return false
	}
	if slices.ContainsFunc(u, func(r rune) bool { return r >= 0x80 }) {
		return d.uLabel(u, 0, false)
	}
	if len(u) > labelLength {
		return false
	}
	var ascii [labelLength]byte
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
		return label[0] == 'x' && label[1] == 'n' && aLabel(d, label)
	}
	d.add(len(label), letter(label[0]), false)
	return true
}

// mapRune appends the nontransitional UTS 46 mapping of r to dst. It returns
// false when dst is full.
func mapRune(dst []rune, r rune) ([]rune, bool) {
	if r >= utf8.RuneSelf {
		return mapTable(dst, r)
	}
	// The mapping keeps each ASCII code point and lowers the letters, so
	// ASCII needs no table search. TestIDNAMapASCII checks this.
	if len(dst) == cap(dst) {
		return dst, false
	}
	return append(dst, rune(asciiLower(byte(r)))), true
}

// mapTable is mapRune with a search of the mappings table.
func mapTable(dst []rune, r rune) ([]rune, bool) {
	i := rangeIndex(mappings, mappingsBlocks, 6, r) * 6
	v := codePoint(mappings, i+3)
	switch v >> 21 {
	case mapIgnore:
		return dst, true
	case mapDelta2:
		if (r-codePoint(mappings, i))%2 != 0 {
			break
		}
		fallthrough
	case mapDelta:
		r += v << 11 >> 11 // The low 21 bits, sign-extended.
	case mapSequence:
		start := v >> 6 & (1<<15 - 1)
		for _, c := range mappingTargets[start : start+v&(1<<6-1)] {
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

// aLabel checks the A-label label, which starts with "xn--" in either
// letter case, and adds it to d. Its Punycode part must decode to a U-label
// with a non-ASCII character and encode back to the same text, as RFC 5891
// section 5.3 requires.
func aLabel[S ~string | ~[]byte](d *domain, label S) bool {
	var decoded [uLabelRunes]rune
	u, ok := punycodeDecode(decoded[:], label[4:])
	if !ok || !slices.ContainsFunc(u, func(r rune) bool { return r >= 0x80 }) {
		return false
	}
	var encoded [uLabelRunes]byte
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
func (d *domain) uLabel(u []rune, length int, nfc bool) bool {
	n := len(u)
	if n == 0 || n > uLabelRunes || u[0] == '-' || u[n-1] == '-' || n >= 4 && u[2] == '-' && u[3] == '-' {
		return false
	}
	var props [uLabelRunes]uint16
	starters := true // Each code point has nfcStarter, so u is in NFC.
	for i, r := range u {
		if props[i] = propertiesOf(r); props[i]&classMask == invalid {
			return false
		}
		starters = starters && props[i]&nfcStarter != 0
	}
	p := props[:n]
	// A label must not start with a combining mark (RFC 5891 section 5.4).
	if p[0]&mark != 0 || !contextRules(u, p) || nfc && !starters && !isNFC(u) {
		return false
	}
	if length == 0 {
		var encoded [uLabelRunes]byte
		m, ok := punycodeEncode(encoded[:], u)
		if !ok {
			return false
		}
		length = 4 + m
	}
	bidi, rtl := bidiRule(p)
	d.add(length, bidi, rtl)
	return true
}

// contextRules applies the rules of RFC 5892 Appendix A to each CONTEXTJ
// and CONTEXTO code point of u. props holds the properties of u.
func contextRules(u []rune, props []uint16) bool {
	for i, r := range u {
		switch props[i] & classMask {
		case contextJ:
			// ZERO WIDTH NON-JOINER and ZERO WIDTH JOINER after a virama.
			if i > 0 && props[i-1]&virama != 0 {
				continue
			}
			if r != 0x200C || !joinerContext(props, i) {
				return false
			}
		case contextO:
			if !otherContext(u, props, i) {
				return false
			}
		}
	}
	return true
}

// joinerContext reports whether the ZERO WIDTH NON-JOINER at i matches
// (Joining_Type:{L,D})(Joining_Type:T)*U+200C(Joining_Type:T)*(Joining_Type:{R,D}).
func joinerContext(props []uint16, i int) bool {
	j := i - 1
	for j >= 0 && joining(props[j]) == joinT {
		j--
	}
	if j < 0 || joining(props[j]) != joinL && joining(props[j]) != joinD {
		return false
	}
	k := i + 1
	for k < len(props) && joining(props[k]) == joinT {
		k++
	}
	return k < len(props) && (joining(props[k]) == joinR || joining(props[k]) == joinD)
}

// otherContext applies the rule of the CONTEXTO code point at i. A
// CONTEXTO code point without a rule is not valid.
func otherContext(u []rune, props []uint16, i int) bool {
	switch r := u[i]; {
	case r == 0x00B7: // MIDDLE DOT, between two 'l'.
		return i > 0 && i+1 < len(u) && u[i-1] == 'l' && u[i+1] == 'l'
	case r == 0x0375: // GREEK LOWER NUMERAL SIGN, before Greek.
		return i+1 < len(u) && script(props[i+1]) == scriptGreek
	case r == 0x05F3 || r == 0x05F4: // HEBREW PUNCTUATION GERESH or GERSHAYIM, after Hebrew.
		return i > 0 && script(props[i-1]) == scriptHebrew
	case r == 0x30FB: // KATAKANA MIDDLE DOT, with Hiragana, Katakana, or Han.
		return slices.ContainsFunc(props, func(p uint16) bool {
			s := script(p)
			return s == scriptHiragana || s == scriptKatakana || s == scriptHan
		})
	case 0x0660 <= r && r <= 0x0669: // ARABIC-INDIC DIGIT, with no extended digit.
		return !slices.ContainsFunc(u, func(c rune) bool { return 0x06F0 <= c && c <= 0x06F9 })
	case 0x06F0 <= r && r <= 0x06F9: // EXTENDED ARABIC-INDIC DIGIT, with no other digit.
		return !slices.ContainsFunc(u, func(c rune) bool { return 0x0660 <= c && c <= 0x0669 })
	}
	return false
}

// bidiRule applies the Bidi rule of RFC 5893 section 2 to a label with the
// properties props. rtl reports whether the label is an RTL label: one with a
// character of Bidi class R, AL, or AN.
func bidiRule(props []uint16) (ok, rtl bool) {
	var en, an bool
	for _, p := range props {
		switch bidiClass(p) {
		case bidiR, bidiAL:
			rtl = true
		case bidiAN:
			rtl, an = true, true
		case bidiEN:
			en = true
		}
	}
	last := len(props) - 1
	for last > 0 && bidiClass(props[last]) == bidiNSM {
		last--
	}
	end := bidiClass(props[last])
	switch bidiClass(props[0]) {
	case bidiR, bidiAL: // Rules 2 to 4.
		for _, p := range props {
			switch bidiClass(p) {
			case bidiR, bidiAL, bidiAN, bidiEN, bidiES, bidiCS, bidiET, bidiON, bidiBN, bidiNSM:
			default:
				return false, rtl
			}
		}
		return !(en && an) && (end == bidiR || end == bidiAL || end == bidiEN || end == bidiAN), rtl
	case bidiL: // Rules 5 and 6.
		for _, p := range props {
			switch bidiClass(p) {
			case bidiL, bidiEN, bidiES, bidiCS, bidiET, bidiON, bidiBN, bidiNSM:
			default:
				return false, rtl
			}
		}
		return end == bidiL || end == bidiEN, rtl
	}
	return false, rtl // Rule 1.
}

// isNFC reports whether the U-label u, with only valid code points, is
// in NFC.
func isNFC(u []rune) bool {
	var decomposed, composed [maxDecomposition * uLabelRunes]rune
	var classes [len(decomposed)]uint8
	nfc, ok := toNFC(composed[:0], decomposed[:0], classes[:], u)
	return ok && slices.Equal(nfc, u)
}

// combiningStart is U+0300, the first combining mark. Each code point below
// it that the UTS 46 mapping keeps is a starter that NFC keeps, and no two of
// them compose. TestIDNANFCBelowCombining checks this.
const combiningStart = 0x300

// quickNFC reports whether u is in NFC by the quick check of UAX #15 section
// 9: a sequence of code points with NFC_Quick_Check Yes and combining class 0
// is in NFC. Each code point of u must be below combiningStart or have
// nfcStarter. quickNFC can return false for a sequence in NFC.
func quickNFC(u []rune) bool {
	for _, r := range u {
		if r >= combiningStart && propertiesOf(r)&nfcStarter == 0 {
			return false
		}
	}
	return true
}

// toNFC appends the NFC form of src to dst, as UAX #15 describes. scratch
// holds the canonical decomposition, and classes its combining classes. src
// must have only code points that the UTS 46 mapping keeps. It returns false
// when a buffer is too small.
func toNFC(dst, scratch []rune, classes []uint8, src []rune) ([]rune, bool) {
	d := scratch[:0]
	for _, r := range src {
		var ok bool
		if d, ok = decompose(d, r); !ok {
			return nil, false
		}
	}
	if len(d) > len(classes) || len(d) > cap(dst)-len(dst) {
		return nil, false
	}
	// Canonical ordering: sort each run of non-starters by class, stably.
	for i, r := range d {
		classes[i] = combiningClass(r)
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
			if composite, ok := composite(out[starter], r); ok {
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

// decompose appends the full canonical decomposition of r to dst. It
// returns false when dst is full.
func decompose(dst []rune, r rune) ([]rune, bool) {
	if s := r - hangulS; 0 <= s && s < hangulSCount {
		return decomposeHangul(dst, s)
	}
	i := rangeIndex(compositions, compositionsBlocks, 9, r) * 9
	if codePoint(compositions, i) == r {
		dst, ok := decompose(dst, codePoint(compositions, i+3))
		if !ok {
			return dst, false
		}
		return decompose(dst, codePoint(compositions, i+6))
	}
	if len(dst) == cap(dst) {
		return dst, false
	}
	return append(dst, r), true
}

// decomposeHangul appends the jamo of the Hangul syllable with the index s
// to dst. It returns false when dst is full.
func decomposeHangul(dst []rune, s rune) ([]rune, bool) {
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

// composite returns the primary composite of a and b.
func composite(a, b rune) (rune, bool) {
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
	lo, hi := 0, len(compositionOrder)/2
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		i := compositionIndex(mid)
		if x, y := codePoint(compositions, i+3), codePoint(compositions, i+6); x < a || x == a && y < b {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(compositionOrder)/2 {
		return 0, false
	}
	i := compositionIndex(lo)
	if codePoint(compositions, i+3) != a || codePoint(compositions, i+6) != b {
		return 0, false
	}
	return codePoint(compositions, i), true
}

// compositionIndex returns the offset in compositions of entry k of
// compositionOrder.
func compositionIndex(k int) int {
	return (int(compositionOrder[2*k])<<8 | int(compositionOrder[2*k+1])) * 9
}

// propertiesOf returns the properties value of r.
func propertiesOf(r rune) uint16 {
	i := rangeIndex(properties, propertiesBlocks, 5, r) * 5
	return uint16(properties[i+3])<<8 | uint16(properties[i+4])
}

func bidiClass(p uint16) uint16 { return p >> bidiShift & bidiMask }
func joining(p uint16) uint16   { return p >> joinShift & joinMask }
func script(p uint16) uint16    { return p >> scriptShift & scriptMask }

// combiningClass returns the canonical combining class of r, a code point
// that the UTS 46 mapping keeps.
func combiningClass(r rune) uint8 {
	return combiningClasses[rangeIndex(combiningClasses, combiningClassesBlocks, 4, r)*4+3]
}

// rangeIndex returns the index of the last entry of table whose code point is
// at most r, or 0. Each entry has size bytes and starts with a 3-byte
// big-endian code point, in increasing order. blocks is the block index of
// table, so the search covers only the entries of the block of r.
func rangeIndex(table, blocks string, size int, r rune) int {
	lo, hi := blockEntry(blocks, blockCount), len(table)/size
	if b := int(uint(r) >> blockShift); b < blockCount {
		lo, hi = blockEntry(blocks, b), blockEntry(blocks, b+1)+1
	}
	for hi-lo > 1 {
		mid := int(uint(lo+hi) >> 1)
		if codePoint(table, mid*size) <= r {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// blockEntry returns entry b of the block index blocks.
func blockEntry(blocks string, b int) int {
	return int(blocks[2*b])<<8 | int(blocks[2*b+1])
}

func codePoint(table string, i int) rune {
	return rune(table[i])<<16 | rune(table[i+1])<<8 | rune(table[i+2])
}

// letter reports whether c is an ASCII letter.
func letter(c byte) bool {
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
