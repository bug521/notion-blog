package github

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"notion-blog/internal/config"
)

// Client handles GitHub repository operations
type Client struct {
	config *config.GitHubConfig
}

// NewClient creates a new GitHub client
func NewClient(githubConfig *config.GitHubConfig) *Client {
	return &Client{
		config: githubConfig,
	}
}

// Push pushes changes to GitHub repository
func (c *Client) Push() error {
	if !c.config.Enabled {
		return fmt.Errorf("GitHub push is disabled")
	}

	// Check if directory exists
	if _, err := os.Stat(c.config.BaseDir); os.IsNotExist(err) {
		return fmt.Errorf("base directory does not exist: %s", c.config.BaseDir)
	}

	// Change to base directory
	originalDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(c.config.BaseDir); err != nil {
		return fmt.Errorf("failed to change to base directory: %w", err)
	}

	// Check if git is initialized
	if !c.isGitRepo() {
		if err := c.initRepo(); err != nil {
			return fmt.Errorf("failed to initialize git repository: %w", err)
		}
	}

	// Check for changes
	if c.config.PushStrategy.SkipIfNoChanges {
		if !c.hasChanges() {
			return fmt.Errorf("no changes to push")
		}
	}

	// Add all changes
	if err := c.gitAdd("."); err != nil {
		return fmt.Errorf("failed to add changes: %w", err)
	}

	// Check if there are staged changes
	if !c.hasStagedChanges() {
		return fmt.Errorf("no staged changes to commit")
	}

	// Commit changes
	commitMessage := c.formatCommitMessage()
	if err := c.gitCommit(commitMessage); err != nil {
		return fmt.Errorf("failed to commit changes: %w", err)
	}

	// Set up remote if not exists
	if err := c.setupRemote(); err != nil {
		return fmt.Errorf("failed to setup remote: %w", err)
	}

	// Push to GitHub
	if err := c.gitPush(); err != nil {
		return fmt.Errorf("failed to push to GitHub: %w", err)
	}

	return nil
}

// isGitRepo checks if the directory is a git repository
func (c *Client) isGitRepo() bool {
	_, err := os.Stat(filepath.Join(c.config.BaseDir, ".git"))
	return err == nil
}

// initRepo initializes a new git repository
func (c *Client) initRepo() error {
	cmd := exec.Command("git", "init")
	cmd.Dir = c.config.BaseDir
	if err := cmd.Run(); err != nil {
		return err
	}

	// Configure git if not already configured
	exec.Command("git", "config", "user.name", "Notion Blog Bot").Run()
	exec.Command("git", "config", "user.email", "notion-blog@bot.local").Run()

	return nil
}

// hasChanges checks if there are any changes to commit
func (c *Client) hasChanges() bool {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = c.config.BaseDir
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(output) > 0
}

// hasStagedChanges checks if there are staged changes
func (c *Client) hasStagedChanges() bool {
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = c.config.BaseDir
	err := cmd.Run()
	return err != nil
}

// gitAdd stages all changes
func (c *Client) gitAdd(pattern string) error {
	cmd := exec.Command("git", "add", pattern)
	cmd.Dir = c.config.BaseDir
	return cmd.Run()
}

// gitCommit commits staged changes
func (c *Client) gitCommit(message string) error {
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Dir = c.config.BaseDir
	return cmd.Run()
}

// setupRemote sets up the GitHub remote
func (c *Client) setupRemote() error {
	// Check if origin remote exists
	cmd := exec.Command("git", "remote", "get", "origin")
	cmd.Dir = c.config.BaseDir
	if err := cmd.Run(); err == nil {
		return nil // Remote already exists
	}

	// Add origin remote
	remoteURL := fmt.Sprintf("https://%s@github.com/%s.git", c.config.Token, c.config.Repository)
	cmd = exec.Command("git", "remote", "add", "origin", remoteURL)
	cmd.Dir = c.config.BaseDir
	return cmd.Run()
}

// gitPush pushes to GitHub
func (c *Client) gitPush() error {
	cmd := exec.Command("git", "push", "origin", c.config.Branch, "--force")
	cmd.Dir = c.config.BaseDir
	return cmd.Run()
}

// formatCommitMessage formats the commit message
func (c *Client) formatCommitMessage() string {
	commitMsg := c.config.CommitMessage

	// Add timestamp
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	commitMsg = strings.ReplaceAll(commitMsg, "{timestamp}", timestamp)
	commitMsg = strings.ReplaceAll(commitMsg, "{date}", time.Now().Format("2006-01-02"))

	return commitMsg
}
