// Package regexdfa runs a regular expression as a table of states.
//
// Compile builds the table from the program that regexp/syntax compiles for
// the expression, so the package has no grammar of its own. It reads text as
// regexp does: a byte under 0x80 is one rune, and an invalid UTF-8 byte is
// U+FFFD with width 1. MatchString then gives the regexp result in time linear
// in the text, whatever the expression, and it does not allocate.
//
// Compile fails for an expression that the table cannot express. The caller
// uses regexp for those.
package regexdfa

import (
	"encoding/binary"
	"errors"
	"regexp/syntax"
	"slices"
	"unicode"
	"unicode/utf8"
)

// ErrUnsupported reports an expression that is not anchored at its start, that
// has an empty-width check other than ^ and $, or whose table needs too many
// states or too much work to build.
var ErrUnsupported = errors.New("regexdfa: unsupported expression")

// DFA is an immutable matcher, safe for concurrent use.
//
// Runes that act the same in each instruction share one class. Class 0 is for
// runes that no instruction accepts. State 0 is dead. A state in trans is the
// state number times the class count, so a step adds the class to the state.
type DFA struct {
	class   [256]uint8 // Class of each ASCII byte. Other bytes have class 0.
	runeEnd []rune     // Last rune of each interval from 0x80, in order.
	runeCl  []uint8    // Class of each interval.
	classes uint32
	start   uint32
	trans   []uint32
	accept  []bool // By state number.
}

// Compile returns the DFA of expr, with at most maxStates states and at most
// maxWork units of work to build. A unit is one rune of a class to sort, one
// test of a rune against an instruction, or one instruction to step. A parse
// error is the error of regexp/syntax.
func Compile(expr string, maxStates, maxWork int) (*DFA, error) {
	re, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return nil, err
	}
	prog, err := syntax.Compile(re.Simplify())
	if err != nil {
		return nil, err
	}
	insts, err := checkProgram(prog)
	if err != nil {
		return nil, err
	}
	// A repeat copies its classes into each copy of its instructions, so a
	// short expression can have many runes and many instructions.
	work := 0
	for _, in := range insts {
		work += len(in.Rune)
	}
	if work > maxWork {
		return nil, ErrUnsupported
	}
	cuts := cutPoints(insts)
	if work += len(cuts) * len(insts); work > maxWork {
		return nil, ErrUnsupported
	}
	d := &DFA{}
	reps, err := d.buildClasses(insts, cuts)
	if err != nil {
		return nil, err
	}
	b := builder{prog: prog, reps: reps, maxStates: maxStates, work: maxWork - work, seen: make([]uint32, len(prog.Inst)), ids: map[string]uint32{}}
	if err := b.build(); err != nil {
		return nil, err
	}
	d.classes = uint32(len(reps))
	d.accept = b.accept
	d.start = b.first * d.classes
	d.trans = make([]uint32, len(b.next))
	for i, to := range b.next {
		d.trans[i] = to * d.classes
	}
	return d, nil
}

// MatchString reports whether regexp finds a match of the expression in s.
func (d *DFA) MatchString(s string) bool {
	state := d.start
	trans, class := d.trans, &d.class
	for i := 0; i < len(s); {
		c := s[i]
		next := trans[state+uint32(class[c])]
		if next != 0 {
			state = next
			i++
			continue
		}
		if c < utf8.RuneSelf {
			return false
		}
		r, width := utf8.DecodeRuneInString(s[i:])
		if state = trans[state+d.runeClass(r)]; state == 0 {
			return false
		}
		i += width
	}
	return d.accept[state/d.classes]
}

// runeClass returns the class of a rune from 0x80.
func (d *DFA) runeClass(r rune) uint32 {
	i, _ := slices.BinarySearch(d.runeEnd, r)
	return uint32(d.runeCl[i])
}

// checkProgram returns the instructions of prog that read a rune. The program
// must start with ^, and its empty-width checks must be ^ or $.
func checkProgram(prog *syntax.Prog) ([]*syntax.Inst, error) {
	if in := prog.Inst[prog.Start]; in.Op != syntax.InstEmptyWidth || syntax.EmptyOp(in.Arg)&syntax.EmptyBeginText == 0 {
		return nil, ErrUnsupported
	}
	var insts []*syntax.Inst
	for i := range prog.Inst {
		in := &prog.Inst[i]
		switch in.Op {
		case syntax.InstEmptyWidth:
			if syntax.EmptyOp(in.Arg)&^(syntax.EmptyBeginText|syntax.EmptyEndText) != 0 {
				return nil, ErrUnsupported
			}
		case syntax.InstRune, syntax.InstRune1, syntax.InstRuneAny, syntax.InstRuneAnyNotNL:
			insts = append(insts, in)
		default:
		}
	}
	return insts, nil
}

// cutPoints returns the sorted runes where some instruction can change its
// result. The runes between two cut points act the same.
func cutPoints(insts []*syntax.Inst) []rune {
	cuts := []rune{0, utf8.RuneSelf}
	for _, in := range insts {
		if len(in.Rune) == 1 {
			r := in.Rune[0]
			cuts = append(cuts, r, r+1)
			if syntax.Flags(in.Arg)&syntax.FoldCase != 0 {
				for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
					cuts = append(cuts, f, f+1)
				}
			}
			continue
		}
		for i := 0; i+1 < len(in.Rune); i += 2 {
			cuts = append(cuts, in.Rune[i], in.Rune[i+1]+1)
		}
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	if cuts[len(cuts)-1] > unicode.MaxRune {
		cuts = cuts[:len(cuts)-1]
	}
	return cuts
}

// buildClasses fills the class tables from the cut points of insts, and
// returns one rune of each class.
func (d *DFA) buildClasses(insts []*syntax.Inst, cuts []rune) ([]rune, error) {
	reps := []rune{0}
	ids := map[string]uint8{}
	signature := make([]byte, len(insts))
	for k, lo := range cuts {
		accepted := false
		for i, in := range insts {
			signature[i] = 0
			if in.MatchRune(lo) {
				signature[i], accepted = 1, true
			}
		}
		var class uint8
		if accepted {
			id, ok := ids[string(signature)]
			if !ok {
				if len(reps) > 255 {
					return nil, ErrUnsupported
				}
				id = uint8(len(reps))
				ids[string(signature)] = id
				reps = append(reps, lo)
			}
			class = id
		}
		end := rune(unicode.MaxRune)
		if k+1 < len(cuts) {
			end = cuts[k+1] - 1
		}
		d.setClass(lo, end, class)
	}
	return reps, nil
}

// setClass records the class of the runes lo to end, which are all under 0x80
// or all from 0x80.
func (d *DFA) setClass(lo, end rune, class uint8) {
	if lo < utf8.RuneSelf {
		for c := lo; c <= end; c++ {
			d.class[c] = class
		}
		return
	}
	if n := len(d.runeCl); n > 0 && d.runeCl[n-1] == class {
		d.runeEnd[n-1] = end
		return
	}
	d.runeEnd = append(d.runeEnd, end)
	d.runeCl = append(d.runeCl, class)
}

// A dfaState is a set of waiting rune instructions. An accepting-all state has
// a thread that matched before the end of the text, so any rest of the text
// matches.
type dfaState struct {
	pcs []uint32
	all bool
}

// builder runs the subset construction. State numbers here are not yet
// multiplied by the class count.
type builder struct {
	prog      *syntax.Prog
	reps      []rune
	maxStates int
	work      int // The rest of the work units.

	seen  []uint32 // The generation that last visited each instruction.
	gen   uint32
	stack []uint32
	ids   map[string]uint32
	key   []byte

	states []dfaState
	accept []bool
	next   []uint32 // len(reps) entries for each state.
	first  uint32
}

func (b *builder) build() error {
	b.states = []dfaState{{}}
	b.accept = []bool{false}
	b.next = make([]uint32, len(b.reps))
	var err error
	if b.first, err = b.add([]uint32{uint32(b.prog.Start)}, true); err != nil {
		return err
	}
	var seeds []uint32
	for i := 1; i < len(b.states); i++ {
		for class := range b.reps {
			if b.work -= len(b.states[i].pcs); b.work < 0 {
				return ErrUnsupported
			}
			seeds = b.step(seeds[:0], b.states[i], class)
			to := uint32(i)
			if !b.states[i].all {
				if to, err = b.add(seeds, false); err != nil {
					return err
				}
			}
			b.next[i*len(b.reps)+class] = to
		}
	}
	return nil
}

// step appends the targets of the instructions of s that accept class.
func (b *builder) step(seeds []uint32, s dfaState, class int) []uint32 {
	if class == 0 {
		return seeds
	}
	for _, pc := range s.pcs {
		if in := &b.prog.Inst[pc]; in.MatchRune(b.reps[class]) {
			seeds = append(seeds, in.Out)
		}
	}
	return seeds
}

// closure follows the instructions that read no rune from seeds. It appends the
// rune instructions that it reaches to set, in order, and reports whether it
// reached a match. begin and end report the position in the text.
func (b *builder) closure(seeds []uint32, begin, end bool, set []uint32) (pcs []uint32, match bool) {
	b.gen++
	b.stack = append(b.stack[:0], seeds...)
	for len(b.stack) > 0 {
		pc := b.stack[len(b.stack)-1]
		b.stack = b.stack[:len(b.stack)-1]
		if b.seen[pc] == b.gen {
			continue
		}
		b.seen[pc] = b.gen
		in := &b.prog.Inst[pc]
		switch in.Op {
		case syntax.InstAlt, syntax.InstAltMatch:
			b.stack = append(b.stack, in.Out, in.Arg)
		case syntax.InstCapture, syntax.InstNop:
			b.stack = append(b.stack, in.Out)
		case syntax.InstEmptyWidth:
			op := syntax.EmptyOp(in.Arg)
			if (op&syntax.EmptyBeginText == 0 || begin) && (op&syntax.EmptyEndText == 0 || end) {
				b.stack = append(b.stack, in.Out)
			}
		case syntax.InstMatch:
			match = true
		case syntax.InstFail:
		default:
			set = append(set, pc)
		}
	}
	slices.Sort(set)
	return set, match
}

// add returns the number of the state that seeds reach, and creates it when it
// is new. State 0 means that no thread lives.
func (b *builder) add(seeds []uint32, begin bool) (uint32, error) {
	set, midMatch := b.closure(seeds, begin, false, nil)
	_, endMatch := b.closure(seeds, begin, true, nil)
	if !midMatch && !endMatch && len(set) == 0 {
		return 0, nil
	}
	if midMatch {
		set = nil
	}
	b.key = b.key[:0]
	switch {
	case midMatch:
		b.key = append(b.key, 1)
	case endMatch:
		b.key = append(b.key, 2)
	default:
		b.key = append(b.key, 0)
	}
	for _, pc := range set {
		b.key = binary.AppendUvarint(b.key, uint64(pc))
	}
	if id, ok := b.ids[string(b.key)]; ok {
		return id, nil
	}
	if len(b.states) >= b.maxStates {
		return 0, ErrUnsupported
	}
	id := uint32(len(b.states))
	b.ids[string(b.key)] = id
	b.states = append(b.states, dfaState{pcs: set, all: midMatch})
	b.accept = append(b.accept, midMatch || endMatch)
	b.next = append(b.next, make([]uint32, len(b.reps))...)
	return id, nil
}
