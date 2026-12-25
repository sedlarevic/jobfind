package preprocessing

import (
	"jobfind/model"
	"strings"
)

func Normalize(s string) string {
	s = strings.ToLower(s)

	return s
}

func NormalizeJob(job model.CrawledJob) model.CrawledJob {

	for i, c := range job.Countries {
		job.Countries[i] = strings.ToLower(c)
	}

	for i, l := range job.Locations {
		job.Locations[i] = strings.ToLower(l)
	}

	job.WorkingModel = strings.ToLower(job.WorkingModel)

	return job
}
