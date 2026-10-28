// Package fastjson holds the JSON scanner that velogen copies into a package
// with a fast DecodeJSON method. Generated code does not import this package.
// It exists so that the compiler, vet, and the tests check the scanner.
//
// The scanner accepts only a simple, exact JSON form. The generated method
// calls encoding/json/v2 for every other input, including escaped strings and
// names.
package fastjson

import "unicode/utf8"

// velogen copies the code after this line.

type veloJSONScanner struct {
	src string
	pos int
}

func (p *veloJSONScanner) space() {
	// A local index keeps the loop in registers.
	s, i := p.src, p.pos
	for i < len(s) && s[i] <= ' ' && veloJSONSpaces>>s[i]&1 != 0 {
		i++
	}
	p.pos = i
}

// veloJSONSpaces has bit c set for each JSON white space byte c.
const veloJSONSpaces uint64 = 1<<' ' | 1<<'\t' | 1<<'\n' | 1<<'\r'

func (p *veloJSONScanner) take(c byte) bool {
	p.space()
	if p.pos >= len(p.src) || p.src[p.pos] != c {
		return false
	}
	p.pos++
	return true
}

func (p *veloJSONScanner) end() bool {
	p.space()
	return p.pos == len(p.src)
}

func (p *veloJSONScanner) string() (string, bool) {
	s, i := p.src, p.pos
	if i >= len(s) || s[i] != '"' {
		return "", false
	}
	start := i + 1
	ascii := true
	for i = start; i < len(s); i++ {
		switch veloJSONStringBytes[s[i]] {
		case 0:
		case veloJSONQuote:
			p.pos = i + 1
			value := s[start:i]
			return value, ascii || utf8.ValidString(value)
		case veloJSONNonASCII:
			ascii = false
		default:
			return "", false
		}
	}
	return "", false
}

const (
	veloJSONQuote = 1 + iota
	veloJSONNonASCII
	veloJSONStop
)

// veloJSONStringBytes classifies each byte inside a string.
var veloJSONStringBytes = func() (t [256]byte) {
	for c := range 0x20 {
		t[c] = veloJSONStop
	}
	t['\\'] = veloJSONStop
	t['"'] = veloJSONQuote
	for c := 0x80; c < 0x100; c++ {
		t[c] = veloJSONNonASCII
	}
	return t
}()

func (p *veloJSONScanner) name() (string, bool) {
	p.space()
	name, ok := p.string()
	return name, ok && p.take(':')
}

// open reads the start of an object or array, which ends with end. more
// reports whether a member or element follows.
func (p *veloJSONScanner) open(start, end byte) (more, ok bool) {
	if !p.take(start) {
		return false, false
	}
	return !p.take(end), true
}

// next reads the comma after a member or element, or the end of its object
// or array. more reports whether another member or element follows.
func (p *veloJSONScanner) next(end byte) (more, ok bool) {
	p.space()
	if p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ',':
			p.pos++
			return true, true
		case end:
			p.pos++
			return false, true
		}
	}
	return false, false
}

func (p *veloJSONScanner) null() bool {
	p.space()
	if len(p.src)-p.pos < 4 || p.src[p.pos:p.pos+4] != "null" {
		return false
	}
	p.pos += 4
	return true
}

func (p *veloJSONScanner) boolean() (value, ok bool) {
	if len(p.src)-p.pos >= 4 && p.src[p.pos:p.pos+4] == "true" {
		p.pos += 4
		return true, true
	}
	if len(p.src)-p.pos >= 5 && p.src[p.pos:p.pos+5] == "false" {
		p.pos += 5
		return false, true
	}
	return false, false
}

func (p *veloJSONScanner) number() (string, bool) { //nolint:gocognit,gocyclo // Every DecodeJSON call runs this scan, so the number grammar stays in one function without calls.
	s, i := p.src, p.pos
	start := i
	if i < len(s) && s[i] == '-' {
		i++
	}
	if i >= len(s) {
		return "", false
	}
	if s[i] == '0' {
		i++
		if i < len(s) && '0' <= s[i] && s[i] <= '9' {
			return "", false
		}
	} else {
		if s[i] < '1' || s[i] > '9' {
			return "", false
		}
		for i < len(s) && '0' <= s[i] && s[i] <= '9' {
			i++
		}
	}
	if i < len(s) && s[i] == '.' {
		i++
		digits := i
		for i < len(s) && '0' <= s[i] && s[i] <= '9' {
			i++
		}
		if i == digits {
			return "", false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		digits := i
		for i < len(s) && '0' <= s[i] && s[i] <= '9' {
			i++
		}
		if i == digits {
			return "", false
		}
	}
	p.pos = i
	return s[start:i], true
}

// key reads a member name of n bytes and the colon after it. The caller
// compares the name with a constant, which the compiler does inline.
func (p *veloJSONScanner) key(n int) (string, bool) {
	p.space()
	s, i := p.src, p.pos
	if len(s)-i < n+2 || s[i] != '"' || s[i+n+1] != '"' {
		return "", false
	}
	p.pos = i + n + 2
	return s[i+1 : i+n+1], p.take(':')
}

// integer reads a JSON number with at most 19 integer digits and no fraction
// or exponent. It returns false for every other number, so that
// encoding/json/v2 decides the result.
func (p *veloJSONScanner) integer() (n uint64, negative, ok bool) {
	s, i := p.src, p.pos
	if i < len(s) && s[i] == '-' {
		negative = true
		i++
	}
	start := i
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		n = n*10 + uint64(s[i]-'0')
		i++
	}
	if digits := i - start; digits == 0 || digits > 19 || digits > 1 && s[start] == '0' {
		return 0, false, false
	}
	if i < len(s) && (s[i] == '.' || s[i] == 'e' || s[i] == 'E') {
		return 0, false, false
	}
	p.pos = i
	return n, negative, true
}

// int64 reads an integer in the range of int64.
func (p *veloJSONScanner) int64() (int64, bool) {
	n, negative, ok := p.integer()
	if negative {
		return int64(-n), ok && n <= 1<<63
	}
	return int64(n), ok && n < 1<<63
}

// veloJSONNew sets *p to a new zero value.
func veloJSONNew[T any](p **T) {
	*p = new(T)
}

// veloJSONBox returns *p. It first sets *p to a new zero value if *p is nil.
func veloJSONBox[T any](p **T) *T {
	if *p == nil {
		*p = new(T)
	}
	return *p
}

// veloJSONEmpty sets *s to an empty slice. encoding/json/v2 decodes [] to an
// empty slice, not to nil.
func veloJSONEmpty[T any](s *[]T) {
	*s = []T{}
}

// veloJSONAppend appends a zero element to *s and returns its address.
func veloJSONAppend[T any](s *[]T) *T {
	var zero T
	*s = append(*s, zero)
	return &(*s)[len(*s)-1]
}
