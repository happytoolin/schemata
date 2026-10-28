package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// codeRange is an inclusive range of code points.
type codeRange struct{ lo, hi rune }

// binaryFiles hold the binary properties of ECMA-262 table 68, other than Any,
// ASCII, and Assigned.
var binaryFiles = []string{
	"PropList.txt",
	"DerivedCoreProperties.txt",
	"DerivedBinaryProperties.txt",
	"DerivedNormalizationProps.txt",
	"emoji-data.txt",
}

// ucdLine is one data line of a UCD file: a code point range and the other
// fields.
type ucdLine struct {
	r      codeRange
	fields []string
}

// readUCD reads the data lines of a UCD file, after it checks that the file is
// for the Unicode version.
func readUCD(dir, name, version string) ([]ucdLine, error) {
	src, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	text := string(src)
	// emoji-data.txt has a "# Version: 17.0" line instead of the file name.
	if !strings.HasPrefix(text, "# "+strings.TrimSuffix(name, ".txt")+"-"+version+".txt\n") &&
		!strings.Contains(text, "\n# Version: "+strings.TrimSuffix(version, ".0")+"\n") {
		return nil, fmt.Errorf("%s: not Unicode %s", name, version)
	}
	var lines []ucdLine
	for line := range strings.Lines(text) {
		line, _, _ = strings.Cut(line, "#")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, ";")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		lo, hi, _ := strings.Cut(fields[0], "..")
		if hi == "" {
			hi = lo
		}
		a, err := strconv.ParseUint(lo, 16, 32)
		if err != nil {
			return nil, fmt.Errorf("%s: %q: %w", name, line, err)
		}
		b, err := strconv.ParseUint(hi, 16, 32)
		if err != nil {
			return nil, fmt.Errorf("%s: %q: %w", name, line, err)
		}
		lines = append(lines, ucdLine{codeRange{rune(a), rune(b)}, fields[1:]})
	}
	return lines, nil
}

// normalize sorts ranges and merges the ranges that overlap or touch.
func normalize(ranges []codeRange) []codeRange {
	slices.SortFunc(ranges, func(a, b codeRange) int { return int(a.lo - b.lo) })
	var out []codeRange
	for _, r := range ranges {
		if n := len(out); n > 0 && r.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, r.hi)
			continue
		}
		out = append(out, r)
	}
	return out
}

// binaryProperties reads the binary properties of the binaryFiles. A line with
// one field after the range sets a binary property.
func binaryProperties(dir, version string) (map[string][]codeRange, error) {
	properties := map[string][]codeRange{}
	source := map[string]string{}
	for _, name := range binaryFiles {
		lines, err := readUCD(dir, name, version)
		if err != nil {
			return nil, err
		}
		for _, line := range lines {
			if len(line.fields) != 1 {
				continue
			}
			property := line.fields[0]
			if file, ok := source[property]; ok && file != name {
				return nil, fmt.Errorf("property %s is in %s and %s", property, file, name)
			}
			source[property] = name
			properties[property] = append(properties[property], line.r)
		}
	}
	for name, ranges := range properties {
		properties[name] = normalize(ranges)
	}
	return properties, nil
}

// scriptExtension is one range of ScriptExtensions.txt and its scripts, by
// long name.
type scriptExtension struct {
	r       codeRange
	scripts []string
}

// scriptExtensions reads ScriptExtensions.txt in code point order. Long maps
// a short script name to the long name.
func scriptExtensions(dir, version string, long map[string]string) ([]scriptExtension, error) {
	lines, err := readUCD(dir, "ScriptExtensions.txt", version)
	if err != nil {
		return nil, err
	}
	var out []scriptExtension
	for _, line := range lines {
		if len(line.fields) != 1 {
			return nil, fmt.Errorf("ScriptExtensions.txt: range %X: %d fields", line.r.lo, len(line.fields))
		}
		var scripts []string
		for short := range strings.FieldsSeq(line.fields[0]) {
			name, ok := long[short]
			if !ok {
				return nil, fmt.Errorf("ScriptExtensions.txt: unknown script %s", short)
			}
			scripts = append(scripts, name)
		}
		slices.Sort(scripts)
		out = append(out, scriptExtension{line.r, scripts})
	}
	slices.SortFunc(out, func(a, b scriptExtension) int { return int(a.r.lo - b.r.lo) })
	merged := out[:0]
	for _, e := range out {
		if n := len(merged); n > 0 && merged[n-1].r.hi >= e.r.lo {
			return nil, fmt.Errorf("ScriptExtensions.txt: range %X overlaps", e.r.lo)
		}
		if n := len(merged); n > 0 && merged[n-1].r.hi+1 == e.r.lo && slices.Equal(merged[n-1].scripts, e.scripts) {
			merged[n-1].r.hi = e.r.hi
			continue
		}
		merged = append(merged, e)
	}
	return merged, nil
}

// appendRanges appends the encoding that decodeRanges reads: for each
// range, the gap after the previous range and the length minus one, as
// unsigned varints.
func appendRanges(dst []byte, ranges []codeRange) []byte {
	next := rune(0)
	for _, r := range ranges {
		dst = binary.AppendUvarint(dst, uint64(r.lo-next))
		dst = binary.AppendUvarint(dst, uint64(r.hi-r.lo))
		next = r.hi + 1
	}
	return dst
}

// writeData writes data as a Go string expression.
func writeData(b *bytes.Buffer, data []byte) {
	if len(data) == 0 {
		b.WriteString(`""`)
		return
	}
	for len(data) > 0 {
		n := min(len(data), 48)
		fmt.Fprintf(b, "%q", data[:n])
		if data = data[n:]; len(data) > 0 {
			b.WriteString(" +\n\t\t")
		}
	}
}

// writeRanges writes the code point tables: one encoded range list for each
// binary property, and the script extensions.
func writeRanges(b *bytes.Buffer, binaryNames []alias, properties map[string][]codeRange, extensions []scriptExtension) (int, error) {
	size := 0
	b.WriteString("\n// binaryRanges returns the code points of a binary property of ECMA-262\n" +
		"// table 68, by canonical name, in the encoding that decodeRanges reads. It\n" +
		"// returns \"\" for Any, ASCII, and Assigned, which the runtime derives.\n" +
		"func binaryRanges(name string) string {\n\tswitch name {\n")
	var names []string
	for _, a := range binaryNames {
		if !slices.Contains(names, a.canonical) {
			names = append(names, a.canonical)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if name == "Any" || name == "ASCII" || name == "Assigned" {
			continue
		}
		ranges, ok := properties[name]
		if !ok {
			return 0, fmt.Errorf("binary property %s is in no file of %v", name, binaryFiles)
		}
		data := appendRanges(nil, ranges)
		size += len(data)
		fmt.Fprintf(b, "\tcase %q:\n\t\treturn ", name)
		writeData(b, data)
		b.WriteString("\n")
	}
	b.WriteString("\t}\n\treturn \"\"\n}\n")
	n, err := writeScriptExtensions(b, extensions)
	if err != nil {
		return 0, err
	}
	return size + n, nil
}

// writeScriptExtensions writes the scripts of the script extensions and their
// encoded ranges. It returns the size of the encoded ranges.
func writeScriptExtensions(b *bytes.Buffer, extensions []scriptExtension) (int, error) {
	var scripts []string
	for _, e := range extensions {
		for _, s := range e.scripts {
			if !slices.Contains(scripts, s) {
				scripts = append(scripts, s)
			}
		}
	}
	slices.Sort(scripts)
	if len(scripts) > 127 {
		return 0, fmt.Errorf("%d scripts in ScriptExtensions.txt; the encoding holds 127", len(scripts))
	}
	var data []byte
	next := rune(0)
	for _, e := range extensions {
		data = binary.AppendUvarint(data, uint64(e.r.lo-next))
		data = binary.AppendUvarint(data, uint64(e.r.hi-e.r.lo))
		next = e.r.hi + 1
		data = append(data, byte(len(e.scripts)))
		for _, s := range e.scripts {
			data = append(data, byte(slices.Index(scripts, s)))
		}
	}
	b.WriteString("\n// extensionScripts are the scripts of scriptExtensions, by long name.\n" +
		"var extensionScripts = [...]string{")
	for i, s := range scripts {
		if i%6 == 0 {
			b.WriteString("\n\t")
		} else {
			b.WriteString(" ")
		}
		fmt.Fprintf(b, "%q,", s)
	}
	b.WriteString("\n}\n\n// scriptExtensions lists the ranges of ScriptExtensions.txt in code point\n" +
		"// order. Each range has the gap after the previous range and the length minus\n" +
		"// one as unsigned varints, then a count byte and an extensionScripts index\n" +
		"// byte for each script. Every other code point has only its Script value.\n" +
		"const scriptExtensions = ")
	writeData(b, data)
	b.WriteString("\n")
	return len(data), nil
}
