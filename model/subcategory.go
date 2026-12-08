package model

type Subcategory struct {
	Slug     string   `json:"slug"`
	Keywords Keywords `json:"keywords"`
}
