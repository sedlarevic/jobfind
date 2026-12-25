package ats

import (
	"encoding/json"
	"errors"
	"fmt"
	"jobfind/model"
	"net/http"
	"slices"
	"strings"
	"time"
)

type ashbyResponse struct {
	Jobs []ashbyJob `json:"jobs"`
}

type ashbyJob struct {
	Title              string                   `json:"title"`
	DescriptionPlain   string                   `json:"descriptionPlain"`
	JobURL             string                   `json:"jobUrl"`
	WorkplaceType      string                   `json:"workplaceType"`
	IsListed           bool                     `json:"isListed"`
	SecondaryLocations []ashbySecondaryLocation `json:"secondaryLocations"`
	Address            ashbyAddress             `json:"address"`
	Location           string                   `json:"location"`
}

type ashbySecondaryLocation struct {
	Address ashbyAddress `json:"address"`
}

type ashbyAddress struct {
	PostalAddress ashbyPostalAddress `json:"postalAddress"`
}

type ashbyPostalAddress struct {
	Country  string `json:"addressCountry"`
	Locality string `json:"addressLocality"`
}

func CrawlAshby(boardName string) ([]model.CrawledJob, error) {
	const ashbyBaseURL = "https://api.ashbyhq.com/posting-api/job-board/"

	url := ashbyBaseURL + boardName

	client := http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request %s returned HTTP status %d", url, resp.StatusCode)
	}

	var ashbyResp ashbyResponse

	if err := json.NewDecoder(resp.Body).Decode(&ashbyResp); err != nil {
		return nil, err
	}
	if ashbyResp.Jobs == nil {
		return nil, fmt.Errorf("decoding failed, ashby response jobs is nil")
	}

	var crawledJobs []model.CrawledJob
	var errs []error

	for _, job := range ashbyResp.Jobs {
		if !job.IsListed {
			continue
		}

		title := strings.TrimSpace(job.Title)
		description := strings.TrimSpace(job.DescriptionPlain)
		url := strings.TrimSpace(job.JobURL)
		workingModel := strings.TrimSpace(job.WorkplaceType)

		if title == "" || description == "" || url == "" {
			errs = append(errs, fmt.Errorf("job title, description or url is empty"))
			continue
		}

		locations := []string{}
		countries := []string{}

		primaryLocation := strings.TrimSpace(strings.ToLower(job.Address.PostalAddress.Locality))
		if primaryLocation != "" {
			locations = append(locations, primaryLocation)
		}

		primaryCountry := strings.TrimSpace(strings.ToLower(job.Address.PostalAddress.Country))
		if primaryCountry != "" {
			countries = append(countries, primaryCountry)
		}

		for _, secondaryLocation := range job.SecondaryLocations {
			l := strings.TrimSpace(strings.ToLower(secondaryLocation.Address.PostalAddress.Locality))
			if l != "" && !slices.Contains(locations, l) {
				locations = append(locations, l)
			}

			c := strings.TrimSpace(strings.ToLower(secondaryLocation.Address.PostalAddress.Country))
			if c != "" && !slices.Contains(countries, c) {
				countries = append(countries, c)
			}
		}

		crawledJob := model.CrawledJob{
			Title:        title,
			Description:  description,
			URL:          url,
			Locations:    locations,
			Countries:    countries,
			WorkingModel: workingModel,
		}

		crawledJobs = append(crawledJobs, crawledJob)
	}

	return crawledJobs, errors.Join(errs...)
}
