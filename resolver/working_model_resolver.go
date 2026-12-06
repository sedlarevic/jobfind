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

type WorkingModelResolver struct {
	config model.WorkingModelConfig
}

func NewWorkingModelResolver(config model.WorkingModelConfig) *WorkingModelResolver {
	return &WorkingModelResolver{config: config}
}

func LoadWorkingModelConfig(filePath string) (model.WorkingModelConfig, error) {

	jsonFile, err := os.Open(filePath)
	if err != nil {
		return model.WorkingModelConfig{}, fmt.Errorf("failed to load working models from filepath %s: %w", filePath, err)
	}

	defer jsonFile.Close()

	var config model.WorkingModelConfig

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		return model.WorkingModelConfig{}, fmt.Errorf("failed to read file from filepath %s: %w", filePath, err)
	}

	err = json.Unmarshal(byteValue, &config)
	if err != nil {
		return model.WorkingModelConfig{}, fmt.Errorf("failed to unmarshal bytevalue from filepath %s: %w", filePath, err)
	}

	return config, nil
}

func (r *WorkingModelResolver) Resolve(title string, description string) (string, error) {
	title = strings.ToLower(title)
	description = strings.ToLower(description)

	for _, category := range r.config.WorkingModels {
		match, err := matchesAny(title, category.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return category.Slug, nil
		}
	}

	for _, category := range r.config.WorkingModels {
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
