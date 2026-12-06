package model

import "time"

type DBJobPosting struct {
	ID           int64
	Title        string
	CompanyID    int64
	Description  string
	URL          string
	FirstSeen    time.Time
	LastSeen     time.Time
	IsActive     bool
	Source       string
	Location     string
	Category     string
	Country      string
	WorkingModel string
	Experience   string
	Embedding    []float32
	CreatedAt    time.Time
}

func (dbjp *DBJobPosting) String() string {
	return dbjp.Title + "\n\n" + dbjp.URL + "\n\n" + dbjp.Description
}
