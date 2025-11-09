package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"notion-blog/internal/config"
	"notion-blog/internal/converter"
	"notion-blog/internal/models"
	"notion-blog/internal/notion"
	"notion-blog/internal/utils"
)

// WebhookHandler handles the Notion webhook endpoint
type WebhookHandler struct {
	notionClient *notion.NotionClient
	config       *config.Config
}

// NewWebhookHandler creates a new webhook handler
func NewWebhookHandler(notionClient *notion.NotionClient, config *config.Config) *WebhookHandler {
	return &WebhookHandler{
		notionClient: notionClient,
		config:       config,
	}
}

// HandleNotionAuto handles the /webhook/notion/auto endpoint
func (h *WebhookHandler) HandleNotionAuto(c *gin.Context) {
	// Read JSON body
	jsonBytes, err := c.GetRawData()
	if err != nil {
		log.Printf("Error reading request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Failed to read request body",
		})
		return
	}

	// Parse webhook payload
	var webhook models.NotionWebhook
	if err := json.Unmarshal(jsonBytes, &webhook); err != nil {
		log.Printf("Error parsing JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON",
		})
		return
	}

	log.Printf("Received webhook for page: %s", webhook.Data.ID)

	// Get page blocks
	blocks, err := h.notionClient.GetPageBlocks(webhook.Data.ID)
	if err != nil {
		log.Printf("Error fetching blocks: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch page blocks from Notion",
		})
		return
	}

	log.Printf("Fetched %d blocks", len(blocks))

	// Generate markdown
	markdownContent, err := converter.GenerateMarkdownFile(webhook.Data, blocks, h.notionClient)
	if err != nil {
		log.Printf("Error generating markdown: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to generate markdown",
		})
		return
	}

	// Get slug for filename
	_, slug, _, _, _ := converter.ExtractPageMetadata(webhook.Data)
	if slug == "" {
		slug = strings.ReplaceAll(strings.ToLower(webhook.Data.ID), "-", "")
	}

	// Save to file
	filePath := filepath.Join(h.config.OutputDir, slug+".md")
	if err := utils.SaveToFile(markdownContent, filePath); err != nil {
		log.Printf("Error saving file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to save markdown file",
		})
		return
	}

	log.Printf("Successfully saved markdown to: %s", filePath)

	// Return success response
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"message":  "Page converted to markdown successfully",
		"filePath": filePath,
		"pageID":   webhook.Data.ID,
	})
}
