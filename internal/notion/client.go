package notion

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

// GetBlockChildren retrieves children blocks of a block
func (c *NotionClient) GetBlockChildren(blockID string) ([]models.NotionBlock, error) {
	url := fmt.Sprintf("%s/blocks/%s/children", c.BaseURL, blockID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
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

	return blocksResp.Results, nil
}

// GetPageBlocks retrieves all blocks for a page
func (c *NotionClient) GetPageBlocks(pageID string) ([]models.NotionBlock, error) {
	return c.GetBlockChildren(pageID)
}
