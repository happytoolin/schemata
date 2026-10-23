package compare

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"strings"
	"testing"

	"github.com/gabriel-vasile/mimetype"
	"github.com/happytoolin/velo"
)

const svgText = `<svg xmlns="http://www.w3.org/2000/svg"></svg>`

// imageSeeds hold the leading bytes of each image type that mimetype
// detects, and inputs in which an earlier format hides an image signature.
func imageSeeds() [][]byte {
	seeds := []string{
		"/* XPM */\nstatic char *x[] = {", "8BPS\x00\x01", "\xff\xd8\xff\xe0\x00\x10JFIF\x00", "\xff\x0a\xff\x07",
		"\x00\x00\x00\x0cJXL \r\n\x87\n", "\x00\x00\x00\x0cjP  \r\n\x87\n\x00\x00\x00\x14ftypjp2 ",
		"\x00\x00\x00\x0cjP  \r\n\x87\n\x00\x00\x00\x14ftypjpx ", "\x00\x00\x00\x0cjP2 \r\n\x87\n\x00\x00\x00\x14ftypjpm ",
		"\x00\x00\x00\x0cJXS \r\n\x87\n", "GIF87a\x01\x00", "GIF89a\x01\x00", "RIFF\x24\x00\x00\x00WEBPVP8 ",
		"II*\x00\x08\x00\x00\x00", "MM\x00*\x00\x00\x00\x08", "BM\x3a\x00\x00\x00\x00\x00\x00\x00\x36\x00\x00\x00\x28\x00\x00\x00",
		"BM\x3a\x00\x00\x00\x00\x00\x00\x00\x36\x00\x00\x00\x0c\x00\x00\x00", "\x00\x00\x01\x00\x01\x00\x10\x10",
		"\x00\x00\x02\x00\x01\x00\x10\x10", "\x00\x00\x02\x00\x01\x00\x10\x00" + strings.Repeat("\x01", 13),
		"\x00\x00\x00\x1cftypavif\x00\x00\x00\x00", "\x00\x00\x00\x18ftypheic", "\x00\x00\x00\x18ftyphevx",
		"\x00\x00\x00\x18ftypmif1", "\x00\x00\x00\x18ftypmsf1", "\x00\x00\x00\x18ftypisom", "\x00\x00\x00\x14ftypqt  ",
		"AT&TFORM\x00\x00\x00\x00DJVU", "BPG\xfb", "AC1032\x00", "icns\x00\x00\x01\x00", "#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n",
		"gimp xcf v011\x00", "\x00\x00\x00\x1c\x00\x00\x00\x01\x00\x00\x00\x10\x00\x00\x00\x10\x00\x00\x00\x03GPATname",
		"\x00\x00\x00\x1c\x00\x00\x00\x02\x00\x00\x00\x10\x00\x00\x00\x10\x00\x00\x00\x01GIMPname", "II\xbc\x01",
		"  0\nSECTION\n  2\nHEADER\n", "0\r\nSECTION\r\n",
		svgText, `<?xml version="1.0"?><svg>`, `<!-- c --><svg xmlns='http://www.w3.org/2000/svg'/>`,
		" \n<svg width=1 xmlns=http://www.w3.org/2000/svg>", "<svg/xmlns = \"http://www.w3.org/2000/svg\">", "<!--x--> <svg>",
		"P1\n# c\n2 2\n0 1\n1 0\n", "P4\n 3 +2\n", "P2\n2 0\n", "P5\n3 2\n255\n", "P3\r\n1\t1\n255\n0 0 0\n", "P6\n#\n\n9223372036854775807 1\n",
		"P6\n9223372036854775808 1\n", "P7\nWIDTH 1\nHEIGHT 1\nDEPTH 3\nMAXVAL 255\nTUPLTYPE RGB\nENDHDR\n", "P7\n\n",
		// Earlier formats that hide an image signature.
		"PK\x03\x04\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00jp2 ", "%FDFjP  \r\n\x87\n\x00\x00\x00\x14ftypjp2 ",
		"\xff\xd8\xff\x00jP  \r\n\x87\n\x00\x00\x00\x14ftypjp2 ", "\x00\x00\x01\xbaftypavif", "\x00\x00\x01\x00ftypavif",
		"\x00\x00\x1a\x00ftypavif\x00\x00\x00\x00\x00\x00\x00\x00\x05", "\t\x0c\r\n" + svgText, "\x0c\r\r\n" + svgText,
		"<svgStandard Jet DB xmlns=\"http://www.w3.org/2000/svg\">",
		"Cr24\x02\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00PK\x03\x04GPAT", "Cr24\x02\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00PK\x03\x00GPAT",
		"\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00head\x00\x00\x00\x00GPAT", "\x1a\x45\xdf\xa3\x42\x82\x88webm\x00\x00\x00\x00\x00\x00\x00GPAT",
		"\x1a\x45\xdf\xa3\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00GPAT", "\x01\x00\x00\x00\x00\x00\x00\x00ftypqt  ",
		"AT&TFORM\x02\x00\x01\x00DJVU" + strings.Repeat("\x00", 18) + "LP",
	}
	out := make([][]byte, 0, len(seeds)+8)
	for _, s := range seeds {
		out = append(out, []byte(s))
	}
	// A PNG with an acTL chunk before IDAT is animated.
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	png = append(png, make([]byte, 17)...)
	out = append(out, png, append(bytes.Clone(png), "\x00\x00\x00\x08acTL"...), append(bytes.Clone(png), "\x00\x00\x00\x00IDAT"...))
	// A dBase header can carry a GIMP pattern signature.
	dbase := make([]byte, 68)
	copy(dbase, "\x03\x7b\x01\x01")
	copy(dbase[20:], "GPAT")
	out = append(out, dbase)
	// SVG text can hold MPEG audio frames, a tar checksum, or a DICOM or
	// Mobipocket signature.
	frame := append([]byte("\xff\xfb\x90\x44"), bytes.Repeat([]byte("a"), 413)...)
	out = append(out, append([]byte(svgText), bytes.Repeat(frame, 3)...))
	padded := []byte(svgText + strings.Repeat(" ", 600))
	copy(padded[128:], "DICM")
	out = append(out, padded)
	padded = []byte(svgText + strings.Repeat(" ", 600))
	copy(padded[60:], "BOOKMOBI")
	out = append(out, padded)
	padded = []byte(svgText + strings.Repeat(" ", 600))
	copy(padded[148:156], "        ")
	var sum int
	for _, c := range padded[:512] {
		sum += int(c)
	}
	copy(padded[148:], strconv.FormatInt(int64(sum), 8))
	out = append(out, padded)
	// A PNG signature followed only by a chunk length.
	length := binary.BigEndian.AppendUint32(nil, 4)
	out = append(out, append([]byte("\x89PNG\r\n\x1a\n"), length...))
	return out
}

func checkImageType(t *testing.T, data []byte) {
	t.Helper()
	want := mimetype.Detect(data).String()
	if !strings.HasPrefix(want, "image/") {
		want = ""
	}
	if got := velo.ImageType(data); got != want {
		t.Fatalf("ImageType(%q) = %q, mimetype = %q", data, got, want)
	}
}

func TestImageTypeParity(t *testing.T) {
	found := map[string]bool{}
	for _, seed := range imageSeeds() {
		checkImageType(t, seed)
		found[velo.ImageType(seed)] = true
	}
	// Every image type of mimetype has a seed.
	if len(found) != 36 {
		t.Errorf("seeds give %d image types and the empty type, want 35 and the empty type", len(found)-1)
	}
}

func FuzzImageType(f *testing.F) {
	for _, seed := range imageSeeds() {
		f.Add(seed)
	}
	f.Fuzz(checkImageType)
}
