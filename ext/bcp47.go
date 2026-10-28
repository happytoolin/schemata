package ext

import (
	"regexp"
	"slices"
	"strings"
	"sync"

	"golang.org/x/text/language"
)

// bcp47LanguageTagRe is go-playground's RFC 5646 language tag syntax.
var bcp47LanguageTagRe = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(strings.Join([]string{
		// group 1:
		`^(`,
		// irregular
		`en-gb-oed|i-ami|i-bnn|i-default|i-enochian|i-hak|i-klingon|i-lux|i-mingo|i-navajo|i-pwn|i-tao|i-tay|i-tsu|`,
		`sgn-be-fr|sgn-be-nl|sgn-ch-de|`,
		// regular
		`art-lojban|cel-gaulish|no-bok|no-nyn|zh-guoyu|zh-hakka|zh-min|zh-min-nan|zh-xiang|`,
		// privateuse
		`x-[a-z0-9]{1,8}`,
		`)$`,

		`|`,

		// langtag
		`^`,
		`((?:[a-z]{2,3}(?:-[a-z]{3}){0,3})|[a-z]{4}|[a-z]{5,8})`, // group 2: language
		`(?:-([a-z]{4}))?`,          // group 3: script
		`(?:-([a-z]{2}|[0-9]{3}))?`, // group 4: region
		`(?:-((?:[a-z0-9]{5,8}|[0-9][a-z0-9]{3})(?:-(?:[a-z0-9]{5,8}|[0-9][a-z0-9]{3}))*))?`, // group 5: variant
		`(?:-((?:[a-wyz0-9](?:-[a-z0-9]{2,8})+)(?:-(?:[a-wyz0-9](?:-[a-z0-9]{2,8})+))*))?`,   // group 6: extension
		`(?:-x(?:-[a-z0-9]{1,8})+)?`,
		`$`,
	}, ""))
})

// BCP47StrictLanguageTag reports whether s is a BCP 47 language tag after
// strings.ToLower, as go-playground's bcp47_strict_language_tag rule checks
// it. The tag matches the RFC 5646 syntax, and:
//   - the language is the shortest x/text code, so "deu" fails and "de"
//     passes;
//   - each extended language is in the IANA registry, and the tag starts
//     with one of its prefixes;
//   - x/text knows the script, a two-letter region, and each variant;
//   - the IANA registry holds a three-digit region and each variant;
//   - golang.org/x/text/language.ParseExtension accepts the extensions.
//
// Irregular and regular grandfathered tags, such as "i-klingon", and a
// private use tag, such as "x-a", pass.
func BCP47StrictLanguageTag(s string) bool {
	lower := strings.ToLower(s)
	m := bcp47LanguageTagRe().FindStringSubmatch(lower)
	if m == nil {
		return false
	}
	if m[1] != "" {
		return true
	}
	lang, script, region, variant, extension := m[2], m[3], m[4], m[5], m[6]
	return strictLanguage(lang, lower+"-") && strictScript(script) && strictRegion(region) &&
		strictVariant(variant) && strictExtension(extension)
}

// strictLanguage checks the language and extended language subtags. tag is
// the lowercase tag and a final "-".
func strictLanguage(lang, tag string) bool {
	switch n := len(lang); {
	case strings.Contains(lang, "-"):
		parts := strings.Split(lang, "-")
		if !shortestBase(parts[0]) {
			return false
		}
		for _, e := range parts[1:] {
			prefixes, ok := iana_subtag_registry_extlangs[e]
			if !ok {
				return false
			}
			if len(prefixes) > 0 && !slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(tag, p) }) {
				return false
			}
		}
		return true
	case n <= 3:
		return shortestBase(lang)
	default:
		// The registry has no language subtag of 4 or 5–8 letters.
		return false
	}
}

// shortestBase reports whether x/text reads lang as a language and writes it
// as the same code, which is the shortest code of the language.
func shortestBase(lang string) bool {
	base, err := language.ParseBase(lang)
	return err == nil && base.String() == lang
}

// strictScript checks an ISO 15924 script subtag.
func strictScript(script string) bool {
	if script == "" {
		return true
	}
	_, err := language.ParseScript(script)
	return err == nil
}

// strictRegion checks an ISO 3166-1 or UN M.49 region subtag. x/text accepts
// more M.49 codes than the IANA registry, so the registry decides them.
func strictRegion(region string) bool {
	switch len(region) {
	case 0:
		return true
	case 2:
		_, err := language.ParseRegion(region)
		return err == nil
	}
	_, ok := iana_subtag_registry_m49_codes[region]
	return ok
}

// strictVariant checks each registered variant subtag.
func strictVariant(variant string) bool {
	if variant == "" {
		return true
	}
	for v := range strings.SplitSeq(variant, "-") {
		if _, err := language.ParseVariant(v); err != nil {
			return false
		}
		if _, ok := iana_subtag_registry_variants[v]; !ok {
			return false
		}
	}
	return true
}

// strictExtension checks the extension subtags.
func strictExtension(extension string) bool {
	if extension == "" {
		return true
	}
	_, err := language.ParseExtension(extension)
	return err == nil
}
