package resolver

import (
	"os"
	"testing"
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

func TestSubcategoryResolve(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		// Data
		{"data_science", "Data Scientist", "", "data_science"},
		{"data_analysis", "Data Analyst", "", "data_analysis"},
		{"data_engineering", "Data Engineer", "", "data_engineering"},
		{"database_administration", "Database Administrator", "", "database_administration"},

		// AI
		{"ai_engineering", "AI Engineer", "", "ai_engineering"},
		{"ml_engineering", "Machine Learning Engineer", "", "ml_engineering"},
		{"computer_vision", "Computer Vision Engineer", "", "computer_vision"},
		{"ai_research", "AI Researcher", "", "ai_research"},

		// Marketing
		{"market_analysis", "Market Analyst", "", "market_analysis"},
		{"seo", "SEO Specialist", "", "seo"},
		{"copywriting", "Content Writer", "", "copywriting"},
		{"social_media_management", "Social Media Manager", "", "social_media_management"},
		{"brand_management", "Brand Manager", "", "brand_management"},
		{"marketing_operations", "Marketing Operations Manager", "", "marketing_operations"},

		// Management
		{"software_management", "Engineering Manager", "", "software_management"},
		{"data_management", "Head of Data", "", "data_management"},
		{"project_management", "Project Manager", "", "project_management"},
		{"product_management", "Product Owner", "", "product_management"},
		{"c_suite", "CTO", "", "c_suite"},
		{"operations_management", "Operations Manager", "", "operations_management"},
		{"scrum_master", "Scrum Master", "", "scrum_master"},
		{"sales_management", "Sales Manager", "", "sales_management"},

		// Software engineering
		{"backend", "Backend Developer", "", "backend"},
		{"frontend", "Frontend Developer", "", "frontend"},
		{"fullstack", "Full-Stack Developer", "", "fullstack"},
		{"devops", "DevOps Engineer", "", "devops"},
		{"mobile", "Android Developer", "", "mobile"},
		{"qa", "QA Engineer", "", "qa"},
		{"security", "Security Engineer", "", "security"},

		// Design
		{"ux_design", "UX Designer", "", "ux_design"},
		{"ui_design", "UI Designer", "", "ui_design"},
		{"product_design", "Product Designer", "", "product_design"},
		{"graphic_design", "Graphic Designer", "", "graphic_design"},
		{"ux_research", "UX Researcher", "", "ux_research"},

		// Description matching
		{"backend_description", "Software Engineer", "Develop and maintain backend services.", "backend"},
		{"research_description", "Specialist", "We are looking for a UX Researcher.", "ux_research"},

		// Title takes priority over description
		{"frontend_over_backend", "Frontend Developer", "Collaborate with backend engineers.", "frontend"},

		// Configuration order takes priority
		{"multiple_subcategories", "Frontend / Backend Developer", "", "backend"},

		// Fallback
		{"unknown_subcategory", "Software Engineer", "", "unknown"},
		{"unknown_category", "Accountant", "Prepare financial reports.", "unknown"},
		{"empty_input", "", "", "unknown"},
	}
	config, err := LoadCategoryConfig(testCategoryConfigPath)

	if err != nil {
		t.Fatalf("config load failed: %q: %v", testCategoryConfigPath, err)
	}

	resolver := NewCategoryResolver(config)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			category, err := resolver.Resolve(test.title, test.description)
			if err != nil {
				t.Fatalf("category resolution failed: %q: %v", test.name, err)
			}

			got, err := resolver.ResolveSubcategory(category, test.title, test.description)
			if err != nil {
				t.Fatalf("subcategory resolution failed: %q: %v", test.name, err)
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

func BenchmarkSubcategoryResolve(b *testing.B) {
	data, err := os.ReadFile(testGenericJobFixturePath)
	if err != nil {
		b.Fatalf("job description load failed for path %q: %v", testGenericJobFixturePath, err)
	}

	baseDescription := string(data)

	benchmarks := []struct {
		name        string
		title       string
		description string
		category    string
		want        string
	}{
		{
			"title_first_match",
			"Engineering Manager",
			baseDescription,
			"management",
			"software_management",
		},
		{
			"title_last_match",
			"Sales Manager",
			baseDescription,
			"management",
			"sales_management",
		},
		{
			"description_first_match",
			"Specialist",
			baseDescription + "\n\nWe are looking for an Engineering Manager to join our team.",
			"management",
			"software_management",
		},
		{
			"description_last_match",
			"Specialist",
			baseDescription + "\n\nWe are looking for a Sales Manager to join our team.",
			"management",
			"sales_management",
		},
		{
			"no_match",
			"Specialist",
			baseDescription,
			"management",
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
				res, err := resolver.ResolveSubcategory(benchmark.category, benchmark.title, benchmark.description)
				if err != nil {
					b.Fatalf("benchmark subcategory resolution failed: %q: %v", benchmark.name, err)
				}

				if res != benchmark.want {
					b.Fatalf("benchmark failed: %q - got: %q want: %q", benchmark.name, res, benchmark.want)
				}

			}
		})
	}
}
