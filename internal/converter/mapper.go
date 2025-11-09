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

// ExtractMetadata extracts all metadata using configured field mappings
func (m *FieldMapper) ExtractMetadata(page map[string]interface{}) (title, slug, tags, date, excerpt string, draft bool) {
	properties, _ := page["properties"].(map[string]interface{})

	// Extract title using configured field name
	title = m.extractTitle(properties)
	// Extract slug using configured field name
	slug = m.extractSlug(properties)
	// Extract tags using configured field name
	tags = m.extractTags(properties)
	// Extract date using configured field name
	date = m.extractDate(properties)
	// Extract excerpt using configured field name
	excerpt = m.extractExcerpt(properties)
	// Extract publish status using configured field name
	draft = m.extractDraft(properties)

	return
}

// extractTitle extracts title from properties
func (m *FieldMapper) extractTitle(properties map[string]interface{}) string {
	if titleProp, ok := properties[m.config.Title]; ok {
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
	if slugProp, ok := properties[m.config.Slug]; ok {
		if richTextArray, ok := slugProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
	}
	return ""
}

// extractTags extracts tags from properties
func (m *FieldMapper) extractTags(properties map[string]interface{}) string {
	if tagsProp, ok := properties[m.config.Tags]; ok {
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

// extractDate extracts date from properties
func (m *FieldMapper) extractDate(properties map[string]interface{}) string {
	if dateProp, ok := properties[m.config.Date]; ok {
		if dateMap, ok := dateProp.(map[string]interface{})["date"].(map[string]interface{}); ok {
			if start, ok := dateMap["start"].(string); ok {
				return start
			}
		}
	}
	return ""
}

// extractExcerpt extracts excerpt from properties
func (m *FieldMapper) extractExcerpt(properties map[string]interface{}) string {
	if excerptProp, ok := properties[m.config.Excerpt]; ok {
		if richTextArray, ok := excerptProp.(map[string]interface{})["rich_text"].([]interface{}); ok && len(richTextArray) > 0 {
			if richText, ok := richTextArray[0].(map[string]interface{})["plain_text"].(string); ok {
				return richText
			}
		}
	}
	return ""
}

// extractDraft extracts draft status from properties
func (m *FieldMapper) extractDraft(properties map[string]interface{}) bool {
	if isPublishProp, ok := properties[m.config.IsPublish]; ok {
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
