// Package config loads and exposes the application configuration from config.json.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SearchConfig holds defaults for the search engine.
type SearchConfig struct {
	MaxResults        int     `json:"maxResults"`
	Threshold         float64 `json:"threshold"`
	MinMatchCharLength int    `json:"minMatchCharLength"`
}

// ListConfig holds defaults for listing sections.
type ListConfig struct {
	MaxSections int `json:"maxSections"`
}

// ServerConfig holds the MCP server identity.
type ServerConfig struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// DocConfig holds documentation loading settings.
type DocConfig struct {
	PreviewLength int      `json:"previewLength"`
	FallbackPaths []string `json:"fallbackPaths"`
}

// AppConfig is the top-level application configuration.
type AppConfig struct {
	SearchDefaults SearchConfig `json:"searchDefaults"`
	ListDefaults   ListConfig   `json:"listDefaults"`
	Server         ServerConfig `json:"server"`
	Documentation  DocConfig    `json:"documentation"`
}

// LoadConfig reads config.json from the directory of the running executable.
func LoadConfig() (*AppConfig, error) {
	execPath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("get executable path: %w", err)
	}
	execDir := filepath.Dir(execPath)

	configPath := filepath.Join(execDir, "..", "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read config file %s: %w", configPath, err)
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return &cfg, nil
}
