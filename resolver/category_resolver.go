package resolver

import (
	"encoding/json"
	"fmt"
	"io"
	"jobfind/model"
	"log/slog"
	"os"
	"strings"
)

type CategoryResolver struct {
	config model.CategoryConfig
}

func NewCategoryResolver(config model.CategoryConfig) *CategoryResolver {
	return &CategoryResolver{config: config}
}

func LoadCategoryConfig(filePath string) (model.CategoryConfig, error) {
	jsonFile, err := os.Open(filePath)
	if err != nil {
		return model.CategoryConfig{}, fmt.Errorf("failed to load categories from filepath %s: %w", filePath, err)
	}
	defer jsonFile.Close()

	var categoryConfig model.CategoryConfig

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		return model.CategoryConfig{}, fmt.Errorf("failed to read file from filepath %s: %w", filePath, err)
	}

	err = json.Unmarshal(byteValue, &categoryConfig)
	if err != nil {
		return model.CategoryConfig{}, fmt.Errorf("failed to unmarshal bytevalue from filepath %s: %w", filePath, err)
	}

	return categoryConfig, nil
}

func (r *CategoryResolver) Resolve(title string, description string) string {
	title = strings.ToLower(title)

	for _, category := range r.config.Categories {
		match := category.Keywords.Match(title)

		if match {
			return category.Slug
		}
	}

	description = strings.ToLower(description)

	for _, category := range r.config.Categories {
		match := category.Keywords.Match(description)

		if match {
			return category.Slug
		}
	}
	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "title", title)

	return r.config.Fallback
}

func (r *CategoryResolver) ResolveSubcategory(categorySlug string, title string, description string) string {
	title = strings.ToLower(title)

	c := r.findCategoryBySlug(categorySlug)

	for _, subcategory := range c.Subcategories {
		match := subcategory.Keywords.Match(title)

		if match {
			return subcategory.Slug
		}
	}

	description = strings.ToLower(description)

	for _, subcategory := range c.Subcategories {
		match := subcategory.Keywords.Match(description)

		if match {
			return subcategory.Slug
		}
	}

	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "title", title)

	return r.config.Fallback
}

func (r *CategoryResolver) findCategoryBySlug(slug string) model.Category {
	for _, c := range r.config.Categories {
		if c.Slug == slug {
			return c
		}
	}

	return model.Category{}
}
