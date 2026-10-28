// Package imagetype names the image types that gabriel-vasile/mimetype
// v1.4.15 detects, which go-playground/validator v10.30.5 uses for its image
// and mimetype rules. mimetype tests about 110 formats in a fixed order and
// takes the first match, so a format that comes before an image format hides
// it. Detect tests those formats in the same order, but it names only image
// types.
package imagetype

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math/bits"
	"os"
	"strings"
)

// imageHead is the number of leading bytes that mimetype reads.
const imageHead = 4096

// File reads the first 4096 bytes of the file at path and returns their
// Detect result. It returns empty text when os.Stat fails, when path names a
// directory, or when the file cannot be opened or read.
func File(path string) string {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return ""
	}
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	var head [imageHead]byte
	n, err := io.ReadFull(file, head[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return ""
	}
	return Detect(head[:n])
}

// Detect returns the image MIME type, such as "image/png", that mimetype
// v1.4.15 detects in the first 4096 bytes of data. It returns empty text when
// mimetype detects a type that is not an image.
func Detect(data []byte) string {
	b := data[:min(len(data), imageHead)]
	// mimetype stops at the first format that matches, even when that format
	// is not an image. Each step tests a run of formats in mimetype's order
	// and reports whether one matched. In each step, a case is one format or
	// a run of formats that are not images.
	if mime, ok := detectWebImages(b); ok {
		return mime
	}
	if mime, ok := detectBitmaps(b); ok {
		return mime
	}
	if mime, ok := detectApplicationImages(b); ok {
		return mime
	}
	return textImage(b)
}

// detectWebImages tests the formats from XPM to WebP. ok is false when none
// of them matches.
func detectWebImages(b []byte) (mime string, ok bool) {
	switch {
	case hasPrefix(b, "/* XPM */"):
		return "image/x-xpixmap", true
	case hasPrefix(b, "7z\xbc\xaf\x27\x1c"), zipHeader(b), hasPrefix(b, "%PDF-"), hasPrefix(b, "\n%PDF-"),
		hasPrefix(b, "\xef\xbb\xbf%PDF-"), hasPrefix(b, "%FDF"), hasPrefix(b, "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"),
		hasPrefix(b, "%!PS-Adobe-"):
		return "", true
	case hasPrefix(b, "8BPS"):
		return "image/vnd.adobe.photoshop", true
	case pkcs7(b), hasPrefix(b, "OggS\x00"):
		return "", true
	case hasPrefix(b, "\x89PNG\r\n\x1a\n"):
		if animatedPNG(b[8:]) {
			return "image/apng", true
		}
		return "image/png", true
	case hasPrefix(b, "\xff\xd8\xff"):
		return "image/jpeg", true
	case hasPrefix(b, "\xff\x0a"), hasPrefix(b, "\x00\x00\x00\x0cJXL \r\n\x87\n"):
		return "image/jxl", true
	case jpeg2000(b, "jp2 "):
		return "image/jp2", true
	case jpeg2000(b, "jpx "):
		return "image/jpx", true
	case jpeg2000(b, "jpm "):
		return "image/jpm", true
	case hasPrefix(b, "\x00\x00\x00\x0cJXS \r\n\x87\n"):
		return "image/jxs", true
	case hasPrefix(b, "GIF87a"), hasPrefix(b, "GIF89a"):
		return "image/gif", true
	case riff(b, "WEBP"):
		return "image/webp", true
	}
	return "", false
}

// detectBitmaps tests the formats from Windows executables to SQLite, which
// include TIFF, BMP, ICO, HEIF, DjVu, and BPG. ok is false when none of them
// matches.
func detectBitmaps(b []byte) (mime string, ok bool) {
	switch {
	case hasPrefix(b, "MZ"), hasPrefix(b, "\x7fELF"), hasPrefix(b, "!<arch>"), tarHeader(b), hasPrefix(b, "xar!"),
		hasPrefix(b, "BZh"), hasPrefix(b, "SIMPLE  =                    T"):
		return "", true
	case hasPrefix(b, "II*\x00"), hasPrefix(b, "MM\x00*"):
		return "image/tiff", true
	case bitmap(b):
		return "image/bmp", true
	case lotus123(b):
		return "", true
	case hasPrefix(b, "\x00\x00\x01\x00"), hasPrefix(b, "\x00\x00\x02\x00"):
		return "image/x-icon", true
	case hasPrefix(b, "fLaC\x00\x00\x00\x22"), hasPrefix(b, "MThd"),
		hasPrefix(b, "MAC \x96\x0f\x00\x00\x34\x00\x00\x00\x18\x00\x00\x00\x90\xe3"), hasPrefix(b, "MPCK"),
		hasPrefix(b, "#!AMR"), riff(b, "WAVE"), aiff(b), hasPrefix(b, ".snd"), mpegVideo(b), quickTime(b):
		return "", true
	case isoBaseMedia(b):
		return isoImage(b[8:12]), true
	case matroska(b), avi(b), hasPrefix(b, "FLV\x01"),
		hasPrefix(b, "\x30\x26\xb2\x75\x8e\x66\xcf\x11\xa6\xd9\x00\xaa\x00\x62\xce\x6c"),
		aac(b), hasPrefix(b, "Creative Voice File"),
		hasPrefix(b, "#EXTM3U\n"), hasPrefix(b, "#EXTM3U\r\n"), hasPrefix(b, ".RMF"), hasPrefix(b, "\x1f\x8b"),
		javaClass(b), hasPrefix(b, "CWS"), hasPrefix(b, "FWS"), hasPrefix(b, "ZWS"), chromeExtension(b), trueType(b),
		hasPrefix(b, "wOFF"), hasPrefix(b, "wOF2"), openType(b),
		fontCollection(b), embeddedOpenType(b), hasPrefix(b, "\x00asm"), hasPrefix(b, "\x00\x00\x27\x0a"), dBase(b),
		offsetIs(b, 128, "DICM"), hasPrefix(b, "Rar!\x1a\x07\x00"), hasPrefix(b, "Rar!\x1a\x07\x01\x00"):
		return "", true
	case djvu(b):
		return "image/vnd.djvu", true
	case offsetIs(b, 60, "BOOKMOBI"), hasPrefix(b, "ITOLITLS"):
		return "", true
	case hasPrefix(b, "BPG\xfb"):
		return "image/bpg", true
	case hasPrefix(b, "\xd9\xd9\xf7"), hasPrefix(b, "SQLite format 3\x00"):
		return "", true
	}
	return "", false
}

// detectApplicationImages tests the formats from AutoCAD drawings to DXF,
// which include the image formats of AutoCAD, Apple icons, Radiance, GIMP,
// and JPEG XR. ok is false when none of them matches.
func detectApplicationImages(b []byte) (mime string, ok bool) {
	switch {
	case autoCAD(b):
		return "image/vnd.dwg", true
	case hasPrefix(b, "NES\x1a"), hasPrefix(b, "L\x00\x00\x00\x01\x14\x02\x00"), machO(b), riff(b, "QLCM"):
		return "", true
	case hasPrefix(b, "icns"):
		return "image/x-icns", true
	case hasPrefix(b, "#?RADIANCE\n"):
		return "image/vnd.radiance", true
	case marc(b), offsetIs(b, 4, "Standard Jet DB"), offsetIs(b, 4, "Standard ACE DB"), zstandard(b),
		hasPrefix(b, "MSCF\x00\x00\x00\x00"), hasPrefix(b, "\xed\xab\xee\xdb"), hasPrefix(b, "drpm"),
		hasPrefix(b, "\xfd7zXZ\x00"), hasPrefix(b, "LZIP"), hasPrefix(b, "d8:announce"), cpio(b), timeZoneInfo(b):
		return "", true
	case hasPrefix(b, "gimp xcf"):
		return "image/x-xcf", true
	case offsetIs(b, 20, "GPAT"):
		return "image/x-gimp-pat", true
	case offsetIs(b, 20, "GIMP"):
		return "image/x-gimp-gbr", true
	case hasPrefix(b, "glTF\x02\x00\x00\x00"), hasPrefix(b, "glTF\x01\x00\x00\x00"), installShield(b):
		return "", true
	case hasPrefix(b, "II\xbc\x01"):
		return "image/jxr", true
	case hasPrefix(b, "PAR1"), hasPrefix(b, "\xe4\x52\x5c\x7b\x8c\xd8\xa7\x4d\xae\xb1\x53\x78\xd0\x29\x96\xd3"),
		hasPrefix(b, "ITSF\x03\x00\x00\x00\x60\x00\x00\x00"), wordPerfect(b):
		return "", true
	case hasPrefix(b, "  0\nSECTION\n"), hasPrefix(b, "  0\r\nSECTION\r\n"), hasPrefix(b, "0\nSECTION\n"),
		hasPrefix(b, "0\r\nSECTION\r\n"):
		return "image/vnd.dxf", true
	}
	return "", false
}

// textImage names the image types that mimetype finds in text: SVG and the
// Netpbm formats. The formats that mimetype tests after DXF and before text
// cannot match text that starts with white space, '<', or 'P', except some
// Python bytecode and MPEG audio. MPEG audio frames can hide in bytes above
// 0x7F. The text formats that mimetype tests between SVG and Netpbm cannot
// match text that starts with 'P'.
func textImage(b []byte) string {
	if !plainText(b) || pythonWhitespace(b) || mpegAudio(b) {
		return ""
	}
	switch {
	case svgRoot(b) || svgDeclared(b):
		return "image/svg+xml"
	case netpbm(b, "P1\n", "P4\n"):
		return "image/x-portable-bitmap"
	case netpbm(b, "P2\n", "P5\n"):
		return "image/x-portable-graymap"
	case netpbm(b, "P3\n", "P6\n"):
		return "image/x-portable-pixmap"
	case arbitraryMap(b):
		return "image/x-portable-arbitrarymap"
	}
	return ""
}

func hasPrefix(b []byte, prefix string) bool {
	return len(b) >= len(prefix) && string(b[:len(prefix)]) == prefix
}

func offsetIs(b []byte, offset int, prefix string) bool {
	return len(b) > offset && hasPrefix(b[offset:], prefix)
}

func riff(b []byte, form string) bool {
	return len(b) > 12 && hasPrefix(b, "RIFF") && string(b[8:12]) == form
}

func aiff(b []byte) bool {
	return len(b) > 12 && hasPrefix(b, "FORM") && string(b[8:12]) == "AIFF"
}

func avi(b []byte) bool {
	return len(b) > 16 && hasPrefix(b, "RIFF") && string(b[8:16]) == "AVI LIST"
}

// mpegVideo matches an MPEG start code from 0xB0 to 0xBF.
func mpegVideo(b []byte) bool {
	return len(b) > 3 && hasPrefix(b, "\x00\x00\x01") && b[3]&0xf0 == 0xb0
}

// aac matches an ADTS header of MPEG-4 or MPEG-2 AAC audio.
func aac(b []byte) bool {
	return len(b) > 1 && b[0] == 0xff && (b[1] == 0xf1 || b[1] == 0xf9)
}

// isoBaseMedia matches the file type box of an ISO base media file, such as
// MP4 or HEIF. Its brand is in b[8:12].
func isoBaseMedia(b []byte) bool {
	return len(b) >= 12 && b[0] == 0 && string(b[4:8]) == "ftyp"
}

// javaClass matches a Java class file. A Mach-O fat binary has the same
// magic number and fewer architectures than the major version of a class.
func javaClass(b []byte) bool {
	return len(b) >= 8 && binary.BigEndian.Uint32(b) == 0xcafebabe && b[7] > 30
}

// openType matches an OpenType font with a CFF table.
func openType(b []byte) bool {
	return len(b) > 48 && hasPrefix(b, "OTTO\x00") && bytes.Contains(b[12:48], []byte("CFF "))
}

// installShield matches an InstallShield cabinet of a known version.
func installShield(b []byte) bool {
	return len(b) > 7 && hasPrefix(b, "ISc(") && b[6] == 0 && (b[7] == 1 || b[7] == 2 || b[7] == 4)
}

// wordPerfect matches a WordPerfect document.
func wordPerfect(b []byte) bool {
	return len(b) >= 10 && hasPrefix(b, "\xffWPC") && b[8] == 1 && b[9] == 10
}

// zipHeader matches a local file, empty archive, or spanned archive header.
func zipHeader(b []byte) bool {
	return len(b) > 3 && b[0] == 'P' && b[1] == 'K' && (b[2] == 3 || b[2] == 5 || b[2] == 7) &&
		(b[3] == 4 || b[3] == 6 || b[3] == 8)
}

// pkcs7 matches PEM text, or a DER sequence whose content starts with the
// signed-data object identifier after one to five length bytes.
func pkcs7(b []byte) bool {
	if hasPrefix(b, "-----BEGIN PKCS7") {
		return true
	}
	if len(b) < 20 || b[0] != 0x30 || b[1] < 0x80 || b[1] > 0x84 {
		return false
	}
	return hasPrefix(b[2+int(b[1]-0x80):], "\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07")
}

// animatedPNG reports whether an acTL chunk comes before the first IDAT chunk
// in the first 32 chunks after the PNG signature. As in mimetype, the chunk
// length and its 8 bytes of type and CRC wrap as a uint32.
func animatedPNG(b []byte) bool {
	for range 32 {
		if len(b) == 0 {
			return false
		}
		var length uint32
		if len(b) >= 4 {
			length, b = binary.BigEndian.Uint32(b), b[4:]
		}
		switch {
		case hasPrefix(b, "acTL"):
			return true
		case hasPrefix(b, "IDAT"):
			return false
		}
		next := int(length + 8)
		if next < 0 || len(b) < next {
			return false
		}
		b = b[next:]
	}
	return false
}

// jpeg2000 matches a JP2 signature box and a file type box with the brand.
func jpeg2000(b []byte, brand string) bool {
	return len(b) >= 24 && (string(b[4:8]) == "jP  " || string(b[4:8]) == "jP2 ") && string(b[20:24]) == brand
}

// tarHeader reports whether the first 512 bytes hold a tar header whose
// octal checksum equals the sum of the header bytes, counted as unsigned or
// signed bytes, with the checksum field counted as spaces.
func tarHeader(b []byte) bool {
	if len(b) < 512 {
		return false
	}
	b = b[:512]
	// A Gentoo binary package is not a tar file.
	if bytes.Contains(b[:100], []byte("/gpkg-1\x00")) {
		return false
	}
	field := bytes.Trim(b[148:156], " \x00")
	if len(field) == 0 {
		return false
	}
	var checksum int64
	for _, c := range field {
		if c == 0 {
			break
		}
		if c < '0' || c > '7' {
			return false
		}
		checksum = checksum<<3 | int64(c-'0')
	}
	var unsigned, signed int64
	for i, c := range b {
		if i >= 148 && i < 156 {
			c = ' '
		}
		unsigned += int64(c)
		signed += int64(int8(c))
	}
	return checksum == unsigned || checksum == signed
}

// bitmap matches a BMP file with a known DIB header size.
func bitmap(b []byte) bool {
	if len(b) < 18 || !hasPrefix(b, "BM") {
		return false
	}
	switch binary.LittleEndian.Uint32(b[14:]) {
	case 16, 24, 40, 48, 52, 56, 64, 108, 124:
		return true
	}
	return false
}

// lotus123 matches a Lotus 1-2-3 worksheet. Its version 2 header can start
// like an ICO cursor, so mimetype tests it first.
func lotus123(b []byte) bool {
	if len(b) <= 20 {
		return false
	}
	switch binary.BigEndian.Uint32(b) {
	case 0x200:
		return b[6] != 0 && b[7] == 0
	case 0x1a00:
		return b[20] > 0 && b[20] < 32
	}
	return false
}

// quickTime matches a QuickTime file type box or a top-level atom.
func quickTime(b []byte) bool {
	if len(b) < 12 {
		return false
	}
	switch string(b[4:12]) {
	case "ftypqt  ", "ftypmoov":
		return b[0] == 0
	}
	switch string(b[4:9]) {
	case "moov\x00", "mdat\x00", "free\x00", "skip\x00", "pnot\x00":
		return true
	}
	return hasPrefix(b, "\x00\x00\x00\x08wide")
}

// isoImage names the image brands of an ISO base media file. Other brands
// are audio or video.
func isoImage(brand []byte) string {
	switch string(brand) {
	case "avif", "avis":
		return "image/avif"
	case "heic", "heix":
		return "image/heic"
	case "hevc", "hevx":
		return "image/heic-sequence"
	case "mif1", "heim", "heis", "avic":
		return "image/heif"
	case "msf1", "hevm", "hevs", "avcs":
		return "image/heif-sequence"
	}
	return ""
}

// matroska matches an EBML header with the webm or matroska document type.
// mimetype finds the DocType element by its ID and skips its size, whose
// width is one more than the leading zero bits of its first byte.
func matroska(b []byte) bool {
	if !hasPrefix(b, "\x1a\x45\xdf\xa3") {
		return false
	}
	i := bytes.Index(b, []byte("\x42\x82"))
	if i <= 0 || len(b) <= i+2 {
		return false
	}
	i += 2
	i += min(bits.LeadingZeros8(b[i]), 7) + 1
	return len(b) > i && (hasPrefix(b[i:], "webm") || hasPrefix(b[i:], "matroska"))
}

// chromeExtension matches a CRX header followed by a ZIP header after the
// public key and the signature.
func chromeExtension(b []byte) bool {
	if len(b) < 16 || !hasPrefix(b, "Cr24") {
		return false
	}
	n := 16 + int64(binary.LittleEndian.Uint32(b[8:])) + int64(binary.LittleEndian.Uint32(b[12:]))
	return int64(len(b)) >= n && zipHeader(b[n:])
}

// sfntTables holds the 4-byte table tags that mimetype accepts as the first
// table of a TrueType font.
const sfntTables = "acntankravarbdatbhedblocbslncmapcvarcvt EBSCfdscfeatfmtxfondfpgmfvargaspgcidglyfgvarhdmxheadhhea" +
	"hmtxhvglhvpmjustkernkerxlcarlocaltagmaxpmetamortmorxnameopbdOS/2GSUBGPOSBASEJSTFGDEFMATHCBDTCBLCCFF CFF2" +
	"COLRCPALDSIGEBDTEBLCHVARLTSHMERGMVARPCLTpostprepsbixSTATSVG VDMXvheavmtxVORGVVAR"

func trueType(b []byte) bool {
	if len(b) < 16 || !hasPrefix(b, "\x00\x01\x00\x00") {
		return false
	}
	for i := 0; i < len(sfntTables); i += 4 {
		if string(b[12:16]) == sfntTables[i:i+4] {
			return true
		}
	}
	return false
}

func fontCollection(b []byte) bool {
	return len(b) > 7 && hasPrefix(b, "ttcf") && (string(b[4:8]) == "\x00\x01\x00\x00" || string(b[4:8]) == "\x00\x02\x00\x00")
}

func embeddedOpenType(b []byte) bool {
	if len(b) <= 35 || string(b[34:36]) != "LP" {
		return false
	}
	switch string(b[8:11]) {
	case "\x02\x00\x01", "\x01\x00\x00", "\x02\x00\x02":
		return true
	}
	return false
}

// dBase matches a dBase table header with a known version byte and a valid
// month and day of its last update.
func dBase(b []byte) bool {
	if len(b) < 68 || b[2] == 0 || b[2] > 12 || b[3] == 0 || b[3] > 31 ||
		b[12] != 0 || b[13] != 0 || b[30] != 0 || b[31] != 0 || b[28] > 1 {
		return false
	}
	return strings.IndexByte("\x02\x03\x04\x05\x30\x31\x32\x42\x62\x7b\x82\x83\x87\x8a\x8b\x8e\xb3\xcb\xe5\xf5\xf4\xfb", b[0]) >= 0
}

func djvu(b []byte) bool {
	if len(b) < 12 || !hasPrefix(b, "AT&TFORM") {
		return false
	}
	return hasPrefix(b[12:], "DJVM") || hasPrefix(b[12:], "DJVU") || hasPrefix(b[12:], "DJVI") || hasPrefix(b[12:], "THUM")
}

// autoCAD matches a DWG file of a known version.
func autoCAD(b []byte) bool {
	if len(b) < 6 || !hasPrefix(b, "AC") {
		return false
	}
	switch string(b[2:6]) {
	case "1.40", "1.50", "2.10", "1002", "1003", "1004", "1006", "1009", "1012", "1014", "1015", "1018", "1021", "1024", "1032":
		return true
	}
	return false
}

// machO matches a fat binary with fewer than 20 architectures, or a 32-bit or
// 64-bit Mach-O header in either byte order.
func machO(b []byte) bool {
	if len(b) >= 8 && binary.BigEndian.Uint32(b) == 0xcafebabe && b[7] < 0x14 {
		return true
	}
	if len(b) < 4 {
		return false
	}
	be, le := binary.BigEndian.Uint32(b), binary.LittleEndian.Uint32(b)
	return be == 0xfeedface || le == 0xfeedface || be == 0xfeedfacf || le == 0xfeedfacf
}

// marc matches a MARC 21 record: a decimal record length, the "4500" entry
// map, and a field terminator in the first 2048 bytes.
func marc(b []byte) bool {
	if len(b) < 24 || string(b[20:24]) != "4500" {
		return false
	}
	for _, c := range b[:5] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return bytes.IndexByte(b[:min(len(b), 2048)], 0x1e) >= 0
}

// zstandard matches a Zstandard frame or a skippable frame.
func zstandard(b []byte) bool {
	if len(b) < 4 {
		return false
	}
	n := binary.LittleEndian.Uint32(b)
	return n >= 0xfd2fb522 && n <= 0xfd2fb528 || n >= 0x184d2a50 && n <= 0x184d2a5f
}

func cpio(b []byte) bool {
	return len(b) >= 6 && (binary.LittleEndian.Uint16(b) == 0o70707 ||
		hasPrefix(b, "070707") || hasPrefix(b, "070701") || hasPrefix(b, "070702"))
}

// timeZoneInfo matches a TZif file with a version byte and at least one
// transition time.
func timeZoneInfo(b []byte) bool {
	return len(b) >= 44 && hasPrefix(b, "TZif") && binary.BigEndian.Uint32(b[36:40]) != 0 &&
		(b[4] == 0 || b[4] == '2' || b[4] == '3')
}

// plainText reports whether b has no control bytes other than tab, line
// feed, form feed, carriage return, and escape. mimetype also accepts text
// that starts with a byte order mark, but SVG and Netpbm cannot start with one.
func plainText(b []byte) bool {
	for _, c := range b {
		if c <= 0x08 || c == 0x0b || c >= 0x0e && c <= 0x1a || c >= 0x1c && c <= 0x1f {
			return false
		}
	}
	return true
}

// pythonWhitespace matches the Python bytecode magic numbers that consist of
// white space. Other magic numbers cannot start SVG or Netpbm text.
func pythonWhitespace(b []byte) bool {
	return len(b) >= 8 && (hasPrefix(b, "\t\x0c\r\n") || hasPrefix(b, "\x0c\r\r\n") || hasPrefix(b, " \r\r\n"))
}

// mpegAudio reports whether an MPEG audio Layer III frame header starts in
// the first 2052 bytes and is followed by compatible frames, or is the only
// frame of b.
func mpegAudio(b []byte) bool {
	end := min(len(b), 2048+4) - 4
	for i := 0; i < end; i++ {
		j := bytes.IndexByte(b[i:end], 0xff)
		if j < 0 {
			return false
		}
		i += j
		h := b[i : i+4]
		if !mp3Header(h) {
			continue
		}
		size := mp3FrameSize(h)
		if size > 0 && i+size <= len(b) && mp3Frames(b[i:]) || i == 0 && size == len(b) {
			return true
		}
	}
	return false
}

// mp3Header matches a Layer III frame header of MPEG 1, 2, or 2.5 with a
// fixed bit rate, a known sample rate, and a known emphasis.
func mp3Header(h []byte) bool {
	bitrate := h[2] >> 4
	return h[0] == 0xff && (h[1]&0xf0 == 0xf0 || h[1]&0xfe == 0xe2) && h[1]>>1&3 == 1 &&
		bitrate != 0 && bitrate != 15 && h[2]>>2&3 != 3 && h[3]&3 != 2
}

// mp3Bitrates holds the Layer III bit rates in kbit/s for MPEG 2 and 2.5,
// then for MPEG 1.
var mp3Bitrates = [2][15]int{
	{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
	{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320},
}

// mp3FrameSize returns the length of a frame with its padding byte.
func mp3FrameSize(h []byte) int {
	version, samples, rate := 1, 1152, [3]int{44100, 48000, 32000}[h[2]>>2&3]
	if h[1]&8 == 0 {
		version, samples, rate = 0, 576, rate>>1
	}
	if h[1]&0x10 == 0 {
		rate >>= 1
	}
	return samples*mp3Bitrates[version][h[2]>>4]*125/rate + int(h[2]>>1&1)
}

// mp3Frames reports whether the frames after the first one have compatible
// headers: up to 10 frames, or at least 2 before the data ends.
func mp3Frames(b []byte) bool {
	first := b[:4]
	i := mp3FrameSize(first)
	for n := range 10 {
		if i+4 > len(b) {
			return n >= 2
		}
		h := b[i : i+4]
		if !mp3Header(h) || (first[1]^h[1])&0xfe != 0 || (first[2]^h[2])&0x0c != 0 {
			return false
		}
		i += mp3FrameSize(h)
	}
	return true
}

func isMarkupSpace(c byte) bool {
	return c == '\t' || c == '\n' || c == '\x0c' || c == '\r' || c == ' '
}

func trimMarkupSpace(b []byte) []byte {
	for len(b) > 0 && isMarkupSpace(b[0]) {
		b = b[1:]
	}
	return b
}

// svgRoot matches an svg element with the SVG namespace after optional white
// space and comments. As in mimetype, no white space may follow a comment.
func svgRoot(b []byte) bool {
	b = trimMarkupSpace(b)
	for hasPrefix(b, "<!--") {
		i := bytes.Index(b[2:], []byte("-->"))
		if i < 0 {
			break
		}
		b = b[i+5:]
	}
	if !hasPrefix(b, "<svg") {
		return false
	}
	for {
		name, value, more := markupAttribute(&b)
		if string(name) == "xmlns" && string(value) == "http://www.w3.org/2000/svg" {
			return true
		}
		if !more {
			return false
		}
	}
}

// svgDeclared matches an XML declaration with a version attribute, followed
// by "<svg".
func svgDeclared(b []byte) bool {
	b = trimMarkupSpace(b)
	if !hasPrefix(b, "<?xml") {
		return false
	}
	for {
		name, _, more := markupAttribute(&b)
		if string(name) == "version" {
			return bytes.Contains(b, []byte("<svg"))
		}
		if !more {
			return false
		}
	}
}

// markupAttribute reads the next name and optional value of a start tag, as
// mimetype does. The first name of a tag includes the tag name, such as
// "<svg". more is false at the end of the tag or of the input.
func markupAttribute(s *[]byte) (name, value []byte, more bool) {
	b := *s
	for len(b) > 0 && (isMarkupSpace(b[0]) || b[0] == '/') {
		b = b[1:]
	}
	if len(b) > 0 && b[0] == '>' {
		*s = b
		return nil, nil, false
	}
	start := b
	for n := 0; ; n++ {
		if len(b) == 0 {
			*s = b
			return nil, nil, false
		}
		c := b[0]
		b = b[1:]
		switch {
		case c == '=' && n > 0:
			*s = b
			value, more = markupValue(s)
			return start[:n], value, more
		case isMarkupSpace(c):
			b = trimMarkupSpace(b)
			if len(b) == 0 || b[0] != '=' {
				*s = b
				return start[:n], nil, true
			}
			*s = trimMarkupSpace(b[1:])
			value, more = markupValue(s)
			return start[:n], value, more
		case c == '/' || c == '>':
			*s = b
			return start[:n], nil, false
		}
	}
}

// markupValue reads a quoted or unquoted attribute value.
func markupValue(s *[]byte) (value []byte, more bool) {
	b := trimMarkupSpace(*s)
	if len(b) == 0 {
		*s = b
		return nil, false
	}
	start, c := b, b[0]
	b = b[1:]
	switch c {
	case '"', '\'':
		i := bytes.IndexByte(b, c)
		if i < 0 {
			*s = b[len(b):]
			return nil, false
		}
		value, b = b[:i], b[i+1:]
		*s = b
		return value, len(b) > 0 && b[0] != '>'
	case '>':
		*s = b
		return nil, false
	}
	for n := 1; ; n++ {
		if len(b) == 0 {
			*s = b
			return nil, false
		}
		c := b[0]
		b = b[1:]
		if isMarkupSpace(c) {
			*s = b
			return start[:n], true
		}
		if c == '>' {
			*s = b
			return start[:n], false
		}
	}
}

// nextLine splits b after the first line feed and removes a carriage return
// at the end of the line.
func nextLine(b []byte) (line, rest []byte) {
	line, rest = b, b[len(b):]
	if before, after, ok := bytes.Cut(b, []byte{'\n'}); ok {
		line, rest = before, after
	}
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	return line, rest
}

// netpbm matches a PBM, PGM, or PPM header: the magic number on its own line,
// then, after comment and blank lines, a positive width and height. mimetype
// reads at most 128 lines.
func netpbm(b []byte, asciiMagic, binaryMagic string) bool {
	if !hasPrefix(b, asciiMagic) && !hasPrefix(b, binaryMagic) {
		return false
	}
	b = b[3:]
	var line []byte
	for range 128 {
		line, b = nextLine(b)
		if len(line) > 0 && line[0] == '#' {
			continue
		}
		line = trimMarkupSpace(line)
		if len(b) == 0 || len(line) > 0 {
			break
		}
	}
	width, line := cutMarkupSpace(line)
	height, _ := cutMarkupSpace(trimMarkupSpace(line))
	return positiveDecimal(width) && positiveDecimal(height)
}

func cutMarkupSpace(b []byte) (before, after []byte) {
	for i, c := range b {
		if isMarkupSpace(c) {
			return b[:i], b[i:]
		}
	}
	return b, nil
}

// positiveDecimal reports whether strconv.ParseInt parses b as a positive
// int64 in base 10.
func positiveDecimal(b []byte) bool {
	if len(b) > 0 && b[0] == '+' {
		b = b[1:]
	}
	if len(b) == 0 {
		return false
	}
	var n uint64
	for _, c := range b {
		if c < '0' || c > '9' {
			return false
		}
		if n > (1<<63-1-uint64(c-'0'))/10 {
			return false
		}
		n = n*10 + uint64(c-'0')
	}
	return n > 0
}

// arbitraryMap matches a PAM header with WIDTH, HEIGHT, DEPTH, and MAXVAL
// lines before ENDHDR in its first 128 lines.
func arbitraryMap(b []byte) bool {
	if !hasPrefix(b, "P7\n") {
		return false
	}
	var width, height, depth, maxval bool
	for range 128 {
		var line []byte
		line, b = nextLine(b)
		switch {
		case len(line) == 0 || line[0] == '#':
			if len(b) == 0 {
				return false
			}
		case hasPrefix(line, "WIDTH "):
			width = true
		case hasPrefix(line, "HEIGHT "):
			height = true
		case hasPrefix(line, "DEPTH "):
			depth = true
		case hasPrefix(line, "MAXVAL "):
			maxval = true
		case hasPrefix(line, "ENDHDR"):
			return width && height && depth && maxval
		}
	}
	return false
}
