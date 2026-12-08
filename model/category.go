package model

type Category struct {
	Slug          string        `json:"slug"`
	Keywords      Keywords      `json:"keywords"`
	Subcategories []Subcategory `json:"subcategories"`
}
