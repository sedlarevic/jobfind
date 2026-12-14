# JobFind

JobFind is a job recommendation application designed to match candidates with relevant job postings based on their CV, experience, and career preferences.

The system combines a Go backend for job collection, classification, persistence, and semantic retrieval with a Python AI layer designed around the OpenAI Agents SDK.

## Tech Stack

- **Go** — backend, web crawling, data processing
- **Colly** — web scraping
- **PostgreSQL & pgvector** — persistence and vector similarity search
- **Python & OpenAI Agents SDK** — job recommendations and tailored CV feedback

## Backend Architecture

The backend is responsible for collecting, processing, classifying, and storing job postings.

- **Crawler** — collects job postings from company career pages using company-specific crawling strategies.
- **Resolver** — classifies job postings by category, subcategory, experience level, working model, country, and source using configurable JSON-based rules.
- **Service** — orchestrates job collection, processing, and refresh operations.
- **Repository** — handles transactional database operations, job upserts, and deactivation of outdated postings.

## Performance Optimization

Regex patterns are compiled during configuration loading rather than during job classification.

Two approaches were evaluated: combining patterns into a single regular expression and compiling each pattern separately. Separate compilation was selected based on benchmark results.

The final implementation was evaluated across 19 benchmark scenarios, with 10 runs per scenario using Go benchmarks and `benchstat`.

| Resolver | Execution time reduction |
|---|---:|
| Category | 82.37% |
| Subcategory | 84.13% |
| Experience | 48.24% |
| Source | 80.57% |
| Working Model | 54.29% |

*Reductions are based on the geometric mean of benchmark results for each resolver.*

- Statistically significant execution time improvements in 18 of 19 scenarios.
- No statistically significant performance regressions.
- Reduced memory allocations in all 19 scenarios.
- Up to 57× faster execution and over 99% reduction in allocated memory in individual scenarios.

Raw benchmark results and statistical comparisons are available in `benchmark_results/resolver/`.
