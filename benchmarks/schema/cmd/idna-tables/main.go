//go:generate go run . -output ../../../../internal/idna/tables.go

// Command idna-tables writes internal/idna/tables.go of the Velo runtime from
// the Unicode data files in testdata/unicode. The tables give the IDNA2008
// derived property of RFC 5892, the Bidi classes, joining types, scripts, and
// marks that the rules of RFC 5892 and RFC 5893 read, the combining classes
// and canonical compositions of NFC, and the nontransitional UTS 46 mapping.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// unicodeVersion is the version of every file in testdata/unicode.
const unicodeVersion = "17.0.0"

const maxRune = 0x10FFFF

func main() {
	output := flag.String("output", "", "file to write")
	data := flag.String("data", "../../testdata/unicode", "directory of the Unicode data files")
	flag.Parse()
	u, err := load(*data)
	if err != nil {
		log.Fatal(err)
	}
	src, err := generate(u)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*output, src, 0o644); err != nil {
		log.Fatal(err)
	}
}

// Derived property values of RFC 5892 section 2.
type property uint8

const (
	unassigned property = iota
	disallowed
	pValid
	contextJ
	contextO
)

func (p property) String() string {
	return [...]string{"UNASSIGNED", "DISALLOWED", "PVALID", "CONTEXTJ", "CONTEXTO"}[p]
}

// ucd holds the Unicode properties that the tables need.
type ucd struct {
	category      []string // General_Category; "Cn" when unassigned.
	combining     []uint8  // Canonical_Combining_Class.
	bidi          []string // Bidi_Class of assigned code points.
	decomposition map[rune][]rune
	whiteSpace    []bool
	noncharacter  []bool
	joinControl   []bool
	ignorable     []bool // Default_Ignorable_Code_Point.
	exclusion     []bool // Full_Composition_Exclusion.
	nfcQuickCheck []bool // NFC_Quick_Check is No or Maybe.
	unstable      []bool // NFKC_Casefold changes the code point.
	hangul        []string
	blocks        map[string][2]rune
	script        []string
	joining       []string
	uts46         []string // Status in the UTS 46 mapping table.
	mapping       map[rune][]rune
}

func load(dir string) (*ucd, error) {
	u := newUCD()
	if err := u.unicodeData(dir); err != nil {
		return nil, err
	}
	if err := u.binaryProperties(dir); err != nil {
		return nil, err
	}
	if err := u.propertyValues(dir); err != nil {
		return nil, err
	}
	if err := u.blockRanges(dir); err != nil {
		return nil, err
	}
	if err := u.idnaMapping(dir); err != nil {
		return nil, err
	}
	return u, nil
}

// newUCD returns a ucd for every code point, before it reads any file. Each
// code point is unassigned (Cn) and non-joining (U).
func newUCD() *ucd {
	n := maxRune + 1
	u := &ucd{
		category:      make([]string, n),
		combining:     make([]uint8, n),
		bidi:          make([]string, n),
		decomposition: map[rune][]rune{},
		whiteSpace:    make([]bool, n),
		noncharacter:  make([]bool, n),
		joinControl:   make([]bool, n),
		ignorable:     make([]bool, n),
		exclusion:     make([]bool, n),
		nfcQuickCheck: make([]bool, n),
		unstable:      make([]bool, n),
		hangul:        make([]string, n),
		blocks:        map[string][2]rune{},
		script:        make([]string, n),
		joining:       make([]string, n),
		uts46:         make([]string, n),
		mapping:       map[rune][]rune{},
	}
	for i := range u.category {
		u.category[i] = "Cn"
		u.joining[i] = "U"
	}
	return u
}

// binaryProperties reads the binary properties that the tables need from
// PropList.txt, DerivedCoreProperties.txt, and DerivedNormalizationProps.txt,
// and the code points that NFKC_Casefold changes.
func (u *ucd) binaryProperties(dir string) error {
	sets := map[string][]bool{
		"White_Space":                  u.whiteSpace,
		"Noncharacter_Code_Point":      u.noncharacter,
		"Join_Control":                 u.joinControl,
		"Default_Ignorable_Code_Point": u.ignorable,
		"Full_Composition_Exclusion":   u.exclusion,
	}
	set := func(lo, hi rune, f []string) error { //nolint:unparam // parse needs this signature.
		if s, ok := sets[f[0]]; ok {
			for r := lo; r <= hi; r++ {
				s[r] = true
			}
		}
		return nil
	}
	for _, name := range []string{"PropList.txt", "DerivedCoreProperties.txt"} {
		if err := parse(dir, name, set); err != nil {
			return err
		}
	}
	return parse(dir, "DerivedNormalizationProps.txt", func(lo, hi rune, f []string) error {
		if err := u.normalizationProperty(lo, hi, f); err != nil {
			return err
		}
		return set(lo, hi, f)
	})
}

// normalizationProperty reads the NFC_QC or NFKC_CF value of the code points
// lo to hi from a line of DerivedNormalizationProps.txt.
func (u *ucd) normalizationProperty(lo, hi rune, f []string) error {
	switch f[0] {
	case "NFC_QC":
		// The file lists only the code points whose value is No or Maybe.
		for r := lo; r <= hi; r++ {
			u.nfcQuickCheck[r] = true
		}
	case "NFKC_CF":
		// The file lists only the code points that NFKC_Casefold changes.
		for r := lo; r <= hi; r++ {
			if len(f) > 1 && f[1] == fmt.Sprintf("%04X", r) {
				return fmt.Errorf("NFKC_CF of %04X is the code point", r)
			}
			u.unstable[r] = true
		}
	}
	return nil
}

// propertyValues reads the Hangul syllable type, the script, and the joining
// type of each code point.
func (u *ucd) propertyValues(dir string) error {
	values := []struct {
		file string
		dst  []string
	}{
		{"HangulSyllableType.txt", u.hangul},
		{"Scripts.txt", u.script},
		{"DerivedJoiningType.txt", u.joining},
	}
	for _, v := range values {
		err := parse(dir, v.file, func(lo, hi rune, f []string) error {
			for r := lo; r <= hi; r++ {
				v.dst[r] = f[0]
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// blockRanges reads the first and last code point of each block.
func (u *ucd) blockRanges(dir string) error {
	return parse(dir, "Blocks.txt", func(lo, hi rune, f []string) error {
		u.blocks[f[0]] = [2]rune{lo, hi}
		return nil
	})
}

// idnaMapping reads the UTS 46 status and mapping target of each code point.
// Each code point must have a status.
func (u *ucd) idnaMapping(dir string) error {
	err := parse(dir, "IdnaMappingTable.txt", func(lo, hi rune, f []string) error {
		var target []rune
		if len(f) > 1 && f[1] != "" {
			var err error
			if target, err = codePoints(f[1]); err != nil {
				return err
			}
		}
		for r := lo; r <= hi; r++ {
			u.uts46[r] = f[0]
			if target != nil {
				u.mapping[r] = target
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for r, s := range u.uts46 {
		if s == "" {
			return fmt.Errorf("IdnaMappingTable.txt has no status for %04X", r)
		}
	}
	return nil
}

// codePoints returns the hexadecimal code points in s, which spaces separate.
func codePoints(s string) ([]rune, error) {
	var out []rune
	for field := range strings.FieldsSeq(s) {
		r, err := strconv.ParseUint(field, 16, 32)
		if err != nil {
			return nil, err
		}
		out = append(out, rune(r))
	}
	return out, nil
}

// unicodeData reads the general category, combining class, Bidi class, and
// canonical decomposition of each assigned code point.
func (u *ucd) unicodeData(dir string) error {
	var first rune = -1
	return lines(dir, "UnicodeData.txt", func(line string) error {
		f := strings.Split(line, ";")
		if len(f) != 15 {
			return fmt.Errorf("UnicodeData.txt: %q has %d fields", line, len(f))
		}
		cp, err := strconv.ParseUint(f[0], 16, 32)
		if err != nil {
			return err
		}
		lo, hi := rune(cp), rune(cp)
		switch {
		case strings.HasSuffix(f[1], ", First>"):
			first = lo
			return nil
		case strings.HasSuffix(f[1], ", Last>"):
			if first < 0 {
				return fmt.Errorf("UnicodeData.txt: %s has no first line", f[1])
			}
			lo, first = first, -1
		}
		ccc, err := strconv.ParseUint(f[3], 10, 8)
		if err != nil {
			return err
		}
		decomposition, err := canonicalDecomposition(f[5])
		if err != nil {
			return err
		}
		for r := lo; r <= hi; r++ {
			u.category[r] = f[2]
			u.combining[r] = uint8(ccc)
			u.bidi[r] = f[4]
			if decomposition != nil {
				u.decomposition[r] = decomposition
			}
		}
		return nil
	})
}

// canonicalDecomposition returns the code points of a decomposition field of
// UnicodeData.txt. It returns nil for an empty field and for a compatibility
// decomposition, which starts with a tag such as "<compat>".
func canonicalDecomposition(field string) ([]rune, error) {
	if field == "" || strings.HasPrefix(field, "<") {
		return nil, nil
	}
	return codePoints(field)
}

// parse calls fn for each data line of a file with a code point or range in
// the first field.
func parse(dir, name string, fn func(lo, hi rune, fields []string) error) error {
	return lines(dir, name, func(line string) error {
		line, _, _ = strings.Cut(line, "#")
		if strings.TrimSpace(line) == "" {
			return nil
		}
		fields := strings.Split(line, ";")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		first, last, isRange := strings.Cut(fields[0], "..")
		if !isRange {
			last = first
		}
		lo, err := strconv.ParseUint(first, 16, 32)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		hi, err := strconv.ParseUint(last, 16, 32)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if lo > hi || hi > maxRune || len(fields) < 2 {
			return fmt.Errorf("%s: bad line %q", name, line)
		}
		return fn(rune(lo), rune(hi), fields[1:])
	})
}

// lines calls fn for each line of the compressed file name in dir.
func lines(dir, name string, fn func(string) error) error {
	f, err := os.Open(filepath.Join(dir, name+".gz"))
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	sc := bufio.NewScanner(zr)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		if err := fn(sc.Text()); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// exceptions is the Exceptions table (F) of RFC 5892 section 2.6. The
// BackwardCompatible table (G) of section 2.7 is empty.
var exceptions = map[rune]property{
	0x00DF: pValid, 0x03C2: pValid, 0x06FD: pValid, 0x06FE: pValid, 0x0F0B: pValid, 0x3007: pValid,
	0x00B7: contextO, 0x0375: contextO, 0x05F3: contextO, 0x05F4: contextO, 0x30FB: contextO,
	0x0660: contextO, 0x0661: contextO, 0x0662: contextO, 0x0663: contextO, 0x0664: contextO,
	0x0665: contextO, 0x0666: contextO, 0x0667: contextO, 0x0668: contextO, 0x0669: contextO,
	0x06F0: contextO, 0x06F1: contextO, 0x06F2: contextO, 0x06F3: contextO, 0x06F4: contextO,
	0x06F5: contextO, 0x06F6: contextO, 0x06F7: contextO, 0x06F8: contextO, 0x06F9: contextO,
	0x0640: disallowed, 0x07FA: disallowed, 0x302E: disallowed, 0x302F: disallowed,
	0x3031: disallowed, 0x3032: disallowed, 0x3033: disallowed, 0x3034: disallowed,
	0x3035: disallowed, 0x303B: disallowed,
}

// ignorableBlocks are the blocks of the IgnorableBlocks category (D) of RFC
// 5892 section 2.4.
var ignorableBlocks = []string{
	"Combining Diacritical Marks for Symbols",
	"Musical Symbols",
	"Ancient Greek Musical Notation",
}

// derived returns the derived property of each code point, as the
// algorithm of RFC 5892 section 3 computes it.
func (u *ucd) derived() ([]property, error) {
	ignorable := make([]bool, maxRune+1)
	for _, name := range ignorableBlocks {
		b, ok := u.blocks[name]
		if !ok {
			return nil, fmt.Errorf("no block %q in Blocks.txt", name)
		}
		for r := b[0]; r <= b[1]; r++ {
			ignorable[r] = true
		}
	}
	out := make([]property, maxRune+1)
	for r := range rune(maxRune + 1) {
		out[r] = u.property(r, ignorable[r])
	}
	return out, nil
}

func (u *ucd) property(r rune, ignorableBlock bool) property {
	if p, ok := exceptions[r]; ok {
		return p
	}
	switch c := u.category[r]; {
	case c == "Cn" && !u.noncharacter[r]:
		return unassigned
	case r == '-' || '0' <= r && r <= '9' || 'a' <= r && r <= 'z':
		return pValid
	case u.joinControl[r]:
		return contextJ
	case u.unstable[r]:
		return disallowed
	case u.ignorable[r] || u.whiteSpace[r] || u.noncharacter[r]:
		return disallowed
	case ignorableBlock:
		return disallowed
	case u.hangul[r] == "L" || u.hangul[r] == "V" || u.hangul[r] == "T":
		return disallowed
	case slices.Contains([]string{"Ll", "Lu", "Lo", "Nd", "Lm", "Mn", "Mc"}, c):
		return pValid
	}
	return disallowed
}

// The runtime names of the property fields, in value order.
var (
	bidiClasses = []string{"L", "R", "AL", "AN", "EN", "ES", "CS", "ET", "ON", "BN", "NSM", "Other"}
	joinTypes   = []string{"U", "L", "R", "D", "T"}
	scripts     = []string{"Other", "Greek", "Hebrew", "Hiragana", "Katakana", "Han"}
)

// contexts are the CONTEXTJ and CONTEXTO code points that the runtime rules
// of RFC 5892 Appendix A cover.
var contexts = map[rune]property{0x200C: contextJ, 0x200D: contextJ}

func init() {
	for r, p := range exceptions {
		if p == contextO {
			contexts[r] = p
		}
	}
}

// kept reports whether the UTS 46 mapping keeps r. Only such code points
// reach normalization.
func (u *ucd) kept(r rune) bool { return u.uts46[r] != "mapped" && u.uts46[r] != "ignored" }

func generate(u *ucd) ([]byte, error) {
	derived, err := u.derived()
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString("// Code generated by benchmarks/schema/cmd/idna-tables. DO NOT EDIT.\n")
	fmt.Fprintf(&out, "// Source: the Unicode %s data files.\n\npackage idna\n", unicodeVersion)
	out.WriteString(`
// Fields of an properties value. The class is invalid for a
// DISALLOWED or UNASSIGNED code point; then the other fields are zero.
const (
	classMask   = 0x3
	bidiShift   = 2
	bidiMask    = 0xf
	joinShift   = 6
	joinMask    = 0x7
	mark        = 1 << 9 // General_Category M.
	scriptShift = 10
	scriptMask  = 0x7
	virama      = 1 << 13 // Canonical_Combining_Class Virama.
	nfcStarter  = 1 << 14 // NFC_Quick_Check Yes and Canonical_Combining_Class 0.
)

// Derived property classes of RFC 5892.
const (
	invalid = iota
	pValid
	contextJ
	contextO
)
`)
	enum(&out, "Bidi classes of RFC 5893. bidiOther stands for every other class.", "bidi", bidiClasses)
	enum(&out, "Joining types of RFC 5892 Appendix A.1. joinU also stands for C.", "join", joinTypes)
	enum(&out, "Scripts that RFC 5892 Appendix A reads.", "script", scripts)

	props, err := u.propertyTable(derived)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(&out, `
// A block index narrows the search of a range table to one block of
// 1<<blockShift code points. For each block below blockCount, and for
// blockCount itself, it holds the index of the last range that starts at or
// before the first code point of the block, as 2 bytes, big-endian.
const (
	blockShift = %d
	blockCount = %#x
)
`, blockShift, blockCount)
	if err := rangeTable(&out, "properties holds ranges of code points with the same properties, in\n"+
		"// code point order. Each range has 5 bytes: its first code point (3 bytes)\n"+
		"// and its value (2 bytes), both big-endian.", "properties", props, 5); err != nil {
		return nil, err
	}

	classes, err := u.combiningClassTable()
	if err != nil {
		return nil, err
	}
	if err := rangeTable(&out, "combiningClasses holds ranges of code points with the same canonical\n"+
		"// combining class. Each range has 4 bytes: its first code point (3 bytes,\n"+
		"// big-endian) and the class. The ranges are exact for each code point\n"+
		"// that the UTS 46 mapping keeps.", "combiningClasses", classes, 4); err != nil {
		return nil, err
	}

	compositions, order, longest, err := u.compositions()
	if err != nil {
		return nil, err
	}
	if err := rangeTable(&out, "compositions holds the canonical decomposition of each composite\n"+
		"// that the UTS 46 mapping keeps, in composite order. Each entry has 9\n"+
		"// bytes: the composite, the first, and the second code point, 3 bytes\n"+
		"// each, big-endian. Each such decomposition has two code points, and each\n"+
		"// composite is a primary composite.", "compositions", compositions, 9); err != nil {
		return nil, err
	}
	table(&out, "compositionOrder holds the index of each compositions entry (2\n"+
		"// bytes, big-endian) in the order of its first and second code points.", "compositionOrder", order, 2)
	fmt.Fprintf(&out, "\n// maxDecomposition is the most code points in the full canonical\n"+
		"// decomposition of a code point that the UTS 46 mapping keeps.\nconst maxDecomposition = %d\n", longest)

	mappings, targets, err := u.mappingTable(derived)
	if err != nil {
		return nil, err
	}
	enum(&out, "Kinds of an mappings value, in its top 3 bits. For Delta and Delta2,\n"+
		"// the low 21 bits hold a signed delta. For Sequence, they hold the offset\n"+
		"// (15 bits) and length (6 bits) of the UTF-8 target in mappingTargets.", "map", mappingKinds)
	if err := rangeTable(&out, "mappings holds ranges of code points with the same nontransitional\n"+
		"// UTS 46 mapping, in code point order. Each range has 6 bytes: its first\n"+
		"// code point and its value, 3 bytes each, big-endian. A Delta2 range maps\n"+
		"// only the code points at an even distance from its start, and keeps the\n"+
		"// others.", "mappings", mappings, 6); err != nil {
		return nil, err
	}
	table(&out, "mappingTargets holds the UTF-8 targets of the Sequence mappings.", "mappingTargets", targets, 16)
	return format.Source(out.Bytes())
}

// propertyTable returns the properties ranges of the derived properties. It
// checks that the runtime has a rule for each CONTEXTJ and CONTEXTO code
// point.
func (u *ucd) propertyTable(derived []property) ([]byte, error) {
	var props []byte
	prev := -1
	for r := range rune(maxRune + 1) {
		p := derived[r]
		var v int
		switch p {
		case pValid, contextJ, contextO:
			if p != pValid && contexts[r] != p {
				return nil, fmt.Errorf("%04X is %s, but the runtime has no rule for it", r, p)
			}
			var err error
			v, err = u.value(r, p)
			if err != nil {
				return nil, err
			}
		}
		if v != prev {
			props = append(props, byte(r>>16), byte(r>>8), byte(r), byte(v>>8), byte(v))
			prev = v
		}
	}
	for r, p := range contexts {
		if derived[r] != p {
			return nil, fmt.Errorf("%04X is %s, not %s", r, derived[r], p)
		}
	}
	return props, nil
}

// value returns the properties value of the valid code point r.
func (u *ucd) value(r rune, p property) (int, error) {
	class := map[property]int{pValid: 1, contextJ: 2, contextO: 3}[p]
	bidi := slices.Index(bidiClasses, u.bidi[r])
	if bidi < 0 {
		bidi = len(bidiClasses) - 1
	}
	join := slices.Index(joinTypes, u.joining[r])
	if join < 0 {
		if u.joining[r] != "C" {
			return 0, fmt.Errorf("%04X has joining type %s", r, u.joining[r])
		}
		join = 0
	}
	script := max(slices.Index(scripts, u.script[r]), 0)
	v := class | bidi<<2 | join<<6 | script<<10
	if strings.HasPrefix(u.category[r], "M") {
		v |= 1 << 9
	}
	if u.combining[r] == 9 {
		v |= 1 << 13
	}
	if u.combining[r] == 0 && !u.nfcQuickCheck[r] {
		v |= 1 << 14
	}
	return v, nil
}

// combiningClassTable returns the ranges of code points with the same
// canonical combining class, for the code points that the UTS 46 mapping
// keeps.
func (u *ucd) combiningClassTable() ([]byte, error) {
	var classes []byte
	prev := -1
	for r := range rune(maxRune + 1) {
		// A code point that the mapping replaces never reaches normalization.
		if c := int(u.combining[r]); u.kept(r) && c != prev {
			classes = append(classes, byte(r>>16), byte(r>>8), byte(r), byte(c))
			prev = c
		}
	}
	if classes[0] != 0 || classes[1] != 0 || classes[2] != 0 {
		return nil, errors.New("U+0000 is not kept")
	}
	return classes, nil
}

// compositions returns the composition table, its pair order, and the most
// code points in a full canonical decomposition, for the code points that the
// UTS 46 mapping keeps.
func (u *ucd) compositions() (table, order []byte, longest int, err error) {
	composites, err := u.composites()
	if err != nil {
		return nil, nil, 0, err
	}
	for _, r := range composites {
		d := u.decomposition[r]
		for _, c := range []rune{r, d[0], d[1]} {
			table = append(table, byte(c>>16), byte(c>>8), byte(c))
		}
	}
	index := make([]int, len(composites))
	for i := range index {
		index[i] = i
	}
	slices.SortFunc(index, func(a, b int) int {
		da, db := u.decomposition[composites[a]], u.decomposition[composites[b]]
		return cmp.Or(cmp.Compare(da[0], db[0]), cmp.Compare(da[1], db[1]))
	})
	for _, i := range index {
		order = append(order, byte(i>>8), byte(i))
	}
	longest = 3 // A Hangul syllable with a final consonant.
	for _, r := range composites {
		longest = max(longest, u.decomposedLength(r))
	}
	return table, order, longest, nil
}

// composites returns the kept code points that have a canonical
// decomposition, in code point order. Each must be a primary composite of two
// kept code points.
func (u *ucd) composites() ([]rune, error) {
	var composites []rune
	for r, d := range u.decomposition {
		if !u.kept(r) {
			continue
		}
		if len(d) != 2 || u.exclusion[r] {
			return nil, fmt.Errorf("%04X is kept, but it is not a primary composite of two code points", r)
		}
		if !u.kept(d[0]) || !u.kept(d[1]) {
			return nil, fmt.Errorf("%04X is kept, but its decomposition is not", r)
		}
		composites = append(composites, r)
	}
	// NFC of kept code points must give only kept code points.
	for r, d := range u.decomposition {
		if !u.kept(r) && len(d) == 2 && !u.exclusion[r] && u.kept(d[0]) && u.kept(d[1]) {
			return nil, fmt.Errorf("%04X composes from kept code points, but it is not kept", r)
		}
	}
	slices.Sort(composites)
	return composites, nil
}

// decomposedLength returns the number of code points in the full canonical
// decomposition of r.
func (u *ucd) decomposedLength(r rune) int {
	if d, ok := u.decomposition[r]; ok {
		return u.decomposedLength(d[0]) + u.decomposedLength(d[1])
	}
	if 0xAC00 <= r && r <= 0xD7A3 {
		if (r-0xAC00)%28 == 0 {
			return 2
		}
		return 3
	}
	return 1
}

// UTS 46 mapping kinds of an mappings value.
var mappingKinds = []string{"Keep", "Ignore", "Delta", "Delta2", "Sequence"}

const (
	mapKeep = iota
	mapIgnore
	mapDelta
	mapDelta2
	mapSequence
)

// mappingTable returns the mappings ranges and the mappingTargets
// pool for the nontransitional UTS 46 mapping. A deviation code point is
// kept. A disallowed code point is also kept: the derived property rejects
// it after NFC.
func (u *ucd) mappingTable(derived []property) (ranges, pool []byte, err error) {
	if err := u.checkStatus(derived); err != nil {
		return nil, nil, err
	}
	entries := make([]mapEntry, maxRune+1)
	for r := range rune(maxRune + 1) {
		if entries[r], err = u.uts46Entry(r, &pool); err != nil {
			return nil, nil, err
		}
	}
	return mappingRanges(entries), pool, nil
}

// checkStatus checks the UTS 46 status of the code points that IDNA2008
// allows.
func (u *ucd) checkStatus(derived []property) error {
	// Each kept code point that IDNA2008 allows is valid in UTS 46.
	for r, p := range derived {
		if p >= pValid && u.uts46[r] != "valid" && u.uts46[r] != "deviation" {
			return fmt.Errorf("%04X is %s, but UTS 46 status is %s", r, p, u.uts46[r])
		}
	}
	// NFC must not hide a disallowed code point in a valid composite.
	for r, d := range u.decomposition {
		if derived[r] >= pValid && slices.ContainsFunc(d, func(c rune) bool { return u.uts46[c] == "disallowed" }) {
			return fmt.Errorf("%04X is valid, but its decomposition has a disallowed code point", r)
		}
	}
	return nil
}

// mapEntry is the kind and payload of a mappings value.
type mapEntry struct{ kind, payload int }

// uts46Entry returns the mapping entry of r. It adds the UTF-8 target of a
// Sequence mapping to pool, unless pool already holds it.
func (u *ucd) uts46Entry(r rune, pool *[]byte) (mapEntry, error) {
	switch u.uts46[r] {
	case "valid", "deviation", "disallowed":
		return mapEntry{mapKeep, 0}, nil
	case "ignored":
		return mapEntry{mapIgnore, 0}, nil
	case "mapped":
	default:
		return mapEntry{}, fmt.Errorf("%04X has UTS 46 status %s", r, u.uts46[r])
	}
	t := u.mapping[r]
	if err := u.checkTarget(r, t); err != nil {
		return mapEntry{}, err
	}
	if len(t) == 1 {
		return mapEntry{mapDelta, int(t[0] - r)}, nil
	}
	s := string(t)
	i := bytes.Index(*pool, []byte(s))
	if i < 0 {
		i = len(*pool)
		*pool = append(*pool, s...)
	}
	if i >= 1<<15 || len(s) >= 1<<6 {
		return mapEntry{}, fmt.Errorf("%04X: the target pool is too large", r)
	}
	return mapEntry{mapSequence, i<<6 | len(s)}, nil
}

// checkTarget checks the mapping target t of r. Each code point of t must be
// valid, a full stop must be the whole target, and an ASCII code point can
// map to ASCII only from an upper-case letter to its lower case.
func (u *ucd) checkTarget(r rune, t []rune) error {
	for _, c := range t {
		if u.uts46[c] != "valid" && u.uts46[c] != "deviation" {
			return fmt.Errorf("%04X maps to %04X, which is %s", r, c, u.uts46[c])
		}
		if c == '.' && len(t) != 1 {
			return fmt.Errorf("%04X maps to a sequence with a full stop", r)
		}
		if c < 0x80 && r < 0x80 && !('A' <= r && r <= 'Z' && c == r+'a'-'A') {
			return fmt.Errorf("ASCII %04X maps to %04X", r, c)
		}
	}
	return nil
}

// mappingRanges returns the mappings ranges of the entry of each code point.
// A range holds a run of equal entries, or a run of one Delta entry that
// alternates with Keep entries. A Sequence entry has a range of its own.
func mappingRanges(entries []mapEntry) []byte {
	var ranges []byte
	keep := mapEntry{mapKeep, 0}
	for r := rune(0); r <= maxRune; {
		e := entries[r]
		next := r + 1
		switch {
		case e.kind == mapDelta && next < maxRune && entries[next] == keep && entries[next+1] == e:
			// Mapped code points that alternate with kept ones, such as
			// upper-case and lower-case letters.
			for next < maxRune && entries[next] == keep && entries[next+1] == e {
				next += 2
			}
			ranges = appendRange(ranges, r, mapEntry{mapDelta2, e.payload})
		case e.kind == mapSequence:
			ranges = appendRange(ranges, r, e)
		default:
			for next <= maxRune && entries[next] == e {
				next++
			}
			ranges = appendRange(ranges, r, e)
		}
		r = next
	}
	return ranges
}

// appendRange appends the mappings range that starts at r and has entry e.
func appendRange(ranges []byte, r rune, e mapEntry) []byte {
	v := e.kind<<21 | e.payload&(1<<21-1)
	return append(ranges, byte(r>>16), byte(r>>8), byte(r), byte(v>>16), byte(v>>8), byte(v))
}

// enum writes constants named prefix+name with the values 0, 1, and so on.
func enum(out *bytes.Buffer, doc, prefix string, names []string) {
	fmt.Fprintf(out, "\n// %s\nconst (\n", doc)
	for i, name := range names {
		if i == 0 {
			fmt.Fprintf(out, "\t%s%s = iota\n", prefix, name)
		} else {
			fmt.Fprintf(out, "\t%s%s\n", prefix, name)
		}
	}
	out.WriteString(")\n")
}

// blockShift and blockCount size the block index of each range table: one
// entry for each block of 256 code points up to U+30000, the end of plane 2.
const (
	blockShift = 8
	blockCount = 0x300
)

// blockTable writes the block index of the range table name, whose entries
// have size bytes and start with a 3-byte code point.
// rangeTable writes a table of ranges with table, and its block index.
func rangeTable(out *bytes.Buffer, doc, name string, data []byte, size int) error {
	table(out, doc, name, data, size)
	return blockTable(out, name, data, size)
}

// blockTable writes the block index of a table of ranges with entries of size
// bytes. Each entry starts with its first code point.
func blockTable(out *bytes.Buffer, name string, data []byte, size int) error {
	n := len(data) / size
	if n > 1<<16 {
		return fmt.Errorf("%s has %d ranges; a block index holds at most 65536", name, n)
	}
	var index []byte
	i := 0
	for b := range blockCount + 1 {
		start := rune(b << blockShift)
		for i+1 < n && rangeStart(data[(i+1)*size:]) <= start {
			i++
		}
		index = append(index, byte(i>>8), byte(i))
	}
	table(out, name+"Blocks is the block index of "+name+".", name+"Blocks", index, 2)
	return nil
}

// rangeStart returns the 3-byte big-endian code point at the start of b.
func rangeStart(b []byte) rune {
	return rune(b[0])<<16 | rune(b[1])<<8 | rune(b[2])
}

// table writes data as a string constant, with whole entries of size bytes
// on each line.
func table(out *bytes.Buffer, doc, name string, data []byte, size int) {
	fmt.Fprintf(out, "\n// %s\nconst %s = \"\" +\n", doc, name)
	step := max(1, 16/size) * size
	for i := 0; i < len(data); i += step {
		out.WriteString("\t\"")
		for _, b := range data[i:min(i+step, len(data))] {
			fmt.Fprintf(out, "\\x%02x", b)
		}
		out.WriteString("\" +\n")
	}
	out.WriteString("\t\"\"\n")
}
