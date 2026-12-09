package resolver

import (
	"os"
	"testing"
)

const (
	testExperienceConfigPath    = "../config/experiences.json"
	softwareEngineerFixturePath = "./testdata/software_engineer.txt"
)

func TestExperienceResolve(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		// Basic title matching
		{"entry_intern", "Software Engineer Intern", "", "entry"},
		{"entry_internship", "Backend Internship", "", "entry"},
		{"entry_level", "Entry-Level Developer", "", "entry"},
		{"junior_title", "Junior Backend Developer", "", "junior"},
		{"associate_title", "Associate Software Engineer", "", "junior"},
		{"mid_title", "Mid-Level Software Engineer", "", "mid"},
		{"medior_title", "Medior Backend Developer", "", "mid"},
		{"intermediate_title", "Intermediate Developer", "", "mid"},
		{"senior_title", "Senior Software Engineer", "", "senior"},
		{"lead_title", "Tech Lead", "", "lead"},
		{"executive_title", "Executive Director", "", "executive"},

		// Case insensitivity
		{"uppercase_title", "SENIOR DEVELOPER", "", "senior"},
		{"mixed_case_title", "JuNiOr Developer", "", "junior"},

		// Description matching
		{"description_only", "Software Engineer", "We are hiring a junior developer.", "junior"},
		{"empty_title", "", "Looking for a senior developer.", "senior"},
		{"multiline_description", "Developer", "Requirements:\n5+ years of experience.", "senior"},

		// Years of experience
		{"two_years", "Developer", "2+ years of experience", "mid"},
		{"three_years", "Developer", "3+ years of experience", "mid"},
		{"four_years", "Developer", "4+ years of experience", "mid"},
		{"five_years", "Developer", "5+ years of experience", "senior"},
		{"six_years", "Developer", "6+ years of experience", "senior"},
		{"seven_years", "Developer", "7+ years of experience", "senior"},
		{"eight_years", "Developer", "8+ years of experience", "senior"},
		{"nine_years", "Developer", "9+ years of experience", "senior"},
		{"ten_years", "Developer", "10+ years of experience", "senior"},

		// Title takes priority over description
		{"senior_over_junior", "Senior Developer", "Mentoring junior developers", "senior"},
		{"junior_over_senior", "Junior Developer", "Working with senior engineers", "junior"},
		{"lead_over_entry", "Tech Lead", "Responsible for our internship program", "lead"},
		{"title_over_years", "Senior Developer", "3+ years of experience", "senior"},

		// Configuration order takes priority
		{"multiple_title_matches", "Senior / Junior Developer", "", "junior"},
		{"multiple_description_matches", "Developer", "Senior or junior candidates", "junior"},
		{"senior_and_lead", "Senior Tech Lead", "", "senior"},

		// Word boundaries
		{"intern_with_parentheses", "Software Engineer (Intern)", "", "entry"},
		{"intern_at_start", "Intern - Software Engineering", "", "entry"},
		{"international_not_intern", "International Sales Manager", "", "unknown"},
		{"internal_not_intern", "Internal Tools Developer", "", "unknown"},
		{"internet_not_intern", "Internet Applications Developer", "", "unknown"},

		// Escaped regex characters
		{"literal_plus", "Developer", "3+ years of experience", "mid"},
		{"regex_plus_false_positive", "Developer", "333 years of experience", "unknown"},

		// Fallback
		{"no_match", "Software Engineer", "Building distributed systems", "unknown"},
		{"empty_input", "", "", "unknown"},
		{"whitespace_input", "   ", " \n\t ", "unknown"},
		{"punctuation_only", "---", "...", "unknown"},
		{"unicode_input", "ソフトウェアエンジニア", "", "unknown"},

		// Unwanted substring matching
		{"middleware_not_mid", "Middleware Engineer", "", "unknown"},
		{"midnight_not_mid", "Midnight Operations Engineer", "", "unknown"},
		{"leadership_not_lead", "Developer", "Strong leadership skills", "unknown"},
		{"reentry_not_entry", "Reentry Systems Engineer", "", "unknown"},

		// Numeric substring matching
		{"twelve_years", "Developer", "12+ years of experience", "senior"},
		{"thirteen_years", "Developer", "13+ years of experience", "senior"},
		{"fourteen_years", "Developer", "14+ years of experience", "senior"},

		// Contextual false positives
		{"mentoring_not_junior", "Software Engineer", "Responsible for mentoring junior developers", "unknown"},
		{"reporting_to_senior", "Software Engineer", "You will report to a senior engineer", "unknown"},
		{"working_with_executives", "Software Engineer", "Collaborate with executive management", "unknown"},
		{"negated_experience", "Software Engineer", "No senior-level experience required", "unknown"},

		// Alternative experience notation
		{"three_years_without_plus", "Developer", "3 years of experience", "mid"},
		{"five_years_without_plus", "Developer", "5 years of experience", "senior"},
		{"plus_with_whitespace", "Developer", "5 + years of experience", "senior"},
	}
	config, err := LoadExperienceConfig(testExperienceConfigPath)

	if err != nil {
		t.Fatalf("config load failed: %q: %v", testExperienceConfigPath, err)
	}

	resolver := NewExperienceResolver(config)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolver.Resolve(test.title, test.description)
			if err != nil {
				t.Fatalf("resolve failed: %q: %v", test.name, err)
			}

			if got != test.want {
				t.Errorf(
					"Resolve(%q, %q) = %q; want %q",
					test.title,
					test.description,
					got,
					test.want,
				)
			}

		})
	}
}

func BenchmarkExperienceResolve(b *testing.B) {
	data, err := os.ReadFile(softwareEngineerFixturePath)
	if err != nil {
		b.Fatalf("job description load failed for path %q: %v", softwareEngineerFixturePath, err)
	}

	baseDescription := string(data)

	benchmarks := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		{
			"title_match",
			"Senior software engineer",
			baseDescription,
			"senior",
		},
		{
			"description_match",
			"Software Engineer",
			baseDescription + "\n\nAt least 5+ years of professional software development experience.",
			"senior",
		},
		{
			"no_match",
			"Software Engineer",
			baseDescription,
			"unknown",
		},
	}

	config, err := LoadExperienceConfig(testExperienceConfigPath)

	if err != nil {
		b.Fatalf("config load failed: %q: %v", testExperienceConfigPath, err)
	}

	resolver := NewExperienceResolver(config)

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for b.Loop() {
				res, err := resolver.Resolve(benchmark.title, benchmark.description)

				if err != nil {
					b.Fatalf("benchmark failed: %q: %v", benchmark.name, err)
				}
				if res != benchmark.want {
					b.Fatalf("benchmark failed: %q - got: %q want: %q", benchmark.name, res, benchmark.want)
				}

			}
		})
	}
}
