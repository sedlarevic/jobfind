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

type ExperienceResolver struct {
	config model.ExperienceConfig
}

func NewExperienceResolver(config model.ExperienceConfig) *ExperienceResolver {
	return &ExperienceResolver{config: config}
}

func LoadExperienceConfig(filePath string) (model.ExperienceConfig, error) {

	jsonFile, err := os.Open(filePath)
	if err != nil {
		return model.ExperienceConfig{}, fmt.Errorf("failed to load experiences from filepath %s: %w", filePath, err)
	}

	defer jsonFile.Close()

	var config model.ExperienceConfig

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		return model.ExperienceConfig{}, fmt.Errorf("failed to read file from filepath %s: %w", filePath, err)
	}

	err = json.Unmarshal(byteValue, &config)
	if err != nil {
		return model.ExperienceConfig{}, fmt.Errorf("failed to unmarshal bytevalue from filepath %s: %w", filePath, err)
	}

	return config, nil
}

func (r *ExperienceResolver) Resolve(title string, description string) (string, error) {
	title = strings.ToLower(title)
	description = strings.ToLower(description)

	for _, experience := range r.config.Experiences {
		match, err := matchesAny(title, experience.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return experience.Slug, nil
		}
	}

	for _, experience := range r.config.Experiences {
		match, err := matchesAny(description, experience.Keywords)
		if err != nil {
			return "", err
		}

		if match {
			return experience.Slug, nil
		}
	}

	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "title", title)

	return r.config.Fallback, nil
}
