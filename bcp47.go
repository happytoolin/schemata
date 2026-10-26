package velo

import "github.com/happytoolin/velo/internal/bcp47"

// BCP47LanguageTag reports whether golang.org/x/text/language.Parse accepts s,
// as go-playground's bcp47_language_tag does. Letter case does not matter and
// '_' separates subtags like '-'. Each subtag that x/text reads must be
// known, so "en-US" passes and "en-XY" fails. x/text also accepts its
// grandfathered tags, such as "i-klingon", "root", and "en-US-POSIX".
//
// It follows the x/text parser step by step, with its quirks: x/text stops
// reading at a subtag that does not fit a -t extension, so "en-t-en-us-ab-!"
// passes.
func BCP47LanguageTag(s string) bool { return bcp47.LanguageTag(s) }

// BCP47StrictLanguageTag reports whether s passes go-playground's
// bcp47_strict_language_tag rule. The tag must match the RFC 5646 syntax
// after go-playground lowers it with strings.ToLower, and:
//   - the language is a canonical x/text code, so "deu" fails and "de"
//     passes;
//   - each extended language is in the IANA registry and the tag starts
//     with its prefix language;
//   - the script, a two-letter region, and the variants are known to x/text;
//   - a three-digit region and each variant are in the IANA registry;
//   - golang.org/x/text/language.ParseExtension accepts the extensions, so
//     a tag usually has at most one extension.
//
// Irregular and regular grandfathered tags such as "i-klingon" pass, and so
// does a private use tag of one subtag such as "x-a".
func BCP47StrictLanguageTag(s string) bool { return bcp47.StrictLanguageTag(s) }
