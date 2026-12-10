package resolver

import (
	"testing"
)

const (
	testSourceConfigPath = "../config/sources.json"
)

func TestSourceResolve(t *testing.T) {

	tests := []struct {
		name string
		url  string
		want string
	}{
		// Basic source matching
		{"ashby_basic", "https://jobs.ashbyhq.com/company/123", "ashby"},
		{"lever_basic", "https://jobs.lever.co/company/123", "lever"},
		{"bamboohr_basic", "https://company.bamboohr.com/careers/123", "bamboohr"},
		{"greenhouse_basic", "https://boards.greenhouse.io/company/jobs/123", "greenhouse"},
		{"smart_recruiters_basic", "https://jobs.smartrecruiters.com/company/123", "smart_recruiters"},

		// Fallback
		{"direct_company", "https://company.example/careers/software-engineer", "direct"},
		{"direct_jobs_subdomain", "https://jobs.company.example/software-engineer", "direct"},
		{"unknown_workday", "https://company.myworkdayjobs.com/careers/job/123", "direct"},
		{"unknown_workable", "https://apply.workable.com/company/j/123", "direct"},
		{"unknown_teamtailor", "https://company.teamtailor.com/jobs/123", "direct"},
		{"unknown_personio", "https://company.jobs.personio.de/job/123", "direct"},

		// Edge cases
		{"empty_input", "", "direct"},
		{"whitespace_input", " \n\t ", "direct"},
		{"punctuation_only", "---", "direct"},
		{"malformed_url", "not-a-valid-url", "direct"},
		{"unicode_input", "ソフトウェアエンジニア", "direct"},

		// Unwanted substring matching
		{"clever_not_lever", "https://clever.example/careers/123", "direct"},
		{"leveraged_not_lever", "https://leveraged.example/jobs/123", "direct"},
		{"greenhouse_company", "https://greenhouse-agriculture.example/careers/123", "direct"},
		{"ashbyhq_substring", "https://notashbyhq.example/jobs/123", "direct"},
		{"bamboohr_substring", "https://notbamboohr.example/jobs/123", "direct"},
		{"smart_recruiters_substring", "https://notsmartrecruiters.example/jobs/123", "direct"},

		// Realistic URL variations
		{"lever_eu", "https://jobs.eu.lever.co/company/123", "lever"},
		{"greenhouse_tracking", "https://boards.greenhouse.io/company/jobs/123?gh_src=abc", "greenhouse"},
		{"unilever_not_lever", "https://careers.unilever.com/job/123", "direct"},
	}

	config, err := LoadSourceConfig(testSourceConfigPath)

	if err != nil {
		t.Fatalf("config load failed: %q: %v", testSourceConfigPath, err)
	}

	resolver := NewSourceResolver(config)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolver.Resolve(test.url)
			if err != nil {
				t.Fatalf("resolve failed: %q: %v", test.name, err)
			}

			if got != test.want {
				t.Errorf(
					"Resolve(%q) = %q; want %q",
					test.url,
					got,
					test.want,
				)
			}

		})
	}
}

func BenchmarkSourceResolve(b *testing.B) {
	benchmarks := []struct {
		name string
		url  string
		want string
	}{
		{
			"first_match",
			"https://jobs.ashbyhq.com/company/123",
			"ashby",
		},
		{
			"last_match",
			"https://jobs.smartrecruiters.com/company/123",
			"smart_recruiters",
		},
		{
			"no_match",
			"https://company.example/careers/software-engineer",
			"direct",
		},
	}

	config, err := LoadSourceConfig(testSourceConfigPath)

	if err != nil {
		b.Fatalf("config load failed: %q: %v", testSourceConfigPath, err)
	}

	resolver := NewSourceResolver(config)

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for b.Loop() {
				res, err := resolver.Resolve(benchmark.url)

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
