package builder

import (
	"jobfind/model"
	"jobfind/resolver"
	"time"
)

type JobBuilder struct {
	resolver *resolver.JobDataResolver
}

func NewJobBuilder() (*JobBuilder, error) {
	r, err := resolver.NewJobDataResolver()
	if err != nil {
		return nil, err
	}

	return &JobBuilder{
		resolver: r,
	}, nil
}

func (jb *JobBuilder) Build(company model.Company, crawledJob model.CrawledJob) (model.JobPosting, error) {

	category := jb.resolver.CategoryResolver.Resolve(crawledJob.Title, crawledJob.Description)
	subcategory := jb.resolver.CategoryResolver.ResolveSubcategory(category, crawledJob.Title, crawledJob.Description)

	// NOTE: Resolving working model based on working model value from crawler
	workingModel := ""
	if crawledJob.WorkingModel != "" {
		workingModel = jb.resolver.WorkingModelResolver.Resolve(crawledJob.WorkingModel, "")
	}
	if workingModel == "" || workingModel == "unknown" {
		workingModel = jb.resolver.WorkingModelResolver.Resolve(crawledJob.Title, crawledJob.Description)
	}

	experience := jb.resolver.ExperienceResolver.Resolve(crawledJob.Title, crawledJob.Description)
	source := jb.resolver.SourceResolver.Resolve(crawledJob.URL)

	now := time.Now()

	if crawledJob.Countries == nil {
		crawledJob.Countries = []string{}
	}
	if crawledJob.Locations == nil {
		crawledJob.Locations = []string{}
	}

	return model.JobPosting{
		Title:        crawledJob.Title,
		CompanyName:  company.Name,
		Description:  crawledJob.Description,
		URL:          crawledJob.URL,
		FirstSeen:    now,
		LastSeen:     now,
		IsActive:     true,
		Source:       source,
		Countries:    crawledJob.Countries,
		Locations:    crawledJob.Locations,
		Category:     category,
		SubCategory:  subcategory,
		WorkingModel: workingModel,
		Experience:   experience,
	}, nil
}
