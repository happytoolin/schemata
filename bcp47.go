package velo

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// BCP47LanguageTag reports whether golang.org/x/text/language.Parse accepts s,
// as go-playground's bcp47_language_tag does. Letter case does not matter and
// '_' separates subtags like '-'. Each subtag that x/text reads must be
// known, so "en-US" passes and "en-XY" fails. x/text also accepts its
// grandfathered tags, such as "i-klingon", "root", and "en-US-POSIX".
//
// It follows the x/text parser step by step, with its quirks: x/text stops
// reading at a subtag that does not fit a -t extension, so "en-t-en-us-ab-!"
// passes.
func BCP47LanguageTag(s string) (ok bool) {
	if s == "" {
		return false
	}
	if len(s) <= 11 && bcp47Legacy(s) {
		return true
	}
	// x/text reports an index panic in its parser as a syntax error.
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	var buf [64]byte
	p := newBCP47Parser(buf[:0], s)
	if n := len(p.token); n <= 1 {
		p.lower(0, len(p.b))
		if n == 0 || p.token[0] != 'x' {
			return false
		}
		p.extensions()
	} else if n >= 4 {
		return false
	} else if end := p.tag(true); len(p.token) == 1 {
		p.extensions()
	} else if end < len(p.b) {
		return false
	}
	return !p.err
}

// BCP47StrictLanguageTag reports whether s passes go-playground's
// bcp47_strict_language_tag rule. The tag must match the RFC 5646 syntax
// after go-playground lowers it with strings.ToLower, and:
//   - the language is a canonical x/text code, so "deu" fails and "de"
//     passes;
//   - each extended language is in the IANA registry and the tag starts
//     with its prefix language;
//   - the script, a two-letter region, and the variants are known to x/text;
//   - a three-digit region and each variant are in the IANA registry;
//   - golang.org/x/text/language.ParseExtension accepts the extensions, so
//     a tag usually has at most one extension.
//
// Irregular and regular grandfathered tags such as "i-klingon" pass, and so
// does a private use tag of one subtag such as "x-a".
func BCP47StrictLanguageTag(s string) bool {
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
		return bcp47Strict(strings.ToLower(s))
	}
	return bcp47Strict(s)
}

// bcp47Legacy reports whether x/text reads s as a grandfathered tag. Like
// x/text, it lowers ASCII letters, reads '_' as '-', and keeps the low byte
// of each other rune, so a multibyte rune can end such a tag.
func bcp47Legacy(s string) bool {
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
	return bcp47LegacyTag(string(b[:n]))
}

// bcp47Strict reports whether the ASCII tag s passes go-playground's strict
// rule. Letter case does not matter.
func bcp47Strict(s string) bool {
	if len(s) <= 11 {
		var b [11]byte
		for i := range len(s) {
			b[i] = bcp47Lower(s[i])
		}
		if bcp47IrregularTag(string(b[:len(s)])) {
			return true
		}
	}
	t := bcp47Subtags{s: s}
	t.next()
	if len(t.tok) == 1 {
		// The private use tag x-[a-z0-9]{1,8}.
		if bcp47Lower(t.tok[0]) != 'x' {
			return false
		}
		t.next()
		if t.tok == "" {
			return false
		}
		t.next()
		return t.tok == "" && !t.bad
	}
	if !bcp47Canonical(t.tok) {
		return false
	}
	t.next()
	for n := 0; len(t.tok) == 3 && bcp47Letters(t.tok); n++ {
		b := bcp47Fold(t.tok)
		prefix, ok := bcp47ExtlangPrefix(string(b[:3]))
		if n == 3 || !ok || !strings.EqualFold(s[:len(prefix)], prefix) {
			return false
		}
		t.next()
	}
	if len(t.tok) == 4 && bcp47Letters(t.tok) {
		if !bcp47Script(t.tok) {
			return false
		}
		t.next()
	}
	if len(t.tok) == 2 && bcp47Letters(t.tok) {
		if _, ok := bcp47Region(t.tok); !ok {
			return false
		}
		t.next()
	} else if len(t.tok) == 3 && bcp47Digits(t.tok) {
		if !tableCode(bcp47IANARegions, t.tok) {
			return false
		}
		t.next()
	}
	for n := len(t.tok); n >= 5 || n == 4 && !bcp47Letter(t.tok[0]); n = len(t.tok) {
		if _, iana, ok := bcp47FoldedVariant(t.tok); !ok || !iana {
			return false
		}
		t.next()
	}
	if len(t.tok) == 1 && bcp47Lower(t.tok[0]) != 'x' {
		start, end := t.start, len(s)
		for len(t.tok) == 1 && bcp47Lower(t.tok[0]) != 'x' {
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
		if t.bad || !bcp47ParseExtension(s[start:end]) {
			return false
		}
	}
	if len(t.tok) == 1 {
		t.next()
		if t.tok == "" {
			return false
		}
		for t.tok != "" {
			t.next()
		}
	}
	return t.tok == "" && !t.bad
}

// bcp47ParseExtension reports whether golang.org/x/text/language.ParseExtension
// accepts s. It reads one extension and ignores unknown subtags, but it fails
// when its normalized extension ends before or after the end of s.
func bcp47ParseExtension(s string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	var buf [64]byte
	p := newBCP47Parser(buf[:0], s)
	if len(p.token) != 1 {
		return false
	}
	p.lower(0, len(p.b))
	return p.extension() == len(s)
}

// bcp47Subtags reads the subtags of a tag for the strict rule: '-' separates
// subtags, and a subtag has 1 to 8 ASCII letters and digits.
type bcp47Subtags struct {
	s string
	// pos is the start of the next subtag, or past the end of s.
	pos int
	// tok is the current subtag, from s[start:]. It is empty at the end of s
	// and after a malformed subtag, which also sets bad.
	tok   string
	start int
	bad   bool
}

func (t *bcp47Subtags) next() {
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
	if len(tok) == 0 || len(tok) > 8 || !bcp47Alnum(tok) {
		t.bad = true
		return
	}
	t.tok = tok
}

// bcp47Parser follows the scanner and parser of
// golang.org/x/text/internal/language. It edits a copy of the tag in place,
// and like x/text, it can read a token after an edit moved the bytes under
// it. Where x/text writes a canonical code, Velo writes bytes of the same
// length without '-'; it skips the sorting of -u attributes and keywords.
// No later step reads those bytes.
type bcp47Parser struct {
	b     []byte
	token []byte
	// start and end hold the position of the current token, and next the
	// position after it.
	start, end, next int
	err              bool
}

func newBCP47Parser(buf []byte, s string) bcp47Parser {
	p := bcp47Parser{b: append(buf, s...)}
	for i, c := range p.b {
		if c == '_' {
			p.b[i] = '-'
		}
	}
	p.scan()
	return p
}

func (p *bcp47Parser) lower(start, end int) {
	for i := start; i < end; i++ {
		p.b[i] = bcp47Lower(p.b[i])
	}
}

// resize makes room for size bytes from start to end and moves the current
// token position to after them.
func (p *bcp47Parser) resize(start, end, size int) {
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
func (p *bcp47Parser) replace(repl string) {
	p.resize(p.start, p.end, len(repl))
	copy(p.b[p.start:], repl)
}

// gobble removes the current token. The caller scans next.
func (p *bcp47Parser) gobble(err bool) {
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
func (p *bcp47Parser) remove(start, end int) {
	p.b = p.b[:start+copy(p.b[start:], p.b[end:])]
	diff := end - start
	p.next -= diff
	p.start -= diff
	p.end -= diff
}

// scan reads the next token and returns the end of the previous one. It
// removes a malformed token and records an error.
func (p *bcp47Parser) scan() (end int) {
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
		if i < 1 || i > 8 || !bcp47Alnum(string(p.b[p.start:p.end])) {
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

// accept reads tokens of at least min bytes and returns the end of the last.
func (p *bcp47Parser) accept(min int) (end int) {
	end = p.end
	p.scan()
	for ; len(p.token) >= min; p.scan() {
		end = p.end
	}
	return end
}

// tag reads the language in the current token, then extended languages, a
// script, a region, and variants, and returns the end of the last one. With
// extlangs, each extended language must be a known language and x/text
// removes it; in a -t extension x/text skips them.
func (p *bcp47Parser) tag(extlangs bool) (end int) {
	lang := string(p.token)
	if !bcp47Language(lang) {
		p.err = true
		p.replace("und")
	} else if n := bcp47LanguageLength(lang); n < len(lang) {
		p.resize(p.start, p.end, n)
	}
	langStart := p.start
	end = p.scan()
	for len(p.token) == 3 && bcp47Letter(p.token[0]) {
		if extlangs {
			ext := string(p.token)
			known := bcp47Language(ext)
			if known && !bcp47Undetermined(ext) {
				// x/text writes the canonical code of the extended language
				// over the language. Later steps read only its length and
				// that it has no '-'.
				n := bcp47LanguageLength(ext)
				copy(p.b[langStart:], p.token[:n])
				p.b[langStart+n] = '-'
				p.start = langStart + n + 1
			}
			p.gobble(!known)
		}
		end = p.scan()
	}
	if len(p.token) == 4 && bcp47Letter(p.token[0]) {
		if !bcp47Script(string(p.token)) {
			p.gobble(true)
		}
		end = p.scan()
	}
	if n := len(p.token); n >= 2 && n <= 3 {
		if size, ok := bcp47Region(string(p.token)); !ok {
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
func (p *bcp47Parser) variants(end int) int {
	start := p.start
	var seen [2]uint64
	// size is the length of the sorted variants without repeats.
	last, count, sorted, size := -1, 0, true, -1
	for ; len(p.token) >= 4; p.scan() {
		order, _, ok := bcp47Variant(string(p.token))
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
		p.resize(start, end, size)
		at := p.start
		for order, name := range bcp47VariantNames {
			if seen[order/64]&(1<<(order%64)) != 0 {
				if at > p.start {
					p.b[at] = '-'
					at++
				}
				at += copy(p.b[at:], name)
			}
		}
		end = p.end
	}
	return end
}

// extensions reads extensions from the singleton in the current token. x/text
// stops at a token that does not start an extension, without reading the
// rest of the tag.
func (p *bcp47Parser) extensions() {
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
func (p *bcp47Parser) extension() int {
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
		if n := len(p.token); n >= 2 && n <= 3 && bcp47Letter(p.token[1]) {
			end = p.tag(false)
			p.lower(start, end)
		}
		for len(p.token) == 2 && !bcp47Letter(p.token[1]) {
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
func (p *bcp47Parser) keywords(start int) int {
	p.next = start
	end := start
	var keys, repeated bcp47Keys
	removed := 0
	for p.scan(); len(p.token) == 2; {
		keyStart := p.start
		key := bcp47KeyIndex(p.token)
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
		if repeated.has(key) && !bcp47SameKeywords(p.b[start:end], key) {
			p.err = true
		}
	}
	if removed > 0 {
		p.remove(end-removed, end)
		end -= removed
	}
	return end
}

// bcp47SameKeywords reports whether every keyword of the key in the -u
// keywords b has the types of the first one.
func bcp47SameKeywords(b []byte, key int) bool {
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
		if keyword := b[:end]; bcp47KeyIndex(keyword) == key {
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

// bcp47Keys records the 2-byte keys of a -u extension.
type bcp47Keys [(36*36 + 63) / 64]uint64

// add records key and reports whether it is new.
func (keys *bcp47Keys) add(key int) bool {
	if keys.has(key) {
		return false
	}
	keys[key/64] |= 1 << (key % 64)
	return true
}

func (keys *bcp47Keys) has(key int) bool { return keys[key/64]&(1<<(key%64)) != 0 }

// bcp47KeyIndex numbers the lower-case alphanumeric key at the start of k.
func bcp47KeyIndex(k []byte) int {
	digit := func(c byte) int {
		if c <= '9' {
			return int(c - '0')
		}
		return int(c-'a') + 10
	}
	return digit(k[0])*36 + digit(k[1])
}

// bcp47Language reports whether x/text accepts the language subtag s.
func bcp47Language(s string) bool {
	n, ok := bcp47Number(s)
	switch len(s) {
	case 2:
		return ok && bcp47Bit(bcp47Languages2, n)
	case 3:
		return ok && bcp47Bit(bcp47Languages3, n)
	}
	return false
}

// bcp47Undetermined reports whether s is "und", which x/text reads as no
// language.
func bcp47Undetermined(s string) bool { return strings.EqualFold(s, "und") }

// bcp47Canonical reports whether x/text accepts the language subtag s and
// writes it the same way.
func bcp47Canonical(s string) bool {
	return bcp47Language(s) && bcp47LanguageLength(s) == len(s)
}

// bcp47LanguageLength returns the length of the canonical code of a language
// that x/text accepts.
func bcp47LanguageLength(s string) int {
	if len(s) == 3 {
		b := bcp47Fold(s)
		if tableCode(bcp47ShortLanguages3, string(b[:3])) {
			return 2
		}
	}
	return len(s)
}

func bcp47Script(s string) bool {
	b := bcp47Fold(s)
	return tableCode(bcp47Scripts, string(b[:4]))
}

// bcp47Region reports whether x/text accepts the region subtag s of 2 or 3
// bytes, and returns the length of the code that x/text writes for it.
func bcp47Region(s string) (int, bool) {
	if len(s) == 2 {
		n, ok := bcp47Number(s)
		return 2, ok && bcp47Bit(bcp47Regions2, n)
	}
	b := bcp47Fold(s)
	switch code := string(b[:3]); {
	case !tableCode(bcp47Regions3, code):
		return 0, false
	case tableCode(bcp47ShortRegions3, code):
		return 2, true
	}
	return 3, true
}

func bcp47FoldedVariant(s string) (order byte, iana, ok bool) {
	b := bcp47Fold(s)
	return bcp47Variant(string(b[:len(s)]))
}

// bcp47Number returns the base-26 number of the letters of s, and false if s
// has another byte.
func bcp47Number(s string) (int, bool) {
	n := 0
	for i := range len(s) {
		c := bcp47Lower(s[i])
		if c < 'a' || c > 'z' {
			return 0, false
		}
		n = n*26 + int(c-'a')
	}
	return n, true
}

func bcp47Bit(table string, n int) bool { return table[n/8]&(1<<(n%8)) != 0 }

// bcp47Fold lowers the subtag s of at most 8 bytes.
func bcp47Fold(s string) [8]byte {
	var b [8]byte
	for i := range len(s) {
		b[i] = bcp47Lower(s[i])
	}
	return b
}

func bcp47Lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// bcp47Letter reports whether the byte c of a subtag is a letter. Like
// x/text, it treats every byte above '9' as a letter.
func bcp47Letter(c byte) bool { return c > '9' }

func bcp47Letters(s string) bool {
	_, ok := bcp47Number(s)
	return ok
}

func bcp47Digits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func bcp47Alnum(s string) bool {
	for i := range len(s) {
		if c := bcp47Lower(s[i]); (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}
