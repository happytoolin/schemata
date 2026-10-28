// Package ext holds the Velo checks that need a library outside the standard
// library. Generated code calls it for the go-playground rules
// bcp47_language_tag, bcp47_strict_language_tag, eth_addr_checksum, image,
// mimetype, urn_rfc2141, and urn_rfc8141. Each check ports the code of
// go-playground/validator v10.30.5, and the module requires the library
// versions of that release.
package ext

import (
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/gabriel-vasile/mimetype"
	"github.com/leodido/go-urn"
	"golang.org/x/crypto/sha3"
	"golang.org/x/text/language"
)

// ethAddressRegex is go-playground's ethAddressRegexString.
var ethAddressRegex = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`) })

// BCP47LanguageTag reports whether golang.org/x/text/language.Parse accepts s.
func BCP47LanguageTag(s string) bool {
	_, err := language.Parse(s)
	return err == nil
}

// EthereumAddressChecksum accepts 0x and 40 hexadecimal digits with a valid
// EIP-55 checksum. A letter is uppercase exactly when the matching digit of
// the Keccak-256 hash of the lowercase address is 8 or more. An address in one
// letter case also needs the checksum.
func EthereumAddressChecksum(s string) bool {
	if !ethAddressRegex().MatchString(s) {
		return false
	}
	address := s[2:]
	h := sha3.NewLegacyKeccak256()
	_, _ = h.Write([]byte(strings.ToLower(address)))
	hash := hex.EncodeToString(h.Sum(nil))
	for i := range len(address) {
		if address[i] <= '9' {
			continue
		}
		if hash[i] > '7' && address[i] >= 'a' || hash[i] <= '7' && address[i] <= 'F' {
			return false
		}
	}
	return true
}

// URNRFC2141 reports whether go-urn parses s in its default RFC 2141 mode.
func URNRFC2141(s string) bool {
	_, ok := urn.Parse([]byte(s))
	return ok
}

// URNRFC8141 reports whether s is nonempty and go-urn parses it in its RFC
// 8141 mode.
func URNRFC8141(s string) bool {
	if s == "" {
		return false
	}
	_, ok := urn.Parse([]byte(s), urn.WithParsingMode(urn.RFC8141Only))
	return ok
}

// imageTypes are the MIME types that go-playground's image rule accepts.
// mimetype does not detect some of them.
var imageTypes = map[string]bool{
	"image/bmp": true, "image/cis-cod": true, "image/gif": true, "image/ief": true, "image/jpeg": true,
	"image/jp2": true, "image/jpx": true, "image/jpm": true, "image/pipeg": true, "image/png": true,
	"image/svg+xml": true, "image/tiff": true, "image/webp": true, "image/x-cmu-raster": true,
	"image/x-cmx": true, "image/x-icon": true, "image/x-portable-anymap": true,
	"image/x-portable-bitmap": true, "image/x-portable-graymap": true, "image/x-portable-pixmap": true,
	"image/x-rgb": true, "image/x-xbitmap": true, "image/x-xpixmap": true, "image/x-xwindowdump": true,
}

// Image reports whether path names a file whose type, as mimetype detects
// it, is one of the image types of go-playground's image rule.
func Image(path string) bool {
	mime, ok := detect(path)
	return ok && imageTypes[mime]
}

// MIMEType reports whether path names a file whose type, as mimetype
// detects it, matches expected. expected has the form type/subtype or type/*.
func MIMEType(path, expected string) bool {
	mime, ok := detect(path)
	if !ok {
		return false
	}
	expectedType, expectedSubtype, ok := strings.Cut(strings.TrimSpace(expected), "/")
	if !ok || expectedType == "" || expectedSubtype == "" {
		return false
	}
	mimeType, mimeSubtype, ok := strings.Cut(mime, "/")
	if !ok || mimeType == "" || mimeSubtype == "" {
		return false
	}
	if expectedSubtype == "*" {
		return mimeType == expectedType
	}
	return mimeType == expectedType && mimeSubtype == expectedSubtype
}

// detect returns the MIME type that mimetype detects in the file at path. It
// fails for a missing path, a directory, and a file that cannot be read.
func detect(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	file, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer func() { _ = file.Close() }()
	mime, err := mimetype.DetectReader(file)
	if err != nil {
		return "", false
	}
	return mime.String(), true
}
