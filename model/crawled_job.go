package model

type CrawledJob struct {
	Title       string
	Description string
	URL         string
	Locations   []string
	Countries   []string
}
