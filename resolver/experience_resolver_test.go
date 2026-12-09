package resolver

import (
	"testing"
)

const (
	testExperienceConfigPath = "../config/experiences.json"
)

func TestResolve(t *testing.T) {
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

func BenchmarkResolve(b *testing.B) {
	benchmarks := []struct {
		name        string
		title       string
		description string
		want        string
	}{
		{
			"title_match",
			"Senior software engineer",
			`WHY WE NEED YOU:

We are looking for a passionate Software Engineer to join our game development team and help us create memorable experiences for millions of players around the world.

At our studio, we believe that great games are built by curious people who enjoy solving challenging problems, experimenting with new ideas and working together towards a common goal. You will have the opportunity to contribute to products that are played globally, work with talented individuals across different disciplines and make decisions that directly impact the player experience.

Our engineering teams are responsible for building reliable, scalable and maintainable systems that support the continuous development of our games. We value ownership, technical excellence, open communication and a willingness to learn from both successes and failures.

WHAT YOU WILL DO:

- Design, develop and maintain scalable backend systems that support millions of active players.
- Collaborate with game designers, artists, product managers and other engineers to deliver engaging gameplay experiences.
- Build reliable services that handle player progression, matchmaking, game economy and social interactions.
- Participate in technical discussions and contribute to architectural decisions.
- Investigate performance bottlenecks and improve the reliability of existing systems.
- Write clean, maintainable and well-tested code that can evolve alongside our products.
- Take ownership of features throughout their entire development lifecycle, from initial design to production deployment.
- Monitor application performance and investigate unexpected behavior in production environments.
- Continuously improve our development tools, workflows and engineering practices.
- Participate in code reviews and share technical knowledge with your teammates.
- Experiment with new technologies and evaluate their potential benefits for our products.
- Work closely with data analysts to understand player behavior and identify opportunities for improvement.

WHAT WE ARE LOOKING FOR:

- Strong understanding of computer science fundamentals, including algorithms, data structures and object-oriented programming.
- Experience developing applications using languages such as Go, Java, C++, C# or Python.
- Understanding of distributed systems, concurrency and asynchronous programming.
- Familiarity with relational databases and database optimization techniques.
- Ability to reason about software architecture and make informed technical decisions.
- Understanding of networking concepts, HTTP APIs and communication between services.
- Experience with automated testing, debugging and performance profiling.
- Ability to break down complex problems into smaller, manageable tasks.
- A pragmatic approach to software development and a willingness to challenge existing solutions.
- Strong communication skills and the ability to collaborate effectively within a multidisciplinary team.
- Curiosity, attention to detail and a genuine interest in understanding how things work.
- Comfortable working in an environment where requirements evolve and experimentation is encouraged.

BONUS POINTS:

- Previous experience in game development or working on large-scale consumer products.
- Familiarity with cloud infrastructure and containerized applications.
- Experience working with PostgreSQL, Redis or message-oriented systems.
- Understanding of game economy, multiplayer systems or real-time communication.
- Contributions to open-source software or personal engineering projects.
- Passion for video games and interactive entertainment.

WHAT WE OFFER:

We believe that people do their best work when they have the freedom to explore, experiment and grow. Our culture encourages continuous learning, constructive feedback and meaningful collaboration.

You will have access to professional development opportunities, technical workshops, conferences and resources that support your personal and professional growth.

We provide flexible working arrangements, private healthcare, additional vacation days, equipment of your choice and a comfortable working environment designed to encourage creativity and collaboration.

Our office brings together people from different backgrounds who share a passion for technology, games and building products that make a difference.

EXPERIENCE REQUIREMENTS:

The ideal candidate should have at least 5+ years of professional software development experience, preferably working on complex backend systems or large-scale applications.

If you are excited about solving interesting technical challenges and creating products enjoyed by millions of people, we would love to hear from you.`,
			"senior",
		},
		{
			"description_match",
			"Software Engineer",
			`WHY WE NEED YOU:

We are looking for a passionate Software Engineer to join our game development team and help us create memorable experiences for millions of players around the world.

At our studio, we believe that great games are built by curious people who enjoy solving challenging problems, experimenting with new ideas and working together towards a common goal. You will have the opportunity to contribute to products that are played globally, work with talented individuals across different disciplines and make decisions that directly impact the player experience.

Our engineering teams are responsible for building reliable, scalable and maintainable systems that support the continuous development of our games. We value ownership, technical excellence, open communication and a willingness to learn from both successes and failures.

WHAT YOU WILL DO:

- Design, develop and maintain scalable backend systems that support millions of active players.
- Collaborate with game designers, artists, product managers and other engineers to deliver engaging gameplay experiences.
- Build reliable services that handle player progression, matchmaking, game economy and social interactions.
- Participate in technical discussions and contribute to architectural decisions.
- Investigate performance bottlenecks and improve the reliability of existing systems.
- Write clean, maintainable and well-tested code that can evolve alongside our products.
- Take ownership of features throughout their entire development lifecycle, from initial design to production deployment.
- Monitor application performance and investigate unexpected behavior in production environments.
- Continuously improve our development tools, workflows and engineering practices.
- Participate in code reviews and share technical knowledge with your teammates.
- Experiment with new technologies and evaluate their potential benefits for our products.
- Work closely with data analysts to understand player behavior and identify opportunities for improvement.

WHAT WE ARE LOOKING FOR:

- Strong understanding of computer science fundamentals, including algorithms, data structures and object-oriented programming.
- Experience developing applications using languages such as Go, Java, C++, C# or Python.
- Understanding of distributed systems, concurrency and asynchronous programming.
- Familiarity with relational databases and database optimization techniques.
- Ability to reason about software architecture and make informed technical decisions.
- Understanding of networking concepts, HTTP APIs and communication between services.
- Experience with automated testing, debugging and performance profiling.
- Ability to break down complex problems into smaller, manageable tasks.
- A pragmatic approach to software development and a willingness to challenge existing solutions.
- Strong communication skills and the ability to collaborate effectively within a multidisciplinary team.
- Curiosity, attention to detail and a genuine interest in understanding how things work.
- Comfortable working in an environment where requirements evolve and experimentation is encouraged.

BONUS POINTS:

- Previous experience in game development or working on large-scale consumer products.
- Familiarity with cloud infrastructure and containerized applications.
- Experience working with PostgreSQL, Redis or message-oriented systems.
- Understanding of game economy, multiplayer systems or real-time communication.
- Contributions to open-source software or personal engineering projects.
- Passion for video games and interactive entertainment.

WHAT WE OFFER:

We believe that people do their best work when they have the freedom to explore, experiment and grow. Our culture encourages continuous learning, constructive feedback and meaningful collaboration.

You will have access to professional development opportunities, technical workshops, conferences and resources that support your personal and professional growth.

We provide flexible working arrangements, private healthcare, additional vacation days, equipment of your choice and a comfortable working environment designed to encourage creativity and collaboration.

Our office brings together people from different backgrounds who share a passion for technology, games and building products that make a difference.

EXPERIENCE REQUIREMENTS:

The ideal candidate should have at least 5+ years of professional software development experience, preferably working on complex backend systems or large-scale applications.

If you are excited about solving interesting technical challenges and creating products enjoyed by millions of people, we would love to hear from you.`,
			"senior",
		},
		{
			"no_match",
			"Software Engineer",
			`WHY WE NEED YOU:

We are looking for a Software Engineer to help us build technology that powers engaging gaming experiences for millions of players around the world.

Our mission is to create games that bring people together through competition, creativity and meaningful interactions. We believe that technology plays a fundamental role in delivering experiences that players can enjoy every day.

You will become part of a multidisciplinary team where engineers, designers, artists and product managers work together to solve complex problems and continuously improve our games.

We encourage experimentation, technical curiosity and ownership. Our teams have the freedom to explore different approaches, challenge existing solutions and contribute ideas that shape the future of our products.

WHAT YOU WILL DO:

- Design, implement and maintain reliable software systems.
- Develop backend services that support gameplay features and player interactions.
- Collaborate with game designers to translate gameplay concepts into technical solutions.
- Improve system performance, scalability and reliability.
- Investigate technical issues and identify their underlying causes.
- Participate in architectural discussions and technical decision-making.
- Develop automated tests to ensure software quality.
- Contribute to the continuous improvement of engineering practices.
- Build tools that help development teams work more efficiently.
- Monitor production systems and investigate unexpected application behavior.
- Participate in code reviews and provide constructive feedback.
- Evaluate technologies that could improve our products and development processes.
- Document technical decisions and share knowledge across engineering teams.
- Work closely with product teams to identify opportunities for improving player satisfaction.

WHAT WE ARE LOOKING FOR:

- Strong understanding of algorithms and data structures.
- Knowledge of software development principles and design practices.
- Proficiency in programming languages such as Go, Java, C++, C# or Python.
- Understanding of relational databases and data modeling.
- Familiarity with distributed systems and network communication.
- Understanding of concurrency and asynchronous programming.
- Ability to write maintainable, readable and testable code.
- Familiarity with debugging and performance profiling tools.
- Understanding of HTTP APIs and service-oriented architectures.
- Strong analytical and problem-solving skills.
- Ability to communicate technical concepts clearly.
- A collaborative mindset and willingness to learn.
- Curiosity about technology and how complex systems work.
- Attention to detail and a pragmatic approach to problem-solving.

BONUS POINTS:

- Familiarity with game development and multiplayer systems.
- Knowledge of cloud infrastructure and containerization.
- Familiarity with PostgreSQL, Redis and message queues.
- Understanding of real-time communication protocols.
- Contributions to open-source projects.
- Personal software engineering projects.
- Interest in game design, player behavior and interactive entertainment.
- Familiarity with continuous integration and deployment practices.

HOW WE WORK:

Our engineering culture is built around collaboration, trust and continuous improvement. We believe that technical decisions should be driven by evidence, experimentation and a clear understanding of the problems we are trying to solve.

We encourage everyone to participate in technical discussions, share ideas and take responsibility for the quality of our products.

We value simple solutions to complex problems and believe that maintainability is an essential part of building sustainable software.

WHAT WE OFFER:

- Flexible working arrangements.
- Private healthcare coverage.
- Professional development opportunities.
- Access to technical conferences and workshops.
- Equipment suited to your preferred development environment.
- Additional vacation days.
- Sports and wellness activities.
- A collaborative and comfortable office environment.
- Opportunities to contribute to games enjoyed by players worldwide.

We are passionate about creating products that make a difference. If you enjoy solving challenging technical problems, exploring new ideas and building meaningful experiences, we would love to hear from you.`,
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
