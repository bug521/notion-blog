package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"notion-blog/internal/config"
	"notion-blog/internal/handler"
	"notion-blog/internal/logger"
	"notion-blog/internal/notion"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Printf("Warning: Failed to load config: %v", err)
	}

	// Initialize logger
	loggerInstance, err := logger.New(logger.LogConfig{
		Enabled:   cfg.LogConfig.Enabled,
		Directory: cfg.LogConfig.Directory,
		MaxSize:   cfg.LogConfig.MaxSize,
		MaxFiles:  cfg.LogConfig.MaxFiles,
		Console:   cfg.LogConfig.Console,
	})
	if err != nil {
		log.Printf("Warning: Failed to initialize logger: %v", err)
	} else {
		loggerInstance.Infof("Logger initialized - Directory: %s, MaxSize: %dMB, MaxFiles: %d",
			cfg.LogConfig.Directory, cfg.LogConfig.MaxSize, cfg.LogConfig.MaxFiles)
	}

	// Check if Notion API key is set
	if cfg.NotionAPIKey == "" {
		warning := "NOTION_API_KEY is not set. Please set it in config.yaml or environment variable."
		log.Println(warning)
		if loggerInstance != nil {
			loggerInstance.Warn(warning)
		}
	} else {
		if loggerInstance != nil {
			loggerInstance.Infof("Configuration loaded - OutputDir: %s, ServerPort: %s",
				cfg.OutputDir, cfg.ServerPort)
		}
	}

	// Create Notion client
	notionClient := notion.NewNotionClient(cfg.NotionAPIKey)

	// Create webhook handler with logger
	webhookHandler := handler.NewWebhookHandler(notionClient, cfg, loggerInstance)

	// Create Gin router
	r := gin.Default()

	// GET / endpoint - Test endpoint
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "helloworld")
		if loggerInstance != nil {
			loggerInstance.Info("GET / - Health check")
		}
	})

	// POST /webhook/notion/auto endpoint
	r.POST("/webhook/notion/auto", webhookHandler.HandleNotionAuto)

	// Start server
	startMsg := fmt.Sprintf("Server started on %s", cfg.ServerPort)
	log.Println(startMsg)
	if loggerInstance != nil {
		loggerInstance.Info(startMsg)
	}

	if err := r.Run(cfg.ServerPort); err != nil {
		log.Fatal("Failed to start:", err)
	}
}
