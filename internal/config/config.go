package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// Config holds application configuration
type Config struct {
	NotionAPIKey  string        `yaml:"notion_api_key"`
	OutputDir     string        `yaml:"output_dir"`
	OutputImageDir string       `yaml:"output_image_dir"`
	ServerPort    string        `yaml:"server_port"`
	LogConfig     LogConfig     `yaml:"logging"`
	FieldMapping  FieldMapping  `yaml:"field_mapping"`
	GitHub        GitHubConfig  `yaml:"github"`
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
	Title       string `yaml:"title"`        // Markdown field name for title (default: "title")
	Slug        string `yaml:"slug"`         // Markdown field name for slug (default: "slug")
	PublishDate string `yaml:"publish_date"` // Markdown field name for publish date (default: "pubDate")
	UpdateAt    string `yaml:"update_at"`    // Markdown field name for update time (default: empty, not output)
	Tags        string `yaml:"tags"`         // Markdown field name for tags (default: "tags")
	Description string `yaml:"description"`  // Markdown field name for description (default: "description")
	Author      string `yaml:"author"`       // Markdown field name for author (default: empty, not output)
	Category    string `yaml:"category"`     // Markdown field name for category (default: empty, not output)
	Cover       string `yaml:"cover"`        // Markdown field name for cover image (e.g., "cover")
	IsPublish   string `yaml:"is_publish"`   // Markdown field name for draft status (default: "draft")
	DateFormat  string `yaml:"date_format"`  // Date format for output (default: "2006-01-02")
}

// GitHubConfig holds GitHub repository push configuration
type GitHubConfig struct {
	Enabled       bool             `yaml:"enabled"`        // Enable GitHub push
	Repository    string           `yaml:"repository"`     // Owner/repo format (e.g., "user/repo")
	Branch        string           `yaml:"branch"`         // Branch to push to (default: "main")
	Token         string           `yaml:"token"`          // GitHub token
	BaseDir       string           `yaml:"base_dir"`       // Local directory to push
	CommitMessage string           `yaml:"commit_message"` // Commit message template
	PushStrategy  PushStrategy     `yaml:"push_strategy"`  // Push strategy configuration
}

// PushStrategy holds push frequency and throttling configuration
type PushStrategy struct {
	Enabled          bool   `yaml:"enabled"`           // Enable throttling
	TimeWindow       int    `yaml:"time_window"`       // Time window in minutes (default: 60)
	MaxPushes        int    `yaml:"max_pushes"`        // Max pushes per time window (default: 1)
	BatchChanges     bool   `yaml:"batch_changes"`     // Batch multiple changes (default: true)
	BatchTimeout     int    `yaml:"batch_timeout"`     // Batch timeout in minutes (default: 5)
	SkipIfNoChanges  bool   `yaml:"skip_if_no_changes"` // Skip push if no changes (default: true)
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
	if c.OutputImageDir == "" {
		c.OutputImageDir = "./content/images"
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

	// Set default field mapping
	if c.FieldMapping.Title == "" {
		c.FieldMapping.Title = "title"
	}
	if c.FieldMapping.Slug == "" {
		c.FieldMapping.Slug = "slug"
	}
	if c.FieldMapping.PublishDate == "" {
		c.FieldMapping.PublishDate = "pubDate"
	}
	if c.FieldMapping.Tags == "" {
		c.FieldMapping.Tags = "tags"
	}
	if c.FieldMapping.Description == "" {
		c.FieldMapping.Description = "description"
	}
	if c.FieldMapping.Cover == "" {
		c.FieldMapping.Cover = "cover"
	}
	if c.FieldMapping.IsPublish == "" {
		c.FieldMapping.IsPublish = "draft"
	}
	if c.FieldMapping.DateFormat == "" {
		c.FieldMapping.DateFormat = "2006-01-02"
	}

	// Set default GitHub config
	if c.GitHub.Branch == "" {
		c.GitHub.Branch = "main"
	}
	if c.GitHub.CommitMessage == "" {
		c.GitHub.CommitMessage = "Update: Automated publish from Notion webhook"
	}
	if c.GitHub.PushStrategy.TimeWindow == 0 {
		c.GitHub.PushStrategy.TimeWindow = 60
	}
	if c.GitHub.PushStrategy.MaxPushes == 0 {
		c.GitHub.PushStrategy.MaxPushes = 1
	}
	if c.GitHub.PushStrategy.BatchTimeout == 0 {
		c.GitHub.PushStrategy.BatchTimeout = 5
	}

	// Override with environment variables if they exist
	if value := os.Getenv("NOTION_API_KEY"); value != "" {
		c.NotionAPIKey = value
	}
	if value := os.Getenv("OUTPUT_DIR"); value != "" {
		c.OutputDir = value
	}
	if value := os.Getenv("OUTPUT_IMAGE_DIR"); value != "" {
		c.OutputImageDir = value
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
	if value := os.Getenv("GITHUB_REPO"); value != "" {
		c.GitHub.Repository = value
	}
	if value := os.Getenv("GITHUB_TOKEN"); value != "" {
		c.GitHub.Token = value
	}
	if value := os.Getenv("GITHUB_BRANCH"); value != "" {
		c.GitHub.Branch = value
	}
	if value := os.Getenv("GITHUB_BASE_DIR"); value != "" {
		c.GitHub.BaseDir = value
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
