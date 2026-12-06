package model

type CrawledJob struct {
	Title       string
	Description string
	URL         string
	Location    *string
	Country     string
}
