package model

import "testing"

func TestKeywordsUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid_single_pattern", "[\"senior\"]", false},
		{"valid_multiple_patterns", "[\"senior\", \"junior\"]", false},

		{"empty_array", "[]", false},
		{"null", "null", false},
		{"empty_pattern", "[\"\"]", true},
		{"invalid_regex", "[\"senior\", \"[\"]", true},
		{"invalid_json_type", "\"senior\"", true},
		{"malformed_json", `["senior"`, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kw := &Keywords{}

			err := kw.UnmarshalJSON([]byte(test.input))
			got := err != nil

			if got != test.wantErr {
				t.Errorf(
					"UnmarshalJSON(%q); got = %t; want = %t",
					test.input,
					got,
					test.wantErr,
				)
			}
		})
	}
}

func TestKeywordsMatch(t *testing.T) {
	tests := []struct {
		name  string
		input string
		text  string
		want  bool
	}{
		{"single_match", `["senior"]`, "senior engineer", true},
		{"first_pattern_match", `["senior", "junior"]`, "senior engineer", true},
		{"last_pattern_match", `["senior", "junior"]`, "junior engineer", true},
		{"no_match", `["senior", "junior"]`, "software engineer", false},
		{"empty_patterns", "[]", "senior engineer", false},
		{"null_patterns", "null", "senior engineer", false},
		{"empty_text", `["senior"]`, "", false},
		{"regex_match", `["\\b[2-4] years\\b"]`, "3 years of experience", true},
		{"word_boundary_no_match", `["\\blead\\b"]`, "leadership", false},
		{"case_sensitive", `["senior"]`, "Senior Engineer", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kw := &Keywords{}

			err := kw.UnmarshalJSON([]byte(test.input))
			if err != nil {
				t.Fatalf(
					"json unmarshaling error: %v",
					err,
				)
			}

			got := kw.Match(test.text)

			if got != test.want {
				t.Errorf(
					"Match(%q); got = %t; want = %t",
					test.text,
					got,
					test.want,
				)
			}
		})
	}
}
