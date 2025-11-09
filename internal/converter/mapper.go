package converter

import (
	"notion-blog/internal/config"
)

// FieldMapper maps Notion properties to metadata values
type FieldMapper struct {
	config *config.FieldMapping
}

// NewFieldMapper creates a new field mapper
func NewFieldMapper(fieldMapping *config.FieldMapping) *FieldMapper {
	return &FieldMapper{
		config: fieldMapping,
	}
}

// Metadata holds extracted page metadata
type Metadata struct {
	Title       string
	Slug        string
	PublishDate string
	UpdateAt    string
	Tags        string
	Description string
	Author      string
	Category    string
	Draft       bool
}

// ExtractMetadata extracts all metadata using configured field mappings
func (m *FieldMapper) ExtractMetadata(properties map[string]interface{}) Metadata {
	return Metadata{
		Title:       m.extractTitle(properties),
		Slug:        m.extractSlug(properties),
		PublishDate: m.extractPublishDate(properties),
		UpdateAt:    m.extractUpdateAt(properties),
		Tags:        m.extractTags(properties),
		Description: m.extractDescription(properties),
		Author:      m.extractAuthor(properties),
		Category:    m.extractCategory(properties),
		Draft:       m.extractDraft(properties),
	}
}

// extractTitle extracts title from properties
func (m *FieldMapper) extractTitle(properties map[string]interface{}) string {
	if titleProp, ok := properties["Title"]; ok {
		if titleArray, ok := titleProp.(map[string]interface{})["title"].([]interface{}); ok && len(titleArray) > 0 {
			if richText, ok := titleArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
	}
	return ""
}

// extractSlug extracts slug from properties
func (m *FieldMapper) extractSlug(properties map[string]interface{}) string {
	if slugProp, ok := properties["Slug"]; ok {
		if richTextArray, ok := slugProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
	}
	return ""
}

// extractPublishDate extracts publish date from properties
func (m *FieldMapper) extractPublishDate(properties map[string]interface{}) string {
	if dateProp, ok := properties["PublishDate"]; ok {
		if dateMap, ok := dateProp.(map[string]interface{})["date"].(map[string]interface{}); ok {
			if start, ok := dateMap["start"].(string); ok {
				return start
			}
		}
	}
	return ""
}

// extractUpdateAt extracts update time from properties
func (m *FieldMapper) extractUpdateAt(properties map[string]interface{}) string {
	if updateProp, ok := properties["UpdateAt"]; ok {
		if updateTime, ok := updateProp.(map[string]interface{})["last_edited_time"].(string); ok {
			return updateTime
		}
	}
	return ""
}

// extractTags extracts tags from properties
func (m *FieldMapper) extractTags(properties map[string]interface{}) string {
	if tagsProp, ok := properties["Tags"]; ok {
		if tagsArray, ok := tagsProp.(map[string]interface{})["multi_select"].([]interface{}); ok {
			var tagList []string
			for _, tag := range tagsArray {
				if tagMap, ok := tag.(map[string]interface{}); ok {
					if name, ok := tagMap["name"].(string); ok {
						tagList = append(tagList, name)
					}
				}
			}
			return joinStrings(tagList, ", ")
		}
	}
	return ""
}

// extractDescription extracts description from properties
func (m *FieldMapper) extractDescription(properties map[string]interface{}) string {
	if descProp, ok := properties["Description"]; ok {
		if richTextArray, ok := descProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
	}
	return ""
}

// extractAuthor extracts author from properties
func (m *FieldMapper) extractAuthor(properties map[string]interface{}) string {
	// Author can be either rich_text or people type
	if authorProp, ok := properties["Author"]; ok {
		// Try rich_text first
		if richTextArray, ok := authorProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
		// Try people type
		if people, ok := authorProp.(map[string]interface{})["people"].([]interface{}); ok && len(people) > 0 {
			if person, ok := people[0].(map[string]interface{}); ok {
				if name, ok := person["name"].(string); ok {
					return name
				}
			}
		}
	}
	return ""
}

// extractCategory extracts category from properties
func (m *FieldMapper) extractCategory(properties map[string]interface{}) string {
	if catProp, ok := properties["Category"]; ok {
		if sel, ok := catProp.(map[string]interface{})["select"].(map[string]interface{}); ok {
			if name, ok := sel["name"].(string); ok {
				return name
			}
		}
	}
	return ""
}

// extractDraft extracts draft status from properties
func (m *FieldMapper) extractDraft(properties map[string]interface{}) bool {
	if isPublishProp, ok := properties["IsPublish"]; ok {
		if checkbox, ok := isPublishProp.(map[string]interface{})["checkbox"].(bool); ok {
			// IsPublish=false means draft (not published yet)
			// IsPublish=true means not draft (published)
			return !checkbox
		}
	}
	return false
}

// joinStrings joins string slice with separator
func joinStrings(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	result := items[0]
	for _, item := range items[1:] {
		result += sep + item
	}
	return result
}
