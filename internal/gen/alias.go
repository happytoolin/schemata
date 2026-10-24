package gen

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

// aliasDirective declares a package alias: //velo:alias name rules. It is
// the Velo form of go-playground's RegisterAlias.
const aliasDirective = "//velo:alias "

// builtinAliases are the aliases that go-playground registers itself. Velo
// checks each one with a single helper, but an OR group expands it to report
// the same rule as go-playground.
var builtinAliases = map[string]string{
	"iscolor":         "hexcolor|rgb|rgba|hsl|hsla|cmyk",
	"country_code":    "iso3166_1_alpha2|iso3166_1_alpha3|iso3166_1_alpha_numeric",
	"eu_country_code": "iso3166_1_alpha2_eu|iso3166_1_alpha3_eu|iso3166_1_alpha_numeric_eu",
}

// structuralRules change how go-playground reads a tag, so an alias cannot
// have their names, as in go-playground.
var structuralRules = []string{"dive", "keys", "endkeys", "structonly", "nostructlevel", "omitempty", "omitnil", "omitzero", "required", "isdefault", "-"}

// readAliases adds the alias directives of file to aliases.
func readAliases(file *ast.File, aliases map[string]string) error {
	for _, group := range file.Comments {
		for _, c := range group.List {
			text, ok := strings.CutPrefix(c.Text, aliasDirective)
			if !ok {
				if strings.HasPrefix(c.Text, strings.TrimSpace(aliasDirective)) {
					return fmt.Errorf("malformed alias directive %q", c.Text)
				}
				continue
			}
			name, rules, _ := strings.Cut(strings.TrimSpace(text), " ")
			rules = strings.TrimSpace(rules)
			if name == "" || rules == "" || strings.ContainsFunc(name, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
			}) {
				return fmt.Errorf("alias directive needs a name of letters, digits, or underscores and its rules: %q", c.Text)
			}
			if slices.Contains(structuralRules, name) {
				return fmt.Errorf("alias %s cannot replace a rule that changes how a tag is read", name)
			}
			if _, ok := aliases[name]; ok {
				return fmt.Errorf("duplicate alias %s", name)
			}
			aliases[name] = rules
		}
	}
	return nil
}

// checkAliases expands every alias once, so a syntax error or a cycle fails
// even in an unused alias.
func checkAliases(aliases map[string]string) error {
	for name := range aliases {
		if _, err := parseRules(name, aliases); err != nil {
			return fmt.Errorf("alias %s: %w", name, err)
		}
	}
	return nil
}

// expandRules reads the rules of tag and expands its aliases. report is the
// alias whose rules tag holds. go-playground reports a rule from an alias
// with the name of the innermost alias.
func expandRules(tag string, aliases map[string]string, report string, stack []string) ([]rule, error) {
	var rules []rule
	for text := range strings.SplitSeq(tag, ",") {
		if body, ok := aliases[text]; ok {
			if slices.Contains(stack, text) {
				return nil, fmt.Errorf("alias %s refers to itself", text)
			}
			expanded, err := expandRules(body, aliases, text, append(stack, text))
			if err != nil {
				return nil, err
			}
			rules = append(rules, expanded...)
			continue
		}
		r, err := parseRule(text)
		if err != nil {
			return nil, err
		}
		if len(r.alternatives) > 0 {
			if r, err = expandAlternatives(r, aliases, stack); err != nil {
				return nil, err
			}
		}
		if _, ok := builtinAliases[text]; ok {
			// A built-in alias is the innermost alias of its own rules.
			r.report = text
		}
		if r.report == "" {
			r.report = report
		}
		rules = append(rules, r)
	}
	return rules, nil
}

// expandAlternatives replaces each OR alternative that names an alias with
// the alternatives of the alias. A known rule wins over an alias here, as in
// go-playground. When the last alternative comes from an alias, go-playground
// reports that alias; otherwise it reports the expanded alternatives.
func expandAlternatives(group rule, aliases map[string]string, stack []string) (rule, error) {
	var alternatives []rule
	expanded := false
	report := ""
	for _, a := range group.alternatives {
		body, ok := aliases[a.name]
		if !ok || knownRule(a.name) {
			// A go-playground validator wins over an alias in an OR group.
			body, ok = builtinAliases[a.name]
		}
		if !ok {
			alternatives, report = append(alternatives, a), ""
			continue
		}
		if a.value != "" {
			return rule{}, fmt.Errorf("alias %s takes no argument", a.name)
		}
		if slices.Contains(stack, a.name) {
			return rule{}, fmt.Errorf("alias %s refers to itself", a.name)
		}
		inner, err := expandRules(body, aliases, a.name, append(stack, a.name))
		if err != nil {
			return rule{}, err
		}
		if len(inner) != 1 {
			return rule{}, fmt.Errorf("alias %s in an OR group must hold one rule or one OR group", a.name)
		}
		if len(inner[0].alternatives) == 0 {
			alternatives = append(alternatives, rule{name: inner[0].name, value: inner[0].value})
		} else {
			alternatives = append(alternatives, inner[0].alternatives...)
		}
		expanded, report = true, inner[0].report
	}
	if !expanded {
		return group, nil
	}
	var names []string
	for _, a := range alternatives {
		if omissionRule(a.name) || conditionalRule(a.name) || enumRule(a.name) || slices.Contains([]string{"dive", "keys", "endkeys", "required", "isdefault"}, a.name) {
			return rule{}, fmt.Errorf("%s cannot be an OR alternative", a.name)
		}
		if a.value == "" {
			names = append(names, a.name)
		} else {
			names = append(names, a.name+"="+a.value)
		}
	}
	return rule{name: strings.Join(names, "|"), alternatives: alternatives, report: report}, nil
}

// knownRule reports whether name is a rule that Velo checks without an
// alias. Built-in aliases are not in this list.
func knownRule(name string) bool {
	if _, ok := stringRules[name]; ok && builtinAliases[name] == "" {
		return true
	}
	if _, ok := stringMatchers[name]; ok {
		return true
	}
	if _, ok := numberRules[name]; ok && builtinAliases[name] == "" {
		return true
	}
	if _, ok := digestLengths[name]; ok {
		return true
	}
	return omissionRule(name) || conditionalRule(name) || lengthRule(name) || enumRule(name) || slices.Contains(otherRules, name)
}

// otherRules are the rules that rule conditions handle by name.
var otherRules = []string{
	"dive", "keys", "endkeys", "structonly", "nostructlevel", "required", "isdefault", "eq", "ne", "unique", "validateFn",
	"eqfield", "nefield", "gtefield", "gtfield", "ltefield", "ltfield",
	"eqcsfield", "necsfield", "gtecsfield", "gtcsfield", "ltecsfield", "ltcsfield",
	"port", "latitude", "longitude", "spicedb", "luhn_checksum", "iso3166_1_alpha_numeric", "iso3166_1_alpha_numeric_eu",
	"iso4217_numeric", "postcode_iso3166_alpha2", "postcode_iso3166_alpha2_field", "fieldcontains", "fieldexcludes",
	"json", "boolean", "number", "numeric", "mimetype", "datetime", "finite",
}
