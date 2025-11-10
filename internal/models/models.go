package models

import "time"

// NotionWebhook represents the webhook payload from Notion
type NotionWebhook struct {
	Source struct {
		Type         string `json:"type"`
		AutomationID string `json:"automation_id"`
		ActionID     string `json:"action_id"`
		EventID      string `json:"event_id"`
		Attempt      int    `json:"attempt"`
	} `json:"source"`
	Data NotionPage `json:"data"`
}

// NotionPage represents a Notion page
type NotionPage struct {
	Object         string                 `json:"object"`
	ID             string                 `json:"id"`
	CreatedTime    time.Time              `json:"created_time"`
	LastEditedTime time.Time              `json:"last_edited_time"`
	CreatedBy      map[string]interface{} `json:"created_by"`
	LastEditedBy   map[string]interface{} `json:"last_edited_by"`
	Cover          interface{}            `json:"cover"`
	Icon           map[string]interface{} `json:"icon"`
	Parent         map[string]interface{} `json:"parent"`
	Archived       bool                   `json:"archived"`
	InTrash        bool                   `json:"in_trash"`
	IsLocked       bool                   `json:"is_locked"`
	Properties     map[string]interface{} `json:"properties"`
	URL            string                 `json:"url"`
	PublicURL      interface{}            `json:"public_url"`
	RequestID      string                 `json:"request_id"`
}

// NotionBlock represents a block in Notion
type NotionBlock struct {
	Object         string                 `json:"object"`
	ID             string                 `json:"id"`
	Type           string                 `json:"type"`
	CreatedTime    time.Time              `json:"created_time"`
	LastEditedTime time.Time              `json:"last_edited_time"`
	CreatedBy      map[string]interface{} `json:"created_by"`
	LastEditedBy   map[string]interface{} `json:"last_edited_by"`
	HasChildren    bool                   `json:"has_children"`
	Archived       bool                   `json:"archived"`
	Paragraph      map[string]interface{} `json:"paragraph,omitempty"`
	Heading1       map[string]interface{} `json:"heading_1,omitempty"`
	Heading2       map[string]interface{} `json:"heading_2,omitempty"`
	Heading3       map[string]interface{} `json:"heading_3,omitempty"`
	BulletedListItem map[string]interface{} `json:"bulleted_list_item,omitempty"`
	NumberedListItem map[string]interface{} `json:"numbered_list_item,omitempty"`
	ToDo           map[string]interface{} `json:"to_do,omitempty"`
	Code           map[string]interface{} `json:"code,omitempty"`
	Quote          map[string]interface{} `json:"quote,omitempty"`
	Callout        map[string]interface{} `json:"callout,omitempty"`
	Divider        map[string]interface{} `json:"divider,omitempty"`
	Image          map[string]interface{} `json:"image,omitempty"`
	Table          map[string]interface{} `json:"table,omitempty"`
	TableRow       map[string]interface{} `json:"table_row,omitempty"`
	Children       []NotionBlock          `json:"children,omitempty"`
}

// BlocksResponse represents the response from Notion API for blocks
type BlocksResponse struct {
	Results     []NotionBlock `json:"results"`
	HasMore     bool          `json:"has_more"`
	NextCursor  interface{}   `json:"next_cursor"`
}
