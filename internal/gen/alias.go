package gen

import (
	"fmt"
	"strings"
)

// builtinAliases are the aliases that go-playground registers itself. Velo
// checks each one with a single helper, but an OR group expands it to report
// the same rule as go-playground.
var builtinAliases = map[string]string{
	"iscolor":         "hexcolor|rgb|rgba|hsl|hsla|cmyk",
	"country_code":    "iso3166_1_alpha2|iso3166_1_alpha3|iso3166_1_alpha_numeric",
	"eu_country_code": "iso3166_1_alpha2_eu|iso3166_1_alpha3_eu|iso3166_1_alpha_numeric_eu",
}

// expandAlternatives replaces each OR alternative that names a built-in alias
// with the alternatives of the alias. When the last alternative is an alias,
// go-playground reports that alias; otherwise it reports the expanded
// alternatives.
func expandAlternatives(group rule) (rule, error) {
	var alternatives []rule
	expanded := false
	report := ""
	for _, a := range group.alternatives {
		body, ok := builtinAliases[a.name]
		if !ok {
			alternatives, report = append(alternatives, a), ""
			continue
		}
		if a.value != "" {
			return rule{}, fmt.Errorf("%s takes no argument", a.name)
		}
		for name := range strings.SplitSeq(body, "|") {
			alternatives = append(alternatives, rule{name: name})
		}
		expanded, report = true, a.name
	}
	if !expanded {
		return group, nil
	}
	var names []string
	for _, a := range alternatives {
		if a.value == "" {
			names = append(names, a.name)
		} else {
			names = append(names, a.name+"="+a.value)
		}
	}
	return rule{name: strings.Join(names, "|"), alternatives: alternatives, report: report}, nil
}
