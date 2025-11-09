package notion

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"notion-blog/internal/models"
)

// NotionClient is a simple client for Notion API
type NotionClient struct {
	APIKey  string
	BaseURL string
	Client  *http.Client
}

// NewNotionClient creates a new Notion client
func NewNotionClient(apiKey string) *NotionClient {
	return &NotionClient{
		APIKey:  apiKey,
		BaseURL: "https://api.notion.com/v1",
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetBlockChildren retrieves children blocks of a block with pagination support
func (c *NotionClient) GetBlockChildren(blockID string) ([]models.NotionBlock, error) {
	var allBlocks []models.NotionBlock
	var nextCursor string
	maxRetries := 3
	retryDelay := 500 * time.Millisecond

	for {
		// Build URL with query parameters
		baseURL := fmt.Sprintf("%s/blocks/%s/children", c.BaseURL, blockID)
		if nextCursor != "" {
			u, err := url.Parse(baseURL)
			if err != nil {
				return nil, err
			}
			q := u.Query()
			q.Set("page_size", "100")
			q.Set("start_cursor", nextCursor)
			u.RawQuery = q.Encode()
			baseURL = u.String()
		}

		req, err := http.NewRequest("GET", baseURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Notion-Version", "2025-09-03")
		req.Header.Set("Content-Type", "application/json")

		// Execute request with retry logic
		var resp *http.Response
		for attempt := 0; attempt < maxRetries; attempt++ {
			resp, err = c.Client.Do(req)
			if err == nil && resp.StatusCode == http.StatusOK {
				break
			}
			if attempt < maxRetries-1 {
				time.Sleep(retryDelay)
				retryDelay *= 2 // Exponential backoff
			}
		}

		if err != nil {
			return nil, fmt.Errorf("HTTP request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
		}

		var blocksResp models.BlocksResponse
		if err := json.NewDecoder(resp.Body).Decode(&blocksResp); err != nil {
			return nil, err
		}

		// Append results
		allBlocks = append(allBlocks, blocksResp.Results...)

		// Check if there are more pages
		if !blocksResp.HasMore {
			break
		}

		// Extract next cursor
		if blocksResp.NextCursor != nil {
			nextCursor = blocksResp.NextCursor.(string)
		} else {
			break
		}

		// Add delay between requests to avoid rate limiting
		time.Sleep(200 * time.Millisecond)
	}

	return allBlocks, nil
}

// GetPageBlocks retrieves all blocks for a page with pagination support
func (c *NotionClient) GetPageBlocks(pageID string) ([]models.NotionBlock, error) {
	// Get top-level blocks
	blocks, err := c.GetBlockChildren(pageID)
	if err != nil {
		return nil, err
	}

	// Get children blocks for blocks that have children
	for i := range blocks {
		if blocks[i].HasChildren {
			children, err := c.GetBlockChildren(blocks[i].ID)
			if err != nil {
				// Log error but continue processing other blocks
				continue
			}
			blocks[i].Children = children
		}
	}

	return blocks, nil
}
