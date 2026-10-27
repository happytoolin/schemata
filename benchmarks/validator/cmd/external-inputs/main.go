// Command external-inputs writes the string literals of the test files of
// another validation library, for TestExternalInputs. It only scans the files
// and does not run them.
//
// Usage:
//
//	go run ./cmd/external-inputs -lang LANG -output FILE FILE...
//
// LANG is the language of the files: go, js, java, or python. The output has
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
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	lang := flag.String("lang", "", "language of the files: go, js, java, or python")
	output := flag.String("output", "", "output file")
	flag.Parse()
	if *output == "" || flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	seen := map[string]bool{}
	for _, name := range flag.Args() {
		src, err := os.ReadFile(name)
		if err != nil {
			log.Fatal(err)
		}
		var found []string
		switch *lang {
		case "go":
			found = goLiterals(name, src)
		case "js", "java", "python":
			found = quotedLiterals(string(src), *lang)
		default:
			log.Fatalf("unknown language %q", *lang)
		}
		for _, s := range found {
			if len(s) > 0 && len(s) <= 1024 {
				seen[s] = true
			}
		}
	}
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range slices.Sorted(func(yield func(string) bool) {
		for s := range seen {
			if !yield(s) {
				return
			}
		}
	}) {
		fmt.Fprintln(w, strconv.Quote(s))
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*output, out.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s: %d literals", *output, len(seen))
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
			prefix := ""
			if lang == "python" {
				// A Python literal can have a prefix such as r, b, or f.
				j := i
				for j > 0 && strings.IndexByte("rRbBuUfF", src[j-1]) >= 0 {
					j--
				}
				if j == 0 || !isWordByte(src[j-1]) {
					prefix = strings.ToLower(src[j:i])
				}
			}
			quote := src[i : i+1]
			if lang == "python" && strings.HasPrefix(src[i:], strings.Repeat(quote, 3)) {
				quote = strings.Repeat(quote, 3)
			}
			body, next, ok := scanLiteral(src, i+len(quote), quote, len(quote) == 1 && c != '`')
			i = next
			if !ok || strings.Contains(prefix, "f") || c == '`' && strings.Contains(body, "${") {
				continue
			}
			if strings.Contains(prefix, "r") {
				found = append(found, body)
			} else if v, ok := unescape(body, lang); ok {
				found = append(found, v)
			}
		default:
			i++
		}
	}
	return found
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
			n := map[byte]int{'x': 2, 'u': 4, 'U': 8}[c]
			digits := body[min(i+1, len(body)):min(i+1+n, len(body))]
			if c == 'u' && lang == "js" && strings.HasPrefix(body[i+1:], "{") {
				end := strings.IndexByte(body[i:], '}')
				if end < 0 {
					return "", false
				}
				digits, n = body[i+2:i+end], end
			}
			v, err := strconv.ParseUint(digits, 16, 32)
			if err != nil || len(digits) == 0 {
				return "", false
			}
			if utf8.ValidRune(rune(v)) {
				b.WriteRune(rune(v))
			} else if v >= 0xd800 && v <= 0xdfff {
				// A lone surrogate has no UTF-8 form. Its three-byte form,
				// as in WTF-8, is an input that is not valid UTF-8.
				b.Write([]byte{0xe0 | byte(v>>12), 0x80 | byte(v>>6)&0x3f, 0x80 | byte(v)&0x3f})
			} else {
				return "", false
			}
			i += n
		case c >= '0' && c <= '7':
			// An octal escape, or \0.
			end := i + 1
			for end < len(body) && end < i+3 && body[end] >= '0' && body[end] <= '7' {
				end++
			}
			v, _ := strconv.ParseUint(body[i:end], 8, 32)
			b.WriteRune(rune(v))
			i = end - 1
		case lang == "python":
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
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
