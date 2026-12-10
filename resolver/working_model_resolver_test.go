package resolver

import (
	"os"
	"testing"
)

const (
	testWorkingModelConfigPath = "../config/working_models.json"
)

func TestWorkingModelResolve(t *testing.T) {

	tests := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		// Basic title matching
		{"remote_title", "Remote Software Engineer", "", "remote"},
		{"hybrid_title", "Hybrid Software Engineer", "", "hybrid"},
		{"onsite_title", "Onsite Software Engineer", "", "onsite"},
		{"on_site_title", "On-site Software Engineer", "", "onsite"},
		{"on_site_with_space", "On Site Software Engineer", "", "onsite"},

		// Alternative title notation
		{"remote_parentheses", "Software Engineer (Remote)", "", "remote"},
		{"hybrid_parentheses", "Software Engineer (Hybrid)", "", "hybrid"},
		{"onsite_parentheses", "Software Engineer (On-site)", "", "onsite"},
		{"remote_suffix", "Software Engineer - Remote", "", "remote"},
		{"remote_prefix", "[Remote] Software Engineer", "", "remote"},

		// Case insensitivity
		{"uppercase_remote", "REMOTE SOFTWARE ENGINEER", "", "remote"},
		{"mixed_case_hybrid", "Software Engineer (HyBrId)", "", "hybrid"},
		{"uppercase_onsite", "ON-SITE DEVELOPER", "", "onsite"},

		// Description matching
		{"remote_description", "Software Engineer", "This is a remote position.", "remote"},
		{"hybrid_description", "Software Engineer", "This is a hybrid position.", "hybrid"},
		{"onsite_description", "Software Engineer", "This is an on-site position.", "onsite"},
		{"empty_title", "", "This is a remote position.", "remote"},
		{"multiline_description", "Developer", "Working model:\nFully remote.", "remote"},

		// Alternative working model expressions
		{"fully_remote", "Developer", "This position is fully remote.", "remote"},
		{"remote_first", "Developer", "We are a remote-first company.", "remote"},
		{"work_from_home", "Developer", "You can work from home.", "hybrid"},
		{"hybrid_working", "Developer", "We offer a hybrid working model.", "hybrid"},
		{"office_based", "Developer", "This is an office-based position.", "onsite"},
		{"in_office", "Developer", "This is a full-time in-office position.", "onsite"},
		{"working_remotely", "Developer", "You will be working remotely.", "remote"},
		{"fully_work_from_home", "Developer", "This is a 100% work from home position.", "remote"},
		{"work_from_home_hybrid", "Developer", "You can work from home twice a week.", "hybrid"},

		// Title takes priority over description
		{"remote_over_hybrid", "Remote Developer", "We offer hybrid working.", "remote"},
		{"hybrid_over_remote", "Hybrid Developer", "Other teams work remotely.", "hybrid"},
		{"onsite_over_remote", "On-site Developer", "We have remote teams.", "onsite"},
		{"remote_over_onsite", "Remote Developer", "Our support team works on-site.", "remote"},

		// Word boundaries
		{"remotely_description", "Developer", "You will work remotely.", "remote"},
		{"hybridization_not_hybrid", "Researcher", "Research in hybridization techniques.", "hybrid"},
		{"remotecontrol_not_remote", "Developer", "Develop remotecontrol systems.", "hybrid"},
		{"onsiteapp_not_onsite", "Developer", "Maintain the OnsiteApp platform.", "hybrid"},
		{"inofficeapp_not_onsite", "Developer", "Maintain the InOfficeApp platform.", "hybrid"},
		{"office_based_substring", "Developer", "Maintain OfficeBasedSystems.", "hybrid"},

		// Fallback
		{"no_match", "Software Engineer", "Building distributed systems.", "hybrid"},
		{"empty_input", "", "", "hybrid"},
		{"whitespace_input", "   ", " \n\t ", "hybrid"},
		{"punctuation_only", "---", "...", "hybrid"},
		{"unicode_input", "ソフトウェアエンジニア", "", "hybrid"},

		// Contextual false positives
		{"remote_server", "Software Engineer", "Maintain remote servers.", "hybrid"},
		{"remote_procedure_call", "Software Engineer", "Experience with remote procedure calls.", "hybrid"},
		{"remote_desktop", "IT Specialist", "Experience with remote desktop software.", "hybrid"},
		{"remote_control", "Embedded Engineer", "Develop remote control systems.", "hybrid"},
		{"remote_sensing", "Research Engineer", "Experience with remote sensing technologies.", "hybrid"},
		{"remote_team", "Software Engineer", "Collaborate with remote teams.", "hybrid"},
		{"negated_remote", "Software Engineer", "This position is not remote.", "hybrid"},
		{"onsite_clients", "Software Engineer", "Occasional on-site visits to clients.", "hybrid"},

		// Configuration order takes priority
		{"config_hybrid_over_remote", "Hybrid / Remote Developer", "", "hybrid"},
		{"hybrid_over_onsite", "Hybrid / Onsite Developer", "", "hybrid"},
		{"config_remote_over_onsite", "Remote / Onsite Developer", "", "remote"},
		{"onsite_before_remote", "Onsite / Remote Developer", "", "remote"},
		{"all_models_in_title", "Remote / Onsite / Hybrid Developer", "", "hybrid"},
		{"all_models_in_description", "Developer", "Remote, onsite and hybrid working options.", "hybrid"},
		{"multiple_description_matches", "Developer", "Onsite or remote position.", "remote"},

		// Title takes priority over multiple description matches
		{"onsite_title_over_multiple", "Onsite Developer", "Remote and hybrid working options.", "onsite"},
		{"remote_title_over_multiple", "Remote Developer", "Onsite and hybrid working options.", "remote"},
		{"hybrid_title_over_multiple", "Hybrid Developer", "Remote and onsite working options.", "hybrid"},
	}

	config, err := LoadWorkingModelConfig(testWorkingModelConfigPath)

	if err != nil {
		t.Fatalf("config load failed: %q: %v", testWorkingModelConfigPath, err)
	}

	resolver := NewWorkingModelResolver(config)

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

func BenchmarkWorkingModelResolve(b *testing.B) {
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
			"Senior Software Engineer (Remote)",
			baseDescription,
			"remote",
		},
		{
			"description_match",
			"Software Engineer",
			baseDescription + "\n\nThis is a fully remote position.",
			"remote",
		},
		{
			"no_match",
			"Software Engineer",
			baseDescription,
			"hybrid",
		},
	}

	config, err := LoadWorkingModelConfig(testWorkingModelConfigPath)

	if err != nil {
		b.Fatalf("config load failed: %q: %v", testWorkingModelConfigPath, err)
	}

	resolver := NewWorkingModelResolver(config)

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
