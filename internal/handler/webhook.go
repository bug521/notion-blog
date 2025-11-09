package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"notion-blog/internal/config"
	"notion-blog/internal/converter"
	"notion-blog/internal/github"
	"notion-blog/internal/logger"
	"notion-blog/internal/models"
	"notion-blog/internal/notion"
	"notion-blog/internal/utils"
)

// WebhookHandler handles the Notion webhook endpoint
type WebhookHandler struct {
	notionClient  *notion.NotionClient
	config        *config.Config
	logger        *logger.Logger
	githubClient  *github.Client
	pushManager   *github.PushManager
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(notionClient *notion.NotionClient, config *config.Config, logger *logger.Logger) *WebhookHandler {
	var githubClient *github.Client
	var pushManager *github.PushManager

	// Initialize GitHub client if enabled
	if config.GitHub.Enabled {
		githubClient = github.NewClient(&config.GitHub)
		pushManager = github.NewPushManager(&config.GitHub)
		logger.Infof("GitHub push enabled for base directory: %s", config.GitHub.BaseDir)

		// Start background goroutine to check for pending changes
		// This ensures batch timeouts are handled even without new webhooks
		go func() {
			ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
					// Check if we have pending changes and should push
					if pushManager.HasPendingChanges() {
						shouldPush, _, err := pushManager.ShouldPush()
						if err == nil && shouldPush {
							// Before pushing, verify there are actual changes
							if githubClient.HasChanges() {
								logger.Infof("Background check: pushing pending changes")
								if err := githubClient.Push(); err != nil {
									logger.Errorf("Error pushing pending changes: %v", err)
								} else {
									logger.Infof("Successfully pushed pending changes")
									pushManager.RecordPush()
								}
							} else {
								// No actual changes, clear pending status
								logger.Infof("No changes detected, clearing pending status")
								pushManager.RecordPush()
							}
						}
					}
				}
			}
		}()
	}

	return &WebhookHandler{
		notionClient: notionClient,
		config:       config,
		logger:       logger,
		githubClient: githubClient,
		pushManager:  pushManager,
	}
}

// HandleNotionAuto handles the /webhook/notion/auto endpoint
func (h *WebhookHandler) HandleNotionAuto(c *gin.Context) {
	// Read JSON body
	jsonBytes, err := c.GetRawData()
	if err != nil {
		h.logger.Errorf("Error reading request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Failed to read request body",
		})
		return
	}

	// Store the raw JSON for logging
	webhookJSON := string(jsonBytes)

	// Parse webhook payload
	var webhook models.NotionWebhook
	if err := json.Unmarshal(jsonBytes, &webhook); err != nil {
		h.logger.Errorf("Error parsing JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON",
		})
		return
	}

	// Log the complete webhook data
	action := h.getActionFromSource(webhook.Source.Type)
	h.logger.LogWebhook(webhookJSON, webhook.Data.ID, action)

	h.logger.Infof("Processing webhook for page: %s", webhook.Data.ID)

	// Get page blocks
	blocks, err := h.notionClient.GetPageBlocks(webhook.Data.ID)
	if err != nil {
		h.logger.Errorf("Error fetching blocks for page %s: %v", webhook.Data.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch page blocks from Notion",
		})
		return
	}

	h.logger.Infof("Successfully fetched %d blocks from page %s", len(blocks), webhook.Data.ID)

	// Generate markdown
	markdownContent, err := converter.GenerateMarkdownFile(webhook.Data, blocks, h.notionClient, &h.config.FieldMapping, h.config.OutputDir, h.config.OutputImageDir)
	if err != nil {
		h.logger.Errorf("Error generating markdown for page %s: %v", webhook.Data.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to generate markdown",
		})
		return
	}

	h.logger.Infof("Successfully generated markdown for page %s", webhook.Data.ID)

	// Get slug for filename
	_, slug, _, _, _, _ := converter.ExtractPageMetadata(webhook.Data)
	if slug == "" {
		slug = strings.ReplaceAll(strings.ToLower(webhook.Data.ID), "-", "")
	}

	// Save to file
	filePath := filepath.Join(h.config.OutputDir, slug+".md")
	if err := utils.SaveToFile(markdownContent, filePath); err != nil {
		h.logger.Errorf("Error saving file %s for page %s: %v", filePath, webhook.Data.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to save markdown file",
		})
		return
	}

	h.logger.Infof("Successfully saved markdown to: %s (page: %s)", filePath, webhook.Data.ID)

	// Handle GitHub push (if enabled)
	if h.githubClient != nil && h.pushManager != nil {
		// Check if we should push based on strategy
		shouldPush, reason, err := h.pushManager.ShouldPush()
		if err != nil {
			h.logger.Errorf("Error checking push strategy: %v", err)
		} else if shouldPush {
			// Push to GitHub
			h.logger.Infof("Pushing changes to GitHub (branch: %s, dir: %s)", h.config.GitHub.Branch, h.config.GitHub.BaseDir)
			if err := h.githubClient.Push(); err != nil {
				h.logger.Errorf("Error pushing to GitHub: %v", err)
				h.logger.Warnf("GitHub push failed: %v", err)
			} else {
				h.logger.Infof("Successfully pushed to GitHub (branch: %s)", h.config.GitHub.Branch)
				h.pushManager.RecordPush()
			}
		} else {
			// Push is throttled or batched
			h.logger.Infof("GitHub push skipped: %s", reason)
		}
	}

	// Return success response
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"message":  "Page converted to markdown successfully",
		"filePath": filePath,
		"pageID":   webhook.Data.ID,
	})
}

// getActionFromSource determines the action type from source
func (h *WebhookHandler) getActionFromSource(sourceType string) string {
	switch sourceType {
	case "automation":
		return "automation_triggered"
	case "webhook":
		return "webhook_received"
	case "manual":
		return "manual_update"
	default:
		return fmt.Sprintf("unknown_source:%s", sourceType)
	}
}
