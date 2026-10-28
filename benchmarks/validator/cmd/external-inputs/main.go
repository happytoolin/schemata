// Command external-inputs writes the string literals of the test files of
// another validation library, for TestExternalInputs. It only scans the files
// and does not run them.
//
// Usage:
//
//	go run ./cmd/external-inputs -lang LANG -output FILE FILE...
//
// LANG is the language of the files: go, js, ts, java, python, or rust. The
// TypeScript mode is the JavaScript mode. The output has
// each distinct literal of 1 to 1024 bytes once, as a Go string literal on its
// own line, in sorted order. It is compressed with gzip.
//
// A test file has names and messages as literals too. They are harmless inputs.
// A quote in a JavaScript regular expression or template literal can start a
// wrong literal. Such a literal ends at the end of the line.
package main

import (
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	lang := flag.String("lang", "", "language of the files: go, js, ts, java, python, or rust")
	output := flag.String("output", "", "output file")
	flag.Parse()
	if *output == "" || flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	seen, err := collect(flag.Args(), *lang)
	if err != nil {
		log.Fatal(err)
	}
	data, err := compress(seen)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*output, data, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s: %d literals", *output, len(seen))
}

// collect returns the distinct literals of 1 to 1024 bytes in the files
// names in lang.
func collect(names []string, lang string) (map[string]bool, error) {
	seen := map[string]bool{}
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		found, err := literals(name, src, lang)
		if err != nil {
			return nil, err
		}
		for _, s := range found {
			if s != "" && len(s) <= 1024 {
				seen[s] = true
			}
		}
	}
	return seen, nil
}

// compress returns the literals in seen in sorted order, each as a Go string
// literal on its own line, compressed with gzip.
func compress(seen map[string]bool) ([]byte, error) {
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	for _, s := range slices.Sorted(maps.Keys(seen)) {
		fmt.Fprintln(w, strconv.Quote(s))
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// literals returns the string literals of a file in lang.
func literals(name string, src []byte, lang string) ([]string, error) {
	switch lang {
	case "go":
		return goLiterals(name, src), nil
	case "js", "ts":
		return quotedLiterals(string(src), "js"), nil
	case "java", "python":
		return quotedLiterals(string(src), lang), nil
	case "rust":
		return rustLiterals(string(src)), nil
	}
	return nil, fmt.Errorf("unknown language %q", lang)
}

// goLiterals returns the string literals of a Go file.
func goLiterals(name string, src []byte) []string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	s.Init(fset.AddFile(name, -1, len(src)), src, nil, 0)
	var found []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return found
		}
		if v, err := strconv.Unquote(lit); tok == token.STRING && err == nil {
			found = append(found, v)
		}
	}
}

// quotedLiterals returns the string literals of a JavaScript, Java, or Python
// file. It skips comments, Python f-strings, and JavaScript template literals
// with substitutions.
func quotedLiterals(src, lang string) []string {
	var found []string
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case lang != "python" && strings.HasPrefix(src[i:], "//"), lang == "python" && c == '#':
			i = lineEnd(src, i)
		case lang != "python" && strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return found
			}
			i += end + 4
		case c == '"' || c == '\'' || c == '`' && lang == "js":
			v, next, ok := quotedLiteral(src, i, lang)
			i = next
			if ok {
				found = append(found, v)
			}
		default:
			i++
		}
	}
	return found
}

// quotedLiteral returns the value of the literal whose quote is at i, and
// the index after the literal. ok is false for a literal that the scan
// skips: a literal that ends at a newline without its quote, a Python
// f-string, a JavaScript template literal with substitutions, or a literal
// with a bad escape.
func quotedLiteral(src string, i int, lang string) (value string, next int, ok bool) {
	c := src[i]
	prefix := ""
	if lang == "python" {
		prefix = pythonPrefix(src, i)
	}
	quote := src[i : i+1]
	if lang == "python" && strings.HasPrefix(src[i:], strings.Repeat(quote, 3)) {
		quote = strings.Repeat(quote, 3)
	}
	body, next, ok := scanLiteral(src, i+len(quote), quote, len(quote) == 1 && c != '`')
	if !ok || strings.Contains(prefix, "f") || c == '`' && strings.Contains(body, "${") {
		return "", next, false
	}
	if strings.Contains(prefix, "r") {
		return body, next, true
	}
	value, ok = unescape(body, lang)
	return value, next, ok
}

// pythonPrefix returns the lower-case prefix, such as r, b, or f, of the
// Python literal whose quote is at i.
func pythonPrefix(src string, i int) string {
	j := i
	for j > 0 && strings.IndexByte("rRbBuUfF", src[j-1]) >= 0 {
		j--
	}
	if j == 0 || !isWordByte(src[j-1]) {
		return strings.ToLower(src[j:i])
	}
	return ""
}

// scanLiteral returns the text of a literal that starts at i and ends with
// quote, and the index after the literal. A literal with oneLine ends at a
// newline without quote; then ok is false.
func scanLiteral(src string, i int, quote string, oneLine bool) (body string, next int, ok bool) {
	start := i
	for i < len(src) {
		switch {
		case strings.HasPrefix(src[i:], quote):
			return src[start:i], i + len(quote), true
		case src[i] == '\\' && i+1 < len(src):
			// A raw Python literal keeps the backslash, but the backslash
			// still stops the quote from ending the literal.
			i += 2
		case src[i] == '\n' && oneLine:
			return "", i + 1, false
		default:
			i++
		}
	}
	return "", len(src), false
}

// unescape decodes the escape sequences of a literal body. Python keeps the
// backslash of an unknown escape, and the other languages drop it.
func unescape(body, lang string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' {
			b.WriteByte(body[i])
			continue
		}
		i++
		if i == len(body) {
			return "", false
		}
		c := body[i]
		if r, ok := map[byte]rune{'n': '\n', 't': '\t', 'r': '\r', 'b': '\b', 'f': '\f', 'v': '\v', '\\': '\\', '\'': '\'', '"': '"', '`': '`', 'a': '\a'}[c]; ok && (c != 'a' || lang == "python") {
			b.WriteRune(r)
			continue
		}
		switch {
		case c == '\n':
			// A line continuation.
		case c == 'x' || c == 'u' || c == 'U' && lang == "python":
			n, ok := writeCodeEscape(&b, body, i, lang)
			if !ok {
				return "", false
			}
			i += n
		case c >= '0' && c <= '7':
			i = writeOctalEscape(&b, body, i)
		case lang == "python":
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// writeCodeEscape decodes the hexadecimal escape whose letter x, u, or U is
// at i, and writes it to b. It returns the number of bytes after the letter.
func writeCodeEscape(b *strings.Builder, body string, i int, lang string) (int, bool) {
	c := body[i]
	n := map[byte]int{'x': 2, 'u': 4, 'U': 8}[c]
	digits := body[min(i+1, len(body)):min(i+1+n, len(body))]
	if c == 'u' && lang == "js" && strings.HasPrefix(body[i+1:], "{") {
		end := strings.IndexByte(body[i:], '}')
		if end < 0 {
			return 0, false
		}
		digits, n = body[i+2:i+end], end
	}
	v, err := strconv.ParseUint(digits, 16, 32)
	if err != nil || digits == "" {
		return 0, false
	}
	switch {
	case utf8.ValidRune(rune(v)):
		b.WriteRune(rune(v))
	case v >= 0xd800 && v <= 0xdfff:
		// A lone surrogate has no UTF-8 form. Its three-byte form,
		// as in WTF-8, is an input that is not valid UTF-8.
		b.Write([]byte{0xe0 | byte(v>>12), 0x80 | byte(v>>6)&0x3f, 0x80 | byte(v)&0x3f})
	default:
		return 0, false
	}
	return n, true
}

// writeOctalEscape decodes the octal escape, or \0, whose first digit is at
// i, and writes it to b. It returns the index of the last digit.
func writeOctalEscape(b *strings.Builder, body string, i int) int {
	end := i + 1
	for end < len(body) && end < i+3 && body[end] >= '0' && body[end] <= '7' {
		end++
	}
	v, _ := strconv.ParseUint(body[i:end], 8, 32)
	b.WriteRune(rune(v))
	return end - 1
}

// rustLiterals returns the string literals of a Rust file: "..." strings, raw
// strings such as r#"..."#, and byte strings. It skips comments, which can
// nest, and character literals and lifetimes, which start with '.
func rustLiterals(src string) []string {
	var found []string
	for i := 0; i < len(src); {
		switch c := src[i]; {
		case strings.HasPrefix(src[i:], "//"):
			i = lineEnd(src, i)
		case strings.HasPrefix(src[i:], "/*"):
			i = blockCommentEnd(src, i)
		case c == '\'':
			i = skipRustQuote(src, i)
		case c == '"':
			body, next, ok := scanLiteral(src, i+1, `"`, false)
			i = next
			if v, valid := rustUnescape(body); ok && valid {
				found = append(found, v)
			}
		case isWordByte(c):
			j := i
			for j < len(src) && isWordByte(src[j]) {
				j++
			}
			v, next, ok := rustPrefixedLiteral(src, i, j)
			i = next
			if ok {
				found = append(found, v)
			}
		default:
			i++
		}
	}
	return found
}

// rustPrefixedLiteral returns the value of the raw, byte, or C string that
// the word src[i:j] starts as its prefix, and the index after the string.
// For another word, ok is false and the index is j.
func rustPrefixedLiteral(src string, i, j int) (value string, next int, ok bool) {
	word := src[i:j]
	switch {
	case (word == "r" || word == "br" || word == "cr") && j < len(src) && (src[j] == '"' || src[j] == '#'):
		return rustRawString(src, j)
	case (word == "b" || word == "c") && j < len(src) && src[j] == '"':
		body, next, ok := scanLiteral(src, j+1, `"`, false)
		v, valid := rustUnescape(body)
		return v, next, ok && valid
	}
	return "", j, false
}

// rustRawString returns the text of the raw string whose # signs or quote
// start at j, and the index after the string. A raw string ends at a quote
// and the same number of #. For a raw identifier, such as r#type, ok is
// false and the index is j.
func rustRawString(src string, j int) (body string, next int, ok bool) {
	k := j
	for k < len(src) && src[k] == '#' {
		k++
	}
	if k == len(src) || src[k] != '"' {
		return "", j, false
	}
	return scanRaw(src, k+1, `"`+src[j:k])
}

// blockCommentEnd returns the index after the Rust block comment at i. Block
// comments nest.
func blockCommentEnd(src string, i int) int {
	depth := 0
	for i < len(src) {
		switch {
		case strings.HasPrefix(src[i:], "/*"):
			depth++
			i += 2
		case strings.HasPrefix(src[i:], "*/"):
			depth--
			i += 2
			if depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return len(src)
}

// skipRustQuote returns the index after a character literal at i, such as
// 'a', '"', or '\u{1F600}', or an escaped quote. For a lifetime, such as 'a,
// it returns the index after the quote.
func skipRustQuote(src string, i int) int {
	j := i + 1
	if j+1 < len(src) && src[j] == '\\' {
		// Skip the escaped character, so that '\'' ends at the last quote.
		if end := strings.IndexByte(src[j+2:min(j+12, len(src))], '\''); end >= 0 {
			return j + 2 + end + 1
		}
		return j
	}
	_, size := utf8.DecodeRuneInString(src[j:])
	if j+size < len(src) && src[j+size] == '\'' {
		return j + size + 1
	}
	return j
}

// scanRaw returns the text of a raw literal that starts at i and ends with
// end, and the index after the literal.
func scanRaw(src string, i int, end string) (body string, next int, ok bool) {
	n := strings.Index(src[i:], end)
	if n < 0 {
		return "", len(src), false
	}
	return src[i : i+n], i + n + len(end), true
}

// rustUnescape decodes the escape sequences of a Rust string or byte string.
// A byte string can hold \x80 to \xFF, which are not valid UTF-8.
func rustUnescape(body string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' {
			b.WriteByte(body[i])
			continue
		}
		i++
		if i == len(body) {
			return "", false
		}
		switch c := body[i]; c {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case '0':
			b.WriteByte(0)
		case '\\', '\'', '"':
			b.WriteByte(c)
		case '\n', '\r':
			// A line continuation also skips the indent of the next line.
			for i+1 < len(body) && strings.IndexByte(" \t\n\r", body[i+1]) >= 0 {
				i++
			}
		case 'x':
			v, ok := rustByteEscape(body, i)
			if !ok {
				return "", false
			}
			b.WriteByte(v)
			i += 2
		case 'u':
			r, end, ok := rustUnicodeEscape(body, i)
			if !ok {
				return "", false
			}
			b.WriteRune(r)
			i += end
		default:
			return "", false
		}
	}
	return b.String(), true
}

// rustByteEscape decodes the two hexadecimal digits after the x at i.
func rustByteEscape(body string, i int) (byte, bool) {
	if i+2 >= len(body) {
		return 0, false
	}
	v, err := strconv.ParseUint(body[i+1:i+3], 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(v), true
}

// rustUnicodeEscape decodes the escape \u{...} whose u is at i. It returns
// the offset of the closing brace from i.
func rustUnicodeEscape(body string, i int) (r rune, end int, ok bool) {
	end = strings.IndexByte(body[i:], '}')
	if !strings.HasPrefix(body[i+1:], "{") || end < 0 {
		return 0, 0, false
	}
	v, err := strconv.ParseUint(strings.ReplaceAll(body[i+2:i+end], "_", ""), 16, 32)
	if err != nil || !utf8.ValidRune(rune(v)) {
		return 0, 0, false
	}
	return rune(v), end, true
}

func lineEnd(src string, i int) int {
	if end := strings.IndexByte(src[i:], '\n'); end >= 0 {
		return i + end + 1
	}
	return len(src)
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z'
}
