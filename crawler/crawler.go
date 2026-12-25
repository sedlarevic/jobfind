package crawler

import (
	"errors"
	"fmt"
	"jobfind/builder"
	"jobfind/crawler/ats"
	"jobfind/crawler/companies"
	"jobfind/model"
	"jobfind/preprocessing"
	"log/slog"
	"time"
)

type Crawler struct {
	companyRegistry map[string]registeredCompany
	jobBuilder      *builder.JobBuilder
}

type registeredCompany struct {
	careersURL string
	crawlFunc  siteCrawlerFunc
}

type siteCrawlerFunc func(url string) ([]model.CrawledJob, error)

func NewCrawler() (*Crawler, error) {
	jb, err := builder.NewJobBuilder()
	if err != nil {
		return nil, err
	}

	return &Crawler{
		jobBuilder: jb,
		companyRegistry: map[string]registeredCompany{
			"NORDEUS": {
				careersURL: "https://nordeus.com/open-positions/",
				crawlFunc:  companies.CrawlNordeus,
			},
			"SPORTING_ROCK": {
				careersURL: "https://www.sportingrock.com/careers",
				crawlFunc:  companies.CrawlSportingRock,
			},

			"RHO": {
				careersURL: "rho",
				crawlFunc:  ats.CrawlAshby,
			},
			// Add new companies and their functions
		},
	}, nil
}
func (c *Crawler) CrawlAll() []model.CompanyCrawlResult {
	/* NOTE: CrawlAll makes a best-effort attempt to crawl all pages,
	meaning it will continue running even if individual request fails.
	Each company result contains successfully crawled job postings
	and an error, if one occurred.
	*/

	var allResults []model.CompanyCrawlResult

	start := time.Now()

	slog.Info("starting to crawl all company sites")

	for companyName, regCompany := range c.companyRegistry {
		companyStart := time.Now()

		var companyJobPostings []model.JobPosting
		var processingErrs []error

		crawledJobs, err := regCompany.crawlFunc(regCompany.careersURL)
		if err != nil {
			processingErrs = append(processingErrs,
				fmt.Errorf("company crawl %q: %w", companyName, err))
			slog.Error(
				"company crawl errors",
				"company", companyName,
				"error", err)
		}

		company := model.Company{Name: companyName, CareersURL: regCompany.careersURL}

		for _, job := range crawledJobs {

			jobPosting, err := c.processJobToJobPosting(job, company)
			if err != nil {
				processingErrs = append(processingErrs,
					fmt.Errorf("process job %q: %w", job.URL, err),
				)

				slog.Error("job processing failed",
					"url", job.URL,
					"error", err)

				continue
			}

			companyJobPostings = append(companyJobPostings, jobPosting)
		}

		allResults = append(allResults, model.CompanyCrawlResult{
			Company:     company,
			JobPostings: companyJobPostings,
			Err:         errors.Join(processingErrs...),
		})

		if len(processingErrs) > 0 {
			slog.Warn("company crawl completed with errors",
				"company", company.Name,
				"jobs", len(companyJobPostings),
				"duration", time.Since(companyStart),
				"error", processingErrs)
			continue
		}

		slog.Debug("company crawl completed", "company", company.Name, "jobs", len(companyJobPostings), "duration", time.Since(companyStart))
	}

	slog.Info(
		"finished crawling all company sites",
		"companies", len(allResults),
		"duration", time.Since(start),
	)

	return allResults
}

func (c *Crawler) CrawlCompany(companyName string) (*model.CompanyCrawlResult, error) {
	registeredCompany, ok := c.companyRegistry[companyName]
	if !ok {
		return &model.CompanyCrawlResult{}, fmt.Errorf("crawler for company %s not found", companyName)
	}

	var jobPostings []model.JobPosting
	var processingErrs []error

	jobs, err := registeredCompany.crawlFunc(registeredCompany.careersURL)

	if err != nil {
		processingErrs = append(processingErrs,
			fmt.Errorf("company crawl %q: %w", companyName, err))

		slog.Error(
			"company crawl errors",
			"company", companyName,
			"error", err)
	}

	company := model.Company{Name: companyName, CareersURL: registeredCompany.careersURL}

	for _, job := range jobs {
		jobPosting, err := c.processJobToJobPosting(job, company)

		if err != nil {
			processingErrs = append(processingErrs,
				fmt.Errorf("process job %q: %w", job.URL, err),
			)

			slog.Error("job processing failed",
				"url", job.URL,
				"error", err)

			continue
		}

		jobPostings = append(jobPostings, jobPosting)
	}

	if len(processingErrs) > 0 {
		slog.Warn("company crawl completed with errors",
			"company", company.Name,
			"jobs", len(jobs),
			"error", processingErrs)
	}

	return &model.CompanyCrawlResult{
		Company:     company,
		JobPostings: jobPostings,
		Err:         errors.Join(processingErrs...),
	}, nil
}

func (c *Crawler) processJobToJobPosting(job model.CrawledJob, company model.Company) (model.JobPosting, error) {
	job = preprocessing.NormalizeJob(job)
	jobPosting, err := c.jobBuilder.Build(company, job)
	if err != nil {
		return model.JobPosting{}, err
	}

	return jobPosting, nil
}
