package resolver

import (
	"os"
	"testing"
)

const (
	testCategoryConfigPath    = "../config/categories.json"
	testGenericJobFixturePath = "./testdata/generic_job.txt"
)

func TestCategoryResolve(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		// Basic title matching
		{"software_engineering_title", "Senior Software Engineer", "", "software_engineering"},
		{"data_title", "Data Scientist", "", "data"},
		{"ai_title", "Machine Learning Engineer", "", "ai"},
		{"marketing_title", "Marketing Specialist", "", "marketing"},
		{"management_title", "Product Manager", "", "management"},
		{"design_title", "UX Designer", "", "design"},

		// Description matching
		{"software_engineering_description", "Engineer", "Develop and maintain backend services.", "software_engineering"},
		{"data_description", "Specialist", "We are looking for a data analyst.", "data"},
		{"ai_description", "Engineer", "Build and deploy machine learning models.", "ai"},
		{"marketing_description", "Specialist", "Manage our social media campaigns.", "marketing"},
		{"management_description", "Specialist", "We are looking for a project manager.", "management"},
		{"design_description", "Specialist", "We are looking for a graphic designer.", "design"},

		// Case insensitivity
		{"uppercase_title", "SOFTWARE DEVELOPER", "", "software_engineering"},

		// Priority
		{"data_title_over_software_description", "Data Engineer", "Develop backend services.", "data"},
		{"design_title_over_software_description", "UX Designer", "Collaborate with software engineers.", "design"},
		{"configuration_order", "Machine Learning Engineer / Data Scientist", "", "data"},

		// Fallback
		{"no_match", "Accountant", "Prepare financial statements and tax reports.", "unknown"},
		{"empty_input", "", "", "unknown"},
		{"whitespace_input", "   ", " \n\t ", "unknown"},

		// Missing category coverage
		{"mobile_developer", "Mobile Developer", "", "software_engineering"},
		{"qa_engineer", "QA Engineer", "", "software_engineering"},
		{"database_administrator", "Database Administrator", "", "data"},
		{"computer_vision_engineer", "Computer Vision Engineer", "", "ai"},
		{"content_writer", "Content Writer", "", "marketing"},

		// Unwanted matching
		{"software_engineering_manager", "Software Engineering Manager", "", "management"},
		{"design_not_a_designer", "Accountant", "Help design internal reporting processes.", "unknown"},
	}
	config, err := LoadCategoryConfig(testCategoryConfigPath)

	if err != nil {
		t.Fatalf("config load failed: %q: %v", testCategoryConfigPath, err)
	}

	resolver := NewCategoryResolver(config)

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

func BenchmarkCategoryResolve(b *testing.B) {
	data, err := os.ReadFile(testGenericJobFixturePath)
	if err != nil {
		b.Fatalf("job description load failed for path %q: %v", testGenericJobFixturePath, err)
	}

	baseDescription := string(data)

	benchmarks := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		{
			"title_first_match",
			"Data Analyst",
			baseDescription,
			"data",
		},
		{
			"title_last_match",
			"UX Designer",
			baseDescription,
			"design",
		},
		{
			"description_first_match",
			"Specialist",
			baseDescription + "\n\nWe are looking for a Data Analyst to join our team.",
			"data",
		},
		{
			"description_last_match",
			"Specialist",
			baseDescription + "\n\nWe are looking for a UX Designer to join our team.",
			"design",
		},
		{
			"no_match",
			"Specialist",
			baseDescription,
			"unknown",
		},
	}

	config, err := LoadCategoryConfig(testCategoryConfigPath)

	if err != nil {
		b.Fatalf("config load failed: %q: %v", testCategoryConfigPath, err)
	}

	resolver := NewCategoryResolver(config)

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
