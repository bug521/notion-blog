package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"notion-blog/internal/config"
	"notion-blog/internal/handler"
	"notion-blog/internal/notion"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Printf("Warning: Failed to load config: %v", err)
	}

	// Check if Notion API key is set
	if cfg.NotionAPIKey == "" {
		log.Println("Warning: NOTION_API_KEY is not set. Please set it in config.yaml or environment variable.")
	}

	// Create Notion client
	notionClient := notion.NewNotionClient(cfg.NotionAPIKey)

	// Create webhook handler
	webhookHandler := handler.NewWebhookHandler(notionClient, cfg)

	// Create Gin router
	r := gin.Default()

	// GET / endpoint - Test endpoint
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "helloworld")
	})

	// POST /webhook/notion/auto endpoint
	r.POST("/webhook/notion/auto", webhookHandler.HandleNotionAuto)

	// Start server
	log.Println("Server started on " + cfg.ServerPort)
	if err := r.Run(cfg.ServerPort); err != nil {
		log.Fatal("Failed to start:", err)
	}
}
