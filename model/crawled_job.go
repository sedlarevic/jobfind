package model

type CrawledJob struct {
	Title        string
	Description  string
	URL          string
	WorkingModel string
	Locations    []string
	Countries    []string
}
