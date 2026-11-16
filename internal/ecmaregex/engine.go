package ecmaregex

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/happytoolin/schemata/internal/regexdfa"
)

// StepLimit is the number of steps that one backtracking match can take.
// Each instruction, each backtrack, each start position, and each code point
// that a loop or a backreference reads is one step. Time grows at most
// linearly with the steps. Past the limit, the match stops, and its result is
// not known, and jsonschema fails the value with patternLimit.
const StepLimit = 1_000_000

// memoryLimit is the number of bytes of backtrack state that one match can
// hold, as the 8 MiB max_mem of RE2. Past the limit, the match stops, as at
// the step limit. machine.bytes counts the sizes on a 64-bit platform, so
// that the result is the same on each platform.
const memoryLimit = 8 << 20

// checkSteps is the number of steps between two checks of the memory
// limit. A step adds at most 72 bytes of state, so the state passes the limit
// by about 72 KiB at most.
const checkSteps = 1 << 10

// Pattern is a compiled pattern: a Go regexp when RE2 can express the
// pattern, and a backtracking program otherwise. A pattern with a small state
// table also has that table, which gives the regexp result. The zero value has
// no pattern.
type Pattern struct {
	source string
	re     *regexp.Regexp
	dfa    *regexdfa.DFA
	prog   *program
}

// maxPatternStates limits the table of one pattern to 64 KiB, because a schema
// can come from an untrusted source. Past this limit the pattern uses regexp.
const maxPatternStates = 64

// The work to build the table of a pattern is at most patternWorkBase plus
// patternWorkPerByte for each byte of the pattern, so that the build time of
// a schema is linear in its length. A repeat of a Unicode class can need
// thousands of units for each byte. Past this limit the pattern uses regexp.
const (
	patternWorkBase    = 8192
	patternWorkPerByte = 256
)

// patternTable returns the state table of a pattern, or nil. A pattern finds a
// match anywhere in the text, and a table starts at the first byte, so the
// expression first skips any text.
func patternTable(pattern, translated string) *regexdfa.DFA {
	maxWork := patternWorkBase + patternWorkPerByte*len(pattern)
	dfa, err := regexdfa.Compile(`^(?s:.*?)(?:`+translated+`)`, maxPatternStates, maxWork)
	if err != nil {
		return nil
	}
	return dfa
}

// Match reports whether s contains a match. Limited reports that the step or
// memory limit stopped the match, and then matched is false. Only a pattern
// that RE2 cannot express can reach a limit.
func (p *Pattern) Match(s string) (matched, limited bool) {
	matched, _, limited = p.MatchSteps(s, StepLimit)
	return matched, limited
}

// MatchSteps is Match with a step limit of min(limit, the step limit). Steps
// is the number of backtracking steps that the match took. It is more than
// the limit when the limit stopped the match, and 0 for a pattern that RE2
// runs, because RE2 time is linear in the length of s.
func (p *Pattern) MatchSteps(s string, limit int) (matched bool, steps int, limited bool) {
	if p.dfa != nil {
		return p.dfa.MatchString(s), 0, false
	}
	if p.re != nil {
		return p.re.MatchString(s), 0, false
	}
	return p.prog.match(s, min(limit, StepLimit))
}

// Source returns the text of the pattern.
func (p *Pattern) Source() string { return p.source }

// Backtracking reports whether the pattern runs on the backtracking engine,
// because RE2 cannot express it.
func (p *Pattern) Backtracking() bool { return p.prog != nil }

// compileECMAProgram compiles a pattern to a backtracking program, which runs
// each construct of ECMA-262 2025 with the u flag. It parses the pattern again
// with the translator, and reads each character set from its RE2 form.
func compileECMAProgram(pattern string) (*program, error) {
	var out strings.Builder
	b := &builder{}
	b.open(nodeGroup, "")
	p := parser{src: pattern, out: &out, b: b}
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
	nodeEmpty   uint8 = iota
	nodeChar          // One code point of a set.
	nodeAssert        // ^, $, \b, or \B.
	nodeBackref       // \1 or \k<name>.
	nodeConcat        // The children in sequence.
	nodeAlt           // The first child that leads to a match.
	nodeGroup         // A group without a capture.
	nodeCapture       // A capture group.
	nodeLook          // A lookahead or lookbehind.
	nodeRepeat        // A quantifier.
)

// syntaxNode is a node of the syntax tree.
type syntaxNode struct {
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

// builder receives the constructs of a pattern from the parser and builds
// the syntax tree, with an explicit stack of open groups.
type builder struct {
	nodes  []syntaxNode
	sets   []runeSet
	opened []openGroup
	groups int      // Capture groups so far.
	names  []string // The name of each capture group, or "".
	refs   []groupRef
	err    error
}

// openGroup is a group that the builder has not closed.
type openGroup struct {
	kind           uint8 // nodeGroup, nodeCapture, or nodeLook.
	group          int
	negate, behind bool
	capLo          int
	alts, terms    []int
}

// groupRef is a backreference to a group number, or to each group with a name.
type groupRef struct {
	group int
	name  string
}

func (b *builder) add(n syntaxNode) int {
	b.nodes = append(b.nodes, n)
	return len(b.nodes) - 1
}

// term adds a node without groups to the current alternative.
func (b *builder) term(n syntaxNode) {
	n.capLo, n.capHi = b.groups, b.groups
	top := &b.opened[len(b.opened)-1]
	top.terms = append(top.terms, b.add(n))
}

// atom adds one code point of the set that re2 holds as RE2 syntax. With
// fold, the set also holds each code point with the same simple case folding
// as a code point of re2.
func (b *builder) atom(re2 string, fold bool) {
	set, err := parseSet(re2, fold)
	if err != nil && b.err == nil {
		b.err = err
	}
	b.sets = append(b.sets, set)
	b.term(syntaxNode{kind: nodeChar, index: len(b.sets) - 1})
}

func (b *builder) assert(op byte, flags uint8) {
	b.term(syntaxNode{kind: nodeAssert, op: op, flags: flags})
}

// backref adds a reference to group, or to each group with name when group is
// 0.
func (b *builder) backref(group int, name string, flags uint8) {
	b.refs = append(b.refs, groupRef{group, name})
	b.term(syntaxNode{kind: nodeBackref, flags: flags, index: len(b.refs) - 1})
}

// open starts a group of kind nodeGroup or nodeCapture.
func (b *builder) open(kind uint8, name string) {
	o := openGroup{kind: kind, capLo: b.groups}
	if kind == nodeCapture {
		b.groups++
		o.group = b.groups
		b.names = append(b.names, name)
	}
	b.opened = append(b.opened, o)
}

func (b *builder) openLook(negate, behind bool) {
	b.opened = append(b.opened, openGroup{kind: nodeLook, negate: negate, behind: behind, capLo: b.groups})
}

// alternate ends the current alternative.
func (b *builder) alternate() {
	top := &b.opened[len(b.opened)-1]
	top.alts = append(top.alts, b.sequence(top.terms))
	top.terms = nil
}

// sequence returns a node for the terms of an alternative.
func (b *builder) sequence(terms []int) int {
	switch len(terms) {
	case 0:
		return b.add(syntaxNode{kind: nodeEmpty, capLo: b.groups, capHi: b.groups})
	case 1:
		return terms[0]
	}
	return b.add(syntaxNode{kind: nodeConcat, children: terms, capLo: b.nodes[terms[0]].capLo, capHi: b.groups})
}

// close ends the innermost group, adds it to the enclosing alternative, and
// returns its node.
func (b *builder) close() int {
	b.alternate()
	o := b.opened[len(b.opened)-1]
	b.opened = b.opened[:len(b.opened)-1]
	body := o.alts[0]
	if len(o.alts) > 1 {
		body = b.add(syntaxNode{kind: nodeAlt, children: o.alts, capLo: o.capLo, capHi: b.groups})
	}
	i := b.add(syntaxNode{kind: o.kind, index: o.group, negate: o.negate, behind: o.behind, children: []int{body}, capLo: o.capLo, capHi: b.groups})
	if len(b.opened) > 0 {
		top := &b.opened[len(b.opened)-1]
		top.terms = append(top.terms, i)
	}
	return i
}

// quantify applies a quantifier to the last term.
func (b *builder) quantify(lo, hi int, greedy bool) {
	top := &b.opened[len(b.opened)-1]
	last := top.terms[len(top.terms)-1]
	n := b.nodes[last]
	top.terms[len(top.terms)-1] = b.add(syntaxNode{kind: nodeRepeat, min: lo, max: hi, greedy: greedy, children: []int{last}, capLo: n.capLo, capHi: n.capHi})
}

// parseSet returns the code points of one RE2 character, class, or
// escape. With fold, Go regexp adds the code points with the same simple case
// folding, which is the Canonicalize operation of ECMA-262 with the u flag.
func parseSet(re2 string, fold bool) (runeSet, error) {
	flags := syntax.Perl
	if fold {
		flags |= syntax.FoldCase
	}
	re, err := syntax.Parse(re2, flags)
	if err != nil {
		return nil, err
	}
	var set runeSet
	switch re.Op {
	case syntax.OpCharClass:
		for i := 0; i+1 < len(re.Rune); i += 2 {
			set = append(set, runeRange{re.Rune[i], re.Rune[i+1]})
		}
	case syntax.OpLiteral:
		for _, c := range re.Rune {
			set = append(set, runeRange{c, c})
			for f := unicode.SimpleFold(c); re.Flags&syntax.FoldCase != 0 && f != c; f = unicode.SimpleFold(f) {
				set = append(set, runeRange{f, f})
			}
		}
	case syntax.OpAnyChar:
		set = runeSet{{0, unicode.MaxRune}}
	case syntax.OpAnyCharNotNL:
		set = runeSet{{0, '\n' - 1}, {'\n' + 1, unicode.MaxRune}}
	case syntax.OpNoMatch:
	default:
		return nil, errors.New("pattern: " + re2 + " is not one character")
	}
	return set.normalize(), nil
}

// Instructions of a backtracking program.
const (
	opMatch      uint8 = iota
	opChar             // One code point of set a.
	opLoop             // Min to max code points of set a.
	opAssert           // Assertion a.
	opBackref          // Backreference a.
	opSplit            // The next instruction, then instruction a.
	opJump             // Instruction a.
	opOpen             // Start of capture group a.
	opClose            // End of capture group a.
	opLook             // Start of a lookaround that ends before instruction a.
	opLookEnd          // End of the innermost lookaround.
	opRepeatInit       // Sets counter a to 0.
	opRepeat           // Loop test of counter a. The loop ends at instruction b.
	opIteration        // Iteration start. It clears the groups min+1 to max.
	opRepeatEnd        // Iteration end: the empty check, then instruction b.
)

// inst is an instruction. Back reads the input right to left.
type inst struct {
	op       uint8
	flags    uint8 // Modifier flags for an assertion or a backreference.
	back     bool
	greedy   bool
	negate   bool
	a, b     int
	min, max int
}

// program is a compiled backtracking program.
type program struct {
	source string // The pattern.
	insts  []inst
	sets   []charSet
	refs   [][]int // The groups of each backreference.
	// mem holds two capture slots for each group, one pending start for each
	// group, and two registers for each loop.
	mem      int
	groups   int
	anchored bool // Only index 0 can start a match.
}

// charSet is a set of code points with a bitmap for ASCII.
type charSet struct {
	ascii [2]uint64
	more  runeSet // Code points from U+0080.
}

func newECMACharSet(s runeSet) charSet {
	var cs charSet
	for _, r := range s {
		for c := r.lo; c <= r.hi && c < 0x80; c++ {
			cs.ascii[c>>6] |= 1 << (c & 63)
		}
		if r.hi >= 0x80 {
			cs.more = append(cs.more, runeRange{max(r.lo, 0x80), r.hi})
		}
	}
	return cs
}

func (s *charSet) has(c rune) bool {
	if c < 0x80 {
		return s.ascii[c>>6]&(1<<(c&63)) != 0
	}
	_, found := slices.BinarySearchFunc(s.more, c, func(r runeRange, c rune) int {
		switch {
		case r.hi < c:
			return -1
		case r.lo > c:
			return 1
		}
		return 0
	})
	return found
}

// compile closes the pattern and returns its program.
func (b *builder) compile() (*program, error) {
	root := b.close()
	if b.err != nil {
		return nil, b.err
	}
	p := &program{groups: b.groups, mem: 3 * b.groups}
	for _, set := range b.sets {
		p.sets = append(p.sets, newECMACharSet(set))
	}
	// The groups of each name, in order. A name can have one group in each
	// alternative.
	named := map[string][]int{}
	for i, name := range b.names {
		if name != "" {
			named[name] = append(named[name], i+1)
		}
	}
	for _, ref := range b.refs {
		if ref.group > 0 {
			p.refs = append(p.refs, []int{ref.group})
			continue
		}
		p.refs = append(p.refs, named[ref.name])
	}
	b.emit(p, root)
	p.insts = append(p.insts, inst{op: opMatch})
	p.anchored = b.anchored(root)
	return p, nil
}

// emitTask is a node that emit must append, or an action that runs after the
// code of the tasks above it on the stack.
type emitTask struct {
	node int
	back bool
	post func()
}

// add appends an instruction and returns its index.
func (p *program) add(in inst) int {
	p.insts = append(p.insts, in)
	return len(p.insts) - 1
}

// emit appends the code of node root. It keeps an explicit stack, so the work
// is linear for any nesting depth.
func (b *builder) emit(p *program, root int) {
	stack := []emitTask{{node: root}}
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if t.post != nil {
			t.post()
			continue
		}
		n := b.nodes[t.node]
		switch n.kind {
		case nodeChar:
			p.add(inst{op: opChar, back: t.back, a: n.index})
		case nodeAssert:
			p.add(inst{op: opAssert, a: int(n.op), flags: n.flags})
		case nodeBackref:
			p.add(inst{op: opBackref, back: t.back, flags: n.flags, a: n.index})
		case nodeConcat:
			stack = pushConcat(stack, n.children, t.back)
		case nodeAlt:
			stack = p.pushAlt(stack, n.children, t.back)
		case nodeGroup:
			stack = append(stack, emitTask{node: n.children[0], back: t.back})
		case nodeCapture:
			p.add(inst{op: opOpen, a: n.index})
			stack = append(stack,
				emitTask{post: func() { p.add(inst{op: opClose, a: n.index}) }},
				emitTask{node: n.children[0], back: t.back})
		case nodeLook:
			look := p.add(inst{op: opLook, negate: n.negate})
			stack = append(stack,
				emitTask{post: func() {
					p.add(inst{op: opLookEnd})
					p.insts[look].a = len(p.insts)
				}},
				emitTask{node: n.children[0], back: n.behind})
		case nodeRepeat:
			child := b.nodes[n.children[0]]
			switch {
			case n.max == 0:
			case child.kind == nodeChar:
				p.add(inst{op: opLoop, back: t.back, greedy: n.greedy, a: child.index, min: n.min, max: n.max})
			default:
				reg := p.mem
				p.mem += 2
				p.add(inst{op: opRepeatInit, a: reg})
				loop := p.add(inst{op: opRepeat, a: reg, greedy: n.greedy, min: n.min, max: n.max})
				p.add(inst{op: opIteration, a: reg, min: n.capLo, max: n.capHi})
				stack = append(stack,
					emitTask{post: func() {
						p.add(inst{op: opRepeatEnd, a: reg, b: loop, min: n.min})
						p.insts[loop].b = len(p.insts)
					}},
					emitTask{node: n.children[0], back: t.back})
			}
		}
	}
}

// pushConcat pushes the terms of a concatenation. The last task pushed runs
// first. A lookbehind matches its terms right to left.
func pushConcat(stack []emitTask, terms []int, back bool) []emitTask {
	for i := range terms {
		child := terms[len(terms)-1-i]
		if back {
			child = terms[i]
		}
		stack = append(stack, emitTask{node: child, back: back})
	}
	return stack
}

// pushAlt pushes the alternatives of a disjunction, for this code:
//
//	split L1; first; jump end; L1: split L2; second; jump end; ...; last; end:
func (p *program) pushAlt(stack []emitTask, alts []int, back bool) []emitTask {
	last := len(alts) - 1
	var jumps []int
	stack = append(stack,
		emitTask{post: func() {
			for _, j := range jumps {
				p.insts[j].a = len(p.insts)
			}
		}},
		emitTask{node: alts[last], back: back})
	for i := last - 1; i >= 0; i-- {
		split := new(int)
		stack = append(stack,
			emitTask{post: func() {
				jumps = append(jumps, p.add(inst{op: opJump}))
				p.insts[*split].a = len(p.insts)
			}},
			emitTask{node: alts[i], back: back},
			emitTask{post: func() { *split = p.add(inst{op: opSplit}) }})
	}
	return stack
}

// anchored reports whether each alternative of root starts with ^ without
// the m flag, so that a match can start only at index 0.
func (b *builder) anchored(root int) bool {
	alts := []int{root}
	if body := b.nodes[root].children[0]; b.nodes[body].kind == nodeAlt {
		alts = b.nodes[body].children
	}
	for _, i := range alts {
		for {
			n := b.nodes[i]
			if n.kind == nodeAssert && n.op == '^' && n.flags&flagMultiline == 0 {
				break
			}
			if n.kind != nodeGroup && n.kind != nodeCapture && n.kind != nodeConcat {
				return false
			}
			i = n.children[0]
		}
	}
	return true
}

// Backtrack entry kinds.
const (
	choiceBranch uint8 = iota // Resume at pc and pos.
	choiceMarker              // The start of a lookaround.
	choiceGreedy              // A greedy loop that can give back n code points.
	choiceLazy                // A lazy loop that can take n more code points, or any number for -1.
)

// choice is a backtrack entry. Trail is the length of the undo log when
// the entry was made.
type choice struct {
	kind   uint8
	negate bool
	pc     int
	pos    int
	trail  int
	n      int
}

// undoEntry restores a memory slot.
type undoEntry struct{ slot, old int }

// machine holds the state of one match. A pool keeps the slices. Each
// entry of mem, up to its capacity, is -1 between matches.
type machine struct {
	stack []choice
	trail []undoEntry
	looks []int // The backtrack index of each open lookaround.
	mem   []int
	steps int
	limit int
	check int // The step count after which over runs.
}

var machines = sync.Pool{New: func() any { return new(machine) }}

// keep is the largest slice capacity that the pool keeps.
const keep = 1 << 12

// bytes returns the size of the backtrack state: 40 bytes for each backtrack
// entry, 16 for each undo entry, and 8 for each open lookaround.
func (m *machine) bytes() int {
	return 40*len(m.stack) + 16*len(m.trail) + 8*len(m.looks)
}

// over reports whether the match is past the step or memory limit. The run
// calls it only after check steps, so that each step compares one number.
func (m *machine) over() bool {
	if m.steps > m.limit || m.bytes() > memoryLimit {
		return true
	}
	m.check = min(m.steps+checkSteps, m.limit)
	return false
}

// set writes a memory slot, and logs the old value for a backtrack.
func (m *machine) set(slot, v int) {
	m.trail = append(m.trail, undoEntry{slot, m.mem[slot]})
	m.mem[slot] = v
}

// undo restores the slots that changed after the undo log had length n.
func (m *machine) undo(n int) {
	for i := len(m.trail) - 1; i >= n; i-- {
		m.mem[m.trail[i].slot] = m.trail[i].old
	}
	m.trail = m.trail[:n]
}

// match reports whether s contains a match, as RegExp.prototype.test does.
// It tries each code point index in turn, and all tries share the step limit.
// Steps is the number of steps that the tries took.
func (p *program) match(s string, limit int) (matched bool, steps int, limited bool) {
	m := machines.Get().(*machine)
	if cap(m.mem) < p.mem {
		m.mem = make([]int, p.mem)
		for i := range m.mem {
			m.mem[i] = -1
		}
	}
	m.mem = m.mem[:p.mem]
	m.steps, m.limit, m.check = 0, limit, min(checkSteps, limit)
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
	if cap(m.stack) > keep || cap(m.trail) > keep || cap(m.looks) > keep {
		m.stack, m.trail, m.looks = nil, nil, nil
	}
	steps = m.steps
	machines.Put(m)
	return matched, steps, limited
}

// next returns the code point after pos, or before pos when back is true,
// and its length. The length is 0 at the end of s.
func next(s string, pos int, back bool) (r rune, size int) {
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

// run tries a match that starts at pos. Each instruction and each backtrack
// entry is one step.
func (p *program) run(m *machine, s string, pos int) (matched, limited bool) {
	pc := 0
	for {
		m.steps++
		if m.steps > m.check && m.over() {
			return false, true
		}
		if p.insts[pc].op == opMatch {
			return true, false
		}
		var ok bool
		if pc, pos, ok = p.step(m, s, pc, pos); ok {
			continue
		}
		if pc, pos, ok, limited = p.backtrack(m, s); !ok {
			return false, limited
		}
	}
}

// step runs the instruction at pc, and returns the next pc and pos. It
// returns false when the instruction fails.
func (p *program) step(m *machine, s string, pc, pos int) (nextPC, nextPos int, ok bool) {
	in := &p.insts[pc]
	switch in.op {
	case opChar:
		end, ok := p.char(s, pos, in)
		return pc + 1, end, ok
	case opLoop:
		end, ok := p.loop(m, s, pc, pos)
		return pc + 1, end, ok
	case opAssert:
		return pc + 1, pos, assertAt(s, pos, byte(in.a), in.flags)
	case opBackref:
		end, cost, found := p.backref(m, s, pos, in)
		m.steps += cost
		return pc + 1, end, found
	case opSplit:
		m.stack = append(m.stack, choice{kind: choiceBranch, pc: in.a, pos: pos, trail: len(m.trail)})
		return pc + 1, pos, true
	case opJump:
		return in.a, pos, true
	case opOpen:
		m.set(2*p.groups+in.a-1, pos)
		return pc + 1, pos, true
	case opClose:
		start := m.mem[2*p.groups+in.a-1]
		m.set(2*in.a-2, min(start, pos))
		m.set(2*in.a-1, max(start, pos))
		return pc + 1, pos, true
	case opLook:
		m.looks = append(m.looks, len(m.stack))
		m.stack = append(m.stack, choice{kind: choiceMarker, negate: in.negate, pc: in.a, pos: pos, trail: len(m.trail)})
		return pc + 1, pos, true
	case opLookEnd:
		end, ok := m.lookEnd()
		return pc + 1, end, ok
	case opRepeatInit:
		m.set(in.a, 0)
		return pc + 1, pos, true
	case opRepeat:
		return m.repeat(in, pc, pos), pos, true
	case opIteration:
		m.iteration(in, pos)
		return pc + 1, pos, true
	case opRepeatEnd:
		// After the required iterations, an iteration that matches the
		// empty string fails.
		count := m.mem[in.a]
		if count >= in.min && pos == m.mem[in.a+1] {
			return pc, pos, false
		}
		m.set(in.a, count+1)
		return in.b, pos, true
	}
	panic("ecmaregex: unknown instruction")
}

// char matches one code point of the set of in at pos.
func (p *program) char(s string, pos int, in *inst) (int, bool) {
	c, size := next(s, pos, in.back)
	if size == 0 || !p.sets[in.a].has(c) {
		return pos, false
	}
	if in.back {
		return pos - size, true
	}
	return pos + size, true
}

// loop matches the code points of a set at pos: as many as a greedy loop can
// take, or the minimum of a lazy loop. A backtrack entry keeps the other
// counts.
func (p *program) loop(m *machine, s string, pc, pos int) (int, bool) {
	in := &p.insts[pc]
	set, count, end := &p.sets[in.a], 0, pos
	want := in.max
	if !in.greedy {
		want = in.min
	}
	for want < 0 || count < want {
		c, size := next(s, end, in.back)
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
		return pos, false
	}
	switch {
	case in.greedy && count > in.min:
		m.stack = append(m.stack, choice{kind: choiceGreedy, pc: pc, pos: end, trail: len(m.trail), n: count - in.min})
	case !in.greedy && in.max != in.min:
		more := -1
		if in.max >= 0 {
			more = in.max - in.min
		}
		m.stack = append(m.stack, choice{kind: choiceLazy, pc: pc, pos: end, trail: len(m.trail), n: more})
	}
	return end, true
}

// lookEnd ends a lookaround that matched. Its backtrack entries go, so a
// later failure does not try another way to match it. A negative lookaround
// fails.
func (m *machine) lookEnd() (int, bool) {
	i := m.looks[len(m.looks)-1]
	m.looks = m.looks[:len(m.looks)-1]
	marker := m.stack[i]
	m.steps += len(m.stack) - i
	m.stack = m.stack[:i]
	if marker.negate {
		m.undo(marker.trail)
		return marker.pos, false
	}
	return marker.pos, true
}

// repeat starts the next iteration of a counted group, or leaves the group.
// It returns the next pc.
func (m *machine) repeat(in *inst, pc, pos int) int {
	count := m.mem[in.a]
	switch {
	case in.max >= 0 && count >= in.max:
		return in.b
	case count < in.min:
		return pc + 1
	case in.greedy:
		m.stack = append(m.stack, choice{kind: choiceBranch, pc: in.b, pos: pos, trail: len(m.trail)})
		return pc + 1
	}
	m.stack = append(m.stack, choice{kind: choiceBranch, pc: pc + 1, pos: pos, trail: len(m.trail)})
	return in.b
}

// iteration starts an iteration of a counted group. Each iteration starts
// with the groups inside it undefined. Before the first iteration, only an
// enclosing loop can have set them, and its own iteration has cleared them.
func (m *machine) iteration(in *inst, pos int) {
	m.set(in.a+1, pos)
	if m.mem[in.a] <= 0 {
		return
	}
	for g := in.min + 1; g <= in.max; g++ {
		if m.mem[2*g-2] >= 0 {
			m.set(2*g-2, -1)
			m.set(2*g-1, -1)
		}
	}
	m.steps += in.max - in.min
}

// backtrack takes backtrack entries until one resumes the match, and returns
// its pc and pos. It returns false when no entry is left or when the match
// is past a limit.
func (p *program) backtrack(m *machine, s string) (pc, pos int, resumed, limited bool) {
	for len(m.stack) > 0 {
		m.steps++
		if m.steps > m.check && m.over() {
			return 0, 0, false, true
		}
		f := m.stack[len(m.stack)-1]
		m.stack = m.stack[:len(m.stack)-1]
		m.undo(f.trail)
		switch f.kind {
		case choiceBranch:
			return f.pc, f.pos, true, false
		case choiceMarker:
			// The lookaround did not match.
			m.looks = m.looks[:len(m.looks)-1]
			if f.negate {
				return f.pc, f.pos, true, false
			}
		case choiceGreedy:
			return f.pc + 1, p.giveBack(m, s, f), true, false
		case choiceLazy:
			if end, ok := p.takeMore(m, s, f); ok {
				return f.pc + 1, end, true, false
			}
		}
	}
	return 0, 0, false, false
}

// giveBack resumes a greedy loop with one code point less, and keeps an entry
// while the loop can give back more.
func (p *program) giveBack(m *machine, s string, f choice) int {
	loop := &p.insts[f.pc]
	_, size := next(s, f.pos, !loop.back)
	end := f.pos - size
	if loop.back {
		end = f.pos + size
	}
	if f.n > 1 {
		m.stack = append(m.stack, choice{kind: choiceGreedy, pc: f.pc, pos: end, trail: len(m.trail), n: f.n - 1})
	}
	return end
}

// takeMore resumes a lazy loop with one code point more, and keeps an entry
// while the loop can take more. It returns false when the next code point is
// not in the set.
func (p *program) takeMore(m *machine, s string, f choice) (int, bool) {
	loop := &p.insts[f.pc]
	c, size := next(s, f.pos, loop.back)
	if size == 0 || !p.sets[loop.a].has(c) {
		return 0, false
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
		m.stack = append(m.stack, choice{kind: choiceLazy, pc: f.pc, pos: end, trail: len(m.trail), n: more})
	}
	return end, true
}

// backref matches the text of the defined group of a backreference at pos. A
// reference to a group without a match matches the empty string. Cost is the
// number of code points that it reads.
func (p *program) backref(m *machine, s string, pos int, in *inst) (end, cost int, found bool) {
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
	text, fold := s[lo:hi], in.flags&flagIgnoreCase != 0
	end = pos
	for text != "" {
		var c rune
		var size int
		if in.back {
			c, size = next(text, len(text), true)
			text = text[:len(text)-size]
		} else {
			c, size = next(text, 0, false)
			text = text[size:]
		}
		d, dsize := next(s, end, in.back)
		cost++
		if dsize == 0 || c != d && !(fold && foldEqual(c, d)) {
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

// foldEqual reports whether a and b have the same simple case folding.
func foldEqual(a, b rune) bool {
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

// assertAt reports whether the assertion op holds at pos.
func assertAt(s string, pos int, op byte, flags uint8) bool {
	switch op {
	case '^':
		c, size := next(s, pos, true)
		return size == 0 || flags&flagMultiline != 0 && lineTerminator(c)
	case '$':
		c, size := next(s, pos, false)
		return size == 0 || flags&flagMultiline != 0 && lineTerminator(c)
	}
	fold := flags&flagIgnoreCase != 0
	before, size := next(s, pos, true)
	after, size2 := next(s, pos, false)
	boundary := (size > 0 && wordChar(before, fold)) != (size2 > 0 && wordChar(after, fold))
	return boundary == (op == 'b')
}

func lineTerminator(c rune) bool {
	return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029
}

// wordChar reports whether c is in WordCharacters of ECMA-262. With the i
// and u flags, the set also holds ſ and the Kelvin sign, which fold to s and k.
func wordChar(c rune, fold bool) bool {
	return c < utf8.RuneSelf && (c == '_' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z') ||
		fold && (c == 0x17f || c == 0x212a)
}
