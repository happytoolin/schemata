// Records whether Node accepts each pattern with the u flag, and whether each
// pattern of the match cases and of the test suite matches each input. The Go
// test TestECMARegexCorpus checks Schemata's ECMA-262 parser and matcher against
// the results.
// Usage: node scripts/ecma-regex-corpus.mjs > internal/ecmaregex/testdata/ecma-regex-corpus.json
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { setFlagsFromString } from "node:v8";

// After many patterns, the machine code of V8 can ignore an i modifier, and the
// result then changes from run to run. The bytecode interpreter gives stable
// results.
setFlagsFromString("--regexp-interpret-all");

const suite = new URL("../jsonschema/testdata/json-schema-suite/", import.meta.url).pathname;

// Edge cases of the Pattern grammar and its early errors in ECMA-262 2025.
const cases = [
  // Disjunctions, groups, and assertions.
  "", "|", "||", "a|", "|a", "(|)", "()", "(?:)", "(?:a|)", "(?=)", "(?!)", "(?<=)", "(?<!)",
  "(?<=a)(?<!b)(?=c)(?!d)", "(?<=a+)b", "(?<!a{2,})b", "(", ")", "a)", "(a", "((a)", "(a))", "(?", "(?)",
  "(?a)", "(?P<x>y)", "(?P=x)", "(?#x)", "(?i)a", "(?ims)a", "(?<", "(?<a", "(?<a>", "(?<>a)",
  // Group modifiers.
  "(?i:a)", "(?m:a)", "(?s:a)", "(?ims:a)", "(?-i:a)", "(?i-m:a)", "(?i-:a)", "(?-ims:a)",
  "(?ims-:a)", "(?-:a)", "(?ii:a)", "(?i-i:a)", "(?i-m-s:a)", "(?x:a)", "(?I:a)", "(?i", "(?i-",
  "(?i:", "(?i:a", "(?:", "(?=",
  // Quantifiers.
  "a*", "a+", "a?", "a*?", "a+?", "a??", "a{2}", "a{2,}", "a{2,3}", "a{2}?", "a{2,}?", "a{2,3}?",
  "a{0}", "a{0001,2}", "a{01}", "a{1,1}", "a{2,1}", "a{10,9}", "a{9,10}", "a{99999999999999999999}",
  "a{99999999999999999999,}", "a{99999999999999999998,99999999999999999999}",
  "a{99999999999999999999,99999999999999999998}", "a{1001}", "a**", "a+*", "a???", "a{1}{1}",
  "x{2,3}{4}", "a*{1}", "*a", "+a", "?a", "{1}", "a{", "a{1", "a{1,", "a{1,2", "a{a}", "a{1,a}",
  "a{,}", "a{,5}", "a{ 1}", "a{1 }", "a{-1}", "a{+1}", "a|*", "(*)", "(?:*)", "^*", "$+", "\\b*",
  "\\B{2}", "(?=a)?", "(?!a){1}", "(?<=a)*", "(?<!a)+", "(?:a)*", "()+",
  // Lone brackets.
  "{", "}", "]", "a]", "a}", "[]]", "{}", "}a", "a{}",
  // Escapes.
  "\\", "a\\", "\\/", "\\^\\$\\\\\\.\\*\\+\\?\\(\\)\\[\\]\\{\\}\\|", "\\ ", "\\\u{e9}", "\\-", "\\_", "\\a",
  "\\e", "\\z", "\\Z", "\\A", "\\G", "\\h", "\\R", "\\X", "\\N", "\\q", "\\i", "\\y", "\\o", "\\g",
  "\\f\\n\\r\\t\\v", "\\0", "\\00", "\\01", "\\0a", "\\cJ", "\\ca", "\\cZ", "\\c0", "\\c_", "\\c",
  "\\c ", "\\x41", "\\x4", "\\x4g", "\\xg1", "\\x", "\\u0041", "\\u004", "\\u004g", "\\u", "\\u{41}",
  "\\u{}", "\\u{0000000041}", "\\u{10FFFF}", "\\u{110000}", "\\u{FFFFFFFFFFFFFFFF}", "\\u{41", "\\u{g}",
  "\\u{-1}", "\\u{+1}", "\\uD83D", "\\uDE00", "\\uD83D\\uDE00", "\\uDE00\\uD83D", "\\uD83D\\u{DE00}",
  "\\u{D83D}\\u{DE00}", "\\u{1F600}", "\\d\\D\\w\\W\\s\\S", "\\b\\B",
  // Backreferences.
  "\\1", "(a)\\1", "\\1(a)", "(a)\\2", "\\8", "\\9", "(a)\\10", "\\10(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)",
  "\\11(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)", "(a)\\01", "(a)\\1a", "(a)(?:\\1)", "(?<a>x)\\1", "\\k",
  "\\k<", "\\k<a", "\\k<a>", "(?<a>)\\k<a", "(?<a>x)\\k<a>", "\\k<a>(?<a>x)", "(?<a>x)\\k<b>",
  "(?<a>x)\\k<\\u0061>", "(?<\\u0061>x)\\k<a>", "(?<a>x)\\ka", "(?<a>x)\\k<a>\\k<a>",
  // Group names.
  "(?<a>x)", "(?<abc>x)", "(?<a1>x)", "(?<1a>x)", "(?<a-b>x)", "(?<a b>x)", "(?<$>x)", "(?<_>x)",
  "(?<$a_1>x)", "(?<\u{200c}>x)", "(?<a\u{200c}>x)", "(?<a\u{200d}>x)", "(?<a\u{b7}>x)", "(?<\u{b7}>x)",
  "(?<\u{130}>x)", "(?<\u{2118}>x)", "(?<a\u{2118}>x)", "(?<\u{309b}>x)", "(?<a\u{1369}>x)", "(?<\u{1369}>x)",
  "(?<\u{2e2f}>x)", "(?<a\u{30fb}>x)", "(?<a\u{ff65}>x)", "(?<\u{2160}>x)", "(?<a\u{301}>x)", "(?<\u{301}>x)",
  "(?<a\u{660}>x)", "(?<\u{660}>x)", "(?<a\u{203f}>x)", "(?<\u{203f}>x)", "(?<\u{e9}>x)", "(?<\u{3a9}>x)",
  "(?<\u{4e00}>x)", "(?<\u{1d400}>x)", "(?<\u{1d400}>x)", "(?<\u{1f600}>x)", "(?<a\u{a0}>x)",
  "(?<\\u0041>x)", "(?<\\u{41}>x)", "(?<\\u{1d400}>x)", "(?<\\uD835\\uDC00>x)", "(?<\\uD835>x)",
  "(?<a\\uDC00>x)", "(?<\\u0031>x)", "(?<a\\u0031>x)", "(?<\\u002D>x)", "(?<\\x41>x)", "(?<\\u{110000}>x)",
  "(?<\\u{}>x)", "(?<\\u004>x)", "(?<\\>x)", "(?<a\\>x)",
  // Duplicate group names.
  "(?<a>x)(?<a>y)", "(?<a>x)|(?<a>y)", "(?<a>x)|(?<a>y)|(?<a>z)", "((?<a>x)|(?<a>y))(?<a>z)",
  "(?<a>x)(?:y|(?<a>z))", "(?:(?<a>x)|(?<a>y))\\k<a>", "(?<a>(?<a>x))", "(?<a>x)|((?<a>y)|(?<a>z))",
  "((?<a>x)|(?<b>y))|(?<a>z)", "(?:(?<a>x)|y)(?:(?<a>z)|w)", "(?<a>.)(?:\\k<a>|(?<a>.))",
  "(?:(?<a>x)|(?<a>y))|(?<a>z)", "(?:(?<a>x)(?<a>y)|z)", "(?<a>x)|(?<\\u0061>y)", "(?<a>x)(?<\\u0061>y)",
  "()|(?:x|(?<a>y))(?:z|(?<a>w))",
  // Character classes.
  "[]", "[^]", "[a]", "[^a]", "[a-z]", "[z-a]", "[a-a]", "[-]", "[--]", "[---]", "[--a]", "[a--]",
  "[a-]", "[-a]", "[^-]", "[a-b-c]", "[a-b--c]", "[\\w-]", "[-\\w]", "[\\w-a]", "[a-\\w]", "[\\s-\\d]",
  "[\\s-]", "[\\]]", "[[]", "[\\[]", "[]-a]", "[a\\-z]", "[\\-]", "[\\b]", "[\\B]", "[\\0]", "[\\00]",
  "[\\1]", "[\\8]", "[\\k<a>]", "(?<a>x)[\\k<a>]", "[\\c_]", "[\\c1]", "[\\cJ]", "[\\c]", "[\\x41-\\x5a]",
  "[\\u0041-\\u005a]", "[\\u{41}-\\u{5a}]", "[\\u{5a}-\\u{41}]", "[\u{1f600}-\u{1f601}]", "[\u{1f601}-\u{1f600}]",
  "[\\uD83D\\uDE00-\\uD83D\\uDE01]", "[\\uD83D-\\uDE00]", "[\\uDE00-\\uD83D]", "[\\u{110000}]", "[\\/]",
  "[\\.]", "[\\^]", "[\\$]", "[\\{]", "[\\|]", "[\\a]", "[\\-a]", "[a", "[a-", "[a-z", "[\\", "[^",
  "[\\d\\D\\w\\W\\s\\S]", "[\\p{L}]", "[\\P{L}]", "[\\p{L}-z]", "[a-\\p{L}]", "[\\p{L}--]", "[a&&b]",
  "[a--b]", "[[a]]", "[\\q{a}]",
  // Properties.
  "\\p{Lu}", "\\p{lu}", "\\p{LU}", "\\p{L}", "\\p{Letter}", "\\p{letter}", "\\p{LC}", "\\p{Cased_Letter}",
  "\\p{digit}", "\\p{punct}", "\\p{cntrl}", "\\p{Combining_Mark}", "\\p{Cn}", "\\p{Unassigned}", "\\p{Cs}",
  "\\p{Co}", "\\p{gc=Lu}", "\\p{GC=Lu}", "\\p{gc=lu}", "\\p{General_Category=Letter}",
  "\\p{general_category=Letter}", "\\p{General_Category=L}", "\\p{gc=Any}", "\\p{gc}", "\\p{General_Category}",
  "\\p{Script=Latin}", "\\p{Script=Latn}", "\\p{Script=latin}", "\\p{sc=Grek}", "\\p{sc=Greek}",
  "\\p{sc=Qaai}", "\\p{sc=Zinh}", "\\p{sc=Inherited}", "\\p{sc=Qaac}", "\\p{sc=Copt}", "\\p{sc=Hrkt}",
  "\\p{sc=Katakana_Or_Hiragana}", "\\p{sc=Zzzz}", "\\p{sc=Unknown}", "\\p{sc=Zyyy}", "\\p{sc=Common}",
  "\\p{sc=Sidetic}", "\\p{sc=Sidt}", "\\p{sc=Tolong_Siki}", "\\p{sc=Beria_Erfe}", "\\p{sc=Lu}",
  "\\p{Script_Extensions=Latin}", "\\p{scx=Grek}", "\\p{scx=Zinh}", "\\p{scx=Unknown}", "\\p{scx=Foo}",
  "\\p{Script=Foo}", "\\p{sc}", "\\p{Script}", "\\p{Any}", "\\p{any}", "\\p{ASCII}", "\\p{ascii}",
  "\\p{Assigned}", "\\p{ASCII_Hex_Digit}", "\\p{AHex}", "\\p{Alphabetic}", "\\p{Alpha}", "\\p{White_Space}",
  "\\p{space}", "\\p{ID_Start}", "\\p{IDS}", "\\p{ID_Continue}", "\\p{XIDC}", "\\p{Emoji}",
  "\\p{Emoji_Presentation}", "\\p{EBase}", "\\p{Extended_Pictographic}", "\\p{ExtPict}", "\\p{RI}",
  "\\p{Regional_Indicator}", "\\p{Changes_When_NFKC_Casefolded}", "\\p{CWKCF}", "\\p{Hyphen}",
  "\\p{Other_Alphabetic}", "\\p{Prepended_Concatenation_Mark}", "\\p{ID_Compat_Math_Start}",
  "\\p{InCB}", "\\p{Basic_Emoji}", "\\p{RGI_Emoji}", "\\p{Emoji_Keycap_Sequence}", "\\p{Line_Break=AL}",
  "\\p{Block=Basic_Latin}", "\\p{L=Y}", "\\p{ASCII=Y}", "\\p{=Lu}", "\\p{gc=}", "\\p{gc==Lu}",
  "\\p{sc=Latin=x}", "\\p{Lu }", "\\p{ Lu}", "\\p{L-u}", "\\p{}", "\\p{Lu", "\\p", "\\pL", "\\p{L}}",
  "\\p{1}", "\\p{gc1=Lu}", "\\p{sc=Latin1}", "\\P{Lu}", "\\P{Any}", "\\P{sc=Grek}", "\\P{scx=Grek}",
  "\\P{Basic_Emoji}",
  // Other atoms.
  ".", "^$", "a^b", "[^.]", "\u{1f600}", "\u{2028}", "\n", "/", "a/b", "\u0000",
];

// Patterns and the inputs to match them with. The pattern keyword matches with
// RegExp.prototype.test and the u flag, so a match can start at any index.
const matchCases = [
  // Atoms, anchors, and quantifiers.
  ["abc", ["abc", "xabcx", "ab", ""]],
  ["^abc$", ["abc", "abc\n", "\nabc", "xabc"]],
  ["^$", ["", "\n", "a"]],
  [".", ["a", "\u{1f600}", "\0", "", "\n", "\r", "\u2028", "\u2029", "\u0085"]],
  ["^.$", ["\u{1f600}", "\ud83d\ude00", "ab"]],
  ["^a*$", ["", "aaa", "ab"]],
  ["^a+?b{2}c{1,}d{0,1}$", ["abbc", "aabbccd", "abc", "abbcdd"]],
  ["^(?:ab|a)(?:c|bc)$", ["abc", "ac", "abbc", "bc"]],
  ["^(a|ab)(c|bcd)(d*)$", ["abcd", "acd", "abc"]],
  ["^\\u{1F600}+$", ["\u{1f600}\u{1f600}", "\ud83d"]],
  ["^\u{1f432}*$", ["", "\u{1f432}\u{1f432}", "\u{1f409}"]],
  ["^[\u{1f600}-\u{1f64f}]$", ["\u{1f600}", "\u{1f64f}", "\u{1f650}"]],
  ["^\\x41\\u0042\\cC\\0$", ["AB\u0003\0", "AB\u0003"]],
  ["^\\/\\.\\*$", ["/.*", "/a*"]],
  ["^[\\b]$", ["\b", "b"]],
  ["\\bb\\B", ["a bc", "ab c", "a b"]],
  // V8 also tries a match between the two halves of a surrogate pair.
  ["\\B", ["a\u{1f600}a", "ab"]],
  ["^\\uD83D\\uDE00$", ["\u{1f600}", "a"]],
  ["^[\\uD83D]?$", ["", "a", "\u{1f600}"]],
  // Character class escapes.
  ["^\\d\\w$", ["1_", "9Z", "\u0663a", "1\u00e9", "1\u017f"]],
  ["^\\D\\W$", ["\u0663\u00e9", "1\u00e9", "a_"]],
  ["^\\s+$", [" \t\n\v\f\r\u00a0\u1680\u2000\u200a\u2028\u2029\u202f\u205f\u3000\ufeff", "\u180e", "\u200b", "\u001c", "\u0085"]],
  ["^\\S$", ["a", "\u200b", " ", "\ufeff"]],
  ["^[\\s\\d]+$", [" 1\ufeff", "a"]],
  ["^[\\S]$", ["a", "\u200b", " ", "\ufeff"]],
  ["^[^\\S\\s]?$", ["", "a"]],
  ["^[\\w-]+$", ["a-b_", "a.b"]],
  ["^[^\\d\\W]+$", ["a_", "a1"]],
  // Classes.
  ["^[]$", ["", "a"]],
  ["^[^]$", ["\n", "\u{1f600}", ""]],
  ["^[a-c-e]+$", ["a-e", "d"]],
  ["^[\\]\\-^]+$", ["]-^", "a"]],
  // Property escapes.
  ["^\\p{Lu}\\p{Letter}\\P{L}$", ["\u03a9\u00e91", "Ab!", "ab1", "Abc"]],
  ["^\\p{digit}+$", ["\u06634", "a"]],
  ["^\\p{Script=Greek}\\p{sc=Latn}$", ["\u03a9a", "a\u03a9"]],
  ["^[\\p{ASCII}\u00e9]+$", ["a\u00e9~", "\u03a9"]],
  ["^\\P{ASCII}$", ["\u00e9", "a"]],
  ["^\\p{LC}$", ["a", "\u0345"]],
  ["^\\p{White_Space}+$", [" \u3000\u2029", "a", "\u200b"]],
  ["^\\p{Emoji}\\p{RI}$", ["\u{1f600}\u{1f1e6}", "a\u{1f1e6}"]],
  ["^\\p{ID_Start}\\p{ID_Continue}*$", ["a1", "\u00e9\u0301", "1a"]],
  ["^\\p{scx=Hira}$", ["\u30fc", "\u3042", "a"]],
  ["^\\p{sc=Hira}$", ["\u3042", "\u30fc"]],
  ["^\\P{scx=Hira}$", ["a", "\u30fc"]],
  ["^\\p{scx=Grek}$", ["\u0342", "\u03a9", "a"]],
  ["^\\p{sc=Unknown}\\p{scx=Zzzz}$", ["\u0378\u0378", "a\u0378"]],
  ["^\\p{Assigned}$", ["a", "\u0378"]],
  ["^[\\P{Any}]$", ["a", ""]],
  ["^[^\\P{Any}]$", ["a", "\u{10ffff}", ""]],
  ["^\\P{Any}?$", ["", "a"]],
  ["^[\\P{ASCII}a]$", ["\u00e9", "a", "b"]],
  ["^[^\\P{L}\\d]+$", ["ab", "a1"]],
  // Modifiers. Under i, case folding is simple case folding.
  ["^(?i:a)b$", ["ab", "Ab", "aB"]],
  ["^(?i:[a-c]\\w)$", ["B\u017f", "b\u212a", "d1"]],
  ["^(?i:\\W)$", ["!", "\u017f", "\u212a", "s"]],
  ["^(?i:[^\\W])$", ["\u017f", "s", "!"]],
  ["^(?i:a(?-i:b))$", ["Ab", "AB"]],
  ["^(?i:\\u0130)$", ["\u0130", "i", "I"]],
  ["^(?i:\\u0131)$", ["\u0131", "i", "I"]],
  ["^(?i:\u03c3)$", ["\u03a3", "\u03c2", "s"]],
  ["^(?i:[\u03c3])$", ["\u03a3", "\u03c2", "s"]],
  ["^(?i:\\u{10400})$", ["\u{10428}", "\u{10400}", "a"]],
  ["^(?i:[\\u{212A}\\u017F\\u00B5\\u212B\\u1E9E\\u0178])+$", ["kKsS\u03bc\u039c\u00e5\u00c5\u00df\u00ff"]],
  ["^(?i:\\p{Lu})$", ["a", "A", "1"]],
  ["^(?i:\\P{Lu})$", ["a", "A", "1", "\u03d2"]],
  ["^(?i:[^\\P{Ll}])$", ["\u0138", "a", "A", "1"]],
  ["^(?i:\\p{LC})$", ["\u0345", "a", "1"]],
  ["^(?i:\\p{Ll}\\P{ASCII})$", ["A\u212a", "Ak", "AK"]],
  ["^(?s:a.b)$", ["a\nb", "a\u2028b", "a\rb"]],
  ["^(?s:(?-s:.))$", ["a", "\n"]],
  ["^(?i-s:.)$", ["a", "\n"]],
  // A literal under i. V8 does not fold these code points in a modifier
  // group, so ecmaSpecDifferences holds the result of the specification.
  ["^(?i:\\u{212A})$", ["K", "k"]],
  ["^(?i:\\u017F)$", ["S", "s"]],
  ["^(?i:\\u039C)$", ["\u00b5"]],
  ["^(?i:\\u03BC)$", ["\u00b5"]],
  ["^(?i:\\u212B)$", ["\u00c5", "\u00e5"]],
  ["^(?i:\\u{1E9E})$", ["\u00df", "\u1e9e", "ss"]],
  ["^(?i:\\u0178)$", ["\u00ff"]],
  // A class escape after a modifier group does not have its flags. V8 gives
  // \w and \W after the group the word characters of the i flag.
  ["^(?i:a)\\W$", ["a\u017f", "a\u212a", "a!"]],
  ["^(?i:a)\\w$", ["a\u212a", "ak"]],
  ["^(?i:a)(?:\\W)$", ["a\u017f"]],
  // V8 does not find this match after a code point outside the BMP.
  ["(?i:\\p{L}\u00e9)|\\p{L}\\S\u00e9", ["\u{1f600}s\u00c9", "s\u00c9"]],
  // The backtracking engine runs the patterns below. Lookarounds.
  ["(?=a)", ["a", "ba", "", "b"]],
  ["^(?!a)", ["b", "", "a"]],
  ["(?<=a)b", ["ab", "b", "cb"]],
  ["(?<!a)b", ["b", "cb", "ab"]],
  ["(?<!^|\\d)x", ["ax", "x", "1x"]],
  ["(?<=\\p{Lu})b", ["Ab", "ab"]],
  ["(?<=(?i:[a-c]))d", ["Bd", "dd"]],
  ["(?<=\u{1f600})a", ["\u{1f600}a", "a"]],
  ["(?<=^.)a", ["\u{1f600}a", "xxa"]],
  ["^(?=.*\\d)(?=.*[a-z])\\S{6,}$", ["abc123", "abcdef", "123456", "ab 123"]],
  ["^(?:(?!ab).)*$", ["aabb", "aab", "ba"]],
  // Backreferences. A reference to a group without a match matches empty.
  ["^(?<n>a)\\k<n>$", ["aa", "ab", "a"]],
  ["^(a)\\1$", ["aa", "a"]],
  ["^(.)\\1$", ["\u{1f600}\u{1f600}", "\u{1f600}a"]],
  ["^(\\w+)\\s\\1$", ["hello hello", "hello world"]],
  ["^(?:(?<n>a)|(?<n>b))\\k<n>$", ["aa", "bb", "ab"]],
  ["^\\1(a)$", ["a", "aa"]],
  ["^(a\\1)$", ["a", "aa"]],
  ["^(?i:(a)\\1)$", ["aA", "Aa", "ab"]],
  ["^(?i:(\\w)\\1)$", ["kK", "k\u212a", "s\u017f", "ab"]],
  // Each iteration starts with its groups undefined, and an empty iteration
  // after the minimum fails.
  ["^(?:(a)|b)+\\1$", ["ab", "aa", "aba", "b"]],
  ["^(?:b|(?=(a)))*\\1a$", ["a", "aa"]],
  ["^(?:a?){3}$", ["", "a", "aaa", "aaaa"]],
  // A lookaround keeps only its first match, and a negative lookaround keeps
  // no captures.
  ["^(?=(a+?))\\1b", ["ab", "aab"]],
  ["^(?=(a+))\\1b", ["ab", "aab"]],
  ["^(?=(\\w))\\1\\1$", ["aa", "ab"]],
  ["^(?!(a)b)\\w\\1c$", ["ac", "aac"]],
  // A lookbehind matches right to left.
  ["(?<=(a+))b\\1$", ["aaba", "aabaa"]],
  ["(?<=(a+?))b\\1$", ["aaba", "ab"]],
  ["(?<=\\1(a))b", ["aab", "ab"]],
  ["^(?=.*(?<=(\\d+)(\\d+))$)\\1\\d{3}$", ["1053", "105"]],
  // ^ and $ with the m flag, and \b and \B with the i flag.
  ["(?m:^b)", ["a\nb", "a\rb", "a\u2028b", "a\u2029b", "b", "ab"]],
  ["(?m:a$)", ["a\nb", "a\rb", "a", "ab"]],
  ["a(?m:$\\s^)b", ["a\nb", "a b"]],
  ["^(?i:a\\B\\w)$", ["a\u017f", "a\u212a", "ab", "a!"]],
  ["^(?i:\\w\\b)$", ["\u212a", "k", "!"]],
  ["^a\\B\\u017f$", ["a\u017f"]],
  // Counts above 1000, and groups that nest deeper than 1000.
  ["^a{1001}$", ["a".repeat(1001), "a".repeat(1000)]],
  ["^(?:a{2}){600}$", ["a".repeat(1200), "a".repeat(1199)]],
  ["(".repeat(1001) + "a" + ")".repeat(1001), ["a", "b"]],
];

// patterns walks a schema and collects each pattern and patternProperties key.
function patterns(schema, out) {
  if (Array.isArray(schema)) {
    schema.forEach((s) => patterns(s, out));
  } else if (schema && typeof schema === "object") {
    for (const [key, value] of Object.entries(schema)) {
      if (key === "pattern" && typeof value === "string") out.push(value);
      if (key === "patternProperties" && value && typeof value === "object") out.push(...Object.keys(value));
      patterns(value, out);
    }
  }
}

// strings walks a test instance and collects each string and member name.
function strings(data, out) {
  if (typeof data === "string") {
    out.push(data);
  } else if (Array.isArray(data)) {
    data.forEach((d) => strings(d, out));
  } else if (data && typeof data === "object") {
    for (const [key, value] of Object.entries(data)) {
      out.push(key);
      strings(value, out);
    }
  }
}

const found = [];
const files = [
  ...readdirSync(suite).filter((f) => f.endsWith(".json") && f !== "unsupported.json"),
  "optional/ecmascript-regex.json",
  "optional/non-bmp-regex.json",
  "optional/format/regex.json",
  "optional/format/ecmascript-regex.json",
];
const suiteCases = [];
for (const file of files.sort()) {
  for (const group of JSON.parse(readFileSync(join(suite, file), "utf8"))) {
    const own = [];
    patterns(group.schema, own);
    found.push(...own);
    if (group.schema.format === "regex") {
      for (const test of group.tests) if (typeof test.data === "string") found.push(test.data);
    }
    // Each pattern of the schema, with each string of the tests.
    const inputs = [];
    for (const test of group.tests) strings(test.data, inputs);
    for (const pattern of own) suiteCases.push([pattern, inputs]);
  }
}

const seen = new Set();
const entries = [];
for (const pattern of [...cases, ...matchCases.map(([p]) => p), ...found]) {
  if (seen.has(pattern)) continue;
  seen.add(pattern);
  let valid = true;
  try {
    new RegExp(pattern, "u");
  } catch {
    valid = false;
  }
  entries.push({ pattern, valid });
}

// A string with a lone surrogate is not valid JSON text for Schemata, so the
// matches skip it.
const pairs = new Set();
const matches = [];
for (const [pattern, inputs] of [...matchCases, ...suiteCases]) {
  if (!entries.find((e) => e.pattern === pattern).valid) continue;
  const re = new RegExp(pattern, "u");
  for (const input of inputs) {
    const key = JSON.stringify([pattern, input]);
    if (pairs.has(key) || !input.isWellFormed()) continue;
    pairs.add(key);
    matches.push({ pattern, input, match: re.test(input) });
  }
}

const header = { node: process.versions.node, v8: process.versions.v8, unicode: process.versions.unicode };
const lines = (list) => list.map((e) => "    " + JSON.stringify(e)).join(",\n");
process.stdout.write(
  `{\n  "versions": ${JSON.stringify(header)},\n  "patterns": [\n${lines(entries)}\n  ],\n` +
    `  "matches": [\n${lines(matches)}\n  ]\n}\n`,
);
