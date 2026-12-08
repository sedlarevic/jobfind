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

type SourceResolver struct {
	config model.SourceConfig
}

func NewSourceResolver(config model.SourceConfig) *SourceResolver {
	return &SourceResolver{config: config}
}

func LoadSourceConfig(filePath string) (model.SourceConfig, error) {

	jsonFile, err := os.Open(filePath)
	if err != nil {
		return model.SourceConfig{}, fmt.Errorf("failed to load sources from filepath %s: %w", filePath, err)
	}

	defer jsonFile.Close()

	var config model.SourceConfig

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		return model.SourceConfig{}, fmt.Errorf("failed to read file from filepath %s: %w", filePath, err)
	}

	err = json.Unmarshal(byteValue, &config)
	if err != nil {
		return model.SourceConfig{}, fmt.Errorf("failed to unmarshal bytevalue from filepath %s: %w", filePath, err)
	}

	return config, nil
}

func (r *SourceResolver) Resolve(url string) string {
	url = strings.ToLower(url)

	for _, source := range r.config.Sources {
		match := source.Keywords.Match(url)
		if match {
			return source.Slug
		}
	}
	// TODO: Better log message that there is no keyword match
	slog.Debug("No keyword match for", "url", url)

	return r.config.Fallback
}
