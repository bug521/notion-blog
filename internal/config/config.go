package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// Config holds application configuration
type Config struct {
	NotionAPIKey string        `yaml:"notion_api_key"`
	OutputDir    string        `yaml:"output_dir"`
	ServerPort   string        `yaml:"server_port"`
	LogConfig    LogConfig     `yaml:"logging"`
	FieldMapping FieldMapping  `yaml:"field_mapping"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Directory string `yaml:"directory"`
	MaxSize   int64  `yaml:"max_size_mb"`
	MaxFiles  int    `yaml:"max_files"`
	Console   bool   `yaml:"console"`
	Level     string `yaml:"level"`
}

// FieldMapping holds Notion to static site field mappings
type FieldMapping struct {
	Title       string `yaml:"title"`        // Notion field name for title
	Slug        string `yaml:"slug"`         // Notion field name for slug
	Tags        string `yaml:"tags"`         // Notion field name for tags
	Date        string `yaml:"date"`         // Notion field name for date
	Excerpt     string `yaml:"excerpt"`      // Notion field name for excerpt
	IsPublish   string `yaml:"is_publish"`   // Notion field name for publish status
	DraftField  string `yaml:"draft_field"`  // Static site field name for draft status
	Template    string `yaml:"template"`     // Template name: astro, hugo, custom
}

// Load loads configuration from YAML file or environment variables
func Load() (*Config, error) {
	config := &Config{}

	// Try to load from config.yaml
	if err := config.loadFromFile(); err == nil {
		// Successfully loaded from file
		// Override with environment variables if they exist
		config.loadFromEnv()
		return config, nil
	}

	// If file doesn't exist or failed to load, use environment variables or defaults
	config.loadFromEnv()
	return config, nil
}

// loadFromFile loads configuration from YAML file
func (c *Config) loadFromFile() error {
	// Try different config file paths in order of preference
	configPaths := []string{
		"./config.yaml",
		"./config/config.yaml",
		"/etc/notion-blog/config.yaml",
		"~/.notion-blog/config.yaml",
	}

	for _, path := range configPaths {
		// Expand home directory
		if path[0] == '~' {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				continue
			}
			path = filepath.Join(homeDir, path[2:])
		}

		// Read file
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		// Parse YAML
		if err := yaml.Unmarshal(data, c); err != nil {
			return fmt.Errorf("failed to parse config file %s: %w", path, err)
		}

		return nil
	}

	return fmt.Errorf("no config file found")
}

// loadFromEnv loads configuration from environment variables (for override)
func (c *Config) loadFromEnv() {
	// Set defaults first
	if c.OutputDir == "" {
		c.OutputDir = "./content/posts"
	}
	if c.ServerPort == "" {
		c.ServerPort = ":8231"
	}

	// Set default logging config
	if c.LogConfig.Directory == "" {
		c.LogConfig.Directory = "./logs"
	}
	if c.LogConfig.MaxSize == 0 {
		c.LogConfig.MaxSize = 10 // 10MB default
	}
	if c.LogConfig.MaxFiles == 0 {
		c.LogConfig.MaxFiles = 5
	}
	if c.LogConfig.Level == "" {
		c.LogConfig.Level = "info"
	}

	// Set default field mapping (Astro template)
	if c.FieldMapping.Template == "" {
		c.FieldMapping.Template = "astro"
	}
	if c.FieldMapping.Title == "" {
		c.FieldMapping.Title = "Title"
	}
	if c.FieldMapping.Slug == "" {
		c.FieldMapping.Slug = "Slug"
	}
	if c.FieldMapping.Tags == "" {
		c.FieldMapping.Tags = "Tags"
	}
	if c.FieldMapping.Date == "" {
		c.FieldMapping.Date = "PublishDate"
	}
	if c.FieldMapping.Excerpt == "" {
		c.FieldMapping.Excerpt = "Excerpt"
	}
	if c.FieldMapping.IsPublish == "" {
		c.FieldMapping.IsPublish = "IsPublish"
	}
	if c.FieldMapping.DraftField == "" {
		// Use template-appropriate draft field name
		if c.FieldMapping.Template == "hugo" {
			c.FieldMapping.DraftField = "draft"
		} else {
			c.FieldMapping.DraftField = "draft" // Astro also uses 'draft'
		}
	}

	// Override with environment variables if they exist
	if value := os.Getenv("NOTION_API_KEY"); value != "" {
		c.NotionAPIKey = value
	}
	if value := os.Getenv("OUTPUT_DIR"); value != "" {
		c.OutputDir = value
	}
	if value := os.Getenv("PORT"); value != "" {
		c.ServerPort = value
	}
	if value := os.Getenv("LOG_LEVEL"); value != "" {
		c.LogConfig.Level = value
	}
	if value := os.Getenv("LOG_DIR"); value != "" {
		c.LogConfig.Directory = value
	}
}

// GetConfigFilePaths returns the list of config file paths to check
func GetConfigFilePaths() []string {
	return []string{
		"./config.yaml",
		"./config/config.yaml",
		"/etc/notion-blog/config.yaml",
		"~/.notion-blog/config.yaml",
	}
}
