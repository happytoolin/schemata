package ecmaregex

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// ecmaStepLimit is the number of steps that one backtracking match can take.
// Each instruction, each backtrack, each start position, and each code point
// that a loop or a backreference reads is one step. Time grows at most
// linearly with the steps. Past the limit, the match stops, and its result is
// not known. See patternRuns.
const ecmaStepLimit = 1_000_000

// ecmaMemoryLimit is the number of bytes of backtrack state that one match can
// hold, as the 8 MiB max_mem of RE2. Past the limit, the match stops, as at
// the step limit. ecmaMachine.bytes counts the sizes on a 64-bit platform, so
// that the result is the same on each platform.
const ecmaMemoryLimit = 8 << 20

// ecmaCheckSteps is the number of steps between two checks of the memory
// limit. A step adds at most 72 bytes of state, so the state passes the limit
// by about 72 KiB at most.
const ecmaCheckSteps = 1 << 10

// Pattern is a compiled pattern: a Go regexp when RE2 can express the
// pattern, and a backtracking program otherwise. The zero value has no
// pattern.
type Pattern struct {
	source string
	re     *regexp.Regexp
	prog   *ecmaProg
}

// Match reports whether s contains a match. Limited reports that the step or
// memory limit stopped the match, and then matched is false. Only a pattern
// that RE2 cannot express can reach a limit.
func (p *Pattern) Match(s string) (matched, limited bool) {
	if p.re != nil {
		return p.re.MatchString(s), false
	}
	return p.prog.match(s, ecmaStepLimit)
}

// Source returns the text of the pattern.
func (p *Pattern) Source() string { return p.source }

// Backtracking reports whether the pattern runs on the backtracking engine,
// because RE2 cannot express it.
func (p *Pattern) Backtracking() bool { return p.prog != nil }

// compileECMAProgram compiles a pattern to a backtracking program, which runs
// each construct of ECMA-262 2025 with the u flag. It parses the pattern again
// with the translator, and reads each character set from its RE2 form.
func compileECMAProgram(pattern string) (*ecmaProg, error) {
	var out strings.Builder
	b := &ecmaBuilder{}
	b.open(ecmaGroup, "")
	p := ecmaParser{src: pattern, out: &out, b: b}
	if err := p.parse(); err != nil {
		return nil, err
	}
	prog, err := b.compile()
	if prog != nil {
		prog.source = pattern
	}
	return prog, err
}

// Node kinds of the syntax tree of a backtracking pattern.
const (
	ecmaEmpty   uint8 = iota
	ecmaChar          // One code point of a set.
	ecmaAssert        // ^, $, \b, or \B.
	ecmaBackref       // \1 or \k<name>.
	ecmaConcat        // The children in sequence.
	ecmaAlt           // The first child that leads to a match.
	ecmaGroup         // A group without a capture.
	ecmaCapture       // A capture group.
	ecmaLook          // A lookahead or lookbehind.
	ecmaRepeat        // A quantifier.
)

// ecmaNode is a node of the syntax tree.
type ecmaNode struct {
	kind     uint8
	op       byte  // The assertion: '^', '$', 'b', or 'B'.
	flags    uint8 // The modifier flags of an assertion or a backreference.
	negate   bool  // A negative lookaround.
	behind   bool  // A lookbehind.
	greedy   bool  // A greedy quantifier.
	index    int   // The set, the capture group, or the backreference.
	min, max int   // The quantifier counts. Max -1 has no limit.
	// The capture groups capLo+1 to capHi are inside the node.
	capLo, capHi int
	children     []int
}

// ecmaBuilder receives the constructs of a pattern from the parser and builds
// the syntax tree, with an explicit stack of open groups.
type ecmaBuilder struct {
	nodes  []ecmaNode
	sets   []ecmaSet
	opened []ecmaOpen
	groups int      // Capture groups so far.
	names  []string // The name of each capture group, or "".
	refs   []ecmaRef
	err    error
}

// ecmaOpen is a group that the builder has not closed.
type ecmaOpen struct {
	kind           uint8 // ecmaGroup, ecmaCapture, or ecmaLook.
	group          int
	negate, behind bool
	capLo          int
	alts, terms    []int
}

// ecmaRef is a backreference to a group number, or to each group with a name.
type ecmaRef struct {
	group int
	name  string
}

func (b *ecmaBuilder) add(n ecmaNode) int {
	b.nodes = append(b.nodes, n)
	return len(b.nodes) - 1
}

// term adds a node without groups to the current alternative.
func (b *ecmaBuilder) term(n ecmaNode) {
	n.capLo, n.capHi = b.groups, b.groups
	top := &b.opened[len(b.opened)-1]
	top.terms = append(top.terms, b.add(n))
}

// atom adds one code point of the set that re2 holds as RE2 syntax. With
// fold, the set also holds each code point with the same simple case folding
// as a code point of re2.
func (b *ecmaBuilder) atom(re2 string, fold bool) {
	set, err := ecmaParseSet(re2, fold)
	if err != nil && b.err == nil {
		b.err = err
	}
	b.sets = append(b.sets, set)
	b.term(ecmaNode{kind: ecmaChar, index: len(b.sets) - 1})
}

func (b *ecmaBuilder) assert(op byte, flags uint8) {
	b.term(ecmaNode{kind: ecmaAssert, op: op, flags: flags})
}

// backref adds a reference to group, or to each group with name when group is
// 0.
func (b *ecmaBuilder) backref(group int, name string, flags uint8) {
	b.refs = append(b.refs, ecmaRef{group, name})
	b.term(ecmaNode{kind: ecmaBackref, flags: flags, index: len(b.refs) - 1})
}

// open starts a group of kind ecmaGroup or ecmaCapture.
func (b *ecmaBuilder) open(kind uint8, name string) {
	o := ecmaOpen{kind: kind, capLo: b.groups}
	if kind == ecmaCapture {
		b.groups++
		o.group = b.groups
		b.names = append(b.names, name)
	}
	b.opened = append(b.opened, o)
}

func (b *ecmaBuilder) openLook(negate, behind bool) {
	b.opened = append(b.opened, ecmaOpen{kind: ecmaLook, negate: negate, behind: behind, capLo: b.groups})
}

// alternate ends the current alternative.
func (b *ecmaBuilder) alternate() {
	top := &b.opened[len(b.opened)-1]
	top.alts = append(top.alts, b.sequence(top.terms))
	top.terms = nil
}

// sequence returns a node for the terms of an alternative.
func (b *ecmaBuilder) sequence(terms []int) int {
	switch len(terms) {
	case 0:
		return b.add(ecmaNode{kind: ecmaEmpty, capLo: b.groups, capHi: b.groups})
	case 1:
		return terms[0]
	}
	return b.add(ecmaNode{kind: ecmaConcat, children: terms, capLo: b.nodes[terms[0]].capLo, capHi: b.groups})
}

// close ends the innermost group, adds it to the enclosing alternative, and
// returns its node.
func (b *ecmaBuilder) close() int {
	b.alternate()
	o := b.opened[len(b.opened)-1]
	b.opened = b.opened[:len(b.opened)-1]
	body := o.alts[0]
	if len(o.alts) > 1 {
		body = b.add(ecmaNode{kind: ecmaAlt, children: o.alts, capLo: o.capLo, capHi: b.groups})
	}
	i := b.add(ecmaNode{kind: o.kind, index: o.group, negate: o.negate, behind: o.behind, children: []int{body}, capLo: o.capLo, capHi: b.groups})
	if len(b.opened) > 0 {
		top := &b.opened[len(b.opened)-1]
		top.terms = append(top.terms, i)
	}
	return i
}

// quantify applies a quantifier to the last term.
func (b *ecmaBuilder) quantify(min, max int, greedy bool) {
	top := &b.opened[len(b.opened)-1]
	last := top.terms[len(top.terms)-1]
	n := b.nodes[last]
	top.terms[len(top.terms)-1] = b.add(ecmaNode{kind: ecmaRepeat, min: min, max: max, greedy: greedy, children: []int{last}, capLo: n.capLo, capHi: n.capHi})
}

// ecmaParseSet returns the code points of one RE2 character, class, or
// escape. With fold, Go regexp adds the code points with the same simple case
// folding, which is the Canonicalize operation of ECMA-262 with the u flag.
func ecmaParseSet(re2 string, fold bool) (ecmaSet, error) {
	flags := syntax.Perl
	if fold {
		flags |= syntax.FoldCase
	}
	re, err := syntax.Parse(re2, flags)
	if err != nil {
		return nil, err
	}
	var set ecmaSet
	switch re.Op {
	case syntax.OpCharClass:
		for i := 0; i+1 < len(re.Rune); i += 2 {
			set = append(set, ecmaRange{re.Rune[i], re.Rune[i+1]})
		}
	case syntax.OpLiteral:
		for _, c := range re.Rune {
			set = append(set, ecmaRange{c, c})
			for f := unicode.SimpleFold(c); re.Flags&syntax.FoldCase != 0 && f != c; f = unicode.SimpleFold(f) {
				set = append(set, ecmaRange{f, f})
			}
		}
	case syntax.OpAnyChar:
		set = ecmaSet{{0, unicode.MaxRune}}
	case syntax.OpAnyCharNotNL:
		set = ecmaSet{{0, '\n' - 1}, {'\n' + 1, unicode.MaxRune}}
	case syntax.OpNoMatch:
	default:
		return nil, errors.New("pattern: " + re2 + " is not one character")
	}
	return set.normalize(), nil
}

// Instructions of a backtracking program.
const (
	ecmaOpMatch      uint8 = iota
	ecmaOpChar             // One code point of set a.
	ecmaOpLoop             // Min to max code points of set a.
	ecmaOpAssert           // Assertion a.
	ecmaOpBackref          // Backreference a.
	ecmaOpSplit            // The next instruction, then instruction a.
	ecmaOpJump             // Instruction a.
	ecmaOpOpen             // Start of capture group a.
	ecmaOpClose            // End of capture group a.
	ecmaOpLook             // Start of a lookaround that ends before instruction a.
	ecmaOpLookEnd          // End of the innermost lookaround.
	ecmaOpRepeatInit       // Sets counter a to 0.
	ecmaOpRepeat           // Loop test of counter a. The loop ends at instruction b.
	ecmaOpIteration        // Iteration start. It clears the groups min+1 to max.
	ecmaOpRepeatEnd        // Iteration end: the empty check, then instruction b.
)

// ecmaInst is an instruction. Back reads the input right to left.
type ecmaInst struct {
	op       uint8
	flags    uint8 // Modifier flags for an assertion or a backreference.
	back     bool
	greedy   bool
	negate   bool
	a, b     int
	min, max int
}

// ecmaProg is a compiled backtracking program.
type ecmaProg struct {
	source string // The pattern.
	insts  []ecmaInst
	sets   []ecmaCharSet
	refs   [][]int // The groups of each backreference.
	// mem holds two capture slots for each group, one pending start for each
	// group, and two registers for each loop.
	mem      int
	groups   int
	anchored bool // Only index 0 can start a match.
}

// ecmaCharSet is a set of code points with a bitmap for ASCII.
type ecmaCharSet struct {
	ascii [2]uint64
	more  ecmaSet // Code points from U+0080.
}

func newECMACharSet(s ecmaSet) ecmaCharSet {
	var cs ecmaCharSet
	for _, r := range s {
		for c := r.lo; c <= r.hi && c < 0x80; c++ {
			cs.ascii[c>>6] |= 1 << (c & 63)
		}
		if r.hi >= 0x80 {
			cs.more = append(cs.more, ecmaRange{max(r.lo, 0x80), r.hi})
		}
	}
	return cs
}

func (s *ecmaCharSet) has(c rune) bool {
	if c < 0x80 {
		return s.ascii[c>>6]&(1<<(c&63)) != 0
	}
	low, high := 0, len(s.more)
	for low < high {
		mid := int(uint(low+high) >> 1)
		switch {
		case c < s.more[mid].lo:
			high = mid
		case c > s.more[mid].hi:
			low = mid + 1
		default:
			return true
		}
	}
	return false
}

// compile closes the pattern and returns its program.
func (b *ecmaBuilder) compile() (*ecmaProg, error) {
	root := b.close()
	if b.err != nil {
		return nil, b.err
	}
	p := &ecmaProg{groups: b.groups, mem: 3 * b.groups}
	for _, set := range b.sets {
		p.sets = append(p.sets, newECMACharSet(set))
	}
	for _, ref := range b.refs {
		if ref.group > 0 {
			p.refs = append(p.refs, []int{ref.group})
			continue
		}
		var groups []int
		for i, name := range b.names {
			if name == ref.name {
				groups = append(groups, i+1)
			}
		}
		p.refs = append(p.refs, groups)
	}
	b.emit(p, root)
	p.insts = append(p.insts, ecmaInst{op: ecmaOpMatch})
	p.anchored = b.anchored(root)
	return p, nil
}

// emit appends the code of node root. It keeps an explicit stack, so the work
// is linear for any nesting depth.
func (b *ecmaBuilder) emit(p *ecmaProg, root int) {
	type task struct {
		node int
		back bool
		post func() // Runs after the code of the tasks above it.
	}
	stack := []task{{node: root}}
	add := func(in ecmaInst) int {
		p.insts = append(p.insts, in)
		return len(p.insts) - 1
	}
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if t.post != nil {
			t.post()
			continue
		}
		n := b.nodes[t.node]
		switch n.kind {
		case ecmaChar:
			add(ecmaInst{op: ecmaOpChar, back: t.back, a: n.index})
		case ecmaAssert:
			add(ecmaInst{op: ecmaOpAssert, a: int(n.op), flags: n.flags})
		case ecmaBackref:
			add(ecmaInst{op: ecmaOpBackref, back: t.back, flags: n.flags, a: n.index})
		case ecmaConcat:
			// The last task pushed runs first. A lookbehind matches its terms
			// right to left.
			for i := range n.children {
				child := n.children[len(n.children)-1-i]
				if t.back {
					child = n.children[i]
				}
				stack = append(stack, task{node: child, back: t.back})
			}
		case ecmaAlt:
			// split L1; first; jump end; L1: split L2; second; jump end; ...;
			// last; end:
			last := len(n.children) - 1
			var jumps []int
			stack = append(stack, task{post: func() {
				for _, j := range jumps {
					p.insts[j].a = len(p.insts)
				}
			}})
			for i := last; i >= 0; i-- {
				if i == last {
					stack = append(stack, task{node: n.children[i], back: t.back})
					continue
				}
				split := new(int)
				stack = append(stack,
					task{post: func() {
						jumps = append(jumps, add(ecmaInst{op: ecmaOpJump}))
						p.insts[*split].a = len(p.insts)
					}},
					task{node: n.children[i], back: t.back},
					task{post: func() { *split = add(ecmaInst{op: ecmaOpSplit}) }})
			}
		case ecmaGroup:
			stack = append(stack, task{node: n.children[0], back: t.back})
		case ecmaCapture:
			add(ecmaInst{op: ecmaOpOpen, a: n.index})
			stack = append(stack,
				task{post: func() { add(ecmaInst{op: ecmaOpClose, a: n.index}) }},
				task{node: n.children[0], back: t.back})
		case ecmaLook:
			look := add(ecmaInst{op: ecmaOpLook, negate: n.negate})
			stack = append(stack,
				task{post: func() {
					add(ecmaInst{op: ecmaOpLookEnd})
					p.insts[look].a = len(p.insts)
				}},
				task{node: n.children[0], back: n.behind})
		case ecmaRepeat:
			child := b.nodes[n.children[0]]
			switch {
			case n.max == 0:
			case child.kind == ecmaChar:
				add(ecmaInst{op: ecmaOpLoop, back: t.back, greedy: n.greedy, a: child.index, min: n.min, max: n.max})
			default:
				reg := p.mem
				p.mem += 2
				add(ecmaInst{op: ecmaOpRepeatInit, a: reg})
				loop := add(ecmaInst{op: ecmaOpRepeat, a: reg, greedy: n.greedy, min: n.min, max: n.max})
				add(ecmaInst{op: ecmaOpIteration, a: reg, min: n.capLo, max: n.capHi})
				stack = append(stack,
					task{post: func() {
						add(ecmaInst{op: ecmaOpRepeatEnd, a: reg, b: loop, min: n.min})
						p.insts[loop].b = len(p.insts)
					}},
					task{node: n.children[0], back: t.back})
			}
		}
	}
}

// anchored reports whether each alternative of root starts with ^ without
// the m flag, so that a match can start only at index 0.
func (b *ecmaBuilder) anchored(root int) bool {
	alts := []int{root}
	if body := b.nodes[root].children[0]; b.nodes[body].kind == ecmaAlt {
		alts = b.nodes[body].children
	}
	for _, i := range alts {
		for {
			n := b.nodes[i]
			if n.kind == ecmaAssert && n.op == '^' && n.flags&ecmaMultiline == 0 {
				break
			}
			if n.kind != ecmaGroup && n.kind != ecmaCapture && n.kind != ecmaConcat {
				return false
			}
			i = n.children[0]
		}
	}
	return true
}

// Backtrack entry kinds.
const (
	ecmaBranch uint8 = iota // Resume at pc and pos.
	ecmaMarker              // The start of a lookaround.
	ecmaGreedy              // A greedy loop that can give back n code points.
	ecmaLazy                // A lazy loop that can take n more code points, or any number for -1.
)

// ecmaChoice is a backtrack entry. Trail is the length of the undo log when
// the entry was made.
type ecmaChoice struct {
	kind   uint8
	negate bool
	pc     int
	pos    int
	trail  int
	n      int
}

// ecmaUndo restores a memory slot.
type ecmaUndo struct{ slot, old int }

// ecmaMachine holds the state of one match. A pool keeps the slices. Each
// entry of mem, up to its capacity, is -1 between matches.
type ecmaMachine struct {
	stack []ecmaChoice
	trail []ecmaUndo
	looks []int // The backtrack index of each open lookaround.
	mem   []int
	steps int
	limit int
	check int // The step count after which over runs.
}

var ecmaMachines = sync.Pool{New: func() any { return new(ecmaMachine) }}

// ecmaKeep is the largest slice capacity that the pool keeps.
const ecmaKeep = 1 << 12

// bytes returns the size of the backtrack state: 40 bytes for each backtrack
// entry, 16 for each undo entry, and 8 for each open lookaround.
func (m *ecmaMachine) bytes() int {
	return 40*len(m.stack) + 16*len(m.trail) + 8*len(m.looks)
}

// over reports whether the match is past the step or memory limit. The run
// calls it only after check steps, so that each step compares one number.
func (m *ecmaMachine) over() bool {
	if m.steps > m.limit || m.bytes() > ecmaMemoryLimit {
		return true
	}
	m.check = min(m.steps+ecmaCheckSteps, m.limit)
	return false
}

// set writes a memory slot, and logs the old value for a backtrack.
func (m *ecmaMachine) set(slot, v int) {
	m.trail = append(m.trail, ecmaUndo{slot, m.mem[slot]})
	m.mem[slot] = v
}

// undo restores the slots that changed after the undo log had length n.
func (m *ecmaMachine) undo(n int) {
	for i := len(m.trail) - 1; i >= n; i-- {
		m.mem[m.trail[i].slot] = m.trail[i].old
	}
	m.trail = m.trail[:n]
}

// match reports whether s contains a match, as RegExp.prototype.test does.
// It tries each code point index in turn, and all tries share the step limit.
func (p *ecmaProg) match(s string, limit int) (matched, limited bool) {
	m := ecmaMachines.Get().(*ecmaMachine)
	if cap(m.mem) < p.mem {
		m.mem = make([]int, p.mem)
		for i := range m.mem {
			m.mem[i] = -1
		}
	}
	m.mem = m.mem[:p.mem]
	m.steps, m.limit, m.check = 0, limit, min(ecmaCheckSteps, limit)
	for start := 0; ; {
		matched, limited = p.run(m, s, start)
		m.undo(0)
		m.stack, m.looks = m.stack[:0], m.looks[:0]
		if matched || limited || p.anchored || start >= len(s) {
			break
		}
		_, size := utf8.DecodeRuneInString(s[start:])
		start += size
	}
	if cap(m.stack) > ecmaKeep || cap(m.trail) > ecmaKeep || cap(m.looks) > ecmaKeep {
		m.stack, m.trail, m.looks = nil, nil, nil
	}
	ecmaMachines.Put(m)
	return matched, limited
}

// ecmaNext returns the code point after pos, or before pos when back is true,
// and its length. The length is 0 at the end of s.
func ecmaNext(s string, pos int, back bool) (rune, int) {
	if back {
		if pos == 0 {
			return 0, 0
		}
		if c := s[pos-1]; c < utf8.RuneSelf {
			return rune(c), 1
		}
		return utf8.DecodeLastRuneInString(s[:pos])
	}
	if pos >= len(s) {
		return 0, 0
	}
	if c := s[pos]; c < utf8.RuneSelf {
		return rune(c), 1
	}
	return utf8.DecodeRuneInString(s[pos:])
}

// run tries a match that starts at pos.
func (p *ecmaProg) run(m *ecmaMachine, s string, pos int) (matched, limited bool) {
	pc := 0
	for {
		if m.steps++; m.steps > m.check && m.over() {
			return false, true
		}
		in := &p.insts[pc]
		ok := true
		switch in.op {
		case ecmaOpMatch:
			return true, false
		case ecmaOpChar:
			c, size := ecmaNext(s, pos, in.back)
			if size == 0 || !p.sets[in.a].has(c) {
				ok = false
				break
			}
			if in.back {
				pos -= size
			} else {
				pos += size
			}
			pc++
		case ecmaOpLoop:
			set, count, end := &p.sets[in.a], 0, pos
			want := in.max
			if !in.greedy {
				want = in.min
			}
			for want < 0 || count < want {
				c, size := ecmaNext(s, end, in.back)
				if size == 0 || !set.has(c) {
					break
				}
				if in.back {
					end -= size
				} else {
					end += size
				}
				count++
			}
			m.steps += count
			if count < in.min {
				ok = false
				break
			}
			switch {
			case in.greedy && count > in.min:
				m.stack = append(m.stack, ecmaChoice{kind: ecmaGreedy, pc: pc, pos: end, trail: len(m.trail), n: count - in.min})
			case !in.greedy && in.max != in.min:
				more := -1
				if in.max >= 0 {
					more = in.max - in.min
				}
				m.stack = append(m.stack, ecmaChoice{kind: ecmaLazy, pc: pc, pos: end, trail: len(m.trail), n: more})
			}
			pos = end
			pc++
		case ecmaOpAssert:
			ok = ecmaAssertAt(s, pos, byte(in.a), in.flags)
			pc++
		case ecmaOpBackref:
			end, cost, found := p.backref(m, s, pos, in)
			m.steps += cost
			if !found {
				ok = false
				break
			}
			pos = end
			pc++
		case ecmaOpSplit:
			m.stack = append(m.stack, ecmaChoice{kind: ecmaBranch, pc: in.a, pos: pos, trail: len(m.trail)})
			pc++
		case ecmaOpJump:
			pc = in.a
		case ecmaOpOpen:
			m.set(2*p.groups+in.a-1, pos)
			pc++
		case ecmaOpClose:
			start := m.mem[2*p.groups+in.a-1]
			m.set(2*in.a-2, min(start, pos))
			m.set(2*in.a-1, max(start, pos))
			pc++
		case ecmaOpLook:
			m.looks = append(m.looks, len(m.stack))
			m.stack = append(m.stack, ecmaChoice{kind: ecmaMarker, negate: in.negate, pc: in.a, pos: pos, trail: len(m.trail)})
			pc++
		case ecmaOpLookEnd:
			// The lookaround matched. Its backtrack entries go, so a later
			// failure does not try another way to match it.
			i := m.looks[len(m.looks)-1]
			m.looks = m.looks[:len(m.looks)-1]
			marker := m.stack[i]
			m.steps += len(m.stack) - i
			m.stack = m.stack[:i]
			if marker.negate {
				m.undo(marker.trail)
				ok = false
				break
			}
			pos = marker.pos
			pc++
		case ecmaOpRepeatInit:
			m.set(in.a, 0)
			pc++
		case ecmaOpRepeat:
			count := m.mem[in.a]
			switch {
			case in.max >= 0 && count >= in.max:
				pc = in.b
			case count < in.min:
				pc++
			case in.greedy:
				m.stack = append(m.stack, ecmaChoice{kind: ecmaBranch, pc: in.b, pos: pos, trail: len(m.trail)})
				pc++
			default:
				m.stack = append(m.stack, ecmaChoice{kind: ecmaBranch, pc: pc + 1, pos: pos, trail: len(m.trail)})
				pc = in.b
			}
		case ecmaOpIteration:
			// Each iteration starts with the groups inside it undefined. Before
			// the first iteration, only an enclosing loop can have set them,
			// and its own iteration has cleared them.
			m.set(in.a+1, pos)
			if m.mem[in.a] > 0 {
				for g := in.min + 1; g <= in.max; g++ {
					if m.mem[2*g-2] >= 0 {
						m.set(2*g-2, -1)
						m.set(2*g-1, -1)
					}
				}
				m.steps += in.max - in.min
			}
			pc++
		case ecmaOpRepeatEnd:
			// After the required iterations, an iteration that matches the
			// empty string fails.
			count := m.mem[in.a]
			if count >= in.min && pos == m.mem[in.a+1] {
				ok = false
				break
			}
			m.set(in.a, count+1)
			pc = in.b
		}
		if ok {
			continue
		}
		for resumed := false; !resumed; {
			if len(m.stack) == 0 {
				return false, false
			}
			if m.steps++; m.steps > m.check && m.over() {
				return false, true
			}
			f := m.stack[len(m.stack)-1]
			m.stack = m.stack[:len(m.stack)-1]
			m.undo(f.trail)
			switch f.kind {
			case ecmaBranch:
				pc, pos, resumed = f.pc, f.pos, true
			case ecmaMarker:
				// The lookaround did not match.
				m.looks = m.looks[:len(m.looks)-1]
				if f.negate {
					pc, pos, resumed = f.pc, f.pos, true
				}
			case ecmaGreedy:
				loop := &p.insts[f.pc]
				_, size := ecmaNext(s, f.pos, !loop.back)
				end := f.pos - size
				if loop.back {
					end = f.pos + size
				}
				if f.n > 1 {
					m.stack = append(m.stack, ecmaChoice{kind: ecmaGreedy, pc: f.pc, pos: end, trail: len(m.trail), n: f.n - 1})
				}
				pc, pos, resumed = f.pc+1, end, true
			case ecmaLazy:
				loop := &p.insts[f.pc]
				c, size := ecmaNext(s, f.pos, loop.back)
				if size == 0 || !p.sets[loop.a].has(c) {
					break
				}
				end := f.pos + size
				if loop.back {
					end = f.pos - size
				}
				if f.n != 1 {
					more := f.n
					if more > 0 {
						more--
					}
					m.stack = append(m.stack, ecmaChoice{kind: ecmaLazy, pc: f.pc, pos: end, trail: len(m.trail), n: more})
				}
				pc, pos, resumed = f.pc+1, end, true
			}
		}
	}
}

// backref matches the text of the defined group of a backreference at pos. A
// reference to a group without a match matches the empty string. Cost is the
// number of code points that it reads.
func (p *ecmaProg) backref(m *ecmaMachine, s string, pos int, in *ecmaInst) (end, cost int, found bool) {
	lo, hi := -1, -1
	for _, g := range p.refs[in.a] {
		if m.mem[2*g-2] >= 0 {
			lo, hi = m.mem[2*g-2], m.mem[2*g-1]
			break
		}
	}
	if lo < 0 {
		return pos, 0, true
	}
	text, fold := s[lo:hi], in.flags&ecmaIgnoreCase != 0
	end = pos
	for len(text) > 0 {
		var c rune
		var size int
		if in.back {
			c, size = ecmaNext(text, len(text), true)
			text = text[:len(text)-size]
		} else {
			c, size = ecmaNext(text, 0, false)
			text = text[size:]
		}
		d, dsize := ecmaNext(s, end, in.back)
		cost++
		if dsize == 0 || c != d && !(fold && ecmaFoldEqual(c, d)) {
			return pos, cost, false
		}
		if in.back {
			end -= dsize
		} else {
			end += dsize
		}
	}
	return end, cost, true
}

// ecmaFoldEqual reports whether a and b have the same simple case folding.
func ecmaFoldEqual(a, b rune) bool {
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

// ecmaAssertAt reports whether the assertion op holds at pos.
func ecmaAssertAt(s string, pos int, op byte, flags uint8) bool {
	switch op {
	case '^':
		c, size := ecmaNext(s, pos, true)
		return size == 0 || flags&ecmaMultiline != 0 && ecmaLineTerminator(c)
	case '$':
		c, size := ecmaNext(s, pos, false)
		return size == 0 || flags&ecmaMultiline != 0 && ecmaLineTerminator(c)
	}
	fold := flags&ecmaIgnoreCase != 0
	before, size := ecmaNext(s, pos, true)
	after, size2 := ecmaNext(s, pos, false)
	boundary := (size > 0 && ecmaWordChar(before, fold)) != (size2 > 0 && ecmaWordChar(after, fold))
	return boundary == (op == 'b')
}

func ecmaLineTerminator(c rune) bool {
	return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029
}

// ecmaWordChar reports whether c is in WordCharacters of ECMA-262. With the i
// and u flags, the set also holds ſ and the Kelvin sign, which fold to s and k.
func ecmaWordChar(c rune, fold bool) bool {
	return c < utf8.RuneSelf && (c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z') ||
		fold && (c == 0x17f || c == 0x212a)
}
