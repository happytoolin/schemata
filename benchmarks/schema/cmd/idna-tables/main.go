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
	unstable      []bool // NFKC_Casefold changes the code point.
	hangul        []string
	blocks        map[string][2]rune
	script        []string
	joining       []string
	uts46         []string // Status in the UTS 46 mapping table.
	mapping       map[rune][]rune
}

func load(dir string) (*ucd, error) {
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
	if err := u.unicodeData(dir); err != nil {
		return nil, err
	}
	sets := map[string][]bool{
		"White_Space":                  u.whiteSpace,
		"Noncharacter_Code_Point":      u.noncharacter,
		"Join_Control":                 u.joinControl,
		"Default_Ignorable_Code_Point": u.ignorable,
		"Full_Composition_Exclusion":   u.exclusion,
	}
	set := func(lo, hi rune, f []string) error {
		if s, ok := sets[f[0]]; ok {
			for r := lo; r <= hi; r++ {
				s[r] = true
			}
		}
		return nil
	}
	for _, name := range []string{"PropList.txt", "DerivedCoreProperties.txt"} {
		if err := parse(dir, name, set); err != nil {
			return nil, err
		}
	}
	err := parse(dir, "DerivedNormalizationProps.txt", func(lo, hi rune, f []string) error {
		if f[0] == "NFKC_CF" {
			// The file lists only the code points that NFKC_Casefold changes.
			for r := lo; r <= hi; r++ {
				if len(f) > 1 && f[1] == fmt.Sprintf("%04X", r) {
					return fmt.Errorf("NFKC_CF of %04X is the code point", r)
				}
				u.unstable[r] = true
			}
		}
		return set(lo, hi, f)
	})
	if err != nil {
		return nil, err
	}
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
			return nil, err
		}
	}
	err = parse(dir, "Blocks.txt", func(lo, hi rune, f []string) error {
		u.blocks[f[0]] = [2]rune{lo, hi}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = parse(dir, "IdnaMappingTable.txt", func(lo, hi rune, f []string) error {
		var target []rune
		if len(f) > 1 && f[1] != "" {
			for field := range strings.FieldsSeq(f[1]) {
				r, err := strconv.ParseUint(field, 16, 32)
				if err != nil {
					return err
				}
				target = append(target, rune(r))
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
		return nil, err
	}
	for r, s := range u.uts46 {
		if s == "" {
			return nil, fmt.Errorf("IdnaMappingTable.txt has no status for %04X", r)
		}
	}
	return u, nil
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
		var decomposition []rune
		if f[5] != "" && !strings.HasPrefix(f[5], "<") {
			for field := range strings.FieldsSeq(f[5]) {
				r, err := strconv.ParseUint(field, 16, 32)
				if err != nil {
					return err
				}
				decomposition = append(decomposition, rune(r))
			}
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
	fmt.Fprintf(&out, "// Code generated by benchmarks/schema/cmd/idna-tables from the Unicode %s\n", unicodeVersion)
	out.WriteString("// data files. DO NOT EDIT.\n\npackage idna\n")
	out.WriteString(`
// Fields of an idnaProperties value. The class is idnaInvalid for a
// DISALLOWED or UNASSIGNED code point; then the other fields are zero.
const (
	idnaClassMask   = 0x3
	idnaBidiShift   = 2
	idnaBidiMask    = 0xf
	idnaJoinShift   = 6
	idnaJoinMask    = 0x7
	idnaMark        = 1 << 9 // General_Category M.
	idnaScriptShift = 10
	idnaScriptMask  = 0x7
	idnaVirama      = 1 << 13 // Canonical_Combining_Class Virama.
)

// Derived property classes of RFC 5892.
const (
	idnaInvalid = iota
	idnaPValid
	idnaContextJ
	idnaContextO
)
`)
	enum(&out, "Bidi classes of RFC 5893. idnaBidiOther stands for every other class.", "idnaBidi", bidiClasses)
	enum(&out, "Joining types of RFC 5892 Appendix A.1. idnaJoinU also stands for C.", "idnaJoin", joinTypes)
	enum(&out, "Scripts that RFC 5892 Appendix A reads.", "idnaScript", scripts)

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
	table(&out, "idnaProperties holds ranges of code points with the same properties, in\n"+
		"// code point order. Each range has 5 bytes: its first code point (3 bytes)\n"+
		"// and its value (2 bytes), both big-endian.", "idnaProperties", props, 5)

	var classes []byte
	prev = -1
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
	table(&out, "idnaCombiningClasses holds ranges of code points with the same canonical\n"+
		"// combining class. Each range has 4 bytes: its first code point (3 bytes,\n"+
		"// big-endian) and the class. The ranges are exact for each code point\n"+
		"// that the UTS 46 mapping keeps.", "idnaCombiningClasses", classes, 4)

	compositions, order, longest, err := u.compositions()
	if err != nil {
		return nil, err
	}
	table(&out, "idnaCompositions holds the canonical decomposition of each composite\n"+
		"// that the UTS 46 mapping keeps, in composite order. Each entry has 9\n"+
		"// bytes: the composite, the first, and the second code point, 3 bytes\n"+
		"// each, big-endian. Each such decomposition has two code points, and each\n"+
		"// composite is a primary composite.", "idnaCompositions", compositions, 9)
	table(&out, "idnaCompositionOrder holds the index of each idnaCompositions entry (2\n"+
		"// bytes, big-endian) in the order of its first and second code points.", "idnaCompositionOrder", order, 2)
	fmt.Fprintf(&out, "\n// idnaMaxDecomposition is the most code points in the full canonical\n"+
		"// decomposition of a code point that the UTS 46 mapping keeps.\nconst idnaMaxDecomposition = %d\n", longest)

	mappings, targets, err := u.mappingTable(derived)
	if err != nil {
		return nil, err
	}
	enum(&out, "Kinds of an idnaMappings value, in its top 3 bits. For Delta and Delta2,\n"+
		"// the low 21 bits hold a signed delta. For Sequence, they hold the offset\n"+
		"// (15 bits) and length (6 bits) of the UTF-8 target in idnaMappingTargets.", "idnaMap", mappingKinds)
	table(&out, "idnaMappings holds ranges of code points with the same nontransitional\n"+
		"// UTS 46 mapping, in code point order. Each range has 6 bytes: its first\n"+
		"// code point and its value, 3 bytes each, big-endian. A Delta2 range maps\n"+
		"// only the code points at an even distance from its start, and keeps the\n"+
		"// others.", "idnaMappings", mappings, 6)
	table(&out, "idnaMappingTargets holds the UTF-8 targets of the Sequence mappings.", "idnaMappingTargets", targets, 16)
	return format.Source(out.Bytes())
}

// value returns the idnaProperties value of the valid code point r.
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
	return v, nil
}

// compositions returns the composition table, its pair order, and the most
// code points in a full canonical decomposition, for the code points that the
// UTS 46 mapping keeps.
func (u *ucd) compositions() (table, order []byte, longest int, err error) {
	var composites []rune
	for r, d := range u.decomposition {
		if !u.kept(r) {
			continue
		}
		if len(d) != 2 || u.exclusion[r] {
			return nil, nil, 0, fmt.Errorf("%04X is kept, but it is not a primary composite of two code points", r)
		}
		if !u.kept(d[0]) || !u.kept(d[1]) {
			return nil, nil, 0, fmt.Errorf("%04X is kept, but its decomposition is not", r)
		}
		composites = append(composites, r)
	}
	// NFC of kept code points must give only kept code points.
	for r, d := range u.decomposition {
		if !u.kept(r) && len(d) == 2 && !u.exclusion[r] && u.kept(d[0]) && u.kept(d[1]) {
			return nil, nil, 0, fmt.Errorf("%04X composes from kept code points, but it is not kept", r)
		}
	}
	slices.Sort(composites)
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
	var full func(r rune) int
	full = func(r rune) int {
		if d, ok := u.decomposition[r]; ok {
			return full(d[0]) + full(d[1])
		}
		if 0xAC00 <= r && r <= 0xD7A3 {
			if (r-0xAC00)%28 == 0 {
				return 2
			}
			return 3
		}
		return 1
	}
	longest = 3 // A Hangul syllable with a final consonant.
	for _, r := range composites {
		longest = max(longest, full(r))
	}
	return table, order, longest, nil
}

// UTS 46 mapping kinds of an idnaMappings value.
var mappingKinds = []string{"Keep", "Ignore", "Delta", "Delta2", "Sequence"}

const (
	mapKeep = iota
	mapIgnore
	mapDelta
	mapDelta2
	mapSequence
)

// mappingTable returns the idnaMappings ranges and the idnaMappingTargets
// pool for the nontransitional UTS 46 mapping. A deviation code point is
// kept. A disallowed code point is also kept: the derived property rejects
// it after NFC.
func (u *ucd) mappingTable(derived []property) (ranges, pool []byte, err error) {
	// Each kept code point that IDNA2008 allows is valid in UTS 46.
	for r, p := range derived {
		if p >= pValid && u.uts46[r] != "valid" && u.uts46[r] != "deviation" {
			return nil, nil, fmt.Errorf("%04X is %s, but UTS 46 status is %s", r, p, u.uts46[r])
		}
	}
	// NFC must not hide a disallowed code point in a valid composite.
	for r, d := range u.decomposition {
		if derived[r] >= pValid && slices.ContainsFunc(d, func(c rune) bool { return u.uts46[c] == "disallowed" }) {
			return nil, nil, fmt.Errorf("%04X is valid, but its decomposition has a disallowed code point", r)
		}
	}
	type entry struct{ kind, payload int }
	at := func(r rune) (entry, error) {
		switch u.uts46[r] {
		case "valid", "deviation", "disallowed":
			return entry{mapKeep, 0}, nil
		case "ignored":
			return entry{mapIgnore, 0}, nil
		case "mapped":
		default:
			return entry{}, fmt.Errorf("%04X has UTS 46 status %s", r, u.uts46[r])
		}
		t := u.mapping[r]
		for _, c := range t {
			if u.uts46[c] != "valid" && u.uts46[c] != "deviation" {
				return entry{}, fmt.Errorf("%04X maps to %04X, which is %s", r, c, u.uts46[c])
			}
			if c == '.' && len(t) != 1 {
				return entry{}, fmt.Errorf("%04X maps to a sequence with a full stop", r)
			}
			if c < 0x80 && r < 0x80 && !('A' <= r && r <= 'Z' && c == r+'a'-'A') {
				return entry{}, fmt.Errorf("ASCII %04X maps to %04X", r, c)
			}
		}
		if len(t) == 1 {
			return entry{mapDelta, int(t[0] - r)}, nil
		}
		s := string(t)
		i := bytes.Index(pool, []byte(s))
		if i < 0 {
			i = len(pool)
			pool = append(pool, s...)
		}
		if i >= 1<<15 || len(s) >= 1<<6 {
			return entry{}, fmt.Errorf("%04X: the target pool is too large", r)
		}
		return entry{mapSequence, i<<6 | len(s)}, nil
	}
	entries := make([]entry, maxRune+1)
	for r := range rune(maxRune + 1) {
		if entries[r], err = at(r); err != nil {
			return nil, nil, err
		}
	}
	emit := func(r rune, e entry) {
		v := e.kind<<21 | e.payload&(1<<21-1)
		ranges = append(ranges, byte(r>>16), byte(r>>8), byte(r), byte(v>>16), byte(v>>8), byte(v))
	}
	keep := entry{mapKeep, 0}
	for r := rune(0); r <= maxRune; {
		e := entries[r]
		next := r + 1
		switch {
		case e.kind == mapDelta && next+1 <= maxRune && entries[next] == keep && entries[next+1] == e:
			// Mapped code points that alternate with kept ones, such as
			// upper-case and lower-case letters.
			for next+1 <= maxRune && entries[next] == keep && entries[next+1] == e {
				next += 2
			}
			emit(r, entry{mapDelta2, e.payload})
		case e.kind == mapSequence:
			emit(r, e)
		default:
			for next <= maxRune && entries[next] == e {
				next++
			}
			emit(r, e)
		}
		r = next
	}
	return ranges, pool, nil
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
