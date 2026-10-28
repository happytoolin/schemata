package gen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// walkRules are the rules that walk and walkMap handle before they ask
// ruleContext.condition.
var walkRules = []string{"dive", "keys", "endkeys", "structonly", "nostructlevel"}

// knownRule reports whether the generator has a rule with this name.
// condition returns an "unknown rule" error only after every other branch.
func knownRule(name string) (known bool) {
	if omissionRule(name) || conditionalRule(name) || slices.Contains(walkRules, name) {
		return true
	}
	g := &generator{models: map[string]model{}, named: map[string]namedType{}, conversions: map[*ast.Ident]string{},
		namedScalars: map[*ast.Ident]bool{}, typeNames: map[ast.Expr]string{}, methods: map[string]method{},
		funcs: map[string]method{}, selected: map[string]bool{}, packages: map[string]*sourcePackage{},
		valuers: map[*ast.Ident]bool{}}
	c := &ruleContext{typ: ast.NewIdent("string"), kind: "string", basic: "string", expr: "v", valueExpr: "v"}
	defer func() {
		// A branch that panics without a full context is past the name check.
		if recover() != nil {
			known = true
		}
	}()
	_, err := c.condition(g, rule{name: name})
	return err == nil || !strings.HasPrefix(err.Error(), "unknown rule")
}

// TestRulesDocumented checks that docs/rules.md names each rule that the
// generator has, and that the generator has each rule in the tables of that
// page.
func TestRulesDocumented(t *testing.T) {
	raw, err := os.ReadFile("../../docs/rules.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	mentioned := mentionedNames(doc)
	known := 0
	for name := range generatorStrings(t) {
		if knownRule(name) {
			known++
			if !mentioned[name] {
				t.Errorf("docs/rules.md does not name rule %s", name)
			}
		}
	}
	if known < 150 {
		t.Fatalf("found only %d rules in the generator", known)
	}
	checkTableRules(t, doc)
}

// inlineCode matches inline code in Markdown.
var inlineCode = regexp.MustCompile("`([^`]+)`")

// mentionedNames returns the names in the inline code of doc. The name of
// a rule with an argument, such as min=1, is the text before "=".
func mentionedNames(doc string) map[string]bool {
	mentioned := map[string]bool{}
	// Inline code never spans lines, and a fence line holds no rule.
	for line := range strings.Lines(doc) {
		if strings.HasPrefix(line, "```") {
			continue
		}
		for _, m := range inlineCode.FindAllStringSubmatch(line, -1) {
			name, _, _ := strings.Cut(m[1], "=")
			mentioned[name] = true
		}
	}
	return mentioned
}

// generatorStrings returns the string literals of the generator that can be
// rule names. The generator's rule names are among its string literals.
func generatorStrings(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	identifier := regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	candidates := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err == nil && identifier.MatchString(s) {
					candidates[s] = true
				}
			}
			return true
		})
	}
	return candidates
}

// checkTableRules checks that the generator has each rule in the tables of
// doc. Each table row lists rules in its first cell, except the format
// table, which lists them in its second cell.
func checkTableRules(t *testing.T, doc string) {
	t.Helper()
	for line := range strings.Lines(doc) {
		cells := strings.Split(strings.ReplaceAll(line, `\|`, " "), "|")
		if len(cells) < 4 || !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "|---") {
			continue
		}
		cell := cells[1]
		if !strings.Contains(cell, "`") {
			cell = cells[2]
		}
		for _, m := range inlineCode.FindAllStringSubmatch(cell, -1) {
			name, _, _ := strings.Cut(m[1], "=")
			if name != "-" && !knownRule(name) {
				t.Errorf("docs/rules.md lists rule %s, which the generator does not have", name)
			}
		}
	}
}
