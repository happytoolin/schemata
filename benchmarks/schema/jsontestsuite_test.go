package compare

import (
	"path"
	"slices"
	"testing"

	"github.com/happytoolin/velo"
	"github.com/happytoolin/velo/jsonschema"
)

// jsonTestSuiteAccepts gives the result of each case whose name does not fix
// it. Velo reads JSON as encoding/json/v2 does. It accepts each number, even
// one that a float64 cannot hold, and 500 nested arrays. It rejects duplicate
// object names, invalid UTF-8, an escaped lone surrogate, a byte order mark,
// and UTF-16. The y_object_duplicated_key cases are valid JSON text.
var jsonTestSuiteAccepts = map[string]bool{
	"i_number_double_huge_neg_exp.json":                   true,
	"i_number_huge_exp.json":                              true,
	"i_number_neg_int_huge_exp.json":                      true,
	"i_number_pos_double_huge_exp.json":                   true,
	"i_number_real_neg_overflow.json":                     true,
	"i_number_real_pos_overflow.json":                     true,
	"i_number_real_underflow.json":                        true,
	"i_number_too_big_neg_int.json":                       true,
	"i_number_too_big_pos_int.json":                       true,
	"i_number_very_big_negative_int.json":                 true,
	"i_structure_500_nested_arrays.json":                  true,
	"i_object_key_lone_2nd_surrogate.json":                false,
	"i_string_1st_surrogate_but_2nd_missing.json":         false,
	"i_string_1st_valid_surrogate_2nd_invalid.json":       false,
	"i_string_UTF-16LE_with_BOM.json":                     false,
	"i_string_UTF-8_invalid_sequence.json":                false,
	"i_string_UTF8_surrogate_U+D800.json":                 false,
	"i_string_incomplete_surrogate_and_escape_valid.json": false,
	"i_string_incomplete_surrogate_pair.json":             false,
	"i_string_incomplete_surrogates_escape_valid.json":    false,
	"i_string_invalid_lonely_surrogate.json":              false,
	"i_string_invalid_surrogate.json":                     false,
	"i_string_invalid_utf-8.json":                         false,
	"i_string_inverted_surrogates_U+1D11E.json":           false,
	"i_string_iso_latin_1.json":                           false,
	"i_string_lone_second_surrogate.json":                 false,
	"i_string_lone_utf8_continuation_byte.json":           false,
	"i_string_not_in_unicode_range.json":                  false,
	"i_string_overlong_sequence_2_bytes.json":             false,
	"i_string_overlong_sequence_6_bytes.json":             false,
	"i_string_overlong_sequence_6_bytes_null.json":        false,
	"i_string_truncated-utf-8.json":                       false,
	"i_string_utf16BE_no_BOM.json":                        false,
	"i_string_utf16LE_no_BOM.json":                        false,
	"i_structure_UTF-8_BOM_empty_object.json":             false,
	"y_object_duplicated_key.json":                        false,
	"y_object_duplicated_key_and_value.json":              false,
}

// TestJSONTestSuite reads each JSONTestSuite case with schemas that read every
// value. The first two schemas accept each JSON value, so they give the parse
// result. The others compare numbers and strings, and only the three modes
// must agree. Malformed JSON gives one issue with the rule "json".
func TestJSONTestSuite(t *testing.T) {
	var schemas []*jsonschema.Schema
	for _, text := range []string{
		`true`,
		`{"$defs":{"v":{"type":["null","boolean","number","string","array","object"],"items":{"$ref":"#/$defs/v"},"additionalProperties":{"$ref":"#/$defs/v"}}},"$ref":"#/$defs/v"}`,
		`{"items":{"$ref":"#"},"additionalProperties":{"$ref":"#"},"propertyNames":{"maxLength":2},"uniqueItems":true,"multipleOf":0.5,"maximum":1e308,"maxLength":3,"pattern":"^\\p{L}"}`,
		`{"items":{"$ref":"#"},"enum":[[],{},"",0,1e400,[1],{"a":"b"},["a"],[0],[-0],["\u0000"],[null],[true],[false],[{}],[[]]]}`,
	} {
		s, err := jsonschema.Compile([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		schemas = append(schemas, s)
	}
	files := readArchive(t, "testdata/jsontestsuite/test_parsing.tar.gz")
	if len(files) < 300 {
		t.Fatalf("read %d JSONTestSuite cases", len(files))
	}
	seen := map[string]bool{}
	for _, file := range files {
		// The first letter of the name gives the expected result: y must be
		// accepted, n must be rejected, and i is left to the parser.
		name := path.Base(file.name)
		want, ok := jsonTestSuiteAccepts[name]
		switch {
		case ok:
			seen[name] = true
		case name[0] == 'i':
			t.Errorf("%s: no expected result", name)
		default:
			want = name[0] == 'y'
		}
		checkJSONTestSuiteCase(t, schemas, name, file.body, want)
	}
	for name := range jsonTestSuiteAccepts {
		if !seen[name] {
			t.Errorf("%s: no such case", name)
		}
	}
}

// checkJSONTestSuiteCase checks the result of each schema of TestJSONTestSuite
// for one case. want is true when the case must be accepted.
func checkJSONTestSuiteCase(t *testing.T, schemas []*jsonschema.Schema, name string, body []byte, want bool) {
	t.Helper()
	for i, s := range schemas {
		issues := s.ValidateAll(body)
		valid := len(issues) == 0
		if s.IsValid(body) != valid || (s.Validate(body) == nil) != valid {
			t.Errorf("%s, schema %d: the modes disagree: %v", name, i, issues)
		}
		switch {
		case !want && !slices.EqualFunc(issues, []string{"json"}, func(issue velo.Issue, rule string) bool { return issue.Rule == rule }):
			t.Errorf("%s, schema %d: want one json issue, got %v", name, i, issues)
		case want && i < 2 && !valid:
			t.Errorf("%s, schema %d: want valid, got %v", name, i, issues)
		}
	}
}
