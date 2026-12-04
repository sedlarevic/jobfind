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

func (r *CategoryResolver) Resolve(title string, description string) (string, error) {
	title = strings.ToLower(title)
	description = strings.ToLower(description)

	for _, category := range r.config.Categories {
		match, err := matchesAny(title, category.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return category.Slug, nil
		}
	}

	for _, category := range r.config.Categories {
		match, err := matchesAny(description, category.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return category.Slug, nil
		}
	}
	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "title", title)

	return r.config.Fallback, nil
}

func (r *CategoryResolver) ResolveSubcategory(categorySlug string, title string, description string) (string, error) {
	title = strings.ToLower(title)
	description = strings.ToLower(description)

	c, ok := r.findCategoryBySlug(categorySlug)

	if !ok {
		return "", fmt.Errorf("category with slug %q not found", categorySlug)
	}

	for _, subcategory := range c.Subcategories {
		match, err := matchesAny(title, subcategory.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return subcategory.Slug, nil
		}
	}

	for _, subcategory := range c.Subcategories {
		match, err := matchesAny(description, subcategory.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return subcategory.Slug, nil
		}
	}

	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "title", title)

	return r.config.Fallback, nil
}

func (r *CategoryResolver) findCategoryBySlug(slug string) (model.Category, bool) {
	for _, c := range r.config.Categories {
		if c.Slug == slug {
			return c, true
		}
	}

	return model.Category{}, false
}
