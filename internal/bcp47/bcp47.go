// Package bcp47 checks BCP 47 language tags as golang.org/x/text and
// go-playground/validator read them.
package bcp47

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/happytoolin/velo/internal/codetable"
)

// LanguageTag reports whether golang.org/x/text/language.Parse accepts s. See
// velo.BCP47LanguageTag.
func LanguageTag(s string) (ok bool) {
	if s == "" {
		return false
	}
	if len(s) <= 11 && legacy(s) {
		return true
	}
	// x/text reports an index panic in its parser as a syntax error.
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	var buf [64]byte
	p := newTagParser(buf[:0], s)
	switch n := len(p.token); {
	case n >= 4:
		return false
	case n <= 1:
		// Only a private use tag, such as "x-abc", starts with a singleton.
		p.lower(0, len(p.b))
		if n == 0 || p.token[0] != 'x' {
			return false
		}
		p.extensions()
		return !p.err
	}
	end := p.tag(true)
	if len(p.token) == 1 {
		// A singleton after the tag starts the extensions.
		p.extensions()
		return !p.err
	}
	if end < len(p.b) {
		return false
	}
	return !p.err
}

// StrictLanguageTag reports whether s passes go-playground's
// bcp47_strict_language_tag rule. See velo.BCP47StrictLanguageTag.
func StrictLanguageTag(s string) bool {
	for i := range len(s) {
		if s[i] < utf8.RuneSelf {
			continue
		}
		// Of the non-ASCII runes, strings.ToLower maps only U+0130 and
		// U+212A to ASCII letters.
		for _, r := range s {
			if r >= utf8.RuneSelf && r != '\u0130' && r != '\u212a' {
				return false
			}
		}
		return strictASCII(strings.ToLower(s))
	}
	return strictASCII(s)
}

// legacy reports whether x/text reads s as a grandfathered tag. Like
// x/text, it lowers ASCII letters, reads '_' as '-', and keeps the low byte
// of each other rune, so a multibyte rune can end such a tag.
func legacy(s string) bool {
	var b [11]byte
	for i, r := range s {
		if 'A' <= r && r <= 'Z' {
			r += 'a' - 'A'
		} else if r == '_' {
			r = '-'
		}
		b[i] = byte(r)
	}
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	for _, c := range b[n:] {
		if c != 0 {
			return false
		}
	}
	return legacyTag(string(b[:n]))
}

// strictASCII reports whether the ASCII tag s passes go-playground's strict
// rule. Letter case does not matter.
func strictASCII(s string) bool {
	if len(s) <= 11 && irregularFolded(s) {
		return true
	}
	t := subtagScanner{s: s}
	t.next()
	if len(t.tok) == 1 {
		return t.privateUseTag()
	}
	if !canonicalLanguage(t.tok) {
		return false
	}
	t.next()
	// Few tags have extended language subtags, so only those tags pay for
	// the call.
	if len(t.tok) == 3 && allLetters(t.tok) && !t.extlangs() {
		return false
	}
	if len(t.tok) == 4 && allLetters(t.tok) {
		if !knownScript(t.tok) {
			return false
		}
		t.next()
	}
	if len(t.tok) == 2 && allLetters(t.tok) {
		if _, ok := knownRegion(t.tok); !ok {
			return false
		}
		t.next()
	} else if len(t.tok) == 3 && allDigits(t.tok) {
		if !codetable.Contains(ianaRegions, t.tok) {
			return false
		}
		t.next()
	}
	if t.tok == "" {
		return !t.bad
	}
	return t.afterRegion()
}

// irregularFolded reports whether go-playground's strict pattern accepts s,
// which has at most 11 bytes, as a grandfathered tag in any letter case.
func irregularFolded(s string) bool {
	var b [11]byte
	for i := range len(s) {
		b[i] = lowerByte(s[i])
	}
	return irregularTag(string(b[:len(s)]))
}

// parseExtension reports whether golang.org/x/text/language.ParseExtension
// accepts s. It reads one extension and ignores unknown subtags, but it fails
// when its normalized extension ends before or after the end of s.
func parseExtension(s string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	var buf [64]byte
	p := newTagParser(buf[:0], s)
	if len(p.token) != 1 {
		return false
	}
	p.lower(0, len(p.b))
	return p.extension() == len(s)
}

// subtagScanner reads the subtags of a tag for the strict rule: '-' separates
// subtags, and a subtag has 1 to 8 ASCII letters and digits.
type subtagScanner struct {
	s string
	// pos is the start of the next subtag, or past the end of s.
	pos int
	// tok is the current subtag, from s[start:]. It is empty at the end of s
	// and after a malformed subtag, which also sets bad.
	tok   string
	start int
	bad   bool
}

func (t *subtagScanner) next() {
	t.tok = ""
	if t.bad || t.pos > len(t.s) {
		return
	}
	end := t.pos
	for end < len(t.s) && t.s[end] != '-' {
		end++
	}
	tok := t.s[t.pos:end]
	t.start, t.pos = t.pos, end+1
	if tok == "" || len(tok) > 8 || !allAlnum(tok) {
		t.bad = true
		return
	}
	t.tok = tok
}

// privateUseTag reads the private use tag x-[a-z0-9]{1,8} from its first
// subtag, the current one.
func (t *subtagScanner) privateUseTag() bool {
	if lowerByte(t.tok[0]) != 'x' {
		return false
	}
	t.next()
	if t.tok == "" {
		return false
	}
	t.next()
	return t.tok == "" && !t.bad
}

// extensions reads the extensions from the current singleton up to the
// private use singleton x or the end. x/text must accept them as one
// extension.
func (t *subtagScanner) extensions() bool {
	start, end := t.start, len(t.s)
	for len(t.tok) == 1 && lowerByte(t.tok[0]) != 'x' {
		t.next()
		if len(t.tok) < 2 {
			return false
		}
		for len(t.tok) >= 2 {
			t.next()
		}
	}
	if t.tok != "" {
		end = t.start - 1
	}
	return !t.bad && parseExtension(t.s[start:end])
}

// privateUse reads the private use singleton x and the one or more subtags
// after it.
func (t *subtagScanner) privateUse() bool {
	t.next()
	if t.tok == "" {
		return false
	}
	for t.tok != "" {
		t.next()
	}
	return true
}

// extlangs reads the extended language subtags from the current subtag. The
// tag must start with the prefix of each one, and it can have at most three.
func (t *subtagScanner) extlangs() bool {
	for n := 0; len(t.tok) == 3 && allLetters(t.tok); n++ {
		b := fold(t.tok)
		prefix, ok := extlangPrefix(string(b[:3]))
		if n == 3 || !ok || !strings.EqualFold(t.s[:len(prefix)], prefix) {
			return false
		}
		t.next()
	}
	return true
}

// afterRegion reads the variant, extension, and private use subtags from the
// current subtag to the end of the tag.
func (t *subtagScanner) afterRegion() bool {
	for n := len(t.tok); n >= 5 || n == 4 && !isLetter(t.tok[0]); n = len(t.tok) {
		if _, iana, ok := foldedVariant(t.tok); !ok || !iana {
			return false
		}
		t.next()
	}
	if len(t.tok) == 1 && lowerByte(t.tok[0]) != 'x' && !t.extensions() {
		return false
	}
	if len(t.tok) == 1 && !t.privateUse() {
		return false
	}
	return t.tok == "" && !t.bad
}

// tagParser follows the scanner and parser of
// golang.org/x/text/internal/language. It edits a copy of the tag in place,
// and like x/text, it can read a token after an edit moved the bytes under
// it. Where x/text writes a canonical code, Velo writes bytes of the same
// length without '-'; it skips the sorting of -u attributes and keywords.
// No later step reads those bytes.
type tagParser struct {
	b     []byte
	token []byte
	// start and end hold the position of the current token, and next the
	// position after it.
	start, end, next int
	err              bool
}

func newTagParser(buf []byte, s string) tagParser {
	p := tagParser{b: append(buf, s...)}
	for i, c := range p.b {
		if c == '_' {
			p.b[i] = '-'
		}
	}
	p.scan()
	return p
}

func (p *tagParser) lower(start, end int) {
	for i := start; i < end; i++ {
		p.b[i] = lowerByte(p.b[i])
	}
}

// resize makes room for size bytes from start to end and moves the current
// token position to after them.
func (p *tagParser) resize(start, end, size int) {
	p.start = start
	if newEnd := start + size; newEnd != end {
		diff := newEnd - end
		if n := len(p.b) + diff; n > cap(p.b) {
			b := make([]byte, n)
			copy(b, p.b[:start])
			copy(b[newEnd:], p.b[end:])
			p.b = b
		} else {
			copy(p.b[:n][newEnd:], p.b[end:])
			p.b = p.b[:n]
		}
		p.next = newEnd + (p.next - p.end)
		p.end = newEnd
	}
}

// replace writes repl over the current token.
func (p *tagParser) replace(repl string) {
	p.resize(p.start, p.end, len(repl))
	copy(p.b[p.start:], repl)
}

// gobble removes the current token. The caller scans next.
func (p *tagParser) gobble(err bool) {
	p.err = p.err || err
	if p.start == 0 {
		p.b = p.b[:copy(p.b, p.b[p.next:])]
		p.end = 0
	} else {
		p.b = p.b[:p.start-1+copy(p.b[p.start-1:], p.b[p.end:])]
		p.end = p.start - 1
	}
	p.next = p.start
}

// remove deletes b[start:end], which comes before the current token.
func (p *tagParser) remove(start, end int) {
	p.b = p.b[:start+copy(p.b[start:], p.b[end:])]
	diff := end - start
	p.next -= diff
	p.start -= diff
	p.end -= diff
}

// scan reads the next token and returns the end of the previous one. It
// removes a malformed token and records an error.
func (p *tagParser) scan() (end int) {
	end = p.end
	p.token = nil
	for p.start = p.next; p.next < len(p.b); {
		i := bytes.IndexByte(p.b[p.next:], '-')
		if i == -1 {
			p.end = len(p.b)
			p.next = len(p.b)
			i = p.end - p.start
		} else {
			p.end = p.next + i
			p.next = p.end + 1
		}
		if i < 1 || i > 8 || !allAlnum(string(p.b[p.start:p.end])) {
			p.gobble(true)
			continue
		}
		p.token = p.b[p.start:p.end]
		return end
	}
	if n := len(p.b); n > 0 && p.b[n-1] == '-' {
		p.err = true
		p.b = p.b[:n-1]
	}
	return end
}

// accept reads tokens of at least minLen bytes and returns the end of the
// last.
func (p *tagParser) accept(minLen int) (end int) {
	end = p.end
	p.scan()
	for ; len(p.token) >= minLen; p.scan() {
		end = p.end
	}
	return end
}

// tag reads the language in the current token, then extended languages, a
// script, a region, and variants, and returns the end of the last one. With
// extlangs, each extended language must be a known language and x/text
// removes it; in a -t extension x/text skips them.
func (p *tagParser) tag(extlangs bool) (end int) {
	lang := string(p.token)
	if !knownLanguage(lang) {
		p.err = true
		p.replace("und")
	} else if n := languageLength(lang); n < len(lang) {
		p.resize(p.start, p.end, n)
	}
	langStart := p.start
	end = p.scan()
	for len(p.token) == 3 && isLetter(p.token[0]) {
		if extlangs {
			ext := string(p.token)
			known := knownLanguage(ext)
			if known && !undetermined(ext) {
				// x/text writes the canonical code of the extended language
				// over the language. Later steps read only its length and
				// that it has no '-'.
				n := languageLength(ext)
				copy(p.b[langStart:], p.token[:n])
				p.b[langStart+n] = '-'
				p.start = langStart + n + 1
			}
			p.gobble(!known)
		}
		end = p.scan()
	}
	if len(p.token) == 4 && isLetter(p.token[0]) {
		if !knownScript(string(p.token)) {
			p.gobble(true)
		}
		end = p.scan()
	}
	if n := len(p.token); n >= 2 && n <= 3 {
		if size, ok := knownRegion(string(p.token)); !ok {
			p.gobble(true)
		} else if size < n {
			p.resize(p.start, p.end, size)
		}
		end = p.scan()
	}
	p.lower(p.start, len(p.b))
	return p.variants(end)
}

// variants reads known variants. When they are out of the x/text order,
// x/text sorts them and drops repeats.
func (p *tagParser) variants(end int) int {
	start := p.start
	var seen [2]uint64
	// size is the length of the sorted variants without repeats.
	last, count, sorted, size := -1, 0, true, -1
	for ; len(p.token) >= 4; p.scan() {
		order, _, ok := lookupVariant(string(p.token))
		if !ok {
			p.gobble(true)
			continue
		}
		count++
		if bit := uint64(1) << (order % 64); seen[order/64]&bit == 0 {
			seen[order/64] |= bit
			size += len(p.token) + 1
		}
		if sorted && int(order) > last {
			last = int(order)
		} else if sorted {
			sorted = false
			// x/text stops at the first variant out of its order if eight
			// variants come before it, and leaves that variant unread.
			if count > 8 {
				break
			}
		}
		end = p.end
	}
	if !sorted {
		end = p.sortVariants(start, end, size, seen)
	}
	return end
}

// sortVariants replaces the variants in b[start:end] with the size bytes of
// the variants in seen, in x/text order, and returns their end.
func (p *tagParser) sortVariants(start, end, size int, seen [2]uint64) int {
	p.resize(start, end, size)
	at := p.start
	for order, name := range variantNames[:] {
		if seen[order/64]&(1<<(order%64)) == 0 {
			continue
		}
		if at > p.start {
			p.b[at] = '-'
			at++
		}
		at += copy(p.b[at:], name)
	}
	return p.end
}

// extensions reads extensions from the singleton in the current token. x/text
// stops at a token that does not start an extension, without reading the
// rest of the tag.
func (p *tagParser) extensions() {
	start := p.start
	for len(p.token) == 1 {
		extStart := p.start
		singleton := p.token[0]
		end := p.extension()
		if n := len(p.b[extStart:end]); n < 3 || singleton != 'x' && n < 4 {
			p.err = true
			continue
		}
		if start == extStart && (singleton == 'x' || p.start == len(p.b)) || singleton == 'x' {
			return
		}
	}
}

// extension reads the extension of the singleton in the current token and
// returns its end.
func (p *tagParser) extension() int {
	start, end := p.start, p.end
	switch p.token[0] {
	case 'u':
		attrEnd := end
		for p.scan(); len(p.token) > 2; p.scan() {
			attrEnd = p.end
		}
		end = attrEnd
		var last []byte
		for len(p.token) == 2 {
			key := p.token
			end = p.end
			for p.scan(); end < p.end && len(p.token) > 2; p.scan() {
				end = p.end
			}
			if bytes.Compare(key, last) != 1 || p.err {
				return p.keywords(attrEnd + 1)
			}
			last = key
		}
	case 't':
		p.scan()
		if n := len(p.token); n >= 2 && n <= 3 && isLetter(p.token[1]) {
			end = p.tag(false)
			p.lower(start, end)
		}
		for len(p.token) == 2 && !isLetter(p.token[1]) {
			end = p.accept(3)
		}
	case 'x':
		end = p.accept(1)
	default:
		end = p.accept(2)
	}
	return end
}

// keywords reads the -u keywords from b[start:] again, as x/text does when
// they are out of order. x/text keeps the first keyword of each key, drops
// a repeat with the same types, and rejects one with other types.
func (p *tagParser) keywords(start int) int {
	p.next = start
	end := start
	var keys, repeated keySet
	removed := 0
	for p.scan(); len(p.token) == 2; {
		keyStart := p.start
		key := keyIndex(p.token)
		end = p.end
		for p.scan(); end < p.end && len(p.token) > 2; p.scan() {
			end = p.end
		}
		if !keys.add(key) {
			repeated.add(key)
			removed += end - keyStart + 1
		}
	}
	for key := range len(repeated) * 64 {
		if repeated.has(key) && !sameKeywords(p.b[start:end], key) {
			p.err = true
		}
	}
	if removed > 0 {
		p.remove(end-removed, end)
		end -= removed
	}
	return end
}

// sameKeywords reports whether every keyword of the key in the -u
// keywords b has the types of the first one.
func sameKeywords(b []byte, key int) bool {
	var first []byte
	for len(b) > 0 {
		// A keyword ends before the next token of 2 bytes.
		end := 2
		for end < len(b) {
			n := bytes.IndexByte(b[end+1:], '-')
			if n == -1 {
				n = len(b) - end - 1
			}
			if n <= 2 {
				break
			}
			end += n + 1
		}
		if keyword := b[:end]; keyIndex(keyword) == key {
			if first == nil {
				first = keyword
			} else if !bytes.Equal(first, keyword) {
				return false
			}
		}
		b = b[min(end+1, len(b)):]
	}
	return true
}

// keySet records the 2-byte keys of a -u extension.
type keySet [(36*36 + 63) / 64]uint64

// add records key and reports whether it is new.
func (keys *keySet) add(key int) bool {
	if keys.has(key) {
		return false
	}
	keys[key/64] |= 1 << (key % 64)
	return true
}

func (keys *keySet) has(key int) bool { return keys[key/64]&(1<<(key%64)) != 0 }

// keyIndex numbers the lower-case alphanumeric key at the start of k.
func keyIndex(k []byte) int {
	digit := func(c byte) int {
		if c <= '9' {
			return int(c - '0')
		}
		return int(c-'a') + 10
	}
	return digit(k[0])*36 + digit(k[1])
}

// knownLanguage reports whether x/text accepts the language subtag s.
func knownLanguage(s string) bool {
	n, ok := parseNumber(s)
	switch len(s) {
	case 2:
		return ok && tableBit(languages2, n)
	case 3:
		return ok && tableBit(languages3, n)
	}
	return false
}

// undetermined reports whether s is "und", which x/text reads as no
// language.
func undetermined(s string) bool { return strings.EqualFold(s, "und") }

// canonicalLanguage reports whether x/text accepts the language subtag s and
// writes it the same way.
func canonicalLanguage(s string) bool {
	return knownLanguage(s) && languageLength(s) == len(s)
}

// languageLength returns the length of the canonical code of a language
// that x/text accepts.
func languageLength(s string) int {
	if len(s) == 3 {
		b := fold(s)
		if codetable.Contains(shortLanguages3, string(b[:3])) {
			return 2
		}
	}
	return len(s)
}

func knownScript(s string) bool {
	b := fold(s)
	return codetable.Contains(scripts, string(b[:4]))
}

// knownRegion reports whether x/text accepts the region subtag s of 2 or 3
// bytes, and returns the length of the code that x/text writes for it.
func knownRegion(s string) (int, bool) {
	if len(s) == 2 {
		n, ok := parseNumber(s)
		return 2, ok && tableBit(regions2, n)
	}
	b := fold(s)
	switch code := string(b[:3]); {
	case !codetable.Contains(regions3, code):
		return 0, false
	case codetable.Contains(shortRegions3, code):
		return 2, true
	}
	return 3, true
}

func foldedVariant(s string) (order byte, iana, ok bool) {
	b := fold(s)
	return lookupVariant(string(b[:len(s)]))
}

// parseNumber returns the base-26 number of the letters of s, and false if s
// has another byte.
func parseNumber(s string) (int, bool) {
	n := 0
	for i := range len(s) {
		c := lowerByte(s[i])
		if c < 'a' || c > 'z' {
			return 0, false
		}
		n = n*26 + int(c-'a')
	}
	return n, true
}

func tableBit(table string, n int) bool { return table[n/8]&(1<<(n%8)) != 0 }

// fold lowers the subtag s of at most 8 bytes.
func fold(s string) [8]byte {
	var b [8]byte
	for i := range len(s) {
		b[i] = lowerByte(s[i])
	}
	return b
}

func lowerByte(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// isLetter reports whether the byte c of a subtag is a letter. Like
// x/text, it treats every byte above '9' as a letter.
func isLetter(c byte) bool { return c > '9' }

func allLetters(s string) bool {
	_, ok := parseNumber(s)
	return ok
}

func allDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func allAlnum(s string) bool {
	for i := range len(s) {
		if c := lowerByte(s[i]); (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}
