// Package fastjson holds the JSON scanner that velogen copies into a package
// with a fast DecodeJSON method. Generated code does not import this package.
// It exists so that the compiler, vet, and the tests check the scanner.
//
// The scanner accepts only a simple, exact JSON form. The generated method
// calls encoding/json/v2 for every other input, including escaped strings and
// names.
package fastjson

import (
	"strings"
	"unicode/utf8"
)

// velogen copies the code after this line.

type veloJSONScanner struct {
	src string
	pos int
}

func (p *veloJSONScanner) space() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\n', '\r', '\t':
			p.pos++
		default:
			return
		}
	}
}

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
	if p.pos >= len(p.src) || p.src[p.pos] != '"' {
		return "", false
	}
	p.pos++
	start := p.pos
	end := strings.IndexByte(p.src[start:], '"')
	if end < 0 {
		return "", false
	}
	end += start
	ASCII := true
	for i := start; i < end; i++ {
		c := p.src[i]
		if c == '\\' || c < 0x20 {
			return "", false
		}
		if c >= 0x80 {
			ASCII = false
		}
	}
	p.pos = end + 1
	value := p.src[start:end]
	return value, ASCII || utf8.ValidString(value)
}

func (p *veloJSONScanner) name() (string, bool) {
	p.space()
	name, ok := p.string()
	return name, ok && p.take(':')
}

func (p *veloJSONScanner) field(name string) bool {
	p.space()
	if len(p.src)-p.pos < len(name)+2 || p.src[p.pos] != '"' {
		return false
	}
	start := p.pos + 1
	if p.src[start:start+len(name)] != name || p.src[start+len(name)] != '"' {
		return false
	}
	p.pos = start + len(name) + 1
	return p.take(':')
}

func (p *veloJSONScanner) separator() byte {
	p.space()
	if p.pos >= len(p.src) {
		return 0
	}
	c := p.src[p.pos]
	if c != ',' && c != '}' {
		return 0
	}
	p.pos++
	return c
}

func (p *veloJSONScanner) null() bool {
	p.space()
	if len(p.src)-p.pos < 4 || p.src[p.pos:p.pos+4] != "null" {
		return false
	}
	p.pos += 4
	return true
}

func (p *veloJSONScanner) boolean() (bool, bool) {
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

func (p *veloJSONScanner) number() (string, bool) {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '-' {
		p.pos++
	}
	if p.pos >= len(p.src) {
		return "", false
	}
	if p.src[p.pos] == '0' {
		p.pos++
		if p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' {
			return "", false
		}
	} else {
		if p.src[p.pos] < '1' || p.src[p.pos] > '9' {
			return "", false
		}
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' {
			p.pos++
		}
	}
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		digits := p.pos
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' {
			p.pos++
		}
		if p.pos == digits {
			return "", false
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		digits := p.pos
		for p.pos < len(p.src) && '0' <= p.src[p.pos] && p.src[p.pos] <= '9' {
			p.pos++
		}
		if p.pos == digits {
			return "", false
		}
	}
	return p.src[start:p.pos], true
}
