// Records whether Node accepts each pattern with the u flag. The Go test
// TestECMARegexCorpus checks Velo's ECMA-262 parser against the result.
// Usage: node scripts/ecma-regex-corpus.mjs > testdata/ecma-regex-corpus.json
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

const suite = new URL("../testdata/json-schema-suite/", import.meta.url).pathname;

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

const found = [];
const files = [
  ...readdirSync(suite).filter((f) => f.endsWith(".json") && f !== "unsupported.json"),
  "optional/ecmascript-regex.json",
  "optional/non-bmp-regex.json",
  "optional/format/regex.json",
  "optional/format/ecmascript-regex.json",
];
for (const file of files.sort()) {
  for (const group of JSON.parse(readFileSync(join(suite, file), "utf8"))) {
    patterns(group.schema, found);
    if (group.schema.format === "regex") {
      for (const test of group.tests) if (typeof test.data === "string") found.push(test.data);
    }
  }
}

const seen = new Set();
const entries = [];
for (const pattern of [...cases, ...found]) {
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

const header = { node: process.versions.node, v8: process.versions.v8, unicode: process.versions.unicode };
const lines = entries.map((e) => "    " + JSON.stringify(e));
process.stdout.write(`{\n  "versions": ${JSON.stringify(header)},\n  "patterns": [\n${lines.join(",\n")}\n  ]\n}\n`);
